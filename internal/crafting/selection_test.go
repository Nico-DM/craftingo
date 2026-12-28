package crafting

import (
	"strings"
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

func metalItem(groups ...catalog.Group) *catalog.Item {
	return &catalog.Item{
		ID: "test", Name: "Test", Rarity: "Common",
		Recipe: &catalog.Recipe{Kind: "groups", Rarity: "Common", Groups: groups},
	}
}

func TestPlanWithSelectionUsesChosenStack(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{
		{ID: "common", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Common Metal", Rarity: "Common", Quantity: 5},
		{ID: "rare", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Rare Metal", Rarity: "Rare", Quantity: 5},
	}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"rare": 2}, "")
	if !plan.Valid {
		t.Fatalf("expected valid selection: %s", plan.Error)
	}
	if !plan.Manual {
		t.Fatal("plan should be marked manual")
	}
	if len(plan.Consumed) != 1 || plan.Consumed[0].UnitID != "rare" || plan.Consumed[0].Quantity != 2 {
		t.Fatalf("consumed = %+v, want only 2 from rare", plan.Consumed)
	}
	if plan.Output.Rarity != "Rare" {
		t.Fatalf("output rarity = %q, want Rare from chosen stack", plan.Output.Rarity)
	}
	if plan.Excess {
		t.Fatal("exact selection should not be flagged as excess")
	}
	left := ApplyPlan(units, plan)
	if len(left) != 2 || left[0].Quantity != 5 || left[1].Quantity != 3 {
		t.Fatalf("leftover = %+v, want common 5 and rare 3", left)
	}
}

func TestPlanWithSelectionAllowsExcess(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Quantity: 5}}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"metal": 3}, "")
	if !plan.Valid {
		t.Fatalf("excess selection should be accepted: %s", plan.Error)
	}
	if !plan.Excess {
		t.Fatal("3 selected for a requirement of 2 should be flagged as excess")
	}
	if len(plan.Consumed) != 1 || plan.Consumed[0].Quantity != 3 {
		t.Fatalf("consumed = %+v, want all 3 selected units consumed", plan.Consumed)
	}
}

func TestPlanWithSelectionSharedGroups(t *testing.T) {
	item := metalItem(metalGroup(2), metalGroup(3))
	units := []Unit{{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Quantity: 5}}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"metal": 3}, "")
	if !plan.Valid {
		t.Fatalf("shared 3 metal should satisfy groups 2 and 3: %s", plan.Error)
	}
	if plan.Excess {
		t.Fatal("3 metal is the minimum for the shared groups")
	}
	if len(plan.Groups) != 2 || len(plan.Groups[0].Consumed) != 1 || len(plan.Groups[1].Consumed) != 1 {
		t.Fatalf("both groups should credit the same metal stack: %+v", plan.Groups)
	}
	plan = (&Calculator{}).PlanWithSelection(item, units, Selection{"metal": 4}, "")
	if !plan.Valid || !plan.Excess {
		t.Fatalf("4 metal should be valid with excess warning: valid=%v excess=%v err=%s", plan.Valid, plan.Excess, plan.Error)
	}
}

func TestPlanWithSelectionRejectsInvalidSelections(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{
		{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Quantity: 3},
		{ID: "wood", Kind: "material", FormKind: "raw", FormName: "Wood", Name: "Wood", Quantity: 3},
	}
	tests := []struct {
		name string
		sel  Selection
		want string
	}{
		{name: "insufficient", sel: Selection{"metal": 1}, want: "cover 1 of 2"},
		{name: "unusable form", sel: Selection{"wood": 2}, want: "cannot satisfy any requirement"},
		{name: "missing stale unit", sel: Selection{"gone": 1}, want: "no longer available"},
		{name: "over available", sel: Selection{"metal": 4}, want: "only has 3 available"},
		{name: "negative", sel: Selection{"metal": -1}, want: "positive"},
		{name: "empty", sel: Selection{}, want: "Select at least one"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := (&Calculator{}).PlanWithSelection(item, units, tt.sel, "")
			if plan.Valid {
				t.Fatalf("selection %+v should be rejected", tt.sel)
			}
			if !strings.Contains(plan.Error, tt.want) {
				t.Fatalf("error = %q, want it to contain %q", plan.Error, tt.want)
			}
		})
	}
}

func TestPlanWithSelectionIgnoresUnselectedAvailableUnits(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Quantity: 5}}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"metal": 1}, "")
	if plan.Valid {
		t.Fatal("manual selection must not silently consume an unselected stack to fill the gap")
	}
}

func TestPlanWithSelectionDeterminesOutputTrait(t *testing.T) {
	item := metalItem(catalog.Group{
		Quantity: 2, TraitMode: "fixed",
		Options: []catalog.Option{{AnyRaw: true}},
	})
	units := []Unit{
		{ID: "fiery", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Fiery Metal", Rarity: "Common", Trait: "Fiery", Quantity: 3},
		{ID: "vital", Kind: "material", FormKind: "raw", FormName: "Wood", Name: "Vital Wood", Rarity: "Common", Trait: "Vital", Quantity: 3},
	}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"vital": 2}, "")
	if !plan.Valid {
		t.Fatalf("expected valid selection: %s", plan.Error)
	}
	if plan.Output.Trait != "Vital" || plan.Output.TraitQty != 2 {
		t.Fatalf("output trait = %q (%d), want Vital (2) from chosen stack", plan.Output.Trait, plan.Output.TraitQty)
	}

	// Choosing one of each ties the totals; preferredTrait still picks the kept
	// trait among the selected units.
	plan = (&Calculator{}).PlanWithSelection(item, units, Selection{"fiery": 1, "vital": 1}, "Fiery")
	if !plan.Valid || plan.Output.Trait != "Fiery" {
		t.Fatalf("tie break output = %q valid=%v err=%s, want Fiery", plan.Output.Trait, plan.Valid, plan.Error)
	}
}

func TestPlanWithSelectionVariableTrait(t *testing.T) {
	item := metalItem(
		catalog.Group{
			Quantity: 1, TraitMode: "fixed",
			Options: []catalog.Option{{AnyRaw: true, TagsAll: []string{"Dragon"}}},
		},
		catalog.Group{
			Quantity: 3, TraitMode: "variable", TraitVar: intPtr(1),
			Options: []catalog.Option{{}},
		},
	)
	units := []Unit{
		{ID: "dragon", Kind: "material", FormKind: "raw", FormName: "Bone", Name: "Dragon Bone", Trait: "Fiery", Tags: []string{"Dragon"}, Quantity: 1},
		{ID: "fire", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Fiery Metal", Trait: "Fiery", Quantity: 2},
		{ID: "cold", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Cold Metal", Trait: "Cold", Quantity: 2},
	}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"dragon": 1, "fire": 2}, "")
	if !plan.Valid {
		t.Fatalf("bound fiery sources should cover the variable group: %s", plan.Error)
	}
	if plan.Groups[1].Trait != "Fiery" {
		t.Fatalf("variable trait = %q, want Fiery", plan.Groups[1].Trait)
	}

	plan = (&Calculator{}).PlanWithSelection(item, units, Selection{"dragon": 1, "fire": 1, "cold": 1}, "")
	if plan.Valid {
		t.Fatal("mixed-trait units must not cover a same-trait variable group")
	}
}

func TestTraitAmountOnlyUsesRawOrRecipeUnits(t *testing.T) {
	item := &catalog.Item{
		ID: "flame-tongue", Name: "Flame Tongue", Rarity: "Rare",
		Recipe: &catalog.Recipe{Kind: "groups", Rarity: "Rare", Groups: []catalog.Group{
			{
				Quantity: 1, TraitMode: "fixed",
				Options: []catalog.Option{{
					Forms: []catalog.Form{{Kind: "item", Name: "Greatsword", ID: "greatsword", Mundane: true}},
				}},
			},
			{
				Quantity: 8, TraitMode: "fixed",
				Options: []catalog.Option{{Traits: []string{"Fiery"}}},
			},
		}},
	}
	greatsword := Unit{
		ID: "greatsword", Kind: "crafted", FormKind: "item", ItemID: "greatsword",
		Name: "Greatsword", Category: "Weapon", Rarity: "Common", Quantity: 1,
	}
	fieryGreatsword := greatsword
	fieryGreatsword.ID = "fiery-greatsword"
	fieryGreatsword.Trait = "Fiery"
	fieryGreatsword.TraitQty = 8
	fieryStaff := Unit{
		ID: "fiery-staff", Kind: "crafted", FormKind: "item", ItemID: "staff",
		Name: "Staff", Category: "Weapon", Rarity: "Rare",
		Trait: "Fiery", TraitQty: 8, Quantity: 1,
	}
	fieryMetal := Unit{
		ID: "fiery-metal", Kind: "material", FormKind: "raw", FormName: "Metal",
		Name: "Metal", Rarity: "Common", Trait: "Fiery", Quantity: 8,
	}
	fieryBone := Unit{
		ID: "fiery-bone", Kind: "material", FormKind: "raw", FormName: "Bone",
		Name: "Bone", Rarity: "Common", Trait: "Fiery", Quantity: 8,
	}

	t.Run("fiery greatsword is included in the recipe", func(t *testing.T) {
		res := (&Calculator{}).Evaluate(item, []Unit{fieryGreatsword}, 0)
		if !res.CanCraft {
			t.Fatalf("expected fiery greatsword to satisfy both groups: %+v", res.Groups)
		}
	})
	t.Run("raw fiery metal and bone satisfy the trait amount", func(t *testing.T) {
		for _, raw := range []Unit{fieryMetal, fieryBone} {
			res := (&Calculator{}).Evaluate(item, []Unit{greatsword, raw}, 0)
			if !res.CanCraft {
				t.Fatalf("expected %s to satisfy 8x Fiery: %+v", raw.FormName, res.Groups)
			}
		}
	})
	t.Run("fiery staff is not included in the recipe", func(t *testing.T) {
		units := []Unit{greatsword, fieryStaff}
		res := (&Calculator{}).Evaluate(item, units, 0)
		if res.CanCraft {
			t.Fatalf("fiery staff must not satisfy 8x Fiery: %+v", res.Groups)
		}
		if res.Groups[1].Have != 0 || res.Groups[1].Missing != 8 {
			t.Fatalf("trait group = %+v, want 0 of 8", res.Groups[1])
		}
		if plan := (&Calculator{}).Plan(item, units); plan.Valid {
			t.Fatalf("plan should not use fiery staff: %+v", plan)
		}
		usable := UsableUnits(item, units)
		if len(usable) != 1 || usable[0].ID != "greatsword" {
			t.Fatalf("UsableUnits() = %+v, want only greatsword", usable)
		}
	})
	t.Run("crafted item named by the recipe counts", func(t *testing.T) {
		staffRecipe := &catalog.Item{
			ID: "fiery-staff", Name: "Fiery Staff",
			Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{
				{
					Quantity: 1, TraitMode: "fixed",
					Options: []catalog.Option{{
						Forms: []catalog.Form{{Kind: "item", Name: "Staff", ID: "staff"}},
					}},
				},
				{
					Quantity: 8, TraitMode: "fixed",
					Options: []catalog.Option{{Traits: []string{"Fiery"}}},
				},
			}},
		}
		res := (&Calculator{}).Evaluate(staffRecipe, []Unit{fieryStaff}, 0)
		if !res.CanCraft {
			t.Fatalf("staff named by the recipe should count toward its trait amount: %+v", res.Groups)
		}
	})
}

func TestVariableTraitAmountOnlyUsesRawOrRecipeUnits(t *testing.T) {
	item := &catalog.Item{
		ID: "dragon-test", Name: "Dragon Test",
		Recipe: &catalog.Recipe{Kind: "groups", Groups: []catalog.Group{
			{
				Quantity: 1, TraitMode: "fixed",
				Options: []catalog.Option{{AnyRaw: true, TagsAll: []string{"Dragon"}}},
			},
			{
				Quantity: 3, TraitMode: "variable", TraitVar: intPtr(1),
				Options: []catalog.Option{{}},
			},
		}},
	}
	units := []Unit{
		{ID: "dragon-bone", Kind: "material", FormKind: "raw", FormName: "Bone", Trait: "Fiery", Tags: []string{"Dragon"}, Quantity: 1},
		{ID: "fiery-staff", Kind: "crafted", FormKind: "item", ItemID: "staff", Name: "Staff", Trait: "Fiery", TraitQty: 5, Quantity: 1},
	}
	res := (&Calculator{}).Evaluate(item, units, 0)
	if res.CanCraft {
		t.Fatalf("unrelated crafted unit must not cover the variable trait amount: %+v", res.Groups)
	}
	if res.Groups[1].Have != 1 || res.Groups[1].Missing != 2 {
		t.Fatalf("variable group = %+v, want 1 of 3", res.Groups[1])
	}
}

func TestPlanWithSelectionCraftedTraitStack(t *testing.T) {
	item := metalItem(
		catalog.Group{
			Quantity: 1, TraitMode: "fixed",
			Options: []catalog.Option{{
				Forms: []catalog.Form{{Kind: "item", Name: "Shortsword", ID: "shortsword"}},
			}},
		},
		catalog.Group{
			Quantity: 8, TraitMode: "fixed",
			Options: []catalog.Option{{Traits: []string{"Fiery"}}},
		},
	)
	units := []Unit{{
		ID: "swords", Kind: "crafted", FormKind: "item", ItemID: "shortsword", Name: "Shortsword",
		Rarity: "Rare", Trait: "Fiery", TraitQty: 5, Quantity: 4,
	}}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"swords": 2}, "")
	if !plan.Valid {
		t.Fatalf("expected 2 fiery swords to cover 8x Fiery: %s", plan.Error)
	}
	if plan.Excess {
		t.Fatal("2 swords are the minimum to cover 8x Fiery at 5 each")
	}
	if plan.Output.TraitQty != 10 {
		t.Fatalf("output trait qty = %d, want 10 from 2 selected swords", plan.Output.TraitQty)
	}

	plan = (&Calculator{}).PlanWithSelection(item, units, Selection{"swords": 3}, "")
	if !plan.Valid || !plan.Excess {
		t.Fatalf("3 swords should be valid with excess warning: valid=%v excess=%v err=%s", plan.Valid, plan.Excess, plan.Error)
	}
	if plan.Output.TraitQty != 15 {
		t.Fatalf("output trait qty = %d, want 15 (excess still contributes)", plan.Output.TraitQty)
	}
}

func TestPlanWithSelectionRejectsTraitOnlyCraftedUnit(t *testing.T) {
	item := metalItem(
		catalog.Group{
			Quantity: 1, TraitMode: "fixed",
			Options: []catalog.Option{{
				Forms: []catalog.Form{{Kind: "item", Name: "Greatsword", ID: "greatsword", Mundane: true}},
			}},
		},
		catalog.Group{
			Quantity: 8, TraitMode: "fixed",
			Options: []catalog.Option{{Traits: []string{"Fiery"}}},
		},
	)
	units := []Unit{
		{ID: "greatsword", Kind: "crafted", FormKind: "item", ItemID: "greatsword", Name: "Greatsword", Rarity: "Common", Quantity: 1},
		{ID: "staff", Kind: "crafted", FormKind: "item", ItemID: "staff", Name: "Fiery Staff", Rarity: "Rare", Trait: "Fiery", TraitQty: 8, Quantity: 1},
		{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Fiery Metal", Rarity: "Common", Trait: "Fiery", Quantity: 8},
	}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"greatsword": 1, "staff": 1}, "")
	if plan.Valid {
		t.Fatalf("selection with unrelated fiery staff should be rejected: %+v", plan)
	}
	plan = (&Calculator{}).PlanWithSelection(item, units, Selection{"greatsword": 1, "metal": 8}, "")
	if !plan.Valid {
		t.Fatalf("greatsword plus raw fiery metal should be valid: %s", plan.Error)
	}
}

func TestPlanWithSelectionExtraUncreditedUnit(t *testing.T) {
	item := metalItem(catalog.Group{
		Quantity: 1, TraitMode: "fixed",
		Options: []catalog.Option{
			{Forms: []catalog.Form{{Kind: "raw", Name: "Metal"}}},
			{Forms: []catalog.Form{{Kind: "raw", Name: "Wood"}}},
		},
	})
	units := []Unit{
		{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Quantity: 1},
		{ID: "wood", Kind: "material", FormKind: "raw", FormName: "Wood", Name: "Wood", Quantity: 1},
	}
	plan := (&Calculator{}).PlanWithSelection(item, units, Selection{"metal": 1, "wood": 1}, "")
	if !plan.Valid {
		t.Fatalf("selection mixing both options should still satisfy the group: %s", plan.Error)
	}
	if !plan.Excess || len(plan.Extra) != 1 || plan.Extra[0].UnitID != "wood" {
		t.Fatalf("wood should be reported as excess/extra: excess=%v extra=%+v", plan.Excess, plan.Extra)
	}
	if len(plan.Consumed) != 2 {
		t.Fatalf("all selected units must be consumed, got %+v", plan.Consumed)
	}
}

func TestUsableUnitsListsOnlyMatchingStacks(t *testing.T) {
	item := metalItem(metalGroup(1))
	units := []Unit{
		{ID: "metal", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Metal", Quantity: 2},
		{ID: "wood", Kind: "material", FormKind: "raw", FormName: "Wood", Name: "Wood", Quantity: 2},
		{ID: "empty", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Empty", Quantity: 0},
	}
	got := UsableUnits(item, units)
	if len(got) != 1 || got[0].ID != "metal" {
		t.Fatalf("UsableUnits() = %+v, want only metal", got)
	}
	if UsableUnits(nil, units) != nil {
		t.Fatal("UsableUnits(nil) should be nil")
	}
}

func TestPlanAutomaticPrefersLowerRarityMaterials(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{
		{ID: "common", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Common Metal", Rarity: "Common", Quantity: 5},
		{ID: "uncommon", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Uncommon Metal", Rarity: "Uncommon", Quantity: 2},
	}
	plan := (&Calculator{}).Plan(item, units)
	if !plan.Valid {
		t.Fatalf("expected valid plan: %s", plan.Error)
	}
	if len(plan.Consumed) != 1 || plan.Consumed[0].UnitID != "common" || plan.Consumed[0].Quantity != 2 {
		t.Fatalf("consumed = %+v, want 2 common metal", plan.Consumed)
	}
	if plan.Output.Rarity != "Common" {
		t.Fatalf("output rarity = %q, want Common", plan.Output.Rarity)
	}
}

func TestPlanWithTargetRarityUsesHigherRarityMaterials(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{
		{ID: "common", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Common Metal", Rarity: "Common", Quantity: 5},
		{ID: "rare", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Rare Metal", Rarity: "Rare", Quantity: 2},
	}
	plan := (&Calculator{}).PlanWithTargetRarity(item, units, "Rare", "")
	if !plan.Valid {
		t.Fatalf("expected rare target plan: %s", plan.Error)
	}
	if len(plan.Consumed) != 1 || plan.Consumed[0].UnitID != "rare" || plan.Consumed[0].Quantity != 2 {
		t.Fatalf("consumed = %+v, want 2 rare metal", plan.Consumed)
	}
	if plan.Output.Rarity != "Rare" {
		t.Fatalf("output rarity = %q, want Rare", plan.Output.Rarity)
	}
}

func TestPlanWithTargetRarityPrefersClosestRarity(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{
		{ID: "rare", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Rare Metal", Rarity: "Rare", Quantity: 2},
		{ID: "legendary", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Legendary Metal", Rarity: "Legendary", Quantity: 5},
	}
	plan := (&Calculator{}).PlanWithTargetRarity(item, units, "Rare", "")
	if !plan.Valid {
		t.Fatalf("expected valid plan: %s", plan.Error)
	}
	if len(plan.Consumed) != 1 || plan.Consumed[0].UnitID != "rare" {
		t.Fatalf("consumed = %+v, want rare metal before legendary", plan.Consumed)
	}
}

func TestPlanWithTargetRarityRejectsWhenNoEligibleMaterials(t *testing.T) {
	item := metalItem(metalGroup(2))
	units := []Unit{
		{ID: "common", Kind: "material", FormKind: "raw", FormName: "Metal", Name: "Common Metal", Rarity: "Common", Quantity: 5},
	}
	plan := (&Calculator{}).PlanWithTargetRarity(item, units, "Legendary", "")
	if plan.Valid {
		t.Fatalf("expected invalid plan with no legendary stock: %+v", plan)
	}
}
