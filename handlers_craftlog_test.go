package main

import (
	"database/sql"
	"testing"

	"github.com/Nico-DM/craftingo/internal/crafting"
	"github.com/Nico-DM/craftingo/internal/database"
)

func TestCraftLogViewFromRow(t *testing.T) {
	row := database.CraftLog{
		ID:              "log-1",
		OwnerID:         "user-1",
		InventoryUnitID: sql.NullString{String: "unit-1", Valid: true},
		ItemID:          sql.NullString{String: "abacus", Valid: true},
		Name:            "Abacus",
		Quantity:        2,
		Rarity:          "Common",
		Trait:           sql.NullString{String: "Vital", Valid: true},
		TraitQty:        3,
		Tier:            1,
		Magic:           1,
		Tags:            `["Wood"]`,
		Recipe:          sql.NullString{String: `{"kind":"groups","groups":[]}`, Valid: true},
		Ingredients:     `[{"name":"Wood","kind":"material","rarity":"Common","quantity":2}]`,
		CreatedAt:       "2026-01-01T00:00:00Z",
	}

	view := craftLogViewFromRow(row, "dm")
	if view.OwnerName != "dm" || view.Name != "Abacus" || view.Quantity != 2 {
		t.Fatalf("unexpected view: %+v", view)
	}
	if view.Recipe == nil || view.Recipe.Kind != "groups" {
		t.Fatalf("recipe was not decoded: %+v", view.Recipe)
	}
	if len(view.Tags) != 1 || view.Tags[0] != "Wood" {
		t.Fatalf("tags were not decoded: %v", view.Tags)
	}
	if len(view.Ingredients) != 1 || view.Ingredients[0].Quantity != 2 {
		t.Fatalf("ingredients were not decoded: %+v", view.Ingredients)
	}
	if !view.Magic {
		t.Fatal("magic flag was not set")
	}
}

func TestIngredientsFromPlan(t *testing.T) {
	got := ingredientsFromPlan([]crafting.Allocation{
		{Name: "Wood", Kind: "material", Rarity: "Common", Quantity: 2},
		{Name: "Metal", Kind: "material", Rarity: "Common", Quantity: 1},
	})
	if len(got) != 2 || got[0].Name != "Wood" || got[1].Quantity != 1 {
		t.Fatalf("unexpected ingredients: %+v", got)
	}
}
