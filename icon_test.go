package main

import "testing"

func TestGlyphsCoverCatalogVocabulary(t *testing.T) {
	for _, form := range rawForms {
		if formGlyph(form) == "" {
			t.Errorf("missing glyph for raw form %q", form)
		}
	}
	for _, trait := range traits {
		if traitGlyph(trait) == "" {
			t.Errorf("missing glyph for trait %q", trait)
		}
	}
	categories := []string{
		"Wondrous Item", "Weapon", "Gear", "Armor", "Potion", "Tools", "Rod",
		"Ammunition", "Ring", "Scroll", "Wand", "Staff", "Poison", "Container",
		"Focus", "Tack and Harness", "Shield", "Food and Drink",
	}
	for _, category := range categories {
		if categoryGlyph(category) == "" {
			t.Errorf("missing glyph for category %q", category)
		}
	}
	for _, subtype := range []string{"Instrument", "Gaming Set", "Tattoo"} {
		if got := subtypeGlyph(subtype); got != "" {
			t.Errorf("subtypeGlyph(%q) = %q, want empty", subtype, got)
		}
	}
	if got := categoryGlyph("Instrument"); got != "" {
		t.Errorf("categoryGlyph(Instrument) = %q, want empty", got)
	}
	if got := traitGlyph("Pyschic"); got == "" {
		t.Error("missing glyph for legacy trait spelling")
	}
	if got := formGlyph("Unknown"); got != "" {
		t.Errorf("unknown form glyph = %q, want empty", got)
	}
}
