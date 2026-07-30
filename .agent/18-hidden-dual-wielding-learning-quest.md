# Add the hidden Dual Wielding learning quest and its prerequisite coin quest

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. This plan builds on the completed Dual Wielding combat work recorded in `.agent/17-dual-wielding-combat.md`, but it restates the acquisition behavior and all repository context needed to implement and verify the feature without relying on memory of that earlier plan.


## Purpose / Big Picture

After this work, a player can acquire Dual Wielding through production gameplay instead of a development-only database grant. The player first speaks to the Dual Wielding Instructor's Brother in the isolated north-west hut, accepts a normal quest, speaks with Crys, returns to the brother, and receives one mysterious `Dual Coin`. The coin is a real ingredient item named “Dual Coin” with the exact description `Mysterious coin`.

The Dual Wielding Instructor stands immediately to the right of Crys in the village center. Talking to this instructor without the Dual Coin produces one short refusal page and reveals no quest title, description, objectives, or acceptance action. Talking while the coin is in inventory reveals the hidden “Dual Wielding Initiation” quest. Accepting that quest consumes exactly one Dual Coin atomically. The player then speaks with the existing Melee Weapons Instructor, returns to the Dual Wielding Instructor, completes the lesson, receives 25 character experience, and learns `dual_wielding`.

The server remains authoritative at both presentation and mutation boundaries. Hiding the offer in dialogue is not sufficient because a client can construct an `accept_quest` request directly. The world-state acceptance transaction must independently require and consume the coin before appending quest progress. Repeated acceptance or completion requests must remain idempotent and must never consume or award an item twice.

The feature also introduces reusable content-registry support for inventory-gated quest offers and item rewards on quest completion. The first version deliberately supports gated quests only in dedicated one-quest dialogue groups. This restriction prevents hidden quest detail pages from leaking through the current shared multi-lesson offer payload and keeps this feature focused. A later content-quality plan may rename NPCs, rewrite dialogue, change objectives, or generalize mixed visible/hidden lesson groups without changing the secure inventory gate.


## Progress

- [x] (2026-07-30 02:50Z) Read `.agent/PLANS.MD` and traced quest definitions, dialogue groups, interaction resolution, acceptance and completion handlers, locked world mutations, inventory helpers, protocol summaries, client quest presentation, persistence validation, NPC placement, map geometry, visuals, and existing tests.
- [x] (2026-07-30 02:50Z) Resolved the provisional content contract: simple role names and dialogue, the brother at `(2,47)`, the instructor at `(31,31)`, an ingredient `dual_coin` with description `Mysterious coin`, a Crys-and-return prerequisite quest, a Melee-Instructor-and-return hidden lesson, coin consumption on acceptance, and 25 experience for each quest.
- [x] (2026-07-30 02:50Z) Recorded the creation-time baseline: all Go packages pass, all 34 client test files and 135 tests pass, TypeScript emits no diagnostics, the production client build succeeds with only the existing large-chunk advisory, and, before the plan commit, the only working-tree entries were the user-authored untracked `dual_coin.png` and unrelated `lifebloom_herb.png`.
- [x] (2026-07-30 02:57Z) Created and reviewed this self-contained ExecPlan against `.agent/PLANS.MD`, including the planning-time Dual Coin asset hash and exact implementation/acceptance commands.
- [x] (2026-07-30 03:13Z) Reconciled external review findings: commit `186080e` already tracks this plan and both item images; gated quests now require total and unique quest-to-set-to-group startup validation; unavailable dialogue has a strict inert shape; completion grants use explicit reward deltas; the complete registry is mandatory at completion; and persistence acceptance requires mocked save-and-reload round trips.
- [x] (2026-07-30 03:55Z) Milestone 1: added detached and validated reveal-item requirements, total gated quest-to-set-to-group validation, strict inert unavailable dialogue validation, shared inventory-only eligibility, item-ID-based candidate consumption, hidden refusal/reveal resolution, and replay-safe authoritative acceptance.
- [x] (2026-07-30 03:55Z) Milestone 2: added mandatory-registry canonical completion, atomic item reward quantities, instance-free grant deltas, journal and completion protocol projection, non-null replay arrays, item-aware Quest tab reward copy, and completion status formatting.
- [x] (2026-07-30 03:55Z) Milestone 3: installed the exact Dual Coin, Brother's Errand, hidden Dual Wielding Initiation, both NPCs and dialogues, placements `(2,47)` and `(31,31)`, and the provisional instructor/brother procedural visuals. Focused content, world, interaction, protocol, character, questflow, and client tests pass; the coin asset hash remains unchanged.
- [x] (2026-07-30 04:07Z) Milestone 4: proved the complete brother-quest-to-hidden-lesson flow, serialized refusal secrecy, offer/accept race rejection, eligible direct acceptance, real stack-ID consumption, completion deltas, replays, and two stateful mocked Supabase save/reload checkpoints.
- [x] (2026-07-30 04:07Z) Updated `README.md`, `docs/architecture.md`, and `docs/development.md`; completed the full Go vet/test/race and client test/type/build matrix, map and asset checks, and this retrospective.


## Surprises & Discoveries

- Observation: the interaction service receives a complete `world.RuntimePlayer`, but quest dialogue resolution currently receives only `player.Quests`.
  Evidence: `server/internal/interaction/service.go::Resolve` calls `resolveQuestDialogue(npcDefinition, player.Quests)`, so inventory is unavailable exactly where an unaccepted offer is selected.

- Observation: hiding only the dialogue would be bypassable.
  Evidence: `server/internal/transport/websocket_handlers.go::handleAcceptQuest` independently accepts `{requestId, questId, npcId}` and currently validates quest existence, giver identity, player/NPC presence, zone, and range before calling `AcceptPlayerQuest`; it does not prove that the offer dialogue was sent or that an inventory prerequisite is satisfied.

- Observation: authoritative acceptance already runs under the world lock and builds a candidate inventory before committing acceptance-item grants.
  Evidence: `server/internal/world/state_quests.go::AcceptPlayerQuest` holds `s.mu`, returns an existing quest before applying new-acceptance rules, builds a detached inventory, calls `character.AddInventoryQuantities`, and only then assigns inventory and appends progress. Coin validation and consumption can join this transaction without a new persistence or concurrency subsystem.

- Observation: inventory stack identity cannot be assumed to equal item ID.
  Evidence: newly authored grants use the item ID as `InstanceID`, while `SupabaseCharacterStore` reconstructs saved inventory with the database row ID as `InstanceID`. Coin consumption must locate the stack by `ItemID` and remove from its actual instance ID, or use a new item-ID-based helper; it must not call `TakeInventoryItemQuantity` with `"dual_coin"` blindly.

- Observation: the current multi-lesson offer dialogue includes one detail page per lesson in a single server payload.
  Evidence: `server/internal/content/instructor_content.go::instructorMultiLessonOffer` builds selection, detail pages, and confirmation together. `interaction.resolveQuestDialogue` filters completed choices without removing detail pages. Removing only a hidden lesson's visible choice would still expose its title, description, objectives, and quest ID to a client inspecting the payload.

- Observation: quest completion has no item-reward domain field or wire representation.
  Evidence: `content.QuestDefinition` contains `AcceptanceItemIDs`, `RewardExperience`, and `RewardLearnedSkill`; `world.CompletePlayerQuest` applies XP and skill learning; `protocol.QuestRewardSummary` contains only experience; and `QuestCompletedPayload` contains XP and an optional learned skill.

- Observation: inventory and quest progress already share the versioned whole-character persistence snapshot.
  Evidence: `server/internal/persistence/supabase_characters.go` saves both `Inventory` and `Quests`, and `character_inventory.item_id` is constrained only to be nonblank. Adding a registered ingredient and mutating inventory during completion requires no database schema migration.

- Observation: Dual Wielding is already a valid learned-skill reward and survives persistence.
  Evidence: `content.SkillIDDualWielding`, `character.LearnSkill`, runtime validation, save projection, the migration `20260730001000_dual_wielding_skill.sql`, and its pgTAP test are already present.

- Observation: both requested placements are already authored as walkable dirt with clearance.
  Evidence: the Stage 2 map test identifies `(2,47)` as the isolated hut center with its door at `(2,45)`. Crys is at `(30,31)` and `(31,31)` is adjacent walkable dirt. The two radius-0.35 NPCs are one world unit apart, greater than their combined 0.70 body radius, and no monster lair occupies the village.

- Observation: the user-authored coin art already follows the client item-asset convention.
  Evidence: `client/public/assets/items/dual_coin.png` exists and `client/src/game-new/ui/itemDetails.ts::itemImageUrl` maps item ID `dual_coin` to that exact path. The file was untracked at plan creation, then commit `186080e` added it together with this plan. It is now tracked at SHA-256 `0f4d47dc2ce142dd086f9647cebaf2de579583d31be2968927b84ff2d857234b` and must be preserved byte-for-byte.

- Observation: the current dialogue graph enforces only part of the ownership relationship needed for a reusable gated quest.
  Evidence: `DialogueRegistry` rejects one dialogue set appearing in two groups, aggregate registry validation proves every set references a real quest, and group validation proves grouped quests belong to the group's giver. No current inverse index proves that every reveal-gated quest is referenced by exactly one set or that its set belongs to any group. Gated-quest startup validation must begin from the gated quest, not only from groups that happen to reference it.

- Observation: an existing inventory stack makes `InventoryItemSummary` ambiguous as a completion-reward payload.
  Evidence: `character.AddInventoryQuantities` merges by `ItemID`, preserves the destination stack's `InstanceID`, and changes its quantity to the new total. Reporting a reward delta through `InventoryItemSummary` would either expose the total instead of the grant or construct a value that looks like a stack snapshot but contains only the delta. Completion therefore needs an item-ID-and-quantity reward delta without inventory identity.

- Observation: the current persistence fixtures separately prove save projection and registered-item loading, not a mutation round trip.
  Evidence: `TestSaveRuntimePlayerPostsDurableRuntimeState` inspects the outgoing save RPC body, while `TestLoadRuntimePlayerLoadsRegisteredInventoryItems` serves fixed REST rows. Neither test saves a quest-produced item, reloads that saved state, continues gameplay, saves again, and reloads the final state.

- Observation: the transport suite uses local `httptest` listeners and cannot run inside the restricted filesystem/network sandbox.
  Evidence: the first focused transport run panicked with `listen tcp6 [::1]:0: bind: operation not permitted`; rerunning the same package outside the sandbox passed.

- Observation: the existing generic persistence schema and loader preserve the new acquisition flow without SQL changes, including replacement of authored inventory instance identity with a database row ID.
  Evidence: `TestDualWieldingAcquisitionSurvivesTwoSaveAndReloadCheckpoints` reloads the earned coin as instance `database-row-dual_coin`, consumes it through hidden acceptance, then reloads both completed quests, 50 total reward XP, learned Dual Wielding, and no coin.


## Decision Log

- Decision: add quest-level reveal-item requirements rather than an NPC-level or dialogue-only condition.
  Rationale: eligibility is a property of accepting a particular quest and must be available inside the authoritative acceptance transaction. Storing it only on dialogue content would require reverse lookup and could drift from mutation authorization.
  Date/Author: 2026-07-30 / Codex.

- Decision: model each reveal requirement with item ID, positive quantity, and `ConsumeOnAcceptance`.
  Rationale: the current quest uses one consumable key item, but a reusable definition should support a required set, stacked quantities, and future proof-only items without another schema redesign.
  Date/Author: 2026-07-30 / Codex.

- Decision: require reveal items in inventory only, not in equipment.
  Rationale: the user explicitly described holding the required set in inventory. Dual Coin is an ingredient and cannot be equipped, and preserving this boundary avoids surprising future behavior for equipment prerequisites.
  Date/Author: 2026-07-30 / user and Codex.

- Decision: consume exactly one Dual Coin when a new Dual Wielding lesson is accepted.
  Rationale: the coin functions as a quest key, should not clutter inventory after unlocking the lesson, and can be consumed atomically in the existing acceptance transaction. An acceptance replay returns the existing quest before checking or consuming reveal items, so it cannot charge twice.
  Date/Author: 2026-07-30 / Codex.

- Decision: once the hidden quest is accepted, active, ready-to-turn-in, and completed dialogue no longer depend on possession of the coin.
  Rationale: the coin is consumed at acceptance. Reveal requirements authorize discovery and new acceptance, not continued progress or completion.
  Date/Author: 2026-07-30 / Codex.

- Decision: add an optional `UnavailableDialogueID` to a quest dialogue group and require it for a reveal-gated group.
  Rationale: refusal prose belongs to the quest giver's conversation, while reveal requirements belong to the quest. Existing groups remain unchanged with an empty optional field.
  Date/Author: 2026-07-30 / Codex.

- Decision: every reveal-gated quest must be referenced by exactly one dialogue set, that set must belong to exactly one giver-owned group, and that group must contain only that set.
  Rationale: dedicated groups can return either the complete hidden offer or a separate refusal dialogue without leaking metadata. Validating only groups that happen to reference gated quests would allow an orphaned gated quest or duplicate quest-to-set mappings to start successfully. Supporting mixed visible and hidden lessons requires safe page pruning and navigation remapping and is unnecessary for this feature.
  Date/Author: 2026-07-30 / Codex, clarified after external review.

- Decision: only a reveal-gated group may define `UnavailableDialogueID`, and its unavailable dialogue must be distinct from every ordinary group/set variant and contain exactly one inert page.
  Rationale: a non-gated unavailable dialogue is dead configuration, while aliasing the ordinary offer would defeat hiding. The inert page must have no task status, choices, actions, navigation, Back configuration, or placeholders so an ineligible response cannot structurally expose quest metadata or invoke behavior. Exact production text remains separately tested because generic validation cannot determine whether arbitrary prose is narratively revealing.
  Date/Author: 2026-07-30 / Codex, clarified after external review.

- Decision: do not add an interaction-session token proving that a particular offer dialogue was previously viewed.
  Rationale: the gameplay authorization is possession of the required inventory item while in range of the correct giver. Rechecking that condition under the world lock prevents the meaningful bypass and avoids ephemeral per-connection dialogue state. A crafted request from an eligible nearby player has the same result as choosing the visible offer.
  Date/Author: 2026-07-30 / Codex.

- Decision: make quest completion item rewards additive quantities and award them in the same candidate mutation as status, XP, and learned skills.
  Rationale: the brother's quest promises a coin only on completion. Inventory-limit or invalid-state failure must leave quest status, experience, skills, and inventory unchanged, and completion replay must return no newly granted items.
  Date/Author: 2026-07-30 / Codex.

- Decision: add reward item names and quantities to quest summaries and report newly granted item deltas, not inventory stack snapshots, in `quest_completed`.
  Rationale: the Quest tab must accurately advertise the brother's reward before completion, and the completion status should name the received coin without waiting for a later summary fetch. A reward delta contains only item ID, canonical name, and granted quantity; it intentionally has no inventory instance ID. The existing character refresh remains the authoritative inventory invalidation and carries the resulting stack total and real instance identity.
  Date/Author: 2026-07-30 / Codex, clarified after external review.

- Decision: make the complete content registry mandatory for `CompletePlayerQuest` and resolve the canonical quest by ID inside the locked operation.
  Rationale: item-reward completion cannot safely depend on an optional item registry or on a caller-supplied reward definition. A required registry provides the canonical quest, item definitions, and realtime projection catalog through one explicit dependency, matching the authoritative approach already used by acceptance.
  Date/Author: 2026-07-30 / Codex, clarified after external review.

- Decision: define Dual Coin as an inert ingredient with exact description `Mysterious coin`.
  Rationale: the item is a mysterious quest key, not equipment or a usable consumable. Ingredient presentation already supports inert items and automatically uses the ID-based asset path.
  Date/Author: 2026-07-30 / user.

- Decision: use the simple NPC names “Dual Wielding Instructor” and “Dual Wielding Instructor's Brother.”
  Rationale: the user explicitly deferred content-quality naming and dialogue to a later ExecPlan. Clear role names make the initial behavior easy to test.
  Date/Author: 2026-07-30 / user and Codex.

- Decision: place the brother at `(2,47)` and the instructor at `(31,31)` in `rookguard_zone2`.
  Rationale: `(2,47)` is the empty isolated north-west hut center. `(31,31)` is the walkable tile immediately east of Crys at `(30,31)` and keeps the new instructor in the village center as requested.
  Date/Author: 2026-07-30 / user.

- Decision: make the brother's normal quest “Brother's Errand”: speak with Crys, then return.
  Rationale: this is simple, deterministic, uses existing `talk_to_npc` and final `return_to_quest_giver` requirements, and moves the player from the isolated hut to the village before awarding the coin.
  Date/Author: 2026-07-30 / Codex.

- Decision: make the hidden lesson “Dual Wielding Initiation”: speak with the Melee Weapons Instructor, then return.
  Rationale: the objective is intentionally simple and uses existing NPC-interaction facts. It avoids inventing a new pre-learning dual-combat requirement that would be impossible before the reward skill is learned. A later content-quality plan may replace the objective.
  Date/Author: 2026-07-30 / Codex.

- Decision: award 25 character experience for each quest and award `dual_wielding` only when the hidden lesson is completed.
  Rationale: 25 experience matches the existing Quest 1 and instructor lesson convention. Existing skill-learning quests teach their skill at completion, and the Dual Wielding domain already supports that reward.
  Date/Author: 2026-07-30 / Codex.

- Decision: do not edit either Stage 2 map JSON file.
  Rationale: both requested coordinates are already walkable and reachable. NPC runtime placements, not map layers, own NPC locations.
  Date/Author: 2026-07-30 / Codex.

- Decision: preserve tracked `client/public/assets/items/dual_coin.png` unchanged and leave tracked but unrelated `client/public/assets/items/lifebloom_herb.png` outside implementation scope.
  Rationale: both were user-authored untracked files at plan creation, and commit `186080e` subsequently added both with this plan. This feature uses only the coin asset. Implementation must not alter the herb; if repository history should exclude it, handle that as an explicit follow-up change rather than silently rewriting or deleting it during this feature.
  Date/Author: 2026-07-30 / user and Codex, updated after commit `186080e`.

- Decision: do not add a database migration.
  Rationale: the item catalog and quest definitions are code-authored, inventory item IDs are category-neutral strings, quest progress stores canonical IDs and counts generically, and Dual Wielding persistence is already installed.
  Date/Author: 2026-07-30 / Codex.


## Outcomes & Retrospective

ExecPlan 18 is implemented. Brother's Errand is visible at the isolated-hut NPC, progresses through Crys and return, and atomically awards 25 XP plus one canonical Dual Coin. The instructor returns only its inert refusal before eligibility, reveals the full offer while the coin is present, leaves the coin untouched when the offer is merely viewed, and rechecks and consumes exactly one coin only when new acceptance commits. The lesson then progresses through the Melee Weapons Instructor and return, awards another 25 XP, and learns canonical level-1 Dual Wielding.

Presentation and mutation boundaries use the same inventory-only quantity rule, while the authoritative acceptance transaction independently prevents a constructed-request bypass. Acceptance and completion replays produced no duplicate progress, item consumption, item grant, XP, or skill learning. Completion reward projection names the item without exposing inventory stack identity, and the Character Quest tab advertises `Reward: 25 XP, 1 Dual Coin`.

The stateful mocked Supabase test saved and reloaded the intermediate earned-coin state, continued from a database-style inventory instance ID, saved again, and reloaded the final consumed-coin state with both quests complete, 50 total reward XP, and Dual Wielding learned. No migration was needed. The final automated matrix returned successful results for all 12 Go package targets under ordinary and race-enabled runs (the command target has no tests), Go vet, 36 client test files and 140 client tests, TypeScript checking, and the production build. The only build notice is the pre-existing large-chunk advisory, now reporting an approximately 700.88 kB main minified JavaScript chunk.

An authenticated browser walkthrough was not performed because this implementation session had no disposable Supabase credentials or character; deterministic world, interaction, transport, client, and stateful persistence tests cover the specified behavior without altering remote data. The dedicated one-quest-group restriction was sufficient and kept hidden detail pages out of the ineligible payload. Mixed visible/hidden multi-lesson groups still require a later safe pruning and navigation-remapping design.


## Context and Orientation

Nahuin is a browser-based multiplayer RPG. The Go server under `server` owns authoritative content, live player state, quest progress, inventory, NPC interactions, combat, and persistence projections. The TypeScript/Vite client under `client` renders the Pixi world and HTML conversation and character modals. Supabase stores complete character snapshots, but static item, quest, dialogue, and NPC definitions are compiled into the server.

An inventory-gated or hidden quest in this plan is a quest whose offer is unavailable until the player carries configured item quantities. “Hidden” is a presentation property before acceptance: the ineligible server response must not contain the quest ID, title, description, objectives, reward, or action. It is also an authorization property: the server must reject a new acceptance if the required inventory is absent even when the client constructs the quest ID manually.

An atomic mutation means that all parts commit or none do. Hidden quest acceptance must check and consume the coin and append progress as one locked transaction. Brother quest completion must add the coin, award XP, and mark the quest completed as one locked transaction. A replay is a repeated request after the first request already committed; replay returns canonical state but reports no new consumption or reward.

`server/internal/content/quest.go` defines `QuestRequirementDefinition` and `QuestDefinition`, validates each definition, stores detached copies in `QuestRegistry`, and exposes sorted lookup. Current quest definitions can grant equipment on acceptance through `AcceptanceItemIDs`, award character XP, and award one learned skill. Add reveal requirements and completion item rewards here. Do not reuse `AcceptanceItemIDs` for the Dual Coin: those items are given to the player when accepting a quest, whereas the coin must be earned when completing the brother's quest and consumed when accepting a different quest.

`server/internal/content/dialogue.go` defines immutable dialogue pages, quest dialogue sets, and `QuestDialogueGroupDefinition`. A dialogue set links one quest to offer, active, ready, and completed variants. A group links one giver to one or more sets and one shared offer. Existing multi-lesson groups embed every detail page into a single offer. Add an optional unavailable dialogue identity to the group, validate and deep-copy it, and keep all existing dialogue shapes backward compatible. `DialogueRegistry` already prevents one set from appearing in two groups, but it does not require every set to belong to a group or prevent two different sets from referencing the same quest.

`server/internal/content/registry.go` composes item, quest, NPC, dialogue, information, action, and merchant sources and validates references across them. `NewDefaultRegistry` currently merges `itemContent`, Gateway Crystal content, information content, instructor content, action content, and merchant content. Add a separate `dualWieldingAcquisitionContent()` source rather than expanding the general instructor builder with hidden-specific branching. Cross-reference validation must index dialogue sets by quest ID and groups by set ID. Starting from every reveal-gated quest, it must prove one set and one dedicated giver-owned group exist. Starting from every group, it must also prove that only a gated group defines a structurally inert unavailable dialogue.

`server/internal/interaction/service.go` validates NPC existence, zone, and range, then resolves an interaction. For a quest dialogue it currently passes only the journal to `resolveQuestDialogue`. Change that private method to receive the complete detached player or both journal and inventory. Current active and ready progress takes priority over offers, all-completed dialogue follows completion, and otherwise the offer is returned. Insert the unavailable decision only for an unaccepted reveal-gated single-quest group. Active, ready, completed, information, action, and merchant behavior must remain unchanged.

`server/internal/questflow/service.go` owns pure quest progress logic and already imports `character` and `content`. Add a small pure reveal-eligibility helper here so interaction presentation and world acceptance use one quantity rule. The helper must count only `character.InventoryItem` entries by `ItemID`, must reject nonpositive or missing quantities, and must not inspect equipment.

`server/internal/world/state_quests.go` owns locked acceptance and completion. `AcceptPlayerQuest` returns existing progress before applying new-acceptance rules; preserve this order so replay after coin consumption succeeds without requiring another coin. For a new quest, validate reveal requirements, build a candidate inventory, consume each flagged requirement from the real stack instance, apply any existing acceptance grants to the same candidate, validate progress, then commit inventory and journal together. Do not mutate the live inventory while eligibility or later validation can still fail.

`CompletePlayerQuest` currently clones the player, applies character XP and optional skill learning, replaces the quest progress, updates replication/persistence revisions, and commits. Its item registry argument is optional and its reward definition comes from the caller. Replace that API with a required complete registry and a quest ID, then resolve the canonical quest under the locked operation. Extend the candidate with item reward quantities before any live assignment. Return non-inventory reward deltas containing only item ID and granted quantity. A completed replay returns zero reward experience, `NewlyCompleted == false`, and an empty non-nil granted-items slice.

`server/internal/character/inventory.go` maintains one semantic stack per item ID. `AddInventoryQuantities` is all-or-nothing and enforces the PostgreSQL integer ceiling. `TakeInventoryItemQuantity` removes by instance ID. Add or use a candidate-safe helper that removes a quantity by item ID while preserving the stack's real instance ID. It must reject absent/insufficient quantity without changing the slice.

`server/internal/transport/websocket_handlers.go` handles `interact_npc`, `accept_quest`, and `complete_quest`. The interaction path refreshes NPC objective progress before resolving dialogue. The acceptance path maps domain failure to `quest_unavailable`; this stable external reason is sufficient for missing reveal items. The completion path already emits `character_refresh_required` for a new completion. Extend completion projection with granted reward deltas; do not expose inventory to other players or add a new public message.

`server/internal/protocol/quest_messages.go` builds quest journal summaries and correlated acceptance/completion messages. Add `QuestRewardItemSummary` with item ID, canonical name, and quantity, use it in `QuestRewardSummary`, and use the same value shape for newly granted deltas in `QuestCompletedPayload`. Do not use `protocol.InventoryItemSummary` or `BuildInventorySummary` for completion rewards: those describe inventory stack identity, while the completion field describes only what this operation granted.

`client/src/shared/types.ts` mirrors quest summary and completion payloads. `client/src/game-new/ui/CharacterModal.ts` currently renders one reward line containing only XP. Update it to include canonical item reward name and quantity. `client/src/game-new/GameClient.ts::applyQuestCompleted` currently reports either a learned lesson or an ordinary XP reward. Extend ordinary quest completion to name newly granted items while preserving the learned-skill copy for the Dual Wielding lesson.

`server/internal/content/item_content.go` defines production item definitions. Add Dual Coin with the existing `ingredientItem` helper. `client/src/game-new/ui/itemDetails.ts` already presents an ingredient and derives `/assets/items/<itemId>.png`; no new client item kind or asset loader is needed.

`server/internal/world/state_npcs.go` defines exact default runtime placements. Add constants for the brother and instructor and include both in `defaultNPCPlacements`. `InitializeNPCs` validates definitions, map walkability, and overlap before swapping the complete NPC map. Update `state_npcs_test.go`, `map_test.go`, and any exact count/order fixtures.

`client/src/game-new/npcs/NPCSceneController.ts` chooses procedural visuals by `visualId`. Add the Dual Wielding Instructor to `instructorVisuals.ts`. Add a small `questGiverVisuals.ts` for the brother rather than classifying him as an instructor, merchant, or action NPC. Wire it into the scene controller and add pure visual tests.

`server/data/maps/rookguard_zone2.json` and `client/public/maps/rookguard_zone2.json` are synchronized copies of the 50-by-50 Stage 2 map. They require no edit. World coordinates increase upward while client stage Y is inverted. Therefore `(2,47)` is visibly north-west and `(31,31)` is visibly right/east of Crys.

The versioned persistence path saves the full inventory, quests, and learned skills. `server/internal/world/runtime_validation.go` and `server/internal/persistence/supabase_characters.go` validate item IDs against the installed item registry. Once `dual_coin` is registered, it can load and save through the existing generic inventory tables. No SQL file is added.


## Scope Boundaries

This plan adds reusable reveal-item requirements, optional reveal-item consumption, quest-completion item rewards, one unavailable dialogue path, secure acceptance revalidation, reward projection, Dual Coin content, two simple quests, two simple NPCs, two placements, procedural visuals, tests, and active documentation.

This plan does not redesign all quest prerequisites, add quest chains as a separate concept, add account flags, add dialogue-session tokens, support mixed visible and hidden quests in one group, hide already accepted quests, consume items at turn-in, add item drop/discard behavior, add a key-item category, make ingredients usable, make Dual Coin sellable, change merchant content, edit terrain, add custom NPC sprites, write polished lore, add voice or animation, change Dual Wielding combat, add two-handed weapons, add hand-specific combat animation, or add a database migration.

Do not make the hidden quest depend on completing the brother's quest ID directly. Possession of the coin is the discovery contract. This permits legitimate future sources of the same item while retaining the normal quest as the current production source.

Do not expose a locked quest summary with a disabled button. The ineligible interaction is a separate one-page refusal and contains no quest metadata.

Do not consume the coin during the initial talk. Consume it only after the player explicitly chooses “Accept lesson” and the authoritative acceptance succeeds.

Do not change existing instructor groups to dedicated groups or alter their offers. The new restriction applies only when a quest declares reveal requirements.


## Canonical New Content

Add these constants in a focused new `server/internal/content/dual_wielding_acquisition_content.go` file:

    ItemIDDualCoin = "dual_coin"

    NPCIDRookGuardDualWieldingInstructor        = "rookguard_dual_wielding_instructor"
    NPCIDRookGuardDualWieldingInstructorBrother = "rookguard_dual_wielding_instructor_brother"

    QuestIDRookGuardBrothersErrand          = "rookguard_brothers_errand"
    QuestIDRookGuardDualWieldingInitiation  = "rookguard_dual_wielding_initiation"

Use descriptive constants for every requirement, dialogue set, dialogue group, and dialogue ID. Exact identifier spelling should follow these roots and existing suffix conventions.

The production item definition is exactly:

    ItemID:      "dual_coin"
    Name:        "Dual Coin"
    Description: "Mysterious coin"
    ItemKind:    ItemKindIngredient
    Equipment:   nil
    Consumable:  nil

Append it through `itemContent()` using `ingredientItem`. Registry `All()` remains sorted by item ID; authored position in the source does not define public order. Do not add Dual Coin to merchant or loot content.

The brother NPC definition is:

    NPCID:                NPCIDRookGuardDualWieldingInstructorBrother
    Name:                 "Dual Wielding Instructor's Brother"
    BodyRadius:           0.35
    InteractionDistance:  1
    VisualID:             NPCIDRookGuardDualWieldingInstructorBrother
    InteractionType:      NPCInteractionTypeQuestDialogue
    InteractionContentID: DialogueGroupIDRookGuardDualWieldingInstructorBrother

The instructor NPC definition is:

    NPCID:                NPCIDRookGuardDualWieldingInstructor
    Name:                 "Dual Wielding Instructor"
    BodyRadius:           0.35
    InteractionDistance:  1
    VisualID:             NPCIDRookGuardDualWieldingInstructor
    InteractionType:      NPCInteractionTypeQuestDialogue
    InteractionContentID: DialogueGroupIDRookGuardDualWieldingInstructor

The normal brother quest is:

    QuestID:      "rookguard_brothers_errand"
    Title:        "Brother's Errand"
    Description:  "Speak with Crys, then return to the Dual Wielding Instructor's Brother."
    QuestGiverID: "rookguard_dual_wielding_instructor_brother"

    Requirements, in order:
      1. RequirementID: "speak_with_crys_for_instructor_brother"
         Type:          QuestRequirementTypeTalkToNPC
         TargetID:      NPCIDRookGuardCrys
         RequiredCount: 1
         Text:          "Speak with Crys."

      2. RequirementID: "return_to_dual_wielding_instructor_brother"
         Type:          QuestRequirementTypeReturnToQuestGiver
         TargetID:      NPCIDRookGuardDualWieldingInstructorBrother
         RequiredCount: 1
         Text:          "Return to the Dual Wielding Instructor's Brother."

    RevealItemRequirements: none
    AcceptanceItemIDs:      none
    RewardExperience:       25
    RewardItems:
      - ItemID:   "dual_coin"
        Quantity: 1
    RewardLearnedSkill: none

The hidden lesson is:

    QuestID:      "rookguard_dual_wielding_initiation"
    Title:        "Dual Wielding Initiation"
    Description:  "Speak with the Melee Weapons Instructor, then return to the Dual Wielding Instructor."
    QuestGiverID: "rookguard_dual_wielding_instructor"

    Requirements, in order:
      1. RequirementID: "speak_with_melee_weapons_instructor_for_dual_wielding"
         Type:          QuestRequirementTypeTalkToNPC
         TargetID:      NPCIDRookGuardMeleeWeaponsInstructor
         RequiredCount: 1
         Text:          "Speak with the Melee Weapons Instructor."

      2. RequirementID: "return_to_dual_wielding_instructor"
         Type:          QuestRequirementTypeReturnToQuestGiver
         TargetID:      NPCIDRookGuardDualWieldingInstructor
         RequiredCount: 1
         Text:          "Return to the Dual Wielding Instructor."

    RevealItemRequirements:
      - ItemID:               "dual_coin"
        RequiredQuantity:     1
        ConsumeOnAcceptance:  true
    AcceptanceItemIDs:      none
    RewardExperience:       25
    RewardItems:            none
    RewardLearnedSkill:     SkillIDDualWielding

Use dedicated one-quest dialogue sets and groups for both NPCs. Their offer, active, ready, and completed dialogue IDs should use the existing `<quest-or-giver>_<variant>` convention. The instructor group additionally references one unavailable dialogue.

The simple brother dialogue copy is:

    Offer page 0:
      "I need you to speak with Crys. Return when you are done."

    Offer page 1 after successful acceptance:
      "Come back after you speak with Crys."

    Active:
      "Your current objective: {{currentObjective}}"

    Ready page 0:
      "You completed Brother's Errand. Complete the quest to receive your reward."

    Ready page 1 after successful completion:
      "Take this coin. You receive a Dual Coin and 25 experience."

    Completed:
      "Keep the coin safe."

The offer page carries `TaskStatus` with the canonical quest title and description and one `accept_quest` action labeled `Accept quest`. The ready page carries one `complete_quest` action labeled `Complete quest`. Acceptance and completion success pages disable Back, matching existing dialogue semantics.

The simple instructor dialogue copy is:

    Unavailable:
      "I have nothing to say to you."

    Offer page 0:
      "That coin has meaning. Speak with the Melee Weapons Instructor, then return to me."

    Offer page 1 after successful acceptance:
      "Return after you speak with the Melee Weapons Instructor."

    Active:
      "Your unfinished objectives: {{currentObjectives}}"

    Ready page 0:
      "You completed Dual Wielding Initiation. Complete the lesson to learn Dual Wielding and receive 25 experience."

    Ready page 1 after successful completion:
      "You have learned Dual Wielding."

    Completed:
      "You have learned Dual Wielding."

The hidden offer uses one `accept_quest` action labeled `Accept lesson`; the ready page uses one `complete_quest` action labeled `Complete lesson`. The unavailable page has no task status, choice, action, navigation, placeholder, or mention of the coin or quest. The offer payload is sent only when the quest is unaccepted and the player currently has at least one Dual Coin.

Add exact server placements:

    RookGuardDualWieldingInstructorBrotherPosition = Position{X: 2, Y: 47}
    RookGuardDualWieldingInstructorPosition        = Position{X: 31, Y: 31}

The brother is centered inside the isolated hut whose door is `(2,45)`. The instructor is one tile east of Crys at `(30,31)`. Keep the map files byte-identical.

Use these provisional client visuals:

    Dual Wielding Instructor:
      fill:    0x4338ca
      outline: 0x1e1b4b
      text:    "#e0e7ff"
      label:   "Dual"

    Dual Wielding Instructor's Brother:
      fill:    0x475569
      outline: 0x0f172a
      text:    "#f8fafc"
      label:   "Brother"

These are functional labeled circles, not final art. A future content-quality plan may replace names, prose, colors, labels, positions, and objectives while preserving IDs and gameplay compatibility where practical.


## Plan of Work

### Milestone 1: Add secure hidden-offer primitives without production content

Extend `server/internal/content/quest.go` with detached item-quantity definition types for reveal requirements and completion rewards. Validate identifier formatting, positive quantities, unique item IDs within each list, and deep-copy the slices from input, registry storage, and lookup results. A reveal requirement includes `ConsumeOnAcceptance`; a reward does not.

Extend aggregate cross-reference validation in `server/internal/content/registry.go`. Every reveal and reward item must exist in `ItemRegistry`. Build inverse indexes from quest ID to dialogue set IDs and from set ID to its owning group. For every reveal-gated quest, require exactly one referencing set, require that set to belong to exactly one group, require that group to be owned by the quest giver, require the giver NPC to point back to that group, and require the group to contain exactly that one set. Reject orphaned gated quests, two sets for one gated quest, ungrouped gated sets, wrong-giver groups, and gated quests in multi-lesson groups.

Extend `QuestDialogueGroupDefinition` and its validator/copy helper in `server/internal/content/dialogue.go`. Validate an unavailable ID only when nonempty. Aggregate validation requires a nonempty `UnavailableDialogueID` for the gated group and requires it to be empty for every non-gated group. The unavailable ID must resolve, must differ from the group's offer and all-completed IDs and every set variant ID, and must contain exactly one page. That page has nonblank ordinary text but `AllowBack == nil`, `TaskStatus == nil`, no choices, and no recognized or malformed placeholder markers. With no choices, it necessarily has no actions or navigation. Keep the exact production refusal-text assertion in content and interaction tests because generic structure validation cannot identify narratively revealing prose.

Add a pure inventory eligibility helper to `server/internal/questflow`. It receives the canonical quest definition and a detached inventory slice and returns true only when every required item ID has at least its required quantity. It ignores equipment and consumption flags. Unit-test empty requirements, missing items, insufficient quantities, exact quantities, extra quantities, unrelated items, and detached inputs.

Change quest dialogue resolution in `server/internal/interaction/service.go` to receive the full player. Preserve current journal resolution first. For an unaccepted gated one-quest group, resolve the unavailable dialogue when eligibility is false and the ordinary offer when true. Ensure the unavailable result contains only the configured refusal page. Active, ready, and completed state always wins even when the reveal item is absent.

Recheck eligibility in `world.State.AcceptPlayerQuest` after returning any existing progress but before accepting a new quest. Build a detached candidate inventory, consume every reveal requirement with `ConsumeOnAcceptance == true`, apply existing acceptance items to the same candidate, and commit only after every operation and progress validation succeeds. Add an item-ID quantity removal helper in `server/internal/character/inventory.go` if needed; it must preserve the actual instance ID and fail without partial mutation.

At the end of this milestone, synthetic registry and interaction tests can define a one-quest hidden group and prove refusal, reveal, secure acceptance, coin consumption, replay, and active-state behavior without installing the production Dual Wielding content. Registry tests also prove that an orphaned gated quest, a duplicate set for one gated quest, an ungrouped gated set, a multi-set gated group, a non-gated group with unavailable configuration, an aliased unavailable dialogue, and every non-inert unavailable-page shape fail startup.


### Milestone 2: Award completion items atomically and make rewards visible

Add a small world-domain reward delta containing `ItemID` and `Quantity`, and extend `world.QuestCompletionResult` with a detached, non-nil `GrantedItems` slice of those deltas. Change `CompletePlayerQuest` to require the complete `*content.Registry` and a quest ID; remove the optional variadic item-registry argument. Under the world lock, resolve the canonical quest definition from that registry before inspecting or changing player state. Resolve canonical reward item definitions, build inventory additions, call `character.AddInventoryQuantities` on the candidate inventory, and assign the candidate only with the completed progress, XP, skill learning, persistence revision, and any replication mutation. If the registry is absent, the quest or reward item is unavailable, inventory validation fails, or the technical quantity ceiling is reached, leave every live field unchanged.

`GrantedItems` represents only quantities awarded by the successful operation, never resulting inventory stack totals. If a player has `dual_coin` quantity 3 in stack instance `persisted-coin-row`, one coin reward leaves that same stack instance at quantity 4 while the result reports `{ItemID: "dual_coin", Quantity: 1}`. The result intentionally contains no instance ID. Preserve completion replay semantics: a replay returns the existing completed progress, zero reward XP, no new skill, `NewlyCompleted == false`, and `GrantedItems: []`. Do not regenerate or report the historical reward.

Extend `protocol.QuestRewardSummary` with `QuestRewardItemSummary` values containing item ID, name, and quantity. `BuildQuestSummary` resolves these from the installed item registry in authored reward order. Extend `QuestCompletedPayload` and `BuildQuestCompletedMessage` with `grantedItems` using that same reward-delta summary shape. Project each world delta through the mandatory registry to obtain its canonical item name. Do not include an inventory instance ID and do not reuse `InventoryItemSummary`. Keep the field as an empty JSON array rather than null when no items were granted.

Update `handleCompleteQuest` to project granted items before sending success. A newly completed brother quest still triggers the existing character refresh so inventory and journal reload authoritatively. No message is broadcast to observers.

Mirror the additive fields in `client/src/shared/types.ts`. Refactor the Quest tab's compact reward text in `CharacterModal.ts` into a small formatter so it renders:

    Reward: 25 XP, 1 Dual Coin

for the brother's quest and retains:

    Reward: 25 XP

for existing quests. Update `GameClient.applyQuestCompleted` so an ordinary new completion with one coin reports:

    Quest complete: received 25 experience and Dual Coin

The learned-skill lesson message remains:

    Lesson complete: learned Dual Wielding and received 25 experience

Unit-test plural-safe quantity formatting even though the production reward is one. Do not change inventory presentation or item actions.

At the end of this milestone, a synthetic quest can complete with an item reward atomically, show it in the journal and direct completion result, merge one reward into an existing quantity-3 stack without changing its real instance ID, report only a quantity-1 delta, survive replay without duplication, reject a nil or incomplete registry, and fail safely at the inventory quantity ceiling.


### Milestone 3: Install the production item, quests, NPCs, placements, and visuals

Add Dual Coin to `itemContent` with the exact canonical definition. The user-authored `client/public/assets/items/dual_coin.png` is already tracked by commit `186080e`; do not edit its bytes, and verify its planning-time hash before source work and at completion. The same commit also tracks `lifebloom_herb.png`, but that asset is unrelated to this feature. Do not edit or delete it, and verify that implementation produces no diff for it.

Create `dual_wielding_acquisition_content.go` and author both quests, both NPC definitions, all dialogues, both sets, and both groups exactly as specified above. Merge this source in `NewDefaultRegistry`. Prefer explicit definitions over extending the existing general instructor builder; the hidden refusal and normal item-reward quest have distinct semantics.

Update exact registry counts and content-source composition tests. Add focused tests that prove:

- Dual Coin is the exact inert ingredient and its public registry copy is detached.
- Brother's Errand has the exact two ordered requirements and one coin reward.
- Dual Wielding Initiation has the exact reveal requirement, consumes it on acceptance, and awards `SkillIDDualWielding`.
- Both NPC definitions own the correct one-quest groups.
- The instructor group has the unavailable dialogue and the brother group does not.
- Every reveal-gated quest has exactly one set and one giver-owned group, while non-gated groups cannot define unavailable dialogue.
- The instructor's unavailable dialogue is distinct from all ordinary variants and is exactly one inert page.
- Reversing content-source merge order leaves every public registry unchanged.
- Removing the coin, either NPC, a referenced target NPC, a dialogue, a set, or a group produces a useful startup validation error.

Add the exact placements to `state_npcs.go`. Update world initialization tests for count, sorted IDs, positions, walkability, no overlap, and atomic failure behavior. Add both placements to the authored-dirt/body-clearance table in `map_test.go`. Do not change expected reachability or the map files.

Extend `instructorVisuals.ts` and its test for the Dual Wielding Instructor. Add `questGiverVisuals.ts` and a test for the brother, wire it into `NPCSceneController`, and confirm unknown visuals still use the existing diagnostic fallback. The new circles and labels are sufficient; do not create NPC bitmap assets.

At the end of this milestone, the world snapshot contains both new NPCs at the exact coordinates, the coin renders from the supplied image in inventory, and the production registry exposes both fully cross-validated quest flows.


### Milestone 4: Prove the end-to-end flow, persistence, and compatibility

Add interaction and transport tests for the real instructor:

- Without Dual Coin and without prior progress, talking returns only the unavailable dialogue. Marshal the payload and assert it contains none of the hidden quest ID, title, description, objective text, reward skill name, or acceptance action.
- With one Dual Coin in inventory, talking returns the hidden offer and does not consume the coin.
- Removing the coin between talk and accept makes the direct `accept_quest` request fail with `quest_unavailable`, leaves inventory and journal unchanged, and does not send a character refresh.
- A direct acceptance request while eligible succeeds even if no prior dialogue request was sent, because inventory plus giver/range are the authoritative conditions.
- Successful new acceptance removes exactly one coin using a non-item-ID instance ID fixture, appends one quest, and triggers one character refresh.
- Acceptance replay after the coin is gone returns the existing quest without consuming another item or creating another progress row.
- Active and ready dialogue remain available after consumption.

Add an end-to-end server flow test that accepts Brother's Errand, talks to Crys, returns to the brother, completes the quest, observes one coin, talks to the instructor, accepts and consumes the coin, talks to the Melee Weapons Instructor, returns to the instructor, completes the lesson, and observes learned Dual Wielding. Assert exact quest statuses, requirement counts, XP total of 50, no coin remaining, one learned skill at canonical level 1 progress, and no duplicate effects on replay.

Add a stateful mocked persistence round-trip test using the existing Supabase saver and loader code, not only direct snapshot inspection. Extend or add an `httptest` fixture that accepts `SaveRuntimeSnapshot`, stores the relevant character, inventory, quest, requirement, and skill rows in memory, assigns a database-style inventory row ID distinct from `dual_coin`, and serves those rows to `LoadRuntimePlayerWithRevision`.

Run two save-and-reload checkpoints through that fixture. After Brother's Errand and before hidden acceptance, reload a player with one `dual_coin`, the brother quest completed, the hidden quest absent, and Dual Wielding unlearned. Continue the flow from that reloaded player so acceptance proves it consumes the coin by `ItemID` despite the database-style `InstanceID`. After completing the hidden lesson, save and reload again and assert both quests are completed, Dual Wielding is learned at canonical level 1 progress, total reward XP is preserved, and no coin remains. Existing generic SQL behavior is sufficient; do not add pgTAP solely for code-authored content.

Update active documentation:

- `README.md`: move the Dual Wielding acquisition quest from planned/incomplete to implemented behavior and mention the hidden Dual Coin gate.
- `docs/architecture.md`: replace the statement that acquisition content is absent with the server-authoritative reveal, consume, item-reward, and persistence design.
- `docs/development.md`: replace the production need for the offline SQL grant with the gameplay walkthrough. Retain a clearly labeled emergency/test fixture only if still useful; do not present it as normal acquisition.

Run the complete automated matrix and the manual walkthrough below. Update this plan after each stopping point, record unexpected findings with evidence, and complete the retrospective.


## Concrete Steps

All commands run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command starts with `cd`. Preserve the user's working tree. Do not reset, overwrite, or stage unrelated files.

Before implementation, record:

    git status --short
    git diff --check
    git ls-files --error-unmatch client/public/assets/items/dual_coin.png
    git ls-files --error-unmatch client/public/assets/items/lifebloom_herb.png
    git diff --exit-code -- client/public/assets/items/dual_coin.png
    git diff --exit-code -- client/public/assets/items/lifebloom_herb.png
    shasum -a 256 client/public/assets/items/dual_coin.png
    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    cd ../client
    npm test
    npx tsc --noEmit
    npm run build
    cd ..

Both `git ls-files` commands print their path and exit zero. Both asset diff commands emit nothing and exit zero. Do not expect either image to appear as untracked: commit `186080e` already tracks both. At the review baseline immediately before this plan revision, `git status --short` emitted nothing. During implementation it will legitimately list this living plan and feature source changes; inventory every entry rather than assuming a clean tree.

The feature uses the tracked coin asset. The tracked herb remains unrelated and must have no working-tree or staged diff. Record exact current test totals rather than assuming the creation-time baseline remains current.

After Milestone 1, format only changed Go files and run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/character \
      ./internal/content \
      ./internal/questflow \
      ./internal/interaction \
      ./internal/world \
      ./internal/transport
    cd ..

Add focused test names for registry rejection, inventory eligibility, hidden refusal, hidden reveal, direct-accept rejection, consumption, replay, and active-state access to `Artifacts and Notes`.

After Milestone 2, run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/content \
      ./internal/protocol \
      ./internal/world \
      ./internal/transport
    cd ../client
    npm test -- --run \
      src/game-new/ui/CharacterModal.test.ts \
      src/game-new/quests/QuestOperationState.test.ts \
      src/game-new/GameClient.entityRevisionConvergence.test.ts
    npx tsc --noEmit
    cd ..

The focused server tests must include the quantity-3 existing coin stack case, real instance-ID preservation in the resulting inventory, quantity-1 reward-delta projection without any instance ID, replay returning an empty non-nil array, and rejection of a nil/incomplete completion registry. If the existing GameClient test is not the appropriate place for completion status copy, create a focused test rather than forcing unrelated coverage into it. Update the command in this living plan to the actual file.

After Milestone 3, run:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/content \
      ./internal/world \
      ./internal/interaction \
      ./internal/protocol
    cd ../client
    npm test -- --run \
      src/game-new/npcs/instructorVisuals.test.ts \
      src/game-new/npcs/questGiverVisuals.test.ts \
      src/game-new/ui/itemDetails.test.ts
    npx tsc --noEmit
    cd ..
    shasum -a 256 client/public/assets/items/dual_coin.png

The final coin hash must equal the planning-time hash. `itemDetails` needs no production code change for the coin, but its existing ingredient behavior is relevant compatibility coverage.

After Milestone 4 and documentation, run:

    test -z "$(gofmt -l $(rg --files server -g '*.go'))"
    cd server
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    cd ../client
    npm test
    npx tsc --noEmit
    npm run build
    cd ..
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    shasum -a 256 client/public/assets/items/dual_coin.png
    git diff --exit-code -- client/public/assets/items/dual_coin.png
    git diff --cached --exit-code -- client/public/assets/items/dual_coin.png
    git diff --exit-code -- client/public/assets/items/lifebloom_herb.png
    git diff --cached --exit-code -- client/public/assets/items/lifebloom_herb.png
    git diff --check
    git status --short

The formatting command emits nothing. Go test and race commands report no failures or races. Client tests report no failures, TypeScript emits no diagnostics, and the build completes. The current Vite bundle-size advisory is non-failing; record it if still present. `cmp` and all four asset diff commands emit nothing and exit zero. The final status may contain intentional implementation changes, including this living plan, but neither asset may have a working-tree or staged diff.

No `supabase db reset` is required because this plan adds no migration. Running the existing pgTAP suite is optional regression evidence when a disposable local Supabase stack is already available; do not start or reset a remote project for this feature.

For a manual authenticated walkthrough, start the normal server and client in separate terminals using the repository's documented environment:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

and:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    npm run dev

Use a fresh or disposable character without Dual Wielding and without a Dual Coin:

1. Go to Crys at `(30,31)` and talk to the Dual Wielding Instructor at `(31,31)`. Observe only “I have nothing to say to you.” The Quest tab must not show Dual Wielding Initiation.
2. Go through the north-west hut door at `(2,45)` and talk to the brother at `(2,47)`. Accept Brother's Errand.
3. Return to Crys, talk once, then return to the brother. Complete the quest. Observe 25 experience and one Dual Coin in inventory with name “Dual Coin,” kind Ingredient, description exactly “Mysterious coin,” and the supplied artwork.
4. Talk to the Dual Wielding Instructor. Observe the hidden offer. Close without accepting and verify the coin remains.
5. Talk again and accept. Observe the success page and verify the coin disappears while Dual Wielding Initiation appears as active.
6. Talk to the Melee Weapons Instructor, then return to the Dual Wielding Instructor. Complete the lesson. Observe the learned Dual Wielding status and another 25 experience.
7. Open Character and Quests. Confirm both quests are in history, the total new character XP is 50 absent a level rollover, Dual Wielding is learned at level 1, and the coin is absent.
8. Equip a Training Sword off hand through the existing equipment flow to confirm the learned skill unlocks production Dual Wielding behavior.
9. Save and leave, then re-enter. Confirm both quest completions, learned Dual Wielding, and absence of the consumed coin persist.
10. Talk to both NPCs again. The brother shows completed dialogue; the instructor shows completed dialogue and does not require another coin.

If credentials or a disposable character are unavailable, state that limitation and rely on deterministic server, client, and persistence tests. Do not alter a remote character or insert a production skill row merely to claim manual completion.


## Validation and Acceptance

The feature is accepted only when all behavior below is proven.

The default content registry contains Dual Coin as an ingredient with exact name and description. It is not equipment, not consumable, not offered by the Shop Keeper, and not present in monster loot. The supplied `dual_coin.png` is tracked unchanged and resolves through the normal item image URL.

Brother's Errand is a normal visible quest from the NPC at `(2,47)`. It progresses when the player talks to Crys and then the brother in sequence. Completion atomically grants one Dual Coin and 25 XP. The quest journal advertises both rewards. Completion replay grants no coin and no XP.

The Dual Wielding Instructor is at `(31,31)`, immediately east of Crys. Before acceptance, a player without the required coin receives exactly the one-page refusal. The serialized response contains no hidden quest metadata. Merely talking does not mutate inventory or quest progress.

Startup rejects every invalid gated-dialogue graph: a gated quest with zero or multiple sets, a gated set with no group, a gated group with multiple sets or the wrong giver, a gated group without unavailable dialogue, and a non-gated group with unavailable dialogue. The valid unavailable dialogue is distinct from all ordinary variants and is exactly one inert page with ordinary text and no task status, choices, actions, navigation, Back configuration, or placeholders.

A player with at least one Dual Coin receives the full hidden offer. Closing the offer does not consume anything. New acceptance rechecks inventory under the world lock and consumes exactly one coin only when acceptance commits. If the coin is absent or removed between talk and accept, acceptance fails, and no inventory, quest, XP, skill, persistence revision, or character refresh changes.

Acceptance does not depend on a client-held dialogue token. A nearby player with the real coin can send the valid acceptance command and succeeds; a nearby player without the coin fails. Giver, zone, and range checks remain mandatory.

Acceptance replay after successful consumption returns the existing quest, reports `NewlyAccepted == false`, consumes no item, grants no acceptance item, and appends no duplicate progress. Active and ready dialogue work without a coin. Completed dialogue works without a coin.

Dual Wielding Initiation progresses when the player speaks with the Melee Weapons Instructor and then returns to the Dual Wielding Instructor. Completion awards exactly 25 XP and learns `dual_wielding` through the existing canonical skill path. Replay awards no XP and does not recreate or reset skill progress.

Quest completion item rewards are atomic. If the target inventory stack is at its technical maximum or the candidate inventory is invalid, Brother's Errand remains ready to turn in, completion timestamp remains zero, XP and skills are unchanged, inventory is unchanged, and no success payload is sent.

Quest completion requires the complete content registry and resolves the canonical quest and reward items from it. A player with three coins in a persisted stack receives one coin into the same stack, finishes with quantity four and the same real instance ID, and receives a quantity-one reward delta with no instance ID. Completion replay returns an empty non-null delta array.

Quest reward summaries contain non-null item arrays in deterministic authored order. Completion reward deltas contain only item ID, canonical name, and quantity granted. Existing quests still show their current XP reward, existing acceptance-granted training equipment remains unchanged, existing skill-learning dialogue still resolves, and ordinary completion messages without item rewards remain valid.

Both placements initialize only when the real Stage 2 map is present, are on walkable dirt, do not overlap another NPC or authored monster spawn, and appear in sorted snapshots. Both map copies remain byte-identical and their reachability count is unchanged.

The mocked Supabase persistence fixture saves and reloads the intermediate earned-coin state, then continues gameplay using the database-style inventory instance ID, saves again, and reloads the final consumed-coin/completed-quests/learned-skill state. Runtime and save validation accept Dual Coin only because it is in the installed item registry and continue rejecting unknown inventory item IDs. No database migration is required.

All Go tests, race tests, client tests, TypeScript checking, and the production build pass. Existing NPC, merchant, action dialogue, information dialogue, multi-instructor group, quest acceptance equipment grants, combat progression, persistence revision, delivery, and Dual Wielding combat behavior remain unchanged.


## Idempotence and Recovery

Source edits and tests are repeatable. Use `apply_patch` for file edits, format only changed Go files during milestones, and inspect the file-scoped diff after each milestone. Do not reset, overwrite, or delete the tracked user-authored item assets.

Quest acceptance and completion operations must build detached candidates before assigning live state. If implementation stops while these transactions are partially refactored, do not merge until tests prove no failure path can partially consume a coin, append a quest, grant a coin, award XP, or learn a skill.

The content registry is constructed at server startup. Invalid item, quest, dialogue, NPC, or group references fail startup before the world accepts players. Fix the definition and restart; no durable repair is necessary.

No database migration is created, so there is no schema rollback or local reset procedure. A development snapshot containing `dual_coin` cannot load on an older server whose item registry lacks the definition. During branch rollback, use only a disposable test character or first consume/remove that explicit item through reviewed local development data handling; do not bulk-delete inventory or quests.

If Brother's Errand completion fails because a synthetic test inventory is at the technical maximum, reduce only that test fixture and retry. Production players should not naturally reach this ceiling, but the failure must remain safe.

If a manual test closes or times out after acceptance succeeded, the existing correlated response and character refresh rules apply. Refresh authoritative character state rather than retrying automatically. A manual repeated acceptance is safe because accepted progress is returned before reveal requirements are checked.

If `dual_coin.png` changes unexpectedly, compare its current hash with the planning hash recorded below and restore it only from the user's original file or version-control copy after confirming with the user. Do not regenerate it.

The tracked but unrelated `client/public/assets/items/lifebloom_herb.png` remains outside implementation scope. Never modify or delete it as part of this feature, and never use a blanket `git add client/public/assets/items` when staging source work.


## Artifacts and Notes

Creation-time baseline on 2026-07-30, before commit `186080e`:

    $ git status --short
    ?? client/public/assets/items/dual_coin.png
    ?? client/public/assets/items/lifebloom_herb.png

    $ git diff --check
    <no output>

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test ./...
    ?   nahuin/server/cmd/game-server [no test files]
    ok  nahuin/server/internal/character
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/magic
    ok  nahuin/server/internal/persistence
    ok  nahuin/server/internal/protocol
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/spatial
    ok  nahuin/server/internal/transport
    ok  nahuin/server/internal/world

    $ cd client && npm test
    Test Files  34 passed (34)
    Tests       135 passed (135)

    $ cd client && npx tsc --noEmit
    <no TypeScript diagnostics; npm printed the existing unknown store-dir config warning>

    $ cd client && npm run build
    ✓ 825 modules transformed.
    ✓ built in 2.78s

The build reported the existing advisory that the approximately 699.90 kB main minified JavaScript chunk exceeds 500 kB. It is not a failure and bundle splitting is outside this plan.

Repository and asset baseline after commit `186080e` and before this review revision:

    $ git status --short
    <no output>

    $ git rev-parse --short HEAD
    186080e

    $ git ls-files client/public/assets/items/dual_coin.png client/public/assets/items/lifebloom_herb.png
    client/public/assets/items/dual_coin.png
    client/public/assets/items/lifebloom_herb.png

The images are already tracked. The second image is historical context, not implementation scope.

Recorded asset hashes:

    $ shasum -a 256 client/public/assets/items/dual_coin.png
    0f4d47dc2ce142dd086f9647cebaf2de579583d31be2968927b84ff2d857234b  client/public/assets/items/dual_coin.png

    $ shasum -a 256 client/public/assets/items/lifebloom_herb.png
    6c143bcf2ab0902066acd89f97ea2c5d2da4198c7262a4d10e2f455648b0ce07  client/public/assets/items/lifebloom_herb.png

Only the coin hash is a feature acceptance artifact. The herb hash documents the unrelated tracked baseline so accidental edits are easy to detect.

The relevant map facts at planning time are:

    isolated north-west hut center: (2,47), dirt, walkable
    isolated north-west hut door:   (2,45), dirt, walkable
    Crys:                           (30,31)
    Dual Wielding Instructor:       (31,31), dirt, walkable
    NPC body distance:              1.0
    combined radius:                0.70

The secure flow is:

    no coin + talk to instructor
      -> unavailable dialogue only

    complete Brother's Errand
      -> inventory +1 dual_coin
      -> quest completed
      -> +25 character XP

    coin + talk to instructor
      -> hidden offer, no mutation

    accept hidden lesson under world lock
      -> recheck inventory
      -> candidate inventory -1 dual_coin
      -> candidate journal + active lesson
      -> commit both or neither

    complete hidden lesson
      -> quest completed
      -> learn dual_wielding
      -> +25 character XP

Append concise test output, hash results, manual observations, and any changed decision here as implementation proceeds. Do not paste access tokens, credentials, authorization headers, or real character identifiers.

Milestones 1–3 implementation evidence on 2026-07-30:

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/character ./internal/content ./internal/questflow \
        ./internal/interaction ./internal/world ./internal/protocol
    ok  nahuin/server/internal/character
    ok  nahuin/server/internal/content
    ok  nahuin/server/internal/questflow
    ok  nahuin/server/internal/interaction
    ok  nahuin/server/internal/world
    ok  nahuin/server/internal/protocol

    $ cd client && npm test -- --run \
        src/game-new/ui/CharacterModal.test.ts \
        src/game-new/quests/questCompletionFormatting.test.ts \
        src/game-new/npcs/instructorVisuals.test.ts \
        src/game-new/npcs/questGiverVisuals.test.ts \
        src/game-new/ui/itemDetails.test.ts
    Test Files  5 passed
    Tests       18 passed

    $ cd client && npx tsc --noEmit
    <no TypeScript diagnostics>

    $ shasum -a 256 client/public/assets/items/dual_coin.png
    0f4d47dc2ce142dd086f9647cebaf2de579583d31be2968927b84ff2d857234b  client/public/assets/items/dual_coin.png

Final verification on 2026-07-30:

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go vet ./...
    <no diagnostics>

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test ./...
    12 package targets succeeded; cmd/game-server has no test files

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    12 package targets succeeded with no reported race; cmd/game-server has no test files

    $ cd client && npm test
    Test Files  36 passed (36)
    Tests       140 passed (140)

    $ cd client && npx tsc --noEmit
    <no TypeScript diagnostics>

    $ cd client && npm run build
    ✓ 827 modules transformed.
    ✓ built in 3.03s

    $ cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    <no output; map copies remain byte-identical>

    $ shasum -a 256 client/public/assets/items/dual_coin.png
    0f4d47dc2ce142dd086f9647cebaf2de579583d31be2968927b84ff2d857234b  client/public/assets/items/dual_coin.png

The build retained the existing non-failing large-chunk advisory. Both tracked item assets had empty working-tree and staged diffs. The authenticated manual walkthrough was not run because no disposable credentials or character were available.


## Interfaces and Dependencies

No new third-party dependency is required. Use the existing Go content, character, questflow, interaction, world, protocol, and transport packages; Vitest and TypeScript for client behavior; and the existing versioned character persistence path.

By the end of Milestone 1, `server/internal/content/quest.go` contains equivalent public definitions:

    type QuestRevealItemRequirementDefinition struct {
        ItemID              string
        RequiredQuantity    int
        ConsumeOnAcceptance bool
    }

    type QuestItemRewardDefinition struct {
        ItemID   string
        Quantity int
    }

    type QuestDefinition struct {
        QuestID                 string
        Title                   string
        Description             string
        QuestGiverID            string
        Requirements            []QuestRequirementDefinition
        RevealItemRequirements  []QuestRevealItemRequirementDefinition
        AcceptanceItemIDs       []string
        RewardExperience        int
        RewardItems             []QuestItemRewardDefinition
        RewardLearnedSkill      SkillID
    }

Exact Go field alignment is incidental; field names and meanings are normative. Registry getters and `All()` return detached copies of both new slices.

`server/internal/content/dialogue.go` extends the group:

    type QuestDialogueGroupDefinition struct {
        ID                     string
        QuestGiverID           string
        LessonSetIDs           []string
        OfferDialogueID        string
        AllCompletedDialogueID string
        UnavailableDialogueID  string
    }

Existing non-gated groups use and must retain the zero value for `UnavailableDialogueID`. A reveal-gated quest has exactly one set and one group; its group has exactly one set and a nonzero unavailable ID whose resolved dialogue satisfies the inert-page contract above.

`server/internal/questflow` exposes a pure helper with equivalent behavior:

    func MeetsQuestRevealItemRequirements(
        definition content.QuestDefinition,
        inventory []character.InventoryItem,
    ) bool

Do not make this helper mutate inventory. Acceptance consumption remains a world/character candidate mutation.

`server/internal/character/inventory.go` exposes an all-or-nothing removal by item ID, or an unexported equivalent used safely by world quest acceptance:

    func TakeInventoryItemQuantityByItemID(
        inventory *[]InventoryItem,
        itemID string,
        quantity int,
    ) (InventoryItem, bool)

It returns the removed quantity with the original stack instance ID. On false, the input slice is unchanged.

`interaction.Service.resolveQuestDialogue` receives enough player state to evaluate reveal items:

    func (service Service) resolveQuestDialogue(
        npcDefinition content.NPCDefinition,
        player world.RuntimePlayer,
    ) (protocol.NPCInteractionPayload, error)

The method is private; an equivalent signature is acceptable. Do not make content registries depend on world types.

By the end of Milestone 2, completion results and protocol contain equivalent additive fields:

    type QuestGrantedItemDelta struct {
        ItemID   string
        Quantity int
    }

    type QuestCompletionResult struct {
        ...
        GrantedItems []QuestGrantedItemDelta
    }

    type QuestRewardItemSummary struct {
        ItemID   string `json:"itemId"`
        Name     string `json:"name"`
        Quantity int    `json:"quantity"`
    }

    type QuestRewardSummary struct {
        Experience int                      `json:"experience"`
        Items      []QuestRewardItemSummary `json:"items"`
    }

    type QuestCompletedPayload struct {
        RequestID        string                   `json:"requestId"`
        Quest            QuestSummary             `json:"quest"`
        RewardExperience int                      `json:"rewardExperience"`
        GrantedItems     []QuestRewardItemSummary `json:"grantedItems"`
        NewlyCompleted   bool                     `json:"newlyCompleted"`
        LearnedSkill     *LearnedSkillSummary     `json:"learnedSkill,omitempty"`
    }

`QuestGrantedItemDelta` is an operation result, not an inventory row. It never has an instance ID and its quantity is the amount granted by this completion. Mirror the protocol fields in `client/src/shared/types.ts`. Keep arrays non-null on the wire and in Go result values.

Replace the optional completion dependency with an equivalent required signature:

    func (s *State) CompletePlayerQuest(
        playerID string,
        registry *content.Registry,
        questID string,
        now time.Time,
    ) (QuestCompletionResult, error)

Resolve the canonical quest through `registry.Quests()` inside the locked method and use `registry.Items()` for reward additions and realtime facts. A nil registry, missing quest, or missing reward item is an error with no mutation. Update every caller and test; do not retain the variadic optional item-registry path.

The following existing interfaces remain the authoritative integration points:

    character.AddInventoryQuantities
    character.LearnSkill
    content.NewDefaultRegistry
    questflow.ApplyActionFacts
    world.State.AcceptPlayerQuest
    world.State.CompletePlayerQuest
    interaction.Service.Resolve
    protocol.BuildQuestSummary
    protocol.BuildQuestCompletedMessage
    persistence.SupabaseRuntimeCharacterSaver.SaveRuntimeSnapshot
    persistence.SupabaseCharacterStore.LoadRuntimePlayerWithRevision
    transport.Server.handleAcceptQuest
    transport.Server.handleCompleteQuest

Do not add a second quest journal, client-owned eligibility calculation, local inventory mutation, or browser-authored reward definition. The browser presents only server-resolved content and server-confirmed results.


Revision note (2026-07-30 / Codex): Initial ExecPlan created after repository analysis and user discussion. It fixes the deliberately simple content, secure reveal and consumption semantics, completion item reward model, exact placements, provisional visuals, validation matrix, and deferred content-quality boundaries so implementation can proceed without unresolved design choices.

Revision note (2026-07-30 / Codex): Updated after external review and repository-state verification. The revision replaces stale untracked-asset instructions with the committed baseline, adds total and unique gated quest-to-set-to-group invariants plus inert unavailable-dialogue validation, defines completion rewards as instance-free deltas with a mandatory canonical registry, and upgrades persistence acceptance from projection inspection to two mocked save-and-reload checkpoints.

Revision note (2026-07-30 / Codex): Implemented all four milestones. The completed plan now records the secure reveal/accept transaction, atomic completion item rewards, canonical production content and placements, client projection, end-to-end and transport proof, two stateful persistence checkpoints, documentation updates, full verification totals, unchanged asset/map evidence, and the unavailable authenticated-browser limitation.
