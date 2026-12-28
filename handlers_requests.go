package main

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/go-chi/chi"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
	"github.com/Nico-DM/craftingo/internal/database"
)

type requestLineView struct {
	ID             string
	ItemKey        string
	Item           *catalog.Item
	Plan           crafting.Plan
	PreferredTrait string
	TiedTraits     []string
}

type craftRequestView struct {
	ID            string
	RequesterID   string
	RequesterName string
	Status        string
	Note          string
	DecisionNote  string
	CreatedAt     string
	DecidedAt     string
	Lines         []requestLineView
	CanCancel     bool
	Approvable    bool
}

func (cfg *apiConfig) requestLineViews(plan bool, units []crafting.Unit, inputs []cartLineInput) []requestLineView {
	if plan {
		lines := cfg.planCartLines(units, inputs)
		out := make([]requestLineView, 0, len(lines))
		for _, line := range lines {
			out = append(out, requestLineView{
				ID: line.ID, ItemKey: line.ItemKey, Item: line.Item,
				Plan: line.Plan, PreferredTrait: line.PreferredTrait, TiedTraits: line.TiedTraits,
			})
		}
		return out
	}
	out := make([]requestLineView, 0, len(inputs))
	for _, in := range inputs {
		it, _ := cfg.resolveCartItem(in.ItemID)
		out = append(out, requestLineView{
			ID: in.ID, ItemKey: in.ItemID, Item: it, PreferredTrait: in.PreferredTrait,
		})
	}
	return out
}

// craftRequestViews prepares requests for display. Pending requests are planned
// against the inventory with their own hold excluded, which is exactly what the
// DM will see at approval time.
func (cfg *apiConfig) craftRequestViews(ctx context.Context, q *database.Queries, campaignID string, rows []database.CraftRequest, viewerID string) ([]craftRequestView, error) {
	units, err := cfg.loadCampaignUnits(ctx, q, campaignID)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string)
	views := make([]craftRequestView, 0, len(rows))
	for _, row := range rows {
		inputs, err := cfg.requestLineInputs(ctx, q, row.ID)
		if err != nil {
			return nil, err
		}
		view := craftRequestView{
			ID: row.ID, RequesterID: row.RequesterID, Status: row.Status,
			Note: row.Note.String, DecisionNote: row.DecisionNote.String,
			CreatedAt: row.CreatedAt, DecidedAt: row.DecidedAt.String,
			CanCancel: row.Status == "pending" && row.RequesterID == viewerID,
		}
		if name, ok := names[row.RequesterID]; ok {
			view.RequesterName = name
		} else {
			view.RequesterName = cfg.username(ctx, row.RequesterID)
			names[row.RequesterID] = view.RequesterName
		}
		if row.Status == "pending" {
			reserved, err := cfg.pendingReservations(ctx, q, campaignID, units, row.ID)
			if err != nil {
				return nil, err
			}
			view.Lines = cfg.requestLineViews(true, unitsWithReservations(units, reserved), inputs)
			view.Approvable = true
			for _, line := range view.Lines {
				if line.Item == nil || !line.Plan.Valid {
					view.Approvable = false
					break
				}
			}
		} else {
			view.Lines = cfg.requestLineViews(false, nil, inputs)
		}
		views = append(views, view)
	}
	return views, nil
}

// handleRequests is the player's list of submitted crafts and their statuses.
func (cfg *apiConfig) handleRequests(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	campaignID, err := cfg.currentCampaignID(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	rows, err := cfg.Q.ListCraftRequestsByRequester(r.Context(), u.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	views, err := cfg.craftRequestViews(r.Context(), cfg.Q, campaignID, rows, u.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	cfg.render(w, r, "requests.html", map[string]any{
		"Title":      "My craft requests",
		"Campaign":   cfg.campaignName(r.Context(), campaignID),
		"NoCampaign": campaignID == "",
		"Requests":   views,
		"Submitted":  r.URL.Query().Get("submitted") != "",
		"Cancelled":  r.URL.Query().Get("cancelled") != "",
		"Error":      r.URL.Query().Get("error"),
	})
}

func (cfg *apiConfig) handleRequestCancel(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	req, err := cfg.Q.GetCraftRequest(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if req.RequesterID != u.ID {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "You can only cancel your own requests")
		return
	}
	if req.Status != "pending" {
		redirectErr(w, r, "/requests?error="+urlMsg("That request was already decided and cannot be cancelled."))
		return
	}
	if err := cfg.Q.CancelCraftRequest(r.Context(), database.CancelCraftRequestParams{
		ID: req.ID, RequesterID: u.ID, DecidedAt: sql.NullString{String: now(), Valid: true},
	}); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/requests?cancelled=1", http.StatusSeeOther)
}

// handleAdminRequests is the DM's approval queue for their own campaign.
func (cfg *apiConfig) handleAdminRequests(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	u, _ := currentUser(r)
	pendingRows, err := cfg.Q.ListPendingCraftRequests(r.Context(), campaignID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	pending, err := cfg.craftRequestViews(r.Context(), cfg.Q, campaignID, pendingRows, u.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	recentRows, err := cfg.Q.ListCraftRequestsByCampaign(r.Context(), database.ListCraftRequestsByCampaignParams{
		CampaignID: campaignID, RowLimit: 30,
	})
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	decided := recentRows[:0]
	for _, row := range recentRows {
		if row.Status != "pending" {
			decided = append(decided, row)
		}
	}
	recent, err := cfg.craftRequestViews(r.Context(), cfg.Q, campaignID, decided, u.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	cfg.render(w, r, "admin_requests.html", map[string]any{
		"Title":    "Craft requests",
		"Campaign": cfg.campaignName(r.Context(), campaignID),
		"Pending":  pending,
		"Recent":   recent,
		"Approved": r.URL.Query().Get("approved") != "",
		"Rejected": r.URL.Query().Get("rejected") != "",
		"Error":    r.URL.Query().Get("error"),
	})
}

// handleAdminRequestDecision approves or rejects a pending craft request.
// Approval re-plans the request against the current inventory, excluding the
// holds of other pending requests, and applies it in one transaction.
func (cfg *apiConfig) handleAdminRequestDecision(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	u, _ := currentUser(r)
	req, err := cfg.Q.GetCraftRequestForCampaign(r.Context(), database.GetCraftRequestForCampaignParams{
		ID: chi.URLParam(r, "id"), CampaignID: campaignID,
	})
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if req.Status != "pending" {
		redirectErr(w, r, "/admin/requests?error=That+request+was+already+decided")
		return
	}
	note := strings.TrimSpace(r.FormValue("decision_note"))
	decision := r.FormValue("decision")
	if decision == "reject" {
		if err := cfg.Q.DecideCraftRequest(r.Context(), database.DecideCraftRequestParams{
			Status: "rejected", DecisionNote: nullString(strPtrOrNil(note)),
			DecidedBy: nullString(&u.ID), DecidedAt: sql.NullString{String: now(), Valid: true}, ID: req.ID,
		}); err != nil {
			redirectErr(w, r, "/admin/requests?error="+urlMsg(err.Error()))
			return
		}
		http.Redirect(w, r, "/admin/requests?rejected=1", http.StatusSeeOther)
		return
	}
	if decision != "approve" {
		redirectErr(w, r, "/admin/requests?error=Unknown+decision")
		return
	}
	cfg.approveCraftRequest(w, r, campaignID, u, req, note)
}

func (cfg *apiConfig) approveCraftRequest(w http.ResponseWriter, r *http.Request, campaignID string, u sessionUser, req database.CraftRequest, note string) {
	tx, err := cfg.DB.BeginTx(r.Context(), nil)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := database.For(tx)

	req, err = q.GetCraftRequestForCampaign(r.Context(), database.GetCraftRequestForCampaignParams{
		ID: req.ID, CampaignID: campaignID,
	})
	if err != nil || req.Status != "pending" {
		redirectErr(w, r, "/admin/requests?error=That+request+was+already+decided")
		return
	}
	units, err := cfg.loadCampaignUnits(r.Context(), q, campaignID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	reserved, err := cfg.pendingReservations(r.Context(), q, campaignID, units, req.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	inputs, err := cfg.requestLineInputs(r.Context(), q, req.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	lines := cfg.planCartLines(unitsWithReservations(units, reserved), inputs)
	for _, line := range lines {
		if line.Item == nil || !line.Plan.Valid {
			name := "a request line"
			if line.Item != nil {
				name = line.Item.Name
			}
			redirectErr(w, r, "/admin/requests?error="+urlMsg("Cannot approve "+name+": "+line.Plan.Error+" — reject the request or add materials."))
			return
		}
	}
	if err := cfg.applyCraftLines(r.Context(), q, campaignID, req.RequesterID, u.ID, sql.NullString{String: req.ID, Valid: true}, units, lines); err != nil {
		redirectErr(w, r, "/admin/requests?error="+urlMsg(err.Error()))
		return
	}
	if err := q.DecideCraftRequest(r.Context(), database.DecideCraftRequestParams{
		Status: "approved", DecisionNote: nullString(strPtrOrNil(note)),
		DecidedBy: nullString(&u.ID), DecidedAt: sql.NullString{String: now(), Valid: true}, ID: req.ID,
	}); err != nil {
		redirectErr(w, r, "/admin/requests?error="+urlMsg(err.Error()))
		return
	}
	if err := tx.Commit(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/admin/requests?approved=1", http.StatusSeeOther)
}
