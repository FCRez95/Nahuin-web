# Order replicated entities by authoritative world revision

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 3, “Authoritative entity revisions,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md`, the completed runtime persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, the completed terminal-session and snapshot-bootstrap work in `.agent/13-message-delivery-stage2-terminal-session-restart.md`, and the completed realtime protocol normalization in `.agent/13.5-message-delivery-protocol-normalization.md`. ExecPlan 13.5 established complete self/public-player, monster, and loot projections; state-free presentation; private results; explicit removals; and the intended logical publication-group boundaries. Its implementation left two periodic boundaries incomplete—monster movement and lair slot lifecycle—which this plan finishes before assigning revisions. The relevant contracts are repeated here so a contributor can execute this plan from the current working tree without remembering prior conversations.


## Purpose / Big Picture

After this work, one live `GameClient` will converge on the newest authoritative self-player, public-player, monster, and loot state even when concurrent server producers enqueue messages in a different order from the world mutations that created them. Every normalized replicated-entity publication group receives a positive process-lifetime revision while the world lock is held. The complete `SelfPlayerState`, `PublicPlayerState`, `AuthoritativeMonsterState`, and `LootContainerSnapshot` projections caused by that group carry the same revision. An actual removal carries a revisioned tombstone, which is a statement that an entity ceased to exist at a particular revision. The browser remembers the newest accepted revision separately for each projection kind and identifier and refuses older upserts and removals.

The visible example is two players attacking one monster. If attack A commits monster revision 101 and attack B commits revision 102, but B reaches a recipient outbox first, the browser applies revision 102 and later refuses A’s revision-101 `monster_state` instead of restoring health. A delayed revision-101 upsert also cannot resurrect a monster removed at revision 102. When a lair legitimately creates the same monster identifier again at revision 103, the browser accepts it and replaces the remembered tombstone with the new live state. The separate state-free attack presentations may still render in FIFO delivery order; they never participate in or bypass the authoritative revision ledger.

Fresh login still creates a completely new browser and server session. The first `world_snapshot` seeds empty client revision maps. A zone-transition snapshot is different: it is applied by the existing live `GameClient`, so it replaces the old-zone player, monster, and loot revision maps with the complete new baseline. Invalid, missing, fractional, nonpositive, or JavaScript-unsafe revisions make the current authoritative stream untrustworthy. They follow Stage 2’s existing terminal application-failure path: destroy the old game runtime, show the blocking terminal modal, and require a return to character selection and a fresh login.

One accepted zone transition is one mutation even though it publishes to two scopes. Its old-zone `player_left`, destination player version, owner snapshot, and new-zone `player_joined` share one revision. Likewise, a movement tick creates one group per changed zone and one lair slot transition creates one removal or respawn group. These exact boundaries let the browser compare common causes without treating an outer game-loop tick as one mutation.

A contributor can demonstrate the completed behavior with deterministic Go and Vitest tests. The tests force a later world mutation group to be delivered first, deliver old upserts after newer state, deliver old upserts after tombstones, deliver delayed tombstones after legitimate same-ID reappearance, and apply a transition snapshot over populated revision maps. Every case must converge to the newest state. A controlled transport test must also prove that revisions originate under the world lock with the exact detached publication facts rather than from enqueue order. Position correction remains a narrow ordered repair outside these comparisons.


## Progress

- [x] (2026-07-28 22:44Z) Read `.agent/PLANS.MD`, the Stage 3 roadmap definition and direction checks, completed ExecPlans 11 through 13, the current world mutation and copy paths, combat and periodic mutation paths, protocol builders, Stage 2 publication/bootstrap routing, persistence removal/restoration lifecycle, browser message application, local movement prediction, scene entity stores, loot interaction ownership, and terminal application-failure behavior.
- [x] (2026-07-28 22:44Z) Recorded a clean planning baseline at `3ea7a92` on branch `quests-npc`: focused world, combat, protocol, persistence, and transport tests pass; all 27 client test files and 87 client tests pass.
- [x] (2026-07-28 22:44Z) Resolved the design discussion: use one world-owned process-lifetime safe-integer clock; allocate one revision per logical atomic mutation and share it among the replicated entities changed by that mutation; compare per entity kind and identifier; retain revisioned absence after tombstones; accept a higher-revision same-ID reappearance; reset relevant maps on complete snapshots; distinguish future visibility exit from authoritative removal; and terminate the disposable session on invalid revision.
- [x] (2026-07-28 22:44Z) Created this implementation-ready Stage 3 ExecPlan without changing application code, tests, protocol payloads, database schema, or documentation.
- [x] (2026-07-29 04:15Z) Revised this plan against completed ExecPlan 13.5: attach revisions only to normalized self/public-player, monster, loot, snapshot, and removal authority; preserve its detached action groups and intended periodic group boundaries; keep presentation and private results revision-free; and keep position correction outside the entity ledger.
- [x] (2026-07-29 08:18Z) Re-audited the completed 13.5 implementation and revised this plan: identified missing detached monster-movement and per-slot lair groups; preserved exact restored-player detachment and total protocol builders; selected one shared transition revision for old-zone departure and new-zone arrival; removed obsolete restoration and loot observations; refreshed the baseline and source audits; and added a full Go compilation gate to Milestone 1.
- [x] (2026-07-29 08:56Z) Milestone 1: completed deterministic detached movement-per-zone and lair-per-slot publication boundaries; added the world-owned safe-integer entity clock, runtime versions, revisioned tombstones, exact restoration, explicit player-effect expiration, and the normalized player/monster/loot mutation audit. Focused world/combat tests and the full Go suite pass.
- [x] (2026-07-29 08:56Z) Milestone 2: projected revisions through every normalized self/public-player, monster, loot, snapshot, and removal shape; routed exact world tombstones and restoration results; retained total projection builders; and proved reversed enqueue preserves world-assigned revisions.
- [x] (2026-07-29 08:56Z) Milestone 3: added one `GameClient`-owned per-kind/per-ID revision ledger, strict runtime validation, explicit-tombstone ordering, complete snapshot replacement, same-ID reappearance, and ledger cleanup on destroy.
- [x] (2026-07-29 08:56Z) Milestone 4: added real-dispatch adversarial tests for stale/equal/newer self, public-player, monster, and loot authority; kept presentation and position correction independent; and proved invalid authority reaches the existing terminal application gate.
- [x] (2026-07-29 09:19Z) Milestone 5: updated all five required documents; interpreted the mutation, projection, client-seam, periodic-group, restoration, wire-revision, and counter-separation audits; ran `gofmt`, `go vet`, focused normal tests, the full Go suite normally and under the race detector, all 121 client tests, and the production build; and recorded the accepted implementation.


## Surprises & Discoveries

- Observation: Stage 1 FIFO preserves enqueue order, not mutation order.
  Evidence: each WebSocket handler and the game loop may hold the shared side of `Server.routePublicationMu` concurrently. World mutation is serialized by `world.State.mu`, but a producer can release the world lock and pause before projection or enqueue while a later producer commits and enqueues first. Revisions must therefore be captured with state under the world lock.

- Observation: Three existing numbers are deliberately unsuitable for replicated entity order.
  Evidence: Gate P’s per-player persistence revision orders durable saves; Stage 2’s per-connection route generation rejects stale bootstrap callbacks; and the outbox timestamp/sequence describes volatile admission. None is a process-wide world-mutation clock, and none may be reused by this stage.

- Observation: ExecPlan 13.5 already made ordinary `monster_state` upsert-only.
  Evidence: `GameScene` keeps complete authoritative monster state independently from render views, and `monster_removed` is the only incremental deletion signal. Stage 3 adds ordering to those existing paths instead of redefining omission semantics.

- Observation: monster lairs delete and later recreate the same stable identifier.
  Evidence: `server/internal/world/monster_lairs.go::UpdateMonsterLairs` deletes a dead slot’s monster, waits for its respawn deadline, then assigns a newly created monster at the same `slot.MonsterID`. The deletion and later upsert need different authoritative revisions. Changing monster identifiers would still require removing the old identifier and would ripple through targeting, slot ownership, loot source identifiers, tests, and diagnostics.

- Observation: normalized authority now has a small, auditable browser entry surface.
  Evidence: the baseline, `self_player_state`, public player lifecycle/state, `monster_state`, `monster_removed`, and loot lifecycle own replicated state. Combat, magic, NPC, item, quest, and progression controllers retain only presentation, correlation, and private read-model behavior. Revisions can therefore gate the authoritative projection paths without teaching presentation controllers about entity order.

- Observation: ExecPlan 13.5 already separates revision candidates from presentation and private correlation.
  Evidence: attacks, spells, effects, death, and healing publish state-free presentation; request IDs, cooldowns, prepared-spell details, summaries, and quest journals remain direct; and normalized complete self/public-player, monster, and loot projections are published separately from exact detached mutation groups. Stage 3 must revision those authority frames without recombining their roles.

- Observation: local movement correction no longer belongs in the entity revision ledger.
  Evidence: `self_player_state` is deliberately position-free after the baseline, accepted movement is not echoed to its mover, and `player_position_correction` contains only authoritative position plus a reason. It cannot advance or roll back health, mana, level, movement basis, or effects, so FIFO control ordering is sufficient and equal-revision correction logic would recreate coupling that normalization removed.

- Observation: the same `GameClient` applies more than the initial snapshot.
  Evidence: Stage 2 uses `world_snapshot` for both initial entry and successful RookGuard zone transition. Initial login seeds empty maps. Transition and any future same-zone rebaseline replace already-populated maps. The snapshot application gate prevents earlier frames from applying behind the new baseline.

- Observation: normalized player projection already derives detached realtime facts at the mutation boundary.
  Evidence: `PlayerRealtimeFactsAt` captures maximum HP, maximum mana, equipment-adjusted pre-transient movement basis, and active effects at one explicit time. Stage 3 attaches the revision and stable projection timestamp to that existing detached fact rather than rebuilding it in protocol encoding.

- Observation: two periodic publication-group guarantees described by ExecPlan 13.5 are not implemented.
  Evidence: `server/internal/world/monster_movement.go::UpdateMonsterMovement` returns only a boolean, after which `server/internal/transport/gameloop.go` rereads every monster in every zone. `UpdateMonsterLairsWithChanges` returns one aggregate set of upserts and removals rather than one group per slot transition, and transport uses the aggregate only to trigger later zone rereads. Because other producers may hold `routePublicationMu.RLock()` concurrently, those rereads are neither exact detached outcomes nor valid future revision boundaries.

- Observation: persistence fallback already exposes `LeaveResolution.RestoredPlayer`, but it is copied from the pre-restoration snapshot.
  Evidence: `Coordinator.ResolveLeave` calls the error-only `RestorePlayerFromPersistence` and then assigns `restoredSnapshot.Player` to the resolution. This is equivalent today, but once restoration assigns a new replication version, only a detached value returned by the restoration call can represent the exact newly installed player.

- Observation: normalized protocol projection builders are total mappings.
  Evidence: `SelfPlayerToSnapshot`, `SelfPlayerToState`, `PlayerToPublicState`, `MonsterToAuthoritativeState`, and `LootToSnapshot` return values without content lookup or errors. Revision validity must be guaranteed by the world-owned committed publication group rather than reintroducing a fallible post-commit protocol step.

- Observation: one accepted zone transition changes one canonical player but produces authority in two route scopes.
  Evidence: `MovePlayerToZone` atomically changes zone and position under one world lock, while transport sends `player_left` to the old zone, a snapshot to the mover, and `player_joined` to the new zone. These are projections of one mutation and need one shared revision, not two separately allocated lifecycle revisions.

- Observation: the browser already has the correct terminal recovery mechanism for invalid revisions.
  Evidence: an exception or rejected promise from `GameClient.handleServerMessage` terminalizes `ServerMessageApplicationGate`, `GameConnection` reports `application_failed`, and `GameClientPageSession` destroys the old client before mounting the return-only terminal modal. Stage 3 should use this path, not add in-place resynchronization or automatic reconnect.

- Observation: loot creation needs two distinct insertion surfaces.
  Evidence: ordinary setup insertion is its own logical live-entity mutation, while combat-created loot must share the attack/spell/status group revision with the changed monster and any changed player. `State.AddLootContainer` now performs standalone versioned insertion; combat inserts under its already-held world lock and includes the new container in the enclosing group commit.

- Observation: exact projection comparison is necessary before revision preflight on mixed private/realtime mutations.
  Evidence: quest completion can award experience without changing level or another normalized self/public field. Staging the candidate player and comparing complete projections lets private-only completion proceed without consuming or requiring entity-clock capacity, while an actual normalized change still preflights before resident state is touched.

- Observation: local transport integration tests that use `httptest.NewServer` require listener permission in the managed sandbox.
  Evidence: focused non-listener transport tests pass in the sandbox, while the save-and-leave WebSocket test fails at `listen tcp6 [::1]:0: bind: operation not permitted`. The exact full commands are rerun with the documented local-listener permission rather than replaced with mock-only evidence.

- Observation: the final source audits preserve all separation boundaries.
  Evidence: production game-loop transport calls `UpdateMonsterLairsWithChanges` and `UpdateMonsterMovement` directly and never follows them with `MonsterZoneIDs` or `MonsterCopiesInZone`; restoration join publication reads `LeaveResolution.RestoredPlayer`; production scene/loot authority callers are the private `GameClient` application seams; `lastEntityRevision`, `persistenceRevision`, `routeGeneration`, and `admittedAt` remain disjoint; and protocol `revision` fields are copied only from world entity versions or tombstones.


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

- Decision: allocate once per normalized logical publication group and assign that revision to every replicated projection changed by that group.
  Rationale: ExecPlan 13.5 defines the future revision boundaries. One attack may change self/public player, monster, and newly created loot authority as one committed group. Sharing the revision expresses that common cause and remains unambiguous because clients compare only within one projection kind and identifier. Independent attacks processed under one outer lock still receive independent revisions.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: finish the two missing 13.5 periodic group boundaries before versioning their mutations.
  Rationale: monster movement must return one detached group per changed zone per simulation tick, with all changed monsters in that zone sharing one future revision. Lair processing must return one detached group per slot transition. A later resident zone recopy or one aggregate lair result cannot identify the exact state and revision caused by each mutation. This corrective work belongs at the start of Milestone 1 because it is required by Stage 3 and does not change the normalized wire ownership established by 13.5.
  Date/Author: 2026-07-29 / Codex.

- Decision: treat one accepted zone transition as one logical publication group with one shared revision.
  Rationale: `MovePlayerToZone` atomically changes one canonical player once. The old-zone `player_left` tombstone, the destination player version, the mover’s self snapshot, and the new-zone `player_joined` all describe that same mutation and carry revision R. Other entities in the destination snapshot retain their own versions. One allocation also permits exhaustion to fail before any transition field changes; two independent commit helpers could not provide that atomic guarantee.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: advance replication revision only when a normalized replicated projection or entity lifecycle changes.
  Rationale: private inventory, coins, quest journal, skills, equipment, selected target, prepared spell, cooldown, request correlation, and persistence metadata are not realtime player projection fields. Their existing direct summaries and Gate P durability remain separate. If a mutation changes self facts, public render/collision facts, monster or loot authority, or lifecycle, the matching normalized projection receives the group revision.
  Date/Author: 2026-07-28 / Codex.

- Decision: capture a stable entity-version timestamp with the revision and reuse normalized realtime facts.
  Rationale: `PlayerRealtimeFactsAt` already computes resource maxima, movement basis, and active effects at one explicit time. Store that time with the entity version and build revisioned self state from the detached facts rather than encoding against wall-clock time. A periodic authoritative expiration pass removes expired effects, assigns a newer revision, and publishes a new complete self projection.
  Date/Author: 2026-07-28 / Codex.

- Decision: restoration returns the exact newly versioned detached player through the existing `LeaveResolution.RestoredPlayer`.
  Rationale: once `RestorePlayerFromPersistence` assigns a new live version, the pre-removal persistence copy and any later `PlayerCopy` are both wrong publication sources: the former lacks the new version and the latter may observe a later mutation. Returning the newly installed copy from the locked restoration operation preserves the exact-detachment guarantee.
  Date/Author: 2026-07-29 / Codex.

- Decision: authoritative protocol projection builders remain total after world validation.
  Rationale: revision capacity, version validity, required identifiers, and group membership are preflighted and committed under the world lock. Mapping that verified detached group into protocol shapes cannot fail or perform resident lookup. Baseline assembly may reject an invalid complete cut before route admission, but an already committed shared publication never becomes an ordinary action failure or a per-recipient builder failure. An impossible post-commit shared-authority invariant is process-fatal so every disposable session restarts rather than leaving an unknown subset stale.
  Date/Author: 2026-07-29 / Codex.

- Decision: keep persistence revisions, persistence lifecycle generations, route generations, and delivery timestamps separate.
  Rationale: they describe durable save order, ownership callbacks, bootstrap attempts, and volatile queue age respectively. Reusing any of them would make unrelated scheduler behavior appear to be authoritative world order.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: put `revision` on `SelfPlayerSnapshot`, `SelfPlayerState`, `PublicPlayerState`, `AuthoritativeMonsterState`, and `LootContainerSnapshot`.
  Rationale: every normalized authority candidate must carry its mutation order. The world baseline owner uses `SelfPlayerSnapshot`; ordinary owner refreshes use the position-free `SelfPlayerState`; observers use the deliberately minimal `PublicPlayerState`; and monster/loot candidates remain complete for their audiences.
  Date/Author: 2026-07-28 / Codex.

- Decision: do not add revisions to presentation, private result, read-model notification, cue, or correction payloads.
  Rationale: those roles contain no replicated entity authority after ExecPlan 13.5. Presentation remains state-free, private results retain correlation and private UI behavior, and `player_position_correction` repairs only predicted position. Stage 4 may assign each role a different delivery class without redesigning revision semantics.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: remember revisions by projection kind and identifier, not by producer or message family.
  Rationale: self and public player projections intentionally expose different authority. One monster or loot record must dominate every normalized path that can upsert or remove that entity, while presentation never consults the ledger.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: ignore a valid older authoritative projection, ignore an ordinary equal revision as a duplicate, accept a valid newer revision, and allow gaps.
  Rationale: unrelated world mutations consume the global counter, so contiguity is neither expected nor required. The server contract requires one entity at one revision to project identical authoritative data for a given audience.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: keep `player_position_correction` outside entity revisions.
  Rationale: the correction is position-only and self state is position-free. Applying it cannot regress any revisioned self fact, so the current ordered control path can repair local prediction without an equal-revision exception or complete mixed player projection.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: use revisioned tombstones for actual player, monster, and loot removals, and revision the existing zone-scoped `player_left` lifecycle transition.
  Rationale: the client must retain “absent at revision R” so an older upsert cannot recreate an entity. A player leaving one zone also needs a revisioned scope removal so a delayed old-zone move cannot recreate it there. Stage 5’s future radius-based visibility exit remains a different operation and will clear a visibility cycle rather than create an authoritative tombstone.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: keep stable monster lair slot identifiers across respawn.
  Rationale: a higher-revision upsert safely replaces the lower-revision tombstone. Adding incarnation counters would not remove the need to delete the old identifier and would complicate targeting, lair ownership, loot source references, tests, and operations.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: do not retain a server-side tombstone journal in Stage 3.
  Rationale: current ordered delivery never silently drops an accepted lifecycle frame; unsafe admission ends the connection. A fresh or transitioned client receives a complete snapshot baseline, where absence is authoritative. Durable replay and resumable sessions are not current roadmap behavior.
  Date/Author: 2026-07-28 / Codex.

- Decision: preserve normalized upsert-only monster batches and explicit removal, then revision both.
  Rationale: ExecPlan 13.5 already removed omission-as-deletion. Complete snapshots remain replace-all, ordinary `monster_state` candidates are complete per entity, and `monster_removed` becomes the revisioned tombstone.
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

Stage 3 is complete. World mutations carry process-lifetime safe-integer versions; periodic and action publication groups are exact and detached; normalized protocol candidates and typed tombstones project those versions; restoration publishes the exact newly installed player; and one `GameClient` ledger rejects stale authority while complete snapshots replace its baseline. Older/equal state, delayed tombstones, same-ID respawn, private/presentation independence, position-only correction, invalid revision, transition reset, reverse enqueue, exhaustion, and persistence isolation all have focused coverage.

The final acceptance matrix is green: `gofmt -l .` is empty, `go vet ./...` passes, focused server tests pass, `go test ./...` passes, `go test -race ./...` passes, all 32 client test files and 121 tests pass, and `npm run build` succeeds. The only output warnings are the pre-existing npm unknown `store-dir` configuration warning and Vite’s large-chunk advisory. No database migration or Stage 4 through Stage 6 behavior was introduced. Current limitations remain deliberate: revisions reset with the process and disposable sessions, there is no replay/tombstone journal or interest management, and delivery remains FIFO and non-coalescing.


## Context and Orientation

Nahuin has a Go authoritative server under `server`, a TypeScript/Pixi browser under `client`, and Supabase persistence under `supabase`. This stage changes the Go world, combat, protocol, transport, and browser client. It requires no database migration and must not place replication revisions in Gate P’s saved character payload.

An “entity revision” is a positive process-lifetime integer that orders normalized replicated self-player, public-player, monster, and loot authority. An “upsert” is a complete projection for one audience that creates the client entity if absent or replaces its current authoritative fields if present. A “tombstone” is a revisioned removal record. “Complete” does not mean exposing private inventory, coins, quest journal, equipment, skills, magic-build data, request correlation, or cooldown to observers. A “logical publication group” is the detached authoritative state/lifecycle result of one accepted gameplay action or one independently meaningful periodic entity update, even if an implementation happens to process several groups under one outer world-lock acquisition.

`server/internal/world/state.go` defines `State` and its single `sync.RWMutex`. `RuntimePlayer` is in `state_players.go`, `RuntimeMonster` is in `state_monsters.go`, and `LootContainer` is defined with the loot model and managed in `state_loot.go`. Add the revision allocator and common version/removal types in a focused file such as `server/internal/world/state_replication.go`. The allocator is protected by `State.mu`; do not use an independent atomic counter because state and version must commit together.

The normalized player projections are `SelfPlayerSnapshot`, position-free `SelfPlayerState`, and minimal `PublicPlayerState` in `server/internal/protocol/player_state_messages.go`. `AuthoritativeMonsterState` and `MonsterRemovedPayload` are in `monster_state_messages.go`; protocol-owned `LootContainerSnapshot` and explicit loot removal already exist. Add `revision` to these authority shapes without changing their privacy or completeness boundaries.

Stage 2’s `world.ZoneSnapshotCopies` in `state_snapshot.go` captures the owner, visible players, monsters, NPCs, and loot under one world read lock. Once runtime copies contain versions, this operation naturally captures matching state and revision. `BuildWorldSnapshot` must validate every required version and project it without allocating or changing a revision.

The server’s publication boundary is `Server.routePublicationMu`. WebSocket mutation handlers generally acquire its shared side before entering world mutation and retain it through gameplay publication. The game loop does the same for one tick. Initial entry and transition snapshot cuts acquire its exclusive side. Keep this ordering. Entity revision allocation happens under the nested world lock. JSON encoding, route selection, bootstrap append, and outbox admission remain outside the world lock. No socket wait occurs under either lock.

World and combat mutation paths are distributed. ExecPlan 13.5 implemented detached logical publication groups for player and monster attacks, spell combat, monster status processing, and direct player actions. Player position, zone, items, NPC healing, quests, magic, and loot live under `server/internal/world`. Player and monster combat, spell combat, and monster status effects live under `server/internal/combat` and explicitly acquire `State.Lock`. Monster movement and lair lifecycle live under `server/internal/world`, but their current results are not yet revision-ready: movement returns only a boolean and lairs return one aggregate result. Milestone 1 first finishes those two boundaries, then Stage 3 attaches one revision to every existing or newly completed group and audits every normalized projection field.

For self players, this includes entry/restoration, zone, HP, mana, level, movement basis, and active effects. For public players, it includes lifecycle, zone, position, level, name, and alive state. For monsters, it includes creation, deletion, respawn, position, HP, state, and active effects. For loot, it includes creation, item removal/update, and deletion. A no-op or rejected action does not allocate. Several projections changed by one accepted action share one revision.

Some durable player mutations change only private fields: coins, inventory, equipment, skills without public-level change, quest journal, magic paths, selected target, prepared spell, or cooldown bookkeeping. Gate P still advances its persistence revision as today. Stage 3 does not require a realtime entity revision solely for those private-only changes. If a path also changes normalized self or public authority, allocate one entity revision for the existing detached publication group.

Player buffs still need stable projection time. Store authoritative `ChangedAtUnix` in the runtime entity version and pass it to `PlayerRealtimeFactsAt`; do not let protocol encoding choose wall-clock time, prune state, or advance revisions. Add or extend periodic effect expiration as an explicit mutation that allocates a newer revision and returns complete detached self/public facts as required.

Stage 2 persistence removal is in `state_persistence.go::RemovePlayerForPersistence`. Extend its returned in-process snapshot with the removal tombstone needed by transport, but keep that metadata out of the database payload and canonical persistence digest. Change `RestorePlayerFromPersistence` to allocate a new live player version and return the exact newly installed detached `RuntimePlayer`. When the coordinator restores inside `ResolveLeave`, it propagates that returned value through the existing `LeaveResolution.RestoredPlayer`. Transport builds `player_joined` directly from the resolution and never calls `PlayerCopy` or reuses the old pre-removal copy.

Monster lairs are in `monster_lairs.go`. `UpdateMonsterLairsWithChanges` currently returns aggregate `Upserts` and `Removals`; replace that aggregate publication contract with an ordered slice containing one detached group per transitioned slot. Deleting a dead or invalid slot entry allocates one removal revision and returns its tombstone group. Recreating the same slot identifier later allocates a newer live version and returns its detached upsert group. Monster movement returns one detached group per changed zone per simulation tick, assigns one shared version to every changed monster in that zone, and captures those copies before releasing the world lock. Transport publishes these exact groups and no longer uses movement/lair change flags to recopy every zone.

A zone transition is one combined group. Under the same `MovePlayerToZone` lock, preflight one revision, change the canonical player, assign revision R to that player, and create an old-zone player tombstone with R. The mover’s destination snapshot and new-zone `player_joined` project that same player version. Destination snapshot entities unrelated to the transition retain their existing revisions.

Protocol projection functions remain total over these verified detached values. World mutation code preflights revision capacity and constructs a valid versioned group under the lock. Snapshot-copy validation rejects an unversioned baseline before route admission. Protocol mapping may deep-copy but does not return a version-validation error, read resident state, allocate, or choose a new timestamp.

Loot pickup is in `state_loot.go` and its handler is in `websocket_handlers.go`. A surviving container receives a newer complete version. An emptied container returns a tombstone containing its identifier, zone, and removal revision. The handler uses `broadcastJSONToZoneAlreadyHeld` for both update and removal. It does not add distance filtering.

The browser protocol union is in `client/src/shared/types.ts`. Add a pure `EntityRevisionLedger` under `client/src/game-new/replication`. It is owned by one `GameClient`, contains separate self-player, public-player, monster, and loot maps, validates safe integer revisions at runtime, decides upsert/removal admission, and atomically prepares replacement maps for a complete snapshot. Destroying the `GameClient` discards it.

`GameScene` owns rendered players and monsters. `LootSceneController` owns rendered loot, while `LootController` owns selected loot/item identity and the modal. Keep those ownership boundaries. `GameClient` decides revision admission first, then delegates an accepted complete projection or removal. A loot tombstone must still close or refresh the selected-loot interaction through `LootController`.

`BattleController`, `MagicController`, and `NPCActionController` already expose presentation/private behavior without authoritative scene writes. Keep that boundary. Stage 3 adds ledger checks only to baseline, normalized state, lifecycle, and removal application; level/skill cues, quest and private refresh behavior, combat/spell/healing presentation, and correlation do not consult or mutate the entity ledger.

Snapshots require up-front validation. Before awaiting map loading or changing any scene, selection, or revision map, validate positive safe revisions, nonempty identifiers, exact zone where applicable, and duplicate player/monster/loot identifiers. Build candidate revision maps. After the scene and loot baseline apply successfully, replace the ledger with those candidates. If validation or application fails, throw so the Stage 1 application gate terminalizes the session. NPCs remain outside Stage 3 revisions.


## Scope Boundaries

This plan includes completion of detached monster-movement groups per changed zone and lair groups per transitioned slot; a process-lifetime world entity clock; safe-integer validation and exhaustion behavior; stable entity-version timestamps; revision fields on normalized self/public-player, monster, and loot projections; revisioned public-player, monster, and loot removals; one shared zone-transition revision; exact restored-player detachment; same-ID monster reappearance; total protocol projection builders; one `GameClient` ledger; snapshot seed/replacement; ordinary upsert/removal admission; player-effect expiration as an explicit mutation; reuse of exact mutation/publication groups; adversarial tests; and documentation.

This plan does not use Gate P’s persistence revision, lineage, digest, lifecycle ticket, or database columns for replication. It does not persist entity revisions, add a database migration, add a multi-process lease, or keep a durable tombstone journal. Restarting the server terminates old connections and starts a new process lifetime.

This plan does not add Stage 4 semantic delivery metadata, latest-state table, ordered reservation, ephemeral TTL, priority, fair scheduling, global delivery-memory budget, queue replacement, or state dropping. Existing messages remain FIFO and non-coalescing. Payload role remains independent from future delivery class.

This plan does not add Stage 5 quadrants, exact-radius interest, visible-entity sets, visibility entry/exit, hysteresis, or distance filtering. Existing global, direct, and zone routing remains. A future visibility exit is not an authoritative tombstone: Stage 5 will remove the local projection and that visibility cycle’s revision record, purge queued state, and require a complete entry projection before ordinary updates.

This plan does not add Stage 6 inbound queues, rate limits, command IDs, payload hashes, duplicate-result caches, retries, or exactly-once claims. The reader remains serial per connection.

This plan does not revision static NPC projections, presentation events/cues, position correction, private character summaries, quest journals, merchant summaries, operation results, refresh hints, or prepared-spell/cooldown UI state. It does not expose private player state to observers. It does not replace Stage 2’s complete-session restart with in-place resynchronization.


## Plan of Work

### Milestone 1: Complete publication boundaries, add the world clock, and version every authoritative mutation

Begin by correcting the two unfinished 13.5 periodic boundaries before adding revision fields. Change `server/internal/world/monster_movement.go::UpdateMonsterMovement` to process zones and monster identifiers deterministically and return one detached publication group per changed zone per simulation tick. Each group contains its exact zone, mutation time, and deep copies of only the monsters whose position or lifecycle state changed. Capture the group under the world lock. Different zones are independent groups and receive revisions in sorted zone order. Change `server/internal/world/monster_lairs.go::UpdateMonsterLairsWithChanges` to return one ordered group per slot transition rather than one aggregate upsert/removal result. Preserve the existing deterministic lair/location/slot traversal. Each group represents exactly one deletion, invalid-entry removal, or respawn and contains its route zone plus either a detached removal fact or one complete detached monster.

Update `server/internal/transport/gameloop.go` to consume those groups directly. Remove the boolean/aggregate condition that calls `MonsterZoneIDs` and `MonsterCopiesInZone`. A movement group publishes only its changed monsters to its exact zone. A lair removal group publishes one explicit removal, and a respawn group publishes its exact complete upsert. Add tests with changes in multiple zones and multiple lair slots. Prove movement returns one group per changed zone, multiple changed monsters in one zone remain in one group, every lair slot transition remains separate and ordered, a respawn can move in a later group during the same outer tick, and a later concurrent mutation cannot alter a group’s detached copies.

Create `server/internal/world/state_replication.go`. Define `EntityRevision` as a `uint64`-backed type, `MaxEntityRevision` as `(1 << 53) - 1`, `ErrEntityRevisionExhausted`, an `EntityVersion` containing `Revision` and `ChangedAtUnix`, and an `EntityMutationSet` containing player, monster, and loot pointers. Add the last allocated revision to `State`; zero means no revision allocated.

Provide locked helpers equivalent to:

    func (s *State) EnsureEntityRevisionAvailableLocked()

    type EntityRemovalIntent struct {
        EntityID string
        ZoneID   string
    }

    type EntityPublicationMutation struct {
        Entities EntityMutationSet
        Removals []EntityRemovalIntent
    }

    type EntityPublicationCommit struct {
        Version    EntityVersion
        Tombstones []EntityTombstone
    }

    func (s *State) CommitEntityPublicationGroupLocked(
        at time.Time,
        mutation EntityPublicationMutation,
    ) EntityPublicationCommit

    func (s *State) CommitEntityMutationLocked(
        at time.Time,
        mutation EntityMutationSet,
    ) EntityVersion

`CommitEntityPublicationGroupLocked` allocates once, records a positive millisecond timestamp, deduplicates repeated pointers and removal intents, assigns the same version to every nonnil target, and creates every tombstone with that revision. It rejects a group with neither entities nor removals. `CommitEntityMutationLocked` may remain as a convenience wrapper for entity-only groups; a removal-only convenience wrapper is also permitted. All helpers require the caller to hold the world write lock. Callers must call `EnsureEntityRevisionAvailableLocked` before changing any canonical field in that group so exhaustion occurs before partial mutation. The commit helper checks again defensively. Never wrap. `MovePlayerToZone` uses the combined helper so its canonical player and old-zone tombstone share one allocation.

Add `ReplicationVersion EntityVersion` with `json:"-"` to `RuntimePlayer`, `RuntimeMonster`, and `LootContainer`. Preserve it in deep-copy helpers. Do not add it to persistence JSON or database hashing. Add focused tests proving the first revision is one, revisions increase globally across kinds, one action assigns one shared revision to several entities, duplicate pointers do not allocate twice, no-op callers do not allocate, copies retain versions, and exhaustion panics or otherwise fails closed before canonical state changes.

Assign an initial live version when a player is added for authenticated or development entry, when monster lairs install initial monsters, and when any existing setup path adds loot. `AddOrUpdatePlayer` must allocate for a successful canonical add or replacement. Change `RestorePlayerFromPersistence` from an error-only operation to return the exact detached newly installed `RuntimePlayer`; assign its new version under the same lock rather than restoring the pre-removal version. Update `RuntimePersistenceWorld`, the coordinator, fakes, and every restore call site. `ResolveLeave` places the returned value in `LeaveResolution.RestoredPlayer`. A snapshot builder must never repair an unversioned resident entity.

Audit and version normalized player authority: entry/restoration/removal, accepted movement and zone transition, HP and mana changes, level changes, alive-state changes, movement-basis changes, and active-effect application/refresh/expiration. Private-only equipment, inventory, skill, quest, magic, correlation, prepared-spell, and cooldown mutations do not receive a realtime revision unless they also change a normalized self/public projection. Reuse the detached exact post-mutation player and computed facts already carried by publication groups; do not recopy the resident player after releasing the mutation call. For zone transition, assert that old-zone tombstone, newly versioned canonical player, self snapshot owner, and new-zone public join all use one revision, while unrelated destination snapshot entities keep their prior revisions.

Audit and version canonical monster changes: initial creation, movement/state transition, direct and spell damage, death state, active-effect application/tick/expiration, push, lair deletion, and same-ID respawn. One player attack or spell action shares its revision across the monster, any changed public player projection, and any created loot. Each independently processed attack gets its own revision even when `ProcessPlayerAutoAttacks` holds one outer lock.

Audit and version loot creation, update, and removal. Stage candidate mutations before touching resident state where practical. A pickup that changes only private player inventory and the loot container versions only the loot entity; a consumable use that changes self HP and possibly public alive state versions the player projection group. Return deep detached loot copies and removal tombstones.

Add explicit player-effect expiration processing. It filters expired stored player effects under the world lock, assigns one new revision to each independently changed player, and returns detached realtime facts for self publication plus public state only if a public field changed. Use `ReplicationVersion.ChangedAtUnix` when computing facts so the same player/revision produces the same projection at any later encode time. Test an effect before and after expiration, repeated projection of one revision at different wall times, and a newer expiration revision.

At the end of this milestone, movement and lair publication are exact and revision-ready; every resident player, monster, and loot entity has a valid version; every canonical mutation receives its revision under the world lock; combined transition and removal groups return detached revisioned facts; restoration returns its exact newly installed player; and no wire payload has changed yet.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 2: Project revisions and removals through the current server protocol

Add `revision` to `protocol.SelfPlayerSnapshot`, `protocol.SelfPlayerState`, `protocol.PublicPlayerState`, `protocol.AuthoritativeMonsterState`, and the existing protocol-owned `LootContainerSnapshot`. Keep `SelfPlayerToSnapshot`, `SelfPlayerToState`, `PlayerToPublicState`, `MonsterToAuthoritativeState`, and `LootToSnapshot` total over world-verified detached values. They copy the existing revision and deep-copy reference-bearing data; they never allocate, read resident state, choose wall-clock time, or return a post-commit validation error. Self projection uses detached `PlayerRealtimeFacts` computed at the stored entity-version timestamp. Snapshot-cut construction validates required versions before route admission.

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

Keep `monster_state` upsert-only and keep `monster_removed` as its separate explicit lifecycle message; add revision to each complete monster candidate and removal payload. A complete `world_snapshot` remains replace-all. `self_player_state` carries position-free owner authority and `player_state`/`player_joined` carry the same complete public projection shape.

Extend `PlayerPersistenceSnapshot` with in-process removal metadata excluded from persistence encoding and digest. Every transport departure builder receives the exact tombstone from removal or the exact zone-transition group. Extend online-conflict events as necessary so the sink publishes the removal’s revision rather than allocating in transport. Restore paths publish the exact `LeaveResolution.RestoredPlayer` returned by locked restoration and perform no resident lookup.

Attach revisions to the movement and lair publication groups completed in Milestone 1. Every changed monster in one movement-zone group shares its group revision; different changed zones receive different revisions. Every lair slot group has its own revision. Respawned monsters appear with a revision newer than their deletion. Keep stable slot IDs.

Change loot pickup results to retain the removed container’s zone and revision. Build updates and removals from detached results and route both with `broadcastJSONToZoneAlreadyHeld`. Do not introduce radius filtering.

Do not change attack, spell, healing, death, effect, level/skill cue, request-result, private-refresh, or correction payloads. Instead, add the shared group revision to the already separate normalized self/public-player, monster, loot, snapshot, and removal publications created by the same detached mutation result. Builders never look up a newer resident entity after the corresponding action.

Keep `player_position_correction` position-only and revision-free. Rejected movement already returns the exact authoritative position from the same world-lock observation; the repair cannot advance or roll back normalized self state.

Add protocol and transport tests proving every snapshot and state candidate has a valid revision; empty collections encode as `[]`; total projection is immutable; world group construction never produces an invalid tombstone; monster omission alone does not represent deletion; loot removal retains zone scope; restored player join is newer than its tombstone and comes directly from `LeaveResolution.RestoredPlayer`; one zone transition uses the same revision for old-zone removal, owner snapshot, and new-zone join; and a same-ID monster respawn is newer than its deletion. Add a controlled concurrency test where mutation 101 pauses after its detached result, mutation 102 completes, and both are enqueued in reverse order while retaining their original revisions. Client-side malformed-revision terminal behavior is added and proved in Milestone 3.

At the end of this milestone, normalized server authority contains enough information for a browser to converge, while presentation, private results, and correction remain unchanged and revision-free.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat ./internal/protocol ./internal/persistence ./internal/transport \
      -run 'Test(EntityRevision|Replication|WorldSnapshot|MonsterState|MonsterLair|PlayerLeft|PersistenceRestore|Loot|OutOfMutationOrder)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat ./internal/protocol ./internal/persistence ./internal/transport \
      -run 'Test(EntityRevision|Replication|WorldSnapshot|MonsterState|MonsterLair|PlayerLeft|PersistenceRestore|Loot|OutOfMutationOrder)'


### Milestone 3: Make one GameClient own convergence and snapshot replacement

Update `client/src/shared/types.ts` so `SelfPlayerSnapshot`, `SelfPlayerState`, `PublicPlayerState`, `AuthoritativeMonsterState`, and every loot projection require `revision: number`, while public-player, monster, and loot removals require revision and zone. Presentation, private-result, cue, refresh, and correction messages remain revision-free.

Create a pure ledger, preferably `client/src/game-new/replication/EntityRevisionLedger.ts`. Define projection kinds `"self-player"`, `"public-player"`, `"monster"`, and `"loot"`. Runtime validation requires a nonempty identifier and a positive integer no greater than `Number.MAX_SAFE_INTEGER`. The ledger provides operations equivalent to:

    acceptUpsert(kind, id, revision): boolean
    acceptRemoval(kind, id, revision): boolean
    prepareSnapshot(payload): SnapshotRevisionBaseline
    replaceSnapshot(baseline): void
    clear(): void

Ordinary upsert and removal accept only a strictly newer revision and store it. This single stored value represents either the live entity or its newest absence; scene presence carries the live/absent distinction. A newer upsert naturally replaces a tombstone. Position correction bypasses this ledger because it contains no revisioned self field.

`prepareSnapshot` validates the complete baseline without mutating the ledger or scene. It rejects invalid revisions, duplicate IDs, the owner duplicated among remote players, wrong-zone loot, and any malformed required identity. It creates fresh self-player, public-player, monster, and loot maps containing exactly the snapshot entities. NPCs remain unversioned. `replaceSnapshot` swaps all four maps; it does not compare the new baseline with old-zone values.

Have `GameClient` own exactly one ledger. Add centralized methods for accepted complete self-player, public-player, monster, and loot upserts and their removals. These methods update the correct scene/controller, synchronize shell/target state where appropriate, and return whether authoritative state was applied. No presentation or private controller participates in this decision.

Route the existing authoritative monster application through the ledger. One accepted projection replaces stored authority and reconciles its render view; omission from an ordinary batch removes nothing. An explicit newer monster tombstone removes stored authority, view, and target. The ledger retains the tombstone revision. A later higher-revision same-ID upsert creates a new authoritative state and view.

Route public-player joined/state/left and direct self state through their respective ledger kinds. A newer `player_left` removes the remote projection but retains its revision. A newer same-ID join recreates it. A stale public state after leave and a stale leave after rejoin do nothing.

Route loot spawned/updated/removed through the loot ledger before `LootController`. Accepted removal still closes selected loot; stale removal cannot close a newer reappeared container. Snapshot replacement continues to reconcile selection and the modal after revision validation.

Change `GameClient.applyWorldSnapshot` to prepare the complete revision baseline before any scene mutation, await scene/map replacement, apply loot replacement, and then replace the ledger before the application gate releases later frames. If any step fails, let the existing terminal path destroy the session. A transition snapshot discards old-zone tombstones and values. A fresh `GameClient` starts with empty maps, and `destroy` clears the ledger.

Add pure ledger tests for older/equal/newer upserts, gaps, tombstone domination, delayed tombstone rejection, same-ID reappearance, per-kind ID independence, invalid revisions, and snapshot replacement. Add scene/controller tests proving ordinary monster omission still does not delete, explicit tombstone does, loot selection obeys accepted removals only, and public-player leave/rejoin converges. Add snapshot tests proving validation happens before any scene or selection mutation and transition/same-zone snapshots replace all maps. Keep the existing position-correction tests separate from ledger tests.

At the end of this milestone, snapshots and ordinary entity lifecycle/state messages converge by revision. Normalized presentation, private results, and correction remain behaviorally unchanged.

Run from `client`:

    npm test -- --run
    npm run build


### Milestone 4: Prove role independence without implementing Stage 4 delivery

Keep presentation, private result, read-model refresh, level/skill cue, and position-correction dispatches out of the entity ledger. They retain their current rendering, correlation, prepared-spell, cooldown, modal, summary-refresh, and movement-repair behavior. They neither require a revision nor mutate normalized authority.

Use existing compile-time render-only controller surfaces and state-ownership tests to prove `BattleController`, `MagicController`, and `NPCActionController` cannot write player or monster authority. Keep item, quest, and progression notifications private/presentational; complete normalized self/public state remains the only realtime entity writer.

Add adversarial client tests using the real `GameClient` message-dispatch seams or a narrow extracted application coordinator. Cover:

- Attack A monster revision 101 delivered after attack B revision 102: HP remains at 102 while A’s presentation can still occur.
- A revision-101 monster upsert after a revision-102 tombstone: monster remains absent.
- A revision-102 tombstone after revision-103 same-ID respawn: respawn remains.
- Older normalized self or public-player projections after a newer state: no field regresses, regardless of which gameplay mutation produced them.
- Older loot update/removal after newer loot state: contents and selection do not regress.
- Equal ordinary upsert: no duplicate state application.
- A position-only correction still reverts local prediction without reading or changing the revision ledger.
- Invalid authority projection: no state is applied, the application gate terminalizes, the page destroys the old client, and the existing terminal modal is selected.

Do not create semantic delivery classes, mark cues ephemeral, coalesce queued projections, or change the Stage 1 outbox. State, presentation, private result, and correction remain separate FIFO frames.

At the end of this milestone, every browser path that can mutate normalized player, monster, or loot authority is revision-aware, while presentation, private UI behavior, and local correction remain independent.

Run:

    cd client
    npm test -- --run
    npm run build

    cd ../server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat ./internal/protocol ./internal/transport


### Milestone 5: Audit, document, and demonstrate Stage 3

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md`. Document the process-lifetime safe-integer entity clock; one logical publication-group revision shared across its changed normalized projections; movement grouping per changed zone/tick; lair grouping per slot transition; one shared zone-transition departure/arrival revision; exact newly versioned restoration; total protocol projection; stable projection timestamps; per-kind/per-ID browser maps; complete snapshot replacement; explicit tombstones; same-ID respawn; revision-free position correction; invalid-revision terminal recovery; and separation from persistence, route, delivery, presentation, and private-result concerns.

Document current limitations. Revisions reset with a process restart because every old session terminates. The server keeps no replay log. Current delivery remains FIFO and non-coalescing, so one logical group may still reach the wire as several sequential role-specific frames. There is no interest management. Future Stage 4 maps already-normalized roles to semantic lanes; future Stage 5 clears a visibility cycle rather than fabricating an authoritative tombstone.

Run source audits:

    rg -n 'ReplicationVersion|CommitEntityPublicationGroupLocked|CommitEntityMutationLocked|CommitEntityRemovalLocked' \
      server/internal/world server/internal/combat
    rg -n 'SelfPlayerToSnapshot|SelfPlayerToState|PlayerToPublicState|MonsterToAuthoritativeState|LootToSnapshot' \
      server/internal
    rg -n 'applyWorldSnapshot|applySelfPlayerState|applyPublicPlayerState|applyPlayerLeft|applyMonsterState|applyMonsterRemoved|applyLootContainer|applyLootRemoval' \
      client/src/game-new/GameClient.ts client/src/game-new/scene client/src/game-new/loot
    rg -n 'MonsterZoneIDs|MonsterCopiesInZone|UpdateMonsterMovement|UpdateMonsterLairsWithChanges' \
      server/internal/world server/internal/transport
    rg -n 'RestorePlayerFromPersistence|RestoredPlayer|PlayerCopy\\(' \
      server/internal/world server/internal/persistence server/internal/transport
    rg -n 'revision' server/internal/protocol client/src/shared/types.ts client/src/game-new/replication
    rg -n 'persistenceRevision|routeGeneration|admittedAt' server/internal

Interpret the audits, do not merely record matches. Every canonical mutation must commit a version under the world lock. Every protocol entity candidate must project an existing verified version through the normalized total builders. No controller may bypass the current `GameClient` authority seams and ledger. Movement and lair transport must not recopy zone residents after their mutation results. Restoration publication must use `LeaveResolution.RestoredPlayer`, not `PlayerCopy`. Persistence and route numbers must not be assigned to protocol `revision`. No ordinary monster omission may delete. Every actual removal must obtain its revision from world state.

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
    GOCACHE=/tmp/nahuin-go-cache go test ./...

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

Acceptance is behavioral. Adding revision fields without assigning them under the world lock, storing one revision per message type, treating an ordinary batch omission as deletion, recombining presentation with authority, or letting an unguarded state writer bypass the ledger does not satisfy Stage 3.

For the allocator, revisions are positive safe integers, globally monotonic during one process, and allocated only for accepted normalized authority groups or removals. One logical attack may assign one revision to its changed self/public-player, monster, and loot projections. A later independent attack receives a greater revision. No-op and rejected operations do not allocate. Exhaustion cannot wrap or partially commit.

For projection identity, one entity at one revision produces the same authoritative projection for the same audience regardless of later encoding time. Player buff expiration is an explicit newer mutation. World group and snapshot-cut construction reject or fail closed on unversioned entities before publication; protocol projection builders are total over verified detached values and never invent or allocate revisions.

For periodic groups, one movement pass returns at most one detached group per changed zone. Every changed monster in that zone has the same group revision and unchanged monsters are absent from the batch. Different changed zones have different revisions. Every lair slot deletion, invalid-entry removal, or respawn is one ordered group with its own revision. Transport publishes those copies and tombstones directly without a later zone recopy.

For zone transition, old-zone `player_left`, the destination canonical player, the mover’s self snapshot, and new-zone `player_joined` share exactly one revision. Other destination snapshot entities retain their own existing revisions. Revision exhaustion fails before zone or position changes, so no departure-only or arrival-only canonical transition is possible.

For restoration, `RestorePlayerFromPersistence` returns the exact newly versioned detached player installed under its lock. `ResolveLeave` propagates that value, and transport publishes it without a resident lookup. The restored join is newer than the preceding removal tombstone.

For snapshots, initial entry seeds an empty ledger. Zone transition and same-zone rebaseline replace all self-player, public-player, monster, and loot revision maps only after the complete baseline validates and applies. Old-zone tombstones do not survive. NPC behavior remains unchanged. No pre-snapshot or old-scope frame applies behind the new baseline because Stage 2’s gate remains intact.

For ordinary state, each normalized self-player, public-player, monster, and loot upsert is complete for its audience and accepted only when newer. Revision gaps are valid. Equal ordinary upserts are duplicates. A batch is validated before any included entity mutation. Omitted monsters remain unchanged; only an explicit tombstone or complete snapshot removes them.

For tombstones, a newer removal deletes the local projection and stores its revision. An older upsert cannot resurrect it. A higher-revision same-ID upsert recreates it and becomes the stored live revision. A delayed older tombstone cannot delete that reappearance. Player and loot lifecycle follows the same rule.

For role independence, reversed delivery of two normalized authority groups cannot restore older health, effects, position, level, monster state, or loot. Presentation and correlation still behave according to their own revision-free frames. Controllers never use presentation or private-result fields to mutate authoritative entity state.

For local correction, the ordered position-only repair remains outside the ledger and undoes local prediction without advancing or rolling back self-player revision state.

For invalid protocol, missing, zero, negative, fractional, or greater-than-safe revision throws before partial state or presentation application. The application gate reports terminal failure, the old `GameClient` is destroyed, and the existing modal offers only return to character selection. No in-place revision reset or automatic reconnect occurs.

For concurrency, world mutation, revision assignment, detached copy capture, publication, snapshot cut, removal, restoration, and same-ID respawn pass repeated tests and the Go race detector. JSON encoding and client/outbox work remain outside the world lock. Stage 1 slow-client isolation and Stage 2 bootstrap ordering remain unchanged.

For scope, no database migration, semantic outbox lane, queue replacement, ephemeral TTL, global memory budget, quadrant lookup, radius filter, visible set, command queue, command ID, or retry is present.

The stage is not accepted if movement or lair publication rereads resident zone state after mutation; if multiple lair slot transitions are collapsed into one revision; if a transition allocates separate departure and arrival revisions; if restoration publication uses a pre-removal snapshot or later `PlayerCopy`; if a persistence revision or route generation appears as an entity revision; if a protocol projection builder allocates or introduces a fallible post-commit mapping; if presentation/private/correction traffic is revisioned or mutates normalized authority; if same-ID respawn requires a new identifier; if a tombstone is represented only as monster `state: dead`; if an invalid client revision is silently ignored; if snapshot reset compares against old-zone maps; or if Stage 4 is described as complete.


## Idempotence and Recovery

This plan adds no database migration and performs no destructive external operation. Tests use in-memory world state, fake clocks where needed, fake sockets, controlled stores, and disposable client scenes. Repeated test runs must leave no timers, writers, listeners, or goroutines.

Entity revision allocation is intentionally not reversible. A failed operation must validate before allocation where possible; if an internal path reserves a revision and then safely rejects before changing state, a gap is acceptable, but no entity may carry a partially committed version. Never decrement or reuse a revision. Never restore a pre-removal live version after a tombstone; restoration receives a newer version.

Authoritative protocol projection is total after the world has committed and detached a verified group, so there is no ordinary post-commit builder recovery path. Preflight revision capacity and group invariants before canonical changes. If an impossible shared-authority invariant nevertheless occurs after commit, fail the process so every disposable session restarts; do not report ordinary action failure, terminalize only the initiating session, allocate a replacement revision in protocol, retry an uncertain WebSocket write, or mutate the world to match a failed projection.

If client validation or application fails, let the existing terminal page lifecycle destroy the ledger, scene, controllers, socket, and pending work. Do not clear maps and continue on the same connection. A new login receives a new `GameClient` and complete snapshot.

If a milestone exposes an unrelated current bug, record it in `Surprises & Discoveries`. Fix it only when it blocks a stated Stage 3 invariant or the user explicitly expands scope. Preserve unrelated working-tree changes and reconcile overlaps rather than resetting them.


## Artifacts and Notes

Planning baseline:

    Branch: quests-npc
    HEAD: 76c1650 feat: complete realtime protocol normalization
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

The completed 13.5 record also reports passing `go vet ./...`, full `go test ./...`, and full `go test -race ./...` at this commit.

Client baseline:

    $ cd client
    $ npm test -- --run
    Test Files  30 passed (30)
    Tests       104 passed (104)

The production build emits the existing Vite large-chunk warning. It is unrelated to Stage 3.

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

Final implementation evidence:

    $ cd server
    $ gofmt -l .
    # no output
    $ GOCACHE=/tmp/nahuin-go-cache go vet ./...
    # passed
    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    ok  nahuin/server/internal/character
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/magic
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/transport
    ok  nahuin/server/internal/world

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    ok  nahuin/server/internal/character
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/magic
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/transport
    ok  nahuin/server/internal/world

    $ cd client
    $ npm test -- --run
    Test Files  32 passed (32)
    Tests       121 passed (121)

    $ npm run build
    ✓ 825 modules transformed
    ✓ built

The client build emits the pre-existing Vite warning for the 697.44 kB main chunk, and npm prints the pre-existing unknown `store-dir` project-config warning.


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

    type EntityRemovalIntent struct {
        EntityID string
        ZoneID   string
    }

    type EntityPublicationMutation struct {
        Entities EntityMutationSet
        Removals []EntityRemovalIntent
    }

    type EntityPublicationCommit struct {
        Version    EntityVersion
        Tombstones []EntityTombstone
    }

    func (s *State) EnsureEntityRevisionAvailableLocked()

    func (s *State) CommitEntityPublicationGroupLocked(
        at time.Time,
        mutation EntityPublicationMutation,
    ) EntityPublicationCommit

    func (s *State) CommitEntityMutationLocked(
        at time.Time,
        mutation EntityMutationSet,
    ) EntityVersion

Exact names may follow repository style, but the safe-integer bound, world-lock ownership, one allocation shared by entity changes and removals, stable timestamp, no-wrap behavior, and detached tombstones are required. Entity-only and removal-only helpers may wrap the combined group commit, but zone transition must use one combined commit rather than invoking two allocators.

`RuntimePlayer`, `RuntimeMonster`, and `LootContainer` each retain:

    ReplicationVersion EntityVersion `json:"-"`

Do not include it in persistence payload hashing. Deep copies retain it.

In `server/internal/world/monster_movement.go` and `server/internal/world/monster_lairs.go`, expose detached periodic results equivalent to:

    type MonsterMovementPublicationGroup struct {
        Version          EntityVersion
        MutationTimeUnix int64
        ZoneID           string
        Monsters         []RuntimeMonster
    }

    type MonsterLairPublicationGroup struct {
        Version  EntityVersion
        ZoneID   string
        Upserts  []RuntimeMonster
        Removals []EntityTombstone
    }

    type MonsterLairUpdateResult struct {
        Groups []MonsterLairPublicationGroup
    }

One movement group contains every and only changed monster in one zone for one tick. One lair group represents exactly one slot transition and contains either one upsert or one removal. Slices are detached and non-nil. Transport never reconstructs these groups from `MonsterZoneIDs` or `MonsterCopiesInZone`.

Change the persistence-world contract to return exact restoration:

    RestorePlayerFromPersistence(
        snapshot PlayerPersistenceSnapshot,
    ) (RuntimePlayer, error)

The returned player is the detached copy made after the new version is assigned and the player is installed. `Coordinator.ResolveLeave` stores it in `LeaveResolution.RestoredPlayer`; transport never performs a subsequent lookup.

In `server/internal/protocol`, normalized complete projections contain:

    type SelfPlayerState struct {
        Revision world.EntityRevision `json:"revision"`
        // Existing position-free owner fields.
    }

    type PublicPlayerState struct {
        Revision world.EntityRevision `json:"revision"`
        // Existing minimal public fields.
    }

    type AuthoritativeMonsterState struct {
        Revision world.EntityRevision `json:"revision"`
        // Existing monster fields.
    }

    type LootContainerSnapshot struct {
        Revision    world.EntityRevision `json:"revision"`
        ContainerID string               `json:"containerId"`
        ZoneID      string               `json:"zoneId"`
        Position    world.Position       `json:"position"`
        Items       []LootItemSnapshot   `json:"items"`
    }

`SelfPlayerSnapshot` carries the same revisioned owner facts plus baseline position. Use typed public-player, monster, and loot removal payloads with exact identifiers, zone, and revision. `MonsterStatePayload.Monsters` remains a non-nil upsert slice; `monster_removed` remains the separate lifecycle message.

The existing normalized projection functions remain total:

    func SelfPlayerToSnapshot(facts world.PlayerRealtimeFacts) SelfPlayerSnapshot
    func SelfPlayerToState(facts world.PlayerRealtimeFacts) SelfPlayerState
    func PlayerToPublicState(player world.RuntimePlayer) PublicPlayerState
    func MonsterToAuthoritativeState(monster world.RuntimeMonster) AuthoritativeMonsterState
    func LootToSnapshot(container world.LootContainer) LootContainerSnapshot

World-owned facts and runtime copies already contain verified versions. These functions copy those versions and cannot return an error. Snapshot assembly may reject an invalid complete cut before admitting the baseline; it does not repair or allocate.

Mutation result types return detached exact publication groups. Extend those groups with one revision/version and keep resident pointers out. A combat group that changed authority retains its existing facts:

    type PlayerAttackPublicationGroup struct {
        Version      world.EntityVersion
        Presentation protocol.AttackResultPayload
        Players      []PlayerPublication
        Monsters     []world.RuntimeMonster
        Loot         []world.LootContainer
    }

Exact names follow the current outcome types. Apply the equivalent version attachment to monster attacks, spell casts, status-effect ticks, spell creation, NPC healing, item actions, quest completion, movement, lair lifecycle, and loot pickup without changing their established recipient or role boundaries. A zone-transition result additionally carries the old-zone tombstone created by the same version as its detached destination player.

In `client/src/game-new/replication/EntityRevisionLedger.ts`, expose a narrow pure API equivalent to:

    export type EntityKind = "self-player" | "public-player" | "monster" | "loot";

    export class EntityRevisionLedger {
      acceptUpsert(kind: EntityKind, id: string, revision: number): boolean;
      acceptRemoval(kind: EntityKind, id: string, revision: number): boolean;
      prepareSnapshot(snapshot: WorldSnapshotMessage["payload"]): SnapshotRevisionBaseline;
      replaceSnapshot(baseline: SnapshotRevisionBaseline): void;
      clear(): void;
    }

Validation is runtime validation, not only TypeScript typing. `prepareSnapshot` does not mutate current maps. Tests may expose read-only inspection helpers, but production callers must not mutate the maps.

`GameClient` owns the ledger and the only authoritative entity-application methods. Presentation/private controllers remain outside the ledger, and correction uses its narrow position-repair path. `GameScene` retains rendering ownership; `LootController` retains selection/modal ownership.


Revision note (2026-07-28 22:44Z): Created the initial self-contained Stage 3 ExecPlan after reviewing the revised roadmap, completed ExecPlans 11 through 13, the current server and browser implementation, and the user’s design decisions. The initial plan selected the world-owned safe-integer revision model, logical mutation boundaries, stable projection time, explicit typed tombstones, same-ID respawn, snapshot map replacement, invalid-revision terminal recovery, comprehensive adversarial tests, and strict exclusions for Stages 4 through 6. Its protocol-specific design is superseded by the revision note below.

Revision note (2026-07-29 04:15Z): Revised the plan after ExecPlan 13.5 normalized realtime ownership. Revisions now attach only to complete self/public-player, monster, loot, snapshot, and removal authority at the existing logical publication-group boundary. Presentation and private results remain revision-free, and position correction remains a narrow ordered repair outside the ledger. Removed the obsolete mixed-message projection adapters and equal-revision correction exception from the planned design.

Revision note (2026-07-29 08:18Z): Revised the plan after auditing the completed ExecPlan 13.5 implementation and an independent review. The revision makes missing detached movement-per-zone and lair-per-slot boundaries the first part of Milestone 1; preserves exact restoration by returning the newly versioned detached player through `LeaveResolution`; keeps normalized protocol projection builders total; defines one shared revision for old-zone departure, destination player state, owner snapshot, and new-zone arrival; replaces obsolete restoration and global-loot observations; refreshes the baseline, audits, and client counts at `76c1650`; and adds the full Go compilation gate required after world/combat contract changes. No application implementation was made.

Revision note (2026-07-29 08:31Z): Began implementation. Added the world revision allocator and runtime versions, completed deterministic detached movement and per-slot lair publication groups, versioned initial and mutated player/monster/loot authority, added revisioned persistence removal/restoration facts and player-effect expiration, and kept combined combat-created loot inside its originating mutation group. Focused affected Go packages pass; Milestone 1 remains open for adversarial tests, audit refinements, race, and full validation.

Revision note (2026-07-29 08:56Z): Completed Milestones 1 through 4. Added revision projection and typed tombstones across server dispatch, exact restoration and zone-transition propagation, the browser ledger and complete snapshot replacement, and adversarial server/client tests including reverse enqueue, same-ID respawn, snapshot atomicity, role independence, and invalid-revision gate termination. Refined quest completion to preflight against the exact candidate projection. Focused and full normal suites pass; documentation and final race/build acceptance remain.

Revision note (2026-07-29 09:19Z): Completed Milestone 5 and the plan. Updated `README.md` and the four required architecture/development/decision/production documents; confirmed source-audit invariants; excluded in-process removal/version metadata from persistence JSON; and passed the final formatting, vet, focused, full normal, full race, 121-client-test, and production-build matrix. Stage 3 is accepted with FIFO/non-coalescing delivery and process-lifetime revisions documented as current limits.
