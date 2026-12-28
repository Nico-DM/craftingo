package main

import (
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

type filterGroupView struct {
	Key     string
	Label   string
	Options []filterOptionView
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
	rarities := catalogRarities(items)
	sources := distinctItemValues(items, func(it catalog.Item) string { return it.Source })

	catSpecs := filterOptionSpecs(categories, func(v string) string { return v }, normFilterValue)
	rarSpecs := filterOptionSpecs(rarities, func(v string) string { return v }, normFilterValue)
	srcSpecs := filterOptionSpecs(sources, sourceFilterLabel, normalizeSourceFilter)
	magicSpecs := []filterOptionSpec{
		{value: "magic", label: "Magic", title: "Magic items", key: normalizeMagicFilter("magic")},
		{value: "mundane", label: "Mundane", title: "Non-magical items", key: normalizeMagicFilter("mundane")},
	}

	baseFilter := compileListFilter(f)
	groups := []filterGroupView{
		buildFilterGroupView(items, f, baseFilter, "category", "Category", f.Category, normFilterValue, catSpecs),
		buildFilterGroupView(items, f, baseFilter, "rarity", "Rarity", f.Rarity, normFilterValue, rarSpecs),
		buildFilterGroupView(items, f, baseFilter, "source", "Source", f.Source, normalizeSourceFilter, srcSpecs),
		buildFilterGroupView(items, f, baseFilter, "magic", "Magic", f.Magic, normalizeMagicFilter, magicSpecs),
	}

	var pills []filterPillView
	pills = append(pills, buildFilterPills(f, "category", f.Category, normFilterValue, catSpecs)...)
	pills = append(pills, buildFilterPills(f, "rarity", f.Rarity, normFilterValue, rarSpecs)...)
	pills = append(pills, buildFilterPills(f, "source", f.Source, normalizeSourceFilter, srcSpecs)...)
	pills = append(pills, buildFilterPills(f, "magic", f.Magic, normalizeMagicFilter, magicSpecs)...)
	return groups, pills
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
		if key == "category" {
			icon = categoryGlyph(s.value)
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
	case "rarity":
		c.rarity = only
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
			if field == "category" {
				icon = categoryGlyph(spec.value)
			}
		} else if field == "category" {
			icon = categoryGlyph(term.text)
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
	case "rarity":
		f.Rarity = value
	case "source":
		f.Source = value
	case "magic":
		f.Magic = value
	}
	return f
}
