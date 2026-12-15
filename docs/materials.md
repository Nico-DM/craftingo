# Materials

This page lists the material vocabulary used by the catalog and the materials
that the recipes imply. Traits are essences, raw forms are physical classes, and
the pair together usually identifies a real material. The tables below are
inferred from the names, short descriptions and descriptions of the items that
consume each requirement; they are a design guide, not data enforced by the
build.

## Rarities

| Rarity | Expected Level | Material Cost |
| --- | :---: | ---: |
| Common | Any | 10 gp |
| Uncommon | 3+ | 50 gp |
| Rare | 5+ | 500 gp |
| Very Rare | 11+ | 5,000 gp |
| Legendary | 17+ | 25,000 gp |

## Traits

- **Acidic.** Associated with acid damage, evocation spells that deal acid damage, conjuring acid, acid resistance, rusting, and corrosion.
- **Chaotic.** Associated with wild magic, randomness, unpredictability, and be used when three qualities isn't enough.
- **Cold.** Associated with cold damage, evocation spells that deal cold damage, conjuring ice, and cold resistance.
- **Dimensional**. Associated with teleportation, portals, conjuration magic, summoning, bigger-on-the-inside spaces, and pocket dimensions.
- **Fiendish.** Associated with fiends, the lower planes, evil effects, and the warlock fiend pact.
- **Fiery.** Associated with fire damage, evocation spells that deal fire damage, conjuring fire, fire resistance, the element of fire, and fire elemental creatures.
- **Forceful.** Associated with force damage, evocation spells that deal force damage, force resistance, force fields, many abjuration spells that ward or hedge, pushing or shoving, and the Strength ability.
- **Inert.** Associated with magic resistance, antimagic, magic deflection, the element of earth, earth elemental creatures, and giants. Also associated with resilience and immovability.
- **Lightning.** Associated with lightning damage, evocation spells that deal lightning damage, and lightning resistance.
- **Mercurial.** Associated with transmutation magic, shapeshifting, fluidity, the element of water, and the Dexterity ability.
- **Necrotic.** Associated with necromancy magic, necrotic damage, necrotic resistance, and animating or summoning undead creatures.
- **Phantasmal.** Associated with illusion magic, senses, awareness, perception, music, the fey, the Feywild, the Wisdom ability, and the warlock archfey pact.
- **Poisonous.** Associated with poison damage, evocation spells that deal poison damage, poison resistance, conjuring poison, inflicting the poison condition, or protecting from and neutralizing poison.
- **Pyschic.** Associated with psychic damage, enchantment magic, spells that deal psychic damage, mind reading, mind shielding, and the Charisma ability.
- **Radiant.** Associated with radiant damage, evocation spells that deal radiant damage, light, celestials and upper-planar creatures, the gods, divine blessings, and good.
- **Theurgic.** Associated with the rules of magic, spell slots, magical storage, divination, knowledge, and the Intelligence ability. Associated with construct creatures and permanent animated objects. Required for any item that has charges and can recharge itself.
- **Thundering.** Associated with thunder damage, evocation spells that deal thunder damage, thunder resistance, and loud noises or explosive sound.
- **Vital.** Associated with healing, regeneration, purification, treatment of disease, longevity, and the Constitution ability.
- **Void.** Darkness, destruction, madness, nonexistence, aberrant creatures, and the warlock Great Old One pact.
- **Zephyrous.** Associated with wind, elemental air, air elemental creatures, flight, breathing, and objects that can float or hover under their own power.

## Raw Forms

- Bone
- Fluid
- Food
- Glass
- Hide
- Metal
- Mineral
- Textile
- Wood

## Non-material Tags

| Tag | Options | Typical use |
| --- | ---: | --- |
| Dragon | 42 | Dragon material requirements: any_raw + Dragon, or Hide/Metal/Mineral + Dragon. Used by Dragon Vessel, Dragon's Wrath Weapon, Dragonhide Belt, Dragon Scale Mail, Scaled Ornament, etc. |
| Bug | 33 | Fluid tagged Bug for wax, ink, venom, etc. Used by candles, sealing wax, lanterns, tool kits, and most instruments. |
| Parchment | 2 | Deck of Illusions and Deck of Many Things require a Playing Card Set tagged Parchment. |
| Carrion Crawler | 1 | Carrion Crawler Mucus (Fluid). |
| Cloud | 1 | Potion of Cloud Giant Strength (Bone). |
| Fire | 1 | Potion of Fire Giant Strength (Bone). |
| Flail Snail | 1 | Robe of Scintillating Colors (Bone). |
| Frost | 1 | Potion of Frost Giant Strength (Bone). |
| Giant Snake | 1 | Serpent Venom (Fluid). |
| Hill | 1 | Potion of Hill Giant Strength (Bone). |
| Milk | 1 | Cheese, Hunk (Fluid). |
| Purple Worm | 1 | Purple Worm Poison (Fluid). |
| Stone | 1 | Potion of Stone Giant Strength (Bone). |
| Storm | 1 | Potion of Storm Giant Strength (Bone). |
| Wyvern | 1 | Wyvern Poison (Fluid). |

## At a glance

- **Rarity mostly does not change the material.** The same `trait + form`
  usually means the same material at Common through Legendary. For example,
  `Mercurial Metal` is silver for Silvered Weapon, Silver Raven and Horn of
  Valhalla, Silver. Rarity instead tracks the item family: elemental gems are
  Uncommon, resistance rings are Rare, dragon scale mail is Very Rare.
- **Metals form an alchemical set:** Mercurial is silver, Inert is adamantine,
  Phantasmal is mithral, Fiery is brass, Lightning is bronze, Radiant is gold,
  Cold is iron/cold iron and Acidic is copper.
- **Dragon-tagged requirements are a separate code.** There the trait identifies
  the dragon type and the form identifies the dragon material class (hide,
  metal scale or gem scale). See [Dragon-tagged materials](#dragon-tagged-materials).
- **Minerals are item-family driven.** Elemental gems use one set of gems,
  resistance rings use another, and the essence shards are all simply crystals.
  See [Minerals](#minerals).
- **Fluid, Hide, Bone and Wood** are mostly item-specific and are listed
  individually below. Textile, Food and Glass never carry a trait in the current
  recipes; they only appear as plain forms.

Confidence markers in the tables:

| Marker | Meaning |
| --- | --- |
| **Direct** | The item name or text explicitly names the material. |
| **Name** | The material is the adjective in the item name (e.g. Onyx Dog). |
| **Inferred** | The text names a class or a related object, not the exact material. |
| **Unknown** | The item text does not identify a material. |

## Metals

The metal set is consistent across rarities:

- Mercurial occurs at Common, Uncommon and Rare.
- Inert occurs at Uncommon and Rare.
- Phantasmal occurs at Uncommon.
- Fiery occurs at Rare, and at Very Rare with the Dragon tag.
- Lightning occurs at Rare and Very Rare.
- Radiant occurs at Rare, Legendary and Very Rare (Dragon).
- Cold occurs at Rare, Legendary and Very Rare (Dragon).
- Acidic occurs at Very Rare (Dragon only).

| Trait + Metal | Material | Confidence | Evidence |
| --- | --- | --- | --- |
| Acidic | copper | Direct (Dragon) | Dragon Scale Mail, Copper: "Made of scales from a Copper Dragon". Only dragon-tagged example. |
| Cold | iron / cold iron | Direct | Horseshoes of Speed and Horseshoes of a Zephyr: "These iron horseshoes"; Iron Bands of Bilarro: "rusty iron sphere"; Horn of Valhalla, Iron: "The iron horn". |
| Fiery | brass | Direct | Astromancy Archive: "This brass disc"; Horn of Valhalla, Brass: "A brass horn". |
| Inert | adamantine | Direct | Adamantine Armor/Weapon/Ammunition: "Made of adamantine"; Daern's Instant Fortress: "The tower is made of adamantine". |
| Lightning | bronze | Direct | Figurine of Wondrous Power, Bronze Griffon; Horn of Valhalla, Bronze: "A bronze horn". |
| Mercurial | silver | Direct | Silvered Weapon and Silvered Ammunition: "Made of silver"; Silver Raven: "Made of silver"; Horn of Valhalla, Silver: "The silver horn"; Periapt of Proof Against Poison: "delicate silver chain". |
| Phantasmal | mithral | Direct | Mithral Armor: "Made of mithral". |
| Radiant | gold | Direct | Figurine of Wondrous Power, Golden Lions; Gold Canary: "This gold statuette", "Made of gold". |

## Dragon-tagged materials

`(Dragon)` requirements use the trait as the dragon type. The form selects which
part of the dragon the material comes from. In practice, Hide is the chromatic
dragon set, Metal is the metallic dragon set, and Mineral/gem is the gem-dragon
set. These override the ordinary trait+form meanings: for example, non-dragon
`Cold Metal` is iron, while `Cold Metal (Dragon)` is silver dragon scale.

| Trait | Hide | Metal | Mineral / gem |
| --- | --- | --- | --- |
| Acidic | Black dragon | Copper dragon | — |
| Cold | White dragon | Silver dragon | — |
| Fiery | Red dragon | Brass dragon | — |
| Lightning | Blue dragon | Bronze dragon | — |
| Poisonous | Green dragon | — | — |
| Radiant | — | Gold dragon | Crystal dragon |
| Forceful | — | — | Amethyst dragon |
| Necrotic | — | — | Topaz dragon |
| Psychic | — | — | Emerald dragon |
| Thundering | — | — | Sapphire dragon |

Supporting items:

- Hide: Dragon Scale Mail, Black/White/Red/Blue/Green says "Made of scales from
  a Black/White/Red/Blue/Green Dragon".
- Metal: Dragon Scale Mail, Copper/Brass/Bronze/Silver/Gold. The Gold scale mail
  uses `Radiant (Dragon) Metal`, so gold is the radiant metal in this dataset.
- Gem: Dragon Scale Mail, Amethyst/Crystal/Emerald/Sapphire/Topaz; Crystal Blade
  ("a horn or spine from a crystal dragon"); Sapphire Buckler ("a sapphire
  dragon's scale"); Topaz Annihilator ("a glowing yellow scale from a topaz
  dragon").
- Forceful is also used for dragon-infused material outside scale mail:
  Amethyst Lodestone is "a chunk of amethyst" infused with an amethyst dragon's
  power and is tagged `Dragon` in its recipe.

Note: `Dragon Scale Mail, Gold` is tagged `Radiant (Dragon) Metal`, while
`scripts/build_dataset.py`'s `DRAGONS` reference lists Gold as Fiery. The item
text is unambiguous ("scales from a Gold Dragon"), so Gold is treated as
Radiant here.

## Minerals

The same trait+Mineral can mean different things in different item families.
The most consistent subsystems are elemental gems, resistance rings, figurines
and essence shards.

### Elemental gems (Uncommon)

| Trait + Mineral | Material | Evidence |
| --- | --- | --- |
| Fiery | red corundum / ruby | Elemental Gem, Red Corundum: "Made of red corundum". |
| Inert | yellow diamond | Elemental Gem, Yellow Diamond: "Made of yellow diamond". |
| Mercurial | emerald | Elemental Gem, Emerald: "Made of emerald"; Emerald Pen: "emerald nib". |
| Zephyrous | blue sapphire | Elemental Gem, Blue Sapphire: "Made of blue sapphire". |

Dust of Dryness also requires Uncommon Mercurial Mineral, but its text only
describes "dust" and does not add a mineral name.

The Rare Elemental Essence Shards carry the same elemental associations but the
item itself is only described as a crystal: Fire→red corundum/ruby,
Earth→yellow diamond, Water→emerald, Air→blue sapphire.

### Resistance rings (Rare)

| Trait + Mineral | Material | Evidence |
| --- | --- | --- |
| Acidic | pearl | Ring of Acid Resistance: "set with pearl". |
| Cold | tourmaline | Ring of Cold Resistance: "set with tourmaline". |
| Fiery | garnet | Ring of Fire Resistance: "set with garnet". |
| Forceful | sapphire | Ring of Force Resistance: "set with sapphire". |
| Lightning | citrine | Ring of Lightning Resistance: "set with citrine". |
| Necrotic | jet | Ring of Necrotic Resistance: "set with jet". |
| Poisonous | amethyst | Ring of Poison Resistance: "set with amethyst". |
| Psychic | jade | Ring of Psychic Resistance: "set with jade". |
| Radiant | topaz | Ring of Radiant Resistance: "set with topaz". |
| Thundering | spinel | Ring of Thunder Resistance: "set with spinel". |

### Figurines

The figurine's material is usually the adjective in its name.

| Rarity | Trait + Form | Material | Evidence |
| --- | --- | --- | --- |
| Uncommon | Mercurial Metal | silver | Silver Raven: "Made of silver". |
| Rare | Lightning Metal | bronze | Bronze Griffon. |
| Rare | Radiant Metal | gold | Golden Lions. |
| Rare | Inert Bone | ivory | Ivory Goats. |
| Rare | Radiant Mineral | marble | Marble Elephant. |
| Rare | Theurgic Mineral | onyx | Onyx Dog. |
| Rare | Psychic Mineral | serpentine | Serpentine Owl. |
| Rare | Void Wood | ebony | Ebony Fly. |
| Very Rare | Fiendish Mineral | obsidian | Obsidian Steed: "Made of obsidian". |
| Legendary | Radiant Metal | gold | Gold Canary: "This gold statuette", "Made of gold". |

### Essence shards and crystals (Rare)

`Outer Essence Shard`, `Elemental Essence Shard`, `Astral Shard`,
`Shadowfell Shard`, `Feywild Shard` and `Far Realm Shard` are all described as a
crystal. Their traits name the plane or element, not a different gemstone.

| Rarity | Trait + Mineral | Material | Evidence |
| --- | --- | --- | --- |
| Rare | Chaotic | crystal | Outer Essence Shard, Chaotic: "flickering crystal". |
| Rare | Dimensional | crystal | Astral Shard: "solidified shard of the Astral Plane". |
| Rare | Fiendish | crystal | Outer Essence Shard, Evil: "flickering crystal". |
| Rare | Inert | crystal (earth) | Elemental Essence Shard, Earth; Outer Essence Shard, Lawful. |
| Rare | Mercurial | crystal (water) | Elemental Essence Shard, Water. |
| Rare | Necrotic | crystal (shadow) | Shadowfell Shard: "dull, cold crystal … saturated by the Shadowfell's despair". |
| Rare | Phantasmal | crystal (Feywild) | Feywild Shard: "warm crystal". |
| Rare | Radiant | crystal (Outer Plane) | Outer Essence Shard, Good: "flickering crystal". |
| Rare | Void | crystal (Far Realm) | Far Realm Shard: "writhing crystal". |
| Rare | Zephyrous | crystal (air) | Elemental Essence Shard, Air. |
| Rare | Fiery | crystal (fire) | Elemental Essence Shard, Fire. |

### Other mineral instances

| Rarity | Trait + Mineral | Material | Confidence | Evidence |
| --- | --- | --- | --- | --- |
| Common | Fiery | ruby | Direct | Ruby of the War Mage: "this 1-inch-diameter ruby". |
| Common | Forceful | saltpeter / nitre | Inferred | Gunpowder. The text does not give the recipe; nitre is the mineral component of gunpowder. |
| Uncommon | Theurgic | pearl / agate | Direct | Pearl of Power: "pearl"; Stone of Good Luck: "polished agate". |
| Uncommon | Phantasmal | fine sand / Feywild crystal | Inferred | Dust of Disappearance: "resembles very fine sand"; Feywild Shard: "warm crystal". |
| Rare | Fiery | garnet / fire-aligned crystal / unnamed beads | Direct / Inferred | Ring of Fire Resistance: "garnet"; Elemental Essence Shard, Fire: "crystal"; Necklace of Fireballs: beads only. |
| Rare | Forceful | sapphire / unnamed black sphere | Direct / Unknown | Ring of Force Resistance: "sapphire"; Bead of Force: "small black sphere". |
| Rare | Necrotic | jet / dark crystal | Direct / Inferred | Ring of Necrotic Resistance: "jet"; Shadowfell Shard: "cold crystal". |
| Rare | Psychic | jade / serpentine | Direct / Name | Ring of Psychic Resistance: "jade"; Serpentine Owl. |
| Rare | Radiant | topaz / marble / crystal dragon horn-spine | Direct / Name / Inferred | Ring: "topaz"; Marble Elephant; Crystal Blade: "horn or spine from a crystal dragon". |
| Rare | Theurgic | onyx / unnamed gem | Name / Unknown | Onyx Dog; Wand of Enemy Detection. |
| Very Rare | Fiery | ruby / fire opal | Direct / Inferred | Helm of Brilliance: "1d10 diamonds, 2d10 rubies, 3d10 fire opals, and 4d10 opals". The gems are explicit; which three are the Fiery group is inferred. |
| Very Rare | Forceful | amethyst | Direct | Amethyst Lodestone: "chunk of amethyst"; Dragon Scale Mail, Amethyst. |
| Very Rare | Necrotic (Dragon) | topaz dragon scale | Direct | Dragon Scale Mail, Topaz; Topaz Annihilator: "glowing yellow scale from a topaz dragon". |
| Very Rare | Psychic (Dragon) | emerald dragon scale | Direct | Dragon Scale Mail, Emerald. |
| Very Rare | Radiant | diamond / opal / crystal dragon scale | Direct / Inferred | Helm of Brilliance (diamonds, opals); Dragon Scale Mail, Crystal. The Helm gem split is inferred from the two mineral groups. |
| Very Rare | Thundering | sapphire | Direct | Dragon Scale Mail, Sapphire; Sapphire Buckler: "a sapphire dragon's scale". |
| Legendary | Fiery | ruby | Name | Ruby Weave Gem. |
| Legendary | Necrotic (Dragon) | topaz dragon scale | Direct | Topaz Annihilator. |

## Hides

| Rarity | Trait + Hide | Material | Confidence | Evidence |
| --- | --- | --- | --- | --- |
| Rare | Phantasmal | unknown hide, likely displacer beast | Unknown | Cloak of Displacement. The text never names the material. |
| Very Rare | Acidic (Dragon) | black dragon hide/scales | Direct | Dragon Scale Mail, Black. |
| Very Rare | Cold (Dragon) | white dragon hide/scales | Direct | Dragon Scale Mail, White. |
| Very Rare | Fiery (Dragon) | red dragon hide/scales | Direct | Dragon Scale Mail, Red. |
| Very Rare | Lightning (Dragon) | blue dragon hide/scales | Direct | Dragon Scale Mail, Blue. |
| Very Rare | Poisonous (Dragon) | green dragon hide/scales | Direct | Dragon Scale Mail, Green. |

## Bone

| Rarity | Trait + Bone | Material | Confidence | Evidence |
| --- | --- | --- | --- | --- |
| Uncommon | Inert | hill giant fingernail | Direct | Potion of Hill Giant Strength: "a sliver of fingernail from a hill giant". |
| Rare | Inert | fire/frost/stone giant fingernails; ivory | Direct / Name | Potion of Fire/Frost/Stone Giant Strength; Ivory Goats. |
| Very Rare | Inert | cloud giant fingernail | Direct | Potion of Cloud Giant Strength. |
| Legendary | Inert | storm giant fingernail | Direct | Potion of Storm Giant Strength. |
| Very Rare | Phantasmal (Flail Snail) | flail snail shell | Inferred | Robe of Scintillating Colors. The recipe tags the bone `Flail Snail`; the description does not name the material. |

## Wood

| Rarity | Trait + Wood | Material | Confidence | Evidence |
| --- | --- | --- | --- | --- |
| Common | Vital | yew / living wood | Direct / Name | Yew Wand; Sprig of Mistletoe (a living plant). |
| Rare | Void | ebony | Name | Ebony Fly. |

## Fluid

| Rarity | Trait + Fluid | Material | Confidence | Evidence |
| --- | --- | --- | --- | --- |
| Common | Acidic | acid | Direct | Acid. |
| Common | Fiendish | unknown (Demonium) | Unknown | Demonium. The text describes its use as a rune material, not its substance. |
| Common | Poisonous | poison | Direct | Poison, Basic. |
| Common | Radiant | holy water | Direct | Holy Water. |
| Common | Void | oil | Direct | Oil. |
| Uncommon | Poisonous | poison / venom | Direct | Assassin's Blood, Burnt Othur Fumes, Carrion Crawler Mucus, Drow Poison, Essence of Ether, Malice, Oil of Taggit, Pale Tincture, Serpent Venom, Torpor, Truth Serum. |
| Rare | Poisonous | poison / venom | Direct | Midnight Tears, Purple Worm Poison, Wyvern Poison. |

## Any raw form

| Rarity | Trait + Material | Material | Confidence | Evidence |
| --- | --- | --- | --- | --- |
| Common | Radiant | consecrated / holy material | Unknown | Reliquary. The recipe accepts any raw material with Radiant; the item is a holy symbol. |

## Unresolved combinations

These are the only combinations where the item text does not justify a specific
material:

- Common Fiendish Fluid — Demonium has no described substance.
- Common Radiant Material — Reliquary accepts any radiant raw material.
- Rare Phantasmal Hide — Cloak of Displacement does not name its hide.
- Rare Fiery Mineral — garnet for the ring, fire-aligned crystal for the shard,
  unnamed beads for the Necklace of Fireballs.
- Rare Forceful Mineral — sapphire for the ring, unnamed black sphere for the
  Bead of Force.
- Rare Theurgic Mineral — onyx for the Onyx Dog, unnamed gem for the Wand of
  Enemy Detection.
- Rare Radiant Mineral — topaz, marble, crystal and crystal-dragon horn/spine
  depending on the item.
- Uncommon Phantasmal Mineral — fine sand for Dust of Disappearance, Feywild
  crystal for the Feywild Shard.
- Very Rare Phantasmal Bone — flail snail shell is inferred from the tag only.
- Common Forceful Mineral — saltpeter/nitre is inferred from Gunpowder.

## Method

The list was produced from `data/build/items.jsonl`: every recipe group was
reduced to its rarity, traits and raw forms, and each combination was matched
against the consuming item's name, `short_description` and `description`
(`data/items.tsv` and `data/descriptions.md` are the tracked sources). The
counts and the underlying recipes are visible in `data/build/recipes.txt` and
`data/build/report.md`.

Rarity in this document means the rarity of the item being crafted, not a
separate rarity on the material requirement. No recipe in the current dataset
carries a rarity prefix on a trait-bearing raw-form group, so the item rarity is
the only rarity in play.

See also: [Data model](data-model.md) and [Recipe JSON spec](recipe-spec.md).
