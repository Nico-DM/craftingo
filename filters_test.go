package main

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

func filterTestItems() []catalog.Item {
	return []catalog.Item{
		{Name: "Mundane Blade", Category: "Weapon", Rarity: "Common", Source: "Player's Handbook"},
		{Name: "Rare Wand", Category: "Wand", Rarity: "Rare", Source: "Dungeon Master's Guide", Magic: true},
		{Name: "Uncommon Ring", Category: "Ring", Rarity: "Uncommon", Source: "Xanathar's Guide to Everything", Magic: true},
		{Name: "Very Rare Armor", Category: "Armor", Rarity: "Very Rare", Source: "Tasha's Cauldron of Everything", Magic: true},
		{Name: "Legendary Gear", Category: "Wondrous Item", Rarity: "Legendary", Source: "Fizban's Treasury of Dragons", Magic: true},
		{Name: "Crafted Thing", Category: "Gear", Rarity: "Uncommon", Source: "Crafting"},
	}
}

func filterNames(items []catalog.Item, f listFilter) []string {
	match := compileListFilter(f)
	var out []string
	for _, it := range items {
		if match.matches(it) {
			out = append(out, it.Name)
		}
	}
	return out
}

func TestFilterExpressions(t *testing.T) {
	items := filterTestItems()
	tests := []struct {
		name   string
		filter listFilter
		want   []string
	}{
		{
			name:   "legacy single category",
			filter: listFilter{Category: "Weapon"},
			want:   []string{"Mundane Blade"},
		},
		{
			name:   "legacy magic yes and no",
			filter: listFilter{Magic: "yes"},
			want:   []string{"Rare Wand", "Uncommon Ring", "Very Rare Armor", "Legendary Gear"},
		},
		{
			name:   "legacy magic no",
			filter: listFilter{Magic: "no"},
			want:   []string{"Mundane Blade", "Crafted Thing"},
		},
		{
			name:   "rarities joined by or",
			filter: listFilter{Rarity: "uncommon or rare or very rare"},
			want:   []string{"Rare Wand", "Uncommon Ring", "Very Rare Armor", "Crafted Thing"},
		},
		{
			name:   "values joined by comma",
			filter: listFilter{Category: "Weapon, Armor"},
			want:   []string{"Mundane Blade", "Very Rare Armor"},
		},
		{
			name:   "sources negated with not nor",
			filter: listFilter{Source: "not PHB nor TCE"},
			want:   []string{"Rare Wand", "Uncommon Ring", "Legendary Gear", "Crafted Thing"},
		},
		{
			name:   "sources negated with punctuation",
			filter: listFilter{Source: "!PHB, -TCE"},
			want:   []string{"Rare Wand", "Uncommon Ring", "Legendary Gear", "Crafted Thing"},
		},
		{
			name:   "shared user example",
			filter: listFilter{Magic: "magic", Rarity: "uncommon or rare or very rare", Source: "not PHB nor TCE", Category: "any category"},
			want:   []string{"Rare Wand", "Uncommon Ring"},
		},
		{
			name:   "any clears include",
			filter: listFilter{Category: "any"},
			want: []string{
				"Mundane Blade", "Rare Wand", "Uncommon Ring", "Very Rare Armor",
				"Legendary Gear", "Crafted Thing",
			},
		},
		{
			name:   "magic negation",
			filter: listFilter{Magic: "not magic"},
			want:   []string{"Mundane Blade", "Crafted Thing"},
		},
		{
			name:   "magic includes both",
			filter: listFilter{Magic: "magic, mundane"},
			want: []string{
				"Mundane Blade", "Rare Wand", "Uncommon Ring", "Very Rare Armor",
				"Legendary Gear", "Crafted Thing",
			},
		},
		{
			name:   "source ignores apostrophes and case",
			filter: listFilter{Source: "players handbook"},
			want:   []string{"Mundane Blade"},
		},
		{
			name:   "source full name exclusion",
			filter: listFilter{Source: "not Player's Handbook"},
			want:   []string{"Rare Wand", "Uncommon Ring", "Very Rare Armor", "Legendary Gear", "Crafted Thing"},
		},
		{
			name:   "category is case insensitive",
			filter: listFilter{Category: "WONDROUS ITEM"},
			want:   []string{"Legendary Gear"},
		},
		{
			name:   "exclude within included set",
			filter: listFilter{Rarity: "uncommon or rare or very rare, !rare"},
			want:   []string{"Uncommon Ring", "Very Rare Armor", "Crafted Thing"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := filterNames(items, tc.filter)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestQueryExpr(t *testing.T) {
	got := queryExpr([]string{" uncommon ", "", "rare or very rare"})
	want := "uncommon, rare or very rare"
	if got != want {
		t.Fatalf("queryExpr = %q, want %q", got, want)
	}
}

func TestCatalogURLCarriesFilterExpressions(t *testing.T) {
	f := listFilter{
		Q:        "ring",
		Category: "any category",
		Rarity:   "uncommon or rare",
		Source:   "not PHB nor TCE",
		Magic:    "magic",
		Sort:     "name",
		Dir:      "asc",
	}
	u, err := url.Parse(catalogURL(f, 2))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	for key, want := range map[string]string{
		"q":        "ring",
		"category": "any category",
		"rarity":   "uncommon or rare",
		"source":   "not PHB nor TCE",
		"magic":    "magic",
		"sort":     "name",
		"dir":      "asc",
		"page":     "2",
	} {
		if got := q.Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestSearchMatchesDescriptionSourceAndTags(t *testing.T) {
	desc := "A blade that hums in the dark"
	items := []catalog.Item{
		{Name: "Plain Blade", Category: "Weapon", Source: "Homebrew", Description: &desc, IntrinsicTags: []string{"Dragon"}},
		{Name: "Other Thing", Category: "Gear", Source: "Player's Handbook"},
	}
	for _, q := range []string{"hums", "homebrew", "dragon"} {
		got := filterNames(items, listFilter{Q: q})
		if len(got) != 1 || got[0] != "Plain Blade" {
			t.Fatalf("search %q = %v, want Plain Blade", q, got)
		}
	}
}
