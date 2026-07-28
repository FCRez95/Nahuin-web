# Make every terminated game connection restart from a fresh session

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 2, “Terminal session restart,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md` and the completed runtime persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, but it repeats the relevant contracts here so a contributor can execute this plan from the current working tree without prior conversation.


## Purpose / Big Picture

After this work, a browser whose realtime connection becomes unsafe will stop playing immediately, destroy the complete old game session, and show one blocking explanation with one immediate action: return to character selection. That return does not send `save_and_leave_world`, wait on the dead socket, poll persistence, or reconnect automatically. Selecting a character again constructs a new `GameClient`, a new browser WebSocket, a new server `Client`, a new sole writer, and a new bounded outbox.

The server already transfers an unexpected disconnect’s final immutable player snapshot to the Gate P persistence coordinator. Stage 2 makes that ownership visible in the login lifecycle. If the player returns before the detached final snapshot is safely covered, the new connection receives a stable typed `persistence_pending` entry failure and is closed. The browser returns to character selection, where the player can manually try again later. When persistence has completed, another fresh login loads the saved state.

Every admitted `world_snapshot` becomes a complete replace-all baseline for the current zone. It includes visible players, monsters, NPCs, the owner’s quest journal, and every current nonempty loot container in the zone. Applying a later snapshot removes local loot that is no longer present. Initial entry and zone transition establish one exact snapshot cut, place the connection in a bounded `bootstrapping` route state, and buffer only post-cut gameplay frames while the detached snapshot is encoded. The server admits the snapshot to the Stage 1 outbox first, drains the bounded bootstrap frames behind it in FIFO order, and only then publishes the route as active.

A human can see the result by entering the world, causing an abrupt connection close, observing the blocking disconnection modal, returning to character selection, and selecting the same character again. If Gate P is still saving, the browser shows a stable “still saving” entry failure and returns to selection without polling. After the save completes, a later manual attempt creates a new connection and reconstructs the player, players, monsters, NPCs, quests, and pre-existing loot. Controlled server tests pause between the snapshot cut and route activation, mutate loot and player visibility through paths that publish gameplay frames, and prove that the snapshot is admitted first and every matching frame published after the cut is eventually admitted behind it.


## Progress

- [x] (2026-07-28 13:49Z) Read `.agent/PLANS.md`, the revised Stage 2 roadmap, the completed ExecPlans 11 and 12, and the current client connection/page/session lifecycle, server registration and routing paths, Gate P entry barrier and disconnect transfer, snapshot protocol, world loot storage, and online-zone classification.
- [x] (2026-07-28 13:49Z) Recorded a clean planning baseline at `997cde9` on branch `quests-npc`: focused Go protocol, world, persistence, and transport tests pass; the client has 21 passing test files and 66 passing tests.
- [x] (2026-07-28 13:49Z) Created this implementation-ready Stage 2 ExecPlan without changing application code, tests, protocol payloads, database schema, or documentation.
- [x] (2026-07-28 16:32Z) Incorporated the concurrency review and follow-up design discussion: replaced inactive-route-only admission with an exact snapshot cut plus bounded bootstrap buffer, added immediate reader-stop-with-writer-drain semantics, and resolved loot selection, legacy entry, persistence error classification, milestone compilation, and cross-runtime test ownership.
- [x] (2026-07-28 17:59Z) Incorporated the second review and follow-up decisions: made route generations strictly monotonic across rejected transitions, specified transferable per-connection aggregate reservations and original timestamps, narrowed the snapshot-cut guarantee to frames actually published, moved duplicate-loot validation before all snapshot mutation, and made cleanup-timeout abort explicit.
- [x] (2026-07-28 18:46Z) Milestone 1: made the browser connection and game page terminal, one-shot, and fully disposable; added page-lifecycle and fake-WebSocket coverage; all 23 client test files and 75 tests pass, and the production build succeeds.
- [x] (2026-07-28 18:54Z) Milestone 2: added deterministic deeply detached zone loot to world snapshots and replace-all client rendering/selection reconciliation; focused Go tests pass normally and under `-race`, and all 26 client test files / 82 tests plus the production build pass.
- [x] (2026-07-28 19:22Z) Milestone 3: added one-lock aggregate snapshot cuts, explicit route state and monotonic generations, publication-aware active/bootstrap fan-out, one aggregate outbox/bootstrap budget with transferable reservations, reader-only cancellation, timeout abort, and fail-closed zone classification; focused and full Go suites pass normally and under `-race`.
- [x] (2026-07-28 19:43Z) Milestone 4: enforced one entry attempt per server WebSocket, terminal response-before-close plus immediate reader stop, exact typed Gate P pending classification, successful-save terminal close, nonterminal restored leave, and fresh A/B/C re-entry ownership; focused normal/race Go tests, all 27 client test files / 87 tests, and the production build pass.
- [x] (2026-07-28 19:59Z) Milestone 5: updated all required architecture/development/production docs, completed the source audits, fixed save/restore publication atomicity exposed by the audit, passed `go vet`, full normal/race Go suites, all 27 client files / 87 tests and production build, and completed the local destroy/modal/manual-fresh-entry browser exercise.


## Surprises & Discoveries

- Observation: The browser currently reports an unexpected close only as transient status text and leaves the `GameClient` object graph alive.
  Evidence: `client/src/game-new/GameClient.ts::setConnectionStatus` writes `Disconnected` or `WebSocket error`. It does not destroy the scene, controllers, timers, input, pending save promise, or page. `createGameClientPage` destroys the client only when the router later cleans up the route.

- Observation: Most of the required terminal cleanup already exists in `GameClient.destroy`.
  Evidence: `destroy` stops the ticker, destroys input and mobile mode, destroys tutorial/NPC/merchant/quest/action controllers, disposes the connection application gate through `GameConnection.close`, settles the pending save-and-leave promise, aborts character and magic HTTP work, destroys the scene and Pixi application, destroys the shell, and clears the root. Stage 2 should invoke this path promptly rather than duplicate cleanup in a second partial method.

- Observation: `GameConnection` deliberately supports reuse today.
  Evidence: `GameConnection.connect` begins with `this.close()` and can create another `WebSocket` on the same object. Stage 2 requires the opposite contract: one connection object owns at most one socket lifetime, and manual re-entry constructs a new object.

- Observation: Invalid server JSON is silently ignored instead of becoming a terminal application/protocol failure.
  Evidence: `parseServerMessage` returns `undefined`, and the `message` listener performs no action in that case. A client that cannot interpret its authoritative stream no longer has a trustworthy baseline and must terminate.

- Observation: The Stage 1 browser application gate already provides the client half of the snapshot barrier.
  Evidence: `ServerMessageApplicationGate` retains later parsed messages while `GameClient.applyWorldSnapshot` is asynchronous, applies them in FIFO order after the snapshot resolves, and becomes terminal on application failure or bounded-backlog overflow. Stage 2 must surface its terminal callback as complete session teardown and must provide the matching server admission order.

- Observation: Gate P already owns the final snapshot and rejects unsafe early entry.
  Evidence: `server/internal/transport/websocket.go` captures persistence binding details, unregisters the client, atomically removes the player, and calls `DetachOnline` exactly once when appropriate. `server/internal/persistence/runtime_coordinator.go::ResolveBeforeEntry` returns `ErrPersistencePending` while detached or terminal work remains unresolved. Stage 2 needs a stable wire code and end-to-end proof, not a new persistence queue.

- Observation: The early-entry refusal is currently a human-readable reason only.
  Evidence: `EnterWorldFailedPayload` contains only `Reason string`, and `handleEnterWorld` maps every `ResolveBeforeEntry` error to `BuildEnterWorldFailedMessage("character persistence is pending")`. Browser behavior cannot safely depend on that prose.

- Observation: A world snapshot is not a complete loot baseline.
  Evidence: `server/internal/protocol/world_messages.go::WorldSnapshotPayload` has players, monsters, NPCs, and quests but no loot. Loot appears only through spawned, updated, and removed messages. A fresh login after a container already spawned cannot render it.

- Observation: Same-zone snapshot application has no way to clear stale loot.
  Evidence: `GameScene.loadSnapshotMap` recreates `LootSceneController` only when the zone map changes. `GameScene.applyWorldSnapshot` replaces entity, monster, and NPC state but performs no loot replacement. A later snapshot for the same zone would retain obsolete local containers even after loot is added to the payload unless replacement is explicit.

- Observation: The scene does not own the complete loot interaction state.
  Evidence: `LootSceneController` owns rendered containers, but `LootController` owns `selectedLootId`, `selectedItemInstanceId`, and the open shell modal. Removing a selected container only through scene replacement would leave stale selection and modal state.

- Observation: World membership currently activates routing too early.
  Evidence: authenticated entry adds the player to `world.State` before building and enqueueing the snapshot. `BroadcastJSONToZoneExcept` asks `State.PlayerIDsInZone` for recipients and then selects clients by `Client.PlayerID`, so the new connection can become eligible for a zone delta before its snapshot is admitted.

- Observation: Zone transition has the same ordering gap.
  Evidence: `handleAdvanceRookGuardStage` changes the player’s authoritative zone before building and enqueueing the new snapshot. Recipient selection uses the changed world zone immediately, so a concurrent new-zone broadcast can target the connection before the transition snapshot.

- Observation: Merely keeping a route inactive until snapshot admission prevents early delivery but can permanently lose a concurrent delta.
  Evidence: loot can be copied into a detached snapshot, then spawned, updated, or removed while the route is inactive. The mutation’s fan-out skips that route, the older snapshot is admitted, and activation occurs without replay. Player membership and targeted state notifications have the same loss window. FIFO orders admitted frames; it does not establish the relationship between mutation time and snapshot capture.

- Observation: Pausing the existing Stage 1 FIFO cannot make a later snapshot precede deltas already admitted to that FIFO.
  Evidence: writer consumption and queue order are separate. If mutation frames enter the ordinary outbox while a snapshot is still being encoded, resuming the writer sends those frames first. Post-cut frames therefore need writer-invisible bounded retention until the snapshot occupies the normal FIFO ahead of them.

- Observation: Gating only `BroadcastJSONToZone` would be incomplete.
  Evidence: gameplay uses `BroadcastJSON`, `BroadcastJSONToZone`, `BroadcastJSONToZoneExcept`, and `EnqueueJSONToPlayer`. Global loot and spell fallbacks and targeted progression notifications could bypass a zone-only state machine. Every server-initiated gameplay fan-out helper must route active sessions to the Stage 1 outbox and append matching bootstrapping sessions to their bounded post-cut buffer, while direct lifecycle responses such as welcome, entry failure, persistence conflict, and save result continue to use `EnqueueJSON` deliberately.

- Observation: The current online-zone helper is an open-ended negative test.
  Evidence: `world.IsOnlinePlayerZone` returns true for every zone except `rookguard_zone1`. A newly introduced private or offline zone would silently become multiplayer-visible unless a contributor remembered to edit the exception. Stage 2 should classify known zones explicitly and fail unknown zones closed for player visibility.

- Observation: The server already cancels a session reader when its sole writer finishes.
  Evidence: `Client.completeWriter` closes `writerDone` and calls the stored session cancellation function. A write timeout, terminal outbox failure, graceful server close, or peer failure therefore causes the WebSocket handler to leave its read loop and execute the existing final-snapshot cleanup.

- Observation: Writer completion is too late to stop a terminal reader safely.
  Evidence: `RequestGracefulClose` seals the outbox and lets the writer drain, but a handler that returns `nil` returns control to `WebsocketHandler`’s read loop. A pipelined gameplay command can be read and mutate the active player before the writer finishes and cancels the shared session context. Stage 2 needs a reader-only stop signal or terminal handler disposition that does not cancel the independent writer drain.

- Observation: The legacy development entry path permits a route with no snapshot player.
  Evidence: a string `enter_world` payload binds the requested ID but currently builds a `Player == nil` snapshot in `zone_1` when that world player is absent. That cannot satisfy route activation’s binding verification and should be rejected rather than activated.

- Observation: `ResolveBeforeEntry` has more than one error outcome.
  Evidence: it returns `ErrPersistencePending` for an unresolved character record and `ErrPersistenceCoordinatorSealed` during shutdown. Only the former means “try again later because the final snapshot is still saving”; mapping every error to `persistence_pending` would misclassify an unavailable coordinator.

- Observation: The existing outbox cannot transfer a bootstrap frame while preserving one shared reservation and its original age.
  Evidence: `server/internal/transport/outbox.go::TryEnqueue` accepts only payload bytes, creates `enqueuedAt` internally, and owns its local entry and byte accounting. Stage 2 needs a production admission path for an already-reserved frame so bootstrap-to-outbox transfer neither counts twice nor resets age.

- Observation: Not every snapshot-visible world mutation publishes a gameplay frame.
  Evidence: `server/internal/transport/http.go::DevPlayerHandler` adds or replaces a development player without fan-out. The bootstrap can preserve only frames that exist; Stage 2 must not claim to synthesize replication for currently unpublished mutations.

- Observation: The current WebSocket cleanup timeout reports but does not explicitly abort delivery.
  Evidence: `server/internal/transport/websocket.go` logs a `WaitWriter` timeout and then returns through session cancellation. Stage 2 must add and test an explicit timeout escalation if it requires deterministic outbox discard and aggregate reservation release.

- Observation: The current Vitest configuration uses the default Node environment and has no DOM emulation dependency.
  Evidence: `client/vite.config.ts` does not configure a browser-like test environment, and `client/package.json` has no `jsdom` or `happy-dom`. Keep lifecycle logic testable through injected factories and pure state transitions instead of adding a large test-only DOM dependency solely for this modal. Validate the small DOM view through TypeScript/build checks and a browser exercise.

- Observation: Publishing the authenticated join from the resident `player` pointer reintroduced a read outside the world lock after the snapshot cut.
  Evidence: the first full `go test -race ./...` run reported `BuildPlayerJoinedMessage` reading the player while existing transport tests mutated the same resident player under the world lock. Publishing from the detached `copies.Player` captured by `SnapshotCopiesInZone` removed the race; the second full race run passed every package.

- Observation: The final publication audit found that save-and-leave removed the player before waiting on Gate P, but a failed leave could restore that player without a compensating route publication.
  Evidence: a concurrent entrant could take a snapshot during the wait that omitted the leaving player; if Gate P then restored the exact snapshot, that entrant had no `player_joined` frame. Removal plus `player_left` now occurs under one shared publication interval after `BeginLeave` succeeds, and Gate P restoration plus `player_joined` occurs under another. A focused observer test proves `left` then `joined` ordering while the restored leaving session remains live.


## Decision Log

- Decision: Implement only roadmap Stage 2 in this plan.
  Rationale: authoritative entity revisions belong to Stage 3; semantic ordered/latest-state/ephemeral lanes and zone purge belong to Stage 4; spatial interest belongs to Stage 5; inbound admission and command IDs belong to Stage 6. Mixing those concerns into session restart would obscure the terminal ownership boundary this stage must prove.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Let the game page, not `GameShell`, own the terminal view.
  Rationale: the complete old `GameClient` must be destroyed immediately, including its shell. `createGameClientPage` can destroy that client, then mount a small standalone blocking modal into the cleared route root. Keeping the modal inside the old shell would require retaining part of the old game object graph after terminal failure.
  Date/Author: 2026-07-28 / Codex.

- Decision: Present one non-dismissible terminal action that returns to character selection without save-and-leave.
  Rationale: a dead or unsafe realtime stream cannot safely acknowledge a new save request. Gate P already owns the final disconnect snapshot. The player must not be trapped behind a dead socket or persistence polling.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Make `GameConnection` one-shot and distinguish expected disposal from unexpected termination.
  Rationale: an explicit page cleanup or successful navigation must not open a disconnection modal, while socket close, socket error, invalid server JSON, application failure, and application-gate overflow must report one terminal event. Reusing the same object would also risk retaining its application gate or event listeners.
  Date/Author: 2026-07-28 / Codex.

- Decision: Destroy the old `GameClient` before rendering the terminal modal.
  Rationale: this immediately stops input, animation, pending command promises, HTTP work, Pixi resources, application-gate work, and the old socket. The modal then exists outside the terminated object graph and cannot accidentally invoke gameplay behavior.
  Date/Author: 2026-07-28 / Codex.

- Decision: Treat malformed server JSON as terminal.
  Rationale: silently skipping an unknown part of an authoritative ordered stream can leave the browser with an incomplete state history. Closing and requiring a fresh snapshot is safer than continuing from an unprovable baseline.
  Date/Author: 2026-07-28 / Codex.

- Decision: Permit exactly one `enter_world` attempt per WebSocket and close after every entry failure.
  Rationale: every manual retry must allocate a new browser connection and a new server client/writer/outbox. Allowing a failed socket to send another entry request would violate the stage’s disposable-session guarantee and complicate stale binding cleanup.
  Date/Author: 2026-07-28 / Codex.

- Decision: Stop the server reader immediately for every terminal handler result while allowing the sole writer to drain already admitted responses.
  Rationale: sealing the writer outbox does not synchronously stop `WebsocketHandler` from accepting a pipelined command. Reader termination and writer drain need separate control so no mutation can occur after a terminal entry failure, terminal persistence outcome, or successful leave.
  Date/Author: 2026-07-28 / User, reviewer, and Codex.

- Decision: Gracefully close the server connection after a successful save-and-leave result.
  Rationale: the response must drain first, but the game session has ended and must not accept another character or command on the same socket. The browser’s route navigation may close concurrently; both paths remain idempotent under the Stage 1 writer owner.
  Date/Author: 2026-07-28 / Codex.

- Decision: Add the stable entry failure code `persistence_pending` while retaining a human-readable reason.
  Rationale: client behavior needs a durable machine-readable discriminator, while prose can change for presentation. This plan does not require a broad error-catalog redesign for every historical entry failure.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Assign `persistence_pending` only when `errors.Is(err, persistence.ErrPersistencePending)`.
  Rationale: `ResolveBeforeEntry` may instead report a sealed or unavailable coordinator. Those outcomes are generic terminal entry failures and must not tell the player that a detached character save is merely still in progress.
  Date/Author: 2026-07-28 / Reviewer and Codex.

- Decision: Reuse Gate P’s `ResolveBeforeEntry` barrier and never wait or poll from Stage 2.
  Rationale: Gate P already serializes detached final-snapshot ownership. A fresh request receives a temporary refusal and ends; later manual entry is a new request with a new socket. A second persistence mechanism would create conflicting ownership.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Add all current nonempty zone loot containers to `world_snapshot` and apply the field by replacement.
  Rationale: a baseline is complete only if a container that predates the connection appears, and replacement is necessary to remove stale local containers on same-zone and transition snapshots. Loot item slices must be deep copied so snapshot encoding cannot observe later mutation.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Let `LootController`, not only `LootSceneController`, own snapshot replacement reconciliation.
  Rationale: the scene owns rendered containers, but `LootController` owns the selected container, selected item, and open loot modal. Snapshot replacement must clear or refresh that interaction state atomically with the rendered baseline.
  Date/Author: 2026-07-28 / Reviewer and Codex.

- Decision: Keep routing admission state on the server `Client`, protected by `Server.clientsMu`, and separate it from world membership.
  Rationale: world presence is authoritative simulation state, while route activation is a per-connection delivery lifecycle. Conflating them is the existing race. The client route progresses through `inactive`, `bootstrapping`, and `active`, carries an exact zone and connection-local generation, and is cleared before unregistration seals delivery.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Keep the connection-local route generation strictly monotonic and never restore an older value.
  Rationale: the generation is a lightweight attempt identifier for initial and transition snapshot bootstrap, not a gameplay revision. Suspending or invalidating a route advances it. A rejected transition restores the prior active state and zone only after verifying the suspension generation, then keeps that current generation so work carrying an older identifier can never become valid again.
  Date/Author: 2026-07-28 / User, reviewer, and Codex.

- Decision: Make every gameplay mutation-and-publication path participate in one snapshot-cut publication gate.
  Rationale: taking the gate’s exclusive side while capturing the detached world cut prevents a mutation and its existing publications from straddling the cut. Ordinary authoritative mutation through publication uses the shared side. A completed pre-cut mutation is represented by the snapshot; each matching gameplay frame actually published after the cut is routed to the bootstrapping buffer or active outbox. Direct connection lifecycle responses do not use this gameplay gate.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Guarantee preservation of published gameplay frames, not automatic replication of every world mutation.
  Rationale: the bootstrap can retain only frames that a mutation path emits. A mutation that currently publishes nothing is already invisible to connected clients and does not become a Stage 2 replication project. Production paths that already promise realtime fan-out must keep their mutation and resulting publications inside one shared publication interval.
  Date/Author: 2026-07-28 / User, reviewer, and Codex.

- Decision: Permit only the new publication gate to span gameplay encoding and nonblocking admission.
  Rationale: exact cut semantics require a mutation and all resulting route publication to remain on one side of the exclusive snapshot cut. This narrowly supersedes Stage 1’s general advice not to hold a gameplay lock while marshaling or enqueueing. The world lock and `clientsMu` are still released first, `TryEnqueue` never waits for capacity or socket I/O, and blocked-writer tests must prove the publication gate cannot reintroduce socket coupling.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Buffer post-cut gameplay frames while the detached snapshot is encoded.
  Rationale: an inactive-only route drops mutations between snapshot capture and activation. The bootstrap buffer closes that loss window without holding the world lock or publication gate during JSON encoding. It contains immutable encoded current-FIFO frames only; it is not a semantic latest-state or priority lane.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Admit the snapshot first, then drain the exact bootstrap generation behind it, and activate only after the buffer is empty.
  Rationale: pausing consumption of the existing FIFO cannot put a later snapshot ahead of already enqueued deltas. Bootstrap frames therefore remain outside the writer-visible outbox until the snapshot is admitted. The drain retains `bootstrapping` state, rejects stale generations, preserves buffer FIFO, and publishes `active` atomically only after every accepted bootstrap frame is admitted.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Bound bootstrap and Stage 1 outbox memory under one explicit per-connection entry and byte ceiling.
  Rationale: a temporary second collection must not double memory silently or escape Stage 1 pressure behavior. A frame reserves against one connection-owned aggregate budget when first admitted, carries that same reservation and timestamp between bootstrap and outbox, and releases exactly once from its current owner. Direct lifecycle traffic also consumes the same budget. Reservation or drain failure terminalizes the connection. Stage 4’s semantic lanes and global memory policy remain deferred.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Validate the complete loot array before any part of a world snapshot mutates client state.
  Rationale: `GameScene.applyWorldSnapshot` changes the map and other entity collections before `LootController` runs. Duplicate loot identifiers must therefore be rejected at the beginning of `GameClient.applyWorldSnapshot`; otherwise the application gate could terminalize only after applying a partial baseline.
  Date/Author: 2026-07-28 / Reviewer and Codex.

- Decision: Escalate a graceful writer drain to `AbortDelivery` when WebSocket cleanup reaches its timeout.
  Rationale: Stage 1 currently logs the timeout but does not explicitly abort. Stage 2’s bounded aggregate ownership requires a deterministic terminal fallback: after the grace period, discard queued frames, release their reservations, cancel the session as cleanup returns, and make no claim that the final response reached the browser.
  Date/Author: 2026-07-28 / User, reviewer, and Codex.

- Decision: Reject a legacy development `enter_world` request whose bound player does not exist in `world.State`.
  Rationale: a `Player == nil` snapshot cannot verify the binding or establish a meaningful gameplay route. Keeping the legacy test/development protocol does not require preserving an invalid empty-player session.
  Date/Author: 2026-07-28 / Reviewer and Codex.

- Decision: A snapshot build or admission failure after authoritative entry or zone mutation is terminal.
  Rationale: the server cannot safely continue a session whose client lacks the required baseline. Routing and bootstrap frames are cleared, the reader stops immediately, the writer closes through the existing owner, and WebSocket cleanup transfers the current final snapshot to Gate P.
  Date/Author: 2026-07-28 / Codex.

- Decision: Replace the negative online-zone check with explicit classification of every current gameplay zone.
  Rationale: `rookguard_zone1` is private/offline for player visibility, while `rookguard_zone2` and `zone_1` are online. Unknown zones must not silently gain multiplayer player visibility. This classification affects player visibility and collision policy; it does not prevent a private zone’s connection from receiving its own monster and loot traffic after baseline activation.
  Date/Author: 2026-07-28 / Codex.

- Decision: Preserve Stage 1’s volatile FIFO and Gate P’s durable coordinator as separate implementations.
  Rationale: the outbox may terminate a connection and never retries an uncertain WebSocket write. Persistence retries acknowledged database operations and may retain a detached snapshot. Sharing a queue or clock would weaken both contracts.
  Date/Author: 2026-07-28 / User and Codex.


## Outcomes & Retrospective

Implementation is complete. Stage 2 now combines the Stage 1 bounded sole-writer transport and browser application gate with disposable one-shot browser/server sessions, loot-complete replace-all snapshots, exact initial/transition cuts, bounded connection-owned bootstrap routing, immediate terminal reader stop with independent writer drain, and Gate P’s exactly typed temporary re-entry refusal. The required docs, audits, complete test/race/build validation, and local browser acceptance exercise are complete.

Milestone 1 is complete. A browser `GameConnection` now owns at most one WebSocket lifetime and reports exactly one typed termination for unexpected socket close, socket error, malformed JSON, or application-gate failure. The page-level lifecycle destroys the complete old `GameClient` before mounting a standalone, non-dismissible `alertdialog` whose only action returns to character selection. Expected route cleanup remains silent and idempotent. Typed persistence-pending presentation is wired on the client ahead of the server-side Milestone 4 protocol change.

Milestone 2 is complete. `world_snapshot` now carries every current nonempty container in the exact zone with deeply detached item, equipment-slot, and consumable definition data. Protocol projection revalidates the zone and copies the input again. The browser validates duplicate container IDs before scene mutation, replaces loot on initial, same-zone, empty, and transition baselines, and reconciles the selected container, selected item, and modal before later incremental loot messages continue normally.

Milestone 3 is complete. World membership no longer activates delivery. Each registered connection has an inactive, bootstrapping, or active route with an exact zone and strictly monotonic local generation. Initial entry and successful transition capture one detached player/player-list/monster/NPC/loot cut under one world read lock and publish the bootstrap route while holding the exclusive publication gate. Matching frames published after that cut retain one connection-budget reservation outside the writer-visible outbox, then transfer behind the admitted snapshot without changing timestamp or accounting. Direct lifecycle frames use the same per-connection aggregate ceiling but bypass route state. Reader-only cancellation and cleanup-timeout abort now provide the terminal foundation required by Milestone 4.

Milestone 4 is complete. A server `Client` accepts exactly one entry attempt. Every ordinary entry refusal admits a fixed response before requesting a writer-owned close and stopping only the reader; successful save-and-leave uses the same response-first terminal sequence, while a failed leave restored by Gate P remains active. Only `ErrPersistencePending` receives the optional `persistence_pending` code; sealed and unknown coordinator errors remain generic. A controlled transport integration proves the full A/B/C story: A’s abrupt disconnect transfers exactly one immutable final mutation, B is refused and closed without loading or adding a player, and C later receives the saved mutation and current loot through fresh client, outbox, writer channel, route owner, and persistence ticket identities. A stale conflict callback carrying A’s ticket cannot affect C.

Milestone 5 is complete. Production-source audits found no snapshot call that bypasses loot, gameplay recipient selection through `PlayerIDsInZone`, raw production outbox admission, second socket creation on a `GameConnection`, terminal modal save/reconnect action, or socket write/close owner outside the sole writer. The audit did expose and fix one save/restore snapshot-cut gap: online observers now receive removal and restoration publications on the same side of their corresponding cuts. The local browser exercise entered the real game through the development legacy adapter, showed the complete old shell replaced by the focused `alertdialog` after server termination, returned through the only action, then created a second real socket and re-entered successfully.

Final validation passes: `go vet ./...`; every Go package normally and under `go test -race ./...`; 27 client test files with 87 tests; and the production client build with 824 transformed modules. The existing npm `store-dir` warning and Vite large-chunk advisory remain. Stage 2 deliberately does not add Stage 3 client-visible entity revisions/tombstones, Stage 4 semantic coalescing/zone purge, automatic reconnect or replay, Stage 6 inbound admission/command idempotency, distributed ownership leases, or durable recovery of a losing Gate P conflict branch.


## Context and Orientation

Nahuin has a TypeScript browser client under `client`, a Go authoritative game server under `server`, and Supabase migrations under `supabase`. One Go process owns one live `world.State`. This stage changes the browser and Go server but requires no database migration.

A “game session” in this plan is the entire disposable runtime created for one visit to `/game`: one browser `GameClient`, one `GameConnection`, one browser WebSocket, one server `Client`, one server outbox, one sole writer goroutine, the client controllers and pending operations, and the server persistence lifecycle ticket for the selected character. It is not the Supabase authentication session. Returning to character selection keeps the signed-in Supabase account but destroys the game session.

“Terminal” means the current game session can never resume safely. Examples are an unexpected WebSocket close, socket error, malformed server message, browser snapshot-application failure, Stage 1 application-backlog overflow, server outbox overflow, server write timeout, persistence-conflict close, or server shutdown. Terminal does not mean that the durable character is lost. Gate P owns the final snapshot after server cleanup.

An “expected close” is initiated by normal page destruction, successful save-and-leave navigation, or another explicit route cleanup that already intends to end the session. It must not display the unexpected-disconnection modal. A terminal event and an expected close can race; the page lifecycle must serialize one winner and never show or invoke the modal twice.

The browser router is `client/src/router/createAppRouter.ts`. It stores the selected character ID in local storage, constructs the game route through `createGameClientPage`, and clears the selected character before returning to `/characters`. `client/src/game-new/createGameClientPage.ts` currently constructs one `GameClient`, starts it, and returns a cleanup closure that calls `destroy`.

`client/src/game-new/GameClient.ts` owns the Pixi scene, input, shell, gameplay controllers, tutorial controllers, connection, ticker callback, and save-and-leave promise. Its existing `destroy` is the canonical full cleanup path. `setConnectionStatus` currently turns socket states into status text. Stage 2 replaces unexpected terminal status handling with a callback to the page owner.

`client/src/game-new/network/GameConnection.ts` constructs the browser WebSocket, sends `enter_world` on open, parses server messages, and passes them through `ServerMessageApplicationGate`. The gate is bounded to 256 retained messages and 2 MiB while an asynchronous snapshot applies. It calls `onTerminal` when application fails or the bound is exceeded. `GameConnection` currently maps that callback to status `error`, closes the socket, and leaves page cleanup for later.

The server accepts `/ws` in `server/internal/transport/websocket.go`. `WebsocketHandler` registers a `Client`, installs a session cancellation function, enqueues welcome, reads commands serially, and defers unregistration, final player removal, Gate P detach, departure broadcast, and bounded writer waiting. The sole writer in `writer.go` is the only production caller of WebSocket data write and close methods. `Client.completeWriter` cancels the handler context when the writer ends.

`server/internal/transport/server.go` defines `Client`, `Server`, `RegisterClient`, `UnregisterClient`, character binding, persistence binding, and fan-out. `clients` contains every accepted WebSocket, including one that has not entered the world. `playerClients` maps an in-process character binding to its current client. Stage 2 adds route state to `Client`; character binding alone does not imply gameplay recipient eligibility.

The server outbox is a fixed bounded FIFO implemented in `server/internal/transport/outbox.go`. “Snapshot admission” means the immutable encoded `world_snapshot` bytes were accepted by that outbox. It does not claim that the socket wrote them or that the browser applied them. Stage 1 supplies the later writer order and browser application order. Stage 2 temporarily retains post-cut encoded gameplay frames in a writer-invisible bootstrap buffer, admits the snapshot first, then admits those frames behind it. The bootstrap buffer and outbox share a combined entry and byte ceiling owned independently by each connection. A frame reserves once when it first enters either store, retains that reservation and original timestamp during bootstrap-to-outbox transfer, and releases exactly once. Any reservation or admission failure makes the session terminal.

A “snapshot cut” is one instant dividing the current replicated stream into before and after. State committed before the cut is copied into the complete snapshot. Every matching gameplay frame that is actually published after the cut is retained for the connection. The server creates the cut with a short shared/exclusive “publication gate”: ordinary gameplay mutation plus its existing publications uses the shared side, while initial entry or transition briefly takes the exclusive side to wait for earlier publishers, copy the world, and publish bootstrap metadata. Stage 2 does not invent a frame for a mutation that currently publishes nothing; such a mutation remains subject to the same pre-existing replication behavior seen by already active clients.

“Bootstrapping” is the connection route state after that cut but before baseline completion. The player may already exist in authoritative `world.State`, yet the connection is not an active outbox recipient. Matching post-cut gameplay frames are instead stored in a temporary bounded FIFO invisible to the writer. A connection-local “route generation” is a strictly increasing attempt identifier for initial or transition bootstrap and lifecycle invalidation, so a delayed drain, activation, restoration, or cleanup callback cannot act on a later state. It is never restored backward. Neither term is visible to the browser or persisted.

“Stop reading after drain” means that `WebsocketHandler` dispatches no further client command, while the independent sole writer may still send responses already accepted by the outbox and then write the graceful close. It is different from canceling the entire session context, which could prevent the response from draining.

Authenticated entry is implemented in `server/internal/transport/websocket_handlers.go::handleEnterWorld`. It authorizes the character, claims its in-process binding, asks Gate P to resolve the entry barrier, performs a revision-fenced database load, reserves a Gate P record, initializes world persistence metadata, adds the player to the world, activates the persistence record, stores the persistence ticket on the client, builds a snapshot, enqueues it, and broadcasts player joined. Stage 2 takes the exclusive gameplay publication gate around the final authoritative add, one-lock detached snapshot cut, and publication of a new bootstrapping route generation. It releases that gate before protocol building and JSON encoding, admits the snapshot, drains matching gameplay frames published after the cut, and only then activates the route without changing Gate P’s persistence order.

Zone transition is `handleAdvanceRookGuardStage`. It moves the authoritative player from `rookguard_zone1` to `rookguard_zone2`, broadcasts departure, builds a snapshot, enqueues it, and broadcasts entry. Stage 2 uses the exclusive publication gate to suspend the old route, perform or reject the authoritative move, capture the successful new-zone cut, and publish a new bootstrapping generation. A rejected transition restores the old route before releasing the gate. A successful mutation followed by snapshot build, buffer, admission, drain, or activation failure is terminal.

Gate P’s interface is `persistence.RuntimePersistenceCoordinator` in `server/internal/persistence/runtime_coordinator.go`. The relevant calls are `ResolveBeforeEntry`, `ReserveEntry`, `ActivateEntry`, `DetachOnline`, and the existing leave/shutdown transitions. `ResolveBeforeEntry` is an immediate in-process check, not a blocking poll. A detached record remains reserved while its final revision is saving; the next authorized entry receives `ErrPersistencePending`.

`server/internal/protocol/world_messages.go` defines the wire snapshot. `server/internal/protocol/snapshots.go::BuildWorldSnapshot` converts detached world copies into protocol projections. The state copy functions for players, monsters, and NPCs live in `server/internal/world`. Loot containers are stored as pointers in `world.State.LootContainers`; a new copy function must copy each container value and its `Items` slice while holding the state read lock, filter by zone, omit nil/empty containers, and return deterministic ordering.

The client loot scene is `client/src/game-new/loot/LootSceneController.ts`. It currently applies or removes one container and destroys all state only when the controller itself is destroyed. `client/src/game-new/loot/LootController.ts` separately owns selected IDs and the open shell modal. Add scene replacement plus controller-level reconciliation so a snapshot is authoritative even when the map did not change and removing the selected container cannot leave stale interaction state.

`world.IsOnlinePlayerZone` in `server/internal/world/zones.go` controls whether other players are visible and collide. `rookguard_zone1` is private/offline for player visibility. `rookguard_zone2` and `zone_1` are online. Route activation is separate: a private-zone connection still needs its own monster, combat, and loot messages after its snapshot.


## Scope Boundaries

This plan includes terminal browser detection and presentation; complete old-client destruction; one-shot browser and server connection semantics; fresh object allocation on manual re-entry; stable typed persistence-pending entry refusal; immediate reader stop with independent writer drain after terminal handler results; loot-bearing replace-all snapshots with loot-selection reconciliation; connection-owned inactive/bootstrapping/active route state; exact initial and zone-transition snapshot cuts; a bounded FIFO bootstrap buffer and connection-local generation; snapshot-first admission and buffer drain; explicit current zone visibility classification; regression, race, and manual acceptance tests; and documentation of the resulting behavior.

This plan does not add automatic reconnect, persistence polling, a loading loop that waits for Gate P, reuse of a terminated `GameClient`, reuse of a server outbox, or reuse of a persistence ticket. It does not change Supabase authentication or character-selection CRUD.

This plan does not add client-visible authoritative entity revisions, tombstones, a process-wide mutation counter, out-of-order rejection, same-ID reappearance logic, or new replication messages for mutations that currently publish nothing. Those are later replication concerns. The connection-local route generation only rejects stale bootstrap completion, activation, restoration, and invalidation work for the same disposable client; it increases monotonically and is not sent on the wire or used to order entity state. Gate P’s persistence revision and lifecycle generation remain separate and must not be reused as replication order.

This plan does not add semantic outbox classes, latest-state replacement, ephemeral TTL, priority, fair scheduling, zone-state purge policy, or combined global memory budgets. Those are Stage 4 concerns. Its bootstrap buffer is connection-local, temporary, FIFO, writer-invisible until the snapshot is admitted, and bounded together with the Stage 1 outbox; it performs no coalescing or semantic scheduling. Every current outbound frame retains Stage 1 FIFO semantics and closes the connection on unsafe pressure.

This plan does not add quadrant lookup, visible-entity sets, visibility entry/exit, distance filtering, or interest-based fan-out. Those are Stage 5. Recipient selection remains global, player-targeted, or zone-targeted according to current call sites; matching bootstrapping routes retain bounded post-cut frames and matching active routes receive ordinary outbox admission.

This plan does not add an inbound reader-to-executor queue, command IDs, payload hashes, duplicate-result caching, or automatic mutation retries. Those are Stage 6. The server reader remains serial for one connection.

This plan does not add a database schema change, persistence lineage rule, new autosave policy, multi-process lease, terminal-reservation recovery command, or durable WebSocket queue. Gate P remains unchanged except for its transport-facing typed refusal and integration tests.


## Plan of Work

### Milestone 1: Make the browser game session terminal and one-shot

Create a small page-level lifecycle owner in `client/src/game-new/createGameClientPage.ts` or a focused adjacent file such as `GameClientPageSession.ts`. It owns exactly one `GameClient`, serializes active versus terminal versus disposed state, destroys the client immediately on terminal notification, and then mounts the standalone terminal view. Route cleanup remains idempotent and destroys either the active client or the terminal view.

Add a standalone terminal view under `client/src/game-new/ui`, for example `TerminalSessionModal.ts`. It renders into the game route root after the old shell is destroyed. Use `role="alertdialog"`, `aria-modal="true"`, an explicit title and description, and one autofocus button. Do not include a close button, backdrop dismissal, Escape dismissal, retry button, or automatic timer. The generic unexpected-disconnect copy should explain that the connection ended and that returning to character selection is required. The persistence-pending entry copy should explain that progress is still being saved and that the player can try again later. Do not display raw WebSocket close reasons, stack traces, persistence revisions, character identifiers, or server errors.

The terminal action calls the existing `onBackToCharacters` callback directly. That router callback removes `nahuin.selectedCharacterId` and `nahuin.selectedCharacterIsFirstLogin` and navigates to `/characters`. It must not call `GameClient.saveAndBackToCharacters`, send `save_and_leave_world`, or wait on the old connection.

Change `GameClientOptions` to provide terminal callbacks rather than treating every connection state as presentation text. Keep connecting and online status for normal progress. When `GameConnection` reports an unexpected terminal event, `GameClient` forwards it once to the page owner. Do not call `GameClient.destroy` recursively from inside `GameClient`; the page owner performs destruction after receiving the callback.

Refactor `GameConnection` into an explicit lifecycle with states equivalent to `new`, `active`, and `disposed`. `connect` is valid only in `new`; a second call throws or returns a clearly tested failure and never creates another socket. `close` marks expected disposal before closing the socket and disposing the application gate. A close event after expected disposal emits no terminal callback.

Replace the ambiguous status-only terminal surface with a closed event equivalent to:

    type ConnectionTerminationKind =
      | "socket_closed"
      | "socket_error"
      | "protocol_failed"
      | "application_failed";

    type ConnectionTermination = {
      kind: ConnectionTerminationKind;
      closeCode?: number;
      error?: Error;
    };

The exact names may follow client style, but the callback must be one-shot. A socket `error` followed by `close`, an application-gate terminal callback followed by `close`, and simultaneous page cleanup must emit at most one unexpected termination. Close reason text may be recorded to `console` for fixed diagnostic purposes but must not become modal HTML.

Make invalid JSON call the protocol-failure terminal path. Keep JSON parsing once. If application submission returns false because the gate is already terminal, do not emit a second event.

Keep `GameClient.destroy` as the canonical cleanup and add missing cleanup only if tests expose it. Verify that it settles the save-and-leave promise, destroys every controller with pending state, aborts HTTP work, clears timers, disposes the gate, closes the socket as expected, destroys Pixi and the shell, and removes all route-root content. Do not add a partial “disconnect cleanup” that can diverge from `destroy`.

Add DOM-independent lifecycle tests with injected client/view factories proving that terminal notification destroys the client before mounting the modal state, a repeated notification is ignored, route cleanup after terminal is idempotent, the return action invokes `onBackToCharacters` once, and no save callback is present. Add fake-WebSocket tests for `GameConnection`: one socket per object, expected close suppression, close/error one-shot behavior, malformed JSON termination, application failure propagation, gate disposal, and stale events from a replaced or disposed socket doing nothing. Do not add a DOM-emulation dependency solely for these tests.

At the end of this milestone, an unexpected browser connection or application failure immediately destroys the old game runtime and leaves only the blocking return-to-character-selection view. No fresh server behavior is required yet.

Run from `client`:

    npm test -- --run
    npm run build

Record the new exact test-file and test counts in `Progress`.


### Milestone 2: Make world snapshots complete and replace loot

Add a world copy operation in `server/internal/world/state_loot.go`:

    func (s *State) LootContainerCopiesInZone(zoneID string) []LootContainer

Acquire `s.mu.RLock` once, filter exact `ZoneID`, ignore nil and empty containers, copy each `LootContainer` by value, and deep copy its `Items` slice. Also copy reference-bearing item-definition data, including equipment definitions and their `AllowedSlots` slices and consumable definitions, unless the implementation reconstructs those definitions from an explicitly immutable registry after releasing the world lock. Sort the result by `ContainerID` so tests, logs, and snapshot JSON are deterministic. Never expose mutable pointers or slices from `State.LootContainers`.

Add focused world tests proving zone filtering, deterministic ordering, empty-array behavior, nil/empty omission, and snapshot immutability after the resident container, item slice, or nested definition data mutates or disappears.

Extend `server/internal/protocol/world_messages.go::WorldSnapshotPayload`:

    LootContainers []world.LootContainer `json:"lootContainers"`

Change `BuildWorldSnapshot` to accept detached loot copies and always return a non-nil slice. Update every call site: legacy development entry, authenticated entry, and zone transition. Keep loot definitions because current individual loot messages already carry the same `world.LootContainer` projection. Validate or reject any container whose zone differs from the snapshot zone rather than silently leaking another zone. The world copy method should already filter, but the protocol builder remains a trust boundary.

Update protocol tests to prove a snapshot includes pre-existing loot with item definitions, emits `lootContainers: []` when empty, does not reuse mutable item storage, and never includes another zone’s container.

Extend `client/src/shared/types.ts::WorldSnapshotMessage` with:

    lootContainers: LootContainerPayload[];

In `LootSceneController`, add scene-only replacement behavior equivalent to:

    replace(containers: LootContainerPayload[]): void

At the very beginning of `GameClient.applyWorldSnapshot`, validate the complete incoming `lootContainers` array before awaiting or invoking `GameScene.applyWorldSnapshot` or changing any other scene, controller, selection, or modal state. A duplicate `containerId` is a server invariant failure: throw immediately so the Stage 1 application gate terminalizes the session without applying a partial baseline. `LootSceneController.replace` may repeat the validation defensively. After validation, replacement removes every currently rendered container not present in the incoming complete set, applies current values for retained identifiers, creates new identifiers, and leaves no destroyed Pixi child. Do not merge item arrays across snapshots.

Add `LootController.applySnapshot(containers)` as the interaction-owning entry point. After the up-front validation, `GameClient.applyWorldSnapshot` awaits `GameScene.applyWorldSnapshot`, then invokes the controller method after the correct map and `LootSceneController` exist. The controller delegates rendered replacement and reconciles `selectedLootId`, `selectedItemInstanceId`, and the shell modal. If the selected container is absent, call the canonical `closeLoot`. If it remains, clear a selected item that no longer exists and refresh the modal with the replacement payload. Do so for every snapshot, including one whose `zoneId` matches the already loaded map. Existing entity, monster, NPC, quest-derived tutorial, shell, and target synchronization remain unchanged.

Add client tests proving a pre-existing container appears from an initial snapshot, a second same-zone snapshot updates a retained container, adds a new one, removes an absent stale one, and an empty list clears all containers. Select a container and item, then prove removal closes the modal and clears both selection fields; prove retained replacement refreshes the modal and clears only an item that disappeared. Prove duplicate IDs reject before any rendered or selected state changes, and prove that a late incremental message after snapshot application still updates normally through the Stage 1 application gate.

At the end of this milestone, a fresh or transitioned client can reconstruct all current loot, and every world snapshot is replace-all for loot as well as the existing entity baseline.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol ./internal/transport

    cd ../client
    npm test -- --run
    npm run build


### Milestone 3: Establish an exact snapshot cut and bounded bootstrap route

Add one aggregate world-copy operation that captures the complete server-side baseline under one `world.State` read-lock acquisition. Use a detached value equivalent to:

    type ZoneSnapshotCopies struct {
        ZoneID         string
        Player         *RuntimePlayer
        Players        []RuntimePlayer
        Monsters       []RuntimeMonster
        NPCs           []RuntimeNPC
        LootContainers []LootContainer
    }

    func (s *State) SnapshotCopiesInZone(
        zoneID string,
        playerID string,
        includeOtherPlayers bool,
    ) ZoneSnapshotCopies

Reuse the existing deep-copy helpers and the Milestone 2 loot-copy logic internally, but do not assemble a snapshot cut by calling separately locked public copy methods from transport. Every reference-bearing field must be detached, collections must use deterministic ordering where current protocol tests require it, and empty collections must be non-nil. `BuildWorldSnapshot` continues to perform content-backed protocol projection after this world lock has been released.

Add `routePublicationMu sync.RWMutex` to `Server`. This is a short in-process gameplay publication gate, not the world lock, `clientsMu`, an outbox mutex, or a persistence lock. An initial or transition snapshot cut takes its exclusive side. Every authoritative gameplay mutation-and-publication path takes its shared side before committing a world mutation and retains it through publication of every resulting gameplay frame. Pure periodic or server-generated gameplay fan-out takes the shared side for publication. Provide internal “publication already held” helpers so a mutation path never recursively read-locks the `RWMutex`; a waiting writer makes recursive read locking unsafe in Go. Direct welcome, pong, entry failure, save result, persistence conflict, and other connection-local lifecycle/control messages bypass this gate.

Document and audit the lock order: publication gate first; then a short world operation; then world unlock; then encoding; then short route/budget bookkeeping; then nonblocking outbox admission. When both route and aggregate-budget state are needed, acquire `clientsMu` before the connection accounting lock and release both before touching the outbox. Never acquire the publication gate while holding the world lock, `clientsMu`, a bootstrap-accounting lock, `deliveryMu`, or an outbox lock. Never hold the world lock or `clientsMu` while encoding or admitting bytes. A snapshot cut may retain the exclusive publication gate while it performs the authoritative add or move, captures detached copies, and publishes bootstrapping metadata, but releases it before protocol projection and JSON encoding.

Extend `server/internal/transport/server.go::Client` with connection-route state protected by `Server.clientsMu`, using definitions equivalent to:

    type clientRouteState uint8

    const (
        clientRouteInactive clientRouteState = iota
        clientRouteBootstrapping
        clientRouteActive
    )

    routeState      clientRouteState
    routeZoneID     string
    routeGeneration uint64
    bootstrapFrames []bootstrapFrame
    bootstrapBytes  int

The generation is strictly monotonic only for this disposable server `Client`. It is an attempt identifier guarding initial and transition bootstrap completion, activation, rejected-transition restoration, invalidation, and stale callbacks; it is not a persistence generation, an authoritative mutation revision, or a wire field. Increment it whenever a new bootstrap begins or an existing route is suspended or invalidated. Once a value is advanced past, never restore or reuse it. Generation exhaustion is terminal rather than wrapping.

Registration leaves the route inactive with no zone and no bootstrap frames. Character binding, Gate P reservation or activation, and world membership do not independently activate delivery. `ReleaseClientPlayerID`, `UnregisterClient`, persistence-conflict binding removal, successful leave binding release, terminal reader stop, and shutdown transfer invalidate the generation, set the route inactive, release all bootstrap budget, and clear every retained frame before the connection can be selected again.

Bootstrap frames are immutable encoded gameplay frames retained outside the writer-visible Stage 1 outbox. They remain ordinary FIFO traffic: no semantic key, coalescing, priority, replacement, TTL lane, or retry is introduced. Apply the existing maximum frame-size rule before aggregate reservation. Give every frame its original admission timestamp when it first enters either bootstrap or the outbox. Transfer preserves that timestamp, and bootstrap drain rejects a frame whose Stage 1 maximum queue age has elapsed.

Use one explicit accounting owner on each `Client` for entries and bytes across that client’s Stage 1 outbox plus bootstrap buffer. This is a per-connection budget, not a global budget across clients. Reuse the configured `OutboxLimits.MaxEntries` and `OutboxLimits.MaxBytes` as the aggregate ceiling rather than granting each store a full independent allowance. Keep the outbox’s local ring entry and byte checks as defense in depth, but never approximate the combined budget through two unsynchronized `Stats` reads.

Represent a first admission as a reserved frame equivalent to:

    type frameReservation struct {
        budget *clientPendingBudget
        entries int
        bytes   int
        once    sync.Once
    }

    type reservedFrame struct {
        payload     []byte
        admittedAt  time.Time
        reservation *frameReservation
    }

The exact representation may vary, but its ownership contract may not. A fresh admission validates `MaxFrameBytes`, reserves one entry and `len(payload)` bytes under the connection budget, records the current time once, and then gives the reserved frame to either bootstrap or the outbox. The production outbox must accept an already-reserved frame without creating another reservation or replacing `admittedAt`. `EnqueueJSON`, active gameplay enqueue, snapshot admission, welcome, pong, entry failure, save result, and every other direct lifecycle message all use fresh aggregate admission even though direct messages remain route-independent.

Ownership transfer and release are explicit. Before outbox acceptance, the caller owns the reservation and releases it if admission fails. After outbox acceptance, the outbox owns it and releases it when dequeue removes the frame or when abort clears it; normal sealing releases frames as they drain. A bootstrap append transfers ownership to the bootstrap slice. Invalidation, unregister, stale generation, or terminal cleanup releases every frame still owned by bootstrap. Bootstrap-to-outbox transfer moves the same reserved frame without reserve or release and without resetting age. During partial transfer, the outbox owns accepted frames and bootstrap owns the untransferred remainder; terminal failure aborts the outbox to release the former and invalidates bootstrap to release the latter. The reservation’s one-shot release makes racing cleanup idempotent, but callers must still follow this ownership split.

Provide distinct production primitives equivalent to fresh admission, already-reserved outbox admission, and explicit release. Retain a convenience `outbox.TryEnqueue(payload)` only if isolated Stage 1 tests need it; production call sites must flow through the connection-owned budget. Metrics record one logical admission attempt rather than counting bootstrap transfer as another application enqueue. If a fresh active enqueue or bootstrapping append cannot reserve its frame, apply the existing terminal pressure policy; never block, drop, rotate, grow, or let one connection borrow another connection’s allowance.

Add route operations equivalent to:

    func (s *Server) beginClientRouteBootstrap(
        client *Client,
        zoneID string,
    ) (generation uint64, ok bool)
    func (s *Server) suspendClientRoute(
        client *Client,
    ) (clientRouteSnapshot, bool)
    func (s *Server) restoreClientRoute(
        client *Client,
        route clientRouteSnapshot,
    ) bool
    func (s *Server) admitSnapshotDrainBootstrapAndActivate(
        client *Client,
        generation uint64,
        snapshot protocol.WorldSnapshotMessage,
    ) error

`clientRouteSnapshot` stores only the exact prior state, zone, player binding, and the new suspension generation needed to restore a rejected transition on the same registered client. Suspension first advances the client generation, records that current value as the restoration token, and makes the old route ineligible. Restoration verifies registration, the same player binding, inactive suspended state, and that exact token, then restores the prior active state and zone while keeping the advanced generation. It never writes the prior generation backward, never restores retained frames, and cannot match after another invalidation, bootstrap, or rebinding.

For initial entry, complete authorization, database loading, and the potentially blocking parts of Gate P setup before taking the exclusive publication gate. Under the exclusive gate, finish the bounded in-process world/Gate P activation sequence, add the player, capture one complete detached `ZoneSnapshotCopies`, and publish a fresh `bootstrapping` generation with the exact target zone and an empty buffer. Then release the publication gate. Build and encode the protocol snapshot from the detached cut outside server locks. Only publishers that begin after the cut can now acquire the shared gate, and each matching gameplay frame they actually publish appends to this generation’s bootstrap buffer.

`admitSnapshotDrainBootstrapAndActivate` first admits the immutable snapshot bytes to the normal Stage 1 outbox using the aggregate budget. “Admitted,” not “sent,” is the boundary: do not wait for the sole writer or socket acknowledgement. After successful snapshot admission, take the publication gate exclusively so all current mutation publishers finish appending and no new one can begin. Verify registration, character binding, zone, state, and generation. Detach the complete bootstrap frame sequence under its owning lock, release that short lock, and transfer those already-reserved frames into the normal outbox in original FIFO order while retaining the exclusive publication gate. If every transfer succeeds, reacquire the route lock, verify the same generation and an empty buffer, set the route active, and release the publication gate. Later publishers then select the active outbox. Never hold `clientsMu` during outbox admission.

Add the reader-stop foundation in this milestone so bootstrap failure can terminate without leaving an independently draining writer coupled to another command read. Separate reader cancellation from the context that permits handlers and the sole writer to finish. Store a reader-only cancellation function or equivalent one-shot stop signal on `Client`; use its context solely for `wsjson.Read`, and pass the independent session/handler context to command handlers. Define a private `continueReading` versus `stopReadingAfterDrain` disposition, or a recognized sentinel with the same behavior. `WebsocketHandler` ends admitted mutation bookkeeping before honoring it, does not log it as an enqueue failure, and leaves the writer context alive through the bounded graceful-drain interval. If `WaitWriter` reaches the cleanup timeout, call `AbortDelivery` with a fixed internal cleanup failure, discard all remaining outbox frames and their reservations, and then let the existing session cancellation run as the handler returns. Do not claim the final response was delivered after this fallback. Milestone 4 applies this primitive to every terminal entry, leave, and asynchronous conflict path.

If snapshot encoding, aggregate reservation, snapshot admission, bootstrap transfer, age validation, or final generation verification fails, never activate. Advance and invalidate the route generation, release retained frames, stop the reader, and use the terminal writer path. A failed snapshot outbox admission is already terminal. A failed bootstrap transfer must abort rather than leave a snapshot-only session active.

Refactor `BroadcastJSON`, `BroadcastJSONToZone`, `BroadcastJSONToZoneExcept`, and `EnqueueJSONToPlayer` through the publication-aware routing helpers. Global gameplay fan-out targets every active route and every matching bootstrapping route. Zone fan-out matches exact `routeZoneID`; it no longer derives connection eligibility from `State.PlayerIDsInZone`. Player-targeted fan-out uses the matching `playerClients` binding. Encode once per projection cohort. Under short route/accounting locks, reserve and append the same immutable bytes to matching bootstrapping generations; detach active recipients and perform their fresh nonblocking outbox admission outside `clientsMu` while retaining the publication gate’s shared side. Direct `EnqueueJSON(client, ...)` remains route-independent and must not enter the bootstrap buffer, but it must reserve against the same connection aggregate budget.

Audit every production mutation and fan-out call. Game-loop, combat, loot, progression, NPC, merchant, item, player-state, player-membership, and persistence-conflict-related world removal paths that already publish gameplay frames must either use the ordinary publication wrapper or an explicitly documented already-held variant. The exact-cut guarantee requires that a mutation and all gameplay frames it actually publishes remain in the same shared publication interval. Record known non-publishing development or private mutation paths as outside this guarantee; do not invent new replication messages for them in Stage 2. Do not use the gate to perform database I/O, wait for a socket, or introduce Stage 3 replication revisions.

Apply the same bootstrap lifecycle to the legacy development `enter_world` payload, but first require that the requested player exists in `world.State`. An absent legacy player receives one generic `enter_world_failed`, stops reading, drains the response, and closes. A valid legacy snapshot has a non-nil player that matches the binding and therefore passes the same activation verification as authenticated entry.

For zone transition, take the exclusive publication gate before suspending the old active route and attempting the authoritative move. Suspension advances the generation and returns that value as the transition token. A rejected move verifies the token and restores the exact old active state and zone under the current advanced generation before releasing the gate and sending the direct failure. It never restores the previous generation. A successful move broadcasts or records the old-zone departure for other routes, captures the complete new-zone detached cut, advances again to publish a fresh bootstrapping generation for the new zone, and releases the gate. Build, admit, drain, and activate exactly as initial entry, then broadcast the new-zone join to other routes. Failure after the successful authoritative move is terminal; do not restore a semantically false old route.

This bounded bootstrap mechanism is Stage 2 infrastructure only. It closes the capture-to-activation loss window for matching frames actually published after the cut and orders the complete baseline before those FIFO frames. It does not synthesize frames for unpublished mutations, make concurrent mutation order authoritative, reject stale revisions, coalesce state, prioritize traffic, or purge semantic lanes. Record those limitations in `Outcomes & Retrospective`.

Replace `world.IsOnlinePlayerZone`’s negative rule with explicit classification in `server/internal/world/zones.go`. A type or function equivalent to the following is acceptable:

    type PlayerZoneVisibility string

    const (
        PlayerZoneOffline PlayerZoneVisibility = "offline"
        PlayerZoneOnline  PlayerZoneVisibility = "online"
    )

    func PlayerZoneVisibilityFor(zoneID string) (PlayerZoneVisibility, bool)

Classify `rookguard_zone1` offline and `rookguard_zone2` plus `zone_1` online. Unknown returns `ok = false`; `IsOnlinePlayerZone` may remain as a compatibility wrapper that returns true only for explicit online classification. Add tests proving all current zones and fail-closed unknown behavior. Do not use offline classification to suppress that player’s own monster, loot, or combat route after activation.

Add deterministic routing tests with small outboxes and no real socket where possible. Provide hooks or channel-controlled fakes that pause immediately after the detached snapshot cut and before snapshot admission. During that pause, spawn, update, and remove loot and join or leave another visible player through paths that publish their normal gameplay messages. Prove the route is `bootstrapping`, the resulting matching frames enter its buffer, the outbox’s first gameplay frame is the snapshot, every such frame published after the cut is admitted behind it, the buffer becomes empty, and only then does the exact generation become active. Repeat for zone transition.

Also prove a registered and character-bound but inactive client receives welcome/direct failure but no gameplay frame or bootstrap allocation; an absent legacy player is rejected and never routed; a valid legacy player uses the same bootstrap path; direct lifecycle traffic bypasses route state but consumes the same aggregate budget; aggregate entry/byte/frame/age overflow is terminal; no bootstrap frame is silently dropped; failed snapshot admission and failed buffer transfer never activate and stop reading; stale generations cannot drain or restore; a rejected transition restores the prior active state and zone while retaining the advanced generation; successful transition never receives an old-zone frame or a new-zone frame before its snapshot; release/unregister clears route visibility and budget; and concurrent cut, frame publication, drain, activation, unregister, and writer failure pass repeatedly under `-race`.

Add focused aggregate-ownership tests around `MaxEntries`, `MaxBytes`, `MaxFrameBytes`, and `MaxAge`. Fill outbox and bootstrap in different proportions and prove their sum never exceeds one connection’s limits while another connection retains its own independent allowance. Prove a bootstrap transfer neither increments the aggregate count nor changes `admittedAt`; fresh direct `EnqueueJSON` does increment it; dequeue and normal sealed drain release accepted outbox frames; outbox abort releases all accepted frames; invalidation releases bootstrap-owned frames; failed fresh admission releases its caller-owned reservation; and partial transfer followed by terminal abort releases transferred and untransferred ownership exactly once. Run these tests under `-race`.

At the end of this milestone, world membership and persistence ownership no longer imply active gameplay routing. Every initial or transition baseline has one exact cut, matching gameplay frames published after that cut remain bounded and recoverable during encoding, and the connection becomes active only after the snapshot and complete bootstrap generation are admitted FIFO.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol ./internal/transport \
      -run 'Test(PlayerZoneVisibility|ClientRoute|RouteBootstrap|SnapshotCut|ReaderStop|WorldSnapshot|EnterWorld|RookGuardStageTransition|Broadcast)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol ./internal/transport \
      -run 'Test(PlayerZoneVisibility|ClientRoute|RouteBootstrap|SnapshotCut|ReaderStop|WorldSnapshot|EnterWorld|RookGuardStageTransition|Broadcast)'


### Milestone 4: Enforce disposable server sessions and prove Gate P re-entry

Add server-client entry-attempt lifecycle state under `clientsMu`, for example:

    enterWorldAttempted bool

Provide one helper that atomically accepts the first attempt and rejects every later attempt for that `Client`. Call it before decoding either legacy or authenticated entry payloads. On a repeated attempt, enqueue one generic `enter_world_failed` response if possible, request a writer-owned policy close, and return. Never reset the flag when a binding is released.

Use Milestone 3’s reader-only cancellation and terminal disposition for every disposable-session outcome. A synchronous handler returns `stopReadingAfterDrain` after its response and close request. An asynchronous terminal lifecycle sink such as persistence conflict invokes the same idempotent reader stop so a blocked `wsjson.Read` wakes. If the signal races with an admitted handler, that handler completes its mutation accounting, but the loop dispatches no subsequent message.

Centralize terminal response and close ordering enough that every `handleEnterWorld` failure path follows the same rule: enqueue the failure first, request an appropriate writer-owned graceful close so the response may drain, stop the reader, and return the terminal disposition. Authorization and duplicate-session failures use a policy close; internal snapshot/persistence invariant failures use an internal-error close; persistence-pending uses a normal or retry-later policy close with a fixed non-sensitive reason. Do not put loader errors, access tokens, character IDs, persistence details, or arbitrary failure prose in WebSocket close reasons.

Extend the protocol with a stable optional code:

    type EnterWorldFailureCode string

    const EnterWorldFailurePersistencePending EnterWorldFailureCode =
        "persistence_pending"

    type EnterWorldFailedPayload struct {
        Code   EnterWorldFailureCode `json:"code,omitempty"`
        Reason string                `json:"reason"`
    }

Retain `BuildEnterWorldFailedMessage(reason)` for historical callers and add a typed builder or optional-code argument for persistence pending. At the `ResolveBeforeEntry` call site, use `errors.Is(err, persistence.ErrPersistencePending)` before assigning the code. `ErrPersistenceCoordinatorSealed` and every unknown error use generic unavailable/internal behavior and never receive `persistence_pending`. On the client, extend `EnterWorldFailedMessage` with the optional code. `GameClient` reports an entry-terminal event to the page owner. The page destroys the failed game client and displays the persistence-pending-specific modal only when the code matches exactly; every other entry failure uses fixed generic unable-to-enter copy and the same return-to-selection action. Do not render arbitrary server `reason` text in the terminal modal; it may be recorded through the existing sanitized diagnostic path. An entry failure is never followed by continued gameplay on that socket.

After `handleSaveAndLeaveWorld` has received durable success and enqueued `save_and_leave_world_succeeded`, request a normal writer-owned graceful close, stop the reader, and return the terminal disposition. Do not close or stop before enqueue. A failed live leave that Gate P restores remains nonterminal and may continue on the same active route; verify route restoration and existing failure behavior. A terminal-reserved leave result stops the reader and remains terminal as Gate P already specifies.

Build a controlled Gate P transport integration around an in-memory store whose save call can be blocked and whose accepted snapshot becomes the next loader result. Exercise this exact story:

First, open connection A, enter an authenticated character, receive the complete snapshot, perform a durable mutation, and close the browser socket abruptly. Observe that server client A is unregistered, its route is inactive, its writer completes, the world player is removed, and Gate P receives exactly one final immutable snapshot.

While that store call remains blocked, open connection B and manually enter the same character. Authorization and in-process binding occur as today, `ResolveBeforeEntry` refuses the detached record, the server returns `enter_world_failed` with code exactly `persistence_pending`, closes B after draining the response, releases B’s temporary character binding, adds no world player, and performs no second final-snapshot transfer.

Release the store and wait until Gate P covers and reclaims the detached record. Open connection C and enter the character again. In the Go transport integration, assert that C receives a complete snapshot containing the durable mutation and current loot and that C’s server `Client`, outbox pointer, writer completion channel, route state owner, and persistence ticket are all fresh and distinct from A and B. Its numeric route generation may equal a value used by another disposable `Client`; safety comes from checking the generation together with the exact client identity, registration, and binding. No server frame, binding callback, route state, or ticket from A or B may affect C.

Add server tests for one entry attempt per connection, entry failure drain-before-close, successful save response drain-before-close, stale old-client route/binding callbacks after new login, and exactly-once final detach under concurrent writer failure and peer close. Pipeline a mutating command immediately after a repeated entry, a terminal entry failure after authoritative add, and a successful leave; prove the reader stops before dispatching the pipelined command while the preceding response still drains. Exercise the same reader stop from an asynchronous persistence-conflict sink. Add a blocked-writer cleanup test that reaches the configured cleanup timeout, proves `AbortDelivery` discards the remaining outbox and releases aggregate reservations, and does not assert delivery of the final response after escalation. Keep timeout guards short and deterministic; use channel-controlled stores, injected cleanup timing, and fake writers rather than sleeps.

Add client page lifecycle tests proving a persistence-pending entry failure destroys its `GameClient`, presents the pending-specific state, and returns to characters without save or reconnect. Constructing the page again must call the injected `GameClient`, `GameConnection`, and WebSocket factories again, produce distinct browser objects, and receive no callback, promise, or pending state from the previous page. Browser object freshness is proved here, not asserted by the Go transport integration.

At the end of this milestone, every manual attempt is a fresh disposable game session, Gate P safely refuses an early attempt, and a later attempt reconstructs the saved state.

Run from `server` with local-listener permission where required:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/persistence ./internal/transport \
      -run 'Test(TerminalSession|ReaderStop|PersistencePendingReentry|EnterWorld|SaveAndLeave|UnexpectedDisconnect)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/persistence ./internal/transport \
      -run 'Test(TerminalSession|ReaderStop|PersistencePendingReentry|EnterWorld|SaveAndLeave|UnexpectedDisconnect)'

Run from `client`:

    npm test -- --run
    npm run build


### Milestone 5: Document, audit, and demonstrate Stage 2

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md` to describe the current behavior after implementation. Document one-shot game sessions, terminal modal behavior, expected versus unexpected closes, immediate reader stop with independent writer drain and timeout abort, no automatic reconnect, Gate P’s exactly classified typed temporary refusal, fresh browser/server object allocation, loot-complete snapshots, loot-selection reconciliation, the exact snapshot cut, bounded bootstrap buffering, per-connection aggregate bootstrap/outbox accounting, snapshot-first drain and activation, explicit current zone visibility classification, and the fact that the strictly monotonic connection-local route generation is a bootstrap-attempt identifier rather than an entity revision protocol.

Remove stale text that suggests disconnect merely shows inline status, that a failed entry socket can be retried, that world snapshots omit loot by design, or that world membership alone defines recipient eligibility. Preserve the single-authoritative-process limitation, the 30-second default autosave window, Stage 1 queue bounds, Gate P conflict behavior, and Stage 6 synchronous-reader limitation.

Do not mark Stage 3 or later complete. If the roadmap convention records completion evidence, update only Stage 2’s status/check evidence after all acceptance criteria pass. Do not alter its future-stage definitions.

Run the production source audits in `Concrete Steps`. Verify no application source creates a second socket from one `GameConnection`, no terminal page action calls save-and-leave, no terminal handler returns to the reader loop, no entry failure leaves a bootstrap or active route, every production mutation path that publishes gameplay frames keeps those publications inside the publication gate, every gameplay fan-out handles bootstrapping and active routes, every production enqueue participates in the connection aggregate budget, every snapshot call includes loot, and `LootController` reconciles replacement on every snapshot.

Run all focused, race, full server, client, and build commands. Perform a local browser exercise: enter the world, confirm pre-existing loot if available, terminate the server or socket, observe the blocking modal, return to character selection, and confirm a new entry creates a new connection. Use a controlled delayed store or focused integration test for the persistence-pending interval if a live Supabase delay is impractical. Record exact commands and observations in `Artifacts and Notes`.

Stage 2 is complete only when every terminal connection requires character selection and a new login, every old game object graph is destroyed, terminal handlers stop reading before another command can mutate state, early entry is safely refused without waiting, snapshots replace visible loot and its selection state, no gameplay frame precedes the initial or transition snapshot, and no matching gameplay frame actually published after the cut disappears during bootstrap.


## Concrete Steps

All commands run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless an explicit `cd` appears.

Before each milestone, preserve unrelated user changes:

    git status --short
    git branch --show-current
    git log -1 --oneline

Before implementation begins, ensure this ExecPlan itself is tracked in Git so its living progress, decisions, and evidence remain part of the durable execution record. Do not infer permission to stage or commit unrelated files.

Read the relevant diff before editing:

    git diff -- client/src/game-new client/src/shared/types.ts
    git diff -- server/internal/transport server/internal/protocol server/internal/world

Use `apply_patch` for intentional source edits and `gofmt` for changed Go files. Do not overwrite existing files wholesale. Update this plan at every stopping point with completed work, remaining work, discoveries, decisions, evidence, and a revision note.

After Milestone 1:

    cd client
    npm test -- --run
    npm run build

After Milestone 2:

    cd ../server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol ./internal/transport

    cd ../client
    npm test -- --run
    npm run build

After Milestones 3 and 4:

    cd ../server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport ./internal/persistence
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/transport ./internal/persistence

Transport integration tests open local listeners. If the managed sandbox reports `bind: operation not permitted`, rerun the exact command with the repository’s approved local-listener permission and record that distinction.

Before acceptance, audit snapshot completeness:

    rg -n "BuildWorldSnapshot\\(" server -g '!**/*_test.go'
    rg -n "lootContainers|LootContainerCopiesInZone|SnapshotCopiesInZone|applySnapshot|replace\\(" \
      server/internal/protocol server/internal/world \
      client/src/shared/types.ts client/src/game-new

Every production `BuildWorldSnapshot` call must pass zone loot copies from the aggregate detached cut. The client type and `GameClient.applyWorldSnapshot` path must include `lootContainers`; `LootSceneController` must expose scene replacement; and `LootController` must own selection/modal reconciliation.

Audit route eligibility:

    rg -n "routePublicationMu|routeState|routeZoneID|routeGeneration|bootstrapFrames|beginClientRouteBootstrap|suspendClientRoute|restoreClientRoute|admitSnapshotDrainBootstrapAndActivate" \
      server/internal/transport
    rg -n "PlayerIDsInZone\\(" server/internal/transport -g '!**/*_test.go'
    rg -n "registeredClientsSnapshot\\(\\)" server/internal/transport -g '!**/*_test.go'

Transport recipient selection must not use `PlayerIDsInZone` as the connection activation barrier. `registeredClientsSnapshot` may remain for delivery metrics, server shutdown, session cancellation, and other connection-lifecycle operations. Gameplay fan-out must append matching bootstrapping generations or select active routes rather than broadcasting to all registered clients. Audit each authoritative mutation that already emits gameplay frames through its resulting publications so those publications cannot straddle the exclusive snapshot cut. Record non-publishing paths without expanding Stage 2 to invent messages for them.

Audit aggregate admission:

    rg -n "TryEnqueue|TryEnqueueReserved|reserveFreshFrame|releaseReservedFrame|EnqueueJSON|enqueueEncoded|admittedAt|MaxEntries|MaxBytes" \
      server/internal/transport -g '!**/*_test.go'

Every production path that places a frame in the outbox or bootstrap buffer must participate in the same budget owned by that `Client`. A bootstrap transfer uses already-reserved admission; a fresh direct or active message uses fresh admission. There must be no production raw outbox enqueue that bypasses aggregate accounting, no transfer that resets `admittedAt`, and no cleanup branch that abandons a reservation.

Audit server socket ownership and disposable entry:

    rg -n "wsjson\\.Write|\\.Conn\\.Write|\\.Conn\\.Close|\\.Conn\\.CloseNow" \
      server/internal/transport server/cmd/game-server -g '!**/*_test.go'
    rg -n "enterWorldAttempted|enter_world_failed|persistence_pending|ErrPersistencePending|RequestGracefulClose|stopReading|stopReadingAfterDrain" \
      server/internal/transport server/internal/protocol

The socket-method audit may identify only the sole writer’s data and close methods. Entry attempts must be one-shot, only `ErrPersistencePending` may receive the stable pending code, and every terminal response path must stop the reader without canceling the response drain.

Audit browser reuse and terminal action:

    rg -n "\\.connect\\(\\)|new GameConnection|new GameClient|sendSaveAndLeaveWorld|onBackToCharacters" \
      client/src/game-new client/src/router
    rg -n "Disconnected|WebSocket error|alertdialog|persistence_pending" \
      client/src/game-new client/src/shared/types.ts

Production should have one `connect` invocation per newly constructed `GameClient`. The terminal modal’s action path must reach `onBackToCharacters` without calling `sendSaveAndLeaveWorld`.

Run Go formatting and static analysis:

    cd server
    gofmt -w <each changed Go file>
    GOCACHE=/tmp/nahuin-go-cache go vet ./...

Run the complete server suites:

    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...

Run the complete browser checks:

    cd ../client
    npm test -- --run
    npm run build

Review final patch integrity:

    cd ..
    git diff --check
    git status --short
    git diff --stat
    git diff -- . ':(exclude)client/package-lock.json'

The package lock should remain unchanged unless implementation deliberately adds a dependency and records the reason in the Decision Log. This plan expects no new runtime or test dependency.


## Validation and Acceptance

Acceptance is behavioral. A modal that leaves the old connection alive, a snapshot field that only appends loot, a bootstrapping route that silently discards a matching frame published after its cut, or a route state set active before the snapshot and bootstrap generation are admitted does not satisfy Stage 2.

For browser connection lifecycle, a fresh `GameConnection` creates exactly one WebSocket. Calling `connect` again does not create another. Expected page disposal closes the socket and application gate without terminal notification. Unexpected close reports one `socket_closed`; error followed by close reports one event; malformed JSON reports one `protocol_failed`; application rejection or bounded-gate overflow reports one `application_failed`. A stale event after disposal changes nothing.

For browser game lifecycle, terminal notification causes the page owner to destroy the complete old `GameClient` before mounting the terminal view. Ticker, input, controllers, pending quest/NPC/action/merchant/item/save operations, HTTP abort controllers, tutorial timers, application-gate work, Pixi scene, shell, and socket are no longer active. Repeated notification and repeated cleanup are harmless. The modal cannot be dismissed except through its return action.

For navigation, the terminal return action invokes the existing router callback, clears the selected-character local-storage keys, and navigates to `/characters`. It sends no save-and-leave request and performs no reconnect. Selecting a character later constructs new `GameClient` and `GameConnection` objects and a new browser WebSocket.

For server session lifecycle, a WebSocket accepts at most one `enter_world` attempt. Every terminal entry failure response is enqueued before a writer-owned close request and reader stop. Successful save-and-leave enqueues success before stopping the reader and closing. Pipelined mutating commands after those terminal messages are never dispatched, even when the writer is deliberately blocked while draining. A failed leave that Gate P restores remains nonterminal, readable, and active. An asynchronous persistence conflict wakes a blocked reader without canceling the writer drain. No handler calls socket output directly, and the writer remains the sole data/close owner.

For final-snapshot ownership, unexpected close removes the player atomically and transfers exactly one immutable final snapshot to the matching Gate P generation. Writer failure and peer close racing do not submit twice. The old character binding, route, client map entry, outbox, writer, session context, and persistence ticket cannot affect a later connection.

For persistence-pending re-entry, a controlled blocked final save followed by a fresh authorized connection returns one `enter_world_failed` with `payload.code == "persistence_pending"`, adds no player to the world, creates no bootstrap route, closes after the response, and does not wait or poll. A separate sealed-coordinator test returns a generic terminal failure without that code. After the final save is covered, a third fresh connection enters successfully and loads the saved mutation.

For snapshot completeness, server tests show one aggregate world read-lock cut contains matching player, visible players, monsters, NPCs, quests, and every current nonempty exact-zone loot container. Loot is in deterministic ID order with immutable nested data, no other zone appears, and empty arrays serialize as `[]`. The protocol builder operates on detached copies and private fields remain private.

For replace-all application, an initial snapshot creates pre-existing loot. A later same-zone snapshot updates retained containers, creates new ones, and removes absent ones. An empty list clears all. Zone transition replaces old-zone loot. Removing the selected container clears both selected IDs and closes the modal; retaining it refreshes the modal and clears only a missing selected item. Duplicate IDs fail before any scene or interaction state mutates. Incremental spawn/update/remove messages still work after the baseline.

For initial route ordering, a registered client may receive direct welcome or entry failure while inactive, but it retains no gameplay frame. The exclusive publication cut captures detached state and publishes one bootstrapping zone/generation. A loot or player-membership mutation forced through a publishing path after that cut and before snapshot admission places its matching frame in the bounded bootstrap buffer. The normal outbox’s first gameplay frame is `world_snapshot`; every buffered frame published after the cut follows it FIFO; only an empty successfully transferred generation becomes active. If capture, encoding, reservation, admission, transfer, age, or generation verification fails, activation never occurs.

For transition route ordering, exclusive suspension prevents the requester from straddling old and new publication cuts. Suspension advances the generation. A rejected move restores the exact prior active state and zone only if the suspension token still matches, and it keeps the advanced generation rather than restoring an old value. A successful move captures a complete new-zone cut, advances to publish a fresh bootstrap generation under the same exclusive gate, buffers matching new-zone frames published after that cut, admits the new-zone snapshot first, drains the exact generation, and activates only the new zone. Old-zone frames are excluded after suspension. Capture/build/admission/buffer/drain/activation failure is terminal rather than restoring a semantically false old route.

For route concurrency, cut capture, global/zone/player publication, aggregate budget reservation/release, bootstrap append, drain, activation, release, unregister, writer failure, and transition suspension pass repeated tests and the race detector. No mutation and its actually published gameplay frames cross the exclusive cut. JSON encoding and outbox enqueue never hold the world lock or `clientsMu`; no socket wait occurs under the publication gate. A slow writer still cannot delay another client or the game loop through socket I/O. Each client’s bootstrap plus outbox never exceeds that client’s configured aggregate `MaxEntries`/`MaxBytes` ceiling, another connection has an independent allowance, direct messages participate, transfer does not double-count, and transfer never resets frame age.

For zone classification, `rookguard_zone1` is explicitly offline/private for player visibility, `rookguard_zone2` and `zone_1` are explicitly online, and an unknown zone is not assumed online. Private-zone clients still receive their own route-scoped monster, combat, and loot messages after their baseline.

For regression safety, all protocol, world, persistence, and transport tests pass normally and under the race detector. The entire Go suite and `go vet` pass. All client tests and the production TypeScript/Vite build pass. Stage 1 delivery metrics and Gate P persistence metrics retain their fixed identifier-free schemas unless a documented Stage 2 counter is deliberately added; this plan does not require one.

Manual acceptance requires observing the blocking terminal modal after a real unexpected close, returning to character selection without a save request, and seeing a new connection on later entry. If a live persistence delay cannot be produced safely, the controlled integration test is the authoritative pending-window proof; do not introduce arbitrary sleeps into a live database.

The stage is not accepted if any old `GameClient`, browser socket, server `Client`, writer, outbox, route-state owner, pending operation, or persistence ticket is reused; if a terminal handler can dispatch a later pipelined command; if an entry failure can retry on the same socket; if queue admission is described as socket send or browser application; if stale loot or selection survives a replacement snapshot; if a pre-snapshot gameplay frame enters the normal outbox; if a matching gameplay frame published after the cut disappears; if bootstrap and outbox memory are not jointly bounded per connection; if a reservation leaks or releases twice; if transfer resets frame age or restores an older route generation on the same client; if persistence pending waits, polls, or misclassifies another coordinator error; or if Stage 3 through Stage 6 behavior is introduced under Stage 2 names.


## Idempotence and Recovery

This plan adds no database migration and performs no destructive external operation. Client and Go tests use fake sockets, fake stores, local test servers, disposable Pixi structures, and injected lifecycle factories. Every test must close sockets, settle fake-store channels, destroy game/page objects, and wait for writer completion so repeated runs leak no timers, ports, or goroutines.

`GameClient.destroy`, page cleanup, terminal notification, expected connection close, reader stop, server unregistration, route invalidation, bootstrap budget release, writer close requests, cleanup-timeout abort, and Gate P detach are all required to be idempotent. If close/error/application events race, preserve the first terminal classification and ignore later events. If route cleanup wins first, no terminal modal appears. A frame and its aggregate budget reservation are released exactly once even when abort, stale generation, unregister, dequeue, partial transfer, and writer failure race.

If snapshot construction fails before authoritative world entry, send a bounded entry failure, stop reading, and close. If it fails after the player is in the world or after a successful zone mutation, invalidate the bootstrapping generation, release retained frames, and terminate; normal WebSocket cleanup transfers the final current snapshot to Gate P. Do not fabricate an old snapshot, restore an old zone after a committed move, or continue behind an incomplete baseline.

If snapshot admission fails, the Stage 1 outbox is already terminal. Do not retry the frame on the same connection, reset the ring, or activate routing later. The browser must return to selection and create a fresh connection.

If bootstrap transfer fails after snapshot admission, abort the connection so the outbox releases every transferred frame, then invalidate bootstrap so every untransferred frame releases; do not publish a snapshot-only active route. If route activation verification fails because the client was concurrently unregistered, rebound, invalidated, or advanced to another generation, do not publish the route. Request terminal closure if still possible and let generation/binding checks protect newer sessions. Never apply a stale route drain or restoration to a later generation or server client, and never restore an earlier generation after a rejected transition.

If the reader-stop signal races with the current handler, finish that handler’s already admitted mutation bookkeeping but dispatch no new message. Do not cancel the writer-drain context merely to wake the reader. If the writer cannot drain within the cleanup timeout, Stage 2 explicitly calls `AbortDelivery`, releases remaining outbox reservations through abort, and then lets session cancellation wake any remaining writer work as handler cleanup returns. This is new Stage 2 behavior; Stage 1 previously only logged the timeout. After escalation, do not claim that an enqueued terminal response reached the browser.

If a detached final save remains unresolved, retain Gate P’s in-process reservation. Every early manual attempt receives the same typed temporary failure and ends. Do not release the reservation from Stage 2, reload behind it, or reconstruct state from an older database row. Retryable Gate P recovery remains governed by its existing cooldown policy.

If implementation tests expose a missing `GameClient.destroy` cleanup, extend that one canonical method and its tests. Do not solve the issue by leaving the game shell mounted behind the terminal modal or by maintaining two competing teardown paths.

Preserve unrelated working-tree changes. If implementation overlaps user work, inspect and reconcile the exact file rather than resetting or checking it out. Do not edit historical ExecPlans 11 or 12 except for a user-requested factual correction; Stage 2 progress belongs in this file.


## Artifacts and Notes

Planning baseline:

    Branch: quests-npc
    HEAD: 997cde9 chore: update stale info on ExecPlans 11 and 12 after change in message delivery roadmap
    Worktree: clean

Concurrency-review revision baseline:

    Branch: quests-npc
    HEAD: cad375f chore: create ExecPlan 13 - first draft
    Worktree before this revision: clean
    Worktree after this revision: only this tracked ExecPlan is modified

Focused Go baseline:

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/protocol ./internal/world ./internal/persistence ./internal/transport
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/transport

Client baseline:

    $ cd client
    $ npm test -- --run
    Test Files  21 passed (21)
    Tests       66 passed (66)

The npm invocation emits the existing warning that project config `store-dir` will stop working in a future npm major version. It is unrelated to Stage 2.

The implemented Stage 1 delivery path that this plan preserves is:

    producer
      -> JSON encoding
      -> nonblocking bounded per-connection outbox admission
      -> sole writer with per-frame deadline
      -> WebSocket
      -> bounded browser application gate
      -> await world_snapshot application
      -> apply later frames FIFO

The current unsafe initial recipient path is:

    authorize and reserve
      -> add player to world.State
      -> State.PlayerIDsInZone makes client selectable
      -> build and enqueue world_snapshot later

The Stage 2 path must become:

    register connection with inactive route
      -> authorize, load and reserve outside the publication cut
      -> take exclusive publication gate
      -> add or move authoritative player
      -> capture one complete detached world cut including loot
      -> advance and publish bootstrapping zone + connection-local generation
      -> release publication gate
      -> encode snapshot while matching gameplay frames published after the cut buffer
      -> reserve and admit snapshot to that connection's outbox
      -> take exclusive publication gate and freeze publishers
      -> transfer the exact already-reserved bootstrap generation FIFO without resetting age
      -> publish active route only after the buffer is empty
      -> release gate and route later gameplay directly to the outbox

The bootstrap store is writer-invisible. It and the Stage 1 outbox share one explicit entry and byte ceiling independently for each connection. “Admit snapshot” never means waiting for the socket writer; FIFO admission is enough to put the snapshot before transferred post-cut frames. A frame reserves once when first admitted, bootstrap-to-outbox movement transfers that ownership without changing the aggregate count or original timestamp, and dequeue, abort, or bootstrap invalidation releases from exactly one current owner.

The existing Gate P disconnect/re-entry path that this plan surfaces is:

    terminal connection
      -> unregister and clear binding
      -> atomic remove-and-snapshot
      -> DetachOnline owns final snapshot
      -> early fresh entry receives ErrPersistencePending
      -> covered save releases reservation
      -> later fresh entry loads durable state

Record implementation evidence below this baseline as milestones complete. Include concise test names and results rather than full logs.

Milestone 1 browser evidence:

    $ cd client
    $ npm test -- --run
    Test Files  23 passed (23)
    Tests       75 passed (75)

    $ npm run build
    ✓ 822 modules transformed.
    ✓ built in 3.25s

The build retains the existing Vite large-chunk advisory and npm `store-dir` warning. Neither is introduced by Stage 2. New lifecycle tests prove one WebSocket per `GameConnection`, expected-close suppression, close/error/protocol/application one-shot termination, stale-event suppression, destroy-before-modal ordering, idempotent cleanup, and a single return-to-characters action with no save callback.

Milestone 2 snapshot evidence:

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol ./internal/transport
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/transport

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol ./internal/transport
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/transport

    $ cd ../client
    $ npm test -- --run
    Test Files  26 passed (26)
    Tests       82 passed (82)

    $ npm run build
    ✓ 823 modules transformed.
    ✓ built in 2.61s

The transport tests required approved local-listener permission after the managed sandbox returned `bind: operation not permitted`; the same focused command then passed. New tests prove exact-zone filtering, stable container ordering, nil/empty omission, non-nil empty arrays, nested-definition immutability, protocol zone rejection and input detachment, scene replacement, selection/modal reconciliation, duplicate-before-mutation behavior, and incremental updates after a baseline.

Milestone 3 routing evidence:

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol ./internal/transport \
        -run 'Test(PlayerZoneVisibility|SnapshotCopies|ClientRoute|RouteBootstrap|SnapshotCut|InactiveBound|BootstrapTransfer|ExpiredBootstrap|RejectedTransition|SuccessfulTransition|UnregisterReleases|StopClientReader|WorldSnapshot|EnterWorld|RookGuardStageTransition|Broadcast)'
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/transport

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol ./internal/transport \
        -run 'Test(PlayerZoneVisibility|SnapshotCopies|ClientRoute|RouteBootstrap|SnapshotCut|InactiveBound|BootstrapTransfer|ExpiredBootstrap|RejectedTransition|SuccessfulTransition|UnregisterReleases|StopClientReader|WorldSnapshot|EnterWorld|RookGuardStageTransition|Broadcast)'
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/transport

    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    all Go packages passed

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    all Go packages passed

The first full race run exposed a resident-player pointer read in the post-entry join publication. The join now uses the detached player copy from the exact snapshot cut, and the complete race suite passed on rerun. Focused route tests prove inactive binding exclusion, exclusive-cut publisher blocking, snapshot-first FIFO drain, transition old-zone exclusion/new-zone buffering, strict generation advance on rejected restoration, shared direct/bootstrap pressure, independent per-client allowance, transfer identity and timestamp preservation, age failure without activation, unregister release, and reader-only cancellation.

Milestone 4 terminal-session evidence:

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport ./internal/persistence \
        -run 'Test(TerminalSession|ReaderStop|PersistencePendingReentry|RepeatedEnterWorld|OnlinePersistenceConflict|EntryBarrier|SealedEntryBarrier|EnterWorld|SaveAndLeave|UnexpectedDisconnect|QuestOneProgresses)' -count=1
    ok  nahuin/server/internal/transport
    ok  nahuin/server/internal/persistence

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/persistence ./internal/transport \
        -run 'Test(TerminalSession|ReaderStop|PersistencePendingReentry|RepeatedEnterWorld|OnlinePersistenceConflict|EntryBarrier|SealedEntryBarrier|EnterWorld|SaveAndLeave|UnexpectedDisconnect|QuestOneProgresses)' -count=1
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/transport

    $ cd ../client
    $ npm test -- --run
    Test Files  27 passed (27)
    Tests       87 passed (87)

    $ npm run build
    ✓ 824 modules transformed.
    ✓ built in 2.95s

The controlled re-entry store blocks A’s final save, exposes the exact detached snapshot, and makes the accepted snapshot the next versioned loader result. Tests prove response-before-close for pending entry and successful leave, exact-code presentation, generic sealed-coordinator behavior, no load during B, fresh A/B/C ownership, stale-ticket callback rejection, immutable mutation recovery, loot-complete C baseline, repeated-entry and post-authoritative-add reader stop before a pipelined move, asynchronous conflict reader stop while its writer is blocked, and continued ping handling after a restored live leave.

Milestone 5 final evidence:

    $ cd server
    $ gofmt -l $(rg --files -g '*.go')
    # no output

    $ GOCACHE=/tmp/nahuin-go-cache go vet ./...
    # success

    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    all Go packages passed

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    all Go packages passed

    $ cd ../client
    $ npm test -- --run
    Test Files  27 passed (27)
    Tests       87 passed (87)

    $ npm run build
    ✓ 824 modules transformed.
    ✓ built in 2.93s

The source audits cover every production snapshot builder, loot replacement path, route selector, aggregate admission owner, socket write/close call, terminal entry outcome, browser connection constructor, and terminal action. They found one restore-publication gap in save-and-leave, which was fixed and covered by observer ordering plus live-session continuation.

For the local browser exercise, a temporary untracked development harness imported the real `createGameClientPage` and translated only its object-form entry envelope to the existing legacy development player. On a fresh local Vite port, the real game entered Zone 1 with one canvas. Stopping the server replaced the complete game shell with a focused `alertdialog` titled “Connection ended” and one “Return to character selection” button. The action returned without save/reconnect; restarting the server and choosing “Enter again” rebuilt the game successfully. Returning after a second terminal close reported `Game sockets created: 2`. The temporary harness and local processes were removed/stopped after the exercise. The controlled Go A/B/C integration remains the acceptance evidence for loot and the live Gate P pending interval, which development-only browser mode cannot exercise without server persistence credentials.


## Interfaces and Dependencies

Use the existing TypeScript, DOM, Pixi.js, Go standard library, `github.com/coder/websocket`, and current Supabase persistence interfaces. This plan expects no new runtime or test dependency and no database change.

In `client/src/game-new/network/GameConnection.ts`, expose or retain contracts equivalent to:

    export type ConnectionTerminationKind =
      | "socket_closed"
      | "socket_error"
      | "protocol_failed"
      | "application_failed";

    export type ConnectionTermination = {
      kind: ConnectionTerminationKind;
      closeCode?: number;
      error?: Error;
    };

    export type GameConnectionOptions = {
      characterId: string;
      accessToken: string;
      onStatus: (status: "connecting" | "online") => void;
      onMessage: (message: ServerMessage) => void | Promise<void>;
      onTermination: (termination: ConnectionTermination) => void;
    };

    class GameConnection {
      connect(): void;
      close(): void;
      isOpen(): boolean;
    }

`connect` is one-shot. `close` is expected disposal. `onTermination` is called at most once and only for unexpected terminal behavior. Tests may use an injected WebSocket factory or a stubbed global, but production constructs the browser’s native `WebSocket`.

In `client/src/game-new/createGameClientPage.ts` and an adjacent lifecycle file if useful, define a page owner that can be tested through narrow factories:

    type GameClientPageLifecycleDependencies = {
      createClient: (...) => GameClientLike;
      mountTerminalView: (...) => TerminalViewHandle;
    };

    type GameClientLike = {
      start(): Promise<void>;
      destroy(): void;
    };

Production supplies the real `GameClient` and DOM view. Tests supply fakes. Do not export more of `GameClient` than required solely for tests.

The terminal view needs:

    type TerminalSessionPresentation =
      | { kind: "disconnected" }
      | { kind: "entry_failed" }
      | { kind: "persistence_pending" };

    type TerminalViewHandle = {
      destroy(): void;
    };

Its only action is `onReturnToCharacters`. It has no reconnect or save callback.

In `server/internal/protocol/player_messages.go`, add:

    type EnterWorldFailureCode string

    const EnterWorldFailurePersistencePending EnterWorldFailureCode =
        "persistence_pending"

    type EnterWorldFailedPayload struct {
        Code   EnterWorldFailureCode `json:"code,omitempty"`
        Reason string                `json:"reason"`
    }

Update the matching client type with `code?: "persistence_pending"` or a named string union that can grow without making unknown codes fatal. The wire `reason` remains available for protocol compatibility and sanitized diagnostics, but it is not part of `TerminalSessionPresentation` and is never rendered as modal copy.

In `server/internal/world/state_loot.go`, define:

    func (s *State) LootContainerCopiesInZone(zoneID string) []LootContainer

The returned slice and every `Items` slice are detached and deterministically ordered.

In the same package, provide the single-cut aggregate used by transport:

    type ZoneSnapshotCopies struct {
        ZoneID         string
        Player         *RuntimePlayer
        Players        []RuntimePlayer
        Monsters       []RuntimeMonster
        NPCs           []RuntimeNPC
        LootContainers []LootContainer
    }

    func (s *State) SnapshotCopiesInZone(
        zoneID string,
        playerID string,
        includeOtherPlayers bool,
    ) ZoneSnapshotCopies

This method takes `State.mu.RLock` exactly once and returns only detached data.

In `server/internal/protocol/world_messages.go`, the completed payload includes:

    type WorldSnapshotPayload struct {
        ZoneID         string                `json:"zoneId"`
        Player         *PlayerSnapshot       `json:"player,omitempty"`
        Players        []PlayerSnapshot      `json:"players"`
        Monsters       []MonsterSnapshot     `json:"monsters"`
        NPCs           []NPCSnapshot         `json:"npcs"`
        LootContainers []world.LootContainer `json:"lootContainers"`
        Quests         QuestJournalSummary   `json:"quests"`
    }

Update `BuildWorldSnapshot` with an explicit loot argument. Do not use a variadic compatibility parameter because every call site must consciously provide the complete baseline.

In `client/src/game-new/loot/LootSceneController.ts`, define:

    replace(containers: LootContainerPayload[]): void

In `client/src/game-new/loot/LootController.ts`, define:

    applySnapshot(containers: LootContainerPayload[]): void

`GameClient.applyWorldSnapshot` first invokes a pure duplicate-`containerId` validator on the complete `lootContainers` array. Only after that succeeds may it await the scene’s map/snapshot application. It then invokes the controller method, which delegates rendered replacement to the scene and reconciles selection and modal state. `LootSceneController.replace` may call the same validator defensively, but the initial call is what guarantees duplicate loot fails before any snapshot-driven scene or interaction mutation.

In `server/internal/transport/server.go`, add:

    type clientRouteState uint8

    const (
        clientRouteInactive clientRouteState = iota
        clientRouteBootstrapping
        clientRouteActive
    )

    type clientPendingBudget struct {
        mu      sync.Mutex
        entries int
        bytes   int
        limits  OutboxLimits
    }

    type frameReservation struct {
        budget  *clientPendingBudget
        entries int
        bytes   int
        once    sync.Once
    }

    type reservedFrame struct {
        payload     []byte
        admittedAt  time.Time
        reservation *frameReservation
    }

The payload is immutable after encoding. Keep route fields and the bootstrap slice behind `clientsMu`; keep aggregate entry/byte reservation state behind the connection-owned budget lock:

    type Client struct {
        PlayerID              string
        PersistenceAuthorized bool
        PersistenceTicket     persistence.PersistenceTicket

        enterWorldAttempted bool
        routeState          clientRouteState
        routeZoneID         string
        routeGeneration     uint64
        bootstrapFrames     []reservedFrame
        bootstrapBytes      int

        // Existing delivery-owned fields remain behind deliveryMu.
        pendingBudget clientPendingBudget
    }

Add `routePublicationMu sync.RWMutex` to `Server`.

In `server/internal/transport/outbox.go` and the `Client` delivery helpers, provide contracts equivalent to:

    func (c *Client) reserveFreshFrame(
        payload []byte,
        admittedAt time.Time,
    ) (reservedFrame, error)

    func releaseReservedFrame(frame reservedFrame)

    func (o *outbox) TryEnqueueReserved(frame reservedFrame) error

`reserveFreshFrame` validates frame size and aggregate `MaxEntries`/`MaxBytes`, then returns one owned reservation. `TryEnqueueReserved` preserves `admittedAt`; on success the outbox takes ownership, and on failure the caller retains ownership. Outbox dequeue and abort release accepted reservations. Bootstrap invalidation releases bootstrap-owned reservations. The production fresh-enqueue wrapper used by `EnqueueJSON`, snapshots, active gameplay, and lifecycle messages reserves and then either transfers ownership to the outbox or releases on rejection. Raw `outbox.TryEnqueue(payload)` may remain only as a convenience adapter for isolated Stage 1 tests and must not be a production bypass. A transfer from bootstrap calls `TryEnqueueReserved` directly and does not reserve or record metrics again.

Add route operations equivalent to:

    type clientRouteSnapshot struct {
        state                clientRouteState
        zoneID               string
        playerID             string
        suspensionGeneration uint64
    }

    func (s *Server) beginClientEnterWorld(client *Client) bool
    func (s *Server) beginClientRouteBootstrap(
        client *Client,
        zoneID string,
    ) (uint64, bool)
    func (s *Server) suspendClientRoute(client *Client) (clientRouteSnapshot, bool)
    func (s *Server) restoreClientRoute(
        client *Client,
        route clientRouteSnapshot,
    ) bool
    func (s *Server) admitSnapshotDrainBootstrapAndActivate(
        client *Client,
        generation uint64,
        snapshot protocol.WorldSnapshotMessage,
    ) error

`suspendClientRoute` advances `routeGeneration` and returns that new value as `suspensionGeneration`. `restoreClientRoute` verifies that value and restores only `state` and `zoneID`; it leaves `routeGeneration` unchanged at the advanced value. A successful transition calls `beginClientRouteBootstrap`, which advances again for the new attempt. Names may adapt to repository style, but the exact-cut, per-connection aggregate-budget ownership, strictly monotonic generation, lock-order, drain, and lifecycle semantics may not. Do not expose route state on the wire or use it as entity order.

Recipient helpers retain their current public shapes where practical:

    func (s *Server) BroadcastJSON(message any)
    func (s *Server) BroadcastJSONToZone(zoneID string, message any)
    func (s *Server) BroadcastJSONToZoneExcept(
        zoneID string,
        excludedPlayerID string,
        message any,
    )
    func (s *Server) EnqueueJSONToPlayer(playerID string, message any)

Their publication-aware implementation encodes once, freshly reserves and appends immutable frames to matching bootstrapping routes, and detaches active recipients for fresh nonblocking outbox admission outside `clientsMu`. Mutation callers use an already-held shared-publication variant so the authoritative mutation and the frames it actually publishes cannot straddle the snapshot cut.

In `server/internal/transport/websocket.go` and client lifecycle state, use a reader-only stop contract equivalent to:

    type messageDisposition uint8

    const (
        continueReading messageDisposition = iota
        stopReadingAfterDrain
    )

    func (s *Server) stopClientReader(client *Client)

The exact representation may instead be a private recognized sentinel, but it must not be logged as an enqueue failure, must wake a blocked read for asynchronous terminal events, and must not cancel the writer context before the sealed outbox drains. In WebSocket deferred cleanup, wait for the writer through `clientWriterCleanupTimeout`; if that wait expires, call `client.AbortDelivery` with a fixed internal cleanup cause and close reason before the deferred session cancellation runs. Abort owns release of every reservation still accepted by the outbox. Do not call abort merely because the reader stopped; it is the fallback only after graceful drain exceeds the bound or another terminal delivery failure already requires it.

In `server/internal/world/zones.go`, provide explicit current classification:

    type PlayerZoneVisibility string

    const (
        PlayerZoneOffline PlayerZoneVisibility = "offline"
        PlayerZoneOnline  PlayerZoneVisibility = "online"
    )

    func PlayerZoneVisibilityFor(
        zoneID string,
    ) (PlayerZoneVisibility, bool)

`IsOnlinePlayerZone` may wrap it for existing callers. Unknown is not online.

Retain the existing Gate P interface. Stage 2 depends only on:

    ResolveBeforeEntry(playerID string) error
    ReserveEntry(playerID string, loadedRevision int64) (PersistenceTicket, error)
    ActivateEntry(ticket PersistenceTicket) error
    DetachOnline(
        ticket PersistenceTicket,
        snapshot world.PlayerPersistenceSnapshot,
    ) error

Do not add a wait method for entry. Only `errors.Is(err, persistence.ErrPersistencePending)` maps immediately to the stable failure code. `ErrPersistenceCoordinatorSealed` and unknown errors remain generic terminal failures.


Revision note (2026-07-28 13:49Z): Created the initial self-contained Stage 2 ExecPlan after reviewing the revised roadmap and completed ExecPlans 11 and 12. The plan fixes the browser destroy-before-modal lifecycle, one-shot browser and server connection semantics, typed Gate P early-entry refusal, loot-complete replace-all snapshots, connection-owned snapshot-before-route activation, explicit current zone visibility classification, comprehensive concurrency and re-entry tests, and strict exclusions for Stages 3 through 6. No application implementation was made.

Revision note (2026-07-28 16:32Z): Revised the plan after concurrency review and design discussion. Replaced the inactive-route-only barrier with one exact aggregate snapshot cut, an `inactive`/`bootstrapping`/`active` route state machine, a connection-local generation, and a bounded writer-invisible FIFO whose frames are admitted only after the snapshot. Added a shared/exclusive gameplay publication gate, combined bootstrap/outbox accounting, immediate reader stop with independent writer drain, controller-owned loot selection reconciliation, pre-mutation duplicate validation, valid-player-only legacy entry, exact `ErrPersistencePending` classification, independently buildable milestone tests, and separate Go/browser freshness assertions. No application implementation was made.

Revision note (2026-07-28 17:59Z): Revised the plan after a second concurrency and ownership review plus user discussion. Route generation is now a strictly monotonic per-client bootstrap-attempt identifier: suspension and invalidation advance it, rejected transition restoration verifies the suspension token and restores only state and zone under the advanced value, and no old generation is reused. The bootstrap and outbox now have concrete per-connection aggregate reservation ownership, fresh versus already-reserved admission, original timestamp preservation, direct-message participation, and exact dequeue/abort/invalidation/partial-transfer release rules using the actual `MaxBytes` field. The snapshot-cut guarantee now covers matching gameplay frames actually published after the cut and explicitly does not invent replication for silent mutations. Duplicate loot validation occurs before any snapshot mutation, and cleanup timeout explicitly escalates graceful drain to `AbortDelivery`. No application implementation was made.

Revision note (2026-07-28 18:46Z): Completed Milestone 1. Added the one-shot browser connection lifecycle, typed one-shot terminal events, malformed-JSON failure, page-owned destroy-before-modal lifecycle, accessible return-only terminal modal, client entry-failure presentation mapping, and DOM-independent lifecycle/fake-WebSocket tests. Recorded 23 passing client test files, 75 passing tests, and a successful production build.

Revision note (2026-07-28 18:54Z): Completed Milestone 2. Added deeply detached deterministic zone loot copies, loot-bearing protocol snapshots with zone validation and independent storage, client duplicate validation before snapshot mutation, replace-all rendered loot, controller-owned selection/modal reconciliation, and focused server/client tests. Recorded focused Go and Go race success, 26 passing client test files with 82 tests, and a successful production build.

Revision note (2026-07-28 19:22Z): Completed Milestone 3. Added the one-lock aggregate zone cut, explicit fail-closed zone visibility, publication gate, inactive/bootstrapping/active connection routes, strictly monotonic generations, bounded writer-invisible bootstrap FIFO, snapshot-first transfer and activation, shared outbox/bootstrap reservation accounting, original admission-time preservation, route-aware gameplay fan-out, reader-only cancellation, and cleanup-timeout abort. Recorded focused and complete Go success under normal and race execution, including the detached-player fix discovered by the first full race run.

Revision note (2026-07-28 19:43Z): Completed Milestone 4. Added one-attempt server entry state, centralized terminal response/close/reader-stop ordering, generic versus exactly typed entry failures, successful-leave terminal closure, asynchronous persistence-conflict reader cancellation, fixed non-sensitive close reasons, exact entry-failure browser presentation, and fresh-page lifecycle coverage. Added a channel-controlled A/B/C Gate P integration plus pipeline, blocked-writer, save-success, restored-leave, sealed-coordinator, and stale-callback tests. Recorded focused Go success normally and under the race detector, 27 passing client files with 87 tests, and a successful production build.

Revision note (2026-07-28 19:59Z): Completed Milestone 5 and ExecPlan 13. Updated README and all required architecture, decision, development, and productionization documents. Completed snapshot, route, aggregate admission, socket-owner, disposable-entry, and browser-action audits. Fixed the audit-discovered save/restore publication gap by pairing player removal/restoration with left/join publication under the route gate. Recorded clean formatting, `go vet`, full normal and race Go success, 27 client files with 87 tests, a successful production build, and a local browser exercise proving destroy-before-modal, the one-action return, and a second fresh socket/session.
