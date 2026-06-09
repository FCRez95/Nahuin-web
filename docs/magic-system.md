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
- Heal

### Aim Mark

A deeper specialization mark that defines how a spell is aimed, delivered, or targeted.

Current examples:

- Selected Target
- Self
- Projectile
- Line
- Stripe
- Cone
- Area
- Ground Point

The compatibility graph in Section 8 is the current source of truth for available aim marks.

### Extra Effect Mark

A deeper specialization mark that adds an extra property to a spell.

Current examples:

- Burn
- Slow
- Push
- Pull
- Root
- Regenerate
- Pierce
- Lingering
- Chain
- Duration
- Enhance

The compatibility graph in Section 8 is the current source of truth for available extra effect marks.

### Manacore

A magical monster drop used in the process of learning or strengthening marks. A player hunts monsters, obtains Manacores, and uses them together with gateway crystals to receive random mark instances from the graph-compatible eligible learning pool.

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

Current specialization marks:

| Mark | Purpose |
| --- | --- |
| Attack | Creates offensive spells that damage, pressure, or disable enemies |
| Buff | Creates supportive spells that improve the caster or allies |
| Mobility | Creates movement, repositioning, escape, or traversal spells |
| Utility | Creates practical world-interaction or tactical support spells |
| Heal | Creates recovery spells that restore health or improve survival |

Candidate future specialization marks:

| Candidate | Possible Purpose |
| --- | --- |
| Defense | Protection, barriers, resistance, guarding |
| Control | Crowd control, terrain control, enemy restriction |
| Summoning | Temporary constructs, elemental servants, created objects |
| Trap | Delayed spells, placed hazards, reactive effects |
| Ritual | Slower, stronger, non-combat or preparation-heavy magic |

These candidates are not final. They should be decided after the first playable version proves what the core system needs.

### 4.3 Aim Marks

Aim marks define how the spell is directed. They are not available from the start. The character must deepen a specialization before he can start learning aim marks for that element-specialization path.

Current aim marks:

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

Current extra effect marks:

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
| Duration | Extends the duration of the spell or its secondary effect |
| Enhance | Strengthens the spell's primary behavior |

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
| Water > Heal | A basic water healing spell |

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

## 8. Mark Compatibility Graph

Not every mark can connect to every other mark. The boundaries between marks should be defined as a directed compatibility graph.

The graph describes which marks are compatible with each other. It does not describe what a character already knows. Learned marks, specialization depth, magic level, and Manacore progress are separate character progression data.

### How To Fill This Section

Use the tables below to define every compatibility connection between:

- Elemental Crystal Marks and Specialization Marks
- Elemental Crystal Marks and Aim Marks
- Elemental Crystal Marks and Extra Effect Marks
- Specialization Marks and Aim Marks
- Specialization Marks and Extra Effect Marks
- Aim Marks and Extra Effect Marks

Use `TBD` for undecided connections. Use `None` when a mark intentionally connects to nothing in that category. Use `All` only when a mark intentionally allows every current mark in that category.

When a new specialization, aim mark, or extra effect mark is added to the magic system, this section should be updated so the new mark has explicit graph connections.

### Available Mark Reference

Current elemental crystal marks:

```text
Fire
Air
Earth
Water
```

Current specialization marks:

```text
Attack
Buff
Mobility
Utility
Heal
```

Current aim marks:

```text
Selected Target
Self
Projectile
Line
Cone
Area
Stripe
Ground Point
```

Current extra effect marks:

```text
Burn
Slow
Push
Root
Regenerate
Pierce
Lingering
Chain
Pull
Duration
Enhance
```

### Compatibility Rule

At each step of spell creation, the next available marks are the marks compatible with all relevant marks already chosen.

Specialization selection uses:

```text
Elemental Crystal Mark -> Specialization Mark
```

Aim selection uses:

```text
Elemental Crystal Mark -> Aim Mark
Specialization Mark -> Aim Mark
```

Extra effect selection uses:

```text
Elemental Crystal Mark -> Extra Effect Mark
Specialization Mark -> Extra Effect Mark
Aim Mark -> Extra Effect Mark
```

Example:

```text
Selected path:
Fire > Attack > Cone

Fire allows these Extra Effect Marks:
Burn, Push, Lingering, Chain, Duration, Enhance

Attack allows these Extra Effect Marks:
Burn, Push, Pull, Root, Slow, Pierce, Lingering, Chain

Cone allows these Extra Effect Marks:
Burn, Push, Pull, Root, Slow, Lingering

Available Extra Effect Marks:
Burn, Push, Lingering
```

Burn, Push, and Lingering are available because they are compatible with Fire, Attack, and Cone. Chain is blocked by Cone. Pull, Root, Slow, and Pierce are blocked by Fire. Duration and Enhance are blocked by Attack and Cone.

### Path Overrides

The compatibility graph should handle normal restrictions. Rare special cases can be handled with path overrides.

Use path overrides only when pairwise compatibility is not enough.

Example:

```text
Fire allows Burn.
Attack allows Burn.
Area allows Burn.

But Fire > Attack > Area > Burn is too strong.
Add a path override to deny that exact path.
```

### Element To Specialization Connections

These connections define which specialization marks can be bound to each elemental crystal mark.

| Elemental Crystal Mark | Compatible Specialization Marks | Notes |
| --- | --- | --- |
| Fire | Attack, Buff, Mobility, Utility | TBD |
| Air | Attack, Buff, Mobility, Utility | TBD |
| Earth | Attack, Buff, Mobility, Utility | TBD |
| Water | Attack, Buff, Heal, Utility | TBD |

### Element To Aim Connections

These connections filter which aim marks can be used with each elemental crystal mark.

| Elemental Crystal Mark | Compatible Aim Marks | Notes |
| --- | --- | --- |
| Fire | Selected Target, Projectile, Line, Cone, Area, Ground Point, Self, Stripe | TBD |
| Air | Selected Target, Projectile, Line, Cone, Area, Ground Point, Self, Stripe | TBD |
| Earth | Selected Target, Projectile, Line, Cone, Area, Ground Point, Self, Stripe | TBD |
| Water | Selected Target, Projectile, Line, Cone, Area, Ground Point, Self, Stripe | TBD |

### Element To Extra Effect Connections

These connections filter which extra effect marks can be used with each elemental crystal mark. This does not allow the spell to skip specialization or aim; it only filters extra effect availability when that tier is reached.

| Elemental Crystal Mark | Compatible Extra Effect Marks | Notes |
| --- | --- | --- |
| Fire | Burn, Push, Lingering, Chain, Duration, Enhance | TBD |
| Air | Pull, Push, Pierce, Chain, Duration, Enhance | TBD |
| Earth | Root, Push, Lingering, Slow, Duration, Enhance | TBD |
| Water | Pull, Push, Pierce, Chain, Slow, Lingering, Regenerate, Duration, Enhance | TBD |

### Specialization To Aim Connections

These connections filter which aim marks can be used with each specialization mark.

| Specialization Mark | Compatible Aim Marks | Notes |
| --- | --- | --- |
| Attack | Selected Target, Projectile, Line, Cone, Area, Ground Point, Self, Stripe | TBD |
| Buff | Area, Ground Point, Self | TBD |
| Mobility | Line, Ground Point | TBD |
| Heal | Self, Area, Ground Point | TBD |
| Utility | TBD | TBD |

### Specialization To Extra Effect Connections

These connections filter which extra effect marks can be used with each specialization mark.

| Specialization Mark | Compatible Extra Effect Marks | Notes |
| --- | --- | --- |
| Attack | Burn, Push, Pull, Root, Slow, Pierce, Lingering, Chain | TBD |
| Buff | Regenerate, Duration, Enhance | TBD |
| Mobility | Push, Enhance | TBD |
| Heal | Enhance, Regenerate, Chain | TBD |
| Utility | TBD | TBD |

### Aim To Extra Effect Connections

These connections filter which extra effect marks can be used after each aim mark.

| Aim Mark | Compatible Extra Effect Marks | Notes |
| --- | --- | --- |
| Selected Target | Burn, Push, Pull, Root, Slow, Pierce, Chain | TBD |
| Self | Duration, Enhance, Regenerate | TBD |
| Projectile | Burn, Push, Pull, Root, Slow, Pierce, Chain | TBD |
| Line | Push, Pull, Root, Slow, Lingering | TBD |
| Cone | Burn, Push, Pull, Root, Slow, Lingering | TBD |
| Area | Push, Pull, Root, Slow, Lingering, Regenerate | TBD |
| Stripe | Root, Slow, Lingering | TBD |
| Ground Point | Burn, Root, Slow, Lingering, Enhance, Duration, Chain, Regenerate | TBD |

### Path Override Template

Use this table for specific exceptions after the normal compatibility graph is applied.

| Spell Path Or Pattern | Rule | Notes |
| --- | --- | --- |
| TBD | Allow or Deny | TBD |

### Eligibility Rule

A mark is eligible to be learned when all of these are true:

- The player owns the elemental crystal mark.
- The player has the specialization bound to that elemental crystal mark.
- The specialization path has been deepened enough to unlock the mark's tier.
- The mark is compatible with the relevant previous marks in the graph.
- The player does not know the mark yet, or the mark can receive another instance or level.

Example:

```text
The player has Fire > Attack at Tier 2.
The player can learn Aim Marks compatible with both Fire and Attack.
The player cannot learn Fire Attack Extra Effect Marks yet.
The player cannot learn Earth Attack Aim Marks unless he also owns Earth > Attack at Tier 2.
```

### Cross-Path Learning Pool

When the player uses a Manacore near a gateway crystal, the game should gather all eligible marks from all paths the character currently has access to.

Example:

```text
Known paths:
Fire > Attack at Tier 2
Water > Buff at Tier 2

Eligible learning pool:
Aim Marks compatible with Fire and Attack
Aim Marks compatible with Water and Buff
```

The Manacore process can then randomly assign mark instances from this combined eligible pool.

If gateway crystals later need to filter learning by element, region, rarity, or crystal type, that should be added as an extra restriction on top of this base eligibility rule.

## 9. Spell Creation Rules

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
Air > Mobility > Line > Push
Earth > Attack > Stripe > Root
```

### Valid Spell Requirements

A spell is valid when all of these are true:

- The player owns the elemental crystal mark.
- The player has the chosen specialization bound to that elemental crystal mark.
- The player has deepened the path enough to use every included tier.
- The player has learned each selected mark for that path.
- Each selected aim or extra effect mark is compatible with the relevant previous marks in the graph.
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

## 10. Using Magic In Gameplay

The player uses magic through a battle canvas positioned near the right thumb on mobile.

In its idle state, the battle canvas is partially faded and displays only the marks for the player's elemental crystals.

Example idle state:

```text
Fire
Water
Air
Earth
```

### Touching An Elemental Mark

When the player touches one elemental crystal mark, spell creation begins.

At that moment:

- Mana starts charging into the spell.
- The other elemental crystal marks disappear.
- The specialization marks bound to the touched elemental mark appear around or above it.

Example:

```text
The player touches Fire.
Mana starts charging.
Water, Air, and Earth disappear.
Fire's available specialization marks appear:
Attack
Buff
```

The player keeps touching the battle canvas and drags toward the desired specialization mark.

### Choosing A Specialization Mark

When the player's drag reaches a specialization mark, that specialization becomes part of the spell path.

At that moment:

- The other specialization marks disappear.
- The learned and usable aim marks compatible with the chosen element-specialization path appear around or above the chosen specialization mark.
- Mana continues charging while the player continues the gesture.

Example:

```text
Current gesture path:
Fire > Attack

Fire Buff disappears.
Learned compatible Fire Attack Aim Marks appear:
Selected Target
Projectile
Cone
```

The player can release at this point to create the basic spell, or continue dragging into an aim mark if the path has been deepened enough and the player has learned aim marks for it.

### Choosing Aim And Extra Effect Marks

If the player drags into an aim mark, that aim mark becomes part of the spell path.

At that moment:

- Other aim marks disappear.
- If the path has enough depth, the learned and usable extra effect marks compatible with the current path appear.
- Mana continues charging.

Example:

```text
Current gesture path:
Fire > Attack > Cone

Learned compatible Fire Attack Extra Effect Marks appear:
Burn
Push
Lingering
```

The player can release after choosing an aim mark, or continue dragging into an extra effect mark if the graph allows it.

### Releasing The Gesture

When the player releases his finger, the current valid mark path is submitted as the spell being created.

Valid release examples:

```text
Fire > Attack
Fire > Attack > Cone
Fire > Attack > Cone > Burn
```

If the current path is not valid, the spell should fail cleanly or the UI should prevent release from submitting it.

### Interaction Principles

The battle canvas should make spell construction feel like drawing a magical path rather than clicking a menu.

Important rules:

- The player starts from an elemental crystal mark.
- Each drag step reveals only marks that can validly follow the current path.
- Marks outside the current branch disappear to reduce noise.
- Mana charges while the spell is being shaped.
- Longer or deeper spell paths may require more commitment, time, risk, or mana.
- The UI should never show marks that the player has not learned or cannot currently use.

## 11. Learning New Marks

Unlocking a tier is not the same as learning the marks inside that tier.

To actually earn marks, the player must engage with the game world. The current design path is:

```text
Hunt monsters
Obtain Manacores as drops
Bring or use Manacores with a Gateway Crystal
Randomly receive mark instances from the graph-compatible eligible learning pool
Accumulate mark progress
Increase mark level or unlock the mark
```

### Manacore Learning Process

The Manacore process should involve a gateway crystal because gateway crystals are the original source of elemental mark authority.

Possible flow:

1. The player uses one or more Manacores near a gateway crystal.
2. The game gathers every mark the player is currently eligible to learn.
3. The game randomly assigns a few instances from that graph-compatible eligible mark pool.
4. Each assigned instance gives progress toward learning a new mark, improving a known mark, or strengthening a known mark.
5. If enough instances or progress are accumulated, the mark is unlocked or leveled.

The player does not directly choose the exact mark awarded by a Manacore. The character's owned elemental crystal marks, specialization bonds, specialization depth, learned marks, and compatibility graph determine what can appear in the random result.

Example:

```text
The player has Fire > Attack at Tier 2.
Projectile and Cone are compatible with both Fire and Attack.
The player uses a Manacore near a gateway crystal.
The random result can include Projectile instances or Cone instances.
```

Another example:

```text
The player has:
Fire > Attack at Tier 2
Water > Buff at Tier 2

The eligible Manacore pool includes:
Aim Marks compatible with Fire and Attack
Aim Marks compatible with Water and Buff

The random result can assign instances from either path.
```

### Learning Restrictions

A player should only be able to learn marks that belong to an unlocked tier for an eligible element-specialization path.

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

## 12. Magic Level Progression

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

## 13. Character Magic Growth Examples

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

The player hunts monsters, obtains Manacores, and uses a Fire Gateway Crystal until he randomly receives enough Projectile instances to learn the mark.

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

## 14. Implementation Notes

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
- Mark compatibility graph edges
- Path overrides for rare graph exceptions
- Mark levels or mark progress
- Mark instances awarded by Manacores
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

CompatibilityGraph
  ElementToSpecialization:
    Fire:
      Attack
      Buff
      Mobility
      Utility
  ElementToAim:
    Fire:
      Selected Target
      Projectile
      Line
      Cone
      Area
      Ground Point
      Self
      Stripe
  SpecializationToAim:
    Attack:
      Selected Target
      Projectile
      Line
      Cone
      Area
      Ground Point
      Self
      Stripe
  ElementToExtraEffect:
    Fire:
      Burn
      Push
      Lingering
      Chain
      Duration
      Enhance
  SpecializationToExtraEffect:
    Attack:
      Burn
      Push
      Pull
      Root
      Slow
      Pierce
      Lingering
      Chain
  AimToExtraEffect:
    Cone:
      Burn
      Push
      Pull
      Root
      Slow
      Lingering
  PathOverrides:
    None
```

### Spell Creation Validation

Spell validation should check:

- The player owns the elemental crystal mark.
- The specialization exists for that elemental crystal mark.
- The specialization depth allows each selected tier.
- The player has learned each selected deeper mark.
- The selected aim and extra effect marks are compatible with the relevant previous marks in the graph.
- The mark chain follows the correct order.
- The combination maps to a supported spell behavior.

### Basic Spell Compatibility

The current implementation requires exactly two marks. That matches Tier 1 spell creation:

```text
Elemental Crystal Mark + Specialization Mark
```

Future implementation should expand spell creation to support optional third and fourth marks.

### Magic Use UI

The mobile battle canvas should be driven by the same spell creation validation data as the server.

The client needs to know:

- Which elemental crystal marks the player owns.
- Which specialization marks are bound to each elemental crystal mark.
- Which aim marks are learned and usable for the selected path.
- Which extra effect marks are learned and usable for the selected path.
- Which marks are valid next choices for the current gesture path.
- How much mana has been charged during the gesture.

The server should still validate the submitted spell path, even if the client only displays valid marks.

## 15. Open Design Questions

These questions should be answered as the system moves from design into implementation.

### Future Specializations

- Should Defense become its own specialization later, or stay represented through Buff, Enhance, Duration, and element rules?
- Should Control become its own specialization later, or stay represented through Root, Slow, Push, Pull, and graph combinations?
- Should Summoning, Trap, or Ritual become future specialization marks?

### Mark Connections

Mark connection decisions live in Section 8, Mark Compatibility Graph.

Any remaining `TBD` graph entries should answer:

- Which specialization marks are compatible with each elemental crystal mark.
- Which aim marks are compatible with each elemental crystal mark and each specialization mark.
- Which extra effect marks are compatible with each elemental crystal mark, specialization mark, and aim mark.
- Whether rare path overrides are needed after graph compatibility is applied.

### Costs And Limits

- What resource does spell creation consume: mana, stamina, cooldown, charge time, reagents, or risk?
- Does spell complexity increase mana cost?
- Does using deeper mark tiers increase cooldown?
- Can a spell fail during creation?
- Can a spell backfire during casting?

### Manacores

- Do different monsters drop different Manacore types?
- Are Manacores elemental, neutral, tiered, or monster-family based?
- How many mark instances does one Manacore assign?
- Does each assigned instance give guaranteed progress, random progress, or both?
- Can players influence the random pool, or only expand it by developing more paths?
- Does the nearby gateway crystal filter the eligible pool by element, rarity, region, or crystal type?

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

### Magic Use UI

- Exactly where should the battle canvas sit on different mobile screen sizes?
- How many marks can comfortably appear around a selected mark?
- Does releasing on the elemental mark create the default specialization spell, or must the player always drag to a specialization?
- Can the player cancel by dragging away from the battle canvas?
- How should the UI communicate invalid paths, insufficient mana, or unavailable marks?

## 16. First Version Scope

The recommended first playable scope is:

- Four elemental crystal marks: Fire, Air, Earth, Water
- Five specialization marks: Attack, Buff, Mobility, Utility, Heal
- One basic Tier 1 spell per graph-compatible element-specialization pair that is implemented
- Eight aim marks: Selected Target, Self, Projectile, Line, Cone, Area, Stripe, Ground Point
- Eleven extra effect concepts: Burn, Slow, Push, Root, Regenerate, Pierce, Lingering, Chain, Pull, Duration, Enhance
- Magic level milestones every 10 levels
- Specialization depth stored per element-specialization path
- Mark compatibility graph stored for mark-to-mark restrictions
- Path overrides stored for rare graph exceptions
- Random Manacore mark instance assignment from graph-compatible eligible pools
- Mobile battle canvas gesture flow for selecting spell paths
- Manacores as monster drops, even if the first version only tracks them simply

This gives the system enough structure to grow without requiring every mark, element, and specialization to be final immediately.
