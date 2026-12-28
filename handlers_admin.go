package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/go-chi/chi"
	"github.com/google/uuid"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/database"
)

func (cfg *apiConfig) handleAdmin(w http.ResponseWriter, r *http.Request) {
	campaignID, _ := cfg.campaignDM(r)
	items := cfg.Store.Items()
	itemsCount, _ := cfg.Q.CountCatalog(r.Context())
	recipesCount, _ := cfg.Q.CountRecipes(r.Context())
	players, _ := cfg.Q.CountCampaignPlayers(r.Context(), sql.NullString{String: campaignID, Valid: true})
	craftsCount, _ := cfg.Q.CountCraftLogByCampaign(r.Context(), campaignID)
	pending, _ := cfg.Q.CountPendingCraftRequests(r.Context(), campaignID)
	var unmatched int
	for _, it := range items {
		if it.MatchStatus != "matched" {
			unmatched++
		}
	}
	cfg.render(w, r, "admin.html", map[string]any{
		"Title":     "DM dashboard",
		"Campaign":  cfg.campaignName(r.Context(), campaignID),
		"Items":     itemsCount,
		"Recipes":   recipesCount,
		"Users":     players,
		"Unmatched": unmatched,
		"Loaded":    len(items),
		"Crafts":    craftsCount,
		"Pending":   pending,
		"Error":     r.URL.Query().Get("error"),
		"Reloaded":  r.URL.Query().Get("reloaded") == "1",
	})
}

func (cfg *apiConfig) handleAdminItems(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	sortKey := r.URL.Query().Get("sort")
	dir := r.URL.Query().Get("dir")
	cfg.renderAdminItems(w, r, q, sortKey, dir, r.URL.Query().Get("error"), r.URL.Query().Get("deleted") == "1", nil)
}

func (cfg *apiConfig) renderAdminItems(w http.ResponseWriter, r *http.Request, q, sortKey, dir, errMsg string, deleted bool, form map[string]string) {
	campaignID, _ := cfg.campaignDM(r)
	overrides, _ := cfg.campaignVisibility(r.Context(), campaignID)
	items := cfg.Store.Items()
	qRaw := strings.TrimSpace(r.URL.Query().Get("q"))
	category := r.URL.Query().Get("category")
	rarity := r.URL.Query().Get("rarity")
	page := 1
	if n, err := parsePositiveInt(r.URL.Query().Get("page")); err == nil {
		page = n
	}
	perPage := 50
	var categories []string
	seenCat := map[string]bool{}
	for i := range items {
		items[i].Visible = effectiveItemVisible(&items[i], overrides)
		if items[i].Category != "" && !seenCat[items[i].Category] {
			seenCat[items[i].Category] = true
			categories = append(categories, items[i].Category)
		}
	}
	sort.Strings(categories)
	var out []catalog.Item
	needle := strings.ToLower(qRaw)
	for _, it := range items {
		if !matchesQuery(it, needle) {
			continue
		}
		if category != "" && !strings.EqualFold(it.Category, category) {
			continue
		}
		if rarity != "" && !strings.EqualFold(it.Rarity, rarity) {
			continue
		}
		out = append(out, it)
	}
	sortItems(out, sortKey, dir)
	total := len(out)
	totalPages := 1
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * perPage
	if start > total {
		start = total
	}
	end := start + perPage
	if end > total {
		end = total
	}
	pageURL := func(p int) string {
		v := url.Values{}
		if qRaw != "" {
			v.Set("q", qRaw)
		}
		if category != "" {
			v.Set("category", category)
		}
		if rarity != "" {
			v.Set("rarity", rarity)
		}
		if sortKey != "" {
			v.Set("sort", sortKey)
		}
		if dir != "" {
			v.Set("dir", dir)
		}
		if p > 1 {
			v.Set("page", strconv.Itoa(p))
		}
		if enc := v.Encode(); enc != "" {
			return "/admin/items?" + enc
		}
		return "/admin/items"
	}
	cfg.render(w, r, "admin_items.html", map[string]any{
		"Title":      "Edit items",
		"Q":          qRaw,
		"Category":   category,
		"Rarity":     rarity,
		"Categories": categories,
		"Sort":       sortKey,
		"Dir":        dir,
		"Rarities":   rarities,
		"Items":      out[start:end],
		"Error":      errMsg,
		"Deleted":    deleted,
		"Saved":      r.URL.Query().Get("saved") == "1",
		"Form":       form,
		"Page":       page,
		"TotalPages": totalPages,
		"Total":      total,
		"Start":      start + 1,
		"End":        end,
		"HasPrev":    start > 0,
		"HasNext":    end < total,
		"PrevURL":    pageURL(page - 1),
		"NextURL":    pageURL(page + 1),
	})
}

func (cfg *apiConfig) handleAdminItemCreate(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	category := strings.TrimSpace(r.FormValue("category"))
	form := map[string]string{
		"name":     name,
		"category": category,
		"subtype":  strings.TrimSpace(r.FormValue("subtype")),
		"rarity":   r.FormValue("rarity"),
		"source":   strings.TrimSpace(r.FormValue("source")),
		"magic":    boolFormValue(r.FormValue("magic") != ""),
		"visible":  boolFormValue(r.FormValue("visible") != ""),
	}
	fail := func(msg string) {
		cfg.renderAdminItems(w, r, "", "", "", msg, false, form)
	}
	if name == "" || category == "" {
		fail("Name and category are required.")
		return
	}
	if _, ok := cfg.Store.ItemByName(name); ok {
		fail("An item named " + name + " already exists.")
		return
	}
	subtype := form["subtype"]
	rarity := r.FormValue("rarity")
	if rarity == "" {
		rarity = "Common"
	}
	source := strings.TrimSpace(r.FormValue("source"))
	if source == "" {
		source = "Homebrew"
	}
	typeRaw := strings.TrimSpace(r.FormValue("type_raw"))
	if typeRaw == "" {
		typeRaw = category
		if subtype != "" {
			typeRaw += ", " + subtype
		}
	}
	tags := splitTags(r.FormValue("intrinsic_tags"))
	tagJSON, _ := json.Marshal(tags)

	id := uuid.NewString()
	err := cfg.Q.UpsertItem(r.Context(), database.UpsertItemParams{
		ID:               id,
		Name:             name,
		Category:         category,
		Subtype:          nullString(strPtrOrNil(subtype)),
		TypeRaw:          typeRaw,
		Rarity:           rarity,
		Magic:            boolInt(r.FormValue("magic") != ""),
		Visible:          boolInt(r.FormValue("visible") != ""),
		Source:           source,
		ShortDescription: nullString(strPtrOrNil(strings.TrimSpace(r.FormValue("short_description")))),
		MatchStatus:      "matched",
		MatchMethod:      sql.NullString{String: "manual", Valid: true},
		MatchDetail:      sql.NullString{String: "created in admin UI", Valid: true},
		IntrinsicTags:    string(tagJSON),
		CreatedAt:        now(),
		UpdatedAt:        now(),
	})
	if err != nil {
		fail(err.Error())
		return
	}
	if err := cfg.Q.SetItemVisibility(r.Context(), database.SetItemVisibilityParams{
		CampaignID: campaignID, ItemID: id,
		Visible:   boolInt(r.FormValue("visible") != ""),
		UpdatedAt: now(),
	}); err != nil {
		fail(err.Error())
		return
	}
	if err := cfg.Store.Load(r.Context()); err != nil {
		fail(err.Error())
		return
	}
	http.Redirect(w, r, "/admin/items/"+url.PathEscape(id)+"?saved=1", http.StatusSeeOther) // #nosec G710 -- catalog id
}

func boolFormValue(b bool) string {
	if b {
		return "1"
	}
	return ""
}

func (cfg *apiConfig) handleAdminItemDelete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, ok := cfg.Store.Item(id); !ok {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	tx, err := cfg.DB.BeginTx(r.Context(), nil)
	if err != nil {
		redirectErr(w, r, "/admin/items?error="+urlMsg(err.Error()))
		return
	}
	defer tx.Rollback()
	q := database.For(tx)
	if err := q.DeleteCartLinesForItem(r.Context(), id); err != nil {
		redirectErr(w, r, "/admin/items?error="+urlMsg(err.Error()))
		return
	}
	if err := q.DeleteItem(r.Context(), id); err != nil {
		redirectErr(w, r, "/admin/items?error="+urlMsg(err.Error()))
		return
	}
	if err := tx.Commit(); err != nil {
		redirectErr(w, r, "/admin/items?error="+urlMsg(err.Error()))
		return
	}
	if err := cfg.Store.Load(r.Context()); err != nil {
		redirectErr(w, r, "/admin/items?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/admin/items?deleted=1", http.StatusSeeOther)
}

func (cfg *apiConfig) handleAdminItem(w http.ResponseWriter, r *http.Request) {
	it, ok := cfg.Store.Item(chi.URLParam(r, "id"))
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	view, recipeJSON, tags := cfg.adminItemView(r, it)
	cfg.renderAdminItem(w, r, view, recipeJSON, tags, r.URL.Query().Get("error"), r.URL.Query().Get("saved") == "1", "")
}

// adminItemView builds the editable copy of an item using the viewer's campaign
// visibility, without mutating the store's item.
func (cfg *apiConfig) adminItemView(r *http.Request, it *catalog.Item) (catalog.Item, string, string) {
	campaignID, _ := cfg.campaignDM(r)
	overrides, _ := cfg.campaignVisibility(r.Context(), campaignID)
	view := *it
	view.Visible = effectiveItemVisible(it, overrides)
	recipeJSON := "null"
	if it.Recipe != nil {
		raw, _ := json.MarshalIndent(it.Recipe, "", "  ")
		recipeJSON = string(raw)
	}
	return view, recipeJSON, strings.Join(it.IntrinsicTags, ", ")
}

func (cfg *apiConfig) renderAdminItem(w http.ResponseWriter, r *http.Request, view catalog.Item, recipeJSON, tags, errMsg string, saved bool, errField string) {
	cfg.render(w, r, "admin_item.html", map[string]any{
		"Title":      "Edit " + view.Name,
		"Item":       &view,
		"RecipeJSON": recipeJSON,
		"Tags":       tags,
		"Rarities":   rarities,
		"Error":      errMsg,
		"ErrorField": errField,
		"Saved":      saved,
		"UsedBy":     cfg.Store.UsedBy(view.ID),
	})
}

func (cfg *apiConfig) handleAdminItemSave(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	it, ok := cfg.Store.Item(id)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	tags := splitTags(r.FormValue("intrinsic_tags"))
	tagsText := strings.Join(tags, ", ")
	tagJSON, _ := json.Marshal(tags)
	submitted := *it
	submitted.Name = strings.TrimSpace(r.FormValue("name"))
	submitted.Category = strings.TrimSpace(r.FormValue("category"))
	submitted.Subtype = strPtrOrNil(strings.TrimSpace(r.FormValue("subtype")))
	submitted.TypeRaw = r.FormValue("type_raw")
	submitted.Rarity = r.FormValue("rarity")
	submitted.Magic = r.FormValue("magic") != ""
	submitted.Visible = r.FormValue("visible") != ""
	submitted.Source = r.FormValue("source")
	submitted.ShortDescription = strPtrOrNil(strings.TrimSpace(r.FormValue("short_description")))
	submitted.VariantOf = strPtrOrNil(strings.TrimSpace(r.FormValue("variant_of")))
	submitted.VariantLabel = strPtrOrNil(strings.TrimSpace(r.FormValue("variant_label")))
	submitted.Attunement = strPtrOrNil(strings.TrimSpace(r.FormValue("attunement")))
	submitted.Damage = strPtrOrNil(strings.TrimSpace(r.FormValue("damage")))
	submitted.Groups = strPtrOrNil(strings.TrimSpace(r.FormValue("groups")))
	submitted.Weight = strPtrOrNil(strings.TrimSpace(r.FormValue("weight")))
	submitted.Value = strPtrOrNil(strings.TrimSpace(r.FormValue("value")))
	submitted.Description = strPtrOrNil(strings.TrimSpace(r.FormValue("description")))
	submitted.IntrinsicTags = tags
	params := database.UpdateItemMetaParams{
		Name:             submitted.Name,
		Category:         submitted.Category,
		Subtype:          nullString(submitted.Subtype),
		TypeRaw:          submitted.TypeRaw,
		Rarity:           submitted.Rarity,
		Magic:            boolInt(submitted.Magic),
		Visible:          boolInt(it.Visible),
		Source:           submitted.Source,
		ShortDescription: nullString(submitted.ShortDescription),
		VariantOf:        nullString(submitted.VariantOf),
		VariantLabel:     nullString(submitted.VariantLabel),
		Attunement:       nullString(submitted.Attunement),
		Damage:           nullString(submitted.Damage),
		Groups:           nullString(submitted.Groups),
		Weight:           nullString(submitted.Weight),
		Value:            nullString(submitted.Value),
		Description:      nullString(submitted.Description),
		IntrinsicTags:    string(tagJSON),
		UpdatedAt:        now(),
		ID:               id,
	}
	archKind := strings.TrimSpace(r.FormValue("archetype_kind"))
	if archKind != "" {
		submitted.Archetype = &catalog.Archetype{
			Kind:        archKind,
			Base:        catalog.BaseSelector{Kind: strings.TrimSpace(r.FormValue("archetype_base_kind")), Name: strings.TrimSpace(r.FormValue("archetype_base_name"))},
			NamePattern: strings.TrimSpace(r.FormValue("archetype_name_pattern")),
		}
		params.ArchetypeKind = sql.NullString{String: archKind, Valid: true}
		params.ArchetypeBaseKind = nullString(strPtrOrNil(strings.TrimSpace(r.FormValue("archetype_base_kind"))))
		params.ArchetypeBaseName = nullString(strPtrOrNil(strings.TrimSpace(r.FormValue("archetype_base_name"))))
		params.ArchetypeNamePattern = nullString(strPtrOrNil(strings.TrimSpace(r.FormValue("archetype_name_pattern"))))
	} else {
		submitted.Archetype = nil
	}
	_, recipeJSON, _ := cfg.adminItemView(r, it)
	failField := func(msg, field string) {
		cfg.renderAdminItem(w, r, submitted, recipeJSON, tagsText, msg, false, field)
	}
	fail := func(msg string) { failField(msg, "") }
	if params.Name == "" {
		failField("Name is required.", "name")
		return
	}
	if err := cfg.Q.UpdateItemMeta(r.Context(), params); err != nil {
		fail(err.Error())
		return
	}
	if err := cfg.Q.SetItemVisibility(r.Context(), database.SetItemVisibilityParams{
		CampaignID: campaignID, ItemID: id,
		Visible:   boolInt(r.FormValue("visible") != ""),
		UpdatedAt: now(),
	}); err != nil {
		fail(err.Error())
		return
	}
	if err := cfg.Store.Load(r.Context()); err != nil {
		fail(err.Error())
		return
	}
	http.Redirect(w, r, "/admin/items/"+url.PathEscape(id)+"?saved=1", http.StatusSeeOther) // #nosec G710 -- catalog id
}

// handleAdminItemVisible toggles one item from the admin list without opening
// its edit page.
func (cfg *apiConfig) handleAdminItemVisible(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	id := chi.URLParam(r, "id")
	if _, ok := cfg.Store.Item(id); !ok {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	visible := int64(0)
	if r.FormValue("visible") != "" {
		visible = 1
	}
	if err := cfg.Q.SetItemVisibility(r.Context(), database.SetItemVisibilityParams{
		CampaignID: campaignID, ItemID: id, Visible: visible, UpdatedAt: now(),
	}); err != nil {
		redirectErr(w, r, "/admin/items?error="+urlMsg(err.Error()))
		return
	}
	target := "/admin/items"
	keep := url.Values{}
	for _, key := range []string{"q", "category", "rarity", "sort", "dir", "page"} {
		if v := strings.TrimSpace(r.FormValue(key)); v != "" {
			keep.Set(key, v)
		}
	}
	keep.Set("saved", "1")
	target += "?" + keep.Encode()
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (cfg *apiConfig) handleAdminRecipeSave(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	it, ok := cfg.Store.Item(id)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	raw := strings.TrimSpace(r.FormValue("recipe"))
	view, _, tagsText := cfg.adminItemView(r, it)
	failField := func(msg, field string) {
		cfg.renderAdminItem(w, r, view, raw, tagsText, msg, false, field)
	}
	fail := func(msg string) { failField(msg, "recipe") }
	if raw == "" || raw == "null" {
		if err := cfg.Q.DeleteRecipeForItem(r.Context(), id); err != nil {
			fail(err.Error())
			return
		}
		if err := cfg.Store.Load(r.Context()); err != nil {
			fail(err.Error())
			return
		}
		http.Redirect(w, r, "/admin/items/"+url.PathEscape(id)+"?saved=1", http.StatusSeeOther) // #nosec G710 -- catalog id
		return
	}
	var recipe catalog.Recipe
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&recipe); err != nil {
		fail("JSON: " + err.Error())
		return
	}
	if err := normalizeRecipe(&recipe); err != nil {
		fail(err.Error())
		return
	}
	tx, err := cfg.DB.BeginTx(r.Context(), nil)
	if err != nil {
		fail(err.Error())
		return
	}
	defer tx.Rollback()
	q := database.For(tx)
	if err := catalog.SaveRecipe(r.Context(), q, id, &recipe, it.Rarity); err != nil {
		fail(err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		fail(err.Error())
		return
	}
	if err := cfg.Store.Load(r.Context()); err != nil {
		fail(err.Error())
		return
	}
	http.Redirect(w, r, "/admin/items/"+url.PathEscape(id)+"?saved=1", http.StatusSeeOther) // #nosec G710 -- catalog id
}

func normalizeRecipe(r *catalog.Recipe) error {
	if r.Kind == "" {
		r.Kind = "groups"
	}
	if r.OutputQuantity == 0 {
		r.OutputQuantity = 1
	}
	if r.OutputQuantity < 1 {
		return fmt.Errorf("output_quantity must be positive")
	}
	switch r.Kind {
	case "groups":
		if len(r.Groups) == 0 {
			return fmt.Errorf("groups recipe needs at least one group")
		}
		for gi := range r.Groups {
			g := &r.Groups[gi]
			if g.Position == 0 {
				g.Position = gi + 1
			}
			if g.Quantity < 1 {
				return fmt.Errorf("group %d: quantity must be positive", gi+1)
			}
			if g.TraitMode == "" {
				g.TraitMode = "fixed"
			}
			if g.TraitMode != "fixed" && g.TraitMode != "variable" {
				return fmt.Errorf("group %d: trait_mode must be fixed or variable", gi+1)
			}
			if len(g.Options) == 0 {
				return fmt.Errorf("group %d: needs at least one option", gi+1)
			}
			for oi := range g.Options {
				o := &g.Options[oi]
				o.Position = oi + 1
				if !o.AnyRaw && len(o.Forms) == 0 && len(o.Traits) == 0 {
					return fmt.Errorf("group %d option %d: needs a form or trait", gi+1, oi+1)
				}
				for fi := range o.Forms {
					f := &o.Forms[fi]
					switch f.Kind {
					case "raw", "generic":
					case "item":
						if f.ID == "" && f.Name != "" {
							// Resolve a name to a catalog id when the DM types one.
							if it, ok := catalogResolveName(f.Name); ok {
								f.ID = it.ID
								f.Name = it.Name
							}
						}
						if f.ID == "" {
							return fmt.Errorf("group %d option %d: unknown item %q", gi+1, oi+1, f.Name)
						}
					default:
						return fmt.Errorf("group %d option %d: unknown form kind %q", gi+1, oi+1, f.Kind)
					}
				}
			}
		}
	default:
		return fmt.Errorf("recipe kind must be groups")
	}
	for i := range r.Extras {
		if r.Extras[i].Kind == "" {
			return fmt.Errorf("extra %d: kind is required", i+1)
		}
	}
	return nil
}

// catalogResolveName is replaced at startup with a store-backed resolver.
var catalogResolveName = func(string) (*catalog.Item, bool) { return nil, false }

func (cfg *apiConfig) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	players, err := cfg.Q.ListCampaignPlayers(r.Context(), sql.NullString{String: campaignID, Valid: true})
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	unassigned, err := cfg.Q.ListUnassignedPlayers(r.Context())
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	sortKey := r.URL.Query().Get("sort")
	dir := r.URL.Query().Get("dir")
	sortUsers(players, sortKey, dir)
	sortUsers(unassigned, sortKey, dir)
	cfg.render(w, r, "admin_users.html", map[string]any{
		"Title":       "Users",
		"Campaign":    cfg.campaignName(r.Context(), campaignID),
		"Players":     players,
		"Unassigned":  unassigned,
		"Sort":        sortKey,
		"Dir":         dir,
		"Error":       r.URL.Query().Get("error"),
		"NewUsername": r.URL.Query().Get("username"),
		"Created":     r.URL.Query().Get("created") != "",
		"Assigned":    r.URL.Query().Get("assigned") != "",
		"Removed":     r.URL.Query().Get("removed") != "",
		"Deleted":     r.URL.Query().Get("deleted") != "",
		"Reset":       r.URL.Query().Get("reset") != "",
	})
}

func sortUsers(users []database.User, sortKey, dir string) {
	sort.SliceStable(users, func(i, j int) bool {
		a, b := users[i], users[j]
		var c int
		switch strings.ToLower(sortKey) {
		case "created":
			c = strings.Compare(a.CreatedAt, b.CreatedAt)
		default:
			c = strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
		}
		if c == 0 {
			c = strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
		}
		return c < 0
	})
	if isReverse(dir) {
		for i, j := 0, len(users)-1; i < j; i, j = i+1, j-1 {
			users[i], users[j] = users[j], users[i]
		}
	}
}

// handleAdminUserCreate makes a player account directly in the DM's campaign.
// DM accounts are created with cmd/createuser; a DM cannot create a peer.
func (cfg *apiConfig) handleAdminUserCreate(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	fail := func(msg string) {
		redirectErr(w, r, "/admin/users?error="+urlMsg(msg)+"&username="+url.QueryEscape(username))
	}
	if len(username) < 2 {
		fail("Username must be at least 2 characters.")
		return
	}
	if len(password) < 6 {
		fail("Password must be at least 6 characters.")
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		fail(err.Error())
		return
	}
	_, err = cfg.Q.CreateUser(r.Context(), database.CreateUserParams{
		ID: uuid.NewString(), Username: username, PasswordHash: hash, Role: "player",
		CampaignID: sql.NullString{String: campaignID, Valid: true},
		CreatedAt:  now(), UpdatedAt: now(),
	})
	if err != nil {
		fail(err.Error())
		return
	}
	http.Redirect(w, r, "/admin/users?created=1", http.StatusSeeOther)
}

// handleAdminUserAssign adds an unassigned player to the DM's campaign.
func (cfg *apiConfig) handleAdminUserAssign(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	target, err := cfg.Q.GetUserByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil || target.Role != "player" {
		redirectErr(w, r, "/admin/users?error=Only+unassigned+players+can+be+added")
		return
	}
	if target.CampaignID.Valid {
		redirectErr(w, r, "/admin/users?error=That+player+already+belongs+to+a+campaign")
		return
	}
	if err := cfg.Q.SetUserCampaign(r.Context(), database.SetUserCampaignParams{
		CampaignID: sql.NullString{String: campaignID, Valid: true},
		UpdatedAt:  now(), ID: target.ID,
	}); err != nil {
		redirectErr(w, r, "/admin/users?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/admin/users?assigned=1", http.StatusSeeOther)
}

// handleAdminUserRemove releases a player back to the unassigned pool so
// another DM can adopt them.
func (cfg *apiConfig) handleAdminUserRemove(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	target, err := cfg.Q.GetUserByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil || target.Role != "player" || target.CampaignID.String != campaignID {
		redirectErr(w, r, "/admin/users?error=That+player+is+not+in+your+campaign")
		return
	}
	if err := cfg.Q.SetUserCampaign(r.Context(), database.SetUserCampaignParams{
		UpdatedAt: now(), ID: target.ID,
	}); err != nil {
		redirectErr(w, r, "/admin/users?error="+urlMsg(err.Error()))
		return
	}
	// Pending requests would otherwise hold campaign materials for a player who
	// is no longer a member.
	_ = cfg.Q.CancelPendingRequestsForRequester(r.Context(), database.CancelPendingRequestsForRequesterParams{
		CampaignID: campaignID, RequesterID: target.ID,
		DecidedAt: sql.NullString{String: now(), Valid: true},
	})
	http.Redirect(w, r, "/admin/users?removed=1", http.StatusSeeOther)
}

func (cfg *apiConfig) handleAdminUserDelete(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r)
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	target, err := cfg.Q.GetUserByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil || target.ID == u.ID {
		redirectErr(w, r, "/admin/users?error=You+cannot+delete+yourself")
		return
	}
	if target.Role != "player" {
		redirectErr(w, r, "/admin/users?error=DM+accounts+cannot+be+deleted+here")
		return
	}
	if target.CampaignID.Valid && target.CampaignID.String != campaignID {
		redirectErr(w, r, "/admin/users?error=That+player+is+in+another+campaign")
		return
	}
	if err := cfg.Q.DeleteUser(r.Context(), target.ID); err != nil {
		redirectErr(w, r, "/admin/users?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/admin/users?deleted=1", http.StatusSeeOther)
}

func (cfg *apiConfig) handleAdminUserResetPassword(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "Bad form")
		return
	}
	target, err := cfg.Q.GetUserByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil || target.Role != "player" {
		redirectErr(w, r, "/admin/users?error=Only+player+accounts+can+have+their+password+reset+here")
		return
	}
	if target.CampaignID.Valid && target.CampaignID.String != campaignID {
		redirectErr(w, r, "/admin/users?error=That+player+is+in+another+campaign")
		return
	}
	password := r.FormValue("password")
	if len(password) < 6 {
		redirectErr(w, r, "/admin/users?error="+urlMsg("Password must be at least 6 characters for "+target.Username))
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		redirectErr(w, r, "/admin/users?error="+urlMsg(err.Error()))
		return
	}
	if err := cfg.Q.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		PasswordHash: hash, UpdatedAt: now(), ID: target.ID,
	}); err != nil {
		redirectErr(w, r, "/admin/users?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/admin/users?reset=1", http.StatusSeeOther)
}

func (cfg *apiConfig) handleAdminReload(w http.ResponseWriter, r *http.Request) {
	if err := cfg.Store.Load(r.Context()); err != nil {
		redirectErr(w, r, "/admin?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/admin?reloaded=1", http.StatusSeeOther)
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
