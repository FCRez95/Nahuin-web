# Order replicated entities by authoritative world revision

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 3, “Authoritative entity revisions,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md`, the completed runtime persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, and the completed terminal-session and snapshot-bootstrap work in `.agent/13-message-delivery-stage2-terminal-session-restart.md`. The relevant contracts are repeated here so a contributor can execute this plan from the current working tree without remembering prior conversations.


## Purpose / Big Picture

After this work, one live `GameClient` will converge on the newest authoritative player, monster, and loot state even when concurrent server producers enqueue messages in a different order from the world mutations that created them. Every replicated entity mutation receives a positive process-lifetime revision while the world lock is held. Complete player, monster, and loot projections carry that revision. An actual removal carries a revisioned tombstone, which is a statement that an entity ceased to exist at a particular revision. The browser remembers the newest accepted revision separately for each entity kind and identifier and refuses older upserts and removals.

The visible example is two players attacking one monster. If attack A commits monster revision 101 and attack B commits revision 102, but B reaches a recipient outbox first, the browser applies revision 102 and later refuses A’s revision-101 monster state instead of restoring health. A delayed revision-101 upsert also cannot resurrect a monster removed at revision 102. When a lair legitimately creates the same monster identifier again at revision 103, the browser accepts it and replaces the remembered tombstone with the new live state. Damage text and other presentation belonging to a stale mixed gameplay result may still be shown; only its stale authoritative entity projection is refused.

Fresh login still creates a completely new browser and server session. The first `world_snapshot` seeds empty client revision maps. A zone-transition snapshot is different: it is applied by the existing live `GameClient`, so it replaces the old-zone player, monster, and loot revision maps with the complete new baseline. Invalid, missing, fractional, nonpositive, or JavaScript-unsafe revisions make the current authoritative stream untrustworthy. They follow Stage 2’s existing terminal application-failure path: destroy the old game runtime, show the blocking terminal modal, and require a return to character selection and a fresh login.

A contributor can demonstrate the completed behavior with deterministic Go and Vitest tests. The tests force a later world mutation to be delivered first, deliver old upserts after newer state, deliver old upserts after tombstones, deliver delayed tombstones after legitimate same-ID reappearance, and apply a transition snapshot over populated revision maps. Every case must converge to the newest state. A controlled transport test must also prove that revisions originate under the world lock before publication rather than from enqueue order.


## Progress

- [x] (2026-07-28 22:44Z) Read `.agent/PLANS.MD`, the Stage 3 roadmap definition and direction checks, completed ExecPlans 11 through 13, the current world mutation and copy paths, combat and periodic mutation paths, protocol builders, Stage 2 publication/bootstrap routing, persistence removal/restoration lifecycle, browser message application, local movement prediction, scene entity stores, loot interaction ownership, and terminal application-failure behavior.
- [x] (2026-07-28 22:44Z) Recorded a clean planning baseline at `3ea7a92` on branch `quests-npc`: focused world, combat, protocol, persistence, and transport tests pass; all 27 client test files and 87 client tests pass.
- [x] (2026-07-28 22:44Z) Resolved the design discussion: use one world-owned process-lifetime safe-integer clock; allocate one revision per logical atomic mutation and share it among the replicated entities changed by that mutation; compare per entity kind and identifier; retain revisioned absence after tombstones; accept a higher-revision same-ID reappearance; reset relevant maps on complete snapshots; distinguish future visibility exit from authoritative removal; and terminate the disposable session on invalid revision.
- [x] (2026-07-28 22:44Z) Created this implementation-ready Stage 3 ExecPlan without changing application code, tests, protocol payloads, database schema, or documentation.
- [ ] Milestone 1: add the world-owned entity clock, version runtime entities, and complete the authoritative mutation audit.
- [ ] Milestone 2: carry complete revisioned projections and typed removals through every current server dispatch.
- [ ] Milestone 3: add the `GameClient` revision ledger, snapshot replacement, and revision-aware entity lifecycle application.
- [ ] Milestone 4: route every mixed state-bearing message through canonical projections while retaining its current ordered dispatch and presentation.
- [ ] Milestone 5: complete adversarial integration tests, audits, documentation, and full acceptance.


## Surprises & Discoveries

- Observation: Stage 1 FIFO preserves enqueue order, not mutation order.
  Evidence: each WebSocket handler and the game loop may hold the shared side of `Server.routePublicationMu` concurrently. World mutation is serialized by `world.State.mu`, but a producer can release the world lock and pause before projection or enqueue while a later producer commits and enqueues first. Revisions must therefore be captured with state under the world lock.

- Observation: Three existing numbers are deliberately unsuitable for replicated entity order.
  Evidence: Gate P’s per-player persistence revision orders durable saves; Stage 2’s per-connection route generation rejects stale bootstrap callbacks; and the outbox timestamp/sequence describes volatile admission. None is a process-wide world-mutation clock, and none may be reused by this stage.

- Observation: ordinary `monster_state` currently treats omission as deletion.
  Evidence: `client/src/game-new/monsters/MonsterController.ts::applySnapshots` removes every existing live monster absent from the incoming batch. An older full batch delivered after a newer batch can therefore recreate a removed monster. Stage 3 must make ordinary batches upsert-only and remove monsters only through an explicit revisioned tombstone or a complete snapshot replacement.

- Observation: monster lairs delete and later recreate the same stable identifier.
  Evidence: `server/internal/world/monster_lairs.go::UpdateMonsterLairs` deletes a dead slot’s monster, waits for its respawn deadline, then assigns a newly created monster at the same `slot.MonsterID`. The deletion and later upsert need different authoritative revisions. Changing monster identifiers would still require removing the old identifier and would ripple through targeting, slot ownership, loot source identifiers, tests, and diagnostics.

- Observation: authoritative entity state is currently changed by more than the obvious state-message handlers.
  Evidence: `GameClient`, `BattleController`, `MagicController`, `NPCActionController`, progression helpers, `GameScene`, and loot controllers write player, monster, or loot state from `monster_state`, join/move/left, attack, monster attack, spell creation/result, NPC healing, item action/effect, quest completion, level/skill notification, correction, and loot messages. Revisions cannot be stored per message type; every path that touches one entity must consult the same per-kind/per-ID record.

- Observation: current combat and healing messages mix authoritative state with presentation and requester correlation.
  Evidence: attack and spell payloads contain HP and killed state together with damage, dodge, block, spell display, and requester fields. Stage 4 will eventually dispatch authoritative state, ordered results, and ephemeral cues under different service classes. Stage 3 must keep the current dispatch ordering and outbox behavior while embedding reusable complete entity projections and preventing presentation controllers from independently overwriting entity state.

- Observation: local movement prediction creates one narrow equal-revision exception.
  Evidence: `PlayerController.tick` changes the local rendered player position before the server responds. A rejected move may return the same authoritative player revision already stored by the ledger, yet the correction must reapply the complete server projection to undo local prediction. Ordinary equal-revision upserts remain duplicates; an explicitly typed correction may reapply an equal complete player projection.

- Observation: the same `GameClient` applies more than the initial snapshot.
  Evidence: Stage 2 uses `world_snapshot` for both initial entry and successful RookGuard zone transition. Initial login seeds empty maps. Transition and any future same-zone rebaseline replace already-populated maps. The snapshot application gate prevents earlier frames from applying behind the new baseline.

- Observation: `PlayerToSnapshot` currently derives maximum HP and mana with `time.Now()`.
  Evidence: player buffs are stored with expiration timestamps, `PlayerFinalBattleStats` filters by the supplied current time, and expired player effects are not currently removed by a periodic authoritative mutation. Two projections of the same runtime revision can therefore differ solely because they were built at different wall-clock times. Stage 3 needs a stable projection time attached to the entity version and an explicit expiration mutation so one entity/revision always denotes one projection for a given audience.

- Observation: Gate P restoration currently republishes the pre-removal player copy.
  Evidence: `ResolveLeave(..., LeaveFallbackRestore)` reattaches inside the coordinator, while transport later builds `player_joined` from `persistenceSnapshot.Player`. Stage 3 restoration must allocate a new live entity revision and transport must fetch the exact restored copy rather than publish the old pre-tombstone version.

- Observation: loot removal currently loses its zone and is broadcast globally.
  Evidence: `world.LootPickupResult` returns only `RemovedContainerID`, and `handlePickupLoot` calls `broadcastJSONAlreadyHeld` for updates and removals. A revisioned removal needs the removed container’s zone and must use the existing zone-wide route helper. This is not Stage 5 distance filtering; it is preservation of the entity’s existing authoritative zone scope.

- Observation: the browser already has the correct terminal recovery mechanism for invalid revisions.
  Evidence: an exception or rejected promise from `GameClient.handleServerMessage` terminalizes `ServerMessageApplicationGate`, `GameConnection` reports `application_failed`, and `GameClientPageSession` destroys the old client before mounting the return-only terminal modal. Stage 3 should use this path, not add in-place resynchronization or automatic reconnect.


## Decision Log

- Decision: implement only roadmap Stage 3 in this plan.
  Rationale: semantic latest-state/ordered/ephemeral service classes and combined global delivery budgets belong to Stage 4; visible sets and visibility entry/exit belong to Stage 5; inbound admission and command identity belong to Stage 6. Stage 3 supplies the mutation order those later stages require.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: add one process-lifetime entity clock owned by `world.State`.
  Rationale: all authoritative player, monster, and loot mutations pass through the single in-process world. Keeping the allocator behind the world lock makes a revision identify the exact committed entity copies and prevents enqueue scheduling from defining state order.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: encode entity revisions as positive JSON numbers from 1 through `Number.MAX_SAFE_INTEGER`.
  Rationale: TypeScript can compare these values exactly without decimal strings or `BigInt`. Even one million revisions per second would require roughly 285 years to exhaust the range, and a server-process restart destroys every old connection and revision map. Zero remains the unassigned sentinel. Exhaustion fails closed before mutation rather than wrapping.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: allocate once per logical atomic mutation and assign that revision to every replicated entity changed by that mutation.
  Rationale: one attack may change a player, monster, and newly created loot container as one committed action. Sharing the revision expresses that common cause and remains unambiguous because clients compare only within one entity kind and identifier. Independent attacks processed under one outer lock still receive independent revisions.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: advance replication revision only when the canonical replicated projection or entity lifecycle changes.
  Rationale: private inventory, coins, quest-journal, selected-target, prepared-spell, cooldown, and persistence metadata are not all fields of the public player entity projection. Their existing correlated summaries and Gate P durability remain separate. If a mutation also changes position, HP, mana, level, public skills/stats, equipment, active effects, zone, or lifecycle, the player entity receives the action’s revision.
  Date/Author: 2026-07-28 / Codex.

- Decision: capture a stable entity-version timestamp with the revision.
  Rationale: time-derived player buff projections must not change while retaining the same revision. Protocol projection uses the version timestamp, not encoding time. A periodic authoritative expiration pass removes expired player effects, assigns a newer revision, and publishes a new complete player projection.
  Date/Author: 2026-07-28 / Codex.

- Decision: keep persistence revisions, persistence lifecycle generations, route generations, and delivery timestamps separate.
  Rationale: they describe durable save order, ownership callbacks, bootstrap attempts, and volatile queue age respectively. Reusing any of them would make unrelated scheduler behavior appear to be authoritative world order.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: put `revision` on canonical `PlayerSnapshot`, `MonsterSnapshot`, and a new protocol-owned `LootContainerSnapshot`.
  Rationale: every upsert must carry a complete projection and its own mutation order. A protocol-owned loot type avoids exposing a mutable world object directly and creates a stable place for the revision while retaining the current item definitions.
  Date/Author: 2026-07-28 / Codex.

- Decision: retain current mixed gameplay dispatches in Stage 3 but embed optional complete player or monster projections in them.
  Rationale: this lets one message retain its current requester correlation and presentation while the client applies authoritative state through one reusable gate. Stage 4 may move those same projections into latest-state traffic without redesigning revision semantics. Stage 3 does not add queue classes, coalescing, TTL, priority, or dropping.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: stop treating partial HP, mana, effects, equipment, or progression fields as independently authoritative once a complete projection accompanies the message.
  Rationale: accepting revision 102 and then applying a delayed unguarded scalar from revision 101 would bypass the ledger. Presentation controllers may read damage or healing amounts, but only the centralized projection path mutates entity state.
  Date/Author: 2026-07-28 / Codex.

- Decision: remember revisions by entity kind and identifier, not by message type.
  Rationale: attack, spell, periodic state, healing, item, and lifecycle messages can all refer to the same entity. One monster record must dominate every path that could otherwise mutate that monster.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: ignore a valid older authoritative projection, ignore an ordinary equal revision as a duplicate, accept a valid newer revision, and allow gaps.
  Rationale: unrelated world mutations consume the global counter, so contiguity is neither expected nor required. The server contract requires one entity at one revision to project identical authoritative data for a given audience.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: let an authoritative player correction reapply an equal complete player projection.
  Rationale: the local renderer may have predictively moved after accepting that server revision. A correction is an ordered authoritative repair, not an ordinary duplicate upsert. A correction older than the stored revision is still rejected.
  Date/Author: 2026-07-28 / Codex.

- Decision: use revisioned tombstones for actual player, monster, and loot removals, and revision the existing zone-scoped `player_left` lifecycle transition.
  Rationale: the client must retain “absent at revision R” so an older upsert cannot recreate an entity. A player leaving one zone also needs a revisioned scope removal so a delayed old-zone move cannot recreate it there. Stage 5’s future radius-based visibility exit remains a different operation and will clear a visibility cycle rather than create an authoritative tombstone.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: keep stable monster lair slot identifiers across respawn.
  Rationale: a higher-revision upsert safely replaces the lower-revision tombstone. Adding incarnation counters would not remove the need to delete the old identifier and would complicate targeting, lair ownership, loot source references, tests, and operations.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: do not retain a server-side tombstone journal in Stage 3.
  Rationale: current ordered delivery never silently drops an accepted lifecycle frame; unsafe admission ends the connection. A fresh or transitioned client receives a complete snapshot baseline, where absence is authoritative. Durable replay and resumable sessions are not current roadmap behavior.
  Date/Author: 2026-07-28 / Codex.

- Decision: make ordinary monster batches upsert-only and require explicit tombstones for deletion.
  Rationale: absence from an ordinary update is not safely ordered without a collection revision. Complete snapshots remain replace-all. This also prepares monster projections to become individually replaceable in Stage 4.
  Date/Author: 2026-07-28 / Codex.

- Decision: replace the relevant revision maps on every successfully applied `world_snapshot`.
  Rationale: initial login seeds empty maps, while zone transition uses the same `GameClient` and must discard old-zone live and tombstone records. Stage 2 guarantees that earlier-scope frames cannot cross behind the admitted snapshot.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: an invalid required revision is a terminal application/protocol failure.
  Rationale: the client cannot classify a missing, zero, negative, fractional, or unsafe revision as old or new. Silent ignore may leave an apparently healthy client permanently stale. Stage 2 already provides safe destroy-before-modal recovery.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: preserve the existing blocking terminal modal rather than automatically navigating without explanation.
  Rationale: the old game session must be destroyed immediately, but the player should see a fixed, non-sensitive explanation before using the one existing action to return to character selection. Raw entity identifiers, revisions, and protocol details are not shown.
  Date/Author: 2026-07-28 / User and Codex.


## Outcomes & Retrospective

Implementation has not begun. The expected outcome is a world-owned safe-integer clock, stable revisioned player/monster/loot projections, explicit removal records, one browser revision ledger, complete snapshot replacement of that ledger, and deterministic convergence under out-of-mutation-order delivery. Update this section after every milestone with measured behavior, deviations, remaining gaps, and exact validation evidence.


## Context and Orientation

Nahuin has a Go authoritative server under `server`, a TypeScript/Pixi browser under `client`, and Supabase persistence under `supabase`. This stage changes the Go world, combat, protocol, transport, and browser client. It requires no database migration and must not place replication revisions in Gate P’s saved character payload.

An “entity revision” is a positive process-lifetime integer that orders replicated states of players, monsters, and loot. An “upsert” is a complete projection that creates the client entity if absent or replaces its current authoritative fields if present. A “tombstone” is a revisioned removal record. “Complete” means complete for the current projection audience; it does not mean exposing private inventory, coins, quest journal, or magic-build data to observers. A “logical atomic mutation” is one accepted gameplay action or one independently meaningful periodic entity update, even if an implementation happens to process several such actions under one outer world-lock acquisition.

`server/internal/world/state.go` defines `State` and its single `sync.RWMutex`. `RuntimePlayer` is in `state_players.go`, `RuntimeMonster` is in `state_monsters.go`, and `LootContainer` is defined with the loot model and managed in `state_loot.go`. Add the revision allocator and common version/removal types in a focused file such as `server/internal/world/state_replication.go`. The allocator is protected by `State.mu`; do not use an independent atomic counter because state and version must commit together.

The canonical player projection is `protocol.PlayerSnapshot` in `server/internal/protocol/player_messages.go`. It currently contains identity, zone, position, public stats and skills, level, HP, mana, equipment, and active effects. The canonical monster and world snapshot payloads are in `world_messages.go` and built in `snapshots.go`. Loot protocol messages currently expose `world.LootContainer` directly. Replace that wire dependency with a protocol-owned `LootContainerSnapshot` that contains the current wire fields plus `revision`.

Stage 2’s `world.ZoneSnapshotCopies` in `state_snapshot.go` captures the owner, visible players, monsters, NPCs, and loot under one world read lock. Once runtime copies contain versions, this operation naturally captures matching state and revision. `BuildWorldSnapshot` must validate every required version and project it without allocating or changing a revision.

The server’s publication boundary is `Server.routePublicationMu`. WebSocket mutation handlers generally acquire its shared side before entering world mutation and retain it through gameplay publication. The game loop does the same for one tick. Initial entry and transition snapshot cuts acquire its exclusive side. Keep this ordering. Entity revision allocation happens under the nested world lock. JSON encoding, route selection, bootstrap append, and outbox admission remain outside the world lock. No socket wait occurs under either lock.

World and combat mutation paths are distributed. Player position, zone, items, NPC healing, quests, magic, and loot live under `server/internal/world`. Player and monster combat, spell combat, and monster status effects live under `server/internal/combat` and explicitly acquire `State.Lock`. Monster movement and lair lifecycle live under `server/internal/world`. The Stage 3 mutation audit must cover every field in the canonical projections:

For players, this includes entry/restoration/removal, zone, position, HP, mana, public stats or skills, character level, equipment, and active effects. For monsters, it includes creation, deletion, respawn, position, HP, state, and active effects. For loot, it includes creation, item removal/update, and deletion. A no-op or rejected action does not allocate. Several entities changed by one accepted attack share one revision.

Some durable player mutations change only private fields not present in `PlayerSnapshot`, such as coins, inventory without equipment/HP effects, quest journal without public progression, magic paths, selected target, prepared spell, or cooldown bookkeeping. Gate P still advances its persistence revision as today. Stage 3 does not require a public player projection revision solely for those private-only changes. If a path changes both private and canonical fields, allocate one entity revision and return the complete canonical player copy.

Player buffs need special care. `PlayerToSnapshot` currently calls `PlayerFinalBattleStats(..., time.Now().UnixMilli())`, so encoding time can change a same-revision projection. Store an authoritative `ChangedAtUnix` in the runtime entity version. Build player snapshots using that time. Add or extend periodic world/combat processing to remove expired player effects as an explicit mutation, allocate a new player revision, return a detached player copy, and publish a complete `player_state`. Do not let protocol encoding prune state or advance revisions.

Stage 2 persistence removal is in `state_persistence.go::RemovePlayerForPersistence`. Extend its returned in-process snapshot with the removal tombstone needed by transport, but keep that metadata out of the database payload and canonical persistence digest. `RestorePlayerFromPersistence` must allocate a new live player version. When the coordinator restores inside `ResolveLeave`, transport must read the restored `PlayerCopy` before building `player_joined`; it must not reuse the old pre-removal copy.

Monster lairs are in `monster_lairs.go`. Change `UpdateMonsterLairs` from a bare boolean to a detached result that includes explicit removed-monster tombstones and indicates upsert changes. Deleting a dead slot allocates a removal revision. Recreating the same slot identifier later allocates a newer live version. Monster movement assigns a new version to each monster whose canonical state changed. A status-effect or attack resolution assigns one revision to the changed monster, affected public player projection, and created loot container as one action.

Loot pickup is in `state_loot.go` and its handler is in `websocket_handlers.go`. A surviving container receives a newer complete version. An emptied container returns a tombstone containing its identifier, zone, and removal revision. The handler uses `broadcastJSONToZoneAlreadyHeld` for both update and removal. It does not add distance filtering.

The browser protocol union is in `client/src/shared/types.ts`. `GameClient.handleServerMessage` currently delegates entity mutation to several controllers. Add a pure `EntityRevisionLedger` under `client/src/game-new/network` or a focused `replication` directory. It is owned by one `GameClient`, contains separate player, monster, and loot maps, validates safe integer revisions at runtime, decides upsert/removal admission, and atomically prepares replacement maps for a complete snapshot. Destroying the `GameClient` discards it.

`GameScene` owns rendered players and monsters. `LootSceneController` owns rendered loot, while `LootController` owns selected loot/item identity and the modal. Keep those ownership boundaries. `GameClient` decides revision admission first, then delegates an accepted complete projection or removal. A loot tombstone must still close or refresh the selected-loot interaction through `LootController`.

`BattleController`, `MagicController`, and `NPCActionController` currently mutate HP, effects, or monster state from partial result fields. Refactor them so current mixed dispatches retain correlation, prepared-spell state, status text, floating text, and target/presentation behavior, but authoritative entity mutation occurs only through `GameClient`’s accepted complete projections. `SkillLevelUp` and quest progression can retain presentation and modal-refresh behavior, but may not merge partial player state after the canonical projection path exists.

Snapshots require up-front validation. Before awaiting map loading or changing any scene, selection, or revision map, validate positive safe revisions, nonempty identifiers, exact zone where applicable, and duplicate player/monster/loot identifiers. Build candidate revision maps. After the scene and loot baseline apply successfully, replace the ledger with those candidates. If validation or application fails, throw so the Stage 1 application gate terminalizes the session. NPCs remain outside Stage 3 revisions.


## Scope Boundaries

This plan includes a process-lifetime world entity clock; safe-integer validation and exhaustion behavior; stable entity-version timestamps; revision fields on complete player, monster, and loot projections; revisioned player, monster, and loot removals; same-ID monster reappearance; one `GameClient` ledger; snapshot seed/replacement; ordinary upsert/removal admission; equal-revision correction repair; mixed-message canonical projections; player-effect expiration as an explicit mutation; exact mutation/projection detachment; adversarial tests; and documentation.

This plan does not use Gate P’s persistence revision, lineage, digest, lifecycle ticket, or database columns for replication. It does not persist entity revisions, add a database migration, add a multi-process lease, or keep a durable tombstone journal. Restarting the server terminates old connections and starts a new process lifetime.

This plan does not add Stage 4 semantic delivery metadata, latest-state table, ordered reservation, ephemeral TTL, priority, fair scheduling, global delivery-memory budget, queue replacement, or state dropping. Existing messages remain FIFO and non-coalescing. Complete projections may be nested in mixed messages now so Stage 4 can later move them without changing their shape or revision rules.

This plan does not add Stage 5 quadrants, exact-radius interest, visible-entity sets, visibility entry/exit, hysteresis, or distance filtering. Existing global, direct, and zone routing remains. A future visibility exit is not an authoritative tombstone: Stage 5 will remove the local projection and that visibility cycle’s revision record, purge queued state, and require a complete entry projection before ordinary updates.

This plan does not add Stage 6 inbound queues, rate limits, command IDs, payload hashes, duplicate-result caches, retries, or exactly-once claims. The reader remains serial per connection.

This plan does not revision static NPC projections, private character summaries, quest journals as independent entities, merchant summaries, or prepared spell UI state. It does not expose private player state to observers. It does not replace Stage 2’s complete-session restart with in-place resynchronization.


## Plan of Work

### Milestone 1: Add the world clock and version every authoritative mutation

Create `server/internal/world/state_replication.go`. Define `EntityRevision` as a `uint64`-backed type, `MaxEntityRevision` as `(1 << 53) - 1`, `ErrEntityRevisionExhausted`, an `EntityVersion` containing `Revision` and `ChangedAtUnix`, and an `EntityMutationSet` containing player, monster, and loot pointers. Add the last allocated revision to `State`; zero means no revision allocated.

Provide locked helpers equivalent to:

    func (s *State) EnsureEntityRevisionAvailableLocked()

    func (s *State) CommitEntityMutationLocked(
        at time.Time,
        mutation EntityMutationSet,
    ) EntityVersion

    func (s *State) CommitEntityRemovalLocked(
        at time.Time,
        entityID string,
        zoneID string,
    ) EntityTombstone

`CommitEntityMutationLocked` allocates once, records a positive millisecond timestamp, deduplicates repeated pointers, and assigns the same version to every nonnil target. It rejects an empty mutation set. `CommitEntityRemovalLocked` allocates once and returns a detached identifier/zone/revision record. Both require the caller to hold the world write lock. Callers that mutate resident values directly must call `EnsureEntityRevisionAvailableLocked` before changing canonical fields so exhaustion occurs before partial mutation. The commit helper checks again defensively. Never wrap.

Add `ReplicationVersion EntityVersion` with `json:"-"` to `RuntimePlayer`, `RuntimeMonster`, and `LootContainer`. Preserve it in deep-copy helpers. Do not add it to persistence JSON or database hashing. Add focused tests proving the first revision is one, revisions increase globally across kinds, one action assigns one shared revision to several entities, duplicate pointers do not allocate twice, no-op callers do not allocate, copies retain versions, and exhaustion panics or otherwise fails closed before canonical state changes.

Assign an initial live version when a player is added for authenticated or development entry, when monster lairs install initial monsters, and when any existing setup path adds loot. `AddOrUpdatePlayer` must allocate for a successful canonical add or replacement. `RestorePlayerFromPersistence` must allocate a new version rather than restoring the pre-removal live version. A snapshot builder must never repair an unversioned resident entity.

Audit and version canonical player changes: accepted movement and zone transition; HP and mana changes from monster combat, spells, healing, and consumables; public level or skill/stat changes from combat and quest completion; equipment changes; active-effect application, refresh, and expiration; entry, restoration, and removal. Return detached exact post-mutation player copies wherever transport later needs a projection. Do not recopy the resident player after releasing the mutation call merely to construct the corresponding state frame.

Audit and version canonical monster changes: initial creation, movement/state transition, direct and spell damage, death state, active-effect application/tick/expiration, push, lair deletion, and same-ID respawn. One player attack or spell action shares its revision across the monster, any changed public player projection, and any created loot. Each independently processed attack gets its own revision even when `ProcessPlayerAutoAttacks` holds one outer lock.

Audit and version loot creation, update, and removal. Stage candidate mutations before touching resident state where practical. A pickup that changes only private player inventory and the loot container versions only the loot entity; a consumable use that changes public HP versions the player. Return deep detached loot copies and removal tombstones.

Add explicit player-effect expiration processing. It filters expired stored player effects under the world lock, assigns one new revision to each independently changed player, and returns detached player copies for publication. Make player snapshot calculation use `ReplicationVersion.ChangedAtUnix` so the same player/revision produces the same public projection at any later encode time. Test an effect before and after expiration, repeated projection of one revision at different wall times, and a newer expiration revision.

At the end of this milestone, every resident player, monster, and loot entity has a valid version; every canonical mutation receives its revision under the world lock; removals return detached revisioned facts; and no wire payload has changed yet.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat


### Milestone 2: Project revisions and removals through the current server protocol

Add `revision` to `protocol.PlayerSnapshot` and `protocol.MonsterSnapshot`. Define `protocol.LootContainerSnapshot` with the current loot wire fields plus `revision`, and convert every world snapshot and loot message to use it. Projection builders reject zero, unsafe, or otherwise invalid versions and always deep-copy reference-bearing data. They use the stored player version timestamp for time-derived stats and active-effect selection.

Add typed removal payloads:

    type PlayerLeftPayload struct {
        PlayerID string               `json:"playerId"`
        ZoneID   string               `json:"zoneId"`
        Revision world.EntityRevision `json:"revision"`
    }

    type MonsterRemovedPayload struct {
        MonsterID string               `json:"monsterId"`
        ZoneID    string               `json:"zoneId"`
        Revision  world.EntityRevision `json:"revision"`
    }

    type LootContainerRemovedPayload struct {
        ContainerID string               `json:"containerId"`
        ZoneID      string               `json:"zoneId"`
        Revision    world.EntityRevision `json:"revision"`
    }

Extend `MonsterStatePayload` with a non-nil `Removed []MonsterRemovedPayload`. Ordinary `monster_state` no longer means “remove every omitted ID.” A complete `world_snapshot` remains replace-all. Add or activate a canonical `player_state` message carrying one full `PlayerSnapshot` for server-generated public changes such as effect expiration.

Extend `PlayerPersistenceSnapshot` with in-process removal metadata excluded from persistence encoding and digest. Every transport departure builder receives the exact tombstone from removal or the exact zone-transition player revision. Extend online-conflict events as necessary so the sink publishes the removal’s revision rather than allocating in transport. Restore paths fetch and publish the newly versioned resident player.

Change `UpdateMonsterLairs` to return a structured detached result containing its explicit removals. Include those removals in the matching zone’s next `monster_state`. Respawned monsters appear as ordinary complete upserts with a revision newer than their deletion. Keep stable slot IDs.

Change loot pickup results to retain the removed container’s zone and revision. Build updates and removals from detached results and route both with `broadcastJSONToZoneAlreadyHeld`. Do not introduce radius filtering.

Extend current mixed state-bearing payloads with optional canonical projections while preserving their current scalar presentation and correlation fields:

- `attack_result`: changed monster projection and, when public player state changed, player projection.
- `monster_attack_result`: changed player projection.
- `spell_result`: changed player and/or monster projection.
- `spell_created` and state-changing `spell_creation_failed`: final player projection.
- `npc_action_succeeded`: changed player projection for nonzero healing.
- `item_action_succeeded`: its existing player projection becomes revisioned.
- `player_item_effect_applied`: complete observer-authorized player projection.
- `quest_completed`: complete player projection when public progression changed.
- `character_level_up`: retain the now-revisioned player projection.

Keep skill, quest, damage, healing, spell, request, and presentation fields for current UI behavior. Do not emit a separate semantic state lane. Protocol builders operate on detached mutation results and never look up a newer resident entity after the corresponding action.

Change `player_position_correction` to carry the complete current player projection plus its reason. Rejected movement returns that detached projection from the same world-lock observation. This is required because a position-only correction cannot safely advance the entity ledger past missing fields.

Add protocol and transport tests proving every snapshot and state candidate has a valid revision; empty collections encode as `[]`; projection is immutable; removal builders reject invalid tombstones; monster omission alone does not represent deletion; loot removal retains zone scope; restored player join is newer than its tombstone; and a same-ID monster respawn is newer than its deletion. Add a controlled concurrency test where mutation 101 pauses after its detached result, mutation 102 completes, and both are enqueued in reverse order while retaining their original revisions.

At the end of this milestone, the server wire contains enough information for a browser to converge, but the browser still applies messages according to its old behavior.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat ./internal/protocol ./internal/persistence ./internal/transport \
      -run 'Test(EntityRevision|Replication|WorldSnapshot|MonsterState|MonsterLair|PlayerLeft|PersistenceRestore|Loot|OutOfMutationOrder)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat ./internal/protocol ./internal/persistence ./internal/transport \
      -run 'Test(EntityRevision|Replication|WorldSnapshot|MonsterState|MonsterLair|PlayerLeft|PersistenceRestore|Loot|OutOfMutationOrder)'


### Milestone 3: Make one GameClient own convergence and snapshot replacement

Update `client/src/shared/types.ts` so every player, monster, and loot projection requires `revision: number`, removal messages require revision and zone, `monster_state` includes `removed`, and all mixed-message optional projections match the completed Go protocol. Add `player_state` to `ServerMessage`.

Create a pure ledger, preferably `client/src/game-new/replication/EntityRevisionLedger.ts`. Define entity kinds `"player"`, `"monster"`, and `"loot"`. Runtime validation requires a nonempty identifier and a positive integer no greater than `Number.MAX_SAFE_INTEGER`. The ledger provides operations equivalent to:

    acceptUpsert(kind, id, revision): boolean
    acceptRemoval(kind, id, revision): boolean
    acceptCorrection(playerId, revision): boolean
    prepareSnapshot(payload): SnapshotRevisionBaseline
    replaceSnapshot(baseline): void
    clear(): void

Ordinary upsert and removal accept only a strictly newer revision and store it. This single stored value represents either the live entity or its newest absence; scene presence carries the live/absent distinction. A newer upsert naturally replaces a tombstone. `acceptCorrection` rejects older revisions, accepts newer revisions, and also permits equality so the server can undo local prediction. Because the correction contains a complete player projection, accepting a newer correction also safely advances the ledger.

`prepareSnapshot` validates the complete baseline without mutating the ledger or scene. It rejects invalid revisions, duplicate IDs, the owner duplicated among remote players, wrong-zone loot, and any malformed required identity. It creates fresh player, monster, and loot maps containing exactly the snapshot entities. NPCs remain unversioned. `replaceSnapshot` swaps all three maps; it does not compare the new baseline with old-zone values.

Have `GameClient` own exactly one ledger. Add centralized methods for accepted complete player, monster, and loot upserts and their removals. These methods update the correct scene/controller, synchronize shell/magic/target state where appropriate, and return whether authoritative state was applied. No controller may write an entity before this decision.

Refactor `GameScene` and `MonsterController` so one accepted monster projection upserts or removes the rendered view according to the complete snapshot’s dead state, but omission from an ordinary batch removes nothing. An explicit newer monster tombstone removes the view and target. The ledger retains the tombstone revision. A later higher-revision same-ID upsert creates a new view.

Refactor player lifecycle application so joined, moved, general player state, and left all use the player ledger. A newer `player_left` removes the remote projection but retains its revision. A newer same-ID join recreates it. A stale move after leave and a stale leave after rejoin do nothing.

Route loot spawned/updated/removed through the loot ledger before `LootController`. Accepted removal still closes selected loot; stale removal cannot close a newer reappeared container. Snapshot replacement continues to reconcile selection and the modal after revision validation.

Change `GameClient.applyWorldSnapshot` to prepare the complete revision baseline before any scene mutation, await scene/map replacement, apply loot replacement, and then replace the ledger before the application gate releases later frames. If any step fails, let the existing terminal path destroy the session. A transition snapshot discards old-zone tombstones and values. A fresh `GameClient` starts with empty maps, and `destroy` clears the ledger.

Add pure ledger tests for older/equal/newer upserts, gaps, tombstone domination, delayed tombstone rejection, same-ID reappearance, per-kind ID independence, correction equality, invalid revisions, and snapshot replacement. Add scene/controller tests proving ordinary monster omission no longer deletes, explicit tombstone does, loot selection obeys accepted removals only, and player leave/rejoin converges. Add snapshot tests proving validation happens before any scene or selection mutation and transition/same-zone snapshots replace all maps.

At the end of this milestone, snapshots and ordinary entity lifecycle/state messages converge by revision. Mixed combat/healing/progression controllers still require their final migration in Milestone 4.

Run from `client`:

    npm test -- --run
    npm run build


### Milestone 4: Guard every mixed state-bearing dispatch without implementing Stage 4 delivery

For each mixed message, validate all included canonical projections before applying any of them. Apply accepted projections through `GameClient` first, then pass the message to its existing controller for correlation and presentation. A stale projection is skipped, but the message’s damage text, healing text, status, requester completion, prepared-spell cleanup, or conversation progression may still run when its existing correlation permits.

Refactor `BattleController` so attack, monster attack, and spell presentation no longer call `updateMonsterHealth`, `removeMonster`, `updatePlayerVitals`, `updateRemotePlayerVitals`, or `updatePlayerActiveEffects`. It may read current accepted scene state to place floating text and synchronize target presentation. Dead-state removal comes from the canonical monster projection.

Refactor `MagicController` so spell-created/failed/result handling retains prepared-spell, cooldown, error, selection, and modal behavior but does not mutate player HP, mana, or active effects from partial fields. The complete player projection is applied centrally first.

Refactor `NPCActionController` so it retains request correlation, conversation progression, and healing presentation but does not write player vitals. Refactor item, quest, character-level, and skill-level application similarly: canonical complete player projections own entity state; partial progression merge helpers may remain only where they update non-entity presentation and must not overwrite the scene player.

Apply a complete player correction through the correction-specific ledger rule, then reset the movement sender baseline. Prove a correction older than a newer accepted player state is ignored, while an equal-revision correction reverts a locally predicted position.

Add adversarial client tests using the real `GameClient` message-dispatch seams or a narrow extracted application coordinator. Cover:

- Attack A monster revision 101 delivered after attack B revision 102: HP remains at 102 while A’s presentation can still occur.
- A revision-101 monster upsert after a revision-102 tombstone: monster remains absent.
- A revision-102 tombstone after revision-103 same-ID respawn: respawn remains.
- Older player healing, combat, movement, item, spell, quest, and level projections after a newer complete player state: no field regresses.
- Older loot update/removal after newer loot state: contents and selection do not regress.
- Equal ordinary upsert: no duplicate state application.
- Equal complete correction after local prediction: correction reapplies.
- Invalid nested projection: no partial state or presentation is applied, the application gate terminalizes, the page destroys the old client, and the existing terminal modal is selected.

Do not create semantic delivery classes, mark cues ephemeral, coalesce queued projections, or change the Stage 1 outbox. The message remains one FIFO dispatch even though its state and presentation are applied through separate in-process functions.

At the end of this milestone, every browser path that can mutate player, monster, or loot state is revision-aware, and current mixed gameplay behavior remains visible without allowing stale authoritative fields through.

Run:

    cd client
    npm test -- --run
    npm run build

    cd ../server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat ./internal/protocol ./internal/transport


### Milestone 5: Audit, document, and demonstrate Stage 3

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md`. Document the process-lifetime safe-integer entity clock; one logical mutation revision shared across its changed entities; stable projection timestamps; per-kind/per-ID browser maps; complete snapshot replacement; explicit tombstones; same-ID respawn; correction equality; invalid-revision terminal recovery; and separation from persistence, route, and delivery clocks.

Document current limitations. Revisions reset with a process restart because every old session terminates. The server keeps no replay log. Current delivery remains FIFO and non-coalescing. Mixed state and presentation still share one dispatch. There is no interest management. Future Stage 4 reuses the projections and ledger when introducing semantic lanes; future Stage 5 clears a visibility cycle rather than fabricating an authoritative tombstone.

Run source audits:

    rg -n 'ReplicationVersion|CommitEntityMutationLocked|CommitEntityRemovalLocked' server/internal/world server/internal/combat
    rg -n 'PlayerToSnapshot|MonsterToSnapshot|LootContainerSnapshot' server/internal
    rg -n 'updateMonsterHealth|updatePlayerVitals|updateRemotePlayerVitals|updatePlayerActiveEffects' client/src/game-new
    rg -n 'revision' server/internal/protocol client/src/shared/types.ts client/src/game-new/replication
    rg -n 'persistenceRevision|routeGeneration|admittedAt' server/internal

Interpret the audits, do not merely record matches. Every canonical mutation must commit a version under the world lock. Every protocol entity candidate must project an existing version. No controller may bypass the `GameClient` ledger. Persistence and route numbers must not be assigned to protocol `revision`. No ordinary monster omission may delete. Every actual removal must obtain its revision from world state.

Run `gofmt` on changed Go files, `go vet`, focused normal/race tests, the full Go suite normally and under the race detector, all client tests, and the production build. Record exact counts and existing unrelated warnings.

The manual demonstration may use a development client plus deterministic test controls rather than trying to reorder real TCP frames. Enter the world, observe a revision-bearing snapshot, kill and let one lair monster be deleted and respawned with the same ID, and observe the client remain correct. The controlled tests are the authoritative proof of reversed mutation delivery because WebSocket transport itself preserves enqueue order.

Stage 3 is complete only when every player, monster, and loot state writer passes through one revision authority; stale upserts and removals cannot regress the scene; same-ID respawn wins; snapshots replace relevant maps; invalid revision destroys the session; revisions originate at mutation; and no Stage 4 through Stage 6 behavior has been introduced.


## Concrete Steps

All commands run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless an explicit `cd` appears.

Before each milestone, preserve unrelated user changes:

    git status --short
    git branch --show-current
    git log -1 --oneline

Before implementation begins, ensure this ExecPlan itself is tracked in Git so its living progress, decisions, and evidence remain part of the execution record. Do not infer permission to stage or commit unrelated files.

Inspect relevant diffs before editing:

    git diff -- server/internal/world server/internal/combat
    git diff -- server/internal/protocol server/internal/transport
    git diff -- client/src/shared/types.ts client/src/game-new

Use `apply_patch` for intentional source edits and `gofmt` for changed Go files. Do not overwrite files wholesale. Update this plan at every stopping point with progress, discoveries, decisions, evidence, outcomes, and a revision note.

Milestone 1 validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat

Milestone 2 validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat ./internal/protocol ./internal/persistence ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat ./internal/protocol ./internal/persistence ./internal/transport

Milestones 3 and 4 validation:

    cd client
    npm test -- --run
    npm run build

Final validation:

    cd server
    gofmt -l .
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...

    cd ../client
    npm test -- --run
    npm run build

If local listener tests are denied by a sandbox, rerun the exact transport command with the required local-listener permission. Do not skip it or replace it with a mock-only claim.


## Validation and Acceptance

Acceptance is behavioral. Adding revision fields without assigning them under the world lock, storing one revision per message type, treating an ordinary batch omission as deletion, or letting a partial controller write bypass the ledger does not satisfy Stage 3.

For the allocator, revisions are positive safe integers, globally monotonic during one process, and allocated only for accepted canonical entity mutations or removals. One logical attack may assign one revision to its changed player, monster, and loot. A later independent attack receives a greater revision. No-op and rejected operations do not allocate. Exhaustion cannot wrap or partially commit.

For projection identity, one entity at one revision produces the same authoritative projection for the same audience regardless of later encoding time. Player buff expiration is an explicit newer mutation. Snapshot and message builders reject unversioned entities rather than inventing revisions.

For snapshots, initial entry seeds an empty ledger. Zone transition and same-zone rebaseline replace all player, monster, and loot revision maps only after the complete baseline validates and applies. Old-zone tombstones do not survive. NPC behavior remains unchanged. No pre-snapshot or old-scope frame applies behind the new baseline because Stage 2’s gate remains intact.

For ordinary state, each player, monster, and loot upsert is complete and accepted only when newer. Revision gaps are valid. Equal ordinary upserts are duplicates. A batch is validated before any included entity mutation. Omitted monsters remain unchanged; only an explicit tombstone or complete snapshot removes them.

For tombstones, a newer removal deletes the local projection and stores its revision. An older upsert cannot resurrect it. A higher-revision same-ID upsert recreates it and becomes the stored live revision. A delayed older tombstone cannot delete that reappearance. Player and loot lifecycle follows the same rule.

For mixed gameplay, reversed delivery of two attacks cannot restore HP, equipment, effects, position, progression, or loot. Presentation and correlation still behave according to their current message. Controllers never use unguarded partial fields to mutate authoritative entity state.

For local correction, a correction older than the stored player revision is ignored. An equal-revision complete correction reapplies and undoes local prediction. A newer correction is accepted as a complete projection.

For invalid protocol, missing, zero, negative, fractional, or greater-than-safe revision throws before partial state or presentation application. The application gate reports terminal failure, the old `GameClient` is destroyed, and the existing modal offers only return to character selection. No in-place revision reset or automatic reconnect occurs.

For concurrency, world mutation, revision assignment, detached copy capture, publication, snapshot cut, removal, restoration, and same-ID respawn pass repeated tests and the Go race detector. JSON encoding and client/outbox work remain outside the world lock. Stage 1 slow-client isolation and Stage 2 bootstrap ordering remain unchanged.

For scope, no database migration, semantic outbox lane, queue replacement, ephemeral TTL, global memory budget, quadrant lookup, radius filter, visible set, command queue, command ID, or retry is present.

The stage is not accepted if a persistence revision or route generation appears as an entity revision; if a builder allocates; if a stale partial scalar bypasses the ledger; if same-ID respawn requires a new identifier; if a tombstone is represented only as monster `state: dead`; if an invalid revision is silently ignored; if snapshot reset compares against old-zone maps; or if Stage 4 is described as complete.


## Idempotence and Recovery

This plan adds no database migration and performs no destructive external operation. Tests use in-memory world state, fake clocks where needed, fake sockets, controlled stores, and disposable client scenes. Repeated test runs must leave no timers, writers, listeners, or goroutines.

Entity revision allocation is intentionally not reversible. A failed operation must validate before allocation where possible; if an internal path reserves a revision and then safely rejects before changing state, a gap is acceptable, but no entity may carry a partially committed version. Never decrement or reuse a revision. Never restore a pre-removal live version after a tombstone; restoration receives a newer version.

If a protocol build fails after an authoritative mutation, preserve Stage 2’s terminal policy for the affected session. Do not allocate a replacement revision in the builder, retry an uncertain WebSocket write, or mutate the world to match an already failed projection.

If client validation or application fails, let the existing terminal page lifecycle destroy the ledger, scene, controllers, socket, and pending work. Do not clear maps and continue on the same connection. A new login receives a new `GameClient` and complete snapshot.

If a milestone exposes an unrelated current bug, record it in `Surprises & Discoveries`. Fix it only when it blocks a stated Stage 3 invariant or the user explicitly expands scope. Preserve unrelated working-tree changes and reconcile overlaps rather than resetting them.


## Artifacts and Notes

Planning baseline:

    Branch: quests-npc
    HEAD: 3ea7a92 feat: complete message delivery stage 2
    Worktree before this plan: clean

Focused server baseline:

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/world ./internal/combat ./internal/protocol \
        ./internal/persistence ./internal/transport
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/transport

Client baseline:

    $ cd client
    $ npm test -- --run
    Test Files  27 passed (27)
    Tests       87 passed (87)

The npm command emits the existing warning that project config `store-dir` will stop working in a future npm major version. It is unrelated to Stage 3.

The completed delivery chain this plan preserves is:

    world mutation under world lock
      -> detached immutable outcome
      -> Stage 2 publication-aware active/bootstrap routing
      -> Stage 1 bounded per-connection FIFO
      -> sole writer
      -> browser application gate
      -> complete snapshot before later frames

Stage 3 inserts mutation identity at the beginning and convergence at the end:

    world mutation + entity revision
      -> detached complete revisioned projection or tombstone
      -> existing bounded delivery
      -> GameClient per-kind/per-ID revision decision
      -> accepted scene mutation and independent presentation


## Interfaces and Dependencies

Use only the Go standard library and current TypeScript/Pixi dependencies. Add no runtime or test dependency and no database migration.

In `server/internal/world/state_replication.go`, provide contracts equivalent to:

    type EntityRevision uint64

    const MaxEntityRevision EntityRevision = (1 << 53) - 1

    type EntityVersion struct {
        Revision      EntityRevision
        ChangedAtUnix int64
    }

    type EntityMutationSet struct {
        Players       []*RuntimePlayer
        Monsters      []*RuntimeMonster
        LootContainers []*LootContainer
    }

    type EntityTombstone struct {
        EntityID string
        ZoneID   string
        Revision EntityRevision
    }

    func (s *State) EnsureEntityRevisionAvailableLocked()

    func (s *State) CommitEntityMutationLocked(
        at time.Time,
        mutation EntityMutationSet,
    ) EntityVersion

    func (s *State) CommitEntityRemovalLocked(
        at time.Time,
        entityID string,
        zoneID string,
    ) EntityTombstone

Exact names may follow repository style, but the safe-integer bound, world-lock ownership, one-allocation shared assignment, stable timestamp, no-wrap behavior, and detached tombstone are required.

`RuntimePlayer`, `RuntimeMonster`, and `LootContainer` each retain:

    ReplicationVersion EntityVersion `json:"-"`

Do not include it in persistence payload hashing. Deep copies retain it.

In `server/internal/protocol`, complete projections contain:

    type PlayerSnapshot struct {
        Revision world.EntityRevision `json:"revision"`
        // Existing public player fields.
    }

    type MonsterSnapshot struct {
        Revision world.EntityRevision `json:"revision"`
        // Existing monster fields.
    }

    type LootContainerSnapshot struct {
        Revision        world.EntityRevision     `json:"revision"`
        ContainerID     string                   `json:"containerId"`
        ZoneID          string                   `json:"zoneId"`
        SourceMonsterID string                   `json:"sourceMonsterId"`
        Position        world.Position           `json:"position"`
        Items           []world.LootItemInstance `json:"items"`
    }

Use typed player, monster, and loot removal payloads with exact identifiers, zone, and revision. `MonsterStatePayload` contains non-nil `Monsters` and `Removed` slices.

Mutation result types return detached exact post-mutation entities. Adapt names to each package, but do not return resident pointers. A combat result that changed state must make the relevant copies available to the protocol builder:

    type PlayerAttackOutcome struct {
        AttackResult         protocol.AttackResultPayload
        PlayerState          *world.RuntimePlayer
        MonsterState         *world.RuntimeMonster
        CreatedLootContainer *world.LootContainer
        // Existing progression/presentation fields.
    }

Apply the equivalent rule to monster attacks, spell casts, status-effect ticks, spell creation, NPC healing, item actions, quest completion, movement, lair lifecycle, and loot pickup.

In `client/src/game-new/replication/EntityRevisionLedger.ts`, expose a narrow pure API equivalent to:

    export type EntityKind = "player" | "monster" | "loot";

    export class EntityRevisionLedger {
      acceptUpsert(kind: EntityKind, id: string, revision: number): boolean;
      acceptRemoval(kind: EntityKind, id: string, revision: number): boolean;
      acceptCorrection(playerId: string, revision: number): boolean;
      prepareSnapshot(snapshot: WorldSnapshotMessage["payload"]): SnapshotRevisionBaseline;
      replaceSnapshot(baseline: SnapshotRevisionBaseline): void;
      clear(): void;
    }

Validation is runtime validation, not only TypeScript typing. `prepareSnapshot` does not mutate current maps. Tests may expose read-only inspection helpers, but production callers must not mutate the maps.

`GameClient` owns the ledger and the only authoritative entity-application methods. Controllers receive already-applied state or presentation-only messages. `GameScene` retains rendering ownership; `LootController` retains selection/modal ownership.


Revision note (2026-07-28 22:44Z): Created the initial self-contained Stage 3 ExecPlan after reviewing the revised roadmap, completed ExecPlans 11 through 13, the current server and browser implementation, and the user’s design decisions. The plan fixes the world-owned safe-integer revision model, logical mutation boundaries, stable projection time, complete reusable projections, explicit typed tombstones, same-ID respawn, snapshot map replacement, correction equality, mixed-message state gating, invalid-revision terminal recovery, comprehensive adversarial tests, and strict exclusions for Stages 4 through 6. No application implementation was made.
