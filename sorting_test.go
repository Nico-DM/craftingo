package main

import (
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
)

func subtype(s string) *string { return &s }

func TestWeaponSubtypeOrder(t *testing.T) {
	items := []catalog.Item{
		{Name: "Firearm", Category: "Weapon", Subtype: subtype("Firearm")},
		{Name: "Martial Ranged", Category: "Weapon", Subtype: subtype("Martial Ranged")},
		{Name: "Martial Melee", Category: "Weapon", Subtype: subtype("Martial Melee")},
		{Name: "Simple Ranged", Category: "Weapon", Subtype: subtype("Simple Ranged")},
		{Name: "Simple Melee", Category: "Weapon", Subtype: subtype("Simple Melee")},
	}
	sortItems(items, "category", "")

	want := []string{"Simple Melee", "Simple Ranged", "Martial Melee", "Martial Ranged", "Firearm"}
	for i, w := range want {
		if items[i].Name != w {
			t.Fatalf("weapon order[%d] = %q, want %q", i, items[i].Name, w)
		}
	}
}

func TestArmorSubtypeOrder(t *testing.T) {
	items := []catalog.Item{
		{Name: "Heavy", Category: "Armor", Subtype: subtype("Heavy")},
		{Name: "Light", Category: "Armor", Subtype: subtype("Light")},
		{Name: "Medium", Category: "Armor", Subtype: subtype("Medium")},
	}
	sortItems(items, "category", "")

	want := []string{"Light", "Medium", "Heavy"}
	for i, w := range want {
		if items[i].Name != w {
			t.Fatalf("armor order[%d] = %q, want %q", i, items[i].Name, w)
		}
	}
}

func TestUnitCategorySubtypeOrder(t *testing.T) {
	units := []crafting.Unit{
		{Kind: "crafted", Category: "Weapon", Subtype: "Firearm", Name: "Firearm"},
		{Kind: "crafted", Category: "Weapon", Subtype: "Martial Melee", Name: "Martial Melee"},
		{Kind: "crafted", Category: "Weapon", Subtype: "Simple Melee", Name: "Simple Melee"},
		{Kind: "crafted", Category: "Weapon", Subtype: "Martial Ranged", Name: "Martial Ranged"},
		{Kind: "crafted", Category: "Weapon", Subtype: "Simple Ranged", Name: "Simple Ranged"},
	}
	sortUnits(units, "category", "")

	want := []string{"Simple Melee", "Simple Ranged", "Martial Melee", "Martial Ranged", "Firearm"}
	for i, w := range want {
		if units[i].Name != w {
			t.Fatalf("unit order[%d] = %q, want %q", i, units[i].Name, w)
		}
	}
}
