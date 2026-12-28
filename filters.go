package main

import (
	"regexp"
	"strings"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

// valueFilter is a compiled include/exclude set for one catalog field. An empty
// include set matches every value not explicitly excluded.
type valueFilter struct {
	include map[string]bool
	exclude map[string]bool
}

func (f valueFilter) matches(value string) bool {
	return f.matchesAny([]string{value})
}

// matchesAny applies an include/exclude filter to a multi-valued field. An
// excluded value vetoes the item; otherwise any included value matches.
func (f valueFilter) matchesAny(values []string) bool {
	for _, value := range values {
		if f.exclude[normFilterValue(value)] {
			return false
		}
	}
	if len(f.include) == 0 {
		return true
	}
	for _, value := range values {
		if f.include[normFilterValue(value)] {
			return true
		}
	}
	return false
}

// normFilterValue lowercases, trims, collapses whitespace and drops apostrophes
// so "Player's Handbook" matches "players handbook".
func normFilterValue(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("'", "", "\u2019", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

var sourceFilterAliases = map[string]string{
	"phb":   "players handbook",
	"phb14": "players handbook",
	"dmg":   "dungeon masters guide",
	"dmg14": "dungeon masters guide",
	"xge":   "xanathars guide to everything",
	"xgte":  "xanathars guide to everything",
	"tce":   "tashas cauldron of everything",
	"ftd":   "fizbans treasury of dragons",
	"cm":    "combat module",
}

func normalizeSourceFilter(s string) string {
	n := normFilterValue(s)
	if canonical, ok := sourceFilterAliases[n]; ok {
		return canonical
	}
	return n
}

var sourceFilterShortLabels = map[string]string{
	"players handbook":              "PHB",
	"dungeon masters guide":         "DMG",
	"xanathars guide to everything": "XGE",
	"tashas cauldron of everything": "TCE",
	"fizbans treasury of dragons":   "FTD",
	"combat module":                 "CM",
}

func sourceFilterLabel(source string) string {
	if label, ok := sourceFilterShortLabels[normFilterValue(source)]; ok {
		return label
	}
	return source
}

func normalizeMagicFilter(s string) string {
	n := normFilterValue(s)
	compact := strings.NewReplacer(" ", "", "-", "").Replace(n)
	switch compact {
	case "magic", "magical", "yes", "true", "1":
		return "magic"
	case "mundane", "nonmagic", "nonmagical", "no", "false", "0":
		return "mundane"
	}
	return n
}

// filterSeparatorRe matches the separators accepted inside one filter value:
// commas, semicolons, pipes, and the words "or" / "nor".
var filterSeparatorRe = regexp.MustCompile(`(?i)\s*(?:[,;|]\s*|\b(?:or|nor)\b\s*)`)

type filterTerm struct {
	text   string
	negate bool
}

// splitFilterTerms parses an expression such as "not PHB nor TCE" or
// "uncommon or rare or very rare" into positive and negated terms.
func splitFilterTerms(raw string) []filterTerm {
	var terms []filterTerm
	rest := raw
	negateNext := false
	for {
		loc := filterSeparatorRe.FindStringIndex(rest)
		part := rest
		sep := ""
		if loc != nil {
			part = rest[:loc[0]]
			sep = strings.ToLower(strings.TrimSpace(rest[loc[0]:loc[1]]))
			rest = rest[loc[1]:]
		}
		pending := negateNext
		negateNext = false
		if term, ok := parseFilterTerm(part, pending); ok {
			terms = append(terms, term)
		}
		if loc == nil {
			break
		}
		if sep == "nor" {
			negateNext = true
		}
	}
	return terms
}

func parseFilterTerm(raw string, negate bool) (filterTerm, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return filterTerm{}, false
	}
	lower := strings.ToLower(s)
	if lower == "not" {
		return filterTerm{}, false
	}
	switch {
	case strings.HasPrefix(lower, "not "):
		negate = true
		s = strings.TrimSpace(s[len("not "):])
	case strings.HasPrefix(s, "!"):
		negate = true
		s = strings.TrimSpace(s[1:])
	case strings.HasPrefix(s, "-"):
		negate = true
		s = strings.TrimSpace(s[1:])
	}
	if s == "" {
		return filterTerm{}, false
	}
	return filterTerm{text: s, negate: negate}, true
}

func isAnyFilterTerm(lower string) bool {
	switch lower {
	case "any", "all", "*":
		return true
	}
	return strings.HasPrefix(lower, "any ") || strings.HasPrefix(lower, "all ")
}

func parseValueFilter(raw string, normalize func(string) string) valueFilter {
	f := valueFilter{include: map[string]bool{}, exclude: map[string]bool{}}
	if normalize == nil {
		normalize = normFilterValue
	}
	for _, term := range splitFilterTerms(raw) {
		if isAnyFilterTerm(strings.ToLower(strings.TrimSpace(term.text))) {
			f.include = map[string]bool{}
			continue
		}
		key := normalize(term.text)
		if key == "" {
			continue
		}
		if term.negate {
			f.exclude[key] = true
		} else {
			f.include[key] = true
		}
	}
	return f
}

// itemFilter holds the compiled form of a listFilter.
type itemFilter struct {
	q        string
	category valueFilter
	subtype  valueFilter
	rarity   valueFilter
	trait    valueFilter
	material valueFilter
	source   valueFilter
	magic    valueFilter
}

func compileListFilter(f listFilter) itemFilter {
	return itemFilter{
		q:        strings.ToLower(strings.TrimSpace(f.Q)),
		category: parseValueFilter(f.Category, normFilterValue),
		subtype:  parseValueFilter(f.Subtype, normFilterValue),
		rarity:   parseValueFilter(f.Rarity, normFilterValue),
		trait:    parseValueFilter(f.Trait, normFilterValue),
		material: parseValueFilter(f.Material, normFilterValue),
		source:   parseValueFilter(f.Source, normalizeSourceFilter),
		magic:    parseValueFilter(f.Magic, normalizeMagicFilter),
	}
}

// itemRecipeTraits lists the trait requirements mentioned by any option of the
// item's recipe. A recipe with a Fiery alternative counts as requiring Fiery.
func itemRecipeTraits(it catalog.Item) []string {
	if it.Recipe == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, g := range it.Recipe.Groups {
		for _, o := range g.Options {
			for _, trait := range o.Traits {
				trait = strings.TrimSpace(trait)
				key := normFilterValue(trait)
				if key == "" || seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, trait)
			}
		}
	}
	return out
}

// itemRecipeRawForms lists the raw forms a recipe can accept. An option that
// takes any raw material (Material) accepts every raw form.
func itemRecipeRawForms(it catalog.Item) []string {
	if it.Recipe == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		key := normFilterValue(name)
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	for _, g := range it.Recipe.Groups {
		for _, o := range g.Options {
			if o.AnyRaw {
				for _, form := range rawForms {
					add(form)
				}
			}
			for _, f := range o.Forms {
				if f.Kind == "raw" {
					add(f.Name)
				}
			}
		}
	}
	return out
}

// matchesQuery reports whether the item contains q in a searchable field:
// name, category, subtype, source, tags, or description.
func matchesQuery(it catalog.Item, q string) bool {
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(it.Name), q) ||
		strings.Contains(strings.ToLower(it.Category), q) ||
		strings.Contains(strings.ToLower(deref(it.Subtype)), q) ||
		strings.Contains(strings.ToLower(it.Source), q) ||
		strings.Contains(strings.ToLower(deref(it.Description)), q) {
		return true
	}
	for _, tag := range it.IntrinsicTags {
		if strings.Contains(strings.ToLower(tag), q) {
			return true
		}
	}
	return false
}

// relevanceScore ranks a search match: name matches beat type/tag/description
// matches, and exact/prefix name matches beat substring matches.
func relevanceScore(it catalog.Item, q string) int {
	if q == "" {
		return 0
	}
	name := strings.ToLower(it.Name)
	score := 0
	switch {
	case name == q:
		score = 120
	case strings.HasPrefix(name, q):
		score = 100
	case strings.Contains(name, q):
		score = 80
	}
	if strings.Contains(strings.ToLower(it.Category), q) {
		score += 35
	}
	if strings.Contains(strings.ToLower(deref(it.Subtype)), q) {
		score += 30
	}
	for _, tag := range it.IntrinsicTags {
		if strings.EqualFold(tag, q) {
			score += 45
		} else if strings.Contains(strings.ToLower(tag), q) {
			score += 25
		}
	}
	if strings.Contains(strings.ToLower(it.Source), q) {
		score += 15
	}
	if strings.Contains(strings.ToLower(deref(it.Description)), q) {
		score += 10
	}
	return score
}

func (f itemFilter) matches(it catalog.Item) bool {
	if !matchesQuery(it, f.q) {
		return false
	}
	if !f.category.matches(it.Category) {
		return false
	}
	if !f.subtype.matchesAny(itemSubtypeFilterValues(it)) {
		return false
	}
	if !f.rarity.matches(it.Rarity) {
		return false
	}
	if !f.trait.matchesAny(itemRecipeTraits(it)) {
		return false
	}
	if !f.material.matchesAny(itemRecipeRawForms(it)) {
		return false
	}
	if !f.source.matches(it.Source) {
		return false
	}
	magic := "mundane"
	if it.Magic {
		magic = "magic"
	}
	return f.magic.matches(magic)
}

// itemSubtypeFacets splits weapon subtypes into their independent traits so
// "Simple Melee" belongs to both Simple and Melee filters. Other categories
// keep their subtype as one value.
func itemSubtypeFacets(it catalog.Item) []string {
	raw := strings.TrimSpace(deref(it.Subtype))
	if raw == "" {
		return nil
	}
	if !strings.EqualFold(it.Category, "Weapon") {
		return []string{raw}
	}
	switch strings.ToLower(raw) {
	case "simple melee":
		return []string{"Simple", "Melee"}
	case "simple ranged":
		return []string{"Simple", "Ranged"}
	case "martial melee":
		return []string{"Martial", "Melee"}
	case "martial ranged":
		return []string{"Martial", "Ranged"}
	case "firearm":
		return []string{"Firearm", "Ranged"}
	}
	return []string{raw}
}

// itemSubtypeFilterValues keeps the raw subtype for backward-compatible
// combined filters such as "Simple Melee" alongside the split facets.
func itemSubtypeFilterValues(it catalog.Item) []string {
	facets := itemSubtypeFacets(it)
	raw := strings.TrimSpace(deref(it.Subtype))
	if raw == "" || containsString(facets, raw) {
		return facets
	}
	return append([]string{raw}, facets...)
}
