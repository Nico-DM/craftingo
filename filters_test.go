package main

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

func testSubtype(s string) *string { return &s }

func filterTestItems() []catalog.Item {
	return []catalog.Item{
		{Name: "Mundane Blade", Category: "Weapon", Subtype: testSubtype("Simple Melee"), Rarity: "Common", Source: "Player's Handbook"},
		{Name: "Rare Wand", Category: "Wand", Rarity: "Rare", Source: "Dungeon Master's Guide", Magic: true},
		{Name: "Uncommon Ring", Category: "Ring", Rarity: "Uncommon", Source: "Xanathar's Guide to Everything", Magic: true},
		{Name: "Very Rare Armor", Category: "Armor", Subtype: testSubtype("Heavy"), Rarity: "Very Rare", Source: "Tasha's Cauldron of Everything", Magic: true},
		{Name: "Legendary Gear", Category: "Wondrous Item", Subtype: testSubtype("Tattoo"), Rarity: "Legendary", Source: "Fizban's Treasury of Dragons", Magic: true},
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

func TestSubtypeFilter(t *testing.T) {
	instrument := "Instrument"
	tattoo := "Tattoo"
	simpleMelee := "Simple Melee"
	simpleRanged := "Simple Ranged"
	martialMelee := "Martial Melee"
	martialRanged := "Martial Ranged"
	firearm := "Firearm"
	items := []catalog.Item{
		{Name: "Lute", Category: "Tools", Subtype: &instrument},
		{Name: "Fiddle", Category: "Tools", Subtype: &instrument},
		{Name: "Shadow Tattoo", Category: "Wondrous Item", Subtype: &tattoo},
		{Name: "Sword", Category: "Weapon", Subtype: &simpleMelee},
		{Name: "Shortbow", Category: "Weapon", Subtype: &simpleRanged},
		{Name: "Longsword", Category: "Weapon", Subtype: &martialMelee},
		{Name: "Longbow", Category: "Weapon", Subtype: &martialRanged},
		{Name: "Revolver", Category: "Weapon", Subtype: &firearm},
		{Name: "Potion", Category: "Potion"},
	}
	tests := []struct {
		name   string
		filter listFilter
		want   []string
	}{
		{
			name:   "instrument",
			filter: listFilter{Subtype: "Instrument"},
			want:   []string{"Lute", "Fiddle"},
		},
		{
			name:   "instrument or tattoo",
			filter: listFilter{Subtype: "instrument or tattoo"},
			want:   []string{"Lute", "Fiddle", "Shadow Tattoo"},
		},
		{
			name:   "exclude instrument keeps items without subtype",
			filter: listFilter{Subtype: "!instrument"},
			want:   []string{"Shadow Tattoo", "Sword", "Shortbow", "Longsword", "Longbow", "Revolver", "Potion"},
		},
		{
			name:   "subtype combined with category",
			filter: listFilter{Category: "Tools", Subtype: "Tattoo"},
			want:   nil,
		},
		{
			name:   "case insensitive subtype",
			filter: listFilter{Subtype: "TATTOO"},
			want:   []string{"Shadow Tattoo"},
		},
		{
			name:   "simple weapons include melee and ranged",
			filter: listFilter{Subtype: "Simple"},
			want:   []string{"Sword", "Shortbow"},
		},
		{
			name:   "martial weapons include melee and ranged",
			filter: listFilter{Subtype: "Martial"},
			want:   []string{"Longsword", "Longbow"},
		},
		{
			name:   "melee weapons include simple and martial",
			filter: listFilter{Subtype: "Melee"},
			want:   []string{"Sword", "Longsword"},
		},
		{
			name:   "ranged weapons include simple martial and firearm",
			filter: listFilter{Subtype: "Ranged"},
			want:   []string{"Shortbow", "Longbow", "Revolver"},
		},
		{
			name:   "firearm weapons",
			filter: listFilter{Subtype: "Firearm"},
			want:   []string{"Revolver"},
		},
		{
			name:   "weapon facet combined with category",
			filter: listFilter{Category: "Weapon", Subtype: "Simple"},
			want:   []string{"Sword", "Shortbow"},
		},
		{
			name:   "legacy combined subtype still matches raw value",
			filter: listFilter{Subtype: "Simple Melee"},
			want:   []string{"Sword"},
		},
		{
			name:   "exclude weapon facet",
			filter: listFilter{Subtype: "!Simple"},
			want:   []string{"Lute", "Fiddle", "Shadow Tattoo", "Longsword", "Longbow", "Revolver", "Potion"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNames(items, tc.filter); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCatalogURLCarriesFilterExpressions(t *testing.T) {
	f := listFilter{
		Q:        "ring",
		Category: "any category",
		Subtype:  "instrument or tattoo",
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
		"subtype":  "instrument or tattoo",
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

func recipeTestItems() []catalog.Item {
	return []catalog.Item{
		{
			Name:   "Fiery Blade",
			Recipe: &catalog.Recipe{Groups: []catalog.Group{{Quantity: 1, Options: []catalog.Option{{Forms: []catalog.Form{{Kind: "raw", Name: "Metal"}}, Traits: []string{"Fiery"}}}}}},
		},
		{
			Name:   "Cold Staff",
			Recipe: &catalog.Recipe{Groups: []catalog.Group{{Quantity: 1, Options: []catalog.Option{{Forms: []catalog.Form{{Kind: "raw", Name: "Wood"}}, Traits: []string{"Cold"}}}}}},
		},
		{
			Name:   "Flexible",
			Recipe: &catalog.Recipe{Groups: []catalog.Group{{Quantity: 1, Options: []catalog.Option{{AnyRaw: true}}}}},
		},
		{Name: "Plain"},
	}
}

func TestTraitFilter(t *testing.T) {
	items := recipeTestItems()
	tests := []struct {
		name   string
		filter listFilter
		want   []string
	}{
		{
			name:   "fiery",
			filter: listFilter{Trait: "Fiery"},
			want:   []string{"Fiery Blade"},
		},
		{
			name:   "case insensitive",
			filter: listFilter{Trait: "fiery"},
			want:   []string{"Fiery Blade"},
		},
		{
			name:   "multiple traits are alternatives",
			filter: listFilter{Trait: "fiery or cold"},
			want:   []string{"Fiery Blade", "Cold Staff"},
		},
		{
			name:   "exclude trait keeps recipes without it",
			filter: listFilter{Trait: "!fiery"},
			want:   []string{"Cold Staff", "Flexible", "Plain"},
		},
		{
			name:   "include and exclude",
			filter: listFilter{Trait: "fiery, cold, !cold"},
			want:   []string{"Fiery Blade"},
		},
		{
			name:   "trait combined with material",
			filter: listFilter{Trait: "fiery", Material: "metal"},
			want:   []string{"Fiery Blade"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNames(items, tc.filter); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRawMaterialFilter(t *testing.T) {
	items := recipeTestItems()
	tests := []struct {
		name   string
		filter listFilter
		want   []string
	}{
		{
			name:   "metal",
			filter: listFilter{Material: "Metal"},
			want:   []string{"Fiery Blade", "Flexible"},
		},
		{
			name:   "any raw accepts every form",
			filter: listFilter{Material: "Wood"},
			want:   []string{"Cold Staff", "Flexible"},
		},
		{
			name:   "alternatives",
			filter: listFilter{Material: "metal or wood"},
			want:   []string{"Fiery Blade", "Cold Staff", "Flexible"},
		},
		{
			name:   "exclude metal also rejects any raw",
			filter: listFilter{Material: "!metal"},
			want:   []string{"Cold Staff", "Plain"},
		},
		{
			name:   "exclude wood",
			filter: listFilter{Material: "wood, !wood"},
			want:   nil,
		},
		{
			name:   "case insensitive",
			filter: listFilter{Material: "METAL"},
			want:   []string{"Fiery Blade", "Flexible"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNames(items, tc.filter); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCatalogURLCarriesTraitAndMaterial(t *testing.T) {
	f := listFilter{Trait: "fiery, !cold", Material: "metal or wood"}
	u, err := url.Parse(catalogURL(f, 1))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if got := q.Get("trait"); got != "fiery, !cold" {
		t.Errorf("trait = %q", got)
	}
	if got := q.Get("material"); got != "metal or wood" {
		t.Errorf("material = %q", got)
	}
}
