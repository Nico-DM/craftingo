package main

import (
	"net/url"
	"testing"
)

func TestNormalizeCatalogView(t *testing.T) {
	cases := map[string]string{
		"":        "cards",
		"cards":   "cards",
		"list":    "list",
		" LIST ":  "list",
		"unknown": "cards",
	}
	for in, want := range cases {
		if got := normalizeCatalogView(in); got != want {
			t.Errorf("normalizeCatalogView(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCatalogURLView(t *testing.T) {
	f := listFilter{View: "list", Sort: "name", Dir: "asc"}
	u, err := url.Parse(catalogURL(f, 2))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if got := q.Get("view"); got != "list" {
		t.Errorf("view = %q, want list", got)
	}
	if got := q.Get("sort"); got != "name" {
		t.Errorf("sort = %q, want name", got)
	}
	if got := q.Get("page"); got != "2" {
		t.Errorf("page = %q, want 2", got)
	}

	f.View = "cards"
	u, err = url.Parse(catalogURL(f, 1))
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Query().Get("view"); got != "" {
		t.Errorf("cards view should omit view param, got %q", got)
	}
}

func TestFilterPillsPreserveView(t *testing.T) {
	items := filterTestItems()
	f := listFilter{Category: "Weapon", View: "list"}
	_, pills := buildFilterViews(items, f)
	if len(pills) != 1 {
		t.Fatalf("got %d pills, want 1", len(pills))
	}
	u, err := url.Parse(pills[0].RemoveURL)
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Query().Get("view"); got != "list" {
		t.Errorf("pill RemoveURL lost view: %q", pills[0].RemoveURL)
	}
}
