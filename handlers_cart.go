package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/go-chi/chi"
	"github.com/google/uuid"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
	"github.com/Nico-DM/craftingo/internal/database"
)

type cartLineView struct {
	ID              string
	ItemKey         string
	Item            *catalog.Item
	Plan            crafting.Plan
	PreferredTrait  string
	TiedTraits      []string
	Selection       crafting.Selection
	CustomSelection bool
	Candidates      []materialChoice
	Picker          materialPickerView
}

// cartLineInput is the stored part of a cart or request line: which item (or
// generated combo key) is being made, which tied trait the crafter kept, and
// which inventory stacks they chose to consume.
type cartLineInput struct {
	ID             string
	ItemID         string
	PreferredTrait string
	Selection      crafting.Selection
}

// resolveCartItem accepts a catalog id, or "archetypeID:baseID" for a generated
// combo that is not itself stored in the catalog. A bare archetype id is not a
// craftable item: it has no chosen base, so it is rejected here.
func (cfg *apiConfig) resolveCartItem(key string) (*catalog.Item, bool) {
	if it, ok := cfg.Store.Item(key); ok {
		if it.Archetype != nil {
			return nil, false
		}
		return it, true
	}
	parts := strings.SplitN(key, ":", 2)
	if len(parts) != 2 {
		return nil, false
	}
	arch, ok := cfg.Store.Item(parts[0])
	if !ok || arch.Archetype == nil {
		return nil, false
	}
	base, ok := cfg.Store.Item(parts[1])
	if !ok {
		return nil, false
	}
	return composeCombo(arch, base), true
}

func (cfg *apiConfig) cartLineInputs(ctx context.Context, q *database.Queries, ownerID string) ([]cartLineInput, error) {
	rows, err := q.ListCartLines(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	inputs := make([]cartLineInput, 0, len(rows))
	for _, row := range rows {
		sel, err := decodeSelection(row.Selection)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, cartLineInput{
			ID: row.ID, ItemID: row.ItemID, PreferredTrait: row.PreferredTrait, Selection: sel,
		})
	}
	return inputs, nil
}

func (cfg *apiConfig) requestLineInputs(ctx context.Context, q *database.Queries, requestID string) ([]cartLineInput, error) {
	rows, err := q.ListCraftRequestLines(ctx, requestID)
	if err != nil {
		return nil, err
	}
	inputs := make([]cartLineInput, 0, len(rows))
	for _, row := range rows {
		sel, err := decodeSelection(row.Selection)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, cartLineInput{
			ID: row.ID, ItemID: row.ItemID, PreferredTrait: row.PreferredTrait, Selection: sel,
		})
	}
	return inputs, nil
}

// planCartLines replays lines in order. Each line's output is appended to the
// working set so later lines can use it, while the units it consumed disappear
// from that working set.
func (cfg *apiConfig) planCartLines(units []crafting.Unit, inputs []cartLineInput) []cartLineView {
	calc := &crafting.Calculator{Store: cfg.Store}
	working := units
	lines := make([]cartLineView, 0, len(inputs))
	for _, in := range inputs {
		line := cartLineView{
			ID: in.ID, ItemKey: in.ItemID, PreferredTrait: in.PreferredTrait,
			Selection: in.Selection,
		}
		it, ok := cfg.resolveCartItem(in.ItemID)
		if !ok {
			if arch, found := cfg.Store.Item(in.ItemID); found && arch.Archetype != nil {
				line.Plan.Error = "This generated item has no chosen base. Remove it and generate it again."
			} else {
				line.Plan.Error = "This catalog item no longer exists."
			}
			lines = append(lines, line)
			continue
		}
		line.Item = it
		autoPlan := calc.PlanWithTrait(it, working, in.PreferredTrait)
		line.Plan = calc.PlanWithSelection(it, working, in.Selection, in.PreferredTrait)
		// Accepted proposals are stored as explicit selections so the exact
		// materials stay reserved. Treat them as proposed (not custom) while
		// they still match an automatic proposal.
		line.CustomSelection = len(in.Selection) > 0 &&
			!selectionMatchesProposal(calc, it, working, in.Selection, in.PreferredTrait)
		line.Candidates = materialChoices(it, working, in.Selection, autoPlan)
		line.Picker = materialPickerView{
			DOMID:               "cart-" + line.ID,
			Action:              "/cart/" + url.PathEscape(line.ID) + "/selection",
			ProposalSubmitLabel: "Use proposed selection",
			ManualSubmitLabel:   "Save manual selection",
			Proposal:            autoPlan,
			ManualPlan:          line.Plan,
			HasSelection:        len(in.Selection) > 0,
			HasProposalValues:   hasProposalValues(line.Candidates),
			Candidates:          line.Candidates,
		}
		line.TiedTraits = tiedTraits(line.Plan.TraitTotals)
		if line.Plan.Valid {
			working = crafting.ApplyPlan(working, line.Plan)
			out := line.Plan.Output
			out.ID = virtualUnitID(line.ID)
			working = append(working, out)
		}
		lines = append(lines, line)
	}
	return lines
}

// cartState returns the full campaign inventory, the quantities reserved by
// pending requests, and the viewer's cart planned against what is still
// available.
func (cfg *apiConfig) cartState(r *http.Request) ([]crafting.Unit, map[string]int, []cartLineView, error) {
	campaignID, err := cfg.currentCampaignID(r)
	if err != nil || campaignID == "" {
		return nil, nil, nil, err
	}
	units, err := cfg.loadCampaignUnits(r.Context(), cfg.Q, campaignID)
	if err != nil {
		return nil, nil, nil, err
	}
	reserved, err := cfg.pendingReservations(r.Context(), cfg.Q, campaignID, units, "")
	if err != nil {
		return nil, nil, nil, err
	}
	u, _ := currentUser(r)
	inputs, err := cfg.cartLineInputs(r.Context(), cfg.Q, u.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	lines := cfg.planCartLines(unitsWithReservations(units, reserved), inputs)
	return units, reserved, lines, nil
}

// cartWorkingUnits is the campaign inventory minus pending holds with the
// viewer's cart lines applied, so recipe pages plan the next cart line against
// the same working set as handleCartAdd. Earlier cart outputs can feed it.
func (cfg *apiConfig) cartWorkingUnits(r *http.Request) ([]crafting.Unit, error) {
	units, reserved, lines, err := cfg.cartState(r)
	if err != nil {
		return nil, err
	}
	if units == nil {
		return nil, nil
	}
	return applyCartLines(unitsWithReservations(units, reserved), lines), nil
}

// pendingReservations replays every pending request in submission order against
// the inventory and reports the real inventory units each one holds. The
// excluded request (the one being approved or displayed) still blocks later
// requests, but its own materials are not counted as reserved.
func (cfg *apiConfig) pendingReservations(ctx context.Context, q *database.Queries, campaignID string, units []crafting.Unit, excludeRequestID string) (map[string]int, error) {
	reqs, err := q.ListPendingCraftRequests(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	reserved := make(map[string]int)
	working := units
	for _, req := range reqs {
		inputs, err := cfg.requestLineInputs(ctx, q, req.ID)
		if err != nil {
			return nil, err
		}
		lines := cfg.planCartLines(working, inputs)
		for _, line := range lines {
			if !line.Plan.Valid {
				continue
			}
			if req.ID != excludeRequestID {
				for _, a := range line.Plan.Consumed {
					if strings.HasPrefix(a.UnitID, "cart:") {
						continue
					}
					reserved[a.UnitID] += a.Quantity
				}
			}
			working = crafting.ApplyPlan(working, line.Plan)
			out := line.Plan.Output
			out.ID = virtualUnitID(line.ID)
			working = append(working, out)
		}
	}
	return reserved, nil
}

// unitsWithReservations returns a copy of units with pending reservations
// removed. Stacks fully held by a pending request disappear.
func unitsWithReservations(units []crafting.Unit, reserved map[string]int) []crafting.Unit {
	out := make([]crafting.Unit, 0, len(units))
	for _, u := range units {
		if held := reserved[u.ID]; held > 0 {
			u.Quantity -= held
			if u.Quantity <= 0 {
				continue
			}
		}
		out = append(out, u)
	}
	return out
}

func virtualUnitID(lineID string) string { return "cart:" + lineID }

// tiedTraits lists the traits sharing the highest total. When more than one
// trait ties, the crafter picks which one the finished item keeps.
func tiedTraits(totals map[string]int) []string {
	best := 0
	for trait, total := range totals {
		if trait != "" && total > best {
			best = total
		}
	}
	var out []string
	for trait, total := range totals {
		if trait != "" && total == best {
			out = append(out, trait)
		}
	}
	if len(out) < 2 {
		return nil
	}
	sort.Strings(out)
	return out
}

// applyCartLines removes consumed units from an inventory snapshot and appends
// the virtual outputs of valid cart lines, in order.
func applyCartLines(units []crafting.Unit, lines []cartLineView) []crafting.Unit {
	working := units
	for _, line := range lines {
		if !line.Plan.Valid {
			continue
		}
		working = crafting.ApplyPlan(working, line.Plan)
		out := line.Plan.Output
		out.ID = virtualUnitID(line.ID)
		working = append(working, out)
	}
	return working
}

func (cfg *apiConfig) handleCartAdd(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	itemID := strings.TrimSpace(r.FormValue("item_id"))
	if arch, ok := cfg.Store.Item(itemID); ok && arch.Archetype != nil {
		// A modifier must be generated over a concrete base first.
		redirectErr(w, r, "/generate/"+url.PathEscape(arch.ID))
		return
	}
	vis := cfg.visibilityForRequest(r)
	if parts := strings.SplitN(itemID, ":", 2); len(parts) == 2 {
		arch, archOK := cfg.Store.Item(parts[0])
		base, baseOK := cfg.Store.Item(parts[1])
		if !archOK || !baseOK || !vis.visible(arch) || !vis.visible(base) {
			redirectErr(w, r, "/inventory?error=That+item+is+hidden")
			return
		}
	}
	it, ok := cfg.resolveCartItem(itemID)
	if !ok || it.Recipe == nil || it.Recipe.Kind != "groups" {
		redirectErr(w, r, "/inventory?error=That+item+cannot+be+crafted")
		return
	}
	if !vis.visible(it) {
		redirectErr(w, r, "/inventory?error=That+item+is+hidden")
		return
	}
	units, reserved, lines, err := cfg.cartState(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if units == nil {
		redirectErr(w, r, "/inventory?error=You+are+not+in+a+campaign+yet")
		return
	}
	// Rebuild the working set with every existing line applied, then check the
	// new line against what is left.
	calc := vis.calculator(cfg.Store)
	working := applyCartLines(unitsWithReservations(units, reserved), lines)
	// An absent, reset or all-zero manual selection means "use the automatic
	// proposal", so the primary action works without editing quantities first.
	useProposal := r.FormValue("use") == "proposal" || r.FormValue("auto") != "" || r.FormValue("reset") != ""
	target := normalizeTargetRarity(it, r.FormValue("target_rarity"))
	var plan crafting.Plan
	var storedSelection string
	if !useProposal {
		sel, hasSel, selErr := selectionFromForm(r)
		if selErr != nil {
			redirectErr(w, r, "/inventory?error="+urlMsg(selErr.Error()))
			return
		}
		if hasSel && len(sel) > 0 {
			plan = calc.PlanWithSelection(it, working, sel, "")
			if !plan.Valid {
				redirectErr(w, r, "/inventory?error="+urlMsg("Cannot add "+it.Name+": "+plan.Error))
				return
			}
			storedSelection = encodeSelection(sel)
		} else {
			useProposal = true
		}
	}
	if useProposal {
		autoPlan := calc.PlanWithTargetRarity(it, working, target, "")
		if !autoPlan.Valid || len(autoPlan.Consumed) == 0 {
			msg := autoPlan.Error
			if msg == "" {
				msg = "No materials available."
			}
			redirectErr(w, r, "/inventory?error="+urlMsg("Cannot use proposed selection for "+it.Name+": "+msg))
			return
		}
		sel := selectionFromConsumed(autoPlan.Consumed)
		plan = calc.PlanWithSelection(it, working, sel, "")
		if !plan.Valid {
			redirectErr(w, r, "/inventory?error="+urlMsg("Cannot add "+it.Name+": "+plan.Error))
			return
		}
		storedSelection = encodeSelection(sel)
	}

	u, _ := currentUser(r)
	rows, err := cfg.Q.ListCartLines(r.Context(), u.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := cfg.Q.CreateCartLine(r.Context(), database.CreateCartLineParams{
		ID:             uuid.NewString(),
		OwnerID:        u.ID,
		ItemID:         itemID,
		Position:       int64(len(rows) + 1),
		PreferredTrait: "",
		Selection:      storedSelection,
		CreatedAt:      now(),
	}); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory?cart_added=1#cart", http.StatusSeeOther)
}

// handleCartMove reorders a cart line one step up or down. Order matters:
// earlier outputs can feed later lines, so moving a line re-plans the cart.
func (cfg *apiConfig) handleCartMove(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	u, _ := currentUser(r)
	id := chi.URLParam(r, "id")
	rows, err := cfg.Q.ListCartLines(r.Context(), u.ID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	idx := -1
	for i := range rows {
		if rows[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	swap := idx
	switch r.FormValue("direction") {
	case "up":
		swap = idx - 1
	case "down":
		swap = idx + 1
	default:
		redirectErr(w, r, "/inventory?error=Unknown+move+direction")
		return
	}
	if swap < 0 || swap >= len(rows) {
		http.Redirect(w, r, "/inventory#cart", http.StatusSeeOther)
		return
	}
	rows[idx], rows[swap] = rows[swap], rows[idx]
	tx, err := cfg.DB.BeginTx(r.Context(), nil)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := database.For(tx)
	for i, row := range rows {
		if err := q.SetCartLinePosition(r.Context(), database.SetCartLinePositionParams{
			Position: int64(i + 1), ID: row.ID, OwnerID: u.ID,
		}); err != nil {
			cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory#cart", http.StatusSeeOther)
}

func (cfg *apiConfig) handleCartDelete(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	if err := cfg.Q.DeleteCartLine(r.Context(), database.DeleteCartLineParams{
		ID: chi.URLParam(r, "id"), OwnerID: u.ID,
	}); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory?cart_removed=1#cart", http.StatusSeeOther)
}

// handleCartTrait records the crafter's tie-break choice for a cart line.
func (cfg *apiConfig) handleCartTrait(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	id := chi.URLParam(r, "id")
	trait := strings.TrimSpace(r.FormValue("trait"))

	_, _, lines, err := cfg.cartState(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	var line *cartLineView
	for i := range lines {
		if lines[i].ID == id {
			line = &lines[i]
			break
		}
	}
	if line == nil {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if trait != "" && !containsString(line.TiedTraits, trait) {
		redirectErr(w, r, "/inventory?error="+urlMsg("That trait is not tied for this craft"))
		return
	}
	if err := cfg.Q.SetCartLineTrait(r.Context(), database.SetCartLineTraitParams{
		PreferredTrait: trait, ID: id, OwnerID: u.ID,
	}); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory?cart_updated=1#cart", http.StatusSeeOther)
}

// handleCartSelection saves or clears a cart line's explicit material choice.
// Saving an invalid selection is rejected; resetting removes the override.
func (cfg *apiConfig) handleCartSelection(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	u, _ := currentUser(r)
	id := chi.URLParam(r, "id")
	_, _, lines, err := cfg.cartState(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	var line *cartLineView
	for i := range lines {
		if lines[i].ID == id {
			line = &lines[i]
			break
		}
	}
	if line == nil {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if line.Item == nil {
		redirectErr(w, r, "/inventory?error="+urlMsg("That cart line's item no longer exists"))
		return
	}
	units := make([]crafting.Unit, 0, len(line.Candidates))
	for _, c := range line.Candidates {
		units = append(units, c.Unit)
	}
	calc := cfg.visibilityForRequest(r).calculator(cfg.Store)
	reset := r.FormValue("action") == "auto" || r.FormValue("reset") != ""
	useProposal := r.FormValue("use") == "proposal" || r.FormValue("auto") != ""
	stored := ""
	var plan crafting.Plan
	if reset {
		plan = calc.PlanWithTrait(line.Item, units, line.PreferredTrait)
	} else {
		if !useProposal {
			sel, present, selErr := selectionFromForm(r)
			if selErr != nil {
				redirectErr(w, r, "/inventory?error="+urlMsg(selErr.Error()))
				return
			}
			if present && len(sel) > 0 {
				plan = calc.PlanWithSelection(line.Item, units, sel, line.PreferredTrait)
				if !plan.Valid {
					redirectErr(w, r, "/inventory?error="+urlMsg("Cannot save selection: "+plan.Error))
					return
				}
				stored = encodeSelection(sel)
			} else {
				// All-zero manual submissions use the automatic proposal.
				useProposal = true
			}
		}
		if useProposal {
			target := normalizeTargetRarity(line.Item, r.FormValue("target_rarity"))
			autoPlan := calc.PlanWithTargetRarity(line.Item, units, target, line.PreferredTrait)
			if !autoPlan.Valid || len(autoPlan.Consumed) == 0 {
				msg := autoPlan.Error
				if msg == "" {
					msg = "No materials available."
				}
				redirectErr(w, r, "/inventory?error="+urlMsg("Cannot use proposed selection: "+msg))
				return
			}
			sel := selectionFromConsumed(autoPlan.Consumed)
			plan = calc.PlanWithSelection(line.Item, units, sel, line.PreferredTrait)
			if !plan.Valid {
				redirectErr(w, r, "/inventory?error="+urlMsg("Cannot use proposed selection: "+plan.Error))
				return
			}
			stored = encodeSelection(sel)
		}
	}
	if line.PreferredTrait != "" && (!plan.Valid || !containsString(tiedTraits(plan.TraitTotals), line.PreferredTrait)) {
		if err := cfg.Q.SetCartLineTrait(r.Context(), database.SetCartLineTraitParams{
			PreferredTrait: "", ID: id, OwnerID: u.ID,
		}); err != nil {
			cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if err := cfg.Q.SetCartLineSelection(r.Context(), database.SetCartLineSelectionParams{
		Selection: stored, ID: id, OwnerID: u.ID,
	}); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory?cart_updated=1#cart", http.StatusSeeOther)
}

func (cfg *apiConfig) handleCartClear(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	if err := cfg.Q.ClearCart(r.Context(), u.ID); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory?cart_cleared=1#cart", http.StatusSeeOther)
}

func (cfg *apiConfig) handleCartFinalize(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	campaignID, err := cfg.currentCampaignID(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if campaignID == "" {
		redirectErr(w, r, "/inventory?error=You+are+not+in+a+campaign+yet")
		return
	}
	_, _, lines, err := cfg.cartState(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if len(lines) == 0 {
		redirectErr(w, r, "/inventory?error=Your+crafting+cart+is+empty")
		return
	}
	for _, line := range lines {
		if line.Item == nil || !line.Plan.Valid {
			name := "a cart line"
			if line.Item != nil {
				name = line.Item.Name
			}
			redirectErr(w, r, "/inventory?error="+urlMsg("Cannot craft "+name+": "+line.Plan.Error))
			return
		}
	}
	inputs := make([]cartLineInput, 0, len(lines))
	for _, line := range lines {
		inputs = append(inputs, cartLineInput{
			ID: line.ID, ItemID: line.ItemKey, PreferredTrait: line.PreferredTrait, Selection: line.Selection,
		})
	}

	if isDM(r) {
		cfg.finalizeCartNow(w, r, campaignID, u, inputs)
		return
	}
	cfg.submitCraftRequest(w, r, campaignID, u, inputs)
}

// finalizeCartNow applies a DM's cart immediately against the campaign
// inventory. The DM needs no approval step for their own crafts.
func (cfg *apiConfig) finalizeCartNow(w http.ResponseWriter, r *http.Request, campaignID string, u sessionUser, inputs []cartLineInput) {
	tx, err := cfg.DB.BeginTx(r.Context(), nil)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := database.For(tx)

	units, err := cfg.loadCampaignUnits(r.Context(), q, campaignID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	reserved, err := cfg.pendingReservations(r.Context(), q, campaignID, units, "")
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	lines := cfg.planCartLines(unitsWithReservations(units, reserved), inputs)
	for _, line := range lines {
		if line.Item == nil || !line.Plan.Valid {
			name := "a cart line"
			if line.Item != nil {
				name = line.Item.Name
			}
			redirectErr(w, r, "/inventory?error="+urlMsg("Cannot craft "+name+": "+line.Plan.Error))
			return
		}
	}
	if err := cfg.applyCraftLines(r.Context(), q, campaignID, u.ID, u.ID, sql.NullString{}, units, lines); err != nil {
		redirectErr(w, r, "/inventory?error="+urlMsg(err.Error()))
		return
	}
	if err := q.ClearCart(r.Context(), u.ID); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/inventory?crafted=1", http.StatusSeeOther)
}

// submitCraftRequest stores the cart as a pending request for the DM. The
// request header is inserted before validation so the write locks out another
// player submitting against the same materials at the same time.
func (cfg *apiConfig) submitCraftRequest(w http.ResponseWriter, r *http.Request, campaignID string, u sessionUser, inputs []cartLineInput) {
	note := strings.TrimSpace(r.FormValue("note"))
	tx, err := cfg.DB.BeginTx(r.Context(), nil)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := database.For(tx)

	req, err := q.CreateCraftRequest(r.Context(), database.CreateCraftRequestParams{
		ID:          uuid.NewString(),
		CampaignID:  campaignID,
		RequesterID: u.ID,
		Note:        nullString(strPtrOrNil(note)),
		CreatedAt:   now(),
	})
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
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
	lines := cfg.planCartLines(unitsWithReservations(units, reserved), inputs)
	for _, line := range lines {
		if line.Item == nil || !line.Plan.Valid {
			name := "a cart line"
			if line.Item != nil {
				name = line.Item.Name
			}
			redirectErr(w, r, "/inventory?error="+urlMsg("Cannot request "+name+": "+line.Plan.Error+" (another request may hold the materials)"))
			return
		}
	}
	for i, in := range inputs {
		if _, err := q.CreateCraftRequestLine(r.Context(), database.CreateCraftRequestLineParams{
			ID:             uuid.NewString(),
			RequestID:      req.ID,
			ItemID:         in.ItemID,
			Position:       int64(i + 1),
			PreferredTrait: in.PreferredTrait,
			Selection:      encodeSelection(in.Selection),
			CreatedAt:      now(),
		}); err != nil {
			cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if err := q.ClearCart(r.Context(), u.ID); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	http.Redirect(w, r, "/requests?submitted=1", http.StatusSeeOther)
}

// applyCraftLines consumes the planned real units, inserts the leftover outputs
// and writes one craft log row per line. units is the full inventory snapshot;
// lines were planned against availability, so only consumed amounts are
// subtracted.
func (cfg *apiConfig) applyCraftLines(ctx context.Context, q *database.Queries, campaignID, ownerID, addedBy string, requestID sql.NullString, units []crafting.Unit, lines []cartLineView) error {
	remaining := make(map[string]int, len(units))
	for _, unit := range units {
		remaining[unit.ID] = unit.Quantity
	}
	virtualLeft := make(map[string]int, len(lines))
	for _, line := range lines {
		if line.Plan.Valid {
			virtualLeft[virtualUnitID(line.ID)] = line.Plan.Output.Quantity
		}
	}
	for _, line := range lines {
		for _, a := range line.Plan.Consumed {
			if strings.HasPrefix(a.UnitID, "cart:") {
				virtualLeft[a.UnitID] -= a.Quantity
				continue
			}
			remaining[a.UnitID] -= a.Quantity
		}
	}

	for _, unit := range units {
		left, ok := remaining[unit.ID]
		if !ok || left == unit.Quantity {
			continue
		}
		if left <= 0 {
			if err := q.DeleteInventoryUnit(ctx, database.DeleteInventoryUnitParams{
				ID: unit.ID, CampaignID: campaignID,
			}); err != nil {
				return err
			}
			continue
		}
		if err := q.UpdateInventoryQuantity(ctx, database.UpdateInventoryQuantityParams{
			Quantity: int64(left), UpdatedAt: now(), ID: unit.ID, CampaignID: campaignID,
		}); err != nil {
			return err
		}
	}

	for _, line := range lines {
		out := line.Plan.Output
		left := virtualLeft[virtualUnitID(line.ID)]
		tagJSON, _ := json.Marshal(out.Tags)

		// Only leftovers become an inventory stack; an output consumed by a
		// later line still gets a log row, just without a unit link.
		var unitID sql.NullString
		if left > 0 {
			created, err := q.CreateInventoryUnit(ctx, database.CreateInventoryUnitParams{
				ID:         uuid.NewString(),
				CampaignID: campaignID,
				CreatedBy:  nullString(&addedBy),
				Kind:       "crafted",
				FormKind:   "item",
				FormName:   out.FormName,
				ItemID:     nullString(strPtrOrNil(out.ItemID)),
				Name:       out.Name,
				Rarity:     out.Rarity,
				Trait:      nullString(strPtrOrNil(out.Trait)),
				TraitQty:   int64(out.TraitQty),
				Magic:      boolInt(out.Magic),
				Tags:       string(tagJSON),
				Quantity:   int64(left),
				Note:       nullString(nil),
				CreatedAt:  now(),
				UpdatedAt:  now(),
			})
			if err != nil {
				return err
			}
			unitID = sql.NullString{String: created.ID, Valid: true}
		}

		var recipeJSON sql.NullString
		if line.Item != nil && line.Item.Recipe != nil {
			if raw, err := json.Marshal(line.Item.Recipe); err == nil {
				recipeJSON = sql.NullString{String: string(raw), Valid: true}
			}
		}
		ingredientJSON, _ := json.Marshal(ingredientsFromPlan(line.Plan.Consumed))
		if _, err := q.CreateCraftLog(ctx, database.CreateCraftLogParams{
			ID:              uuid.NewString(),
			CampaignID:      campaignID,
			RequestID:       requestID,
			OwnerID:         ownerID,
			InventoryUnitID: unitID,
			ItemID:          nullString(strPtrOrNil(out.ItemID)),
			Name:            out.Name,
			Quantity:        int64(out.Quantity),
			Rarity:          out.Rarity,
			Trait:           nullString(strPtrOrNil(out.Trait)),
			TraitQty:        int64(out.TraitQty),
			Magic:           boolInt(out.Magic),
			Tags:            string(tagJSON),
			Recipe:          recipeJSON,
			Ingredients:     string(ingredientJSON),
			CreatedAt:       now(),
		}); err != nil {
			return err
		}
	}
	return nil
}
