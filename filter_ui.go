package main

import (
	"strings"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

type filterOptionView struct {
	Value string
	Label string
	Title string
	State string
}

type filterGroupView struct {
	Key     string
	Label   string
	Options []filterOptionView
}

type filterPillView struct {
	Label     string
	Title     string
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

	groups := []filterGroupView{
		buildFilterGroupView("category", "Category", f.Category, normFilterValue, catSpecs),
		buildFilterGroupView("rarity", "Rarity", f.Rarity, normFilterValue, rarSpecs),
		buildFilterGroupView("source", "Source", f.Source, normalizeSourceFilter, srcSpecs),
		buildFilterGroupView("magic", "Magic", f.Magic, normalizeMagicFilter, magicSpecs),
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

func buildFilterGroupView(key, label, raw string, normalize func(string) string, specs []filterOptionSpec) filterGroupView {
	vf := parseValueFilter(raw, normalize)
	opts := make([]filterOptionView, 0, len(specs))
	for _, s := range specs {
		state := "off"
		if vf.exclude[s.key] {
			state = "neg"
		} else if vf.include[s.key] {
			state = "pos"
		}
		opts = append(opts, filterOptionView{Value: s.value, Label: s.label, Title: s.title, State: state})
	}
	return filterGroupView{Key: key, Label: label, Options: opts}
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
		if spec, ok := byKey[normalize(term.text)]; ok {
			label, title = spec.label, spec.title
		}
		remaining := make([]filterTerm, 0, len(terms)-1)
		remaining = append(remaining, terms[:i]...)
		remaining = append(remaining, terms[i+1:]...)
		next := setFilterField(base, field, serializeFilterTerms(remaining))
		out = append(out, filterPillView{
			Label:     label,
			Title:     title,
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
