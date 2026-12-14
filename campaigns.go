package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/Nico-DM/craftingo/internal/database"
)

// defaultCampaignName is used when a DM's campaign has to be created on demand.
// Campaigns are one per DM, so there is no separate naming step.
func defaultCampaignName(username string) string {
	name := strings.TrimSpace(username)
	if name == "" {
		return "Campaign"
	}
	return name + "'s campaign"
}

// ensureCampaign returns the DM's campaign, creating it the first time the DM
// touches a campaign-scoped page. Creation is idempotent: a concurrent request
// that loses the unique dm_id race re-reads the winning row.
func (cfg *apiConfig) ensureCampaign(ctx context.Context, dm database.User) (database.Campaign, error) {
	c, err := cfg.Q.GetCampaignByDM(ctx, dm.ID)
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return database.Campaign{}, err
	}
	c, err = cfg.Q.CreateCampaign(ctx, database.CreateCampaignParams{
		ID:        uuid.NewString(),
		DmID:      dm.ID,
		Name:      defaultCampaignName(dm.Username),
		CreatedAt: now(),
		UpdatedAt: now(),
	})
	if err == nil {
		return c, nil
	}
	if existing, getErr := cfg.Q.GetCampaignByDM(ctx, dm.ID); getErr == nil {
		return existing, nil
	}
	return database.Campaign{}, err
}

// campaignFor returns the campaign a viewer acts on. A DM always gets their own
// campaign (created on demand); a player gets the campaign their DM assigned.
// An unassigned player gets an empty id.
func (cfg *apiConfig) campaignFor(ctx context.Context, u sessionUser) (string, error) {
	if u.Role != "dm" {
		return u.CampaignID, nil
	}
	dm, err := cfg.Q.GetUserByID(ctx, u.ID)
	if err != nil {
		return "", err
	}
	c, err := cfg.ensureCampaign(ctx, dm)
	if err != nil {
		return "", err
	}
	return c.ID, nil
}

// currentCampaignID is campaignFor for the request's logged-in user.
func (cfg *apiConfig) currentCampaignID(r *http.Request) (string, error) {
	u, ok := currentUser(r)
	if !ok {
		return "", nil
	}
	return cfg.campaignFor(r.Context(), u)
}

// campaignDM returns the current request's campaign if the viewer is a DM.
func (cfg *apiConfig) campaignDM(r *http.Request) (string, bool) {
	if !isDM(r) {
		return "", false
	}
	id, err := cfg.currentCampaignID(r)
	if err != nil || id == "" {
		return "", false
	}
	return id, true
}

// campaignName returns a display name for a campaign id, or an empty string.
func (cfg *apiConfig) campaignName(ctx context.Context, id string) string {
	if id == "" {
		return ""
	}
	c, err := cfg.Q.GetCampaign(ctx, id)
	if err != nil {
		return ""
	}
	return c.Name
}

// pendingRequestCount is the nav badge: DMs see their campaign queue, players
// see their own pending submissions.
func (cfg *apiConfig) pendingRequestCount(ctx context.Context, u sessionUser) (int64, error) {
	if u.Role != "dm" {
		return cfg.Q.CountPendingCraftRequestsByRequester(ctx, u.ID)
	}
	campaignID, err := cfg.campaignFor(ctx, u)
	if err != nil || campaignID == "" {
		return 0, err
	}
	return cfg.Q.CountPendingCraftRequests(ctx, campaignID)
}
