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

// materialChoice is one stack shown in the manual material picker. Selected is
// the current quantity from the explicit selection (zero when the line uses the
// automatic planner); Auto is the quantity the automatic plan would take.
type materialChoice struct {
	Unit     crafting.Unit
	Selected int
	Auto     int
}

// materialPickerView is the form rendered for choosing specific stacks and
// quantities. Action is the primary submit target; CheckAction (when set)
// previews the inputs, and AutoAction fills them with the automatic choice.
type materialPickerView struct {
	DOMID         string
	Action        string
	HiddenItemID  string
	SubmitLabel   string
	CheckAction   string
	CheckLabel    string
	AutoAction    string
	AutoAvailable bool
	Candidates    []materialChoice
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
			return nil, true, fmt.Errorf("Selected quantities must be whole numbers.")
		}
		if qty < 0 {
			return nil, true, fmt.Errorf("Selected quantities cannot be negative.")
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
// Only POST forms can carry one; a reset button falls back to automatic.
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
	if !present {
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

// materialChoices lists the usable stacks. Quantities start at zero unless an
// explicit selection is stored; Auto records what the automatic plan would use
// so the picker's button can fill those values in.
func materialChoices(item *catalog.Item, units []crafting.Unit, selection crafting.Selection, autoPlan crafting.Plan) []materialChoice {
	usable := crafting.UsableUnits(item, units)
	selected := map[string]int{}
	if selection != nil {
		for id, qty := range selection {
			selected[id] = qty
		}
	}
	auto := map[string]int{}
	if autoPlan.Valid {
		for _, a := range autoPlan.Consumed {
			auto[a.UnitID] = a.Quantity
		}
	}
	out := make([]materialChoice, 0, len(usable))
	for _, u := range usable {
		out = append(out, materialChoice{Unit: u, Selected: selected[u.ID], Auto: auto[u.ID]})
	}
	return out
}
