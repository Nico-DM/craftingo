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

	if len(pills) != 6 {
		t.Fatalf("got %d pills, want 6: %+v", len(pills), pills)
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
	if got := query(weapon).Get("source"); got != "PHB, !TCE" {
		t.Errorf("removing Weapon changes source to %q", got)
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
}
