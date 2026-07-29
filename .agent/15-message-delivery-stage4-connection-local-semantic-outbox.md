# Replace connection FIFOs with bounded semantic delivery

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 4, “Connection-local semantic outbox,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md`, the completed runtime persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, the completed terminal-session and snapshot-bootstrap work in `.agent/13-message-delivery-stage2-terminal-session-restart.md`, the completed realtime protocol normalization in `.agent/13.5-message-delivery-protocol-normalization.md`, and the completed authoritative entity revisions in `.agent/14-message-delivery-stage3-authoritative-entity-revisions.md`. The relevant contracts and current implementation are repeated here so a contributor can execute this plan without remembering those plans or any prior discussion.


## Purpose / Big Picture

After this work, a temporarily slow game connection will stop accumulating obsolete copies of the same authoritative entity. The server will retain strict ordered delivery for snapshots, command results, repairs, and entity lifecycle, while storing only the newest pending complete state for each player, monster, loot container, or private character-summary invalidation. State-free visual events will have a short useful lifetime and may be discarded under pressure. A fair per-connection scheduler will serve ordered work, current state, and unexpired presentation without allowing one service class to monopolize the sole socket writer.

The visible example is a busy zone in which monsters A and B move twice while one connection’s writer is blocked. The first movement group contains complete A and B projections at revision 101. The second movement group contains complete A and B projections at revision 102. The semantic outbox stores A and B under independent keys, replaces each revision-101 projection with revision 102, and later constructs one unchanged `monster_state` wire message containing A revision 102 and B revision 102. The first movement never consumes network bandwidth. If A is instead a same-ID lair respawn, that dispatch remains the existing `monster_state` wire message but is admitted as an ordered lifecycle item. A later movement for A cannot cross that lifecycle barrier, while unrelated state for B remains eligible.

The browser protocol does not change. `monster_state` still contains an array, snapshots and lifecycle payloads keep their current shapes, and Stage 3’s per-kind/per-ID revision ledger remains the final convergence defense. The server changes where it places the final encoding boundary for ordinary monster state: it encodes each complete monster projection once before fan-out, shares those immutable fragments across recipients, coalesces them per connection, and constructs a bounded final array only when that connection’s state lane is selected. Other messages continue to be encoded once as complete immutable frames before fan-out.

The stage also adds a process-wide logical delivery-obligation budget covering bootstrap, queued, selected, and socket-write-in-progress work. One shared encoded projection owed to ten recipients counts ten times because it represents ten independent obligations, even if Go shares the underlying byte slice. The reservation remains charged until the socket write succeeds, fails, or the connection is terminally aborted. This is not an exact Go heap ceiling: one final aggregate of at most `MaxFrameBytes` may coexist transiently with its already-accounted fragments per in-flight writer, plus bounded metadata. Every such writer owns at least one charged entry, so simultaneous aggregate allocations cannot exceed the configured global entry limit. When the global budget cannot admit protected work after replaceable state has already coalesced and cosmetic work has been reclaimed, the server selects the registered connection with the oldest outstanding obligation, including an in-flight selection. It first discards that connection’s ephemeral work and, if pressure remains, terminalizes that disposable connection and cancels its active write. It does not reset or reuse an outbox.

A contributor can demonstrate the completed behavior with deterministic Go tests and the existing browser suite. The tests block fake socket writers, publish repeated monster movement, prove only the newest per-monster projections reach the wire, prove a lifecycle or snapshot barrier cannot be crossed in either admission direction, prove ordered and latest-state traffic both receive bounded service, prove expired presentation is never written, and prove global pressure removes the oldest pressured connection without delaying healthy writers. `/debug/delivery-metrics` exposes aggregate class counts, replacement savings, expiration, batching, global pressure, logical outstanding bytes, in-flight obligations, and terminal reasons without exposing player or connection identifiers.


## Progress

- [x] (2026-07-29 14:33Z) Read `.agent/PLANS.MD`, the Stage 4 roadmap definition and direction checks, completed ExecPlans 11 through 14, the current Stage 1 outbox/writer/configuration/metrics, Stage 2 route and bootstrap buffer, Stage 2 terminal recovery, Stage 2.5 outbound role contracts, Stage 3 mutation groups and client revision ledger, current protocol builders, current transport producers, and current private character-summary consumers.
- [x] (2026-07-29 14:33Z) Recorded a clean planning baseline at `e4296ac` on branch `quests-npc`: `GOCACHE=/tmp/nahuin-go-cache go test ./...` passes and all 32 client test files and 121 client tests pass.
- [x] (2026-07-29 14:33Z) Recorded the design decisions from the planning discussion: delivery policy is per dispatch; ordinary `monster_state` is split into per-monster pending keys and rebatched; lair respawn remains `monster_state` but is ordered lifecycle; `character_refresh_required` remains a replaceable private invalidation; lifecycle and snapshot barriers constrain related eligibility rather than imposing global priority; scheduling begins with a 2:2:1 ordered/state/ephemeral service cycle; global bytes count per-recipient obligations; and global pressure targets the connection with the oldest pending obligation.
- [x] (2026-07-29 14:33Z) Created this implementation-ready Stage 4 ExecPlan without changing application code, tests, protocol payloads, database schema, or documentation.
- [x] (2026-07-29 15:11Z) Incorporated the independent design review: lifecycle dependencies are revision-based and bind retroactively; refresh invalidation is connection-private and survives route purge; logical reservations include selected/in-flight writes; optimized catalog entries require an exact Go-type/wire-type/intent match; monster fit selection is separate from assembly; scheduler weight sums are bounded; and conflicting equal revisions are invariant failures.
- [x] (2026-07-29 15:37Z) Milestone 1: added the strict semantic dispatch catalog, typed character-summary invalidation, immutable full-frame and per-monster projection forms, exact logical charges, bounded pure monster-state assembly, semantic configuration defaults/validation, and additive catalog/assembler tests while leaving the live FIFO path unchanged. The focused catalog suite and full Go suite pass.
- [x] (2026-07-29 15:44Z) Milestone 2: replaced the active outbox internals with bounded ordered/latest/ephemeral lanes behind the compatibility-facing `outbox`; added revision replacement/conflict rules, bidirectional lifecycle barriers, snapshot-barrier state, deterministic 2:2:1 scheduling, exact bounded monster selection, TTL expiry/reclaim, class-aware reservations retained through write completion, and client-owned writer cancellation. Focused normal/race tests and the full Go suite pass.
- [x] (2026-07-29 16:11Z) Reconciled Milestone 2 before production migration: protected admission now expires and then reclaims the oldest ephemeral obligations only as needed; `Client` explicitly owns the detached selection and active write cancellation so terminal abort releases in-flight reservations immediately even if socket cleanup is delayed; and deterministic tests now cover snapshot barriers, multiple lifecycle predecessors, byte-bounded carryover, sustained 2:2:1 service, local reclaim order, and release-once abort cleanup. Focused normal/race tests and the full Go suite pass.
- [x] (2026-07-29 16:39Z) Milestone 3: migrated direct, broadcast, zone, player, ordinary monster-state, lair-respawn lifecycle, presentation, and typed private-refresh producers to strict semantic preparation before fan-out; replaced the Stage 2 frame buffer with a writer-invisible semantic bootstrap outbox sharing the client budget; preserved snapshot cuts, transferable reservations, private refresh, and old ordered work while purging old-scope replaceable/cosmetic work; and added blocked-writer, mixed-revision aggregate, bootstrap replacement, refresh/TTL/result-order, transition, and browser convergence coverage. The protocol/transport suite, transport race suite, full Go suite, all 32 client test files with 122 tests, and the production client build pass.
- [x] (2026-07-29 17:01Z) Milestone 4: added bounded process-wide per-recipient entry/byte reservations through selection and socket-write completion, per-class and in-flight current/peak accounting, monotonic registration tie-breaking, retryable protected admission, deterministic oldest-obligation cosmetic reclaim and active-write terminalization, and identifier-free semantic metrics. Deterministic tests cover shared fan-out multiplication, concurrent reservation bounds, 10,000 updates over 32 monster keys, 500 continuous 2:2:1 selections, equal-age tie-breaking, reclaim-before-terminal behavior, and an in-flight-only pressure victim. The focused normal/race suite, full transport race suite, and complete Go suite pass.
- [x] (2026-07-29 17:10Z) Milestone 5: audited production preparation and producer intent, removed the unused encoded-frame reservation path, retained only the test-facing ordered `TryEnqueue` adapter, updated `README.md` and all four required architecture/development/production documents, and completed final validation. Formatting and vet are clean; all 383 top-level Go tests pass normally and under the race detector; all 32 client test files with 122 tests pass; and the production client build succeeds.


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

- Observation: transport admission order can be the reverse of authoritative mutation order.
  Evidence: Stage 3 explicitly permits a later revision to reach publication before an earlier mutation finishes its own publication path. Therefore a revision-302 state may already be pending when a revision-301 lifecycle item is admitted. Lifecycle dependencies must be derived from revisions in both admission directions, not only from which candidate entered the outbox first.

- Observation: Stage 2.5 has already completed the prerequisite for safe ephemeral delivery.
  Evidence: `attack_result`, `monster_attack_result`, `spell_result`, and `healing_applied` contain render facts and no authoritative health, mana, effect mechanics, inventory, request state, or lifecycle. `character_level_up` and `skill_level_up` are direct cosmetic cues while complete self/public state owns the actual levels. These messages can expire without corrupting the scene.

- Observation: a lifecycle barrier does not require a second socket writer or a global lifecycle priority.
  Evidence: one connection has exactly one writer. If dequeue selects an ordered lifecycle item and releases its in-memory barrier in the same selection transaction, no later selection can occur until that socket write succeeds. A failed write aborts the connection and clears every later item. Unrelated state can still be selected before the lifecycle when the fair scheduler is on a state slot.

- Observation: shared bytes and pending obligations measure different things.
  Evidence: one broadcast currently marshals once and shares the immutable slice across recipient outboxes, but every recipient retains an independent reservation and can independently become slow. The global safety limit must conservatively count the bytes once per recipient, while write metrics continue to record actual encoded bytes placed on sockets.

- Observation: the current pending reservation is released before socket I/O is complete.
  Evidence: `server/internal/transport/outbox.go::Dequeue` releases the reservation while `server/internal/transport/writer.go::runClientWriter` still retains the selected payload and may block in `WriteMessage`. Stage 4 must transfer reservation ownership to the detached selection and release it only after write completion, failure, or terminal cancellation.

- Observation: a snapshot does not replace `character_refresh_required` for every consumer.
  Evidence: `GameClient.applyWorldSnapshot` refreshes the Character Modal when open and calls `MagicController.syncWithPlayer`, but `syncWithPlayer` does not reload the private magic summary when the player ID is unchanged. The invalidation is connection-private/player-scoped and must not be removed by an old-zone purge.

- Observation: concrete protocol structs and wire discriminators are not one-to-one.
  Evidence: `PlayerStateMessage` carries `player_joined`, while `PublicPlayerStateMessage` carries `player_state`; their exported `Type` fields can also be constructed with an unexpected value. Optimized classification must validate the exact combination of concrete Go type, wire `Type`, intent, identifiers, zones, and revisions.

- Observation: several existing tests and embedders construct `DeliveryConfig` literals that predate the semantic section and use very small outbox limits.
  Evidence: direct configurations with 1-17 entries are used to exercise terminal behavior. `normalizeDeliveryConfig` therefore treats a wholly zero semantic section as a compatibility request and derives bounded semantic defaults from the supplied outbox limits; partially configured semantic sections remain strict and invalid zero or oversized values are rejected.

- Observation: retaining the existing `outbox` name and FIFO fields is useful as an incremental compatibility boundary.
  Evidence: Stage 1 tests inspect the fixed ordered ring directly, while Stage 4 needs maps and bounded slices for state and presentation. The implementation keeps the ordered lane in the existing fixed ring and adds bounded latest/ephemeral structures beside it, allowing old ordered-path tests and callers to remain valid while the writer consumes a new semantic `outboundSelection`.

- Observation: canceling only the writer context does not itself retire a detached logical obligation.
  Evidence: after `DequeueSelection`, the candidate no longer belongs to the outbox. A socket implementation may observe cancellation later, so `Client` must retain the selected reservation and complete it during `AbortDelivery`; the writer's eventual cleanup then observes the selection's release-once guard.

- Observation: the initial Milestone 2 focused suite proved the core structures but did not exercise every acceptance edge named by the plan.
  Evidence: the reconciliation added explicit snapshot-barrier, multiple-lifecycle, byte-carryover, sustained-cycle, local-reclaim, and in-flight-abort tests before any production publisher began using semantic admission.

- Observation: a route-barrier lookup cannot treat an absent generation as pending.
  Evidence: active routes normally have no barrier record, while bootstrap activation installs a short-lived explicit pending/satisfied record. Treating the zero value of a missing map entry as `routeBarrierPending` blocked every normal route-scoped latest and ephemeral candidate.

- Observation: signaling only the empty-to-nonempty transition is insufficient once eligibility barriers exist.
  Evidence: a dequeue can sleep while the outbox contains only barrier-blocked state. A later eligible ordered admission, such as a correlated result, must wake it even though the total entry count was already nonzero. Semantic admission now sends the bounded wake signal unconditionally.

- Observation: fair service deliberately invalidates cross-class FIFO assumptions in integration tests.
  Evidence: item, NPC action, and quest completion flows still retain exact FIFO within the ordered lane, but latest-state refresh and ephemeral presentation may be written between ordered results according to the 2:2:1 cycle. Those tests now identify the expected envelopes by wire type while preserving their payload and per-class order assertions.

- Observation: aliasing global limit errors to local outbox limit errors prevents safe pressure recovery.
  Evidence: local exhaustion terminalizes the requesting disposable connection, while global exhaustion must first release local locks, reclaim or terminalize the independently oldest registered obligation, and retry. Distinct global errors now cross the admission boundary without aborting the requesting outbox.

- Observation: a mutex-free bounded global counter makes the lock-order prohibition structural.
  Evidence: reservations use checked atomic compare-and-swap for total entries and bytes, with rollback when the second dimension cannot fit. Therefore no code can hold a global budget mutex while it owns an outbox, bootstrap, client lifecycle, or server client-map lock; pressure actions happen only after `TryAdmitBatch` returns.

- Observation: queued-lane inspection is insufficient for pressure age and global observability.
  Evidence: a selected frame has left every lane but remains a charged obligation during assembly and socket I/O. Each client budget now retains a release-once reservation registry, so snapshots include bootstrap, queued, detached, and in-flight ages and class totals without examining keys, payloads, routes, or player identity.

- Observation: the Stage 1 encoded-frame admission path became dead code after semantic production migration.
  Evidence: final source audit found no caller of `enqueueEncoded`, `reserveFreshFrame`, or `TryEnqueueReserved`; production direct and gameplay publication both enter through `prepareDelivery` and semantic candidates. Those dead adapters and aliases were removed. `outbox.TryEnqueue` remains only because the Stage 1 lifecycle/ring tests intentionally exercise the compatibility-facing ordered lane.


## Decision Log

- Decision: implement only roadmap Stage 4 in this plan.
  Rationale: Stage 5 changes recipient selection with spatial interest and visibility entry/exit; Stage 6 bounds and deduplicates inbound commands. Stage 4 changes only outbound per-connection admission, retention, scheduling, framing, and pressure recovery.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: represent delivery policy as server-created per-dispatch metadata and use a conservative catalog.
  Rationale: payload role and delivery behavior are independent, and `monster_state` proves that one wire type can be either latest state or lifecycle. An optimized catalog entry requires a verified combination of concrete Go type, exact wire `Type`, and explicit intent where necessary. Known optimized structs with an unexpected discriminator or invalid identifier, zone, or revision fail preparation as an invariant; genuinely unknown values are encoded as ordered, nonreplaceable work. Semantic helpers construct metadata, and gameplay callers do not pass arbitrary integer priorities.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: retain the existing three semantic service classes: ordered, latest state, and ephemeral.
  Rationale: ordered work must preserve request, control, baseline, and lifecycle sequence; latest state needs key replacement; presentation has a short useful lifetime. Separate structures make pressure behavior explicit and auditable.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: use the initial repeating service cycle `ordered, latest-state, ordered, latest-state, ephemeral`.
  Rationale: this 2:2:1 weighted round-robin gives ordered and latest-state traffic a bounded opportunity within every five nonempty selections and gives presentation a best-effort opportunity. Empty or barrier-blocked lanes are skipped, so an available class never waits for an idle slot. Configuration validates a checked positive weight sum no greater than 64 before allocating the cycle.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: lifecycle establishes revision-based eligibility barriers only for the related entity key; a snapshot establishes a route-generation barrier for all post-cut work in that scope.
  Rationale: global lifecycle priority would let unrelated churn starve current state. When lifecycle revision `L` is admitted, pending same-key state at revision `S <= L` is covered and purged, while pending state at `S > L` becomes dependent on `L` even if the state was admitted first. When state `S` is admitted, any pending lifecycle `L >= S` covers it; otherwise the state depends on every pending same-key lifecycle with `L < S`. Multiple lifecycle predecessors must all be selected before the state becomes eligible. This bidirectional rule handles reverse publication order without blocking unrelated B because A respawned. Snapshot is broader because no post-cut delta or cue may cross the complete baseline.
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

- Decision: keep monster selection responsible for fit and keep final assembly pure.
  Rationale: under the outbox lock, selection computes the exact compatible subset that fits the candidate-count and byte bounds and detaches only that subset; candidate 65 or the first byte-overflowing candidate remains pending. Outside the lock, the assembler only validates and encodes the already-bounded fragments. This gives retention a single owner and avoids a consumed-count protocol between the writer and outbox.
  Date/Author: 2026-07-29 / Codex.

- Decision: limit one aggregated monster frame by both 64 candidates and the existing configured maximum frame bytes.
  Rationale: “send all pending monsters” could construct a very large frame and delay the next ordered opportunity. Sixty-four is an initial tunable ceiling; the exact encoded wrapper size must also remain at or below `MaxFrameBytes`.
  Date/Author: 2026-07-29 / Codex.

- Decision: preserve a latest key’s original first-pending time and scheduling position when replacing its value.
  Rationale: a frequently changing monster must not reset its queue age forever or continually move behind quieter entities. Keep admission-sequence identities for deterministic barrier bookkeeping, while authoritative revisions decide which lifecycle items are predecessors and first-pending age remains the fairness and slow-client signal.
  Date/Author: 2026-07-29 / Codex.

- Decision: compare authoritative revisions when a matching latest key is already pending.
  Rationale: a strictly newer projection replaces the pending projection and a strictly older projection is already covered. An equal revision is covered only when the normalized projection bytes are identical; equal revision with different bytes is `ErrConflictingEntityRevision`, an invariant failure that is logged, counted, and terminalizes the affected delivery stream. If a newer projection needs more bytes, replacement commits only after securing the positive budget delta. Stage 3 remains responsible for rejecting stale state that arrives after a newer candidate has already left the outbox.
  Date/Author: 2026-07-29 / Codex.

- Decision: treat `character_refresh_required` as one nonrevisioned connection-private latest-state invalidation key per player, independent of zone and route generation.
  Rationale: several pending notifications all mean “the complete private summary may be stale,” and a zone snapshot does not reload the same player’s private magic summary. The key is excluded from old-zone purge. A refresh admitted during initial bootstrap depends on that initial snapshot so the browser has a local player before consuming it. Once a notification has been selected, a later mutation may create a new pending notification.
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

- Decision: count global logical bytes and entries once per recipient obligation and retain each reservation through socket-write completion or terminal abort.
  Rationale: shared encoding lowers actual heap use but does not reduce the number of slow-client obligations. A selected payload is still owed while a socket write is blocked, so releasing at dequeue would make the budget and oldest-pressure selection incomplete. Logical accounting is conservative, deterministic, and directly limits fan-out multiplication, but it is explicitly not an exact heap measure: bounded final aggregate allocations and metadata can coexist transiently with the accounted projections.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: charge one ordinary monster candidate as the encoded size of a complete single-entry `monster_state` frame.
  Rationale: this deterministic charge includes a conservative copy of the envelope for every key. A multi-monster aggregate is no larger than the sum of those charges, so admission cannot underestimate the final frame. Actual socket-byte metrics record the smaller aggregated frame.
  Date/Author: 2026-07-29 / Codex.

- Decision: start the global logical budget at 8,192 entries and 64 MiB.
  Rationale: this equals 32 connections at the existing full per-client defaults and provides an explicit process ceiling without pretending the current deployment capacity is known. Both values are configurable, must fit at least one complete per-client allowance, and are validated by deterministic load tests before production tuning.
  Date/Author: 2026-07-29 / Codex.

- Decision: under global pressure, select the registered connection with the oldest first-pending outstanding obligation, breaking ties by stable connection registration order.
  Rationale: the oldest pressure is the best current evidence that a writer is not keeping up. The snapshot includes queued, bootstrap, selected, and write-in-progress obligations. First reclaim its expired and then remaining ephemeral work. If protected pressure still prevents admission, terminate that connection, cancel its active write, release every outstanding reservation exactly once, and retry the original protected admission.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: keep replacement, expiration, final assembly, scheduling, and pressure relief server-only.
  Rationale: the current wire projections and Stage 3 browser ledger already support mixed per-entry revisions and out-of-order convergence. No client message type, database schema, or persistence contract needs to change.
  Date/Author: 2026-07-29 / User and Codex.

- Decision: make `Client` the explicit owner of the one detached/in-flight selection and its active write cancellation function.
  Rationale: the outbox cannot release work it has already detached, while terminal abort must release logical accounting without waiting for a possibly delayed socket return. `AbortDelivery` clears and completes the client-owned selection, and normal writer cleanup uses the same release-once completion path.
  Date/Author: 2026-07-29 / Codex.

- Decision: under local pressure, expire cues and then reclaim unexpired ephemeral candidates oldest-first only until protected admission fits.
  Rationale: protected work must not fail while disposable local work consumes its allowance, but reclaiming every cue when one removal is sufficient discards useful presentation unnecessarily. Global pressure may still reclaim all ephemeral work from a selected pressured connection before terminalization.
  Date/Author: 2026-07-29 / Codex.

- Decision: assign semantic admission sequences from one client-owned monotonic counter shared by the active and bootstrap outboxes.
  Rationale: bootstrap transfer must preserve stable identities, and lifecycle dependency ordering must remain unambiguous when work is accepted into two stores during a route change. A per-outbox sequence could collide after transfer.
  Date/Author: 2026-07-29 / Codex.

- Decision: admit every prepared multi-projection dispatch under one target-outbox lock.
  Rationale: ordinary monster batches are split before fan-out, but another producer must not interleave while one admission attempt is applying its projections. An invariant or local protected-capacity failure aborts the affected delivery stream and releases every remaining reservation. Retryable global exhaustion retains any projections already accepted by that attempt and resumes with the first unaccepted projection only after pressure recovery outside the lock.
  Date/Author: 2026-07-29 / Codex.

- Decision: implement the global entry/byte ceilings with atomic bounded reservations instead of a global mutex.
  Rationale: the admission path necessarily owns an outbox lock while it reserves or resizes one candidate. Checked atomic totals preserve hard ceilings and transactional rollback without introducing a lock that could invert against an outbox or client lifecycle. Pressure selection and terminalization remain server-mediated outside all local locks.
  Date/Author: 2026-07-29 / Codex.

- Decision: let one global-pressure action reclaim every stored ephemeral obligation from the selected oldest client, but terminalize only on a later failed retry.
  Rationale: the original protected admission must get a chance to use the released allowance before destructive recovery. If it still cannot fit, a fresh registered-client snapshot selects the oldest remaining obligation; a drained victim is skipped, while a still-charged victim is canceled and destroyed.
  Date/Author: 2026-07-29 / Codex.

- Decision: retain `outbox.TryEnqueue` as a test compatibility adapter but remove the unused server encoded-frame path.
  Rationale: production catalog completeness is easier to audit when no server publisher can bypass semantic preparation. The Stage 1 tests still provide useful coverage of ordered ring, seal, abort, age, and writer behavior through `TryEnqueue`; it maps only to protected ordered work and is not called by application code.
  Date/Author: 2026-07-29 / Codex.


## Outcomes & Retrospective

Stage 4 is complete. Every production dispatch has a strict catalog result: snapshots, lifecycle, repairs, correlated/control/unknown work are ordered; self/public-player/monster/loot projections are keyed latest state; connection-private character refresh is a coalescing revision-free invalidation; and the six state-free presentation types use the 750 ms ephemeral lane. Ordinary monster projections encode once per entity before fan-out, retain per recipient, and reassemble into the unchanged array. Latest replacement preserves first-pending age and reservation identity, lifecycle dependencies bind by key/revision in both directions, and snapshot barriers survive the writer/activation race.

The active and writer-invisible bootstrap stores share exact client reservations. Defaults are 256 entries/2 MiB per client, 16 ordered-reserve entries/1 MiB, 64 ephemeral entries/256 KiB, 64 monster candidates per aggregate, 2:2:1 service, and 8,192 entries/64 MiB globally. Reservations remain charged through detached selection, assembly, and socket I/O. Global pressure reclaims all stored ephemeral work from the oldest obligated registered connection, retries, and then terminally cancels that exact disposable connection if pressure remains. Metrics expose fixed-cardinality current/peak and in-flight logical totals by class plus replacement, coverage/conflict, batching savings, expiry/reclaim/purge, scheduling, pressure, cancellation, and actual socket outcomes without identifiers.

Deterministic evidence includes 10,000 updates collapsing to 32 final monster obligations with stable ages and exact bytes; 500 continuously populated selections preserving the configured cycle; per-recipient shared-projection multiplication; bootstrap coalescing and snapshot transfer; both-direction lifecycle and route barriers; reclaim-before-terminal pressure; and an in-flight-only oldest victim. Final validation is clean: no unformatted Go files, `go vet ./...` passes, 383 top-level Go tests pass normally and under `go test -race ./...`, all 32 client test files and 122 tests pass, and the production client build succeeds.

Known limitations remain explicit: there is no browser acknowledgement, replay log, automatic resume, session epoch, spatial interest management, inbound admission, command idempotency, or distributed world ownership. Socket-write success is not browser application. The 64 MiB default is a logical per-recipient ceiling rather than an exact heap ceiling; each concurrent aggregate may transiently allocate at most one maximum frame plus bounded metadata. Production tuning is deferred until representative load observation.

Update this section after every milestone. At completion, record the actual class catalog, final configuration defaults, replacement and aggregation savings observed in tests, global-pressure behavior, final test counts, any compatibility adapters retained, and any tuning deferred to production observation.


## Context and Orientation

The repository has a Go server under `server` and a TypeScript/Pixi browser client under `client`. Realtime messages are JSON text frames over one WebSocket per disposable game session.

`server/internal/transport/server.go` defines `Server`, `Client`, registration, direct enqueue, and public broadcast helpers. A registered client owns exactly one active `outbox`, one writer goroutine, route state, an optional writer-invisible semantic bootstrap outbox, a per-client pending budget, the detached/in-flight selection, and active-write cancellation. `Server.routePublicationMu` is a shared/exclusive publication gate. Ordinary world mutation plus publication holds the shared side. Initial entry or zone transition briefly holds the exclusive side to create an exact snapshot cut.

`server/internal/transport/outbox.go` contains the fixed ordered ring plus bounded latest-state and ephemeral stores, revision and route barriers, the configurable fair scheduler, semantic bootstrap transfer, exact monster subset selection, and expiration/reclaim/purge operations. `TryAdmitBatch` applies prepared candidates under one outbox lock. `Seal` drains accepted protected work and expires presentation normally; `Abort` clears every stored reservation and preserves the first terminal error. `TryEnqueue` remains only as an ordered compatibility adapter for Stage 1 tests.

`server/internal/transport/writer.go::runClientWriter` is the only production socket-data writer. It detaches one semantic selection, purely assembles an already-bounded monster aggregate when needed, creates a fresh write deadline, writes once, and never retries an uncertain write. A write failure aborts the outbox and closes the socket immediately. Registration owns a cancellable writer context, and `Client` owns the active selection and per-write cancel function so terminal pressure releases the obligation immediately.

`server/internal/transport/pending_budget.go` reserves logical entries and bytes by class, enforces ordered reserve and ephemeral sublimits, tracks in-flight work, and retains a release-once reservation registry for oldest-age snapshots. `global_delivery_budget.go` applies atomic process-wide entry/byte ceilings and class/in-flight peaks. A reservation transfers unchanged among bootstrap, active, detached, assembly, and write ownership and releases only on completion or cancellation.

`server/internal/transport/routes.go` owns `inactive`, `bootstrapping`, and `active` route states plus strict preparation before fan-out. During bootstrap, matching post-cut candidates enter a semantic outbox that is invisible to the writer. `admitSnapshotDrainBootstrapAndActivate` purges old-scope replaceable work, admits the snapshot, transfers retained candidates behind its barrier without release/re-reserve, activates the exact generation, and finalizes the short-lived barrier. The browser application gate separately prevents post-snapshot messages from applying before asynchronous snapshot application finishes.

“Delivery class” means how one recipient’s server outbox retains and schedules a dispatch. It does not mean the payload’s gameplay role and it is not a caller-selected numeric priority. The three classes are:

- Ordered: a bounded FIFO of snapshots, lifecycle, corrections, correlated results, control, diagnostics, and unknown messages. Ordered items are never replaced or silently dropped.
- Latest state: a bounded table with at most one pending value per key. An authoritative entity key includes route generation, zone where applicable, projection kind, and identifier. The private character-summary key is connection/player scoped and intentionally independent of zone and route generation. Revisions decide replacement for authoritative entities.
- Ephemeral: a bounded FIFO of state-free render cues with an expiration time. Expired or pressure-reclaimed cues are discarded rather than terminalizing the connection.

A “projection” is immutable JSON-ready data for one delivery obligation. Most projections are complete frame bytes. An ordinary monster projection is only the encoded `AuthoritativeMonsterState` object; the final `monster_state` envelope is assembled after scheduling.

A “logical byte” is the conservative budget charge for one recipient’s outstanding projection. Full frames use their exact encoded length. An ordinary monster candidate uses the length of the complete single-monster frame it could produce. Shared underlying bytes are charged independently to every recipient. A reservation remains outstanding while stored, detached for selection, assembled, or blocked in a socket write; it ends only on successful write, failure cleanup, or terminal cancellation. The charge is not an exact heap-size claim.

A “barrier” is an ordered pending item that makes related candidates temporarily ineligible. A route barrier is the `world_snapshot` for one route generation and blocks every transferred or newly admitted post-cut state/cue in that generation. An entity barrier is a lifecycle item such as `player_joined`, `player_left`, `monster_removed`, loot spawn/removal, or monster respawn. Revision comparison binds same-key state to every lower-revision pending lifecycle predecessor regardless of admission order, while a lifecycle at the same or newer revision covers that state. Barriers affect eligibility, not global priority.

Stage 3 authoritative revisions are defined in `server/internal/world/state_replication.go`. One logical mutation group receives one positive process-lifetime safe-integer revision, and every changed entity in that group shares it. The browser ledger under `client/src/game-new/replication` compares revisions separately by projection kind and identifier. Revisions may differ inside a future aggregated monster frame, and gaps are valid.

Protocol projection builders live under `server/internal/protocol`. `protocol.MonsterStateMessage` contains `payload.monsters []AuthoritativeMonsterState`; each entry has `revision`, `monsterId`, `zoneId`, complete state, and visible effects. `monster_removed` is the explicit revisioned tombstone. `loot_container_spawned` and `loot_container_removed` are lifecycle; `loot_container_updated` is complete latest state. `player_joined` and `player_left` are lifecycle; `player_state` and `self_player_state` are complete latest state for their audiences. `world_snapshot` remains one ordered composite baseline.

The current state-free presentation types are `AttackResultMessage`, `MonsterAttackResultMessage`, `SpellResultMessage`, `HealingAppliedMessage`, `CharacterLevelUpMessage`, and `SkillLevelUpMessage`. They render facts but own no authoritative player, monster, or loot state. Quest, NPC, item, merchant, spell command, entry, transition, and save results retain correlation or control meaning and remain ordered.

`character_refresh_required` currently uses generic `protocol.Message`. Add a typed payload-free protocol message and builder so the catalog can recognize production invalidations without interpreting arbitrary raw envelopes. Migrate every producer in `gameloop.go`, `websocket_handlers.go`, `websocket_items.go`, `websocket_merchants.go`, and `websocket_npc_actions.go`.


## Target Delivery Catalog

The catalog must be conservative and tested. It converts one typed message plus an explicit semantic intent into immutable projection templates before recipient fan-out. Classification matches a verified combination of concrete Go type, exact wire `Type`, and explicit intent where necessary. A known optimized struct carrying the wrong discriminator or malformed identifier, zone, or revision fails preparation rather than inheriting an optimized class. A genuinely unknown value falls back to ordered. A template does not yet contain the recipient’s route generation; recipient admission attaches the required scope and creates one logical reservation.

`world_snapshot` is ordered and establishes the current bootstrap route barrier. Entry failure, transition failure, save success/failure, persistence conflict, position correction, welcome, pong, echo, terminal results, and any unknown or diagnostic envelope are ordered without a replaceable key.

Quest accepted/failed/completed/failed, NPC interaction and action results, merchant trade results, item action results, spell creation result/failure, spell-cast success, magic-specialization failure, and every other request-correlated private result are ordered. Request identity and result order are never coalesced.

`player_joined`, `player_left`, `monster_removed`, `loot_container_spawned`, and `loot_container_removed` are ordered lifecycle and establish an entity-key barrier. A lair respawn uses an explicit monster-lifecycle publication helper and creates an ordered one-entry `monster_state` frame with the same kind of barrier. Ordinary `monster_state` never becomes lifecycle merely because its payload state is `idle` or `dead`; the caller’s logical publication group supplies the intent.

`self_player_state` is latest state keyed by route generation, zone, `"self-player"`, and player ID. `player_state` is keyed by route generation, zone, `"public-player"`, and player ID. `loot_container_updated` is keyed by route generation, zone, `"loot"`, and container ID. Ordinary `monster_state` is decomposed into one candidate per `(route generation, zone, "monster", monster ID)`. These entries require positive authoritative revisions.

The typed `character_refresh_required` message is latest invalidation keyed by the connection-private scope, `"character-summary"`, and player ID. It is independent of route generation and zone, has no authoritative revision, and is excluded from old-scope purge. During initial bootstrap it depends on the initial snapshot; after a player already exists it keeps its private scope across zone transitions. If the key is already pending, keep one obligation and preserve its first-pending time. A signal admitted after the prior signal has been selected creates a new obligation.

`attack_result`, `monster_attack_result`, `spell_result`, `healing_applied`, `character_level_up`, and `skill_level_up` are ephemeral. Their default TTL is 750 milliseconds from original admission, including time spent in bootstrap. Any new message defaults to ordered until a catalog test proves it contains no authority or correlation and explicitly assigns another class.


## Scope Boundaries

This plan includes semantic dispatch metadata; strict Go-type/wire-type/intent catalog discrimination; immutable full-frame and monster-fragment projection forms; typed connection-private character-summary invalidation; per-recipient route-scoped entity keys; authoritative revision checks and conflict detection for pending replacement; a bounded ordered FIFO; a bounded latest-state table; a bounded TTL ephemeral FIFO; ordered capacity reservation; deterministic bounded weighted round-robin; bounded monster selection and pure aggregation; revision-based key-specific lifecycle barriers; route-generation snapshot barriers; old-scope replaceable/ephemeral purge excluding private refresh; semantic bootstrap staging; exact transferable reservations through socket-write completion; cancellable active writes; combined per-client accounting; global logical entry/byte obligation accounting; oldest-pressure relief; aggregate metrics; deterministic unit, integration, load, and race tests; client wire-compatibility tests; and documentation.

This plan does not change the JSON shape or browser meaning of `world_snapshot`, player state/lifecycle, `monster_state`, `monster_removed`, loot state/lifecycle, presentation, private result, refresh, or correction messages. It does not add `monster_respawn`. It does not remove Stage 3’s browser revision ledger or make queue admission mean browser delivery.

This plan does not silently discard authoritative latest state merely because another state exists for a different key. Only a strictly newer candidate for the same key replaces a pending candidate; an identical equal-revision projection is covered, and a different equal-revision projection is an invariant failure. It does not drop ordered work, lifecycle, snapshots, correlated results, corrections, or private invalidation to preserve a connection. Unsafe pressure remains terminal.

This plan does not add Stage 5 quadrant lookup, radius filtering, visible-entity sets, visibility entry/exit, hysteresis, or any recipient change. Keys use the complete current zone and route generation. A future Stage 5 visibility cycle may extend scope without redesigning the class model.

This plan does not add Stage 6 inbound command queues, rate limiting, command IDs where none exist, payload hashes, retry, deduplication, or exactly-once claims. One connection’s reader remains serial.

This plan does not modify Gate P, persistence revisions, database schemas, autosave, durable tombstones, character-summary HTTP payloads, browser reconnect behavior, or terminal-session recovery. A terminalized connection still requires return to character selection and a fresh login.


## Plan of Work

### Milestone 1: Prepare semantic dispatches without changing live delivery

Create focused transport files such as `server/internal/transport/delivery_candidate.go`, `delivery_catalog.go`, and `monster_state_encoding.go`. Keep the existing live FIFO path during this milestone.

Define private service classes, route/entity keys, lifecycle and snapshot barrier metadata, full-frame versus monster-fragment projection forms, first-pending age, stable admission-sequence identity, TTL, revision, and logical byte charge. Do not export integer priorities to gameplay callers.

Add a typed payload-free `protocol.CharacterRefreshRequiredMessage` and a total builder in `server/internal/protocol`. Migrate no live call sites until catalog tests exist.

Implement a catalog entry point equivalent to `prepareDelivery(message any, intent deliveryIntent) (preparedDelivery, error)`. Match the concrete message type and exact wire `Type`; use explicit intent in addition for ordinary monster state versus ordered monster lifecycle. Validate nonempty IDs and zones and positive revisions for every optimized state and lifecycle shape at this boundary. A known optimized concrete type carrying an unexpected discriminator or invalid semantic fields returns a preparation invariant error and publishes nothing. Only genuinely unrecognized values marshal once as ordered full frames.

For ordinary monster state, validate a nonempty batch, nonempty identifiers and zones, positive revisions, no duplicate `(zone, monsterId)` entries, and consistent dispatch route. Encode each `AuthoritativeMonsterState` once as immutable `json.RawMessage`. Compute its logical charge as the exact encoded size of a complete single-entry `monster_state` frame. Do not decode complete frame bytes.

Implement the final assembler over detached raw fragments. It emits exactly:

    {"type":"monster_state","payload":{"monsters":[...fragments...]}}

Use `encoding/json` with `[]json.RawMessage` or an equally safe fixed-envelope builder. Reject an empty selection, malformed raw fragment, candidate count beyond the configured batch limit, or exact final bytes beyond `MaxFrameBytes`. Assembly occurs without an outbox lock.

Add catalog tests covering every current production message family and the unknown fallback. Include the distinct `PlayerStateMessage`/`player_joined` and `PublicPlayerStateMessage`/`player_state` combinations. Prove ordinary monster state becomes one projection per monster; two monsters from one movement group may share a revision; projections from different groups may have different revisions; lifecycle intent produces one ordered complete frame; and no state, lifecycle, correlation, request ID, authoritative revision, health total, inventory, or private summary enters an ephemeral catalog entry. For every optimized shape, prove a mismatched `Type`, empty ID/zone, or invalid revision fails preparation rather than receiving the optimized class or falling back to ordered.

Add pure assembler tests proving a split then reassembled message is wire-equivalent to the existing builder, empty `activeEffects` remains `[]`, projection bytes are immutable and shareable, and a preselected 64-entry aggregate succeeds when under the byte cap. The assembler rejects empty, malformed, over-count, or over-byte input. Tests that candidate 65 and a byte-overflowing candidate remain pending belong to Milestone 2’s outbox-selection seam, not to the assembler.

At the end of this milestone, the repository has a tested semantic description and encoding seam, while every production dispatch still follows the current FIFO.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/transport \
      -run 'Test(DeliveryCatalog|MonsterStateProjection|MonsterStateAssembly|CharacterRefresh)'
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 2: Build and activate the local semantic outbox

Replace the FIFO internals in `server/internal/transport/outbox.go` or add `semantic_outbox.go` and keep `outbox` as the compatibility-facing name. Preserve `Seal`, `Abort`, `Stats`, blocking wake-up, sole consumer, no retry, and first-terminal-error behavior.

Store ordered candidates in a bounded FIFO. Store latest state in a map from `deliveryKey` to one entry plus a deterministic ready-key order. Store ephemeral candidates in a bounded FIFO with expiration. Use fixed-capacity or explicitly bounded structures; do not let replacement history, stale heap nodes, barrier maps, or scheduling indexes grow without the same per-client ceiling.

On first latest-key admission, append the key to the ready order and set `firstPendingAt`. On a strictly newer authoritative replacement, swap the immutable projection and revision in place, adjust logical bytes by the delta, and retain first-pending age and ready position. A strictly older candidate is covered. An equal-revision candidate is covered only when its normalized projection bytes are identical; differing bytes return `ErrConflictingEntityRevision` (or equivalent), record an invariant failure, and terminalize the affected delivery stream. For the nonrevisioned refresh key, keep one pending token.

Bind lifecycle barriers by entity key and authoritative revision, never by admission order alone. When lifecycle revision `L` is admitted, append its complete frame to the ordered FIFO, purge pending same-key state at revision `S <= L`, and add `L` as a dependency of every pending same-key state at `S > L`, including state admitted before the lifecycle. When state revision `S` is admitted, treat it as covered if any pending same-key lifecycle has revision `L >= S`; otherwise make it depend on every pending same-key lifecycle with `L < S`. A state candidate is eligible only after all of those lifecycle predecessors have been selected. Multiple lifecycle items retain FIFO order and are never replaced or reordered.

On snapshot admission, create a route-generation barrier. Every post-cut bootstrap candidate and every active candidate for that generation depends on it. When the ordered snapshot is selected, the sole writer cannot select another item until the snapshot write succeeds; therefore the outbox may release that barrier in the selection transaction. If assembly or write fails, abort clears everything and no later frame is sent. Apply the same rule to an entity lifecycle barrier.

Remember whether the route-generation barrier is pending or already satisfied until bootstrap transfer and activation finish. The writer is allowed to select and write the snapshot before the exclusive publication gate finishes moving the bootstrap store. A candidate transferred after that successful write must recognize the barrier as already satisfied rather than remain blocked forever. Remove this short-lived barrier record after transfer and activation have completed and no candidate can still arrive carrying that bootstrap dependency.

Validate scheduler weights before constructing a cycle: each weight is positive, checked addition cannot overflow, and the total cycle length is at most 64. Build the repeating cycle by interleaving one ordered slot and one latest-state slot per round until each of those weights is consumed, then appending the configured ephemeral slots. The default weights therefore produce:

    ordered, latest-state, ordered, latest-state, ephemeral

Keep one cursor across dequeues and wrap it at the generated cycle length. For each dequeue, expire ephemeral work, check protected maximum age, and advance until an eligible nonempty lane is found. Skip empty or barrier-blocked lanes without sleeping. Ordered pops its FIFO head. Latest state chooses the oldest first-pending eligible key. A `selectMonsterBatchLocked` seam (or equivalent) then computes exact fixed-envelope, fragment, comma, and closing-delimiter bytes, detaches only the compatible eligible keys that fit the configured 64-entry and `MaxFrameBytes` bounds, and leaves candidate 65 or the first byte-overflowing candidate pending. Ephemeral pops the oldest unexpired eligible item.

Compatibility for one monster aggregate requires ordinary latest-state class, the same active route generation and zone scope, the same wire projection kind, and no unsatisfied route or entity barrier. Different authoritative revisions are allowed. Never merge ordered lifecycle `monster_state` with replaceable monster fragments.

Extend `clientPendingBudget` and its reservation into class-aware logical accounting shared by the active outbox, future bootstrap store, and the client-owned detached/in-flight selection. A reservation contains one per-recipient entry charge, logical bytes, class, first-pending time, and release-once identity. It can resize transactionally during replacement and transfer between stores or into writer ownership without release/re-reserve. Keep exact aggregate entries/bytes and add per-class and in-flight counts. Dequeue must not release the reservation.

Enforce the existing total defaults of 256 entries, 2 MiB, 1 MiB per final frame, and two seconds protected maximum age. Reserve 16 entries and one final-frame maximum worth of bytes for ordered work. Nonordered admission may use only the remainder. Limit ephemeral retention to 64 entries and 256 KiB and 750 milliseconds. Before protected admission fails, remove expired ephemeral work and then oldest remaining ephemeral work from that connection. If ordered, lifecycle, latest authority, or refresh invalidation still cannot fit, abort that connection. Ephemeral admission that cannot fit is dropped and recorded without abort.

Preserve first-pending age through replacement, bootstrap transfer, selection, assembly, and socket I/O. Ephemeral expiry never triggers the protected maximum-age terminal condition. Ordered and latest-state age do. Sealed outboxes reject new admission, continue fair draining of every accepted protected item, expire presentation normally, and return `io.EOF` only when all lanes and the client’s in-flight selection are empty. Aborting clears stored candidates, cancels any active write, and cancels each outstanding delivery obligation exactly once; the writer’s eventual cleanup observes the released reservation and is a no-op. An aborted outbox never reopens.

Temporarily map the existing `TryEnqueue` compatibility helper to one ordered full-frame candidate so Stage 1 tests can migrate incrementally. Production classification switches in Milestone 3. Update the writer so dequeue returns either complete bytes or an already-bounded detached monster selection and transfers its reservations into a client-owned in-flight record. Assemble fragments outside the outbox lock, then create the socket write context. Release the selection’s reservations after successful write; assembly or write failure terminalizes and releases them exactly once and is never retried. Give `Client` an owned writer cancellation path so `AbortDelivery` can interrupt the active socket write instead of relying on the registration-time `context.Background`.

Add deterministic fake-clock tests for replacement, byte growth/shrink, identical equal revision, conflicting equal revision, stale state, first-pending age, ordered reserve, ephemeral TTL and pressure drop, per-key fairness, barrier eligibility in both admission directions, multiple lifecycle predecessors, snapshot barrier, selection bounds, seal, abort, wake-up, concurrent producers, and reservation release exactly once. Position the scheduler cursor on a state slot, admit state A302, then lifecycle A301, and prove A302 becomes blocked retroactively while unrelated B remains eligible. Prove candidate 65 and the first byte-overflowing monster candidate remain pending after selection. Add scheduler tests with continuously nonempty lanes and assert the selected sequence follows 2:2:1; then empty or block each lane and prove other eligible work advances immediately. Validate zero, negative, overflow-producing, and total-over-64 weight configurations without allocating an enormous cycle.

At the end of this milestone, every active connection has a bounded semantic outbox and fair sole writer. Production frames may still enter through the ordered compatibility adapter until Milestone 3, so behavior remains safe and green.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(Outbox|SemanticOutbox|DeliveryScheduler|DeliveryReservation|Writer)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport \
      -run 'Test(Outbox|SemanticOutbox|DeliveryScheduler|DeliveryReservation|Writer)'
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 3: Migrate producers and bootstrap while preserving the snapshot cut

Change `Server.EnqueueJSON`, gameplay broadcast helpers, direct-player helpers, and `publishGameplayJSONAlreadyHeld` to prepare semantic dispatches before fan-out. Full-frame messages marshal once. Ordinary monster entries marshal once each. Recipient admission attaches the current route generation for entity-scoped work or the connection-private/player scope for refresh, plus the validated key, revision-derived barrier dependencies, and per-recipient reservation. Shared projections remain immutable.

Provide semantic publication helpers rather than arbitrary priority parameters. Use distinct helpers equivalent to `broadcastLatestMonsterStateAlreadyHeld` and `broadcastMonsterLifecycleAlreadyHeld`. Update normal status, movement, combat, and spell monster publications to the former. Update only lair respawn upserts in `gameloop.go` to the latter. `monster_removed` remains cataloged lifecycle.

Migrate every generic `protocol.Message{Type: "character_refresh_required"}` producer to the typed builder and direct-player semantic path. Prove several pending signals for one connection/player reserve one entry independently of route generation, while a signal admitted after the previous one is selected creates another refresh. A refresh admitted during initial bootstrap depends on the initial snapshot so the browser has a local player before it can apply the invalidation.

Classify `self_player_state`, `player_state`, `loot_container_updated`, and ordinary monster entries as latest. Classify player, monster, and loot lifecycle as ordered barriers. Classify the state-free presentation types and direct level/skill cues as ephemeral. Keep every correlated result, correction, baseline, terminal/control result, welcome/pong/echo, and unknown value ordered.

Replace `Client.bootstrapFrames` with a bounded semantic bootstrap store using the same candidate and transferable reservation types. It remains writer-invisible. It performs latest-key replacement and ephemeral expiration while retaining ordered FIFO. It records original first-pending age, stable admission identities, and revision-derived lifecycle dependencies. Do not create a second writer or let bootstrap use a separate budget.

During `admitSnapshotDrainBootstrapAndActivate`, preserve Stage 2’s exclusive publication gate. Before snapshot admission, purge active-outbox entity latest and ephemeral candidates whose route generation/zone belongs to the old scope; release their reservations and record purge metrics. Explicitly exclude the connection-private character-summary invalidation from old-scope purge, and do not purge old ordered work. Admit the complete snapshot as ordered and establish the new route barrier. Transfer the semantic bootstrap store behind that barrier without release/re-reserve, preserving ordered FIFO, latest values, revision-derived lifecycle dependencies, first-pending age, and TTL. Only then activate the route.

New-generation state and presentation arriving after route activation still depend on the snapshot barrier until the sole writer selects and successfully writes the snapshot. If the writer already completed the snapshot while bootstrap transfer was in progress, transferred and newly active candidates observe the satisfied barrier and proceed normally. Old ordered work accepted before the transition remains before the snapshot in ordered FIFO. An old in-flight write is already owned by the sole writer and completes before it can select the snapshot. Old-scope entity latest or presentation can never be selected after the new baseline because it was purged; connection-private refresh is intentionally outside that route-scoped rule.

Update invalidation, unregistration, terminalization, route-generation exhaustion, bootstrap failure, outbox failure, and shutdown to clear both semantic stores and release each reservation once. Do not reset an aborted outbox or reuse a route generation. Preserve Stage 2’s fresh-session terminal modal.

Add integration tests with blocked fake writers:

- Publish A and B movement revision 101, then movement revision 102 before release. Assert pending entries are A102/B102, one aggregated frame is written, and A101/B101 are absent.
- Publish A at one revision and B at another from different logical groups. Assert one aggregate may contain both and the client validator accepts each independently.
- Admit A respawn 301 as ordered lifecycle, then A movement 302 and B movement 401 while the scheduler cursor is on a state slot. Assert B may write, A movement cannot; then respawn writes; then A movement writes.
- Exercise reverse admission with the cursor already on a state slot: admit A movement 302 first, then causally earlier A respawn 301. Assert A302 gains the dependency retroactively, B remains eligible, respawn writes before A302, and no scheduler choice lets A302 cross the barrier.
- Admit two pending lifecycle revisions for A and a newer A state. Assert the state waits for every lower-revision lifecycle predecessor. Admit state at or below a pending lifecycle revision and assert it is covered rather than retained.
- Admit monster removal and an older pending upsert. Assert the old upsert is purged. Admit a newer same-ID respawn and later movement. Assert lifecycle order is preserved.
- Begin a zone transition with old-scope entity latest, ephemeral, and a pending connection-private character refresh. Assert old entity/cue work is purged, the refresh survives, old ordered work remains before the snapshot, no new-scope delta crosses the snapshot, and route activation still rejects stale generations. Also prove an initial-bootstrap refresh waits for the initial snapshot and still reaches both existing client consumers.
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


### Milestone 4: Bound process-wide logical obligations and expose semantic evidence

Add global outstanding-delivery limits to `DeliveryConfig` and `Server`: 8,192 logical entries and 64 MiB by default. These limits cover bootstrap, queued, detached, assembling, and socket-write-in-progress obligations. Extend `DeliveryConfigFromEnv` with explicit variables documented in `docs/development.md`:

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

Keep the existing variables and meanings. If ordered reserve bytes are not explicitly set, derive them from the final configured `MaxFrameBytes`. Validate positive values, reserve smaller than total, nonordered capacity large enough for the configured ephemeral ceiling, ephemeral TTL no greater than protected maximum age, state batch limit no greater than total entries, and global limits at least one complete per-client allowance. Validate scheduler weights with checked addition: every weight is positive and the sum is at most 64.

Implement one global logical counter used by every per-client reservation. Reserving or positively resizing a candidate increments global and client totals atomically; release or shrinking decrements both exactly once. Moving a reservation between bootstrap, active storage, detached selection, assembly, and socket-write ownership changes neither. A broadcast of one shared 100-byte full-frame projection to ten clients adds ten entries and 1,000 logical bytes until those ten writes individually succeed, fail, or are canceled. Final aggregate bytes need no second logical charge because the conservative single-entry charges cover them, but document the delivery-layer transient bound as the logical byte ceiling plus at most one extra `MaxFrameBytes` final allocation per concurrent in-flight aggregate and bounded candidate/reservation metadata. The number of concurrent aggregates is itself no greater than `GlobalMaxEntries`, because each owns at least one charged entry; registered connections with no obligation allocate no aggregate. Do not describe 64 MiB as an exact process-memory ceiling.

Never hold the global budget lock while locking an outbox, bootstrap store, client delivery lifecycle, or server client map. The global counter may report that admission needs pressure relief, but it must not terminalize a client itself. Unwind local locks first.

Give each registered client a monotonic delivery registration number used only for deterministic pressure tie-breaking. A client obligation snapshot reports total and per-class counts/bytes plus its oldest protected or ephemeral first-pending time across bootstrap, active stores, detached selection, and socket-write-in-progress work without exposing identifiers.

For an ephemeral admission that cannot reserve globally, drop the incoming cue and record the outcome. For protected ordered/latest admission, snapshot registered clients, choose the one with the oldest outstanding obligation, and break equal timestamps by registration number. Ask that client to expire and then reclaim all stored ephemeral work. Retry the original reservation. If pressure remains, terminalize the chosen connection with the existing policy-violation slow-client path, invalidate its route, cancel its active write through the client-owned context, and cancel/release all stored and in-flight obligations exactly once before retrying. Bound retries by fresh registered-client snapshots and stop if the requesting connection itself became terminal or the single candidate cannot fit configured local/global limits.

Do not choose the largest byte consumer, newest connection, player identity, or random map order. Do not evict a connection with no outstanding obligation, but a connection whose only obligation is a blocked write remains eligible. A race in which the selected victim drains before action causes a fresh snapshot and selection, not a negative counter.

Extend `delivery_metrics.go` and `/debug/delivery-metrics` while retaining actual socket write counters. Report aggregate current and peak logical entries/bytes globally and by class, including in-flight obligations; accepted candidates by class; replacements and logical bytes superseded; stale candidates and identical equal-revision duplicates covered; conflicting equal-revision invariants; monster aggregate frames, entries, and envelope bytes saved; ephemeral expired, locally reclaimed, globally reclaimed, and incoming dropped; old-scope purge; scheduler selections by class; current maximum oldest protected age; global pressure events; active-write cancellations; connections terminalized for global pressure; and existing close/write failure reasons. Expose no player ID, entity ID, delivery key, route generation, connection ID, payload, or close reason string.

Add deterministic load tests that:

- Apply at least 10,000 updates over a bounded set of monster keys while the writer is blocked and assert pending entries never exceed the key count, logical bytes match current candidates exactly, first-pending age does not reset, and release writes only the final revisions.
- Keep ordered and latest lanes continuously populated for many scheduler selections and assert neither starves; include ephemeral work and assert the configured cycle.
- Create enough fake clients to exceed the global limit with shared broadcast projections and assert accounting multiplies per recipient.
- Block a socket write after selection and assert its reservation remains in local/global totals and makes that connection eligible for oldest-pressure selection even when its stored lanes are empty.
- Give one client an older outstanding obligation than all others, trigger global pressure, and assert its ephemeral work is reclaimed before terminalization and, if still necessary, that exact client’s active write is canceled and its reservation released while healthy clients remain writable.
- Race global admission, replacement resize, selection transfer, assembly, write completion, write failure, bootstrap transfer, abort, unregistration, and shutdown under `go test -race`, asserting no negative counters, double releases, blocked producer on socket I/O, leaked writer, or reused aborted outbox.
- Fill ordered work until local or global protected capacity is genuinely unsafe and assert terminal close rather than overwrite, ring rotation, arbitrary lifecycle eviction, or success.

At the end of this milestone, one client and the process as a whole have hard logical delivery-obligation ceilings through socket completion or cancellation, global pressure has deterministic oldest-connection recovery, active writes are cancellable, and aggregate metrics prove what the semantic outbox is doing. The documented transient assembly allowance makes clear that this is not an exact Go heap ceiling.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(GlobalPending|SemanticLoad|DeliveryMetrics|GlobalPressure|NoStarvation)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...


### Milestone 5: Audit, document, and demonstrate Stage 4

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md`. Document strict type/wire/intent catalog matching and conservative unknown ordering; the three lanes; equal-revision conflict handling; connection-private refresh invalidation; ordinary monster fragmentation, bounded selection, and pure final batching; revision-based lifecycle barriers in both admission directions; snapshot barriers; bounded fair service; local reserve; TTL; logical per-recipient accounting through write completion; the bounded transient assembly allowance; writer cancellation; bootstrap transfer; private-refresh-safe old-scope purge; global oldest-pressure recovery; terminal behavior; configuration; and metrics.

Document current limitations. There is no server replay log or delivery acknowledgement. Socket-write success still does not mean browser application. The logical budget bounds recipient obligations, not exact Go heap; each concurrent in-flight aggregate can transiently add up to `MaxFrameBytes`, plus bounded metadata, and the number of such aggregates cannot exceed the global entry limit. Stage 3 remains the convergence defense for stale state that arrives after a newer candidate has already completed its write. The catalog uses complete-zone scope because Stage 5 interest management is not implemented. Inbound commands remain serial and unbounded by this stage. Numeric defaults require production observation.

Run source audits:

    rg -n 'json.Marshal|json.RawMessage|prepareDelivery|assemble.*Monster|monster.*Lifecycle' \
      server/internal/transport server/internal/protocol
    rg -n 'character_refresh_required' server/internal client/src
    rg -n 'TryEnqueue|bootstrapFrames|bootstrap.*Candidate|deliveryClass|deliveryKey' \
      server/internal/transport
    rg -n 'Dequeue|outboundSelection|inFlight|writerCancel|Release\\(' \
      server/internal/transport
    rg -n 'ReplicationVersion|EntityRevision|routeGeneration|persistenceRevision|admittedAt' \
      server/internal
    rg -n 'attack_result|monster_attack_result|spell_result|healing_applied|character_level_up|skill_level_up' \
      server/internal/transport server/internal/protocol
    rg -n 'BroadcastJSON|BroadcastJSONToZone|EnqueueJSON|enqueueJSONToPlayerAlreadyHeld|broadcastJSONToZoneAlreadyHeld' \
      server/internal/transport

Interpret the audits. Ordinary monster projections must be encoded before fan-out and final arrays after bounded selection. Lifecycle monster dispatch must use the explicit helper. Every production refresh producer must use the typed connection-private message and be excluded from route purge. Unknown dispatches must default ordered; known optimized structs with wrong discriminators must fail. No state-bearing type may enter ephemeral. Every latest authoritative type must have a route-scoped key and revision. Every lifecycle must establish revision-derived dependencies in either admission direction. Reservation release must occur after write completion/failure or terminal cancellation, not dequeue. No publication path may write a socket or wait for a writer. Route generation, entity revision, persistence revision, and admission sequence must remain separate.

Run `gofmt` on changed Go files, `go vet`, focused tests, the full Go suite normally and under the race detector, all client tests, and the production build. Record exact counts and existing unrelated warnings in this plan.

The deterministic blocked-writer tests are the authoritative behavioral demonstration because real network timing cannot reliably force replacement. A manual development session may supplement them: enter a populated zone, inspect `/debug/delivery-metrics`, let monsters move, and confirm writes continue and the scene converges. Do not claim a manual observation proves pressure or barrier ordering.

Stage 4 is complete only when every dispatch has an explicit verified catalog result; unknown traffic is ordered and malformed optimized traffic fails; ordinary monster states coalesce independently and reaggregate without wire change; ordered work cannot disappear or starve; state cannot cross lifecycle/snapshot barriers regardless of admission order; ephemeral contains no authority; private refresh survives route purge; bootstrap, active, selected, and in-flight work share exact local/global logical reservations; old-scope entity replaceable work is purged; global pressure is bounded and deterministic; terminal pressure cancels and destroys rather than reuses the connection; and no Stage 5 or Stage 6 behavior has been introduced.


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

For dispatch classification, every production outbound message obtains a semantic class before per-recipient admission. Classification verifies concrete Go type plus exact wire `Type`, with explicit call-site intent for ordinary versus lifecycle `monster_state`. Unknown messages are ordered. A known optimized struct with the wrong discriminator or invalid ID, zone, revision, or intent fails preparation and publishes nothing. Catalog tests fail when a known production type changes class or a new optimized type lacks key/revision/TTL evidence.

For ordinary monster encoding, each complete monster projection is encoded once before recipient fan-out. Per-connection latest tables retain one candidate per route-scoped monster key. Two updates before selection leave only the newer revision. Selection assembles up to 64 compatible entries and never exceeds `MaxFrameBytes`. The browser receives the unchanged array shape and accepts mixed revisions independently.

For replacement, one matching pending authoritative key accepts only a strictly newer revision. A strictly older candidate or byte-identical equal-revision candidate is covered and consumes no bandwidth. Equal revision with different normalized projection bytes is an invariant failure, is observable, and terminalizes the affected delivery stream. A successful replacement adjusts logical bytes exactly and preserves first-pending age and service position. A failed larger replacement leaves the old candidate intact until terminal cleanup; it never drops both or reports success.

For invalidation, pending `character_refresh_required` signals for one connection/player become one obligation independent of route generation and zone. Old-scope purge cannot remove it. During initial bootstrap it cannot cross the initial snapshot. The selected signal still causes the current Character Modal and Magic controller behavior, including the same-player private magic-summary reload that snapshot application does not replace. A later post-selection mutation can enqueue another signal. No producer uses an untyped raw refresh envelope.

For ordered delivery, FIFO order within the ordered lane is exact. Snapshots, lifecycle, correction, correlated results, control, terminal results, and unknown traffic are never replaced, expired, or silently reclaimed. If they cannot fit after ephemeral recovery, the connection is terminal.

For barriers, a post-cut candidate cannot be selected before its route snapshot. Same-key state newer than a pending lifecycle cannot be selected before every lower-revision lifecycle predecessor, whether the state or lifecycle was admitted first. Lifecycle admission purges state at or below its revision; state admission is covered by lifecycle at or above its revision. Unrelated state remains eligible. A failed snapshot/lifecycle write aborts the connection before any blocked state can be selected. Tests must include A302 admitted before A301 with the scheduler on a state slot and multiple pending lifecycle revisions.

For fair scheduling, continuously available ordered and latest-state work each receives service within the configured cycle. Ephemeral receives its configured opportunity while unexpired but has no delivery guarantee after TTL or pressure. Empty or blocked lanes do not create idle writer iterations. Weight addition is overflow-safe and a configuration whose total exceeds 64 is rejected before cycle allocation.

For local bounds, active, bootstrap, selected, assembling, and socket-write-in-progress work share exactly one entry/byte/age obligation budget. Ordered reserve is unavailable to nonordered candidates. Ephemeral cannot exceed its sublimits. Replacement, purge, expiry, transfer, selection, assembly, write completion/failure, seal, abort, unregistration, and shutdown release each reservation once and never produce negative totals. Dequeue/selection alone does not release.

For global bounds, logical counts never exceed configured totals after an admission returns and include in-flight writes until completion or cancellation. Shared projections multiply by recipient. Ephemeral global failure drops the cue. Protected global failure reclaims ephemeral from the oldest pressured connection, then terminalizes and cancels that connection’s active write if needed, releases its obligations, and retries. A client with only an in-flight obligation remains eligible for oldest-pressure selection. Healthy clients remain independent and no server map iteration decides the victim. The contract is explicitly a logical delivery-obligation ceiling, with at most one transient `MaxFrameBytes` final aggregate per in-flight writer plus bounded metadata outside that logical count; concurrent aggregate writers cannot exceed `GlobalMaxEntries`.

For age, latest replacement does not reset first-pending age. Ordered and latest protected work exceeding `MaxAge` terminalizes the connection. Ephemeral expires without causing a terminal close. Bootstrap time counts from original admission.

For snapshot transition, old-scope entity latest and ephemeral work is purged before the new snapshot barrier activates, while connection-private character refresh is excluded. Old ordered work remains ordered before the snapshot. New bootstrapped and active work cannot cross the snapshot. Stale route generations cannot transfer or activate.

For socket behavior, producers never wait for a slow socket. Exactly one writer owns every data write. Each final frame gets a fresh write deadline. `AbortDelivery` cancels the client-owned active write context. Failed writes and internal final-assembly failures are never retried. Abort clears all lanes and the in-flight obligation and requires a new game session.

For metrics, aggregate class and pressure fields match deterministic test values and contain no player, entity, route, or connection identifiers. Actual write bytes remain distinct from conservative logical outstanding-obligation bytes.

For scope, no spatial interest, visible set, command queue, command dedupe, automatic retry, database migration, persistence revision reuse, client protocol addition, in-place resync, or automatic reconnect is present.

The stage is not accepted if final monster frames are decoded and reparsed from complete queued frames; if one frame is emitted per moving monster without bounded reaggregation; if the assembler rather than selection decides which candidates are consumed; if lifecycle is inferred solely from `message.type`, Go type, monster state text, or admission order; if lifecycle always globally outranks unrelated state; if reverse-admitted state can cross lifecycle; if a hot key can reset its age forever; if conflicting equal revisions are silently accepted; if route purge can discard private refresh; if presentation contains authoritative fields; if global bytes count shared allocation only once or omit an in-flight write; if abort cannot cancel a blocked active write; if pressure resets a ring or reuses a connection; if a snapshot is considered applied at enqueue; or if Stage 3’s ledger is removed.


## Idempotence and Recovery

This plan adds no database migration and performs no destructive external operation. Tests use fake clocks, fake sockets, bounded in-memory worlds, and disposable browser scenes. Repeated runs must leave no listeners, writers, timers, goroutines, pending reservations, or global counts.

Projection preparation is pure after protocol values exist. If preparation fails before recipient admission, publish nothing from that dispatch and record/log the invariant. Do not partially fan out a monster batch. Existing authoritative projection builders should make such failure impossible in production.

Admission and replacement must be transactional. Secure a positive reservation delta before swapping the pending projection. If reservation fails, retain the previous candidate until normal terminal cleanup. Negative deltas release only after the new value is installed. Transfer between bootstrap, outbox, detached selection, assembly, and active write preserves the same reservation identity. Successful write, assembly/write failure, and terminal abort compete through the same release-once path.

If global pressure changes while selecting a victim, take a new aggregate snapshot and retry. Never hold global accounting locks while aborting another client or canceling its active write. If the requesting connection becomes terminal, stop retrying and return its terminal error. A candidate larger than a local/global maximum fails without sacrificing unrelated clients.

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
      -> strict per-dispatch type/wire/intent catalog
      -> immutable full frame or per-monster encoded projection
      -> per-recipient route scope and logical reservation
      -> ordered FIFO, latest-key table, or TTL ephemeral FIFO
      -> fair bounded selection with revision-derived snapshot/lifecycle barriers
      -> bounded final monster aggregation when needed
      -> sole writer retaining reservation through socket completion or cancellation
      -> unchanged browser application gate and revision ledger

Example replacement:

    movement group 101: A101, B101
    pending table:       A101, B101

    movement group 102: A102, B102
    pending table:       A102, B102

    selected wire frame:
      monster_state [A102, B102]

Example lifecycle eligibility:

    first admitted:
      latest table:  A movement revision 302
                     B movement revision 401

    then admitted:
      ordered FIFO:  A respawn revision 301

    retroactive dependency binding:
      latest table:  A movement revision 302 (depends on A301)
                     B movement revision 401 (eligible)

    possible fair writes:
      monster_state [B401]
      monster_state [A respawn 301]
      monster_state [A302]

The sequence is valid because B is unrelated. Even though A302 entered first, its greater revision makes A301 a lifecycle predecessor, so A302 cannot cross A301.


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

Exact names may follow repository style. Authoritative entity keys must distinguish route generation, zone where applicable, projection kind, and identifier. The character-summary key uses `Private: true`, player ID, and zero route/zone fields so it remains connection-private across transitions. Do not stringify keys in hot paths or metrics.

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

`Payload` is immutable after preparation. Full-frame delivery has exactly one projection. Ordinary monster latest delivery has one fragment projection per monster. Lifecycle monster delivery has one complete full-frame projection. Preparation validates the concrete message type, exact `Type` discriminator, explicit intent when required, and every optimized projection’s ID, zone, and revision before producing these forms.

Provide semantic preparation and assembly seams equivalent to:

    func prepareDelivery(
        message any,
        intent deliveryIntent,
        limits DeliveryConfig,
    ) (preparedDelivery, error)

    func assembleMonsterState(
        fragments [][]byte,
        maxEntries int,
        maxFrameBytes int,
    ) ([]byte, error)

The catalog owns classes; callers use named semantic intents/helpers, not numeric weights or raw classes. `assembleMonsterState` is pure and receives only the subset already bounded and detached by outbox selection. It does not report consumption or mutate pending state.

The outbox admission model is equivalent to:

    type deliveryCandidate struct {
        Class             deliveryClass
        Key               *deliveryKey
        Revision          world.EntityRevision
        Projection        preparedProjection
        FirstPendingAt    time.Time
        AdmissionSequence uint64
        ExpiresAt         time.Time
        RouteBarrier      uint64
        LifecycleBarriers []uint64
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

    func (o *outbox) selectMonsterBatchLocked(
        first deliveryKey,
    ) outboundSelection

    func (o *outbox) PurgeReplaceableOutside(
        scope deliveryScope,
    ) purgeResult

    func (o *outbox) ReclaimEphemeral(
        now time.Time,
        reclaimUnexpired bool,
    ) reclaimResult

`LifecycleBarriers` represents all unsatisfied lower-revision same-key lifecycle predecessor sequences; exact storage may use a compact set or per-key index but must remain within the per-client entry ceiling. `outboundSelection` contains either one complete frame or a detached, already-bounded list of monster fragments. It owns the selected reservations, carries enough class/batch metadata for metrics, and has no mutable outbox references. The writer assembles fragments outside the lock and completes or cancels the selection exactly once.

Provide a recognizable invariant error equivalent to:

    var ErrConflictingEntityRevision = errors.New(
        "equal entity revision has different projection",
    )

A conflicting equal revision is not an admission disposition. It fails the affected delivery stream and is separately observable.

Reservations are per recipient and release once, but not on dequeue:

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

Exact mutability may differ, but insertion, resize, transfer, selection, write completion, cancellation, and release must keep client and global totals exact under races. A reservation does not release when moving from bootstrap to active outbox or from the outbox into an in-flight selection. `Client` owns the current selection and a cancellable active-write context so terminal abort can cancel/release the obligation even while socket I/O is blocked; writer cleanup then becomes a release-once no-op.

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

Default values are 16 entries, `MaxFrameBytes`, 64 entries, 256 KiB, 750 milliseconds, 64 candidates, 2, 2, 1, 8,192 entries, and 64 MiB respectively. `DeliveryConfig` retains current outbox and writer limits. Scheduler construction uses checked addition and rejects a total weight above the hard maximum cycle length of 64.

Add a typed protocol message equivalent to:

    type CharacterRefreshRequiredMessage struct {
        Type string `json:"type"`
    }

    func BuildCharacterRefreshRequiredMessage() CharacterRefreshRequiredMessage

No client type change is required because `client/src/shared/types.ts` already defines the payload-free message.

The final implementation must keep these existing public behaviors and ownership boundaries:

- `Server.EnqueueJSON`, `BroadcastJSON`, `EnqueueJSONToPlayer`, and zone broadcast helpers remain nonblocking with respect to socket I/O.
- `runClientWriter` remains the sole socket data writer and never retries.
- `Client` owns writer cancellation and logical reservation ownership until each write succeeds, fails, or is terminally canceled.
- `world_snapshot` remains complete and enters the application gate before later frames.
- `EntityRevisionLedger` remains the browser authority for per-kind/per-ID stale rejection.
- `AbortDelivery`, route invalidation, and terminal page recovery destroy the disposable session.


## Revision Note

2026-07-29: Created the initial Stage 4 ExecPlan after reconciling the repository roadmap, completed delivery stages, current implementation, and the user’s design decisions. The plan deliberately changes ordinary monster encoding granularity, retains the wire protocol, defines causal eligibility rather than global lifecycle priority, and adds exact local/global logical pressure handling because those were the central ambiguities resolved during planning.

2026-07-29: Clarified the snapshot-barrier transfer race and configurable scheduler construction during final review. The sole writer may complete the snapshot before bootstrap candidates finish transferring, so the connection must retain a short-lived satisfied-barrier record through transfer and activation; otherwise correct post-cut candidates could remain blocked forever. The default 2:2:1 weights now have a deterministic cycle-construction rule rather than an implied hard-coded sequence.

2026-07-29: Incorporated six findings from an independent plan review. Lifecycle dependencies now bind by key and revision in both admission directions, including multiple predecessors. Character refresh is connection-private and excluded from route purge because snapshots do not replace the same-player magic-summary reload. Logical reservations now cover detached and socket-write-in-progress obligations, with client-owned cancellation and an explicit distinction from exact heap memory. Optimized catalog entries require concrete-type, wire-type, and intent agreement plus semantic field validation. Monster subset selection now owns retention while the assembler remains pure. Scheduler weight sums are overflow-checked and capped at 64, and conflicting equal revisions are terminal invariants rather than silently covered.

2026-07-29: Completed Milestone 1 additively. Introduced the typed private refresh message, catalog and projection contracts, strict optimized-message validation, ordinary monster fragmentation, bounded pure assembly, and semantic configuration validation. Preserved compatibility for pre-Stage-4 `DeliveryConfig` literals by deriving semantic defaults only when the entire semantic section is zero; this keeps focused small-limit transport tests meaningful without weakening validation of partially specified semantic configurations.

2026-07-29: Completed Milestone 2 behind the existing outbox boundary. The fixed ring is now specifically the ordered lane, while bounded latest and ephemeral stores share its wake-up, terminal state, age checks, and client budget. The writer consumes detached semantic selections, assembles monster fragments outside the lock, and releases reservations only after write completion or failure. This preserves the Stage 1 public/test surface while enabling production semantic migration in Milestone 3.

2026-07-29: Reconciled Milestone 2 before production activation. Added explicit client ownership of detached/in-flight selections, immediate release and active-write cancellation on terminal abort, incremental oldest-first local ephemeral reclamation for protected admission, and deterministic coverage for the barrier, batching, scheduling, pressure, and release-once cases that were named by the plan but not explicit in the first focused suite.

2026-07-29: Completed Milestone 3 by moving every production publisher and the Stage 2 bootstrap route onto strict semantic candidates. Ordinary monster state now coalesces per entity and reaggregates for the unchanged wire format, only lair respawn uses the ordered monster lifecycle intent, character refresh is a typed private invalidation, and presentation uses TTL delivery. Snapshot transfer preserves semantic reservations and age, purges only old-scope replaceable/cosmetic work, and handles the race where the snapshot writer completes before activation finalization. Added server integration and browser convergence coverage, and updated older integration assertions to respect fair scheduling across classes while retaining exact ordered-lane FIFO.

2026-07-29: Completed Milestone 4 with atomic bounded global logical reservations, per-client obligation registries, deterministic oldest-pressure recovery, active-write cancellation, and aggregate semantic metrics. Global exhaustion is now distinct from local exhaustion so admission can unwind the outbox lock, reclaim all stored ephemeral work from the selected oldest connection, retry, and terminalize only if pressure remains. Added deterministic fan-out, concurrency, 10,000-update, sustained-scheduling, tie-break, reclaim, in-flight victim, metrics, full-suite, and race evidence.

2026-07-29: Completed Milestone 5 and Stage 4. Audited every production publisher and catalog boundary, removed the unused encoded-frame server path, retained only the ordered `TryEnqueue` test adapter, updated the README plus architecture, decisions, development, and productionization documentation, and recorded the implemented defaults and limitations. Final formatting, vet, 383-test normal/race Go suites, 122-test client suite, and production client build all pass.
