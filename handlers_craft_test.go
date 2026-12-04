package main

import (
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

func strptr(s string) *string { return &s }

func TestFilterBaseCandidatesUsesGroups(t *testing.T) {
	arch := &catalog.Item{
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Quantity: 1,
			Options: []catalog.Option{{
				Forms:     []catalog.Form{{Kind: "generic", Name: "Weapon"}},
				GroupsAll: []string{"Sword"},
			}},
		}}},
	}
	bases := []catalog.Item{
		{ID: "longsword", Name: "Longsword", Category: "Weapon", Groups: strptr("Melee, Cleaver, Sword")},
		{ID: "greataxe", Name: "Greataxe", Category: "Weapon", Groups: strptr("Melee, Cleaver, Axe")},
	}
	got := filterBaseCandidates(arch, bases)
	if len(got) != 1 || got[0].ID != "longsword" {
		t.Fatalf("filterBaseCandidates() = %+v, want only longsword", got)
	}
}

func TestFilterBaseCandidatesWithoutGroupRequirements(t *testing.T) {
	arch := &catalog.Item{
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Quantity: 1,
			Options: []catalog.Option{{
				Forms: []catalog.Form{{Kind: "generic", Name: "Weapon"}},
			}},
		}}},
	}
	bases := []catalog.Item{
		{ID: "longsword", Name: "Longsword", Category: "Weapon"},
		{ID: "greataxe", Name: "Greataxe", Category: "Weapon"},
	}
	if got := filterBaseCandidates(arch, bases); len(got) != 2 {
		t.Fatalf("filterBaseCandidates() = %+v, want both weapons", got)
	}
}

func TestComboNameDefaultsToModifierFirst(t *testing.T) {
	arch := &catalog.Item{Name: "Flame Tongue", Archetype: &catalog.Archetype{Kind: "modifier"}}
	base := &catalog.Item{Name: "Rapier"}
	if got := comboName(arch, base); got != "Flame Tongue Rapier" {
		t.Fatalf("comboName() = %q, want %q", got, "Flame Tongue Rapier")
	}
}

func TestComboNameUsesBaseFirstPattern(t *testing.T) {
	arch := &catalog.Item{
		Name: "Barding",
		Archetype: &catalog.Archetype{
			Kind:        "modifier",
			Base:        catalog.BaseSelector{Kind: "category", Name: "Armor"},
			NamePattern: "{base_short} {name}",
		},
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Quantity: 4,
			Options: []catalog.Option{{
				Forms: []catalog.Form{{Kind: "generic", Name: "Armor"}},
			}},
		}}},
	}
	base := &catalog.Item{ID: "leather-armor", Name: "Leather Armor", Category: "Armor"}
	combo := composeCombo(arch, base)
	if combo.Name != "Leather Barding" {
		t.Fatalf("composeCombo().Name = %q, want %q", combo.Name, "Leather Barding")
	}
	form := combo.Recipe.Groups[0].Options[0].Forms[0]
	if combo.Recipe.Groups[0].Quantity != 4 || form.Kind != "item" || form.ID != base.ID {
		t.Fatalf("composed recipe = %+v, want 4x %s", combo.Recipe.Groups[0], base.Name)
	}
}
