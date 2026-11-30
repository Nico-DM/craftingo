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
	Tier            int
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
		Tier:            int(row.Tier),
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

// handleAdminCrafts lists every finalized craft for the DM, newest first.
func (cfg *apiConfig) handleAdminCrafts(w http.ResponseWriter, r *http.Request) {
	rows, err := cfg.Q.ListCraftLog(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	users, err := cfg.Q.ListUsers(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	names := make(map[string]string, len(users))
	for _, u := range users {
		names[u.ID] = u.Username
	}
	crafts := make([]craftLogView, 0, len(rows))
	for _, row := range rows {
		crafts = append(crafts, craftLogViewFromRow(row, names[row.OwnerID]))
	}
	cfg.render(w, r, "admin_crafts.html", map[string]any{
		"Title":  "Craft log",
		"Crafts": crafts,
		"Count":  len(crafts),
	})
}
