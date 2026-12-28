package main

import (
	"context"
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
	"github.com/Nico-DM/craftingo/internal/crafting"
	"github.com/Nico-DM/craftingo/internal/database"
)

var rawForms = []string{"Bone", "Fluid", "Food", "Glass", "Hide", "Metal", "Mineral", "Textile", "Wood"}

var traits = []string{
	"Acidic", "Chaotic", "Cold", "Dimensional", "Fiendish", "Fiery", "Forceful",
	"Inert", "Lightning", "Mercurial", "Necrotic", "Phantasmal", "Poisonous",
	"Psychic", "Radiant", "Theurgic", "Thundering", "Vital", "Void", "Zephyrous",
}

var rarities = []string{"Common", "Uncommon", "Rare", "Very Rare", "Legendary"}

// inventoryAddForm keeps the "Add a unit" form values after a validation or
// database error so the DM can correct the field without retyping the rest.
type inventoryAddForm struct {
	Kind     string
	FormName string
	Name     string
	Rarity   string
	Trait    string
	TraitQty string
	Tags     string
	Quantity string
	Note     string
}

func inventoryAddFormFromQuery(q url.Values) inventoryAddForm {
	form := inventoryAddForm{
		Kind:     q.Get("add_kind"),
		FormName: q.Get("add_form_name"),
		Name:     q.Get("add_name"),
		Rarity:   q.Get("add_rarity"),
		Trait:    q.Get("add_trait"),
		TraitQty: q.Get("add_trait_qty"),
		Tags:     q.Get("add_tags"),
		Quantity: q.Get("add_quantity"),
		Note:     q.Get("add_note"),
	}
	if form.Quantity == "" {
		form.Quantity = "1"
	}
	if form.TraitQty == "" {
		form.TraitQty = "0"
	}
	return form
}

// redirectInventoryAddError redirects back to the inventory with an error while
// preserving the add-unit form fields.
func redirectInventoryAddError(w http.ResponseWriter, r *http.Request, msg string) {
	values := url.Values{}
	values.Set("error", msg)
	values.Set("add_kind", r.FormValue("kind"))
	for key, param := range map[string]string{
		"form_name": "add_form_name",
		"name":      "add_name",
		"rarity":    "add_rarity",
		"trait":     "add_trait",
		"trait_qty": "add_trait_qty",
		"tags":      "add_tags",
		"quantity":  "add_quantity",
		"note":      "add_note",
	} {
		if v := r.FormValue(key); v != "" {
			values.Set(param, v)
		}
	}
	redirectErr(w, r, "/inventory?"+values.Encode())
}

func (cfg *apiConfig) loadCampaignUnits(ctx context.Context, q *database.Queries, campaignID string) ([]crafting.Unit, error) {
	rows, err := q.ListInventory(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	out := make([]crafting.Unit, 0, len(rows))
	for _, row := range rows {
		unit := crafting.Unit{
			ID:       row.ID,
			Kind:     row.Kind,
			FormKind: row.FormKind,
			FormName: row.FormName,
			ItemID:   row.ItemID.String,
			Name:     row.Name,
			Rarity:   row.Rarity,
			Trait:    row.Trait.String,
			TraitQty: int(row.TraitQty),
			Magic:    row.Magic == 1,
			Quantity: int(row.Quantity),
		}
		_ = json.Unmarshal([]byte(row.Tags), &unit.Tags)
		if unit.ItemID != "" {
			if it, ok := cfg.Store.Item(unit.ItemID); ok {
				unit.Category = it.Category
				if it.Subtype != nil {
					unit.Subtype = *it.Subtype
				}
				unit.Magic = unit.Magic || it.Magic
				unit.Groups = it.GroupsList()
			}
		}
		out = append(out, unit)
	}
	return out, nil
}

func (cfg *apiConfig) handleInventory(w http.ResponseWriter, r *http.Request) {
	units, reserved, cart, err := cfg.cartState(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	campaignID, _ := cfg.currentCampaignID(r)
	q := r.URL.Query()
	mform, mtrait, mrarity := q.Get("mform"), q.Get("mtrait"), q.Get("mrarity")
	mq, cq := strings.TrimSpace(q.Get("mq")), strings.TrimSpace(q.Get("cq"))
	msort := q.Get("msort")
	var materials, crafted []crafting.Unit
	totalQty := 0
	for _, u := range units {
		totalQty += u.Quantity
		u.Reserved = reserved[u.ID]
		if u.Kind == "material" {
			if mform != "" && !strings.EqualFold(u.FormName, mform) {
				continue
			}
			if mtrait != "" {
				trait := u.Trait
				if trait == "" {
					trait = "Basic"
				}
				if !strings.EqualFold(trait, mtrait) {
					continue
				}
			}
			if mrarity != "" && !strings.EqualFold(u.Rarity, mrarity) {
				continue
			}
			if !unitMatchesQuery(u, mq) {
				continue
			}
			materials = append(materials, u)
			continue
		}
		if !unitMatchesQuery(u, cq) {
			continue
		}
		crafted = append(crafted, u)
	}

	// Repair the display of generated instances created before archetypes were
	// blocked from direct crafting. Their stored name is just the modifier.
	vis := cfg.visibilityForRequest(r)
	for i := range crafted {
		if it, ok := cfg.Store.Item(crafted[i].ItemID); ok && it.Archetype != nil {
			if item, _, _, composed := cfg.resolveCraftedItem(r.Context(), crafted[i], vis); composed && item != nil {
				crafted[i].Name = item.UnitName()
				crafted[i].FormName = item.UnitName()
				crafted[i].ItemID = item.ID
				crafted[i].Category = item.Category
				crafted[i].Magic = item.Magic
			}
		}
	}

	mdir := q.Get("mdir")
	csort := q.Get("csort")
	cdir := q.Get("cdir")
	sortUnits(materials, msort, mdir)
	sortUnits(crafted, csort, cdir)

	calc := vis.calculator(cfg.Store)
	working := applyCartLines(unitsWithReservations(units, reserved), cart)
	craftable := calc.Craftable(working, 41)
	craftableMore := len(craftable) > 40
	if craftableMore {
		craftable = craftable[:40]
	}
	cartValid := true
	var summaryParts []string
	for _, line := range cart {
		if !line.Plan.Valid {
			cartValid = false
			continue
		}
		if line.Item != nil {
			summaryParts = append(summaryParts, fmt.Sprintf("%d× %s", line.Plan.Output.Quantity, line.Plan.Output.Name))
		}
	}
	cfg.render(w, r, "inventory.html", map[string]any{
		"Title":         "Inventory",
		"Campaign":      cfg.campaignName(r.Context(), campaignID),
		"NoCampaign":    campaignID == "",
		"Materials":     materials,
		"Crafted":       crafted,
		"TotalQty":      totalQty,
		"Forms":         rawForms,
		"Traits":        traits,
		"Rarities":      rarities,
		"Items":         vis.filter(cfg.Store.Items()),
		"Craftable":     craftable,
		"CraftableMore": craftableMore,
		"Cart":          cart,
		"CartValid":     cartValid,
		"CartCount":     len(cart),
		"CartSummary":   strings.Join(summaryParts, ", "),
		"Filter":        map[string]string{"MForm": mform, "MTrait": mtrait, "MRarity": mrarity, "MSort": msort, "MDir": mdir, "CSort": csort, "CDir": cdir, "MQ": mq, "CQ": cq},
		"AddForm":       inventoryAddFormFromQuery(q),
		"Error":         r.URL.Query().Get("error"),
		"CraftedOK":     r.URL.Query().Get("crafted") != "",
		"Added":         q.Get("added") != "",
		"Updated":       q.Get("updated") != "",
		"Deleted":       q.Get("deleted") != "",
		"CartAdded":     q.Get("cart_added") != "",
		"CartUpdated":   q.Get("cart_updated") != "",
		"CartRemoved":   q.Get("cart_removed") != "",
		"CartCleared":   q.Get("cart_cleared") != "",
	})
}

func (cfg *apiConfig) handleInventoryAdd(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	u, _ := currentUser(r)
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	kind := r.FormValue("kind")
	name := strings.TrimSpace(r.FormValue("name"))
	formName := strings.TrimSpace(r.FormValue("form_name"))
	rarity := r.FormValue("rarity")
	trait := strings.TrimSpace(r.FormValue("trait"))
	tags := normalizeTags(splitTags(r.FormValue("tags")))
	quantityRaw := strings.TrimSpace(r.FormValue("quantity"))
	if quantityRaw == "" {
		quantityRaw = "1"
	}
	traitQtyRaw := strings.TrimSpace(r.FormValue("trait_qty"))
	if traitQtyRaw == "" {
		traitQtyRaw = "0"
	}
	quantity, err := strconv.Atoi(quantityRaw)
	if err != nil || quantity < 1 {
		redirectInventoryAddError(w, r, "Quantity must be a whole number, 1 or more.")
		return
	}
	traitQty, err := strconv.Atoi(traitQtyRaw)
	if err != nil || traitQty < 0 {
		redirectInventoryAddError(w, r, "Trait quantity must be a whole number, 0 or more.")
		return
	}
	formKind := "raw"
	if kind == "material" {
		name = formName
	} else {
		kind = "crafted"
		formKind = "item"
		if name == "" {
			redirectInventoryAddError(w, r, "Give the crafted item a name.")
			return
		}
		formName = name
	}
	if name == "" {
		redirectInventoryAddError(w, r, "Pick a form.")
		return
	}
	if !containsString(rawForms, formName) && kind == "material" {
		redirectInventoryAddError(w, r, "Unknown raw form.")
		return
	}
	var itemID *string
	magic := false
	if it, ok := cfg.Store.ItemByName(name); ok && kind == "crafted" {
		itemID = &it.ID
		magic = it.Magic
		name = it.UnitName()
		formName = name
		if rarity == "" {
			rarity = it.Rarity
		}
		// A crafted item inherits its name/type tags (Sword, Axe, ...), which
		// recipes use to narrow a generic Weapon/Armor base.
		for _, tag := range it.IntrinsicTags {
			if !containsString(tags, tag) {
				tags = append(tags, tag)
			}
		}
		tags = normalizeTags(tags)
	}
	if rarity == "" {
		rarity = "Common"
	}
	if kind == "material" {
		// Raw materials have no per-stack trait magnitude: a trait-bearing raw
		// unit counts as one trait, and Basic units carry none.
		traitQty = 0
		if trait != "" {
			traitQty = 1
		}
	} else if trait != "" && traitQty == 0 {
		traitQty = 1
	}
	tagJSON, _ := json.Marshal(tags)
	note := strings.TrimSpace(r.FormValue("note"))
	if kind == "material" {
		// Materials stack by form + rarity + trait + tags.
		existing, _ := cfg.Q.ListInventory(r.Context(), campaignID)
		for _, row := range existing {
			if row.Kind != "material" || row.FormName != formName || row.Rarity != rarity ||
				row.Trait.String != trait {
				continue
			}
			var existingTags []string
			_ = json.Unmarshal([]byte(row.Tags), &existingTags)
			if !tagsEqual(existingTags, tags) {
				continue
			}
			if err := cfg.Q.UpdateInventoryQuantity(r.Context(), database.UpdateInventoryQuantityParams{
				Quantity: row.Quantity + int64(quantity), UpdatedAt: now(),
				ID: row.ID, CampaignID: campaignID,
			}); err != nil {
				redirectInventoryAddError(w, r, err.Error())
				return
			}
			if note != "" {
				merged := note
				if row.Note.Valid && row.Note.String != "" && row.Note.String != note {
					if strings.Contains(row.Note.String, note) {
						merged = row.Note.String
					} else {
						merged = row.Note.String + "; " + note
					}
				}
				if merged != row.Note.String {
					if err := cfg.Q.UpdateInventoryNote(r.Context(), database.UpdateInventoryNoteParams{
						Note: nullString(strPtrOrNil(merged)), UpdatedAt: now(),
						ID: row.ID, CampaignID: campaignID,
					}); err != nil {
						redirectInventoryAddError(w, r, err.Error())
						return
					}
				}
			}
			http.Redirect(w, r, "/inventory?added=1#materials", http.StatusSeeOther)
			return
		}
	}
	_, err = cfg.Q.CreateInventoryUnit(r.Context(), database.CreateInventoryUnitParams{
		ID:         uuid.NewString(),
		CampaignID: campaignID,
		CreatedBy:  nullString(&u.ID),
		Kind:       kind,
		FormKind:   formKind,
		FormName:   formName,
		ItemID:     nullString(itemID),
		Name:       name,
		Rarity:     rarity,
		Trait:      nullString(strPtrOrNil(trait)),
		TraitQty:   int64(traitQty),
		Magic:      boolInt(magic),
		Tags:       string(tagJSON),
		Quantity:   int64(quantity),
		Note:       nullString(strPtrOrNil(note)),
		CreatedAt:  now(),
		UpdatedAt:  now(),
	})
	if err != nil {
		redirectInventoryAddError(w, r, err.Error())
		return
	}
	anchor := inventoryAnchor(kind)
	http.Redirect(w, r, "/inventory?added=1"+anchor, http.StatusSeeOther)
}

// inventoryAnchor keeps inventory actions anchored to the matching table.
func inventoryAnchor(kind string) string {
	if kind == "material" {
		return "#materials"
	}
	return "#crafted"
}

func (cfg *apiConfig) handleInventoryQuantity(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	id := chi.URLParam(r, "id")
	unit, err := cfg.Q.GetInventoryUnit(r.Context(), database.GetInventoryUnitParams{ID: id, CampaignID: campaignID})
	if err != nil {
		redirectErr(w, r, "/inventory?error="+urlMsg("That stack was not found in your campaign"))
		return
	}
	anchor := inventoryAnchor(unit.Kind)
	qty, err := strconv.Atoi(strings.TrimSpace(r.FormValue("quantity")))
	if err != nil || qty < 0 {
		redirectErr(w, r, "/inventory?error="+urlMsg("Quantity must be a whole number, 0 or more")+anchor)
		return
	}
	if qty == 0 {
		if err := cfg.Q.DeleteInventoryUnit(r.Context(), database.DeleteInventoryUnitParams{ID: id, CampaignID: campaignID}); err != nil {
			redirectErr(w, r, "/inventory?error="+urlMsg(err.Error()))
			return
		}
		http.Redirect(w, r, "/inventory?deleted=1"+anchor, http.StatusSeeOther)
		return
	}
	if err := cfg.Q.UpdateInventoryQuantity(r.Context(), database.UpdateInventoryQuantityParams{
		Quantity: int64(qty), UpdatedAt: now(), ID: id, CampaignID: campaignID,
	}); err != nil {
		redirectErr(w, r, "/inventory?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/inventory?updated=1"+anchor, http.StatusSeeOther)
}

func (cfg *apiConfig) handleInventoryDelete(w http.ResponseWriter, r *http.Request) {
	campaignID, ok := cfg.campaignDM(r)
	if !ok {
		cfg.renderErrorPage(w, r, http.StatusForbidden, "Dungeon master access only")
		return
	}
	id := chi.URLParam(r, "id")
	unit, err := cfg.Q.GetInventoryUnit(r.Context(), database.GetInventoryUnitParams{ID: id, CampaignID: campaignID})
	if err != nil {
		redirectErr(w, r, "/inventory?error="+urlMsg("That stack was not found in your campaign"))
		return
	}
	if err := cfg.Q.DeleteInventoryUnit(r.Context(), database.DeleteInventoryUnitParams{ID: id, CampaignID: campaignID}); err != nil {
		redirectErr(w, r, "/inventory?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/inventory?deleted=1"+inventoryAnchor(unit.Kind), http.StatusSeeOther)
}

// handleInventoryNote lets any campaign member annotate a shared stack. Only
// the note changes; quantities stay DM-controlled.
func (cfg *apiConfig) handleInventoryNote(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cfg.renderErrorPage(w, r, http.StatusBadRequest, "bad form")
		return
	}
	campaignID, err := cfg.currentCampaignID(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	id := chi.URLParam(r, "id")
	if campaignID == "" {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if _, err := cfg.Q.GetInventoryUnit(r.Context(), database.GetInventoryUnitParams{
		ID: id, CampaignID: campaignID,
	}); err != nil {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	note := strings.TrimSpace(r.FormValue("note"))
	if err := cfg.Q.UpdateInventoryNote(r.Context(), database.UpdateInventoryNoteParams{
		Note: nullString(strPtrOrNil(note)), UpdatedAt: now(),
		ID: id, CampaignID: campaignID,
	}); err != nil {
		redirectErr(w, r, "/inventory/units/"+url.PathEscape(id)+"?error="+urlMsg(err.Error()))
		return
	}
	http.Redirect(w, r, "/inventory/units/"+url.PathEscape(id)+"?noted=1", http.StatusSeeOther)
}

func splitTags(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		t := strings.TrimSpace(part)
		if t != "" && !containsString(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// normalizeTags sorts tags case-insensitively so stack identity does not depend
// on the order the DM typed them.
func normalizeTags(tags []string) []string {
	out := append([]string(nil), tags...)
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out
}

func tagsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, t := range a {
		if !containsString(b, t) {
			return false
		}
	}
	for _, t := range b {
		if !containsString(a, t) {
			return false
		}
	}
	return true
}

func unitMatchesQuery(u crafting.Unit, raw string) bool {
	q := strings.ToLower(strings.TrimSpace(raw))
	if q == "" {
		return true
	}
	fields := []string{u.Name, u.FormName, u.Category, u.Subtype, u.Rarity, u.Trait}
	fields = append(fields, u.Tags...)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if strings.EqualFold(s, v) {
			return true
		}
	}
	return false
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nullString(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func (cfg *apiConfig) username(ctx context.Context, id string) string {
	if id == "" {
		return ""
	}
	u, err := cfg.Q.GetUserByID(ctx, id)
	if err != nil {
		return ""
	}
	return u.Username
}

func redirectErr(w http.ResponseWriter, r *http.Request, to string) {
	http.Redirect(w, r, to, http.StatusSeeOther) // #nosec G710 -- callers pass local paths
}

// resolveCraftedItem returns the item a crafted inventory unit should display.
// A generated combo is not stored in the catalog, so it is reconstructed from
// the unit's base id and name. Units created before archetypes were blocked may
// point straight at the modifier row; in that case the chosen base is recovered
// from the craft log's ingredient snapshot.
func (cfg *apiConfig) resolveCraftedItem(ctx context.Context, unit crafting.Unit, vis catalogVisibility) (item, base *catalog.Item, archID string, composed bool) {
	if unit.ItemID == "" {
		return nil, nil, "", false
	}
	found, ok := cfg.Store.Item(unit.ItemID)
	if !ok || !vis.visible(found) {
		return nil, nil, "", false
	}
	if found.Archetype == nil {
		if combo, id := cfg.composeCraftedUnit(found, unit.Name, vis); combo != nil {
			return combo, found, id, true
		}
		return found, found, "", false
	}

	// Legacy generated instance: the craft stored the modifier as its item id.
	// The craft log still names the base that was consumed.
	rows, err := cfg.Q.ListCraftLogByUnit(ctx, sql.NullString{String: unit.ID, Valid: true})
	if err == nil {
		for _, row := range rows {
			var ingredients []craftIngredient
			if json.Unmarshal([]byte(row.Ingredients), &ingredients) != nil {
				continue
			}
			if base := findCraftedBase(found, ingredients, cfg.Store.ItemByName, vis); base != nil {
				return composeCombo(found, base), base, found.ID, true
			}
		}
	}
	return found, nil, "", false
}

// findCraftedBase picks the base consumed by a legacy generated craft from the
// craft log's ingredient snapshot. Materials and other recipe inputs are
// ignored; only a catalog item that satisfies the modifier's base selector
// qualifies.
func findCraftedBase(arch *catalog.Item, ingredients []craftIngredient, lookup func(string) (*catalog.Item, bool), vis catalogVisibility) *catalog.Item {
	for _, ing := range ingredients {
		cand, ok := lookup(ing.Name)
		if !ok || cand.Archetype != nil || !vis.visible(cand) {
			continue
		}
		if !archetypeBaseAllowed(arch, cand) {
			continue
		}
		return cand
	}
	return nil
}

func (cfg *apiConfig) handleInventoryUnit(w http.ResponseWriter, r *http.Request) {
	campaignID, err := cfg.currentCampaignID(r)
	if err != nil || campaignID == "" {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	row, err := cfg.Q.GetInventoryUnit(r.Context(), database.GetInventoryUnitParams{
		ID: chi.URLParam(r, "id"), CampaignID: campaignID,
	})
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	unit := crafting.Unit{
		ID: row.ID, Kind: row.Kind, FormKind: row.FormKind, FormName: row.FormName,
		ItemID: row.ItemID.String, Name: row.Name, Rarity: row.Rarity,
		Trait: row.Trait.String, TraitQty: int(row.TraitQty),
		Quantity: int(row.Quantity),
	}
	_ = json.Unmarshal([]byte(row.Tags), &unit.Tags)
	vis := cfg.visibilityForRequest(r)
	item, baseItem, archID, composed := cfg.resolveCraftedItem(r.Context(), unit, vis)
	craftHref := ""
	if item != nil {
		unit.Category = item.Category
		unit.Magic = item.Magic
		if composed && baseItem != nil {
			craftHref = "/generate/" + url.PathEscape(archID) + "/" + url.PathEscape(baseItem.ID)
		} else {
			craftHref = "/craft/" + url.PathEscape(item.ID)
		}
	}
	title := row.Name
	if composed && item != nil {
		unit.Name = item.UnitName()
		unit.FormName = item.UnitName()
		title = item.UnitName()
	}
	var craftLog []craftLogView
	if rows, err := cfg.Q.ListCraftLogByUnit(r.Context(), sql.NullString{String: row.ID, Valid: true}); err == nil {
		for _, logRow := range rows {
			entry := craftLogViewFromRow(logRow, cfg.username(r.Context(), logRow.OwnerID))
			// Older generated instances logged only the modifier name. Show the
			// composed name once the base has been recovered.
			if composed && item != nil && entry.Name == row.Name {
				entry.Name = item.UnitName()
			}
			craftLog = append(craftLog, entry)
		}
	}
	var res crafting.Result
	checked := false
	if item != nil && item.Recipe != nil && item.Recipe.Kind == "groups" {
		if units, err := cfg.cartWorkingUnits(r); err == nil {
			checked = true
			res = vis.calculator(cfg.Store).Evaluate(item, units, 0)
		}
	}
	cfg.render(w, r, "inventory_unit.html", map[string]any{
		"Title":     title,
		"Unit":      unit,
		"Item":      item,
		"BaseItem":  baseItem,
		"Composed":  composed,
		"CraftHref": craftHref,
		"Note":      row.Note.String,
		"Created":   row.CreatedAt,
		"CraftLog":  craftLog,
		"Result":    res,
		"Checked":   checked,
		"Error":     r.URL.Query().Get("error"),
		"Noted":     r.URL.Query().Get("noted") != "",
		"BackHref":  "/inventory" + inventoryAnchor(unit.Kind),
	})
}
