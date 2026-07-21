# Split GameClient orchestration and establish minimal NPC, quest, and Crystal interactions

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.md` from the repository root. A future implementer should be able to start with only the working tree and this file; do not assume access to the conversation that produced it.

## Purpose / Big Picture

After this refactor, `client/src/game-new/GameClient.ts` remains the application-level composition root and WebSocket dispatcher, but no longer owns the RookGuard Stage 1 tutorial state machine, quest-journal request orchestration, Stage 2 Crystal hit testing, or Stage 2 Crystal conversation decisions. Stage 1 remains a deliberately client-only tutorial and moves intact into its own controller. Stage 2 becomes the first example of the normal expandable world-content path: its Gateway Crystal is a server-known stationary NPC, appears in the player's world snapshot, is rendered and found under a tap through a scene-owned collection modeled after loot bags, and is interacted with through a server-validated NPC command.

The server gains small validated registries for quests and NPCs. They contain only data used by this implementation. A quest retains its current identifier, title, description, giver identifier, requirements, and XP reward. An NPC contains only its identifier, display name, zone, position, interaction distance, and visual identifier. The registries validate unique identifiers and the cross-reference from a quest giver to a real NPC. They do not anticipate shops, schedules, factions, combat, movement, branching dialogue, prerequisites, voice, portraits, generic components, or unused reward forms.

The Stage 2 Crystal's manual and automatic conversations preserve the existing player experience, but both begin with the same `interact_npc` request. The server derives the player from the authenticated WebSocket connection, finds the NPC in the registry, and validates zone and distance before acknowledging the interaction. Quest acceptance includes the NPC identifier and is accepted only when the quest names that NPC as its giver and the player remains in range. The client still owns the current Stage 2 prose and page layout; the server owns which NPC was successfully interacted with and which quest definitions are valid. This is the minimum boundary needed to add Crys and later NPCs without adding more zone/cell conditionals to `GameClient`.

The result is observable by completing Stage 1, entering Stage 2, seeing the Crystal rendered from the NPC snapshot, receiving its automatic introduction through an acknowledged NPC interaction, accepting its quest, reopening it by tapping the rendered NPC, and confirming that out-of-range or forged interactions are rejected. Existing loot, targeting, combat, Menu, quest durability, and Stage 1 behavior remain working.

## Progress

- [x] (2026-07-21) Read `AGENTS.md`, `.agent/PLANS.md`, the completed Stage 2 ExecPlan, and the current client/server quest, snapshot, scene, transport, and loot interaction implementation.
- [x] (2026-07-21) Chose the minimal registry, NPC snapshot, interaction protocol, controller ownership, compatibility, and validation boundaries recorded below.
- [x] (2026-07-21) Wrote this implementation-ready ExecPlan without changing application code.
- [ ] Milestone 1: replace the package-global quest map with validated quest and NPC registries and wire the Stage 2 Crystal definition.
- [ ] Milestone 2: expose stationary NPCs in world snapshots and implement authenticated, zone- and range-validated NPC interaction and quest-giver validation.
- [ ] Milestone 3: render and hit-test snapshot NPCs on the client through scene/controller boundaries patterned after loot bags.
- [ ] Milestone 4: extract quest orchestration and the Stage 1 tutorial from `GameClient`, then route Stage 2 Crystal behavior through the NPC interaction controller.
- [ ] Milestone 5: complete automated and manual regression validation and update this plan with evidence and outcomes.

## Surprises & Discoveries

- Observation: `GameClient` owns the complete Stage 1 tutorial state machine as well as the newly added Stage 2 quest offer, so the orchestration problem predates the quest implementation.
  Evidence: `client/src/game-new/GameClient.ts` declares `RookGuardStageOneLessonState`, updates movement and targeting lessons, selects Crystal dialogue, advances the stage, owns the Stage 2 journal, and correlates quest acceptance.

- Observation: Loot bags already provide the appropriate client shape for world-object interactions: a scene-side collection renders server payloads and resolves a world position to an identified object, while a separate controller translates taps and owns UI behavior.
  Evidence: `client/src/game-new/loot/LootSceneController.ts::findAt` and `client/src/game-new/loot/LootController.ts::handleSceneTap` have this split. The server independently validates zone and pickup distance in `server/internal/world/state_loot.go` before mutation.

- Observation: The Stage 2 Crystal currently bypasses that shape. Its zone and cell are hard-coded in `GameClient`, its visual is created by a special `GameScene` method, it has no snapshot identity, and its manual interaction distance is checked only in the browser.
  Evidence: `client/src/game-new/GameClient.ts::handleRookGuardCrystalTap` and `client/src/game-new/scene/GameScene.ts::renderGatewayCrystalVisual` use `ROOKGUARD_CRYSTAL_CELLS`; `server/internal/transport/websocket_handlers.go::handleAcceptQuest` checks Stage 2 but intentionally has no giver or distance input.

- Observation: The Stage 2 spawn `(9,4)` is exactly 2 world units from the Crystal at `(9,6)`, while the existing manual client threshold is 1.75. Preserving automatic introduction while making interaction server-validated requires an interaction distance of at least 2.
  Evidence: `server/internal/world/zones.go` supplies the spawn and the Stage 2 map/Crystal implementation places the Crystal at `(9,6)`.

- Observation: The client has no unit-test runner or DOM/Pixi test harness. Its current verification contract is TypeScript compilation, the Vite production build, and explicit browser walkthroughs.
  Evidence: `client/package.json` contains only `dev`, `build`, and `preview`; there is no test dependency or test script.

- Observation: The current quest content map already acts informally as a registry and existing server call sites use the package-level `content.GetQuestDefinition` function. Turning it into an injected validated object affects protocol building and transport tests, not only the content package.
  Evidence: `server/internal/content/quest.go`, `server/internal/protocol/quest_messages.go`, and `server/internal/transport/websocket_handlers.go` all depend on the package-global lookup.

## Decision Log

- Decision: Model the Stage 2 Gateway Crystal as a stationary NPC, while retaining a visual identifier that allows it to render as a Crystal rather than a humanoid.
  Rationale: It has a stable identity, dialogue, quest-giver behavior, and future turn-in behavior, so it should traverse the same authoritative interaction path as later NPCs. A separate general-purpose entity-component system would be unused complexity for this refactor.
  Date/Author: 2026-07-21 / Codex.

- Decision: Keep the Stage 1 Crystal client-only and move all of its existing behavior into `RookGuardStageOneController`.
  Rationale: Stage 1 is an isolated tutorial state machine with browser-local lesson progress. Converting it to server NPC content is not needed to establish the expandable Stage 2/NPC path and would enlarge the migration without user-visible benefit.
  Date/Author: 2026-07-21 / Codex.

- Decision: Define `NPCDefinition` with exactly `NPCID`, `Name`, `ZoneID`, `Position`, `InteractionDistance`, and `VisualID`.
  Rationale: Every field is immediately used for snapshots, rendering, hit testing, dialogue headings, or server validation. Quest offers are derived by querying quest definitions whose `QuestGiverID` matches the NPC; duplicating an offered-quest list would create two sources of truth. No other NPC fields are needed now.
  Date/Author: 2026-07-21 / Codex.

- Decision: Keep the current quest definition fields and replace the global map with a `QuestRegistry` value constructed from definitions. Add no prerequisites, levels, repeatability flags, categories, dialogue, or generalized reward arrays.
  Rationale: The current slice uses every existing field and none of the proposed future fields. Validation and injection provide controlled expansion without predicting future game design.
  Date/Author: 2026-07-21 / Codex.

- Decision: Construct a single immutable `content.Registry` that owns `Quests *QuestRegistry` and `NPCs *NPCRegistry`, validates cross-references once, and is injected into the server and protocol builders.
  Rationale: Quest-giver validation requires both catalogs. One aggregate makes startup failure explicit and avoids package-global mutable state, while the two subregistries preserve clear responsibilities and isolated tests.
  Date/Author: 2026-07-21 / Codex.

- Decision: Include NPC snapshots in `WorldSnapshotPayload` and rebuild the client scene's NPC collection from each authoritative world snapshot. Do not add database persistence or mutable NPC world state.
  Rationale: The only NPC in this slice is stationary static content. Its ID, name, position, interaction range, and visual are sufficient for rendering and interaction. A runtime state table or spawn/despawn protocol would have no current consumer.
  Date/Author: 2026-07-21 / Codex.

- Decision: Use an entity-oriented tap path patterned after loot, but create `NPCSceneController` and `NPCController` rather than coupling NPCs to loot classes.
  Rationale: Both features need scene-owned rendering and `findAt`, but their payloads, UI, server commands, and mutation timing differ. Reusing the pattern gives consistent ownership without inventing a prematurely generic framework.
  Date/Author: 2026-07-21 / Codex.

- Decision: Add `interact_npc { requestId, npcId }` and the unicast responses `npc_interaction_started` and `npc_interaction_failed`. A success contains the request ID, NPC snapshot, quests offered by that NPC, and the player's existing quest summaries for which that NPC is the giver.
  Rationale: The response gives a client handler enough authoritative context to select the existing offer or reminder dialogue without moving prose/page scripting to Go. It also works for Crys later. It does not create unused generic dialogue trees or server-side conversation sessions.
  Date/Author: 2026-07-21 / Codex.

- Decision: Give the Stage 2 Crystal an interaction distance of `2.0` world units and use the same server rule for automatic and tapped interactions.
  Rationale: The existing automatic introduction begins from the Stage 2 spawn exactly 2 units away. This preserves that behavior while removing the prior exception that allowed acceptance without proximity. The client may show an immediate friendly range status, but server validation remains authoritative.
  Date/Author: 2026-07-21 / Codex.

- Decision: Change `accept_quest` to include `npcId` along with `questId` and `requestId`; the server requires the registered NPC to exist, match `QuestGiverID`, share the player's current zone, and be within its interaction distance before persistence.
  Rationale: This binds acceptance to the same registered giver relationship and spatial rules used for interaction without introducing a stateful conversation token. The character identity remains derived exclusively from the authenticated connection.
  Date/Author: 2026-07-21 / Codex.

- Decision: Extract `QuestController` for journal state and request correlation, `NPCController` for taps and interaction responses, `RookGuardStageOneController` for the Stage 1 state machine, and `RookGuardStageTwoCrystalController` for the Crystal-specific conversation pages.
  Rationale: Quest transport state is generic, NPC interaction is generic, Stage 1 is tutorial-specific, and the Stage 2 prose is content-specific. Combining these would recreate `GameClient` under another name.
  Date/Author: 2026-07-21 / Codex.

- Decision: Keep `GameClient` as the composition root and ordered tap/message dispatcher.
  Rationale: It should construct controllers, forward lifecycle events, and decide input priority. A new dependency injection framework or event bus is not justified. The desired improvement is narrower responsibilities, not zero coordination.
  Date/Author: 2026-07-21 / Codex.

- Decision: Preserve tap priority as Stage 1 tutorial Crystal, then snapshot NPCs, then loot, then combat targeting.
  Rationale: Stage 1 remains a local special case; NPCs should consume taps on their rendered footprint; the existing Crystal currently precedes loot and targeting. This order minimizes behavioral change and prevents an NPC tap from selecting a monster behind it.
  Date/Author: 2026-07-21 / Codex.

- Decision: Do not add a frontend test framework in this refactor.
  Rationale: The server contains the authoritative registry and security boundaries and can cover them with Go tests. The client refactor is validated by compilation/build plus focused manual behavior. Introducing a runner, DOM environment, Pixi mocks, and configuration would be a separate tooling project.
  Date/Author: 2026-07-21 / Codex.

## Outcomes & Retrospective

This plan has been written but not implemented. At completion, update this section with the exact controller/file boundaries delivered, test transcripts, any justified deviations, and the observed Stage 1 and Stage 2 browser behavior. Confirm specifically that `GameClient` no longer contains RookGuard dialogue prose, lesson-state transitions, quest request timers, quest-journal mutation, or hard-coded Stage 2 Crystal coordinates.

The intended outcome is a minimal expandable seam, not a full NPC or quest engine. Crys rendering and dialogue, talk-to-NPC objective completion, quest turn-in, reward granting, moving NPCs, persistence of NPC state, shops, combat NPCs, branching dialogue, and reusable dialogue authoring remain future work.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders a Pixi.js scene, converts input into commands, and displays HTML modals. The Go server under `server/internal` owns authoritative world and character state and persists character data through Supabase. The completed `.agent/00-rookguard-stage2-main-chamber.md` introduced the Stage 2 Crystal quest and is the behavioral baseline for this refactor.

`client/src/game-new/GameClient.ts` currently constructs every controller, dispatches incoming WebSocket messages, routes taps, and additionally owns all RookGuard tutorial and quest behavior. `client/src/game-new/scene/GameScene.ts` owns rendering and currently special-cases the Gateway Crystal using hard-coded zone-to-cell constants. Loot shows the preferred local architecture: `LootSceneController` owns rendered loot instances and spatial lookup, while `LootController` owns tap and modal coordination.

On the server, `server/internal/content/quest.go` contains immutable quest definitions in a package-global map. `server/internal/character/quest.go` contains mutable per-character progress. `server/internal/world/state_quests.go` owns connected-player journal mutation. `server/internal/persistence/supabase_quests.go` persists acceptance. `server/internal/protocol/quest_messages.go` joins immutable definitions to mutable progress. `server/internal/transport/websocket_handlers.go` validates and executes acceptance. This separation remains; only static lookup becomes explicit and NPC-aware.

An NPC definition in this plan means immutable server-owned content for one stationary non-player character or speaking world actor. An NPC snapshot means the safe subset sent to a client for the player's current zone. An NPC interaction means a request to speak with that registered actor; it is not a persistent database record or multi-message dialogue session. The Stage 2 Gateway Crystal qualifies as an NPC because the player speaks with it and it gives a quest, even though its visual is an object.

The working tree may contain the completed but unstaged Stage 2 implementation and its plan. Preserve all existing user changes. This refactor builds on those files and must not reset, discard, or recreate them wholesale.

## Plan of Work

### Milestone 1: Establish validated static registries

Refactor `server/internal/content/quest.go` without changing the current quest's text, ordered requirements, giver ID, or 25 XP reward. Define `QuestRegistry` with an unexported map and methods `Get(questID string) (QuestDefinition, bool)`, `All() []QuestDefinition`, and `ForGiver(npcID string) []QuestDefinition`. Construction must reject an empty quest ID, duplicate quest IDs, an empty giver ID, empty or duplicate requirement IDs within a quest, non-positive required counts, invalid requirement types, and negative XP. Return defensive copies of requirement slices. Sort `All` and `ForGiver` by quest ID so snapshots and tests are deterministic.

Add `server/internal/content/npc.go`. Define `NPCDefinition` with only:

    type NPCDefinition struct {
        NPCID               string
        Name                string
        ZoneID              string
        Position            world.Position
        InteractionDistance float64
        VisualID            string
    }

Avoid a `content` to `world` import cycle by placing the shared coordinate struct in a dependency-neutral location or by defining a small `content.Position` value and converting it at the protocol/world boundary. Prefer reusing the existing `world.Position` only if the import graph remains acyclic; verify before editing. Do not weaken package boundaries merely to preserve the illustrative signature above.

Define `NPCRegistry` with `Get(npcID string) (NPCDefinition, bool)`, `All() []NPCDefinition`, and `InZone(zoneID string) []NPCDefinition`. Its constructor rejects empty or duplicate IDs, empty names, zones, or visual IDs, non-positive interaction distances, and non-finite coordinates/distances. Return deterministic NPC-ID order.

Add `server/internal/content/registry.go` with:

    type Registry struct {
        Quests *QuestRegistry
        NPCs   *NPCRegistry
    }

    func NewRegistry(quests []QuestDefinition, npcs []NPCDefinition) (*Registry, error)
    func NewDefaultRegistry() (*Registry, error)

`NewRegistry` constructs both registries and then verifies that every quest giver exists in the NPC registry. Validate `return_to_quest_giver` targets against the registered giver. Do not yet require every `talk_to_npc` target to be registered: `rookguard_crys` is intentionally reserved by the current quest but Crys is not part of this refactor, and creating an invisible fake NPC would violate the minimal-content goal. Add the Stage 2 Crystal NPC with ID `rookguard_stage2_gateway_crystal`, name `RookGuard Gateway Crystal`, zone `rookguard_zone2`, position `(9,6)`, distance `2.0`, and visual ID `rookguard_gateway_crystal`.

Update `server/cmd/game-server/main.go` to call `content.NewDefaultRegistry()` once, fail startup with a clear fatal error if validation fails, and inject the result into the transport server. Do not expose writable registry maps. Update content and protocol tests to construct explicit registries rather than depending on mutable globals.

Acceptance for this milestone is that registry tests reject every invalid case above, return defensive copies and deterministic order, resolve the Stage 2 Crystal, and prove the existing quest references real NPCs. No client behavior changes yet.

### Milestone 2: Add authoritative NPC snapshots and interactions

Add `server/internal/protocol/npc_messages.go`. Define `NPCSnapshot` with the exact JSON fields `npcId`, `name`, `zoneId`, `position`, `interactionDistance`, and `visualId`. Add `NPCs []NPCSnapshot` to `WorldSnapshotPayload`. Change `BuildWorldSnapshot` to accept the content registry or the already filtered definitions and include only NPCs whose definition zone equals the snapshot zone. Empty zones serialize `[]`, not `null`. NPC snapshots are public zone content and contain no quest journal or player-private information.

Add protocol types for:

    interact_npc payload:            requestId, npcId
    npc_interaction_started payload: requestId, npc, availableQuests, currentQuests
    npc_interaction_failed payload:  requestId, npcId, reason

`availableQuests` contains summaries for quests whose giver is the NPC and which do not appear in the player's active or completed journal. `currentQuests` contains summaries for active, ready-to-turn-in, or completed journal entries whose definition names that NPC as giver. Preserve registry order. These lists are interaction-local and unicast; do not add them to `NPCSnapshot` or other-player messages.

Because a quest with no progress cannot be passed through the existing progress-to-summary function, split protocol construction cleanly: add a builder that projects a `QuestDefinition` into offer display data without inventing accepted timestamps or mutable counts, or define a minimal `QuestOfferSummary` containing the fields the existing Crystal task card uses. Prefer `QuestOfferSummary` if it prevents fake progress fields. Do not add acceptance controls or dialogue pages to the server protocol.

Add a small server-side interaction service, either `server/internal/interaction/service.go` or focused methods in `world`, that receives the registry, player copy, and NPC ID and returns a validated interaction result. It must reject unknown NPCs, players not in the world, wrong-zone interactions, and distances greater than the registered `InteractionDistance`. Use the existing Euclidean distance helper so NPCs and loot follow the same spatial meaning. Keep validation pure enough for table-driven tests.

Inject `Content *content.Registry` into `transport.Server`. Add `interact_npc` handling to `server/internal/transport/websocket.go`. The handler trims and bounds the request ID using the existing quest convention, derives the player solely from `client.PlayerID`, validates through the interaction service, builds the filtered quest context from the player's journal, and unicasts either `npc_interaction_started` or a stable failure reason. It performs no persistence and changes no quest count in this slice.

Change `AcceptQuestPayload` to require `NPCID` as `npcId`. In `handleAcceptQuest`, retain authentication, request, content, idempotency, and persist-before-acknowledgement checks, but replace the Stage 2 zone constant check with registry validation: the quest must exist, the NPC must exist, `QuestGiverID` must equal `npcId`, and the player must currently share the NPC's zone and be within its registered range. Apply the same validation before returning success for a first acceptance. For an already accepted quest, keep idempotent success without requiring current range, matching the existing retry contract after a lost acknowledgement. Never trust a client-supplied character ID, NPC position, range, zone, or quest content.

Update all `BuildQuestSummary`, `BuildQuestJournalSummary`, world snapshot, character summary, and transport call sites to receive the registry explicitly. Avoid storing the registry in global variables. Update the real-WebSocket quest tests to include `npcId` and add cases for an unknown NPC, wrong giver, wrong zone, out of range, exactly-at-range success, persisted-before-acknowledgement, duplicate idempotency after moving away, and unicast interaction responses. Update snapshot tests to prove only the current zone's NPCs appear and NPC snapshots carry no journal data.

Acceptance for this milestone is that server tests prove an authenticated player at Stage 2 spawn can interact with and accept from the Crystal, a remote or forged request cannot, and existing persistence/idempotency guarantees remain intact.

### Milestone 3: Render and locate snapshot NPCs like loot bags

Extend `client/src/shared/types.ts` with types matching `NPCSnapshot`, the new world snapshot field, the interaction request responses, and the amended quest acceptance payload. Keep types narrow and do not define unused NPC state.

Add `client/src/game-new/npcs/NPCSceneController.ts`, patterned after `LootSceneController`. It owns `Map<string, NPCView>`, renders each snapshot on the Pixi object layer, updates existing views by ID, removes views absent from a replacement snapshot, exposes `findAt(position)` and `npc(npcId)`, and destroys all views when the map changes or the scene is destroyed. Hit testing uses the rendered NPC's position with the same `0.65` world-unit threshold as loot unless visual inspection demonstrates that the 3-tile Crystal sprite requires a different explicit constant. Interaction range must not be conflated with tap hit radius.

Use `visualId` to select a known texture. For this milestone support exactly `rookguard_gateway_crystal`, mapped to the already loaded `gatewayCrystalTexture`. Unknown visual IDs must not crash the snapshot; skip them with a visible development warning or return a controlled no-view result. Do not introduce a generalized asset manifest until a second NPC visual requires it.

In `GameScene`, remove the Stage 2 entry from the hard-coded Crystal renderer and eventually remove `renderGatewayCrystalVisual` entirely from the normal Stage 2 path. Keep any Stage 1 Crystal rendering needed by `RookGuardStageOneController`, but give the tutorial controller a narrow scene method such as `setStageOneCrystalVisible` or preserve a Stage 1-only renderer without zone 2 constants. Create/recreate `NPCSceneController` when a map loads, apply `snapshot.npcs` after map loading, and expose narrow methods `findNPCAt`, `npcById`, and any replacement method required by the controller. Do not leak Pixi containers into `GameClient`.

Add `client/src/game-new/npcs/NPCController.ts`. It converts scene taps to world coordinates, asks `GameScene.findNPCAt`, optionally gives immediate range feedback from the snapshot and player position, creates a request ID, records one pending interaction, sends `interact_npc`, and correlates success/failure/timeout. A server success invokes a supplied callback with authoritative interaction context. A failure displays a useful status and leaves the world usable. Clear timers during destruction and connection teardown.

Follow the existing tap ownership contract: `NPCController.handleSceneTap` returns `false` if no rendered NPC was hit and `true` when it consumes an NPC tap, even if the player is too far away. Do not put quest or Crystal dialogue into this controller.

Acceptance for this milestone is that the Stage 2 Crystal appears solely because it is present in `world_snapshot.npcs`, tapping it resolves its NPC ID without hard-coded zone/cell checks, map changes cleanly destroy views, and loot/targeting still receive taps not consumed by an NPC.

### Milestone 4: Split GameClient and preserve both RookGuard flows

Add `client/src/game-new/quests/QuestController.ts`. Move the local `QuestJournalSummary`, pending acceptance, request sequence, timeout cleanup, `find` helpers, `quest_accepted`, and `quest_accept_failed` behavior out of `GameClient`. Its public surface should stay small:

    replaceJournal(journal: QuestJournalSummary): void
    journal(): QuestJournalSummary
    find(questId: string): QuestSummary | undefined
    accept(questId: string, npcId: string): Promise<boolean>
    applyAccepted(message: QuestAcceptedMessage): void
    applyFailed(message: QuestAcceptFailedMessage): void
    destroy(): void

Allow a callback such as `onJournalChanged` so `GameClient` can ask `CharacterController.refreshIfOpen()` without making `QuestController` depend on the Menu implementation. Preserve the late-success behavior: authoritative success updates the journal and resolves a same-quest retry even if the original request timed out, while stale failures are request-correlated.

Add `client/src/game-new/tutorials/RookGuardStageOneController.ts`. Move the Stage 1 lesson type, constants, conversation methods, Crystal tap detection, movement-goal updates, target selection/clearing reactions, transition pending state, and transition failure recovery from `GameClient`. Inject only the collaborators it uses: scene, shell, connection, and small callbacks if lifecycle coordination requires them. Preserve all current dialogue text, target tiles, dummy behavior, first-login conditions, stage transition request, and status messages. It must expose lifecycle/event methods rather than requiring `GameClient` internals, for example:

    handleSceneTap(tap: SceneTap): boolean
    applyWorldSnapshot(message: WorldSnapshotMessage): void
    applyPlayerMovedOrCorrected(): void
    applyTargetSelected(...): void
    applyTargetCleared(...): void
    applyTransitionSucceeded(...): void
    applyTransitionFailed(...): void
    destroy(): void

Choose exact names based on existing message flow, but do not create a generic event bus. Keep `is_first_login` bookkeeping at the same application boundary if it depends on browser repositories rather than game controllers; the tutorial controller may signal that Stage 2 was entered.

Add `client/src/game-new/npcs/RookGuardStageTwoCrystalController.ts`. This controller owns only the current Stage 2 Crystal content and decisions. Given an authoritative `NPCInteractionStartedMessage`, it verifies the NPC ID, examines `availableQuests` and `currentQuests`, and shows the existing offer, accepted teaching, active-objective, ready-to-turn-in, or completed conversation. Acceptance calls `QuestController.accept(questId, npcId)` and advances only after success. Preserve the non-backtrackable acceptance page and retryable failure UI.

Preserve automatic Stage 2 introduction with one session guard, but initiate it through `NPCController.interact(crystalNpcId)` after the Stage 2 world snapshot has been applied and only when `QuestController.find(firstQuestId)` is absent. Set the guard before sending to avoid overlapping snapshots. Because the spawn is exactly within the registered 2.0 range, this uses the same authoritative interaction path as a tap. If the server rejects it, do not mark the quest accepted or open the offer; show a status and allow a later manual tap.

Reduce `GameClient` to construction, lifecycle, ticker setup, ordered message forwarding, and high-level coordination. Its tap method becomes structurally:

    if (stageOneController.handleSceneTap(tap)) return;
    if (npcController.handleSceneTap(tap)) return;
    if (lootController.handleSceneTap(tap)) return;
    targetController.handleSceneTap(tap);

Its message switch forwards NPC interaction responses, quest responses, snapshots, target events, and transition results to the owning controllers. It may coordinate the order of snapshot application—journal first, scene including NPCs second, automatic interaction third—but must not contain quest IDs, NPC cells, Crystal dialogue prose, lesson-state cases, or request timers.

Remove Stage 2 Crystal constants and special tap handling from `GameClient`. Remove obsolete Stage 2 special rendering from `GameScene`. Ensure every new controller is destroyed and pending timers resolve safely when `GameClient.destroy` runs. Do not alter the existing Menu quest presentation except to obtain its data through the unchanged character summary API and refresh callback.

Acceptance for this milestone is that browser behavior matches the completed Stage 2 plan while source inspection shows the responsibilities have moved to the named controllers. Stage 1 remains unchanged to the player; Stage 2 now reaches the same conversation only after server interaction acknowledgement.

### Milestone 5: Verify regressions and document the result

Run all automated checks below. Then perform the manual desktop and mobile walkthroughs. Update `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` with timestamps, concise evidence, and any deviations. Do not mark the plan complete merely because the code compiles.

At the end, use `rg` to verify that `GameClient.ts` has no RookGuard conversation prose, `RookGuardStageOneLessonState`, `ROOKGUARD_STAGE_TWO_CRYSTAL_CELL`, quest timeout fields, or direct `sendAcceptQuest` call. It is acceptable for it to name the controllers and message types needed for forwarding.

## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Before implementation, inspect and preserve the current dirty tree:

    git status --short
    git diff --check

Implement Milestone 1, format changed Go files, and run focused content tests:

    cd server
    gofmt -w internal/content/quest.go internal/content/quest_registry.go internal/content/npc.go internal/content/registry.go internal/content/quest_test.go internal/content/npc_test.go internal/content/registry_test.go cmd/game-server/main.go
    go test ./internal/content ./cmd/game-server

The filenames may be consolidated if that makes the package clearer, but keep quest and NPC definitions discoverable and keep tests focused. Do not create placeholder files solely to match this command.

Implement Milestone 2 and run focused authoritative tests:

    gofmt -w internal/protocol/npc_messages.go internal/protocol/quest_messages.go internal/protocol/world_messages.go internal/protocol/snapshots.go internal/protocol/snapshots_test.go internal/interaction/service.go internal/interaction/service_test.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_npcs_test.go internal/transport/websocket_quests_test.go
    go test ./internal/content ./internal/interaction ./internal/protocol ./internal/transport

If validation lives in `world` instead of a new `interaction` package, adjust the paths and command while retaining the pure service boundary and tests. Record the decision in this plan.

Implement Milestones 3 and 4, then compile and build the client:

    cd ../client
    pnpm exec tsc --noEmit
    pnpm run build

Run the full repository checks:

    cd ../server
    go test ./...
    cd ..
    cmp -s client/public/maps/rookguard_zone2.json server/data/maps/rookguard_zone2.json
    git diff --check
    rg -n "RookGuardStageOneLessonState|ROOKGUARD_STAGE_TWO_CRYSTAL_CELL|sendAcceptQuest|Welcome, adventurer|Movement Lesson" client/src/game-new/GameClient.ts

The final `rg` should return no matches. `go test`, TypeScript, Vite, map comparison, and `git diff --check` must exit zero. Vite may report the repository's existing large-chunk warning; record any new warning separately.

Start the server and client using the existing documented environment from `docs/development.md`, then open the Vite URL for the manual scenarios. Never expose `SUPABASE_SERVICE_ROLE_KEY` to a `VITE_` variable or browser configuration.

## Validation and Acceptance

Automated Go tests must prove:

- The default registries contain exactly the current Stage 2 Crystal and current quest content expected by this slice.
- Duplicate/empty IDs, invalid distances/counts/types, missing giver NPCs, and invalid return-to-giver targets fail construction. Reserved `talk_to_npc` targets such as Crys remain legal until that NPC is introduced.
- Returned requirement slices cannot mutate stored definitions and registry order is deterministic.
- Stage 1 snapshots contain no registered Stage 2 NPC; Stage 2 snapshots contain the Crystal with the correct ID, name, position, range, and visual.
- NPC interaction rejects unauthenticated/unbound, unknown, wrong-zone, and out-of-range requests and accepts a player exactly 2.0 units away.
- Interaction success is unicast and exposes only the relevant available/current quest projections.
- Quest acceptance rejects a missing or forged `npcId`, a giver mismatch, and a player outside the registered range before calling persistence.
- First acceptance still persists before memory and acknowledgement; persistence failure leaves memory unchanged.
- A duplicate retry for an already accepted quest remains idempotent even if the player has moved away, preserving lost-acknowledgement recovery.
- NPC snapshots and interactions never expose another player's quest journal.

On desktop, perform these observable scenarios:

1. Enter Stage 1 and confirm its Crystal still renders at `(9,5)`, all existing introductory, movement, targeting, dummy, and transition conversations behave identically, and loot/target selection still works. Confirm no server NPC interaction is needed for Stage 1.
2. Enter Stage 2 and confirm the Crystal renders at `(9,6)` from the NPC snapshot. Confirm the automatic introduction opens only after an `npc_interaction_started` response and still opens once per unaccepted client session.
3. Before acceptance, tap the Crystal at the spawn and at `(9,5)` and confirm the same registered NPC is found. Move more than 2 world units away, tap it, and confirm a clear range error with no conversation or quest mutation.
4. Accept “First Steps Beyond Stone” and confirm the request includes the Crystal NPC ID, advances only after durable acknowledgement, appears under Menu → Quests, does not change XP, and cannot be offered twice.
5. Click the Crystal again and confirm the current objective reminder appears. Reconnect, sign out/in, and restart the server after saving the Stage 2 zone; confirm the journal remains durable and the offer stays suppressed.
6. In browser DevTools, attempt `interact_npc` with an unknown NPC ID and `accept_quest` with `rookguard_crys` or an extra `characterId`. Confirm controlled failures and no mutation of another character.
7. Kill or disconnect the client during pending NPC interaction and quest acceptance attempts. Confirm timers are cleaned up, no stale modal appears after destruction, and reconnect loads authoritative state.
8. Kill quest persistence or omit the service-role key while retaining normal character loading. NPC interaction should still return the offer context, but acceptance must fail visibly and remain retryable.

Repeat the Stage 1 tap flow, Stage 2 automatic interaction, manual Crystal tap, out-of-range status, quest acceptance, and Menu journal on the existing supported mobile portrait and landscape layouts. Confirm NPC hit testing follows the rendered Crystal after resize and does not steal taps on nearby empty tiles, loot bags, or monsters.

Source-level acceptance requires:

- `GameClient` contains controller construction/forwarding but no Stage 1 lesson implementation, Stage 2 Crystal conversation, quest request timer, journal mutation, or Crystal coordinate hit testing.
- Stage 1 behavior lives in `tutorials/RookGuardStageOneController.ts`.
- Generic journal/request behavior lives in `quests/QuestController.ts`.
- Generic snapshot-NPC tap/request behavior lives in `npcs/NPCController.ts` and `npcs/NPCSceneController.ts`.
- Stage 2-specific prose and quest interpretation live in `npcs/RookGuardStageTwoCrystalController.ts`.
- Server quest and NPC definitions are accessed through immutable validated registries, not exported mutable maps.
- No unused speculative fields or frameworks were added.

## Idempotence and Recovery

Registry construction is read-only and repeatable. Invalid default content must fail server startup before accepting players rather than silently omitting content. World snapshots rebuild the client's stationary NPC collection idempotently by ID; repeated snapshots must update or preserve one view, never duplicate it.

NPC interaction is read-only and safe to retry with a new request ID. Quest acceptance retains the database RPC's existing idempotence and persist-before-acknowledgement order. If acceptance commits but the response is lost, the existing quest row is loaded on reconnect; a retry returns canonical progress without resetting timestamps or counters. The new giver/range checks apply before first persistence, while an already accepted record remains a successful retry path.

Implement the extraction incrementally. First add registry and NPC paths alongside the existing Crystal special case, prove snapshot rendering and interaction, then switch Stage 2 routing and remove obsolete code. Move Stage 1 behavior without rewriting its prose or state transitions. At each milestone, keep compilation and focused tests passing so a partial refactor can be resumed safely.

Do not reset or discard the existing dirty worktree. If a new path fails, restore behavior by leaving the old call path in place until the replacement is proven; remove it only within the same milestone that switches all consumers. No database migration is expected because NPCs are static and the existing quest tables already store all mutable data used here.

## Artifacts and Notes

The intended default registry content is conceptually:

    NPC:
      npcId: rookguard_stage2_gateway_crystal
      name: RookGuard Gateway Crystal
      zoneId: rookguard_zone2
      position: { x: 9, y: 6 }
      interactionDistance: 2.0
      visualId: rookguard_gateway_crystal

    Quest:
      questId: rookguard_first_steps_beyond_stone
      questGiverId: rookguard_stage2_gateway_crystal
      requirements:
        - speak_with_crys -> rookguard_crys
        - return_to_gateway_crystal -> rookguard_stage2_gateway_crystal
      reward experience: 25

The `rookguard_crys` target is intentionally a reserved ID because Crys is not implemented in this refactor. Validate `QuestGiverID` and `return_to_quest_giver` targets now, but allow reserved `talk_to_npc` target IDs. Do not create a fake, invisible Crys NPC merely to satisfy validation.

An interaction success should resemble:

    {
      "type": "npc_interaction_started",
      "payload": {
        "requestId": "npc-interaction-1",
        "npc": {
          "npcId": "rookguard_stage2_gateway_crystal",
          "name": "RookGuard Gateway Crystal",
          "zoneId": "rookguard_zone2",
          "position": { "x": 9, "y": 6 },
          "interactionDistance": 2,
          "visualId": "rookguard_gateway_crystal"
        },
        "availableQuests": [/* First Steps offer projection when absent */],
        "currentQuests": []
      }
    }

Do not copy dialogue pages into this message. The Crystal-specific client controller uses the authoritative NPC and quest context to select the existing pages.

## Interfaces and Dependencies

At completion, the stable server-facing interfaces are:

    content.NewRegistry(quests, npcs) (*content.Registry, error)
    content.NewDefaultRegistry() (*content.Registry, error)
    (*content.QuestRegistry).Get(string) (content.QuestDefinition, bool)
    (*content.QuestRegistry).All() []content.QuestDefinition
    (*content.QuestRegistry).ForGiver(string) []content.QuestDefinition
    (*content.NPCRegistry).Get(string) (content.NPCDefinition, bool)
    (*content.NPCRegistry).InZone(string) []content.NPCDefinition

`transport.Server` owns a read-only `Content *content.Registry`. Protocol builders accept the relevant registry explicitly. The NPC interaction validator depends on registry definitions and world player position, not on transport or persistence. `CharacterQuestAccepter` remains the narrow persistence capability unless naming it becomes actively misleading; do not expand it with unused progress/turn-in methods.

At completion, the client ownership is:

    GameClient
      constructs and forwards lifecycle/messages

    RookGuardStageOneController
      owns the complete client-only Stage 1 tutorial

    NPCSceneController
      owns rendered snapshot NPC views and spatial lookup

    NPCController
      owns generic NPC taps, interaction requests, correlation, and range feedback

    RookGuardStageTwoCrystalController
      owns Stage 2 Crystal conversation and quest-specific presentation decisions

    QuestController
      owns the private journal and authoritative acceptance request lifecycle

Do not add Supabase dependencies for NPCs. Do not add a frontend state library, event bus, plugin system, generic scripting engine, ECS, dialogue database, or new UI framework. Use the existing Pixi scene, `GameConnection`, `GameShell`, `ConversationModal`, Go WebSocket transport, and existing quest persistence.

Revision note (2026-07-21): Created this ExecPlan to capture the agreed minimal refactor: extract Stage 1 and quest orchestration from `GameClient`, make the Stage 2 Crystal a server-known stationary NPC, follow the loot scene/controller interaction pattern, and introduce validated quest/NPC registries without speculative definition fields.
