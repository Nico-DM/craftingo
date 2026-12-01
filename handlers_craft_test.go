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
