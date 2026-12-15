package main

import (
	"context"
	"net/http"
	"sort"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
)

// isDM reports whether the current request belongs to a dungeon master, who
// can see hidden catalog items and edit their visibility.
func isDM(r *http.Request) bool {
	u, ok := currentUser(r)
	return ok && u.Role == "dm"
}

// catalogVisibility resolves which catalog items a request may see. A request
// without a campaign (anonymous users and unassigned players) sees nothing, a
// DM sees the whole catalog, and a player sees their campaign's effective
// visibility. Effective visibility is a per-campaign override when one exists,
// otherwise the dataset default in Item.Visible.
type catalogVisibility struct {
	campaignID string
	loaded     bool
	all        bool
	overrides  map[string]bool
	err        error
}

func (v catalogVisibility) visible(it *catalog.Item) bool {
	if !v.loaded || v.err != nil || it == nil {
		return false
	}
	if v.all {
		return true
	}
	if allowed, ok := v.overrides[it.ID]; ok {
		return allowed
	}
	return it.Visible
}

func (v catalogVisibility) filter(items []catalog.Item) []catalog.Item {
	out := make([]catalog.Item, 0, len(items))
	for i := range items {
		if v.visible(&items[i]) {
			out = append(out, items[i])
		}
	}
	return out
}

func (v catalogVisibility) filterPtrs(items []*catalog.Item) []*catalog.Item {
	out := make([]*catalog.Item, 0, len(items))
	for _, it := range items {
		if v.visible(it) {
			out = append(out, it)
		}
	}
	return out
}

func (v catalogVisibility) calculator(store *catalog.Store) *crafting.Calculator {
	return &crafting.Calculator{
		Store:       store,
		VisibleOnly: !v.all,
		Visibility:  v.overrides,
	}
}

// campaignVisibility loads a campaign's visibility overrides, keyed by item id.
func (cfg *apiConfig) campaignVisibility(ctx context.Context, campaignID string) (map[string]bool, error) {
	if campaignID == "" {
		return nil, nil
	}
	rows, err := cfg.Q.ListItemVisibility(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(rows))
	for _, row := range rows {
		out[row.ItemID] = row.Visible == 1
	}
	return out, nil
}

// visibilityForRequest returns the catalog visibility for the logged-in viewer.
// The zero value denies the catalog, which is what anonymous users and players
// without a campaign get.
func (cfg *apiConfig) visibilityForRequest(r *http.Request) catalogVisibility {
	u, ok := currentUser(r)
	if !ok {
		return catalogVisibility{}
	}
	campaignID, err := cfg.currentCampaignID(r)
	if err != nil {
		return catalogVisibility{err: err}
	}
	if campaignID == "" {
		return catalogVisibility{}
	}
	if u.Role == "dm" {
		return catalogVisibility{campaignID: campaignID, loaded: true, all: true}
	}
	overrides, err := cfg.campaignVisibility(r.Context(), campaignID)
	if err != nil {
		return catalogVisibility{campaignID: campaignID, err: err}
	}
	return catalogVisibility{campaignID: campaignID, loaded: true, overrides: overrides}
}

// catalogNotice explains an empty catalog to anonymous users and players who
// have not joined a campaign yet.
func catalogNotice(r *http.Request) string {
	u, ok := currentUser(r)
	if !ok {
		return "Sign in and join a campaign to browse the catalog."
	}
	if u.Role != "dm" && u.CampaignID == "" {
		return "Ask your dungeon master to add you to a campaign to browse the catalog."
	}
	return ""
}

// effectiveItemVisible resolves one item's visibility for campaign admin pages.
func effectiveItemVisible(it *catalog.Item, overrides map[string]bool) bool {
	if allowed, ok := overrides[it.ID]; ok {
		return allowed
	}
	return it.Visible
}

func distinctItemValues(items []catalog.Item, value func(catalog.Item) string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, it := range items {
		v := value(it)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func catalogRarities(items []catalog.Item) []string {
	out := distinctItemValues(items, func(it catalog.Item) string { return it.Rarity })
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := catalog.RarityRank(out[i]), catalog.RarityRank(out[j])
		if ri == 0 {
			ri = 6
		}
		if rj == 0 {
			rj = 6
		}
		return ri < rj
	})
	return out
}
