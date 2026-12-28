package main

import "strings"

// Tiny glyphs used to mark raw forms, traits and item categories in the UI.
// They are plain Unicode/emoji characters so the app stays asset-free: templates
// wrap them in a decorative span and keep the text label next to them.

var rawFormGlyphs = map[string]string{
	"bone":    "🦴",
	"fluid":   "💧",
	"food":    "🍞",
	"glass":   "🪟",
	"hide":    "🧥",
	"metal":   "⚙️",
	"mineral": "💎",
	"textile": "🧵",
	"wood":    "🪵",
}

var traitGlyphs = map[string]string{
	"acidic":      "☣️",
	"chaotic":     "🎲",
	"cold":        "❄️",
	"dimensional": "🌀",
	"fiendish":    "😈",
	"fiery":       "🔥",
	"forceful":    "💥",
	"inert":       "🪨",
	"lightning":   "⚡",
	"mercurial":   "🌊",
	"necrotic":    "💀",
	"phantasmal":  "🧚",
	"poisonous":   "🧪",
	"psychic":     "🧠",
	"pyschic":     "🧠",
	"radiant":     "☀️",
	"theurgic":    "📖",
	"thundering":  "🔊",
	"vital":       "❤️",
	"void":        "🕳️",
	"zephyrous":   "🌬️",
}

var categoryGlyphs = map[string]string{
	"ammunition":       "🏹",
	"armor":            "🦺",
	"container":        "📦",
	"focus":            "🔮",
	"food and drink":   "🍗",
	"gear":             "🎒",
	"poison":           "☠️",
	"potion":           "🧪",
	"ring":             "💍",
	"rod":              "🔱",
	"scroll":           "📜",
	"shield":           "🛡️",
	"staff":            "🎋",
	"tack and harness": "🐴",
	"tools":            "🔧",
	"wand":             "🪄",
	"weapon":           "⚔️",
	"wondrous item":    "✨",
}

var subtypeGlyphs = map[string]string{
	"gaming set": "🎲",
	"instrument": "🎸",
	"tattoo":     "🖋️",
}

func glyphFor(glyphs map[string]string, name string) string {
	return glyphs[strings.ToLower(strings.TrimSpace(name))]
}

func formGlyph(name string) string {
	return glyphFor(rawFormGlyphs, name)
}

func traitGlyph(name string) string {
	return glyphFor(traitGlyphs, name)
}

func subtypeGlyph(name string) string {
	return glyphFor(subtypeGlyphs, name)
}

// categoryGlyph resolves an item category, falling back to a subtype glyph for
// generic category names such as the "Instrument" base.
func categoryGlyph(name string) string {
	if g := glyphFor(categoryGlyphs, name); g != "" {
		return g
	}
	return subtypeGlyph(name)
}
