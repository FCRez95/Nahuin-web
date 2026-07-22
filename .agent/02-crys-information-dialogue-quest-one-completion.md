# Add Crys's information dialogue and complete the first RookGuard quest

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer should be able to start with only the working tree and this file; do not assume access to the design conversation that produced it.

## Purpose / Big Picture

After this work, Stage 2 contains a second authoritative runtime NPC named Crys. Crys is a humanoid construct created by the RookGuard Gateway Crystal to represent the people an adventurer will meet outside the trial. Until character art exists, the client renders Crys as a clearly labeled circle distinct from local and remote player circles. Crys temporarily stands at `(4,11)` in the existing `rookguard_zone2` Crystal chamber; moving him after the zone map expands requires changing one placement entry rather than changing content, protocol, or quest logic.

Interacting with Crys opens a server-authored information dialogue rather than the Crystal's page-by-page quest dialogue. The information dialogue shows Crys's purpose across the top and a lower two-column layout: topic buttons in rows on the left and the selected topic's information on the right. Crys explains the Gateway Crystal, simulated people and services, future hunting areas, skills, and shops/equipment. Topic selection is local presentation state and causes no additional WebSocket request.

The same interaction completes the first requirement of “First Steps Beyond Stone” when that quest is active. The player then returns to the Gateway Crystal. That authoritative interaction completes the return requirement and changes the quest to `ready_to_turn_in`. The Crystal presents a `Complete quest` action. Completing the quest durably changes its status to `completed` and records its completion time, then awards the existing 25 XP to the player's live runtime character state. The Menu moves the quest from Active Quests to Quest History. Quest progression persists immediately; the reward follows the existing runtime-character persistence behavior and becomes durable when the player uses the existing logout/save-and-leave flow.

The client never claims that a quest requirement is complete. It sends ordinary gameplay actions such as `interact_npc` and `complete_quest`. A server-side quest-flow service derives consequences from the authenticated player, runtime NPC, immutable quest definition, and in-memory journal. Unrelated NPC interactions perform only an in-memory no-op check and make no database call.

The completed behavior is visible by accepting Quest 1 from the Crystal, walking to Crys, opening and browsing his information dialogue, observing Crys become `1/1`, returning to the Crystal, turning in the quest, seeing 25 XP added to live character progression and the quest appear in Quest History, and repeating same-runtime retry cases without duplicate progress or reward. Logging out through the existing flow persists the updated character progression. This plan adds no immediate or periodic character save; a later ExecPlan will define periodic runtime-state persistence and reduce the existing loss window between live mutations and logout.

## Progress

- [x] (2026-07-22 01:11Z) Read `.agent/PLANS.MD`, both completed ExecPlans, and the current content, NPC, interaction, quest, persistence, transport, protocol, scene, controller, modal, map, and test implementations.
- [x] (2026-07-22 01:11Z) Verified the clean `quests-npc` baseline: `go test ./...`, `pnpm exec tsc --noEmit`, `pnpm run build`, map comparison, and `git diff --check` pass; Vite retains only the existing 648.11 kB chunk warning.
- [x] (2026-07-22 01:11Z) Fixed the interaction types, Crys rendering/placement, information content, server-derived progress flow, explicit turn-in, responsibility boundaries, and validation contract recorded below.
- [x] (2026-07-22 01:11Z) Authored this implementation-ready ExecPlan without changing application code.
- [x] (2026-07-22 02:20Z) Revised the migration boundary and made applying the Supabase migration an explicit user-owned manual checkpoint.
- [x] (2026-07-22 02:20Z) Corrected the reward boundary: award Quest 1's 25 XP to live runtime state on completion, persist it through the existing logout/save flow, and add no immediate or periodic character-state write.
- [ ] Milestone 1: add the two explicit NPC interaction types, validated information content, Crys runtime placement, and circle rendering.
- [ ] Milestone 2: deliver the server-authored information-dialogue protocol and responsive two-column client modal.
- [ ] Milestone 3: derive and durably persist NPC-interaction quest progress without client-supplied requirement identity.
- [ ] Milestone 4: implement explicit Crystal turn-in, durable quest completion, and exactly-once live runtime XP delivery.
- [ ] Milestone 5: complete automated, database, desktop, mobile, retry, privacy, and durability validation and update the living sections with evidence.

## Surprises & Discoveries

- Observation: The current code has no explicit NPC interaction type even though it behaves as if every NPC were a quest giver.
  Evidence: `server/internal/content/npc.go::NPCDefinition` requires `DialogueSetID`, and `server/internal/content/registry.go::validateCrossReferences` requires every NPC's dialogue set to reference a quest for which that NPC is the giver.

- Observation: Crys is deliberately allowed as a missing content target, so adding the real NPC should remove an exception rather than add another special case.
  Evidence: `Registry.validateCrossReferences` skips NPC lookup only when a `talk_to_npc` target equals `rookguard_crys`, and `registry_test.go` calls this a reserved target.

- Observation: Runtime NPC infrastructure already supplies the hard parts of adding Crys: zone-filtered snapshots, server/player/monster collision, client prediction, spatial tap lookup, range validation, and visible fallback behavior. Only default placement is hard-coded to exactly one Crystal.
  Evidence: `server/internal/world/state_npcs.go`, `server/internal/protocol/npc_messages.go`, `client/src/game-new/npcs/NPCSceneController.ts`, and `client/src/game-new/player/movement.ts` already operate on arbitrary NPC maps/slices, while `InitializeNPCs` constructs exactly one entry.

- Observation: The current information requested for Crys mentions hunting areas, shops, and other people, but the existing Stage 2 chamber contains only the Crystal and has no implemented hunting or shop systems.
  Evidence: runtime initialization creates only the Crystal, Stage 2 has no monster spawns, and no shop protocol/controller exists. Crys's canonical text must describe these as systems and simulated roles that the Crystal will reveal as the trial expands, not as currently available destinations.

- Observation: The far upper-left interior cell `(4,11)` is walkable dirt, reachable from spawn, and approximately 7.07 world units from the Crystal at `(9,6)`. The Crystal's range is 6.0.
  Evidence: both Stage 2 map copies contain walkable dirt at `(4,11)`, and `world.RookGuardGatewayCrystalPosition` is `(9,6)`. With Crys's chosen 1.0 interaction distance, a player completing the Crys interaction cannot simultaneously be in Crystal range and must deliberately move before turn-in. The location is temporary and intentionally not encoded in immutable NPC content.

- Observation: The current quest data model and tables already support requirement counts, `ready_to_turn_in`, `completed`, and `completed_at`; only mutation capabilities are missing.
  Evidence: `character.QuestProgress` and migration `20260721120000_rookguard_quest_foundation.sql` contain those fields/statuses, while `SupabaseQuestStore` exposes only `AcceptCharacterQuest` and world state exposes only whole-progress upsert.

- Observation: Marking the quest complete durably while awarding XP only in memory creates a reward-loss window if the process ends before the existing logout/save flow.
  Evidence: ordinary runtime character state is saved through `save_runtime_character_state`, combat awards XP directly to `RuntimePlayer.CharacterLevel`, and quest acceptance/progression is persisted immediately. The user explicitly accepts this existing runtime-persistence limitation for now: completion must award the 25 XP live, but this plan must not add a special immediate character write or periodic save.

- Observation: Persisted character XP can lag behind live combat and quest-reward XP until logout.
  Evidence: runtime XP mutations accumulate in `RuntimePlayer.CharacterLevel` and the existing logout/save-and-leave path writes the canonical runtime character state. Completion must add the reward to that live value rather than replace it with a potentially stale database value; the future periodic-persistence ExecPlan will define broader synchronization behavior.

- Observation: Applying a migration to the linked Supabase project is intentionally outside the implementer's authority for this plan.
  Evidence: the user will study and execute the database change manually. The implementation may author, review, and locally test the additive migration, but must not run `supabase link`, `supabase db push`, a remote SQL command, or request credentials/expanded database permission.

- Observation: `ConversationModal` is intentionally a linear page/action UI and should not be rewritten into a universal panel.
  Evidence: it owns page index, Back behavior, asynchronous choice locking, error state, and conversation generations. Crys needs stable topic selection rather than page advancement, so a separate information-dialogue modal preserves both responsibilities.

- Observation: movement currently pauses only while `GameShell.isConversationOpen()` is true.
  Evidence: `GameClient.tick` checks that method before advancing player and Stage 1 tutorial input. A separate Crys modal must participate in a generalized blocking-interaction check or keyboard movement would continue behind it.

- Observation: there is still no committed frontend unit/DOM/Pixi test harness.
  Evidence: `client/package.json` has development, build, and preview scripts only. This plan retains TypeScript/build gates and explicit browser verification rather than absorbing the separately deferred frontend-test-infrastructure project.

## Decision Log

- Decision: Define exactly two NPC interaction type values: `quest_dialogue` and `information_dialogue`.
  Rationale: The names describe the server-authored interaction presentation rather than pretending an NPC can have only one permanent lore role. The Crystal uses `quest_dialogue`; Crys uses `information_dialogue`. No shop, trainer, generic script, or capability-list abstraction is added until a real third interaction exists.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Replace `NPCDefinition.DialogueSetID` with `InteractionType` and `InteractionContentID` rather than adding several optional content-ID fields.
  Rationale: Exactly one primary interaction exists per NPC in this slice. The registry can switch on the explicit type and validate the content ID against the correct catalog without carrying mutually exclusive empty fields. A future multi-capability NPC should be designed from its concrete use case rather than anticipated here.
  Date/Author: 2026-07-22 / Codex.

- Decision: Add a validated immutable information-dialogue registry owned by the aggregate content registry.
  Rationale: Crys's wording is canonical game content and must not be duplicated in the client. The client receives semantic title, introduction, and topic data and owns only layout, accessibility, selection state, and styling.
  Date/Author: 2026-07-22 / Codex.

- Decision: Give Crys content name `Crys`, information-dialogue title `Crys, the Zone Guide`, NPC ID and visual ID `rookguard_crys`, body radius `0.35`, interaction distance `1.0`, and temporary runtime placement `rookguard_zone2` at `(4,11)`.
  Rationale: The ID already exists as Quest 1's target. The body matches players and the Crystal. The short range fits direct humanoid conversation. `(4,11)` is a reachable interior dirt cell near the chamber's grass detail, maximizes separation from the Crystal in the current room, and preserves an observable return step without modifying the map or the Crystal's existing six-unit audible range.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Render Crys with Pixi `Graphics` as an amber/gold circle with a dark outline and a visible `Crys` label; do not load `idle_character.png` or create a new art asset.
  Rationale: Crys is a humanoid construct in lore, but players are also circles until proper assets exist. Matching that abstraction avoids implying final art and satisfies the user's requested temporary representation. The explicit visual ID prevents Crys from using the magenta unsupported-visual fallback.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Keep Crys's placement in a deterministic world-owned placement list, not `NPCDefinition`.
  Rationale: Immutable content owns identity and presentation; runtime world data owns zone and coordinates. Repositioning Crys when Stage 2 expands should require one placement change and no content/protocol migration.
  Date/Author: 2026-07-22 / Codex.

- Decision: Count the Crys requirement when a valid server-authoritative `interact_npc` action starts the interaction; do not track topic clicks or modal duration.
  Rationale: The quest asks the player to speak with Crys. Range-validated interaction is the authoritative gameplay event. Topic selection is presentation and must not become client-trusted quest authority.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Offer every valid NPC interaction to a small quest-flow service, which inspects only the connected player's active in-memory journal and immutable definitions.
  Rationale: This is the reusable seam by which gameplay actions satisfy objectives. It avoids Crys-specific handler code and client-supplied requirement IDs. No database lookup or write occurs when no eligible requirement matches. A derived content index can be added later if active journals become large, without changing the event/protocol model.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Treat the first ordered incomplete requirement as the only eligible requirement for the current quest model.
  Rationale: Quest 1 must teach `Talk to Crys → Return to Crystal` and must not pre-complete the return when the player speaks to the Crystal early. If a future quest needs parallel objectives, add an explicit parallel/sequential definition rather than infer it accidentally.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: If several future active quests have an eligible first requirement matching one NPC interaction, plan progress for every match; the current default registry can produce at most one mutation.
  Rationale: One meaningful gameplay action should satisfy every active quest that genuinely requests it. This plan does not add a generalized multi-quest database batch because only one quest exists; if that situation becomes real, add an atomic batch store operation then.
  Date/Author: 2026-07-22 / Codex.

- Decision: Persist a matching requirement before sending `npc_interaction_started`; if required persistence is unavailable or fails, send a controlled interaction failure and do not open the modal.
  Rationale: A successful quest-relevant conversation must reliably mean the objective is durable. Showing Crys while silently leaving `0/1` would make retry expectations unclear. Crys remains available without quest persistence when no active eligible objective matches.
  Date/Author: 2026-07-22 / Codex.

- Decision: Use an explicit `Complete quest` choice in the Crystal's ready dialogue rather than automatically completing on return.
  Rationale: This makes `ready_to_turn_in` observable, teaches the normal quest loop, presents completion as a deliberate player action, and reuses the existing acknowledgement-gated dialogue action design.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Persist only requirement counts, quest status, and quest timestamps immediately, but award Quest 1's canonical 25 XP to live runtime character progression after durable completion succeeds.
  Rationale: Reward delivery is gameplay behavior in this ExecPlan; introducing a new immediate character-state write is persistence behavior outside it. The reward uses the immutable quest definition, calls the existing character XP progression logic in memory, and is later persisted by the existing logout/save-and-leave flow together with other runtime character changes.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Treat the authoritative in-memory `ready_to_turn_in → completed` transition as the same-runtime reward idempotence boundary.
  Rationale: The first successful completion persists the quest before atomically updating the live journal and awarding the defined reward under the world-state lock. A retry against an already-completed live journal returns canonical success with no additional XP. No `reward_applied` database marker or immediate character save is added in this plan.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Accept and document the loss window between durable quest completion and the existing logout/save operation.
  Rationale: If the process or player runtime disappears after the quest transaction commits but before live XP is applied or saved, the completed quest can reload without its reward. Eliminating or reconciling that window requires the comprehensive periodic runtime-persistence design reserved for a later ExecPlan; this plan must not quietly create a one-off persistence rule.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Author the additive Supabase migration in the repository, but leave remote application exclusively to the user.
  Rationale: The user has not granted or studied remote database permissions and will apply the migration manually. The implementer must provide a reviewable migration and local/unit evidence, stop remote database validation at a clearly recorded checkpoint, and resume connected smoke tests only after the user confirms application.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Create a separate `InformationDialogueModal` and generalize the shell's movement-blocking query to cover either interaction modal.
  Rationale: The new lower topic/detail layout is not linear conversation navigation. Separate modal ownership keeps `ConversationModal` stable, while a shared shell query prevents movement behind either blocking interaction.
  Date/Author: 2026-07-22 / Codex.

- Decision: Do not introduce frontend test infrastructure in this ExecPlan.
  Rationale: The server-authoritative state, persistence, protocol, privacy, and idempotence paths can be covered by Go tests. TypeScript/build checks and explicit desktop/mobile browser scenarios cover the new visual behavior. A reusable DOM/Pixi/controller test system remains a separate follow-on project.
  Date/Author: 2026-07-22 / Codex.

## Outcomes & Retrospective

This section is intentionally empty at plan creation because no application implementation has begun. At each milestone, record what actually shipped, deviations from the interfaces below, concise automated evidence, and remaining work. At completion, compare the observed Crys information flow, requirement progression, Crystal turn-in, quest history, live XP reward, logout persistence, retry behavior, and desktop/mobile presentation against the Purpose section.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders a Pixi.js world, gathers input, displays HTML modals, and exchanges JSON WebSocket messages. The Go server under `server/internal` owns live state and validates gameplay. Supabase migrations under `supabase/migrations` provide durable character and quest storage. The Go process uses the service-role key only for quest writes; the browser uses ordinary authenticated access and may read only its own rows.

`.agent/00-rookguard-stage2-main-chamber.md` delivered the Stage 2 chamber, durable Quest 1 acceptance, private journal, and Menu presentation. `.agent/01-gameplay-interactions-registries-refactor.md` delivered immutable quest/NPC/dialogue registries, the runtime Crystal NPC, server-resolved quest dialogue, authoritative range validation, collision, snapshot rendering, and separated client controllers. Both plans are complete and form the behavioral baseline.

`server/internal/content/registry.go` constructs the default Quest 1 and Crystal. Quest 1 already has requirements `speak_with_crys`, type `talk_to_npc`, target `rookguard_crys`, and `return_to_gateway_crystal`, type `return_to_quest_giver`, target `rookguard_gateway_crystal`. Its canonical reward is already 25 XP and is awarded to live runtime progression by this plan. The default registry currently contains no Crys definition and permits the missing target through a special case.

`server/internal/world/state_npcs.go` defines `RuntimeNPC`, owns placement/collision bodies, and initializes exactly one Crystal at `(9,6)`. The rest of world and client code already consumes arbitrary NPC collections. `server/data/maps/rookguard_zone2.json` and `client/public/maps/rookguard_zone2.json` are synchronized. `(4,11)` is walkable dirt and requires no map edit.

`server/internal/interaction/service.go` validates the runtime NPC and resolves a quest dialogue based on journal status. It currently assumes every NPC has a quest dialogue. `server/internal/protocol/npc_messages.go` similarly returns a mandatory `dialogue` field. `client/src/game-new/npcs/NPCController.ts` always converts that field into `ConversationModal` pages and supports only `accept_quest`.

`server/internal/character/quest.go` and `server/internal/world/state_quests.go` hold mutable quest progress. `server/internal/persistence/supabase_quests.go` loads quest rows and exposes acceptance only. `supabase/migrations/20260721120000_rookguard_quest_foundation.sql` already has the necessary parent/requirement tables, statuses, timestamps, ownership policies, and acceptance RPC. Never edit an already-applied migration; add a new migration for progress and completion functions.

`client/src/game-new/quests/QuestController.ts` owns the private journal and acceptance request correlation. `CharacterModal` already places `ready_to_turn_in` under Active Quests and `completed` under Quest History. No Menu rewrite is required; applying full canonical quest summaries is sufficient.

An “information dialogue” in this plan is a non-linear server-authored interaction containing a title, one introductory purpose message, and ordered selectable topics. A “quest dialogue” is the existing page-by-page interaction with optional task cards and typed asynchronous choices. A “quest-flow service” is pure domain code that maps an already-validated gameplay event to proposed quest progress; it is not an event bus, persistence adapter, UI controller, or world-state owner.

The working tree may gain unrelated user changes after this plan is created. Inspect and preserve them. Never reset, discard, or recreate unrelated files wholesale.

## Plan of Work

### Milestone 1: Add explicit interaction types, Crys content, placement, and circle rendering

Refactor `server/internal/content/npc.go` to define `NPCInteractionType` with exactly `quest_dialogue` and `information_dialogue`. Replace `NPCDefinition.DialogueSetID` with `InteractionType NPCInteractionType` and `InteractionContentID string`. Validate both values, reject unknown interaction types, and retain all existing ID/name/radius/range/visual validation.

Add `server/internal/content/information_dialogue.go`. Define immutable `InformationDialogueDefinition` with `ID`, `Title`, `Introduction`, and ordered `Topics`; define `InformationDialogueTopicDefinition` with `TopicID`, `Label`, and `Text`. Define registry methods `Get` and `All`, deterministic ID order, deep defensive copies, and construction validation. Require 1–16 topics, unique trimmed topic IDs, trimmed nonempty title/introduction/labels/text, identifiers/labels/title no longer than 128 UTF-8 bytes, and introduction/topic text no longer than 2,048 bytes. Reject placeholder syntax because information text has no interpolation in this slice.

Extend `content.Registry` and `NewRegistry` to own/access the information-dialogue registry. Cross-validation switches on each NPC's `InteractionType`: `quest_dialogue` content IDs must name dialogue sets and retain the giver/quest rules; `information_dialogue` content IDs must name information definitions and need no quest-giver link. Every quest requirement target of type `talk_to_npc` must now name a registered NPC. Remove the reserved-Crys exception.

In `NewDefaultRegistry`, retain the Crystal with type `quest_dialogue` and content ID `rookguard_gateway_crystal_dialogues`. Add Crys:

    NPCID: rookguard_crys
    Name: Crys
    BodyRadius: 0.35
    InteractionDistance: 1.0
    VisualID: rookguard_crys
    InteractionType: information_dialogue
    InteractionContentID: rookguard_crys_information

Add one information definition with this canonical content:

    title: Crys, the Zone Guide
    introduction: I am Crys, a humanoid construct shaped by the RookGuard Gateway Crystal to represent the people you will meet beyond this trial. Ask me about this simulated world and the systems an adventurer must understand.

    topic rookguard_gateway_crystal
    label: The Gateway Crystal
    text: The RookGuard Gateway Crystal creates this trial, gives you its main quests, records your readiness, and judges when you may advance. Return to the central Crystal whenever a quest asks you to report your progress.

    topic people_and_services
    label: People and services
    text: As the trial expands, the Crystal will simulate instructors, quartermasters, healers, scouts, and other people who represent roles found in the outside world. Speak with them to learn what service or lesson each one provides.

    topic hunting_areas
    label: Hunting areas
    text: This chamber is only the beginning. The Crystal will reveal controlled hunting grounds as your trials advance. Those areas will let you practice targeting, combat, survival, and collecting loot without entering the outside world.

    topic skills
    label: Skills
    text: Skills improve through relevant practice. Weapons train their fighting skills, defensive actions train defensive skills, and magic practice develops Magic. Open the Menu to review your current skill levels and experience.

    topic shops_and_equipment
    label: Shops and equipment
    text: Future simulated merchants will teach you to compare, buy, and sell equipment. You can already inspect your inventory and equipped items in the Menu; the Crystal will introduce trading when that part of the trial is ready.

Refactor `world.State.InitializeNPCs` around a deterministic world-owned default placement slice containing the Crystal at `(9,6)` and Crys at `(4,11)`, both in `rookguard_zone2`. Loop over placements, require each content definition, copy its body radius, reject duplicate placement IDs, missing zone maps, non-walkable body positions through `GameplayMap.IsWalkablePosition`, and pairwise same-zone body overlap. Replace the state's NPC map only after the complete placement set validates so partial initialization cannot leak. Preserve deterministic copies and existing collision behavior.

Extend content/world/protocol tests to prove exactly two default NPCs, exact type/content cross-references, Crys no longer being a fake target, defensive information copies, deterministic topic order, invalid information/type cases, exact placement, walkability, reachability from Stage 2 spawn, non-overlap, and zone filtering. Keep map JSON files unchanged and byte-identical.

On the client, keep `NPCSnapshot` unchanged. In `NPCSceneController`, handle visual ID `rookguard_crys` explicitly with a Pixi `Graphics` circle sized from `snapshot.bodyRadius`, amber/gold fill `0xd6a84b`, dark outline `0x4a2c12`, and a readable `Crys` label above it using the existing label style conventions. Do not use the unsupported fallback, add an asset, or load `idle_character.png`. The existing fixed tap radius stays separate from the body and interaction distances.

Acceptance: registry and world tests prove the two types and two NPCs; Stage 2 snapshots include both; Crys is a visible labeled circle and an authoritative collider at `(4,11)`; Stage 1 includes neither Stage 2 NPC; no map file or art asset changes.

### Milestone 2: Deliver typed information-dialogue interaction and its dedicated modal

Refactor `server/internal/interaction/service.go` so common validation and content resolution are separable without duplicating zone/range rules in transport. Provide a validation step that returns the registered NPC definition after checking identity, same zone, and inclusive interaction range, and a resolution step that joins the runtime NPC to its snapshot and switches on `InteractionType`. Quest dialogue retains journal-based offer/active/ready/completed resolution. Information dialogue looks up the immutable information definition and projects it without consulting or mutating the journal.

Refactor `server/internal/protocol/npc_messages.go` so `npc_interaction_started.payload` contains `interaction`, a discriminated semantic payload. The JSON shapes are:

    {
      "type": "npc_interaction_started",
      "payload": {
        "requestId": "npc-interaction-1",
        "npc": { ...existing NPCSnapshot... },
        "interaction": {
          "type": "quest_dialogue",
          "dialogue": { ...existing ResolvedDialoguePayload... }
        }
      }
    }

    {
      "type": "npc_interaction_started",
      "payload": {
        "requestId": "npc-interaction-2",
        "npc": { ...Crys NPCSnapshot... },
        "interaction": {
          "type": "information_dialogue",
          "information": {
            "informationId": "rookguard_crys_information",
            "title": "Crys, the Zone Guide",
            "introduction": "...",
            "topics": [
              { "topicId": "rookguard_gateway_crystal", "label": "The Gateway Crystal", "text": "..." }
            ]
          }
        }
      }
    }

The Go projection structure may use optional pointer fields because Go lacks a native tagged union, but validation/builders must enforce exactly one matching field. TypeScript must use a true discriminated union so an information interaction cannot be read as quest dialogue. Keep failure message names and request correlation unchanged.

Add `client/src/game-new/ui/InformationDialogueModal.ts`. It owns only DOM lifecycle and selected-topic state. Its top area displays “Speaking with”, the information title, and the introduction. Its lower area is a two-column grid: a left navigation list of row buttons and a right scrollable detail region. Select the first topic on every `show`, mark the active button with `aria-pressed` or appropriate tab semantics, move focus predictably, expose a Close button, stop scene click propagation, reset state on replacement, and remove listeners/elements on destruction. Topic selection replaces only the right title/text and sends no network message.

Add CSS matching the existing panel texture/colors. At desktop widths, use approximately one-third width for topics and two-thirds for detail. At the supported `844×390` landscape size, keep both columns with independent overflow and touch targets at least 40 CSS pixels high. At genuinely narrow non-rotated layouts, stack navigation above detail rather than clip. Respect the existing mobile landscape fallback and safe-area insets.

Mount/destroy the modal in `GameShell`, add `showInformationDialogue`, and replace `isConversationOpen` with `isBlockingInteractionOpen`, returning true when either conversation or information dialogue is open. Update the one `GameClient.tick` caller so movement and Stage 1 tutorial input pause behind either modal. Add public `ConversationModal.close()` and `GameShell.closeConversation()` methods for stale authoritative quest-action recovery in Milestone 4; closing increments the conversation generation, hides the backdrop, resets page/pending/error state, and does not run the normal `onComplete` continuation. Do not allow background scene taps through either backdrop.

Update shared types and `NPCController.applyStarted` to switch on `message.payload.interaction.type`. `quest_dialogue` keeps the current generic conversion/action path. `information_dialogue` calls the new shell method and contains no quest-specific branch, Crys string, or topic content. Preserve pending request IDs, timeouts, destruction generations, automatic Stage 2 Crystal interaction, and range feedback.

Acceptance: Crys and Crystal use the same authoritative `interact_npc` command and common zone/range checks, but open visibly different generic layouts; the client contains no Crys information prose; selecting every topic changes only the detail panel; movement pauses; TypeScript/build and server interaction/protocol tests pass.

### Milestone 3: Derive and durably record NPC-interaction requirement progress

Add `server/internal/questflow/service.go`. Move canonical progress validation and current-objective selection out of private transport/interaction helpers into this package. Define a pure planned mutation containing quest ID, requirement ID, next count, and next status. Given the player's journal and an interacted NPC ID, inspect only progress with status `active`, resolve each definition from the injected registry, reject malformed canonical progress, find the first ordered incomplete requirement, and plan `current + 1` capped at `RequiredCount` only when:

    talk_to_npc: requirement.TargetID == interacted NPC ID
    return_to_quest_giver: requirement.TargetID == interacted NPC ID and requirement.TargetID == quest.QuestGiverID

After applying the proposed count to a copy, choose `ready_to_turn_in` only when every requirement reaches its required count; otherwise retain `active`. Completed or ready quests, no quest, wrong NPC, already-complete requirements, and non-NPC future types produce no mutation. Return deterministic quest-ID order if several active quests match. Add table-driven pure tests for all cases, including strict Quest 1 ordering and invalid progress.

Replace the narrow acceptance-only transport field with a coherent `CharacterQuestStore` interface implemented by `SupabaseQuestStore`. It retains `AcceptCharacterQuest` and adds `AdvanceCharacterQuestRequirement` plus the completion method used in Milestone 4. Do not expose Supabase types to transport or put persistence calls in the pure quest-flow service.

Create additive migration `supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql`. Never edit the applied foundation migration. Add service-role-only `advance_character_quest_requirement(p_character_id uuid, p_quest_id text, p_requirement_id text, p_next_count integer, p_next_status text) returns jsonb`. The function locks the quest and named requirement rows, rejects missing rows, invalid/decreasing counts, completed quests, and statuses outside `active`/`ready_to_turn_in`; applies a monotonic count and non-regressing status in one transaction; and returns the same canonical quest JSON shape used by acceptance. Repeating the same or older already-applied target returns canonical state without resetting counts/status/timestamps. Revoke execute from `public`, `anon`, and `authenticated`; grant only `service_role`.

Implement the store call over the existing service-role HTTP client and canonical progress decoder. Validate inputs and returned IDs/counts/status. HTTP failures or malformed results must not fabricate progress. Add `httptest` coverage for request path/body/headers, canonical mapping, failure, malformed result, and idempotent-shaped result.

Add protocol message:

    {
      "type": "quest_progressed",
      "payload": {
        "requestId": "npc-interaction-2",
        "requirementId": "speak_with_crys",
        "quest": { ...full canonical QuestSummary... }
      }
    }

In `handleInteractNPC`, keep payload/auth/bound-player/runtime-NPC validation. Use the interaction service's common validation before quest planning. If no plan matches, resolve and send the interaction normally without calling the quest store. If a plan matches, require the store, persist before memory, validate the returned canonical progress, upsert it into world state, rebuild/refetch the player copy, send `quest_progressed`, then resolve and send `npc_interaction_started` from the updated journal. If store configuration or persistence fails, send `npc_interaction_failed` with stable reason `quest_progress_unavailable` or `quest_progress_failed`, do not mutate memory, and do not open the modal. Never accept quest/requirement/character identity from the interaction payload.

If the database commits but the player leaves or either WebSocket write fails, do not roll back. Database state is authoritative. A reconnect loads it; a duplicate Crys/Crystal interaction sees the already-complete requirement in memory and performs no new write. If `quest_progressed` is delivered but the following interaction response fails, retrying opens the correct interaction without advancing again.

Extend `QuestController` with `applyProgressed`, using the existing full-summary upsert and Menu-refresh callback. Forward the new message in `GameClient` before the correlated interaction response naturally arrives. Do not add a client method for completing a requirement and do not add requirement IDs to `sendInteractNPC`.

Add real-WebSocket tests for no-quest Crys information without a store, active Crys progress, Crystal-before-Crys no-op, duplicate Crys no-op, Crys-then-Crystal ready transition, wrong/out-of-range/forged interactions, persistence-before-memory/response, failure rollback, disconnect after commit, request correlation, unicast/privacy, and the guarantee that nonmatching interactions make no persistence call.

Acceptance: a valid active Quest 1 interaction with Crys durably changes only `speak_with_crys` to `1/1`; a later Crystal interaction durably changes only `return_to_gateway_crystal` and status to ready; the browser never names either requirement; unrelated information remains read-only and cheap.

### Milestone 4: Add explicit turn-in, durable quest completion, and live XP reward

Extend dialogue actions with `complete_quest`, still requiring a quest ID. Update dialogue validation/cross-validation so the offer variant contains exactly one `accept_quest` action, the ready variant contains exactly one `complete_quest` action for the same linked quest on a non-final page, and active/completed variants contain neither action. Retain deep defensive copies.

Replace the ready Crystal dialogue with two canonical pages. Page one has `allowBack: false`, text `You have completed every objective in First Steps Beyond Stone. Claim your reward when you are ready.`, the existing quest task card, and one choice `complete_rookguard_first_steps_beyond_stone` labeled `Complete quest` with action `{type: complete_quest, questId: rookguard_first_steps_beyond_stone}`. Page two has `allowBack: false` and text `First Steps Beyond Stone is complete. The Crystal grants you 25 experience.` The completed interaction text remains neutral and canonical: `First Steps Beyond Stone is complete. The Crystal has recorded your success.`

In the new migration, also add service-role-only `complete_character_quest(p_character_id uuid, p_quest_id text) returns jsonb`. Lock the character-quest row, reject a quest that is neither ready nor already completed, verify every canonical requirement is complete, and, if ready, atomically set status `completed` and `completed_at = now()`. If already completed, preserve counts and timestamps and return canonical state. Return the same canonical quest JSON shape used by acceptance and advancement. Do not lock or update `characters`, do not accept a reward argument, and do not return reward or character progression fields. Revoke browser execution and grant only `service_role`.

Implement `CompleteCharacterQuest` on the store so it returns `character.QuestProgress`, using the existing canonical decoder and defensive validation rather than a completion-specific reward result. Add store tests for first completion, already-completed retry, service-role headers, HTTP/malformed failures, and canonical result validation.

Add `world.State.ApplyPlayerQuestCompletion(playerID, progress, experienceReward, awardRuntimeReward)` under one lock. Validate/find the player, replace the canonical quest progress, and, only when `awardRuntimeReward` is true, call the existing `character.AwardCharacterXP` on the current live `RuntimePlayer.CharacterLevel`. Return a deep player copy and whether a character level was gained. Never read or replace live level/current XP from a persisted character row. Add tests for the first 25 XP award, duplicate/no-reward application, a 75/100 + 25 level-up boundary, nested quest copy isolation, and an absent player after the durable quest commit. This method mutates runtime state only; it performs no persistence.

Add protocol commands/responses:

    complete_quest: {
      requestId,
      questId,
      npcId
    }

    quest_completed: {
      requestId,
      quest,
      rewardExperience
    }

    quest_complete_failed: {
      requestId,
      questId,
      reason
    }

Implement `handleCompleteQuest` with the same identity/giver/NPC validation discipline as acceptance. A first completion requires authenticated bound player, canonical ready progress with every requirement complete, the real giver runtime NPC, same zone, and inclusive current range. Resolve the reward amount from the immutable quest definition. Call quest persistence before memory/acknowledgement, without passing or persisting the reward. Validate that the returned progress is completed with a timestamp and canonical counts, then call `ApplyPlayerQuestCompletion` once with the canonical reward and `awardRuntimeReward = true`. Unicast `quest_completed` with the live reward delta, send the existing full `character_level_up` message if the runtime reward crosses a level, and send `character_refresh_required` so open Menu/magic views refresh from runtime state. An already-completed same-runtime retry still validates payload, quest, registered/runtime NPC, and giver binding, skips current zone/range and persistence when live state is already canonical, returns success with `rewardExperience = 0`, and never reapplies XP.

Extend the TypeScript action union and `GameConnection.sendCompleteQuest`. Generalize `QuestController`'s pending operation to distinguish acceptance and completion while retaining request IDs, timeouts, generation guards, journal upsert, callbacks, late authoritative updates, and teardown settlement. Add `complete(questId,npcId)` and `applyCompleted`/`applyCompleteFailed`. `NPCController` switches typed dialogue actions: acceptance delegates to `QuestController.accept`; completion delegates to `QuestController.complete`. Only a successful authoritative response lets `ConversationModal` advance to the reward page.

Prevent stale actions after a late authoritative acceptance/completion. `QuestController` must report a late authoritative change through a narrow callback. If the currently displayed quest dialogue still contains an action made invalid by the new quest state, `NPCController` must invalidate/close it and re-interact with the same NPC to fetch canonical server dialogue when connected; if refresh cannot be sent, close it and show a status instead of retaining a stale button. Normal correlated success continues through the awaited choice and must not be replaced mid-advance. Preserve conversation-generation safety.

Add transport tests for active/not-ready rejection before persistence, wrong giver/NPC/zone/range, exact range, persist-before-live-mutation/ack, canonical result validation, first runtime reward, level-up message, already-completed same-runtime retry, forged character fields, persistence failure rollback, committed-but-player-left loss-window behavior, lost acknowledgement after live application, no duplicate runtime XP, unicast/privacy, and completed journal projection after reconnect. Assert the persisted character endpoint/row is never written by completion; separately assert that the existing logout/save path receives the updated live progression.

Acceptance: the player can turn in only at the real Crystal after both requirements; the quest moves to history with a durable completion timestamp; 25 XP is awarded once to live character progression and is saved by the existing logout flow; completion performs no immediate character persistence; repeated/forged/lost-acknowledgement requests in the surviving runtime cannot duplicate the reward or expose another player's state.

### Milestone 5: Verify the complete flow and record evidence

Run every automated and manual check below. Update `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` with timestamps, observed results, deviations, and concise transcripts. Do not mark complete merely because compilation passes.

Use source assertions to prove Crys prose exists only in server content/tests, the client never sends requirement IDs/counts/status, `NPCController` contains no `rookguard_crys` or Crys topic branches, and the two interaction types are the only allowed values. Inspect the built client and browser network traffic in addition to `rg`; string checks support but do not replace behavioral proof.

## Concrete Steps

All commands assume repository root `/Users/fabiorezende/Documents/gihub/Nahuin-web`. Before implementation and at every stopping point:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short --branch
    git diff --check

The research baseline is a clean `quests-npc` branch at `db8bde0`. Preserve later user changes.

Implement and verify Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/npc.go internal/content/information_dialogue.go internal/content/registry.go internal/content/*_test.go internal/world/state_npcs.go internal/world/state_npcs_test.go
    go test ./internal/content ./internal/world ./internal/protocol
    cd ..
    cmp -s client/public/maps/rookguard_zone2.json server/data/maps/rookguard_zone2.json
    cd client
    pnpm exec tsc --noEmit

Adjust the formatting file list if implementation consolidates test files, but do not create placeholders merely to match this command.

Implement and verify Milestone 2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/interaction/service.go internal/interaction/service_test.go internal/protocol/npc_messages.go internal/protocol/*_test.go internal/transport/websocket_handlers.go internal/transport/websocket_npcs_test.go
    go test ./internal/content ./internal/interaction ./internal/protocol ./internal/transport
    cd ../client
    pnpm exec tsc --noEmit
    pnpm run build

Implement and verify Milestone 3:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/questflow/service.go internal/questflow/service_test.go internal/persistence/supabase_quests.go internal/persistence/supabase_quests_test.go internal/protocol/quest_messages.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_npcs_test.go internal/world/state_quests.go
    go test ./internal/questflow ./internal/persistence ./internal/protocol ./internal/interaction ./internal/transport ./internal/world

Implement and verify Milestone 4:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/dialogue.go internal/content/registry.go internal/content/*_test.go internal/persistence/supabase_quests.go internal/persistence/supabase_quests_test.go internal/protocol/quest_messages.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_quests_test.go internal/world/state_quests.go internal/world/state_quests_test.go
    go test ./internal/content ./internal/character ./internal/questflow ./internal/persistence ./internal/protocol ./internal/interaction ./internal/transport ./internal/world
    cd ../client
    pnpm exec tsc --noEmit
    pnpm run build

Do not apply the migration from this plan's implementation session. After authoring it, provide the exact path, diff, and checksum for the user's review:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff -- supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql
    shasum -a 256 supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql

The user owns linking/selecting the development project and applying the SQL manually. The implementer must not run `supabase login`, `supabase link`, `supabase db push`, or remote SQL, and must not ask for Supabase credentials or expanded permission. Record in `Progress` that remote database and in-game persistence validation are waiting for user confirmation, while continuing every local/unit check that does not require the migration. After the user confirms successful application, run the connected smoke scenarios below only through an already-configured development runtime or with separate explicit authorization; otherwise give the user the exact smoke procedure and record the results they report. Never reapply the migration as part of validation.

Run final repository gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...
    cd ../client
    pnpm exec tsc --noEmit
    pnpm run build
    cd ..
    cmp -s client/public/maps/rookguard_zone2.json server/data/maps/rookguard_zone2.json
    git diff --check
    if rg -n "Crys, the Zone Guide|people_and_services|This chamber is only the beginning" client/src
    then
      echo "unexpected canonical Crys prose in client" >&2
      exit 1
    fi
    if rg -n "requirementId|nextCount|ready_to_turn_in" client/src/game-new/network/GameConnection.ts
    then
      echo "client is attempting to author quest progress" >&2
      exit 1
    fi
    git status --short

The negative assertions must exit zero. The production build may retain the existing large-chunk warning; record any new warning as a discovery.

Start the server with the existing character and quest environment described by `docs/development.md`; no new secret is introduced. `SUPABASE_SERVICE_ROLE_KEY` remains server-only and must never enter a `VITE_` variable or client configuration. Start the client with `pnpm run dev` and use the existing authenticated development character flow.

## Validation and Acceptance

Automated content/world acceptance must prove:

- Exactly `quest_dialogue` and `information_dialogue` are accepted interaction types; empty/unknown values fail.
- The default aggregate contains one quest, two NPCs, one quest dialogue set/four variants, and one five-topic Crys information definition.
- Every nested topic/dialogue/action/requirement lookup is a defensive copy and deterministic.
- The Crystal is a quest-dialogue NPC; Crys is an information-dialogue NPC; wrong content-type references fail construction.
- Every `talk_to_npc` target, including Crys, must exist; the old reserved exception is gone.
- Runtime placement creates the Crystal at `(9,6)` and Crys at `(4,11)`, validates map/body fit and non-overlap, and is deterministic.
- The unchanged map copies remain byte-identical and `(4,11)` is reachable from Stage 2 spawn.
- Stage 2 snapshots include both NPCs; Stage 1 excludes them; missing content fails loudly.
- Crys collision works automatically for players, monsters, forced movement, and prediction through the existing generic paths.

Automated interaction/quest acceptance must prove:

- Crystal responses carry only `quest_dialogue`; Crys responses carry only `information_dialogue`; malformed mixed payloads cannot be built.
- Both types share bound-player, same-zone, and inclusive-range validation.
- Crys works as read-only information before quest acceptance and makes no persistence call.
- With active Quest 1 at `0/0`, valid Crys interaction plans/persists exactly `speak_with_crys = 1` and leaves return/status active.
- Crystal interaction before Crys produces no progress. After Crys, it persists return `1` and ready status.
- Duplicate interactions, wrong NPC, wrong zone, out-of-range, completed/ready status, and unrelated quests produce no incorrect write.
- Matching progress persists before live state and responses; failure leaves live state unchanged and prevents a misleading modal.
- The client never supplies character, quest, requirement, count, or status fields in `interact_npc` beyond existing request/NPC identity.
- Quest progress and interaction responses are unicast and leak no other player's journal.

Automated completion acceptance must prove:

- `complete_quest` is accepted only from the ready dialogue and references the linked quest.
- Active/incomplete quests, forged NPCs/givers, wrong zone/range, missing authentication, invalid progress, and malformed persistence results fail before live mutation.
- The database operation marks completed and sets completion time while touching only quest progression tables; it never updates the `characters` row.
- An already-completed retry preserves timestamps/counts and reports canonical success without another transition.
- The first successful ready-to-completed transition adds the definition's 25 XP to live runtime progression through `character.AwardCharacterXP`; a same-runtime retry adds zero.
- Go's existing character threshold remains authoritative; at level 1 with 75 XP, the live reward produces level 2 with 0 current XP and the existing level-up notification.
- The persisted character row remains unchanged immediately after completion because completion performs no character-state write.
- A lost acknowledgement after live application preserves one live reward and retry does not duplicate it. A database commit followed by process/player-runtime loss before award/save remains completed but may lose the reward, which is the explicitly deferred persistence limitation.
- The completion response, character refresh, Menu partition, privacy, and late-authoritative stale-action recovery work.
- The existing logout/save-and-leave path receives the reward-updated runtime character state and makes the XP durable without any new save path in this plan.

Database authorization smoke acceptance uses a disposable development character after the user has manually applied the migration. Through an already-configured development runtime—or manually by the user if remote access has not been authorized—accept Quest 1, advance Crys, repeat Crys, advance Crystal, complete, and repeat completion. Verify:

    status after Crys: active
    speak_with_crys: 1
    return_to_gateway_crystal: 0
    status after Crystal: ready_to_turn_in
    both requirements: 1
    status after completion: completed
    completed_at: non-null and unchanged by retry
    persisted character level/current XP immediately after completion: unchanged
    live character XP delta after first completion: exactly 25
    live character XP delta after same-runtime repeated completion: exactly 0
    persisted character level/current XP after existing logout/save: includes the live reward

After the user confirms manual migration application, attempt both new RPCs with anon and authenticated browser credentials and expect permission denied. Direct authenticated table INSERT/UPDATE/DELETE remains denied; own-row SELECT remains allowed by RLS; another account sees no rows. The implementer records the user's application confirmation and the smoke-test evidence, not database credentials or permission changes.

Manual desktop acceptance at approximately `1280×800`:

1. Enter Stage 2 and confirm the existing Crystal and automatic offer are unchanged. Confirm Crys appears at the upper-left interior corner as an amber/gold circle labeled `Crys`, not as a player-colored or magenta fallback circle.
2. Confirm Crys occupies a real body at `(4,11)`: predicted and authoritative movement stop at the body without making the underlying dirt unwalkable. Confirm tapping empty space near Crys does not interact.
3. Before accepting Quest 1, walk within one unit and interact. Confirm the information modal opens, no quest appears/changes, and no persistence request occurs.
4. Inspect the modal: main purpose spans the top; five topic rows appear left; the first is selected; the right side shows its text. Select every topic and confirm only the right content changes, focus/active state is clear, content scrolls, and no extra WebSocket message is sent.
5. Accept Quest 1 from the Crystal. Confirm the journal begins `0/1` Crys and `0/1` Crystal and XP is unchanged.
6. Interact with the Crystal before Crys and confirm it reminds the player to speak with Crys without progressing return.
7. Walk to Crys and interact. Confirm the server sends `quest_progressed` before the information interaction, Menu shows Crys `1/1` and Crystal `0/1`, status remains active, and Crys's information modal still behaves identically.
8. Interact with Crys again and confirm no additional count/write. At the Crys interaction position, confirm the Crystal remains out of range; move back toward it before interacting.
9. Interact with the Crystal and confirm the return becomes `1/1`, status becomes ready, and the ready dialogue shows only `Complete quest`; no XP has yet been awarded.
10. Select `Complete quest`. Confirm the UI waits for authoritative success, advances to the 25 XP reward page, moves the quest to Quest History, refreshes Menu/HUD from live runtime state, removes it from Active Quests, and adds exactly 25 XP. If 25 XP crosses a level boundary, confirm the existing level-up presentation.
11. Reopen the Crystal and confirm completed dialogue has no turn-in action. Reopen Crys and confirm information remains available and causes no quest mutation.
12. Exercise persistence unavailable/failure before Crys progress and before completion. Confirm the matching interaction/action reports a retryable error, opens no misleading success state, changes neither journal nor XP, and succeeds after restoration.
13. Exercise a lost acknowledgement without terminating the server/player runtime. Confirm late authoritative progress/completion updates the journal, stale Accept/Complete buttons do not remain, the live 25 XP exists exactly once, and a retry adds no further XP.
14. Before logout, confirm the durable character row has not been updated by completion. Then use the existing save-and-leave/logout flow, reconnect/sign back in, and confirm both requirement counts, completed history, completion timestamp, and the reward-updated character progression are durable. Record, without treating it as a failure of this plan, that terminating the process/runtime before this save can leave the durable completed quest without the live reward; periodic persistence/reconciliation is deferred.
15. With two Stage 2 characters, confirm Crys/Crystal remain shared visible colliders while quest updates and completion messages stay private. Forge `characterId`, requirement/count/status fields, the old Crystal ID, Crys as giver, and unknown NPCs; confirm no unauthorized mutation.

Repeat the rendering, topic selection, progress, turn-in, and completed-history flow at supported `844×390` landscape and `390×844` portrait/fallback dimensions. Confirm two-column information layout remains usable in landscape, fallback rotation is aligned, stacked narrow behavior does not clip, both modal types block movement, touch targets are usable, and closing returns input to the game.

## Idempotence and Recovery

Content and placement initialization are deterministic. Default registries fail before the server accepts players when a type/content/target/placement is invalid. Runtime placement builds a temporary map and swaps it only after complete validation, so partial Crys initialization cannot create an invisible collider. Repositioning Crys later means changing only the world placement entry and its placement tests.

Information interaction without a matching active requirement is read-only and freely retryable. Topic selection is entirely local and resets to the first topic when reopened. Snapshot replacement recreates one view per NPC ID and never duplicates Crys.

Requirement advancement is monotonic and idempotent. The client cannot name a requirement. The quest-flow service plans from the first incomplete authoritative requirement, and the service-role RPC rejects decreasing state. Repeating Crys or Crystal after their requirement is complete makes no write. If the database commits and a response is lost, reconnect loads the committed count; retry opens the correct presentation without incrementing again.

Quest completion uses one quest-progression database transaction. The first ready-to-completed transition sets `completed_at`; an already-completed retry returns canonical state without changing counts or timestamps. The completion RPC never updates the `characters` table. After that transaction succeeds, update the live journal and apply the canonical reward together under the world-state lock. Only the in-memory ready-to-completed path passes `awardRuntimeReward = true`; an already-completed same-runtime retry passes/applies no reward.

If the acknowledgement is lost after the world mutation, the surviving runtime still contains the reward and a retry does not duplicate it. If the player/runtime disappears after the quest commit but before live application, or the process ends after live application but before the existing logout/save, do not invent a compensating character write: reconnect loads the durable completed quest and the reward may be absent. This is a known consequence of the currently defined runtime persistence boundary, not a reason to omit the live reward. The later periodic-persistence ExecPlan must define how to narrow and, if desired, reconcile that window.

On a normal save-and-leave/logout, the existing `save_runtime_character_state` path persists the reward-updated `RuntimePlayer.CharacterLevel` with all other runtime data. Reuse and verify that behavior; do not create a reward-specific save call, timer, autosave, or database marker in this plan.

If implementation stops between milestones, update every living section and keep completed milestones passing. Do not edit an applied migration, apply the new migration on the user's behalf, or manually rerun it. Use disposable development characters for smoke tests after the user confirms application, and delete them through normal account/character cleanup so cascade removes quest rows. Never use destructive Git recovery; reverse only plan-owned hunks after inspecting the diff.

## Artifacts and Notes

The finished player flow is:

    accept at Crystal
      active: Crys 0/1, Crystal 0/1

    interact with Crys at (4,11)
      durable quest_progressed: Crys 1/1
      information_dialogue opens

    return and interact with Crystal at (9,6)
      durable quest_progressed: Crystal 1/1
      status: ready_to_turn_in
      quest_dialogue offers Complete quest

    choose Complete quest
      one quest transaction: status completed + completed_at
      live runtime mutation: +25 XP via existing character progression logic
      quest_completed acknowledgement
      reward page, Quest History, character refresh/level-up when applicable

    use existing save-and-leave/logout
      reward-updated runtime character progression becomes durable

Crys's position is intentionally temporary. Do not change either Stage 2 map JSON file in this plan. The final map expansion can move the placement and redesign paths without touching Crys's identity, information content, quest target, or protocols.

The client sends no requirement mutation message. The only relevant client commands remain:

    {"type":"interact_npc","payload":{"requestId":"npc-interaction-2","npcId":"rookguard_crys"}}

    {"type":"complete_quest","payload":{"requestId":"quest-complete-1","questId":"rookguard_first_steps_beyond_stone","npcId":"rookguard_gateway_crystal"}}

The second command is a deliberate turn-in action, not a claim that requirements are complete. The server revalidates ready status, giver identity, runtime presence, zone, range, canonical counts, and persistence result.

## Interfaces and Dependencies

No new third-party library, art asset, map, service, environment variable, state framework, event bus, ECS, or scripting engine is required. Use existing Go standard library, `github.com/coder/websocket`, Supabase REST conventions, browser WebSocket/DOM APIs, Pixi.js `Graphics`/`Text`, and existing CSS textures.

Stable server content interfaces at completion include:

    type NPCInteractionType string

    const (
        NPCInteractionTypeQuestDialogue       NPCInteractionType = "quest_dialogue"
        NPCInteractionTypeInformationDialogue NPCInteractionType = "information_dialogue"
    )

    type NPCDefinition struct {
        NPCID               string
        Name                string
        BodyRadius          float64
        InteractionDistance float64
        VisualID            string
        InteractionType     NPCInteractionType
        InteractionContentID string
    }

    type InformationDialogueTopicDefinition struct {
        TopicID string
        Label   string
        Text    string
    }

    type InformationDialogueDefinition struct {
        ID           string
        Title        string
        Introduction string
        Topics       []InformationDialogueTopicDefinition
    }

    (*InformationDialogueRegistry).Get / All
    (*Registry).InformationDialogues

Stable quest-flow/persistence interfaces at completion must include:

    type NPCInteractionMutation struct {
        QuestID      string
        RequirementID string
        NextCount    int
        NextStatus   character.QuestStatus
    }

    questflow.Service.PlanNPCInteraction(journal, npcID)
    questflow.Service.ValidateProgress(definition, progress)
    questflow.Service.CurrentObjective(definition, progress)

    type CharacterQuestStore interface {
        AcceptCharacterQuest(context.Context, string, string) (character.QuestProgress, error)
        AdvanceCharacterQuestRequirement(context.Context, string, string, string, int, character.QuestStatus) (character.QuestProgress, error)
        CompleteCharacterQuest(context.Context, string, string) (character.QuestProgress, error)
    }

    world.State.ApplyPlayerQuestCompletion(
        playerID string,
        progress character.QuestProgress,
        experienceReward int,
        awardRuntimeReward bool,
    ) (world.RuntimePlayer, bool, error)

Define `CharacterQuestStore` in `server/internal/transport/server.go`, matching the repository's existing loader/saver capability interfaces. Reuse `character.QuestProgress` for persistence completion; do not add a persistence result containing character progression because the completion RPC never writes it. Add the world-owned runtime application method described in Milestone 4 so quest journal replacement and the optional live reward occur under one state lock.

Stable client ownership at completion is:

    GameClient
      message/tap forwarding and lifecycle only

    NPCSceneController
      Crystal sprite, Crys circle/label, fallback visuals, spatial lookup

    NPCController
      interaction correlation, discriminated presentation dispatch,
      typed accept/complete action dispatch, stale dialogue invalidation

    QuestController
      private journal, accept/complete requests, progress/completion responses,
      timeouts, late authoritative changes, Menu refresh callback

    ConversationModal
      linear quest-dialogue pages and asynchronous actions

    InformationDialogueModal
      information header, topic selection, detail rendering, close/lifecycle

    GameShell
      owns both modals and reports whether a blocking interaction is open

Keep NPC placement/body in `world`, immutable text/interaction type in `content`, requirement rules in `questflow`, durability in `persistence`, live copies in `world.State`, orchestration/security in `transport`, semantic JSON in `protocol`, and presentation state in client controllers/modals. That separation is the primary architectural acceptance criterion of this plan.

Plan revision note (2026-07-22 01:11Z): Initial research-only ExecPlan created after the two completed plans and current implementation were reviewed and the user finalized `quest_dialogue`/`information_dialogue`, circle rendering, server-derived interaction progress, and temporary existing-chamber placement. No application code was changed.

Plan revision note (2026-07-22 02:20Z): Made remote Supabase migration application a user-owned manual checkpoint; this plan authors and tests the migration locally but never applies it or requests database access. No application code was changed.

Plan revision note (2026-07-22 02:20Z): Corrected the reward interpretation after user clarification. Quest completion awards the canonical 25 XP immediately to live runtime character progression, while the completion RPC persists only quest progression. The existing logout/save-and-leave path later persists the updated runtime XP; immediate/periodic character persistence and reconciliation of the pre-logout loss window remain for a future ExecPlan. No application code was changed.
