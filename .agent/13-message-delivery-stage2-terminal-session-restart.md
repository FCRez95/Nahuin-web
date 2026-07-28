# Make every terminated game connection restart from a fresh session

This ExecPlan is a living document. Keep the sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` current while implementing the work.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan implements only Stage 2, “Terminal session restart,” from the repository-root `nahuin-message-delivery-roadmap.html`. It builds on the completed transport isolation in `.agent/11-message-delivery-stage1-transport-isolation.md` and the completed runtime persistence checkpoint in `.agent/12-message-delivery-persistence-gate.md`, but it repeats the relevant contracts here so a contributor can execute this plan from the current working tree without prior conversation.


## Purpose / Big Picture

After this work, a browser whose realtime connection becomes unsafe will stop playing immediately, destroy the complete old game session, and show one blocking explanation with one immediate action: return to character selection. That return does not send `save_and_leave_world`, wait on the dead socket, poll persistence, or reconnect automatically. Selecting a character again constructs a new `GameClient`, a new browser WebSocket, a new server `Client`, a new sole writer, and a new bounded outbox.

The server already transfers an unexpected disconnect’s final immutable player snapshot to the Gate P persistence coordinator. Stage 2 makes that ownership visible in the login lifecycle. If the player returns before the detached final snapshot is safely covered, the new connection receives a stable typed `persistence_pending` entry failure and is closed. The browser returns to character selection, where the player can manually try again later. When persistence has completed, another fresh login loads the saved state.

Every admitted `world_snapshot` becomes a complete replace-all baseline for the current zone. It includes visible players, monsters, NPCs, the owner’s quest journal, and every current nonempty loot container in the zone. Applying a later snapshot removes local loot that is no longer present. A newly entered or transitioned connection does not participate in gameplay broadcasts until its baseline snapshot has been admitted to its Stage 1 outbox.

A human can see the result by entering the world, causing an abrupt connection close, observing the blocking disconnection modal, returning to character selection, and selecting the same character again. If Gate P is still saving, the browser shows a stable “still saving” entry failure and returns to selection without polling. After the save completes, a later manual attempt creates a new connection and reconstructs the player, players, monsters, NPCs, quests, and pre-existing loot. A controlled server test proves that no route-scoped gameplay message is admitted before the initial or zone-transition snapshot.


## Progress

- [x] (2026-07-28 13:49Z) Read `.agent/PLANS.MD`, the revised Stage 2 roadmap, the completed ExecPlans 11 and 12, and the current client connection/page/session lifecycle, server registration and routing paths, Gate P entry barrier and disconnect transfer, snapshot protocol, world loot storage, and online-zone classification.
- [x] (2026-07-28 13:49Z) Recorded a clean planning baseline at `997cde9` on branch `quests-npc`: focused Go protocol, world, persistence, and transport tests pass; the client has 21 passing test files and 66 passing tests.
- [x] (2026-07-28 13:49Z) Created this implementation-ready Stage 2 ExecPlan without changing application code, tests, protocol payloads, database schema, or documentation.
- [ ] Milestone 1: make the browser connection and game page terminal, one-shot, and fully disposable.
- [ ] Milestone 2: add loot-complete world snapshots and replace-all client application.
- [ ] Milestone 3: add connection-owned routing admission and snapshot-before-route activation.
- [ ] Milestone 4: enforce one server game session per WebSocket and prove Gate P’s typed early re-entry refusal.
- [ ] Milestone 5: complete documentation, audits, regression validation, and live acceptance.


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

- Observation: World membership currently activates routing too early.
  Evidence: authenticated entry adds the player to `world.State` before building and enqueueing the snapshot. `BroadcastJSONToZoneExcept` asks `State.PlayerIDsInZone` for recipients and then selects clients by `Client.PlayerID`, so the new connection can become eligible for a zone delta before its snapshot is admitted.

- Observation: Zone transition has the same ordering gap.
  Evidence: `handleAdvanceRookGuardStage` changes the player’s authoritative zone before building and enqueueing the new snapshot. Recipient selection uses the changed world zone immediately, so a concurrent new-zone broadcast can target the connection before the transition snapshot.

- Observation: Gating only `BroadcastJSONToZone` would be incomplete.
  Evidence: gameplay uses `BroadcastJSON`, `BroadcastJSONToZone`, `BroadcastJSONToZoneExcept`, and `EnqueueJSONToPlayer`. Global loot and spell fallbacks and targeted progression notifications could bypass a zone-only active flag. Every server-initiated gameplay fan-out helper must select only route-active sessions, while direct lifecycle responses such as welcome, entry failure, persistence conflict, and save result continue to use `EnqueueJSON` deliberately.

- Observation: The current online-zone helper is an open-ended negative test.
  Evidence: `world.IsOnlinePlayerZone` returns true for every zone except `rookguard_zone1`. A newly introduced private or offline zone would silently become multiplayer-visible unless a contributor remembered to edit the exception. Stage 2 should classify known zones explicitly and fail unknown zones closed for player visibility.

- Observation: The server already cancels a session reader when its sole writer finishes.
  Evidence: `Client.completeWriter` closes `writerDone` and calls the stored session cancellation function. A write timeout, terminal outbox failure, graceful server close, or peer failure therefore causes the WebSocket handler to leave its read loop and execute the existing final-snapshot cleanup.

- Observation: The current Vitest configuration uses the default Node environment and has no DOM emulation dependency.
  Evidence: `client/vite.config.ts` does not configure a browser-like test environment, and `client/package.json` has no `jsdom` or `happy-dom`. Keep lifecycle logic testable through injected factories and pure state transitions instead of adding a large test-only DOM dependency solely for this modal. Validate the small DOM view through TypeScript/build checks and a browser exercise.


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

- Decision: Gracefully close the server connection after a successful save-and-leave result.
  Rationale: the response must drain first, but the game session has ended and must not accept another character or command on the same socket. The browser’s route navigation may close concurrently; both paths remain idempotent under the Stage 1 writer owner.
  Date/Author: 2026-07-28 / Codex.

- Decision: Add the stable entry failure code `persistence_pending` while retaining a human-readable reason.
  Rationale: client behavior needs a durable machine-readable discriminator, while prose can change for presentation. This plan does not require a broad error-catalog redesign for every historical entry failure.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Reuse Gate P’s `ResolveBeforeEntry` barrier and never wait or poll from Stage 2.
  Rationale: Gate P already serializes detached final-snapshot ownership. A fresh request receives a temporary refusal and ends; later manual entry is a new request with a new socket. A second persistence mechanism would create conflicting ownership.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Add all current nonempty zone loot containers to `world_snapshot` and apply the field by replacement.
  Rationale: a baseline is complete only if a container that predates the connection appears, and replacement is necessary to remove stale local containers on same-zone and transition snapshots. Loot item slices must be deep copied so snapshot encoding cannot observe later mutation.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: Keep routing admission state on the server `Client`, protected by `Server.clientsMu`, and separate it from world membership.
  Rationale: world presence is authoritative simulation state, while route activation is a per-connection delivery barrier. Conflating them is the existing race. The client route begins inactive, records an active zone only after snapshot admission, and is cleared before unregistration seals delivery.
  Date/Author: 2026-07-28 / Codex.

- Decision: Make every gameplay fan-out helper select only route-active sessions.
  Rationale: gating only zone broadcasts leaves global and player-targeted gameplay messages able to cross the baseline. Direct per-connection lifecycle responses intentionally bypass this gate because they establish or end the session rather than mutate the replicated zone view.
  Date/Author: 2026-07-28 / Codex.

- Decision: Admit the snapshot before publishing the route under `clientsMu`, without holding `clientsMu` during JSON encoding or outbox admission.
  Rationale: a routed producer can observe active state only after the snapshot’s nonblocking `TryEnqueue` has completed. This establishes the required happens-before edge while preserving Stage 1’s rule that server locks are not held during encoding or enqueue.
  Date/Author: 2026-07-28 / Codex.

- Decision: Do not add a bootstrap delta buffer in Stage 2.
  Rationale: the roadmap requires that no routed delta precede the snapshot; it does not introduce a second connection queue or semantic coalescing policy. A bounded bootstrap buffer would duplicate memory accounting and begin Stage 4 prematurely. Build the snapshot as late as possible, publish routing immediately after admission, and record that Stage 2 is an admission barrier rather than a new mutation-order protocol.
  Date/Author: 2026-07-28 / User and Codex.

- Decision: A snapshot build or admission failure after authoritative entry or zone mutation is terminal.
  Rationale: the server cannot safely continue a session whose client lacks the required baseline. Routing remains inactive, the writer closes through the existing owner, and the WebSocket cleanup transfers the current final snapshot to Gate P.
  Date/Author: 2026-07-28 / Codex.

- Decision: Replace the negative online-zone check with explicit classification of every current gameplay zone.
  Rationale: `rookguard_zone1` is private/offline for player visibility, while `rookguard_zone2` and `zone_1` are online. Unknown zones must not silently gain multiplayer player visibility. This classification affects player visibility and collision policy; it does not prevent a private zone’s connection from receiving its own monster and loot traffic after baseline activation.
  Date/Author: 2026-07-28 / Codex.

- Decision: Preserve Stage 1’s volatile FIFO and Gate P’s durable coordinator as separate implementations.
  Rationale: the outbox may terminate a connection and never retries an uncertain WebSocket write. Persistence retries acknowledged database operations and may retain a detached snapshot. Sharing a queue or clock would weaken both contracts.
  Date/Author: 2026-07-28 / User and Codex.


## Outcomes & Retrospective

Planning is complete and implementation has not begun. The current tree still has the Stage 1 bounded sole-writer transport and browser application gate, plus Gate P’s disconnect persistence and entry reservation. It does not yet have a terminal browser modal, one-shot connection enforcement, stable typed persistence-pending wire data, loot-bearing replacement snapshots, or connection-owned route activation.

At completion, update this section with the observed browser behavior, exact focused/full test totals, race-detector evidence, route-order evidence, early re-entry evidence, and any difference between the planned and implemented lifecycle. Record any remaining limitation honestly, especially the deliberate absence of Stage 3 revisions, Stage 4 semantic coalescing, automatic reconnect, cross-process ownership leases, and a second bootstrap queue.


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

The server outbox is a fixed bounded FIFO implemented in `server/internal/transport/outbox.go`. “Snapshot admission” means the immutable encoded `world_snapshot` bytes were accepted by that outbox. It does not claim that the socket wrote them or that the browser applied them. Stage 1 supplies the later writer order and browser application order. If admission fails, the outbox is terminal and the session must end.

Authenticated entry is implemented in `server/internal/transport/websocket_handlers.go::handleEnterWorld`. It authorizes the character, claims its in-process binding, asks Gate P to resolve the entry barrier, performs a revision-fenced database load, reserves a Gate P record, initializes world persistence metadata, adds the player to the world, activates the persistence record, stores the persistence ticket on the client, builds a snapshot, enqueues it, and broadcasts player joined. Stage 2 inserts route activation after snapshot admission without changing that persistence order.

Zone transition is `handleAdvanceRookGuardStage`. It moves the authoritative player from `rookguard_zone1` to `rookguard_zone2`, broadcasts departure, builds a snapshot, enqueues it, and broadcasts entry. Stage 2 suspends the old connection route before the transition and activates the new route only after snapshot admission. A rejected transition restores the old route. A successful mutation followed by a snapshot failure is terminal.

Gate P’s interface is `persistence.RuntimePersistenceCoordinator` in `server/internal/persistence/runtime_coordinator.go`. The relevant calls are `ResolveBeforeEntry`, `ReserveEntry`, `ActivateEntry`, `DetachOnline`, and the existing leave/shutdown transitions. `ResolveBeforeEntry` is an immediate in-process check, not a blocking poll. A detached record remains reserved while its final revision is saving; the next authorized entry receives `ErrPersistencePending`.

`server/internal/protocol/world_messages.go` defines the wire snapshot. `server/internal/protocol/snapshots.go::BuildWorldSnapshot` converts detached world copies into protocol projections. The state copy functions for players, monsters, and NPCs live in `server/internal/world`. Loot containers are stored as pointers in `world.State.LootContainers`; a new copy function must copy each container value and its `Items` slice while holding the state read lock, filter by zone, omit nil/empty containers, and return deterministic ordering.

The client loot scene is `client/src/game-new/loot/LootSceneController.ts`. It currently applies or removes one container and destroys all state only when the controller itself is destroyed. Add explicit replacement so a snapshot is authoritative even when the map did not change.

`world.IsOnlinePlayerZone` in `server/internal/world/zones.go` controls whether other players are visible and collide. `rookguard_zone1` is private/offline for player visibility. `rookguard_zone2` and `zone_1` are online. Route activation is separate: a private-zone connection still needs its own monster, combat, and loot messages after its snapshot.


## Scope Boundaries

This plan includes terminal browser detection and presentation; complete old-client destruction; one-shot browser and server connection semantics; fresh object allocation on manual re-entry; stable typed persistence-pending entry refusal; graceful connection closure after entry failure and successful leave; loot-bearing replace-all snapshots; connection-owned inactive/active route state; initial and zone-transition snapshot admission barriers; explicit current zone visibility classification; regression, race, and manual acceptance tests; and documentation of the resulting behavior.

This plan does not add automatic reconnect, persistence polling, a loading loop that waits for Gate P, reuse of a terminated `GameClient`, reuse of a server outbox, or reuse of a persistence ticket. It does not change Supabase authentication or character-selection CRUD.

This plan does not add client-visible authoritative entity revisions, tombstones, mutation counters, out-of-order rejection, or same-ID reappearance logic. Those are Stage 3. Gate P’s persistence revision and lifecycle generation remain internal and must not be reused as replication order.

This plan does not add semantic outbox classes, latest-state replacement, ephemeral TTL, priority, fair scheduling, zone-state purge policy, combined global memory budgets, or a bootstrap delta buffer. Those are Stage 4 concerns. Every current outbound frame remains the Stage 1 FIFO traffic that closes on unsafe pressure.

This plan does not add quadrant lookup, visible-entity sets, visibility entry/exit, distance filtering, or interest-based fan-out. Those are Stage 5. Recipient selection remains global, player-targeted, or zone-targeted according to current call sites, with the new prerequisite that the connection route is active.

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

In `LootSceneController`, add replacement behavior equivalent to:

    replace(containers: LootContainerPayload[]): void

Replacement removes every currently rendered container not present in the incoming complete set, applies current values for retained identifiers, creates new identifiers, and leaves no stale selection or destroyed Pixi child. Duplicate container identifiers in one snapshot are a server invariant failure; choose either first-fails or last-fails consistently and make snapshot application reject so the Stage 1 application gate terminalizes the session. Do not merge item arrays across snapshots.

Call replacement from `GameScene.applyWorldSnapshot` after the correct map and loot controller exist. This call must happen for every snapshot, including one whose `zoneId` matches the already loaded map. Existing entity, monster, NPC, quest-derived tutorial, shell, and target synchronization remain unchanged.

Add client tests proving a pre-existing container appears from an initial snapshot, a second same-zone snapshot updates a retained container, adds a new one, removes an absent stale one, and an empty list clears all containers. Prove that a late incremental message after snapshot application still updates normally through the Stage 1 application gate.

At the end of this milestone, a fresh or transitioned client can reconstruct all current loot, and every world snapshot is replace-all for loot as well as the existing entity baseline.

Run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol

    cd ../client
    npm test -- --run
    npm run build


### Milestone 3: Admit the snapshot before activating gameplay routing

Extend `server/internal/transport/server.go::Client` with connection-route state protected exclusively by `Server.clientsMu`. Use fields equivalent to:

    routeActive bool
    routeZoneID string

Do not use atomics or `deliveryMu` for this state. `deliveryMu` owns writer/outbox lifecycle; `clientsMu` owns recipient publication, character binding, persistence binding fields already accessed there, and now route publication. Document the lock ownership on the fields.

Registration leaves the route inactive. `TrySetClientPlayerID`, persistence authorization, Gate P activation, and `State.AddOrUpdatePlayer` do not activate it. `ReleaseClientPlayerID`, `UnregisterClient`, persistence-conflict binding removal, successful leave binding release, and shutdown transfer clear it before the connection can be selected for later gameplay fan-out.

Add helpers with behavior equivalent to:

    func (s *Server) suspendClientRoute(client *Client) (clientRouteSnapshot, bool)
    func (s *Server) restoreClientRoute(client *Client, route clientRouteSnapshot) bool
    func (s *Server) enqueueWorldSnapshotAndActivateRoute(
        client *Client,
        snapshot protocol.WorldSnapshotMessage,
    ) error

`clientRouteSnapshot` is internal connection lifecycle state, not a client-visible entity revision or Gate P generation. Suspension atomically marks the current route inactive and returns the prior zone only for the still-registered, still-bound client. Restoration is valid only for that same client and binding after a rejected transition. It does not enqueue anything.

`enqueueWorldSnapshotAndActivateRoute` first calls the ordinary Stage 1 `EnqueueJSON` without holding `clientsMu`. If admission fails, it returns the terminal outbox error and leaves routing inactive. Only after successful admission does it acquire `clientsMu`, verify that the client is still registered and bound to the snapshot’s player, and publish `routeActive = true` and `routeZoneID = snapshot.Payload.ZoneID`. If verification fails after admission, return a typed internal lifecycle error and terminate the connection; never activate a stale client.

Refactor `BroadcastJSON`, `BroadcastJSONToZone`, `BroadcastJSONToZoneExcept`, and `EnqueueJSONToPlayer` so their detached recipient snapshots contain only active routes. Global gameplay broadcast selects every active route, not every accepted WebSocket. Zone broadcast selects exact `routeZoneID`; it no longer derives delivery eligibility from `State.PlayerIDsInZone`. Player-targeted gameplay delivery selects the matching active `playerClients` entry. Continue encoding once per cohort and enqueue outside `clientsMu`. Direct `EnqueueJSON(client, ...)` deliberately remains route-independent for welcome, pong, entry failure, save result, persistence conflict, and other connection-local lifecycle/control messages.

Audit every production call to those helpers. No game-loop, combat, loot, progression, NPC, merchant, item, or player-state fan-out may select an inactive route. Do not convert caller-selected traffic into semantic classes, priorities, or coalescing.

In authenticated initial entry, build the complete snapshot as late as possible after world and Gate P activation, call `enqueueWorldSnapshotAndActivateRoute`, and only then broadcast `player_joined` to other online-zone connections. If snapshot construction fails after the player became world-visible, keep routing inactive, attempt one generic entry failure if its outbox remains usable, request a writer-owned close, and let normal cleanup detach the final snapshot. Do not leave an active player behind an unusable connection.

Apply the same helper to the legacy development `enter_world` payload so tests and development sessions have the same baseline barrier.

For zone transition, suspend the current route before attempting the authoritative move. If the move is rejected, restore the old route before enqueueing the direct transition-failed response. If the move succeeds, broadcast the old-zone departure to other active routes while the requester remains inactive, build the complete new-zone snapshot including loot, admit and activate it, then broadcast the new-zone join to other active routes. Snapshot construction, admission, or activation failure after a successful authoritative move is terminal; do not restore the old route or pretend the move did not happen.

Retain the roadmap’s narrow guarantee: inactive routes are not sent gameplay fan-out, and every gameplay frame admitted after route publication follows the already admitted snapshot in the per-connection FIFO. Do not add a bootstrap buffer. Record in `Outcomes & Retrospective` that this is an admission-order barrier, not Stage 3 mutation ordering or Stage 4 semantic state replacement.

Replace `world.IsOnlinePlayerZone`’s negative rule with explicit classification in `server/internal/world/zones.go`. A type or function equivalent to the following is acceptable:

    type PlayerZoneVisibility string

    const (
        PlayerZoneOffline PlayerZoneVisibility = "offline"
        PlayerZoneOnline  PlayerZoneVisibility = "online"
    )

    func PlayerZoneVisibilityFor(zoneID string) (PlayerZoneVisibility, bool)

Classify `rookguard_zone1` offline and `rookguard_zone2` plus `zone_1` online. Unknown returns `ok = false`; `IsOnlinePlayerZone` may remain as a compatibility wrapper that returns true only for explicit online classification. Add tests proving all current zones and fail-closed unknown behavior. Do not use offline classification to suppress that player’s own monster, loot, or combat route after activation.

Add deterministic routing tests with small outboxes and no real socket where possible. Prove a registered and character-bound but inactive client receives welcome/direct failure but no global, zone, or player-targeted gameplay fan-out. Prove the snapshot is the first routed frame, activation publishes the exact zone, later global/zone/player traffic follows it, old-zone traffic is excluded after transition suspension, a rejected transition restores the prior route, a new-zone frame cannot precede the transition snapshot, snapshot admission failure never activates, release/unregister clears route visibility, and concurrent activation/broadcast/unregister passes under `-race`.

At the end of this milestone, world membership and persistence ownership no longer imply gameplay routing. Initial and transition snapshots are admitted before the connection becomes a gameplay recipient.

Run from `server`:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol ./internal/transport \
      -run 'Test(PlayerZoneVisibility|ClientRoute|WorldSnapshot|EnterWorld|RookGuardStageTransition|Broadcast)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol ./internal/transport \
      -run 'Test(PlayerZoneVisibility|ClientRoute|WorldSnapshot|EnterWorld|RookGuardStageTransition|Broadcast)'


### Milestone 4: Enforce disposable server sessions and prove Gate P re-entry

Add server-client entry-attempt lifecycle state under `clientsMu`, for example:

    enterWorldAttempted bool

Provide one helper that atomically accepts the first attempt and rejects every later attempt for that `Client`. Call it before decoding either legacy or authenticated entry payloads. On a repeated attempt, enqueue one generic `enter_world_failed` response if possible, request a writer-owned policy close, and return. Never reset the flag when a binding is released.

Centralize entry failure response and close ordering enough that every `handleEnterWorld` failure path follows the same rule: enqueue the failure first, then request an appropriate writer-owned graceful close so the response may drain. Authorization and duplicate-session failures use a policy close; internal snapshot/persistence invariant failures use an internal-error close; persistence-pending uses a normal or retry-later policy close with a fixed non-sensitive reason. Do not put loader errors, access tokens, character IDs, persistence details, or arbitrary failure prose in WebSocket close reasons.

Extend the protocol with a stable optional code:

    type EnterWorldFailureCode string

    const EnterWorldFailurePersistencePending EnterWorldFailureCode =
        "persistence_pending"

    type EnterWorldFailedPayload struct {
        Code   EnterWorldFailureCode `json:"code,omitempty"`
        Reason string                `json:"reason"`
    }

Retain `BuildEnterWorldFailedMessage(reason)` for historical callers and add a typed builder or optional-code argument for persistence pending. On the client, extend `EnterWorldFailedMessage` with the optional code. `GameClient` reports an entry-terminal event to the page owner. The page destroys the failed game client and displays the persistence-pending-specific modal only when the code matches exactly; every other entry failure uses fixed generic unable-to-enter copy and the same return-to-selection action. Do not render arbitrary server `reason` text in the terminal modal; it may be recorded through the existing sanitized diagnostic path. An entry failure is never followed by continued gameplay on that socket.

After `handleSaveAndLeaveWorld` has received durable success and enqueued `save_and_leave_world_succeeded`, request a normal writer-owned graceful close. Do not close before enqueue. A failed live leave that Gate P restores remains nonterminal and may continue on the same active route; verify route restoration and existing failure behavior. A terminal-reserved leave result remains terminal as Gate P already specifies.

Build a controlled Gate P transport integration around an in-memory store whose save call can be blocked and whose accepted snapshot becomes the next loader result. Exercise this exact story:

First, open connection A, enter an authenticated character, receive the complete snapshot, perform a durable mutation, and close the browser socket abruptly. Observe that server client A is unregistered, its route is inactive, its writer completes, the world player is removed, and Gate P receives exactly one final immutable snapshot.

While that store call remains blocked, open connection B and manually enter the same character. Authorization and in-process binding occur as today, `ResolveBeforeEntry` refuses the detached record, the server returns `enter_world_failed` with code exactly `persistence_pending`, closes B after draining the response, releases B’s temporary character binding, adds no world player, and performs no second final-snapshot transfer.

Release the store and wait until Gate P covers and reclaims the detached record. Open connection C and enter the character again. Assert that C receives a complete snapshot containing the durable mutation and current loot, and that C’s server `Client`, outbox pointer, writer completion channel, browser connection instance, and persistence ticket are all fresh and distinct from A and B. No frame, callback, promise, or route state from A or B may affect C.

Add server tests for one entry attempt per connection, entry failure drain-before-close, successful save response drain-before-close, stale old-client route/binding callbacks after new login, and exactly-once final detach under concurrent writer failure and peer close. Keep timeout guards short and deterministic; use channel-controlled stores and fake writers rather than sleeps.

Add client page lifecycle tests proving a persistence-pending entry failure destroys its `GameClient`, presents the pending-specific state, and returns to characters without save or reconnect. Constructing the page again must call the injected game-client and WebSocket factories again and receive no pending state from the previous page.

At the end of this milestone, every manual attempt is a fresh disposable game session, Gate P safely refuses an early attempt, and a later attempt reconstructs the saved state.

Run from `server` with local-listener permission where required:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/persistence ./internal/transport \
      -run 'Test(TerminalSession|PersistencePendingReentry|EnterWorld|SaveAndLeave|UnexpectedDisconnect)'
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/persistence ./internal/transport \
      -run 'Test(TerminalSession|PersistencePendingReentry|EnterWorld|SaveAndLeave|UnexpectedDisconnect)'

Run from `client`:

    npm test -- --run
    npm run build


### Milestone 5: Document, audit, and demonstrate Stage 2

Update `README.md`, `docs/architecture.md`, `docs/decisions.md`, `docs/development.md`, and `docs/productionization-plan.md` to describe the current behavior after implementation. Document one-shot game sessions, terminal modal behavior, expected versus unexpected closes, no automatic reconnect, Gate P’s typed temporary refusal, fresh browser/server object allocation, loot-complete snapshots, replace-all snapshot application, route activation after outbox admission, explicit current zone visibility classification, and the fact that route activation is not an entity revision protocol.

Remove stale text that suggests disconnect merely shows inline status, that a failed entry socket can be retried, that world snapshots omit loot by design, or that world membership alone defines recipient eligibility. Preserve the single-authoritative-process limitation, the 30-second default autosave window, Stage 1 queue bounds, Gate P conflict behavior, and Stage 6 synchronous-reader limitation.

Do not mark Stage 3 or later complete. If the roadmap convention records completion evidence, update only Stage 2’s status/check evidence after all acceptance criteria pass. Do not alter its future-stage definitions.

Run the production source audits in `Concrete Steps`. Verify no application source creates a second socket from one `GameConnection`, no terminal page action calls save-and-leave, no entry failure leaves the server route active, every gameplay fan-out reads active route state, every snapshot call includes loot, and the browser applies loot replacement on every snapshot.

Run all focused, race, full server, client, and build commands. Perform a local browser exercise: enter the world, confirm pre-existing loot if available, terminate the server or socket, observe the blocking modal, return to character selection, and confirm a new entry creates a new connection. Use a controlled delayed store or focused integration test for the persistence-pending interval if a live Supabase delay is impractical. Record exact commands and observations in `Artifacts and Notes`.

Stage 2 is complete only when every terminal connection requires character selection and a new login, every old game object graph is destroyed, early entry is safely refused without waiting, snapshots replace visible loot, and no active-route gameplay frame precedes the initial or transition snapshot.


## Concrete Steps

All commands run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless an explicit `cd` appears.

Before each milestone, preserve unrelated user changes:

    git status --short
    git branch --show-current
    git log -1 --oneline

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
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/protocol
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/world ./internal/protocol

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
    rg -n "lootContainers|LootContainerCopiesInZone|replace\\(" \
      server/internal/protocol server/internal/world \
      client/src/shared/types.ts client/src/game-new

Every production `BuildWorldSnapshot` call must pass zone loot copies. The client type and `GameScene.applyWorldSnapshot` path must include `lootContainers`, and `LootSceneController` must expose replacement.

Audit route eligibility:

    rg -n "routeActive|routeZoneID|suspendClientRoute|restoreClientRoute|enqueueWorldSnapshotAndActivateRoute" \
      server/internal/transport
    rg -n "PlayerIDsInZone\\(" server/internal/transport -g '!**/*_test.go'
    rg -n "registeredClientsSnapshot\\(\\)" server/internal/transport -g '!**/*_test.go'

Transport recipient selection must not use `PlayerIDsInZone` as the connection activation barrier. `registeredClientsSnapshot` may remain for delivery metrics, server shutdown, session cancellation, and other connection-lifecycle operations, but gameplay `BroadcastJSON` must use active routes rather than all registered clients.

Audit server socket ownership and disposable entry:

    rg -n "wsjson\\.Write|\\.Conn\\.Write|\\.Conn\\.Close|\\.Conn\\.CloseNow" \
      server/internal/transport server/cmd/game-server -g '!**/*_test.go'
    rg -n "enterWorldAttempted|enter_world_failed|persistence_pending|RequestGracefulClose" \
      server/internal/transport server/internal/protocol

The socket-method audit may identify only the sole writer’s data and close methods. Entry attempts must be one-shot, and persistence pending must have a stable code.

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

Acceptance is behavioral. A modal that leaves the old connection alive, a snapshot field that only appends loot, or a route flag set before enqueue does not satisfy Stage 2.

For browser connection lifecycle, a fresh `GameConnection` creates exactly one WebSocket. Calling `connect` again does not create another. Expected page disposal closes the socket and application gate without terminal notification. Unexpected close reports one `socket_closed`; error followed by close reports one event; malformed JSON reports one `protocol_failed`; application rejection or bounded-gate overflow reports one `application_failed`. A stale event after disposal changes nothing.

For browser game lifecycle, terminal notification causes the page owner to destroy the complete old `GameClient` before mounting the terminal view. Ticker, input, controllers, pending quest/NPC/action/merchant/item/save operations, HTTP abort controllers, tutorial timers, application-gate work, Pixi scene, shell, and socket are no longer active. Repeated notification and repeated cleanup are harmless. The modal cannot be dismissed except through its return action.

For navigation, the terminal return action invokes the existing router callback, clears the selected-character local-storage keys, and navigates to `/characters`. It sends no save-and-leave request and performs no reconnect. Selecting a character later constructs new `GameClient` and `GameConnection` objects and a new browser WebSocket.

For server session lifecycle, a WebSocket accepts at most one `enter_world` attempt. Every entry failure response is enqueued before a writer-owned close request. Successful save-and-leave enqueues success before closing. A failed leave that is restored remains usable and active. No handler calls socket output directly, and the writer remains the sole data/close owner.

For final-snapshot ownership, unexpected close removes the player atomically and transfers exactly one immutable final snapshot to the matching Gate P generation. Writer failure and peer close racing do not submit twice. The old character binding, route, client map entry, outbox, writer, session context, and persistence ticket cannot affect a later connection.

For persistence-pending re-entry, a controlled blocked final save followed by a fresh authorized connection returns one `enter_world_failed` with `payload.code == "persistence_pending"`, adds no player to the world, activates no route, closes after the response, and does not wait or poll. After the final save is covered, a third fresh connection enters successfully and loads the saved mutation.

For snapshot completeness, server tests show `lootContainers` contains every current nonempty exact-zone container in deterministic ID order with immutable item slices, contains no other zone, and serializes empty as `[]`. The existing player, monster, NPC, and quest fields remain present and private fields remain private.

For replace-all application, an initial snapshot creates pre-existing loot. A later same-zone snapshot updates retained containers, creates new ones, and removes absent ones. An empty list clears all. Zone transition replaces old-zone loot. Incremental spawn/update/remove messages still work after the baseline.

For initial route ordering, a registered client may receive direct welcome or entry failure while inactive, but global, zone, and player-targeted gameplay fan-out select it zero times. After snapshot admission and route publication, the outbox’s first gameplay baseline is `world_snapshot`; every subsequently selected gameplay frame follows it FIFO. If admission fails, route activation never occurs.

For transition route ordering, suspension prevents old and new gameplay routing during the transition. A rejected move restores the exact prior route. A successful move leaves the old route inactive, admits a complete new-zone snapshot, activates only the new zone, and then permits new-zone gameplay. The requesting client does not receive a new-zone frame before its snapshot. Build/admission/activation failure is terminal rather than restoring a semantically false old route.

For route concurrency, activation, global/zone/player fan-out, release, unregister, writer failure, and transition suspension pass repeated tests and the race detector. Recipient snapshots are detached under `clientsMu`; JSON encoding and outbox enqueue happen after releasing it. A slow writer still cannot delay another client or the game loop through socket I/O.

For zone classification, `rookguard_zone1` is explicitly offline/private for player visibility, `rookguard_zone2` and `zone_1` are explicitly online, and an unknown zone is not assumed online. Private-zone clients still receive their own route-scoped monster, combat, and loot messages after their baseline.

For regression safety, all protocol, world, persistence, and transport tests pass normally and under the race detector. The entire Go suite and `go vet` pass. All client tests and the production TypeScript/Vite build pass. Stage 1 delivery metrics and Gate P persistence metrics retain their fixed identifier-free schemas unless a documented Stage 2 counter is deliberately added; this plan does not require one.

Manual acceptance requires observing the blocking terminal modal after a real unexpected close, returning to character selection without a save request, and seeing a new connection on later entry. If a live persistence delay cannot be produced safely, the controlled integration test is the authoritative pending-window proof; do not introduce arbitrary sleeps into a live database.

The stage is not accepted if any old `GameClient`, browser socket, server `Client`, writer, outbox, route, pending operation, or persistence ticket is reused; if an entry failure can retry on the same socket; if queue success is described as browser application; if stale loot survives a replacement snapshot; if a zone delta can be selected before snapshot admission; if persistence pending waits or polls; if a second queue is unbounded; or if Stage 3 through Stage 6 behavior is introduced under Stage 2 names.


## Idempotence and Recovery

This plan adds no database migration and performs no destructive external operation. Client and Go tests use fake sockets, fake stores, local test servers, disposable Pixi structures, and injected lifecycle factories. Every test must close sockets, settle fake-store channels, destroy game/page objects, and wait for writer completion so repeated runs leak no timers, ports, or goroutines.

`GameClient.destroy`, page cleanup, terminal notification, expected connection close, server unregistration, route clearing, writer close requests, and Gate P detach are all required to be idempotent. If close/error/application events race, preserve the first terminal classification and ignore later events. If route cleanup wins first, no terminal modal appears.

If snapshot construction fails before authoritative world entry, send a bounded entry failure and close. If it fails after the player is in the world or after a successful zone mutation, keep routing inactive and terminate; normal WebSocket cleanup transfers the final current snapshot to Gate P. Do not fabricate an old snapshot, restore an old zone after a committed move, or continue behind an incomplete baseline.

If snapshot admission fails, the Stage 1 outbox is already terminal. Do not retry the frame on the same connection, reset the ring, or activate routing later. The browser must return to selection and create a fresh connection.

If route activation verification fails after snapshot admission because the client was concurrently unregistered or rebound, do not publish the route. Request terminal closure if still possible and allow generation/binding checks to protect newer sessions. Never apply a stale route restoration to a later server client.

If a detached final save remains unresolved, retain Gate P’s in-process reservation. Every early manual attempt receives the same typed temporary failure and ends. Do not release the reservation from Stage 2, reload behind it, or reconstruct state from an older database row. Retryable Gate P recovery remains governed by its existing cooldown policy.

If implementation tests expose a missing `GameClient.destroy` cleanup, extend that one canonical method and its tests. Do not solve the issue by leaving the game shell mounted behind the terminal modal or by maintaining two competing teardown paths.

Preserve unrelated working-tree changes. If implementation overlaps user work, inspect and reconcile the exact file rather than resetting or checking it out. Do not edit historical ExecPlans 11 or 12 except for a user-requested factual correction; Stage 2 progress belongs in this file.


## Artifacts and Notes

Planning baseline:

    Branch: quests-npc
    HEAD: 997cde9 chore: update stale info on ExecPlans 11 and 12 after change in message delivery roadmap
    Worktree: clean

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
      -> authorize, reserve and add authoritative player
      -> build complete snapshot including loot
      -> admit snapshot to that connection's outbox
      -> publish active route and exact zone
      -> select the connection for later gameplay fan-out

The existing Gate P disconnect/re-entry path that this plan surfaces is:

    terminal connection
      -> unregister and clear binding
      -> atomic remove-and-snapshot
      -> DetachOnline owns final snapshot
      -> early fresh entry receives ErrPersistencePending
      -> covered save releases reservation
      -> later fresh entry loads durable state

Record implementation evidence below this baseline as milestones complete. Include concise test names and results rather than full logs.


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
      | { kind: "entry_failed"; reason: string }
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

Update the matching client type with `code?: "persistence_pending"` or a named string union that can grow without making unknown codes fatal.

In `server/internal/world/state_loot.go`, define:

    func (s *State) LootContainerCopiesInZone(zoneID string) []LootContainer

The returned slice and every `Items` slice are detached and deterministically ordered.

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

and invoke it from every `GameScene.applyWorldSnapshot`.

In `server/internal/transport/server.go`, keep these fields behind `clientsMu`:

    type Client struct {
        PlayerID              string
        PersistenceAuthorized bool
        PersistenceTicket     persistence.PersistenceTicket

        enterWorldAttempted bool
        routeActive         bool
        routeZoneID         string

        // Existing delivery-owned fields remain behind deliveryMu.
    }

Add route operations equivalent to:

    type clientRouteSnapshot struct {
        active bool
        zoneID string
    }

    func (s *Server) beginClientEnterWorld(client *Client) bool
    func (s *Server) suspendClientRoute(client *Client) (clientRouteSnapshot, bool)
    func (s *Server) restoreClientRoute(
        client *Client,
        route clientRouteSnapshot,
    ) bool
    func (s *Server) enqueueWorldSnapshotAndActivateRoute(
        client *Client,
        snapshot protocol.WorldSnapshotMessage,
    ) error

Names may adapt to repository style, but the lock and lifecycle semantics may not. Do not expose route state on the wire or use it as entity order.

Recipient helpers retain their current public shapes where practical:

    func (s *Server) BroadcastJSON(message any)
    func (s *Server) BroadcastJSONToZone(zoneID string, message any)
    func (s *Server) BroadcastJSONToZoneExcept(
        zoneID string,
        excludedPlayerID string,
        message any,
    )
    func (s *Server) EnqueueJSONToPlayer(playerID string, message any)

Their recipient snapshots now use active connection routes. They still encode once and perform nonblocking outbox admission outside `clientsMu`.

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

Do not add a wait method for entry. `ErrPersistencePending` maps immediately to the stable failure code.


Revision note (2026-07-28 13:49Z): Created the initial self-contained Stage 2 ExecPlan after reviewing the revised roadmap and completed ExecPlans 11 and 12. The plan fixes the browser destroy-before-modal lifecycle, one-shot browser and server connection semantics, typed Gate P early-entry refusal, loot-complete replace-all snapshots, connection-owned snapshot-before-route activation, explicit current zone visibility classification, comprehensive concurrency and re-entry tests, and strict exclusions for Stages 3 through 6. No application implementation was made.
