package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/crafting"
)

const selectionFieldPrefix = "sel_"

// validationError carries a user-facing form message that is shown verbatim.
type validationError string

func (e validationError) Error() string { return string(e) }

func validationErrorf(format string, args ...any) error {
	return validationError(fmt.Sprintf(format, args...))
}

// materialChoice is one stack shown in the manual material picker. Selected is
// the current quantity from the explicit selection (zero when the line uses the
// automatic planner); Auto is the quantity the automatic plan would take.
type materialChoice struct {
	Unit     crafting.Unit
	Selected int
	Auto     int
	Matches  []string
}

// materialPickerView renders an explicit automatic proposal next to a blank
// manual selection form. The proposal is never committed unless the user
// accepts it; manual inputs are independent and start at zero.
type materialPickerView struct {
	DOMID               string
	Action              string
	HiddenItemID        string
	CheckAction         string
	CheckLabel          string
	ProposalSubmitLabel string
	ManualSubmitLabel   string
	TargetAction        string
	TargetRarity        string
	TargetRarities      []string
	Proposal            crafting.Plan
	ManualPlan          crafting.Plan
	ManualChecked       bool
	HasSelection        bool
	HasProposalValues   bool
	Candidates          []materialChoice
}

// selectionFromForm reads sel_<unit id>=<quantity> inputs. The bool reports
// whether any selection input was present, which lets an all-zero manual form
// be rejected instead of silently falling back to automatic planning.
func selectionFromForm(r *http.Request) (crafting.Selection, bool, error) {
	sel := crafting.Selection{}
	found := false
	for key, values := range r.PostForm {
		if !strings.HasPrefix(key, selectionFieldPrefix) {
			continue
		}
		found = true
		id := strings.TrimPrefix(key, selectionFieldPrefix)
		if id == "" {
			continue
		}
		raw := ""
		if len(values) > 0 {
			raw = strings.TrimSpace(values[0])
		}
		if raw == "" {
			raw = "0"
		}
		qty, err := strconv.Atoi(raw)
		if err != nil {
			return nil, true, validationErrorf("Selected quantities must be whole numbers.")
		}
		if qty < 0 {
			return nil, true, validationErrorf("Selected quantities cannot be negative.")
		}
		if qty > 0 {
			sel[id] = qty
		}
	}
	if !found {
		return nil, false, nil
	}
	return sel, true, nil
}

// selectionFromRequest reads a selection submitted to a recipe preview page.
// Only POST forms can carry one; a reset button or an all-zero selection falls
// back to automatic planning.
func selectionFromRequest(r *http.Request) (crafting.Selection, string) {
	if r.Method != http.MethodPost {
		return nil, ""
	}
	if err := r.ParseForm(); err != nil {
		return nil, "Bad form."
	}
	if r.FormValue("reset") != "" {
		return nil, ""
	}
	sel, present, err := selectionFromForm(r)
	if err != nil {
		return nil, err.Error()
	}
	if !present || len(sel) == 0 {
		return nil, ""
	}
	return sel, ""
}

func encodeSelection(sel crafting.Selection) string {
	if len(sel) == 0 {
		return ""
	}
	raw, err := json.Marshal(sel)
	if err != nil {
		return ""
	}
	return string(raw)
}

func decodeSelection(raw string) (crafting.Selection, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var sel crafting.Selection
	if err := json.Unmarshal([]byte(raw), &sel); err != nil {
		return nil, err
	}
	if len(sel) == 0 {
		return nil, nil
	}
	return sel, nil
}

// selectionFromConsumed turns an automatic plan's allocations into an explicit
// selection so a button can prefill the manual picker with the planner's choice.
func selectionFromConsumed(consumed []crafting.Allocation) crafting.Selection {
	if len(consumed) == 0 {
		return nil
	}
	sel := make(crafting.Selection, len(consumed))
	for _, a := range consumed {
		if a.Quantity > 0 {
			sel[a.UnitID] = a.Quantity
		}
	}
	if len(sel) == 0 {
		return nil
	}
	return sel
}

// selectionsEqual reports whether two explicit selections consume the same
// stacks and quantities. A nil selection is equal to an empty one.
func selectionsEqual(a, b crafting.Selection) bool {
	if len(a) != len(b) {
		return false
	}
	for id, qty := range a {
		if b[id] != qty {
			return false
		}
	}
	return true
}

// selectionMatchesProposal reports whether an explicit selection is exactly
// what the automatic planner would propose, either normally or for one of the
// supported target rarities. Accepted proposals are stored as explicit
// selections so the reserved units stay fixed, and this keeps their cart label
// accurate.
func selectionMatchesProposal(calc *crafting.Calculator, item *catalog.Item, units []crafting.Unit, selection crafting.Selection, preferredTrait string) bool {
	if len(selection) == 0 {
		return false
	}
	matches := func(plan crafting.Plan) bool {
		return plan.Valid && selectionsEqual(selection, selectionFromConsumed(plan.Consumed))
	}
	if matches(calc.PlanWithTrait(item, units, preferredTrait)) {
		return true
	}
	for _, rarity := range targetRarityChoices(item) {
		if matches(calc.PlanWithTargetRarity(item, units, rarity, preferredTrait)) {
			return true
		}
	}
	return false
}

// materialChoices lists the usable stacks. Selected is the explicit manual
// selection (zero when none is stored); Auto records what the automatic
// proposal would use so the UI can show both without overwriting either.
func materialChoices(item *catalog.Item, units []crafting.Unit, selection crafting.Selection, autoPlan crafting.Plan) []materialChoice {
	usable := crafting.UsableUnits(item, units)
	selected := map[string]int{}
	for id, qty := range selection {
		selected[id] = qty
	}
	auto := map[string]int{}
	if autoPlan.Valid {
		for _, a := range autoPlan.Consumed {
			auto[a.UnitID] = a.Quantity
		}
	}
	out := make([]materialChoice, 0, len(usable))
	groups := item.Recipe.Groups
	for _, u := range usable {
		out = append(out, materialChoice{
			Unit:     u,
			Selected: selected[u.ID],
			Auto:     auto[u.ID],
			Matches:  unitMatchReasons(u, groups),
		})
	}
	return out
}

// unitMatchReasons explains which requirement groups/options a usable stack
// qualifies for, so the manual picker is not a mystery list.
func unitMatchReasons(u crafting.Unit, groups []catalog.Group) []string {
	var out []string
	for gi, g := range groups {
		if g.MinRarity != "" && catalog.RarityRank(u.Rarity) < catalog.RarityRank(g.MinRarity) {
			continue
		}
		label := fmt.Sprintf("group %d", gi+1)
		if g.TraitMode == "variable" {
			if u.Trait != "" {
				out = append(out, label+": trait "+u.Trait)
			}
			continue
		}
		for _, opt := range g.Options {
			if crafting.MatchOption(u, opt) {
				out = append(out, label+": "+optionMatchLabel(opt))
				break
			}
		}
	}
	return out
}

func optionMatchLabel(opt catalog.Option) string {
	var parts []string
	for _, f := range opt.Forms {
		switch f.Kind {
		case "raw":
			parts = append(parts, f.Name)
		case "generic":
			parts = append(parts, "any "+f.Name)
		case "item":
			name := f.Name
			if name == "" {
				name = f.ID
			}
			parts = append(parts, name)
		}
	}
	if len(parts) == 0 && opt.AnyRaw {
		parts = append(parts, "any raw material")
	}
	if len(opt.Traits) > 0 {
		parts = append(parts, "trait "+strings.Join(opt.Traits, "/"))
	}
	if len(parts) == 0 {
		return "requirement"
	}
	return strings.Join(parts, " / ")
}

// recipeRarityRank is the minimum rarity an output can have before materials
// are considered.
func recipeRarityRank(item *catalog.Item) int {
	if item == nil || item.Recipe == nil {
		return 0
	}
	rarity := item.Recipe.Rarity
	if rarity == "" {
		rarity = item.Rarity
	}
	return catalog.RarityRank(rarity)
}

// targetRarityChoices lists rarities above the recipe's base rarity that can be
// requested for an automatic proposal. Unknown/varies rarity offers all tiers.
func targetRarityChoices(item *catalog.Item) []string {
	base := recipeRarityRank(item)
	out := make([]string, 0, len(rarities))
	for _, r := range rarities {
		if base <= 0 || catalog.RarityRank(r) > base {
			out = append(out, r)
		}
	}
	return out
}

// normalizeTargetRarity returns the canonical rarity choice for raw, or "" when
// the request asks for no target (or a target that cannot raise the output).
func normalizeTargetRarity(item *catalog.Item, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	for _, choice := range targetRarityChoices(item) {
		if strings.EqualFold(choice, raw) {
			return choice
		}
	}
	return ""
}

// hasProposalValues reports whether any candidate stack has a proposed amount.
func hasProposalValues(choices []materialChoice) bool {
	for _, c := range choices {
		if c.Auto > 0 {
			return true
		}
	}
	return false
}
