package main

import (
	"sort"
	"strings"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

type filterOptionView struct {
	Value string
	Label string
	Title string
	Icon  string
	State string
	Count int
}

type filterSectionView struct {
	Label   string
	Options []filterOptionView
}

type filterGroupView struct {
	Key      string
	Label    string
	Options  []filterOptionView
	Sections []filterSectionView
}

type filterPillView struct {
	Label     string
	Title     string
	Icon      string
	Negative  bool
	RemoveURL string
}

type filterOptionSpec struct {
	value string
	label string
	title string
	key   string
}

func buildFilterViews(items []catalog.Item, f listFilter) ([]filterGroupView, []filterPillView) {
	categories := distinctItemValues(items, func(it catalog.Item) string { return it.Category })
	subtypes := distinctItemSubtypes(items)
	rarities := catalogRarities(items)
	traitValues := distinctItemRecipeTraits(items)
	materialValues := distinctItemRecipeRawForms(items)
	sources := distinctItemValues(items, func(it catalog.Item) string { return it.Source })

	catSpecs := filterOptionSpecs(categories, func(v string) string { return v }, normFilterValue)
	subSpecs := filterOptionSpecs(subtypes, func(v string) string { return v }, normFilterValue)
	rarSpecs := filterOptionSpecs(rarities, func(v string) string { return v }, normFilterValue)
	traitSpecs := filterOptionSpecs(traitValues, func(v string) string { return v }, normFilterValue)
	materialSpecs := filterOptionSpecs(materialValues, func(v string) string { return v }, normFilterValue)
	srcSpecs := filterOptionSpecs(sources, sourceFilterLabel, normalizeSourceFilter)
	magicSpecs := []filterOptionSpec{
		{value: "magic", label: "Magic", title: "Magic items", key: normalizeMagicFilter("magic")},
		{value: "mundane", label: "Mundane", title: "Non-magical items", key: normalizeMagicFilter("mundane")},
	}

	baseFilter := compileListFilter(f)
	subtypeGroup := buildFilterGroupView(items, f, baseFilter, "subtype", "Subtype", f.Subtype, normFilterValue, subSpecs)
	subtypeGroup.Sections = buildSubtypeSections(items, subSpecs, subtypeGroup.Options)
	groups := []filterGroupView{
		buildFilterGroupView(items, f, baseFilter, "category", "Category", f.Category, normFilterValue, catSpecs),
		subtypeGroup,
		buildFilterGroupView(items, f, baseFilter, "rarity", "Rarity", f.Rarity, normFilterValue, rarSpecs),
		buildFilterGroupView(items, f, baseFilter, "trait", "Trait", f.Trait, normFilterValue, traitSpecs),
		buildFilterGroupView(items, f, baseFilter, "material", "Raw material", f.Material, normFilterValue, materialSpecs),
		buildFilterGroupView(items, f, baseFilter, "source", "Source", f.Source, normalizeSourceFilter, srcSpecs),
		buildFilterGroupView(items, f, baseFilter, "magic", "Magic", f.Magic, normalizeMagicFilter, magicSpecs),
	}

	var pills []filterPillView
	pills = append(pills, buildFilterPills(f, "category", f.Category, normFilterValue, catSpecs)...)
	pills = append(pills, buildFilterPills(f, "subtype", f.Subtype, normFilterValue, subSpecs)...)
	pills = append(pills, buildFilterPills(f, "rarity", f.Rarity, normFilterValue, rarSpecs)...)
	pills = append(pills, buildFilterPills(f, "trait", f.Trait, normFilterValue, traitSpecs)...)
	pills = append(pills, buildFilterPills(f, "material", f.Material, normFilterValue, materialSpecs)...)
	pills = append(pills, buildFilterPills(f, "source", f.Source, normalizeSourceFilter, srcSpecs)...)
	pills = append(pills, buildFilterPills(f, "magic", f.Magic, normalizeMagicFilter, magicSpecs)...)
	return groups, pills
}

// distinctItemRecipeTraits returns the recipe trait requirements present in the
// catalog, sorted alphabetically.
func distinctItemRecipeTraits(items []catalog.Item) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		for _, trait := range itemRecipeTraits(it) {
			key := normFilterValue(trait)
			if key != "" && !seen[key] {
				seen[key] = true
				out = append(out, trait)
			}
		}
	}
	sort.Strings(out)
	return out
}

// distinctItemRecipeRawForms returns the raw forms accepted by catalog recipes,
// sorted alphabetically.
func distinctItemRecipeRawForms(items []catalog.Item) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		for _, form := range itemRecipeRawForms(it) {
			key := normFilterValue(form)
			if key != "" && !seen[key] {
				seen[key] = true
				out = append(out, form)
			}
		}
	}
	sort.Strings(out)
	return out
}

// distinctItemSubtypes returns the split subtype facet values present in the
// catalog, sorted alphabetically.
func distinctItemSubtypes(items []catalog.Item) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		for _, sub := range itemSubtypeFacets(it) {
			if sub != "" && !seen[sub] {
				seen[sub] = true
				out = append(out, sub)
			}
		}
	}
	sort.Strings(out)
	return out
}

// subtypeCategories maps each subtype facet to the categories it belongs to,
// so the UI can group subtype options under their parent categories.
func subtypeCategories(items []catalog.Item) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, it := range items {
		if it.Category == "" {
			continue
		}
		for _, sub := range itemSubtypeFacets(it) {
			if sub == "" {
				continue
			}
			if out[sub] == nil {
				out[sub] = map[string]bool{}
			}
			out[sub][it.Category] = true
		}
	}
	return out
}

func buildSubtypeSections(items []catalog.Item, specs []filterOptionSpec, options []filterOptionView) []filterSectionView {
	assoc := subtypeCategories(items)
	optionByKey := make(map[string]filterOptionView, len(options))
	for _, opt := range options {
		optionByKey[normFilterValue(opt.Value)] = opt
	}
	categorySpecs := map[string][]filterOptionSpec{}
	for _, spec := range specs {
		for category := range assoc[spec.value] {
			categorySpecs[category] = append(categorySpecs[category], spec)
		}
	}
	categories := make([]string, 0, len(categorySpecs))
	for category := range categorySpecs {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	sections := make([]filterSectionView, 0, len(categories))
	for _, category := range categories {
		sectionOptions := make([]filterOptionView, 0, len(categorySpecs[category]))
		for _, spec := range categorySpecs[category] {
			sectionOptions = append(sectionOptions, optionByKey[spec.key])
		}
		sections = append(sections, filterSectionView{Label: category, Options: sectionOptions})
	}
	return sections
}

func filterOptionSpecs(values []string, labelFn func(string) string, normalize func(string) string) []filterOptionSpec {
	out := make([]filterOptionSpec, 0, len(values))
	for _, v := range values {
		out = append(out, filterOptionSpec{value: v, label: labelFn(v), title: v, key: normalize(v)})
	}
	return out
}

func buildFilterGroupView(items []catalog.Item, f listFilter, base itemFilter, key, label, raw string, normalize func(string) string, specs []filterOptionSpec) filterGroupView {
	vf := parseValueFilter(raw, normalize)
	opts := make([]filterOptionView, 0, len(specs))
	for _, s := range specs {
		state := "off"
		if vf.exclude[s.key] {
			state = "neg"
		} else if vf.include[s.key] {
			state = "pos"
		}
		count := countFilterOption(items, base, key, s.key)
		icon := ""
		switch key {
		case "category":
			icon = categoryGlyph(s.value)
		case "subtype":
			icon = subtypeGlyph(s.value)
		case "trait":
			icon = traitGlyph(s.value)
		case "material":
			icon = formGlyph(s.value)
		}
		opts = append(opts, filterOptionView{Value: s.value, Label: s.label, Title: s.title, Icon: icon, State: state, Count: count})
	}
	return filterGroupView{Key: key, Label: label, Options: opts}
}

// countFilterOption counts items matching the other active filters when this
// option is the only selection in its group, so the user sees the result size
// each option would produce.
func countFilterOption(items []catalog.Item, base itemFilter, field, key string) int {
	c := base
	only := valueFilter{include: map[string]bool{key: true}, exclude: map[string]bool{}}
	switch field {
	case "category":
		c.category = only
	case "subtype":
		c.subtype = only
	case "rarity":
		c.rarity = only
	case "trait":
		c.trait = only
	case "material":
		c.material = only
	case "source":
		c.source = only
	case "magic":
		c.magic = only
	}
	n := 0
	for i := range items {
		if c.matches(items[i]) {
			n++
		}
	}
	return n
}

func buildFilterPills(base listFilter, field, raw string, normalize func(string) string, specs []filterOptionSpec) []filterPillView {
	terms := splitFilterTerms(raw)
	byKey := make(map[string]filterOptionSpec, len(specs))
	for _, s := range specs {
		byKey[s.key] = s
	}
	out := make([]filterPillView, 0, len(terms))
	for i, term := range terms {
		label, title := term.text, term.text
		icon := ""
		if spec, ok := byKey[normalize(term.text)]; ok {
			label, title = spec.label, spec.title
			switch field {
			case "category":
				icon = categoryGlyph(spec.value)
			case "subtype":
				icon = subtypeGlyph(spec.value)
			case "trait":
				icon = traitGlyph(spec.value)
			case "material":
				icon = formGlyph(spec.value)
			}
		} else {
			switch field {
			case "category":
				icon = categoryGlyph(term.text)
			case "subtype":
				icon = subtypeGlyph(term.text)
			case "trait":
				icon = traitGlyph(term.text)
			case "material":
				icon = formGlyph(term.text)
			}
		}
		remaining := make([]filterTerm, 0, len(terms)-1)
		remaining = append(remaining, terms[:i]...)
		remaining = append(remaining, terms[i+1:]...)
		next := setFilterField(base, field, serializeFilterTerms(remaining))
		out = append(out, filterPillView{
			Label:     label,
			Title:     title,
			Icon:      icon,
			Negative:  term.negate,
			RemoveURL: catalogURL(next, 1),
		})
	}
	return out
}

func serializeFilterTerms(terms []filterTerm) string {
	parts := make([]string, 0, len(terms))
	for _, t := range terms {
		text := strings.TrimSpace(t.text)
		if text == "" {
			continue
		}
		if t.negate {
			text = "!" + text
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, ", ")
}

func setFilterField(f listFilter, field, value string) listFilter {
	switch field {
	case "category":
		f.Category = value
	case "subtype":
		f.Subtype = value
	case "rarity":
		f.Rarity = value
	case "trait":
		f.Trait = value
	case "material":
		f.Material = value
	case "source":
		f.Source = value
	case "magic":
		f.Magic = value
	}
	return f
}
