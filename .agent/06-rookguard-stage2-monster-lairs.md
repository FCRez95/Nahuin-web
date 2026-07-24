# Create runtime monster lairs in an expanded RookGuard Stage 2

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root.

This work follows the completed `.agent/04-rookguard-stage2-instructor-village.md` and `.agent/05-content-source-composition-refactor.md` ExecPlans. Those plans created the current `19×29` Stage 2 chamber and instructor village, placed the Gateway Crystal, Crys, and four instructors, and organized authored NPC/quest content. This document restates every part of that result needed for monster lairs; an implementer should not need the earlier design conversation.

## Purpose / Big Picture

After this work, RookGuard Stage 2 contains two persistent hunting grounds managed by runtime monster lairs. A lair is a server-side controller that owns a bounded set of monster spawn slots. It creates the initial population, notices when one of its monsters dies, removes the dead runtime body, starts that slot's respawn timer, and restores one fresh monster at the authored point as soon as the timer expires, regardless of runtime occupancy.

The first lair controls slimes and the second controls wolves. Each lair has exactly three named respawn locations. Each location contains five non-overlapping spawn slots for its lair's monster type, so the initial and maximum population is fifteen slimes plus fifteen wolves. A killed monster leaves its location below the cap for ten seconds and then returns with full health at its original slot. Repeated ticks or multiple players cannot make a location exceed five lair-owned live monsters.

The Stage 2 map becomes a complete, open `41×41` square. The Crystal chamber retains its `13×13` proportions but shifts three tiles west so its left and bottom walls coincide with the outer zone wall; the Crystal remains centered inside it. The slime hunting area sits almost at the northern boundary, the wolf hunting area almost at the eastern boundary, and the instructor village occupies the northeast. The chamber and village retain their connected two-tile dirt-road trunk, while each lair is reached through a one-tile dirt branch. The only blocked stone walls are the outer map boundary, the Crystal chamber, and the four instructor huts. The client does not render a separate “lair” entity; players see each lair through its open terrain, dirt spawn markings, and server-synchronized monster population.

A player can observe the finished behavior by entering `rookguard_zone2`, following the road north into the slime area, east into the wolf area, and northeast to the relocated village, seeing fifteen monsters of the expected type in each lair, killing a wolf, and watching it disappear and return after ten seconds without a page reload. Monsters may be lured out of their authored lair areas under the existing chase behavior. Combat instructor lessons that previously depended only on deterministic tests can now progress naturally in Stage 2. The eleven legacy `zone_1` monsters are retired; legacy Zone 1 and `/dev/player` intentionally remain monster-free until that test zone is rebuilt in a later plan.

## Progress

- [x] (2026-07-24 04:15Z) Read `AGENTS.md`, `.agent/PLANS.MD`, the current Stage 2 map and instructor-village plan, the current monster definitions/runtime/AI/combat/death/loot/game-loop/snapshot/client rendering paths, and the active architecture/development documentation.
- [x] (2026-07-24 04:15Z) Verified the clean baseline: `go test ./...`, all 20 client tests, and TypeScript checking pass; `git status --short` is empty.
- [x] (2026-07-24 04:15Z) Prototyped the original square map transformation in memory; this walled eastern-enclosure layout was later superseded by the approved open north/east lair arrangement.
- [x] (2026-07-24 04:15Z) Created this implementation-ready ExecPlan. No application code, tests, map data, product documentation, dependencies, or database files were changed.
- [x] (2026-07-24 16:46Z) Incorporated the approved design remarks and prototyped the then-current exact geometry: 1,681 serialized cells, 240 blocked stone cells, 339 walkable dirt cells, 1,102 walkable grass cells, and all 1,441 walkable cells reachable from the shifted Stage 2 start. Milestone 5 later superseded the lair placement and terrain counts.
- [x] (2026-07-24 18:41Z) Incorporated the independent plan review and final user decisions: removed player relocation, made map delivery precede activation, accepted a temporarily monster-free legacy Zone 1, made timer units and broadcast-zone discovery exact, and narrowed the manual walkthrough to one client.
- [x] (2026-07-24 18:52Z) Made invalid-character handling exclusively user-owned outside this ExecPlan and prohibited coding agents from inspecting or mutating character records.
- [x] (2026-07-24 19:00Z) Milestone 1: added and validated the generic runtime lair/slot controller with deterministic tests. `go test ./internal/world -run 'MonsterLair|MonsterZone' -count=1` passes.
- [x] (2026-07-24 19:05Z) Milestone 2: generated the synchronized `41×41` map, relocated the Stage 2 start/NPCs, authored the default lairs, and proved the inactive definitions against the real map. The focused world/protocol/transport tests pass.
- [x] (2026-07-24 19:10Z) Milestone 3: activated the two Stage 2 lairs at startup, retired the legacy Zone 1 spawn list, and integrated population changes with the game loop and complete client roster reconciliation. Focused Go suites, 23 client tests, and TypeScript checking pass.
- [x] (2026-07-24 19:34Z) Milestone 4: the user completed the authenticated gameplay walkthrough and confirmed that the original implementation works perfectly.
- [x] (2026-07-24 19:44Z) Milestone 5 follow-up: moved the three slime centers near the north boundary and the three wolf centers near the east boundary, preserved the two-tile village trunk, regenerated both maps with one-tile lair branches, updated active documentation, passed focused geometry/race plus all client/map gates, and visually verified all three regions through the real client renderer. The current full Go sweep is independently red because the preserved user edit `slime.MaxHP: 4000→10` exhausts the target before the sixth scripted combat-progression hit; every non-combat package passes.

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

- Observation: Shifting the chamber west necessarily changes some formerly valid Stage 2 terrain into the chamber's new right/north walls.
  Evidence: the current chamber spans `x=3..15,y=0..12`; the revised chamber spans `x=0..12,y=0..12`. Formerly walkable cells along `x=12,y=1..11` and the old north entrance can become blocked. Existing characters are disposable at this stage, so this plan deliberately leaves every saved character record untouched. Only the user may handle an invalid character outside this ExecPlan.

- Observation: The existing collision model explicitly lets already-overlapping bodies move apart.
  Evidence: player/monster, monster/monster, and monster/NPC collision helpers compare current and next distance and accept a step that does not worsen an existing overlap. A due respawn therefore does not need to wait for an unoccupied slot; a temporary overlap can recover through the same rule.

- Observation: Server-side population reconciliation is not client/server reconciliation and does not perform a nested scan.
  Evidence: every slot has one stable monster ID, and `State.Monsters[slot.MonsterID]` is one average constant-time map lookup. Thirty slots at ten game-loop ticks per second produce only 300 lookups per second; the separate `monster_state` roster broadcast remains responsible for clients.

- Observation: Open lairs let a nearby player lead a monster beyond its authored spawn area.
  Evidence: current chase logic measures the monster's distance to the nearest player, not its distance from `SpawnPosition`. The monster returns after it loses a qualifying target, but this plan deliberately adds no lair boundary or home-distance leash.

- Observation: Lair placement and population control are independent of monster balance.
  Evidence: default lairs resolve the authored stats in `server/internal/content/monster.go` dynamically. The working tree contains an unrelated user edit to the slime's `MaxHP`; this follow-up preserves and excludes that edit rather than mixing it into the map change.

- Observation: One transport range test encoded the old Gateway Crystal coordinate indirectly and became an in-range point after the westward chamber shift.
  Evidence: the first integrated transport run accepted the former `(2.99,6)` “out of range” case because the Crystal moved from `(9,6)` to `(6,6)`. The test now uses `(12.01,6)`, just beyond the unchanged six-tile interaction distance, and the full focused transport suite passes.

- Observation: The isolated revised server can prove startup but cannot perform the authenticated character walkthrough in the current shell environment.
  Evidence: startup succeeded on `127.0.0.1:18080`, then logged that Supabase character loading/authorization and service-role saving were disabled because their environment variables were absent. The visual smoke therefore used the real client `GameScene`, generated map, renderers, and roster reconciliation with a temporary in-memory snapshot, then removed that helper without leaving a repository diff. No character record was inspected or changed.

- Observation: The repeated-initialization test compared two unsorted `MonsterCopies` slices derived from a Go map and could fail without a state mutation.
  Evidence: `go test ./internal/world -run TestInitializeMonsterLairsRejectsRepeatedInitialization -count=20` reproduced the false failure. Comparing cloned monster maps preserves the intended atomicity assertion; the corrected test passes twenty consecutive runs.

- Observation: The current unrelated slime-health working-tree edit makes the full combat suite fail independently of lair geometry.
  Evidence: with `slime.MaxHP` changed from `4000` to `10`, the four weapon-lesson subtests reach a dead target at scripted action 6 and return no damaging outcome. The focused world suite, all non-combat Go packages, all client gates, and map validation pass without touching that user edit.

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

- Decision: Recreate a due monster immediately at its authored slot even when a living player, monster, or NPC currently occupies that coordinate.
  Rationale: Initial slots remain distinct and map-valid, while the existing endpoint collision model already lets overlapping bodies move apart. Immediate recreation keeps the ten-second rule exact and avoids a second retry timer. A player camping a spawn may briefly overlap or be attacked by the returning monster; that is accepted behavior.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Keep lairs server-only and retain the existing `world_snapshot` and `monster_state` protocol shapes.
  Rationale: The client needs live monster identity, type, position, health, and state, all of which it already receives. Lair IDs, slot timers, and maximums are runtime control data, not yet player UI.
  Date/Author: 2026-07-24 / Codex

- Decision: Make client `monster_state` handling reconcile the complete server roster while explicitly preserving client-only tutorial monster IDs.
  Rationale: The message already represents a full zone roster. Correct omission handling makes corpse cleanup and any future authoritative despawn robust without breaking the Stage 1 Crystal Dummy.
  Date/Author: 2026-07-24 / Codex

- Decision: Expand Stage 2 to a complete open `41×41` square, shift the complete `13×13` Crystal chamber three tiles west, and keep the Crystal centered at `(6,6)`.
  Rationale: The chamber's left/bottom walls then coincide with the outer zone wall at `x=0`/`y=0`, while its proportions, centered Crystal, and relative start position remain intact.
  Date/Author: 2026-07-24 / User and Codex

- Decision (superseded by the Milestone 5 follow-up): Put the open slime lair directly north of the chamber, the open wolf lair directly east, and the relocated instructor village in the northeast, joined by a two-tile dirt-road network.
  Rationale: This established the original legible southwest-to-northeast progression without enclosing hunting areas or the village. The user later requested that both hunting grounds move farther away and that only their branches become one tile wide.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Allow monsters to be lured outside their authored lair areas under the existing chase/return AI.
  Rationale: The approved map is intentionally open. Adding an invisible lair boundary or spawn-distance leash would be a separate monster-AI rule, not population control, and is outside this plan.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Retain one server-side stable-ID lookup per lair slot during the existing game-loop tick.
  Rationale: This is authoritative population reconciliation, not client synchronization. It is trivial at thirty slots and avoids a second `Occupied` truth or callbacks from all three death paths. Client reconciliation remains the separate application of full `monster_state` rosters.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Do not inspect or relocate loaded characters when the Stage 2 map changes.
  Rationale: Current characters are disposable. Adding entry-time recovery, persistence writes, or coordinate migration would expand this feature for temporary data. A saved character may therefore load on newly blocked terrain. Coding agents must not inspect, query, modify, relocate, delete, or recreate character records; the user alone handles any invalid character manually outside this work.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Deliver and validate the revised map, relocated NPCs, and default lair definitions before production startup activates those lairs.
  Rationale: Default lair initialization validates every spawn against the installed map and canonical NPCs. The former milestone order would have made startup fail because eastern wolf points lie outside the current `19×29` map and an old instructor position conflicts with a new slime slot.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Remove the eleven legacy `zone_1` monsters without replacing them in this plan.
  Rationale: Zone 1 will later be rebuilt as a public test zone. It is acceptable for legacy Zone 1 and `/dev/player` to be monster-free in the interim, and creating another lair or preserving a second production spawner would expand the current scope.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Supersede the original near-chamber lair placement with slime centers `(3,34)`, `(10,34)`, `(6,38)` and wolf centers `(34,4)`, `(38,4)`, `(36,9)`.
  Rationale: The user verified the original implementation and then requested more travel and separation from the Crystal chamber. The outermost cross slots now reach `y=39` and `x=39`, one walkable cell inside the blocked boundary.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Preserve the chamber-to-village two-tile road exactly, but replace the lair branches with one-tile paths.
  Rationale: The village route should retain its established visual weight while the hunting paths read as narrower side routes. The slime branch is `x=6,y=14..38`; the wolf branch is the one-tile L-shape `x=30..36,y=13` plus `x=36,y=4..13`.
  Date/Author: 2026-07-24 / User and Codex

- Decision: Give initial lair monsters, as well as respawned monsters, their first wander deadline at the current time plus the existing three-second wander interval.
  Rationale: This uses the runtime's existing Unix-millisecond convention, keeps fresh monsters visibly at their authored crosses briefly, and avoids making process startup depend on the wall clock inside the movement pass. It does not change later random wandering or chase behavior.
  Date/Author: 2026-07-24 / Codex

## Outcomes & Retrospective

The original implementation and the follow-up relocation are complete. The user confirmed that the original authenticated gameplay works perfectly. Runtime behavior remains unchanged; the slime centers are now `(3,34)`, `(10,34)`, `(6,38)`, the wolf centers are `(34,4)`, `(38,4)`, `(36,9)`, the village trunk retains its established two-tile footprint, and only the lair branches are one tile wide. The Stage 2 server/client map remains a byte-identical complete `41×41` square with 1,441 reachable walkable cells.

The original final verification produced clean Go formatting and vet output, all server packages passing, race-clean world/combat/transport suites, 23 passing client tests, clean TypeScript, a successful Vite production build, byte-identical map copies, and a clean repository diff check. The follow-up again produced 23 passing client tests, clean TypeScript and production build, exact byte-identical map metadata (`stone=240`, `dirt=355`, `grass=1086`), a clean diff check, and focused world tests passing twenty consecutive runs plus the race detector. The real client rendering smoke showed all fifteen slimes one cell below the north wall, all fifteen wolves one cell left of the east wall, single-tile hunting paths, the unchanged two-tile village road, and all thirty monster views. A full Go sweep with the current working tree passed every non-combat package but remains red in the four weapon-lesson subtests because of the preserved, unrelated `slime.MaxHP: 10` edit described in `Surprises & Discoveries`.

At implementation completion, update this section with the observed monster counts, respawn timing evidence, final map/render result, test commands, manual walkthrough, any deviations, and remaining gaps.

## Context and Orientation

Nahuin's authoritative Go server lives under `server`; the Pixi.js/TypeScript client lives under `client`. The server owns all real monsters. The client renders snapshots and sends target/combat commands but never decides when a server monster exists.

`server/internal/content/monster.go` contains the immutable stats for `slime` and `wolf`. “Immutable” here means the runtime treats those definitions as authored configuration; this plan does not change their battle values. `server/internal/world/state_monsters.go` defines `RuntimeMonster` and `CreateMonsterInZone`. Each runtime monster has an ID, zone, type, current and spawn positions, health, AI state, copied stats, collision radius, status effects, and transient attack/wander timestamps.

`server/internal/world/state.go` owns `State.Monsters` under one mutex. `server/internal/world/monster_movement.go` runs idle wandering, chase, and return-to-spawn movement. A monster's `SpawnPosition` is its individual return point; the lair must therefore create each of the five monsters at a distinct slot rather than a shared location center.

The three authoritative monster-death routes are ordinary auto attacks in `server/internal/combat/combat.go`, direct spells in `server/internal/combat/spell_combat.go`, and damage-over-time status effects in `server/internal/combat/monster_status_effects.go`. They already award XP, apply quest facts, create loot, set the monster dead, and notify clients. The lair must not duplicate or move those responsibilities.

`server/internal/transport/gameloop.go` ticks every 100 ms. It processes status effects, movement, monster attacks, and player auto attacks and broadcasts full `monster_state` rosters when monster state changes. Add server-side population reconciliation to this existing loop; do not create one goroutine or timer per monster. One population pass performs one `State.Monsters` lookup by stable ID for each slot and repairs only that slot's lifecycle state. It does not compare client state, serialize messages, or loop through the monster map once per slot.

`server/internal/world/world.go::InitializeZone1Monsters` is the old production spawn authority. It creates eleven fixed `zone_1` monsters and is called by three entry/transition branches in `server/internal/transport/websocket_handlers.go`. Delete that function and those calls when the default lairs become production-authoritative. This intentionally leaves legacy Zone 1 and the `/dev/player` character with no server monsters until a later plan rebuilds that test zone. Direct `CreateMonster`/`CreateMonsterInZone` helpers remain because combat/world tests and future runtime features need them.

`server/cmd/game-server/main.go` loads all three maps, installs them in `State`, and constructs `transport.Server`. `transport.NewServer` initializes canonical NPCs after maps are present. Initialize the default lairs in `main` after `NewServer` returns and before `StartGameLoop`; this order lets lair validation reject NPC overlap. A lair initialization failure must abort startup just like a content, map, or NPC initialization failure.

`server/internal/protocol/snapshots.go` converts runtime monsters to protocol snapshots without exposing their spawn positions or controller metadata. Keep that protocol stable. `client/src/game-new/monsters/MonsterController.ts` owns the server-synchronized monster views. `GameScene.localMonsterIds` identifies the one client-only Stage 1 tutorial dummy. Change complete-roster reconciliation narrowly so an absent server-owned monster is removed while an absent local tutorial monster is retained.

The current Stage 2 map exists in two byte-identical copies: `server/data/maps/rookguard_zone2.json` is authoritative for server movement and `client/public/maps/rookguard_zone2.json` is delivered to the browser. Every final edit must be applied to the server copy first and copied byte-for-byte to the client copy. `server/internal/world/map_test.go::TestRookGuardStageTwoMapMatchesClientCopy` enforces this.

Before this plan, the Stage 2 start and NPC coordinates are:

    Stage 2 start                       (9,4)
    Gateway Crystal                    (9,6)
    Melee Weapons Instructor           (4,17)
    Ranged Weapons Instructor          (14,17)
    Crys                               (9,21)
    Essencial Skills Instructor        (4,24)
    Effective Combat Instructor        (14,24)

After the approved westward chamber shift and northeast village relocation, the canonical coordinates become:

    Stage 2 start                       (6,4)
    Gateway Crystal                    (6,6)
    Melee Weapons Instructor           (25,27)
    Ranged Weapons Instructor          (35,27)
    Crys                               (30,31)
    Essencial Skills Instructor        (25,34)
    Effective Combat Instructor        (35,34)

`server/internal/world/zones.go::RookGuardStageTwoStartPosition` and the position variables in `server/internal/world/state_npcs.go` own these runtime coordinates. Immutable content identities, quest targets, dialogue, visual IDs, interaction ranges, and NPC body radii do not change.

Because the new chamber right/north walls cover some formerly walkable cells, an existing saved Stage 2 coordinate can become invalid. Do not add entry-time validation, relocation, persistence writes, or a data migration. Loading preserves the stored coordinate exactly. Coding agents must not inspect or query live character records and must not modify, relocate, delete, or recreate any character. If an existing character becomes invalid, the user alone will handle it manually outside this ExecPlan. A character newly advancing from Stage 1 still enters at the revised `RookGuardStageTwoStartPosition` `(6,4)`.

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
        RespawnAtUnixMilli int64
    }

`RespawnAtUnixMilli == 0` means the slot has no pending deadline; a positive value is an absolute Unix-millisecond deadline. `Maximum` must equal `len(SpawnPositions)`. The explicit equality is intentional: the maximum is represented by exactly that many durable slots, and no unused/cycled position can create an overlap. Keep source slice order when deriving slots so monster IDs and test output are deterministic.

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
2. If its stable monster exists and is dead, delete it, clear that monster ID from every player's `SelectedTargetID`, set `RespawnAtUnixMilli` to `now.Add(RespawnDelay).UnixMilli()`, and report a changed roster.
3. If the monster is absent and no deadline exists, set the same millisecond deadline with `now.Add(RespawnDelay).UnixMilli()`. This recovers safely from an unexpected removal without an immediate duplicate.
4. If `RespawnAtUnixMilli` is later than `now.UnixMilli()`, do nothing.
5. When the deadline arrives, recreate the stable monster immediately through `CreateMonsterInZone`, even if a living player, living monster, or NPC currently overlaps that authored point. Initialization has already proved that the point is valid terrain and distinct from every other authored slot. Existing moving-apart collision behavior resolves a temporary runtime overlap.
6. Set the recreated monster's ownership fields, set `NextWanderUnix` using the existing Unix-millisecond convention to at least the current time plus the existing wander interval, clear `RespawnAtUnixMilli`, and report a changed roster.

The controller never awards rewards, creates or deletes loot, modifies quests, changes monster stats, heals an existing live monster, moves a monster, checks client state, or writes persistence. If `CreateMonsterInZone` unexpectedly returns nil after initialization validation, leave the already-due deadline unchanged and try again on the next ordinary population pass rather than inventing another timer.

Extend `State.MonsterZoneIDs` to return the sorted union of every non-empty zone ID represented by any non-nil entry in `State.Monsters`, whether that monster is alive or dead, and every zone owned by a runtime lair. Including dead standalone monsters preserves their final death roster broadcast; including lair zones guarantees that an empty lair roster can still broadcast. Preserve the method's existing defensive locking.

## Initial Lair Content

Add one fresh-definition function in `server/internal/world/monster_lairs.go`:

    func DefaultRookGuardMonsterLairs() []MonsterLairDefinition

Each call returns detached slices. It returns exactly two definitions, both in `ZoneRookGuard2`.

The slime lair ID is `rookguard_slime_lair`. Its open hunting area is near the northern boundary, and it has three locations:

    slime_west,  centered on (3,34)
    slime_east,  centered on (10,34)
    slime_north, centered on (6,38)

The wolf lair ID is `rookguard_wolf_lair`. Its open hunting area is near the eastern boundary, and it has three locations:

    wolf_west,  centered on (34,4)
    wolf_east,  centered on (38,4)
    wolf_north, centered on (36,9)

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
    stone=240
    dirt=355
    grass=1086
    walkable=1441
    reachable from (6,4)=1441

Every coordinate `x=0..40,y=0..40` is serialized exactly once in ascending `y`, then ascending `x`; there are no missing cells. Every `stone` cell is blocked. Every `dirt` and `grass` cell is walkable. No sand or water appears in Stage 2.

Build the square deterministically in this order:

1. Fill every `41×41` coordinate with walkable grass, except the complete outer perimeter `x=0`, `x=40`, `y=0`, and `y=40`, which is blocked stone.
2. Recreate the Crystal chamber as the `13×13` square `x=0..12,y=0..12`. Its complete west, east, and south sides are blocked stone. Its north wall `y=12` is blocked stone except the three-tile walkable dirt entrance `x=5..7`. Every other chamber cell is walkable dirt. This is the current chamber translated three cells west: the Crystal is centered at `(6,6)` and the Stage 2 start is `(6,4)`.
3. Preserve the connected two-tile village-road trunk: run `x=6..7,y=12..14` north from the chamber entrance, `x=6..30,y=13..14` east toward the village, and `x=29..30,y=13..39` north through the village. Add the one-tile slime branch at `x=6,y=14..38`. Add the one-tile wolf branch as an L-shape with `x=30..36,y=13` and `x=36,y=4..13`.
4. Form the northeast village center without a perimeter wall. Make the plaza `x=28..32,y=29..33` walkable dirt. Make the two-tile southern hut-access road `x=27..33,y=27..28` dirt and the two-tile northern hut-access road `x=27..33,y=34..35` dirt. These join the main `x=29..30` road.
5. Recreate the four existing `5×5` open-roof hut shapes at their relocated coordinates. The southwest hut is `x=23..27,y=25..29` with east door `(27,27)`. The southeast hut is `x=33..37,y=25..29` with west door `(33,27)`. The northwest hut is `x=23..27,y=32..36` with east door `(27,34)`. The northeast hut is `x=33..37,y=32..36` with west door `(33,34)`. Each hut perimeter is blocked stone except its dirt door; each interior is walkable dirt. Apply huts after roads so walls win at every non-door intersection.
6. Mark all thirty authored spawn positions from `Initial Lair Content` as walkable dirt. They form three visible five-cell crosses in the open grass north of the chamber and three in the open grass east of the chamber.

The complete human-readable blueprint is below. `#` is blocked stone, `.` is walkable dirt, and `,` is walkable grass. World `y` increases upward, so JSON is written in the reverse row order from this diagram.

    40 #########################################
    39 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    38 #,,,,...,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    37 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    36 #,,,,,.,,,,,,,,,,,,,,,,#####,..,,#####,,#
    35 #,,.,,.,,,.,,,,,,,,,,,,#...#.....#...#,,#
    34 #,...,.,,...,,,,,,,,,,,#.............#,,#
    33 #,,.,,.,,,.,,,,,,,,,,,,#...#.....#...#,,#
    32 #,,,,,.,,,,,,,,,,,,,,,,#####.....#####,,#
    31 #,,,,,.,,,,,,,,,,,,,,,,,,,,,.....,,,,,,,#
    30 #,,,,,.,,,,,,,,,,,,,,,,,,,,,.....,,,,,,,#
    29 #,,,,,.,,,,,,,,,,,,,,,,#####.....#####,,#
    28 #,,,,,.,,,,,,,,,,,,,,,,#...#.....#...#,,#
    27 #,,,,,.,,,,,,,,,,,,,,,,#.............#,,#
    26 #,,,,,.,,,,,,,,,,,,,,,,#...#,..,,#...#,,#
    25 #,,,,,.,,,,,,,,,,,,,,,,#####,..,,#####,,#
    24 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    23 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    22 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    21 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    20 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    19 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    18 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    17 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    16 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    15 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,#
    14 #,,,,,.........................,,,,,,,,,#
    13 #,,,,,...............................,,,#
    12 #####...#####,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    11 #...........#,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    10 #...........#,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    09 #...........#,,,,,,,,,,,,,,,,,,,,,,...,,#
    08 #...........#,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    07 #...........#,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    06 #...........#,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    05 #...........#,,,,,,,,,,,,,,,,,,,,,.,.,.,#
    04 #...........#,,,,,,,,,,,,,,,,,,,,.......#
    03 #...........#,,,,,,,,,,,,,,,,,,,,,.,,,.,#
    02 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    01 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    00 #########################################
       01234567890123456789012345678901234567890

At the end of the map relocation, set the runtime positions to the canonical coordinates in `Context and Orientation`: start `(6,4)`, Crystal `(6,6)`, Crys `(30,31)`, and instructors `(25,27)`, `(35,27)`, `(25,34)`, and `(35,34)`.

Do not add lair perimeter walls, village perimeter walls, signs, labels, building sprites, roofs, new terrain textures, map layers, map objects, or client-only spawn data. A monster may chase beyond the dirt crosses and roads; this plan does not add an invisible lair boundary.

## Plan of Work

### Milestone 1: Build the generic lair controller and prove its invariants

Add the lair definitions, runtime types, default state map, copy accessor, validation, atomic initialization, and population reconciliation described in `Target Lair Contract`. Extend `RuntimeMonster` only with the three server-only ownership fields. Keep `CreateMonster` and `CreateMonsterInZone` signatures stable.

Create `server/internal/world/monster_lairs_test.go`. Use small synthetic gameplay maps and test definitions rather than the production map for generic boundary tests. Prove successful initialization creates the exact slot and monster count, ownership fields, stable IDs, full health, idle state, and individual spawn positions. Prove the copy accessor is deterministic and deeply detached at every slice level.

Add table-driven invalid-definition cases for every validation rule: missing maps, duplicate identities, unknown types, invalid delays/counts, position-count mismatch, NaN/infinite/blocked positions, duplicate/overlapping authored points, player/NPC/existing-monster overlap during initialization, generated ID collision, and repeated initialization. For representative failures, seed existing lairs/monsters and assert byte-for-byte or deep-equal state remains unchanged.

Use explicit `time.Time` values to test lifecycle behavior without sleeping. Kill one slot, tick at `T0`, and require immediate corpse removal plus a deadline at `T0+10s`. Tick before the deadline and require four live monsters in that location. Tick exactly at the deadline and require the same stable ID to return once at full health with clean effects/timestamps and the original spawn position. Repeated due ticks must remain at five, not create duplicates.

Test two independently killed slots with different observation times and prove each uses its own deadline. Put a player, a living monster, and an NPC on a due spawn point in separate cases and require immediate recreation at the exact deadline with no secondary retry deadline. Use the existing focused movement helpers to prove an overlapping movable body can step away without worsening the overlap. Prove controller cleanup clears every player's selection of the dead stable ID while leaving unrelated selections untouched.

Structure and review `UpdateMonsterLairs` as a loop over slots with one direct `State.Monsters[slot.MonsterID]` lookup in each iteration; do not add a nested loop merely to make this an instrumented test. Do not add an `Occupied` boolean or death callback: `State.Monsters` remains the authoritative runtime-monster collection, including a dead body until the controller observes it, and `RespawnAtUnixMilli` remains the authoritative vacancy deadline.

Extend `MonsterZoneIDs` tests so it returns the sorted union of a living standalone monster's zone, a dead standalone monster's zone, and a lair zone whose monsters are all absent. Ignore nil monsters and empty zone IDs.

At the end of the milestone, the focused world suite passes and no production lair is active yet. This is a safe stopping point because existing WebSocket entry continues using the old fixed monsters until Milestone 3.

### Milestone 2: Prepare the expanded world and prove the default lairs against it

Generate `server/data/maps/rookguard_zone2.json` from the exact ordered rules in `Target Map Contract` before attempting production lair initialization. Create the temporary Node.js generator at `/tmp/generate_rookguard_stage2_map.mjs`; it takes one output path from `process.argv[2]`, uses a `Map` keyed by `"<x>,<y>"`, fills and overrides cells in the six documented construction steps, sorts tiles by `y` and then `x`, derives `walkable` as `tileId !== "stone"`, and writes this exact JSON shape with `JSON.stringify(document, null, 2) + "\n"`:

    {
      zoneId: "rookguard_zone2",
      width: 41,
      height: 41,
      originX: 0,
      originY: 0,
      tiles: [
        { x: 0, y: 0, tileId: "stone", walkable: false },
        ...
      ]
    }

Before writing, the generator must fail unless there are exactly 1,681 unique cells with `stone=240`, `dirt=355`, and `grass=1086`. Run it with:

    node /tmp/generate_rookguard_stage2_map.mjs \
      server/data/maps/rookguard_zone2.json
    cp server/data/maps/rookguard_zone2.json \
      client/public/maps/rookguard_zone2.json

The script is an implementation helper, not a repository artifact; leave it under `/tmp`. Do not hand-edit either 1,681-cell JSON list after generation.

Update `server/internal/world/map_test.go`. Retain the byte-identity test. Replace the obsolete `19×29`/445-cell/count expectations with an open-square test that proves exact metadata, every one of the 1,681 coordinates, sorted order, legal tile IDs/walkability, exact counts, the outer perimeter, shifted chamber and entrance, unchanged two-tile village-road trunk, one-tile lair branches, relocated plaza/huts/doors, and all six dirt spawn crosses. Assert that every blocked stone tile belongs to the outer boundary, chamber wall, or one of the four hut walls; this rejects an accidental lair or village enclosure.

Use a four-direction flood fill from `(6,4)` and require all 1,441 walkable cells to be reachable. For every reachable cell center, require `GameplayMap.IsWalkablePosition(center,0.35)`. Require every initial monster slot and relocated NPC/start position to be walkable for its body radius and pairwise non-overlapping at initialization. Check representative outer/chamber/hut walls are not walkable and representative grass boundaries around both lairs and the village remain open.

Move the runtime coordinates in `server/internal/world/zones.go` and `server/internal/world/state_npcs.go` to the exact target values from `Context and Orientation`. Update exact-coordinate assertions in `server/internal/world/state_npcs_test.go`, `server/internal/protocol/snapshots_test.go`, and coordinate-sensitive transport tests. Retain initialization walkability, NPC non-overlap, hut approach, and Crys side-passage coverage at the new locations.

Do not add entry-time position validation or relocation. Existing saved Stage 2 coordinates pass through unchanged, even if the new map blocks them. Do not inspect or query character records to identify affected characters. Tests should prove only that a new Stage 1-to-Stage 2 transition uses `(6,4)` and that the relocated start/NPC bodies are valid on the target map; do not add a saved-position fallback test.

Add `DefaultRookGuardMonsterLairs` with the exact two-lair/six-location/thirty-slot contract. Tests must assert fresh definitions, exact IDs/order/zone/type/delay/positions, fifteen slots per lair, five per location, valid monster types, no overlap, and stable generated identities.

Add a real-map integration test with the new map and initialized relocated canonical NPCs. Initialize the default definitions only inside the test and assert exactly thirty monsters, two lairs, six locations, five monsters per location, fifteen per type, no body overlap, and every monster spawn accepted by the real map. Production startup must still omit `InitializeMonsterLairs` at this checkpoint.

Update coordinate descriptions in `docs/development.md` to match the shifted chamber and relocated village, while retaining its truthful statement that Stage 2 production monsters are not active yet. Do not document runtime lairs as delivered until Milestone 3.

At the end of this milestone, both map copies match, all exact geometry, relocation, and placement tests pass, default definitions are proven against the real map, and production still uses the legacy Zone 1 spawner. This is a runnable checkpoint because the map prerequisite exists before any fatal startup activation.

### Milestone 3: Activate the two Stage 2 lairs and synchronize lifecycle changes

In `server/cmd/game-server/main.go`, keep current map and server construction, then call:

    if err := state.InitializeMonsterLairs(
        world.DefaultRookGuardMonsterLairs(),
        time.Now(),
    ); err != nil {
        log.Fatalf("failed to initialize monster lairs: %v", err)
    }

Place this after `transport.NewServer(state, registry)` initializes NPCs and before `StartGameLoop`. Do not hide this failure behind a log-and-continue path. Milestone 2 has already proved the definitions against this exact installed map and NPC layout.

Delete `server/internal/world/world.go::InitializeZone1Monsters`; if the file becomes empty, delete the file. Remove all three calls from `server/internal/transport/websocket_handlers.go`. Entering or re-entering any world no longer changes the global monster population. This intentionally makes legacy Zone 1 and `/dev/player` monster-free until a later plan rebuilds that test zone. Add or update tests so they assert this accepted temporary behavior. Direct test monster construction stays available.

In `server/internal/transport/gameloop.go`, call `State.UpdateMonsterLairs(now)` once per existing 100 ms iteration after status-effect damage and its spell-result messages are resolved and before monster movement. The existing status-effect loot/level outcome notification loop may retain its current relative position. Include the lair boolean in the condition that broadcasts full monster state. `MonsterZoneIDs` must include dead standalone-monster zones and lair-owned zones, so both a final standalone death and removal of the final lair monster can emit the needed roster. Keep one ticker; do not add goroutines, channels, callbacks, or `time.After` values per slot.

Add focused game-loop or state/protocol integration coverage that proves a lair removal marks the loop changed, leaves the lair zone in `MonsterZoneIDs`, and builds a roster without the dead ID; a due respawn likewise marks the loop changed and builds a roster with the live stable ID. Existing attack/spell/status-effect tests remain authoritative for XP, quest facts, loot, and death; add only the narrow integration necessary to prove all three dead states are discoverable by the controller. The production loop continues sending each resulting message through its existing `BroadcastJSONToZone` fan-out. Do not require a second account or browser context in the manual walkthrough.

Change `client/src/game-new/monsters/MonsterController.ts::applySnapshots` to treat its input as the complete server roster. Build the set of live incoming IDs, remove existing monster views absent from that set unless the ID is in a supplied preserve set, then apply dead/update/create behavior. Pass `GameScene.localMonsterIds` as the preserve set from `GameScene.applyMonsterState`. The existing `GameClient` call to `TargetController.syncWithScene` after `monster_state` clears a selection whose view disappeared.

Add `client/src/game-new/monsters/MonsterController.test.ts` or an equivalent focused test. Prove an omitted server monster is destroyed and removed, an incoming live monster is created, an existing live monster is updated, a dead snapshot is removed, and an omitted preserved local monster remains. Do not add lair fields to shared TypeScript types.

Update `docs/development.md` so it no longer says Stage 2 has no monsters. Direct players from the shifted chamber along the road to the northern slime area, eastern wolf area, and northeast village; state that the hunting grounds support the seven combat lessons; retain the existing Running instructions with the relocated Essencial instructor coordinate; and state that legacy Zone 1 and `/dev/player` currently have no monsters. Update `docs/architecture.md` runtime state, startup flow, monster-state, and game-loop descriptions to include server-owned lairs, stable spawn slots, server-side population reconciliation, ten-second death handling, full client roster behavior, and thirty Stage 2 monsters. State that hunting areas are open and monsters may be lured away under existing AI. Update `README.md` only if its current feature summary would otherwise still describe spawn without respawn.

Do not edit historical completed ExecPlans. Do not add a Supabase migration or persist lairs, monsters, timers, or loot; they are process-owned runtime state and restart at full population.

At the end of this milestone, production startup creates thirty Stage 2 monsters exactly once, WebSocket entry does not create monsters, Zone 1 is intentionally monster-free, lair ticks remove and restore stable slots, clients reconcile full rosters without deleting the local Stage 1 dummy, and active documentation describes the new reality.

### Milestone 4: Verify the complete player-visible behavior

Run every automated command in `Concrete Steps`. Start the real server and client. Use one authenticated character that has not yet advanced into Stage 2, and repeat the visual checks on desktop and a narrow/mobile viewport. Focused server integration tests cover affected-zone selection and complete roster content, so this manual walkthrough does not require a second account and browser context.

Advance that character from Stage 1 and confirm this new transition places it at `(6,4)`. Confirm the chamber retained its proportions at the southwest corner, the Crystal remains centered at `(6,6)`, and the three-tile north entrance joins the unchanged two-tile village-road trunk. Follow the one-tile branches almost to the northern boundary for slimes and almost to the eastern boundary for wolves, then return to the two-tile trunk for the relocated northeast village. Confirm the map is visibly square, does not expose missing-cell voids, and the camera follows through the new bounds without inverted input or clipping. Do not use an older saved Stage 2 character to verify the start coordinate because this plan deliberately preserves saved coordinates without validating or relocating them.

Confirm there is no wall around either lair or the village. The only blocked stone is the outer boundary, chamber, and instructor huts. Confirm the three dirt crosses in each open hunting area are visible and initially host five monsters each, for fifteen green slimes and fifteen gray wolves. Walk freely between road, grass, spawn markings, and village while confirming the outer/chamber/hut walls still block both client-predicted and server-authoritative movement.

Kill one wolf. Confirm the observing client removes it, its loot and combat/quest rewards behave normally, the location remains at four lair-owned live wolves for approximately ten seconds, and exactly one full-health wolf returns at the same spawn point. If a player or another body occupies that point, confirm the due monster still returns and normal movement can separate the overlap. Automated tests remain the exact timing and broadcast authority because manual observation includes the 100 ms detection interval and network/render latency.

Lure one monster beyond its dirt-cross hunting area and toward the road. Confirm no invisible lair boundary stops the chase. Move far enough away that the current AI loses the target and confirm the monster eventually returns toward its individual `SpawnPosition`. This is accepted open-area behavior, not a containment failure.

Accept or use representative weapon/defense instructor lessons and confirm Stage 2 combat now advances their existing requirement counters. Save-and-leave from a valid walkable position, reconnect, and confirm that saved position and character progress persist while the process-owned lairs restart/continue independently and are not written into the character snapshot.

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

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    node /tmp/generate_rookguard_stage2_map.mjs server/data/maps/rookguard_zone2.json
    cp server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    jq '{zoneId,width,height,originX,originY,tileCount:(.tiles|length),counts:(.tiles|group_by(.tileId)|map({tileId:.[0].tileId,count:length}))}' server/data/maps/rookguard_zone2.json
    jq '[.tiles[] | "\(.x),\(.y)"] | length == (unique | length)' server/data/maps/rookguard_zone2.json
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/world/zones.go internal/world/state_npcs.go internal/world/map_test.go internal/world/state_npcs_test.go internal/world/monster_lairs.go internal/world/monster_lairs_test.go internal/protocol/snapshots_test.go internal/transport/websocket_npcs_test.go
    go test ./internal/world ./internal/protocol ./internal/transport -run 'RookGuardStageTwoMap|RookGuardStageTwo|DefaultRookGuardMonsterLairs|CanonicalRookGuardMonsterLairs'

Expected metadata is `rookguard_zone2`, `41×41`, origin zero, 1,681 tiles, and counts `grass=1086`, `dirt=355`, `stone=240`. The uniqueness command prints `true`; comparison exits zero. The focused packages report `ok`, and production startup does not yet call `InitializeMonsterLairs`.

After Milestone 3:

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

The first search must return no production match. The second must show the default definition, startup initialization, game-loop population pass, and tests.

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

Open `http://localhost:5173`, use the existing authenticated character flow with a character that has not yet advanced, transition it from Stage 1 into Stage 2, and perform the Milestone 4 walkthrough. Do not expose `SUPABASE_SERVICE_ROLE_KEY` to the browser.

## Validation and Acceptance

The implementation is accepted only when all of the following observable behavior holds.

Server startup with the real maps and canonical NPCs creates exactly two runtime lairs in `rookguard_zone2`, three locations per lair, five slots per location, fifteen slimes, fifteen wolves, and no production `zone_1` monsters. Legacy Zone 1 and `/dev/player` are intentionally monster-free. Re-entering, reconnecting, or transitioning zones does not add monsters or reset timers.

Every initial monster has a unique stable ID, valid content type, full health, idle state, lair/location/slot ownership, distinct walkable spawn/return position, and no overlap with another monster or NPC. No lair location ever has more than five live monsters of its configured type.

After a lair monster dies through an ordinary hit, direct spell, or status effect, existing XP, quest, skill, and loot outcomes remain unchanged. On the next lair tick the dead runtime monster is removed, all stale player selection of that ID is cleared, and its independent ten-second deadline starts. No replacement appears before the deadline.

At the deadline, one full-health monster with the same stable ID returns at the same spawn point immediately. Repeated or delayed ticks cannot create more than one. A living player, monster, or NPC at that runtime coordinate does not delay the spawn; the existing moving-apart collision rule permits recovery from the temporary overlap.

Every lair roster mutation causes a full `monster_state` broadcast to the lair zone, including an empty roster. The client removes server monsters omitted from that full roster, creates a due respawn, updates existing monsters, clears a selected target whose view disappeared, and preserves client-only Stage 1 tutorial monsters.

The server and client Stage 2 map files are byte-identical complete `41×41` squares with exactly 1,681 cells and the documented terrain counts. Automated geometry rejects a missing/duplicate/unsorted coordinate, wrong outer/chamber/hut wall, added lair/village wall, altered two-tile village trunk, widened/narrowed lair branch, changed plaza/door/spawn cross, unreachable walkable cell, invalid authored body placement, or client/server divergence.

The shifted start `(6,4)`, centered Crystal `(6,6)`, relocated Crys `(30,31)`, and four relocated instructors remain usable. A newly transitioned Stage 2 character starts at `(6,4)`. A loaded character keeps its stored coordinate without map validation or relocation. Validity of pre-existing character records after the map shift is outside implementation and acceptance; coding agents take no action on those records, and only the user may handle an invalid character separately. The player can walk from the chamber to both open lairs and the northeast village, see the expected populations, lure a monster beyond its authored area, fight and loot normally, and return to every NPC. No new asset, map layer, protocol field, persistence table, or database migration is required.

All final Go formatting/vet/test/race gates, client test/type/build gates, map comparison, and `git diff --check` pass. Automated server integration proves affected-zone selection and complete roster content; the one-client desktop and narrow-viewport walkthrough confirms the open square map, camera, permitted wall set, roads, relocated village, populations, luring, death, immediate-due respawn, and instructor combat progress.

## Idempotence and Recovery

Map generation is deterministic. Always generate the server file first from a coordinate-keyed structure, validate exact counts and geometry, then copy it to the client. If either copy diverges, repair the authoritative server geometry and copy it again; do not merge two hand-edited JSON lists.

Lair initialization is one-shot and atomic. A failed call changes neither lairs nor monsters and can be retried after fixing its definitions/maps/NPC placement. A second successful initialization attempt returns a clear error rather than resetting live health or respawn timers. Production calls it once before the game loop.

Lair updates are naturally repeatable. Stable slots and IDs make extra ticks harmless, a nonzero deadline is not reset before it expires, and a due slot recreates at most one monster regardless of runtime occupancy. Never recover a population bug by clearing all `State.Monsters`, resetting the process, or generating random IDs.

Milestone 1 is a safe stop because no production spawn path changes. Milestone 2 is also a safe stop: it installs the real map and proves default definitions against that map without activating them. During Milestone 3, remove the old Zone 1 entry calls only in the same checkpoint that installs startup lairs. If startup activation fails, fix the lair definitions or real map; do not restore both production authorities.

Milestone 2 deliberately relocates the chamber and village, so it does not promise that every former Stage 2 coordinate remains valid. Do not add entry recovery, an entry-time database write, or a coordinate migration. Saved coordinates remain untouched. Coding agents must not inspect, query, correct, delete, or recreate character records; only the user may handle an invalid disposable character outside this ExecPlan.

No destructive database command belongs in this work. Do not run `supabase db reset`. Lairs, slots, monsters, and timers are intentionally lost on process restart and reconstructed at full population.

Preserve unrelated working-tree changes and never use destructive Git recovery. Keep the prescribed map generator and any WebSocket-observation helper under `/tmp`; neither belongs in the repository diff.

## Artifacts and Notes

The pre-edit baseline was:

    go test ./...
    all server packages pass

    Test Files  8 passed (8)
    Tests       20 passed (20)
    pnpm exec tsc --noEmit
    exit 0

The final deterministic target map produced:

    width=41 height=41 serialized=1681
    stone=240 dirt=355 grass=1086
    walkable=1441 reachable_from_6_4=1441 unreachable=0

The six spawn centers and five-slot cross rule produce these thirty exact points:

    slime_west:  (3,34) (2,34) (4,34) (3,33) (3,35)
    slime_east:  (10,34) (9,34) (11,34) (10,33) (10,35)
    slime_north: (6,38) (5,38) (7,38) (6,37) (6,39)

    wolf_west:  (34,4) (33,4) (35,4) (34,3) (34,5)
    wolf_east:  (38,4) (37,4) (39,4) (38,3) (38,5)
    wolf_north: (36,9) (35,9) (37,9) (36,8) (36,10)

Final automated evidence:

    gofmt -l cmd internal
    no output

    go vet ./...
    no output

    go test ./...
    all server packages pass

    go test -race ./internal/world ./internal/combat ./internal/transport
    all three packages pass

    Test Files  9 passed (9)
    Tests       23 passed (23)
    pnpm exec tsc --noEmit
    exit 0
    pnpm run build
    812 modules transformed; build completed with the existing large-chunk warning

    map_cmp_status=0
    git diff --check
    exit 0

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

Plan revision note (2026-07-24 16:46Z): Replaced the original walled eastern-enclosure map with the approved open `41×41` disposition: the proportional chamber and centered Crystal shift west, slimes live north, wolves east, and the relocated village northeast along a two-tile road network. Removed occupied-slot respawn delays, explicitly allowed monsters to be lured beyond lair areas, clarified stable-ID population reconciliation as a cheap server-only lookup pass, and added narrow entry recovery for saved positions invalidated by the relocation. No feature code or map data was implemented.

Plan revision note (2026-07-24 18:41Z): Reordered implementation so the target map, relocated NPCs, and real default definitions are proven before fatal startup activation. Removed all automatic saved-character recovery by user decision; invalid disposable characters are user-managed outside implementation. Accepted a temporarily monster-free legacy Zone 1, renamed the slot deadline to explicit Unix milliseconds, preserved dead standalone-monster zones in roster discovery, limited the manual walkthrough to one client with automated broadcast coverage, and prescribed the temporary map-generator path and command. No feature code or map data was implemented.

Plan revision note (2026-07-24 18:52Z): Clarified that coding agents must not inspect, query, modify, relocate, delete, or recreate character records. Handling any character invalidated by the map shift belongs exclusively to the user outside this ExecPlan. No application code, map data, or character data was changed.

Plan revision note (2026-07-24 19:00Z): Completed Milestone 1. The generic controller now validates and atomically installs stable slots, reconciles dead and missing monsters through independent deadlines, respawns at due occupied points, clears stale selections, exposes detached deterministic copies, and preserves lair zones for roster broadcasts. The focused world tests pass; production activation remains intentionally deferred until the target map is installed.

Plan revision note (2026-07-24 19:05Z): Completed Milestone 2. The deterministic temporary generator produced byte-identical server/client `41×41` maps with the exact approved terrain counts and geometry; runtime coordinates now use the shifted chamber and northeast village; exact placement and flood-fill tests pass; and the default two-lair definitions initialize as thirty valid non-overlapping monsters against the real map and canonical NPCs. Production activation remains intentionally deferred to Milestone 3.

Plan revision note (2026-07-24 19:10Z): Completed Milestone 3. Startup now installs the canonical lairs once after map/NPC setup; the ordinary game loop reconciles corpses and due slots; the retired entry-time Zone 1 spawner is gone; roster integration proves empty removal and stable-ID respawn payloads; and the client reconciles complete rosters while preserving its local tutorial dummy. Focused server suites, all 23 client tests, and TypeScript checking pass.

Plan revision note (2026-07-24 19:17Z): Completed implementation and every automated gate, verified isolated production startup, and exercised the real client map/render/camera/roster path on desktop and a `390×844` viewport. The visual smoke showed all authored areas and populations and a `30→29→30` roster transition. The authenticated combat/luring/instructor/save walkthrough remains explicitly open because Supabase character loading is not configured in the isolated environment and character records remain exclusively user-owned.

Plan revision note (2026-07-24 19:44Z): Completed the user-verified follow-up. Relocated slime and wolf spawn crosses almost to the north and east boundaries, respectively; replaced only their dirt-road branches with one-tile paths; preserved the village road; regenerated synchronized maps; updated geometry tests and active documentation; stabilized a pre-existing order-sensitive atomicity assertion; and visually verified the layout with the real client renderer. All in-scope and client/map gates pass. The overall Go sweep's four combat-progression failures are caused solely by the preserved unrelated slime-health working-tree edit and are recorded above.
