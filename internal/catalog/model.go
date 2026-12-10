// Package catalog holds the canonical data types shared by the importer, the
// web app and the crafting calculator.
package catalog

import (
	"regexp"
	"strings"
)

var batchQuantityRE = regexp.MustCompile(`\((\d+)\)\s*$`)

// BatchQuantity reads the output count encoded in a catalog name. A trailing
// bare `(N)` is how the dataset spells "one craft makes N of these"
// ("Arrows (20)", "Bead of Force (7)"). Parentheses with any other content
// ("Luck Blade (3 charges)") describe the item, not a batch.
func BatchQuantity(name string) int {
	m := batchQuantityRE.FindStringSubmatch(name)
	if m == nil {
		return 1
	}
	n := 0
	for _, r := range m[1] {
		n = n*10 + int(r-'0')
	}
	if n < 1 {
		return 1
	}
	return n
}

// StripBatchQuantity removes a trailing output count from a name.
func StripBatchQuantity(name string) string {
	return strings.TrimSpace(batchQuantityRE.ReplaceAllString(name, ""))
}

// DisplayName is the catalog name without its trailing batch size. "Arrows
// (20)" displays as "Arrows"; the count belongs in a separate quantity field.
func (it Item) DisplayName() string {
	return StripBatchQuantity(it.Name)
}

// MatchesBaseCategory reports whether the item belongs to a generic base name.
// Most generic names are item categories ("Weapon", "Armor", "Focus"), but
// musical instruments are Tools with subtype "Instrument".
func (it Item) MatchesBaseCategory(name string) bool {
	if strings.EqualFold(it.Category, name) {
		return true
	}
	return it.Subtype != nil && strings.EqualFold(*it.Subtype, name)
}

// BatchSize is how many units one craft produces. The recipe is authoritative
// once it exists; otherwise fall back to a trailing "(N)" in the name.
func (it Item) BatchSize() int {
	if it.Recipe != nil && it.Recipe.OutputQuantity > 0 {
		return it.Recipe.OutputQuantity
	}
	return BatchQuantity(it.Name)
}

// UnitName is the name a crafted inventory instance carries. Batch items drop
// the output count, and the scraped singular name wins when it is clean:
// "Ammunition of Slaying, Aberrations (10)" becomes "Arrow of Slaying", while
// "Arrows (20)" becomes "Arrow".
func (it *Item) UnitName() string {
	if it == nil {
		return ""
	}
	if BatchQuantity(it.Name) <= 1 {
		return it.Name
	}
	if it.ScrapedName != nil {
		n := strings.TrimSpace(*it.ScrapedName)
		if n != "" && !strings.ContainsAny(n, "()") {
			return n
		}
	}
	return StripBatchQuantity(it.Name)
}

// Form is one allowed input form. Kind is "raw", "item" or "generic".
type Form struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	ID   string `json:"id,omitempty"`
	// Mundane marks a specific item requirement that only accepts a mundane
	// instance, not an already-enchanted variant made from the same base.
	Mundane bool `json:"mundane,omitempty"`
}

// Option is one homogeneous choice for a requirement group.
type Option struct {
	AnyRaw        bool     `json:"any_raw"`
	Forms         []Form   `json:"forms"`
	Traits        []string `json:"traits"`
	GroupsAll     []string `json:"groups_all"`
	TagsAll       []string `json:"tags_all"`
	TagsAny       []string `json:"tags_any"`
	OutputTags    []string `json:"output_tags"`
	OutputTagsAny []string `json:"output_tags_any"`
	Position      int      `json:"position,omitempty"`
}

// Group is one requirement group in a recipe.
type Group struct {
	Quantity    int      `json:"quantity"`
	QuantityMax *int     `json:"quantity_max"`
	MinRarity   string   `json:"min_rarity"`
	TraitMode   string   `json:"trait_mode"`
	TraitVar    *int     `json:"trait_var"`
	Options     []Option `json:"options"`
	Position    int      `json:"position"`
}

// Extra is a non-material requirement (spell, currency, narrative).
type Extra struct {
	Kind     string `json:"kind"`
	Quantity *int   `json:"quantity"`
	Raw      string `json:"raw"`
}

// BaseSelector points at the generic base category of a modifier archetype.
type BaseSelector struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// Recipe is the canonical recipe tree for one item.
type Recipe struct {
	Kind string `json:"kind"`
	// OutputQuantity is how many units one craft produces. Zero is treated as
	// one so older recipes keep their behaviour.
	OutputQuantity int      `json:"output_quantity"`
	Rarity         string   `json:"rarity"`
	Groups         []Group  `json:"groups"`
	Extras         []Extra  `json:"extras"`
	Notes          []string `json:"notes"`
}

// OutputQty is OutputQuantity with the implicit default of one.
func (r *Recipe) OutputQty() int {
	if r == nil || r.OutputQuantity < 1 {
		return 1
	}
	return r.OutputQuantity
}

// Archetype describes a generated modifier combo over a generic base.
type Archetype struct {
	Kind string       `json:"kind"`
	Base BaseSelector `json:"base"`
	// NamePattern formats the generated name. It supports {name}, {base} and
	// {base_short} (the base name without a trailing " Armor"). Empty means the
	// modifier's generic base word is replaced by the base, or the base is
	// appended when the modifier has no such word.
	NamePattern string `json:"name_pattern,omitempty"`
}

// Item is one catalog row plus its optional recipe.
type Item struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Category         string     `json:"category"`
	Subtype          *string    `json:"subtype"`
	TypeRaw          string     `json:"type_raw"`
	Rarity           string     `json:"rarity"`
	Magic            bool       `json:"magic"`
	Visible          bool       `json:"visible"`
	Source           string     `json:"source"`
	ShortDescription *string    `json:"short_description"`
	VariantOf        *string    `json:"variant_of"`
	VariantLabel     *string    `json:"variant_label"`
	Attunement       *string    `json:"attunement"`
	Damage           *string    `json:"damage"`
	Groups           *string    `json:"groups"`
	Weight           *string    `json:"weight"`
	Value            *string    `json:"value"`
	Description      *string    `json:"description"`
	ScrapedName      *string    `json:"scraped_name"`
	StatSourceCode   *string    `json:"stat_source_code"`
	StatSource       *string    `json:"stat_source"`
	MatchStatus      string     `json:"match_status"`
	MatchMethod      *string    `json:"match_method"`
	MatchDetail      *string    `json:"match_detail"`
	MatchConfidence  *float64   `json:"match_confidence"`
	IntrinsicTags    []string   `json:"intrinsic_tags"`
	Archetype        *Archetype `json:"archetype"`
	Recipe           *Recipe    `json:"recipe"`
	Warnings         []string   `json:"warnings"`
}

// GroupsList splits the comma-separated groups column into individual group
// names. Groups are item metadata (Sword, Hard, ...), not material tags.
func (it *Item) GroupsList() []string {
	if it == nil || it.Groups == nil {
		return nil
	}
	var out []string
	for _, part := range strings.Split(*it.Groups, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// RarityRank orders rarities for min/max comparisons; unknown values rank 0.
func RarityRank(r string) int {
	switch r {
	case "Common":
		return 1
	case "Uncommon":
		return 2
	case "Rare":
		return 3
	case "Very Rare":
		return 4
	case "Legendary":
		return 5
	}
	return 0
}
