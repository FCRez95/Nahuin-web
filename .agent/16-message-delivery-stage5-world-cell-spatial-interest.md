# Add two-layer world-cell spatial interest management

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 5, “Spatial interest management,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md`, persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, terminal-session and snapshot-bootstrap work in `.agent/13-message-delivery-stage2-terminal-session-restart.md`, realtime protocol normalization in `.agent/13.5-message-delivery-protocol-normalization.md`, authoritative entity revisions in `.agent/14-message-delivery-stage3-authoritative-entity-revisions.md`, and connection-local semantic outbox in `.agent/15-message-delivery-stage4-connection-local-semantic-outbox.md`. The relevant contracts and current implementation are repeated here so a contributor can execute this plan without remembering those plans or the design discussion that produced it.


## Purpose / Big Picture

After this work, the server will stop scanning every entity in a map for nearby movement and battle decisions, and an online player will stop receiving every other player, monster, loot update, and visual event in the zone. Both optimizations use the same reusable geometric primitive: each map is divided into square six-tile **world cells**, a broad-phase lookup returns nearby candidates, and the authoritative action or delivery policy still performs an exact squared-distance check in world-tile units. A world cell is only an acceleration bucket; it never rounds or redefines an action’s real radius.

The two layers deliberately have different state owners. The authoritative world owns one index of player, monster, NPC, and nonempty-loot positions for simulation queries and snapshot assembly. The transport owns a second index of active or bootstrapping viewer camera centers, one visible-entity set per connection, and the reverse relation from an entity to the connections currently holding it. They share the generic world-cell grid and distance helpers, but they are not one mutable “interest manager”: world simulation and connection lifecycle have different locks, consistency boundaries, and cleanup rules.

The visible result can be demonstrated with three players and one monster in `rookguard_zone2`. A connection receives complete entry projections for dynamic entities no farther than 13 tiles from its deterministic camera center. It keeps them while they remain no farther than 15 tiles, preventing boundary flicker. Crossing the 15-tile exit boundary sends a new nonauthoritative `entity_visibility_exit` message, purges pending latest state for that entity, removes it locally, and forgets only that entity’s browser revision baseline. Returning inside 13 tiles sends a fresh complete ordered entry before any ordinary state, even when the authoritative revision did not change during the absence. An actual death, despawn, disconnect, or zone departure still sends the existing revisioned tombstone and is never confused with visibility.

The fixed large-phone rendering baseline is 956 by 440 logical CSS pixels in landscape at the existing 44 pixels per tile. The Pixi world viewport is centered and capped at those dimensions on larger screens; smaller mobile screens use their available size. The server reproduces the clamped camera transform for that maximum baseline, including its 50 percent horizontal and 58 percent vertical player anchor, and measures visibility from the resulting virtual camera center rather than from the player. A smaller actual viewport is nested inside that maximum view and therefore may conservatively receive an entity just outside its own pixels, but it cannot see an entity outside the server baseline. This makes the 13-tile entry radius cover the large-phone view, including corners and map-edge camera clamping, without inflating ordinary interest to approximately 24 tiles at an edge.

The completed implementation must preserve authoritative behavior. Monsters still tick, return, wander, regenerate, take status damage, and respawn even when no client can see them. Player auto-attack still follows the same active-target rules. Spatial lookup changes candidate enumeration only; exact collision, range, map walkability, cooldown, status-effect, quest, loot, persistence, revision, and publication semantics remain authoritative and unchanged.


## Progress

- [x] (2026-07-29 19:21Z) Read `.agent/PLANS.MD`, the repository-root Stage 5 roadmap definition and exit checks, completed ExecPlans 14 and 15, the current world mutation and snapshot seams, movement and combat loops, online-zone classification, Stage 4 delivery catalog/outbox/routes/bootstrap, browser camera/input/scene/revision ownership, and the documentation that describes the completed delivery stages.
- [x] (2026-07-29 19:21Z) Recorded a clean planning baseline at `0d661fd` on branch `quests-npc`: `GOCACHE=/tmp/nahuin-go-cache go test ./...` passes; all 32 client test files and 122 tests pass; and `npm run build` succeeds with 825 transformed modules. The existing npm `store-dir` warning and Vite large-chunk advisory remain.
- [x] (2026-07-29 19:21Z) Recorded the approved geometry and behavior: six-tile world cells; exact radii expressed only in world tiles; camera-centered 13-tile entry, 15-tile exit, and 16-tile presentation policies; a 956-by-440 large-phone baseline; one reusable grid with separate world and transport state owners; dynamic online snapshots; explicit visibility exit; complete ordered re-entry; and no simulation dormancy.
- [x] (2026-07-29 19:21Z) Mapped the current actions that benefit from spatial candidates, the direct actions that need only visibility admission plus their existing exact rule, and the nonspatial work that must remain on the authoritative outer loops.
- [x] (2026-07-29 19:21Z) Created this implementation-ready Stage 5 ExecPlan without changing application code, tests, protocol payloads, database schema, maps, assets, or active documentation.
- [x] (2026-07-29 19:21Z) Completed the initial plan self-review: introduced route/entity visibility cycles, distinguished the virtual maximum camera from smaller actual viewports, required intra-tick world-index updates for grouped monster movement, and added the exhaustive action/message routing audit.
- [x] (2026-07-29 20:07Z) Incorporated the independent concurrency and geometry review: ordered transitions now pass through a bounded reservation-accounted pre-ring sequencer; sequencer permits close the late-admission lifetime; entity and viewer reconciliation have concrete revision watermarks; target selection is serialized against exit cleanup; camera geometry preserves JavaScript rounding; and input retains separate stage-local and shell-local coordinates.
- [x] (2026-07-29 20:49Z) Milestone 1: added the generic validated grid, typed authoritative world index, mutation/rebuild seams, exact radius queries, randomized brute-force comparison, and 4/6/8-cell benchmark.
- [x] (2026-07-29 20:49Z) Milestone 2: migrated player/monster/NPC collision, monster perception, chase, attacks, and knockback broad phases while preserving exact action predicates and immediate intra-tick monster index updates.
- [x] (2026-07-29 20:49Z) Milestone 3: capped and centered the viewport, shared deterministic JavaScript-rounded camera geometry, separated stage/shell pointer coordinates, and added strict browser visibility-exit handling with kind-scoped ledger forgetting and UI cleanup.
- [x] (2026-07-29 20:49Z) Milestone 4: added camera-indexed exact route viewers, visible/reverse ownership, entity/camera watermarks, 13/15 hysteresis, filtered online snapshots, and bootstrap seeding under the publication cut.
- [x] (2026-07-29 20:49Z) Milestone 5: routed dynamic entry/state/exit/removal and 16-tile anchored presentation through reservation-accounted per-route/entity sequencing; added transactional latest-state purge and visible-membership admission for target and loot actions.
- [x] (2026-07-29 20:49Z) Milestone 6: added fixed-cardinality spatial/interest/reduction metrics, the deterministic 100-viewer queued-writer fixture, active documentation, normal/race/vet/client/build verification, and final formatting/diff audits.


## Surprises & Discoveries

- Observation: the current browser camera does not always center on the player.
  Evidence: `client/src/game-new/camera/CameraController.ts` anchors the player at 50 percent of viewport width and 58 percent of viewport height, then clamps the Pixi world translation at map edges. A radius around the player therefore cannot exactly describe what the user sees, especially near an edge.

- Observation: merely adding `max-width` and `max-height` to `.game-client-stage` would make input coordinates incorrect.
  Evidence: `client/src/game-new/GameClient.ts` constructs `GameInput` on the full-screen root, `MobileGameMode.toGameViewportPoint` returns coordinates relative to that root, and `GameScene.screenToWorld` interprets those values relative to the Pixi stage. A centered capped stage needs an explicit scene pointer surface and stage-relative coordinate conversion, including the portrait-rotation fallback.

- Observation: the current world has a strong index-maintenance seam but removal identity is not typed.
  Evidence: `server/internal/world/state_replication.go::CommitEntityPublicationGroupLocked` receives typed player, monster, and loot upserts after canonical mutation. `EntityRemovalIntent`, however, contains only `EntityID` and `ZoneID`; an internal spatial index also needs the entity kind to remove the correct key without assuming identifiers are globally unique across kinds.

- Observation: the replication commit is too late to be the only position-index update in a grouped monster tick.
  Evidence: `UpdateMonsterMovement` mutates monsters one at a time and commits all changed monsters after the zone loop. Later monsters currently observe earlier monsters’ new positions through the canonical map. If the grid moved them only at final commit, later collision broad phases would query stale cells and change simulation. A successful canonical position write must update the working index immediately while the world lock is held; the replication commit remains the final validation/upsert seam.

- Observation: NPCs have two different Stage 5 roles.
  Evidence: `server/internal/world/state_npcs.go` exposes static NPC bodies used by player and monster collision, while `SnapshotCopiesInZone` sends every NPC as static map content and the protocol has no incremental NPC entry/exit message. Stage 5 indexes NPCs for simulation candidates but deliberately keeps the existing full-zone NPC snapshot.

- Observation: a visibility exit cannot reuse a Stage 3 tombstone.
  Evidence: `EntityRevisionLedger.acceptRemoval` permanently records the removal revision so delayed state cannot resurrect an entity. A visibility exit means only “this connection should stop holding the projection”; rapid re-entry may legitimately reuse the same authoritative revision and therefore must forget the local revision entry rather than advance it.

- Observation: Stage 4’s revision barrier is not sufficient for a same-revision visibility cycle.
  Evidence: lifecycle coverage in the semantic outbox compares authoritative entity revisions. An entity may cross the viewer’s exit and entry boundaries without mutating, so exit and re-entry require a separate server-only serialized transition sequence. No new sequence is needed on the wire because one connection still has one ordered socket writer.

- Observation: membership and outbox admission cannot be one naive two-step transaction.
  Evidence: transport must release `interestMu` before outbox admission so Stage 4 pressure recovery cannot invert cleanup locks. The current ordered lane appends at its ring tail and selects only its head; if an exit reaches that ring before its entry, dependency metadata cannot reverse them without violating Stage 4 ordered FIFO. A producer can also retain an old-cycle candidate while global-pressure recovery delays admission. Stage 5 therefore needs semantic ordering before the ordered ring, not head skipping or retroactive ordered-frame reordering inside it.

- Observation: current writer completion cannot retire a visibility cycle.
  Evidence: `outboundSelection` retains payload, reservations, class, and age but no route/entity/cycle identity, and `completeWriterSelection` releases reservations generically. Tying closed-cycle lifetime to socket completion would require expanding that contract. A pre-ring admission permit can instead prove that no older same-key candidate remains capable of later admission, so this plan deliberately avoids a writer callback.

- Observation: Stage 4 revision checks do not protect transport membership from stale geometry.
  Evidence: authoritative producers may publish in a different order from their mutation revisions. Stage 4 and the browser ledger reject stale projections, but an older out-of-range position could still issue a visibility exit after a newer in-range position unless interest reconciliation has its own entity and viewer revision watermarks.

- Observation: visible target admission and authoritative selection are currently separate critical sections.
  Evidence: `select_target` does not take `routePublicationMu`, while `State.SetPlayerTarget` locks only world state. Without explicit serialization, a command can observe visible membership, an exit can close and clear it, and the command can then arm the now-invisible monster.

- Observation: the current camera transform rounds after clamping.
  Evidence: `CameraController.update` applies `Math.round` to both clamped Pixi translations. Omitting this step can move the derived camera center by almost half a pixel and change an exact 13- or 15-tile boundary. Go’s `math.Round` also differs from JavaScript for negative half-values.

- Observation: the dynamic joystick and scene use different coordinate spaces after letterboxing.
  Evidence: scene conversion must become stage-local, but `GameInput.showJoystick` writes its inputs directly to a fixed-position element owned by the full shell. Reusing stage-local coordinates would displace the visual joystick by the centered stage offset, including in the portrait-rotation fallback.

- Observation: Stage 4 already stores the information needed to purge one entity’s pending state.
  Evidence: `server/internal/transport/delivery_candidate.go` keys latest state by route generation, zone, entity kind, and entity ID. `PurgeReplaceableOutside` currently purges by old scope; Stage 5 can add a narrow transactional per-key purge without inspecting or re-encoding payload bytes.

- Observation: entity fan-out and viewer movement are dual forms of the same reconciliation.
  Evidence: when an entity moves, the affected audience is the union of its current reverse holders and nearby viewer candidates. When a viewer moves, the affected entity set is the union of its current visible set and nearby world candidates. In both cases, current holders use the 15-tile exit radius and nonholders use the 13-tile entry radius.

- Observation: clearing a monster only in the browser would leave authoritative auto-attack armed.
  Evidence: `TargetController.syncWithScene` clears local selection when a monster disappears, but `ProcessPlayerAutoAttacks` follows `RuntimePlayer.SelectedTargetID` on the server. A monster visibility exit must clear that viewer player’s matching server target as an idempotent command-state cleanup as well as clearing browser UI.

- Observation: the expensive loops are not all safely skippable.
  Evidence: player and monster collision, nearest-player perception, and monster attack targeting can use nearby candidates. Status-effect ticks, monster-lair timing, dead/returning state progression, quest/persistence work, and outer tick iteration are authoritative time-based work. Treating “no nearby viewer” as simulation dormancy would change gameplay and violates the roadmap.

- Observation: direct target actions already use constant-time entity lookup and exact rules.
  Evidence: selection resolves one monster ID, loot pickup resolves one container ID and enforces a one-tile range, player attacks enforce the equipped weapon’s one- or three-tile range, elemental attacks enforce four tiles, and NPC interactions enforce authored distances. Replacing these lookups with a radius scan would not optimize them; Stage 5 adds visible-membership admission only where the browser must have received the referenced dynamic entity.

- Observation: offline and online zones already have an explicit authority boundary.
  Evidence: `server/internal/world/zones.go` classifies `rookguard_zone1` as offline and `rookguard_zone2` plus `zone_1` as online, rejecting unknown zones. The world index can optimize simulation in any map, while viewer indexing and multiplayer visibility lifecycle apply only to explicitly online zones.

- Observation: several transport tests construct active routes directly instead of passing through production snapshot bootstrap.
  Evidence: those fixtures have no viewer record or seeded membership. Treating their incomplete setup as complete Stage 5 coverage silently dropped their expected legacy zone delivery. Production routes always register interest under the exclusive bootstrap cut; transport now fails open to the conservative zone path unless every active or bootstrapping route in that online zone has an exact viewer record.

- Observation: a player whose snapshot fails before route activation was never a holder and must not receive or cause holder-scoped tombstone traffic.
  Evidence: the previous terminal-session fixture expected an observer to receive `player_left` for a subject whose entry snapshot failed. Holder-only authoritative removal correctly emits no tombstone for an entity that never entered that observer’s visible set, while canonical subject cleanup and terminal failure still occur.


## Decision Log

- Decision: call the spatial buckets **world cells**, make each cell exactly six by six world tiles, and never express gameplay or delivery radii as a number of cells.
  Rationale: six tiles groups enough nearby entities for one inexpensive lookup while the broad phase remains selective at the current action ranges. A radius can span a fractional number of cells, so rounding it to a cell count would either miss valid entities or change semantics. Every query enumerates all cells intersecting the radius’s bounding square and then applies the exact action predicate.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: share one generic, stateless world-cell grid implementation but keep separate stateful world and transport indexes.
  Rationale: coordinate-to-cell calculation, upsert, removal, and candidate enumeration are identical. World entities are protected by `world.State` and must be consistent with canonical mutation; viewers are protected by transport lifecycle and route-generation rules. Combining those owners would create unnecessary lock coupling and allow a connection teardown concern to contaminate simulation.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: use squared Euclidean distance and inclusive boundaries for all radial policy checks.
  Rationale: `dx*dx + dy*dy <= radius*radius` avoids square roots and gives a single testable edge rule. Existing exact action predicates keep any additional body-radius, movement-away, walkability, alive-state, zone, cooldown, or content checks they already have.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: retain the exact current action radii and use them directly after broad-phase lookup.
  Rationale: Stage 5 is an optimization and recipient-selection stage, not a rebalance. Player/NPC/default-monster body radii remain 0.35 tiles, so equal default bodies collide at a 0.70-tile center distance. Monster attack remains 1 tile. Slime aggro/chase remain 4/7 tiles; wolf aggro/chase remain 5/9. Ordinary melee remains 1, the training spear remains 3, elemental target spells remain 4, loot pickup remains 1, and NPC interaction remains each definition’s authored distance, including the gateway crystal’s existing 6.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: query collision candidates around the proposed endpoint using the moving body radius plus the maximum body radius among the included entity kinds, then retain the existing exact pairwise body-sum and moving-apart rules.
  Rationale: querying only a center-distance action radius would miss unequal bodies. Broad-phase padding must be conservative; the final collision predicate still uses each actual body. The current recovery behavior that permits already-overlapping bodies to move apart is gameplay and must not be lost.
  Date/Author: 2026-07-29 / Codex.

- Decision: update the world index synchronously with every successful canonical position/existence write that can affect another query in the same world-lock transaction, then validate/upsert again at replication commit.
  Rationale: grouped monster movement must let later monsters see earlier moves exactly as the resident maps do today. Callers preflight revision capacity before mutation and have no fallible step between the canonical write and commit; if a future transaction adds rollback, it must restore both canonical state and the index. Commit-time typed removal-before-upsert remains the central backstop for ordinary mutations and zone moves.
  Date/Author: 2026-07-29 / Codex.

- Decision: keep every authoritative outer tick and use spatial lookup only inside a tick when it asks for nearby entities.
  Rationale: idle monsters need players only within their authored aggro radius; chasing monsters need players within chase radius; returning monsters need no player query. Monster attacks need players within attack range. Movement and knockback need nearby collision bodies. Status effects, lair timers, returning/wander state, regeneration, and player auto-attack ownership are not visibility-controlled and continue to run.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: make transport visibility camera-centered with entry radius 13 tiles and exit radius 15 tiles.
  Rationale: a 956-by-440 viewport at 44 pixels per tile spans approximately 21.73 by 10 tiles; the center-to-corner distance is just under 12 tiles. Thirteen covers the complete large-phone view with margin. Fifteen supplies a two-tile hysteresis band: a nonholder must enter at 13 or less, while a current holder remains until greater than 15. Measuring from the clamped camera center covers map edges without inflating the radius.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: cap the rendered Pixi world viewport at 956 by 440 logical CSS pixels, centered within the full game shell, while allowing smaller screens to use their full available landscape area.
  Rationale: interest correctness needs a fixed maximum visible extent before the future mobile-only admission rule exists. The shell may remain full-screen for HUD and modal layout, but scene pointer input must be confined and translated to the capped stage. This plan does not block desktop login; it only ensures desktop cannot reveal world outside the agreed large-phone baseline.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: reproduce the maximum-baseline camera transform on the server rather than sending continuous camera positions from the browser.
  Rationale: the authoritative player position, map dimensions, fixed maximum viewport dimensions, tile size, 50 percent horizontal anchor, 58 percent vertical anchor, and clamp rule fully determine the conservative interest camera. Avoiding a client-authored camera coordinate removes a spoofable input and adds no inbound traffic. The actual client helper uses its stage dimensions up to the same cap; tests prove every smaller visible rectangle lies inside the maximum-baseline rectangle at center, edges, corners, and on a map smaller than either viewport.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: preserve the existing post-clamp `Math.round` camera translation and reproduce JavaScript rounding exactly in Go.
  Rationale: camera translation is currently integer-pixel aligned. Removing rounding would be an unrelated rendering change, while using Go `math.Round` would disagree for negative half-values. Both runtimes calculate `floor(value + 0.5)` after clamping, then derive the camera center from that rounded translation. Shared fractional fixtures make exact interest boundaries deterministic.
  Date/Author: 2026-07-29 / Codex.

- Decision: keep stage-local scene coordinates and shell-local fixed-control coordinates as separate values.
  Rationale: Pixi and movement-zone geometry need coordinates relative to the capped stage, while the dynamic joystick remains a child of the full shell and must be positioned in shell space. Center the stage with layout (`inset: 0; margin: auto`, grid alignment, or an equivalent transform-free rule) so its `offsetLeft` and `offsetTop` are its shell-local origin. Normal and rotated-fallback conversion first produces one shell-local point, derives stage-local by subtracting that origin, and rejects points outside the stage. Joystick CSS uses the original shell-local point.
  Date/Author: 2026-07-29 / Codex.

- Decision: use presentation radius 16 tiles around the union of all known source and target anchors.
  Rationale: presentation should reach slightly beyond entity visibility so a user does not miss a cue at the view boundary during motion or hysteresis. `attack_result`, `monster_attack_result`, and `spell_result` use both participant positions; `healing_applied` uses its affected-player position. Candidate viewers from all anchors are deduplicated and exact-filtered. Authoritative entity state still follows visible holders, not presentation radius.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: route public player, monster, and nonempty loot projections through visible membership; keep NPCs as complete static snapshot data in Stage 5.
  Rationale: those three dynamic kinds already have complete entry/update/removal protocol roles and Stage 3 revisions. NPC positions have no incremental entry/exit contract and are small authored map content today. Indexing NPC bodies still gives the simulation optimization without inventing an unnecessary realtime NPC lifecycle in this stage.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: add `entity_visibility_exit` with `{entityKind, entityId, zoneId}` and no authoritative revision.
  Rationale: a visibility exit removes only a connection-local projection. The browser validates current zone, removes the correct public-player/monster/loot view, closes matching loot or target UI, and forgets the corresponding ledger key. A real removal retains the existing revisioned `player_left`, `monster_removed`, or `loot_container_removed` message and ledger tombstone behavior.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: reuse existing complete wire projections for visibility entry but classify them with an explicit `deliveryIntentVisibilityEntry`.
  Rationale: `player_joined`, one-entry `monster_state`, and `loot_container_spawned` already contain complete entity state. The intent, not only the wire type, makes them ordered visibility transitions. Ordinary later `player_state`, monster fragments, and loot updates are eligible only behind that entry’s server-only visibility cycle.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: serialize every interest-routed admission per route/entity before it reaches the existing Stage 4 lanes.
  Rationale: exit followed by re-entry can occur at the same authoritative revision, but the ordered ring cannot reverse two frames admitted in the wrong order. Planning under `interestMu` allocates a checked visibility cycle and a strictly increasing same-key sequencer ticket. The existing producer goroutine obtains a normal Stage 4 reservation, waits for its ticket without holding world, interest, client, sequencer, or outbox locks, then either admits or covers the candidate and advances the ticket; it retains only the surrounding publication read gate. Entry therefore reaches the ordered tail before same-cycle exit/removal, and re-entry follows exit. Ordinary same-cycle state also takes a ticket, so exit cannot finish admission while an earlier state attempt remains capable of arriving later. No new goroutine, socket wait, second writer, head skipping, or wire cycle is introduced.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: charge pre-ring sequencer waiters to the existing per-client and global delivery budgets from their first pending time.
  Rationale: a producer waiting for an earlier same-key ticket still retains an immutable per-recipient obligation. Its ordinary `deliveryReservation` counts entries, logical bytes, class, and age; global pressure can select and terminalize that client; route abort wakes every waiter and releases each reservation once. Admission transfers the same reservation into bootstrap or active outbox without release/re-reserve. This keeps the sequencer bounded by Stage 4 limits rather than adding an unaccounted queue.
  Date/Author: 2026-07-29 / Codex.

- Decision: retire a cycle only after its same-key sequencer permits have settled, not after socket-write completion.
  Rationale: when an exit/removal ticket becomes serving, every older ticket has already admitted or been covered. Its transactional purge removes pending latest state; any selected state necessarily writes first because there is one writer. After the transition is admitted and the ticket advances, no old-cycle producer remains capable of late admission. Therefore generic writer completion needs no transition identity. Route invalidation cancels all unsettled tickets.
  Date/Author: 2026-07-29 / Codex.

- Decision: protect membership with authoritative entity and viewer-position revision watermarks in addition to visibility cycles.
  Rationale: a visibility cycle orders one connection’s entry/exit lifecycle but does not say which geometry is newest. Under `interestMu`, `highestAudienceRevision` rejects an older entity update/removal after a newer one, each viewer record rejects an older camera revision, and each membership remembers the last entity and camera revisions used to evaluate it. Snapshot bootstrap seeds all three. Removal watermarks remain until a safe exclusive publication quiescence point or process restart so an already-captured stale viewer plan cannot recreate a removed entity; they are never evicted by an unsafe size-only policy.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: treat authoritative removal and visibility exit as mutually exclusive for one event.
  Rationale: a tombstone goes only to current holders, removes their membership, and advances their revision ledger. Sending a visibility exit as well would erase the tombstone baseline and could permit stale resurrection. A later legitimate same-ID respawn has a newer revision and enters in range through a fresh complete projection.
  Date/Author: 2026-07-29 / Codex.

- Decision: install the online snapshot’s visible set, reverse holders, viewer index entry, route generation, and bootstrapping outbox under the same exclusive publication cut.
  Rationale: the snapshot’s dynamic arrays and the transport routing state must describe the same instant. A post-cut mutation must either be represented by the baseline or be admitted into that exact bootstrap generation. Installing membership after releasing the gate would recreate the Stage 2 capture-to-activation loss window.
  Date/Author: 2026-07-29 / Codex.

- Decision: reconcile the union of old holders and new candidates, using 15 tiles for an old holder and 13 for a nonholder.
  Rationale: querying only the entry circle cannot discover holders that just crossed the exit boundary, and checking only holders cannot discover new entrants. The union implements hysteresis without scanning every connection or entity.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: maintain reverse entity-to-holder membership in transport.
  Rationale: an entity update or removal must reach current holders even after the entity has moved outside the entry circle, and must identify exits without scanning every client. The reverse set is the transport counterpart to each connection’s visible set and is cleaned on route invalidation, transition, and terminal teardown.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: clear a player’s matching authoritative selected target when that player loses visibility of the monster.
  Rationale: otherwise server auto-attack can remain armed while the browser no longer has the target, then resume unexpectedly on re-entry. The cleanup is idempotent, affects only private command state, does not despawn or sleep the monster, and accompanies the browser’s local target clear.
  Date/Author: 2026-07-29 / Codex.

- Decision: require visible membership before accepting `select_target` or online-zone `pickup_loot`, and retain all current exact world checks.
  Rationale: these commands name dynamic entities the connection must have received. Selection remains an O(1) authoritative monster lookup, and loot still requires one-tile distance and inventory/container validation. Attacks and spells retain their existing selected-target and exact content range; visibility-exit target cleanup prevents an invisible auto-attack. NPC, merchant, quest, item, self-heal, and gateway actions remain direct and use their existing exact authority because NPCs remain in the full snapshot.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: take `routePublicationMu.Lock` across online target visibility validation and `State.SetPlayerTarget`.
  Rationale: all Stage 5 membership reconciliation and exit target cleanup run under the publication read gate after releasing `interestMu`. The rare target-selection command is currently outside that gate. An exclusive acquisition serializes its short interest check plus world mutation against exit without holding interest and world locks together. If exit wins, selection sees nonvisible membership; if selection wins, later exit clears the exact target. A stamped command token is unnecessary.
  Date/Author: 2026-07-29 / Codex.

- Decision: preserve conservative routing for direct/private and unknown messages.
  Rationale: requester-only results, self state, corrections, character refresh, level/skill cues, snapshot/control, and terminal messages are not spatial fan-out. Known world presentation gets explicit anchor routing. Any remaining zone-scoped message without a safe geometry policy stays ordered and zone-wide until a later plan classifies it; interest must fail open for observability, not silently lose protected semantics.
  Date/Author: 2026-07-29 / Codex.

- Decision: treat incomplete viewer registration in an online zone as a conservative routing fallback, not as permission to drop recipients.
  Rationale: production entry and transition install every viewer under the exclusive snapshot cut, but direct transport fixtures and any future invariant breach can expose an active route without Stage 5 state. Interest routing activates only when coverage is complete for the zone. Otherwise the existing zone route remains observable and safe; this does not run dual publication and does not weaken the production bootstrap invariant.
  Date/Author: 2026-07-29 / Codex.

- Decision: bypass multiplayer interest routing in explicitly offline zones while retaining world-cell simulation optimization.
  Rationale: `rookguard_zone1` intentionally has no shared-player audience. Its existing snapshot and direct behavior remain unchanged, including full monster, NPC, and loot baseline where applicable. Unknown zone classification still fails closed. The reusable world index may accelerate authoritative collision or monster queries regardless of network mode.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: benchmark cell sizes 4, 6, and 8 with deterministic representative layouts, but keep six as the approved production default unless this living plan is explicitly revised.
  Rationale: measured candidate counts and operation costs are useful evidence, but a benchmark run should not silently rewrite gameplay infrastructure policy. Production tuning needs real population distributions and must preserve exact results.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: do not add database schema, persistence fields, browser acknowledgement, replay, resumable sessions, distributed zone ownership, inbound command queues, command IDs, or mobile-only admission.
  Rationale: these are orthogonal roadmap concerns. Stage 5 state is process-local and connection-local, is rebuilt from canonical world state and route lifecycle, and disappears with the disposable session.
  Date/Author: 2026-07-29 / User and Codex.


## Outcomes & Retrospective

Stage 5 is implemented. One validated generic grid now serves separate six-tile authoritative-world and transport-viewer indexes. Player and monster movement collision, monster perception/chase, monster attacks, and knockback use cell candidates followed by their unchanged exact body/range and gameplay predicates; authoritative outer ticks, status effects, lair timing, direct target lookups, offline behavior, and action ranges remain unchanged. Randomized comparison covered 400 points and 200 queries at each of cell sizes 4, 6, and 8 with zero exact mismatches. The deterministic 10,000-point benchmark accepted the same 30 exact entities while six-tile cells returned 110 broad candidates.

Online route bootstrap now filters dynamic snapshot entities from the deterministic virtual camera center and atomically seeds viewer, visible, reverse-holder, entity-watermark, and camera-watermark state under the existing publication cut. Nonholders enter at 13 tiles, holders remain through 15, and known state-free presentation uses exact 16-tile anchor routing. A complete entry, ordinary state, nonauthoritative `entity_visibility_exit`, same-revision re-entry, and authoritative tombstone share a bounded per-route/entity pre-outbox sequencer; every waiting permit owns its ordinary Stage 4 reservation. Exit atomically purges pending latest state, removes only the local projection, forgets one browser kind/ID baseline, and clears stale target/loot UI. True removal remains revisioned and is sent only to holders.

The representative queued-writer fixture uses 100 viewers across multiple cells, clustered and distant monsters, repeated entity and viewer movement, boundary transitions, and anchored presentation. For its fixed publications, the zone-wide counter estimated 699 recipient obligations and 142,729 logical bytes; interest routing produced 225 and 39,842 respectively, reductions of 67.8 percent and 72.1 percent. Final membership is checked against exact 13/15 geometry, all outboxes remain writer-stalled during the fixture, and no sequencer waiter leaks. These numbers are regression evidence, not a capacity claim.

`/debug/delivery-metrics` now includes identifier-free `interest` evidence for world-cell queries, reconciliations, entries/retention/exits, stale route/entity/camera rejections, tickets created/waited/admitted/covered/canceled, current/peak waiters, exact latest-state purge, nonvisible state/actions, presentation candidates/recipients, initial dynamic entities, and estimated zone-wide versus interest recipient/logical-byte totals and avoided amounts. Final validation passed `gofmt`, `go vet ./...`, `go test ./...`, `go test -race ./...`, 34 client test files with 127 tests, and the production build with 825 transformed modules.

Keep limitations honest. Even after this plan, the server remains a single-process in-memory world with no replay, automatic resume, browser application acknowledgement, distributed zone ownership, inbound admission queue, or session-scoped command idempotency. NPCs remain static full-zone snapshot content. The viewport is capped but desktop entry is not blocked. Interest radii and six-tile cells are initial policy values that need representative production observation. Compact removed-entity revision watermarks may remain until a safe exclusive publication quiescence point or process restart; correctness metadata is never evicted merely to satisfy an arbitrary cache size.


## Context and Orientation

Nahuin uses world coordinates measured in tiles. A `world.Position` such as `{X: 10, Y: 8}` is not a pixel coordinate. The browser converts a tile-center position to Pixi stage pixels in `client/src/game-new/map/coordinates.ts` by adding one half tile on X, flipping Y through the map height, and multiplying by `TILE_SIZE`, currently 44. `client/src/game-new/camera/CameraController.ts` translates the complete Pixi world beneath a viewport.

A **world cell** is a square broad-phase bucket in this coordinate system. With a cell size of six, positions from X 0 inclusive through X 6 exclusive share one X bucket; negative coordinates must use mathematical floor rather than integer truncation. “Broad phase” means deliberately over-selecting cheap candidates. “Exact phase” means applying squared distance and every existing gameplay predicate to those candidates. A broad phase may return irrelevant entities but must never omit a relevant one.

The approved spatial policy is:

    World cell side                  6 world tiles
    Default body/body collision      actual radius A + actual radius B
    Two default 0.35 bodies          0.70 tiles
    Loot pickup                      1 tile
    Monster attack                   1 tile
    Ordinary melee                   1 tile
    Training spear                   3 tiles
    Elemental selected-target spell  4 tiles
    Slime aggro / chase              4 / 7 tiles
    Wolf aggro / chase               5 / 9 tiles
    Gateway crystal interaction      existing authored 6 tiles
    Other NPC interaction            existing authored value, currently 1
    Visibility entry                 13 tiles from camera center
    Visibility exit                  15 tiles from camera center
    World presentation               16 tiles from each source/target anchor

These values are not cell counts. For example, a wolf’s nine-tile chase radius spans one and a half six-tile cells. The grid enumerates the integer cell rectangle from `floor((centerX-radius)/6)` through `floor((centerX+radius)/6)` and the equivalent Y range. It then checks exact distance. An entity at exactly nine tiles is included; one beyond nine is excluded. Collision broad phases expand by body size and finish with the existing exact overlap predicate.

The server’s canonical live world is `server/internal/world/state.go::State`. Players, monsters, NPCs, loot containers, lairs, and gameplay maps are resident maps protected by `State.mu`. `server/internal/world/state_replication.go::CommitEntityPublicationGroupLocked` assigns one process-lifetime authoritative revision to each logical player/monster/loot mutation. It is the preferred synchronization seam for an internal spatial index: process removals by typed old key, then upsert the committed entity’s current zone and position. Processing removal before upsert is necessary for a player zone transition whose old removal and new upsert share one commit.

`server/internal/world/state_snapshot.go::SnapshotCopiesInZone` currently scans the complete resident maps. Stage 5 retains it as the offline/full-snapshot behavior and adds or refactors an online interest snapshot path that returns detached self state, public players, monsters, nonempty loot within the 13-tile entry circle, all static NPCs, quests, and map facts. The exact naming may follow repository style, but the online method and index query must execute under one world-state consistency boundary.

The primary simulation scans are in `server/internal/world/state_players.go::UpdatePlayerPosition`, `server/internal/world/monster_movement.go`, `server/internal/world/monster_effects.go`, and `server/internal/combat/monster_combat.go`. Player movement currently scans all monsters, NPCs, and online players for collision. Monster movement scans every player for perception and all relevant bodies for movement collision. Forced monster push may attempt collision up to ten times. Monster attack scans players for an in-range target. These inner scans are Stage 5 targets. `ProcessMonsterStatusEffects`, lair updates, outer monster iteration, outer player auto-attack iteration, persistence, and quest progression are not.

Current direct action authority remains in `server/internal/transport/websocket_handlers.go` and world/combat services. `handleSelectTarget` resolves a named monster. `handlePickupLoot` calls `State.PickupLoot`, which enforces the existing one-tile exact range. Player auto-attacks resolve the selected monster by ID and enforce equipment range. Spell combat enforces the prepared spell’s range. NPC interaction resolves one NPC and uses its authored interaction distance. Only target selection and online loot pickup gain a visible-membership admission check; none lose their current exact world check.

The implementation audit must classify every current action and message, using this inventory as the starting truth:

    Uses world-cell candidates plus the existing exact predicate:
      accepted player movement versus monster, NPC, and online-player bodies
      idle monster acquisition at slime/wolf aggro range
      chasing monster target retention at slime/wolf chase range
      monster proposed movement versus player, monster, and NPC bodies
      forced monster push/knockback versus nearby bodies on every attempt
      monster attack selection at the authored one-tile attack range
      authored spawn/placement collision only after runtime paths are green

    Uses O(1) identity lookup plus current exact authority; no radius scan:
      select target, with online visible-monster admission
      loot pickup, with online visible-loot admission and exact one-tile range
      player auto-attack, with selected target and exact weapon range 1 or 3
      selected-target elemental attack spell, with exact four-tile range
      NPC interaction, action, merchant, quest giver, instructor, healer,
        information dialogue, and gateway transition at authored NPC range
      self item action, spell creation, self heal/buff, clear target, save/leave

    Must keep its authoritative outer processing independent of viewers:
      player and monster status-effect time
      monster lair spawn/death/respawn time
      every monster state-machine tick, including return and wander
      every player auto-attack owner check
      cooldown, regeneration, progression, quest, loot, and persistence work
      connection/session cleanup and authoritative entity removal

    Routes by dynamic visible membership:
      public player complete state and authoritative removal
      monster complete state, lair reappearance, and authoritative removal
      nonempty loot spawn/update and authoritative removal

    Routes by exact 16-tile presentation anchors:
      attack_result from attacker and target positions
      monster_attack_result from monster and player positions
      spell_result from source and target positions
      healing_applied from the affected player position

    Never requires spatial membership:
      world snapshot/control and terminal messages
      self player state, player correction, and requester correlation/results
      prepared spell, cooldown, private character refresh, level/skill cue
      static NPC snapshot content
      unknown protected traffic, which stays conservative until classified

If the production catalog contains another message or action by implementation time, classify it explicitly in the closest category and update `Decision Log` before migrating it. Do not infer a destructive drop policy from an absent catalog row.

The connection model is in `server/internal/transport/server.go`, `routes.go`, `outbox.go`, `delivery_candidate.go`, and `delivery_catalog.go`. Every connection owns one route generation, one semantic active outbox, an optional writer-invisible bootstrap outbox, one socket writer, and delivery budgets. Stage 4 classifies protected ordered work, keyed latest state, and TTL presentation. Ordinary monster state is stored per monster and reassembled later. Route publication is protected by `Server.routePublicationMu`, and initial/transition snapshots use an exclusive cut so post-cut frames enter the matching bootstrap generation.

Stage 5 adds transport-only spatial state. A **viewer key** must identify one registered `Client` and its exact route generation; a stale key must not mutate a replacement route. A viewer record contains zone, authoritative player ID, deterministic camera center, route generation, and the authoritative player revision used for that camera. A **visible key** is zone plus dynamic entity kind plus entity ID. Each client route owns membership records keyed by visible key; a record contains its visibility cycle/phase and the entity/viewer revisions last used to evaluate it. A reverse map from visible key to viewer keys answers “which routes currently hold this entity?” without scanning all clients.

The interest router also owns `highestAudienceRevision` by zone/kind/entity ID. Entity-driven and viewer-driven reconciliation plans carry every authoritative revision they observed. Under `interestMu`, a plan may change membership only if its entity revision is not below that high-water mark and its camera revision is not below the viewer record. Equal revisions must describe equal normalized geometry/lifecycle or are a terminal invariant, matching Stage 4’s equal-revision conflict policy. An accepted newer revision advances the watermark before locks are released. An authoritative removal advances the watermark before clearing holders. Keep a removed identity’s compact watermark while an older plan might still exist. After the removal publication releases its shared publication gate, a maintenance path may acquire `routePublicationMu.Lock`, wait for every read-gated publication/reconciliation and its sequencer permits to drain, re-read canonical world state without holding `interestMu`, and prune the membership plus watermark under `interestMu` only if the same-key entity is still absent. Keeping the watermark until process restart is the correct initial implementation if bounded pruning is not yet justified. Never use LRU or size-only eviction for correctness metadata.

An entity reconciliation uses this state as follows. Compare its detached projection revision with current canonical entity metadata and reject an upsert that is no longer current before taking `interestMu`. Under `interestMu`, recheck `highestAudienceRevision` so a newer concurrent plan wins, gather current reverse holders, query viewer cells intersecting the entity’s 15-tile bounding square, and calculate against the current viewer records rather than a previously captured membership diff. Union and deduplicate holders and candidates. Exclude the entity’s owning player from its own public-player audience. A current holder remains when exact camera distance is at most 15; otherwise plan exit. A nonholder enters when distance is at most 13; otherwise it receives nothing. Retained holders may receive ordinary latest state. New holders receive only a complete ordered entry for this publication; they do not also receive its ordinary state.

A viewer reconciliation is the dual operation. It carries the authoritative self-player revision that produced the camera. Briefly snapshot its current visible keys under `interestMu`, release that lock, and query detached world copies for the union of those keys and world-index candidates intersecting the proposed camera’s 15-tile bounding square. Reacquire `interestMu`, reject the whole plan if its camera revision is below `viewer.CameraRevision`, and only then update the viewer center/revision. Re-read the current visible set rather than applying the earlier snapshot as a diff; union it with the detached candidates, exclude self and empty loot, and apply the same holder/nonholder radii. A holder added after the first snapshot uses its current `highestAudienceRevision` geometry. Skip any individual detached entity whose revision is below its watermark, and treat a removal watermark as absent, which handles a newer entity update/removal racing the detached viewer plan. Fetch every complete entrant projection before this final interest critical section. Do not hold the world mutex while holding the transport interest mutex or an outbox mutex.

Planning membership does not itself append to an outbox. While holding `interestMu`, assign every interest-routed candidate a same-key sequencer ticket and visibility cycle in semantic order, then release the lock. The current producer goroutine attaches a normal Stage 4 reservation whose `FirstPendingAt` is the planning time and waits for the serving ticket without holding world, interest, client, sequencer, or outbox locks; it retains the publication read gate until permit completion. Entry, ordinary state, exit, authoritative removal, and re-entry for one route/entity therefore call the existing outbox only in ticket order. On success, coverage, route cancellation, or admission failure, the permit advances exactly once and wakes the next ticket. Do not spawn one goroutine per ticket. Other entity keys and direct ordered work remain independently admissible.

The fixed camera contract must use the exact existing coordinate transform. Given a viewport width `vw`, height `vh`, map width and height in tiles, and authoritative player tile-center position:

    playerStageX = (playerX + 0.5) * 44
    playerStageY = (mapHeight - playerY - 0.5) * 44
    mapPixelWidth = mapWidth * 44
    mapPixelHeight = mapHeight * 44
    minWorldX = min(0, vw - mapPixelWidth)
    minWorldY = min(0, vh - mapPixelHeight)
    jsRound(value) = floor(value + 0.5)
    worldX = jsRound(clamp(vw * 0.50 - playerStageX, minWorldX, 0))
    worldY = jsRound(clamp(vh * 0.58 - playerStageY, minWorldY, 0))
    centerStageX = vw * 0.50 - worldX
    centerStageY = vh * 0.50 - worldY
    cameraCenterX = centerStageX / 44 - 0.5
    cameraCenterY = mapHeight - centerStageY / 44 - 0.5

The client uses `vw = min(actual logical stage width, 956)` and `vh = min(actual logical stage height, 440)` for rendering. The server always uses `vw = 956` and `vh = 440` for online interest. Both round after clamping exactly as JavaScript does; Go must use `math.Floor(value + 0.5)`, not `math.Round`, so `-1.5` becomes `-1`. This is exact at the maximum baseline and conservative for smaller screens; no client-authored resize message is needed. Tests must cover fractional player positions around positive and negative half-pixel translations, a large map center, all four map edges, all four corners, maps smaller than the viewport, and at least two smaller client sizes to prove their visible rectangles are subsets of the server baseline.

The browser’s `EntityRevisionLedger` in `client/src/game-new/replication/EntityRevisionLedger.ts` currently accepts revisioned upserts/removals and replaces all maps on snapshot. Add a narrow `forget(kind, id)` used only by visibility exit. `GameClient` validates the exit’s zone, dynamic kind, and identifier before removing the corresponding scene projection. It must not call `acceptRemoval`, invent a revision, or clear another kind with the same identifier.

Online-zone lifecycle is different from offline behavior. Only `world.IsOnlinePlayerZone(zoneID)` routes through viewer interest. An online world snapshot filters dynamic players, monsters, and loot. Offline snapshots and direct messages keep their current semantics and do not create viewer keys or visible sets. Unknown zones remain errors; do not interpret an unknown value as offline.


## Plan of Work

### Milestone 1: Build one reusable grid and one authoritative world index

Create `server/internal/spatial/grid.go` and `grid_test.go`. Keep the package independent of `world` and `transport` to prevent import cycles. Define a finite `Point`, integer `Cell`, generic `Entry[K comparable]`, and `Grid[K comparable]` with a constructor that rejects nonfinite or nonpositive cell sizes. The grid owns key-to-point records and cell-to-key membership. Its `Upsert` transactionally moves a key between cells; `Remove` is idempotent; candidate query enumerates every cell touched by a circle’s bounding square; and empty cell maps are deleted. The caller owns concurrency. Candidate order is unspecified, so every behavior that needs stable order sorts by semantic kind and ID after querying.

Add pure `DistanceSquared` and `WithinRadius` helpers. Reject negative/nonfinite radii and nonfinite points rather than permitting NaN to bypass comparisons. Test cell boundaries at `-6`, just below/at/above `0`, `6`, and `12`; movement between cells; replacement in the same cell; idempotent removal; exact radius inclusion; no duplicate candidates; and a brute-force property fixture comparing grid candidates plus exact filtering against a complete scan for cell sizes 4, 6, and 8.

Add `server/internal/world/spatial_index.go`. Define a private entity kind and composite key so the same text ID may independently identify a player, monster, NPC, or loot container. Own one grid per zone/map and use six as the production cell size. Index every player, living or dead resident monster that still has an authoritative projection, NPC, and nonempty loot container. Empty or removed loot is absent. Store only identity and position in the grid; canonical structs remain in `State`.

Initialize the index lazily from resident state before the first spatial query, because many current tests build fixtures by inserting directly into exported maps. Production mutations thereafter keep it synchronized. Add an explicit rebuild helper used by server startup after bulk map/NPC/lair initialization and by focused tests that intentionally mutate exported fixture maps after their first query. Do not add periodic scans. Update existing fixture builders where necessary rather than making every production query compare the whole world to the index.

Extend `EntityRemovalIntent` with an internal `Kind` value and update every caller. Keep `EntityTombstone` and all JSON payloads unchanged. In `CommitEntityPublicationGroupLocked`, validate and apply typed removals to the index before typed upserts. Upserts use each entity’s current zone and position. In a grouped world-lock transaction such as monster movement, update the index immediately after each successful canonical position change so later candidate queries observe it; final commit repeats a harmless same-position upsert. `InitializeNPCs` atomically rebuilds the NPC lane after replacing the authored NPC map. Bulk initializers and any mutation path that changes indexed canonical position/existence without a replication commit must explicitly update or rebuild the corresponding lane.

Expose narrow locked and detached world query methods rather than the grid itself. Simulation code already holding `State.Lock` uses `...CandidatesLocked` methods that return canonical pointers for specified kinds. Transport uses a detached query that acquires world authority, exact-filters by zone/radius/kind/alive/nonempty policy, stable-sorts keys, and returns complete copies. Add an online interest snapshot method that captures the owner plus radius-filtered public players, monsters, and loot and all NPCs under one state lock.

This milestone is accepted when grid exact results equal brute force, all indexed mutation/removal/zone-transition/NPC/loot cases pass, offline snapshots remain byte-semantically unchanged, and no production caller can mutate transport state through the world index.


### Milestone 2: Replace simulation full scans only where geometry is the broad phase

Before changing each loop, add behavior fixtures that run the current full-scan result against crowded maps. Record acceptance/rejection, chosen target, changed authoritative projections, revision grouping, collision recovery, and publication facts—not iteration counts. Then migrate one query at a time.

In `UpdatePlayerPosition`, ask the world index for monsters, NPCs, and, only in online player zones, other players whose bodies might overlap the proposed endpoint. Use conservative query padding based on the moving player and maximum included body radius. Preserve map walkability, speed validation, self exclusion, dead/entity rules, and the exact “already overlapping but not moving closer” epsilon behavior. Update the player’s index record through the existing commit.

In `monster_movement.go`, keep the deterministic outer iteration of every live monster. An idle monster queries living players only to its authored aggro radius. A chasing monster queries to its authored chase radius. A returning monster performs no player query. If equal-distance candidates exist, stabilize the previously undefined map-order tie by lexicographic player ID and record that fact in this plan. Movement collision queries nearby players, monsters, and NPCs around each proposed endpoint, then calls the unchanged exact collision and walkability logic. Wander and return behavior continue even with no viewers.

In `monster_effects.go`, use the same indexed collision candidate path for each forced push attempt. In `combat/monster_combat.go`, replace the inner all-player scan with a locked world query bounded by that monster’s authored attack range, then preserve alive, zone, exact distance, cooldown, defense, progression, revision, and publication behavior.

Do not spatialize `ProcessPlayerAutoAttacks`: it already uses one selected target per player and must retain the outer player loop. Do not skip status-effect processing, lair timers, dead-state transitions, return/wander updates, persistence, or quests. Authored NPC/lair placement collision can adopt the index only after the gameplay paths are green; it is lower priority and must preserve its current initialization atomicity.

Add candidate-count instrumentation only to benchmarks or a fixed-cardinality world query recorder; do not add entity IDs to metrics. Benchmarks compare complete scan with cell sizes 4, 6, and 8 across sparse, clustered, and boundary-heavy fixtures and assert semantic equality before reporting time/candidate counts. Six remains the default.

This milestone is accepted when the same fixtures produce the same authoritative outcomes and revisions, focused race tests pass, crowded-map benchmarks show fewer exact candidates for local actions, and a test proves an unseen monster still wanders, returns, takes a timed effect, attacks an in-range player, and participates in lair timing.


### Milestone 3: Fix the maximum camera viewport and add browser visibility lifecycle

In `client/src/game-new/constants.ts`, add named `MAX_GAME_VIEWPORT_WIDTH = 956`, `MAX_GAME_VIEWPORT_HEIGHT = 440`, `CAMERA_PLAYER_X_RATIO = 0.5`, and `CAMERA_PLAYER_Y_RATIO = 0.58` beside `TILE_SIZE = 44`. Refactor `CameraController` around a pure camera-geometry helper that returns the world translation and camera center. Preserve the current operation order: calculate target translation, clamp it, apply `Math.round`, then derive camera center from the rounded translation. Keep rendering behavior identical below the cap and make fractional, edge, corner, and small-map results directly testable. The matching Go helper uses `math.Floor(value + 0.5)` rather than `math.Round`.

Change `.game-client-stage` in `client/src/styles.css` to be centered, width/height 100 percent, and max 956 by 440 logical pixels. The full `.game-client-shell`, HUD, joystick, and modal backdrops remain full-screen. Letterboxed area shows the shell background and cannot reveal the Pixi world.

Refactor `GameInput` and `MobileGameMode` so pointerdown for scene gestures is attached to an explicit stage surface while keyboard and joystick ownership remain on the shell. Center the stage with transform-free layout rather than a stage transform, making `offsetLeft`/`offsetTop` its shell-local origin. One pure conversion returns both `shellPoint` and `stagePoint` plus `insideStage`. In normal orientation, derive `shellPoint` from the shell rectangle. In the CSS portrait-rotation fallback, derive it with the existing client-to-rotated-shell transform. In both cases, derive `stagePoint` by subtracting the stage origin. Reject scene pointerdown when `insideStage` is false instead of clamping letterbox clicks onto an edge. Use `stagePoint` and the stage’s client dimensions for movement-zone proportions, gesture distance, and Pixi screen coordinates. Use `shellPoint` when writing `left`/`top` for the fixed dynamic joystick, so a centered stage offset is restored exactly. Add tests for a centered capped desktop stage, an uncapped smaller stage, both letterbox sides, touch drag, UI interception, portrait fallback, and the rendered joystick center in normal and fallback layouts.

Add `EntityVisibilityExitMessage` to `server/internal/protocol`, `client/src/shared/types.ts`, and the browser message union. Its exact wire shape is:

    {
      "type": "entity_visibility_exit",
      "payload": {
        "entityKind": "player" | "monster" | "loot",
        "entityId": "nonempty identifier",
        "zoneId": "current online zone"
      }
    }

Add strict Go construction validation and throwing TypeScript validation. In `EntityRevisionLedger`, add `forget("public-player" | "monster" | "loot", id)`; do not permit `self-player`. In `GameScene`, add local visibility-removal methods that remove a public player, authoritative monster, or loot view without accepting a tombstone. In `LootController`, close a matching open container. In `TargetController`, clear a matching target locally without sending a redundant command; the server independently performs matching authoritative target cleanup.

Handle `entity_visibility_exit` in `GameClient` only after active snapshot application. Validate zone and kind, forget exactly the ledger key, remove exactly the scene entity, then reconcile target or loot UI. A visibility exit for the self player, an unsupported kind, wrong zone, empty ID, or malformed payload is a protocol violation under the client’s existing fail-closed message handling. Keep revisioned removal handling unchanged.

This milestone is accepted when the maximum viewport cannot reveal more than 956 by 440 pixels, scene taps map to the same world point used by Pixi, the fixed joystick appears under the initiating touch despite letterboxing/rotation, camera fixtures match JavaScript rounding in both runtimes, visibility exit removes and forgets one kind, stale state is accepted only after an intentional visibility forget/entry cycle, and a tombstone still blocks stale resurrection.


### Milestone 4: Make online bootstrap and current membership exact

Add `server/internal/transport/interest.go` and focused tests. Define an `InterestConfig` with production defaults for six-tile cells, 13 entry, 15 exit, 16 presentation, 956-by-440 viewport, 44 pixels per tile, and 0.50/0.58 camera anchors. Validate finite positive geometry, `entry < exit <= presentation`, positive viewport/tile values, and camera ratios within zero and one. Existing server construction receives defaults; tests can inject smaller radii and viewport sizes without changing `DeliveryConfig`.

Add one transport-owned viewer grid per online zone, one membership map per exact client route generation, reverse holder sets, per-key sequencer state, and `highestAudienceRevision` records. Protect geometry, membership, revision watermarks, and ticket allocation with a dedicated `interestMu`. Use an opaque viewer key containing the `Client` pointer identity plus route generation, or an equivalent stable internal key; never expose it on the wire. Every mutation validates that the registered client, player, route zone, route state, and generation still match. Viewer records carry `CameraRevision`; membership records carry cycle, phase, last entity revision, and last camera revision.

Document and enforce lock order. `routePublicationMu` remains the outer publication/snapshot gate. Never hold `world.State` while acquiring `interestMu`, `clientsMu`, `Client.deliveryMu`, a sequencer wait, or an outbox lock. Never call a world mutation while holding `interestMu`. Gather detached world copies and current revision metadata first; plan membership, advance watermarks, and allocate tickets under `interestMu`; release it; obtain/attach the existing client delivery reservation; wait for the serving ticket while retaining only the publication read gate; then admit prepared work. If target cleanup is returned by reconciliation, call the idempotent world helper only after releasing `interestMu` but while retaining the publication read gate. Outbox admission failure follows Stage 4’s existing terminal connection policy.

Implement pure reconciliation planning before side effects. The planner takes current membership, exact viewer/entity positions, entity kinds, entity revisions, camera revision, and policy and returns stable-sorted entries, retained keys, exits, and target-cleanup facts. It uses 13 for nonholders and 15 for holders. Invoke it under `interestMu` against re-read current membership and viewer records, using detached world inputs gathered beforehand; do not apply a diff computed from the earlier visible-key snapshot. First reject stale route generation, stale entity revision, or stale camera revision; then apply the result transactionally to per-client/reverse sets and allocate sequencer tickets. Equal authoritative revision with different position/lifecycle is a terminal invariant rather than an alternative membership decision.

Membership is a small state record, not a Boolean. Planning an entry allocates a checked nonzero visibility cycle, records `entering(c)` in both directions, and allocates that key’s next admission ticket before releasing `interestMu`; this lets concurrent publications append later semantic tickets without racing the ordered ring. After the entry ticket successfully appends its complete ordered projection, change membership to `established(c)` only if the record is still `entering(c)`; a later planned exit or re-entry must not be regressed by entry completion. Retained ordinary state uses later tickets in `c`. Planning exit changes membership to `exiting(c)`, prevents new ordinary state tickets in `c`, and appends an exit ticket after every earlier same-key ticket. When serving, exit transactionally purges pending latest state for the key and appends the ordered visibility exit, then removes both membership directions only if they still name `c`, and retires that cycle. Re-entry may be planned while `c` is exiting: allocate `c+1`, replace the current record with `entering(c+1)` while retaining reverse discovery, and allocate its complete-entry ticket after the exit ticket. Exit completion for `c` must not delete `c+1`, and entry completion establishes only its own current cycle. Authoritative removal uses the newest current cycle’s next ticket and replaces any still-unclaimed visibility-exit/entry work it makes obsolete; it advances the entity watermark before clearing membership. A permit already claimed for admission defines the earlier semantic transition and must settle before the removal ticket.

Implement the sequencer without a worker goroutine. A producer with ticket `n` waits on a cancelable condition/channel until `serving == n`, calls the existing admission path without holding the sequencer mutex, then completes the ticket once. Its immutable candidate already owns a normal `deliveryReservation`, so the wait consumes one entry/logical-byte obligation and its age begins at planning. Admission transfers that same reservation to the bootstrap or active outbox. Coverage or cancellation releases it. Route abort marks the sequencer canceled, wakes all waiters, and releases each not-transferred reservation exactly once. The per-client/global limits therefore bound simultaneous waiters. Global pressure may abort a waiting or serving client; cleanup never waits for a ticket and the serving producer observes cancellation afterward.

Refactor initial online entry and online zone transition under the existing exclusive `routePublicationMu` cut. After the authoritative player is installed or moved, calculate the clamped camera center, capture a 13-tile dynamic snapshot plus its process revision cut, and install the exact bootstrapping viewer/membership/reverse state for that route generation before releasing the cut. Seed `viewer.CameraRevision` from the authoritative viewer copy and each member’s entity revision and `highestAudienceRevision` from that entity’s projection in the same cut; keep the snapshot’s global cut revision only as barrier context, never as a substitute for each entity revision. The snapshot itself is the initial complete entry for all seeded cycles; do not enqueue redundant entry messages for them. Post-cut publications allocate tickets against the installed bootstrap membership and existing writer-invisible semantic outbox. The exclusive activation cut waits for all publication readers, requires the route sequencer to have no untransferred serving/waiting ticket, and then performs snapshot admission, bootstrap drain, and activation with the same watermarks and route generation. Any failure cancels tickets, releases staged reservations, unregisters the viewer, and clears both membership directions before terminal cleanup.

On route suspension, transition, invalidation, connection termination, and terminal abort, remove the viewer index entry and every reverse membership for that exact generation. Do not send visibility exits to the departing client before a replacement snapshot; snapshot replacement already clears its dynamic scene. Other clients still receive authoritative player removal/zone-departure according to their holder sets.

Keep offline entry and transition on the current path: no viewer key, visible set, reverse set, or dynamic snapshot filtering. Tests must prove unknown zones do not silently take that bypass.

This milestone is accepted when snapshot arrays exactly equal installed online membership, a post-cut entity move is buffered after the snapshot, stale route/entity/camera revisions cannot change newer membership, cleanup leaves no reverse holders or sequencer reservations, online/offline behavior diverges only as specified, and race tests find no lock inversion, ticket leak, watermark regression, or membership leak.


### Milestone 5: Route all known spatial state and presentation through membership

Extend Stage 4 delivery intent with explicit visibility entry and visibility exit transitions and carry a checked `VisibilityCycle` plus sequencer ticket on every interest-routed candidate before outbox admission. Do not place the ticket queue inside `outbox.slots`, skip an ordered head, or teach the writer to reorder. The pre-ring sequencer is the only production route from interest planning to existing active/bootstrap outboxes. Once a ticket is serving, strip sequencer-only metadata and use the unchanged delivery class machinery.

Add one outbox transaction for a serving exit/removal ticket that validates exact route/key, purges pending latest state for that key, and appends the ordered transition before releasing the outbox lock. It returns released entry/logical-byte counts for metrics. Any already selected state necessarily precedes the transition because one writer cannot select again until its write returns. Because every earlier same-key admission permit settled before this transaction, no old-cycle candidate can arrive later; writer completion needs no cycle callback. Do not compare visibility cycles by authoritative revision. Keep the cycle counter per exact client route and never reuse it after exit or route replacement.

Preserve `entry(c) -> state(c) -> exit/removal(c) -> entry(c+1) -> state(c+1)` ring admission under rapid churn even when producers reach the sequencer wait in reverse scheduling order. Exhaustion, a missing ticket, duplicate completion, a candidate bypassing the sequencer, equal-revision conflicting geometry, or an impossible phase transition is terminal rather than silently dropped. Add deterministic tests where exit is planned while entry admission is paused; an old state permit is paused before reservation/admission; same-revision re-entry follows exit; removal races pending entry; global pressure aborts a waiter and a serving ticket; and unrelated ordered work retains normal FIFO by its actual ring admission.

Replace whole-zone public-player, monster, and loot fan-out in `routes.go`, `gameloop.go`, and `websocket_handlers.go` with typed interest publication helpers. A complete entity upsert reconciles the union of current holders and viewer candidates. Retained holders receive ordinary state, entrants receive only ordered complete entry, and exiting holders receive only ordered visibility exit. Ordinary monster batches remain fragmented and reaggregated per Stage 4, but each monster may now have a different recipient set. Prepare each immutable complete projection once before fan-out.

An authoritative removal has no new spatial candidates. Send the existing revisioned removal only to current holders, clear membership in both directions, and purge covered latest state through Stage 4’s lifecycle rules. Do not send visibility exit or forget the browser tombstone. A same-ID respawn/upsert later reconciles current candidates and uses a complete ordered entry.

For accepted player movement, perform both halves of routing under the publication discipline: update that connection’s camera center only if the player revision is at least `viewer.CameraRevision`, reconcile what the mover can see, then reconcile which other viewers hold the mover’s public player projection. The world index is already updated by the authoritative commit. For monster movement/effects/combat and loot spawn/update, compare the detached projection with current canonical entity revision/existence, then transactionally compare/advance `highestAudienceRevision` under `interestMu`. An older projection cannot change membership after a newer one. A viewer plan captured before that advance skips the stale entity when it later applies. Authoritative removal advances the same watermark before membership deletion, and a newer same-ID reappearance must carry a strictly greater revision. Stage 4 and the browser ledger remain final state convergence defenses.

Route known state-free world presentation to viewers within exact 16-tile distance of either source or target anchor, deduplicated across anchors. Use positions already captured in normalized payloads/publication facts; do not reread mutable world state merely to route an older presentation. Apply this to `attack_result`, `monster_attack_result`, `spell_result`, and `healing_applied`. Keep `character_level_up` and `skill_level_up` direct to the affected player. Keep private success/failure, prepared spell, correction, character refresh, snapshot/control, terminal, and unknown protected traffic on current direct or conservative paths.

Add `State.ClearPlayerTargetIfMatches(playerID, monsterID)` and call it for monster exits returned by viewer reconciliation after releasing interest locks but before releasing the surrounding `routePublicationMu.RLock`. Browser exit clears the same local selection. Handle `select_target` as a rare explicitly exclusive interest command: keep it outside the message loop’s generic publication read gate, acquire `routePublicationMu.Lock` inside the handler, validate registered active route generation and established visible-monster membership under `interestMu`, release `interestMu`, call `State.SetPlayerTarget` while still holding the exclusive gate, then unlock. Do not add `select_target` to durable mutation accounting; the gate is for visibility atomicity. If exit wins first, selection fails membership; if selection wins first, later exit clears the exact target. Add a deterministic hook/test paused after membership validation to prove no exit can interleave before the world mutation.

Require active exact-generation visible membership for online `pickup_loot`, then preserve its exact one-tile distance, authoritative existence, inventory, and container checks. Its existing durable publication read gate and exact range remain; authoritative removal makes a raced pickup fail, and a one-tile valid container cannot be outside the 13/15 camera baseline. Offline zones bypass membership admission. Fail or ignore rejected commands with their existing command-family semantics and fixed-cardinality counters.

Audit every production dispatch against a written routing catalog in tests. The catalog must state one of: direct/private, snapshot/control ordered, dynamic entity membership, authoritative removal to holders, 16-tile anchored presentation, static NPC snapshot, or conservative unknown zone-wide. No public player, monster, loot, or known world-presentation publisher may accidentally retain an unreviewed whole-online-zone broadcast.

This milestone is accepted when a delta cannot precede entry; nonvisible ordinary state is skipped; exit purges queued state; no late old-cycle permit survives exit; same-revision rapid re-entry starts with a complete projection; tombstone and visibility exit remain distinct; newer entity/viewer geometry cannot be regressed by stale reconciliation; monster batch recipients differ correctly; target selection is atomic with exit cleanup; selected target and loot UI close on exit; and direct/private results remain unaffected.


### Milestone 6: Prove reduction, unchanged simulation, and operational visibility

Extend the existing identifier-free `/debug/delivery-metrics` snapshot with fixed-cardinality interest metrics. Record world-cell queries, cells visited, broad-phase candidates, and exact accepted counts by a small fixed use class; viewer/entity reconciliations; entries, retained entities, exits, and stale route/entity/camera revision rejections; sequencer tickets created, waited, admitted, covered, canceled, and current/peak reservation-accounted waiters; nonvisible state skipped; latest-state bytes/entries purged on exit; presentation candidates and recipients; initial dynamic snapshot counts; and estimated zone-wide recipients/logical bytes avoided. Do not label player, entity, zone, connection, message ID, or map ID.

Add a deterministic representative-load test with multiple world cells, at least 100 viewers, clustered and distant dynamic entities, repeated monster/player movement, presentation, boundary exits, and slow writers. Run the same logical publications through a test-only zone-wide baseline counter and the interest router. Assert equal final authoritative world state and equal final client state for relevant entities, while interest admits fewer recipient obligations and fewer logical bytes. Assert the actual reduction from the fixture rather than a timing threshold. Keep Stage 4 global/local budgets and fair scheduling active.

Add hysteresis churn tests that oscillate at 12.99, 13, between 13 and 15, exactly 15, and beyond 15. A nonholder enters at or below 13. A holder does not exit anywhere through exactly 15. A holder exits only beyond 15 and cannot re-enter until returning to 13 or below. Verify cell boundaries do not affect these outcomes.

Run normal and race suites, `go vet`, TypeScript tests, production build, and formatting audits. Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md` with the implemented two-layer design, exact policies, transition/tombstone distinction, viewport contract, metrics, measured representative reduction, and known limitations. Update the roadmap HTML only if this repository’s established practice marks completed stages there; do not rewrite the approved Stage 5 requirements.

This milestone and Stage 5 are complete only when all exit checks in the roadmap are observable: only explicit online zones use multiplayer interest; cell candidates plus exact radius decide visibility; each route owns one visible set; entry precedes state; exit removes locally and purges pending state without tombstone semantics; initial population is filtered; rapid boundary churn is serialized without a new wire identity; representative fan-out and logical bytes decrease; and authoritative simulation remains unchanged.


## Concrete Steps

Run all commands from the repository root unless a command begins with `cd`. Before editing, confirm the intended branch and preserve unrelated user changes:

    git status --short
    git branch --show-current
    git log -1 --oneline

The planning baseline is:

    0d661fd docs: complete semantic delivery stage
    branch: quests-npc
    server: all packages pass
    client: 32 files, 122 tests pass
    client build: 825 modules transformed

After Milestone 1, format and run the spatial/world contracts:

    cd server
    gofmt -w internal/spatial internal/world
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/spatial ./internal/world -run 'Test(WorldCell|Spatial|Snapshot|EntityPublication|NPC|Loot)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/spatial ./internal/world

Before Milestone 1, the new `TestWorldCellGridMatchesBruteForce` and `TestSpatialIndexTracksZoneTransitionRemovalBeforeUpsert` tests do not exist. Afterward they pass and demonstrate candidate completeness plus typed index maintenance.

After Milestone 2, run behavior-equivalence and benchmark evidence:

    cd server
    gofmt -w internal/world internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat -run 'Test(PlayerMovement|MonsterMovement|MonsterAttack|MonsterPush|SpatialSimulation)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world -run '^$' -bench 'BenchmarkSpatialCandidates' -benchmem

The benchmark transcript must show semantic-equality assertions passing before timing is reported. Record candidate counts for cell sizes 4, 6, and 8 in `Artifacts and Notes`; do not select a new default from one microbenchmark.

After Milestone 3, run protocol and browser geometry/lifecycle tests:

    cd server
    gofmt -w internal/protocol
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol -run 'TestEntityVisibilityExit'

    cd ../client
    npm test -- --run \
      src/game-new/camera/CameraController.test.ts \
      src/game-new/input/GameInput.test.ts \
      src/game-new/mobile/MobileGameMode.test.ts \
      src/game-new/replication/EntityRevisionLedger.test.ts \
      src/game-new/scene/GameScene.authoritativeState.test.ts
    npm run build

Add the exact files if Vitest’s current names differ; do not weaken the scope to a substring that runs no tests. The new camera fixtures at fractional negative half-pixel translations and a map edge must fail before the pure shared geometry helper exists and pass with JavaScript-compatible rounding. Input tests must assert the fixed joystick’s final CSS center after adding stage offset in normal and rotated fallback layouts, not only its movement vector.

After Milestone 4, run snapshot, route, and race tests:

    cd server
    gofmt -w internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport -run 'Test(Interest|VisibleSet|VisibilitySequencer|RevisionWatermark|InitialInterestSnapshot|RouteBootstrap|ZoneTransition)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport -run 'Test(Interest|VisibleSet|VisibilitySequencer|RevisionWatermark|InitialInterestSnapshot|RouteBootstrap|ZoneTransition)'

After Milestone 5, run the complete semantic ordering and browser convergence matrix:

    cd server
    gofmt -w internal/protocol internal/world internal/combat internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/world ./internal/combat ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport -run 'Test(Interest|Visibility|SemanticOutbox|DeliveryScheduler|RouteBootstrap|Writer)'

    cd ../client
    npm test -- --run
    npm run build

The focused transport suite must include named cases equivalent to `TestVisibilitySequencerAdmitsEntryBeforeEarlierScheduledExit`, `TestVisibilitySequencerWaiterReservationsCountTowardBudgets`, `TestVisibilitySequencerAbortReleasesWaitersOnce`, `TestVisibilityExitPurgesLatestStateTransactionally`, `TestVisibilityCompletionCannotRegressNewerCycle`, `TestLateOldCycleStateCannotAdmitAfterExit`, `TestSameRevisionRapidReentryUsesCompleteProjection`, `TestAuthoritativeRemovalDoesNotForgetTombstone`, `TestNewerEntityRevisionRejectsOlderOutOfRangeReconcile`, `TestRemovalWatermarkRejectsOlderUpsert`, `TestNewerCameraRevisionRejectsStaleViewerReconcile`, `TestSnapshotSeedsInterestRevisionWatermarks`, `TestRemovalWatermarkPrunesOnlyAtExclusiveQuiescence`, `TestSelectTargetCannotRaceVisibilityExit`, `TestMonsterBatchUsesPerEntityRecipients`, `TestStaleRouteCannotMutateVisibleSet`, and `TestOfflineZoneBypassesInterest`.

For final validation:

    cd server
    test -z "$(gofmt -l .)"
    go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...

    cd ../client
    npm test -- --run
    npm run build

    cd ..
    git diff --check
    git status --short

If the complete race suite approaches an environment timeout, run it package by package and record every package result; do not omit `internal/world`, `internal/combat`, or `internal/transport`. The only expected baseline warnings are npm’s unknown `store-dir` configuration warning and Vite’s large-chunk advisory.


## Validation and Acceptance

Acceptance is behavioral, not merely structural.

Create a deterministic grid fixture with entities on the same point, exact cell edges, negative coordinates, exact action radii, and just outside each radius. For every query, compare exact-filtered results with a brute-force scan. Moving or removing a key changes only the expected old/new bucket. Repeat using four-, six-, and eight-tile cells; exact accepted sets must be identical.

For simulation, run paired fixtures before and after broad-phase migration. A player is blocked by a nearby monster, NPC, or online player and is not blocked by a distant or offline player. An already-overlapping pair may move apart. Slimes and wolves acquire, chase, abandon, return, wander, collide, and attack at their unchanged exact content radii. Forced push does not cross another body. Revision groups and publications remain complete. A world with zero viewers produces the same time-based monster/lair/status outcomes as one with viewers.

For camera geometry, render or test a 956-by-440 stage and prove its approximately 21.73-by-10-tile rectangle lies within the 13-tile circle at map center. At edges and corners, compare the maximum client world translation and server virtual camera center against the exact rounded formula in this plan. Include translations immediately below, at, and above positive and negative half-values; both runtimes produce JavaScript `Math.round` results. For smaller stages, prove the actual visible world rectangle is contained in the maximum-baseline rectangle; exact centers need not match. On a larger desktop, the Pixi canvas remains capped and centered. Scene taps in letterboxing do nothing; taps inside the stage select the same world coordinate in normal and portrait-fallback layouts. A touch started at a known shell point renders the fixed joystick centered at that shell point even when the stage has nonzero left/top offset.

For initial online population, place dynamic entities at camera distances 12.99, 13, 13.01, 15, and 15.01. A fresh route’s snapshot contains only entities at 13 or less, excludes its own public-player projection, contains all static NPCs, and seeds exactly the same visible/reverse membership. A post-cut move is buffered after the snapshot and cannot disappear between capture and activation.

For transition ordering, pause the entry producer after it receives ticket 1 but before ring admission, then plan exit ticket 2 from another producer and let that producer reach its wait. Prove exit cannot enter the ordered ring first. Resume entry, admit/purge/exit, and verify ticket/reservation completion once. Repeat with an ordinary state ticket delayed by global-pressure recovery and prove exit waits until that state is admitted or covered; after exit admission no old-cycle candidate can appear. Block a fake writer, re-enter without mutating the entity, and observe `complete entry(c) -> state(c) -> visibility exit(c) -> complete entry(c+1) -> later state(c+1)` on the wire. The re-entry may carry the same valid authoritative revision. The browser removes and forgets on exit, accepts the complete re-entry, then continues rejecting older projections. Repeat with a real tombstone and prove the ledger is not forgotten. Abort while one ticket serves and another waits; all reservations release once and neither waiter can touch a replacement route.

For entity and viewer motion, test both dual reconciliations. Moving an entity updates old holders, entrants, and exits without scanning all clients. Moving one viewer updates its camera index and dynamic set without scanning all entities. A current holder at exactly 15 remains; beyond 15 it exits. A nonholder at 14 does not enter; at 13 it does. Crossing a world-cell boundary alone causes no lifecycle change. Then force revision races: newer in-range entity geometry followed by older out-of-range geometry cannot exit; newer removal followed by older upsert cannot enter; an older camera plan cannot overwrite a newer viewer center; and a viewer plan carrying an old entity copy cannot recreate membership after a newer entity reconcile/removal. Snapshot and bootstrap transfer preserve all watermarks. A separate hook proves watermark pruning blocks on the exclusive publication gate, rechecks canonical absence without holding `interestMu`, and cannot race an older read-gated plan.

For actions, an online client cannot select a monster or pick up loot it has never received or has exited. Pause target selection after visible-membership validation; an exit cannot run until the exclusive publication gate allows selection to finish, after which that exit clears the exact target. Reverse acquisition order and prove selection sees nonvisible membership and does not mutate world state. A visible but out-of-action-range target still fails the existing exact melee, spear, spell, loot, or NPC rule. An exited selected monster clears browser and server selection. Direct private results, corrections, character refresh, NPC interaction, merchant trade, quest commands, item actions, and terminal messages remain deliverable without spatial membership.

For fan-out, the representative-load test must report both the zone-wide baseline obligations and interest-routed obligations for the same immutable publications. Interest must admit fewer recipients and logical bytes while every retained client converges to the correct relevant state. Slow-writer behavior must still honor Stage 4 local/global budgets, coalescing, TTL, fair service, and terminal pressure.

For manual observation after automated tests, start Supabase and the game using the repository’s documented development commands, sign in with two online-zone characters, and move them across the 13/15 thresholds around a monster or loot container. Use `/debug/delivery-metrics` to observe entries/exits, skipped state, and avoided fan-out. Confirm no visible pop at the viewport edge, no stale target/loot modal after exit, and a complete reappearance after returning. Repeat `rookguard_zone1` and confirm its offline behavior remains unchanged. Do not claim production capacity from this manual run.


## Idempotence and Recovery

The code changes are additive and can be applied incrementally. Grid upsert replaces one key’s old membership, grid removal is idempotent, route cleanup removes both visibility directions idempotently, and target cleanup succeeds harmlessly when the target is already clear. Rebuilding the world index from canonical maps must construct a fresh candidate index and swap only after successful validation; a failed rebuild leaves the old index intact.

Do not create a database migration. There is no durable interest state to roll back. Restarting the process reconstructs the world index from resident canonical state, and every fresh connection reconstructs viewer and visible state from its snapshot cut.

If a milestone fails, retain the previous production path behind a package-private switch only long enough to compare behavior in tests. Do not ship runtime dual publication, because sending both zone-wide and interest-routed state would duplicate lifecycle. Remove the comparison path when the milestone is green and record the result in this living plan.

If visibility ticket reservation, entry/exit/removal admission, bootstrap transfer, route/revision validation, or protected outbox capacity fails after membership planning, terminalize the disposable connection using the existing Stage 4 policy. Mark its sequencer canceled before cleanup, wake every serving/waiting producer, release every untransferred reservation once, and clean viewer/membership state. Do not silently mark an entity visible without its entry or retain it after a failed exit. Compute membership changes before applying them under one `interestMu` critical section so cleanup can identify the exact generation/cycles. Never recover by resetting ticket numbers, deleting a removal watermark while old plans can run, moving an ordered ring head, or reusing a sequencer for a new route.

Before each commit, run `git diff --check` and the focused milestone suites. Never use destructive reset to recover unrelated user changes. If generated `client/dist` output appears and is ignored, leave it ignored; do not add build artifacts.


## Artifacts and Notes

Keep concise evidence here as implementation proceeds. At minimum, record:

    Grid brute-force comparison:
      seed/layout: 1605; 400 points in [-60,60) per cell size
      cell sizes: 4, 6, 8
      query count: 200 per cell size; 600 total
      exact mismatches: 0

    Simulation comparison:
      fixtures: existing movement, collision, monster AI/combat, effects,
        lair, persistence, and world replication suites under normal and race
      authoritative outcome mismatches: 0
      candidate reduction: deterministic 10,000-point nine-tile query;
        six-tile cells returned 110 broad candidates and 30 exact matches

    Representative delivery fixture:
      viewers: 100 active queued-writer routes in a 10-by-10 layout
      entities: 100 players, one clustered monster, one distant monster
      publications: two monster entries, three repeated monster moves,
        one viewer/public-player move, and one anchored presentation
      zone-wide recipient obligations / logical bytes: 699 / 142729
      interest recipient obligations / logical bytes: 225 / 39842
      reduction: 67.8 percent recipients / 72.1 percent logical bytes

    Ordering/revision evidence:
      maximum reservation-accounted sequencer waiters: exported by fixed-cardinality metric;
        0 at completion of deterministic fixture
      entry/exit reverse-scheduling mismatches: 0
      released-twice or leaked ticket reservations: 0
      stale entity/camera membership mutations: 0

    Final validation:
      gofmt: gofmt -l over every Go file returned no paths
      go vet: GOCACHE=/tmp/nahuin-go-cache go vet ./... passed
      Go normal: GOCACHE=/tmp/nahuin-go-cache go test ./... passed
      Go race: GOCACHE=/tmp/nahuin-go-cache go test -race ./... passed
      client tests: npm test -- --run passed 34 files / 127 tests
      client build: npm run build passed; 825 modules transformed

The Stage 4 planning baseline at `0d661fd` was green on 2026-07-29: all Go packages passed, 32 client test files with 122 tests passed, and the production client build transformed 825 modules. The npm `store-dir` warning and Vite chunk-size advisory predate this plan.

The central geometric examples to preserve are:

    Six-tile world cells:

      cell 0              cell 1              cell 2
      x in [0,6)          x in [6,12)         x in [12,18)
      +-------------------+-------------------+-------------------+
      | P at x=5.9        | M at x=6.0        | L at x=13.0       |
      +-------------------+-------------------+-------------------+

    A nine-tile wolf chase centered near the boundary queries every touched
    cell, then exact distance includes only points at distance <= 9. The cell
    border at x=6 has no gameplay meaning.

    Visibility hysteresis:

      distance <= 13        nonholder enters; holder remains
      13 < distance <= 15   nonholder stays absent; holder remains
      distance > 15         holder exits

    The 16-tile presentation circle selects viewers for a state-free cue. It
    never grants entity visibility and never substitutes for authoritative
    state routing.


## Interfaces and Dependencies

Use only the Go standard library and the repository’s existing TypeScript/Pixi/Vitest dependencies. Do not add a third-party spatial tree, geometry library, state manager, or protocol package.

In `server/internal/spatial/grid.go`, provide an interface equivalent to:

    type Point struct {
        X float64
        Y float64
    }

    type Cell struct {
        X int
        Y int
    }

    type Entry[K comparable] struct {
        Key   K
        Point Point
    }

    type Grid[K comparable] struct {
        // private cell and reverse maps
    }

    func NewGrid[K comparable](cellSize float64) (*Grid[K], error)
    func (g *Grid[K]) Upsert(key K, point Point) error
    func (g *Grid[K]) Remove(key K) bool
    func (g *Grid[K]) Get(key K) (Point, bool)
    func (g *Grid[K]) Candidates(center Point, radius float64) ([]Entry[K], error)
    func DistanceSquared(a, b Point) float64
    func WithinRadius(a, b Point, radius float64) bool

Exact names may adapt to Go style, but candidate lookup must enumerate intersecting bounding cells without exact-filtering away candidates, reverse membership must make movement/removal bounded, and callers must not depend on map iteration order.

In `server/internal/world/spatial_index.go`, provide narrow semantics equivalent to:

    const worldCellSizeTiles = 6.0

    type SpatialEntityKind uint8

    type SpatialEntityKey struct {
        Kind SpatialEntityKind
        ID   string
    }

    type SpatialEntityCopy struct {
        Kind       SpatialEntityKind
        ID         string
        ZoneID     string
        Position   Position
        BodyRadius float64
        Revision   EntityRevision
        Player     *RuntimePlayer
        Monster    *RuntimeMonster
        NPC        *RuntimeNPC
        Loot       *LootContainer
    }

    func (s *State) RebuildSpatialIndex() error
    func (s *State) SpatialEntitiesInRadius(
        zoneID string,
        center Position,
        radius float64,
        kinds ...SpatialEntityKind,
    ) ([]SpatialEntityCopy, error)
    func (s *State) CurrentSpatialEntity(
        zoneID string,
        kind SpatialEntityKind,
        entityID string,
    ) (SpatialEntityCopy, bool)

Use detached copies for transport. `CurrentSpatialEntity` is a read-only stale-publication guard: it may reject a detached upsert that no longer matches canonical existence/revision, but it must not replace the detached publication payload with a newer reread. Online snapshot copies also return the process `lastEntityRevision` at their cut plus each included entity revision. Simulation locked helpers may return canonical pointers only while the caller holds the world write lock. The world wrapper retains enough body-radius metadata to return the maximum actual radius for a requested zone/kind set without scanning all entities; if removal invalidates a cached maximum, recompute that bounded kind lane. Do not export the mutable grid.

Extend removal identity internally:

    type EntityRemovalIntent struct {
        Kind     SpatialEntityKind
        EntityID string
        ZoneID   string
    }

Do not add `Kind` to `EntityTombstone`; each protocol builder already supplies the wire removal role. Validate all existing removal call sites explicitly.

In `server/internal/transport/interest.go`, provide concepts equivalent to:

    type InterestConfig struct {
        CellSizeTiles           float64
        VisibilityEntryTiles   float64
        VisibilityExitTiles    float64
        PresentationTiles      float64
        MaxViewportWidthPixels float64
        MaxViewportHeightPixels float64
        TilePixels              float64
        CameraPlayerXRatio      float64
        CameraPlayerYRatio      float64
    }

    type visibleEntityKey struct {
        ZoneID string
        Kind   deliveryEntityKind
        ID     string
    }

    type viewerKey struct {
        Client          *Client
        RouteGeneration uint64
    }

    type cameraCenter struct {
        X float64
        Y float64
    }

    type viewerRecord struct {
        Key            viewerKey
        PlayerID       string
        ZoneID         string
        Center         cameraCenter
        CameraRevision world.EntityRevision
    }

    type visibilityCycle uint64
    type visibilityTicket uint64

    type membershipPhase uint8

    const (
        membershipEntering membershipPhase = iota
        membershipEstablished
        membershipExiting
    )

    type visibleMembership struct {
        Cycle               visibilityCycle
        Phase               membershipPhase
        EntityRevision      world.EntityRevision
        EvaluatedAtCameraRevision world.EntityRevision
    }

    type audienceRevisionWatermark struct {
        Revision world.EntityRevision
        Removed  bool
        Position world.Position
    }

    type visibilityAdmissionKind uint8

    const (
        visibilityAdmissionEntry visibilityAdmissionKind = iota
        visibilityAdmissionState
        visibilityAdmissionExit
        visibilityAdmissionRemoval
    )

    type visibilityAdmissionPermit struct {
        Key            visibleEntityKey
        Route          viewerKey
        Cycle          visibilityCycle
        Ticket         visibilityTicket
        Kind           visibilityAdmissionKind
        Revision       world.EntityRevision
        FirstPendingAt time.Time
        Reservation    *deliveryReservation
        // private cancel/wait/complete-once ownership
    }

    func defaultInterestConfig() InterestConfig
    func validateInterestConfig(InterestConfig) error
    func cameraCenterForPlayer(
        position world.Position,
        gameplayMap *world.GameplayMap,
        config InterestConfig,
    ) (cameraCenter, error)
    func javascriptRound(value float64) float64

`javascriptRound` returns `math.Floor(value + 0.5)` for finite values. The server needs methods equivalent to register bootstrap interest, activate exact generation, suspend/unregister exact generation, reconcile viewer, reconcile entity upsert, reconcile authoritative removal, route anchored presentation, check visible membership, allocate/wait/complete a sequencer permit, and cancel an exact route sequencer. Keep them private to transport unless a test requires an exported black-box seam.

`visibilityAdmissionPermit` is not a wire type and is not stored in `outbox.slots`. Allocation occurs in semantic order under `interestMu`; reservation occurs immediately after planning with `Client.reserveDelivery`, using `FirstPendingAt`; waiting retains only `routePublicationMu.RLock`; and completion advances the per-key serving ticket exactly once. Apply the existing bounded global-pressure recovery policy while obtaining that reservation. If reservation still fails, cancel/complete that ticket and terminalize the route so later tickets cannot deadlock. The producer must retain the publication read gate from ticket planning through completion, which lets the exclusive bootstrap/transition cut prove no ticket can straddle transfer. Do not create a goroutine for a permit. Tests may expose hooks immediately after ticket allocation and immediately before outbox admission.

Extend Stage 4 intent without changing existing wire roles:

    const (
        deliveryIntentDefault deliveryIntent = iota
        deliveryIntentMonsterLifecycle
        deliveryIntentVisibilityEntry
        deliveryIntentVisibilityExit
    )

The outbox does not reorder visibility tickets or retain closed-cycle history. Add one transition admission method equivalent to:

    func (o *outbox) TryAdmitVisibilityTransition(
        candidate deliveryCandidate,
        purgeKey *deliveryKey,
    ) (admissionResult, purgeResult, error)

The serving entry ticket passes `nil` and appends a complete ordered entry. A serving exit or authoritative-removal ticket passes its exact key; under one outbox lock, the method validates the transferred reservation, purges only pending latest state for that route/entity key, appends the ordered transition at the normal tail, and returns released entries/logical bytes. It must not purge ordered work, direct/private work, another cycle/key, or an already selected obligation. Ordinary serving state tickets use existing latest-state admission. No method may skip/reorder `slots[head]`.

In `server/internal/protocol`, define:

    type VisibilityEntityKind string

    const (
        VisibilityEntityPlayer  VisibilityEntityKind = "player"
        VisibilityEntityMonster VisibilityEntityKind = "monster"
        VisibilityEntityLoot    VisibilityEntityKind = "loot"
    )

    type EntityVisibilityExitPayload struct {
        EntityKind VisibilityEntityKind `json:"entityKind"`
        EntityID   string `json:"entityId"`
        ZoneID     string `json:"zoneId"`
    }

    type EntityVisibilityExitMessage struct {
        Type    string                      `json:"type"`
        Payload EntityVisibilityExitPayload `json:"payload"`
    }

    func BuildEntityVisibilityExitMessage(
        kind VisibilityEntityKind,
        entityID string,
        zoneID string,
    ) EntityVisibilityExitMessage

Give `VisibilityEntityKind` a `Valid` method and make strict delivery preparation reject an invalid kind or empty identifier/zone before admission. Use closed kind values matching public player, monster, and loot wire concepts. The message has no revision, route generation, camera position, cell coordinate, or visibility cycle.

On the client, keep matching pure constants and geometry interfaces. Add a camera calculation equivalent to:

    type CameraGeometry = {
      worldX: number;
      worldY: number;
      centerWorld: Vec2;
    };

    function calculateCameraGeometry(
      map: GameplayMap,
      viewport: { width: number; height: number },
      target?: Vec2
    ): CameraGeometry;

`calculateCameraGeometry` uses `Math.round(clamp(...))` before deriving `centerWorld`; `CameraController.update` applies this result. Tests compare exact fractional fixtures with Go’s `javascriptRound` formula in this plan. Do not send the computed center to the server.

Refactor mobile/input conversion around a shape equivalent to:

    type GamePointerCoordinates = {
      shellPoint: Vec2;
      stagePoint: Vec2;
      insideStage: boolean;
    };

    function toGamePointerCoordinates(
      clientX: number,
      clientY: number,
      shell: HTMLElement,
      stage: HTMLElement,
      portraitFallback: boolean
    ): GamePointerCoordinates;

`GameInput` uses `stagePoint` for scene and movement math and `shellPoint` for the fixed joystick’s CSS position. It ignores a new gesture when `insideStage` is false. Do not reconstruct shell coordinates later from a clamped stage point; retain both from pointerdown so letterboxing and rotation remain exact.

Add:

    EntityRevisionLedger.forget(
      kind: "public-player" | "monster" | "loot",
      id: string
    ): boolean

and narrow local-removal methods in `GameScene`, `TargetController`, and `LootController`. Visibility removal must not call authoritative removal validators or manufacture a tombstone.

Preserve these existing boundaries:

- `runClientWriter` remains the only socket writer and never retries.
- `routePublicationMu` remains the exact snapshot/publication cut.
- Stage 4 outboxes remain bounded by local and global logical obligations.
- Pre-ring visibility waiters own ordinary Stage 4 reservations and add no unaccounted queue.
- The ordered ring always appends at its tail and selects its head; visibility never reorders it.
- Writer completion remains generic and receives no visibility identity.
- Entity revision remains the only authoritative mutation clock.
- Entity/camera watermarks choose the newest geometry; visibility cycles/tickets order one route’s local lifecycle.
- Persistence snapshots do not include indexes, visible sets, viewer keys, or camera centers.
- The browser never decides authoritative range, collision, membership, or simulation.
- No socket write, outbox admission, or transport interest lock is held while authoritative world locks are held.
- `select_target` alone uses the exclusive publication gate across membership check and world target mutation.


## Revision Note

2026-07-29: Created the initial implementation-ready Stage 5 ExecPlan after reviewing the completed Stage 4 handoff, current world/simulation/transport/browser code, the roadmap’s spatial-interest checks, and the approved design discussion. The plan fixes six-tile world cells without converting action radii to cells; shares one grid implementation across separate world and transport owners; maps every current action to broad-phase, visibility-gate, or nonspatial treatment; fixes camera-centered 13/15 visibility and 16-tile presentation around a 956-by-440 large-phone viewport; defines nonauthoritative exit and same-revision ordered re-entry; preserves offline and authoritative simulation behavior; and requires measured fan-out/byte reduction. No implementation, tests, schema, map, asset, or active documentation was changed.

2026-07-29: Tightened the initial plan after its concurrency and geometry self-review. Visibility was described here as a checked per-route/entity cycle whose entry prerequisite and closed state bind retroactively when state, entry, exit, or tombstone admissions race; the independent-review revision below supersedes that impossible ordered-ring mechanism with the pre-ring sequencer. The server camera is explicitly the virtual 956-by-440 maximum while smaller client views must be proven nested. Grouped monster movement updates the working world index immediately so later monsters see earlier moves before the shared revision commit. The context now contains an exhaustive current action/message policy audit.

2026-07-29: Incorporated the independent review before implementation. Replaced the impossible promise of retroactively reordering Stage 4’s ordered ring with a bounded per-route/entity pre-ring sequencer: every interest candidate receives a semantic ticket and ordinary Stage 4 reservation, retains only the publication read gate while waiting without the world/interest/client/outbox locks or new goroutines, and reaches the unchanged tail/head FIFO only after prior same-key tickets settle. This same permit lifetime proves no old-cycle candidate can arrive after exit, so writer completion remains generic. Added authoritative entity and viewer-camera revision watermarks, snapshot/bootstrap seeding, stale geometry/removal race tests, and safe watermark pruning only at exclusive publication quiescence. Made `select_target` exclusive across membership validation and world mutation. Preserved post-clamp JavaScript rounding in client/server camera formulas and separated stage-local scene coordinates from shell-local joystick placement. No application, test, schema, map, asset, or active documentation implementation was made.

2026-07-29: Implemented and verified all six Stage 5 milestones from repository head `a0da111`. Added the shared grid and authoritative world index, migrated safe simulation broad phases, established the capped viewport and strict browser exit lifecycle, installed transport viewer/membership/reverse/watermark state under snapshot bootstrap, routed dynamic authority and presentation through a reservation-accounted pre-outbox sequencer, and added fixed-cardinality evidence plus the deterministic 100-viewer reduction fixture. Active documentation now describes the implementation and its remaining single-process/replay/capacity limitations. No database migration, dependency, map, or asset change was required.
