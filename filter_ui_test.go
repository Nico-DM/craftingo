package main

import (
	"net/url"
	"testing"
)

func TestBuildFilterViewsStates(t *testing.T) {
	items := filterTestItems()
	f := listFilter{
		Q:        "x",
		Category: "weapon, !armor",
		Subtype:  "tattoo, !heavy",
		Rarity:   "rare",
		Source:   "PHB, !TCE",
		Magic:    "magic",
		Sort:     "name",
		Dir:      "desc",
	}
	groups, pills := buildFilterViews(items, f)

	groupByKey := make(map[string]filterGroupView, len(groups))
	for _, g := range groups {
		groupByKey[g.Key] = g
	}
	stateOf := func(group, value string) string {
		for _, opt := range groupByKey[group].Options {
			if opt.Value == value {
				return opt.State
			}
		}
		t.Fatalf("option %q not found in %q", value, group)
		return ""
	}

	checks := []struct{ group, value, want string }{
		{"category", "Weapon", "pos"},
		{"category", "Armor", "neg"},
		{"category", "Wand", "off"},
		{"subtype", "Tattoo", "pos"},
		{"subtype", "Heavy", "neg"},
		{"subtype", "Simple", "off"},
		{"subtype", "Melee", "off"},
		{"rarity", "Rare", "pos"},
		{"rarity", "Common", "off"},
		{"source", "Player's Handbook", "pos"},
		{"source", "Tasha's Cauldron of Everything", "neg"},
		{"source", "Crafting", "off"},
		{"magic", "magic", "pos"},
		{"magic", "mundane", "off"},
	}
	for _, c := range checks {
		if got := stateOf(c.group, c.value); got != c.want {
			t.Errorf("%s/%s state = %q, want %q", c.group, c.value, got, c.want)
		}
	}

	if len(pills) != 8 {
		t.Fatalf("got %d pills, want 8: %+v", len(pills), pills)
	}
	findPill := func(label string, negative bool) filterPillView {
		for _, p := range pills {
			if p.Label == label && p.Negative == negative {
				return p
			}
		}
		t.Fatalf("pill %q (neg=%v) not found in %+v", label, negative, pills)
		return filterPillView{}
	}

	phb := findPill("PHB", false)
	if phb.Title != "Player's Handbook" {
		t.Errorf("PHB title = %q", phb.Title)
	}
	tce := findPill("TCE", true)

	query := func(p filterPillView) url.Values {
		u, err := url.Parse(p.RemoveURL)
		if err != nil {
			t.Fatal(err)
		}
		return u.Query()
	}

	weapon := findPill("Weapon", false)
	if got := query(weapon).Get("category"); got != "!armor" {
		t.Errorf("removing Weapon leaves category = %q, want !armor", got)
	}
	armor := findPill("Armor", true)
	if got := query(armor).Get("category"); got != "weapon" {
		t.Errorf("removing Armor leaves category = %q, want weapon", got)
	}
	tattoo := findPill("Tattoo", false)
	if tattoo.Icon != "" {
		t.Errorf("Tattoo pill icon = %q, want empty", tattoo.Icon)
	}
	if got := query(tattoo).Get("subtype"); got != "!heavy" {
		t.Errorf("removing Tattoo leaves subtype = %q, want !heavy", got)
	}
	heavy := findPill("Heavy", true)
	if got := query(heavy).Get("subtype"); got != "tattoo" {
		t.Errorf("removing Heavy leaves subtype = %q, want tattoo", got)
	}
	if got := query(weapon).Get("source"); got != "PHB, !TCE" {
		t.Errorf("removing Weapon changes source to %q", got)
	}
	if got := query(weapon).Get("subtype"); got != "tattoo, !heavy" {
		t.Errorf("removing Weapon changes subtype to %q", got)
	}
	if got := query(weapon); got.Get("q") != "x" || got.Get("sort") != "name" || got.Get("dir") != "desc" {
		t.Errorf("removing Weapon loses q/sort/dir: %v", got)
	}
	if got := query(phb).Get("source"); got != "!TCE" {
		t.Errorf("removing PHB leaves source = %q, want !TCE", got)
	}
	if got := query(tce).Get("source"); got != "PHB" {
		t.Errorf("removing TCE leaves source = %q, want PHB", got)
	}
	magic := findPill("Magic", false)
	if got := query(magic).Get("magic"); got != "" {
		t.Errorf("removing magic leaves magic = %q, want empty", got)
	}
	if got := query(magic).Get("category"); got != "weapon, !armor" {
		t.Errorf("removing magic changes category to %q", got)
	}

	subtypeGroup := groupByKey["subtype"]
	sections := map[string][]string{}
	for _, section := range subtypeGroup.Sections {
		for _, opt := range section.Options {
			sections[section.Label] = append(sections[section.Label], opt.Value)
		}
	}
	if got := sections["Weapon"]; len(got) != 2 || got[0] != "Melee" || got[1] != "Simple" {
		t.Errorf("weapon subtype section = %v, want [Melee Simple]", got)
	}
	if got := sections["Armor"]; len(got) != 1 || got[0] != "Heavy" {
		t.Errorf("armor subtype section = %v, want [Heavy]", got)
	}
	if got := sections["Wondrous Item"]; len(got) != 1 || got[0] != "Tattoo" {
		t.Errorf("wondrous subtype section = %v, want [Tattoo]", got)
	}
}

func TestWeaponSubtypesSplitIntoTraits(t *testing.T) {
	items := filterTestItems()
	f := listFilter{Subtype: "Simple"}
	_, pills := buildFilterViews(items, f)
	if len(pills) != 1 || pills[0].Label != "Simple" {
		t.Fatalf("simple subtype pill = %+v, want one Simple pill", pills)
	}
	groups, _ := buildFilterViews(items, listFilter{})
	for _, g := range groups {
		if g.Key != "subtype" {
			continue
		}
		for _, opt := range g.Options {
			if opt.Value == "Simple Melee" || opt.Value == "Martial Melee" {
				t.Errorf("combined weapon subtype option still shown: %q", opt.Value)
			}
		}
	}
}

func TestTraitAndMaterialFilterViews(t *testing.T) {
	items := recipeTestItems()
	f := listFilter{Trait: "fiery, !cold", Material: "metal"}
	groups, pills := buildFilterViews(items, f)
	byKey := map[string]filterGroupView{}
	for _, g := range groups {
		byKey[g.Key] = g
	}
	option := func(group, value string) filterOptionView {
		for _, opt := range byKey[group].Options {
			if opt.Value == value {
				return opt
			}
		}
		t.Fatalf("option %q not found in %q", value, group)
		return filterOptionView{}
	}

	fiery := option("trait", "Fiery")
	if fiery.State != "pos" || fiery.Icon == "" || fiery.Count != 1 {
		t.Errorf("Fiery option = %+v, want pos icon count 1", fiery)
	}
	cold := option("trait", "Cold")
	if cold.State != "neg" || cold.Icon == "" {
		t.Errorf("Cold option = %+v, want neg with icon", cold)
	}
	metal := option("material", "Metal")
	if metal.State != "pos" || metal.Icon == "" || metal.Count != 1 {
		t.Errorf("Metal option = %+v, want pos icon count 1", metal)
	}
	wood := option("material", "Wood")
	if wood.State != "off" || wood.Icon == "" || wood.Count != 0 {
		t.Errorf("Wood option = %+v, want off icon count 0", wood)
	}

	if len(pills) != 3 {
		t.Fatalf("got %d pills, want 3: %+v", len(pills), pills)
	}
	var sawFiery, sawCold, sawMetal bool
	for _, p := range pills {
		switch p.Label {
		case "Fiery":
			sawFiery = p.Icon != "" && !p.Negative
		case "Cold":
			sawCold = p.Icon != "" && p.Negative
		case "Metal":
			sawMetal = p.Icon != "" && !p.Negative
		}
	}
	if !sawFiery || !sawCold || !sawMetal {
		t.Errorf("missing trait/material pills: %+v", pills)
	}
}
