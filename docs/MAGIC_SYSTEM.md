# Nahuin Magic System

## 1. Introduction To Nahuin Magic

Magic in Nahuin is built around magical crystal gateways. These gateways are ancient elemental structures that test challengers through crystal challenges. When a challenger successfully completes a gateway challenge, the gateway awards an elemental crystal mark connected to that crystal's element.

At the start of the system, the known elemental crystal marks are:

- Fire
- Air
- Earth
- Water

Marks are the foundation of spell creation. A character does not simply learn a fixed spell from a list. Instead, the character combines marks to shape a spell.

The smallest valid spell is made from two marks:

```text
Elemental Crystal Mark + Specialization Mark
```

As the character develops his magic, he can deepen specializations and gain access to more mark layers. These deeper layers let him control how a spell is aimed and what extra effects it carries.

The intended feeling of the system is that the player is not collecting finished spells. The player is building a magical language, one mark at a time.

## 2. Core Terms And Concepts

### Gateway Crystal

A magical crystal structure connected to a specific element. Gateway crystals create challenges and award elemental crystal marks to successful challengers.

### Crystal Challenge

A challenge created by a gateway crystal. Completing the challenge proves that the challenger can receive the crystal's elemental mark.

### Mark

A magical symbol, imprint, or earned rule fragment used to construct spells.

Marks are divided into four starting categories:

- Elemental Crystal Marks
- Specialization Marks
- Aim Marks
- Extra Effect Marks

### Elemental Crystal Mark

The first mark awarded by a gateway crystal. It defines the spell's element.

Examples:

- Fire
- Air
- Earth
- Water

### Specialization Mark

A mark chosen when the player earns an elemental crystal mark, or later through magic level progression. It defines the broad purpose of spells created with that elemental mark.

Examples:

- Attack
- Buff
- Mobility
- Utility

### Aim Mark

A deeper specialization mark that defines how a spell is aimed, delivered, or targeted.

Examples might include:

- Selected Target
- Self
- Projectile
- Stripe
- Cone
- Area
- Ground Point

The final list is still open for design.

### Extra Effect Mark

A deeper specialization mark that adds an extra property to a spell.

Examples might include:

- Burn
- Slow
- Push
- Pull
- Root
- Regenerate
- Pierce

The final list is still open for design.

### Manacore

A magical monster drop used in the process of learning or strengthening marks. A player hunts monsters, obtains Manacores, and uses them together with gateway crystals to attempt to learn new marks or improve marks he already knows.

### Magic Level

A character's overall magical progression level. Every 10 magic levels, the character gains a major magic development choice.

### Deepening

The act of advancing an existing element-specialization bond so the player can start learning deeper mark tiers for that path.

Deepening does not automatically grant all marks in the new tier. It only unlocks permission to learn and use marks from that tier for that specific elemental specialization.

### Spell Path

The full chain of marks used to create a spell.

Example:

```text
Fire > Attack > Projectile > Burn
```

## 3. Gateway Crystals And Elemental Marks

Gateway crystals are the primary source of elemental crystal marks. Each gateway crystal is tied to one element and awards one elemental mark.

| Gateway Crystal | Awarded Elemental Crystal Mark |
| --- | --- |
| Fire Gateway Crystal | Fire |
| Air Gateway Crystal | Air |
| Earth Gateway Crystal | Earth |
| Water Gateway Crystal | Water |

Completing a gateway challenge gives the character access to that elemental mark. When the player earns an elemental crystal mark, he also chooses one specialization mark to bind to it.

Example:

```text
The player completes a Fire Gateway Crystal challenge.
The player receives the Fire elemental crystal mark.
The player chooses Attack as the specialization mark for Fire.
The player now has Fire > Attack.
```

A player can own multiple elemental crystal marks. Each elemental crystal mark has its own specialization choices and specialization depth.

Example:

```text
Fire > Attack
Water > Buff
Air > Mobility
Earth > Utility
```

These are separate magical paths. Progress in one path does not automatically deepen another.

## 4. Mark Categories

### 4.1 Elemental Crystal Marks

Elemental crystal marks define the core element of a spell.

Initial elemental crystal marks:

| Mark | Elemental Identity | Design Notes |
| --- | --- | --- |
| Fire | Heat, combustion, intensity, destruction | Strong candidate for damage, burn, explosive force, pressure, courage |
| Air | Wind, motion, pressure, speed, freedom | Strong candidate for mobility, push, evasion, displacement |
| Earth | Stone, soil, weight, protection, stability | Strong candidate for defense, rooting, reinforcement, barriers |
| Water | Flow, cold, adaptation, recovery, control | Strong candidate for slow, healing, cleansing, fluid movement |

### 4.2 Specialization Marks

Specialization marks define the role or purpose of a spell. A specialization is always attached to a specific elemental crystal mark.

Initial specialization marks:

| Mark | Purpose |
| --- | --- |
| Attack | Creates offensive spells that damage, pressure, or disable enemies |
| Buff | Creates supportive spells that improve the caster or allies |
| Mobility | Creates movement, repositioning, escape, or traversal spells |
| Utility | Creates practical world-interaction or tactical support spells |

Candidate future specialization marks:

| Candidate | Possible Purpose |
| --- | --- |
| Defense | Protection, barriers, resistance, guarding |
| Control | Crowd control, terrain control, enemy restriction |
| Restoration | Healing, cleansing, regeneration, recovery |
| Summoning | Temporary constructs, elemental servants, created objects |
| Trap | Delayed spells, placed hazards, reactive effects |
| Ritual | Slower, stronger, non-combat or preparation-heavy magic |

These candidates are not final. They should be decided after the first playable version proves what the core system needs.

### 4.3 Aim Marks

Aim marks define how the spell is directed. They are not available from the start. The character must deepen a specialization before he can start learning aim marks for that element-specialization path.

Possible aim marks:

| Mark | Meaning |
| --- | --- |
| Selected Target | The spell targets one selected enemy, ally, or object |
| Self | The spell affects the caster |
| Projectile | The spell travels as a projectile |
| Line | The spell travels in a straight line |
| Cone | The spell spreads outward in a cone |
| Area | The spell affects a circular area |
| Stripe | The spell affects a rectangular area |
| Ground Point | The spell is cast at a chosen position |

Aim marks should be balanced by range, reliability, cast time, mana cost, and risk.

### 4.4 Extra Effect Marks

Extra effect marks add a secondary behavior to a spell. They are deeper than aim marks and require additional specialization depth before the player can start learning them for a specific element-specialization path.

Possible extra effect marks:

| Mark | Meaning |
| --- | --- |
| Burn | Deals damage over time |
| Slow | Reduces movement speed or action speed |
| Push | Moves the target away or displaces it |
| Root | Prevents movement |
| Regenerate | Restores health or another resource over time |
| Pierce | Ignores part of armor, resistance, or enemy blocking |
| Lingering | Leaves an effect behind for a short duration |
| Chain | Jumps from one target to another |
| Pull | Moves the target toward a point |

The current implementation already contains effect concepts for Burn, Slow, Push, and Root. In the long-term design, these should become explicit extra effect marks when the player has unlocked the correct depth.

## 5. Element And Specialization Bonds

Specialization marks are bound to specific elemental crystal marks. This is one of the most important rules in the system.

`Fire > Attack` and `Water > Attack` are not the same path.

Even though they share the Attack specialization mark, they belong to different elemental crystal marks and should develop separately.

Example:

```text
Fire > Attack
Water > Attack
```

The player may be able to create basic attack spells with both elements, but deepening Fire Attack does not deepen Water Attack.

This rule lets the game support meaningful character builds. A player can become a master of one narrow magical path or spread his development across several elements and specializations.

## 6. Specialization System

When the player earns an elemental crystal mark, he chooses one specialization mark to come with it.

Example:

```text
Earned mark: Fire
Chosen specialization: Attack
Unlocked path: Fire > Attack
```

The specialization defines what kind of spell can be created with that elemental mark.

Initial specialization examples:

| Path | Basic Spell Identity |
| --- | --- |
| Fire > Attack | A basic fire attack |
| Fire > Buff | A basic fire-based buff |
| Air > Mobility | A basic air movement spell |
| Earth > Utility | A basic earth utility spell |
| Water > Buff | A basic water support spell |

The basic version of a specialization should be simple and reliable. It does not yet allow the player to fully customize aim or extra effects.

## 7. Specialization Depth And Mark Tiers

Each element-specialization path can be deepened. Deepening determines which mark tiers the player is allowed to learn and use for that path.

### Tier 1: Specialization Mark

Tier 1 unlocks the basic spell type.

Formula:

```text
Elemental Crystal Mark + Specialization Mark
```

Example:

```text
Fire > Attack
```

This creates a basic fire attack spell.

### Tier 2: Aim Marks

Tier 2 unlocks the ability to learn and use aim marks for that specific path.

Formula:

```text
Elemental Crystal Mark + Specialization Mark + Aim Mark
```

Example:

```text
Fire > Attack > Projectile
```

This creates a fire attack that is shaped as a projectile, assuming the player has learned the Projectile aim mark for Fire Attack.

### Tier 3: Extra Effect Marks

Tier 3 unlocks the ability to learn and use extra effect marks for that specific path.

Formula:

```text
Elemental Crystal Mark + Specialization Mark + Aim Mark + Extra Effect Mark
```

Example:

```text
Fire > Attack > Projectile > Burn
```

This creates a fire attack projectile with a burn effect, assuming the player has learned Burn for Fire Attack.

### Deepening Rule

Deepening a specialization only unlocks access to the next tier. It does not automatically award every mark in that tier.

Example:

```text
The player has Fire > Attack.
At magic level 10, he deepens Fire > Attack.
Fire > Attack can now learn Aim Marks.
The player still needs to earn specific aim marks, such as Projectile or Cone.
```

## 8. Spell Creation Rules

Spell creation is the act of choosing a valid chain of marks.

Every spell must begin with an elemental crystal mark, followed by a specialization mark attached to that elemental crystal mark.

### Minimum Spell Formula

```text
Elemental Crystal Mark + Specialization Mark
```

Examples:

```text
Fire > Attack
Water > Buff
Air > Mobility
Earth > Utility
```

### Advanced Spell Formula

```text
Elemental Crystal Mark + Specialization Mark + Aim Mark + Extra Effect Mark
```

Examples:

```text
Fire > Attack > Projectile > Burn
Water > Buff > Area > Regenerate
Air > Mobility > Self > Push
Earth > Utility > Stripe > Root
```

### Valid Spell Requirements

A spell is valid when all of these are true:

- The player owns the elemental crystal mark.
- The player has the chosen specialization bound to that elemental crystal mark.
- The player has deepened the path enough to use every included tier.
- The player has learned each selected mark for that path.
- The selected marks follow the allowed order.
- The combination is supported by design rules and implementation.

### Mark Order

Marks must follow this order:

```text
Elemental Crystal Mark
Specialization Mark
Aim Mark
Extra Effect Mark
```

The spell cannot skip the elemental crystal mark or specialization mark.

Aim marks and extra effect marks are deeper layers. They become available only when the path has been deepened enough.

### Optional Deeper Marks

Once unlocked, aim marks and extra effect marks should usually be optional, not mandatory.

Valid examples:

```text
Fire > Attack
Fire > Attack > Projectile
Fire > Attack > Projectile > Burn
```

Invalid examples:

```text
Fire
Fire > Projectile
Attack > Fire
Fire > Burn
Fire > Attack > Burn
```

`Fire > Attack > Burn` is invalid because Burn is an extra effect mark, and extra effect marks require an aim layer before them unless a later rule explicitly allows a specialization to skip aim.

### Spell Identity

A spell's identity is created by the full mark path.

Example:

```text
Fire > Attack > Projectile > Burn
```

This path tells us:

- The spell uses Fire as its element.
- The spell is an Attack spell.
- The spell is aimed as a Projectile.
- The spell adds Burn as an extra effect.

### Spell Power

Spell power should eventually be affected by:

- Magic level
- Mana charged or mana invested
- Mark level
- Specialization depth
- Element-specialization affinity
- Spell complexity

The current implementation already uses mana charged and magic level for basic elemental attack damage. Future implementation should extend this idea to deeper mark chains.

## 9. Learning New Marks

Unlocking a tier is not the same as learning the marks inside that tier.

To actually earn marks, the player must engage with the game world. The current design path is:

```text
Hunt monsters
Obtain Manacores as drops
Bring or use Manacores with a Gateway Crystal
Attempt to learn a new mark or improve a known mark
Accumulate mark progress
Increase mark level or unlock the mark
```

### Manacore Learning Process

The Manacore process should involve a gateway crystal because gateway crystals are the original source of elemental mark authority.

Possible flow:

1. The player chooses an eligible element-specialization path.
2. The player chooses a mark tier that is unlocked for that path.
3. The player spends one or more Manacores at a compatible gateway crystal.
4. The game rolls or calculates progress toward a learnable mark.
5. The player either learns a new mark, improves progress toward a mark, or strengthens a known mark.

### Learning Restrictions

A player should only be able to learn marks that belong to an unlocked tier for the selected path.

Example:

```text
The player has Fire > Attack at Tier 1.
The player cannot learn Fire > Attack aim marks yet.
The player deepens Fire > Attack to Tier 2.
The player can now use Manacores to attempt to learn Fire Attack aim marks.
```

### Known Marks And Mark Levels

Marks can potentially have levels. A player may learn a mark once, then keep earning progress for that same mark to make it stronger.

Possible mark-level benefits:

- Lower mana cost
- Higher damage
- Longer duration
- Higher effect chance
- Shorter cooldown
- Better range
- Lower backlash risk
- Additional scaling with magic level

This needs a final balance pass later.

## 10. Magic Level Progression

Magic level represents the character's overall growth as a magic user.

Every 10 magic levels, the player gains one major magic development choice.

The player can choose one of these options:

- Choose a new specialization mark for one elemental crystal mark he already owns.
- Deepen one existing element-specialization path.

### Choosing A New Specialization

If the player owns an elemental crystal mark, he may choose a new specialization for that element.

Example:

```text
Current paths:
Fire > Attack

At magic level 10, the player chooses a new specialization for Fire:
Fire > Buff

New paths:
Fire > Attack
Fire > Buff
```

### Deepening An Existing Specialization

The player may deepen a specialization he already has.

Example:

```text
Current path:
Fire > Attack

At magic level 10, the player deepens Fire > Attack.

Result:
Fire > Attack can now learn Aim Marks.
```

Later:

```text
At magic level 20, the player deepens Fire > Attack again.

Result:
Fire > Attack can now learn Extra Effect Marks.
```

### Elemental Crystal Acquisition

Elemental crystal marks come from gateway challenges, not from the every-10-magic-level choice.

Example:

```text
The player completes a Water Gateway Crystal challenge.
The player receives Water.
The player chooses one specialization to bind to Water.
```

## 11. Character Magic Growth Examples

### Example 1: Focused Fire Attacker

The player completes a Fire Gateway Crystal challenge and chooses Attack.

Initial path:

```text
Fire > Attack
```

The player can create a basic fire attack spell.

At magic level 10, the player deepens Fire Attack.

Unlocked access:

```text
Fire > Attack > Aim Marks
```

The player hunts monsters, obtains Manacores, and uses a Fire Gateway Crystal to learn Projectile.

Known path:

```text
Fire > Attack > Projectile
```

At magic level 20, the player deepens Fire Attack again.

Unlocked access:

```text
Fire > Attack > Projectile > Extra Effect Marks
```

The player later learns Burn.

Known spell path:

```text
Fire > Attack > Projectile > Burn
```

### Example 2: Broad Elementalist

The player completes multiple gateway challenges.

Known paths:

```text
Fire > Attack
Water > Buff
Air > Mobility
Earth > Utility
```

This character has many basic options but fewer deep customizations.

### Example 3: Same Specialization, Different Elements

The player has:

```text
Fire > Attack
Water > Attack
```

At magic level 10, the player deepens Fire Attack.

Result:

```text
Fire > Attack can learn Aim Marks.
Water > Attack remains Tier 1.
```

This preserves the identity of each element-specialization path.

## 12. Implementation Notes

This section exists to keep future implementation aligned with the design.

### Current Code Vocabulary

The current server implementation uses:

- `crystal` for elemental crystal marks
- `function` for what this document calls specialization marks
- `selected_target` as the only aim type
- `burn`, `slow`, `push`, and `root` as spell effect concepts

The long-term design vocabulary should move toward:

- Elemental Crystal Mark
- Specialization Mark
- Aim Mark
- Extra Effect Mark
- Spell Path
- Specialization Depth

### Suggested Data Model Concepts

A future implementation will likely need to represent:

- Owned elemental crystal marks
- Element-specialization bonds
- Specialization depth per bond
- Learned aim marks per bond
- Learned extra effect marks per bond
- Mark levels or mark progress
- Manacore inventory and Manacore spending
- Gateway crystal interactions

Example conceptual structure:

```text
CharacterMagic
  ElementalMarks
    Fire
      Specializations
        Attack
          Depth: 2
          AimMarks:
            Projectile: Level 1
            Cone: Level 1
          ExtraEffectMarks:
            Burn: Locked
        Buff
          Depth: 1
    Water
      Specializations
        Buff
          Depth: 1
```

### Spell Creation Validation

Spell validation should check:

- The player owns the elemental crystal mark.
- The specialization exists for that elemental crystal mark.
- The specialization depth allows each selected tier.
- The player has learned each selected deeper mark.
- The mark chain follows the correct order.
- The combination maps to a supported spell behavior.

### Basic Spell Compatibility

The current implementation requires exactly two marks. That matches Tier 1 spell creation:

```text
Elemental Crystal Mark + Specialization Mark
```

Future implementation should expand spell creation to support optional third and fourth marks.

## 13. Open Design Questions

These questions should be answered as the system moves from design into implementation.

### Specializations

- Are Attack, Buff, Mobility, and Utility enough for the first version?
- Should Defense be its own specialization or part of Buff?
- Should Healing be part of Buff, part of Water, or its own Restoration specialization?
- Should Control be its own specialization or represented through extra effect marks?

### Aim Marks

- What is the first official list of aim marks?
- Are aim marks shared across all specializations, or does each specialization have its own aim list?
- Should some aim marks be element-specific?
- Can any spell skip aim and go directly to an extra effect?

### Extra Effect Marks

- Are Burn, Slow, Push, and Root the first official extra effect marks?
- Are extra effects universal, element-limited, or specialization-limited?
- Can a spell have more than one extra effect mark later?
- Should extra effect marks have chance-based activation, guaranteed activation, or both?

### Costs And Limits

- What resource does spell creation consume: mana, stamina, cooldown, charge time, reagents, or risk?
- Does spell complexity increase mana cost?
- Does using deeper mark tiers increase cooldown?
- Can a spell fail during creation?
- Can a spell backfire during casting?

### Manacores

- Do different monsters drop different Manacore types?
- Are Manacores elemental, neutral, tiered, or monster-family based?
- Does learning a mark involve randomness, guaranteed progress, or both?
- Can players target a specific mark, or do they discover marks semi-randomly?

### Mark Levels

- Do all marks level individually?
- Does a repeated mark drop increase mark level?
- What is the maximum mark level?
- How much should mark level matter compared to character magic level?

### Gateway Crystals

- Must the player return to the original gateway crystal to learn marks for that element?
- Can any crystal of the same element be used?
- Are there rare gateway crystals with unique mark pools?
- Can gateway crystals offer higher-tier challenges later?

## 14. First Version Scope

The recommended first playable scope is:

- Four elemental crystal marks: Fire, Air, Earth, Water
- Four specialization marks: Attack, Buff, Mobility, Utility
- One basic Tier 1 spell per element-specialization pair that is implemented
- One aim mark: Selected Target
- Four extra effect concepts: Burn, Slow, Push, Root
- Magic level milestones every 10 levels
- Specialization depth stored per element-specialization path
- Manacores as monster drops, even if the first version only tracks them simply

This gives the system enough structure to grow without requiring every mark, element, and specialization to be final immediately.
