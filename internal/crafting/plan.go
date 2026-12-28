package crafting

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Nico-DM/craftingo/internal/catalog"
)

// Allocation is one unit consumed by a plan. Quantity is the number of items
// taken from the stack; a crafted stack may contribute only part of its items,
// or one item may satisfy several trait requirement units.
type Allocation struct {
	UnitID   string
	Name     string
	Kind     string
	Rarity   string
	Trait    string
	TraitQty int
	Quantity int
}

// GroupPlan is the resolved allocation for one requirement group.
type GroupPlan struct {
	Position    int
	Option      catalog.Option
	OptionIndex int
	Required    int
	Trait       string
	Consumed    []Allocation
}

// Selection maps inventory unit ids to the quantity the crafter chose to
// consume from that stack. It is one shared pool: every selected unit counts
// toward every requirement group it qualifies for.
type Selection map[string]int

// Plan is a concrete allocation of inventory units to one craft. A unit can
// satisfy several groups in the same recipe (the game counts it toward every
// group it qualifies for), but it is only removed from the inventory once.
type Plan struct {
	Item        *catalog.Item
	Groups      []GroupPlan
	Consumed    []Allocation
	Extra       []Allocation
	TraitTotals map[string]int
	Output      Unit
	Valid       bool
	Manual      bool
	Excess      bool
	Error       string
}

const maxPlanAttempts = 20000

// Plan allocates units to an item's recipe, choosing the most prominent trait
// for the output.
func (c *Calculator) Plan(item *catalog.Item, units []Unit) Plan {
	return c.PlanWithSelection(item, units, nil, "")
}

// PlanWithTrait is Plan with an explicit output trait for tie-breaking.
func (c *Calculator) PlanWithTrait(item *catalog.Item, units []Unit, preferredTrait string) Plan {
	return c.PlanWithSelection(item, units, nil, preferredTrait)
}

// PlanWithTargetRarity plans an automatic proposal using only units at or above
// targetRarity, preferring the lowest eligible rarity so selecting Rare does not
// spend Legendary stock unnecessarily. An empty or unknown target falls back to
// the ordinary automatic planner, which also prefers lower-rarity materials so
// a Common recipe does not upgrade its output by spending Uncommon stock.
func (c *Calculator) PlanWithTargetRarity(item *catalog.Item, units []Unit, targetRarity, preferredTrait string) Plan {
	targetRank := catalog.RarityRank(targetRarity)
	if targetRank <= 0 {
		return c.PlanWithSelection(item, units, nil, preferredTrait)
	}
	eligible := make([]Unit, 0, len(units))
	for _, u := range units {
		if catalog.RarityRank(u.Rarity) >= targetRank {
			eligible = append(eligible, u)
		}
	}
	p := Plan{Item: item}
	if item == nil || item.Recipe == nil || item.Recipe.Kind != "groups" {
		p.Error = "This item has no material recipe."
		return p
	}
	work := cloneUnits(eligible)
	c.derive(work)
	return c.planAutomatic(item, work, preferredTrait)
}

// PlanWithSelection plans a craft from an explicit shared pool of inventory
// units. A nil selection uses the automatic planner; a non-nil selection must
// cover every requirement group, though it may consume extra units (reported
// by Excess and Extra) and must be fully available in units.
func (c *Calculator) PlanWithSelection(item *catalog.Item, units []Unit, selection Selection, preferredTrait string) Plan {
	work := cloneUnits(units)
	if selection == nil {
		p := Plan{Item: item}
		if item == nil || item.Recipe == nil || item.Recipe.Kind != "groups" {
			p.Error = "This item has no material recipe."
			return p
		}
		c.derive(work)
		return c.planAutomatic(item, work, preferredTrait)
	}
	p := Plan{Item: item}
	if item == nil || item.Recipe == nil || item.Recipe.Kind != "groups" {
		p.Error = "This item has no material recipe."
		return p
	}
	c.derive(work)

	byID := make(map[string]Unit, len(work))
	for _, u := range work {
		byID[u.ID] = u
	}

	p.Manual = true
	selected, err := selectionAllocations(selection, byID)
	if err != nil {
		p.Error = err.Error()
		return p
	}
	if len(selected) == 0 {
		p.Error = "Select at least one material, or use the proposed automatic selection."
		return p
	}
	for _, a := range selected {
		u := byID[a.UnitID]
		if !unitUsableByGroups(u, item.Recipe.Groups) {
			p.Error = "Selected material " + unitLabel(u) + " cannot satisfy any requirement of this recipe."
			return p
		}
	}
	groups, err := allocateSelected(item.Recipe.Groups, selected, byID)
	if err != nil {
		p.Error = err.Error()
		return p
	}
	consumed := selected
	p.Extra = extraAllocations(consumed, groups)
	p.Excess = selectionHasExcess(item.Recipe.Groups, selected, byID)
	p.Groups = groups
	p.Consumed = consumed
	return c.finishPlan(p, byID, preferredTrait)
}

// planAutomatic runs the automatic planner. Materials are spent lowest rarity
// first so a recipe does not raise its output rarity unnecessarily; target
// rarity callers have already filtered out units below the requested rarity.
func (c *Calculator) planAutomatic(item *catalog.Item, work []Unit, preferredTrait string) Plan {
	p := Plan{Item: item}
	byID := make(map[string]Unit, len(work))
	for _, u := range work {
		byID[u.ID] = u
	}
	attempts := 0
	groups, ok := allocate(item.Recipe.Groups, 0, work, nil, &attempts)
	if !ok {
		p.Error = "Not enough materials to assign every requirement."
		return p
	}
	p.Groups = groups
	p.Consumed = mergeConsumed(groups)
	return c.finishPlan(p, byID, preferredTrait)
}

// finishPlan computes the output, trait totals and validity from groups/consumed.
func (c *Calculator) finishPlan(p Plan, byID map[string]Unit, preferredTrait string) Plan {
	item := p.Item
	recipeRarity := item.Recipe.Rarity
	if recipeRarity == "" {
		recipeRarity = item.Rarity
	}
	outRank := catalog.RarityRank(recipeRarity)
	lowest := 0
	traitTotals := map[string]int{}
	for _, a := range p.Consumed {
		u := byID[a.UnitID]
		if r := catalog.RarityRank(u.Rarity); r > 0 && (lowest == 0 || r < lowest) {
			lowest = r
		}
		if u.Trait == "" {
			continue
		}
		traitTotals[u.Trait] += selectedTraitAmount(u, a.Quantity)
	}
	if lowest > outRank {
		outRank = lowest
	}

	chosenTrait := preferredTrait
	if chosenTrait != "" {
		if _, ok := traitTotals[chosenTrait]; !ok {
			chosenTrait = ""
		}
	}
	if chosenTrait == "" {
		best := 0
		for trait, total := range traitTotals {
			if total > best || (total == best && (chosenTrait == "" || trait < chosenTrait)) {
				chosenTrait, best = trait, total
			}
		}
	}

	name := item.UnitName()
	out := Unit{
		Kind:     "crafted",
		FormKind: "item",
		FormName: name,
		ItemID:   item.ID,
		Category: item.Category,
		Subtype:  itemSubtypeOf(item),
		Name:     name,
		Rarity:   rarityName(outRank, recipeRarity),
		Trait:    chosenTrait,
		TraitQty: traitTotals[chosenTrait],
		Quantity: item.Recipe.OutputQty(),
		Magic:    item.Magic,
		Groups:   outputGroups(item, p.Consumed, byID),
		Tags:     outputTags(item, p.Groups, p.Consumed, byID),
	}

	p.TraitTotals = traitTotals
	p.Output = out
	p.Valid = true
	p.Error = ""
	return p
}

// UsableUnits returns the inventory stacks that could satisfy at least one
// requirement group of the item, in their existing order. It is used to render
// the manual selection picker.
func UsableUnits(item *catalog.Item, units []Unit) []Unit {
	if item == nil || item.Recipe == nil || item.Recipe.Kind != "groups" {
		return nil
	}
	out := make([]Unit, 0, len(units))
	for _, u := range units {
		if u.Quantity > 0 && unitUsableByGroups(u, item.Recipe.Groups) {
			out = append(out, u)
		}
	}
	return out
}

// validationError carries a user-facing planner message that is shown verbatim
// in the UI. Keeping it distinct from internal error text lets the message keep
// normal sentence capitalization and punctuation.
type validationError string

func (e validationError) Error() string { return string(e) }

func validationErrorf(format string, args ...any) error {
	return validationError(fmt.Sprintf(format, args...))
}

// selectionAllocations validates that every selected unit still exists and has
// enough quantity, and builds the consumed allocations in a deterministic order.
func selectionAllocations(selection Selection, byID map[string]Unit) ([]Allocation, error) {
	out := make([]Allocation, 0, len(selection))
	for id, qty := range selection {
		if qty <= 0 {
			return nil, validationErrorf("Selected material quantities must be positive.")
		}
		u, ok := byID[id]
		if !ok || u.Quantity <= 0 {
			return nil, validationErrorf("A selected material is no longer available in the inventory.")
		}
		if qty > u.Quantity {
			return nil, validationErrorf("%s only has %d available (selected %d).", unitLabel(u), u.Quantity, qty)
		}
		out = append(out, Allocation{
			UnitID: id, Name: u.Name, Kind: u.Kind, Rarity: u.Rarity,
			Trait: u.Trait, TraitQty: u.TraitQty, Quantity: qty,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].UnitID < out[j].UnitID
	})
	return out, nil
}

func unitLabel(u Unit) string {
	if strings.TrimSpace(u.Name) != "" {
		return u.Name
	}
	if strings.TrimSpace(u.FormName) != "" {
		return u.FormName
	}
	return u.ID
}

func unitMeetsMinRarity(u Unit, g catalog.Group) bool {
	return g.MinRarity == "" || catalog.RarityRank(u.Rarity) >= catalog.RarityRank(g.MinRarity)
}

func unitUsableByGroups(u Unit, groups []catalog.Group) bool {
	for _, g := range groups {
		if !unitMeetsMinRarity(u, g) {
			continue
		}
		if groupRequiresTraitAmount(g) && !canMeetTraitAmount(u, groups) {
			continue
		}
		if g.TraitMode == "variable" {
			if u.Trait != "" {
				return true
			}
			continue
		}
		if len(g.Options) == 0 {
			return true
		}
		for _, opt := range g.Options {
			if MatchOption(u, opt) {
				return true
			}
		}
	}
	return false
}

// selectedTraitAmount is the trait contribution of qty items from one selected
// stack. Crafted items keep their per-item trait magnitude; raw items count one.
func selectedTraitAmount(u Unit, qty int) int {
	if qty <= 0 {
		return 0
	}
	if u.Kind == "crafted" {
		return qty * craftedTraitPerItem(u)
	}
	return qty
}

func selectedOptionAmount(selected []Allocation, byID map[string]Unit, g catalog.Group, opt catalog.Option, bound string, traitBased bool, groups []catalog.Group) int {
	total := 0
	for _, a := range selected {
		u := byID[a.UnitID]
		if !unitMeetsMinRarity(u, g) {
			continue
		}
		if groupRequiresTraitAmount(g) && !canMeetTraitAmount(u, groups) {
			continue
		}
		if bound != "" && !strings.EqualFold(u.Trait, bound) {
			continue
		}
		if !MatchOption(u, opt) {
			continue
		}
		if traitBased {
			total += selectedTraitAmount(u, a.Quantity)
		} else {
			total += a.Quantity
		}
	}
	return total
}

// allocateSelected turns one shared selected pool into per-group plans. Every
// group independently picks the option with the largest selected contribution;
// the same unit can be credited to every group it qualifies for.
func allocateSelected(groups []catalog.Group, selected []Allocation, byID map[string]Unit) ([]GroupPlan, error) {
	prior := make([]GroupPlan, 0, len(groups))
	for _, g := range groups {
		traitBased := groupUsesTraits(g)
		bound := ""
		if g.TraitMode == "variable" {
			bound = boundTrait(g, prior)
			if bound == "" {
				return nil, validationErrorf("Selected materials do not set the trait for requirement %d× (%s).", g.Quantity, renderGroupRequirement(g))
			}
		}
		options := g.Options
		if len(options) == 0 {
			options = []catalog.Option{{}}
		}
		bestIdx, bestHave := 0, -1
		for oi, opt := range options {
			have := selectedOptionAmount(selected, byID, g, opt, bound, traitBased, groups)
			if have > bestHave {
				bestIdx, bestHave = oi, have
			}
		}
		if g.Quantity > 0 && bestHave < g.Quantity {
			return nil, validationErrorf("Selected materials cover %d of %d required for %s.", max(bestHave, 0), g.Quantity, renderGroupRequirement(g))
		}
		var allocs []Allocation
		if g.Quantity > 0 {
			opt := options[bestIdx]
			for _, a := range selected {
				u := byID[a.UnitID]
				if !unitMeetsMinRarity(u, g) {
					continue
				}
				if groupRequiresTraitAmount(g) && !canMeetTraitAmount(u, groups) {
					continue
				}
				if g.TraitMode == "variable" && !strings.EqualFold(u.Trait, bound) {
					continue
				}
				if !MatchOption(u, opt) {
					continue
				}
				allocs = append(allocs, a)
			}
		}
		opt := options[bestIdx]
		oi := bestIdx
		if len(g.Options) == 0 {
			oi = 0
		}
		gp := GroupPlan{
			Position: g.Position, Option: opt, OptionIndex: oi,
			Required: g.Quantity, Trait: bound, Consumed: allocs,
		}
		prior = append(prior, gp)
	}
	return prior, nil
}

func renderGroupRequirement(g catalog.Group) string {
	if g.TraitMode == "variable" {
		return "same trait as material"
	}
	parts := make([]string, 0, len(g.Options))
	for _, opt := range g.Options {
		parts = append(parts, RenderOption(opt))
	}
	if len(parts) == 0 {
		return "any matching unit"
	}
	return strings.Join(parts, " or ")
}

func extraAllocations(selected []Allocation, groups []GroupPlan) []Allocation {
	credited := map[string]bool{}
	for _, gp := range groups {
		for _, a := range gp.Consumed {
			credited[a.UnitID] = true
		}
	}
	var extra []Allocation
	for _, a := range selected {
		if !credited[a.UnitID] {
			extra = append(extra, a)
		}
	}
	return extra
}

// selectionHasExcess reports whether at least one selected item can be removed
// while every requirement stays covered. Extra selected units are still
// consumed, so the UI warns about them.
func selectionHasExcess(groups []catalog.Group, selected []Allocation, byID map[string]Unit) bool {
	for i, a := range selected {
		reduced := make([]Allocation, 0, len(selected))
		for j, b := range selected {
			if i != j {
				reduced = append(reduced, b)
				continue
			}
			if a.Quantity > 1 {
				b.Quantity--
				reduced = append(reduced, b)
			}
		}
		if len(reduced) == 0 {
			continue
		}
		if _, err := allocateSelected(groups, reduced, byID); err == nil {
			return true
		}
	}
	return false
}

// ApplyPlan returns units with a plan's allocation removed.
func ApplyPlan(units []Unit, p Plan) []Unit {
	out := cloneUnits(units)
	idx := make(map[string]int, len(out))
	for i := range out {
		idx[out[i].ID] = i
	}
	for _, a := range p.Consumed {
		i, ok := idx[a.UnitID]
		if !ok {
			continue
		}
		out[i].Quantity -= a.Quantity
	}
	kept := out[:0]
	for _, u := range out {
		if u.Quantity > 0 {
			kept = append(kept, u)
		}
	}
	return kept
}

// allocate chooses an option for every group. A unit counts toward every group
// it qualifies for: quantities already committed by earlier groups are credited
// to later groups before any additional stock is consumed.
func allocate(groups []catalog.Group, gi int, units []Unit, prior []GroupPlan, attempts *int) ([]GroupPlan, bool) {
	if gi >= len(groups) {
		return prior, true
	}
	*attempts++
	if *attempts > maxPlanAttempts {
		return nil, false
	}
	g := groups[gi]
	traitBased := groupUsesTraits(g)
	bound := ""
	if g.TraitMode == "variable" {
		bound = boundTrait(g, prior)
		if bound == "" {
			return nil, false
		}
	}

	options := g.Options
	if len(options) == 0 {
		options = []catalog.Option{{}}
	}
	order := make([]int, len(options))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return optionAvailable(units, g, options[order[a]], bound, traitBased, groups) >
			optionAvailable(units, g, options[order[b]], bound, traitBased, groups)
	})

	for _, oi := range order {
		opt := options[oi]
		allocs, ok := consumeOption(units, g, opt, bound, traitBased, groups, prior)
		if !ok {
			continue
		}
		gp := GroupPlan{
			Position: g.Position, Option: opt, OptionIndex: oi,
			Required: g.Quantity, Trait: bound, Consumed: allocs,
		}
		nextPrior := append(append([]GroupPlan{}, prior...), gp)
		if final, ok := allocate(groups, gi+1, units, nextPrior, attempts); ok {
			return final, true
		}
	}
	return nil, false
}

func optionAvailable(units []Unit, g catalog.Group, opt catalog.Option, bound string, traitBased bool, groups []catalog.Group) int {
	total := 0
	for _, u := range units {
		if u.Quantity <= 0 {
			continue
		}
		if g.MinRarity != "" && catalog.RarityRank(u.Rarity) < catalog.RarityRank(g.MinRarity) {
			continue
		}
		if groupRequiresTraitAmount(g) && !canMeetTraitAmount(u, groups) {
			continue
		}
		if bound != "" && !strings.EqualFold(u.Trait, bound) {
			continue
		}
		if !MatchOption(u, opt) {
			continue
		}
		if traitBased {
			total += unitTraitAmount(u)
		} else {
			total += u.Quantity
		}
	}
	return total
}

// committedQuantities reports how many items from each stack earlier groups
// already committed. Groups share the same pool, and mergeConsumed keeps the
// largest quantity per stack, so the committed amount is the max.
func committedQuantities(prior []GroupPlan) map[string]int {
	committed := map[string]int{}
	for _, gp := range prior {
		for _, a := range gp.Consumed {
			if a.Quantity > committed[a.UnitID] {
				committed[a.UnitID] = a.Quantity
			}
		}
	}
	return committed
}

func consumeOption(units []Unit, g catalog.Group, opt catalog.Option, bound string, traitBased bool, groups []catalog.Group, prior []GroupPlan) ([]Allocation, bool) {
	need := g.Quantity
	if need <= 0 {
		return nil, true
	}
	committed := committedQuantities(prior)

	type candidate struct {
		unit        Unit
		already     int // items already committed by earlier groups
		remaining   int // items still free for this group
		perUnit     int // contribution of one item to this group
		amount      int // total potential contribution
		flexibility int
	}
	var candidates []candidate
	for _, u := range units {
		if u.Quantity <= 0 {
			continue
		}
		if g.MinRarity != "" && catalog.RarityRank(u.Rarity) < catalog.RarityRank(g.MinRarity) {
			continue
		}
		if groupRequiresTraitAmount(g) && !canMeetTraitAmount(u, groups) {
			continue
		}
		if bound != "" && !strings.EqualFold(u.Trait, bound) {
			continue
		}
		if !MatchOption(u, opt) {
			continue
		}
		already := min(committed[u.ID], u.Quantity)
		perUnit := 1
		if traitBased && u.Kind == "crafted" {
			perUnit = craftedTraitPerItem(u)
		}
		amount := u.Quantity * perUnit
		if amount <= 0 {
			continue
		}
		candidates = append(candidates, candidate{
			unit: u, already: already, remaining: u.Quantity - already,
			perUnit: perUnit, amount: amount,
			flexibility: unitFlexibility(u, groups),
		})
	}
	// Spend lower-rarity stock before more valuable materials so a recipe does
	// not raise its output rarity unnecessarily. Within the same rarity prefer
	// the least flexible stacks first, and among equals the smallest
	// contribution, so large stacks and versatile units stay available.
	sort.SliceStable(candidates, func(a, b int) bool {
		ca, cb := candidates[a], candidates[b]
		ra, rb := catalog.RarityRank(ca.unit.Rarity), catalog.RarityRank(cb.unit.Rarity)
		if ra != rb {
			return ra < rb
		}
		if ca.flexibility != cb.flexibility {
			return ca.flexibility < cb.flexibility
		}
		return ca.amount < cb.amount
	})

	var allocs []Allocation
	allocIndex := map[string]int{}
	addAlloc := func(u Unit, qty int) {
		if qty <= 0 {
			return
		}
		if idx, ok := allocIndex[u.ID]; ok {
			allocs[idx].Quantity += qty
			return
		}
		allocIndex[u.ID] = len(allocs)
		allocs = append(allocs, Allocation{
			UnitID: u.ID, Name: u.Name, Kind: u.Kind,
			Rarity: u.Rarity, Trait: u.Trait, TraitQty: u.TraitQty, Quantity: qty,
		})
	}

	// Credit units already committed by earlier groups before consuming more:
	// the same Greatsword that satisfies a [Sword] Weapon group also counts
	// toward an 8x Fiery group.
	for _, cand := range candidates {
		if need <= 0 {
			break
		}
		if cand.already <= 0 {
			continue
		}
		addAlloc(cand.unit, cand.already)
		need -= cand.already * cand.perUnit
		if need < 0 {
			need = 0
		}
	}

	for _, cand := range candidates {
		if need <= 0 {
			break
		}
		if cand.remaining <= 0 {
			continue
		}
		items := cand.remaining
		if cand.perUnit > 1 {
			// A crafted stack contributes TraitQty per item. Consume only as
			// many items as the remaining trait units need.
			items = min((need+cand.perUnit-1)/cand.perUnit, cand.remaining)
		} else if items > need {
			items = need
		}
		if items < 1 {
			continue
		}
		addAlloc(cand.unit, items)
		need -= items * cand.perUnit
	}
	if need > 0 {
		return nil, false
	}
	return allocs, true
}

func unitFlexibility(u Unit, groups []catalog.Group) int {
	n := 0
	for _, g := range groups {
		if g.TraitMode == "variable" {
			continue
		}
		if groupRequiresTraitAmount(g) && !canMeetTraitAmount(u, groups) {
			continue
		}
		for _, o := range g.Options {
			if MatchOption(u, o) {
				n++
				break
			}
		}
	}
	return n
}

func boundTrait(g catalog.Group, prior []GroupPlan) string {
	idx := 0
	if g.TraitVar != nil {
		idx = *g.TraitVar - 1
	}
	if idx < 0 || idx >= len(prior) {
		return ""
	}
	totals := map[string]int{}
	for _, a := range prior[idx].Consumed {
		if a.Trait == "" {
			continue
		}
		amount := a.Quantity
		if a.Kind == "crafted" {
			perItem := a.TraitQty
			if perItem <= 0 {
				perItem = 1
			}
			amount = a.Quantity * perItem
		}
		totals[a.Trait] += amount
	}
	best, bestTotal := "", 0
	for trait, total := range totals {
		if total > bestTotal || (total == bestTotal && (best == "" || trait < best)) {
			best, bestTotal = trait, total
		}
	}
	return best
}

// mergeConsumed keeps the largest amount any group took from a stack, because
// groups share the same pool instead of allocating it separately.
func mergeConsumed(groups []GroupPlan) []Allocation {
	order := []string{}
	merged := map[string]Allocation{}
	for _, gp := range groups {
		for _, a := range gp.Consumed {
			if existing, ok := merged[a.UnitID]; ok {
				if a.Quantity > existing.Quantity {
					existing.Quantity = a.Quantity
				}
				merged[a.UnitID] = existing
				continue
			}
			order = append(order, a.UnitID)
			merged[a.UnitID] = a
		}
	}
	out := make([]Allocation, 0, len(order))
	for _, id := range order {
		out = append(out, merged[id])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func outputGroups(item *catalog.Item, consumed []Allocation, byID map[string]Unit) []string {
	var out []string
	// A magic item keeps the groups of the base it was crafted from, so a
	// Flame Tongue made from a Rapier is still an Agile Sword. Prefer the
	// consumed base over the item's own groups: an item with several possible
	// bases (Dragon Wing Bow) lists the union on its catalog row, but only the
	// chosen base's groups belong on the crafted instance.
	for _, a := range consumed {
		for _, g := range byID[a.UnitID].Groups {
			out = appendUniqueFold(out, g)
		}
	}
	if len(out) > 0 {
		return out
	}
	// Items made only from raw materials have no base groups to inherit.
	for _, g := range item.GroupsList() {
		out = appendUniqueFold(out, g)
	}
	return out
}

func outputTags(item *catalog.Item, groups []GroupPlan, consumed []Allocation, byID map[string]Unit) []string {
	var tags []string
	for _, t := range item.IntrinsicTags {
		tags = appendUniqueFold(tags, t)
	}
	consumedTags := map[string]bool{}
	for _, a := range consumed {
		for _, t := range byID[a.UnitID].Tags {
			consumedTags[strings.ToLower(t)] = true
		}
	}
	for _, gp := range groups {
		for _, t := range gp.Option.OutputTags {
			tags = appendUniqueFold(tags, t)
		}
		for _, t := range gp.Option.OutputTagsAny {
			if consumedTags[strings.ToLower(t)] {
				tags = appendUniqueFold(tags, t)
			}
		}
	}
	return tags
}

func appendUniqueFold(list []string, v string) []string {
	if v == "" || containsFold(list, v) {
		return list
	}
	return append(list, v)
}

func cloneUnits(units []Unit) []Unit {
	out := make([]Unit, len(units))
	copy(out, units)
	for i := range out {
		if units[i].Tags != nil {
			out[i].Tags = append([]string(nil), units[i].Tags...)
		}
		if units[i].Groups != nil {
			out[i].Groups = append([]string(nil), units[i].Groups...)
		}
	}
	return out
}

func itemSubtypeOf(it *catalog.Item) string {
	if it == nil || it.Subtype == nil {
		return ""
	}
	return *it.Subtype
}

func rarityName(rank int, fallback string) string {
	switch rank {
	case 1:
		return "Common"
	case 2:
		return "Uncommon"
	case 3:
		return "Rare"
	case 4:
		return "Very Rare"
	case 5:
		return "Legendary"
	}
	return fallback
}
