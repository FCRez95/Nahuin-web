# Isolate realtime message delivery from socket latency

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 1, “Transport isolation,” from the repository-root `nahuin-message-delivery-roadmap.html`. It is self-contained: a contributor should be able to implement and validate Stage 1 from this file and the current working tree without remembering prior conversations.

## Purpose / Big Picture

After this work, one slow or disconnected browser cannot stall Nahuin’s authoritative game loop or delay messages to another browser. Every accepted WebSocket connection owns one bounded first-in, first-out outbox and exactly one writer goroutine. Gameplay and request handlers encode messages and attempt to place immutable bytes into that outbox without performing socket I/O or waiting for capacity. The writer alone removes frames in order, writes them with a deadline, and performs the connection’s graceful close.

A human can see the change working through focused tests: a deliberately blocked writer does not delay a healthy client or the 100 ms simulation path; queue limits reject and terminate an unsafe connection instead of blocking; all current messages retain FIFO order with no coalescing; and concurrent enqueue and shutdown pass Go’s race detector. On the browser, a world snapshot that must asynchronously load a map finishes applying before any later gameplay delta is applied. Aggregate delivery metrics expose queue pressure and write failures without player IDs, connection IDs, or other high-cardinality labels.

This stage by itself did not make disconnects persistence-safe. Gate P subsequently added disconnect and shutdown persistence. Terminal session restart, authoritative entity revisions, semantic message classes, spatial interest management, bounded inbound command admission, and connection-scoped command idempotency remain outside this completed Stage 1 plan.

## Progress

- [x] (2026-07-26 22:23Z) Read `.agent/PLANS.MD`, the Stage 1 roadmap requirements, the current server WebSocket registration/write/broadcast/game-loop paths, the direct close path, the browser message application path, and the installed `github.com/coder/websocket` write and close behavior.
- [x] (2026-07-26 22:23Z) Recorded the pre-implementation baseline: all `server/internal/transport` tests pass; the full Go suite retains only the four pre-existing action-six failures under `server/internal/combat`; the client has 20 passing test files and 58 passing tests; and the client production build passes with its existing large-chunk warning.
- [x] (2026-07-26 22:23Z) Began Milestone 1 in untracked `server/internal/transport/outbox.go`: added limit and state types, fixed ring storage, limit validation, construction, nonblocking wake notification, terminal clearing, and a mutex-protected terminal `TryEnqueue`. The file compiles as part of the transport package but is not formatted, has no direct tests, is not connected to `Client`, and does not yet implement dequeue, seal, public abort, or statistics.
- [x] (2026-07-26 22:23Z) Created this implementation-ready Stage 1 ExecPlan. No application code beyond the existing user-authored untracked outbox, no tests, and no runtime configuration were changed while authoring the plan.
- [x] (2026-07-26 22:40Z) Added `server/internal/transport/outbox_test.go` for the Milestone 1 behavior that currently exists: constructor validation and initialization, fixed storage, entry/byte accounting, empty-to-non-empty wake signaling, coalesced notifications, shared immutable payload storage, the exact maximum-age boundary, terminal frame/entry/byte/age failures, clearing, sealed rejection, idempotent abort, and concurrent producers. Focused tests, their race-detector run, and the complete transport package pass. No future outbox method or production behavior was added.
- [x] (2026-07-26 22:40Z) Recorded that the user committed the initial ExecPlan and partial production outbox as `1fcd952` (`feat: try enqueue and limits validatio for the new rig buffer`). The new tests and this living-document update remain working-tree changes for the user to review and commit.
- [x] (2026-07-27 04:28Z) Recorded the user-owned commit `b25e4f8` (`test: all tests for try equeue and limits validation`), which contains the initial outbox characterization suite and prior living-plan update.
- [x] (2026-07-27 04:28Z) The user implemented and formatted `Dequeue` in `server/internal/transport/outbox.go`. Added five direct tests proving one-frame FIFO removal, ring wraparound, exact head/count/byte accounting and released-slot clearing, context cancellation while open and empty, deterministic wake after enqueue, and stale-head terminal abort and clearing. The direct tests, complete outbox race run, and full transport package pass. `Seal`, public `Abort`, `Stats`, and their lifecycle concurrency tests remain unimplemented.
- [x] (2026-07-27 04:46Z) Recorded the user-owned commit `d75573a` (`feat: dequeue function and tests for the ring buffer`), which contains `Dequeue`, its direct tests, and the preceding living-plan update.
- [x] (2026-07-27 04:46Z) The user completed `outboxStats`, locked-helper documentation, idempotent `Seal`, public `Abort`, and consistent `Stats`. Added tests proving sealed FIFO drain followed by `io.EOF`, sealed enqueue rejection, seal and abort wakeups, open and sealed abort transitions, first-cause preservation, queue clearing, lifecycle-state and age snapshots, backward-clock clamping, and concurrent enqueue/seal/abort/stats. Focused tests, the complete outbox race run, 50 repeated lifecycle concurrency runs, and the full transport package pass.
- [x] (2026-07-27 04:46Z) Milestone 1: completed the bounded FIFO outbox and proved its invariants with focused and race tests. The primitive remains socket-independent and is not yet connected to `Client`.
- [x] (2026-07-27 13:21Z) Recorded the user-owned commit `863086b` (`feat: finish outbox with public Seal and Abort functions and their tests`), which contains the final Milestone 1 lifecycle implementation, tests, and preceding plan update.
- [x] (2026-07-27 13:21Z) Recorded the user-owned commit `253c5f9` (`feat: delivery config of outbox`), which adds exact delivery defaults, validated environment overrides, positive integer/duration parsing, writer-timeout validation, and cross-field outbox validation.
- [x] (2026-07-27 13:21Z) Completed Milestone 2 slice 2A characterization in `delivery_config_test.go`: proved exact defaults, unset behavior, every override mapping, whitespace handling, configured-empty/malformed/zero/negative/overflow rejection, cross-field rejection, zero-value error returns, environment-name attribution, and direct wrapped validation. Focused tests, their race run, 20 repeated environment-parsing runs, and the full transport package pass.
- [x] (2026-07-27 15:55Z) Recorded the user-owned commit `9b4a9d1` (`test: delivery config of outbox`), which contains the complete slice 2A configuration tests and preceding living-plan update.
- [x] (2026-07-27 15:55Z) Completed Milestone 2 slice 2B characterization after the user implemented `writer.go`. Added a deterministic fake `clientSocketWriter` suite proving FIFO text writes, a fresh live deadline context per frame and prompt cancellation between writes, one in-flight write while later frames remain enqueueable and queued, sealed drainage followed by exactly one requested graceful close, terminal entry/byte/age and oversized-frame close classification, non-limit requested closure, no retry after an unknown or partial write failure, terminal outbox clearing, immediate-close selection, timeout classification, preservation of graceful and immediate close failures, and cancellable blocked-writer completion. Focused tests, their race run, 50 repeated writer runs, formatting checks, and the full transport package pass.
- [x] (2026-07-27 17:29Z) Recorded the user-owned commit `914e9ab` (`feat: implement writer for consuming queue and its tests`), which contains the slice 2B writer, fake-socket tests, and preceding living-plan update.
- [x] (2026-07-27 17:29Z) Completed Milestone 2 slice 2C.1. `Server` now owns a copied validated `DeliveryConfig`; `NewServer` preserves existing tests with defaults; `NewServerWithDeliveryConfig` validates explicit callers before resolving dependencies or mutating state; and `main` parses environment delivery configuration once at startup. Added constructor tests proving environment-independent defaults, exact explicit configuration/dependency preservation, nil results and wrapped causes for representative outbox/writer failures, and no state mutation after invalid configuration. Focused tests, their race run, 50 repeated constructor runs, game-server command compilation, formatting checks, and the full transport package pass.
- [x] (2026-07-27 17:57Z) Recorded the user-owned commit `09292ed` (`feat: startup parsing of delivery configuration`), which contains slice 2C.1 server/startup wiring, constructor tests, and the preceding living-plan update.
- [x] (2026-07-27 17:57Z) Completed Milestone 2 slice 2C.2. `Client` now owns an outbox reference, mutex-protected delivery state and close request, a writer completion channel, first-result storage, and once-only completion. Added graceful first-request preservation and sealing, abort-from-open, abort escalation over a seal, first-abort preservation, a concurrency-safe close snapshot, client-owned writer execution, repeated/context-bounded `WaitWriter`, unstarted-writer detection, and concurrent lifecycle/completion characterization. Focused tests, their race run, 50 repeated lifecycle runs, the combined Milestone 2 normal/race suites, game-server command compilation, formatting checks, and the full transport package pass.
- [x] (2026-07-27 18:31Z) Recorded the user-owned commit `59d2c00` (`feat: implement client_delivery methods`), which contains slice 2C.2 client lifecycle ownership, its direct tests, and the preceding living-plan update.
- [x] (2026-07-27 18:31Z) Completed Milestone 2 slice 2C.3. Registration now constructs the configured fixed outbox and completion channel, launches the client-owned writer before publishing the client in recipient maps, and retains the public `RegisterClient` signature through an internal fakeable socket seam. Unregistration removes recipient and player visibility before requesting an idempotent normal graceful close. Added deterministic tests proving exact configuration use, initialized/open completion state, configured write deadlines, FIFO drain and exactly one close, removal-before-close, binding cleanup, repeatable unregister/wait, and 32-client concurrent registration with duplicate unregister attempts. The focused tests pass 50 repeated runs and under the race detector; the combined Milestone 2 normal/race suites, full transport normal/race suites, and game-server command compilation pass. The repository-wide Go sweep retains the four previously documented action-six combat failures.
- [x] (2026-07-27 18:31Z) Milestone 2: completed delivery configuration, the one client-owned outbox writer, and an idempotent connection lifecycle with unit and race tests. Existing producers deliberately remain synchronous until Milestone 3, so this checkpoint does not yet claim slow-client isolation or exclusive socket-write ownership.
- [x] (2026-07-27 19:27Z) Milestone 3: replaced every synchronous server data write with immutable pre-encoded enqueue, removed `WriteMu` and the misleading write APIs, made all broadcast forms detach recipients and marshal exactly once, moved duplicate-session close ownership to the writer, and added bounded handler cleanup waiting. Added deterministic encode-once/shared-byte/FIFO tests, a production zone-broadcast slow-reader isolation test, and a real welcome/snapshot/pong/writer-close WebSocket integration. Focused tests pass 50 repeated runs and under `-race`; the complete transport normal and race suites pass; production audits find no `WriteJSON`, `WriteMu`, `wsjson.Write`, or direct connection output outside the writer.
- [x] (2026-07-27 19:31Z) Milestone 4: added a pure bounded `ServerMessageApplicationGate`, routed each parsed text frame and exact UTF-8 byte count through it, returned the snapshot application promise from `GameClient`, and disposed connection-local pending work on explicit or socket close. Tests prove immediate ordinary application, snapshot-before-`monster_state`, FIFO retention, a second snapshot barrier, terminal application/entry/byte failures, exact production limits, and stale-promise disposal. All 21 Vitest files and 66 tests pass; TypeScript and the Vite production build pass with only the pre-existing large-chunk warning.
- [x] (2026-07-27 19:50Z) Milestone 5: added server-owned fixed atomic delivery counters, live aggregate outbox gauges, and the GET-only `/debug/delivery-metrics` endpoint with no identifiers. Added signal-aware process shutdown that stops the game loop, stops accepting HTTP work, requests writer-owned `StatusGoingAway` closure for a detached client snapshot, and reports writers that miss the shared fifteen-second deadline without introducing another socket closer. Focused metrics/shutdown tests pass 100 repeated runs, 20 race-detector repetitions, and the full transport normal/race suites.
- [x] (2026-07-27 19:50Z) Completed Stage 1 acceptance. `go vet ./...` is clean; the complete Go sweep retains only the four documented pre-existing combat action-six failures; all 21 client test files and 66 tests pass; the production client build passes with only the known chunk warning; and production source audits find no synchronous server producer or unsafe browser snapshot invocation. A live local server returned aggregate zero metrics, reflected one active writer and its welcome write, returned to zero after disconnect, and delivered close code 1001 with reason `server shutting down` on SIGINT while logging the explicit unsaved-runtime-state warning.
- [x] (2026-07-28) Post-completion supersession: Gate P now persists disconnect and shutdown snapshots, and commit `5d3a876` fixed the four historical combat action-six test cases without weakening them. The current repository-wide `go test ./...` passes every package.

## Surprises & Discoveries

- Observation: The simulation currently performs synchronous socket writes.
  Evidence: `server/internal/transport/gameloop.go::StartGameLoop` calls zone broadcasts from the 100 ms tick, and `server/internal/transport/server.go::WriteJSON` holds `Client.WriteMu` while `wsjson.Write` writes to the network. A slow connection can therefore delay the tick and every later recipient in the same broadcast loop.

- Observation: Production data writes are centralized, but graceful close is not.
  Evidence: `server/internal/transport/server.go::WriteJSON` is the only production call to `wsjson.Write`, which makes migration tractable. `server/internal/transport/websocket_handlers.go::rejectDuplicatePlayerSession` separately calls `client.Conn.Close` immediately after writing the failure. Once writes become asynchronous, that close would race the queued failure and could discard it.

- Observation: A successful current `WriteJSON` means the socket write completed, while a successful Stage 1 enqueue can mean only that immutable bytes were accepted by the outbox.
  Evidence: many handlers return the result of `WriteJSON`, and `WebsocketHandler` logs it as a write error. The API must be renamed to avoid claiming browser delivery when only queue admission is known.

- Observation: The browser receives WebSocket events in order but applies a world snapshot asynchronously without awaiting it.
  Evidence: `client/src/game-new/GameClient.ts::handleServerMessage` invokes `void this.applyWorldSnapshot(...)`, while `GameScene.applyWorldSnapshot` awaits `loadSnapshotMap`. A later `monster_state`, movement, lifecycle, combat, or loot message can be applied to the old map before the snapshot completes.

- Observation: The installed WebSocket library already serializes the mechanics of a single write, but its `Close` method can occupy up to ten seconds.
  Evidence: `github.com/coder/websocket@v1.8.14` documents a five-second close-frame timeout followed by up to five seconds waiting for the peer. A concurrent `CloseNow` cannot be relied on to interrupt a `Close` already in progress because the library serializes closure. Stage 1 therefore chooses graceful `Close` before entering it, chooses `CloseNow` immediately for a socket whose data write already failed, and gives process shutdown enough time to cover the library’s bounded handshake.

- Observation: The repository has no server-side delivery metrics framework.
  Evidence: no Prometheus, OpenTelemetry, or expvar delivery instrumentation exists in `server`; only the JSON health endpoint is present. Stage 1 should use a small server-owned atomic metrics type and an aggregate JSON endpoint instead of adding a third-party metrics dependency or per-client labels.

- Observation: The user committed the partial production outbox while its characterization suite was being added.
  Evidence: commit `1fcd952` tracks `server/internal/transport/outbox.go` and the initial ExecPlan. `server/internal/transport/outbox_test.go` directly exercises construction, enqueue admission, terminal clearing, wake coalescing, and concurrent producer safety. The production file itself was not edited or formatted as part of that test-only slice.

- Observation: A blocking `Dequeue` wake can be tested deterministically without sleeping or exposing the private wake channel through a production API.
  Evidence: `TestDequeueWakesWhenFrameIsEnqueued` supplies a context wrapper whose `Done` call announces that `Dequeue` reached its unlocked `select`, then enqueues a frame and verifies the same call returns it. Timeout cases are only failure guards; queue age is advanced solely through the injected clock.

- Observation: The same deterministic waiting seam verifies lifecycle wakeups and remains stable under repetition.
  Evidence: `TestSealWakesBlockedEmptyDequeue` and `TestAbortWakesBlockedEmptyDequeue` use the context observation helper before changing lifecycle state. Those tests plus concurrent enqueue/seal/abort/stats passed 50 consecutive runs, and the complete outbox suite passed the race detector.

- Observation: Configured-empty environment values must be distinguished from absent values, including in tests.
  Evidence: production uses `os.LookupEnv`, so an empty configured override fails instead of falling back. The test helper explicitly unsets all five delivery variables and restores their previous process values during cleanup; using `t.Setenv(name, "")` for default tests would incorrectly exercise the configured-empty failure path.

- Observation: Fresh per-frame deadline contexts and their prompt cancellation can be proved without sleeping.
  Evidence: the fake socket retains every write context. Each write verifies that its own context is live and that the preceding write context is already canceled; after writer completion every retained write context reports `context.Canceled` and carries a deadline inside the expected per-call interval.

- Observation: Limit-derived close selection belongs in the writer, not in a producer-side follow-up after `TryEnqueue` fails.
  Evidence: `TryEnqueue` atomically aborts and wakes the outbox before returning its terminal error. The writer inspects the joined terminal cause and maps entry, byte, and age failures to `StatusPolicyViolation` / `client too slow`, and an oversized server frame to `StatusInternalError` / `delivery failed`, avoiding a race with separately recording a close reason.

- Observation: A close request must be stored before changing outbox lifecycle state.
  Evidence: `RequestGracefulClose` and `AbortDelivery` record their fixed status/reason while holding the client mutex, release it, and only then call `Seal` or `Abort`. The resulting outbox wake cannot make the writer observe terminal state before the matching close request exists. Limit-derived aborts remain safe through the writer's cause mapping.

- Observation: Closing `writerDone` can publish the final writer error without a second condition variable.
  Evidence: `completeWriter` stores the first error under the client mutex before closing the channel through `sync.Once`. `WaitWriter` receives channel closure and then reads under the same mutex; repeated waits observe the same result, concurrent completion cannot close twice, and a caller context can still bound waiting.

- Observation: Local-listener tests and the default Go cache need environment allowances in this workspace.
  Evidence: `httptest.NewServer` fails under the default sandbox with `bind: operation not permitted`, while the approved `go test` run passes. Use `GOCACHE=/tmp/nahuin-go-cache` for sandboxed compilation and local-listener permission for WebSocket integration tests.

- Observation: The full Go baseline was not green for an unrelated combat characterization while Stage 1 was implemented.
  Evidence: at that time, `go test ./...` failed only the axe, sword, club, and distance subtests of `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts`, each at action six. Stage 1 did not modify or mask those failures. Commit `5d3a876` subsequently fixed the test setup, and the current repository-wide suite passes.

- Observation: Snapshot application included an unrelated asynchronous first-login persistence callback after the scene baseline was already coherent.
  Evidence: `GameClient.applyWorldSnapshot` previously awaited `RookGuardStageOneController.applyWorldSnapshot`, which can await `onFirstLoginSeen`, before updating the Stage 2 tutorial and returning. Milestone 4 now releases the delivery gate after the scene and dependent controllers are coherent, while presentation/first-login completion continues in a separately error-handled task.

- Observation: Explicitly closing the raw listener before calling `http.Server.Shutdown` produces a harmless second-close error even though both shutdown operations otherwise complete.
  Evidence: the first live SIGINT exercise delivered the correct WebSocket close but logged `use of closed network connection` from the HTTP shutdown. Passing an idempotent listener wrapper to `Serve` preserves the required stop-accepting-first order while letting `Shutdown` repeat `Close` cleanly; the second live SIGINT exercise emitted no HTTP shutdown warning.

- Observation: Active-writer and cumulative delivery metrics can be verified without exposing a player or connection label.
  Evidence: the live endpoint moved from zero active writers to one after a WebSocket connection, recorded one accepted welcome frame and one successful write, then returned to zero after disconnect. Its JSON remained the same fixed aggregate schema throughout.

## Decision Log

- Decision: Implement only the roadmap’s Stage 1 transport-isolation behavior in this plan.
  Rationale: later work deliberately changes durability, terminal connection handling, ordering metadata, service classes, audience selection, and inbound command semantics. Mixing it into the foundational transport change would make correctness and rollback harder to prove.
  Date/Author: 2026-07-26 / User and Codex.

- Decision: Preserve every current outbound message as ordered FIFO traffic with no replacement, priority, expiry-based dropping, or semantic classification.
  Rationale: Stage 1 must change transport isolation without changing gameplay delivery semantics. Semantic ordered/latest-state/ephemeral lanes belong to Stage 4.
  Date/Author: 2026-07-26 / User and Codex.

- Decision: Give each WebSocket connection one fixed ring outbox and one writer goroutine.
  Rationale: a fixed ring gives O(1) enqueue and dequeue, exact entry and byte accounting, direct oldest-age inspection, predictable metadata memory, and safe clearing without linked-node allocation. Per-connection ownership prevents one slow client from blocking another.
  Date/Author: 2026-07-26 / User and Codex.

- Decision: Treat frame-size, entry-count, byte-budget, and oldest-age admission failures as terminal for that connection.
  Rationale: every Stage 1 message is ordered. Once an attempted frame is rejected, later frames cannot be accepted without creating a silent delivery gap. The disposable per-connection outbox must abort, the connection must close, and a future connection must begin from a fresh snapshot.
  Date/Author: 2026-07-26 / User and Codex.

- Decision: Use one capacity-one `chan struct{}` only as an outbox state-change notification.
  Rationale: the ring and lifecycle state are the source of truth. The same wake token can represent new data, seal, or abort because the writer rechecks state after waking. Coalescing wake tokens never coalesces messages.
  Date/Author: 2026-07-26 / User and Codex.

- Decision: Encode JSON before enqueue and send immutable `[]byte` text frames from the writer.
  Rationale: serialization must not happen in the network writer, and a broadcast should marshal once and share the same immutable payload among every recipient outbox. `json.Marshal` returns a detached byte slice, and `websocket.Conn.Write` can send it as `websocket.MessageText`.
  Date/Author: 2026-07-26 / Codex.

- Decision: Rename synchronous write APIs to enqueue APIs instead of retaining the misleading `WriteJSON` name.
  Rationale: successful enqueue proves only admission to volatile memory, not socket completion or browser application. Names, logs, and handler error interpretation must preserve that distinction.
  Date/Author: 2026-07-26 / Codex.

- Decision: Let the writer own every production call to `Conn.Write`, `Conn.Close`, and `Conn.CloseNow`.
  Rationale: one owner eliminates write/close races and makes graceful final-message delivery testable. Other goroutines may request graceful close, abort the outbox, or cancel a writer context, but they do not touch socket output.
  Date/Author: 2026-07-26 / Codex.

- Decision: Do not retry a failed WebSocket write on the same connection.
  Rationale: a write error may mean an unknown portion reached the peer. Retrying can duplicate effects and cannot repair the connection’s ordering boundary. The writer records the failure and closes.
  Date/Author: 2026-07-26 / Codex.

- Decision: Begin with configurable defaults of 256 queued frames, 2 MiB queued JSON, a 1 MiB maximum frame, a two-second maximum queue age, and a two-second data-write deadline.
  Rationale: the values are conservative initial operating bounds, allow a current snapshot plus subsequent traffic, and make a slow client fail within a bounded interval. They are not protocol promises and must be load-tested and adjustable through validated environment configuration.
  Date/Author: 2026-07-26 / Codex.

- Decision: Parse delivery environment variables once in `main`, validate again at the explicit `Server` constructor boundary, and keep `NewServer` environment-independent by supplying defaults.
  Rationale: environment parsing and construction are separate trust boundaries. `DeliveryConfigFromEnv` provides field-specific startup diagnostics, while direct callers and tests can construct invalid values without using it. Keeping `NewServer` on defaults preserves existing tests and prevents ambient delivery variables from silently changing them.
  Date/Author: 2026-07-27 / User and Codex.

- Decision: Preserve the first graceful request, allow the first abort to escalate and replace a graceful request, and preserve that first abort against every later request.
  Rationale: graceful close promises to drain accepted frames, while abort means delivery ordering is already unsafe and must clear them. Abort must therefore outrank a seal, but later goroutines must not replace the terminal diagnostic or expose a different close reason from the outbox's preserved first abort cause.
  Date/Author: 2026-07-27 / User and Codex.

- Decision: Expose aggregate delivery metrics through a JSON debug endpoint backed by fixed atomic counters and live aggregate outbox snapshots.
  Rationale: the repository has no metrics dependency. Aggregate fixed fields are observable and testable without introducing player, character, connection, zone, message-type, or entity labels that multiply cardinality.
  Date/Author: 2026-07-26 / Codex.

- Decision: Add a bounded browser snapshot-application gate for the current connection only.
  Rationale: the current bug is asynchronous map loading crossing later WebSocket events. The gate must preserve arrival order and terminate the connection on overflow or application failure, but it must not introduce authoritative entity revisions, expand the snapshot baseline, recreate a terminated game session, or implement later semantic-outbox, spatial-interest, or bounded-command behavior.
  Date/Author: 2026-07-26 / Codex.

- Decision: Stop the game loop before draining WebSocket writers during process shutdown, but do not add runtime saving.
  Rationale: stopping authoritative producers prevents new frames during drain. Runtime persistence is the next roadmap gate and remains absent, so the shutdown path must log and document the existing state-loss window rather than pretending Stage 1 made it durable.
  Date/Author: 2026-07-26 / Codex.

- Decision: Execute ExecPlan 11 as user-directed slices shared between manual work and agent work; an agent implements only the exact slice the user explicitly requests and does not automatically continue into the next method, milestone, or cleanup.
  Rationale: the user is implementing this feature as a learning and ownership exercise and will deliberately choose which portions to write manually and which portions to delegate. The plan remains the complete destination, but it is not blanket authorization for an agent to implement unrequested work.
  Date/Author: 2026-07-26 / User.

- Decision: The user exclusively owns version-control operations for ExecPlan 11.
  Rationale: the user requested that all commits remain theirs. Agents must not stage, commit, amend, create or switch branches, push, or open pull requests for this plan unless the user explicitly replaces this decision later.
  Date/Author: 2026-07-26 / User.

- Decision: Resume normal autonomous ExecPlan execution and allow Codex to own implementation commits from Milestone 2C.3 onward.
  Rationale: after completing the learning-oriented manual slices, the user explicitly asked Codex to finish every remaining part of ExecPlan 11 and to resume committing. This supersedes the earlier slice-by-slice and user-exclusive version-control restrictions for this plan.
  Date/Author: 2026-07-27 / User.

- Decision: Remove contexts from enqueue and broadcast APIs, while retaining contexts only where handlers perform other cancellable work.
  Rationale: outbox admission is an immediate nonblocking operation and does not perform network I/O. A context parameter would falsely imply that admission or delivery can be canceled; per-frame socket deadlines remain exclusively in the writer.
  Date/Author: 2026-07-27 / Codex.

- Decision: Bound ordinary WebSocket-handler writer cleanup at twelve seconds.
  Rationale: the installed library can spend up to ten seconds in its graceful close path, so twelve seconds covers that bound without allowing a disconnected handler to wait forever. Process-wide shutdown retains the plan’s separate fifteen-second aggregate budget.
  Date/Author: 2026-07-27 / Codex.

- Decision: Treat any promise returned by the message application callback as an ordering barrier, while requiring only snapshots to return one in production.
  Rationale: ordinary `GameClient` handlers remain synchronous and therefore retain immediate behavior. General promise handling makes the pure gate robust against future accidental asynchronous application without adding protocol semantics, and naturally makes a queued second snapshot another barrier.
  Date/Author: 2026-07-27 / Codex.

- Decision: Keep write instrumentation in the writer's socket path and derive current queue gauges only when the debug endpoint is read.
  Rationale: atomic cumulative counters keep enqueue and write overhead fixed, while on-demand detached client/outbox snapshots avoid continuously maintaining cross-client gauges. Locating the metered socket decorator in `writer.go` preserves one production socket-output owner and fixed, label-free metrics.
  Date/Author: 2026-07-27 / Codex.

- Decision: Stop accepting through an idempotent listener wrapper before draining writers, then let `http.Server.Shutdown` finish ordinary HTTP cleanup with the same fifteen-second context.
  Rationale: explicit listener closure makes shutdown ordering visible and prevents new work before client sealing. Idempotent closure avoids treating the HTTP server's expected second close as an operational error, while writer shutdown remains parallel across clients and never introduces a non-writer forced socket close.
  Date/Author: 2026-07-27 / Codex.

## Outcomes & Retrospective

Stage 1 is complete. The bounded outbox, validated configuration, sole writer, client lifecycle, registration ownership, producer migration, browser application gate, aggregate observability, and bounded process shutdown are implemented and demonstrated by normal, repeated, integration, and race-detector tests. The implementation is tracked through user-owned commits `863086b`, `253c5f9`, `9b4a9d1`, `914e9ab`, `09292ed`, and `59d2c00`, followed by Codex-owned commits `856d52a`, `c2d040e`, `98f1012`, and `d60c7f1`.

The measured behavior matches the Purpose section. A blocked writer cannot delay a healthy zone recipient or the broadcast caller; accepted frames retain FIFO order and exact accounting; every current producer only admits immutable encoded bytes; queue overflow terminates only the affected connection; and one writer owns data and close output. The browser applies no post-snapshot delta before its asynchronous baseline. Metrics expose only fixed aggregate enqueue, rejection, queue, writer, and write fields. Shutdown race tests keep wake channels open, complete every responsive writer, and report an intentionally blocked writer at the deadline; the live process delivered `StatusGoingAway` with `server shutting down` and exited without a second socket closer.

The four combat action-six failures recorded in the dated Stage 1 evidence were fixed later by commit `5d3a876`. They are not a current repository limitation; `go test ./...` now passes every package.

At Stage 1 completion, the outbox was volatile and neither disconnect nor process shutdown saved runtime player mutations. Gate P, completed afterward in `.agent/12-message-delivery-persistence-gate.md`, superseded that limitation by transferring final snapshots to the persistence coordinator during disconnect and shutdown. The outbox itself remains deliberately volatile: terminal delivery failure ends the connection, and the current roadmap requires a completely fresh game session through character selection instead of reusing delivery state.

All Stage 1 milestones are complete. Future maintenance should preserve the measured slow-reader behavior, race safety, queue accounting, writer lifecycle, browser ordering proof, and metrics contract. Stage 2 owns the disconnection modal, complete cleanup of the old `GameClient`, fresh character-selection login, loot-bearing `world_snapshot`, and snapshot-before-routing activation.

## Context and Orientation

The Go server lives under `server`. `server/cmd/game-server/main.go` constructs world state, starts `Server.StartGameLoop` with a signal-cancelled process context, registers HTTP routes on an explicit `http.Server`, and performs bounded SIGINT/SIGTERM shutdown. The authoritative simulation tick is `server/internal/transport/gameloop.go::StartGameLoop`, which runs every 100 milliseconds and emits monster, combat, loot, and progression messages.

The realtime transport lives in `server/internal/transport`. `websocket.go::WebsocketHandler` accepts one `github.com/coder/websocket.Conn`, registers a `Client`, writes a welcome message, and then acts as that connection’s sole reader. A “reader” here is the goroutine that receives browser commands. Stage 1 does not add an inbound queue or parallel command executor; the existing reader continues calling handlers serially.

`server.go::Client` contains the connection, player identity, access token, persistence authorization, and the delivery ownership fields; Milestone 3 removed the obsolete `WriteMu`. `client_delivery.go` provides graceful seal, terminal abort escalation, a mutex-consistent close snapshot, client-owned writer execution, once-only completion publication, and context-bounded waiting. `RegisterClient` constructs the configured outbox and completion channel and starts the writer before adding the client to recipient maps; `UnregisterClient` removes that visibility before sealing it. `Server.EnqueueJSON` marshals one direct response and admits it without waiting for capacity, while broadcast methods detach recipients, marshal once, and enqueue the same immutable bytes to each outbox. The writer is now the only production socket-output owner.

The new `server/internal/transport/outbox.go` is a complete socket-independent Stage 1 outbox primitive tracked in `863086b`. An “outbox” is volatile per-connection memory holding already encoded WebSocket text-frame bytes until the writer sends them. It has a fixed ring, entry/byte/frame/age limits, open/sealed/aborted states, a capacity-one wake channel, limit validation, construction, terminal clearing, `TryEnqueue`, blocking cancellable `Dequeue`, idempotent `Seal`, public `Abort`, and consistent `Stats`. A “ring” is a fixed slice reused in a circle: `head` identifies the oldest occupied slot and `(head + count) % len(slots)` identifies the next tail. Its complete Milestone 1 behavior is covered by `server/internal/transport/outbox_test.go`.

`server/internal/transport/delivery_config.go`, tracked in `253c5f9`, defines `WriterConfig`, `DeliveryConfig`, bounded defaults, complete validation, and the five strict environment overrides. Its slice 2A characterization in `delivery_config_test.go` is tracked in `9b4a9d1`. Commit `09292ed` makes `main` parse it once, makes the explicit server constructor validate it again, and stores the copied value on `Server`. Registration now uses that validated copy to construct every outbox and configure every writer.

A “terminal” outbox cannot recover. This is correct for Stage 1 because a failed enqueue means an ordered frame is missing. A new writer opening capacity later cannot restore that frame. Aborting clears queued references, wakes the writer, and eventually closes the associated socket.

The pure writer and its fake-socket characterization are tracked in `914e9ab`. One invocation drains one outbox and writes only its supplied `clientSocketWriter`. It creates a fresh context with the configured deadline for each data frame, never retries a failed write, and aborts and clears the outbox after an unknown or partial write failure. At exit it performs exactly one graceful `Close` when the data transport remains usable, or chooses `CloseNow` immediately when a data write has already failed or timed out. Commit `59d2c00` connects it to Client-owned close/completion state through `runWriter`, and 2C.3 production registration now starts that method once before publishing the client.

Current messages are Go structs in `server/internal/protocol`. Stage 1 does not change their wire shapes. Direct enqueue marshals one message once. Each broadcast marshals once before iterating recipients, and every selected outbox receives a reference to the same immutable byte slice. Clearing one outbox drops only its slice reference and never modifies shared bytes.

The browser client lives under `client/src/game-new`. `network/GameConnection.ts` parses each WebSocket text event once, measures its UTF-8 bytes, and submits the parsed value to `ServerMessageApplicationGate`. The gate invokes ordinary `GameClient.handleServerMessage` branches immediately, but retains later messages while the snapshot branch awaits `GameScene.applyWorldSnapshot` and its possible zone-map fetch. The fixed connection-local limits are 256 retained messages and 2 MiB retained raw bytes. Terminal application or admission failure closes that socket and surfaces connection error; explicit and socket close dispose retained values so an old promise cannot apply them later. It does not add authoritative entity revisions or the Stage 2 terminal-session user experience and fresh-login bootstrap.

“Queue age” means how long the oldest queued frame has waited since enqueue. It is distinct from the writer’s socket deadline, which bounds one in-progress network write. “Graceful seal” means reject new enqueues but drain already accepted frames before closing. “Abort” means reject new enqueues, discard queued frames, and close because delivery is no longer safe. “High-cardinality label” means a metric dimension with many possible values, such as player ID or connection ID; Stage 1 metrics use only fixed aggregate fields.

## Scope Boundaries

This plan includes one bounded FIFO outbox per WebSocket connection; exact entry, queued-byte, frame-size, and oldest-age enforcement; nonblocking admission; one writer and one close path; per-write deadlines; immutable pre-encoded JSON; encode-once fan-out; slow-reader isolation; safe concurrent enqueue/seal/abort; connection and process writer shutdown; aggregate queue/write metrics; and browser snapshot-before-delta application.

This plan did not add autosave, dirty revisions, save coalescing, retry/backoff, compare-and-set persistence, crash-loss guarantees, or disconnect saving; Gate P implemented those persistence responsibilities afterward. It did not expand `world_snapshot`, add loot to its baseline, clear the complete old game session, present the disconnection modal, or create a fresh login session. It also did not add player/entity revisions, tombstones, stale-state rejection, or authoritative mutation ordering.

This plan did not add delivery metadata, latest-state replacement, an ephemeral lane, TTL dropping, priority, fair scheduling, a global memory budget, or split combat state from presentation effects. It did not add quadrant-based recipient selection, per-connection visible sets, complete visibility entry, visibility exit and purge, or spatial fan-out cohorts beyond encoding the already selected recipient group once.

This plan did not add an inbound reader-to-executor queue, size/rate admission, command IDs, payload hashes, duplicate-result caches, cross-connection command state, or automatic command retries. It never retries a failed WebSocket write. It does not describe queue admission as browser delivery or any behavior as exactly once.

## Interfaces and Dependencies

Use only the Go standard library and the existing `github.com/coder/websocket v1.8.14`. Do not add a server metrics dependency. Use `encoding/json` to marshal outbound messages, `websocket.Conn.Write` with `websocket.MessageText` in the sole writer, `sync` and `sync/atomic` for bounded state and aggregate counters, and contexts for cancellation and deadlines.

In `server/internal/transport/outbox.go`, retain or define these core interfaces:

    type OutboxLimits struct {
        MaxEntries    int
        MaxBytes      int
        MaxFrameBytes int
        MaxAge        time.Duration
    }

    type outboundFrame struct {
        payload    []byte
        enqueuedAt time.Time
    }

    func validateLimits(OutboxLimits) error
    func newOutbox(OutboxLimits) (*outbox, error)
    func (o *outbox) TryEnqueue(payload []byte) error
    func (o *outbox) Dequeue(ctx context.Context) (outboundFrame, error)
    func (o *outbox) Seal()
    func (o *outbox) Abort(cause error)
    func (o *outbox) Stats() outboxStats

`Dequeue` returns the oldest frame and decrements exact entry and queued-byte accounting. When open and empty it unlocks before waiting on `wake` or `ctx.Done`. When sealed it drains accepted frames and returns `io.EOF` only when empty. When aborted it returns the terminal error immediately. It checks oldest age before returning a frame; a stale head atomically aborts the outbox even when no producer arrives. `Seal` and `Abort` are idempotent. `Stats` returns one mutex-consistent snapshot with state, entries, queued bytes, and oldest age.

In `server/internal/transport/delivery_config.go`, define:

    type WriterConfig struct {
        WriteTimeout time.Duration
    }

    type DeliveryConfig struct {
        Outbox OutboxLimits
        Writer WriterConfig
    }

    func DefaultDeliveryConfig() DeliveryConfig
    func DeliveryConfigFromEnv() (DeliveryConfig, error)

Defaults are 256 entries, 2,097,152 queued bytes, 1,048,576 frame bytes, two seconds oldest age, and a two-second data-write deadline. Environment overrides are `NAHUIN_WS_OUTBOX_MAX_ENTRIES`, `NAHUIN_WS_OUTBOX_MAX_BYTES`, `NAHUIN_WS_MAX_FRAME_BYTES`, `NAHUIN_WS_OUTBOX_MAX_AGE`, and `NAHUIN_WS_WRITE_TIMEOUT`. Integer variables use base-ten positive integers. Durations use Go duration strings such as `750ms` or `3s`. Invalid overrides fail startup with a field-specific error; they never silently become unlimited or fall back to defaults.

Preserve the existing `NewServer` helper for tests by making it use `DefaultDeliveryConfig`. Add a constructor or internal helper that accepts a validated `DeliveryConfig` for `main` and focused tests. Do not make every connection reparse environment variables.

In `server/internal/transport/writer.go`, define a small test seam equivalent to:

    type clientSocketWriter interface {
        Write(context.Context, websocket.MessageType, []byte) error
        Close(websocket.StatusCode, string) error
        CloseNow() error
    }

The real `*websocket.Conn` satisfies it. The writer loop accepts or owns one outbox, one socket writer, one `WriterConfig`, one fixed close request, and server metrics. It is the only production caller of those socket output methods.

Extend `Client` with its outbox, writer completion channel, and mutex-protected close request. Provide lifecycle operations equivalent to:

    func (c *Client) RequestGracefulClose(code websocket.StatusCode, reason string)
    func (c *Client) AbortDelivery(cause error, code websocket.StatusCode, reason string)
    func (c *Client) WaitWriter(ctx context.Context) error

Names may vary if a clearer package-local API emerges, but the behavior may not. The first graceful request records a fixed status/reason and seals. Abort may escalate a seal, records the terminal fixed reason, aborts the outbox, and causes the writer to close. Reasons are fixed strings under the WebSocket 125-byte limit. No gameplay or request goroutine calls `Conn.Write`, `Conn.Close`, or `Conn.CloseNow`.

Replace `WriteJSON` with enqueue-oriented APIs:

    func (s *Server) EnqueueJSON(client *Client, message any) error
    func (s *Server) enqueueEncoded(client *Client, payload []byte) error

Keep the existing recipient-selection APIs where useful, but make `BroadcastJSON`, `WriteJSONToPlayer`, `BroadcastJSONToZone`, and `BroadcastJSONToZoneExcept` marshal once per call and enqueue the same immutable bytes to all selected clients. Rename `WriteJSONToPlayer` if needed so no production API claims synchronous delivery.

In `server/internal/transport/delivery_metrics.go`, define a server-owned metrics object with atomic fixed counters for enqueue attempts, accepted frames, rejection causes, write attempts, successful writes, write failures, write timeouts, and active writers. The HTTP snapshot also copies current clients, calls each outbox `Stats`, and aggregates current entries, queued bytes, and maximum current oldest age. Expose a GET-only `Server.DeliveryMetricsHandler` at `/debug/delivery-metrics`. Its JSON contains only fixed aggregate fields and no maps keyed by message, player, zone, entity, or connection identifiers.

On the browser, create `client/src/game-new/network/ServerMessageApplicationGate.ts`. It accepts parsed `ServerMessage` values plus their raw UTF-8 byte size, applies ordinary messages immediately while no snapshot is pending, and buffers later arrivals only while a `world_snapshot` application promise is unresolved. The gate preserves FIFO order, has explicit limits of 256 pending messages and 2,097,152 pending raw bytes, and enters a terminal state on overflow or application failure. A terminal callback closes the current WebSocket and reports connection error. It adds no authoritative entity ordering, terminal-session UI, fresh-login bootstrap, or cross-connection state.

Change `GameConnectionOptions.onMessage` to return `void | Promise<void>` and route raw incoming text through the gate. Change `GameClient.handleServerMessage` so the snapshot branch returns and is awaited through `applyWorldSnapshot`; ordinary branches retain current behavior. The gate’s unit test must not require Pixi or a real WebSocket.

## Plan of Work

### Milestone 1: Complete and prove the bounded FIFO outbox

Milestone status: complete as of 2026-07-27 04:46Z. Retain the following contract and validation as the characterization baseline while integrating the outbox into later milestones.

Continue with the existing tracked `server/internal/transport/outbox.go`; do not replace it wholesale or lose the user-authored learning progress. Keep it formatted, normalize error names, and document that methods ending in `Locked` require `o.mu`. Preserve the validated fixed ring, immutable payload reference, capacity-one wake channel, terminal limit failure, injected clock, and proven `Dequeue`.

Implement `Dequeue`, `Seal`, `Abort`, and `Stats` according to the interfaces above. `Dequeue` must inspect state and queue while holding the mutex, remove at most one frame in O(1), zero the released slot, update head/count/bytes exactly, and unlock before waiting. It checks the head’s age using the injected clock before removal. A stale frame calls the locked abort path and returns an error for which `errors.Is(err, ErrOutboxAborted)` and `errors.Is(err, ErrOutboxTooOld)` are both true.

`Seal` changes open to sealed, wakes a waiting dequeue, and preserves queued frames. It does nothing when already sealed or aborted. `Abort` changes open or sealed to aborted, preserves the first terminal cause, clears queued references and accounting, and wakes the waiter. Repeated calls never panic or replace diagnostic evidence. `Stats` returns zero oldest age for an empty queue and never exposes payloads.

Create `server/internal/transport/outbox_test.go` before integrating a socket. Use tiny limits and an injected controllable clock. Prove valid and every invalid configuration, successful empty-to-nonempty wake, FIFO order, wraparound, exact count and bytes after every enqueue/dequeue, frame/entry/byte/age terminal failures, `errors.Is` behavior, context-cancelled empty dequeue, sealed drain followed by `io.EOF`, aborted immediate return and clearing, repeated seal/abort, immutable shared payload references, concurrent producers, and concurrent enqueue/seal/abort. Never use sleeps to advance queue age; advance the fake clock.

At the end of this milestone, the outbox is a socket-independent, race-tested primitive. It is still not connected to `Client`, and synchronous socket behavior remains unchanged.

Run from `server`:

    gofmt -w internal/transport/outbox.go internal/transport/outbox_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(NewOutbox|TryEnqueue|Dequeue|Seal|Abort|Stats|Outbox)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport \
      -run 'Test(NewOutbox|TryEnqueue|Dequeue|Seal|Abort|Stats|Outbox)'

Expect both focused commands to pass. Record the exact test names and output in `Progress` and `Artifacts and Notes`.

### Milestone 2: Add configuration, the sole writer, and connection lifecycle

Milestone status: complete as of 2026-07-27 18:31Z. Slice 2A is tracked through `9b4a9d1`, slice 2B through `914e9ab`, slice 2C.1 through `09292ed`, slice 2C.2 through `59d2c00`, and slice 2C.3 through `856d52a`. Registration initializes a validated outbox and completion channel, starts exactly one client-owned writer, and only then publishes the client.

Create `server/internal/transport/delivery_config.go` and its tests. Implement the exact defaults and environment names in `Interfaces and Dependencies`. Parse once at startup and reject invalid values. Preserve `NewServer` for existing tests with default configuration; add a validated construction path used by `server/cmd/game-server/main.go`.

Create `server/internal/transport/writer.go` and focused tests with a fake `clientSocketWriter`. Extend `Client` and `RegisterClient` so every registered connection has a validated outbox, writer completion channel, and one writer started before the client becomes visible to broadcast producers or receives the welcome enqueue. There must be no state in which a registered client can accept frames without a running writer.

The writer loops on `Dequeue`. For each frame, it creates a fresh `context.WithTimeout` using `WriterConfig.WriteTimeout`, calls `Write(..., websocket.MessageText, frame.payload)`, cancels the context immediately after the call, records metrics, and continues only on success. It never requeues or retries. A sealed-and-drained `io.EOF`, a deliberate backpressure abort while the socket is still writable, or a server-going-away request uses one graceful `Conn.Close` with the selected fixed status and reason. A data-write timeout or other data-write failure chooses `Conn.CloseNow` immediately because another graceful output attempt is not trustworthy. The writer closes `writerDone` exactly once and decrements active-writer metrics exactly once.

Implement client close requests so the duplicate-session path can enqueue its failure, request `StatusPolicyViolation` with reason `character already online`, and let the writer drain before closing. Backpressure uses `StatusPolicyViolation` and fixed reason `client too slow`. Server shutdown uses `StatusGoingAway` and `server shutting down`. An unrecoverable writer error uses `StatusInternalError` and `delivery failed`. Do not put raw internal errors or player data in close reasons.

Test successful ordered writes, a fresh deadline for every frame, no retry after a partial/unknown write failure, timeout classification, graceful sealed drain, terminal backpressure close, immediate `CloseNow` selection after a failed data write, close idempotence, completion signalling, and no goroutine leak. Use channels in the fake writer to block and release deterministically; do not use long sleeps.

At the end of this milestone, one client/outbox/writer lifecycle is proven in isolation. Existing server producers may still use synchronous `WriteJSON` until Milestone 3, so do not claim slow-client isolation yet.

Run from `server`:

    gofmt -w cmd/game-server/main.go \
      internal/transport/client_delivery.go \
      internal/transport/client_delivery_test.go \
      internal/transport/client_registration_test.go \
      internal/transport/delivery_config.go \
      internal/transport/delivery_config_test.go \
      internal/transport/writer.go internal/transport/writer_test.go \
      internal/transport/server.go internal/transport/server_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig|NewServer|ClientWriter|ClientClose|ClientRegistration)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport \
      -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig|NewServer|ClientWriter|ClientClose|ClientRegistration)'
    GOCACHE=/tmp/nahuin-go-cache go test ./cmd/game-server -run '^$'

Expect all focused tests to pass and the race detector to report no races.

### Milestone 3: Migrate server producers and prove slow-client isolation

Milestone status: complete as of 2026-07-27 19:27Z and tracked in `c2d040e`. Producer migration, its direct tests, and its real WebSocket integration are complete.

Replace `Server.WriteJSON` with `EnqueueJSON` and an encoded-payload helper. Update every direct handler return, welcome/pong/echo, private response, global broadcast, player-targeted delivery, and zone broadcast. Handler errors now mean encoding failure, terminal outbox admission failure, or closed connection; update logs so they do not call queue admission a completed write.

For direct responses, call `json.Marshal` before enqueue. For broadcasts, select a detached client slice under `clientsMu`, release that lock, marshal exactly once, and enqueue the same immutable bytes to each outbox. Continue processing healthy recipients when one recipient aborts. Do not hold `clientsMu`, the world lock, or any gameplay lock while marshaling or enqueueing.

Remove `Client.WriteMu` after the audit proves no caller needs it. Replace `rejectDuplicatePlayerSession`’s direct `Conn.Close` with enqueue plus a graceful close request. Ensure unregister removes the client from recipient maps before aborting or sealing so new broadcasts cannot target a departing client. Cleanup waits for writer completion with a bounded context and never closes the outbox wake channel.

Add an encoder test using a value with a counting `MarshalJSON` method: a broadcast to multiple clients must invoke it once. Prove each recipient sees the same bytes in FIFO order without mutating the shared slice. Add a deterministic slow-reader integration test with two registered clients: one fake socket writer blocks, the other remains writable, repeated broadcasts return promptly, the healthy client receives a sentinel in order, the slow outbox reaches a terminal limit, and no producer waits for the slow writer. Exercise a production broadcast path used by `StartGameLoop`, not only `TryEnqueue` directly.

Add a real `httptest` WebSocket integration covering welcome, enter-world snapshot, a subsequent message, and writer-owned close. Retain every existing transport behavior and message wire shape. Do not assert that enqueue success means the browser applied the frame.

At the end of this milestone, the authoritative simulation and request handlers never perform socket data I/O. A slow connection cannot delay another connection or a broadcast caller, and every current accepted frame remains FIFO.

Run from `server` with local-listener permission where required:

    gofmt -w internal/transport/server.go \
      internal/transport/websocket.go \
      internal/transport/websocket_handlers.go \
      internal/transport/gameloop.go \
      internal/transport/writer.go \
      internal/transport/*_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport

Audit production source from the repository root:

    rg -n 'wsjson\\.Write|\\.Conn\\.Write|\\.Conn\\.Close|\\.Conn\\.CloseNow' \
      server/internal/transport server/cmd/game-server \
      -g '!**/*_test.go'
    rg -n 'WriteMu|WriteJSON\\(' server/internal/transport \
      -g '!**/*_test.go'

The first search may identify only the sole writer’s data write/close methods; `wsjson.Read` remains legal in the reader. The second search must return no production matches.

### Milestone 4: Gate browser deltas behind snapshot application

Milestone status: complete as of 2026-07-27 19:31Z and tracked in `98f1012`. The pure gate, connection and `GameClient` integration, and focused tests are complete.

Create the pure bounded gate and tests in `client/src/game-new/network`. Keep the gate independent from Pixi and the browser WebSocket so it can be tested with synthetic messages and manually controlled promises. Ordinary messages apply immediately while no snapshot is pending. Once a `world_snapshot` begins asynchronous application, later arrivals are retained in FIFO order up to 256 entries and 2 MiB of raw UTF-8 input. When the snapshot resolves, drain retained messages in order; if another snapshot appears while draining, await it before crossing later messages.

If application rejects, entry capacity is exceeded, or byte capacity is exceeded, make the gate terminal, discard pending values, close the current socket through `GameConnection`, and surface connection error. Do not continue applying deltas after an incomplete baseline. `close()` and a socket `close` event also dispose the gate so stale promises from an old connection cannot apply messages after teardown.

Change `GameConnection` to measure incoming raw text bytes, parse once, and submit the parsed message and byte count to the gate. Change `GameClient.handleServerMessage` to return a promise for `world_snapshot` and await `applyWorldSnapshot`; keep ordinary handlers synchronous. If post-snapshot tutorial or analytics work can wait on unrelated I/O after the scene baseline has committed, split that post-work so the gate is released immediately after the scene and dependent controllers are coherent. Do not let an unrelated HTTP request create an unbounded inbound backlog.

Tests must prove a delta arriving during a controlled snapshot promise is not applied early, multiple deltas retain arrival order, ordinary messages have no added asynchronous delay, a second snapshot is a barrier, failure and both limits terminate and clear, and dispose prevents late application. Add a focused `GameClient` or extracted-handler test proving `monster_state` cannot apply before `world_snapshot` finishes. Do not add authoritative entity revision fields, automatic command retries, terminal-session recreation, or a complete loot baseline.

At the end of this milestone, socket order and application order agree across asynchronous map loading for the current live connection.

Run from `client`:

    npm test -- --run
    npm run build

Expect every Vitest file to pass and TypeScript plus the Vite production build to succeed. Record the new exact file/test totals in `Progress`.

Audit from the repository root:

    rg -n 'void this\\.applyWorldSnapshot|onMessage: \\(message\\) => this\\.handleServerMessage' \
      client/src/game-new

The unsafe fire-and-forget snapshot invocation must be absent. A callback form is legal only if it returns the promise to the gate.

### Milestone 5: Add aggregate observability and bounded process shutdown

Milestone status: complete as of 2026-07-27 19:50Z. Fixed aggregate metrics, the debug handler, signal-aware process orchestration, client writer drainage, shutdown concurrency tests, full audits, and live endpoint/close observation all pass. No persistence, terminal-session restart, or later inbound-command behavior was added.

Create `delivery_metrics.go` and extend `http.go` with `DeliveryMetricsHandler`. Use fixed `sync/atomic` fields for cumulative counters and compute current queue gauges from a detached snapshot of registered clients plus each outbox’s consistent `Stats`. The JSON must expose active writers, current queued frames, current queued bytes, maximum current oldest age in milliseconds, enqueue attempts, accepted frames, rejections divided into the fixed causes `closed`, `frame_too_large`, `too_old`, `entry_limit`, `byte_limit`, and `aborted`, write attempts, successful writes, timeouts, and other write failures. Do not include dynamic maps or identifiers.

Add GET-only handler tests proving the zero snapshot, known counter increments, live queue aggregation, method rejection, and absence of player or connection identifiers. Register `/debug/delivery-metrics` in `main.go`.

Refactor `main.go` to use `signal.NotifyContext` and an explicit `http.Server`. Give `StartGameLoop` the same cancellable process context. On `SIGINT` or `SIGTERM`, stop the game loop first, stop accepting HTTP work, ask all active clients to close with `StatusGoingAway`, and wait for writer completion within a fixed fifteen-second shutdown context. This covers the two-second data-write deadline plus the library’s internally bounded close handshake. If the context expires, log the number of connections that did not report completion; no non-writer goroutine may call a socket close to force them. Do not call persistence or claim player state was saved.

Add shutdown tests that race broadcast/enqueue with graceful connection shutdown, prove no send-on-closed panic, prove every writer completion channel closes, and run under `-race`. The wake channel remains open for the lifetime of the disposable outbox; lifecycle state, not closing the channel, stops dequeue.

At the end of this milestone, Stage 1 is observable, bounded, race-tested, and operationally shut down without leaked writer goroutines. Runtime player mutations can still be lost on disconnect or process termination; record that limitation in logs, this plan, and the final retrospective.

Run from `server`:

    gofmt -w cmd/game-server/main.go \
      internal/transport/delivery_metrics.go \
      internal/transport/delivery_metrics_test.go \
      internal/transport/http.go internal/transport/http_test.go \
      internal/transport/server.go internal/transport/writer.go \
      internal/transport/*_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go vet ./...

Run the complete server baseline:

    GOCACHE=/tmp/nahuin-go-cache go test ./...

At plan creation this command was expected to retain only the four documented action-six failures in `server/internal/combat`. Every transport, protocol, persistence, world, content, interaction, character, magic, and questflow package had to pass. Any new package or test failure blocked Stage 1 acceptance. Commit `5d3a876` later fixed the four baseline cases, so the current command passes every package.

Start the server from `server` with development-compatible environment configuration:

    GOCACHE=/tmp/nahuin-go-cache go run ./cmd/game-server

In another terminal:

    curl -s http://localhost:8080/healthz
    curl -s http://localhost:8080/debug/delivery-metrics

Expect health JSON with status `ok` and delivery JSON containing only aggregate fixed fields. Connect a browser, observe active writer count become one and return to zero after closing, and confirm no player or connection identifier appears.

## Concrete Steps

Work from `/Users/fabiorezende/Documents/gihub/Nahuin-web`. Before every milestone:

    git status --short
    git diff -- server/internal/transport client/src/game-new

At plan creation, the status included the user-authored untracked `server/internal/transport/outbox.go`; it is now tracked in commit `1fcd952`. Preserve unrelated user changes. The user owned all version-control operations through 2C.2, then explicitly authorized Codex to own implementation commits from 2C.3 onward on 2026-07-27.

The milestones describe the required implementation order. The earlier user-directed slice restriction applied through 2C.2; on 2026-07-27 the user explicitly authorized autonomous execution of every remaining milestone. At every stopping point, update `Progress`, `Surprises & Discoveries`, `Decision Log`, `Outcomes & Retrospective`, and the revision note at the bottom. Record exact test output, configuration changes, and any deviation before continuing.

After Milestone 1:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport \
      -run 'Test(NewOutbox|TryEnqueue|Dequeue|Seal|Abort|Stats|Outbox)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport \
      -run 'Test(NewOutbox|TryEnqueue|Dequeue|Seal|Abort|Stats|Outbox)'

After Milestones 2 and 3, run all transport tests and their race form with local-listener permission. After Milestone 4:

    cd ../client
    npm test -- --run
    npm run build

After Milestone 5, run every focused command in `Plan of Work`, the production source audits, and the manual health/metrics observation. Save concise evidence in this plan.

## Validation and Acceptance

Stage 1 is accepted only when all of the following behaviors are demonstrated.

The outbox rejects invalid configuration, retains accepted frames in exact FIFO order across ring wraparound, maintains exact entry and queued-byte counts, enforces maximum frame/entry/bytes/age without blocking for capacity, seals and drains normally, aborts and clears terminally, wakes correctly from data and lifecycle changes, and passes concurrent enqueue/seal/abort under the race detector.

Each registered connection owns one outbox and one writer. The writer is started before producers can target the client, writes each frame once with a fresh deadline, never retries, reports completion, and alone performs every production socket data write and close. A final queued failure is sent before a requested graceful close. A blocked writer cannot delay a healthy recipient or the game-loop broadcast caller. Queue overflow terminates only the slow connection.

Every broadcast marshals once and shares immutable bytes across its current recipient cohort. All existing message types and recipient selection remain unchanged. No production `WriteMu`, `WriteJSON`, `wsjson.Write`, or direct connection close remains outside the sole writer. Handler return values and logs describe enqueue admission, not browser delivery.

The browser never applies a later gameplay message while a preceding world snapshot is still loading or committing its scene baseline. The application gate is bounded and terminal on overflow or snapshot failure. It adds no terminal-session restart, authoritative entity revision, cross-connection state, or complete-baseline claims.

The metrics endpoint reports aggregate fixed counters and live queue gauges, contains no high-cardinality identifiers, and reflects connection, enqueue, queue, and write activity in tests and a manual connection. Graceful process shutdown stops producers, drains or bounds writer exit, and leaks no goroutines under race tests. Logs and this plan explicitly preserve the warning that Stage 1 does not save runtime state on forced disconnect.

All server transport tests and their race run pass. Client tests and production build pass. At Stage 1 acceptance, the full Go suite introduced no failures beyond the four pre-existing combat action-six cases recorded in this plan. Commit `5d3a876` later fixed those cases, and the current full Go suite passes. The production source audits return only the allowed writer socket calls and no unsafe browser snapshot fire-and-forget call.

## Idempotence and Recovery

No database migration, destructive data operation, or external service mutation is part of this plan. Tests create in-memory state, fake writers, local test servers, and cancellable goroutines; every test must close clients and wait for writer completion so repeated runs do not leak ports or goroutines.

If a milestone fails, retain the last passing tests and repair the smallest layer before continuing. The outbox is independent of sockets, the writer is testable through its interface, and server migration occurs only after both pass. Do not restore synchronous socket writes as a fallback after producer migration; fix the isolated layer or temporarily keep the old path only until the same milestone’s tests are green, then remove it before claiming completion.

If a slow-reader integration test hangs, cancel its context and release fake-writer channels in test cleanup before rerunning. Do not solve flakiness with long sleeps or by weakening limits. `CloseNow` is selected before closure when a data write has already failed; it is not a reliable interrupt for an already-running library `Close`. If a graceful handshake unexpectedly exceeds the fifteen-second process budget, record the unfinished writer and investigate rather than adding a second socket closer.

Environment override parsing is safe to repeat. Invalid values fail startup and leave no state behind. Remove an invalid variable or set a valid positive value and rerun. Use `/tmp/nahuin-go-cache` when the default Go cache is inaccessible.

The current `outbox.go` and its complete Milestone 1 tests are user-authored and agent-assisted work tracked through commit `863086b`. The delivery configuration implementation is tracked in `253c5f9`, its direct tests in `9b4a9d1`, the pure writer and direct tests in `914e9ab`, 2C.1 startup/server configuration wiring in `09292ed`, 2C.2 Client lifecycle ownership in `59d2c00`, 2C.3 registration integration in `856d52a`, Milestone 3 producer isolation in `c2d040e`, Milestone 4 browser ordering in `98f1012`, and Milestone 5 observability/shutdown in `d60c7f1`. Never delete or overwrite these files wholesale. Use incremental edits, inspect `git diff`, and preserve unrelated working-tree changes. Codex is authorized to stage and commit ExecPlan 11 work from 2C.3 onward, but must not push or open a pull request unless the user asks.

## Artifacts and Notes

Plan-creation server baseline:

    $ cd server
    $ go test ./internal/transport
    ok   nahuin/server/internal/transport

Plan-creation full Go exception:

    --- FAIL: TestEveryWeaponLessonCanReachCompletionThroughCombatFacts
        action 6 did not resolve as a damaging hit: []

The failure occurs for exactly `rookguard_axe_fighting_initiation`, `rookguard_sword_fighting_initiation`, `rookguard_club_fighting_initiation`, and `rookguard_distance_fighting_initiation`. It predates Stage 1.

Plan-creation client baseline:

    Test Files  20 passed (20)
    Tests       58 passed (58)
    npm run build
    ✓ built

The build emits the existing warning that the main minified chunk exceeds 500 kB. Stage 1 must not treat that unrelated warning as a delivery failure or add code splitting.

Current Milestone 1 characterization evidence:

    $ cd server
    $ go test ./internal/transport -run 'Test(NewOutbox|TryEnqueue|AbortLocked)'
    ok  	nahuin/server/internal/transport	0.677s
    $ go test -race ./internal/transport -run 'Test(NewOutbox|TryEnqueue|AbortLocked)'
    ok  	nahuin/server/internal/transport	1.450s
    $ go test ./internal/transport
    ok  	nahuin/server/internal/transport	1.032s

The initial evidence above predates `Dequeue`; at that point it intentionally covered only the constructor and enqueue/abort behavior then present.

Current Dequeue evidence:

    $ cd server
    $ go test ./internal/transport -run '^TestDequeue' -count=1 -v
    --- PASS: TestDequeueReturnsFramesFIFOAndUpdatesAccounting
    --- PASS: TestDequeuePreservesFIFOAcrossRingWraparound
    --- PASS: TestDequeueOpenEmptyReturnsContextCancellation
    --- PASS: TestDequeueWakesWhenFrameIsEnqueued
    --- PASS: TestDequeueStaleHeadAbortsAndClears
    PASS
    ok  	nahuin/server/internal/transport	0.572s
    $ go test -race ./internal/transport \
        -run 'Test(NewOutbox|TryEnqueue|AbortLocked|Dequeue)' -count=1
    ok  	nahuin/server/internal/transport	1.470s
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.024s

The Dequeue evidence above predates the final lifecycle methods. It intentionally stopped before public `Seal`, public `Abort`, and `Stats` existed.

Milestone 1 completion evidence:

    $ cd server
    $ go test ./internal/transport \
        -run 'Test(Seal|Abort|Stats|OutboxConcurrent)' -count=1 -v
    --- PASS: TestAbortLockedWithoutCauseIsIdempotentAndSignalsOnce
    --- PASS: TestSealPreservesFramesRejectsEnqueueAndDrainsToEOF
    --- PASS: TestSealWakesBlockedEmptyDequeue
    --- PASS: TestAbortFromSealedClearsAndPreservesFirstCause
    --- PASS: TestAbortOpenWithoutCauseIsIdempotent
    --- PASS: TestAbortWakesBlockedEmptyDequeue
    --- PASS: TestStatsSnapshotsQueueAndLifecycleState
    --- PASS: TestStatsClampsBackwardClockToZero
    --- PASS: TestOutboxConcurrentEnqueueSealAbortAndStats
    PASS
    ok  	nahuin/server/internal/transport	0.714s
    $ go test ./internal/transport \
        -run 'Test(NewOutbox|TryEnqueue|Dequeue|Seal|Abort|Stats|Outbox)' -count=1
    ok  	nahuin/server/internal/transport	0.398s
    $ go test -race ./internal/transport \
        -run 'Test(NewOutbox|TryEnqueue|Dequeue|Seal|Abort|Stats|Outbox)' -count=1
    ok  	nahuin/server/internal/transport	1.474s
    $ go test ./internal/transport \
        -run 'Test(SealWakesBlockedEmptyDequeue|AbortWakesBlockedEmptyDequeue|OutboxConcurrentEnqueueSealAbortAndStats)' \
        -count=50
    ok  	nahuin/server/internal/transport	0.294s
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.026s

These results complete the socket-independent outbox characterization. They do not test a socket writer, client ownership, configuration, producer migration, browser gating, metrics, shutdown, or any later roadmap stage.

Milestone 2 slice 2A configuration evidence:

    $ cd server
    $ go test ./internal/transport \
        -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig)' -count=1
    ok  	nahuin/server/internal/transport	0.260s
    $ go test -race ./internal/transport \
        -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig)' -count=1
    ok  	nahuin/server/internal/transport	1.422s
    $ go test ./internal/transport -run 'TestDeliveryConfigFromEnv' -count=20
    ok  	nahuin/server/internal/transport	0.278s
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.025s

The original configuration evidence covers the standalone 2A contract. Slice 2C.1 below now proves server ownership and startup construction; registration behavior remains unchanged.

Milestone 2 slice 2B writer evidence:

    $ cd server
    $ go test ./internal/transport -run 'TestClientWriter' -count=1
    ok  	nahuin/server/internal/transport	0.580s
    $ go test -race ./internal/transport -run 'TestClientWriter' -count=1
    ok  	nahuin/server/internal/transport	1.449s
    $ go test ./internal/transport -run 'TestClientWriter' -count=50
    ok  	nahuin/server/internal/transport	0.289s
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.205s
    $ git diff --check
    $ gofmt -d internal/transport/writer.go internal/transport/writer_test.go

The empty formatting outputs indicate clean diffs and canonical Go formatting. The writer suite uses an in-memory, mutex-protected fake socket and channel/context observation rather than a real listener or timing sleeps. It proves the standalone 2B contract; 2C.2 supplies Client-owned outbox, close, and completion state, and 2C.3 initializes and starts it during registration. Existing producers still call synchronous `WriteJSON`, and delivery metrics remain future Milestone 5 work.

Milestone 2 slice 2C.1 server configuration ownership evidence:

    $ cd server
    $ go test ./internal/transport \
        -run 'TestNewServer(UsesDefaultDeliveryConfig|WithDeliveryConfig)' -count=1
    ok  	nahuin/server/internal/transport	0.643s
    $ go test -race ./internal/transport \
        -run 'TestNewServer(UsesDefaultDeliveryConfig|WithDeliveryConfig)' -count=1
    ok  	nahuin/server/internal/transport	1.527s
    $ go test ./internal/transport \
        -run 'TestNewServer(UsesDefaultDeliveryConfig|WithDeliveryConfig)' -count=50
    ok  	nahuin/server/internal/transport	0.579s
    $ go test ./cmd/game-server -run '^$'
    ?   	nahuin/server/cmd/game-server	[no test files]
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.619s
    $ git diff --check
    $ gofmt -d cmd/game-server/main.go \
        internal/transport/server.go internal/transport/server_test.go

The empty formatting outputs indicate canonical formatting and a clean diff. These tests prove that the compatibility constructor always uses defaults rather than ambient delivery variables, the explicit constructor stores the exact validated value and supplied state/registry, invalid outbox and writer values return a nil server with preserved sentinel causes, and invalid construction does not initialize NPCs in the supplied state. They do not yet prove per-client ownership or writer startup.

Milestone 2 slice 2C.2 client lifecycle evidence:

    $ cd server
    $ go test ./internal/transport -run 'TestClientClose' -count=1
    ok  	nahuin/server/internal/transport	0.737s
    $ go test -race ./internal/transport -run 'TestClientClose' -count=1
    ok  	nahuin/server/internal/transport	1.445s
    $ go test ./internal/transport -run 'TestClientClose' -count=50
    ok  	nahuin/server/internal/transport	0.389s
    $ go test ./internal/transport \
        -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig|NewServer|ClientWriter|ClientClose)' \
        -count=1
    ok  	nahuin/server/internal/transport	0.275s
    $ go test -race ./internal/transport \
        -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig|NewServer|ClientWriter|ClientClose)' \
        -count=1
    ok  	nahuin/server/internal/transport	1.557s
    $ go test ./cmd/game-server -run '^$'
    ?   	nahuin/server/cmd/game-server	[no test files]
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.290s
    $ git diff --check
    $ gofmt -d internal/transport/server.go \
        internal/transport/client_delivery.go \
        internal/transport/client_delivery_test.go

The lifecycle suite proves normal default close selection, unstarted-writer detection, first graceful request and FIFO-preserving seal, abort from open, abort escalation over sealing, first terminal cause/reason preservation, client-owned writer completion, repeatable result observation, bounded wait cancellation, once-only completion, and concurrent request/snapshot/completion safety. It manually initializes disposable clients so it remains a direct unit suite; the following 2C.3 suite proves production registration ownership.

Milestone 2 slice 2C.3 registration integration evidence:

    $ cd server
    $ go test ./internal/transport -run 'TestClientRegistration'
    ok  	nahuin/server/internal/transport	0.700s
    $ go test ./internal/transport -run 'TestClientRegistration' -count=50
    ok  	nahuin/server/internal/transport	1.484s
    $ go test -race ./internal/transport -run 'TestClientRegistration'
    ok  	nahuin/server/internal/transport	1.613s
    $ go test ./internal/transport \
        -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig|NewServer|ClientWriter|ClientClose|ClientRegistration)'
    ok  	nahuin/server/internal/transport	0.323s
    $ go test -race ./internal/transport \
        -run 'Test(DefaultDeliveryConfig|DeliveryConfig|ValidateDeliveryConfig|NewServer|ClientWriter|ClientClose|ClientRegistration)'
    ok  	nahuin/server/internal/transport	1.583s
    $ go test ./cmd/game-server -run '^$'
    ?   	nahuin/server/cmd/game-server	[no test files]
    $ go test ./internal/transport
    ok  	nahuin/server/internal/transport	1.116s
    $ go test -race ./internal/transport
    ok  	nahuin/server/internal/transport	5.805s
    $ git diff --check

The registration tests use the same mutex-protected in-memory fake socket as the pure writer suite. They prove that the exact server-owned limits and timeout reach a newly registered client, the outbox and completion channel exist in the open state, the writer is launched before recipient publication, unregistration removes both recipient maps before the writer closes, an accepted frame drains before one normal close, repeated unregister and wait are idempotent, and 32 concurrent registrations with two unregister attempts each still produce exactly one write and one close per client. The complete transport normal and race suites required local-listener access for their existing `httptest` coverage and pass with it. At this checkpoint, a repository-wide `go test ./...` still reported only the four documented action-six failures under `internal/combat`; they predated and were unrelated to message delivery. Commit `5d3a876` subsequently fixed them.

Milestone 3 producer migration evidence:

    $ cd server
    $ go test ./internal/transport \
        -run 'Test(BroadcastJSON|WebsocketDelivery)' -count=1
    ok  	nahuin/server/internal/transport	0.630s
    $ go test -race ./internal/transport \
        -run 'Test(BroadcastJSON|WebsocketDelivery)' -count=1
    ok  	nahuin/server/internal/transport	1.629s
    $ go test ./internal/transport \
        -run 'Test(BroadcastJSON|WebsocketDelivery)' -count=50
    ok  	nahuin/server/internal/transport	1.132s
    $ go test ./internal/transport
    ok  	nahuin/server/internal/transport	1.047s
    $ go test -race ./internal/transport
    ok  	nahuin/server/internal/transport	4.804s
    $ rg -n 'wsjson\\.Write|\\.Conn\\.Write|\\.Conn\\.Close|\\.Conn\\.CloseNow' \
        server/internal/transport server/cmd/game-server -g '!**/*_test.go'
    $ rg -n 'WriteMu|WriteJSON\\(' server/internal/transport \
        -g '!**/*_test.go'

Both audits are empty. The focused suite proves two broadcasts call `MarshalJSON` once each and place the same immutable backing bytes in both recipient rings in FIFO order. Its slow-reader test blocks one production writer, fills only that client’s three-entry outbox, observes terminal entry-limit clearing and the fixed `client too slow` close, and receives all six ordered frames on the healthy writer without a broadcast call waiting. The real local WebSocket test receives welcome, world snapshot, and pong before observing a writer-owned going-away close.

Milestone 4 browser application evidence:

    $ cd client
    $ npm test -- --run src/game-new/network/ServerMessageApplicationGate.test.ts
    Test Files  1 passed (1)
    Tests       8 passed (8)
    $ npm test -- --run
    Test Files  21 passed (21)
    Tests       66 passed (66)
    $ npm run build
    ✓ 820 modules transformed.
    ✓ built in 3.10s
    $ rg -n 'void this\\.applyWorldSnapshot|onMessage: \\(message\\) => this\\.handleServerMessage' \
        client/src/game-new
    client/src/game-new/GameClient.ts:254:      onMessage: (message) => this.handleServerMessage(message)

The remaining audit match is the legal callback form that returns `handleServerMessage`’s snapshot promise to the gate; the unsafe `void this.applyWorldSnapshot` form is absent. The focused suite uses manually controlled promises and no Pixi or real WebSocket. It proves ordinary synchronous application, snapshot-before-monster ordering, FIFO drain, a second snapshot barrier, terminal failure and both limits, exact production defaults, and disposal against stale completion. The build retains only the previously documented large-chunk warning.

Milestone 5 observability and shutdown evidence:

    $ cd server
    $ go test ./internal/transport \
        -run 'Test(DeliveryMetrics|ShutdownClients)' -count=100
    ok  	nahuin/server/internal/transport	3.105s
    $ go test -race ./internal/transport \
        -run 'Test(DeliveryMetrics|ShutdownClients)' -count=20
    ok  	nahuin/server/internal/transport	8.810s
    $ go test ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	1.310s
    $ go test -race ./internal/transport -count=1
    ok  	nahuin/server/internal/transport	5.615s
    $ go vet ./...

The empty vet output is success. Metrics tests prove the all-zero response, every fixed rejection and write outcome, live aggregate frame/byte/oldest-age gauges, GET-only behavior, identifier absence, and active-writer/write lifecycle. Shutdown tests seal and complete sixteen writers, race four broadcasters against twelve client closures while preserving every wake channel, and report an intentionally blocked writer after its caller-supplied deadline. The focused metrics/writer/shutdown suite also passed 20 normal repetitions and five race repetitions after moving the measured socket decorator into the sole writer source path.

Complete server and browser evidence:

    $ cd server
    $ go test ./...
    --- FAIL: TestEveryWeaponLessonCanReachCompletionThroughCombatFacts
        --- FAIL: .../rookguard_axe_fighting_initiation
        --- FAIL: .../rookguard_sword_fighting_initiation
        --- FAIL: .../rookguard_club_fighting_initiation
        --- FAIL: .../rookguard_distance_fighting_initiation
    FAIL	nahuin/server/internal/combat
    ok  	nahuin/server/internal/transport	1.286s

    $ cd ../client
    $ npm test -- --run
    Test Files  21 passed (21)
    Tests       66 passed (66)
    $ npm run build
    ✓ 820 modules transformed.
    ✓ built in 3.74s

At Stage 1 completion, every Go package except the same four plan-creation combat action-six cases passed; no Stage 1 package added a failure. Commit `5d3a876` subsequently fixed those cases, and every package now passes. The browser build retains only the known main-chunk-size warning.

Final source audits:

    $ rg -n 'wsjson\\.Write|\\.Conn\\.Write|\\.Conn\\.Close|\\.Conn\\.CloseNow' \
        server/internal/transport server/cmd/game-server -g '!**/*_test.go'
    $ rg -n 'WriteMu|WriteJSON\\(' server/internal/transport \
        -g '!**/*_test.go'
    $ rg -n 'void this\\.applyWorldSnapshot|onMessage: \\(message\\) => this\\.handleServerMessage' \
        client/src/game-new
    client/src/game-new/GameClient.ts:254:      onMessage: (message) => this.handleServerMessage(message)

The server audits are empty. The sole browser match is the legal promise-returning callback; the unsafe fire-and-forget snapshot form is absent. A broader socket-method audit places all production data and close calls in `writer.go`; the unrelated `http.ResponseWriter.Write` health response remains in `http.go`.

Live process evidence, using development-compatible defaults on `127.0.0.1:18080`:

    $ curl -s http://127.0.0.1:18080/healthz
    {"status":"ok"}
    $ curl -s http://127.0.0.1:18080/debug/delivery-metrics
    {"activeWriters":0,...,"enqueueAttempts":0,"acceptedFrames":0,...}

After opening one WebSocket, the same endpoint reported `activeWriters: 1`, one enqueue attempt, one accepted frame, one write attempt, and one successful write, with every rejection and failure at zero. After disconnect it returned to `activeWriters: 0`. With another connection open, SIGINT logged `stopping server; unsaved runtime player changes may be lost`; the browser observed close code 1001 and reason `server shutting down`, and the process exited without an HTTP double-close warning.

The pre-Milestone 3 unsafe server path was:

    game loop or handler
      -> Server.WriteJSON
      -> Client.WriteMu
      -> wsjson.Write
      -> socket latency

The implemented Stage 1 server path is:

    game loop or handler
      -> json.Marshal
      -> nonblocking Client.outbox.TryEnqueue
      -> sole writer Dequeue
      -> websocket.Conn.Write with deadline

The accepted browser application path is:

    WebSocket event order
      -> bounded snapshot application gate
      -> await world_snapshot map/baseline application
      -> apply later gameplay messages in original order

## Revision Note

2026-07-26 22:23Z: Created the initial complete Stage 1 ExecPlan. It records the partial untracked outbox implementation, current server/client baselines, exact Stage 1 boundaries, five independently verifiable milestones, initial runtime limits, sole-writer and close ownership, bounded browser snapshot gating, aggregate metrics, graceful shutdown, and explicit exclusions for every later roadmap stage. Revise this note whenever the plan changes and explain why.

2026-07-26 22:23Z: Corrected close-path guidance after validating `github.com/coder/websocket` source. A writer now chooses graceful `Close` or immediate `CloseNow` before beginning closure; the plan no longer assumes `CloseNow` can interrupt an in-progress close handshake.

2026-07-26 22:40Z: Added the first Milestone 1 characterization suite for only the outbox behavior currently implemented and recorded passing focused, race, and full transport-package results. Recorded commit `1fcd952` as the user-owned commit containing the initial plan and partial outbox. Also recorded the user’s execution rules for ExecPlan 11: manual and agent work may alternate, agents implement only explicitly requested slices, and all version-control operations remain exclusively user-owned.

2026-07-27 04:28Z: Updated Milestone 1 after the user implemented and formatted `Dequeue`. Added direct FIFO, wraparound, accounting, cancellation, wake, and stale-head tests; recorded their focused, race, and full transport-package results; recorded the user-owned prior test commit `b25e4f8`; and narrowed the remaining outbox work to `Seal`, public `Abort`, `Stats`, and lifecycle concurrency coverage.

2026-07-27 04:46Z: Marked Milestone 1 complete after the user implemented `outboxStats`, locked-helper documentation, `Seal`, public `Abort`, and `Stats`. Added lifecycle, statistics, wake, idempotence, terminal-cause, and concurrent enqueue/seal/abort/stats tests; recorded focused, race, 50-run repetition, and full transport-package evidence; recorded the user-owned Dequeue commit `d75573a`; and left Milestones 2 through 5 explicitly open.

2026-07-27 13:21Z: Completed and documented Milestone 2 slice 2A. Recorded user-owned commits `863086b` for the final outbox milestone and `253c5f9` for production delivery configuration; added direct defaults, override, strict parsing, cross-field, and validation tests; recorded focused, race, 20-run repetition, and full transport-package evidence; kept Milestone 2 open; and identified the pure fake-socket-tested writer as the next user-directed slice.

2026-07-27 15:55Z: Completed and documented Milestone 2 slice 2B after the user implemented the pure writer. Recorded user-owned commit `9b4a9d1` for the 2A configuration tests; added deterministic fake-socket coverage for FIFO text writes, fresh deadline contexts, blocked-write queue behavior, graceful drainage, terminal close mapping, no-retry write failure, timeout and close-error classification, outbox clearing, exact close-path selection, and cancellation completion; recorded focused, race, 50-run repetition, formatting, and full transport-package evidence; kept Milestone 2 open; and narrowed its next slice to configuration/server wiring plus client lifecycle, completion, and registration ownership.

2026-07-27 17:29Z: Completed and documented Milestone 2 slice 2C.1. Recorded user-owned commit `914e9ab` for the pure writer and its tests; added one-time startup parsing, copied validated server ownership, an explicit error-returning constructor, default-constructor compatibility, and direct constructor tests; recorded focused, race, 50-run repetition, command-compilation, formatting, and full transport-package evidence; kept Milestone 2 open; and narrowed its next user-directed slice to client close-state lifecycle and writer completion ownership before registration integration.

2026-07-27 17:57Z: Completed and documented Milestone 2 slice 2C.2. Recorded user-owned commit `09292ed` for 2C.1; added mutex-protected Client delivery state, graceful first-request preservation, first-abort escalation and preservation, a writer close snapshot, Client-owned writer execution, once-only completion publication, context-bounded waiting, unstarted-writer detection, and direct/concurrent tests; recorded focused, race, 50-run repetition, combined Milestone 2, command-compilation, formatting, and full transport-package evidence; kept Milestone 2 open only for registration initialization and start-before-publication.

2026-07-27 18:31Z: Completed and documented Milestone 2 slice 2C.3 and therefore Milestone 2. Recorded user-owned commit `59d2c00` for 2C.2; changed registration to construct the configured fixed outbox and completion channel, launch one client-owned writer before recipient publication, and use a fakeable internal socket seam without changing the public API; changed unregister to remove recipient visibility before requesting an idempotent graceful seal. Added exact configuration/deadline, drain/close, removal ordering, binding cleanup, repeatability, and 32-client concurrent lifecycle tests; recorded focused, 50-run, focused-race, combined Milestone 2, full transport normal/race, command-compilation, and formatting evidence. Kept all producer migration explicitly in Milestone 3 and recorded that the full Go sweep retains the four pre-existing action-six combat failures.

2026-07-27 19:09Z: Recorded the user’s instruction to resume normal autonomous ExecPlan execution and allow Codex to stage and commit the remaining implementation. This supersedes the earlier slice-by-slice and user-exclusive version-control decisions from 2C.3 onward; Stage 1 scope boundaries and later-roadmap exclusions remain unchanged.

2026-07-27 19:27Z: Completed and documented Milestone 3. Recorded Codex-owned commit `856d52a` for 2C.3; replaced all synchronous server writes with nonblocking pre-encoded enqueue, detached recipient selection from encoding and admission, removed `WriteMu`, made the writer own duplicate-session closure, and bounded handler cleanup. Added deterministic encode-once/shared-byte/FIFO coverage, a blocked-writer production zone-broadcast isolation test, and a real welcome/snapshot/pong/writer-close integration; recorded focused, 50-run, focused-race, full transport normal/race, formatting, and empty production-output audits. Chose context-free enqueue APIs and a twelve-second ordinary handler cleanup budget while leaving browser ordering to Milestone 4.

2026-07-27 19:31Z: Completed and documented Milestone 4. Recorded Codex-owned commit `c2d040e` for Milestone 3; added the pure 256-entry/2-MiB application gate, exact UTF-8 measurement and parse-once connection routing, promise-returning snapshot dispatch, close/dispose invalidation, and an error-handled split for unrelated first-login presentation work. Added eight deterministic promise-controlled tests covering immediate ordinary application, snapshot/monster order, FIFO and a second barrier, rejection, entry/byte limits, defaults, and disposal; recorded all 21 files/66 tests, the successful TypeScript/Vite build, and the legal remaining callback audit match. Kept terminal-session restart, authoritative entity revisions, semantic delivery, spatial interest, bounded commands, and baseline expansion excluded.

2026-07-27 19:50Z: Completed and documented Milestone 5 and Stage 1. Recorded Codex-owned commit `98f1012` for Milestone 4; added atomic fixed-schema delivery counters, detached live outbox gauges, a GET-only debug endpoint, active-writer and write instrumentation in the sole writer path, signal-aware game-loop/HTTP orchestration, parallel client graceful closure, deadline reporting, and an idempotent listener close boundary. Added deterministic metrics and shutdown tests, including repeated and race-detector stress; recorded clean transport normal/race suites and vet, the unchanged four-failure combat baseline, the 21-file/66-test client pass and production build, empty server audits, the legal browser callback audit, and live metrics plus close-code/reason evidence. Restated that shutdown does not save runtime state and kept every later roadmap stage excluded.

2026-07-27 19:51Z: Recorded Codex-owned commit `d60c7f1` for the complete Milestone 5 implementation, tests, and acceptance evidence. ExecPlan 11 now has no open implementation milestone; subsequent work belongs to a later roadmap stage. The independently tracked combat baseline failures mentioned at completion were subsequently fixed by commit `5d3a876`.
