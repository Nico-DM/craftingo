# Recipe JSON spec

`scripts/build_dataset.py` emits one JSON object per item. `cmd/seed` stores the
item and its recipe tree in SQLite/Turso. The same recipe JSON is what the DM
editor accepts on `/admin/items/{id}`.

## Item

```json
{
  "id": "flask-or-tankard",
  "name": "Flask or Tankard",
  "category": "Gear",
  "subtype": null,
  "type_raw": "Gear",
  "rarity": "Common",
  "magic": false,
  "source": "Crafting",
  "intrinsic_tags": [],
  "archetype": null,
  "recipe": { "...": "see below" }
}
```

`archetype` marks generated modifier rows:

```json
{"kind": "modifier", "base": {"kind": "category", "name": "Weapon"}}
```

`name_pattern` is optional. It formats the generated combo name with `{name}`,
`{base}` and `{base_short}` (the base without a trailing `Armor`). Without a
pattern, the modifier's generic base word (`Ammunition`, `Armor`, `Weapon`,
`Sword`, `Focus` or `Instrument`) is replaced by the base, or the base is
appended when there is no such word:

```json
{"kind": "modifier", "base": {"kind": "category", "name": "Armor"}, "name_pattern": "{base_short} {name}"}
```

## Recipe

```json
{
  "kind": "groups",
  "rarity": "Common",
  "output_quantity": 1,
  "extras": [],
  "groups": [
    {
      "quantity": 1,
      "quantity_max": null,
      "min_rarity": null,
      "trait_mode": "fixed",
      "trait_var": null,
      "options": [
        {"forms": [{"kind": "raw", "name": "Metal"}]}
      ]
    },
    {
      "quantity": 2,
      "quantity_max": null,
      "min_rarity": null,
      "trait_mode": "fixed",
      "trait_var": null,
      "options": [
        {"forms": [{"kind": "raw", "name": "Glass"}]},
        {"forms": [{"kind": "raw", "name": "Hide"}]},
        {"forms": [{"kind": "raw", "name": "Bone"}]},
        {"forms": [{"kind": "raw", "name": "Metal"}]}
      ]
    }
  ],
  "notes": []
}
```

`kind` is `groups`. Recipes are stored as a group tree; there is no inheritance
kind.

`output_quantity` is the batch size of one craft and defaults to 1. A trailing
bare `(N)` in an item name sets it during the build, so `Arrows (20)` yields 20
arrows per craft and `Ammunition of Slaying, Aberrations (10)` consumes 10
individual `Arrow` units. Only parentheses containing a single number count:
`(3 charges)` is part of the name, not a batch size. Recipe outputs are stored as
one inventory stack with that quantity.

Every group asks for `quantity` units (or a range via `quantity_max`). Options
are homogeneous alternatives: **every** unit in a group must satisfy the same
option. A unit counts toward **every** group it qualifies for; feasibility is a
per-group count, not an allocation problem.

### Option

```json
{
  "any_raw": false,
  "forms": [{"kind": "raw", "name": "Metal"}],
  "traits": ["Vital"],
  "groups_all": ["Hard"],
  "tags_all": ["Dragon"],
  "tags_any": [],
  "output_tags": ["Metal"],
  "output_tags_any": []
}
```

- `any_raw` (`Material`) matches any of the nine raw forms.
- `forms[].kind` is `raw`, `item`, or `generic`.
  - `raw` names one of Bone, Fluid, Food, Glass, Hide, Metal, Mineral,
    Textile, Wood.
  - `item` names a catalog item and keeps its `id`; it is also a sub-craft.
    `"mundane": true` rejects an already-enchanted instance of that item.
  - `generic` is one of Weapon, Armor, Ammunition, Focus, Instrument. It
    matches a mundane crafted unit whose catalog category is that value.
- `traits` are fixed trait requirements. `Trait (Dragon)` is a raw/tag
  requirement, not a form.
- `groups_all` lists item groups the base must belong to (`[Hard] Armor`,
  `[Sword] Weapon`). Groups come from the item's comma-separated `groups`
  column, not from tags. Every listed group is required.
- `tags_all` must all be present on the unit; one of `tags_any` must be present
  when the list is non-empty. Tags are lowercase-canonical in the build
  (`Wood`, `Hide`, `Mineral`, `Glass`, `Dragon`, `Bug`, ...).
- `output_tags` / `output_tags_any` are inherited by the crafted item when it
  is used as a material later (Staff, Shield, Flask, dragon vessels, ...).

### Variable trait groups

```json
{
  "quantity": 7,
  "trait_mode": "variable",
  "trait_var": 1,
  "options": [{}]
}
```

This is `7x same trait as material`. The trait is chosen by the material in
group `trait_var` (1-based). Only that source group picks the trait; the seven
units may be any units carrying the same trait. A dragon material always has a
trait by dragon type, so the group is never unbound.

### Extras

```json
{"kind": "currency", "quantity": 1000, "raw": "1000 GP"}
{"kind": "spell", "raw": "Cast the ... spell"}
{"kind": "narrative", "raw": "..."}
```

Extras are displayed but do not participate in material counting.

## Matching and quantity rules

- Rarity: a unit must be at least the group's `min_rarity` (`C`, `UC`, `R`,
  `VR`, `L`). The crafted output rarity is `max(recipe rarity, lowest rarity
  among consumed units)`.
- Trait magnitude is stored on crafted inventory units (`trait_qty`) and is
  never changed by recipes or the calculator. A raw material with a trait always
  counts as 1. The crafted item carries the most prominent non-Basic trait (sum
  of `trait_qty`); ties are the crafter's choice.
- Overflow units still contribute their full `trait_qty`.
- A trait-only amount (`8x Fiery`, `7x same trait as material`) is met only by
  raw materials or units that satisfy another concrete requirement in the same
  recipe. For example, Flame Tongue (`1x Greatsword, 8x Fiery`) accepts a Fiery
  Greatsword, Fiery Metal or Fiery Bone, but an unrelated Fiery Staff cannot
  contribute to the trait requirement.
- Material choice is normally automatic, but a crafter can select specific
  inventory stacks and quantities as one shared pool for the whole craft. The
  picker starts all quantities at 0 and offers a button that fills in the
  automatic planner's choice. The selected units must cover every requirement
  group (a unit still counts toward
  every group it qualifies for); selecting more than required is allowed but
  those extra units are still consumed and reported as excess. A selection that
  no longer matches available inventory fails instead of falling back to the
  automatic plan. Selected units determine trait totals, the resulting output
  trait, and output rarity.
- A raw unit is matched by form + trait + tags + rarity. A crafted unit is
  matched by catalog item id (or generic category), groups, tags and
  trait. A crafted weapon or armor inherits the groups of the base it was
  crafted from.
- Form-only groups consume one crafted item per required unit, so a stack of 20
  arrows can satisfy 10 units and leave 10 behind. Trait groups count each
  crafted item as its `trait_qty` and consume only enough items to cover the
  requirement.
- Generic bases (`any Weapon`, `any Armor`, ...) only accept **mundane** items.
  A specific item requirement can also be marked mundane, so an enchanted
  variant of the same base does not substitute for the plain item.

## Generated combos

Modifier rows are not flattened. The generator composes a page from a base item:

- `Vicious Weapon` is a named modifier. It replaces its `Weapon` requirement
  with the chosen mundane base (for example a plain Greataxe), so the base is
  itself a sub-craft. Group requirements narrow the picker: Flame Tongue
  (`[Sword] Weapon`) only offers Sword-group weapons.
- The composed item merges both rows: the modifier supplies name, rarity,
  attunement and description, while the base supplies damage, groups, weight and
  value. Both descriptions are joined, so a Flame Tongue Longsword keeps the
  Flame Tongue text and the longsword's own description.

Each generated combo is ephemeral: it is not stored as a new catalog row.
Crafted inventory instances refer to the base catalog item and store their own
magic flag, trait, trait quantity and tags. A modifier row is never added to the
cart on its own; generate the combo over a chosen base first.

## Admin editing

The DM recipe editor accepts this JSON with `DisallowUnknownFields`. Item forms
may omit `id` when `name` matches a catalog item; the server resolves it.
Saving replaces the recipe in a transaction, so group/option rows from the old
recipe cannot leak into the new one.
