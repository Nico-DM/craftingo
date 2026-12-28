package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestInventoryAddFormFromQuery(t *testing.T) {
	empty := inventoryAddFormFromQuery(url.Values{})
	if empty.Quantity != "1" || empty.TraitQty != "0" {
		t.Fatalf("defaults = %+v, want quantity 1 and trait qty 0", empty)
	}

	form := inventoryAddFormFromQuery(url.Values{
		"add_kind":      {"crafted"},
		"add_name":      {"Fiery Staff"},
		"add_rarity":    {"Rare"},
		"add_trait":     {"Fiery"},
		"add_trait_qty": {"3"},
		"add_tags":      {"Wood, Arcane"},
		"add_quantity":  {"2"},
		"add_note":      {"found in the tower"},
	})
	if form.Kind != "crafted" || form.Name != "Fiery Staff" || form.Rarity != "Rare" ||
		form.Trait != "Fiery" || form.TraitQty != "3" || form.Tags != "Wood, Arcane" ||
		form.Quantity != "2" || form.Note != "found in the tower" {
		t.Fatalf("unexpected preserved form: %+v", form)
	}
}

func TestRedirectInventoryAddErrorPreservesValues(t *testing.T) {
	values := url.Values{
		"kind":      {"crafted"},
		"name":      {"Staff"},
		"rarity":    {"Rare"},
		"trait":     {"Fiery"},
		"trait_qty": {"3"},
		"tags":      {"Wood, Arcane"},
		"quantity":  {"2"},
		"note":      {"found in the tower"},
	}
	req := httptest.NewRequest(http.MethodPost, "/inventory/units", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	redirectInventoryAddError(rec, req, "Give the crafted item a name.")

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	location, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse Location: %v", err)
	}
	q := location.Query()
	if q.Get("error") != "Give the crafted item a name." {
		t.Fatalf("error = %q", q.Get("error"))
	}
	if q.Get("add_kind") != "crafted" || q.Get("add_name") != "Staff" ||
		q.Get("add_rarity") != "Rare" || q.Get("add_trait") != "Fiery" ||
		q.Get("add_trait_qty") != "3" || q.Get("add_tags") != "Wood, Arcane" ||
		q.Get("add_quantity") != "2" || q.Get("add_note") != "found in the tower" {
		t.Fatalf("preserved query = %v", q)
	}
}

func TestNormalizeTagsIgnoresOrder(t *testing.T) {
	a := normalizeTags(splitTags("Metal, Dragon"))
	b := normalizeTags(splitTags("Dragon, Metal"))
	if !tagsEqual(a, b) {
		t.Fatalf("tags should match regardless of order: %v vs %v", a, b)
	}
}
