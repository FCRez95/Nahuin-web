# Add action NPC healing and expand RookGuard Stage 2

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root.

This work follows the completed `.agent/03-instructor-npcs-skill-learning-quests.md`, `.agent/04-rookguard-stage2-instructor-village.md`, `.agent/05-content-source-composition-refactor.md`, and `.agent/06-rookguard-stage2-monster-lairs.md` ExecPlans. Those plans created the current instructors and dialogue system, extracted authored content into explicit sources, built the current village, and activated the runtime slime and wolf lairs. This document restates every part of that result needed for the new action-NPC and map work; an implementer must not need the earlier design conversation.

## Purpose / Big Picture

After this work, RookGuard Stage 2 contains its first action NPC: the Healer. An action NPC presents server-authored dialogue whose choices can request an immediate authoritative gameplay action without accepting or completing a quest. Speaking with the Healer introduces her service and asks whether the player wants to be healed. Choosing `Yes, please!` asks the server to restore the living player's HP to the authoritative calculated maximum, then advances to one short confirmation line. Choosing `No, thanks` closes the conversation entirely in the browser and performs no server mutation.

The Healer is free, unlimited, and has no cooldown or combat-state restriction. She restores HP only. The `heal` action does not restore mana, remove status effects, revive a player whose HP is zero, emit quest or skill action facts, directly mutate quest or skill progress, or write directly to persistence. Opening the Healer dialogue remains an ordinary NPC interaction and may satisfy a future explicitly authored `talk_to_npc` requirement targeting her. The existing save-and-leave snapshot already includes current HP, so healing becomes durable only through the same explicit save-and-leave boundary as other runtime character changes.

The action-NPC content is deliberately organized through a generic `actionContent()` source rather than a healer-specific source. The source owns only the Healer in this plan, but it is the authored home for future NPCs whose primary interaction is a direct action dialogue. The runtime command remains server-authoritative: the browser sends only a request ID, NPC ID, and authored action ID, never an HP amount or target value.

RookGuard Stage 2 also expands from a complete `41×41` square to a complete `50×50` square while keeping origin `(0,0)`, the southwest Crystal chamber, Stage 2 start, Crys, the west instructor huts, and every slime spawn position unchanged. The east instructor huts move three tiles east so exactly eight walkable columns separate west and east hut walls in the two instructor rows. A third pair of village huts is added to the north with only two complete walkable columns between their walls. Both northern huts move inward by the same three-tile amount from the instructor-row columns, remain centered at `y=41`, and use south-facing doors toward the village plaza centered at `y=31`. The Healer occupies the north-west hut and the north-east hut remains empty. A seventh, empty `5×5` hut sits in the extreme northwest with its west and north walls merged into the map boundary, mirroring the Crystal chamber's use of the southwest boundary at instructor-hut scale. The unchanged slime lair lies between the inhabited world and this isolated hut.

The wolf lair moves as far southeast as its existing five-slot cross geometry allows while remaining one full walkable tile inside the outer walls. Its three centers become `(43,2)`, `(47,2)`, and `(45,7)`. The Stage 2 population, lair controller, monster types, stable slot IDs, respawn delays, and open chase behavior remain unchanged.

A player can observe the finished behavior by entering Stage 2, walking through the expanded village with three rows of paired huts, speaking with the Healer at `(28,41)`, taking damage from a monster, choosing `Yes, please!`, seeing current HP become maximum, reading the confirmation line, and closing the dialogue with Continue. The player can decline without any server action, can save-and-leave to persist the healed HP, can visit both empty new huts, can cross the unchanged slime ground to the isolated northwest hut, and can follow the relocated one-tile branch to the southeast wolf ground.

## Progress

- [x] (2026-07-24 21:47Z) Read `.agent/PLANS.MD`, ExecPlans 03 through 06, the current content composition, NPC/dialogue/interaction/protocol/transport/client-controller paths, runtime HP and spell-healing code, NPC visuals, Stage 2 map tests, runtime placements, lair definitions, and active architecture/development documentation.
- [x] (2026-07-24 21:47Z) Reconciled the initial approved behavior: generic `actionContent()`, full HP-only healing, free/unlimited/no cooldown, no revival, a client-closed decline, a server-confirmed success page, eight complete columns between the instructor-row hut walls, unchanged west huts and slimes, southeast wolves, an empty border-sharing northwest hut, user-managed invalid saved positions, and the simple `Healer` presentation.
- [x] (2026-07-24 21:47Z) Prototyped the initial target geometry in memory. It produced 2,500 unique serialized cells, 312 blocked stone cells, 428 walkable dirt cells, 1,760 walkable grass cells, and all 2,188 walkable cells reachable from the unchanged Stage 2 start. The northern-pair revision below supersedes only its dirt/grass counts and five affected blueprint rows.
- [x] (2026-07-24 21:47Z) Verified the current baseline. All non-combat Go packages pass; all 23 client tests and TypeScript checking pass. The full Go sweep retains the four pre-existing weapon-lesson failures described in `Surprises & Discoveries`. The working tree was clean before this plan file was created.
- [x] (2026-07-24 21:47Z) Created this implementation-ready ExecPlan. No application code, map data, tests, active product/development documentation, database files, or character records were changed.
- [x] (2026-07-24 22:35Z) Revised the design after review so action dialogues have their own authored definitions, registry, protocol payloads, and client discriminant. Existing quest-dialogue definitions and registry remain quest-only; the two systems share only the resolved `ConversationModal` presentation.
- [x] (2026-07-24 22:54Z) Prototyped a first two-gap revision by anchoring the north-west hut and moving only the north-east hut. The equal-inward-movement correction below supersedes those coordinates, counts, and affected blueprint rows.
- [x] (2026-07-24 23:01Z) Corrected the northern pair symmetrically: moved the west hut three tiles east and the east hut three tiles west, placed their south doors at `(28,39)` and `(35,39)`, moved the Healer to `(28,41)`, and revalidated `stone=312`, `dirt=414`, `grass=1774`, and `reachable=2188`.
- [x] (2026-07-24 23:34Z) Resolved the final action-flow review: specified rendered inline failure behavior, removed initial dead-player rejection in favor of action-time validation only, exposed `NPCActionID.Valid()`, preserved normal NPC-interaction quest facts while excluding facts from `heal`, and made the confirmation page terminal with `AllowBack=false`.
- [x] (2026-07-24 23:46Z) Milestone 1: added canonical action IDs, the separate validated/defensively copied action-dialogue registry and authored Healer source, seven-field composition and cross-reference ownership, the three-way protocol/interaction discriminant, living/dead initial Healer resolution, Crys's current-services prose, separate TypeScript action-dialogue types, and focused coverage. The Healer remains unplaced and no action command exists.
- [x] (2026-07-24 23:55Z) Milestone 2: added locked action-time authorization and capped HP-only healing, validated success/failure wire messages, the focused WebSocket handler and zone broadcast, generic talk-fact preservation with no heal facts or persistence, the correlated client controller, action-dialogue modal adapter, local/remote vitals and positive-only floating text, and focused server/client coverage. The Healer remains unplaced.
- [x] (2026-07-25 00:00Z) Milestone 3: deterministically generated and byte-synchronized the complete `50×50` map, proved exact terrain/order/reachability/body geometry, moved east huts/instructors and wolf crosses, added both northern huts and the isolated northwest hut, activated the Healer at `(28,41)`, added her procedural visual, passed focused server/client gates, and started the real seven-NPC/thirty-monster server with HTTP 200 health.
- [x] (2026-07-25 00:08Z) Milestone 4 automated/documentation portion: updated the active architecture and development guides; passed formatting, vet, focused race, client test, TypeScript, production-build, map-copy, stale-coordinate, and diff-hygiene gates; and confirmed the full Go sweep retains exactly the four recorded combat failures with no new failure.
- [x] (2026-07-25 00:29Z) Milestone 4 authenticated walkthrough: the user entered the real world and confirmed the complete remaining checklist works perfectly, including decline, positive and full-HP healing, terminal confirmation/closure, combat-state boundaries, save-and-leave persistence, responsive presentation, expanded-map traversal, and authoritative wall collision.

## Surprises & Discoveries

- Observation: The current NPC model has only quest-dialogue and information-dialogue interaction types.
  Evidence: `server/internal/content/npc.go::NPCInteractionType` accepts only `quest_dialogue` and `information_dialogue`; `server/internal/interaction/service.go::Resolve`, `server/internal/protocol/npc_messages.go::validateNPCInteractionPayload`, and `client/src/game-new/npcs/NPCController.ts::applyStarted` have the same two-way discrimination. The Healer is therefore a small interaction-system extension, not only another authored NPC.

- Observation: The current dialogue page pattern is useful, but its authored actions and local navigation are quest-specific.
  Evidence: `DialogueActionDefinition` requires a quest action and quest ID, `DialogueNavigationDefinition` requires a quest ID, and validation accepts only `accept_quest` or `complete_quest`. These are domain constraints, not incidental fields. The action system should therefore use separate authored and wire types while adapting both resolved dialogue families into the existing modal presentation.

- Observation: The conversation modal already supports a choice that closes the conversation entirely in the client.
  Evidence: `client/src/game-new/ui/ConversationModal.ts::ConversationChoice` contains `closesConversation`, and `choose` calls `complete` when it is true. The new action-dialogue payload can expose that field without widening the current quest payload, so the decline path needs a new adapter but no new modal behavior.

- Observation: A success page can remain wholly client-navigated after an authoritative action response.
  Evidence: quest choices already carry a server-authored `SuccessPageIndex`, and `NPCController` advances only when the correlated quest command succeeds. The Healer can use the same contract: `Yes, please!` has success page index `1`; the action result resolves the choice; page 1 contains the one-line confirmation; its ordinary Continue button closes locally.

- Observation: Opening a dialogue and performing its action are two distinct authority boundaries.
  Evidence: `interact_npc` validates and resolves a point-in-time conversation, then the client can keep that modal open. A monster can damage or kill the player after opening, and a modified client can send an action without opening any modal. The action command must therefore re-read the player and NPC and revalidate binding, action ownership, zone, range, and living state in the same world-locked operation that changes HP.

- Observation: Returning `false` from a modal choice does not display an inline error.
  Evidence: `ConversationModal.choose` catches thrown errors and renders their messages, but `shouldAdvance === false` only redraws the same page. Existing quest dialogue already converts a current failed quest command into a thrown user-facing error. The action-dialogue adapter must do the same after `NPCActionController.perform` returns `false`; stale or destroyed conversations may return `false` silently because they are no longer eligible to render feedback.

- Observation: Initial dead-player rejection is unnecessary for authority and conflicts with the planned future death-screen flow.
  Evidence: `PerformNPCAction` must validate `CurrentHP > 0` under the same lock as healing whether the player was already dead when the dialogue opened or died while it remained open. Allowing initial dialogue resolution does not permit revival; selecting `Yes, please!` still receives `player_dead`. A future blocking death modal will prevent ordinary interaction in the client and is deliberately deferred.

- Observation: Every currently validated `interact_npc` request emits the generic NPC-interaction quest fact before dialogue resolution.
  Evidence: `handleInteractNPC` calls `ApplyPlayerQuestActionFacts` with `ActionFactNPCInteraction`, and `talk_to_npc` requirements match the target NPC ID regardless of interaction type. Action dialogues should preserve that generic meaning. Only the later `perform_npc_action` command emits no quest or skill fact.

- Observation: An unspecified `AllowBack` permits returning from the confirmation page.
  Evidence: `ConversationModal` creates Back on every page after page zero unless `allowBack === false`. The Healer confirmation is terminal, so its authored page must explicitly set `AllowBack=false`.

- Observation: The existing spell-heal path already defines the safe cap behavior.
  Evidence: `server/internal/combat/spell_combat.go::processPreparedHealSpellCastLocked` calculates authoritative maximum HP, clamps healing to missing HP, applies zero healing when HP is already at or above maximum, and never reduces above-maximum HP. The Healer should preserve this behavior without pretending to cast a spell, consume mana, start a cooldown, or award magic progress.

- Observation: Current HP already belongs to the complete durable character projection.
  Evidence: `world.RuntimePlayer.CurrentHP`, `persistence.SaveRuntimePlayer`, and `save_runtime_character_state` already load and save current HP. The action changes only runtime state; save-and-leave persists it with the rest of the projection. No schema, RPC, or migration change is required.

- Observation: The current client can update local and remote player vitals independently of a full scene replacement.
  Evidence: `GameScene.updatePlayerVitals`, `GameScene.updateRemotePlayerVitals`, and the spell-result path already update health displays and floating healing text. A zone-visible NPC action success can therefore synchronize the healed player without misusing `player_moved` or `spell_result`.

- Observation: A request ID is currently a correlation mechanism, not a durable idempotency ledger.
  Evidence: quest and NPC controllers generate request IDs to match pending responses and handle timeouts, while the server relies on the underlying quest transition for idempotence. Healing is naturally idempotent because repeated execution can only move HP toward the same calculated cap. Future action NPCs that spend currency or transfer items must add their own replay/durability contract rather than assuming this plan's request ID is sufficient.

- Observation: Runtime NPC placement is intentionally separate from immutable NPC content.
  Evidence: content definitions contain identity, visuals, interaction type, and interaction content; `server/internal/world/state_npcs.go::defaultNPCPlacements` supplies zone and position. Milestones 1 and 2 can install and test the Healer definition while leaving her unplaced, which keeps production behavior unchanged until the target map exists.

- Observation: Production startup validates canonical NPCs before initializing monster lairs.
  Evidence: `transport.NewServer` calls `InitializeNPCs` after maps load, and `cmd/game-server/main.go` initializes default lairs afterward. The target map must exist before the Healer placement or southeast wolf slots become production requirements.

- Observation: North is increasing world `y`, so southeast means high `x` and low `y`.
  Evidence: the client renders world coordinates through the existing inverse-y stage transform. On a `50×50` map with blocked walls at `x/y=0/49`, a five-cell cross centered at `(47,2)` reaches the furthest legal east and south slots `(48,2)` and `(47,1)`.

- Observation: Expanding a complete `41×41` map to `50×50` turns the old `x=40` and `y=40` boundaries into interior terrain.
  Evidence: every coordinate is explicitly serialized. The target generator must rebuild all 2,500 cells from rules rather than append rows/columns to the old JSON or preserve the old boundary as an accidental internal wall.

- Observation: Equal inward movement and south-facing doors change terrain classifications even though hut size, stone count, and total walkability stay fixed.
  Evidence: the northern huts occupy `x=26..30,y=39..43` and `x=33..37,y=39..43`, their doors are `(28,39)` and `(35,39)`, and the access lane lies immediately south at `y=38..39`. Replaying the ordered rules yields `stone=312`, `dirt=414`, `grass=1774`, exactly two walkable gap columns `x=31..32`, and all 2,188 walkable cells reachable.

- Observation: Moving and adding hut walls can invalidate an arbitrary Stage 2 coordinate that was previously walkable.
  Evidence: the east hut walls move onto former grass/road cells, and the new northern huts occupy former open terrain. Current development characters are disposable, and prior map work established that coding agents do not inspect, query, relocate, delete, or recreate character records. This plan retains that policy.

- Observation: The follow-up slime-health commit did not restore a green full Go baseline.
  Evidence: `server/internal/content/monster.go` currently gives slimes 30 HP, but `go test ./...` still fails only the four `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` weapon subtests because their shared slime dies before scripted damaging hit six. All other Go packages pass. This plan must preserve and report that exact known baseline rather than silently changing monster balance or unrelated combat tests.

- Observation: Final automated validation preserved the recorded baseline exactly.
  Evidence: `gofmt -l cmd internal` and `go vet ./...` produced no output; the five focused race packages passed; all packages outside `internal/combat` passed; and `internal/combat` retained only the axe, sword, club, and distance action-six failures under `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts`. Client validation passed 13 files and 31 tests, TypeScript checking, and the Vite production build with only the known large-chunk warning.

- Observation: The available local-browser session cannot complete the authenticated acceptance path without user participation.
  Evidence: the server loaded Supabase character authorization, the client rendered the real `Enter the world` login/create-account UI, and the in-app browser exposed no other or previously authenticated tab/session. Creating an account or supplying credentials is outside this implementation task, so no manual map, heal, save-and-leave, or narrow-viewport result is claimed.

- Observation: User participation completed the authenticated acceptance path without sharing credentials.
  Evidence: after entering the world, the user first confirmed successful Healer recovery, then ran the remaining explicit manual checklist and reported that every item worked perfectly. This covers local decline, repeated full-HP healing, terminal Continue/no-Back behavior, healing during combat without mana/effect mutation, save-and-leave persistence, desktop/narrow presentation, expanded-map exploration, and predicted/authoritative wall agreement.

## Decision Log

- Decision: Add `actionContent()` as the fourth explicit production content source.
  Rationale: The Healer is the first direct-action NPC, but future action NPCs need a shared authored home. Organizing by interaction family matches `informationContent()` and `instructorContent()` without making `registry.go` author feature prose.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Add `action_dialogue` as a first-class NPC interaction type backed by a separate `ActionDialogueRegistry`.
  Rationale: Quest dialogue actions and navigation encode quest invariants. Action NPCs need a smaller domain model with direct action IDs, local navigation, and local close choices. Keeping their authored definitions, validation, and wire payloads separate prevents either interaction family from acquiring invalid states.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Keep the existing `DialogueDefinition`, `DialogueActionDefinition`, `DialogueNavigationDefinition`, and `DialogueRegistry` quest-only and unchanged.
  Rationale: The useful reuse boundary is the resolved browser presentation, not the server content model. Action dialogues will have parallel page and choice types and will be adapted into the existing `ConversationModal`, avoiding duplicated UI without coupling unrelated domain semantics.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Represent a direct gameplay choice with an `ActionDialogueActionDefinition` containing canonical action ID `heal`, without a nested action-type discriminator.
  Rationale: Membership in an action dialogue already establishes the semantic family, so a second `npc_action` tag would be redundant. The browser still sends only the canonical action ID; it never sends an amount, maximum, player ID, spell ID, or arbitrary mutation.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Send a second `perform_npc_action` command when `Yes, please!` is selected.
  Rationale: Merely opening the dialogue must not heal. The second command provides an explicit authoritative consent boundary and allows the server to revalidate state at the moment of mutation.
  Date/Author: 2026-07-24 / Codex.

- Decision: Revalidate the action and mutate HP together under the world lock.
  Rationale: The player may have moved, changed zone, died, disconnected, or submitted a forged action after the initial conversation. One locked operation prevents a check/mutation race and proves that the named action belongs to the named action NPC.
  Date/Author: 2026-07-24 / Codex.

- Decision: Do not reject dead players during initial Healer dialogue resolution; reject them only when `heal` is performed.
  Rationale: Action-time validation already covers both a player who was dead before opening and one who died while the modal was open. The future client death screen and revival behavior are separate work, and this plan should not add a redundant interaction error path for them.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Expose `NPCActionID.Valid()` and keep canonical validity separate from NPC ownership.
  Rationale: Transport and content need a shared answer to whether `heal` is a recognized action ID, while `NPCOffersAction` must separately prove that the named action NPC actually authored that action. This matches the existing `SkillID.Valid()` convention without weakening world-level revalidation.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Treat the action request ID as client correlation only.
  Rationale: Healing is naturally repeatable and capped. Building a durable generic replay ledger for future purchases or transfers would be a separate persistence/concurrency feature; future non-idempotent actions must not assume this request ID provides it.
  Date/Author: 2026-07-24 / Codex.

- Decision: Broadcast successful healing to the current zone and return failures only to the requester.
  Rationale: Nearby clients already display player health and must not retain stale vitals. The correlated requester also uses the success to advance its dialogue, while other clients update only the healed player's presentation.
  Date/Author: 2026-07-24 / Codex.

- Decision: Restore only missing HP up to the calculated maximum, never lower above-maximum HP, and allow zero-amount success at full health.
  Rationale: This matches existing spell-heal cap semantics. The service remains harmlessly repeatable and does not become a damage path in edge cases.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Reject healing at zero HP and do not restore mana, clear effects, add a cooldown, charge a price, or gate on combat.
  Rationale: These are the user's explicit first-version boundaries. Revival, economy, cleansing, and combat-state rules require separate product decisions.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Keep both completion paths client-owned after server-authored semantics arrive.
  Rationale: `No, thanks` carries `closesConversation=true` and performs no command. A successful heal routes to terminal page 1 with `AllowBack=false`, whose ordinary Continue button closes the modal. The server never emits a “close modal” instruction.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Preserve the ordinary NPC-interaction quest fact when the Healer dialogue opens, but emit no quest or skill fact from `heal`.
  Rationale: A future authored `talk_to_npc` requirement targeting the Healer should behave like the same requirement for any other NPC. Healing itself remains outside quest and skill progression.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Convert a current failed `perform` result into a thrown user-facing error in `showActionDialogue`.
  Rationale: `ConversationModal` renders thrown errors inline but treats `false` only as a silent instruction not to advance. Stale or destroyed conversations may still return `false` silently because no current modal should be changed.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Use the simple player-facing name and label `Healer` with the existing procedural token presentation style.
  Rationale: Detailed NPC identity, art, and prose will be refined later. This plan needs a clear, tested visual and name without introducing an asset pipeline.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Expand Stage 2 to a complete `50×50` map with origin zero and preserve the chamber, start, Crys, west huts, west instructors, and slime slots.
  Rationale: New space is added north and east while established southwest and western village anchors stay stable.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Keep the two west instructor-hut bounds `x=23..27` and move their paired east hut bounds to `x=36..40`.
  Rationale: In the two instructor rows, the intervening columns `x=28..35` are exactly eight complete walkable columns. West instructor coordinates remain unchanged; east instructors move only three tiles.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Add the third village row at `y=39..43` with the north-west hut at `x=26..30` and the north-east hut at `x=33..37`, place the Healer at `(28,41)`, and leave `(35,41)` empty.
  Rationale: Starting from the instructor-row columns `x=23..27` and `x=36..40`, both northern huts move exactly three tiles toward one another. Their centers remain equally placed around the pair's original horizontal midpoint, columns `x=31..32` form the requested two-tile gap, and both hut centers share `y=41`, ten tiles north of the plaza center at `y=31`.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Put both northern entrances in their south walls at `(28,39)` and `(35,39)`.
  Rationale: North is increasing `y`, so the minimum-`y` wall faces south toward the village center. A shared access lane at `x=28..35,y=38..39` connects both doors to the existing central trunk without side-facing entrances.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Add an empty isolated hut at `x=0..4,y=45..49` with south door `(2,45)` and no dirt road to it.
  Rationale: Its west and north walls share the outer boundary exactly as the Crystal chamber shares southwest boundaries, while open grass and the unchanged slime ground make it isolated and protected without adding an enclosure or invisible rule.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Move wolf centers to `(43,2)`, `(47,2)`, and `(45,7)` while retaining their IDs, cross shape, population, and timers.
  Rationale: This translates the current triangular arrangement to the furthest southeast position whose outer slots remain on walkable cells one tile inside the boundary.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Retain the established user-managed policy for any saved coordinate invalidated by new hut walls.
  Rationale: No character migration, inspection, relocation, recovery write, or deletion belongs in this content/map feature. Only the user handles disposable records outside the plan.
  Date/Author: 2026-07-24 / User and Codex.

- Decision: Leave the authenticated walkthrough visibly pending rather than create an account or handle login credentials.
  Rationale: Source implementation and automated validation do not authorize a new external account or credential transmission. The real login gate is healthy, but only the user can supply the missing authenticated session safely.
  Date/Author: 2026-07-24 / Codex.

## Outcomes & Retrospective

The implementation and every non-authenticated validation step are complete. The default immutable catalog contains the separately modeled Healer action dialogue, and the live world contains seven NPCs including the Healer at `(28,41)`. `perform_npc_action` revalidates the bound player, NPC, offered action, zone, range, and living state under the world lock; restores HP only to the calculated maximum; calls no persistence or quest/skill fact path; broadcasts authoritative vitals within the zone; and returns correlated success or requester-only failure. The browser shares the existing conversation presentation while retaining a distinct action-dialogue discriminant, closes decline locally, renders the exact inline failure, advances only the matching requester, shows positive healing text only for a positive amount, and makes the success page terminal.

Stage 2 is the delivered complete, byte-identical server/client `50×50` map: 2,500 ordered cells, `stone=312`, `dirt=414`, `grass=1774`, and all 2,188 walkable cells reachable. The six-hut village, empty isolated northwest hut, seven canonical NPC placements, unchanged slime crosses, southeast wolf crosses, entrances, gaps, approaches, and lack of body overlap are independently asserted in tests. Architecture and development documentation now describe the delivered authority boundary, map, population, and Healer smoke path.

Final automation passed formatting, vet, focused race testing, every non-combat Go package, 13 client test files / 31 tests, TypeScript, production build, synchronized-map comparison, stale-coordinate audit, and diff hygiene. The only red Go results remain the four pre-existing weapon-lesson action-six combat subtests. The real authorized server and client started and rendered the login UI, after which the user entered the world and confirmed every remaining desktop/narrow gameplay, map/collision, dialogue, repeated-heal, combat-boundary, and save-and-leave persistence check works perfectly. All four milestones and the full acceptance path are complete. No account, credential, character record, database schema, or persistence API was created or changed by Codex.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript/Pixi client under `client/src/game-new` renders maps and entities, presents HTML dialogue, and sends player intents. The Go server under `server/internal` owns immutable content, authoritative runtime state, NPC interaction resolution, combat, movement, and persistence boundaries. Supabase stores durable character projections, but this plan adds no database work.

An action NPC is an NPC whose server-authored action dialogue contains a choice that requests an immediate gameplay mutation other than quest acceptance or completion. An action dialogue is an `ActionDialogueDefinition` referenced directly by that NPC and stored separately from quest dialogues. A canonical action ID is a stable server-known identifier such as `heal`; it selects fixed server behavior but carries no client-authored magnitude or target data. Correlation means matching one response to one pending browser request. It is not the same as durable replay protection or idempotency.

Immutable content lives in `server/internal/content`. `server/internal/content/registry.go::NewDefaultRegistry` now explicitly composes four sources: Gateway Crystal, information, instructors, and actions. `contentDefinitions` carries quests, NPCs, quest dialogues, dialogue sets, dialogue groups, information dialogues, and action dialogues. `actionContent()` is the explicit fourth source; there is no mutable global registration system, `init`, reflection, filesystem discovery, or plugin loading.

`server/internal/content/dialogue.go` owns the quest-only `DialogueDefinition`, pages, choices, quest actions, navigation, registry copying, and validation. Leave those types and `DialogueRegistry` unchanged. Add `server/internal/content/action_dialogue.go` for the parallel, deliberately smaller `ActionDialogueDefinition` family and `ActionDialogueRegistry`. The two content models may reuse private limits or validation helpers where that improves consistency, but neither embeds the other and action content does not enter `DialogueRegistry`.

`server/internal/content/npc.go::NPCDefinition` carries body radius, interaction distance, visual ID, interaction type, and interaction content ID. Add `NPCInteractionTypeActionDialogue`. Its `InteractionContentID` points directly to one action-dialogue ID in `ActionDialogueRegistry`, unlike a quest NPC whose content ID points to a quest-dialogue group in `DialogueRegistry`.

`server/internal/interaction/service.go` validates initial NPC identity, zone, and range and resolves the appropriate payload. Add action-dialogue resolution by looking up the direct definition through `Registry.ActionDialogues()` with no quest-state variant, then convert it with a dedicated protocol adapter. Do not add an initial dead-player rejection: a dead player may resolve the dialogue, but `PerformNPCAction` rejects `heal` at action time. The later death-screen modal, revival penalties, and revival actions are outside this plan. Quest and information NPC behavior remains unchanged.

`server/internal/world/state_npcs.go` owns runtime NPC placement and provides player/NPC copies. Add the Healer's final placement only after the `50×50` map exists. Add the world-locked action mutation in a separate `server/internal/world/state_npc_actions.go` so dialogue presentation and authoritative state mutation remain distinct.

`server/internal/transport/websocket.go` dispatches inbound message types. `websocket_handlers.go` currently implements interaction, quest acceptance/completion, movement, equipment, magic, and persistence commands. Add the focused NPC action handler in `server/internal/transport/websocket_npc_actions.go` rather than further enlarging the already broad handler file.

`server/internal/protocol/npc_messages.go` contains interaction and quest-dialogue payloads. Add separate resolved action-dialogue payload types and an `ActionDialogueToPayload` converter there; do not add action fields or close semantics to the existing quest payload types. Put perform/success/failure command messages in `server/internal/protocol/npc_action_messages.go` so generic NPC action results do not become quest or spell messages.

`client/src/game-new/npcs/NPCController.ts` starts conversations and maps resolved quest and action dialogue into `ConversationModal`. `QuestController` separately owns quest command correlation. `client/src/game-new/npcs/NPCActionController.ts` owns direct action request IDs, one pending action, timeout behavior, late authoritative success handling, and local/remote vitals application. The separate `showActionDialogue` adapter maps `ResolvedActionDialogue` choices into the existing modal and delegates choices with `action.actionId` to `NPCActionController`. Existing quest mapping remains quest-only.

`ConversationModal` already honors `closesConversation`. Project that field only through the new action-dialogue Go protocol and TypeScript types into the existing `ConversationChoice`; do not modify quest payloads or add imperative close messages from the server.

The Healer presentation matches instructor tokens without treating her as an instructor. `client/src/game-new/npcs/NPCSceneController.ts` uses `actionNPCVisuals.ts` for her teal circular token and label and retains `instructorVisuals.ts` for instructors; genuinely unsupported visuals still use the magenta fallback.

The Stage 2 map has two byte-identical `50×50` copies: `server/data/maps/rookguard_zone2.json` is authoritative for server collision and `client/public/maps/rookguard_zone2.json` is delivered to the browser. The implemented map contains 2,500 sorted cells and was generated deterministically before the server copy was copied byte-for-byte to the client. Never hand-edit the two cell lists independently.

Runtime NPC placement is in `server/internal/world/state_npcs.go`. At the beginning of this work the canonical positions are:

    Stage 2 start                       (6,4)
    Gateway Crystal                    (6,6)
    Melee Weapons Instructor           (25,27)
    Ranged Weapons Instructor          (35,27)
    Crys                               (30,31)
    Essencial Skills Instructor        (25,34)
    Effective Combat Instructor        (35,34)

The west side, Crys, Crystal, and start remain unchanged; Ranged and Effective are at `x=38`; the Healer is at `(28,41)`.

`server/internal/world/monster_lairs.go::DefaultRookGuardMonsterLairs` returns two process-owned lairs. Each lair has three locations, each location owns five stable slots in a cross, and each slot respawns after ten seconds. Keep every slime definition unchanged. Change only the three wolf centers. The action-NPC work must not alter monster stats, AI, death, loot, quest facts, or population lifecycle.

The working tree may contain unrelated user changes during implementation. Inspect and preserve them. Never reset, discard, query, relocate, delete, or recreate unrelated files or persisted characters.

## Target Action-NPC Contract

In `server/internal/content/npc_action.go`, define:

    type NPCActionID string

    const NPCActionIDHeal NPCActionID = "heal"

Expose:

    func (id NPCActionID) Valid() bool

It accepts only currently implemented canonical action IDs. Adding another action in the future requires an explicit code/content addition; unknown strings fail content construction and runtime requests. This exported method mirrors `SkillID.Valid()` and lets content, protocol, and transport share one canonical-ID check. It does not prove that a particular NPC offers the action; `Registry.NPCOffersAction` owns that separate authorization check.

Leave `server/internal/content/dialogue.go`, `DialogueDefinition`, `DialoguePageDefinition`, `DialogueChoiceDefinition`, `DialogueActionDefinition`, `DialogueNavigationDefinition`, and `DialogueRegistry` quest-only. Do not add `heal`, `npc_action`, or `ClosesConversation` to them.

Create `server/internal/content/action_dialogue.go` with a separate authored model:

    type ActionDialogueActionDefinition struct {
        ActionID         NPCActionID
        SuccessPageIndex *int
    }

    type ActionDialogueNavigationDefinition struct {
        NextPageIndex int
    }

    type ActionDialogueChoiceDefinition struct {
        ChoiceID           string
        Label              string
        Action             *ActionDialogueActionDefinition
        Navigation         *ActionDialogueNavigationDefinition
        ClosesConversation bool
    }

    type ActionDialoguePageDefinition struct {
        Text      string
        AllowBack *bool
        Choices   []ActionDialogueChoiceDefinition
    }

    type ActionDialogueDefinition struct {
        ID          string
        SpeakerName string
        Pages       []ActionDialoguePageDefinition
    }

    type ActionDialogueRegistry struct {
        actionDialogues   map[string]ActionDialogueDefinition
        actionDialogueIDs []string
    }

Provide `NewActionDialogueRegistry`, `Get`, and `All`. Constructor and accessors make defensive copies of pages, choices, `AllowBack`, and `SuccessPageIndex`; `All` is stable by sorted action-dialogue ID. Use the existing dialogue byte/count limits through shared unexported helpers or constants where appropriate, but keep the exported content types independent. An action dialogue has no quest ID, action-type discriminator, task-status block, quest set, quest group, variant, or placeholder replacement.

Validate nonempty bounded IDs, speaker names, page text, choice IDs, and labels; one through sixteen pages; no more than eight choices per page; unique choice IDs within a page; valid page indexes; and valid canonical action IDs. Each choice has exactly one semantic kind: `Action`, `Navigation`, or `ClosesConversation=true`. An action carries no navigation and may carry one in-range success page. Navigation carries one in-range next page. A close choice has neither action nor navigation.

In `server/internal/content/npc.go`, add:

    NPCInteractionTypeActionDialogue NPCInteractionType = "action_dialogue"

Extend `contentDefinitions` with `actionDialogues []ActionDialogueDefinition`, merge that seventh field in `mergeContentDefinitions`, and add it as the final argument to `NewRegistry` after information dialogues:

    func NewRegistry(
        questDefinitions []QuestDefinition,
        npcDefinitions []NPCDefinition,
        dialogueDefinitions []DialogueDefinition,
        dialogueSetDefinitions []DialogueSetDefinition,
        dialogueGroupDefinitions []QuestDialogueGroupDefinition,
        informationDialogueDefinitions []InformationDialogueDefinition,
        actionDialogueDefinitions []ActionDialogueDefinition,
    ) (*Registry, error)

Update every direct constructor call with an explicit final `nil` where it has no action dialogues. `Registry` gains `actionDialogues *ActionDialogueRegistry`, construction through `NewActionDialogueRegistry`, and:

    func (registry *Registry) ActionDialogues() *ActionDialogueRegistry

Update aggregate cross-reference validation so:

- an action NPC's content ID resolves directly in `ActionDialogueRegistry`;
- that action dialogue contains at least one action choice;
- every action in it is a valid NPC action;
- a requested action is considered offered only if it appears in the action NPC's referenced action dialogue.

Quest dialogue sets and groups retain their current validation unchanged. Cross-family states such as an action dialogue containing quest semantics or a quest group containing NPC-action semantics are unrepresentable because the authored types and registries are separate.

Expose this read-only aggregate helper:

    func (registry *Registry) NPCOffersAction(
        npcID string,
        actionID NPCActionID,
    ) bool

The helper validates the NPC's `action_dialogue` type, resolves its content ID through `ActionDialogueRegistry`, and scans that definition for the action ID. Transport/world code must not reimplement an ad hoc scan.

Keep `DialogueActionPayload`, `DialogueChoicePayload`, `DialoguePagePayload`, `ResolvedDialoguePayload`, and `DialogueToPayload` unchanged for quest interactions. Add parallel resolved action-dialogue protocol shapes:

    type ActionDialogueActionPayload struct {
        ActionID content.NPCActionID `json:"actionId"`
    }

    type ActionDialogueChoicePayload struct {
        ChoiceID           string                       `json:"choiceId"`
        Label              string                       `json:"label"`
        Action             *ActionDialogueActionPayload `json:"action,omitempty"`
        NextPageIndex      *int                         `json:"nextPageIndex,omitempty"`
        ClosesConversation bool                         `json:"closesConversation,omitempty"`
    }

    type ActionDialoguePagePayload struct {
        Text      string                        `json:"text"`
        AllowBack *bool                         `json:"allowBack,omitempty"`
        Choices   []ActionDialogueChoicePayload `json:"choices,omitempty"`
    }

    type ResolvedActionDialoguePayload struct {
        ActionDialogueID string                      `json:"actionDialogueId"`
        SpeakerName      string                      `json:"speakerName"`
        Pages            []ActionDialoguePagePayload `json:"pages"`
    }

Add `ActionDialogueToPayload(ActionDialogueDefinition) (ResolvedActionDialoguePayload, error)`. It converts an action's `SuccessPageIndex` or a navigation's `NextPageIndex` to the choice payload's `nextPageIndex`, preserves local-close choices, and rejects impossible/malformed semantics defensively.

Extend `NPCInteractionPayload` with:

    ActionDialogue *ResolvedActionDialoguePayload `json:"actionDialogue,omitempty"`

Validation requires exactly the branch matching the discriminant: `quest_dialogue` has only `dialogue`, `action_dialogue` has only `actionDialogue`, and `information_dialogue` has only `information`.

Mirror the separate shapes in TypeScript. Model `NPCInteraction` as:

    | { type: "quest_dialogue"; dialogue: ResolvedDialogue }
    | { type: "action_dialogue"; actionDialogue: ResolvedActionDialogue }
    | { type: "information_dialogue"; information: InformationDialogue }

`ResolvedActionDialogue` has its own page, choice, and `{actionId: NPCActionId}` action types. A close-only action-dialogue choice has neither action nor next page and has `closesConversation:true`. Do not expand the existing quest `DialogueChoiceAction` union.

The inbound action command is:

    type PerformNPCActionPayload struct {
        RequestID string              `json:"requestId"`
        NPCID     string              `json:"npcId"`
        ActionID  content.NPCActionID `json:"actionId"`
    }

The client sends it under message type `perform_npc_action`. As with existing commands, the player identity comes only from the bound connection; there is no client-authored `playerId`.

For this command, an empty or oversized request/NPC/action field is `invalid_payload`. A nonempty, bounded but noncanonical action ID for which `NPCActionID.Valid()` returns false is `action_unavailable`. A canonical ID that the named NPC does not offer is also `action_unavailable`. The handler may reject these cases early, but `PerformNPCAction` must still repeat canonical validity, NPC type, dialogue membership, and player-state checks under the world lock.

Successful healing uses:

    type NPCHealingResultPayload struct {
        Amount    int `json:"amount"`
        CurrentHP int `json:"currentHp"`
        MaxHP     int `json:"maxHp"`
    }

    type NPCActionSucceededPayload struct {
        RequestID string                   `json:"requestId"`
        PlayerID  string                   `json:"playerId"`
        NPCID     string                   `json:"npcId"`
        ActionID  content.NPCActionID      `json:"actionId"`
        Healing   *NPCHealingResultPayload `json:"healing,omitempty"`
    }

The message type is `npc_action_succeeded`. For `actionId:"heal"`, `healing` is required and no unrelated result field exists. Build the message through a validating constructor. Broadcast it to the healed player's zone so every client can update that player's vitals; only the client whose pending request ID, local player ID, NPC ID, and action ID all match advances a dialogue.

Failure uses `npc_action_failed` with request ID, NPC ID, action ID, and one reason:

    invalid_payload
    player_not_in_world
    npc_not_found
    action_unavailable
    wrong_zone
    out_of_range
    player_dead

Failures go only to the requester and never alter dialogue page state automatically.

Keep the existing `interact_npc` quest-fact stage unchanged for action dialogues: after ordinary identity/zone/range validation, opening the Healer dialogue emits `ActionFactNPCInteraction` just like opening any other NPC interaction. Because no current quest targets the Healer, this changes no current quest. A future explicitly authored `talk_to_npc` requirement may match it. The separate `perform_npc_action` path emits no quest or skill fact and does not call `ApplyPlayerQuestActionFacts`.

Add one world-locked operation:

    func (s *State) PerformNPCAction(
        playerID string,
        npcID string,
        actionID content.NPCActionID,
        registry *content.Registry,
        now time.Time,
    ) (NPCActionResult, error)

Define the detached result:

    type NPCActionHealingResult struct {
        Amount    int
        CurrentHP int
        MaxHP     int
    }

    type NPCActionResult struct {
        PlayerID string
        ZoneID   string
        NPCID    string
        ActionID content.NPCActionID
        Healing  *NPCActionHealingResult
    }

Define sentinel errors for unavailable registry/action, missing player, missing NPC, wrong zone, out of range, and dead player so transport maps failures without parsing strings. Under one lock, require a non-nil registry, bound live player, runtime NPC, immutable NPC definition, `action_dialogue` interaction type, offered action membership, matching zone, authoritative distance within the NPC's interaction distance, and `CurrentHP > 0`. For `heal`, calculate `PlayerFinalBattleStats(player, now.UnixMilli()).MaxHP`, set `amount=max(0,maxHP-currentHP)`, add only that amount, and return the final values. Do not clear effects, mana, targets, combat state, prepared spells, cooldowns, or quests. Do not call persistence.

Unknown or unoffered actions fail before mutation. Every error path leaves the player byte-for-byte/deep-equal unchanged. A repeated successful heal at maximum returns amount zero and the same vitals.

## Target Healer Content

Create `server/internal/content/action_content.go`. It owns:

    NPCIDRookGuardHealer             = "rookguard_healer"
    ActionDialogueIDRookGuardHealer  = "rookguard_healer_dialogue"

The field alignment is incidental; run `gofmt`. `actionContent()` returns exactly zero quests, one NPC, zero quest dialogues, zero dialogue sets, zero dialogue groups, zero information dialogues, and one action dialogue. Add it explicitly after `instructorContent()` in `NewDefaultRegistry`.

The NPC definition is:

    NPCID:               rookguard_healer
    Name:                Healer
    BodyRadius:          0.35
    InteractionDistance: 1
    VisualID:            rookguard_healer
    InteractionType:     action_dialogue
    InteractionContentID: rookguard_healer_dialogue

The dialogue has speaker name `Healer` and exactly two pages.

Page 0 text:

    I am the village Healer. I can restore your health. Would you like to be healed?

Page 0 has two choices:

- Choice ID `accept_healing`, label `Yes, please!`, action ID `heal`, and success page index `1`.
- Choice ID `decline_healing`, label `No, thanks`, no action/navigation, and `ClosesConversation=true`.

Page 1 text:

    There, you are fully healed.

Page 1 has `AllowBack=false`, no choice, and only the modal's ordinary final Continue button. The action success advances to it; the server does not close the modal.

Update Crys's `people_and_services` topic in `server/internal/content/information_content.go` so it truthfully identifies instructors and the Healer as current village services while retaining quartermasters, scouts, and other roles as future simulations. Do not broaden the Healer prose or add a dedicated information topic in this plan.

The default catalog totals become:

    quests=9
    NPCs=7
    quest dialogues=35
    dialogue sets=9
    dialogue groups=5
    information dialogues=1
    action dialogues=1

Update seven-field source-membership, order-independence, freshness, duplicate, cross-reference, and aggregate-count tests. Mutating one returned Healer page, action, success pointer, or close flag must not affect a later `actionContent()` call or an installed registry lookup.

Add `client/src/game-new/npcs/actionNPCVisuals.ts` with the same value shape used by instructor visuals. For `rookguard_healer`, return a circular procedural presentation:

    fill:    0x0f766e
    outline: 0x134e4a
    text:    "#ccfbf1"
    label:   "Healer"

`NPCSceneController` uses the action visual after the Crys special case and alongside the instructor lookup. Preserve the unsupported-visual fallback for genuinely unknown IDs.

## Target Map, Lair, and Placement Contract

The final Stage 2 map metadata and counts are:

    zoneId=rookguard_zone2
    width=50
    height=50
    originX=0
    originY=0
    serialized cells=2500
    stone=312, all blocked
    dirt=414, all walkable
    grass=1774, all walkable
    walkable=2188
    reachable from (6,4)=2188

Serialize every coordinate `x=0..49,y=0..49` exactly once in ascending `y`, then ascending `x`. There are no missing cells, sand, or water.

Build the map deterministically in this order:

1. Fill the complete `50×50` square with walkable grass. Make only the new outer perimeter `x=0`, `x=49`, `y=0`, or `y=49` blocked stone.
2. Recreate the unchanged Crystal chamber at `x=0..12,y=0..12`. Its west, east, south, and north perimeter is stone except the unchanged north entrance `(5,12)`, `(6,12)`, `(7,12)`, which is dirt. Every other chamber cell is dirt. Keep the Crystal `(6,6)` and start `(6,4)`.
3. Preserve the chamber/village trunk at `x=6..7,y=12..14` and `x=6..30,y=13..14`. Extend the village's north-south trunk from `x=29..30,y=13..39` to `x=29..30,y=13..43`.
4. Preserve the one-tile slime branch exactly at `x=6,y=14..38`. Do not extend a dirt road to the isolated northwest hut.
5. Replace the old wolf branch with `x=30..45,y=13` plus `x=45,y=2..13`. This connects the existing village trunk to the southeast wolf formation.
6. Preserve the current plaza `x=28..32,y=29..33`.
7. Extend the two existing instructor-row access lanes to `x=27..36,y=27..28` and `x=27..36,y=34..35`. Add the northern-row access lane at `x=28..35,y=38..39`, immediately south of the two huts. It reaches both south-facing doors and joins the central trunk at `x=29..30`.
8. Overlay the six village huts. Each is a `5×5` footprint with stone perimeter except one plaza-facing side door and a dirt `3×3` interior:

       southwest: x=23..27,y=25..29, east door (27,27)
       southeast: x=36..40,y=25..29, west door (36,27)
       northwest: x=23..27,y=32..36, east door (27,34)
       northeast: x=36..40,y=32..36, west door (36,34)
       new north-west: x=26..30,y=39..43, south door (28,39)
       new north-east: x=33..37,y=39..43, south door (35,39)

9. Overlay the isolated northwest hut at `x=0..4,y=45..49`. Its west wall `x=0` and north wall `y=49` coincide with the outer boundary. Its east wall `x=4` and south wall `y=45` are stone except the south-facing dirt door `(2,45)`. Its interior `x=1..3,y=46..48` is dirt. It has no occupant, road, sign, roof, or special interaction.
10. Apply all hut walls after roads so non-door walls win.
11. Mark all thirty final monster spawn slots as dirt after the general road rules. No slot overlaps a hut.

The final runtime NPC positions are:

    Gateway Crystal                    (6,6), unchanged
    Crys                               (30,31), unchanged
    Melee Weapons Instructor           (25,27), unchanged
    Ranged Weapons Instructor          (38,27), moved east by 3
    Essencial Skills Instructor        (25,34), unchanged
    Effective Combat Instructor        (38,34), moved east by 3
    Healer                             (28,41), new

The new north-east village hut centered at `(35,41)` and the isolated northwest hut remain empty. Do not invent placeholder runtime NPCs or placement records for empty huts.

The final lair centers are:

    slime_west   (3,34), unchanged
    slime_east   (10,34), unchanged
    slime_north  (6,38), unchanged

    wolf_west    (43,2)
    wolf_east    (47,2)
    wolf_north   (45,7)

Each center retains the existing exact five-slot order:

    center
    west
    east
    south
    north

The wolf slots are therefore:

    wolf_west:  (43,2) (42,2) (44,2) (43,1) (43,3)
    wolf_east:  (47,2) (46,2) (48,2) (47,1) (47,3)
    wolf_north: (45,7) (44,7) (46,7) (45,6) (45,8)

Keep lair IDs, location IDs, stable generated slot/monster IDs, monster types, maximum five per location, ten-second timers, startup initialization, full-roster client reconciliation, and open chase/return AI unchanged.

The terrain-only blueprint below is normative. North/high `y` is first. `#` is blocked stone, `.` is walkable dirt, and `,` is walkable grass.

    49 ##################################################
    48 #...#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    47 #...#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    46 #...#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    45 ##.##,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    44 #,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#
    43 #,,,,,,,,,,,,,,,,,,,,,,,,,#####,,#####,,,,,,,,,,,#
    42 #,,,,,,,,,,,,,,,,,,,,,,,,,#...#,,#...#,,,,,,,,,,,#
    41 #,,,,,,,,,,,,,,,,,,,,,,,,,#...#,,#...#,,,,,,,,,,,#
    40 #,,,,,,,,,,,,,,,,,,,,,,,,,#...#,,#...#,,,,,,,,,,,#
    39 #,,,,,.,,,,,,,,,,,,,,,,,,,##.##..##.##,,,,,,,,,,,#
    38 #,,,,...,,,,,,,,,,,,,,,,,,,,........,,,,,,,,,,,,,#
    37 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    36 #,,,,,.,,,,,,,,,,,,,,,,#####,..,,,,,#####,,,,,,,,#
    35 #,,.,,.,,,.,,,,,,,,,,,,#...#........#...#,,,,,,,,#
    34 #,...,.,,...,,,,,,,,,,,#................#,,,,,,,,#
    33 #,,.,,.,,,.,,,,,,,,,,,,#...#.....,,,#...#,,,,,,,,#
    32 #,,,,,.,,,,,,,,,,,,,,,,#####.....,,,#####,,,,,,,,#
    31 #,,,,,.,,,,,,,,,,,,,,,,,,,,,.....,,,,,,,,,,,,,,,,#
    30 #,,,,,.,,,,,,,,,,,,,,,,,,,,,.....,,,,,,,,,,,,,,,,#
    29 #,,,,,.,,,,,,,,,,,,,,,,#####.....,,,#####,,,,,,,,#
    28 #,,,,,.,,,,,,,,,,,,,,,,#...#........#...#,,,,,,,,#
    27 #,,,,,.,,,,,,,,,,,,,,,,#................#,,,,,,,,#
    26 #,,,,,.,,,,,,,,,,,,,,,,#...#,..,,,,,#...#,,,,,,,,#
    25 #,,,,,.,,,,,,,,,,,,,,,,#####,..,,,,,#####,,,,,,,,#
    24 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    23 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    22 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    21 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    20 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    19 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    18 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    17 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    16 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    15 #,,,,,.,,,,,,,,,,,,,,,,,,,,,,..,,,,,,,,,,,,,,,,,,#
    14 #,,,,,.........................,,,,,,,,,,,,,,,,,,#
    13 #,,,,,........................................,,,#
    12 #####...#####,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    11 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    10 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    09 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    08 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    07 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,...,,#
    06 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    05 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    04 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,#
    03 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,.,.,#
    02 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.......#
    01 #...........#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,.,,,.,#
    00 ##################################################

## Plan of Work

### Milestone 1: Establish action-dialogue content without activating the Healer

Add the generic action ID, action-dialogue interaction type, separate `ActionDialogueDefinition` family and `ActionDialogueRegistry`, direct action-dialogue cross-reference validation, `actionContent()`, Healer definition/action dialogue, and Crys text described above. Add the seventh content field and fourth source to `NewDefaultRegistry`, but do not add the Healer to `defaultNPCPlacements`. Keep every existing quest-dialogue type and validation path unchanged.

Add the separate action-dialogue protocol payloads and converter so `actionId`, success page index, navigation, and `closesConversation` survive the server boundary without widening quest payloads. Add interaction resolution for `action_dialogue`; retrieve the direct definition from `Registry.ActionDialogues()` with no quest-state variant. Preserve the existing initial interaction checks and generic NPC-interaction quest fact without adding a dead-player special case.

Update content, interaction, and protocol tests. Prove exact seven-field source membership and totals, two fresh source calls, action-registry defensive copies, duplicate action-dialogue ID rejection, `NPCActionID.Valid()` acceptance/rejection, unknown action rejection, exactly-one action-choice semantics, out-of-range success/navigation indexes, missing direct action-dialogue rejection, direct Healer resolution for both living and dead players, terminal confirmation `AllowBack=false`, and exact three-branch JSON discrimination. Existing quest-dialogue fixtures must compile without action fields and retain their current JSON.

Update TypeScript shared types with the separate `ResolvedActionDialogue` family and map that branch's close field into `ConversationModal`, but do not add command execution yet. Add focused type-level or controller fixtures proving the Healer action dialogue is representable while the existing quest action narrowing remains unchanged.

At this checkpoint the default content catalog contains the Healer, but production runtime initialization still creates only the existing six NPC placements. No player can reach the Healer, and no `perform_npc_action` command exists. Server startup remains safe.

### Milestone 2: Implement authoritative healing and correlated client action flow

Add `world.State.PerformNPCAction`, its result/errors, and exhaustive focused tests. Use synthetic maps/players/NPCs or inject an unplaced runtime Healer in tests; do not activate the canonical placement. Prove action-time revalidation and mutation occur under one state lock. Cover missing player/NPC/registry, wrong interaction type, unsupported/unoffered action, wrong zone, just-outside/exact range, dead player, injured player, full-health repeat, above-maximum no-reduction, active status effects preserved, mana/quests/targets/prepared spell unchanged, and every failure leaving the complete player unchanged.

Add protocol command/result builders and the WebSocket `perform_npc_action` handler. Parse and trim request/NPC/action IDs; require all three fields to be nonempty and no more than 128 bytes; use `NPCActionID.Valid()` for canonical action validity; map empty/oversized fields to `invalid_payload` and unknown or unoffered action IDs to `action_unavailable`; derive player identity only from the client binding; call the locked state method; map failures; broadcast success to the current zone; and send failure only to the requester. Do not call a store or saver.

Add transport integration tests with a manually installed runtime Healer. Prove a forged player ID is impossible because none exists in the payload; a request without a bound player fails; empty/oversized fields fail as `invalid_payload`; unknown and valid-but-unoffered actions fail as `action_unavailable`; a dead player can receive the initial action dialogue but receives `player_dead` on `perform_npc_action`; moving out of range or dying after initial dialogue also causes action-time failure; opening the action dialogue retains ordinary NPC-interaction fact behavior; healing changes only authoritative HP and emits no quest/skill action fact; the requester and another player in the same zone receive the success/vitals; another zone receives nothing; duplicate heal commands cap at maximum; and no persistence adapter is invoked.

Add `NPCActionController`, connection send method, GameClient message routing, and NPCController delegation. The controller allows one pending action, generates `npc-action-N` request IDs, uses a ten-second timeout, and records the local player ID with the request. It resolves only when request ID, healed player ID, NPC ID, and action ID all match; this prevents two players whose per-session sequences both produced `npc-action-1` from resolving each other's zone-broadcast result. It still applies authoritative vitals from success messages received without a matching pending request. A late success updates vitals but does not reopen or advance a stale conversation. `perform` resolves `false` for a correlated server failure, timeout, send failure, or invalidation; it does not itself render modal feedback. Destroy/invalidation clears pending timers safely.

On every success, update the local player and shell when `playerId` is local, otherwise update the remote player view. Show a green `+amount` floating value only when `amount > 0`; full-health zero-amount success still updates/correlates without a misleading `+0`.

Add `NPCController.showActionDialogue` alongside the unchanged quest-only `showResolvedDialogue` so:

- `applyStarted` dispatches the `action_dialogue` branch's `actionDialogue` payload to this adapter;
- an action-dialogue choice with `action.actionId` calls `NPCActionController.perform(npcId,actionId)`;
- success returns true and lets the modal follow the authored `nextPageIndex`;
- after a current, non-stale `perform` returns false, throw `new Error("The action could not be completed. Please try again.")` so `ConversationModal` keeps page 0 open and renders the message inline;
- a destroyed or generation-stale conversation returns false silently because it must not update a replaced modal;
- close-only choices reach the existing modal with `closesConversation=true` and send no message.

Both adapters produce `ConversationPage[]` for the same `ConversationModal`; do not fork or duplicate the modal.

Add focused client tests for pending correlation, timeout, send failure, exact success, failure, duplicate/unknown response, late success, local/remote vitals, zero-amount display, and destruction. Add a rendered modal test proving a current action failure leaves page 0 open with the exact inline message, while stale/destroyed completion cannot affect another conversation. Prove page 1 renders Continue without Back. Keep the existing quest-operation tests green.

At this checkpoint the complete action system works in automated tests, but the Healer remains unplaced in production.

### Milestone 3: Install the `50×50` map and activate the final world

Create a deterministic temporary generator at `/tmp/generate_rookguard_stage2_50_map.mjs`. Use a coordinate-keyed `Map`, apply the exact ordered rules in `Target Map, Lair, and Placement Contract`, assert the exact counts before writing, sort by `y` then `x`, and write two-space JSON plus one trailing newline to `server/data/maps/rookguard_zone2.json`. Copy the validated server file byte-for-byte to `client/public/maps/rookguard_zone2.json`. Leave the helper outside the repository.

Update `server/internal/world/map_test.go` from `41×41` to the complete target contract. The expected-tile helper must encode the same independent geometry rules rather than trusting the JSON. Assert metadata, all 2,500 coordinates, order, uniqueness, exact terrain counts, legal walkability, the new perimeter, unchanged chamber/entrance, roads, plaza, all seven huts/doors/interiors, exactly eight gap columns in each instructor row, equal three-tile inward movement and exactly two gap columns in the northern row, both northern doors in the south wall, both empty huts, unchanged slime crosses, target wolf crosses, and the absence of any other stone.

Flood-fill from `(6,4)` and require all 2,188 walkable cells. Require every reachable center to fit radius `0.35`. Check every final NPC and monster placement for walkability, dirt under occupied bodies, and pairwise non-overlap. The empty huts need walkable interiors/doors but no body-placement assertion.

Generate the map before changing production wolf centers or adding the Healer placement. If interrupted after only the map replacement, old NPC and wolf positions remain walkable and startup remains possible. Then update `DefaultRookGuardMonsterLairs` to the exact southeast centers and update its exact-definition and real-map tests.

Update `state_npcs.go` with the two east-instructor moves, new `RookGuardHealerPosition`, and seventh default placement. Keep the west positions, Crys, and Crystal unchanged. Strengthen NPC initialization tests to require exactly seven canonical NPCs, exact positions, walkability/non-overlap, a one-tile interior approach to every occupied hut, Crys side passage, and no runtime body at the centers/interiors of the two empty huts.

Update coordinate-sensitive protocol and transport tests to use final constants where possible and exact values where projection is the subject. Search active source/docs for obsolete map size, eastern instructor coordinates, village hut bounds, and wolf centers. Do not rewrite completed historical ExecPlans.

Run focused world, content, interaction, protocol, and transport tests, then start the real server once. Startup must initialize seven NPCs and both thirty-slot lairs successfully against the new map before the manual walkthrough.

### Milestone 4: Validate and document the player-visible result

Run every command in `Concrete Steps`. Preserve the known four-test combat baseline exactly unless it has been fixed independently by the user or another separately scoped change. This plan must produce no new Go failure.

Start the server and client with the existing authenticated configuration. Use one real character in Stage 2 on desktop and a narrow viewport.

Confirm the `50×50` camera and movement behavior, unchanged chamber/start/Crystal, unchanged west huts/instructors, three-tile-shifted east huts/instructors, eight-column gaps in the two instructor rows, equal inward placement, the two-column gap, and both south-facing entrances in the third village row, both empty huts, unchanged slime ground, isolated northwest hut, and southeast wolf ground. Confirm all walls agree between predicted and authoritative movement.

Take positive damage while remaining alive, approach the Healer from an adjacent interior tile, and open the action dialogue. Select `No, thanks` once and prove it closes without HP change or an action response. Reopen, select `Yes, please!`, and prove the health bar reaches authoritative maximum before page 1 appears. Read `There, you are fully healed.`, confirm that page 1 offers Continue but no Back, press Continue, and confirm client-side closure. Repeat at full HP and confirm harmless success. Automated tests, not a destructive manual scenario, prove a dead player may resolve the dialogue but receives `player_dead` if it submits `heal`.

Confirm a nearby client is not required for manual acceptance because transport tests prove zone visibility. Confirm an ordinary monster can remain in combat with the player while healing; there is no combat-state gate. Confirm mana and effects are unchanged. Save-and-leave, reconnect, and verify the healed current HP persists.

Update `docs/architecture.md` with the generic action-dialogue/request authority boundary, action-time revalidation, zone-visible vitals, seven NPCs, `50×50` map, six village huts plus isolated hut, unchanged slimes, and southeast wolves. Update `docs/development.md` with the final map/village/lair description and a short Healer smoke walkthrough. Update README only if its current feature summary becomes false.

Record exact test counts, command outputs, map counts, screenshots/observations, known baseline disposition, and the authenticated result in this plan's living sections. Do not commit screenshots or generated build output.

## Concrete Steps

Run commands from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command changes directory.

Before implementation:

    git status --short
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

Capture the known baseline:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Expected current result: every package except `internal/combat` passes. `internal/combat` reports exactly four failures under `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts`, each at action six.

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Expected baseline: 9 test files and 23 tests pass; TypeScript prints no errors.

After Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content internal/interaction internal/protocol
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/interaction ./internal/protocol

Audit explicit content composition and generic-file boundaries:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n "actionContent|NPCIDRookGuardHealer|NPCInteractionTypeActionDialogue|ActionDialogueDefinition|ActionDialogueRegistry|NPCActionIDHeal" server/internal
    rg -n "rookguard_healer|I am the village Healer|There, you are fully healed" server/internal/content

Expected: `actionContent()` appears explicitly in `NewDefaultRegistry`; Healer identity/prose is authored in `action_content.go`; generic model files contain types and validation but no duplicated Healer prose; quest-only `dialogue.go` contains no `heal`, `NPCActionID`, or `ClosesConversation`.

After Milestone 2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/world/state_npc_actions.go internal/world/state_npc_actions_test.go internal/protocol/npc_action_messages.go internal/protocol/npc_action_messages_test.go internal/transport/websocket.go internal/transport/websocket_npc_actions.go internal/transport/websocket_npc_actions_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/interaction ./internal/protocol ./internal/transport -run 'NPCAction|ActionDialogue|Healer'

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Expected: all focused action tests and the existing 23 client tests plus new tests pass; TypeScript is silent.

After generating the Milestone 3 map:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    node /tmp/generate_rookguard_stage2_50_map.mjs server/data/maps/rookguard_zone2.json
    cp server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    jq '{zoneId,width,height,originX,originY,tileCount:(.tiles|length),counts:(.tiles|group_by(.tileId)|map({tileId:.[0].tileId,count:length}))}' server/data/maps/rookguard_zone2.json
    jq '[.tiles[] | "\(.x),\(.y)"] | length == (unique | length)' server/data/maps/rookguard_zone2.json
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

Expected metadata is `rookguard_zone2`, `50×50`, origin zero, 2,500 tiles, `dirt=414`, `grass=1774`, and `stone=312`. Uniqueness prints `true`; comparison exits zero.

After final placement/lair edits:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/world/zones.go internal/world/state_npcs.go internal/world/state_npcs_test.go internal/world/map_test.go internal/world/monster_lairs.go internal/world/monster_lairs_test.go internal/protocol/snapshots_test.go internal/transport/websocket_npcs_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/content ./internal/interaction ./internal/protocol ./internal/transport

Expected: all five packages pass. The real-map tests report no unreachable cells or overlap.

Audit stale active coordinates and dimensions, excluding completed historical plans:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n '41×41|width.?41|height.?41|\\(35,27\\)|\\(35,34\\)|X: 35, Y: 27|X: 35, Y: 34|\\(25,41\\)|\\(32,41\\)|\\(38,41\\)|x=23\\.\\.27,y=39\\.\\.43|x=30\\.\\.34,y=39\\.\\.43|x=36\\.\\.40,y=39\\.\\.43|\\(34,4\\)|\\(38,4\\)|\\(36,9\\)' server client/src docs README.md

Every result must be either updated target documentation or an unrelated fixture whose surrounding context does not claim canonical Stage 2 geometry.

Run final server gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -l cmd internal
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/interaction ./internal/world ./internal/protocol ./internal/transport

`gofmt -l` and `go vet` print nothing. The focused race packages pass. The full suite either passes because the independent combat baseline was fixed before/during execution by its owner, or retains exactly the four recorded weapon-lesson failures and no other failure. Do not change slime health or combat tests in this plan merely to alter that baseline.

Run final client gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

All existing and new tests pass, TypeScript prints no errors, and the production build completes. The existing large-chunk warning is not a failure.

Run repository hygiene:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    git diff --check
    git status --short
    git diff --stat

For the manual walkthrough:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

In a second terminal:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Open `http://localhost:5173`, use the existing authenticated character flow, and perform Milestone 4. Never expose `SUPABASE_SERVICE_ROLE_KEY` to the browser.

## Validation and Acceptance

The implementation is accepted only when the following observable behavior holds.

The default content registry contains exactly one action source, one action NPC, and one separately registered action dialogue. `NPCActionID.Valid()` accepts `heal` and rejects unknown IDs. Construction fails for unknown action IDs, duplicate or missing direct action dialogues, malformed close semantics, invalid page indexes, or action NPCs referencing quest groups instead of action-dialogue IDs. Existing quest dialogue definitions, registry behavior, payloads, and information dialogue behavior remain byte/semantically equivalent except for the intentional Crys people/services prose update.

Speaking with the live Healer at `(28,41)` opens a two-page `action_dialogue`, including when the bound player is dead. Opening it retains the ordinary `ActionFactNPCInteraction` behavior and may satisfy a future explicitly authored `talk_to_npc` requirement; no current quest targets the Healer. `No, thanks` closes without a WebSocket action command or state change. `Yes, please!` sends only request ID, NPC ID, and `heal`; it does not send player identity or health values.

At action time the server validates the bound living player, canonical action ID, runtime Healer, immutable offered action, zone, and range in the same locked operation that changes HP. Empty or oversized command fields fail as `invalid_payload`; unknown or valid-but-unoffered actions fail as `action_unavailable`. A forged, stale, out-of-range, wrong-zone, dead, unknown, or unoffered request fails without mutation. An injured living player reaches calculated maximum HP. A player at/above maximum loses no HP and succeeds with zero applied healing. The `heal` action emits no quest or skill fact; mana, effects, targets, prepared spells, cooldowns, quests, inventory, skills, XP, and lairs remain unchanged.

The successful action result is visible to the zone. Every client updates the healed player's vitals; only the requester whose pending request ID, local player ID, NPC ID, and action ID all match advances to `There, you are fully healed.` That terminal page has Continue and no Back; Continue closes the modal locally. A late success still updates authoritative vitals but cannot reopen or advance a stale conversation. After a current `perform` failure, `showActionDialogue` throws `The action could not be completed. Please try again.` so the modal leaves the offer page open and renders that exact inline error. Stale or destroyed completion does not alter a replacement conversation.

Healing makes no direct database call. Save-and-leave persists the resulting `CurrentHP`; unexpected disconnect retains the existing crash-loss semantics. No migration or RPC signature changes.

The server/client maps are byte-identical complete `50×50` squares with the exact 2,500 cells, terrain counts, geometry, and 2,188-cell reachability contract. There is no retained internal wall at the former `x=40` or `y=40` boundary.

The chamber, start, Crystal, Crys, west huts/instructors, slime centers/slots, and village plaza remain at their stated coordinates. In the two instructor rows, east hut walls begin at `x=36`, leaving exactly columns `28..35` between west/east hut walls; Ranged and Effective are centered at `(38,27)` and `(38,34)`. In the northern row, the hut bounds are `x=26..30` and `x=33..37`, so each moved three tiles inward from its corresponding instructor-row column and the walkable columns `31..32` form the exact gap. Both hut centers have `y=41`, equally distant from the plaza center's `y=31`; doors `(28,39)` and `(35,39)` face south toward it. The Healer occupies `(28,41)`, and `(35,41)` is empty.

The isolated northwest hut shares the west/north outer wall, has only south door `(2,45)`, contains no NPC, and is reachable across open terrain through the unchanged slime side. No new wall encloses the slime ground, wolf ground, or village.

The wolf centers and all fifteen exact slots occupy the southeast formation and retain their existing stable IDs/population lifecycle. The eastern/southern outer slots lie at `x=48` and `y=1`, one walkable cell inside the walls. Killing and respawning wolves remains unchanged.

All focused/race/client/build/map/hygiene gates pass. The full Go suite has no new failure beyond the explicitly recorded pre-existing combat baseline. The authenticated desktop/narrow walkthrough proves the map, dialogue, decline, successful heal, confirmation, closure, persistence, and responsive presentation.

## Idempotence and Recovery

Content composition and map generation are deterministic. Every `actionContent()` call returns fresh slices/pointers. Re-running the map generator produces identical bytes and counts. Always validate the server map before copying it to the client.

Healing is naturally repeatable. The mutation adds only missing HP and cannot exceed the current calculated maximum; duplicate commands after the first success return zero healing. The request ID correlates browser state but is not a future transaction ledger.

Milestone 1 is a safe stop because the content definition is unplaced. Milestone 2 is also safe because command behavior is tested with injected runtime state but production still has no Healer placement. In Milestone 3, generate/install the larger map before adding the Healer placement or southeast wolf definitions. Old positions remain walkable if work stops between those edits.

If action content construction fails, fix the authored source/cross-reference rather than bypassing registry validation. If action execution fails after validation, leave the player unchanged and return a failure; never heal optimistically in the client.

If server/client maps diverge, treat the validated server file as authoritative and copy it again. If target placements fail startup, fix the generator/definitions; do not skip fatal initialization or move bodies ad hoc.

Do not inspect or mutate saved character coordinates. If a disposable character is stored on a newly blocked hut wall, the user handles it outside this plan. Do not add a migration, entry recovery, teleport, or persistence write.

Preserve unrelated working-tree changes. Do not use destructive Git recovery. The temporary map generator stays under `/tmp` and generated screenshots/build output stay outside the repository.

## Artifacts and Notes

The research geometry prototype produced:

    width=50 height=50 serialized=2500
    stone=312 dirt=414 grass=1774
    walkable=2188 reachable_from_6_4=2188
    canonical_placements_walkable=true
    canonical_body_overlap=false

The research baseline produced:

    Go:
      all packages except internal/combat pass
      internal/combat has exactly four weapon-lesson action-six failures

    Client:
      Test Files  9 passed (9)
      Tests       23 passed (23)
      pnpm exec tsc --noEmit: exit 0

The Milestone 1 checkpoint produced:

    Server:
      go test ./internal/content ./internal/interaction ./internal/protocol ./internal/questflow ./internal/world
      all five packages passed

    Client:
      Test Files  10 passed (10)
      Tests       24 passed (24)
      pnpm exec tsc --noEmit: exit 0

The Milestone 2 checkpoint produced:

    Server:
      go test ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
      all four packages passed

    Client:
      Test Files  12 passed (12)
      Tests       30 passed (30)
      pnpm exec tsc --noEmit: exit 0

    Action evidence:
      an injured player reaches calculated maximum HP
      same-zone requester and observer receive the same success
      another zone receives no result
      a repeated heal succeeds with amount=0
      generic interact_npc advances an authored talk_to_npc fact
      perform_npc_action does not change the journal or invoke CharacterSaver

The Milestone 3 checkpoint produced:

    Map generator:
      {"cells":2500,"counts":{"stone":312,"dirt":414,"grass":1774}}
      unique coordinates: true
      server/client comparison: exit 0

    Server:
      go test ./internal/world ./internal/content ./internal/interaction ./internal/protocol ./internal/transport
      all five packages passed
      reachable walkable cells: 2188
      canonical runtime NPCs: 7
      canonical runtime lair monsters: 30
      GET /healthz: HTTP 200 {"status":"ok"}

    Client:
      Test Files  13 passed (13)
      Tests       31 passed (31)
      pnpm exec tsc --noEmit: exit 0

The final automated checkpoint produced:

    Server:
      gofmt -l cmd internal: no output
      go vet ./...: exit 0
      go test -race ./internal/content ./internal/interaction ./internal/world ./internal/protocol ./internal/transport: all five packages passed
      go test ./...: all packages outside internal/combat passed
      internal/combat retained exactly four pre-existing action-six failures:
        axe, sword, club, distance

    Client:
      Test Files  13 passed (13)
      Tests       31 passed (31)
      pnpm exec tsc --noEmit: exit 0
      pnpm run build: exit 0 with the existing large-chunk warning

    Repository:
      server/client map comparison: exit 0
      stale active 41×41 dimension audit: no matches
      git diff --check: exit 0

    Catalog and runtime:
      action content sources: 1
      action NPCs: 1
      registered action dialogues: 1
      canonical runtime NPCs: 7
      canonical runtime lair monsters: 30

Representative wire payloads are:

    {"type":"perform_npc_action","payload":{"requestId":"request-1","npcId":"rookguard_healer","actionId":"heal"}}
    {"type":"npc_action_succeeded","payload":{"requestId":"request-1","playerId":"player-1","npcId":"rookguard_healer","actionId":"heal","healing":{"amount":12,"currentHp":100,"maxHp":100}}}
    {"type":"npc_action_failed","payload":{"requestId":"request-1","npcId":"rookguard_healer","actionId":"heal","reason":"player_dead"}}

The real-browser checkpoint produced:

    server: Supabase character loading/authorization enabled; listening on :8080
    client: Vite served http://localhost:5173
    browser: real Enter the world login/create-account UI rendered
    authenticated character session: user entered the world
    positive heal: passed
    decline without mutation: passed
    full-HP repeat without +0: passed
    terminal Continue with no Back: passed
    combat-state/mana/effects boundaries: passed
    desktop and narrow presentation: passed
    expanded map and authoritative collision: passed
    save-and-leave persistence after reconnect: passed

The exact target wolf slots are:

    rookguard_wolf_lair/wolf_west/wolf/1  (43,2)
    rookguard_wolf_lair/wolf_west/wolf/2  (42,2)
    rookguard_wolf_lair/wolf_west/wolf/3  (44,2)
    rookguard_wolf_lair/wolf_west/wolf/4  (43,1)
    rookguard_wolf_lair/wolf_west/wolf/5  (43,3)

    rookguard_wolf_lair/wolf_east/wolf/1  (47,2)
    rookguard_wolf_lair/wolf_east/wolf/2  (46,2)
    rookguard_wolf_lair/wolf_east/wolf/3  (48,2)
    rookguard_wolf_lair/wolf_east/wolf/4  (47,1)
    rookguard_wolf_lair/wolf_east/wolf/5  (47,3)

    rookguard_wolf_lair/wolf_north/wolf/1 (45,7)
    rookguard_wolf_lair/wolf_north/wolf/2 (44,7)
    rookguard_wolf_lair/wolf_north/wolf/3 (46,7)
    rookguard_wolf_lair/wolf_north/wolf/4 (45,6)
    rookguard_wolf_lair/wolf_north/wolf/5 (45,8)

## Interfaces and Dependencies

Use only the current Go standard library and existing client dependencies. No database, scheduler, state-machine, map-editor, or graphics dependency is required.

The final content interfaces include:

    type NPCActionID string

    const NPCActionIDHeal NPCActionID = "heal"

    func (id NPCActionID) Valid() bool

    const NPCInteractionTypeActionDialogue NPCInteractionType = "action_dialogue"

    type ActionDialogueActionDefinition struct {
        ActionID         NPCActionID
        SuccessPageIndex *int
    }

    type ActionDialogueNavigationDefinition struct {
        NextPageIndex int
    }

    type ActionDialogueChoiceDefinition struct {
        ChoiceID           string
        Label              string
        Action             *ActionDialogueActionDefinition
        Navigation         *ActionDialogueNavigationDefinition
        ClosesConversation bool
    }

    type ActionDialoguePageDefinition struct {
        Text      string
        AllowBack *bool
        Choices   []ActionDialogueChoiceDefinition
    }

    type ActionDialogueDefinition struct {
        ID          string
        SpeakerName string
        Pages       []ActionDialoguePageDefinition
    }

    func actionContent() contentDefinitions

    func (registry *Registry) ActionDialogues() *ActionDialogueRegistry

    func (registry *Registry) NPCOffersAction(
        npcID string,
        actionID NPCActionID,
    ) bool

The final world interface is:

    func (s *State) PerformNPCAction(
        playerID string,
        npcID string,
        actionID content.NPCActionID,
        registry *content.Registry,
        now time.Time,
    ) (NPCActionResult, error)

The final wire message names are:

    perform_npc_action
    npc_action_succeeded
    npc_action_failed

The final client controller exposes:

    class NPCActionController {
      perform(npcId: string, actionId: NPCActionId): Promise<boolean>
      applySucceeded(message: NPCActionSucceededMessage): void
      applyFailed(message: NPCActionFailedMessage): void
      invalidateGeneration(): void
      destroy(): void
    }

Keep existing quest dialogue, information, spell, persistence, lair, map JSON, and player snapshot interfaces stable. The NPC-interaction union gains the separate additive `actionDialogue` branch; existing quest-dialogue shapes do not gain action-NPC fields.

Plan revision note (2026-07-24 21:47Z): Created the initial implementation-ready ExecPlan for generic action-dialogue content, the first authoritative Healer action, correlated client confirmation/closure, a deterministic complete `50×50` Stage 2 map, eight-column village spacing, two new village huts, one isolated northwest hut, unchanged slimes, and southeast wolves. Recorded the exact pre-existing four-test combat baseline. No application code, map data, active documentation, database data, or character record was changed.

Plan revision note (2026-07-24 22:35Z): Replaced the proposed quest/action choice generalization with a separate `ActionDialogueDefinition` family, `ActionDialogueRegistry`, resolved protocol branch, and client adapter. Existing quest dialogue types remain unchanged; only `ConversationModal` is shared. Updated content composition, counts, tests, milestones, and acceptance language accordingly. No application code was changed.

Plan revision note (2026-07-24 22:54Z): Reduced only the northern village-pair gap to two complete walkable columns. Kept the north-west hut and Healer at `x=23..27` and `(25,41)`, moved the empty north-east hut to `x=30..34` with center `(32,41)`, shortened its access lane, regenerated the five affected blueprint rows, and updated the proven terrain counts to `stone=312`, `dirt=413`, and `grass=1775`. The two instructor rows retain their eight-column spacing. No application code or map data was changed.

Plan revision note (2026-07-24 23:01Z): Superseded the one-sided northern-hut move. Both northern huts now move inward by three tiles to `x=26..30` and `x=33..37`, preserving equal movement and the two-column `x=31..32` gap. Both remain centered at `y=41`, use south-facing doors `(28,39)` and `(35,39)` toward the plaza center at `y=31`, and share a southern access lane. The Healer moves to `(28,41)`; the empty hut center is `(35,41)`. Regenerated the six affected blueprint rows and updated counts to `stone=312`, `dirt=414`, and `grass=1774`. No application code or map data was changed.

Plan revision note (2026-07-24 23:34Z): Resolved the action-flow review. `NPCActionID.Valid()` is now the shared canonical-ID API, while `NPCOffersAction` remains the per-NPC ownership check. Initial Healer interaction does not special-case dead players; `PerformNPCAction` remains the sole authoritative living-state gate, and the future death modal/revival system is deferred. Opening the dialogue preserves the ordinary NPC-interaction quest fact, while `heal` emits no quest or skill fact. A current failed `perform` result is converted into an exact thrown inline error, and confirmation page 1 has `AllowBack=false`. No application code was changed.

Plan revision note (2026-07-24 23:46Z): Completed Milestone 1. Added the distinct action-dialogue content model, registry, canonical action ownership, generic action source, Healer definition/copy, direct protocol and interaction projection, current Crys services prose, TypeScript discriminant, and focused validation/defensive-copy/JSON/resolution tests. The action dialogue is in the default catalog but the Healer remains unplaced and no action command exists, preserving the intended safe checkpoint.

Plan revision note (2026-07-24 23:55Z): Completed Milestone 2. Added the single-lock world action operation, exact capped healing and sentinel failures, validated action messages, requester-only failures and zone-visible successes, and WebSocket coverage for malformed, forged, unbound, stale, dead, range, zone, repeat, talk-fact, no-heal-fact, and no-persistence behavior. Added client request/player/NPC/action correlation, timeout/send/invalidation/late handling, local and remote authoritative vitals, positive-only floating text, shared-modal action adaptation, terminal-page projection, and exact failure feedback coverage. The Healer remains unplaced until the target map is installed.

Plan revision note (2026-07-25 00:00Z): Completed Milestone 3. Generated the ordered complete `50×50` map from the normative rules, copied it byte-for-byte to the client, and proved exact `stone=312`, `dirt=414`, `grass=1774`, `walkable/reachable=2188`, hut/gap/door/perimeter/body geometry, and old-boundary removal. Moved Ranged and Effective to `x=38`, activated the Healer at `(28,41)` with her procedural visual, retained the slime slots, moved the wolf crosses southeast, and proved all seven NPCs and thirty lair monsters initialize without overlap. The real server started successfully and returned HTTP 200 from `/healthz`.

Plan revision note (2026-07-25 00:08Z): Completed the Milestone 4 automated and documentation work. Formatting, vet, focused race, client test, TypeScript, build, synchronized-map, stale-coordinate, and diff-hygiene gates passed; the full Go sweep retained exactly the four recorded pre-existing combat failures and added none. The real Supabase-authorized server and Vite client started, and the in-app browser rendered the login UI, but no authenticated Nahuin session was available. Left only the authenticated desktop/narrow gameplay and persistence walkthrough pending instead of creating an account or handling credentials.

Plan revision note (2026-07-25 00:29Z): Completed Milestone 4 and the ExecPlan after the user entered the real world and confirmed the entire remaining manual checklist works perfectly: decline, successful and repeated full-HP healing, terminal confirmation and closure, combat/mana/effect boundaries, save-and-leave persistence, responsive desktop/narrow presentation, expanded-map traversal, and authoritative wall collision. All implementation and acceptance work is complete; the only full-suite failures remain the four documented pre-existing combat-progression subtests.
