# Replace connection FIFOs with bounded semantic delivery

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 4, “Connection-local semantic outbox,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md`, the completed runtime persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, the completed terminal-session and snapshot-bootstrap work in `.agent/13-message-delivery-stage2-terminal-session-restart.md`, the completed realtime protocol normalization in `.agent/13.5-message-delivery-protocol-normalization.md`, and the completed authoritative entity revisions in `.agent/14-message-delivery-stage3-authoritative-entity-revisions.md`. The relevant contracts and current implementation are repeated here so a contributor can execute this plan without remembering those plans or any prior discussion.


## Purpose / Big Picture

After this work, a temporarily slow game connection will stop accumulating obsolete copies of the same authoritative entity. The server will retain strict ordered delivery for snapshots, command results, repairs, and entity lifecycle, while storing only the newest pending complete state for each player, monster, loot container, or private character-summary invalidation. State-free visual events will have a short useful lifetime and may be discarded under pressure. A fair per-connection scheduler will serve ordered work, current state, and unexpired presentation without allowing one service class to monopolize the sole socket writer.

The visible example is a busy zone in which monsters A and B move twice while one connection’s writer is blocked. The first movement group contains complete A and B projections at revision 101. The second movement group contains complete A and B projections at revision 102. The semantic outbox stores A and B under independent keys, replaces each revision-101 projection with revision 102, and later constructs one unchanged `monster_state` wire message containing A revision 102 and B revision 102. The first movement never consumes network bandwidth. If A is instead a same-ID lair respawn, that dispatch remains the existing `monster_state` wire message but is admitted as an ordered lifecycle item. A later movement for A cannot cross that lifecycle barrier, while unrelated state for B remains eligible.

The browser protocol does not change. `monster_state` still contains an array, snapshots and lifecycle payloads keep their current shapes, and Stage 3’s per-kind/per-ID revision ledger remains the final convergence defense. The server changes where it places the final encoding boundary for ordinary monster state: it encodes each complete monster projection once before fan-out, shares those immutable fragments across recipients, coalesces them per connection, and constructs a bounded final array only when that connection’s state lane is selected. Other messages continue to be encoded once as complete immutable frames before fan-out.

The stage also adds a process-wide pending-delivery budget. Its byte count is deliberately logical: one shared encoded projection owed to ten recipients counts ten times because it represents ten independent delivery obligations, even if Go shares the underlying byte slice. When the global budget cannot admit protected work after replaceable state has already coalesced and cosmetic work has been reclaimed, the server selects the registered connection with the oldest pending obligation. It first discards that connection’s ephemeral work and, if pressure remains, terminalizes that disposable connection. It does not reset or reuse an outbox.

A contributor can demonstrate the completed behavior with deterministic Go tests and the existing browser suite. The tests block fake socket writers, publish repeated monster movement, prove only the newest per-monster projections reach the wire, prove a lifecycle or snapshot barrier cannot be crossed, prove ordered and latest-state traffic both receive bounded service, prove expired presentation is never written, and prove global pressure removes the oldest pressured connection without delaying healthy writers. `/debug/delivery-metrics` exposes aggregate class counts, replacement savings, expiration, batching, global pressure, logical pending bytes, and terminal reasons without exposing player or connection identifiers.


## Progress

- [x] (2026-07-29 14:33Z) Read `.agent/PLANS.MD`, the Stage 4 roadmap definition and direction checks, completed ExecPlans 11 through 14, the current Stage 1 outbox/writer/configuration/metrics, Stage 2 route and bootstrap buffer, Stage 2 terminal recovery, Stage 2.5 outbound role contracts, Stage 3 mutation groups and client revision ledger, current protocol builders, current transport producers, and current private character-summary consumers.
- [x] (2026-07-29 14:33Z) Recorded a clean planning baseline at `e4296ac` on branch `quests-npc`: `GOCACHE=/tmp/nahuin-go-cache go test ./...` passes and all 32 client test files and 121 client tests pass.
- [x] (2026-07-29 14:33Z) Recorded the design decisions from the planning discussion: delivery policy is per dispatch; ordinary `monster_state` is split into per-monster pending keys and rebatched; lair respawn remains `monster_state` but is ordered lifecycle; `character_refresh_required` remains a replaceable private invalidation; lifecycle and snapshot barriers constrain related eligibility rather than imposing global priority; scheduling begins with a 2:2:1 ordered/state/ephemeral service cycle; global bytes count per-recipient obligations; and global pressure targets the connection with the oldest pending obligation.
- [x] (2026-07-29 14:33Z) Created this implementation-ready Stage 4 ExecPlan without changing application code, tests, protocol payloads, database schema, or documentation.
- [ ] Milestone 1: add the semantic dispatch catalog, immutable projection forms, monster fragmentation, and bounded final monster-state assembler behind additive tests.
- [ ] Milestone 2: replace the active connection FIFO with the bounded three-lane semantic outbox, local accounting, causal barriers, and fair sole-writer scheduling.
- [ ] Milestone 3: migrate every producer and Stage 2 bootstrap route to semantic candidates, enable replacement and ephemeral expiry, and prove snapshot/lifecycle boundaries.
- [ ] Milestone 4: add the global logical pending budget, oldest-pressure relief, aggregate observability, and deterministic load/race coverage.
- [ ] Milestone 5: audit the catalog and wire compatibility, update documentation, run final validation, and record the completed outcome.


## Surprises & Discoveries

- Observation: the current outbox cannot decompose or aggregate `monster_state` after admission.
  Evidence: `server/internal/transport/routes.go::publishGameplayJSONAlreadyHeld` calls `json.Marshal(message)` before recipient selection, `server/internal/transport/outbox.go::outboundFrame` stores only the complete `[]byte`, and `server/internal/transport/writer.go::runClientWriter` writes those bytes without inspecting them. Stage 4 must intentionally narrow Stage 1’s “encode before enqueue” invariant from whole monster frames to immutable per-monster projections.

- Observation: preserving encode-once fan-out does not require preserving whole-frame storage for ordinary monster state.
  Evidence: every `protocol.AuthoritativeMonsterState` is a complete independent upsert with its own identifier, zone, and revision. It can be encoded once as `json.RawMessage`, shared among recipient candidates, and later wrapped with other raw projections in the unchanged `monster_state.payload.monsters` array. The final per-connection envelope is small and bounded.

- Observation: monsters that move in the same zone during one movement pass share one revision.
  Evidence: `server/internal/world/monster_movement.go::UpdateMonsterMovement` groups all changed monsters per zone and calls one `CommitEntityMutationLocked`; `CommitEntityPublicationGroupLocked` assigns that version to every entity in the group. Coalescing is still per monster key. A later aggregate may legitimately contain either equal or different revisions because entries can originate from different logical groups.

- Observation: one wire type has two delivery meanings.
  Evidence: ordinary movement, combat, and effect `monster_state` batches are replaceable complete state. A lair same-ID respawn is also `monster_state`, but it establishes existence after a revisioned removal and must be ordered lifecycle. Classification by the string `message.type` alone is therefore incorrect.

- Observation: `character_refresh_required` is a payload-free invalidation consumed by two browser owners.
  Evidence: `client/src/game-new/GameClient.ts::applyCharacterRefreshRequired` calls `CharacterController.refreshIfOpen`, which reloads the complete HTTP character summary only when the modal is open, and `MagicController.refreshCharacterSummary`, which reloads the same summary whenever a local player exists and retains `summary.magic`. The signal is idempotent and pending duplicates may coalesce, but silently losing the only pending signal can leave current private UI stale.

- Observation: Stage 2’s bootstrap buffer is already part of the per-client pending budget but is not part of writer scheduling.
  Evidence: bootstrapping routes append reserved complete frames to `Client.bootstrapFrames`; snapshot admission moves those same reservations into the FIFO before route activation. Stage 4 must retain the exact cut and move semantic candidates without release/re-reserve, while preventing transferred latest-state or ephemeral work from crossing the snapshot.

- Observation: route generation, entity revision, persistence revision, and delivery admission order remain different clocks.
  Evidence: route generation identifies one connection’s bootstrap attempt, entity revision orders authoritative mutation groups, persistence revision orders durable player saves, and semantic admission sequence orders pending work. No Stage 4 comparison may substitute one for another.

- Observation: Stage 2.5 has already completed the prerequisite for safe ephemeral delivery.
  Evidence: `attack_result`, `monster_attack_result`, `spell_result`, and `healing_applied` contain render facts and no authoritative health, mana, effect mechanics, inventory, request state, or lifecycle. `character_level_up` and `skill_level_up` are direct cosmetic cues while complete self/public state owns the actual levels. These messages can expire without corrupting the scene.

- Observation: a lifecycle barrier does not require a second socket writer or a global lifecycle priority.
  Evidence: one connection has exactly one writer. If dequeue selects an ordered lifecycle item and releases its in-memory barrier in the same selection transaction, no later selection can occur until that socket write succeeds. A failed write aborts the connection and clears every later item. Unrelated state can still be selected before the lifecycle when the fair scheduler is on a state slot.

- Observation: shared bytes and pending obligations measure different things.
  Evidence: one broadcast currently marshals once and shares the immutable slice across recipient outboxes, but every recipient retains an independent reservation and can independently become slow. The global safety limit must conservatively count the bytes once per recipient, while write metrics continue to record actual encoded bytes placed on sockets.


## Decision Log

- Decision: implement only roadmap Stage 4 in this plan.
  Rationale: Stage 5 changes recipient selection with spatial interest and visibility entry/exit; Stage 6 bounds and deduplicates inbound commands. Stage 4 changes only outbound per-connection admission, retention, scheduling, framing, and pressure recovery.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: represent delivery policy as server-created per-dispatch metadata and use a conservative catalog.
  Rationale: payload role and delivery behavior are independent, and `monster_state` proves that one wire type can be either latest state or lifecycle. Semantic helper functions construct metadata; gameplay callers do not pass arbitrary integer priorities. Every unrecognized type is encoded as ordered, nonreplaceable work.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: retain the existing three semantic service classes: ordered, latest state, and ephemeral.
  Rationale: ordered work must preserve request, control, baseline, and lifecycle sequence; latest state needs key replacement; presentation has a short useful lifetime. Separate structures make pressure behavior explicit and auditable.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: use the initial repeating service cycle `ordered, latest-state, ordered, latest-state, ephemeral`.
  Rationale: this 2:2:1 weighted round-robin gives ordered and latest-state traffic a bounded opportunity within every five nonempty selections and gives presentation a best-effort opportunity. Empty or barrier-blocked lanes are skipped, so an available class never waits for an idle slot.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: lifecycle establishes eligibility barriers only for the related entity key; a snapshot establishes a route-generation barrier for all post-cut work in that scope.
  Rationale: global lifecycle priority would let unrelated churn starve current state. Key-specific barriers preserve causality without blocking B because A respawned. Snapshot is broader because no post-cut delta or cue may cross the complete baseline.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: keep respawn on the existing `monster_state` wire contract and mark the lair-upsert dispatch as ordered lifecycle.
  Rationale: the payload is already a complete authoritative upsert and Stage 3’s ledger accepts same-ID reappearance by revision. A new `monster_respawn` message would duplicate state and expand the browser protocol solely to describe server scheduling metadata.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: split only ordinary replaceable monster batches before final frame encoding.
  Rationale: a per-monster key is necessary for independent replacement. Ordered respawn remains a complete encoded one-entry lifecycle frame. Other current latest-state messages already contain one keyed projection and need no fragment protocol.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: encode each ordinary monster projection once before fan-out and build the final `monster_state` array after dequeue, outside the outbox lock.
  Rationale: this preserves immutable shared projections and avoids one socket frame per monster while allowing different connections to retain different latest subsets. Encoding or allocating a large final frame while holding the outbox lock would delay concurrent publishers.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: limit one aggregated monster frame by both 64 candidates and the existing configured maximum frame bytes.
  Rationale: “send all pending monsters” could construct a very large frame and delay the next ordered opportunity. Sixty-four is an initial tunable ceiling; the exact encoded wrapper size must also remain at or below `MaxFrameBytes`.
  Date/Author: 2026-07-29 / Codex.

- Decision: preserve a latest key’s original first-pending time and scheduling position when replacing its value.
  Rationale: a frequently changing monster must not reset its queue age forever or continually move behind quieter entities. Keep a separate latest-arrival sequence for barrier association while first-pending age remains the fairness and slow-client signal.
  Date/Author: 2026-07-29 / Codex.

- Decision: compare authoritative revisions when a matching latest key is already pending.
  Rationale: a strictly newer projection replaces the pending projection; an equal or older projection is already covered and is discarded without consuming more budget. If the newer projection needs more bytes, the replacement is committed only after the positive budget delta is secured. Stage 3 remains responsible for rejecting stale state that arrives after a newer candidate has already left the outbox.
  Date/Author: 2026-07-29 / Codex.

- Decision: treat `character_refresh_required` as one nonrevisioned latest-state invalidation key per player and route generation.
  Rationale: several pending notifications all mean “the complete private summary may be stale.” One notification after all committed mutations is sufficient. Once a notification has been selected, a later mutation may create a new pending notification.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: move existing state-free world presentation and direct level/skill cues to the ephemeral lane with an initial 750 millisecond TTL.
  Rationale: ExecPlan 13.5 removed every authoritative field and scene mutation from these cues. Under healthy delivery they are written normally; under pressure a cue older than 750 milliseconds is less useful than current state. Correlated success/failure and private result messages remain ordered even when they also cause UI presentation.
  Date/Author: 2026-07-29 / Codex.

- Decision: reserve 16 per-client entries and one `MaxFrameBytes` worth of the two-megabyte default budget for ordered work; bound ephemeral work to 64 entries and 256 KiB.
  Rationale: latest and cosmetic traffic must not consume the entire connection allowance immediately before a snapshot, command result, repair, or lifecycle transition. Ordered work may use the complete connection budget, while nonordered work must leave the reserve available. The values are configuration defaults and are validated against the total limits.
  Date/Author: 2026-07-29 / Codex.

- Decision: never silently discard ordered work, authoritative latest state, lifecycle, snapshots, corrections, correlated results, or the only pending private-summary invalidation.
  Rationale: dropping these can leave command correlation or current state incomplete. Expire or reclaim ephemeral work first; if protected work still cannot fit, terminalize the disposable connection so a fresh login obtains a complete snapshot.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: count global pending bytes and entries once per recipient obligation.
  Rationale: shared encoding lowers actual heap use but does not reduce the number of slow-client obligations. Logical accounting is conservative, deterministic, and directly limits fan-out multiplication.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: charge one ordinary monster candidate as the encoded size of a complete single-entry `monster_state` frame.
  Rationale: this deterministic charge includes a conservative copy of the envelope for every key. A multi-monster aggregate is no larger than the sum of those charges, so admission cannot underestimate the final frame. Actual socket-byte metrics record the smaller aggregated frame.
  Date/Author: 2026-07-29 / Codex.

- Decision: start the global logical budget at 8,192 entries and 64 MiB.
  Rationale: this equals 32 connections at the existing full per-client defaults and provides an explicit process ceiling without pretending the current deployment capacity is known. Both values are configurable, must fit at least one complete per-client allowance, and are validated by deterministic load tests before production tuning.
  Date/Author: 2026-07-29 / Codex.

- Decision: under global pressure, select the registered connection with the oldest first-pending obligation, breaking ties by stable connection registration order.
  Rationale: the oldest pressure is the best current evidence that a writer is not keeping up. First reclaim its expired and then remaining ephemeral work. If protected pressure still prevents admission, terminate that connection, release all its reservations, and retry the original protected admission.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: keep replacement, expiration, final assembly, scheduling, and pressure relief server-only.
  Rationale: the current wire projections and Stage 3 browser ledger already support mixed per-entry revisions and out-of-order convergence. No client message type, database schema, or persistence contract needs to change.
  Date/Author: 2026-07-29 / User and Codex.


## Outcomes & Retrospective

Planning outcome as of 2026-07-29: Stage 4 is implementation-ready. The current full-frame FIFO, bootstrap transfer, route barrier, entity revision, and terminal-session behavior have been reconciled with the new semantic model. The plan preserves encode-once broadcast for complete frames and per-monster projections, makes final monster batching connection-local, gives every current outbound role a conservative class, and specifies local/global accounting and recovery without adding spatial interest or inbound command behavior.

Update this section after every milestone. At completion, record the actual class catalog, final configuration defaults, replacement and aggregation savings observed in tests, global-pressure behavior, final test counts, any compatibility adapters retained, and any tuning deferred to production observation.


## Context and Orientation

The repository has a Go server under `server` and a TypeScript/Pixi browser client under `client`. Realtime messages are JSON text frames over one WebSocket per disposable game session.

`server/internal/transport/server.go` defines `Server`, `Client`, registration, direct enqueue, and public broadcast helpers. A registered client owns exactly one `outbox`, one writer goroutine, route state, a temporary bootstrap buffer, and a per-client pending budget. `Server.routePublicationMu` is a shared/exclusive publication gate. Ordinary world mutation plus publication holds the shared side. Initial entry or zone transition briefly holds the exclusive side to create an exact snapshot cut.

`server/internal/transport/outbox.go` is currently a fixed-size FIFO ring of `outboundFrame`. An outbound frame contains complete encoded JSON bytes, admission timestamps, and a reservation. `TryEnqueueReserved` rejects or aborts on frame, entry, byte, or age limits. `Dequeue` removes only the FIFO head. `Seal` drains accepted frames before graceful close; `Abort` clears them and preserves the first terminal error.

`server/internal/transport/writer.go::runClientWriter` is the only production socket-data writer. It dequeues one frame, creates a fresh two-second write deadline, writes once, and never retries an uncertain write. A write failure aborts the outbox and closes the socket immediately. This sole-writer property is the basis for semantic scheduling and barrier release.

`server/internal/transport/pending_budget.go` currently reserves one entry and `len(payload)` bytes before a frame enters either the bootstrap buffer or active outbox. A reservation transfers unchanged from bootstrap to outbox and releases once. It has no global counterpart and knows nothing about classes, fragments, replacement, or TTL.

`server/internal/transport/routes.go` owns `inactive`, `bootstrapping`, and `active` route states. During bootstrap, matching post-cut gameplay frames are encoded and appended to `Client.bootstrapFrames` while invisible to the writer. `admitSnapshotDrainBootstrapAndActivate` admits the complete encoded `world_snapshot`, moves every reserved bootstrap frame behind it, and then marks the route active. The browser application gate separately prevents post-snapshot frames from applying before asynchronous snapshot application finishes.

“Delivery class” means how one recipient’s server outbox retains and schedules a dispatch. It does not mean the payload’s gameplay role and it is not a caller-selected numeric priority. The three classes are:

- Ordered: a bounded FIFO of snapshots, lifecycle, corrections, correlated results, control, diagnostics, and unknown messages. Ordered items are never replaced or silently dropped.
- Latest state: a bounded table with at most one pending value per key. A key includes route generation or private scope, zone where applicable, projection kind, and entity/read-model identifier. Revisions decide replacement for authoritative entities.
- Ephemeral: a bounded FIFO of state-free render cues with an expiration time. Expired or pressure-reclaimed cues are discarded rather than terminalizing the connection.

A “projection” is immutable JSON-ready data for one delivery obligation. Most projections are complete frame bytes. An ordinary monster projection is only the encoded `AuthoritativeMonsterState` object; the final `monster_state` envelope is assembled after scheduling.

A “logical byte” is the conservative budget charge for one recipient’s pending projection. Full frames use their exact encoded length. An ordinary monster candidate uses the length of the complete single-monster frame it could produce. Shared underlying bytes are still charged independently to every recipient.

A “barrier” is an ordered pending item that makes related later candidates temporarily ineligible. A route barrier is the `world_snapshot` for one route generation and blocks every transferred or newly admitted post-cut state/cue in that generation. An entity barrier is a lifecycle item such as `player_joined`, `player_left`, `monster_removed`, loot spawn/removal, or monster respawn and blocks later state for that exact route-scoped entity key. Barriers affect eligibility, not global priority.

Stage 3 authoritative revisions are defined in `server/internal/world/state_replication.go`. One logical mutation group receives one positive process-lifetime safe-integer revision, and every changed entity in that group shares it. The browser ledger under `client/src/game-new/replication` compares revisions separately by projection kind and identifier. Revisions may differ inside a future aggregated monster frame, and gaps are valid.

Protocol projection builders live under `server/internal/protocol`. `protocol.MonsterStateMessage` contains `payload.monsters []AuthoritativeMonsterState`; each entry has `revision`, `monsterId`, `zoneId`, complete state, and visible effects. `monster_removed` is the explicit revisioned tombstone. `loot_container_spawned` and `loot_container_removed` are lifecycle; `loot_container_updated` is complete latest state. `player_joined` and `player_left` are lifecycle; `player_state` and `self_player_state` are complete latest state for their audiences. `world_snapshot` remains one ordered composite baseline.

The current state-free presentation types are `AttackResultMessage`, `MonsterAttackResultMessage`, `SpellResultMessage`, `HealingAppliedMessage`, `CharacterLevelUpMessage`, and `SkillLevelUpMessage`. They render facts but own no authoritative player, monster, or loot state. Quest, NPC, item, merchant, spell command, entry, transition, and save results retain correlation or control meaning and remain ordered.

`character_refresh_required` currently uses generic `protocol.Message`. Add a typed payload-free protocol message and builder so the catalog can recognize production invalidations without interpreting arbitrary raw envelopes. Migrate every producer in `gameloop.go`, `websocket_handlers.go`, `websocket_items.go`, `websocket_merchants.go`, and `websocket_npc_actions.go`.


## Target Delivery Catalog

The catalog must be conservative and tested. It converts one typed message plus an explicit semantic intent into immutable projection templates before recipient fan-out. A template does not yet contain the recipient’s route generation; recipient admission attaches that scope and creates one logical reservation.

`world_snapshot` is ordered and establishes the current bootstrap route barrier. Entry failure, transition failure, save success/failure, persistence conflict, position correction, welcome, pong, echo, terminal results, and any unknown or diagnostic envelope are ordered without a replaceable key.

Quest accepted/failed/completed/failed, NPC interaction and action results, merchant trade results, item action results, spell creation result/failure, spell-cast success, magic-specialization failure, and every other request-correlated private result are ordered. Request identity and result order are never coalesced.

`player_joined`, `player_left`, `monster_removed`, `loot_container_spawned`, and `loot_container_removed` are ordered lifecycle and establish an entity-key barrier. A lair respawn uses an explicit monster-lifecycle publication helper and creates an ordered one-entry `monster_state` frame with the same kind of barrier. Ordinary `monster_state` never becomes lifecycle merely because its payload state is `idle` or `dead`; the caller’s logical publication group supplies the intent.

`self_player_state` is latest state keyed by route generation, zone, `"self-player"`, and player ID. `player_state` is keyed by route generation, zone, `"public-player"`, and player ID. `loot_container_updated` is keyed by route generation, zone, `"loot"`, and container ID. Ordinary `monster_state` is decomposed into one candidate per `(route generation, zone, "monster", monster ID)`. These entries require positive authoritative revisions.

The typed `character_refresh_required` message is latest invalidation keyed by route generation or direct private scope, `"character-summary"`, and player ID. It has no authoritative revision. If the key is already pending, keep one obligation and preserve its first-pending time. A signal admitted after the prior signal has been selected creates a new obligation.

`attack_result`, `monster_attack_result`, `spell_result`, `healing_applied`, `character_level_up`, and `skill_level_up` are ephemeral. Their default TTL is 750 milliseconds from original admission, including time spent in bootstrap. Any new message defaults to ordered until a catalog test proves it contains no authority or correlation and explicitly assigns another class.


## Scope Boundaries

This plan includes semantic dispatch metadata; a conservative message catalog; immutable full-frame and monster-fragment projection forms; typed character-summary invalidation; per-recipient route-scoped keys; authoritative revision checks for pending replacement; a bounded ordered FIFO; a bounded latest-state table; a bounded TTL ephemeral FIFO; ordered capacity reservation; deterministic weighted round-robin; bounded monster aggregation; key-specific lifecycle barriers; route-generation snapshot barriers; old-scope replaceable/ephemeral purge; semantic bootstrap staging; exact transferable reservations; combined per-client accounting; global logical entry/byte accounting; oldest-pressure relief; aggregate metrics; deterministic unit, integration, load, and race tests; client wire-compatibility tests; and documentation.

This plan does not change the JSON shape or browser meaning of `world_snapshot`, player state/lifecycle, `monster_state`, `monster_removed`, loot state/lifecycle, presentation, private result, refresh, or correction messages. It does not add `monster_respawn`. It does not remove Stage 3’s browser revision ledger or make queue admission mean browser delivery.

This plan does not silently discard authoritative latest state merely because another state exists for a different key. Only a strictly newer candidate for the same key replaces a pending candidate. It does not drop ordered work, lifecycle, snapshots, correlated results, corrections, or private invalidation to preserve a connection. Unsafe pressure remains terminal.

This plan does not add Stage 5 quadrant lookup, radius filtering, visible-entity sets, visibility entry/exit, hysteresis, or any recipient change. Keys use the complete current zone and route generation. A future Stage 5 visibility cycle may extend scope without redesigning the class model.

This plan does not add Stage 6 inbound command queues, rate limiting, command IDs where none exist, payload hashes, retry, deduplication, or exactly-once claims. One connection’s reader remains serial.

This plan does not modify Gate P, persistence revisions, database schemas, autosave, durable tombstones, character-summary HTTP payloads, browser reconnect behavior, or terminal-session recovery. A terminalized connection still requires return to character selection and a fresh login.


## Plan of Work

### Milestone 1: Prepare semantic dispatches without changing live delivery

Create focused transport files such as `server/internal/transport/delivery_candidate.go`, `delivery_catalog.go`, and `monster_state_encoding.go`. Keep the existing live FIFO path during this milestone.

Define private service classes, route/entity keys, lifecycle and snapshot barrier metadata, full-frame versus monster-fragment projection forms, first-pending and latest-arrival metadata, TTL, revision, and logical byte charge. Do not export integer priorities to gameplay callers.

Add a typed payload-free `protocol.CharacterRefreshRequiredMessage` and a total builder in `server/internal/protocol`. Migrate no live call sites until catalog tests exist.

Implement a catalog entry point equivalent to `prepareDelivery(message any, intent deliveryIntent) (preparedDelivery, error)`. The default intent uses concrete message types. The only current semantic override is ordinary monster state versus ordered monster lifecycle. Unknown values marshal once as ordered full frames.

For ordinary monster state, validate a nonempty batch, nonempty identifiers and zones, positive revisions, no duplicate `(zone, monsterId)` entries, and consistent dispatch route. Encode each `AuthoritativeMonsterState` once as immutable `json.RawMessage`. Compute its logical charge as the exact encoded size of a complete single-entry `monster_state` frame. Do not decode complete frame bytes.

Implement the final assembler over detached raw fragments. It emits exactly:

    {"type":"monster_state","payload":{"monsters":[...fragments...]}}

Use `encoding/json` with `[]json.RawMessage` or an equally safe fixed-envelope builder. Reject an empty selection, malformed raw fragment, candidate count beyond the configured batch limit, or exact final bytes beyond `MaxFrameBytes`. Assembly occurs without an outbox lock.

Add catalog tests covering every current production message family and the unknown fallback. Prove ordinary monster state becomes one projection per monster; two monsters from one movement group may share a revision; projections from different groups may have different revisions; lifecycle intent produces one ordered complete frame; and no state, lifecycle, correlation, request ID, authoritative revision, health total, inventory, or private summary enters an ephemeral catalog entry.

Add encoding tests proving a split then reassembled message is wire-equivalent to the existing builder, empty `activeEffects` remains `[]`, projection bytes are immutable and shareable, a 64-entry aggregate succeeds when under the byte cap, candidate 65 remains pending for another frame, and a byte-limited aggregate stops before overflow without losing the unselected candidate.

At the end of this milestone, the repository has a tested semantic description and encoding seam, while every production dispatch still follows the current FIFO.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/transport \
      -run 'Test(DeliveryCatalog|MonsterStateProjection|MonsterStateAssembly|CharacterRefresh)'
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 2: Build and activate the local semantic outbox

Replace the FIFO internals in `server/internal/transport/outbox.go` or add `semantic_outbox.go` and keep `outbox` as the compatibility-facing name. Preserve `Seal`, `Abort`, `Stats`, blocking wake-up, sole consumer, no retry, and first-terminal-error behavior.

Store ordered candidates in a bounded FIFO. Store latest state in a map from `deliveryKey` to one entry plus a deterministic ready-key order. Store ephemeral candidates in a bounded FIFO with expiration. Use fixed-capacity or explicitly bounded structures; do not let replacement history, stale heap nodes, barrier maps, or scheduling indexes grow without the same per-client ceiling.

On first latest-key admission, append the key to the ready order and set `firstPendingAt`. On a strictly newer authoritative replacement, swap the immutable projection and revision in place, adjust logical bytes by the delta, retain first-pending age and ready position, and record the new arrival sequence for causal barrier association. Ignore equal/older pending revisions as covered. For the nonrevisioned refresh key, keep one pending token.

On lifecycle admission, append the complete frame to ordered FIFO, purge any pending same-key authoritative state whose revision is not newer than the lifecycle revision, and make later same-key state ineligible until that lifecycle item is selected. If several lifecycle items for one key are pending, later state waits for the newest preceding lifecycle. Do not reorder or replace lifecycle.

On snapshot admission, create a route-generation barrier. Every post-cut bootstrap candidate and every active candidate for that generation depends on it. When the ordered snapshot is selected, the sole writer cannot select another item until the snapshot write succeeds; therefore the outbox may release that barrier in the selection transaction. If assembly or write fails, abort clears everything and no later frame is sent. Apply the same rule to an entity lifecycle barrier.

Remember whether the route-generation barrier is pending or already satisfied until bootstrap transfer and activation finish. The writer is allowed to select and write the snapshot before the exclusive publication gate finishes moving the bootstrap store. A candidate transferred after that successful write must recognize the barrier as already satisfied rather than remain blocked forever. Remove this short-lived barrier record after transfer and activation have completed and no candidate can still arrive carrying that bootstrap dependency.

Build the repeating scheduler cycle from the configured weights by interleaving one ordered slot and one latest-state slot per round until each of those weights is consumed, then appending the configured ephemeral slots. The default weights therefore produce:

    ordered, latest-state, ordered, latest-state, ephemeral

Keep one cursor across dequeues and wrap it at the generated cycle length. For each dequeue, expire ephemeral work, check protected maximum age, and advance until an eligible nonempty lane is found. Skip empty or barrier-blocked lanes without sleeping. Ordered pops its FIFO head. Latest state chooses the oldest first-pending eligible key; if it is an ordinary monster projection, add further compatible eligible monster keys in deterministic ready order until the 64-entry or exact frame-byte bound. Ephemeral pops the oldest unexpired eligible item.

Compatibility for one monster aggregate requires ordinary latest-state class, the same active route generation and zone scope, the same wire projection kind, and no unsatisfied route or entity barrier. Different authoritative revisions are allowed. Never merge ordered lifecycle `monster_state` with replaceable monster fragments.

Extend `clientPendingBudget` and its reservation into class-aware logical accounting shared by the active outbox and future bootstrap store. A reservation contains one per-recipient entry charge, logical bytes, class, first-pending time, and release-once identity. It can resize transactionally during replacement and transfer between stores without release/re-reserve. Keep current exact aggregate entries/bytes and add per-class counts.

Enforce the existing total defaults of 256 entries, 2 MiB, 1 MiB per final frame, and two seconds protected maximum age. Reserve 16 entries and one final-frame maximum worth of bytes for ordered work. Nonordered admission may use only the remainder. Limit ephemeral retention to 64 entries and 256 KiB and 750 milliseconds. Before protected admission fails, remove expired ephemeral work and then oldest remaining ephemeral work from that connection. If ordered, lifecycle, latest authority, or refresh invalidation still cannot fit, abort that connection. Ephemeral admission that cannot fit is dropped and recorded without abort.

Preserve first-pending age through replacement and bootstrap transfer. Ephemeral expiry never triggers the protected maximum-age terminal condition. Ordered and latest-state age do. Sealed outboxes reject new admission, continue fair draining of every accepted protected item, expire presentation normally, and return `io.EOF` only when all lanes are empty. Aborted outboxes release every reservation and never reopen.

Temporarily map the existing `TryEnqueue` compatibility helper to one ordered full-frame candidate so Stage 1 tests can migrate incrementally. Production classification switches in Milestone 3. Update the writer so dequeue returns either complete bytes or a bounded detached monster selection; assemble the latter before creating the socket write context. Assembly failure terminalizes exactly like an internal delivery failure and is never retried.

Add deterministic fake-clock tests for replacement, byte growth/shrink, equal/stale state, first-pending age, ordered reserve, ephemeral TTL and pressure drop, per-key fairness, barrier eligibility, two consecutive lifecycle barriers, snapshot barrier, batch bounds, seal, abort, wake-up, concurrent producers, and reservation release exactly once. Add scheduler tests with continuously nonempty lanes and assert the selected sequence follows 2:2:1; then empty or block each lane and prove other eligible work advances immediately.

At the end of this milestone, every active connection has a bounded semantic outbox and fair sole writer. Production frames may still enter through the ordered compatibility adapter until Milestone 3, so behavior remains safe and green.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(Outbox|SemanticOutbox|DeliveryScheduler|DeliveryReservation|Writer)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport \
      -run 'Test(Outbox|SemanticOutbox|DeliveryScheduler|DeliveryReservation|Writer)'
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 3: Migrate producers and bootstrap while preserving the snapshot cut

Change `Server.EnqueueJSON`, gameplay broadcast helpers, direct-player helpers, and `publishGameplayJSONAlreadyHeld` to prepare semantic dispatches before fan-out. Full-frame messages marshal once. Ordinary monster entries marshal once each. Recipient admission attaches the current route generation, validated zone/private scope, key, barrier dependency, and per-recipient reservation. Shared projections remain immutable.

Provide semantic publication helpers rather than arbitrary priority parameters. Use distinct helpers equivalent to `broadcastLatestMonsterStateAlreadyHeld` and `broadcastMonsterLifecycleAlreadyHeld`. Update normal status, movement, combat, and spell monster publications to the former. Update only lair respawn upserts in `gameloop.go` to the latter. `monster_removed` remains cataloged lifecycle.

Migrate every generic `protocol.Message{Type: "character_refresh_required"}` producer to the typed builder and direct-player semantic path. Prove several pending signals for one player and route generation reserve one entry, while a signal admitted after the previous one is selected creates another refresh.

Classify `self_player_state`, `player_state`, `loot_container_updated`, and ordinary monster entries as latest. Classify player, monster, and loot lifecycle as ordered barriers. Classify the state-free presentation types and direct level/skill cues as ephemeral. Keep every correlated result, correction, baseline, terminal/control result, welcome/pong/echo, and unknown value ordered.

Replace `Client.bootstrapFrames` with a bounded semantic bootstrap store using the same candidate and transferable reservation types. It remains writer-invisible. It performs latest-key replacement and ephemeral expiration while retaining ordered FIFO. It records original first-pending age and latest causal arrival. Do not create a second writer or let bootstrap use a separate budget.

During `admitSnapshotDrainBootstrapAndActivate`, preserve Stage 2’s exclusive publication gate. Before snapshot admission, purge active-outbox latest and ephemeral candidates whose route generation/zone belongs to the old scope; release their reservations and record purge metrics. Do not purge old ordered work. Admit the complete snapshot as ordered and establish the new route barrier. Transfer the semantic bootstrap store behind that barrier without release/re-reserve, preserving ordered FIFO, latest values, lifecycle dependencies, first-pending age, and TTL. Only then activate the route.

New-generation state and presentation arriving after route activation still depend on the snapshot barrier until the sole writer selects and successfully writes the snapshot. If the writer already completed the snapshot while bootstrap transfer was in progress, transferred and newly active candidates observe the satisfied barrier and proceed normally. Old ordered work accepted before the transition remains before the snapshot in ordered FIFO. An old in-flight write is already owned by the sole writer and completes before it can select the snapshot. Old-scope latest or presentation can never be selected after the new baseline because it was purged.

Update invalidation, unregistration, terminalization, route-generation exhaustion, bootstrap failure, outbox failure, and shutdown to clear both semantic stores and release each reservation once. Do not reset an aborted outbox or reuse a route generation. Preserve Stage 2’s fresh-session terminal modal.

Add integration tests with blocked fake writers:

- Publish A and B movement revision 101, then movement revision 102 before release. Assert pending entries are A102/B102, one aggregated frame is written, and A101/B101 are absent.
- Publish A at one revision and B at another from different logical groups. Assert one aggregate may contain both and the client validator accepts each independently.
- Admit A respawn as ordered lifecycle, then A movement and B movement while the scheduler cursor is on a state slot. Assert B may write, A movement cannot; then respawn writes; then A movement writes.
- Admit monster removal and an older pending upsert. Assert the old upsert is purged. Admit a newer same-ID respawn and later movement. Assert lifecycle order is preserved.
- Begin a zone transition with old-scope latest and ephemeral pending. Assert they are purged, old ordered work remains before the snapshot, no new-scope delta crosses the snapshot, and route activation still rejects stale generations.
- Fill bootstrap with repeated state for one key. Assert it reserves one latest entry, retains original age, transfers once, and writes only the newest revision.
- Publish repeated character refresh, presentation, and correlated result messages. Assert refresh coalesces, presentation expires under the fake clock, and every correlated result remains ordered.
- Use a slow writer and a healthy writer in the same zone. Assert semantic preparation and admission never wait for the slow socket and the healthy writer continues.

Run the existing client suite unchanged, then add or extend one browser convergence test proving a `monster_state` array whose entries have different valid revisions applies independently. The server’s changed internal batching must not require a TypeScript type change.

At the end of this milestone, the complete production catalog is live, bootstrap and active delivery share semantic retention and one budget, obsolete state is removed before bandwidth, and no snapshot or lifecycle barrier can be crossed.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...

    cd ../client
    npm test -- --run
    npm run build


### Milestone 4: Bound process-wide pressure and expose semantic evidence

Add global pending limits to `DeliveryConfig` and `Server`: 8,192 logical entries and 64 MiB by default. Extend `DeliveryConfigFromEnv` with explicit variables documented in `docs/development.md`:

    NAHUIN_WS_ORDERED_RESERVE_ENTRIES
    NAHUIN_WS_ORDERED_RESERVE_BYTES
    NAHUIN_WS_EPHEMERAL_MAX_ENTRIES
    NAHUIN_WS_EPHEMERAL_MAX_BYTES
    NAHUIN_WS_EPHEMERAL_TTL
    NAHUIN_WS_STATE_BATCH_MAX_ENTRIES
    NAHUIN_WS_ORDERED_WEIGHT
    NAHUIN_WS_STATE_WEIGHT
    NAHUIN_WS_EPHEMERAL_WEIGHT
    NAHUIN_WS_GLOBAL_MAX_ENTRIES
    NAHUIN_WS_GLOBAL_MAX_BYTES

Keep the existing variables and meanings. If ordered reserve bytes are not explicitly set, derive them from the final configured `MaxFrameBytes`. Validate positive values, reserve smaller than total, nonordered capacity large enough for the configured ephemeral ceiling, ephemeral TTL no greater than protected maximum age, all scheduler weights positive, state batch limit no greater than total entries, and global limits at least one complete per-client allowance.

Implement one global logical counter used by every per-client reservation. Reserving or positively resizing a candidate increments global and client totals atomically; release or shrinking decrements both exactly once. Moving a reservation between bootstrap and active stores changes neither. A broadcast of one shared 100-byte full-frame projection to ten clients adds ten entries and 1,000 logical bytes.

Never hold the global budget lock while locking an outbox, bootstrap store, client delivery lifecycle, or server client map. The global counter may report that admission needs pressure relief, but it must not terminalize a client itself. Unwind local locks first.

Give each registered client a monotonic delivery registration number used only for deterministic pressure tie-breaking. A client pending-budget snapshot reports total and per-class counts/bytes plus its oldest protected or ephemeral first-pending time across bootstrap and active stores without exposing identifiers.

For an ephemeral admission that cannot reserve globally, drop the incoming cue and record the outcome. For protected ordered/latest admission, snapshot registered clients, choose the one with the oldest pending obligation, and break equal timestamps by registration number. Ask that client to expire and then reclaim all ephemeral work. Retry the original reservation. If pressure remains, terminalize the chosen connection with the existing policy-violation slow-client path, invalidate its route, release all of its pending reservations, and retry. Bound retries by fresh registered-client snapshots and stop if the requesting connection itself became terminal or the single candidate cannot fit configured local/global limits.

Do not choose the largest byte consumer, newest connection, player identity, or random map order. Do not evict a connection with no pending obligation. A race in which the selected victim drains before action causes a fresh snapshot and selection, not a negative counter.

Extend `delivery_metrics.go` and `/debug/delivery-metrics` while retaining actual socket write counters. Report aggregate current and peak logical entries/bytes globally and by class; accepted candidates by class; replacements and logical bytes superseded; stale/equal latest candidates ignored; monster aggregate frames, entries, and envelope bytes saved; ephemeral expired, locally reclaimed, globally reclaimed, and incoming dropped; old-scope purge; scheduler selections by class; current maximum oldest protected age; global pressure events; connections terminalized for global pressure; and existing close/write failure reasons. Expose no player ID, entity ID, delivery key, route generation, connection ID, payload, or close reason string.

Add deterministic load tests that:

- Apply at least 10,000 updates over a bounded set of monster keys while the writer is blocked and assert pending entries never exceed the key count, logical bytes match current candidates exactly, first-pending age does not reset, and release writes only the final revisions.
- Keep ordered and latest lanes continuously populated for many scheduler selections and assert neither starves; include ephemeral work and assert the configured cycle.
- Create enough fake clients to exceed the global limit with shared broadcast projections and assert accounting multiplies per recipient.
- Give one client an older pending obligation than all others, trigger global pressure, and assert its ephemeral work is reclaimed before terminalization and, if still necessary, that exact client is aborted while healthy clients remain writable.
- Race global admission, replacement resize, dequeue release, bootstrap transfer, abort, unregistration, and shutdown under `go test -race`, asserting no negative counters, double releases, blocked producer on socket I/O, leaked writer, or reused aborted outbox.
- Fill ordered work until local or global protected capacity is genuinely unsafe and assert terminal close rather than overwrite, ring rotation, arbitrary lifecycle eviction, or success.

At the end of this milestone, one client and the process as a whole have hard logical ceilings, global pressure has deterministic oldest-connection recovery, and aggregate metrics prove what the semantic outbox is doing.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(GlobalPending|SemanticLoad|DeliveryMetrics|GlobalPressure|NoStarvation)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 5: Audit, document, and demonstrate Stage 4

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md`. Document per-dispatch policy, conservative unknown ordering, the three lanes, revision-checked latest keys, typed refresh invalidation, ordinary monster fragmentation and final batching, lifecycle/snapshot barriers, fair service, local reserve, TTL, logical per-recipient accounting, bootstrap transfer, old-scope purge, global oldest-pressure recovery, terminal behavior, configuration, and metrics.

Document current limitations. There is no server replay log or delivery acknowledgement. Dequeue/write success still does not mean browser application. Stage 3 remains the convergence defense for stale state that arrives after a newer candidate already left the outbox. The catalog uses complete-zone scope because Stage 5 interest management is not implemented. Inbound commands remain serial and unbounded by this stage. Numeric defaults require production observation.

Run source audits:

    rg -n 'json.Marshal|json.RawMessage|prepareDelivery|assemble.*Monster|monster.*Lifecycle' \
      server/internal/transport server/internal/protocol
    rg -n 'character_refresh_required' server/internal client/src
    rg -n 'TryEnqueue|bootstrapFrames|bootstrap.*Candidate|deliveryClass|deliveryKey' \
      server/internal/transport
    rg -n 'ReplicationVersion|EntityRevision|routeGeneration|persistenceRevision|admittedAt' \
      server/internal
    rg -n 'attack_result|monster_attack_result|spell_result|healing_applied|character_level_up|skill_level_up' \
      server/internal/transport server/internal/protocol
    rg -n 'BroadcastJSON|BroadcastJSONToZone|EnqueueJSON|enqueueJSONToPlayerAlreadyHeld|broadcastJSONToZoneAlreadyHeld' \
      server/internal/transport

Interpret the audits. Ordinary monster projections must be encoded before fan-out and final arrays after selection. Lifecycle monster dispatch must use the explicit helper. Every production refresh producer must use the typed message. Unknown dispatches must default ordered. No state-bearing type may enter ephemeral. Every latest authoritative type must have a route-scoped key and revision. Every lifecycle must establish the related key barrier. No publication path may write a socket or wait for a writer. Route generation, entity revision, persistence revision, and admission sequence must remain separate.

Run `gofmt` on changed Go files, `go vet`, focused tests, the full Go suite normally and under the race detector, all client tests, and the production build. Record exact counts and existing unrelated warnings in this plan.

The deterministic blocked-writer tests are the authoritative behavioral demonstration because real network timing cannot reliably force replacement. A manual development session may supplement them: enter a populated zone, inspect `/debug/delivery-metrics`, let monsters move, and confirm writes continue and the scene converges. Do not claim a manual observation proves pressure or barrier ordering.

Stage 4 is complete only when every dispatch has an explicit catalog result; unknown traffic is ordered; ordinary monster states coalesce independently and reaggregate without wire change; ordered work cannot disappear or starve; state cannot cross lifecycle/snapshot barriers; ephemeral contains no authority; bootstrap and active stores share exact local/global reservations; old-scope replaceable work is purged; global pressure is bounded and deterministic; terminal pressure destroys rather than reuses the connection; and no Stage 5 or Stage 6 behavior has been introduced.


## Concrete Steps

All commands run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless an explicit `cd` appears.

Before each milestone, preserve unrelated user changes:

    git status --short
    git branch --show-current
    git log -1 --oneline

Before implementation begins, ensure this ExecPlan itself is tracked in Git so its living progress, decisions, evidence, and revision notes remain part of the execution record. Do not infer permission to stage or commit unrelated files.

Inspect relevant diffs before editing:

    git diff -- server/internal/transport server/internal/protocol
    git diff -- client/src/game-new client/src/shared/types.ts
    git diff -- README.md docs

Use `apply_patch` for intentional source and plan edits and `gofmt` for changed Go files. Do not overwrite files wholesale. Update this plan at every stopping point.

Milestone 1 validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/transport \
      -run 'Test(DeliveryCatalog|MonsterStateProjection|MonsterStateAssembly|CharacterRefresh)'
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Milestone 2 validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(Outbox|SemanticOutbox|DeliveryScheduler|DeliveryReservation|Writer)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport \
      -run 'Test(Outbox|SemanticOutbox|DeliveryScheduler|DeliveryReservation|Writer)'
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Milestone 3 validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...

    cd ../client
    npm test -- --run
    npm run build

Milestone 4 validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(GlobalPending|SemanticLoad|DeliveryMetrics|GlobalPressure|NoStarvation)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Final validation:

    cd server
    gofmt -l .
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...

    cd ../client
    npm test -- --run
    npm run build

If local listener tests are denied by a managed sandbox, rerun the exact transport command with the required local-listener permission. Do not skip it or replace it with mock-only evidence.


## Validation and Acceptance

Acceptance is behavioral. Adding a map beside the FIFO without routing production state through it, assigning a numeric priority, rebuilding complete frames before replacement, or dropping protected work does not satisfy Stage 4.

For dispatch classification, every production outbound message obtains a semantic class before per-recipient admission. Ordinary and lifecycle uses of `monster_state` are distinguishable by explicit call-site intent. Unknown messages are ordered. Catalog tests fail when a known production type changes class or a new optimized type lacks key/revision/TTL evidence.

For ordinary monster encoding, each complete monster projection is encoded once before recipient fan-out. Per-connection latest tables retain one candidate per route-scoped monster key. Two updates before selection leave only the newer revision. Selection assembles up to 64 compatible entries and never exceeds `MaxFrameBytes`. The browser receives the unchanged array shape and accepts mixed revisions independently.

For replacement, one matching pending authoritative key accepts only a strictly newer revision. Equal/older candidates add no reservation and consume no bandwidth. A successful replacement adjusts logical bytes exactly and preserves first-pending age and service position. A failed larger replacement leaves the old candidate intact until terminal cleanup; it never drops both or reports success.

For invalidation, pending `character_refresh_required` signals for one player/route become one obligation. The selected signal still causes the current Character Modal and Magic controller behavior. A later post-selection mutation can enqueue another signal. No producer uses an untyped raw refresh envelope.

For ordered delivery, FIFO order within the ordered lane is exact. Snapshots, lifecycle, correction, correlated results, control, terminal results, and unknown traffic are never replaced, expired, or silently reclaimed. If they cannot fit after ephemeral recovery, the connection is terminal.

For barriers, a post-cut candidate cannot be selected before its route snapshot. A same-key state candidate admitted after lifecycle cannot be selected before that lifecycle. Unrelated state remains eligible. A failed snapshot/lifecycle write aborts the connection before any blocked state can be selected. A tombstone purges an older pending same-key upsert; a newer same-ID lifecycle and state remain ordered by their barriers and revisions.

For fair scheduling, continuously available ordered and latest-state work each receives service within the configured cycle. Ephemeral receives its configured opportunity while unexpired but has no delivery guarantee after TTL or pressure. Empty or blocked lanes do not create idle writer iterations.

For local bounds, active and bootstrap pending work share exactly one entry/byte/age budget. Ordered reserve is unavailable to nonordered candidates. Ephemeral cannot exceed its sublimits. Replacement, purge, expiry, transfer, dequeue, seal, abort, unregistration, and shutdown release each reservation once and never produce negative totals.

For global bounds, logical counts never exceed configured totals after an admission returns. Shared projections multiply by recipient. Ephemeral global failure drops the cue. Protected global failure reclaims ephemeral from the oldest pressured connection, then terminalizes that connection if needed, releases its obligations, and retries. Healthy clients remain independent and no server map iteration decides the victim.

For age, latest replacement does not reset first-pending age. Ordered and latest protected work exceeding `MaxAge` terminalizes the connection. Ephemeral expires without causing a terminal close. Bootstrap time counts from original admission.

For snapshot transition, old-scope latest and ephemeral work is purged before the new snapshot barrier activates. Old ordered work remains ordered before the snapshot. New bootstrapped and active work cannot cross the snapshot. Stale route generations cannot transfer or activate.

For socket behavior, producers never wait for a slow socket. Exactly one writer owns every data write. Each final frame gets a fresh write deadline. Failed writes and internal final-assembly failures are never retried. Abort clears all lanes and requires a new game session.

For metrics, aggregate class and pressure fields match deterministic test values and contain no player, entity, route, or connection identifiers. Actual write bytes remain distinct from conservative logical pending bytes.

For scope, no spatial interest, visible set, command queue, command dedupe, automatic retry, database migration, persistence revision reuse, client protocol addition, in-place resync, or automatic reconnect is present.

The stage is not accepted if final monster frames are decoded and reparsed from complete queued frames; if one frame is emitted per moving monster without bounded reaggregation; if lifecycle is inferred solely from `message.type` or monster state text; if lifecycle always globally outranks unrelated state; if a hot key can reset its age forever; if presentation contains authoritative fields; if global bytes count shared allocation only once; if pressure resets a ring or reuses a connection; if a snapshot is considered applied at enqueue; or if Stage 3’s ledger is removed.


## Idempotence and Recovery

This plan adds no database migration and performs no destructive external operation. Tests use fake clocks, fake sockets, bounded in-memory worlds, and disposable browser scenes. Repeated runs must leave no listeners, writers, timers, goroutines, pending reservations, or global counts.

Projection preparation is pure after protocol values exist. If preparation fails before recipient admission, publish nothing from that dispatch and record/log the invariant. Do not partially fan out a monster batch. Existing authoritative projection builders should make such failure impossible in production.

Admission and replacement must be transactional. Secure a positive reservation delta before swapping the pending projection. If reservation fails, retain the previous candidate until normal terminal cleanup. Negative deltas release only after the new value is installed. Transfer between bootstrap and outbox preserves the same reservation identity.

If global pressure changes while selecting a victim, take a new aggregate snapshot and retry. Never hold global accounting locks while aborting another client. If the requesting connection becomes terminal, stop retrying and return its terminal error. A candidate larger than a local/global maximum fails without sacrificing unrelated clients.

If a milestone exposes an unrelated current bug, record it in `Surprises & Discoveries`. Fix it only when it blocks a stated Stage 4 invariant or the user explicitly expands scope. Preserve unrelated working-tree changes and reconcile overlaps rather than resetting them.

If client validation or application fails, preserve Stage 2’s existing behavior: destroy the old runtime, show the blocking terminal modal, and require a fresh character selection/login. Do not clear revision maps and continue.


## Artifacts and Notes

Planning baseline:

    Branch: quests-npc
    HEAD: e4296ac docs: complete authoritative revision plan
    Worktree before this plan: clean

Server baseline:

    $ cd server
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

Client baseline:

    $ cd client
    $ npm test -- --run
    Test Files  32 passed (32)
    Tests       121 passed (121)

The client command emits the existing npm warning about unknown project config `store-dir`. The completed Stage 3 record reports a successful production build with the existing Vite large-chunk warning.

The current delivery chain is:

    world mutation + entity revision
      -> detached complete projection or lifecycle
      -> whole JSON frame encoded once
      -> active FIFO or bootstrap FIFO
      -> sole writer
      -> browser application gate
      -> GameClient entity revision ledger

The target delivery chain is:

    detached complete projection or lifecycle
      -> per-dispatch semantic catalog
      -> immutable full frame or per-monster encoded projection
      -> per-recipient route scope and logical reservation
      -> ordered FIFO, latest-key table, or TTL ephemeral FIFO
      -> fair eligible selection with snapshot/lifecycle barriers
      -> bounded final monster aggregation when needed
      -> sole writer
      -> unchanged browser application gate and revision ledger

Example replacement:

    movement group 101: A101, B101
    pending table:       A101, B101

    movement group 102: A102, B102
    pending table:       A102, B102

    selected wire frame:
      monster_state [A102, B102]

Example lifecycle eligibility:

    ordered FIFO:  A respawn revision 301
    latest table:  A movement revision 302 (blocked)
                   B movement revision 401 (eligible)

    possible fair writes:
      monster_state [B401]
      monster_state [A respawn 301]
      monster_state [A302]

The second sequence is valid because B is unrelated. A302 cannot cross A301.


## Interfaces and Dependencies

Use only the Go standard library and current TypeScript/Pixi dependencies. Add no runtime or test dependency and no database migration.

In `server/internal/transport`, define private contracts equivalent to:

    type deliveryClass uint8

    const (
        deliveryOrdered deliveryClass = iota
        deliveryLatestState
        deliveryEphemeral
    )

    type deliveryEntityKind string

    const (
        deliverySelfPlayer       deliveryEntityKind = "self-player"
        deliveryPublicPlayer     deliveryEntityKind = "public-player"
        deliveryMonster          deliveryEntityKind = "monster"
        deliveryLoot             deliveryEntityKind = "loot"
        deliveryCharacterSummary deliveryEntityKind = "character-summary"
    )

    type deliveryScope struct {
        RouteGeneration uint64
        ZoneID          string
        Private         bool
    }

    type deliveryKey struct {
        Scope deliveryScope
        Kind  deliveryEntityKind
        ID    string
    }

Exact names may follow repository style. Keys must distinguish route generation, zone/private scope, projection kind, and identifier. Do not stringify keys in hot paths or metrics.

Provide immutable prepared forms equivalent to:

    type projectionKind uint8

    const (
        projectionFullFrame projectionKind = iota
        projectionMonsterFragment
    )

    type preparedProjection struct {
        Kind         projectionKind
        Payload      []byte
        EntityKind   deliveryEntityKind
        EntityID     string
        ZoneID       string
        Revision     world.EntityRevision
        LogicalBytes int
    }

    type preparedDelivery struct {
        Class       deliveryClass
        Projections []preparedProjection
        TTL         time.Duration
        Lifecycle   bool
        Snapshot    bool
    }

`Payload` is immutable after preparation. Full-frame delivery has exactly one projection. Ordinary monster latest delivery has one fragment projection per monster. Lifecycle monster delivery has one complete full-frame projection.

Provide semantic preparation and assembly seams equivalent to:

    func prepareDelivery(
        message any,
        intent deliveryIntent,
        limits DeliveryConfig,
    ) (preparedDelivery, error)

    func assembleMonsterState(
        fragments [][]byte,
        maxFrameBytes int,
    ) ([]byte, error)

The catalog owns classes; callers use named semantic intents/helpers, not numeric weights or raw classes.

The outbox admission model is equivalent to:

    type deliveryCandidate struct {
        Class             deliveryClass
        Key               *deliveryKey
        Revision          world.EntityRevision
        Projection        preparedProjection
        FirstPendingAt    time.Time
        LatestAdmittedAt  time.Time
        AdmissionSequence uint64
        ExpiresAt         time.Time
        RouteBarrier      uint64
        LifecycleBarrier  uint64
        Reservation       *deliveryReservation
    }

    type admissionDisposition uint8

    const (
        admissionInserted admissionDisposition = iota
        admissionReplaced
        admissionCovered
        admissionEphemeralDropped
    )

    type admissionResult struct {
        Disposition       admissionDisposition
        SupersededBytes   int
        ExpiredCandidates int
    }

    func (o *outbox) TryAdmit(
        candidate deliveryCandidate,
    ) (admissionResult, error)

    func (o *outbox) Dequeue(
        ctx context.Context,
    ) (outboundSelection, error)

    func (o *outbox) PurgeReplaceableOutside(
        scope deliveryScope,
    ) purgeResult

    func (o *outbox) ReclaimEphemeral(
        now time.Time,
        reclaimUnexpired bool,
    ) reclaimResult

`outboundSelection` contains either one complete frame or a detached bounded list of monster fragments. It carries enough class/batch metadata for metrics but no mutable outbox references. The writer assembles fragments outside the lock.

Reservations are per recipient and release once:

    type deliveryReservation struct {
        Client        *Client
        Class         deliveryClass
        Entries       int
        LogicalBytes  int
        FirstPendingAt time.Time
        // private release-once and budget ownership
    }

    func (c *Client) reserveDelivery(
        class deliveryClass,
        entries int,
        logicalBytes int,
        firstPendingAt time.Time,
    ) (*deliveryReservation, error)

    func (r *deliveryReservation) Resize(logicalBytes int) error
    func (r *deliveryReservation) Release()

Exact mutability may differ, but insertion, resize, transfer, and release must keep client and global totals exact under races. A reservation does not release when moving from bootstrap to active outbox.

Extend configuration with a semantic section equivalent to:

    type SemanticDeliveryConfig struct {
        OrderedReserveEntries int
        OrderedReserveBytes   int
        EphemeralMaxEntries   int
        EphemeralMaxBytes     int
        EphemeralTTL          time.Duration
        StateBatchMaxEntries  int
        OrderedWeight         int
        StateWeight           int
        EphemeralWeight       int
        GlobalMaxEntries      int
        GlobalMaxBytes        int
    }

Default values are 16 entries, `MaxFrameBytes`, 64 entries, 256 KiB, 750 milliseconds, 64 candidates, 2, 2, 1, 8,192 entries, and 64 MiB respectively. `DeliveryConfig` retains current outbox and writer limits.

Add a typed protocol message equivalent to:

    type CharacterRefreshRequiredMessage struct {
        Type string `json:"type"`
    }

    func BuildCharacterRefreshRequiredMessage() CharacterRefreshRequiredMessage

No client type change is required because `client/src/shared/types.ts` already defines the payload-free message.

The final implementation must keep these existing public behaviors and ownership boundaries:

- `Server.EnqueueJSON`, `BroadcastJSON`, `EnqueueJSONToPlayer`, and zone broadcast helpers remain nonblocking with respect to socket I/O.
- `runClientWriter` remains the sole socket data writer and never retries.
- `world_snapshot` remains complete and enters the application gate before later frames.
- `EntityRevisionLedger` remains the browser authority for per-kind/per-ID stale rejection.
- `AbortDelivery`, route invalidation, and terminal page recovery destroy the disposable session.


## Revision Note

2026-07-29: Created the initial Stage 4 ExecPlan after reconciling the repository roadmap, completed delivery stages, current implementation, and the user’s design decisions. The plan deliberately changes ordinary monster encoding granularity, retains the wire protocol, defines causal eligibility rather than global lifecycle priority, and adds exact local/global logical pressure handling because those were the central ambiguities resolved during planning.

2026-07-29: Clarified the snapshot-barrier transfer race and configurable scheduler construction during final review. The sole writer may complete the snapshot before bootstrap candidates finish transferring, so the connection must retain a short-lived satisfied-barrier record through transfer and activation; otherwise correct post-cut candidates could remain blocked forever. The default 2:2:1 weights now have a deterministic cycle-construction rule rather than an implied hard-coded sequence.
