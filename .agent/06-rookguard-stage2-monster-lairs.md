# Create runtime monster lairs in an expanded RookGuard Stage 2

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root.

This work follows the completed `.agent/04-rookguard-stage2-instructor-village.md` and `.agent/05-content-source-composition-refactor.md` ExecPlans. Those plans created the current `19×29` Stage 2 chamber and instructor village, placed the Gateway Crystal, Crys, and four instructors, and organized authored NPC/quest content. This document restates every part of that result needed for monster lairs; an implementer should not need the earlier design conversation.

## Purpose / Big Picture

After this work, RookGuard Stage 2 contains two persistent hunting grounds managed by runtime monster lairs. A lair is a server-side controller that owns a bounded set of monster spawn slots. It creates the initial population, notices when one of its monsters dies, removes the dead runtime body, starts that slot's respawn timer, and restores one fresh monster only after the timer expires and the spawn point is clear.

The first lair controls slimes and the second controls wolves. Each lair has exactly three named respawn locations. Each location contains five non-overlapping spawn slots for its lair's monster type, so the initial and maximum population is fifteen slimes plus fifteen wolves. A killed monster leaves its location below the cap for ten seconds and then returns with full health at its original slot. Repeated ticks, blocked spawn points, or multiple players cannot make a location exceed five live monsters.

The Stage 2 map becomes a complete `41×41` square. The existing Crystal chamber, village, huts, Stage 2 start position, and all six NPC positions remain at their current coordinates. A two-tile east road leaves the village and reaches two walled hunting enclosures on the right side of the map: the slime enclosure below the road and the wolf enclosure above it. Each enclosure has one three-tile gate and three visible dirt spawn markings. The client does not render a separate “lair” entity; players see each lair through its terrain enclosure and server-synchronized monster population.

A player can observe the finished behavior by entering `rookguard_zone2`, walking east from the village center, visiting both enclosures, seeing fifteen monsters of the expected type in each, killing a wolf, and watching it disappear and return after ten seconds without a page reload. Combat instructor lessons that previously depended only on deterministic tests can now progress naturally in Stage 2.

## Progress

- [x] (2026-07-24 04:15Z) Read `AGENTS.md`, `.agent/PLANS.MD`, the current Stage 2 map and instructor-village plan, the current monster definitions/runtime/AI/combat/death/loot/game-loop/snapshot/client rendering paths, and the active architecture/development documentation.
- [x] (2026-07-24 04:15Z) Verified the clean baseline: `go test ./...`, all 20 client tests, and TypeScript checking pass; `git status --short` is empty.
- [x] (2026-07-24 04:15Z) Prototyped the exact square map transformation in memory. The target has 1,681 unique serialized cells, 475 blocked stone cells, 316 walkable dirt cells, 890 walkable grass cells, and all 1,206 walkable cells reachable from the unchanged Stage 2 start.
- [x] (2026-07-24 04:15Z) Created this implementation-ready ExecPlan. No application code, tests, map data, product documentation, dependencies, or database files were changed.
- [ ] Milestone 1: add and validate the generic runtime lair/slot controller with deterministic tests.
- [ ] Milestone 2: author the two Stage 2 lairs, initialize them at startup, retire the legacy Zone 1 spawn list, and integrate lair changes with the game loop and complete client roster reconciliation.
- [ ] Milestone 3: generate the synchronized `41×41` map, prove its geometry, and update active documentation.
- [ ] Milestone 4: pass all automated gates and complete the desktop and narrow-viewport gameplay walkthrough.

## Surprises & Discoveries

- Observation: The server has monster creation and AI, but no respawn lifecycle.
  Evidence: `server/internal/world/state_monsters.go::CreateMonsterInZone` constructs a full-health runtime monster, while the three death paths in `server/internal/combat/combat.go`, `spell_combat.go`, and `monster_status_effects.go` set `CurrentHP=0` and `State="dead"`. No code removes or recreates that runtime monster.

- Observation: Production monster placement is one legacy Zone 1 function invoked from WebSocket entry paths rather than server startup.
  Evidence: `server/internal/world/world.go::InitializeZone1Monsters` hard-codes eleven monsters and returns whenever `len(State.Monsters)>0`. `server/internal/transport/websocket_handlers.go` invokes it only for `zone_1`; `rookguard_zone2` currently receives no production monsters.

- Observation: The two existing authored monster types are `slime` and `wolf`, and their battle/movement behavior already flows from immutable content stats.
  Evidence: `server/internal/content/monster.go::MonsterTypes` contains exactly those two keys. `CreateMonsterInZone` copies the selected stats into `RuntimeMonster`, while combat also resolves the type through `content.GetMonsterStats`.

- Observation: Five monsters cannot safely use one exact coordinate.
  Evidence: players, monsters, and NPCs use radius `0.35`; monster movement rejects a destination closer than the sum of monster radii. Starting five bodies at one point would violate the normal non-overlap rule and make their individual return behavior ambiguous.

- Observation: A dead monster remains in the authoritative map but is ignored by movement, targeting, attacks, and client rendering.
  Evidence: server collision and AI code skip zero-HP/dead monsters, and `client/src/game-new/monsters/monsterViews.ts::isDeadMonster` removes or refuses to create a dead view. This lets the controller remove the corpse on its next tick without changing combat reward or loot resolution.

- Observation: `monster_state` is documented and produced as a complete zone roster, but the client currently applies it additively.
  Evidence: `server/internal/transport/gameloop.go` builds the message from `MonsterCopiesInZone`, while `client/src/game-new/monsters/MonsterController.ts::applySnapshots` updates, adds, and removes explicitly dead IDs but does not remove an existing server monster omitted from the new roster. Lair corpse cleanup therefore needs complete-roster reconciliation.

- Observation: Stage 1 deliberately creates a client-only Crystal Dummy inside the same monster view map.
  Evidence: `RookGuardStageOneController` calls `GameScene.spawnLocalMonster`, and `GameScene` tracks the ID in `localMonsterIds`. Complete server-roster reconciliation must preserve those local IDs.

- Observation: A lair can temporarily have zero live monsters, so deriving broadcast destinations only from live monsters is insufficient.
  Evidence: `State.MonsterZoneIDs` currently derives zones from `State.Monsters`. After the last corpse in a lair is removed, the affected zone still needs an empty `monster_state` roster so clients can reconcile it.

- Observation: The current Stage 2 map declaration is `19×29`, but its serialized footprint is not a rectangle.
  Evidence: the chamber occupies `x=3..15,y=0..12`, the village occupies `x=1..17,y=12..28`, and cells outside those footprints are omitted. The current map contains 445 serialized cells rather than all 551 cells inside its declared bounds.

- Observation: Existing coordinate/render/camera code already supports a larger square without a new map format.
  Evidence: server walkability indexes serialized coordinates; client terrain, entities, pointer conversion, and camera bounds all use `GameplayMap.width`, `height`, and tile coordinates. A full `41×41` file needs data and tests, not a new rendering layer.

- Observation: The current map can be expanded without invalidating existing Stage 2 character or NPC positions.
  Evidence: the square prototype preserves every existing tile except two former village-boundary cells deliberately opened at `(17,20)` and `(17,21)`. Stage 2 start `(9,4)`, Crystal `(9,6)`, Crys `(9,21)`, and instructor positions `(4,17)`, `(14,17)`, `(4,24)`, and `(14,24)` remain walkable and unchanged.

- Observation: The slime's current `MaxHP` is 4000 while the wolf's is 70.
  Evidence: these values are authored in `server/internal/content/monster.go`. This plan adds population control and does not silently rebalance either monster; automated lifecycle tests can set a monster dead directly, while the manual respawn smoke should use a wolf.

## Decision Log

- Decision: Put both initial lairs in `rookguard_zone2` and remove the legacy `InitializeZone1Monsters` production spawn path.
  Rationale: Stage 2 is the active tutorial world whose combat lessons need monsters, and “lairs are runtime controllers of monsters” should leave one production spawn authority rather than adding lairs beside an unrelated hard-coded list. Tests may still construct standalone monsters directly.
  Date/Author: 2026-07-24 / Codex

- Decision: Model a respawn location as a named collection of per-type population groups, and require each group to provide one explicit spawn position per maximum monster.
  Rationale: This directly represents “maximum monster count per monster type per respawn location,” supports future mixed-type locations, and gives every current monster a collision-safe home/return point. The initial groups each have one type, maximum five, and exactly five positions.
  Date/Author: 2026-07-24 / Codex

- Decision: Use stable spawn slots and stable monster IDs rather than an ever-increasing respawn counter.
  Rationale: One slot can own at most one live monster, which makes the cap structural, retries idempotent, tests deterministic, and loot IDs safe because loot containers already add their own global sequence.
  Date/Author: 2026-07-24 / Codex

- Decision: Give every initial population group a ten-second respawn delay.
  Rationale: Ten seconds is long enough for death/removal to be visible and short enough for an interactive tutorial smoke test. The duration remains authored per type per location so later lairs can use different timers without changing the controller.
  Date/Author: 2026-07-24 / Codex

- Decision: Start a slot's timer when the lair first observes the dead monster on the next 100 ms game tick.
  Rationale: Combat remains authoritative for damage, XP, quest facts, and loot. The lair does not need callbacks from three separate death paths; it reconciles the shared runtime state. The maximum timing difference is one existing game-loop interval.
  Date/Author: 2026-07-24 / Codex

- Decision: Remove a dead lair monster when scheduling its respawn and clear every player's selection of that ID.
  Rationale: The corpse has already completed combat and loot resolution and is non-colliding. Removing it gives the roster a clear live-population meaning and prevents a stale target from silently selecting the same stable ID when it respawns.
  Date/Author: 2026-07-24 / Codex

- Decision: Delay a due respawn when its exact point is occupied by a living player, monster, or NPC, then retry one second later.
  Rationale: Spawning overlapping solid bodies would violate existing collision rules. A short controller-owned retry avoids a busy check every 100 ms without discarding or extending the normal ten-second death delay.
  Date/Author: 2026-07-24 / Codex

- Decision: Keep lairs server-only and retain the existing `world_snapshot` and `monster_state` protocol shapes.
  Rationale: The client needs live monster identity, type, position, health, and state, all of which it already receives. Lair IDs, slot timers, and maximums are runtime control data, not yet player UI.
  Date/Author: 2026-07-24 / Codex

- Decision: Make client `monster_state` handling reconcile the complete server roster while explicitly preserving client-only tutorial monster IDs.
  Rationale: The message already represents a full zone roster. Correct omission handling makes corpse cleanup and any future authoritative despawn robust without breaking the Stage 1 Crystal Dummy.
  Date/Author: 2026-07-24 / Codex

- Decision: Expand Stage 2 to a complete `41×41` square on the positive coordinate plane and retain every current NPC/start coordinate.
  Rationale: The square visibly satisfies the requested final shape, gives two `18×18` hunting enclosures enough room for three five-monster locations each, and avoids a saved-position migration or unnecessary instructor relocation.
  Date/Author: 2026-07-24 / Codex

- Decision: Place both hunting enclosures east of the village, with slimes below a central road and wolves above it.
  Rationale: The layout keeps non-combat onboarding in the existing west-side chamber/village, creates one legible transition into combat space, and lets the current huts remain undisturbed.
  Date/Author: 2026-07-24 / Codex

## Outcomes & Retrospective

Planning is complete; implementation has not started. The plan resolves runtime ownership, timing, cap enforcement, collision-safe slots, startup and broadcast integration, client reconciliation, exact initial lair content, and exact square map geometry. No application behavior has changed yet.

At implementation completion, update this section with the observed monster counts, respawn timing evidence, final map/render result, test commands, manual walkthrough, any deviations, and remaining gaps.

## Context and Orientation

Nahuin's authoritative Go server lives under `server`; the Pixi.js/TypeScript client lives under `client`. The server owns all real monsters. The client renders snapshots and sends target/combat commands but never decides when a server monster exists.

`server/internal/content/monster.go` contains the immutable stats for `slime` and `wolf`. “Immutable” here means the runtime treats those definitions as authored configuration; this plan does not change their battle values. `server/internal/world/state_monsters.go` defines `RuntimeMonster` and `CreateMonsterInZone`. Each runtime monster has an ID, zone, type, current and spawn positions, health, AI state, copied stats, collision radius, status effects, and transient attack/wander timestamps.

`server/internal/world/state.go` owns `State.Monsters` under one mutex. `server/internal/world/monster_movement.go` runs idle wandering, chase, and return-to-spawn movement. A monster's `SpawnPosition` is its individual return point; the lair must therefore create each of the five monsters at a distinct slot rather than a shared location center.

The three authoritative monster-death routes are ordinary auto attacks in `server/internal/combat/combat.go`, direct spells in `server/internal/combat/spell_combat.go`, and damage-over-time status effects in `server/internal/combat/monster_status_effects.go`. They already award XP, apply quest facts, create loot, set the monster dead, and notify clients. The lair must not duplicate or move those responsibilities.

`server/internal/transport/gameloop.go` ticks every 100 ms. It processes status effects, movement, monster attacks, and player auto attacks and broadcasts full `monster_state` rosters when monster state changes. Add lair reconciliation to this existing loop; do not create one goroutine or timer per monster. A “reconciliation” is one deterministic pass that compares each lair slot with `State.Monsters` and repairs only the slot lifecycle state.

`server/internal/world/world.go::InitializeZone1Monsters` is the old production spawn authority. It creates eleven fixed `zone_1` monsters and is called by three entry/transition branches in `server/internal/transport/websocket_handlers.go`. Delete that function and those calls when the default lairs become production-authoritative. Direct `CreateMonster`/`CreateMonsterInZone` helpers remain because combat/world tests and future runtime features need them.

`server/cmd/game-server/main.go` loads all three maps, installs them in `State`, and constructs `transport.Server`. `transport.NewServer` initializes canonical NPCs after maps are present. Initialize the default lairs in `main` after `NewServer` returns and before `StartGameLoop`; this order lets lair validation reject NPC overlap. A lair initialization failure must abort startup just like a content, map, or NPC initialization failure.

`server/internal/protocol/snapshots.go` converts runtime monsters to protocol snapshots without exposing their spawn positions or controller metadata. Keep that protocol stable. `client/src/game-new/monsters/MonsterController.ts` owns the server-synchronized monster views. `GameScene.localMonsterIds` identifies the one client-only Stage 1 tutorial dummy. Change complete-roster reconciliation narrowly so an absent server-owned monster is removed while an absent local tutorial monster is retained.

The current Stage 2 map exists in two byte-identical copies: `server/data/maps/rookguard_zone2.json` is authoritative for server movement and `client/public/maps/rookguard_zone2.json` is delivered to the browser. Every final edit must be applied to the server copy first and copied byte-for-byte to the client copy. `server/internal/world/map_test.go::TestRookGuardStageTwoMapMatchesClientCopy` enforces this.

The current Stage 2 start and NPC coordinates are:

    Stage 2 start                       (9,4)
    Gateway Crystal                    (9,6)
    Melee Weapons Instructor           (4,17)
    Ranged Weapons Instructor          (14,17)
    Crys                               (9,21)
    Essencial Skills Instructor        (4,24)
    Effective Combat Instructor        (14,24)

Do not change them in this plan. The final square adds the hunting space to the east.

## Target Lair Contract

Create `server/internal/world/monster_lairs.go`. A lair definition describes authored configuration; a runtime lair owns the derived slots and mutable respawn deadlines. Define these interfaces:

    type MonsterLairDefinition struct {
        LairID    string
        ZoneID    string
        Locations []MonsterRespawnLocationDefinition
    }

    type MonsterRespawnLocationDefinition struct {
        LocationID  string
        Populations []MonsterPopulationDefinition
    }

    type MonsterPopulationDefinition struct {
        MonsterType     string
        Maximum         int
        RespawnDelay    time.Duration
        SpawnPositions  []Position
    }

    type RuntimeMonsterLair struct {
        LairID    string
        ZoneID    string
        Locations []RuntimeMonsterRespawnLocation
    }

    type RuntimeMonsterRespawnLocation struct {
        LocationID string
        Slots      []RuntimeMonsterSpawnSlot
    }

    type RuntimeMonsterSpawnSlot struct {
        SlotID             string
        MonsterID          string
        MonsterType        string
        SpawnPosition      Position
        RespawnDelay       time.Duration
        RespawnAtUnix      int64
    }

`Maximum` must equal `len(SpawnPositions)`. The explicit equality is intentional: the maximum is represented by exactly that many durable slots, and no unused/cycled position can create an overlap. Keep source slice order when deriving slots so monster IDs and test output are deterministic.

Extend `RuntimeMonster` with server-only ownership metadata:

    LairID             string `json:"-"`
    RespawnLocationID  string `json:"-"`
    RespawnSlotID      string `json:"-"`

These fields must not appear in `MonsterSnapshot`, TypeScript types, or WebSocket JSON.

Generate stable slot and monster IDs from the authored identities and the one-based slot number:

    <lairID>/<locationID>/<monsterType>/<slotNumber>

Set both `RuntimeMonsterSpawnSlot.SlotID` and `RuntimeMonsterSpawnSlot.MonsterID` to that same stable string, and copy it to `RuntimeMonster.RespawnSlotID`. Validate that authored IDs are trimmed, nonempty, and do not contain `/`, so the generated identity is unambiguous. These IDs are in-memory runtime identity, not database identity.

Add these state operations:

    func (s *State) InitializeMonsterLairs(
        definitions []MonsterLairDefinition,
        now time.Time,
    ) error

    func (s *State) UpdateMonsterLairs(now time.Time) bool

    func (s *State) MonsterLairCopies() []RuntimeMonsterLair

`NewState` initializes a non-nil `MonsterLairs map[string]*RuntimeMonsterLair`. `MonsterLairCopies` returns lairs sorted by ID with detached location/slot slices so tests and future diagnostics cannot mutate authoritative state.

`InitializeMonsterLairs` performs complete validation and candidate construction before changing `State.MonsterLairs` or `State.Monsters`. Reject an empty definition list, duplicate/invalid lair IDs, missing zone maps, empty/duplicate location IDs within a lair, empty population lists, duplicate monster types within a location, unknown monster types, nonpositive maximums or delays, a maximum/position-count mismatch, non-finite coordinates, blocked spawn positions for radius `0.35`, duplicate or overlapping spawn positions across every new lair, overlap with a living player, live existing monster, or canonical NPC, generated ID collisions, and a second initialization over nonempty `State.MonsterLairs`.

Initialization may preserve explicitly pre-existing non-lair monsters if none of their IDs or bodies conflicts, but the production startup begins with an empty `State.Monsters`. Install all validated candidate lairs and initial full-health monsters in one locked commit. On any error, retain the exact prior lair and monster maps.

`UpdateMonsterLairs` locks the state once and examines slots in deterministic lair/location/slot order. Its behavior for one slot is:

1. If its stable monster exists and is alive, clear any stale respawn deadline and do nothing.
2. If its stable monster exists and is dead, delete it, clear that monster ID from every player's `SelectedTargetID`, set `RespawnAtUnix` to `now + RespawnDelay`, and report a changed roster.
3. If the monster is absent and no deadline exists, schedule `now + RespawnDelay`. This recovers safely from an unexpected removal without an immediate duplicate.
4. If a deadline exists but has not arrived, do nothing.
5. When the deadline arrives, require the exact spawn position to remain walkable and not overlap any living player, living monster, or NPC in the same zone. If blocked, set the next check to `now + 1 second`; do not report a roster change.
6. If clear, recreate the stable monster through `CreateMonsterInZone`, set its ownership fields, set `NextWanderUnix` to at least the current time plus the existing wander interval, clear `RespawnAtUnix`, and report a changed roster.

The controller never awards rewards, creates or deletes loot, modifies quests, changes monster stats, heals an existing live monster, moves a monster, or writes persistence. If `CreateMonsterInZone` could fail after initialization validation, retain the slot and use the same one-second retry rather than dropping it.

Extend `State.MonsterZoneIDs` to return the sorted union of zones containing live monsters and zones owned by runtime lairs. This guarantees that a lair roster can broadcast empty. Preserve its existing defensive locking.

## Initial Lair Content

Add one fresh-definition function in `server/internal/world/monster_lairs.go`:

    func DefaultRookGuardMonsterLairs() []MonsterLairDefinition

Each call returns detached slices. It returns exactly two definitions, both in `ZoneRookGuard2`.

The slime lair ID is `rookguard_slime_lair`. It has three locations:

    slime_southwest, centered on (27,6)
    slime_southeast, centered on (35,6)
    slime_north,     centered on (31,14)

The wolf lair ID is `rookguard_wolf_lair`. It has three locations:

    wolf_southwest, centered on (27,27)
    wolf_southeast, centered on (35,27)
    wolf_north,     centered on (31,35)

Every location contains one population group for its lair's type, with `Maximum=5` and `RespawnDelay=10*time.Second`. For center `(x,y)`, author the five positions in this exact order:

    (x,y)
    (x-1,y)
    (x+1,y)
    (x,y-1)
    (x,y+1)

Thus each initial lair contains fifteen slots and the full Stage 2 population is thirty. The nearest two slots are one tile apart, greater than the two-monster collision diameter `0.70`.

## Target Map Contract

The final `rookguard_zone2` declaration is:

    width=41
    height=41
    originX=0
    originY=0
    serialized cells=1681
    stone=475
    dirt=316
    grass=890
    walkable=1206
    reachable from (9,4)=1206

Every coordinate `x=0..40,y=0..40` is serialized exactly once in ascending `y`, then ascending `x`; there are no missing cells. Every `stone` cell is blocked. Every `dirt` and `grass` cell is walkable. No sand or water appears in Stage 2.

Build the square deterministically in this order:

1. Fill every `41×41` coordinate with walkable grass, except the complete outer perimeter `x=0`, `x=40`, `y=0`, and `y=40`, which is blocked stone.
2. Overlay all 445 existing Stage 2 cells unchanged. This preserves the chamber, village, huts, road, plaza, and NPC terrain.
3. Fill `x=1..2` and `x=16..17` for `y=1..11` with blocked stone. These coordinates were previously omitted/blocked; the fill avoids unreachable grass pockets beside the chamber.
4. Open the village's east boundary at `(17,20)` and `(17,21)` as walkable dirt. Continue a two-tile dirt road through `x=17..29,y=20..21`.
5. Widen that road to a three-tile dirt corridor at `x=29..39,y=19..21`.
6. Create the slime enclosure rectangle `x=22..39,y=1..18`. Its complete perimeter is blocked stone; its interior is walkable grass; its north-wall gate `(30,18)`, `(31,18)`, and `(32,18)` is walkable dirt.
7. Create the wolf enclosure rectangle `x=22..39,y=22..39`. Its complete perimeter is blocked stone; its interior is walkable grass; its south-wall gate `(30,22)`, `(31,22)`, and `(32,22)` is walkable dirt.
8. Mark all thirty authored spawn positions from `Initial Lair Content` as walkable dirt. They form six visible five-cell crosses inside the grass enclosures.

The complete human-readable blueprint is below. `#` is blocked stone, `.` is walkable dirt, and `,` is walkable grass. World `y` increases upward, so JSON is written in the reverse row order from this diagram.

    40 #########################################
    39 #,,,,,,,,,,,,,,,,,,,,,###################
    38 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    37 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    36 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,.,,,,,,,##
    35 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,...,,,,,,##
    34 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,.,,,,,,,##
    33 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    32 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    31 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    30 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    29 #,,,,,,,,,,,,,,,,,,,,,#,,,,,,,,,,,,,,,,##
    28 ##################,,,,#,,,,.,,,,,,,.,,,##
    27 ##,,,,,,...,,,,,,#,,,,#,,,...,,,,,...,,##
    26 #######,...,######,,,,#,,,,.,,,,,,,.,,,##
    25 ###...#,...,#...##,,,,#,,,,,,,,,,,,,,,,##
    24 ###.............##,,,,#,,,,,,,,,,,,,,,,##
    23 ###...#.....#...##,,,,#,,,,,,,,,,,,,,,,##
    22 #######.....######,,,,########...########
    21 ##,,,,,.....,,,,,.......................#
    20 ##,,,,,.....,,,,,.......................#
    19 #######.....######,,,,,,,,,,,...........#
    18 ###...#,...,#...##,,,,########...########
    17 ###.............##,,,,#,,,,,,,,,,,,,,,,##
    16 ###...#,...,#...##,,,,#,,,,,,,,,,,,,,,,##
    15 #######,...,######,,,,#,,,,,,,,.,,,,,,,##
    14 ##,,,,,,...,,,,,,#,,,,#,,,,,,,...,,,,,,##
    13 ##,,,,,,...,,,,,,#,,,,#,,,,,,,,.,,,,,,,##
    12 ########...#######,,,,#,,,,,,,,,,,,,,,,##
    11 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    10 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    09 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    08 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    07 ####...........###,,,,#,,,,.,,,,,,,.,,,##
    06 ####...........###,,,,#,,,...,,,,,...,,##
    05 ####...........###,,,,#,,,,.,,,,,,,.,,,##
    04 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    03 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    02 ####...........###,,,,#,,,,,,,,,,,,,,,,##
    01 ####...........###,,,,###################
    00 #########################################
       01234567890123456789012345678901234567890

Do not move the instructors or add lair signs, labels, building sprites, roofs, new terrain textures, map layers, map objects, or client-only spawn data.

## Plan of Work

### Milestone 1: Build the generic lair controller and prove its invariants

Add the lair definitions, runtime types, default state map, copy accessor, validation, atomic initialization, and tick reconciliation described in `Target Lair Contract`. Extend `RuntimeMonster` only with the three server-only ownership fields. Keep `CreateMonster` and `CreateMonsterInZone` signatures stable.

Create `server/internal/world/monster_lairs_test.go`. Use small synthetic gameplay maps and test definitions rather than the production map for generic boundary tests. Prove successful initialization creates the exact slot and monster count, ownership fields, stable IDs, full health, idle state, and individual spawn positions. Prove the copy accessor is deterministic and deeply detached at every slice level.

Add table-driven invalid-definition cases for every validation rule: missing maps, duplicate identities, unknown types, invalid delays/counts, position-count mismatch, NaN/infinite/blocked positions, duplicate/overlapping points, NPC/existing-monster overlap, generated ID collision, and repeated initialization. For representative failures, seed existing lairs/monsters and assert byte-for-byte or deep-equal state remains unchanged.

Use explicit `time.Time` values to test lifecycle behavior without sleeping. Kill one slot, tick at `T0`, and require immediate corpse removal plus a deadline at `T0+10s`. Tick before the deadline and require four live monsters in that location. Tick exactly at the deadline and require the same stable ID to return once at full health with clean effects/timestamps and the original spawn position. Repeated due ticks must remain at five, not create duplicates.

Test two independently killed slots with different observation times and prove each uses its own deadline. Put a player, a living monster, and an NPC on a due spawn point in separate cases; require one-second retry deadlines and no overlap. Move the blocker away, tick at the retry time, and require the spawn. Prove controller cleanup clears every player's selection of the dead stable ID while leaving unrelated selections untouched.

Extend `MonsterZoneIDs` tests so a lair zone is returned even when all its monsters are absent, and require deterministic sorted zone output.

At the end of the milestone, the focused world suite passes and no production lair is active yet. This is a safe stopping point because existing WebSocket entry continues using the old fixed monsters until Milestone 2.

### Milestone 2: Activate the two Stage 2 lairs and synchronize lifecycle changes

Add `DefaultRookGuardMonsterLairs` with the exact two-lair/six-location/thirty-slot contract. Tests must assert fresh definitions, exact IDs/order/zone/type/delay/positions, fifteen slots per lair, five per location, valid monster types, no overlap, and stable generated identities.

In `server/cmd/game-server/main.go`, keep current map and server construction, then call:

    if err := state.InitializeMonsterLairs(
        world.DefaultRookGuardMonsterLairs(),
        time.Now(),
    ); err != nil {
        log.Fatalf("failed to initialize monster lairs: %v", err)
    }

Place this after `transport.NewServer(state, registry)` initializes NPCs and before `StartGameLoop`. Do not hide this failure behind a log-and-continue path.

Delete `server/internal/world/world.go::InitializeZone1Monsters`; if the file becomes empty, delete the file. Remove all three calls from `server/internal/transport/websocket_handlers.go`. Entering or re-entering a world no longer changes the global monster population. Direct test monster construction stays available.

In `server/internal/transport/gameloop.go`, call `State.UpdateMonsterLairs(now)` once per existing 100 ms iteration after status-effect damage and its spell-result messages are resolved and before monster movement. The existing status-effect loot/level outcome notification loop may retain its current relative position. Include the lair boolean in the condition that broadcasts full monster state. Because `MonsterZoneIDs` now includes lair-owned zones, removal of the final live monster still emits the affected zone's empty roster. Keep one ticker; do not add goroutines, channels, callbacks, or `time.After` values per slot.

Add focused game-loop or state/protocol integration coverage that proves a lair removal causes a roster without the dead ID and a due respawn causes a roster with the live stable ID. Existing attack/spell/status-effect tests remain authoritative for XP, quest facts, loot, and death; add only the narrow integration necessary to prove all three dead states are discoverable by the controller.

Change `client/src/game-new/monsters/MonsterController.ts::applySnapshots` to treat its input as the complete server roster. Build the set of live incoming IDs, remove existing monster views absent from that set unless the ID is in a supplied preserve set, then apply dead/update/create behavior. Pass `GameScene.localMonsterIds` as the preserve set from `GameScene.applyMonsterState`. The existing `GameClient` call to `TargetController.syncWithScene` after `monster_state` clears a selection whose view disappeared.

Add `client/src/game-new/monsters/MonsterController.test.ts` or an equivalent focused test. Prove an omitted server monster is destroyed and removed, an incoming live monster is created, an existing live monster is updated, a dead snapshot is removed, and an omitted preserved local monster remains. Do not add lair fields to shared TypeScript types.

At the end of this milestone, production startup creates thirty Stage 2 monsters exactly once, WebSocket entry does not create monsters, lair ticks remove and restore stable slots, and clients reconcile full rosters without deleting the local Stage 1 dummy.

### Milestone 3: Expand the map and update the active documentation

Generate `server/data/maps/rookguard_zone2.json` from the exact ordered rules in `Target Map Contract`. Use a coordinate-keyed temporary representation so a coordinate cannot be emitted twice. Sort the final list ascending by `y`, then `x`; format with two-space indentation and one trailing newline. Copy the complete file byte-for-byte to `client/public/maps/rookguard_zone2.json`.

Update `server/internal/world/map_test.go`. Retain the byte-identity test. Replace the obsolete `19×29`/445-cell/count expectations with a square-map test that proves exact metadata, every one of the 1,681 coordinates, sorted order, legal tile IDs/walkability, exact counts, the outer perimeter, preserved chamber/village/huts, the two-cell village opening, east road/corridor, both enclosure rectangles, both three-cell gates, and all six dirt spawn crosses.

Use a four-direction flood fill from `(9,4)` and require all 1,206 walkable cells to be reachable. For every reachable cell center, require `GameplayMap.IsWalkablePosition(center,0.35)`. Require every initial monster slot and existing NPC/start position to be walkable for its body radius and pairwise non-overlapping at initialization. Check representative enclosure/outer/hut walls are not walkable.

Add a production-lair integration test using the real map and initialized canonical NPCs. Initialize the default lairs and assert exactly thirty monsters, two lairs, six locations, five monsters per location, fifteen per type, no body overlap, and every monster's spawn point accepted by the real map. This test ties authored runtime placement to the delivered geometry.

Update `docs/development.md` so the instructor walkthrough no longer says Stage 2 has no monsters. Direct players east from Crys through the new village opening, state that the slime and wolf hunting grounds support the seven combat lessons, and retain the existing Running instructions. Update `docs/architecture.md` runtime state, startup flow, monster-state, and game-loop descriptions to include server-owned lairs, stable spawn slots, ten-second death reconciliation, full client roster behavior, and thirty Stage 2 monsters. Update `README.md` only if its current feature summary would otherwise still describe spawn without respawn.

Do not edit historical completed ExecPlans. Do not add a Supabase migration or persist lairs, monsters, timers, or loot; they are process-owned runtime state and restart at full population.

At the end of this milestone, both map copies match, all exact geometry and placement tests pass, active documentation describes the new reality, and the existing chamber/village NPC behavior remains coordinate-compatible.

### Milestone 4: Verify the complete player-visible behavior

Run every automated command in `Concrete Steps`. Start the real server and client. Use an authenticated character in Stage 2 on desktop and a narrow/mobile viewport.

Confirm the original chamber, north opening, instructor huts, NPC coordinates, and dialogue remain usable. From the village center, follow the new dirt road east. Confirm the map is visibly square, does not expose missing-cell voids, and the camera follows through the new bounds without inverted input or clipping.

Enter the slime enclosure through only its north gate and the wolf enclosure through only its south gate. Confirm the enclosing stone walls block both client-predicted and server-authoritative movement. Confirm the three dirt crosses in each enclosure are visible and initially host five monsters each, for fifteen green slimes and fifteen gray wolves.

Kill one wolf. Confirm all connected clients remove the same stable monster, its loot and combat/quest rewards behave normally, the location remains at four live wolves for approximately ten seconds, and exactly one full-health wolf returns at the same spawn point. Stand on a cleared spawn point during a controlled retry if practical and confirm no monster overlaps the player; move away and confirm it subsequently returns. Automated tests remain the exact timing authority because manual observation includes the 100 ms detection interval and network/render latency.

Accept or use representative weapon/defense instructor lessons and confirm Stage 2 combat now advances their existing requirement counters. Save-and-leave, reconnect, and confirm character progress persists while the process-owned lairs restart/continue independently and are not written into the character snapshot.

Update this plan's living sections with timestamps, command transcripts, manual observations, deviations, and the final retrospective. The final diff should remain limited to this plan, monster-lair/world/runtime integration, game-loop/entry/client roster code and tests, the two synchronized maps, and active documentation.

## Concrete Steps

Run commands from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command changes directory.

Before editing:

    git status --short
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    rg -n "InitializeZone1Monsters|CreateMonsterInZone|MonsterZoneIDs|applySnapshots|MonsterStateDead" server client/src

After Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/world/state.go internal/world/state_monsters.go internal/world/monster_lairs.go internal/world/monster_lairs_test.go
    go test ./internal/world -run 'MonsterLair|MonsterZone'

Expected result: the focused tests report `ok`; existing production entry behavior is still unchanged at this checkpoint.

After Milestone 2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w cmd/game-server/main.go internal/world/state.go internal/world/state_monsters.go internal/world/monster_lairs.go internal/world/monster_lairs_test.go internal/transport/gameloop.go internal/transport/websocket_handlers.go
    go test ./internal/world ./internal/combat ./internal/protocol ./internal/transport

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Expected result: server packages report `ok`; the client test count includes the new MonsterController coverage; TypeScript exits silently with status zero.

Audit the single production spawn authority:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n "InitializeZone1Monsters|monster_1|monster_11" server
    rg -n "DefaultRookGuardMonsterLairs|InitializeMonsterLairs|UpdateMonsterLairs" server

The first search must return no production match. The second must show the default definition, startup initialization, game-loop reconciliation, and tests.

After generating the map:

    jq '{zoneId,width,height,originX,originY,tileCount:(.tiles|length),counts:(.tiles|group_by(.tileId)|map({tileId:.[0].tileId,count:length}))}' server/data/maps/rookguard_zone2.json
    jq '[.tiles[] | "\(.x),\(.y)"] | length == (unique | length)' server/data/maps/rookguard_zone2.json
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

Expected metadata is `rookguard_zone2`, `41×41`, origin zero, 1,681 tiles, and counts `grass=890`, `dirt=316`, `stone=475`. The uniqueness command prints `true`; comparison exits zero.

Run the focused real-map integration:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./internal/world -run 'RookGuardStageTwoMap|DefaultRookGuardMonsterLairs|CanonicalRookGuardMonsterLairs'

Run final server gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -l cmd internal
    go vet ./...
    go test ./...
    go test -race ./internal/world ./internal/combat ./internal/transport

`gofmt -l` and `go vet` must print nothing. Every test package must report `ok`. In a restricted workspace, prefix Go commands with `GOCACHE=/tmp/nahuin-go-cache`.

Run final client gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

All tests must pass, TypeScript must report no errors, and the production build must complete. The existing Vite large-chunk warning is not a failure.

Run repository hygiene:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    git diff --check
    git status --short
    git diff --stat

For the manual walkthrough, start the server from the directory containing its relative map paths:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

In a second terminal:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Open `http://localhost:5173`, use the existing authenticated character flow, enter Stage 2, and perform the Milestone 4 walkthrough. Do not expose `SUPABASE_SERVICE_ROLE_KEY` to the browser.

## Validation and Acceptance

The implementation is accepted only when all of the following observable behavior holds.

Server startup with the real maps and canonical NPCs creates exactly two runtime lairs in `rookguard_zone2`, three locations per lair, five slots per location, fifteen slimes, fifteen wolves, and no production `zone_1` monsters. Re-entering, reconnecting, or transitioning zones does not add monsters or reset timers.

Every initial monster has a unique stable ID, valid content type, full health, idle state, lair/location/slot ownership, distinct walkable spawn/return position, and no overlap with another monster or NPC. No lair location ever has more than five live monsters of its configured type.

After a lair monster dies through an ordinary hit, direct spell, or status effect, existing XP, quest, skill, and loot outcomes remain unchanged. On the next lair tick the dead runtime monster is removed, all stale player selection of that ID is cleared, and its independent ten-second deadline starts. No replacement appears before the deadline.

At the deadline, one full-health monster with the same stable ID returns at the same spawn point if clear. Repeated or delayed ticks cannot create more than one. An occupied point never creates an overlapping monster; the controller retries once per second and eventually restores the slot when clear.

Every lair roster mutation causes a full `monster_state` broadcast to the lair zone, including an empty roster. The client removes server monsters omitted from that full roster, creates a due respawn, updates existing monsters, clears a selected target whose view disappeared, and preserves client-only Stage 1 tutorial monsters.

The server and client Stage 2 map files are byte-identical complete `41×41` squares with exactly 1,681 cells and the documented terrain counts. Automated geometry rejects a missing/duplicate/unsorted coordinate, wrong boundary, altered road/gate/enclosure/spawn cross, unreachable walkable cell, invalid body placement, or client/server divergence.

The existing start, Crystal, Crys, and instructor coordinates remain unchanged and usable. The player can walk from the chamber through the village to both eastern enclosures, enter only through their intended gates, see the expected populations, fight and loot normally, and return to every NPC. No new asset, map layer, protocol field, persistence table, or database migration is required.

All final Go formatting/vet/test/race gates, client test/type/build gates, map comparison, and `git diff --check` pass. The desktop and narrow-viewport walkthrough confirms the square map, camera, walls, populations, death, respawn, and instructor combat progress.

## Idempotence and Recovery

Map generation is deterministic. Always generate the server file first from a coordinate-keyed structure, validate exact counts and geometry, then copy it to the client. If either copy diverges, repair the authoritative server geometry and copy it again; do not merge two hand-edited JSON lists.

Lair initialization is one-shot and atomic. A failed call changes neither lairs nor monsters and can be retried after fixing its definitions/maps/NPC placement. A second successful initialization attempt returns a clear error rather than resetting live health or respawn timers. Production calls it once before the game loop.

Lair updates are naturally repeatable. Stable slots and IDs make extra ticks harmless, a nonzero deadline is not reset before it expires, and a due occupied slot moves to one explicit retry deadline. Never recover a population bug by clearing all `State.Monsters`, resetting the process, or generating random IDs.

Milestone 1 is a safe stop because no production spawn path changes. During Milestone 2, remove the old Zone 1 entry calls only in the same checkpoint that installs startup lairs. If startup activation fails, fix the lair definitions or real map; do not restore both production authorities.

Milestone 3 preserves all former valid Stage 2 positions. No coordinate or database migration is needed. If a formerly valid chamber/village character position becomes blocked, the target map violates this plan; correct the map rather than teleporting or rewriting stored characters.

No destructive database command belongs in this work. Do not run `supabase db reset`. Lairs, slots, monsters, and timers are intentionally lost on process restart and reconstructed at full population.

Preserve unrelated working-tree changes and never use destructive Git recovery. Temporary map-generation or WebSocket-observation helpers may live under `/tmp` and must not remain in the repository diff.

## Artifacts and Notes

The pre-edit baseline was:

    go test ./...
    all server packages pass

    Test Files  8 passed (8)
    Tests       20 passed (20)
    pnpm exec tsc --noEmit
    exit 0

The in-memory target map prototype produced:

    width=41 height=41 serialized=1681
    stone=475 dirt=316 grass=890
    walkable=1206 reachable_from_9_4=1206 unreachable=0

The six spawn centers and five-slot cross rule produce these thirty exact points:

    slime_southwest: (27,6) (26,6) (28,6) (27,5) (27,7)
    slime_southeast: (35,6) (34,6) (36,6) (35,5) (35,7)
    slime_north:     (31,14) (30,14) (32,14) (31,13) (31,15)

    wolf_southwest:  (27,27) (26,27) (28,27) (27,26) (27,28)
    wolf_southeast:  (35,27) (34,27) (36,27) (35,26) (35,28)
    wolf_north:      (31,35) (30,35) (32,35) (31,34) (31,36)

Replace or supplement this baseline/prototype evidence with implementation transcripts in `Progress` and `Outcomes & Retrospective`. Do not add screenshots or generated build output to the repository; screenshots for visual review may remain outside the working tree.

## Interfaces and Dependencies

Use only the Go standard library plus the project's current code. `time.Duration`, `time.Time`, `math.IsNaN`, `math.IsInf`, `fmt`, and `sort` are sufficient for the controller and validation. Do not add a scheduling, ECS, map-editor, or random-ID dependency.

The public runtime entry points at completion are:

    func DefaultRookGuardMonsterLairs() []MonsterLairDefinition

    func (s *State) InitializeMonsterLairs(
        definitions []MonsterLairDefinition,
        now time.Time,
    ) error

    func (s *State) UpdateMonsterLairs(now time.Time) bool

    func (s *State) MonsterLairCopies() []RuntimeMonsterLair

Keep these existing interfaces stable:

    func CreateMonster(monsterID string, monsterType string, position Position) *RuntimeMonster

    func CreateMonsterInZone(
        zoneID string,
        monsterID string,
        monsterType string,
        position Position,
    ) *RuntimeMonster

    func (s *State) UpdateMonsterMovement(deltaSeconds float64) bool

    func BuildMonsterStateMessage(monsters []world.RuntimeMonster) MonsterStateMessage

`MonsterSnapshot` and the TypeScript `MonsterSnapshot` remain unchanged. No `LairID`, location, slot, maximum, or timer is serialized.

The client method gains only an internal preserve argument, for example:

    applySnapshots(
        snapshots: MonsterSnapshot[],
        preservedMonsterIds: ReadonlySet<string> = new Set()
    ): void

`GameScene.applyMonsterState` passes `this.localMonsterIds`. All other controllers continue consuming `GameScene`'s reconciled monster map.

Plan revision note (2026-07-24 04:15Z): Created the initial implementation-ready plan for two Stage 2 runtime monster lairs, six five-slot respawn locations, independent ten-second timers, stable IDs, blocked-spawn retry, full-roster client reconciliation, retirement of the legacy Zone 1 spawn list, and an exact synchronized `41×41` square map. No application code was changed.

Plan revision note (2026-07-24 04:19Z): Made the slot/monster ID equality prescriptive, clarified the lair tick's exact position relative to status-effect processing, and required initialization to reject overlap with already connected living players. These refinements remove implementation ambiguity without changing feature scope.
