package main

import (
	"strings"
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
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

func TestFilterBaseCandidatesMatchesInstrumentSubtype(t *testing.T) {
	arch := &catalog.Item{
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Quantity: 1,
			Options: []catalog.Option{{
				Forms: []catalog.Form{{Kind: "generic", Name: "Instrument"}},
			}},
		}}},
	}
	instrument := strptr("Instrument")
	bases := []catalog.Item{
		{ID: "lute", Name: "Lute", Category: "Tools", Subtype: instrument},
		{ID: "drum", Name: "Drum", Category: "Tools", Subtype: instrument},
		{ID: "rope", Name: "Rope", Category: "Gear"},
	}
	if got := filterBaseCandidates(arch, bases); len(got) != 2 {
		t.Fatalf("filterBaseCandidates() = %+v, want both instruments", got)
	}
}

func TestComboNameDefaultsToModifierFirst(t *testing.T) {
	arch := &catalog.Item{Name: "Flame Tongue", Archetype: &catalog.Archetype{Kind: "modifier"}}
	base := &catalog.Item{Name: "Rapier"}
	if got := comboName(arch, base); got != "Flame Tongue Rapier" {
		t.Fatalf("comboName() = %q, want %q", got, "Flame Tongue Rapier")
	}
}

func TestComboNameReplacesGenericBaseWord(t *testing.T) {
	tests := []struct {
		name string
		base string
		want string
	}{
		{"Weapon of Warning", "Club", "Club of Warning"},
		{"Smoldering Armor", "Leather Armor", "Smoldering Leather Armor"},
		{"Armor of Fire Resistance", "Leather Armor", "Leather Armor of Fire Resistance"},
		{"Adamantine Weapon", "Longsword", "Adamantine Longsword"},
		{"Moon-Touched Sword", "Greatsword", "Moon-Touched Greatsword"},
		{"Sword of Wounding", "Shortsword", "Shortsword of Wounding"},
		{"Dragon-Touched Focus, Slumbering", "Wand", "Dragon-Touched Wand, Slumbering"},
		{"Instrument of Illusions", "Lute", "Lute of Illusions"},
		{"Flame Tongue", "Greatsword", "Flame Tongue Greatsword"},
	}
	for _, tt := range tests {
		arch := &catalog.Item{Name: tt.name, Archetype: &catalog.Archetype{Kind: "modifier"}}
		base := &catalog.Item{Name: tt.base}
		if got := comboName(arch, base); got != tt.want {
			t.Errorf("comboName(%q, %q) = %q, want %q", tt.name, tt.base, got, tt.want)
		}
	}
}

func TestComboNameStripsBatchSizes(t *testing.T) {
	arch := &catalog.Item{Name: "Silvered Ammunition (10)", Archetype: &catalog.Archetype{Kind: "modifier"}}
	base := &catalog.Item{Name: "Arrows (20)"}
	if got := comboName(arch, base); got != "Silvered Arrows" {
		t.Fatalf("comboName() = %q, want %q", got, "Silvered Arrows")
	}
	if got := legacyComboName(arch, base); got != "Silvered Ammunition (10) Arrows (20)" {
		t.Fatalf("legacyComboName() = %q", got)
	}
}

func TestComposeComboCombinesDescriptionsAndBaseStats(t *testing.T) {
	arch := &catalog.Item{
		ID:               "flame-tongue",
		Name:             "Flame Tongue",
		Rarity:           "Rare",
		Magic:            true,
		Attunement:       strptr("requires attunement"),
		ShortDescription: strptr("Deals extra fire damage."),
		Description:      strptr("The sword erupts in flames."),
		Damage:           strptr("1d6 slashing"),
		Groups:           strptr("Sword"),
		Weight:           strptr("2 lb."),
		Archetype:        &catalog.Archetype{Kind: "modifier"},
	}
	base := &catalog.Item{
		ID:               "longsword",
		Name:             "Longsword",
		Rarity:           "Common",
		ShortDescription: strptr("1d10 slashing, two-handed."),
		Description:      strptr("***Two-Handed.*** This weapon requires two hands."),
		Damage:           strptr("1d10 slashing"),
		Groups:           strptr("Melee, Cleaver, Lucky, Sword"),
		Weight:           strptr("6 lb."),
		Value:            strptr("15 gp"),
	}
	combo := composeCombo(arch, base)
	if combo.Name != "Flame Tongue Longsword" {
		t.Fatalf("Name = %q", combo.Name)
	}
	if combo.Description == nil ||
		!strings.Contains(*combo.Description, "erupts in flames") ||
		!strings.Contains(*combo.Description, "requires two hands") {
		t.Fatalf("Description = %v, want both descriptions", combo.Description)
	}
	if !strings.Contains(*combo.Description, "\n\n---\n\n") {
		t.Fatalf("Description = %q, want a horizontal rule between entries", *combo.Description)
	}
	if combo.ShortDescription == nil ||
		!strings.Contains(*combo.ShortDescription, "extra fire damage") ||
		!strings.Contains(*combo.ShortDescription, "two-handed") {
		t.Fatalf("ShortDescription = %v, want both summaries", combo.ShortDescription)
	}
	if combo.Damage == nil || *combo.Damage != "1d10 slashing" {
		t.Fatalf("Damage = %v, want the base damage", combo.Damage)
	}
	if combo.Groups == nil || *combo.Groups != "Melee, Cleaver, Lucky, Sword" {
		t.Fatalf("Groups = %v, want the base groups", combo.Groups)
	}
	if combo.Weight == nil || *combo.Weight != "6 lb." {
		t.Fatalf("Weight = %v, want the base weight", combo.Weight)
	}
	if combo.Value == nil || *combo.Value != "15 gp" {
		t.Fatalf("Value = %v, want the base value", combo.Value)
	}
	if combo.Attunement == nil || *combo.Attunement != "requires attunement" {
		t.Fatalf("Attunement = %v, want the modifier attunement", combo.Attunement)
	}
}

func TestComposeComboDoesNotDuplicateSharedDescription(t *testing.T) {
	desc := "Shared text."
	combo := composeCombo(
		&catalog.Item{Name: "Modifier", Description: strptr(desc)},
		&catalog.Item{Name: "Base", Description: strptr(desc)},
	)
	if combo.Description == nil || *combo.Description != desc {
		t.Fatalf("Description = %v, want %q once", combo.Description, desc)
	}
	if strings.Contains(*combo.Description, "---") {
		t.Fatalf("Description = %q, want no rule when the entries are identical", *combo.Description)
	}
}

func TestMatchCraftedComboRecoversModifier(t *testing.T) {
	modifiers := []catalog.Item{{
		ID:          "flame-tongue",
		Name:        "Flame Tongue",
		Visible:     true,
		Magic:       true,
		Rarity:      "Rare",
		Description: strptr("The sword erupts in flames."),
		Archetype:   &catalog.Archetype{Kind: "modifier"},
	}}
	base := &catalog.Item{
		ID:          "longsword",
		Name:        "Longsword",
		Description: strptr("This weapon requires two hands."),
	}
	// A finalized craft stores the composed UnitName, so recovery must match the
	// exact name the cart produces rather than a hard-coded variant.
	storedName := composeCombo(&modifiers[0], base).UnitName()
	if storedName != "Flame Tongue Longsword" {
		t.Fatalf("composed UnitName = %q, want %q", storedName, "Flame Tongue Longsword")
	}
	combo, archID := matchCraftedCombo(modifiers, base, storedName, catalogVisibility{loaded: true})
	if combo == nil || archID != "flame-tongue" {
		t.Fatalf("matchCraftedCombo() = %v, %q; want the Flame Tongue modifier", combo, archID)
	}
	if combo.Description == nil ||
		!strings.Contains(*combo.Description, "erupts in flames") ||
		!strings.Contains(*combo.Description, "requires two hands") {
		t.Fatalf("Description = %v, want both descriptions", combo.Description)
	}
}

func TestMatchCraftedComboRecoversLegacyBatchName(t *testing.T) {
	modifiers := []catalog.Item{{
		ID:        "silvered-ammunition",
		Name:      "Silvered Ammunition (10)",
		Visible:   true,
		Archetype: &catalog.Archetype{Kind: "modifier"},
		Recipe:    &catalog.Recipe{OutputQuantity: 10},
	}}
	scraped := "Arrows (20)"
	base := &catalog.Item{ID: "arrows", Name: "Arrows (20)", ScrapedName: &scraped}

	legacy := legacyComboName(&modifiers[0], base)
	storedName := (&catalog.Item{Name: legacy, ScrapedName: base.ScrapedName}).UnitName()
	combo, archID := matchCraftedCombo(modifiers, base, storedName, catalogVisibility{loaded: true})
	if combo == nil || archID != "silvered-ammunition" {
		t.Fatalf("matchCraftedCombo(%q) = %v, %q; want the modifier", storedName, combo, archID)
	}
}

func TestMatchCraftedComboSkipsHiddenModifier(t *testing.T) {
	modifiers := []catalog.Item{{
		ID:        "flame-tongue",
		Name:      "Flame Tongue",
		Visible:   false,
		Archetype: &catalog.Archetype{Kind: "modifier"},
	}}
	base := &catalog.Item{ID: "longsword", Name: "Longsword"}
	if combo, _ := matchCraftedCombo(modifiers, base, "Flame Tongue Longsword", catalogVisibility{loaded: true}); combo != nil {
		t.Fatalf("matchCraftedCombo() = %v, want nil for a hidden modifier", combo)
	}
	if combo, _ := matchCraftedCombo(modifiers, base, "Flame Tongue Longsword", catalogVisibility{loaded: true, all: true}); combo == nil {
		t.Fatal("matchCraftedCombo() = nil, want the modifier for a DM")
	}
}

func TestFindCraftedBaseRecoversLegacyBase(t *testing.T) {
	arch := &catalog.Item{
		ID:   "flame-tongue",
		Name: "Flame Tongue",
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Options: []catalog.Option{{
				Forms:     []catalog.Form{{Kind: "generic", Name: "Weapon"}},
				GroupsAll: []string{"Sword"},
			}},
		}}},
		Archetype: &catalog.Archetype{Kind: "modifier"},
	}
	items := map[string]*catalog.Item{
		"bone":      {ID: "bone", Name: "Bone"},
		"longsword": {ID: "longsword", Name: "Longsword", Category: "Weapon", Groups: strptr("Sword")},
	}
	lookup := func(name string) (*catalog.Item, bool) {
		it, ok := items[strings.ToLower(name)]
		return it, ok
	}
	ingredients := []craftIngredient{
		{Name: "Bone", Kind: "material"},
		{Name: "Longsword", Kind: "crafted"},
	}
	base := findCraftedBase(arch, ingredients, lookup, catalogVisibility{loaded: true, all: true})
	if base == nil || base.ID != "longsword" {
		t.Fatalf("findCraftedBase() = %v, want the Longsword base", base)
	}
}

func TestFindCraftedBaseSkipsHiddenBase(t *testing.T) {
	arch := &catalog.Item{
		ID:   "flame-tongue",
		Name: "Flame Tongue",
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{{
			Options: []catalog.Option{{
				Forms:     []catalog.Form{{Kind: "generic", Name: "Weapon"}},
				GroupsAll: []string{"Sword"},
			}},
		}}},
		Archetype: &catalog.Archetype{Kind: "modifier"},
	}
	base := &catalog.Item{ID: "longsword", Name: "Longsword", Category: "Weapon", Groups: strptr("Sword")}
	lookup := func(string) (*catalog.Item, bool) { return base, true }
	ingredients := []craftIngredient{{Name: "Longsword", Kind: "crafted"}}
	if got := findCraftedBase(arch, ingredients, lookup, catalogVisibility{loaded: true}); got != nil {
		t.Fatalf("findCraftedBase() = %v, want nil for a hidden base", got)
	}
	if got := findCraftedBase(arch, ingredients, lookup, catalogVisibility{loaded: true, all: true}); got == nil {
		t.Fatal("findCraftedBase() = nil, want the base for a DM")
	}
}

func TestMatchCraftedComboIgnoresPlainItemName(t *testing.T) {
	base := &catalog.Item{ID: "longsword", Name: "Longsword"}
	if combo, _ := matchCraftedCombo(nil, base, "Longsword", catalogVisibility{loaded: true}); combo != nil {
		t.Fatalf("matchCraftedCombo() = %v, want nil for a plain item", combo)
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

func TestFlameTongueComboCanUseGreatswordFromCart(t *testing.T) {
	arch := &catalog.Item{
		ID:        "flame-tongue",
		Name:      "Flame Tongue",
		Rarity:    "Rare",
		Magic:     true,
		Archetype: &catalog.Archetype{Kind: "modifier", Base: catalog.BaseSelector{Kind: "category", Name: "Weapon"}},
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{
			{Quantity: 1, Options: []catalog.Option{{
				Forms:     []catalog.Form{{Kind: "generic", Name: "Weapon"}},
				GroupsAll: []string{"Sword"},
			}}},
			{Quantity: 8, Options: []catalog.Option{{Traits: []string{"Fiery"}}}},
		}},
	}
	greatsword := &catalog.Item{
		ID:       "greatsword",
		Name:     "Greatsword",
		Category: "Weapon",
		Rarity:   "Common",
		Groups:   strptr("Melee, Cleaver, Lucky, Sword"),
		Recipe: &catalog.Recipe{Kind: "groups", Rarity: "Common", Groups: []catalog.Group{
			{Quantity: 6, Options: []catalog.Option{{
				Forms: []catalog.Form{{Kind: "raw", Name: "Metal"}},
			}}},
		}},
	}
	combo := composeCombo(arch, greatsword)
	units := []crafting.Unit{
		{ID: "rare-metal", Kind: "material", FormKind: "raw", FormName: "Metal", Rarity: "Rare", Trait: "Fiery", Quantity: 10},
		{ID: "legendary-metal", Kind: "material", FormKind: "raw", FormName: "Metal", Rarity: "Legendary", Trait: "Fiery", Quantity: 20},
	}

	calc := &crafting.Calculator{}
	greatswordPlan := calc.Plan(greatsword, units)
	if !greatswordPlan.Valid {
		t.Fatalf("greatsword cart line invalid: %s", greatswordPlan.Error)
	}
	// Mirror planCartLines: consume the base line's materials and feed its
	// virtual output to the next line.
	working := crafting.ApplyPlan(units, greatswordPlan)
	out := greatswordPlan.Output
	out.ID = "cart:greatsword"
	working = append(working, out)

	comboPlan := calc.Plan(combo, working)
	if !comboPlan.Valid {
		t.Fatalf("Flame Tongue Greatsword should use the cart's rare greatsword: %s", comboPlan.Error)
	}
	if comboPlan.Output.Name != "Flame Tongue Greatsword" {
		t.Fatalf("combo output = %q, want Flame Tongue Greatsword", comboPlan.Output.Name)
	}
	if comboPlan.Output.Trait != "Fiery" || comboPlan.Output.TraitQty != 8 {
		t.Fatalf("combo trait = %q (%d), want Fiery (8)", comboPlan.Output.Trait, comboPlan.Output.TraitQty)
	}
	if len(comboPlan.Consumed) != 2 {
		t.Fatalf("combo should reserve the greatsword and 2 metal, got %+v", comboPlan.Consumed)
	}
}
