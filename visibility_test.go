package main

import (
	"testing"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

func TestCatalogVisibilityRequiresCampaign(t *testing.T) {
	visible := &catalog.Item{ID: "visible", Visible: true}
	if (catalogVisibility{}).visible(visible) {
		t.Fatal("zero visibility should hide the whole catalog")
	}
}

func TestCatalogVisibilityCampaignOverrides(t *testing.T) {
	vis := catalogVisibility{loaded: true, overrides: map[string]bool{
		"hidden":   false,
		"revealed": true,
	}}
	if !vis.visible(&catalog.Item{ID: "default", Visible: true}) {
		t.Fatal("item without an override should use the dataset default")
	}
	if vis.visible(&catalog.Item{ID: "hidden", Visible: true}) {
		t.Fatal("campaign override should hide an otherwise visible item")
	}
	if !vis.visible(&catalog.Item{ID: "revealed", Visible: false}) {
		t.Fatal("campaign override should reveal an otherwise hidden item")
	}
}

func TestCatalogVisibilityDMSeesEverything(t *testing.T) {
	vis := catalogVisibility{loaded: true, all: true}
	if !vis.visible(&catalog.Item{ID: "hidden", Visible: false}) {
		t.Fatal("a DM should see hidden items")
	}
}

func TestEffectiveItemVisibleUsesOverride(t *testing.T) {
	it := &catalog.Item{ID: "item", Visible: true}
	if effectiveItemVisible(it, map[string]bool{"item": false}) {
		t.Fatal("override should win over the dataset default")
	}
	if !effectiveItemVisible(it, nil) {
		t.Fatal("missing override should fall back to the dataset default")
	}
}
