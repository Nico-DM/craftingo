package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
)

func TestSelectionFromForm(t *testing.T) {
	form := url.Values{
		"sel_unit-a": {"2"},
		"sel_unit-b": {"0"},
		"sel_unit-c": {""},
		"item_id":    {"sword"},
	}
	r := httptest.NewRequest(http.MethodPost, "/cart", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	sel, found, err := selectionFromForm(r)
	if err != nil || !found {
		t.Fatalf("selectionFromForm() found=%v err=%v", found, err)
	}
	if len(sel) != 1 || sel["unit-a"] != 2 {
		t.Fatalf("selection = %+v, want only unit-a=2", sel)
	}
}

func TestSelectionFromFormRejectsBadQuantities(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "non-number", value: "lots", want: "whole numbers"},
		{name: "negative", value: "-1", want: "cannot be negative"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			form := url.Values{"sel_unit-a": {tt.value}}
			r := httptest.NewRequest(http.MethodPost, "/cart", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			_, _, err := selectionFromForm(r)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestSelectionFromFormAbsentIsAutomatic(t *testing.T) {
	form := url.Values{"item_id": {"sword"}}
	r := httptest.NewRequest(http.MethodPost, "/cart", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	sel, found, err := selectionFromForm(r)
	if err != nil || found || sel != nil {
		t.Fatalf("absent selection = %+v found=%v err=%v, want nil/false/nil", sel, found, err)
	}
}

func TestSelectionFromRequestResetClearsSelection(t *testing.T) {
	form := url.Values{"sel_unit-a": {"2"}, "reset": {"1"}}
	r := httptest.NewRequest(http.MethodPost, "/craft/sword", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	sel, errMsg := selectionFromRequest(r)
	if sel != nil || errMsg != "" {
		t.Fatalf("reset selection = %+v err=%q, want automatic", sel, errMsg)
	}
}

func TestSelectionEncodingRoundTrip(t *testing.T) {
	if got := encodeSelection(nil); got != "" {
		t.Fatalf("encodeSelection(nil) = %q, want empty", got)
	}
	if got := encodeSelection(crafting.Selection{}); got != "" {
		t.Fatalf("encodeSelection(empty) = %q, want empty", got)
	}
	raw := encodeSelection(crafting.Selection{"unit-a": 2, "cart:line": 1})
	got, err := decodeSelection(raw)
	if err != nil {
		t.Fatalf("decodeSelection(%q): %v", raw, err)
	}
	if len(got) != 2 || got["unit-a"] != 2 || got["cart:line"] != 1 {
		t.Fatalf("round trip = %+v, want unit-a=2 and cart:line=1", got)
	}
	if sel, err := decodeSelection(""); err != nil || sel != nil {
		t.Fatalf("decodeSelection(empty) = %+v, %v; want nil/nil", sel, err)
	}
}

func TestSelectionFromConsumed(t *testing.T) {
	if got := selectionFromConsumed(nil); got != nil {
		t.Fatalf("selectionFromConsumed(nil) = %+v, want nil", got)
	}
	got := selectionFromConsumed([]crafting.Allocation{
		{UnitID: "a", Quantity: 2},
		{UnitID: "b", Quantity: 1},
	})
	if len(got) != 2 || got["a"] != 2 || got["b"] != 1 {
		t.Fatalf("selectionFromConsumed() = %+v, want a=2 b=1", got)
	}
}

func TestMaterialChoicesStartAtZeroWithAutoAvailable(t *testing.T) {
	item := &catalog.Item{
		ID: "test", Name: "Test",
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Quantity: 2, Options: []catalog.Option{{Forms: []catalog.Form{{Kind: "raw", Name: "Metal"}}}},
		}}},
	}
	units := []crafting.Unit{
		{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Rarity: "Common", Quantity: 5},
		{ID: "wood", Kind: "material", FormKind: "raw", FormName: "Wood", Name: "Wood", Rarity: "Common", Quantity: 5},
	}
	plan := (&crafting.Calculator{}).Plan(item, units)
	choices := materialChoices(item, units, nil, plan)
	if len(choices) != 1 || choices[0].Unit.ID != "metal" || choices[0].Selected != 0 || choices[0].Auto != 2 {
		t.Fatalf("default choices = %+v, want metal selected=0 auto=2", choices)
	}
	choices = materialChoices(item, units, crafting.Selection{"metal": 4}, plan)
	if len(choices) != 1 || choices[0].Selected != 4 || choices[0].Auto != 2 {
		t.Fatalf("explicit choices = %+v, want metal selected=4 auto=2", choices)
	}
}

func TestSelectionFromRequestAllZeroIsExplicitEmptySelection(t *testing.T) {
	form := url.Values{"sel_unit-a": {"0"}, "sel_unit-b": {""}}
	r := httptest.NewRequest(http.MethodPost, "/craft/sword", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	sel, errMsg := selectionFromRequest(r)
	if errMsg != "" {
		t.Fatalf("errMsg = %q, want none", errMsg)
	}
	if sel == nil || len(sel) != 0 {
		t.Fatalf("selection = %+v, want explicit empty (non-nil) map", sel)
	}
}

func TestTargetRarityChoicesAndNormalization(t *testing.T) {
	item := &catalog.Item{
		ID: "test", Name: "Test", Rarity: "Common",
		Recipe: &catalog.Recipe{Kind: "groups", Rarity: "Common"},
	}
	choices := targetRarityChoices(item)
	if len(choices) != 4 || choices[0] != "Uncommon" || choices[len(choices)-1] != "Legendary" {
		t.Fatalf("choices = %v, want Uncommon through Legendary", choices)
	}
	if got := normalizeTargetRarity(item, " rare "); got != "Rare" {
		t.Fatalf("normalize rare = %q, want Rare", got)
	}
	if got := normalizeTargetRarity(item, "Common"); got != "" {
		t.Fatalf("normalize same-as-base = %q, want empty", got)
	}
	if got := normalizeTargetRarity(item, "Mythic"); got != "" {
		t.Fatalf("normalize unknown = %q, want empty", got)
	}
}

func TestHasProposalValues(t *testing.T) {
	if hasProposalValues(nil) {
		t.Fatal("no candidates should have no proposal values")
	}
	if hasProposalValues([]materialChoice{{Selected: 2}}) {
		t.Fatal("only Auto quantities count as proposal values")
	}
	if !hasProposalValues([]materialChoice{{Auto: 1}}) {
		t.Fatal("a positive Auto quantity is a proposal value")
	}
}

func TestSelectionsEqual(t *testing.T) {
	if !selectionsEqual(nil, nil) || !selectionsEqual(crafting.Selection{}, nil) {
		t.Fatal("nil and empty selections should be equal")
	}
	a := crafting.Selection{"a": 2, "b": 1}
	b := crafting.Selection{"a": 2, "b": 1}
	if !selectionsEqual(a, b) {
		t.Fatal("identical selections should be equal")
	}
	if selectionsEqual(a, crafting.Selection{"a": 2}) {
		t.Fatal("different lengths should not be equal")
	}
	if selectionsEqual(a, crafting.Selection{"a": 3, "b": 1}) {
		t.Fatal("different quantities should not be equal")
	}
}

func TestSelectionMatchesProposal(t *testing.T) {
	item := &catalog.Item{
		ID: "test", Name: "Test", Rarity: "Common",
		Recipe: &catalog.Recipe{Kind: "groups", Rarity: "Common", Groups: []catalog.Group{{
			Quantity: 2, TraitMode: "fixed",
			Options: []catalog.Option{{Forms: []catalog.Form{{Kind: "raw", Name: "Metal"}}}},
		}}},
	}
	units := []crafting.Unit{
		{ID: "common", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Common Metal", Rarity: "Common", Quantity: 5},
		{ID: "rare", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Rare Metal", Rarity: "Rare", Quantity: 5},
	}
	calc := &crafting.Calculator{}
	if selectionMatchesProposal(calc, item, units, nil, "") {
		t.Fatal("empty selection should not match a proposal")
	}
	if !selectionMatchesProposal(calc, item, units, crafting.Selection{"common": 2}, "") {
		t.Fatal("default automatic selection should match")
	}
	if !selectionMatchesProposal(calc, item, units, crafting.Selection{"rare": 2}, "") {
		t.Fatal("target-rarity automatic selection should match")
	}
	if selectionMatchesProposal(calc, item, units, crafting.Selection{"common": 1, "rare": 1}, "") {
		t.Fatal("a mixed selection is custom, not an automatic proposal")
	}
}
