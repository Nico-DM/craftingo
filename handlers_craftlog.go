package main

import (
	"encoding/json"
	"net/http"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
	"github.com/Nico-DM/craftingo/internal/database"
)

// craftIngredient is one inventory unit consumed by a finalized craft. It is
// stored as a JSON snapshot so the log survives changes to the inventory.
type craftIngredient struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Rarity   string `json:"rarity"`
	Trait    string `json:"trait,omitempty"`
	TraitQty int    `json:"trait_qty,omitempty"`
	Quantity int    `json:"quantity"`
}

// craftLogView is a craft log row prepared for templates.
type craftLogView struct {
	ID              string
	OwnerName       string
	InventoryUnitID string
	ItemID          string
	Name            string
	Quantity        int
	Rarity          string
	Trait           string
	TraitQty        int
	Magic           bool
	Tags            []string
	Recipe          *catalog.Recipe
	Ingredients     []craftIngredient
	CreatedAt       string
}

func craftLogViewFromRow(row database.CraftLog, ownerName string) craftLogView {
	view := craftLogView{
		ID:              row.ID,
		OwnerName:       ownerName,
		InventoryUnitID: row.InventoryUnitID.String,
		ItemID:          row.ItemID.String,
		Name:            row.Name,
		Quantity:        int(row.Quantity),
		Rarity:          row.Rarity,
		Trait:           row.Trait.String,
		TraitQty:        int(row.TraitQty),
		Magic:           row.Magic == 1,
		CreatedAt:       row.CreatedAt,
	}
	_ = json.Unmarshal([]byte(row.Tags), &view.Tags)
	if row.Recipe.Valid {
		var recipe catalog.Recipe
		if err := json.Unmarshal([]byte(row.Recipe.String), &recipe); err == nil {
			view.Recipe = &recipe
		}
	}
	_ = json.Unmarshal([]byte(row.Ingredients), &view.Ingredients)
	return view
}

func ingredientsFromPlan(consumed []crafting.Allocation) []craftIngredient {
	out := make([]craftIngredient, 0, len(consumed))
	for _, a := range consumed {
		out = append(out, craftIngredient{
			Name: a.Name, Kind: a.Kind, Rarity: a.Rarity,
			Trait: a.Trait, TraitQty: a.TraitQty, Quantity: a.Quantity,
		})
	}
	return out
}

// handleAdminCrafts lists every finalized craft in the DM's campaign, newest
// first. A DM never sees another campaign's history.
func (cfg *apiConfig) handleAdminCrafts(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	rows, err := cfg.Q.ListCraftLogByCampaign(r.Context(), campaignID)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	crafts := make([]craftLogView, 0, len(rows))
	names := make(map[string]string)
	for _, row := range rows {
		name, ok := names[row.OwnerID]
		if !ok {
			name = cfg.username(r.Context(), row.OwnerID)
			names[row.OwnerID] = name
		}
		crafts = append(crafts, craftLogViewFromRow(row, name))
	}
	cfg.render(w, r, "admin_crafts.html", map[string]any{
		"Title":    "Craft log",
		"Campaign": cfg.campaignName(r.Context(), campaignID),
		"Crafts":   crafts,
		"Count":    len(crafts),
	})
}
