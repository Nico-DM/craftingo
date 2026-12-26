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
	Rarity   string
	Source   string
	Magic    string
	Sort     string
	Dir      string
	Page     int
	PerPage  int
	Total    int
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
	if f.Rarity != "" {
		v.Set("rarity", f.Rarity)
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
	f := listFilter{
		Q:        strings.TrimSpace(q.Get("q")),
		Category: queryExpr(q["category"]),
		Rarity:   queryExpr(q["rarity"]),
		Source:   queryExpr(q["source"]),
		Magic:    queryExpr(q["magic"]),
		Sort:     q.Get("sort"),
		Dir:      q.Get("dir"),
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
	sortItems(filtered, f.Sort, f.Dir)
	f.Total = len(filtered)
	if p := q.Get("page"); p != "" {
		if n, err := parsePositiveInt(p); err == nil {
			f.Page = n
		}
	}
	start := (f.Page - 1) * f.PerPage
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + f.PerPage
	if end > len(filtered) {
		end = len(filtered)
	}
	notice := catalogNotice(r)
	cfg.render(w, r, "home.html", map[string]any{
		"Title":         "Catalog",
		"Filter":        f,
		"Items":         filtered[start:end],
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
	})
}

func (cfg *apiConfig) handleItem(w http.ResponseWriter, r *http.Request) {
	vis := cfg.visibilityForRequest(r)
	it, ok := cfg.Store.Item(chi.URLParam(r, "id"))
	if !ok || !vis.visible(it) {
		http.NotFound(w, r)
		return
	}
	usedBy := vis.filterPtrs(cfg.Store.UsedBy(it.ID))
	var variants []*catalog.Item
	if it.VariantOf != nil {
		all := cfg.Store.Items()
		for i := range all {
			cand := &all[i]
			if cand.ID == it.ID || cand.VariantOf == nil || *cand.VariantOf != *it.VariantOf {
				continue
			}
			if !vis.visible(cand) {
				continue
			}
			variants = append(variants, cand)
		}
	}
	cfg.render(w, r, "item.html", map[string]any{
		"Title":    it.DisplayName(),
		"Item":     it,
		"UsedBy":   usedBy,
		"Variants": variants,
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
