package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/go-chi/chi"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
)

func (cfg *apiConfig) handleCraft(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	vis := cfg.visibilityForRequest(r)
	it, ok := cfg.Store.Item(id)
	if !ok || !vis.visible(it) {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	if it.Archetype != nil {
		// A generated item is always crafted from a chosen base; there is no
		// meaningful generic recipe to evaluate.
		http.Redirect(w, r, "/generate/"+url.PathEscape(it.ID), http.StatusSeeOther) // #nosec G710 -- catalog id
		return
	}
	if it.Recipe == nil || it.Recipe.Kind != "groups" {
		cfg.render(w, r, "craft.html", map[string]any{"Title": it.DisplayName(), "Item": it, "NoRecipe": true})
		return
	}
	units, err := cfg.cartWorkingUnits(r)
	if err != nil {
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	calc := vis.calculator(cfg.Store)
	targetRaw := r.URL.Query().Get("rarity")
	if r.Method == http.MethodPost {
		if v := r.FormValue("target_rarity"); v != "" {
			targetRaw = v
		}
	}
	target := normalizeTargetRarity(it, targetRaw)
	autoPlan := calc.PlanWithTargetRarity(it, units, target, "")

	var selection crafting.Selection
	var selectionErr string
	manualChecked := false
	if r.Method == http.MethodPost {
		selection, selectionErr = selectionFromRequest(r)
		manualChecked = selection != nil || selectionErr != ""
	}
	res := calc.Evaluate(it, units, 3)
	plan := autoPlan
	if selection != nil {
		plan = calc.PlanWithSelection(it, units, selection, "")
	}
	candidates := materialChoices(it, units, selection, autoPlan)
	targetRarities := targetRarityChoices(it)
	targetAction := ""
	if len(targetRarities) > 0 {
		targetAction = "/craft/" + url.PathEscape(it.ID)
	}
	cfg.render(w, r, "craft.html", map[string]any{
		"Title":      "Craft " + it.DisplayName(),
		"Item":       it,
		"Result":     res,
		"Plan":       plan,
		"Units":      units,
		"Selection":  selection,
		"Candidates": candidates,
		"Picker": materialPickerView{
			DOMID:               "craft-" + it.ID,
			Action:              "/cart",
			HiddenItemID:        it.ID,
			CheckAction:         "/craft/" + url.PathEscape(it.ID),
			CheckLabel:          "Preview manual selection",
			ProposalSubmitLabel: "Add proposed selection to cart",
			ManualSubmitLabel:   "Add manual selection to cart",
			TargetAction:        targetAction,
			TargetRarity:        target,
			TargetRarities:      targetRarities,
			Proposal:            autoPlan,
			ManualPlan:          plan,
			ManualChecked:       manualChecked,
			HasSelection:        selection != nil,
			HasProposalValues:   hasProposalValues(candidates),
			Candidates:          candidates,
		},
		"Checked": r.Method == http.MethodPost || r.URL.Query().Get("check") != "",
		"Error":   selectionErr,
	})
}

func (cfg *apiConfig) handleGenerateIndex(w http.ResponseWriter, r *http.Request) {
	sortKey := r.URL.Query().Get("sort")
	dir := r.URL.Query().Get("dir")
	vis := cfg.visibilityForRequest(r)
	modifiers := vis.filter(cfg.Store.Modifiers())
	sortItems(modifiers, sortKey, dir)
	notice := catalogNotice(r)
	cfg.render(w, r, "generate.html", map[string]any{
		"Title":         "Generator",
		"Modifiers":     modifiers,
		"Sort":          sortKey,
		"Dir":           dir,
		"CatalogNotice": notice,
		"CatalogHidden": notice != "",
	})
}

func (cfg *apiConfig) handleGenerateArchetype(w http.ResponseWriter, r *http.Request) {
	vis := cfg.visibilityForRequest(r)
	arch, ok := cfg.Store.Item(chi.URLParam(r, "id"))
	if !ok || arch.Archetype == nil || !vis.visible(arch) {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	sortKey := r.URL.Query().Get("sort")
	dir := r.URL.Query().Get("dir")
	bases := vis.filter(cfg.Store.BaseCandidates(arch.Archetype.Base.Kind, arch.Archetype.Base.Name))
	bases = filterBaseCandidates(arch, bases)
	sortItems(bases, sortKey, dir)
	cfg.render(w, r, "generate_base.html", map[string]any{
		"Title": "Generate " + arch.DisplayName(),
		"Arch":  arch,
		"Bases": bases,
		"Sort":  sortKey,
		"Dir":   dir,
	})
}

func (cfg *apiConfig) handleGenerateCombo(w http.ResponseWriter, r *http.Request) {
	vis := cfg.visibilityForRequest(r)
	arch, ok := cfg.Store.Item(chi.URLParam(r, "id"))
	if !ok || arch.Archetype == nil || !vis.visible(arch) {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	base, ok := cfg.Store.Item(chi.URLParam(r, "base"))
	if !ok || !vis.visible(base) {
		cfg.renderErrorPage(w, r, http.StatusNotFound, "This page was not found.")
		return
	}
	combo := composeCombo(arch, base)

	var res crafting.Result
	var plan crafting.Plan
	var selection crafting.Selection
	var candidates []materialChoice
	var selectionErr string
	manualChecked := false
	checked := false
	previewURL := "/generate/" + url.PathEscape(arch.ID) + "/" + url.PathEscape(base.ID)
	targetRaw := r.URL.Query().Get("rarity")
	if r.Method == http.MethodPost {
		if v := r.FormValue("target_rarity"); v != "" {
			targetRaw = v
		}
	}
	target := normalizeTargetRarity(combo, targetRaw)
	autoPlan := crafting.Plan{Error: "Sign in to see an automatic proposal."}
	targetRarities := targetRarityChoices(combo)
	if _, ok := currentUser(r); ok {
		if units, err := cfg.cartWorkingUnits(r); err == nil && units != nil {
			checked = true
			if combo.Recipe != nil && combo.Recipe.Kind == "groups" {
				calc := vis.calculator(cfg.Store)
				autoPlan = calc.PlanWithTargetRarity(combo, units, target, "")
				if r.Method == http.MethodPost {
					selection, selectionErr = selectionFromRequest(r)
					manualChecked = selection != nil || selectionErr != ""
				}
				res = calc.Evaluate(combo, units, 3)
				plan = autoPlan
				if selection != nil {
					plan = calc.PlanWithSelection(combo, units, selection, "")
				}
				candidates = materialChoices(combo, units, selection, autoPlan)
			}
		}
	}
	targetAction := ""
	if len(targetRarities) > 0 {
		targetAction = previewURL
	}
	cfg.render(w, r, "generate_combo.html", map[string]any{
		"Title":      combo.Name,
		"Arch":       arch,
		"Base":       base,
		"Combo":      combo,
		"Result":     res,
		"Plan":       plan,
		"Selection":  selection,
		"Candidates": candidates,
		"CartItemID": arch.ID + ":" + base.ID,
		"Picker": materialPickerView{
			DOMID:               "gen-" + arch.ID + "-" + base.ID,
			Action:              "/cart",
			HiddenItemID:        arch.ID + ":" + base.ID,
			CheckAction:         previewURL,
			CheckLabel:          "Preview manual selection",
			ProposalSubmitLabel: "Add proposed selection to cart",
			ManualSubmitLabel:   "Add manual selection to cart",
			TargetAction:        targetAction,
			TargetRarity:        target,
			TargetRarities:      targetRarities,
			Proposal:            autoPlan,
			ManualPlan:          plan,
			ManualChecked:       manualChecked,
			HasSelection:        selection != nil,
			HasProposalValues:   hasProposalValues(candidates),
			Candidates:          candidates,
		},
		"Checked": checked,
		"Error":   selectionErr,
	})
}

// filterBaseCandidates narrows an archetype's base list to items that satisfy
// the group requirement of its recipe. Flame Tongue asks for a [Sword] Weapon,
// so a Greataxe is not offered even though both are mundane weapons.
func filterBaseCandidates(arch *catalog.Item, bases []catalog.Item) []catalog.Item {
	if arch == nil || arch.Recipe == nil || len(arch.Recipe.Groups) == 0 {
		return bases
	}
	out := make([]catalog.Item, 0, len(bases))
	for _, base := range bases {
		if archetypeBaseAllowed(arch, &base) {
			out = append(out, base)
		}
	}
	return out
}

func archetypeBaseAllowed(arch, base *catalog.Item) bool {
	for _, g := range arch.Recipe.Groups {
		for _, o := range g.Options {
			for _, f := range o.Forms {
				if f.Kind != "generic" || !base.MatchesBaseCategory(f.Name) {
					continue
				}
				if groupsContainAll(base.GroupsList(), o.GroupsAll) {
					return true
				}
			}
		}
	}
	return false
}

func groupsContainAll(have, want []string) bool {
	for _, w := range want {
		found := false
		for _, h := range have {
			if strings.EqualFold(h, w) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// comboBaseWords are the generic base words a modifier name can contain. The
// default generated name replaces the first one instead of appending the base,
// so "Weapon of Warning" over a Club is "Club of Warning" and "Smoldering
// Armor" over Leather Armor is "Smoldering Leather Armor". A modifier without
// one of these words keeps the "<modifier> <base>" form: "Flame Tongue
// Greatsword".
var comboBaseWords = regexp.MustCompile(`(?i)\b(Ammunition|Armor|Weapon|Sword|Focus|Instrument)\b`)

// comboName formats a generated item's display name. The default replaces a
// generic base word in the modifier name with the chosen base, or appends the
// base when the modifier has no such word. An archetype can override this with
// a pattern using {name}, {base} and {base_short}. {base_short} drops a
// trailing "Armor", so Barding over Leather Armor is "Leather Barding". Batch
// sizes are left out of the name: "Silvered Ammunition (10)" over "Arrows (20)"
// is "Silvered Arrows", with the output quantity shown separately.
func comboName(arch, base *catalog.Item) string {
	return comboNameFrom(arch.DisplayName(), base.DisplayName(), arch.Archetype, true)
}

// legacyComboName reproduces the pre-DisplayName naming so generated inventory
// units saved with a batch suffix still resolve to their modifier.
func legacyComboName(arch, base *catalog.Item) string {
	return comboNameFrom(arch.Name, base.Name, arch.Archetype, false)
}

func comboNameFrom(name, base string, archetype *catalog.Archetype, replaceBaseWord bool) string {
	if archetype == nil || archetype.NamePattern == "" {
		if replaceBaseWord {
			if m := comboBaseWords.FindStringIndex(name); m != nil {
				return strings.TrimSpace(name[:m[0]] + base + name[m[1]:])
			}
		}
		return strings.TrimSpace(name + " " + base)
	}
	short := strings.TrimSuffix(base, " Armor")
	return strings.TrimSpace(strings.NewReplacer(
		"{name}", name,
		"{base}", base,
		"{base_short}", short,
	).Replace(archetype.NamePattern))
}

// composeCombo builds the generated item page for a base + modifier pair.
//
// A modifier archetype ("Vicious Weapon") replaces its generic "any Weapon"
// requirement with the concrete mundane base, so a Vicious Greataxe is crafted
// from a mundane Greataxe rather than being flattened into generic materials.
//
// The composed item is a real merge of both rows: the modifier supplies its
// magic identity (name, rarity, attunement, description), while the chosen base
// supplies the physical stats (damage, groups, weight, value). Both
// descriptions are kept, so a Flame Tongue Longsword explains the flames and
// still reads as a longsword.
func composeCombo(arch, base *catalog.Item) *catalog.Item {
	combo := *base
	// The composed item keeps the base's catalog identity for recipe matching
	// and inventory references; only its displayed name and recipe change.
	combo.ID = base.ID
	combo.Name = comboName(arch, base)
	combo.Rarity = arch.Rarity
	combo.Magic = arch.Magic || base.Magic
	combo.Archetype = arch.Archetype
	combo.ShortDescription = joinText(" · ", arch.ShortDescription, base.ShortDescription)
	// Separate the modifier and base descriptions with a Markdown rule so the
	// combined text reads as two distinct entries.
	combo.Description = joinText("\n\n---\n\n", arch.Description, base.Description)
	combo.Attunement = firstText(arch.Attunement, base.Attunement)
	// A modifier row often carries placeholder weapon stats ("1d6 slashing",
	// "Sword", "2 lb.") for its generic base. The concrete base always wins;
	// the modifier is only a fallback when the base has nothing to offer.
	combo.Damage = firstText(base.Damage, arch.Damage)
	combo.Groups = firstText(base.Groups, arch.Groups)
	combo.Weight = firstText(base.Weight, arch.Weight)
	combo.Value = firstText(base.Value, arch.Value)
	combo.VariantOf = nil
	combo.VariantLabel = nil

	if arch.Recipe == nil {
		combo.Recipe = nil
		return &combo
	}

	combo.Recipe = cloneRecipe(arch.Recipe)
	if combo.Recipe == nil {
		return &combo
	}
	baseCategory := ""
	if arch.Archetype != nil {
		baseCategory = arch.Archetype.Base.Name
	}
	for gi := range combo.Recipe.Groups {
		g := &combo.Recipe.Groups[gi]
		for oi := range g.Options {
			o := &g.Options[oi]
			for fi := range o.Forms {
				f := &o.Forms[fi]
				if f.Kind == "generic" && strings.EqualFold(f.Name, baseCategory) {
					o.Forms[fi] = catalog.Form{Kind: "item", Name: base.Name, ID: base.ID, Mundane: true}
				}
			}
		}
	}
	return &combo
}

// composeCraftedUnit recovers the modifier behind a generated inventory
// instance. Generated combos are ephemeral, so the crafted unit's name is the
// only record of which modifier was used; its item id already points at the
// chosen base. The returned string is the modifier id, for links back to the
// generator.
func (cfg *apiConfig) composeCraftedUnit(base *catalog.Item, name string, vis catalogVisibility) (*catalog.Item, string) {
	return matchCraftedCombo(cfg.Store.Modifiers(), base, name, vis)
}

func matchCraftedCombo(modifiers []catalog.Item, base *catalog.Item, name string, vis catalogVisibility) (*catalog.Item, string) {
	if base == nil || base.Archetype != nil || name == "" || name == base.Name {
		return nil, ""
	}
	for _, mod := range modifiers {
		arch := mod
		if !vis.visible(&arch) {
			continue
		}
		combo := composeCombo(&arch, base)
		legacy := *combo
		legacy.Name = legacyComboName(&arch, base)
		if combo.Name == name || combo.UnitName() == name ||
			legacy.Name == name || legacy.UnitName() == name {
			return combo, arch.ID
		}
	}
	return nil, ""
}

// firstText returns the first non-blank string pointer, or nil when all are
// blank. It is used to layer a concrete base over an archetype's fallback.
func firstText(values ...*string) *string {
	for _, v := range values {
		if v != nil && strings.TrimSpace(*v) != "" {
			return v
		}
	}
	return nil
}

// joinText joins the non-blank values with sep, dropping duplicates. Generated
// items combine both the modifier and the base description, so an archetype
// that repeats the base text does not render it twice.
func joinText(sep string, values ...*string) *string {
	var parts []string
	seen := map[string]bool{}
	for _, v := range values {
		if v == nil {
			continue
		}
		s := strings.TrimSpace(*v)
		key := strings.ToLower(s)
		if s == "" || seen[key] {
			continue
		}
		seen[key] = true
		parts = append(parts, s)
	}
	if len(parts) == 0 {
		return nil
	}
	joined := strings.Join(parts, sep)
	return &joined
}

func cloneRecipe(r *catalog.Recipe) *catalog.Recipe {
	if r == nil {
		return nil
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return nil
	}
	var out catalog.Recipe
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return &out
}
