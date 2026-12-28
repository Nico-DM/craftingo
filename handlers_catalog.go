package main

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

type listFilter struct {
	Q        string
	Category string
	Subtype  string
	Rarity   string
	Trait    string
	Material string
	Source   string
	Magic    string
	Sort     string
	Dir      string
	View     string
	Page     int
	PerPage  int
	Total    int
}

func normalizeCatalogView(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "list") {
		return "list"
	}
	return "cards"
}

// queryExpr joins repeated query parameters into one filter expression so both
// "rarity=Rare&rarity=Uncommon" and "rarity=Rare,Uncommon" work.
func queryExpr(vals []string) string {
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, ", ")
}

func catalogURL(f listFilter, page int) string {
	v := url.Values{}
	if f.Q != "" {
		v.Set("q", f.Q)
	}
	if f.Category != "" {
		v.Set("category", f.Category)
	}
	if f.Subtype != "" {
		v.Set("subtype", f.Subtype)
	}
	if f.Rarity != "" {
		v.Set("rarity", f.Rarity)
	}
	if f.Trait != "" {
		v.Set("trait", f.Trait)
	}
	if f.Material != "" {
		v.Set("material", f.Material)
	}
	if f.Source != "" {
		v.Set("source", f.Source)
	}
	if f.Magic != "" {
		v.Set("magic", f.Magic)
	}
	if f.Sort != "" {
		v.Set("sort", f.Sort)
	}
	if f.Dir != "" {
		v.Set("dir", f.Dir)
	}
	if f.View == "list" {
		v.Set("view", "list")
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if encoded := v.Encode(); encoded != "" {
		return "/?" + encoded
	}
	return "/"
}

func (cfg *apiConfig) handleHome(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	subtypeQuery := q["subtype"]
	if len(subtypeQuery) == 0 {
		subtypeQuery = q["subcategory"]
	}
	f := listFilter{
		Q:        strings.TrimSpace(q.Get("q")),
		Category: queryExpr(q["category"]),
		Subtype:  queryExpr(subtypeQuery),
		Rarity:   queryExpr(q["rarity"]),
		Trait:    queryExpr(q["trait"]),
		Material: queryExpr(q["material"]),
		Source:   queryExpr(q["source"]),
		Magic:    queryExpr(q["magic"]),
		Sort:     q.Get("sort"),
		Dir:      q.Get("dir"),
		View:     normalizeCatalogView(q.Get("view")),
		Page:     1,
		PerPage:  60,
	}
	vis := cfg.visibilityForRequest(r)
	items := vis.filter(cfg.Store.Items())
	match := compileListFilter(f)
	var filtered []catalog.Item
	for _, it := range items {
		if match.matches(it) {
			filtered = append(filtered, it)
		}
	}
	filterGroups, filterPills := buildFilterViews(items, f)
	if f.Q != "" && f.Sort == "" {
		sortByRelevance(filtered, f.Q)
	} else {
		sortItems(filtered, f.Sort, f.Dir)
	}
	f.Total = len(filtered)
	if p := q.Get("page"); p != "" {
		if n, err := parsePositiveInt(p); err == nil {
			f.Page = n
		}
	}
	totalPages := 1
	if f.Total > 0 {
		totalPages = (f.Total + f.PerPage - 1) / f.PerPage
	}
	if f.Page > totalPages {
		f.Page = totalPages
	}
	start := (f.Page - 1) * f.PerPage
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + f.PerPage
	if end > len(filtered) {
		end = len(filtered)
	}
	pageItems := filtered[start:end]
	craftStatus := map[string]int{}
	if _, loggedIn := currentUser(r); loggedIn {
		if working, err := cfg.cartWorkingUnits(r); err == nil && working != nil {
			calc := vis.calculator(cfg.Store)
			for i := range pageItems {
				it := &pageItems[i]
				if it.Recipe == nil || it.Recipe.Kind != "groups" || it.Archetype != nil {
					continue
				}
				res := calc.Evaluate(it, working, 0)
				if res.CanCraft {
					craftStatus[it.ID] = -1
				} else {
					craftStatus[it.ID] = res.MissingAll
				}
			}
		}
	}
	notice := catalogNotice(r)
	cardsFilter := f
	cardsFilter.View = "cards"
	listViewFilter := f
	listViewFilter.View = "list"
	cfg.render(w, r, "home.html", map[string]any{
		"Title":         "Catalog",
		"Filter":        f,
		"CardViewURL":   catalogURL(cardsFilter, f.Page),
		"ListViewURL":   catalogURL(listViewFilter, f.Page),
		"Items":         pageItems,
		"CraftStatus":   craftStatus,
		"CatalogNotice": notice,
		"CatalogHidden": notice != "",
		"FilterGroups":  filterGroups,
		"FilterPills":   filterPills,
		"PrevPage":      f.Page - 1,
		"NextPage":      f.Page + 1,
		"PrevURL":       catalogURL(f, f.Page-1),
		"NextURL":       catalogURL(f, f.Page+1),
		"HasPrev":       start > 0,
		"HasNext":       end < len(filtered),
		"Start":         start + 1,
		"End":           end,
		"TotalPages":    totalPages,
	})
}

func (cfg *apiConfig) handleItem(w http.ResponseWriter, r *http.Request) {
	vis := cfg.visibilityForRequest(r)
	it, ok := cfg.Store.Item(chi.URLParam(r, "id"))
	if !ok || !vis.visible(it) {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	usedBy := vis.filterPtrs(cfg.Store.UsedBy(it.ID))
	var variants []*catalog.Item
	all := cfg.Store.Items()
	for i := range all {
		cand := &all[i]
		if cand.ID == it.ID {
			continue
		}
		if !vis.visible(cand) {
			continue
		}
		// A variant page shows its siblings; a base page shows its variants.
		if it.VariantOf != nil {
			if cand.VariantOf != nil && *cand.VariantOf == *it.VariantOf {
				variants = append(variants, cand)
			}
		} else if cand.VariantOf != nil && strings.EqualFold(*cand.VariantOf, it.Name) {
			variants = append(variants, cand)
		}
	}
	var baseItem *catalog.Item
	if it.VariantOf != nil {
		if base, ok := cfg.Store.ItemByName(*it.VariantOf); ok && vis.visible(base) {
			baseItem = base
		}
	}
	cfg.render(w, r, "item.html", map[string]any{
		"Title":    it.DisplayName(),
		"Item":     it,
		"UsedBy":   usedBy,
		"Variants": variants,
		"BaseItem": baseItem,
	})
}

func parsePositiveInt(s string) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errBadInt
		}
		n = n*10 + int(c-'0')
	}
	if n < 1 {
		return 0, errBadInt
	}
	return n, nil
}

var errBadInt = &badIntError{}

type badIntError struct{}

func (*badIntError) Error() string { return "not a positive integer" }
