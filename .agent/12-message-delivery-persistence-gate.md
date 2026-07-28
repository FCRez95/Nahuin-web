# Message Delivery Persistence Gate

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

This document follows `.agent/PLANS.MD`. It describes only the Persistence Gate, called Gate P in `nahuin-message-delivery-roadmap.html`. It deliberately does not implement Stage 2 terminal session restart, Stage 3 authoritative entity revisions, Stage 4 connection-local semantic outboxes, Stage 5 quadrant-based spatial interest management, or Stage 6 bounded commands and session-scoped idempotency within one live connection.


## Purpose / Big Picture

After this work, every accepted mutation of a player field that the server promises to preserve will advance a monotonic persistence revision while the world lock is held. A coordinator will periodically persist dirty players without allowing more than one save per player or more than a configured number of saves globally. If several revisions accumulate while a save is running or waiting for capacity, only the newest complete snapshot needs to be written. A late database request will not be able to overwrite a newer snapshot because the database will compare the incoming revision, expected persisted revision, persistence lineage, and canonical snapshot digest with the stored values in the same short transaction that applies the snapshot.

This gate changes the observable behavior of leaving the game. `save_and_leave_world` will acknowledge success only after the final required revision is durable. An unexpected disconnect will submit a frozen final snapshot instead of silently discarding accepted progress. Graceful process shutdown will stop new mutations, collect final snapshots, wait for session teardown to finish submitting them, and then drain or explicitly report every remaining dirty player. A character whose final save is unresolved will remain reserved in the current server process, so a new connection cannot load an older database snapshot and begin a conflicting session.

The implementation remains compatible with the current single-authoritative-game-server deployment. It does not claim to provide ownership leases or split-brain protection across multiple game-server processes. The database revision check prevents stale writes, but a future multi-server topology will still need explicit distributed character ownership.

A successful manual demonstration is: connect an authenticated character, make a durable change, observe that the persistence metrics show a dirty player, wait no more than the configured autosave interval plus one save attempt, and observe that the player becomes clean and the database revision advances. Make another change, disconnect the socket without sending `save_and_leave_world`, return to character selection, start a fresh login after the final save completes, and observe the new state. Finally, delay one save, allow a newer revision to commit first, release the delayed save, and observe that the database retains the newer data.


## Progress

- [x] (2026-07-27 21:33Z) Read `.agent/PLANS.MD`, the completed Stage 1 ExecPlan, the Gate P roadmap, the current world/combat mutation paths, transport lifecycle, persistence adapter, SQL migrations, and related tests.
- [x] (2026-07-27 21:33Z) Recorded the design decisions made during the Persistence Gate discussion, including mutation-time revisions, derived dirty state, per-player coalescing, global save capacity, autosave cadence, ready ordering, database compare-and-set behavior, and the temporary fresh-entry persistence barrier.
- [x] (2026-07-27 21:33Z) Captured a focused test baseline: `internal/world`, `internal/persistence`, `internal/transport`, and `internal/questflow` pass; `internal/combat` retains four pre-existing action-six lesson failures described below.
- [x] (2026-07-27 21:33Z) Created this implementation-ready ExecPlan without changing production code.
- [x] (2026-07-27 22:13Z) Revised the plan after architecture review to make lifecycle ownership, crash-boundary write identity, entry activation, polling, deadlines, incremental compatibility, RPC results, authentication, configuration, and documentation scope explicit.
- [x] (2026-07-27 22:32Z) Closed the second-review gaps: online conflict quarantine, typed leave-race resolution, detachable dirty age, clean-save fast paths, durable timestamp hashing, globally unique ticket generations, atomic shutdown removal, and explicit detection-only terminal-conflict operations.
- [x] (2026-07-27 23:01Z) Implemented Milestone 1: added world-owned current/persisted revisions and dirty age, immutable deep snapshots, atomic remove/restore, acknowledgement watermarks, status summaries, overflow failure, and revision advancement across world and combat durable mutation paths. `internal/world` passes; `internal/combat` retains only the four documented baseline failures.
- [x] (2026-07-27 23:48Z) Implemented Milestone 2: added the revision/lineage/digest migration and result-bearing RPC, canonical complete-payload hashing, bounded response validation, inspectable HTTP failures, and a three-attempt start/end load fence. The migration applies from a clean local reset and pgTAP covers both crash-overlap orderings.
- [x] (2026-07-27 23:48Z) Implemented Milestone 3: added strict environment-backed configuration, explicit lifecycle states and globally unique tickets, a due-time heap, global/per-player save bounds, retries with jitter, final-snapshot ownership, typed leave results, conflict quarantine, terminal reservations, and fixed-cardinality metrics. Controlled-store tests cover capacity, retry release, clean leave, restoration, and online conflicts.
- [x] (2026-07-27 23:48Z) Implemented Milestone 4: authenticated entry now authorizes before claim and reserves before world visibility; autosave, explicit leave, abrupt disconnect, online conflict, and shutdown all use the coordinator. The direct production saver seam was removed and transport integration tests now require disconnect persistence.
- [x] (2026-07-28 00:20Z) Implemented Milestone 5: added mutation and session admission barriers, atomic shutdown snapshot transfer, writer-owned graceful closes, coordinator sealing and bounded drain reporting, fixed-cardinality metrics, and the planned documentation updates. Go vet, the focused race suites, 122 pgTAP assertions, 66 client tests, and the client production build pass. The full Go suite retains only the four exact pre-existing combat lesson failures.
- [x] (2026-07-28) Post-completion supersession: commit `5d3a876` fixed the four historical combat action-six test cases without weakening them. The current repository-wide `go test ./...` passes every package. The roadmap now defines terminal connection failure as a complete return to character selection followed by a fresh login.


## Surprises & Discoveries

The current runtime player is not mutated exclusively through methods in `server/internal/world`. Combat code obtains the world state lock through the exported `Lock` and `Unlock` methods and mutates player fields directly. Persistence revision advancement therefore cannot be added only to the obvious world methods. Combat mutations must advance the same revision in the same lock critical section, or an autosave can observe new durable data paired with an old revision.

An independently writable `dirty bool` would introduce a lost-dirty race. If revision 10 is saving while revision 11 is produced, clearing a boolean when revision 10 completes could incorrectly mark revision 11 clean. Dirty state must instead be the comparison `currentRevision > persistedRevision`. A save acknowledgement advances only `persistedRevision`, never `currentRevision`.

The current unexpected-disconnect defer unregisters the client before it removes the player. `UnregisterClient` clears the client’s player identifier, access token, and persistence-authorized flag. The revised flow must capture the authenticated persistence identity before clearing it, and it must continue to exclude the development-only HTTP player from database writes.

`SupabaseCharacterLoader` currently builds one runtime player from multiple HTTP reads. Once autosaves occur while a player is online, those reads can straddle a committed save and combine parent and child data from different revisions. Gate P needs either a single snapshot RPC or a bounded start/end revision fence. This plan chooses the smaller revision-fence change and requires the entire load to restart if the character revision changes during the read.

The current shutdown path waits for Stage 1 socket writers, not for WebSocket handler defers. A handler can therefore still submit an unexpected-disconnect snapshot after the writer wait reports completion. The server needs explicit session-lifecycle accounting, and coordinator sealing must occur only after no session can submit another final snapshot.

The process signal context is cancelled at the start of shutdown. Persistence attempts needed during graceful drain cannot inherit that context as their lifetime context. The coordinator needs a separately owned lifecycle context and per-attempt deadlines.

A monotonic integer alone is not a unique snapshot identity across a process crash. An old process can have revision 11 in the database while revision 12 is still executing; a replacement process can load 11 and independently produce a different revision 12. An equality-only idempotency rule could then acknowledge the replacement snapshot without writing it. Coalescing can also leave an old process with a higher in-flight revision than the replacement process. Gate P therefore needs a per-runtime persistence lineage, the revision the writer expected to be stored, and a canonical digest in addition to the mutation revision. This is internal write-lineage fencing, not client-visible connection or replication identity and not a distributed lease.

The current WebSocket loop reads and handles one message synchronously with `context.Background()`. While it is blocked waiting for save-and-leave, it cannot promptly discover a peer close by reading the next frame. Gate P can add a bounded lifecycle deadline and idempotent frozen-to-detached transition when cancellation or write failure is observable. Prompt concurrent peer-close observation requires the separate reader and serial executor planned for Stage 6.

The full local Supabase stack did not become healthy because auxiliary analytics, vector, realtime, storage, metadata, and Studio containers failed their health checks. The database-only service started successfully; a clean `supabase db reset` applied every migration including Gate P, and `supabase test db` passed all 122 assertions. This is a local auxiliary-container issue rather than a schema failure, but it prevented the optional authenticated live WebSocket exercise.

A lineage or digest conflict can be returned by an ordinary online autosave, not only by leave or disconnect. Retrying the same lineage and expected base cannot resolve that conflict. Continuing to accept mutations would knowingly create non-durable progress, so Gate P must atomically remove the player from the world, retain the newest snapshot, notify and close the session, and hold the character in a terminal reservation.

A context deadline and database acknowledgement can become ready simultaneously. A plain `error` return cannot tell transport whether a leave completed, was detached, remains restorable, or refers to a stale generation. The coordinator must serialize the outcome, retain a short-lived completion tombstone until transport resolves the leave ticket, and return a typed transition result.

Implementation exposed a second restore race: returning `restored` before transport reinserted the player left a gap in which the shared in-flight attempt could conflict, fail to find the player during quarantine, and then allow transport to install it behind a terminal reservation. `ResolveLeave(restore)` therefore performs the exact world reattachment while its generation transition is serialized and returns `restored` only after the player is resident. A concurrent completion then either acknowledges that restored player or quarantines it; it cannot run in the gap.

The versioned RPC's zero-valued expected revision is semantically significant. Encoding its fencing fields with `omitempty` silently removed `p_expected_persistence_revision: 0` on the first save, even though ordinary Go-level validation passed. The request contract now always emits the revision, expected revision, lineage, and digest, and a wire-level test asserts the revision-zero shape.

The initial sandboxed transport test could not open an `httptest` listener. The exact same package passed with local-listener permission:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport
    ok  	nahuin/server/internal/transport	1.177s

The focused baseline command retained four known failures in `server/internal/combat`:

    TestEveryWeaponLessonCanReachCompletionThroughCombatFacts/axe/action-six
    TestEveryWeaponLessonCanReachCompletionThroughCombatFacts/sword/action-six
    TestEveryWeaponLessonCanReachCompletionThroughCombatFacts/club/action-six
    TestEveryWeaponLessonCanReachCompletionThroughCombatFacts/distance/action-six

These failures predated Gate P and were called out when comparing its validation results rather than hidden by broadening skips or weakening assertions. Commit `5d3a876` later corrected the combat test setup, and the current repository-wide suite passes.


## Decision Log

Decision: advance the persistence revision once for each successful atomic durable mutation, not for each save attempt. Several durable fields changed by one accepted operation count as one mutation and advance once. Rejected operations, true no-ops, and transient-only changes do not advance it. Retries of one immutable snapshot reuse its captured revision.

Rationale: mutation-time revisions identify the ordering of states. Save-attempt revisions would let retry timing define state order and could make identical data appear newer than a later mutation.

Date/Author: 2026-07-27, project discussion.

Decision: use signed 64-bit revisions in Go and PostgreSQL: `int64` and `bigint`. Start existing persisted characters at zero, never reset a revision, reject negative database input, and fail closed instead of wrapping if a runtime revision reaches `math.MaxInt64`.

Rationale: at one million durable mutations per second, a signed 64-bit counter lasts hundreds of thousands of years. Resetting is both unnecessary and unsafe because it would make new snapshots compare older than historical ones.

Date/Author: 2026-07-27, project discussion.

Decision: keep `currentRevision`, `persistedRevision`, and `dirtySince` as internal world-owned metadata and derive dirty state as `currentRevision > persistedRevision`. Do not maintain an independently clearable dirty flag. Set `dirtySince` only on a clean-to-dirty transition, retain it while an older acknowledgement leaves the player dirty, and clear it only when the persisted watermark catches the current revision.

Rationale: an acknowledgement for an older in-flight snapshot can advance the persisted watermark without clearing a newer mutation.

Date/Author: 2026-07-27, project discussion.

Decision: the world lock protects durable player fields and persistence metadata together. A snapshot copies both the full durable state and its revision under that lock. Database I/O, queue waits, retry delays, and waiter notification never occur while the world lock is held.

Rationale: a revision is useful only if it identifies exactly the snapshot captured with it.

Date/Author: 2026-07-27, project discussion.

Decision: all save triggers use one coordinator. The coordinator owns one in-flight immutable snapshot, at most one newest pending snapshot, waiter state, retry state, and scheduling metadata per player. It enforces one in-flight save per player and a configurable global concurrency cap whose default is four.

Rationale: separate autosave, disconnect, and explicit-leave implementations would recreate stale-write and overload races at their boundaries.

Date/Author: 2026-07-27, project discussion.

Decision: model coordinator ownership as explicit compare-and-transition states: `entry_reserved`, `online`, `online_conflicted`, `leave_frozen`, `detached`, `shutdown_owned`, `terminal_reserved`, and `completed`. Every record receives a nonzero generation from one coordinator-global monotonic `uint64` counter. Generations are never reused during the process lifetime, even after record reclamation; overflow fails new entry reservation closed. Transport retains an opaque ticket containing that generation so a stale leave or disconnect callback cannot transition a newer session. A record is reclaimed only after its required revision is covered and it has no in-flight request, pending snapshot, retry, waiter, or unresolved leave-result tombstone, or when an entry reservation is aborted before world visibility.

Rationale: the world, session handler, shutdown path, and coordinator must never each believe another component owns the only final snapshot. This internal generation is persistence lifecycle fencing only. It is never sent to the client and is not used to order replicated entity state, identify visibility cycles, or preserve state across a terminated connection.

Date/Author: 2026-07-27, architecture review.

Decision: an online permanent validation, lineage, or digest conflict fails closed. The coordinator transitions `online -> online_conflicted`, stops polling and dispatch for that generation, invokes an idempotent conflict-quarantine handler outside coordinator locks, and uses the world’s atomic remove-and-snapshot operation. The resulting newest snapshot becomes `terminal_reserved`. Transport attempts one non-sensitive `persistence_conflict` lifecycle message, requests a writer-owned internal-error close regardless of enqueue success, broadcasts departure, and releases the active binding. Re-entry remains blocked by the terminal reservation.

Rationale: the conflict cannot be repaired by retrying the same lineage or expected base. Atomic removal ensures a concurrent mutation is either included in the terminal snapshot or observes that the player is gone; continued online play would knowingly be non-durable.

Date/Author: 2026-07-27, second architecture review.

Decision: autosave is a throttle with a default period of 30 seconds per continuously dirty player, not a trailing debounce. The coordinator uses periodic per-player polling, not mutation notifications. Every active record has a deterministic staggered phase. At each due time the coordinator asks the world for persistence status and captures a snapshot only when dirty and worker capacity is available. A player that moves continuously must still be saved about every period.

Rationale: debounce can postpone persistence forever under continuous activity, while synchronized fixed ticks create avoidable database bursts. Polling keeps persistence scheduling out of every world and combat mutation path; the world-owned revision remains the source of truth if a scheduler wakeup is delayed.

Date/Author: 2026-07-27, project discussion.

Decision: ready players are ordered by earliest `dueAt`; ties use a stable monotonic queue sequence. Each player has no more than one ready-queue entry. There is no causal ordering requirement across different players.

Rationale: per-player revision order is the correctness boundary. Earliest-ready ordering is predictable and prevents arbitrary starvation without pretending unrelated player saves need a global state order.

Date/Author: 2026-07-27, project discussion.

Decision: while an online player is waiting for a worker slot, capture the newest world snapshot only when the slot opens. While a player is frozen for leave or disconnect, retain its final immutable snapshot in the coordinator. A newer pending revision supersedes intermediate pending revisions, while all waiters whose required revision is covered remain attached.

Rationale: late capture coalesces ongoing online mutations without retaining redundant copies. A detached player no longer exists in the world, so its final state must be retained until the database accepts it or the server explicitly reports failure.

Date/Author: 2026-07-27, project discussion.

Decision: a transient failure re-enters the ready queue at `nextEligibleAt`, releases its worker slot, and uses bounded exponential backoff with jitter. If a newer pending revision exists, the next attempt may write that newer snapshot; otherwise it retries the same immutable revision. The default attempt timeout is five seconds.

Rationale: a failed player must not monopolize global capacity, and retrying obsolete intermediate states adds load without increasing durability.

Date/Author: 2026-07-27, project discussion.

Decision: each runtime activation receives a random persistence lineage UUID. Each save carries that lineage, the immutable snapshot revision, the coordinator’s expected persisted revision, and a lowercase hexadecimal SHA-256 digest of a canonical complete persistence payload. The lineage is internal database-write metadata, not a client session ID, distributed lease, or authority claim.

Rationale: after a process crash, a delayed request and a replacement process can independently produce the same revision or different revisions from the same loaded base. Revision comparison alone cannot distinguish those branches.

Date/Author: 2026-07-27, architecture review.

Decision: add `characters.persistence_revision bigint not null default 0`, `persistence_lineage_id uuid`, and `persistence_snapshot_digest text`. The digest is null only for the migrated revision-zero baseline and otherwise must contain exactly 64 lowercase hexadecimal characters. The save RPC validates inputs before acquiring a row lock and locks the character row with `SELECT ... FOR UPDATE`. Its compare-and-set rules are:

An equal incoming revision is covered only when the canonical digest equals the stored digest; equal revision with different data is an explicit conflict. A lower incoming revision is covered only when the stored lineage equals the incoming lineage; a lower revision from another lineage is an explicit conflict. A greater incoming revision applies only when the stored revision equals the writer’s expected revision or the stored lineage equals the incoming lineage; otherwise it is an explicit conflict. An applied write stores the incoming revision, lineage, digest, and complete snapshot in one transaction.

Rationale: this permits idempotent retries and same-lineage coalescing while ensuring that whichever crash-overlapping lineage loses the database race receives a visible conflict instead of false durability acknowledgement. It is deliberately fail-closed; Gate P does not attempt to merge divergent complete snapshots.

Date/Author: 2026-07-27, project discussion amended by architecture review.

Decision: use a configurable save-and-leave lifecycle deadline with a default of 25 seconds. It is distinct from the five-second per-attempt timeout and from the coordinator lifecycle context. Cancelling one session waiter never cancels a shared store attempt. `WaitLeave` and the subsequent compare-and-transition return typed outcomes rather than only `error`. If timeout and acknowledgement race, the coordinator lock chooses exactly one state. A cancelled waiter leaves a bounded result tombstone until transport resolves whether to restore or detach; covered completion cannot be mistaken for stale-ticket failure.

Rationale: four five-second attempts plus the default three bounded retry delays require less than 23 seconds at maximum configured jitter, so 25 seconds permits the default bounded series while still bounding a live command. The current synchronous reader cannot promise immediate peer-close detection while blocked; Stage 6’s reader/executor split will improve that later.

Date/Author: 2026-07-27, architecture review.

Decision: the coordinator performs the exact world reattachment inside the serialized `ResolveLeave(restore)` transition. This is the one intentional coordinator-to-world lock ordering edge. World and combat mutations never call the coordinator while holding the world lock, and the coordinator performs no database, queue, retry, or socket work while either lock is held.

Rationale: splitting the state transition from reattachment creates an ownership gap in which a concurrent attempt completion can terminalize the record before transport restores the player. Serializing both actions makes `restored` an ownership guarantee rather than an instruction for a later best-effort action.

Date/Author: 2026-07-28, implementation.

Decision: Gate P introduces a minimal in-process persistence barrier. A character remains reserved while a detached final revision is unresolved. A new entry for that character first proves authorization and then receives a temporary persistence-pending/unavailable failure instead of loading an older database state. Stage 2 will surface terminal disconnection, return the player to character selection, and let a fresh login receive a stable typed persistence-pending refusal if it arrives before the final save completes. No socket, outbox, `GameClient`, pending operation, or client replication state crosses that boundary.

Rationale: without this barrier, a final revision 10 can still be saving while a new session loads revision 9 and begins a conflicting history.

Date/Author: 2026-07-27, project discussion.

Decision: authenticated entry follows `authorize → claim the in-process character binding → resolve the persistence barrier → revision-fenced load and validation → reserve coordinator baseline → add to world → activate coordinator record → mark the client persistence-authorized`. Every failure unwinds only the same generation in reverse order.

Rationale: authorization before claim or reservation response avoids revealing another player’s active or persistence-pending status. Reserving the loaded baseline before world visibility prevents the 100 ms game loop from creating a mutation that the coordinator mistakes for initial clean state.

Date/Author: 2026-07-27, architecture review.

Decision: production persistent mode requires the Supabase URL, anonymous key, and service-role key together. If none is configured, the server runs in development-only mode and authenticated entry is unavailable. Any partial server-side combination fails startup. Preserve existing local URL and anonymous-key fallback names, but never accept a `VITE_` service-role secret.

Rationale: Gate P cannot safely allow authenticated gameplay to enter a world when loading/authorization works but durable saving does not.

Date/Author: 2026-07-27, architecture review.

Decision: expose persistence metrics at a separate GET-only `/debug/persistence-metrics` endpoint. Reuse Stage 1 naming and fixed-cardinality conventions, but do not reuse its WebSocket outbox implementation or combine the metric objects. Never include player identifiers or per-player labels.

Rationale: persistence pressure and transport pressure are related operational signals but have distinct capacities and failure modes.

Date/Author: 2026-07-27, project discussion.

Decision: keep the current database save as a complete runtime-character projection rather than changing to per-field patches. Coalescing and the global concurrency cap control request volume.

Rationale: complete snapshots preserve one understandable transaction boundary and make stale suppression independent of which fields changed.

Date/Author: 2026-07-27, project discussion.

Decision: use a start/end persistence-revision fence for the existing multi-request character loader. Load the first character row including its revision, load all child collections, re-read the revision, and accept the assembled player only when both revisions match. Retry the whole read a bounded number of times before returning a retryable “character changed while loading” error.

Rationale: this closes the mixed-revision read problem without introducing a second large SQL RPC into Gate P. A future database-side load-snapshot RPC remains compatible with the runtime design.

Date/Author: 2026-07-27, plan author.


## Outcomes & Retrospective

Gate P is implemented. Durable world and combat mutations now advance a world-lock-protected `int64` revision; dirty state is derived from current and persisted watermarks; and snapshots are immutable deep copies carrying revision and dirty-age metadata. Autosave, explicit leave, disconnect, online-conflict quarantine, and shutdown all flow through one bounded per-player coordinator. The default runtime policy is a 30-second staggered autosave throttle, four global save slots, one active save per player, four bounded attempts, a five-second attempt deadline, and a 25-second live leave deadline.

Controlled-store tests observed no more than the configured global capacity and never more than one active call for a player. They also prove that a mutation arriving during an online save schedules the newest revision immediately, retry delay releases capacity, final snapshots remain owned through leave and shutdown, stale ticket generations cannot reclaim newer records, and a permanent online conflict removes the player and retains a terminal reservation. Transport tests prove entry-barrier ordering, atomic shutdown transfer, mutation admission closure, session cancellation, failed-transfer restoration, and the identifier-free GET-only metrics surface.

The database migration and 39 new Gate P assertions prove both crash-overlap orderings, same-snapshot idempotency, stale same-lineage coverage, equal-revision divergent-digest conflict detection, obsolete-base lineage conflict, service-role execution, complete child persistence, and transaction rollback. Across all four database test files, 122 assertions pass after a clean reset. The Go persistence, world, and transport packages pass under the race detector; Go vet passes; and the client retains its existing wire protocol with 66 tests and a successful production build.

The design changed in one important implementation detail: live-leave restoration is executed by the coordinator as part of the serialized transition rather than returned to transport as a later action. This closes a completion-versus-restore ownership race. The initial database request also required an explicit wire-level rule that zero-valued fencing fields are never omitted.

At Gate P completion, the full Go suite had no new failures and still reported the four pre-existing `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` action-six failures for axe, sword, club, and distance lessons. Commit `5d3a876` subsequently fixed those test cases; the current repository-wide `go test ./...` passes every package. The optional authenticated live exercise was not run because the local Supabase auxiliary services did not become healthy; database-only reset and pgTAP validation succeeded, so this remains recorded as an environment limitation rather than hidden as validation success. Stage 2 and later roadmap work, durable terminal-snapshot recovery tooling, multi-process leases, and Stage 6's reader/executor split remain deliberately out of scope.


## Context and Orientation

The repository has a Go game server under `server`, a browser client under `client`, and Supabase schema migrations and pgTAP tests under `supabase`. Gate P is a server and database feature. It must preserve the Stage 1 transport isolation already implemented in `.agent/11-message-delivery-stage1-transport-isolation.md`: only a client writer goroutine writes to a WebSocket, outbound delivery remains bounded, and transport shutdown still uses writer-owned close control. Persistence work must not write directly to sockets or hold the world lock while waiting for a socket writer.

In this plan, a “durable field” is part of the runtime character projection that the server saves and expects to survive a disconnect and load into a later fresh login. Today that includes zone, position, hit points, mana, character level and experience, skills, equipment, inventory, coins, learned magic and specialization points, the running-distance remainder, and quest state. It does not include attack timestamps, spell cooldown timestamps, selected target, prepared spell, or active timed effects. If the save projection changes during implementation, update this definition, the mutation audit, and tests in the same commit.

A “current revision” identifies the newest accepted durable runtime state. A “persisted revision” is the highest revision acknowledged by the database for the currently resident player. A player is “dirty” exactly when current is greater than persisted. `dirtySince` records when that comparison first became true. A “required revision” is the minimum revision a lifecycle waiter, such as `save_and_leave_world`, needs the database to cover before it may report success. A “persistence lineage” is a random UUID identifying one activated runtime lineage for database conflict detection; it is not client-visible connection or replication identity and is not a lease. A “snapshot digest” is the SHA-256 identity of the canonical complete persistence payload. A “final snapshot” is the immutable deep copy captured while removing or freezing a player for explicit leave, disconnect, or shutdown. “Coalescing” means replacing an unsent older pending snapshot with a newer complete snapshot for the same player while retaining the promises made to waiters.

`server/internal/world/state.go` owns the shared state mutex. `server/internal/world/state_players.go` defines `RuntimePlayer`, copies it, adds or removes players, and exposes player snapshots. World action files mutate most player data. `server/internal/combat` also mutates players while it owns the same state lock. Because persistence metadata belongs to the player lifecycle but must not be sent in the game protocol, it should remain unexported or be carried in a purpose-specific internal snapshot type rather than added to public JSON payloads.

`server/internal/transport/websocket_handlers.go` currently handles authenticated entry, gameplay messages, `save_and_leave_world`, and unexpected-disconnect cleanup. Explicit leave removes the player and directly calls `persistRuntimePlayerSnapshot`; on error it reattaches the snapshot. Unexpected disconnect removes and broadcasts but intentionally does not save. `server/internal/transport/server.go` defines the current `CharacterSaver`, tracks clients and character bindings, and clears persistence authorization during unregister. These direct-save and no-save paths must be replaced by coordinator transitions. The client must retain its opaque persistence ticket so cleanup can prove it is acting on the current record generation.

`server/internal/transport/client_delivery.go` implements the Stage 1 writer lifecycle. `ShutdownClients` requests writer-owned going-away closes and waits for writers. It does not prove that all WebSocket handler defers have completed. Gate P therefore needs a separate session-lifecycle wait and an admission gate for new inbound mutations during process shutdown.

The game process entry point is under `server/cmd/game-server`. It constructs the world, Supabase loader/authorizer/saver, HTTP and WebSocket server, and shutdown flow. The save coordinator should be constructed there with an independent lifecycle context. On signal, the game loop must stop, new gameplay mutations must be rejected, final snapshots must be submitted, handlers and writers must be allowed to finish, and only then may the coordinator be sealed against new work and drained.

`server/internal/persistence/supabase_characters.go` defines the character row, the loader, the complete save payload, and `SupabaseRuntimeCharacterSaver`. The current saver returns only `error`, and the HTTP RPC helper requests `Prefer: return=minimal` and discards the response body. Gate P adds a versioned result-bearing store alongside that legacy method, then removes the legacy path only after transport is coordinated. The final store learns the resulting revision, whether the snapshot applied, whether it covered the request, and any lineage or digest conflict. It also classifies response failures into retryable and permanent categories.

The latest complete save function is assembled by `supabase/migrations/20260722130000_save_and_leave_quest_journal.sql` and then replaced by `supabase/migrations/20260725020000_rookguard_merchant_coins.sql` to include coins. The new Gate P migration should supersede that exact function signature rather than mutate historical migrations. Existing pgTAP tests that assert the live function signature must be updated alongside a focused Gate P test. The SQL function is service-role-only and checks character existence and snapshot validity; it does not authenticate player ownership. Ownership is established in transport by token-backed authorization, the in-process character claim, and the current coordinator generation.

The browser protocol does not need a new persistence revision field. Existing error delivery conventions can represent temporary persistence-pending/unavailable entry failures and explicit save failures. Do not expose the revision as a client-authoritative value in this gate.


## Plan of Work

### Milestone 1: World-owned revisions and a complete durable-mutation audit

Start by putting the persistence truth next to the state it describes. Add unexported `persistenceRevision int64`, `persistedRevision int64`, and `persistenceDirtySince time.Time` metadata to `world.RuntimePlayer`, or an equally encapsulated world-owned structure keyed by player ID. Ensure ordinary protocol serialization cannot expose it. Initialize both revision values from the database revision and leave dirty-since empty when an authenticated player is loaded. Development-only and newly constructed players may initialize at zero. Reattaching an exact final snapshot after a failed explicit leave must preserve all metadata.

Add a world-level immutable snapshot type, for example:

    type PlayerPersistenceSnapshot struct {
        Player            RuntimePlayer
        Revision          int64
        PersistedRevision int64
        DirtySince        time.Time
    }

The `Player` inside it must be a deep copy. Reuse and extend `copyRuntimePlayer` so maps and slices such as skills, quests, inventory, magic, equipment-backed collections, and any future reference-bearing durable fields cannot change after capture. `PersistedRevision` and `DirtySince` are immutable coordinator metadata captured under the same world lock; they are not database payload fields. `DirtySince` is zero for a clean snapshot. Do not copy transient persistence metadata into the database payload.

Provide narrow world APIs for initializing a loaded baseline, reporting logical dirty state, capturing a current snapshot, acknowledging a persisted revision, and atomically removing a player with a final snapshot. The exact names may follow repository conventions, but their semantics must be explicit. An acknowledgement for revision `r` sets the resident player’s persisted watermark to `max(existingPersistedRevision, min(r, currentRevision))`; it never lowers a watermark and never advances beyond a revision the world has produced. If the player has already been detached, coordinator state owns the final acknowledgement instead.

When the overflow-checked mutation helper changes a clean player to dirty, set dirty-since from an injected or supplied clock exactly once. Further mutations retain the original time. An acknowledgement clears dirty-since only when it makes the player clean. Expose a bounded aggregate status read so metrics can count resident dirty players and find their oldest dirty time without persistence notifications.

Introduce one overflow-checked helper that advances the current revision. Call it exactly once at the end of a successful atomic durable mutation while the state lock is still held. If advancing would overflow `int64`, return a server error and do not commit the mutation. Where current code mutates before it can discover overflow, preflight the increment before changing durable fields or stage the mutation so it can be committed only after the check succeeds. Tests must exercise this fail-closed behavior.

Combat currently owns the state lock externally. Until a future world encapsulation refactor, expose only the minimum clearly named `...Locked` helper needed by combat, document that the caller must hold the world write lock, and keep it in an internal Go package boundary. Do not advance the revision after unlocking. That would allow a concurrent snapshot to pair the changed data with the old revision.

Audit these world success paths and mark only actual durable change:

`State.MovePlayerToZone` changes zone and position. `State.UpdatePlayerPosition` can change position, running-distance remainder, skill or character experience, and quest facts. A truly identical accepted position with no other durable effect does not advance. `State.BeginPlayerSpellCreation` advances only if it spends mana; clearing or setting prepared-spell state is transient. `State.FailPlayerSpellCreation` advances only if it deals positive hit-point damage. Completing or preparing a spell without another durable effect is transient.

`State.PerformItemAction` advances for successful equip, unequip, or consumption that changes inventory, equipment, or hit points. `State.PickupLoot` advances when inventory changes; removing a world loot object alone is not character persistence. `State.SpendMagicSpecializationPoint`, `State.TradeWithMerchant`, and healing through `State.PerformNPCAction` advance only when their durable result changes the player. Repeated healing at full health is a no-op.

`State.AcceptPlayerQuest` advances only for a newly accepted quest. `State.ApplyPlayerQuestActionFacts` advances only when the applications actually change quest progress. `State.CompletePlayerQuest` advances only when completion or a reward is newly applied. Rejects and already-complete repetitions do not advance.

Audit these combat success paths under the world lock: `processPlayerAttackLocked` for skill experience, quest facts, and character experience on a kill; `processSingleMonsterAttack` and `withMonsterQuestFact` for hit points, defensive skill experience, and quest facts; prepared-spell cast, heal, and buff paths for hit points, magic skill experience, specialization points, and character experience; and `ProcessMonsterStatusEffects` for magic skill and character experience awarded to affected players. One combat operation or one atomic status tick advances each changed player once even if it changes several durable fields. Target selection, attack timestamps, cooldowns, prepared-spell state, and active effects alone remain transient.

Do not rely only on that list. Before completing the milestone, search for assignments to all durable `RuntimePlayer` fields and for direct access to `state.Players`. Record any newly discovered path in this plan and classify it in a table-driven mutation test. A passing milestone proves successful durable operations advance exactly once, rejected/no-op/transient operations advance zero times, multi-field operations advance once, acknowledgements cannot erase newer dirty state, dirty-since survives partial acknowledgements and clears on clean, and captured snapshots are immutable.

Milestone 1 is complete when world and combat unit tests demonstrate the revision rules without any database or coordinator running, and the race detector finds no metadata race in the focused packages. During implementation, the four documented pre-existing combat failures could remain only if the same exact cases failed before and after the milestone. Commit `5d3a876` subsequently fixed them.

### Milestone 2: Monotonic database transaction and consistent loads

Add a new forward-only migration named with the implementation timestamp, expected to be similar to `supabase/migrations/20260727220000_message_delivery_persistence_gate.sql`. Add:

    persistence_revision bigint not null default 0
    persistence_lineage_id uuid
    persistence_snapshot_digest text

Give the revision a named nonnegative constraint. Add a named metadata-consistency constraint permitting exactly two shapes: the migrated baseline has revision zero with null lineage and digest, while every positive revision has non-null lineage and a digest matching `^[0-9a-f]{64}$`. Existing rows become the revision-zero baseline without a manual backfill.

Replace the current exact `save_runtime_character_state` function signature with a versioned signature. Adjacent to `p_character_id`, accept:

    p_persistence_revision bigint
    p_expected_persistence_revision bigint
    p_persistence_lineage_id uuid
    p_persistence_snapshot_digest text

Preserve all current projection parameters, including coins and quest journal data. Define the SQL return type exactly as:

    returns table (
      persisted_revision bigint,
      applied boolean,
      covered boolean,
      conflict_reason text
    )

Every valid invocation returns exactly one row. PostgREST therefore returns exactly one JSON array element with those four keys, for example:

    [{"persisted_revision":11,"applied":true,"covered":true,"conflict_reason":null}]

The function must reject invalid identifiers, negative revisions, an expected revision greater than the incoming revision, missing or malformed lineage/digest values, malformed or out-of-domain payload values, and missing characters before it requests the character row lock whenever possible. The function is callable only by `service_role`; it checks existence and snapshot validity, not end-user ownership.

After validation, select the target character row `FOR UPDATE` and apply the decision rules from the Decision Log. Same-revision/same-digest, lower-revision/same-lineage, and successful application return `covered = true` with null `conflict_reason`. Divergent equal revisions return `equal_revision_digest_mismatch`; lower revisions from another lineage return `different_lineage_stale_revision`; and greater revisions whose expected base no longer matches another lineage return `different_lineage_base_mismatch`. Each conflict returns `covered = false` and `applied = false`. No other conflict string is valid in Gate P. Conflict never mutates the parent or child rows. Do not attempt field-level merge. An applied write updates parent fields, normalized child rows, revision, lineage, and digest in the same transaction.

Keep the lock transaction-scoped. Do not hold it across an external call, retry delay, or application-side queue wait. Preserve service-role-only execution. End-user ownership remains the responsibility of transport authorization, client binding, and coordinator generation. Update all existing pgTAP files that assert the old function signature:

    supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql
    supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql
    supabase/tests/20260725020000_rookguard_merchant_coins_test.sql

Add a focused Gate P pgTAP file whose timestamp matches the migration. It must prove the column defaults and constraints, exact function signature and privileges, application of a newer full snapshot, idempotence of an equal revision only when its digest matches, equal-revision digest conflict, rejection of negative or inconsistent revision inputs, covered lower same-lineage no-op, lower different-lineage conflict, both orderings of the crash-overlap race, no parent or child change on conflict, and transaction rollback when a child projection is invalid. Assert that the obsolete callable signature is absent.

Add a new versioned Go store alongside the current error-only `CharacterSaver`; do not replace the legacy interface in this milestone. Use a distinct method name such as `SaveRuntimeSnapshot` and a request/result contract equivalent to:

    type SaveRuntimeSnapshotRequest struct {
        Snapshot                  world.PlayerPersistenceSnapshot
        ExpectedPersistedRevision int64
        LineageID                 string
    }

    type SaveRuntimePlayerResult struct {
        PersistedRevision int64
        Applied           bool
        Covered           bool
        ConflictReason    string
    }

The store also exposes a pure `ValidateRuntimeSnapshot` method backed by the same payload builder used by `SaveRuntimeSnapshot`. It performs no HTTP request. The temporary adapter and final coordinator use it before treating a clean lifecycle snapshot as already durable.

Build the canonical digest inside the persistence adapter from the exact validated complete save payload. Canonicalization includes every field that the RPC can persist, including durable elemental-mark acquisition times and quest acceptance/completion times. Sort every keyed collection by its stable identifier or slot and use deterministic JSON field names and number/time representations. Exclude only revision-fencing metadata and transient runtime fields that are absent from the RPC payload, such as attack, cooldown, and last-position timestamps. Encode the SHA-256 result as 64 lowercase hexadecimal characters. Retries of one immutable snapshot must produce the same digest; tests with different map insertion orders must also produce the same digest.

Remove `Prefer: return=minimal` from the versioned RPC call. Request JSON, read no more than 8 KiB including an overflow check, require exactly one array element with all four fields, and reject unknown conflict reasons. `covered = true` may satisfy a waiter only when `persisted_revision >= requested revision`. `covered = false` becomes a typed persistence conflict and never advances a world watermark. A returned revision lower than the request while claiming coverage is a protocol error.

Create typed or inspectable errors so the coordinator can distinguish retryable failures from permanent ones. Treat network errors, attempt deadline expiry, HTTP 408, HTTP 425, HTTP 429, and HTTP 5xx as retryable. Treat local validation failures and other HTTP 4xx responses as permanent unless Supabase documents a specific transient status. Bound any logged response-body excerpt and do not log access tokens or complete character state.

Keep the repository buildable and runnable after Milestone 2 by retaining `CharacterSaver.SaveRuntimePlayer(ctx, *world.RuntimePlayer) error` as a temporary adapter. The adapter must capture the player’s current and persisted revisions through a world helper and validate the complete snapshot first. If current equals persisted, return success without an RPC; this is required for both migrated clean revision-zero characters and clean positive revisions. Otherwise use one stable process-local legacy lineage, call the new versioned method, and return nil only for `covered = true`. Do not keep the obsolete database RPC signature. Remove this adapter and the error-only transport interface in Milestone 4.

Load `persistence_revision` with the parent row. Because the loader performs multiple HTTP reads, use a bounded revision fence: read the complete parent row and its starting revision, load all child data, then re-read only the character identity and revision. If it differs, discard every assembled object and retry the entire load. Use three total attempts with short jittered delay as the initial fixed policy, expressed by a named constant and tested without real sleeps. If the revision changes on all attempts, return a retryable load error rather than exposing a mixed snapshot. Initialize both runtime revision watermarks to the accepted database revision.

Milestone 2 is complete when the entire Go repository still builds, the pre-coordinator explicit save path works through the temporary adapter, clean revision-zero and clean positive-revision leave perform validation without an RPC, Go persistence tests cover canonical digest stability including durable timestamps, exact bounded result parsing, error classification, covered versus conflict behavior, lower-revision protocol failure, and load fencing, and Supabase tests prove the transactional compare-and-set and crash-overlap behavior.

### Milestone 3: Bounded coordinator, retries, reservation, and metrics

Implement the coordinator inside `server/internal/persistence` so transport depends on an interface rather than Supabase details. Suggested files are `runtime_config.go`, `runtime_coordinator.go`, `runtime_metrics.go`, and focused `_test.go` files. Keep scheduling state owned by one goroutine or one mutex. Never call the store, logger, metric HTTP encoder, or ordinary world read/capture operations while holding that coordinator mutex if the call can block or re-enter. The one deliberate exception is `ResolveLeave(restore)`: it invokes the bounded in-memory world reattachment in a documented coordinator-to-world lock order so attempt completion cannot occupy the restore gap. World mutation code never calls the coordinator while holding its lock.

Define and strictly validate environment-backed configuration with environment-independent defaults:

    NAHUIN_PERSISTENCE_AUTOSAVE_INTERVAL=30s
    NAHUIN_PERSISTENCE_MAX_CONCURRENT_SAVES=4
    NAHUIN_PERSISTENCE_SAVE_TIMEOUT=5s
    NAHUIN_PERSISTENCE_SAVE_AND_LEAVE_TIMEOUT=25s
    NAHUIN_PERSISTENCE_MAX_ATTEMPTS=4
    NAHUIN_PERSISTENCE_INITIAL_BACKOFF=250ms
    NAHUIN_PERSISTENCE_MAX_BACKOFF=2s
    NAHUIN_PERSISTENCE_RECOVERY_COOLDOWN=30s
    NAHUIN_PERSISTENCE_MAX_TRACKED_PLAYERS=4096

Define `MAX_ATTEMPTS` as total attempts including the first, not retries after the first. Use exponential backoff capped at the maximum and multiply by bounded 20 percent jitter. The default four five-second attempts plus maximum jittered delays fit inside the 25-second save-and-leave deadline. Permit an operator to configure a shorter lifecycle deadline, but document and test that it can cancel the waiter before the full attempt series finishes. Reject zero, negative, overflowed, or nonsensical relationships during startup. The maximum tracked-player count bounds coordinator memory, including unresolved detached reservations; if it is exhausted, reject a new persistent entry before it joins the world and emit a fixed-cardinality failure metric.

Each tracked player record needs its explicit lifecycle state, globally allocated nonzero generation, random persistence lineage UUID, last acknowledged revision known to the coordinator, autosave phase and due time, at most one heap node, one in-flight immutable snapshot and its expected persisted revision, at most one pending final snapshot, retry attempt and next-eligible time, waiters keyed by required revision, and reservation state. Detached and terminal dirty-since comes from the immutable snapshot metadata. A leave whose waiter lost a deadline/completion race retains at most one generation-keyed result tombstone until transport resolves it. The tracked-player limit bounds tombstone count, and the session handler must call `ResolveLeave` in its normal or deferred cleanup before decrementing session lifecycle accounting. The record must not retain an access token. It may retain the character ID internally for lookup, but metrics and normal logs must not enumerate it.

Implement and test only these legal transitions:

    entry_reserved -> online
    entry_reserved -> completed
    online -> leave_frozen
    online -> online_conflicted
    online_conflicted -> terminal_reserved
    leave_frozen -> online
    leave_frozen -> detached
    leave_frozen -> completed
    online -> detached
    online -> shutdown_owned
    detached -> completed
    detached -> terminal_reserved
    shutdown_owned -> completed
    shutdown_owned -> terminal_reserved
    terminal_reserved -> detached

`entry_reserved -> completed` aborts an entry that never became world-visible. `online -> online_conflicted` stops scheduling while the coordinator arranges atomic world removal; `online_conflicted -> terminal_reserved` stores the newest removed snapshot before session notification. `leave_frozen -> online` restores the exact player after failed or timed-out leave. `leave_frozen -> detached` handles a session known to be gone. `leave_frozen -> completed` is successful save-and-leave. `terminal_reserved -> detached` is a cooldown-controlled retry re-arm only for exhausted transient failures, never for lineage, digest, or validation conflicts. A clean leave or detach whose `Revision == PersistedRevision` validates and reaches `completed` without a store call.

Return an opaque generation-bearing ticket from entry reservation and require it for every later transition. Allocate generations from one coordinator-global `uint64`; zero is invalid, deletion never resets the counter, and reaching `math.MaxUint64` rejects every new reservation until restart. A transition using a stale generation cannot alter a newer record. Once `BeginLeave`, `DetachOnline`, or `TransferToShutdown` accepts the only frozen snapshot, coordinator ownership is unconditional: capacity pressure cannot reject it. An invariant violation must retain the snapshot in `terminal_reserved` and report an error metric rather than return ownership to a caller that has already removed the player. Reclaim a record only in `completed`, with no in-flight request, pending snapshot, retry timer, waiter, or unresolved leave tombstone.

Use a min-heap ordered by `dueAt` and then a strictly increasing insertion sequence. At most one live heap node may represent a player. If an earlier trigger arrives, update or replace that node; do not append duplicates. When fewer than the configured maximum saves are active, dispatch ready players in heap order. When all slots are active, leave them ordered in the heap. A completed or timed-out attempt always releases its global slot before retry scheduling.

At every online record’s staggered due time, query the world persistence-status provider. Do not receive or require mutation notifications. If the player is clean, advance its phase without adding store work. If it is dirty but all worker slots are occupied, keep one ready entry and capture only when capacity becomes available. At dispatch, ask the world for the newest snapshot. If the player became clean or left before capture, reconcile the coordinator state without saving an obsolete snapshot. For a frozen, detached, or shutdown-owned player, dispatch the immutable final snapshot already retained by the coordinator. Never read mutable world maps directly from coordinator code.

When revision 100 is in flight and revisions 101 through 105 arrive, retain only revision 105 as pending. On a covered acknowledgement of revision 100, notify only waiters requiring revision 100 or less, acknowledge that watermark to the world if the player is still resident, and immediately schedule revision 105 subject to capacity. If the database returns a same-lineage covered watermark of revision 105 or later in response to the revision-100 call, satisfy all covered waiters and discard covered pending work. A lineage or digest conflict never satisfies a waiter even if the stored integer is greater.

When an attempt fails transiently and attempts remain, increment retry metrics, calculate `nextEligibleAt`, release capacity, and reinsert the player. Prefer a newer pending snapshot for the next attempt. When transient retries are exhausted, complete blocking lifecycle waiters with that error, retain dirty state, and do not mark the player clean. An online transient exhaustion may start a fresh bounded series at a later polling phase. A detached transient exhaustion remains reserved; a later authorized `ResolveBeforeEntry` may re-arm one series after `RECOVERY_COOLDOWN`.

A permanent validation or lineage/digest conflict while the record is online does not wait for a later phase. Transition to `online_conflicted`, release the worker slot, and call the required conflict-quarantine dependency outside coordinator locks. That dependency atomically removes and snapshots the player from the world. Store the returned newest snapshot as `terminal_reserved` before emitting the transport notice. If quarantine reports that the player was already removed, reconcile only through the matching generation’s leave, detach, or shutdown state; never attach the conflicted result to a newer record. Validation and lineage conflicts never re-arm automatically because Gate P cannot merge divergent complete snapshots. Every unresolved state counts against `MAX_TRACKED_PLAYERS`.

After the terminal snapshot is retained, invoke a required idempotent lifecycle sink outside coordinator and world locks with the matching persistence ticket, player ID, zone ID, and low-cardinality conflict reason. The transport implementation attempts one ordered `persistence_conflict` message containing only a generic retry-later explanation, then requests an internal-error close through the Stage 1 writer control path whether or not enqueue succeeded. It broadcasts the normal player-left event and releases only the matching active binding. Sink repetition is harmless and must never expose revisions, lineage, digest, or snapshot contents to the client.

Every first transition into `terminal_reserved` emits one structured error event with a generated incident ID, character ID, generation, prior lifecycle state, current/expected/stored revisions when known, and low-cardinality reason. Do not log access tokens, lineage IDs, digests, or snapshot contents. Character IDs remain prohibited from metrics and routine logs, but this bounded exceptional event is intentionally identifiable. Gate P provides detection and indefinite in-process reservation only: it has no admin endpoint, merge, discard, export, or forced-release operation. Restart clears the reservation and loses the retained losing-branch snapshot; safe branch recovery requires a separate operational feature.

Use closed typed outcomes for the leave wait and its fallback transition:

    type LeaveWaitOutcome string

    const (
        LeaveWaitPersisted       LeaveWaitOutcome = "persisted"
        LeaveWaitTerminalFailure LeaveWaitOutcome = "terminal_failure"
        LeaveWaitCancelled       LeaveWaitOutcome = "cancelled"
        LeaveWaitDetached        LeaveWaitOutcome = "detached"
        LeaveWaitStaleTicket     LeaveWaitOutcome = "stale_ticket"
    )

    type LeaveWaitResult struct {
        Outcome LeaveWaitOutcome
        Err     error
    }

    type LeaveFallback string

    const (
        LeaveFallbackRestore LeaveFallback = "restore"
        LeaveFallbackDetach  LeaveFallback = "detach"
    )

    type LeaveResolutionOutcome string

    const (
        LeaveRestored         LeaveResolutionOutcome = "restored"
        LeaveAlreadyCompleted LeaveResolutionOutcome = "already_completed"
        LeaveAlreadyDetached  LeaveResolutionOutcome = "already_detached"
        LeaveTerminalReserved LeaveResolutionOutcome = "terminal_reserved"
        LeaveStaleTicket      LeaveResolutionOutcome = "stale_ticket"
    )

    type LeaveResolution struct {
        Outcome      LeaveResolutionOutcome
        OnlineTicket PersistenceTicket
        Err          error
    }

Provide transport with an interface that expresses the lifecycle transitions. Names may follow repository conventions, but do not collapse them back into an ambiguous `Track`/`Detach` pair:

    type RuntimePersistenceCoordinator interface {
        ReserveEntry(playerID string, loadedRevision int64) (PersistenceTicket, error)
        ActivateEntry(ticket PersistenceTicket) error
        AbortEntry(ticket PersistenceTicket)
        ResolveBeforeEntry(ctx context.Context, playerID string) error

        BeginLeave(
            ticket PersistenceTicket,
            snapshot world.PlayerPersistenceSnapshot,
        ) (LeaveTicket, error)
        WaitLeave(ctx context.Context, ticket LeaveTicket) LeaveWaitResult
        ResolveLeave(
            ticket LeaveTicket,
            fallback LeaveFallback,
        ) LeaveResolution

        DetachOnline(
            ticket PersistenceTicket,
            snapshot world.PlayerPersistenceSnapshot,
        )
        TransferToShutdown(
            ticket PersistenceTicket,
            snapshot world.PlayerPersistenceSnapshot,
        )

        MetricsSnapshot() RuntimePersistenceMetrics
        SealAndDrain(ctx context.Context) DrainResult
    }

`ReserveEntry` allocates capacity, generation, lineage, baseline revision, and autosave phase before world visibility. `ActivateEntry` makes that prepared record eligible for polling. `AbortEntry` reclaims only the matching invisible reservation. `BeginLeave` freezes the online record and owns the submitted snapshot. A clean snapshot completes immediately without an RPC.

`WaitLeave` waits until a covered database watermark reaches the required revision, a terminal attempt result occurs, the record is transferred away, or its context ends. Context cancellation removes only that waiter without cancelling shared store work. If cancellation races completion, the coordinator serializes one winner and retains a completion tombstone when needed so the next `ResolveLeave` returns `already_completed`, not `stale_ticket`.

After any non-persisted wait result, transport calls `ResolveLeave` exactly once. With `restore`, a still-frozen generation atomically reattaches its retained exact snapshot and transitions to online before returning `restored` plus its online ticket. With `detach`, it transitions to detached and returns `already_detached`. If completion, detach/shutdown, terminal reservation, or generation replacement already won, return the corresponding typed result without changing state. Consuming the result also permits tombstone reclamation. `DetachOnline` and `TransferToShutdown` remain idempotent ownership transfers that cannot reject an already tracked snapshot because of capacity. `ResolveBeforeEntry` is called only after authorization and the in-process claim and performs the cooldown-controlled re-arm described above. `SealAndDrain` first refuses new entry reservations and new non-shutdown transitions, then waits until every accepted record is completed or terminal and returns counts and reasons for anything unresolved.

Keep the coordinator lifecycle context separate from a caller’s request and process-signal contexts. Each store attempt derives a fresh five-second timeout. Sealing prevents new work only after the transport session admission gate proves no late detach can occur.

Expose a fixed metrics snapshot and a GET-only JSON endpoint later wired by transport. Include at least:

    dirtyPlayers
    pendingSnapshots
    activeSaves
    oldestDirtyAgeMilliseconds
    saveAttempts
    successfulSaves
    retries
    coalescedSnapshots
    transientFailures
    permanentFailures
    snapshotConflicts
    onlineConflictDisconnects
    terminalReservations
    lifecycleInvariantFailures
    staleSnapshotsIgnored
    saveAndLeaveTimeouts
    shutdownDirtyPlayersRemaining

Also include coordinator-capacity rejections if `MAX_TRACKED_PLAYERS` is enforced as designed. Define whether counters are cumulative and gauges are instantaneous in code comments and documentation. `dirtyPlayers` and oldest age combine a world aggregate read for resident players with coordinator-owned frozen/detached/terminal records; atomic conflict and shutdown removal prevents double counting. `pendingSnapshots` counts player records with unsent work, not every superseded revision. `staleSnapshotsIgnored` counts covered lower same-lineage responses; cross-lineage lower revisions count as conflicts. `terminalReservations` is the current number of fail-closed records and `onlineConflictDisconnects` is cumulative. The endpoint must return no player IDs, queue contents, tokens, lineage IDs, digests, or snapshot data, must reject non-GET methods, and should mirror Stage 1 debug endpoint content type and method behavior.

Use an injected clock/timer abstraction, UUID source, and deterministic jitter source, or small equivalent test seams, so scheduler tests do not sleep or use random identities. Use a channel-controlled fake store, world adapter, and lifecycle sink to prove the global limit of four, one in-flight save per player, heap ordering and stable ties, periodic polling with no mutation notifications, continuous-dirty throttling, staggered phases, newest-snapshot coalescing, retry slot release, bounded attempts, clean lifecycle fast paths, every typed waiter and resolution outcome, simultaneous timeout/completion serialization, completion-tombstone reclamation, every legal and illegal lifecycle transition, process-global generation non-reuse, stale-ticket rejection after record recreation, unconditional detach ownership, online-conflict atomic quarantine and notification, record reclamation, terminal conflict retention, capacity rejection, seal behavior, and clean drain. Run these tests with the race detector.

Milestone 3 is complete when the coordinator works entirely against fake world and store adapters and all timing/concurrency invariants are deterministic in tests.

### Milestone 4: Runtime wiring for entry, autosave, leave, and disconnect

Construct the coordinator in the game-server entry point after configuration and before accepting traffic. Supply the world snapshot/status/acknowledgement adapter and the Supabase versioned store. Resolve configuration as one matrix: URL, anonymous key, and service-role key all present enables authenticated persistent mode; all absent enables development-only mode with authenticated entry disabled; any partial combination is a startup error. If persistence configuration is invalid or the coordinator cannot start, fail process startup rather than silently reverting to direct saves.

Give each accepted WebSocket a session lifecycle context instead of `context.Background()`. Cancel it during known handler teardown, server shutdown, or terminal writer failure. The synchronous reader cannot observe a peer close while blocked in save-and-leave, so the configured 25-second lifecycle deadline remains the bound until a read or write reports the close. Coordinator store attempts use their independent lifecycle and five-second attempt contexts and continue when only a session waiter is cancelled.

Implement authenticated entry in one fixed order. First call `CharacterAuthorizer` with the access token and character ID. Only after authorization succeeds, claim the in-process character binding. Then call `ResolveBeforeEntry`; if a detached final revision is unresolved, release the claim and return the same temporary persistence-pending/unavailable response regardless of internal reason. Next run the revision-fenced load and content validation. Call `ReserveEntry(playerID, loadedRevision)` before adding the initialized player to the world. After the world add succeeds, call `ActivateEntry`, store the opaque persistence ticket on the client, and only then set `PersistenceAuthorized`. Every failure invokes `AbortEntry` where applicable, removes only the matching world player, and releases only the matching claim in reverse order. An entry-reserved coordinator record exists before the 100 ms game loop can mutate the visible player, so no mutation can become the coordinator’s mistaken clean baseline.

Drive online autosaves only from the coordinator’s staggered per-player polling deadlines. Do not add mutation callbacks or scan-and-save every player on one synchronized ticker. A due record checks world status, enters the ready heap only if dirty, and captures the latest snapshot only after worker capacity is available.

Replace the direct saver call in `handleSaveAndLeaveWorld` with the explicit lifecycle transitions. Remove the player under the world lock and capture its exact final snapshot, current revision, persisted revision, and dirty-since. Outside the world lock, call `BeginLeave` with the client’s current persistence ticket. If the transition rejects before accepting ownership, immediately reattach the exact snapshot and keep the binding. Once accepted, the coordinator owns the snapshot and returns a leave ticket. A clean snapshot validates and completes without an RPC. Otherwise wait through `WaitLeave` with a context bounded by `SAVE_AND_LEAVE_TIMEOUT`.

Handle `LeaveWaitResult` and `LeaveResolution` with this fixed policy. `persisted` releases the binding and sends save success. For `terminal_failure` or `cancelled`, call `ResolveLeave` with `restore` only if the session is still known live; call it with `detach` when session loss or shutdown is known. `restored` means the coordinator has already reattached the exact snapshot, so transport retains the binding and sends save failure or timeout. `already_completed` never reattaches; release the binding and send success if the session is writable. `already_detached` performs no response or ownership action. `terminal_reserved` sends a generic persistence failure if possible and closes. `stale_ticket` increments the lifecycle invariant metric and changes no world, binding, or coordinator state. These outcomes, not timing guesses or a generic error, decide the behavior.

If coordinator-owned world reattachment fails, transition the retained snapshot to `terminal_reserved` and return that typed result; never report `restored`. If response enqueue discovers that the peer disappeared after successful restore, remove the restored player atomically and call `DetachOnline`. A shared attempt that later acknowledges an older restored revision advances only the persisted watermark and cannot clear a newer mutation. Add a deterministic test in which the waiter deadline and database acknowledgement become ready together; it must produce exactly one of `restored` or `already_completed`, never reattach after completion, and never return `stale_ticket` for that generation.

Restructure unexpected-disconnect cleanup so it captures `{playerID, persistenceAuthorized, persistenceTicket}` before unregister clears client fields. Remove the authorized player with a final snapshot, release the binding, broadcast departure as today, and call `DetachOnline` outside the world lock. Because entry reserved coordinator capacity and the ticket selects the current generation, this transition is idempotent and cannot reject the only final snapshot. Development-only HTTP players and any legacy session lacking persistence authorization must never reach the database store.

Wire the coordinator’s online-conflict lifecycle sink to transport. When the coordinator has already atomically removed and retained the newest conflicted snapshot, locate only the client whose stored ticket matches the event, attempt the generic `persistence_conflict` message, request writer-owned close, broadcast departure for the removed zone, and release that binding. If the client is already gone or its generation differs, perform no action on another session. Continuing gameplay after an online persistence conflict is forbidden.

Make every save trigger use the coordinator. Remove `CharacterSaver`, the Milestone 2 temporary adapter, `persistRuntimePlayerSnapshot`, and any other direct-save seam so tests cannot accidentally bypass ordering. Search for `SaveRuntimePlayer`, `SaveRuntimeSnapshot`, the Supabase RPC name, and save-and-leave helper calls; the only production database caller should be the coordinator’s store worker.

Mount `/debug/persistence-metrics` beside the Stage 1 delivery metrics route. Test method rejection, content type, fixed JSON shape, counter/gauge behavior, and the absence of player IDs. Update transport integration tests with a fake coordinator/store. Replace `TestUnexpectedDisconnectDoesNotSaveRuntimeState` with assertions that an authorized disconnect submits exactly one final revision and that an unauthorized development player still submits none.

Add integration cases for mutation during an in-flight autosave, clean revision-zero and positive-revision leave without RPC, explicit leave while an older revision is in flight, simultaneous leave timeout and acknowledgement, delayed old completion after a newer database revision, both crash-overlap database orderings, online conflict quarantine/notification/close, fresh entry attempted during a terminal reservation, unauthorized entry for an active or reserved character without status disclosure, coordinator capacity failure before world visibility, mutation between world add and coordinator activation, save-and-leave timeout, session cancellation while frozen, response enqueue discovering a dead peer, stale lifecycle tickets after record recreation, and exact snapshot reattachment after a terminal save failure. Retain Stage 1 assertions that the writer goroutine is the sole WebSocket writer and that outbound backpressure remains bounded.

Milestone 4 is complete when authenticated runtime flows have no direct database saves, unexpected disconnect preserves progress, explicit leave waits for its required revision, and entry cannot load behind an unresolved final snapshot.

### Milestone 5: Mutation freeze, graceful drain, documentation, and acceptance

Add a server-level inbound mutation admission gate with a mutex-protected closed flag and a wait group, or an equivalent construct that avoids the `WaitGroup.Add` racing with `Wait`. Every gameplay handler that can mutate durable state must enter the gate before mutation and leave it afterward. During shutdown, close admission first and wait for admitted handlers to finish. Read-only traffic may be rejected with the same shutdown response or continue only if it cannot create new persistence work.

Add explicit WebSocket session lifecycle accounting. Registration of a new session must be impossible after session admission closes. Each `WebsocketHandler` increments before it can create persistence work and decrements only after its deferred removal/detach path completes. Server shutdown cancels each session lifecycle context. Do not use writer completion as a proxy for handler completion.

Implement shutdown in this causal order:

First stop the game loop so combat and status ticks cannot create more durable mutations. Close inbound mutation and new-session admission, then wait for already admitted mutations to leave their critical sections. Close the network listener and begin HTTP shutdown so no new requests enter. For every remaining persistence-authorized online generation, call the world’s atomic remove-and-snapshot operation; do not take a copy while leaving the player resident. Pass that final snapshot to `TransferToShutdown` before requesting socket closure. This moves ownership from world to coordinator exactly once and prevents resident and shutdown-owned dirty metrics from double-counting the player. Mark the matching client ticket as transferred so its later disconnect defer performs an idempotent no-op instead of a second detach. Exclude development-only players. Cancel session lifecycle contexts, request Stage 1 writer-owned close frames, and allow handlers to complete their generation-checked cleanup. Wait for both writers and WebSocket sessions. Once no handler can submit another snapshot, seal the coordinator and drain accepted saves.

Use one clearly configured process shutdown budget, initially 30 seconds, with separate reporting for HTTP, writers, sessions, and persistence. Run socket close and persistence work concurrently where causally safe, but preserve the order above. A drain timeout must log a fixed-cardinality summary including dirty/reserved count, active saves, pending saves, and terminal failure counts. It must set `shutdownDirtyPlayersRemaining`; it must not print tokens, complete snapshots, or an unbounded player list. Exit non-zero if the project’s existing shutdown policy supports it; otherwise emit an error-level terminal event and document the operational consequence.

Verify that coordinator attempt contexts remain alive after the signal context is cancelled and terminate at their own deadline or the overall shutdown deadline. Verify also that sealing happens after session completion: a late handler detach after sealing is a correctness bug, not an expected rejection.

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md`. Remove statements that unexpected disconnect never saves or that any larger integer automatically proves the same persistence lineage. Document the 30-second default crash-loss window, lifecycle state ownership, online-conflict quarantine and close behavior, typed leave-race outcomes, save-and-leave deadline, database revision/expected-base/lineage/digest rules, fail-closed branch conflicts, retry limits, persistence metrics endpoint, exceptional incident logging, detection-only terminal reservation with no Gate P recovery operation, configuration matrix and keys, single-authoritative-process assumption, synchronous-reader disconnect-detection limitation, and temporary persistence-pending fresh-entry behavior. Update the roadmap status only if the project convention marks gates complete there; do not mark later message-delivery stages complete.

Complete the code audit and run the acceptance commands below. Perform a local live observation with a fake or local Supabase service if credentials and the local database are available. Capture concise evidence in `Artifacts and Notes`, update all living sections, and write the retrospective.

Milestone 5 is complete only when shutdown either persists every accepted dirty final revision within the deadline or explicitly reports every unresolved coordinator slot in aggregate, and when no mutation or handler can enqueue persistence work after the coordinator is sealed.


## Concrete Steps

All commands below run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command begins with an explicit `cd`. Use `apply_patch` for intentional source edits and `gofmt` for changed Go files.

Before implementation, confirm the worktree and preserve unrelated user changes:

    git status --short
    git branch --show-current
    git log -1 --oneline

Re-run the mutation audit before and after Milestone 1. Start with:

    rg -n "CurrentHP|CurrentMana|CharacterLevel|Skills|Equipment|Inventory|Coins|Magic|MagicSpecializationPoints|RunningDistanceRemainder|Quests|ZoneID|Position" server/internal/world server/internal/combat
    rg -n "Players\\[|state\\.Players|\\.Players" server/internal/world server/internal/combat
    rg -n "Lock\\(\\)|Unlock\\(\\)" server/internal/combat server/internal/world

Run focused world and combat validation after revision instrumentation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/combat

During Gate P implementation, compare any combat failures against the four exact baseline cases in `Surprises & Discoveries` and investigate every new failure. Those baseline cases were later fixed by commit `5d3a876`; they are no longer accepted current failures.

After the schema and Supabase adapter milestone:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/persistence
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/persistence

If the repository’s local Supabase service is available, rebuild it from migrations and run all database tests:

    supabase status
    supabase db reset
    supabase test db

Do not silently skip the database proof if local Supabase is unavailable. Record the exact unavailable dependency and still run any SQL lint or static signature checks already supported by the repository.

After the pure coordinator milestone:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/persistence -run 'TestRuntimePersistence'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/persistence -run 'TestRuntimePersistence'

After transport wiring:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport

Transport tests open local listeners. If the managed sandbox blocks them with `bind: operation not permitted`, rerun the same command with the repository’s approved local-listener permission and record that environmental distinction.

Search for bypasses before declaring Gate P complete:

    rg -n "SaveRuntimePlayer|SaveRuntimeSnapshot|save_runtime_character_state|persistRuntimePlayerSnapshot" server
    rg -n "RemovePlayer|AddOrUpdatePlayer|UnregisterClient|ShutdownClients|WebsocketHandler" server/internal/transport server/cmd
    rg -n "persistenceRevision|persistedRevision|persistenceDirtySince|Advance.*Persistence|PlayerPersistenceSnapshot" server/internal/world server/internal/combat
    rg -n "lineage|digest|expected.*revision|covered|conflict" server/internal/persistence supabase/migrations supabase/tests

The first search should show one production store call path from coordinator workers and expected test/migration references, not separate autosave, disconnect, and explicit-leave database calls.

Run formatting and static checks using the repository’s existing Go workflow:

    cd server
    gofmt -w <each changed Go file>
    GOCACHE=/tmp/nahuin-go-cache go vet ./...

Run the complete server suite and race suite:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...

Run client checks even though the wire payload is intended to remain unchanged, because transport error handling and shutdown behavior are shared integration surfaces:

    cd client
    npm test
    npm run build

Check the patch for whitespace errors and review scope:

    git diff --check
    git status --short
    git diff --stat
    git diff -- . ':(exclude)client/package-lock.json'

For a local live exercise, start the local Supabase stack and game server with test-safe credentials, connect one authenticated character, make a durable mutation, inspect `/debug/persistence-metrics`, wait for autosave, and query `characters.persistence_revision`. Repeat using an abrupt WebSocket close. Record commands with secrets redacted and observed revision transitions in `Artifacts and Notes`.


## Validation and Acceptance

Acceptance is behavioral. Merely adding a revision column, a ticker, or a retry loop is insufficient.

For revision correctness, tests must show that every successful durable world or combat operation advances exactly once per changed player under the world lock. Multi-field operations still advance once. Rejected commands, duplicate quest operations, full-health zero healing, target selection, cooldown changes, prepared-spell changes, and other transient-only operations do not advance. A revision at `math.MaxInt64` prevents the durable mutation and never wraps.

For snapshot correctness, captured durable data, current revision, persisted revision, and dirty-since must come from the same world-lock critical section. Mutating the resident player after capture must not change any snapshot field. Acknowledging revision 10 while the resident current revision is 11 leaves the player dirty and retains its original dirty-since time. Acknowledging 11 makes it clean and clears dirty-since. Removing a dirty player transfers the same dirty-since into the immutable snapshot so detached and terminal age metrics continue without guessing. Duplicate and out-of-order acknowledgements never lower either watermark.

For database correctness, pgTAP must prove that revision 11 applies over revision 10 when its expected base matches; the same revision and digest is idempotent without rewriting children; the same revision with another digest conflicts; lower same-lineage work is covered without writing; lower different-lineage work conflicts; and greater different-lineage work with an obsolete expected base conflicts. Run both crash-overlap orderings: old lineage wins first and replacement lineage conflicts, then replacement lineage wins first and the old higher revision conflicts. No conflict may change a parent, child, revision, lineage, or digest value. The save transaction must retain service-role-only execution and roll back atomically on invalid child data.

For adapter correctness, canonical digest output must be identical across repeated encoding and different map insertion orders, while any RPC-persisted field change changes the digest. Explicitly change elemental-mark acquisition time and quest acceptance/completion times and prove each changes the digest; changing attack, cooldown, or last-position timestamps does not because those fields are absent from the RPC. The temporary adapter validates but sends no RPC for clean revision-zero and clean positive-revision snapshots. The versioned PostgREST call omits `return=minimal`, accepts exactly one result row within 8 KiB, and rejects malformed, oversized, incomplete, or unknown-conflict responses. Only `covered = true` with a sufficient persisted revision can satisfy a waiter.

For load correctness, a stable start/end revision produces one player initialized clean at that revision. A revision change midway discards all assembled parent and child data and restarts. Exhausting the bounded attempts returns a retryable error and never installs the mixed player in the world.

For coordinator capacity, a controlled store with more than four ready players must observe no more than four active calls at once with default configuration. No player may have two active calls. When capacity frees, the earliest `dueAt` runs first and sequence order breaks ties. A retry delay releases capacity for other players.

For cadence, a continuously mutating player must be attempted at least once per autosave period while capacity and the fake store are healthy. A clean player generates no store call. A large group of newly tracked players receives staggered deadlines instead of one identical timestamp. No world or combat mutation must notify or call the coordinator; periodic status polling is the only online dirty-discovery policy.

For coalescing, if revision 100 is blocked in the store and 101 through 105 become ready, only 105 remains pending. Completion of 100 followed by 105 is valid; calls for 101 through 104 are unnecessary. Waiters for revisions 101 through 105 complete only when a covered same-lineage database watermark reaches them. A numerically higher conflict from another lineage completes none.

For retry behavior, the fake store must show four total attempts by default, capped exponential delays with deterministic bounded jitter, retry only for the defined transient classes, immediate terminal handling for permanent and lineage/digest conflicts, and no goroutine or timer leak after completion. A newer pending revision may replace the failed revision on the next attempt. A cancelled individual waiter does not cancel a shared save.

For lifecycle behavior, tests must cover every legal transition and reject every illegal or stale-generation transition without changing a newer record. Allocate generations globally, reclaim a record, create another record for the same character, and prove the old ticket cannot match the new record. Overflow rejects new reservation. Entry reserves the loaded revision and lineage before world visibility; a mutation between world add and coordinator activation remains dirty. Clean explicit leave reaches `completed` without a store call. Successful dirty leave reaches `completed`; failed live leave restores the exact generation. Session loss transfers that same frozen snapshot to `detached` without a second owner. Unexpected disconnect and shutdown ownership transfer cannot fail because of capacity after the player has been removed. An authorized abrupt disconnect submits one final snapshot without holding the world lock or waiting in the handler; an unauthorized development player submits none.

For online conflict behavior, return each permanent validation and database conflict reason from a controlled autosave. The record must transition through `online_conflicted`; polling stops; the world atomically removes and captures the newest revision; the coordinator stores it as `terminal_reserved`; transport attempts one generic conflict message, requests writer-owned close, broadcasts departure, and releases only the matching binding. A concurrent mutation is either present in the retained snapshot or observes the missing player. Fresh re-entry remains blocked, and the terminated session can never continue accepting durable gameplay after the conflict.

For entry security and configuration, an unauthorized caller receives no active/reserved-character signal because authorization precedes claim and barrier resolution. Persistent mode requires URL, anonymous key, and service-role key together; no keys means development-only mode; every partial combination fails startup. Authenticated entry is unavailable in development-only mode.

For save-and-leave timing, the default waiter deadline is 25 seconds and store attempts remain independently bounded at five seconds. Waiter timeout does not cancel shared persistence. Exercise every `LeaveWaitOutcome` and `LeaveResolutionOutcome` and assert the fixed transport action. Make deadline and database acknowledgement ready simultaneously under a deterministic clock: exactly one serialized result wins; cancellation followed by resolution yields `restored` or `already_completed`, never an unexplained stale ticket. Retain the completion tombstone until resolution, then prove it is reclaimed. Known session cancellation selects detach; a live timeout selects restore. Tests must also document the current synchronous-reader limitation by proving that an otherwise unobserved peer close is bounded by the lifecycle deadline and resolved when response enqueue or the next read detects it.

For shutdown, a test must hold one gameplay mutation and one WebSocket handler open while shutdown begins. New mutations and sessions are rejected, admitted work completes, each authorized player is atomically removed-and-snapshotted before `TransferToShutdown`, handler defers finish without a second detach, the coordinator seals, and drain waits for the store. During transfer the player must never be counted simultaneously as resident dirty and shutdown-owned dirty. No call is accepted after sealing. A forced deadline produces nonzero `shutdownDirtyPlayersRemaining` and an error-level aggregate report; a healthy store produces zero.

For observability, `/debug/persistence-metrics` is GET-only, has a stable fixed-cardinality JSON object, reflects active, pending, resident/detached/terminal dirty state, retry, coalescing, covered stale work, conflicts, online-conflict disconnects, terminal reservations, lifecycle invariant failures, timeout, and shutdown states in tests, and contains no player IDs, lineage IDs, digests, or snapshot contents. The first terminal transition emits one identifiable structured incident event with only the approved fields. No retry emits a duplicate event. Stage 1 delivery metrics remain unchanged.

For regression safety, all newly added focused tests pass with the race detector. At Gate P acceptance, the full Go suite had no new failure beyond the four exact pre-existing combat lesson cases. Those cases were independently fixed without weakening them by commit `5d3a876`, and the current full Go suite passes. Supabase tests pass from a clean reset. Client checks pass with no protocol revision field added.

The gate is not accepted if disconnect merely starts an unobserved goroutine, if an online conflict permits continued play, if save-and-leave treats an uncovered or conflicting revision as durable, if timeout/completion can produce an ambiguous stale result, if equal revision with different data succeeds, if an old lineage can overwrite a replacement lineage after their common loaded base changed, if database stale suppression exists only in application memory, if world visibility precedes coordinator reservation, if a queue can grow once per mutation, if retries can run forever, if shutdown copies without removing or seals before handler cleanup, or if a world/combat mutation updates durable data and revision in separate lock sections.


## Idempotence and Recovery

The schema change is forward-only and safe to replay through normal Supabase migration tracking. The `default 0` and nonnegative constraint make existing rows deterministic. Do not edit or reorder historical migrations. If the new migration fails, fix it with a new migration during shared development or reset only a disposable local database; never manually patch a production schema without recording the equivalent migration.

Database saves are intentionally idempotent within a persistence lineage. Repeating the same complete snapshot with the same revision and canonical digest performs no child-table rewrite and is covered. A lower snapshot is covered only when the stored state belongs to the same lineage. Different-lineage equal, lower, or obsolete-base greater writes are conflicts, not successful acknowledgements. This makes request timeout and uncertain response recovery safe without pretending divergent crash-overlap branches are identical.

Coordinator submission is idempotent by player and revision. Re-submitting the same required revision attaches or reuses a waiter rather than appending another snapshot. Submitting a newer complete snapshot replaces an unsent older one. Submitting an older revision never displaces newer pending work.

If the process crashes, in-memory queues and reservations are lost. The intended remaining crash-loss window is the time since the last successful autosave, approximately 30 seconds by default plus bounded queueing and attempt time. A delayed old-lineage database request can still race a replacement lineage, but the expected-base/lineage/digest transaction guarantees that at most one branch applies and the other receives an explicit conflict; it never receives false save acknowledgement. Gate P does not merge branches or introduce a durable application-side queue. Document this explicitly.

If a permanent or retry-exhausted error leaves a detached character reserved, keep it visible in aggregate metrics and structured incident logs. `ResolveBeforeEntry` may re-arm one fresh bounded attempt series only for retryable exhaustion and only after the configured cooldown. A permanent validation or lineage/digest conflict remains `terminal_reserved` indefinitely in that process because there is no safe automatic merge. Gate P deliberately provides no operator recovery command; restart clears the reservation and discards the retained losing-branch snapshot. Neither case may silently discard the snapshot while the process remains alive. Durable branch inspection, export, merge, or forced resolution is a separate operational feature and requires a new ExecPlan.

If explicit leave reaches a terminal failure, exhausts its bounded attempt series, or reaches its lifecycle wait deadline before the character binding is released, use the typed resolution result. Treat `restored` as confirmation that the coordinator reattached the exact snapshot; treat `already_completed` as durable success; take no ownership action for `already_detached`; close on `terminal_reserved`; and treat `stale_ticket` as an invariant failure without mutating newer state. Do not reconstruct a snapshot by reloading older database data. A later acknowledgement of an older restored attempt advances only the persisted watermark and cannot clear a newer mutation.

Configuration parsing fails startup without partial coordinator initialization. Tests use explicit configs and injected time; they must not depend on developer environment variables. Shutdown and repeated drain calls should be idempotent: the first call seals, later calls observe the same terminal state, and no call closes a channel twice.

During implementation, preserve unrelated working-tree changes. If a change overlaps user work, stop and reconcile it rather than resetting or checking it out. No destructive database command should target a non-local environment.


## Artifacts and Notes

Planning baseline:

    HEAD: 4ec7392 docs: close message delivery stage 1 plan
    Branch at planning time: quests-npc
    Worktree at planning time: clean

Focused baseline command:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/persistence ./internal/transport ./internal/combat ./internal/questflow

At the planning baseline, the world, persistence, and questflow packages passed from cache. The transport package required local-listener permission and then passed independently in 1.177 seconds. Combat retained only the four action-six weapon lesson failures listed in `Surprises & Discoveries`; commit `5d3a876` fixed them after Gate P completion.

The roadmap source of truth is:

    /Users/fabiorezende/Documents/gihub/Nahuin-web/nahuin-message-delivery-roadmap.html

The immediately preceding delivery work is:

    /Users/fabiorezende/Documents/gihub/Nahuin-web/.agent/11-message-delivery-stage1-transport-isolation.md

Database validation from the local database-only Supabase service:

    supabase db reset
    # applied every migration, including the Gate P migration

    supabase test db
    Files=4, Tests=122
    Result: PASS

The Gate P database test contributes 39 assertions covering schema, permissions, RPC shape, idempotency, stale suppression, both crash-overlap orderings, complete child persistence, and rollback. The controlled coordinator tests exercise configured capacity, per-player exclusion, retry-slot release, immediate newest-snapshot coalescing, typed leave resolution, generation non-reuse, restore/completion serialization, and online conflict quarantine.

Server validation:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/persistence ./internal/world ./internal/transport
    ok nahuin/server/internal/persistence
    ok nahuin/server/internal/world
    ok nahuin/server/internal/transport

At Gate P completion, the complete `go test ./...` run passed every package except `internal/combat`, where the four pre-existing weapon-lesson action-six cases listed above remained unchanged. The new focused combat persistence tests passed. After commit `5d3a876`, the same repository-wide command passes every package, including `internal/combat`.

Client validation:

    cd client
    npm test
    Test Files 21 passed (21)
    Tests 66 passed (66)

    npm run build
    820 modules transformed
    built successfully

Patch validation:

    git diff --check
    # no output

The live authenticated autosave/disconnect smoke exercise remains unrecorded because only the local database service was healthy. The schema and transactional behavior were nevertheless rebuilt from migrations and exercised through pgTAP.


## Interfaces and Dependencies

The final names may adapt to existing style, but preserve these contracts.

In `server/internal/world`, provide an immutable deep snapshot with its captured revision:

    type PlayerPersistenceSnapshot struct {
        Player            RuntimePlayer
        Revision          int64
        PersistedRevision int64
        DirtySince        time.Time
    }

Provide world operations equivalent to:

    InitializePlayerPersistence(player *RuntimePlayer, revision int64) error
    PlayerPersistenceSnapshot(playerID string) (PlayerPersistenceSnapshot, bool)
    RemovePlayerForPersistence(playerID string) (PlayerPersistenceSnapshot, bool)
    RestorePlayerFromPersistence(snapshot PlayerPersistenceSnapshot) error
    AcknowledgePlayerPersistence(playerID string, revision int64)
    PlayerPersistenceStatus(playerID string) (PlayerPersistenceStatus, bool)
    PersistenceStatusSummary() PersistenceStatusSummary

`PlayerPersistenceStatus` exposes current revision, persisted revision, logical dirty state, and dirty-since without exposing mutable player data. `PersistenceStatusSummary` supplies resident dirty count and oldest dirty time for fixed-cardinality metrics. Add a world helper that can capture revision metadata from the temporary Milestone 2 legacy player snapshot without exporting mutable metadata fields.

Combat needs one narrowly scoped lock-requiring revision operation if its current direct-lock architecture remains:

    AdvancePlayerPersistenceRevisionLocked(playerID string) error

Document and test that the caller holds the state write lock and has not yet exposed a partially committed durable mutation. Prefer an internal helper or package-private adapter if Go package boundaries permit it.

In `server/internal/persistence`, add this result-bearing store beside the error-only saver in Milestone 2 and remove the old saver in Milestone 4:

    type SaveRuntimePlayerResult struct {
        PersistedRevision int64
        Applied           bool
        Covered           bool
        ConflictReason    string
    }

    type SaveRuntimeSnapshotRequest struct {
        Snapshot                  world.PlayerPersistenceSnapshot
        ExpectedPersistedRevision int64
        LineageID                 string
    }

    type RuntimeSnapshotStore interface {
        ValidateRuntimeSnapshot(
            snapshot world.PlayerPersistenceSnapshot,
        ) error
        SaveRuntimeSnapshot(
            ctx context.Context,
            request SaveRuntimeSnapshotRequest,
        ) (SaveRuntimePlayerResult, error)
    }

Expose a coordinator through a transport-facing interface rather than its concrete scheduler internals:

    type RuntimePersistenceCoordinator interface {
        ReserveEntry(
            playerID string,
            loadedRevision int64,
        ) (PersistenceTicket, error)
        ActivateEntry(ticket PersistenceTicket) error
        AbortEntry(ticket PersistenceTicket)
        ResolveBeforeEntry(ctx context.Context, playerID string) error

        BeginLeave(
            ticket PersistenceTicket,
            snapshot world.PlayerPersistenceSnapshot,
        ) (LeaveTicket, error)
        WaitLeave(
            ctx context.Context,
            ticket LeaveTicket,
        ) LeaveWaitResult
        ResolveLeave(
            ticket LeaveTicket,
            fallback LeaveFallback,
        ) LeaveResolution

        DetachOnline(
            ticket PersistenceTicket,
            snapshot world.PlayerPersistenceSnapshot,
        )
        TransferToShutdown(
            ticket PersistenceTicket,
            snapshot world.PlayerPersistenceSnapshot,
        )

        MetricsSnapshot() RuntimePersistenceMetrics
        SealAndDrain(ctx context.Context) DrainResult
    }

`PersistenceTicket` and `LeaveTicket` have unexported character identity and generation fields and can be created only by the coordinator. Transport stores but does not inspect them. Generations come from one never-reset process-lifetime counter. `LeaveWaitResult`, `LeaveFallback`, and `LeaveResolution` are the closed types defined in Milestone 3. The coordinator defines an internal `playerPersistenceState` enum with exactly the states and transitions listed there.

The coordinator requires this narrow world dependency for periodic polling, late snapshot capture, acknowledgement, and metrics:

    type RuntimePlayerPersistence interface {
        StatusForPersistence(playerID string) (world.PlayerPersistenceStatus, bool)
        SnapshotForPersistence(playerID string) (world.PlayerPersistenceSnapshot, bool)
        RemoveForPersistence(playerID string) (world.PlayerPersistenceSnapshot, bool)
        AcknowledgePersistence(playerID string, revision int64)
        PersistenceStatusSummary() world.PersistenceStatusSummary
    }

For online conflict notification, inject this narrow lifecycle sink:

    type OnlinePersistenceConflictEvent struct {
        Ticket         PersistenceTicket
        PlayerID       string
        ZoneID         string
        ConflictReason string
    }

    type RuntimePersistenceLifecycleSink interface {
        HandleOnlinePersistenceConflict(OnlinePersistenceConflictEvent)
    }

The coordinator must not depend on the full transport server or call WebSocket methods. It removes the conflicted player through `RuntimePlayerPersistence`, retains the terminal snapshot, and only then calls the sink outside its locks. Transport implements the sink using ordinary binding, broadcast, enqueue, and writer-close control.

Define `RuntimePersistenceConfig` with autosave interval, global concurrency, attempt timeout, save-and-leave timeout, maximum attempts, initial and maximum retry delay, retry-rearm cooldown, jitter fraction, maximum tracked players, and injected clock/UUID/jitter sources only in test-facing construction. Production construction reads the named environment variables once at startup.

Define `RuntimePersistenceMetrics` as a fixed struct with JSON tags matching the names in Milestone 3. Use atomics or coordinator-owned snapshots so the debug handler never blocks store progress for an unbounded time.

The only external runtime dependencies should remain the Go standard library, the existing world/transport packages, and the existing Supabase HTTP API. A min-heap can use `container/heap`; retries can use `time.Timer`; no third-party scheduler is required.

The database function must accept the complete existing snapshot projection plus:

    p_persistence_revision bigint
    p_expected_persistence_revision bigint
    p_persistence_lineage_id uuid
    p_persistence_snapshot_digest text

and return:

    persisted_revision bigint
    applied boolean
    covered boolean
    conflict_reason text

Preserve `service_role` execution and revoke public/anonymous/authenticated access as in the current migrations. Transport authorization, not SQL, proves that the access token owns the character.

Revision note (2026-07-27): Created the initial self-contained Gate P ExecPlan after the design discussion. It fixes the selected policies for mutation-time revisions, derived dirty state, autosave throttle, capacity and queue ordering, coalescing, retries, database stale suppression, load fencing, fresh-entry reservation, lifecycle saves, metrics, and shutdown ordering. No production implementation was made.

Revision note (2026-07-27 22:13Z): Incorporated the architecture-review findings before implementation. The plan now defines explicit generation-fenced lifecycle states and reclamation, expected-base/lineage/digest database conflict detection across crash overlap, pre-visibility entry reservation, periodic dirty polling, a 25-second save-and-leave context contract, an incrementally compatible versioned store rollout, the exact PostgREST response contract, authorization and environment ordering, the true SQL/transport ownership boundary, and the exact documentation set. No production implementation was made.

Revision note (2026-07-27 22:32Z): Incorporated the second architecture review. Online permanent conflicts now quarantine through atomic world removal and a transport close sink; leave timeout/completion races use closed typed outcomes and retained tombstones; immutable snapshots carry persisted revision and dirty age; clean saves bypass RPC; durable timestamps participate in canonical digests; ticket generations are globally monotonic; shutdown removes rather than copies; and terminal conflicts are explicitly detection-only with identifiable incident logs and no Gate P recovery command. No production implementation was made.

Revision note (2026-07-28 00:20Z): Completed Gate P across world/combat revision tracking, the versioned Supabase adapter and transactional RPC, the bounded persistence coordinator, authenticated transport lifecycle integration, graceful shutdown, metrics, tests, and documentation. Implementation additionally made leave restoration one serialized coordinator/world transition, required zero-valued fencing fields on the RPC wire, and moved terminal incident logging outside coordinator locks. Validation and the remaining local-environment limitation are recorded in `Outcomes & Retrospective` and `Artifacts and Notes`.
