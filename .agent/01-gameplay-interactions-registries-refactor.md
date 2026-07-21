# Split GameClient orchestration and establish minimal NPC, quest, dialogue, and Crystal interactions

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer should be able to start with only the working tree and this file; do not assume access to the conversation that produced it.

## Purpose / Big Picture

After this refactor, `client/src/game-new/GameClient.ts` remains the application-level composition root and WebSocket dispatcher, but no longer owns the RookGuard Stage 1 tutorial state machine, quest-journal request orchestration, detection of a player's tap on the Stage 2 Crystal, or Stage 2 Crystal conversation content. “Detecting a tap on the Stage 2 Crystal” means converting a screen tap into a world position and finding the rendered Crystal NPC there; it does not refer to Stage 1's separate tutorial about selecting and clearing the Crystal dummy.

Stage 1 remains a deliberately client-only tutorial and moves intact into `RookGuardStageOneController`. Stage 2 becomes the first example of the normal expandable NPC path: its Gateway Crystal is runtime NPC `rookguard_gateway_crystal`, appears in the player's world snapshot, is rendered and located under a tap through a scene-owned collection patterned after loot bags, and is interacted with through a server-validated command. The Crystal can be heard from up to six world units away.

The server gains small validated registries for quests, NPCs, and dialogues. They contain only data used by this implementation. A quest retains its current identifier, title, description, giver identifier, requirements, and XP reward. An NPC definition contains only its identifier, display name, body radius, interaction distance, visual identifier, and dialogue-set identifier. Zone and position belong to `world.RuntimeNPC`, following the existing split between monster content and `RuntimeMonster` rather than putting world coordinates in the content package. A dialogue set links an NPC to the offer, active, ready-to-turn-in, and completed dialogue variants used by the current quest.

The server owns canonical NPC prose and resolves the correct dialogue from the authoritative journal. `npc_interaction_started` sends semantic conversation data—speaker, ordered pages, task card, Back behavior, and choices—to the client. The client owns rendering, styling, accessibility, pending/error behavior, and dispatching a declared choice action; it does not contain a second NPC/dialogue registry or copies of Stage 2 Crystal prose.

The Crystal's map cell becomes ordinary walkable dirt. Its runtime NPC body, not terrain, participates in the same endpoint-distance collision model already used by players and monsters. Server movement validation rejects destinations overlapping that body, and client movement prediction mirrors the check. Continuous swept collision, which also prevents a sufficiently large movement step from tunneling across any body, is intentionally deferred to a later movement-system ExecPlan so it can be applied consistently to player, monster, NPC, and knockback paths.

The result is observable by completing Stage 1 unchanged, entering Stage 2, seeing the Crystal rendered from an NPC snapshot on walkable dirt, receiving its automatic server-resolved introduction, accepting its quest, reopening it by tapping the rendered NPC, and confirming that forged or out-of-range interactions fail. Existing loot, targeting, combat, Menu, quest durability, and multiplayer behavior remain working.

## Progress

- [x] (2026-07-21) Read `AGENTS.md`, `.agent/PLANS.MD`, `.agent/00-rookguard-stage2-main-chamber.md`, and the current client/server quest, snapshot, scene, movement, transport, monster, and loot implementations.
- [x] (2026-07-21) Chose the minimal registry, runtime NPC, dialogue ownership, collision, protocol, controller, compatibility, and validation boundaries recorded below.
- [x] (2026-07-21) Revised this implementation-ready ExecPlan after design discussion and external review; separated local NPC/dialogue correctness from later codebase-wide collision, concurrency, identity, and frontend-testing work. No application code was changed.
- [x] (2026-07-21 20:25Z) Milestone 1: replaced the package-global quest map with validated, deterministic, defensive-copy quest, NPC, dialogue, and aggregate registries containing the canonical Crystal content.
- [x] (2026-07-21 20:25Z) Milestone 2: added deterministic runtime NPC initialization, changed Stage 2 center terrain to walkable dirt, and applied endpoint/moving-apart NPC collision to player movement, zone entry, monster chase/wander/return, and knockback.
- [x] (2026-07-21 20:25Z) Milestone 3: added joined zone NPC snapshots, pure authoritative dialogue resolution, authenticated/range-validated NPC interaction, giver-bound acceptance, and canonical persistence-result validation. Focused and full Go suites pass.
- [x] (2026-07-21 20:47Z) Milestone 4: added snapshot-driven NPC rendering/spatial lookup and predicted collision, moved Stage 1 intact, and extracted generic NPC, quest, and Stage 2 automatic-interaction orchestration from `GameClient`.
- [x] (2026-07-21 21:08Z) Milestone 5: all automated gates, source assertions, local browser checks, and applicable in-game manual scenarios are complete. The user confirmed the implemented gameplay flows work; non-UI adversarial and failure cases are covered by the authoritative automated suites described below.

## Surprises & Discoveries

- Observation: `GameClient` owns the complete Stage 1 tutorial state machine as well as the newly added Stage 2 quest offer, so the orchestration problem predates the quest implementation.
  Evidence: `client/src/game-new/GameClient.ts` declares `RookGuardStageOneLessonState`, updates movement and targeting lessons, selects Crystal dialogue, advances the stage, owns the Stage 2 journal, and correlates quest acceptance.

- Observation: Loot bags already provide the appropriate client shape for world-object taps: a scene-side collection renders identified server payloads and resolves a world position to an object, while a separate controller translates taps and owns UI behavior.
  Evidence: `client/src/game-new/loot/LootSceneController.ts::findAt` and `client/src/game-new/loot/LootController.ts::handleSceneTap` use this split. Server pickup independently validates zone and range in `server/internal/world/state_loot.go`.

- Observation: The Stage 2 Crystal currently bypasses that shape. Its zone and cell are hard-coded in `GameClient`, its visual is created by a special `GameScene` method, it has no runtime identity, and its manual interaction distance is checked only in the browser.
  Evidence: `client/src/game-new/GameClient.ts::handleRookGuardCrystalTap` and `client/src/game-new/scene/GameScene.ts::renderGatewayCrystalVisual` use zone-to-cell constants; `server/internal/transport/websocket_handlers.go::handleAcceptQuest` checks Stage 2 but has no giver or distance input.

- Observation: The repository already separates immutable monster definitions from `world.RuntimeMonster`, which owns position, zone, and body data. Runtime loot similarly owns its position.
  Evidence: `server/internal/content/monster.go`, `server/internal/world/state_monsters.go`, and `server/internal/world/loot.go` demonstrate that world placement need not be imported into `content`.

- Observation: Player and monster collision already share a “move apart if initially overlapping” rule that NPC collision should preserve.
  Evidence: `server/internal/world/state_players.go` and `server/internal/world/monster_movement.go` compare current and next distances before rejecting movement; `client/src/game-new/player/movement.ts` mirrors the same rule for prediction.

- Observation: The Stage 2 center `(9,6)` is currently blocked stone in both map copies, so collision is encoded as terrain rather than as the Crystal's body.
  Evidence: `server/data/maps/rookguard_zone2.json`, `client/public/maps/rookguard_zone2.json`, and `server/internal/world/map_test.go` explicitly require blocked stone at the center.

- Observation: The client has no unit-test runner or DOM/Pixi test harness. Its current verification contract is TypeScript compilation, the Vite production build, and explicit browser walkthroughs.
  Evidence: `client/package.json` contains only `dev`, `build`, and `preview` scripts.

- Observation: The existing Stage 2 spawn `(9,4)` is two units from the Crystal at `(9,6)`, well inside the newly selected six-unit audible interaction range.
  Evidence: `server/internal/world/zones.go` defines the spawn and the existing map places the Crystal at the center.

- Observation: Combat targeting cannot be moved ahead of loot by merely reordering the current calls. `TargetController.handleSceneTap` clears the selected target whenever its tap does not hit a live monster, so calling it first would consume the semantic effect of a loot tap before loot has a chance to handle it.
  Evidence: `client/src/game-new/targeting/TargetController.ts::handleSceneTap` calls `clearTarget` after a failed `findMonsterAt`, while `LootController.handleSceneTap` relies on receiving the tap later.

- Observation: Existing player/monster collision checks compare only the requested endpoint with another body. Adding swept segment collision only for NPCs would leave older body pairs and knockback with different semantics.
  Evidence: `server/internal/world/state_players.go`, `server/internal/world/monster_movement.go`, and `client/src/game-new/player/movement.ts` use current/next endpoint distances, not the minimum distance along the movement segment.

- Observation: Quest messages for one connection are handled synchronously and one active client owns a character, while the Supabase acceptance function is already one PostgreSQL transaction with unique keys and idempotent inserts.
  Evidence: `server/internal/transport/websocket.go` handles each read before reading the next message, `transport.Server` enforces one active player binding, and `supabase/migrations/20260721120000_rookguard_quest_foundation.sql` uses a database function plus primary keys and `ON CONFLICT DO NOTHING`.

- Observation: The sandboxed Go process could not consistently read the existing user-level Go build cache after the first baseline run.
  Evidence: A focused run failed with `open .../Library/Caches/go-build/...: operation not permitted`; rerunning the same `go test` command with approved build-cache access succeeded. This changed no source or test behavior.

- Observation: The normal browser route cannot enter the game in this workspace without external Supabase client configuration and an authenticated test character.
  Evidence: Browser validation reached the existing login boundary. A temporary Vite-only fixture, removed immediately after use, then exercised the real `GameScene`, `NPCSceneController`, movement prediction, and `ConversationModal` without substituting application implementations. It showed the Crystal on walkable center dirt, successful NPC lookup, predicted overlap rejection, a visible/tappable magenta fallback plus development warning for an unknown visual, stable alignment in portrait and landscape viewports, and a replacement conversation remaining current after an older asynchronous choice resolved. The in-app browser also reported a Vite HMR WebSocket transport error, but the fixture loaded and produced no application runtime errors.

## Decision Log

- Decision: Model the Stage 2 Gateway Crystal as runtime NPC `rookguard_gateway_crystal`, while retaining visual ID `rookguard_gateway_crystal` so it renders as a Crystal rather than a humanoid.
  Rationale: It has stable identity, dialogue, quest-giver behavior, future turn-in behavior, and physical presence, so it should use the same authoritative path as later NPCs. The zone already establishes Stage 2; `stage2` is unnecessary in the ID.
  Date/Author: 2026-07-21 / Codex.

- Decision: Keep the Stage 1 Crystal client-only and move all existing Stage 1 behavior into `RookGuardStageOneController`.
  Rationale: Stage 1 is an isolated browser-local tutorial state machine. Converting it to server NPC content is not required to establish the expandable Stage 2 path and would enlarge the migration without player benefit.
  Date/Author: 2026-07-21 / Codex.

- Decision: Define static `NPCDefinition` with exactly `NPCID`, `Name`, `BodyRadius`, `InteractionDistance`, `VisualID`, and `DialogueSetID`; define `world.RuntimeNPC` with `NPCID`, `ZoneID`, `Position`, and `BodyRadius`.
  Rationale: Static content owns identity and presentation. Runtime world state owns placement. Copying the validated body radius into the runtime body follows `RuntimeMonster` and lets movement code remain independent of `content`. Every field is used now; no speculative NPC fields are added.
  Date/Author: 2026-07-21 / Codex.

- Decision: Keep the current quest definition fields and replace its global map with an immutable validated `QuestRegistry`. Add no prerequisites, levels, repeatability, categories, dialogue fields, or generalized reward arrays.
  Rationale: The current slice uses every existing field and none of the proposed future fields. Controlled lookup and validation do not require predicting future quest design.
  Date/Author: 2026-07-21 / Codex.

- Decision: Add a server-side `DialogueRegistry`; `npc_interaction_started` carries one fully resolved dialogue rather than only a dialogue ID or quest lists from which the client invents prose.
  Rationale: Dialogue is canonical game content. A client registry would require synchronized mappings and could drift from server quest state. The server has the NPC, quest, and journal context needed to select the variant, while the client should remain a generic renderer.
  Date/Author: 2026-07-21 / Codex.

- Decision: A dialogue definition mirrors only `ConversationModal` capabilities used now: ID, speaker, ordered pages, page text, optional Back behavior, optional task card, and optional choices. The only choice action is `accept_quest` with a quest ID.
  Rationale: This reproduces the current Crystal flow without a scripting engine. A tagged choice action can be extended when a second real action exists.
  Date/Author: 2026-07-21 / Codex.

- Decision: A Crystal dialogue set contains exactly one linked quest ID and four variants: offer, active, ready-to-turn-in, and completed. The offer dialogue includes the existing post-accept teaching page after its Accept choice. The interaction service derives a dependency-neutral dialogue variant and replacement values from the character journal, then asks the content registry to resolve concrete pages.
  Rationale: All four states are already represented by current behavior or protocol status. No general conditional language is needed. The existing asynchronous choice callback can wait for durable acceptance before advancing to the teaching page.
  Date/Author: 2026-07-21 / Codex.

- Decision: Construct one immutable `content.Registry` owning `Quests`, `NPCs`, and `Dialogues`, validate cross-references at startup, and inject it into world initialization, transport, interaction, and protocol builders.
  Rationale: Quest giver, dialogue set, dialogue action, and dialogue quest references cross catalog boundaries. One aggregate fails invalid default content before players connect without exporting mutable global maps.
  Date/Author: 2026-07-21 / Codex.

- Decision: Store NPC instances in `world.State.NPCs`, initialized deterministically at server startup, and include their joined snapshots in `WorldSnapshotPayload`. Do not add NPC persistence.
  Rationale: Zone, position, body, and collision belong to runtime world state. The Crystal does not move or require restart persistence, so database storage and incremental NPC spawn messages have no current consumer.
  Date/Author: 2026-07-21 / Codex.

- Decision: Give the Crystal a body radius of `0.35`, change map cell `(9,6)` to walkable dirt, and block player and monster movement against the runtime NPC on both authoritative and predicted paths where applicable.
  Rationale: NPCs are bodies, not terrain. The radius matches current player/default monster bodies. This plan mirrors the existing endpoint-distance and move-apart semantics for parity. Swept collision across every body pair, forced movement, and client prediction is deferred to a dedicated movement-system ExecPlan rather than being implemented only for NPCs.
  Date/Author: 2026-07-21 / Codex.

- Decision: Give the Crystal an interaction distance of `6.0` world units and use the same server rule for automatic and tapped interactions.
  Rationale: The Crystal can be heard through almost the entire starting chamber. Tap radius, body radius, sprite size, and interaction distance remain separate concepts.
  Date/Author: 2026-07-21 / Codex.

- Decision: Add `interact_npc { requestId, npcId }` and unicast `npc_interaction_started { requestId, npc, dialogue }` / `npc_interaction_failed { requestId, npcId, reason }` responses.
  Rationale: A success gives the generic client exactly the authoritative actor and semantic pages it must render. It contains no player-private journal and creates no persistent server conversation session.
  Date/Author: 2026-07-21 / Codex.

- Decision: Change `accept_quest` to include `npcId`; first acceptance requires the runtime NPC to exist, match `QuestGiverID`, share the player's zone, and remain within its registered range.
  Rationale: This binds acceptance to the same giver and spatial rules as interaction without a stateful conversation token. Every request, including an already-accepted retry, validates payload, quest, NPC, and giver binding. Only current zone/range are exempted for an already-accepted retry. Character identity remains derived only from the authenticated connection.
  Date/Author: 2026-07-21 / Codex.

- Decision: Define acceptance outcomes as `committed`, `already_exists`, `persistence_failed`, and `committed_but_client_left`; do not add a per-character single-flight layer.
  Rationale: The connection loop and active-character binding serialize current game-server requests, while the database RPC and unique keys provide the cross-process atomic/idempotent boundary. There is no rollback after a database commit. If acknowledgement is lost or the client leaves, reconnect loads canonical database state. Distributed coordination belongs in a later ExecPlan if concurrent character ownership is introduced.
  Date/Author: 2026-07-21 / Codex.

- Decision: Evaluate zone, position, giver, and journal authorization at request receipt, release world locks before database I/O, and defer generalized versioned interaction contexts.
  Rationale: The current NPC is stationary and the bound connection processes movement and interaction sequentially. A versioned context becomes necessary with moving NPCs, concurrent action handling, or shared multi-process world ownership; adding it only here would not establish a repository-wide concurrency model.
  Date/Author: 2026-07-21 / Codex.

- Decision: Reuse the loot interaction shape through separate `NPCSceneController` and `NPCController` classes rather than coupling NPCs to loot or creating a generic entity framework.
  Rationale: Both need scene-owned rendering and spatial lookup, but their payloads, collision, server commands, and UI differ. The pattern is reusable; the concrete classes remain focused.
  Date/Author: 2026-07-21 / Codex.

- Decision: Extract `QuestController`, `NPCController`, `RookGuardStageOneController`, and `RookGuardStageTwoController`. Do not create `RookGuardStageTwoCrystalController` for prose.
  Rationale: Server-resolved dialogue removes the need for a Crystal-specific presentation controller. The Stage 2 controller owns only the once-per-session automatic interaction trigger and its IDs; NPC rendering/dialogue is generic and quest request state belongs to `QuestController`.
  Date/Author: 2026-07-21 / Codex.

- Decision: Model automatic introduction with `not_attempted`, `pending`, `shown`, and `retryable_failure` states, and protect asynchronous modal/controller continuations with destruction and conversation-generation checks.
  Rationale: A failed automatic request must not suppress onboarding for the session, and an awaited choice from an old/destroyed conversation must not advance a newer modal. This safety is localized to the controllers and `ConversationModal` introduced or exercised by this refactor.
  Date/Author: 2026-07-21 / Codex.

- Decision: This foundation intentionally supports one runtime instance per named NPC definition; it does not add separate instance/type IDs.
  Rationale: The Crystal and future Crys are unique named actors. Reusable NPC types and multiple runtime instances will introduce `instanceId`/`definitionId` together when a real repeated NPC requires them, avoiding two equal identifiers and unused cross-reference rules now.
  Date/Author: 2026-07-21 / Codex.

- Decision: Keep `GameClient` as composition root and ordered tap/message dispatcher, with tap priority Stage 1 tutorial Crystal, snapshot NPCs, combat targeting, loot, then an unclaimed-scene action.
  Rationale: The desired improvement is narrower responsibility, not a new event bus or dependency-injection framework. An intentional NPC tap remains accessible, while a live monster overlapping or standing near a loot bag is selected before the bag opens because combat is time-sensitive. Only a tap claimed by no controller clears the current target, so opening loot preserves the existing selected-target behavior. Physical collision is handled separately.
  Date/Author: 2026-07-21 / Codex.

- Decision: Do not add a frontend test framework in this refactor.
  Rationale: Authoritative registry, dialogue resolution, security, and collision behavior can be covered by Go tests. Client extraction and lifecycle are verified by TypeScript/build checks plus deterministic browser scenarios. Establishing a reusable TypeScript runner, DOM environment, Pixi mocks, and CI integration is deferred to a frontend-testing ExecPlan.
  Date/Author: 2026-07-21 / Codex.

- Decision: Make `transport.NewServer` the runtime-NPC initialization boundary while production explicitly supplies the startup-validated aggregate content registry; retain its no-registry test-call form by constructing the same validated default registry.
  Rationale: Every real server and existing transport fixture then starts with the collision-active Crystal, snapshot projection cannot silently omit it, and production still fails clearly while constructing content in `cmd/game-server/main.go`. The compatibility form avoids unrelated fixture boilerplate and does not expose mutable globals.
  Date/Author: 2026-07-21 / Codex.

- Decision: Use a disposable local browser fixture for the portions of client validation that do not require Supabase, and do not retain a one-off harness in the repository.
  Rationale: The repository deliberately has no frontend test framework and the configured login boundary cannot be crossed without external credentials. Exercising the real Pixi scene and modal implementations provides direct visual/lifecycle evidence while keeping the implementation free of validation-only production files.
  Date/Author: 2026-07-21 / Codex.

## Outcomes & Retrospective

Milestones 1–4 are implemented. The server owns validated quest/NPC/dialogue content, one runtime Stage 2 Crystal body, endpoint collision, zone-filtered joined NPC snapshots, resolved dialogue, and giver/range-authorized quest acceptance. The final audit additionally rejects malformed placeholders at registry construction, validates already-loaded and persistence-returned progress against the canonical quest shape, prevents cross-zone transition recovery from accepting an NPC overlap, prevents a returning monster from snapping into an NPC, and selects the monster's zone map for knockback.

On the client, `GameClient` is now the composition/lifecycle and ordered forwarding boundary. `RookGuardStageOneController` owns the original local tutorial, `RookGuardStageTwoController` owns only bounded automatic interaction, `NPCSceneController` owns snapshot views and spatial lookup, `NPCController` renders server-resolved semantic dialogue and dispatches typed choices, and `QuestController` owns journal/acceptance correlation. NPC taps precede the non-destructive combat probe, combat precedes loot, and only an unclaimed tap clears the selected target. Conversation/controller generations prevent an older awaited choice or destroyed controller from advancing newer UI.

Validation at 2026-07-21 20:47Z passed `go test ./...`, `pnpm exec tsc --noEmit`, `pnpm run build`, synchronized-map comparison, `git diff --check`, the negative `GameClient` responsibility assertion, and the client-wide static Stage 2 prose assertion. The build transformed 806 modules and retained only the pre-existing Vite warning for a minified chunk above 500 kB (`648.11 kB`). Real browser checks through the temporary removed fixture covered known and fallback NPC visuals, tapping, predicted collision, center dirt, resize alignment, and stale asynchronous conversation protection. At 2026-07-21 21:08Z, the user confirmed completion of every applicable in-game manual scenario. Cases that cannot be produced through normal gameplay—such as forged IDs, wrong giver, exact authorization boundaries, malformed persistence results, persistence failure ordering, unicast privacy, and disconnect-before-acknowledgement—are covered by the passing Go suites. Milestone 5 and this ExecPlan are complete.

The intended outcome is a minimal expandable seam, not a complete NPC, dialogue, quest, movement, concurrency, or frontend-testing engine. Crys rendering and dialogue, talk-to-NPC objective completion, turn-in, rewards, moving/repeated NPCs, separate instance/type IDs, persisted NPC state, shops, combat NPCs, dialogue conditions beyond the four quest states, localization, non-quest dialogue actions, swept collision across all body pairs, distributed quest coordination, versioned world contexts, and a client test harness remain future work.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders a Pixi.js scene, collects input, displays HTML UI, and sends WebSocket messages. The Go server under `server/internal` owns live world and character state, validates gameplay actions, creates snapshots, and persists character data through Supabase. `.agent/00-rookguard-stage2-main-chamber.md` introduced the current Stage 2 Crystal quest and is this refactor's behavioral baseline.

`client/src/game-new/GameClient.ts` currently constructs every controller, dispatches messages, routes taps, and owns all RookGuard tutorial and quest behavior. `GameScene.ts` special-cases both Crystals through zone/cell constants. Loot demonstrates the desired client ownership: `LootSceneController` owns views and spatial lookup; `LootController` owns taps and modal coordination.

On the server, `content/quest.go` holds a package-global quest map. `character/quest.go` holds mutable progress. `world/state_quests.go` owns connected-player journal mutation. `persistence/supabase_quests.go` persists acceptance. `protocol/quest_messages.go` joins static definitions to progress. `transport/websocket_handlers.go` validates acceptance. This separation remains, but content lookup becomes explicit and NPC/dialogue-aware.

An NPC definition is immutable server content. A runtime NPC is a world instance with position, zone, and collision body. An NPC snapshot joins both into the safe data a client needs to render, predict collision, and request interaction. An interaction is a stateless request to speak with a runtime NPC; the response contains a resolved dialogue but creates no durable conversation session.

The working tree contains the completed Stage 2 implementation and may contain user changes. Preserve all of them. Do not reset, discard, or recreate unrelated files wholesale.

## Plan of Work

### Milestone 1: Establish validated quest, NPC, and dialogue registries

Refactor `server/internal/content/quest.go` without changing the current quest's title, description, ordered requirements, or 25 XP reward, except replace giver/return target `rookguard_stage2_gateway_crystal` with `rookguard_gateway_crystal`. Define immutable `QuestRegistry` methods `Get`, `All`, and `ForGiver`. Reject empty/duplicate quest and requirement IDs, empty giver, non-positive required counts, invalid requirement types, and negative XP. Return deep defensive copies and deterministic quest-ID order.

Add `server/internal/content/npc.go` with:

    type NPCDefinition struct {
        NPCID               string
        Name                string
        BodyRadius          float64
        InteractionDistance float64
        VisualID            string
        DialogueSetID       string
    }

Define immutable `NPCRegistry` methods `Get` and `All`. Reject empty/duplicate IDs, empty names/visual/dialogue-set IDs, and non-positive or non-finite body/interaction distances. Do not put zone or position in `content`.

Add `server/internal/content/dialogue.go` with the minimum definitions matching current `ConversationModal` semantics:

    DialogueDefinition: ID, SpeakerName, ordered Pages
    DialoguePageDefinition: Text, optional AllowBack, optional TaskStatus, optional Choices
    DialogueTaskStatusDefinition: Title, Description
    DialogueChoiceDefinition: ChoiceID, Label, Action
    DialogueActionDefinition: Type, QuestID
    DialogueSetDefinition: ID, QuestID, OfferDialogueID, ActiveDialogueID, ReadyDialogueID, CompletedDialogueID

Only action type `accept_quest` is valid and it requires a quest ID. The offer dialogue contains the exact five pages embedded in `Artifacts and Notes`, including the task card/Accept choice on page four and post-accept teaching on page five. The active reminder may contain exactly placeholder `{{currentObjective}}`; resolution replaces it with the first ordered incomplete requirement text, falling back to `Continue your quest.` if malformed seeded active progress has no incomplete requirement. Reject unresolved/unknown placeholders. Ready and completed variants preserve the embedded canonical wording.

Define immutable `DialogueRegistry` lookup and resolution methods. To avoid a `content`/`character` dependency cycle, content resolution does not accept character progress or a journal. It accepts a dialogue-set ID, a dependency-neutral variant value (`offer`, `active`, `ready_to_turn_in`, or `completed`), and replacement values such as `currentObjective`, then returns deep defensive concrete pages with no unresolved rules or placeholders. The interaction service owns journal inspection and selects the variant.

Validate trimmed non-empty dialogue/speaker/page/choice IDs and text, unique choice IDs within a dialogue, non-empty task-card fields, missing linked dialogues/quests, and missing/unknown replacements. Limit one dialogue to 16 pages, one page/task description to 2,048 UTF-8 bytes, speaker/task/choice labels and identifiers to 128 bytes, and one page to 8 choices. The offer variant has exactly one `accept_quest` action for its linked quest, that choice is not on the last page, and its following teaching page is therefore reachable. Active, ready, and completed variants contain no acceptance actions. Do not introduce arbitrary branching or graph traversal.

Add an aggregate `content.Registry` with private quest/NPC/dialogue fields and read-only accessors, plus `NewRegistry` and `NewDefaultRegistry`. Cross-validate every quest giver, return-to-giver target, NPC dialogue set, dialogue link, and action quest. Permit reserved `talk_to_npc` target `rookguard_crys` without registering a fake invisible Crys. Add Crystal definition `rookguard_gateway_crystal`, name `RookGuard Gateway Crystal`, body radius `0.35`, interaction distance `6.0`, visual ID `rookguard_gateway_crystal`, and its dialogue-set ID.

In `server/cmd/game-server/main.go`, construct the default registry once, fail startup clearly if invalid, and inject it. Remove exported mutable quest maps/global lookups from runtime call paths. Update content tests for invalid cases, deterministic order, cross-references, all dialogue states, and objective interpolation. Deep-copy tests must mutate every returned nested requirement, page, task card, choice, action, and replacement result, then prove later lookups remain unchanged.

Acceptance: focused content tests pass and prove the exact current quest/Crystal/dialogue content without adding unused fields.

### Milestone 2: Add runtime NPC placement, walkable center dirt, and collision

Add `server/internal/world/state_npcs.go`:

    type RuntimeNPC struct {
        NPCID      string   `json:"npcId"`
        ZoneID     string   `json:"zoneId"`
        Position   Position `json:"position"`
        BodyRadius float64  `json:"bodyRadius"`
    }

Add `NPCs map[string]*RuntimeNPC` to `world.State`, initialized non-nil. Add deterministic copy and zone-filter methods. Initialize exactly one Crystal from the validated content definition: ID `rookguard_gateway_crystal`, zone `rookguard_zone2`, position `(9,6)`, copied body radius `0.35`. Fail startup/world initialization if its definition is missing or invalid. No database persistence or mutable dialogue fields belong on `RuntimeNPC`.

Change `(9,6)` in both Stage 2 map copies from blocked stone to walkable dirt. Update map invariants/counts from 49 stone and 108 dirt to 48 stone and 109 dirt. Keep perimeter stone blocked and all other reachability guarantees. The center is terrain-walkable even though the runtime Crystal body occupies it.

Extend `State.UpdatePlayerPosition` with reason `npc_collision` and a helper mirroring the existing endpoint-distance monster/player collision: same zone, combined radii, destination overlap rejection, and permission to move apart if initially overlapping. Apply it before speed acceptance. Also prevent `MovePlayerToZone` from placing a player with an overlapping destination inside an NPC unless a deliberate recovery rule is documented.

Extend `canMonsterMoveTo` and every chase, wander, return, and knockback call path to receive runtime NPCs and reject same-zone destination overlap using the same endpoint model. Preserve moving-apart recovery. NPCs in this slice are always collision-active. Add tests for player/monster destination blocking, different-zone non-blocking, exactly-at-boundary movement, moving apart from overlap, zone-entry destination collision, and walkable center terrain.

Acceptance: server tests show terrain alone permits `(9,6)`, while normal player and server-driven monster steps whose destinations overlap the Crystal body are rejected consistently with existing player/monster collision. Do not claim that this milestone prevents tunneling across any body in one sufficiently large step; that is reserved for the later swept-collision ExecPlan.

### Milestone 3: Add NPC snapshots, authoritative interaction, dialogue, and giver validation

Add `protocol.NPCSnapshot` fields `npcId`, `name`, `zoneId`, `position`, `bodyRadius`, `interactionDistance`, and `visualId`, built by joining `RuntimeNPC` to its definition. Add `npcs` to `WorldSnapshotPayload`; include only zone NPCs and serialize empty `[]`. NPC entries contain no dialogue or journal. The enclosing world snapshot retains only the authenticated player's existing private journal and never another player's journal.

World initialization must prevent a runtime NPC from referencing a missing definition. Snapshot projection treats such a mismatch as an invariant error and fails the affected snapshot/world-entry path loudly; it must never silently omit a collision-active NPC and create an invisible server-only body. Add a focused inconsistent-state test.

Add protocol messages:

    interact_npc:            { requestId, npcId }
    npc_interaction_started: { requestId, npc, dialogue }
    npc_interaction_failed:  { requestId, npcId, reason }

The dialogue protocol projection includes only resolved ID, speaker, pages, Back setting, task status, choices, and typed choice action. It contains no HTML/CSS, conditions, templates, or private journal.

Add `server/internal/interaction/service.go`. Given registry, player, runtime NPC, and journal, it validates existence, same zone, and `DistanceBetween(player.Position, npc.Position) <= 6.0`; selects and resolves the dialogue variant; builds the NPC snapshot and response. Keep this logic pure enough for table-driven tests.

Inject `Content *content.Registry` into `transport.Server`. Add `interact_npc` handling: trim/bound request IDs, derive character from `Client.PlayerID`, fetch runtime NPC from `State`, resolve interaction, and unicast success/failure. Interaction itself changes no quest progress.

Change `accept_quest` payload to `{ requestId, questId, npcId }`. For every request, validate payload/request ID, registered quest, runtime/registered NPC, and `QuestGiverID == npcId` before checking whether progress already exists. For a first acceptance also require same zone and current distance within the NPC definition's range. An already accepted retry skips only current zone/range so a lost-acknowledgement retry succeeds; a forged NPC never receives success merely because the quest exists.

Keep authentication, bound-character identity, persistence-before-memory/acknowledgement, and unicast behavior. Perform all world authorization reads at request receipt and release world locks before persistence. The persistence adapter/database RPC returns canonical progress for either a newly committed or already-existing row. Validate all result fields needed by protocol projection before treating the persistence call as success. `persistence_failed` changes no memory. If the database commits but the client leaves or acknowledgement fails, do not attempt cross-system rollback: database state is authoritative and reconnect reloads it.

Update protocol builders to receive registries explicitly. Extend real-WebSocket tests for unauthenticated/unbound, unknown NPC, wrong giver, wrong zone, out of range, exactly six units, resolved offer/active/ready/completed dialogue, choice action projection, persistence ordering, persistence failure with memory unchanged, forged character fields, already-accepted plus forged NPC, duplicate acceptance after moving away, committed-but-client-left or acknowledgement-write-failed recovery, and unicast/privacy. Snapshot tests prove zone filtering, invariant failure for a missing definition, NPC entries without dialogue/journal, preservation of only the authenticated player's private journal, and absence of every other player's journal.

Acceptance: a player within six units receives canonical resolved dialogue and can durably accept only the Crystal's quest; forged or distant first requests never reach persistence. Tests and plan evidence distinguish `committed`, `already_exists`, `persistence_failed`, and `committed_but_client_left` without adding a single-flight coordinator.

### Milestone 4: Render NPCs, predict collision, and split GameClient orchestration

Extend `client/src/shared/types.ts` for `NPCSnapshot`, resolved dialogue messages, choice actions, the `npcs` snapshot field, and amended quest acceptance. Do not define unused NPC state.

Add `client/src/game-new/npcs/NPCSceneController.ts`, patterned after `LootSceneController`. It owns `Map<string, NPCView>`, replaces views from snapshots, renders known `visualId` values on the object layer, exposes `findAt` and `npc`, and destroys views on map changes/client teardown. Support `rookguard_gateway_crystal` using the existing texture. An unknown visual ID logs a development warning and renders an obvious fallback marker centered on the NPC position; it must never create an invisible authoritative collider. Keep tap radius separate from body and interaction radii; start with loot's `0.65` world-unit tap radius unless visual walkthrough demonstrates a concrete need to adjust it.

In `GameScene`, remove Stage 2 from the hard-coded Crystal renderer, retain a Stage 1-only visual path, create/apply/destroy `NPCSceneController`, and expose narrow `findNPCAt`, `npcById`, and NPC-view access needed by movement. Add NPC views to `SceneMovementState`.

Extend `client/src/game-new/player/movement.ts` to reject predicted local destinations overlapping NPC snapshot positions/body radii using the existing endpoint/moving-apart helper. Server correction remains authoritative. Do not add client monster AI/collision prediction because monster positions are server-driven, and do not introduce NPC-only swept collision.

Add `client/src/game-new/quests/QuestController.ts` owning journal replacement/query, pending acceptance/request IDs/timeouts, `accept(questId, npcId)`, accepted/failed messages, late authoritative success, callback-driven Menu refresh, and teardown. Pending promises settle during destruction. A destroyed/generation token prevents old responses from resuming obsolete UI work; a late authoritative success may still update the current journal when the controller is alive, but must not advance an old conversation. It contains no NPC prose.

Add `client/src/game-new/npcs/NPCController.ts` owning tap-to-NPC lookup, optional friendly range feedback, pending interaction correlation/timeouts, `interact(npcId)`, response/failure handling, resolved dialogue rendering through `GameShell`, and typed choice dispatch. For `accept_quest`, invoke `QuestController.accept` and let `ConversationModal` advance only after success. Pending interaction promises settle on teardown; destroyed/request-generation checks ignore stale responses and prevent a response from opening or replacing dialogue after destruction. The controller is generic and contains no Crystal prose or quest-state branching.

Strengthen `ConversationModal` with a conversation generation incremented on show, replacement, completion, and destruction. `choose` captures that generation before awaiting a choice callback and advances/renders only if the modal is still open on the same conversation generation afterward. This protects all async choices without adding a framework or changing dialogue content.

Add `client/src/game-new/tutorials/RookGuardStageOneController.ts`. Move the complete Stage 1 lesson type/state, dialogue, Crystal tap, movement target, dummy target/clear, transition, and failure behavior without rewriting it. Expose narrow lifecycle/event methods used by `GameClient`. Keep first-login repository bookkeeping at the existing application boundary if appropriate.

Add `client/src/game-new/tutorials/RookGuardStageTwoController.ts`. It owns only constants `rookguard_zone2`, `rookguard_gateway_crystal`, and `rookguard_first_steps_beyond_stone`, plus automatic-interaction state `not_attempted`, `pending`, `shown`, or `retryable_failure`. After journal then scene snapshot application, if entering Stage 2 without the quest and eligible to attempt, transition to `pending` before calling `NPCController.interact`. Transition to `shown` only after correlated success. Send failure/timeout moves to `retryable_failure`, permits manual tap immediately, and allows at most one automatic retry after a 2-second backoff; later snapshots cannot create request storms. It contains no dialogue pages and no acceptance implementation.

Refine `TargetController` before changing tap order. Replace the current all-in-one tap behavior with `trySelectTargetAt(tap): boolean`, which selects a live monster and returns `true` or returns `false` without clearing the current selection. Add `handleUnclaimedSceneTap()` (or an equivalently explicit name) to perform the existing clear-target behavior only after tutorial, NPC, combat, and loot handlers all decline the tap. Do not clear the current target when an NPC or loot interaction consumes a tap.

Reduce `GameClient` to controller construction/destruction, connection/application lifecycle, ticker setup, ordered message forwarding, and snapshot coordination. Tap order is:

    if (stageOneController.handleSceneTap(tap)) return;
    if (npcController.handleSceneTap(tap)) return;
    if (targetController.trySelectTargetAt(tap)) return;
    if (lootController.handleSceneTap(tap)) return;
    targetController.handleUnclaimedSceneTap();

Apply snapshot in journal → scene/NPCs → Stage 1/Stage 2 notification order. Forward NPC/quest/target/transition responses to owners. Remove Stage 2 Crystal coordinates, tap method, prose, lesson cases, journal state, and request timers from `GameClient`. Destruction settles pending operations and invalidates controller/modal generations so no awaited continuation can mutate a destroyed or newer UI.

Acceptance: Stage 1 is behaviorally unchanged; Stage 2 dialogue arrives only from the server; player prediction respects the NPC body; the Menu refreshes after acceptance; and source inspection confirms responsibilities live in the named controllers.

### Milestone 5: Verify and document the result

Run all automated checks and manual scenarios below. Update every living section with timestamps, evidence, deviations, and outcomes. Do not mark complete merely because compilation passes.

Use `rg` to prove `GameClient.ts` contains no RookGuard prose, `RookGuardStageOneLessonState`, Stage 2 Crystal cell constants, quest journal/request fields, or direct accept/interact serialization. It may name controllers and message types for composition/forwarding. Use `rg` across the client to prove Stage 2 Crystal prose exists nowhere outside received protocol data/rendering tests—there should be no static client copy.

## Concrete Steps

From the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short
    git diff --check

Implement Milestone 1, format, and run content tests:

    cd server
    gofmt -w internal/content/quest.go internal/content/quest_registry.go internal/content/npc.go internal/content/dialogue.go internal/content/registry.go internal/content/*_test.go cmd/game-server/main.go
    go test ./internal/content ./cmd/game-server

Filenames may be consolidated when clearer; do not create placeholders merely to match the illustrative command.

Implement Milestone 2, keep map copies synchronized, and run world tests:

    gofmt -w internal/world/state.go internal/world/state_npcs.go internal/world/state_players.go internal/world/monster_movement.go internal/world/monster_effects.go internal/world/world.go internal/world/*_test.go
    go test ./internal/world
    cd ..
    cmp -s client/public/maps/rookguard_zone2.json server/data/maps/rookguard_zone2.json

Implement Milestone 3 and run authoritative protocol/interaction/transport tests:

    cd server
    gofmt -w internal/protocol/npc_messages.go internal/protocol/quest_messages.go internal/protocol/world_messages.go internal/protocol/snapshots.go internal/protocol/*_test.go internal/interaction/service.go internal/interaction/service_test.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_npcs_test.go internal/transport/websocket_quests_test.go
    go test ./internal/content ./internal/world ./internal/protocol ./internal/interaction ./internal/transport

Implement Milestone 4, then compile and build:

    cd ../client
    pnpm exec tsc --noEmit
    pnpm run build

Run the full checks:

    cd ../server
    go test ./...
    cd ..
    cmp -s client/public/maps/rookguard_zone2.json server/data/maps/rookguard_zone2.json
    git diff --check
    if rg -n "RookGuardStageOneLessonState|ROOKGUARD_STAGE_TWO_CRYSTAL_CELL|sendAcceptQuest|Welcome, adventurer|Movement Lesson" client/src/game-new/GameClient.ts
    then
      echo "unexpected GameClient orchestration remains" >&2
      exit 1
    fi
    if rg -n "Welcome, adventurer|First Steps Beyond Stone asks|Your current objective" client/src
    then
      echo "unexpected static Stage 2 NPC prose remains in the client" >&2
      exit 1
    fi

Both negative assertions and all other commands must exit zero. Vite may retain the existing large-chunk warning; record any new warning. Also inspect every client `showConversation` call in the NPC/Stage 2 paths and confirm it renders received dialogue rather than defining alternate static prose; the string checks are supporting evidence, not the sole proof.

Start server/client with the documented environment in `docs/development.md`. Never expose `SUPABASE_SERVICE_ROLE_KEY` to a `VITE_` variable or browser.

## Validation and Acceptance

Automated Go tests must prove:

- Default registries contain exactly the current Crystal, quest, dialogue set, and dialogue variants.
- Empty/duplicate/whitespace IDs or text, invalid radii/ranges/counts/types, missing giver, invalid return target, missing dialogue links, duplicate choices, invalid or misplaced acceptance actions, oversized dialogue content, and unresolved placeholders fail construction. Reserved `rookguard_crys` remains legal without a fake NPC.
- Registries use private aggregate ownership; every nested returned structure is a deep defensive copy and ordering is deterministic.
- Runtime initialization creates one `rookguard_gateway_crystal` at Stage 2 `(9,6)` with body radius `0.35`.
- Stage 2 `(9,6)` is walkable dirt and map copies/counts remain synchronized.
- Normal player and monster destinations overlapping the NPC body are rejected under the current endpoint model; other-zone NPCs are ignored, exact boundary movement succeeds, and an overlapping body may move apart. Swept anti-tunneling is not an acceptance criterion for this plan.
- Stage 1 snapshots exclude the Crystal; Stage 2 snapshots include the correct joined NPC data. NPC entries contain no dialogue/journal, the enclosing snapshot retains only the authenticated player's private journal, and a missing NPC definition fails loudly rather than omitting a collider.
- A client snapshot with an unsupported visual ID renders a visible fallback marker at the collision position and remains tappable; it never creates an invisible blocker.
- Interaction rejects unbound, unknown, wrong-zone, and distance greater than six; exactly six succeeds.
- Server dialogue resolution returns offer, active objective, ready, and completed pages with correct semantic choices and no unresolved text.
- Interaction success is unicast and contains no journal.
- Acceptance rejects missing/forged NPC and giver mismatch for both new and already-accepted requests; out-of-range first acceptance fails before persistence.
- Persistence-before-memory/acknowledgement, bound character, duplicate retry after moving away, committed-but-unacknowledged recovery, and unicast guarantees remain. No test or prose claims rollback after a successful database commit.

Manual desktop scenarios:

1. Complete Stage 1. Confirm Crystal rendering, intro, movement lesson, Crystal dummy targeting/clearing, and transition are unchanged and use no server NPC interaction.
2. Enter Stage 2. Confirm the center visibly uses dirt beneath the Crystal, the Crystal renders from the NPC snapshot, and automatic introduction opens only after `npc_interaction_started`, once per unaccepted session.
3. Walk around the Crystal with normal movement steps. Confirm the local player stops when the requested destination would overlap its body, without correction jitter. Send a destination overlapping the body and confirm server `npc_collision` correction. Observe Stage 2 monster pathing/knockback near it and confirm overlapping destinations are rejected. Record that one-step swept anti-tunneling is a known shared movement limitation deferred to a later plan.
4. Tap the visible Crystal from several points within six units and confirm interaction. Move beyond six units, tap it, and confirm a clear failure with no dialogue or mutation. Confirm tapping nearby empty dirt does not interact.
5. Inspect the interaction payload: it includes resolved semantic pages and choices but no HTML/CSS or full journal. Confirm the client bundle/source has no static Stage 2 Crystal prose.
6. Accept “First Steps Beyond Stone.” Confirm the typed choice waits for durable acknowledgement, includes NPC ID `rookguard_gateway_crystal`, advances to teaching only after success, refreshes Menu → Quests, leaves XP unchanged, and cannot offer twice.
7. Reopen the Crystal and confirm the server sends the current-objective reminder. Seed ready/completed states and confirm their server-selected reminders.
8. Reconnect, sign out/in, and restart after saving Stage 2. Confirm journal durability and offer suppression.
9. Forge unknown NPC, `rookguard_crys`, old ID `rookguard_stage2_gateway_crystal`, extra `characterId`, and out-of-range requests. Repeat the forged-NPC request after the real quest is already accepted. Confirm controlled failure and no other-character mutation.
10. Force automatic interaction send failure/timeout and confirm bounded retry without snapshot request storms; manual tap remains available. Disconnect or destroy the client during pending interaction and acceptance, and replace the conversation while an old choice awaits. Confirm promises settle, no old callback opens/advances a stale modal, and reconnect restores authoritative state. With quest persistence disabled, interaction/dialogue still works while acceptance visibly fails and remains retryable.
11. Confirm NPC taps consume only the visible NPC footprint. Place or observe a live monster on/near a loot bag and confirm tapping their overlapping selection area targets the monster instead of opening loot; after the monster is absent, the same bag opens normally. Confirm tapping loot or an NPC preserves the current combat target, while tapping empty unclaimed terrain clears it. If an NPC and monster render unusually close, the NPC tap resolves first without affecting physical collision logic.
12. In a development-only fixture, send an unknown NPC visual ID and confirm the client logs a warning, renders an obvious fallback marker at the blocking body, and allows tapping it rather than leaving an invisible collider.

Repeat Stage 1, Stage 2 automatic/manual interaction, collision, acceptance, and Menu journal on supported mobile portrait/landscape layouts. Confirm resize preserves NPC rendering/tap alignment.

Source-level acceptance requires:

- `GameClient` contains composition/forwarding only for these flows.
- `RookGuardStageOneController` owns all Stage 1 tutorial state/prose.
- `RookGuardStageTwoController` owns only automatic trigger/session gating and IDs.
- `QuestController` owns journal and acceptance lifecycle.
- `NPCSceneController` owns NPC views/spatial lookup.
- `NPCController` owns generic interaction, resolved-dialogue rendering, and choice dispatch with no NPC-specific prose.
- `NPCController`, `QuestController`, and `ConversationModal` settle pending work on teardown and use request/conversation generations so stale async continuations cannot change newer UI.
- `TargetController` exposes a non-destructive combat-target probe plus an explicit unclaimed-tap clear action, so combat precedes loot without swallowing loot input.
- Server immutable quest/NPC/dialogue registries own content and validation; `RuntimeNPC` owns placement/body.
- The one-instance-per-named-NPC limitation and endpoint-only collision parity are explicitly documented rather than hidden behind expandable/generalized claims.
- No client NPC/dialogue content registry, unused speculative fields, or new framework was added.

## Idempotence and Recovery

Registry construction and runtime NPC initialization are deterministic and repeatable. Invalid default content fails startup before players connect. Snapshot replacement updates one client view per NPC ID and never duplicates it. Map edits are identical in client/server copies.

NPC interaction is read-only and retryable with a new request ID. Quest acceptance retains database idempotence and persist-before-acknowledgement. The observable outcomes are:

- `committed`: canonical progress is stored, added to live state when the player still exists, and acknowledged when the connection remains writable.
- `already_exists`: canonical stored progress is returned without resetting timestamps/counts; payload, quest, NPC, and giver remain validated, while current zone/range are not required.
- `persistence_failed`: live state remains unchanged and the client receives a retryable failure when connected.
- `committed_but_client_left`: no rollback is attempted; the database remains authoritative and reconnect loads the row.

The current synchronous connection loop plus one-active-character binding serializes handler requests. The PostgreSQL RPC/unique keys are the concurrent persistence boundary. This plan adds no in-memory single-flight lock.

Implement incrementally: add registries; add runtime NPC/collision while the terrain still safely blocks until the runtime body is tested; switch the center to dirt in the same milestone that collision becomes authoritative; add snapshots/interaction; then switch client rendering/orchestration and remove the old Stage 2 special case. Keep focused tests passing at each boundary.

Do not reset or discard the dirty worktree. No Supabase migration is expected: NPCs/dialogues are static/runtime content and existing quest tables hold all mutable data used here.

## Deferred Follow-on ExecPlans

Create later plans when their triggering use cases arrive:

1. Continuous swept collision across player/player, player/monster, player/NPC, monster/monster, monster/NPC, forced movement, knockback, client prediction, and shared numerical tolerances. This replaces the endpoint model consistently rather than special-casing NPCs.
2. Frontend test infrastructure with a TypeScript runner, controller fakes, DOM support, Pixi boundaries, and CI integration; then backfill lifecycle, input arbitration, and movement-prediction tests.
3. Reusable NPC definitions with separate runtime `instanceId` and `definitionId` when the first repeated NPC type is required. The current plan intentionally supports one runtime instance per named NPC.
4. Versioned interaction contexts and distributed/single-flight quest coordination if moving NPCs, concurrent message handling, multiple active server owners, or additional quest mutations require them.

## Artifacts and Notes

Default content/runtime values:

    NPC definition:
      npcId: rookguard_gateway_crystal
      name: RookGuard Gateway Crystal
      bodyRadius: 0.35
      interactionDistance: 6.0
      visualId: rookguard_gateway_crystal
      dialogueSetId: rookguard_gateway_crystal_dialogues

    Runtime NPC:
      npcId: rookguard_gateway_crystal
      zoneId: rookguard_zone2
      position: { x: 9, y: 6 }
      bodyRadius: 0.35

    Quest:
      questId: rookguard_first_steps_beyond_stone
      questGiverId: rookguard_gateway_crystal
      requirements:
        - speak_with_crys -> rookguard_crys
        - return_to_gateway_crystal -> rookguard_gateway_crystal
      reward experience: 25

Interaction success shape:

    {
      "type": "npc_interaction_started",
      "payload": {
        "requestId": "npc-interaction-1",
        "npc": {
          "npcId": "rookguard_gateway_crystal",
          "name": "RookGuard Gateway Crystal",
          "zoneId": "rookguard_zone2",
          "position": { "x": 9, "y": 6 },
          "bodyRadius": 0.35,
          "interactionDistance": 6,
          "visualId": "rookguard_gateway_crystal"
        },
        "dialogue": {
          "dialogueId": "rookguard_gateway_crystal_offer",
          "speakerName": "RookGuard Gateway Crystal",
          "pages": [
            { "text": "Welcome, adventurer. You have entered Stage 2 of the RookGuard Gateway Crystal." },
            { "text": "This chamber is a controlled echo of the world beyond. Here, you will learn the main mechanics needed to survive outside the Crystal." },
            { "text": "Your first lesson is quests. A quest gives you an objective, records your progress, and asks you to return when the work is done." },
            {
              "text": "First Steps Beyond Stone asks you to speak with Crys, the guide for this new stage of the Crystal trials. He can teach you more about this zone. Then return to me for your reward.",
              "allowBack": false,
              "taskStatus": { "title": "First Steps Beyond Stone", "description": "Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal." },
              "choices": [
                {
                  "choiceId": "accept_rookguard_first_steps_beyond_stone",
                  "label": "Accept quest",
                  "action": { "type": "accept_quest", "questId": "rookguard_first_steps_beyond_stone" }
                }
              ]
            },
            {
              "text": "Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed.",
              "allowBack": false
            }
          ]
        }
      }
    }

The canonical non-offer dialogue text is:

    active: Your current objective: {{currentObjective}}
    ready_to_turn_in: Your objectives are complete.
    completed: First Steps Beyond Stone is complete.

The interaction example contains all five canonical offer pages and exact prose. No dialogue pages belong in `NPCSnapshot` or a client registry.

## Interfaces and Dependencies

Stable server interfaces at completion:

    content.NewRegistry(...) (*content.Registry, error)
    content.NewDefaultRegistry() (*content.Registry, error)
    (*content.QuestRegistry).Get / All / ForGiver
    (*content.NPCRegistry).Get / All
    (*content.DialogueRegistry).Get / Resolve
    world.RuntimeNPC
    (*world.State).NPCCopy / NPCCopiesInZone
    interaction.Service.Interact(...)

`transport.Server` owns read-only `Content *content.Registry`. World initialization receives the registry only to create validated runtime bodies; ordinary movement uses `State.NPCs` and runtime body radii, avoiding a `world` dependency on `content`. Protocol/interaction builders accept the registry explicitly. `CharacterQuestAccepter` remains narrow and gains no unused progress/turn-in methods.

Client ownership at completion:

    GameClient
      composition, lifecycle, ordered forwarding

    RookGuardStageOneController
      complete client-only Stage 1 tutorial

    RookGuardStageTwoController
      automatic Stage 2 Crystal interaction guard only

    NPCSceneController
      rendered NPC views and spatial lookup

    NPCController
      generic taps, interaction requests, resolved dialogue rendering, choice dispatch

    QuestController
      private journal and authoritative acceptance lifecycle

Do not add Supabase NPC dependencies, a frontend content registry, state library, event bus, plugin system, generic scripting engine, ECS, localization system, or new UI framework. Use existing Pixi, `GameConnection`, `GameShell`, `ConversationModal`, Go WebSocket transport, and quest persistence.

Revision note (2026-07-21): Revised the original plan after design review to clarify tap detection, use ID `rookguard_gateway_crystal`, set range `6.0`, move NPC prose into resolved server dialogue, model placement with `RuntimeNPC`, make center terrain walkable dirt, add authoritative/predicted NPC collision, replace the proposed Crystal prose controller with a minimal automatic-trigger Stage 2 controller, and prioritize combat targeting over loot. A later review added local authorization, persistence-outcome, registry, visual-fallback, retry, and async-generation safeguards while explicitly deferring codebase-wide swept collision, reusable instance/type identity, distributed coordination, and frontend test infrastructure to follow-on ExecPlans.

Implementation note (2026-07-21 20:25Z): Completed server Milestones 1–3 and updated the living sections with the registry, runtime NPC, collision, protocol, authorization, snapshot-invariant, and test evidence. Client Milestone 4 and final validation remain.

Implementation note (2026-07-21 20:47Z): Completed the client orchestration/rendering work, final server hardening, all automated checks, source assertions, and locally executable browser validation. Left Milestone 5 open only for the authenticated Supabase-backed end-to-end manual walkthrough, which cannot run from the current unconfigured login environment.

Implementation note (2026-07-21 21:08Z): The user completed all applicable in-game manual validation and confirmed the remaining non-UI cases are represented by the implemented automated tests. Marked Milestone 5 and ExecPlan 01 complete.
