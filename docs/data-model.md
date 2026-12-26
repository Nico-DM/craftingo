# Craftingo data model

The catalog is built from `data/items.tsv` and `data/descriptions.md`.
`scripts/build_dataset.py` normalizes them into `data/build/items.jsonl`;
`cmd/seed` loads that JSON into SQLite (local file or Turso). The database is a
derived artifact and can be rebuilt at any time.

## Units

A **unit** is one ingredient:

- a rarity: Common, Uncommon, Rare, Very Rare, Legendary
- an optional trait, or none (= Basic)
- a form: one of the nine raw forms or one item
- zero or more freeform tags
- a trait magnitude (`trait_qty`) for trait-bearing crafted units; a raw material
  with a trait always counts as 1

Raw forms are `Bone`, `Fluid`, `Food`, `Glass`, `Hide`, `Metal`, `Mineral`,
`Textile`, `Wood`. Legacy names are rewritten on import:

| Legacy      | Current |
| ----------- | ------- |
| Hardwood    | Wood    |
| Gem         | Mineral |
| Leather     | Hide    |
| Flesh       | Hide    |
| Foodstuff   | Food    |
| Plant       | Wood    |
| Spice       | Food    |
| Dye         | Fluid   |
| Earthenware | Glass   |
| Wax         | Fluid (tag `Bug`) |
| Feather     | Textile |

Tags are freeform but canonicalized (for example `Hardwood` -> `Wood`,
`Leather` -> `Hide`). A tag in `tags_all` is required;
one of `tags_any` is required when that list is non-empty. Item **groups**
(`Sword`, `Axe`, `Hard`, ...) are separate item metadata from tags; a recipe
requires them with `[Group]` syntax and they are read from the item's `groups`
column, not from its tags.

## Descriptions

`data/descriptions.md` holds only the descriptions used by the catalog, in
`#### Name` blocks with an optional `---` separator:

```md
#### Name

---

Markdown description.
```

The properties line from the original dump is ignored, and a trailing
`***Base items.***` section is removed. Descriptions are Markdown; the server
renders them with goldmark. A heading equal to the item's own name (ignoring a
trailing `(N)` batch count) is an explicit per-item description and takes
precedence; this is how variants that share an upstream base (`Arrow of
Slaying`, `Dragon Scale Mail`, `Rod of the Pact Keeper +1`, ...) get their own
text. Otherwise items are matched through `scraped_name`, with fallbacks for a
trailing ` Sword` and for normalized name keys. Items without a description
keep `NULL` and are listed under `## Descriptions missing` in
`data/build/report.md`.

The full upstream dump is not committed. To regenerate the reduced file after
changing `data/items.tsv`, keep it in `data/descriptions.full.md` and run:

```sh
python3 scripts/filter_descriptions.py
```

When the full dump repeats a heading, the existing entry in
`data/descriptions.md` wins, so prior choices survive a rerun. Existing per-item
entries are kept even when the dump only has the shared base description.

## Recipes

An item has one recipe. A recipe is a list of **requirement groups**. Each group:

- asks for `quantity` units (optionally a minimum..maximum range)
- the recipe itself has an `output_quantity` batch size (default 1), derived
  from a trailing bare `(N)` in the item name such as `Arrows (20)`
- has one or more **options**; every unit in the group must satisfy the same option
  (homogeneous options)
- can require a minimum input rarity (`C`, `UC`, `R`, `VR`, `L`)
- is either a fixed group or a **variable-trait** group

An option can specify:

- `any_raw` (`Material` = any raw form)
- one or more forms: raw form, item, or a generic category
  (`Weapon`, `Armor`, `Ammunition`, `Focus`, `Instrument`)
- required traits
- required item groups (`[Hard] Armor`, `[Sword] Weapon`)
- required/optional tags
- output tags inherited by the crafted item (only for material-like crafted items
  such as `Staff`, `Shield`, `Flask or Tankard`, dragon vessels, ...)

A unit counts toward **every** group it qualifies for. Feasibility is therefore a
per-group count, not an allocation problem. Identical groups collapse to the
stricter quantity instead of summing.

One craft emits `output_quantity` units. Crafted inventory stacks therefore hold
a quantity: a form-only requirement consumes one item per unit and can leave part
of a batch behind, while a trait requirement counts each item's `trait_qty` and
consumes only enough items to cover it.

Alternatives written with `;` in the source are merged into one recipe: ingredients
shared by every alternative stay as groups, and the differing ingredient becomes
one group with one option per alternative. If alternatives differ in more than one
ingredient, the build reports a conflict instead of guessing.

`+N` weapon, armor, ammunition and shield tokens are not catalog items. The
build strips the `+N` and requires the mundane base instead, so `+2 Dagger`
becomes `Dagger` and `+2 [Sword] Weapon` becomes `[Sword] Weapon`. A `+N` that
names a non-gear item such as `Rod of the Pact Keeper +1` keeps its full item.
Material qualifiers still filter the item's material set, and fully generic
material sets such as `(Metal/Bone/Wood) Staff` collapse to `Staff`.

## Rarity

- The recipe rarity defaults to the item rarity.
- A `C`/`UC`/`R`/`VR`/`L` prefix on an ingredient sets that group's minimum input
  rarity.
- The crafted item's rarity is `max(recipe rarity, lowest rarity among the consumed
  units)`.

## Traits

- A fixed trait group such as `3x Vital` requires units carrying `Vital`.
- A trait-only amount (`8x Fiery` or `7x same trait as material`) can only be
  met by raw materials or by units that satisfy another concrete requirement in
  the same recipe. An unrelated crafted item carrying the trait does not count:
  Flame Tongue's `8x Fiery` accepts a Fiery Greatsword, Fiery Metal or Fiery
  Bone, but not a Fiery Staff.
- `Nx same trait as material` is a variable group bound to the group that
  contains a `(Dragon)` material. All N units must carry the same trait as the
  chosen dragon material. The older `Nx [Trait] (of the same trait)` spelling is
  still accepted.
- The crafted item carries the most prominent non-Basic trait among all consumed
  units. Prominence is the sum of `trait_qty`; ties are chosen by the crafter.
- Units consumed beyond the group requirement still contribute their full
  `trait_qty`.

## Archetypes

Named **modifiers** are generated rather than stored as flat recipes: a named
item whose recipe consumes a generic mundane base, e.g. `Vicious Weapon`
consumes any `Weapon`, or `Flame Tongue` consumes a `[Sword] Weapon`. These are
not flattened: a Vicious Greataxe is crafted from a mundane Greataxe. A
modifier's base picker is narrowed by the option's group requirements, so Flame
Tongue only offers Sword-group weapons. Musical instruments are catalogued as
`Tools` with subtype `Instrument`, so the generic `Instrument` base matches the
subtype rather than the category.

Generated combos get a composed page; each crafted inventory instance gets its own
page. The composed item merges both rows: the modifier supplies its magic
identity (name, rarity, attunement and description) while the chosen base
supplies the physical stats (damage, groups, weight and value). Both
descriptions are kept, so a Flame Tongue Longsword explains the flames and still
reads as a longsword. A generated weapon or armor keeps the groups of its chosen
base, so a Flame Tongue made from a Rapier is still an Agile Sword.

The combo name defaults to replacing the modifier's generic base word
(`Ammunition`, `Armor`, `Weapon`, `Sword`, `Focus` or `Instrument`) with the
chosen base: `Weapon of Warning` over a Club is `Club of Warning`, and
`Smoldering Armor` over Leather Armor is `Smoldering Leather Armor`. A modifier
without such a word appends the base instead, so `Flame Tongue` over a
Greatsword is `Flame Tongue Greatsword`. An archetype can override this with
`name_pattern`; for example Barding uses `{base_short} {name}` so four Leather
Armors become a Leather Barding. `{base_short}` drops a trailing `Armor` from the
base name.

## Non-material requirements

Spell requirements (`Cast the ...`), currency (`1000 GP`) and narrative requirements
are stored as recipe extras and displayed. They do not participate in material
counting.

## Database shape

- `items`: denormalized item + 5e.tools stat block, comma-separated `groups`,
  intrinsic tags, archetype, and `visible` (DM-controlled; players only see
  visible rows).
- `recipes`, `recipe_groups`, `recipe_options`, `recipe_extras`: the canonical
  recipe tree. Forms/traits/tags are JSON arrays because they are read and written
  as a unit.
- `campaigns`: one row per DM (`dm_id` is unique). A DM implicitly owns their
  campaign; players join through `users.campaign_id`.
- `campaign_item_visibility`: per-campaign overrides for item visibility. The
  `items.visible` column is the dataset default; a row here decides visibility
  for one campaign. Missing rows fall back to the dataset default. Anonymous
  users and players without a campaign see an empty catalog.
- `users`, `sessions`: DM/player accounts and cookie sessions. `campaign_id` is
  `NULL` for a DM (their campaign is found through `campaigns.dm_id`) and for a
  player who has not joined a campaign yet.
- `inventory_units`: campaign-scoped stacks of raw materials and crafted items,
  including the snapshot `magic` flag, trait, tags and stack quantity. Everyone
  in the campaign shares these stacks; `created_by` records the DM who added the
  stack.
- `craft_cart_lines`: ordered cart lines per user, with an optional
  `preferred_trait` tie-break and an optional `selection` JSON object mapping
  inventory unit ids to the quantity consumed from that stack. An empty
  selection keeps the automatic planner and displays zeroed picker inputs; a
  stored selection is validated on save and replayed exactly, including on
  generated combo keys. Carts stay
  private; plans are recomputed from the campaign inventory on every request,
  and nothing is consumed until the cart is finalized (DM) or approved (player
  request). A stale stored selection fails clearly instead of falling back to
  automatic planning.
- `craft_requests`, `craft_request_lines`: a whole cart submitted by a player,
  carrying each line's `preferred_trait` and `selection` so approval consumes
  exactly the chosen stacks. Status is `pending`, `approved`, `rejected` or
  `cancelled`. Pending requests hold their materials: reservations are not
  stored but replayed in submission order against the campaign inventory, so
  approving or cancelling a request releases its hold immediately. The DM
  approves or rejects after re-planning the request against current materials.
- `craft_log`: one row per crafted output produced by finalizing a cart or
  approving a request, with the crafter (the requesting player for an approved
  request), the campaign, the optional request id, a snapshot of the recipe and
  consumed ingredients, and a link to the created `inventory_units` row. The
  link is `NULL` when a later cart line consumed the whole output. The DM sees
  their campaign's rows at `/admin/crafts`; the item's own page shows its entry
  under "How it was crafted".

## Build pipeline

```sh
python3 scripts/build_dataset.py
goose -dir sql/schema sqlite3 craftingo.db up
DATABASE_URL=file:craftingo.db go run ./cmd/seed
```

The build reads `data/items.tsv` and `data/descriptions.md`, and emits
`data/build/items.jsonl`, `data/build/recipes.txt` (review aid) and
`data/build/report.md` (conflicts, warnings and missing descriptions).

Visibility is DM-owned at runtime. `cmd/seed` writes `visible` for new rows but
does not overwrite it on existing rows, so reseeding the dataset does not undo
visibility changes made in the admin UI.
