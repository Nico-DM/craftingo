package main

import (
	"html/template"
	"testing"
)

func TestTemplatesParse(t *testing.T) {
	funcs := template.FuncMap{
		"rarityClass":   rarityClass,
		"join":          joinNonEmpty,
		"hasPrefix":     hasPrefix,
		"markdown":      markdownText,
		"add":           func(a, b int) int { return a + b },
		"formatTime":    formatTime,
		"formGlyph":     formGlyph,
		"traitGlyph":    traitGlyph,
		"categoryGlyph": categoryGlyph,
		"subtypeGlyph":  subtypeGlyph,
		"deref":         deref,
		"unitName":      func(id, name string) string { return name },
	}
	tmpl, err := template.New("").Funcs(funcs).ParseFS(templateFiles, "templates/*.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	for _, name := range []string{"error.html", "help.html", "home.html", "inventory.html", "requests.html", "admin_item.html", "admin_items.html", "admin_users.html"} {
		if tmpl.Lookup(name) == nil {
			t.Errorf("template %q not found", name)
		}
	}
}
