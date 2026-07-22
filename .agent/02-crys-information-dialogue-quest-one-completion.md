# Add Crys's information dialogue and complete the first RookGuard quest

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer should be able to start with only the working tree and this file; do not assume access to the design conversation that produced it.

## Purpose / Big Picture

After this work, Stage 2 contains a second authoritative runtime NPC named Crys. Crys is a humanoid construct created by the RookGuard Gateway Crystal to represent the people an adventurer will meet outside the trial. Until character art exists, the client renders Crys as a clearly labeled circle distinct from local and remote player circles. Crys temporarily stands at `(4,11)` in the existing `rookguard_zone2` Crystal chamber; moving him after the zone map expands requires changing one placement entry rather than changing content, protocol, or quest logic.

Interacting with Crys opens a server-authored information dialogue rather than the Crystal's page-by-page quest dialogue. The information dialogue shows Crys's purpose across the top and a lower two-column layout: topic buttons in rows on the left and the selected topic's information on the right. Crys explains the Gateway Crystal, simulated people and services, future hunting areas, skills, and shops/equipment. Topic selection is local presentation state and causes no additional WebSocket request.

The same interaction completes the first requirement of “First Steps Beyond Stone” when that quest is active. The player then returns to the Gateway Crystal. That authoritative interaction completes the return requirement and changes the quest to `ready_to_turn_in`. When the quest is accepted, the server snapshots each registry requirement's ID, required count, and sequence into the character's durable quest rows. Later SQL progression derives bounds, ordering, and readiness from that accepted snapshot rather than duplicating Crys- or Crystal-specific rules. The Crystal presents a `Complete quest` action. Completing the quest durably changes its status to `completed` and records its completion time. Under the world-state lock, the server then recognizes the actual live `ready_to_turn_in → completed` transition, awards the existing 25 XP exactly once within the repository's single-game-server runtime assumption, and captures a detached complete durable-runtime snapshot. A new server-owned keep-playing persistence path saves that full snapshot through a service-role-only character saver before the server acknowledges completion; it does not remove the player, release the client binding, broadcast a departure, or close the session. The Menu moves the quest from Active Quests to Quest History with authoritative character progression and the reward already durable.

The client never claims that a quest requirement is complete. It sends ordinary gameplay actions such as `interact_npc` and `complete_quest`. A server-side quest-flow service derives consequences from the authenticated player, runtime NPC, immutable quest definition, and in-memory journal. Unrelated NPC interactions perform only an in-memory no-op check and make no database call.

The completed behavior is visible by accepting Quest 1 from the Crystal, walking to Crys, opening and browsing his information dialogue, observing Crys become `1/1`, returning to the Crystal, turning in the quest, seeing 25 XP added to character progression and the quest appear in Quest History, and repeating concurrent/retry/lost-response cases without duplicate progress or reward. A positive `quest_completed` response means both the quest transaction and the post-reward character snapshot save succeeded; it always carries the canonical 25 XP reward and the authoritative post-save player snapshot, even when the successful response follows a same-runtime persistence retry. The new path is invoked specifically by quest completion; periodic dirty-player persistence, cross-RPC reconciliation, multi-process authority, quest-definition versioning, multi-quest batches, and WebSocket reauthentication remain later ExecPlans.

## Progress

- [x] (2026-07-22 01:11Z) Read `.agent/PLANS.MD`, both completed ExecPlans, and the current content, NPC, interaction, quest, persistence, transport, protocol, scene, controller, modal, map, and test implementations.
- [x] (2026-07-22 01:11Z) Verified the clean `quests-npc` baseline: `go test ./...`, `pnpm exec tsc --noEmit`, `pnpm run build`, map comparison, and `git diff --check` pass; Vite retains only the existing 648.11 kB chunk warning.
- [x] (2026-07-22 01:11Z) Fixed the interaction types, Crys rendering/placement, information content, server-derived progress flow, explicit turn-in, responsibility boundaries, and validation contract recorded below.
- [x] (2026-07-22 01:11Z) Authored this implementation-ready ExecPlan without changing application code.
- [x] (2026-07-22 02:20Z) Revised the migration boundary and made applying the Supabase migration an explicit user-owned manual checkpoint.
- [x] (2026-07-22 02:20Z) Initially corrected the reward boundary to award live XP and rely on logout persistence; superseded at 03:07Z by the requested immediate keep-playing full-snapshot save.
- [x] (2026-07-22 03:07Z) Incorporated the external review: database-derived canonical progression, lock-owned reward idempotence, authenticated character summaries, single-mutation scope, modal mutual exclusion, focused client state-machine tests, precise disconnect validation, and executable migration review/testing.
- [x] (2026-07-22 03:07Z) Added an immediate keep-playing complete durable-runtime snapshot save after quest reward application; periodic runtime persistence remains deferred.
- [x] (2026-07-22 04:42Z) Incorporated the second review and user-directed schema boundary: registry-initialized durable requirement counts/order, service-role-only runtime saves, fresh summary tokens, an escapable quest modal, authoritative completion snapshots, explicit SQL status transitions, a 20-second completion timeout, current single-process guarantees, and named future ExecPlan deferrals.
- [ ] Milestone 1: add the two explicit NPC interaction types, validated information content, Crys runtime placement, and circle rendering.
- [ ] Milestone 2: deliver the server-authored information-dialogue protocol and responsive two-column client modal.
- [ ] Milestone 3: snapshot registry-derived requirement counts/order at acceptance and durably derive NPC-interaction progress without client-supplied requirement identity.
- [ ] Milestone 4: implement explicit Crystal turn-in, lock-idempotent XP delivery, service-role-only full saves, current-token character summaries, authoritative completion snapshots, and an escapable retry UI.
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

- Observation: The current quest tables cannot derive generic count bounds, sequential ordering, or missing-row detection from their own durable state.
  Evidence: `character_quest_requirements` stores only `requirement_id` and nonnegative `current_count`; `character_quests` does not remember how many requirement rows acceptance created. Adding only `required_count` would reject `2/1`, but SQL would still have to hard-code Crys-before-Crystal ordering and could mistake a missing row for a complete quest. This plan therefore snapshots registry-derived `required_count` and `sequence_index` on each requirement plus `requirement_count` on the parent. The migration must hard-code Quest 1 only once to backfill already-accepted historical rows; ongoing acceptance/progression RPCs are generic over the stored snapshot.

- Observation: Quest completion and the complete character snapshot remain two database transactions, so no ordering can make them fully atomic without a broader persistence redesign.
  Evidence: both writes become server/service-role-owned, but quest completion and `save_runtime_character_state` remain separate RPCs. This plan persists the quest first, then applies the live reward and saves the detached post-reward snapshot before acknowledgement. A process failure between those commits can still leave a completed quest without the reward; the plan narrows and tests that window but does not claim cross-RPC atomicity.

- Observation: The existing character saver already persists the complete durable runtime projection, but its current transport path removes the player before invoking it.
  Evidence: `SupabaseCharacterStore.SaveRuntimePlayer` writes position, level/XP, HP/mana, specialization points, skills, equipment, inventory, and magic through `save_runtime_character_state`. `handleSaveAndLeaveWorld` supplies a removed/frozen player. Quest completion needs a detached snapshot and the same saver without the leave-specific removal, client release, or broadcast behavior.

- Observation: The existing full character-save RPC violates the server-authoritative gameplay boundary.
  Evidence: `save_runtime_character_state` accepts caller-supplied level, XP, skills, equipment, inventory, and magic, checks only `auth.uid()` ownership, and grants execute to `authenticated`. A player can invoke it directly from browser tools and forge their own state. The new migration must revoke browser execution and make a service-role-only server writer; loading and ownership authorization remain user-token/RLS-based.

- Observation: `world.State.PlayerCopy` is not currently a fully detached persistence snapshot because `PlayerStats.Skills` contains `*character.Progress` pointers that are shallow-copied.
  Evidence: `copyRuntimePlayer` deep-copies quests, inventory, magic, and effects but not skill progress pointers. The new keep-playing save performs I/O after releasing the state lock, so all persisted nested mutable data must be deeply copied before the saver receives it.

- Observation: The runtime character-summary endpoint bypasses the privacy guarantees claimed for quest messages and Supabase rows.
  Evidence: `/dev/player/character-summary` accepts an arbitrary `playerId`, performs no authentication or ownership check, is mounted unconditionally, and includes the full quest journal plus other private character data. This plan must require a bearer token and verify character ownership before reading live state.

- Observation: The game client captures one access-token string when the `/game` route is rendered, so that string can expire during a long session even though Supabase refreshes its browser session.
  Evidence: `createAppRouter.ts` passes `session.access_token` into immutable `GameClient` options and `GameConnection` sends it once at world entry. Server-owned saves remove the token from persistence, but authenticated character-summary requests must call an asynchronous current-token provider immediately before each fetch. A WebSocket token-update protocol is not needed until automatic reconnect or mid-session reauthorization is implemented.

- Observation: A WebSocket write failure does not preserve a retryable live player.
  Evidence: a handler write error exits `WebsocketHandler`; deferred unregister removes the runtime player without saving. Validation must distinguish a client timeout/ignored or late response while the socket survives from an actual write failure/disconnect after persistence.

- Observation: Applying a migration to the linked Supabase project is intentionally outside the implementer's authority for this plan.
  Evidence: the user will study and execute the database change manually. The implementation may author, review, and locally test the additive migration, but must not run `supabase link`, `supabase db push`, a remote SQL command, or request credentials/expanded database permission.

- Observation: `ConversationModal` is intentionally a linear page/action UI and should not be rewritten into a universal panel.
  Evidence: it owns page index, Back behavior, asynchronous choice locking, error state, and conversation generations. Crys needs stable topic selection rather than page advancement, so a separate information-dialogue modal preserves both responsibilities.

- Observation: movement currently pauses only while `GameShell.isConversationOpen()` is true.
  Evidence: `GameClient.tick` checks that method before advancing player and Stage 1 tutorial input. A separate Crys modal must participate in a generalized blocking-interaction check or keyboard movement would continue behind it.

- Observation: there is no committed frontend test harness, but quest completion now introduces enough correlation/timeout/generation behavior that manual verification alone is insufficient.
  Evidence: `client/package.json` has development, build, and preview scripts only. This plan adds only a small Vitest-based pure state-machine seam with fake clock/connection callbacks; it does not add a DOM, browser, or Pixi harness.

- Observation: The ready quest page and asynchronous failure state currently provide no user-visible escape from `ConversationModal`.
  Evidence: the modal has no Close button, and the ready page disables Back and offers only Complete. A public programmatic `close()` cannot satisfy the promised “close, keep playing, then save-and-leave” recovery. Server-authored NPC quest conversations need an accessible visible Close action that uses the non-continuation path; onboarding conversations may retain their current unclosable default.

- Observation: A non-level-up quest reward would leave the scene's player snapshot stale, and exposing “XP applied during this call” makes successful retry responses misleading.
  Evidence: `character_refresh_required` refreshes open character/magic summaries but does not apply character progression to `GameScene`; only `character_level_up` currently supplies a full player snapshot. After a failed post-reward save, the retry applies zero new XP even though the canonical quest reward remains 25. `quest_completed` must therefore carry the canonical reward and authoritative post-save player snapshot on every success, while the actual applied delta stays internal to the world method.

- Observation: The completion client's current 10-second deadline is not larger than the server path's two sequential five-second HTTP deadlines.
  Evidence: quest persistence and full character persistence each use a five-second HTTP client. Two slow-but-valid calls plus processing can complete immediately after the client declares failure. Completion receives a dedicated 20-second client budget; single-RPC operations may keep the existing 10 seconds.

- Observation: Reward idempotence is process-local by design in the current architecture.
  Evidence: `docs/architecture.md` explicitly states that one Go process owns all active runtime state. This plan guarantees one live reward under that assumption and records distributed session leases, versioned saves, and cross-process idempotence for a future scaling ExecPlan rather than importing them into the Crys feature.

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

- Decision: `PlanNPCInteraction` returns zero or one mutation in this implementation and fails loudly if content/journal state would produce more than one match.
  Rationale: The current registry contains one quest, so one database mutation is the complete required behavior. Promising multi-quest advancement without an atomic batch creates partial-commit semantics. When multiple matching active quests become real content, add an atomic batch RPC and define response/reconciliation behavior in that feature.
  Date/Author: 2026-07-22 / Codex.

- Decision: Persist a matching requirement before sending `npc_interaction_started`; if required persistence is unavailable or fails, send a controlled interaction failure and do not open the modal.
  Rationale: A successful quest-relevant conversation must reliably mean the objective is durable. Showing Crys while silently leaving `0/1` would make retry expectations unclear. Crys remains available without quest persistence when no active eligible objective matches.
  Date/Author: 2026-07-22 / Codex.

- Decision: Use an explicit `Complete quest` choice in the Crystal's ready dialogue rather than automatically completing on return.
  Rationale: This makes `ready_to_turn_in` observable, teaches the normal quest loop, presents completion as a deliberate player action, and reuses the existing acknowledgement-gated dialogue action design.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Persist the quest transaction first, award Quest 1's canonical 25 XP in live state, capture the complete detached post-reward durable-runtime snapshot, and persist that snapshot before acknowledging completion.
  Rationale: The user explicitly requested a new keep-playing full-snapshot persistence path on quest completion. It reuses the runtime snapshot serializer and a secured server-owned `save_runtime_character_state`, so it saves all currently durable runtime fields rather than introducing a reward-only write. It never removes the player or performs leave/session side effects. Periodic persistence remains separate.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Make `world.State.ApplyPlayerQuestCompletion` itself decide reward eligibility under the world-state lock; do not accept an `awardRuntimeReward` boolean.
  Rationale: The method compares the existing live journal with incoming canonical completed progress. Only an actual `ready_to_turn_in → completed` transition receives XP; completed-to-completed calls return a zero applied reward. This makes concurrent duplicate calls idempotent at the state owner rather than trusting a stale caller decision.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: A positive completion acknowledgement requires both the quest transaction and the complete character-snapshot save; retain live completed/reward state and return a retryable failure if the snapshot save fails.
  Rationale: A retry calls the lock-idempotent world method again, receives zero new reward plus a fresh detached snapshot, retries the character save, and only then reports success. A late/ignored response after both commits can safely retry. An actual disconnect removes unsaved live state under current lifecycle; the unavoidable process-failure window between separate RPCs remains documented.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Snapshot registry-derived requirement bounds and order when a character accepts a quest, and make progression SQL generic over that durable snapshot.
  Rationale: Add `required_count` and `sequence_index` to `character_quest_requirements`, add parent `requirement_count`, and have the service-role server pass the immutable registry snapshot during acceptance. SQL can then enforce count bounds, first-incomplete ordering, missing/extra row counts, and active/ready status without duplicating Crys/Crystal logic. The new migration must know Quest 1's two IDs only for the one-time backfill of rows accepted under the old schema. App-accessible mutations cannot alter IDs, bounds, order, or row membership after acceptance. A future versioned catalog may replace per-character snapshots, but it is not required for this non-repeatable quest.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Treat accepted quest requirement IDs, required counts, and order as immutable for this prototype.
  Rationale: The runtime registry remains the source from which acceptance initializes persistence, while the accepted durable snapshot governs that character's later SQL transitions. Loading and RPC result validation must require the snapshot to match the current registry; a mismatch fails explicitly rather than silently changing an in-progress quest. Changing deployed quests, migrating existing progress, definition hashes, repeatability, and formal quest versions belong to a future quest-versioning ExecPlan.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Make complete runtime-character writes server/service-role-only while retaining user-token/RLS reads and ownership checks.
  Rationale: An authenticated browser must not be able to submit arbitrary XP, level, inventory, equipment, skills, or magic. The additive migration revokes `save_runtime_character_state` from browser roles and exposes it only to `service_role`; its body checks target existence rather than `auth.uid()`. A read/authorizer adapter keeps the anon key and player token, while a separate runtime saver uses the existing server-only service-role key. Transport saves only the already-authenticated bound runtime player and accepts no client-authored snapshot.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Require authenticated ownership for `GET /dev/player/character-summary` before reading live state.
  Rationale: WebSocket binding and Supabase RLS do not protect an independent unauthenticated HTTP route. The browser must obtain the current Supabase access token asynchronously for every request and send `Authorization: Bearer …`; a narrow server capability validates that the token owns the requested character. Missing, malformed, expired, and other-account tokens fail without revealing whether another live player exists. The original token captured at game startup is not reused for these HTTP requests.
  Date/Author: 2026-07-22 / Codex.

- Decision: Make `quest_completed.rewardExperience` the canonical quest reward and include the authoritative post-save player snapshot on every successful response.
  Rationale: A persistence retry can apply zero new live XP while still completing a quest whose reward is 25 XP. The actual applied delta remains an internal result used to prove world-lock idempotence; it is not user-facing reward data. Applying the returned player snapshot unconditionally synchronizes non-level-up XP, and comparing the client's previous/new levels produces one level-up presentation even when the successful acknowledgement follows an earlier failed save.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Give server-authored NPC quest conversations a visible accessible Close action and give completion a 20-second client timeout.
  Rationale: The player must be able to postpone turn-in or leave a failed completion modal through the non-continuation close path; programmatic close alone is insufficient. Keep the action disabled while a request is pending and enable it after settlement/timeout. Preserve onboarding's current behavior by making closability opt-in for NPC conversations. Completion performs two sequential five-second persistence requests, so its client budget must exceed their sum with processing margin; single-RPC operations retain 10 seconds.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Scope exactly-once live reward guarantees to one authoritative game-server process and explicitly defer broader persistence/scaling work.
  Rationale: This matches the repository's documented current architecture. Periodic dirty snapshots, save revisions, cross-RPC reward reconciliation or atomicity, distributed session leases, multi-process idempotence, quest definition versioning, atomic multi-quest advancement, and WebSocket reauthentication/reconnect are separate features with wider contracts. Recording them as future ExecPlans prevents this feature from making claims it cannot satisfy without expanding its scope.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Author the additive Supabase migration in the repository, but leave remote application exclusively to the user.
  Rationale: The user has not granted or studied remote database permissions and will apply the migration manually. The implementer must provide an untracked-file-safe diff/checksum plus a transactional pgTAP contract test, run it against a disposable local Supabase stack when local CLI/Docker are available, stop remote validation at a clearly recorded checkpoint, and resume connected smoke tests only after the user confirms application.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Create a separate `InformationDialogueModal` and generalize the shell's movement-blocking query to cover either interaction modal.
  Rationale: The new lower topic/detail layout is not linear conversation navigation. Separate modal ownership keeps `ConversationModal` stable, while a shared shell query prevents movement behind either blocking interaction. `GameShell` additionally enforces that exactly one blocking interaction modal is mounted/open; showing one replaces the other without briefly restoring focus to the scene. Both NPC interaction presentations expose a visible close path, while programmatic replacement still avoids an intermediate scene-focus restoration.
  Date/Author: 2026-07-22 / Codex.

- Decision: Add minimal Vitest infrastructure only for pure quest-operation state-machine tests.
  Rationale: Completion adds two correlated operation types, timeouts, generations, late authoritative updates, modal invalidation, and re-interaction. Extracting that logic behind a pure state seam with fake clock/connection callbacks makes race behavior deterministic without introducing a DOM, browser, or Pixi harness. Visual behavior remains manually verified.
  Date/Author: 2026-07-22 / Codex.

## Outcomes & Retrospective

This section is intentionally empty at plan creation because no application implementation has begun. At each milestone, record what actually shipped, deviations from the interfaces below, concise automated evidence, and remaining work. At completion, compare the observed Crys information flow, database-derived requirement progression, Crystal turn-in, lock-idempotent XP reward, immediate keep-playing snapshot durability, authenticated journal privacy, retry/disconnect behavior, modal exclusivity, and desktop/mobile presentation against the Purpose section.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders a Pixi.js world, gathers input, displays HTML modals, and exchanges JSON WebSocket messages. The Go server under `server/internal` owns live state and validates gameplay. Supabase migrations under `supabase/migrations` provide durable character and quest storage. The finished authority boundary is: browser access tokens and row-level security load/authorize only the player's own character, while the Go process uses the existing server-only service-role key for every quest mutation and complete runtime-character write. `docs/architecture.md` declares that one Go process owns all active runtime state; every exactly-once claim in this plan is scoped to that deployment model.

`.agent/00-rookguard-stage2-main-chamber.md` delivered the Stage 2 chamber, durable Quest 1 acceptance, private journal, and Menu presentation. `.agent/01-gameplay-interactions-registries-refactor.md` delivered immutable quest/NPC/dialogue registries, the runtime Crystal NPC, server-resolved quest dialogue, authoritative range validation, collision, snapshot rendering, and separated client controllers. Both plans are complete and form the behavioral baseline.

`server/internal/content/registry.go` constructs the default Quest 1 and Crystal. Quest 1 already has requirements `speak_with_crys`, type `talk_to_npc`, target `rookguard_crys`, and `return_to_gateway_crystal`, type `return_to_quest_giver`, target `rookguard_gateway_crystal`. Its canonical reward is already 25 XP and is awarded to live runtime progression by this plan. The default registry currently contains no Crys definition and permits the missing target through a special case.

`server/internal/world/state_npcs.go` defines `RuntimeNPC`, owns placement/collision bodies, and initializes exactly one Crystal at `(9,6)`. The rest of world and client code already consumes arbitrary NPC collections. `server/data/maps/rookguard_zone2.json` and `client/public/maps/rookguard_zone2.json` are synchronized. `(4,11)` is walkable dirt and requires no map edit.

`server/internal/interaction/service.go` validates the runtime NPC and resolves a quest dialogue based on journal status. It currently assumes every NPC has a quest dialogue. `server/internal/protocol/npc_messages.go` similarly returns a mandatory `dialogue` field. `client/src/game-new/npcs/NPCController.ts` always converts that field into `ConversationModal` pages and supports only `accept_quest`.

`server/internal/character/quest.go` and `server/internal/world/state_quests.go` hold mutable quest progress. `server/internal/persistence/supabase_quests.go` loads quest rows and exposes acceptance only. `supabase/migrations/20260721120000_rookguard_quest_foundation.sql` created parent/requirement tables, statuses, timestamps, ownership policies, and a Quest-1-specific two-argument acceptance RPC. Its requirement rows currently lack `required_count` and `sequence_index`, and the parent lacks `requirement_count`. Never edit that already-applied migration. The new migration backfills existing Quest 1 rows, adds and constrains those columns, replaces acceptance with a registry-snapshot input, and adds generic advancement/completion functions.

`server/internal/persistence/supabase_characters.go::SaveRuntimePlayer` projects a `world.RuntimePlayer` into the complete currently durable runtime state and calls authenticated RPC `save_runtime_character_state`. That RPC currently allows an owning authenticated browser to supply arbitrary level, XP, skills, equipment, inventory, and magic, so ownership alone does not make it gameplay-authoritative. Split the adapter responsibilities: the existing anon-key plus player-token reader continues loading and authorizing, while a service-role runtime saver owns the serializer/write RPC and takes no player token. `handleSaveAndLeaveWorld` currently obtains its snapshot by removing the player, restores it on failure, and releases/broadcasts only after success. The new keep-playing path reuses the secured serializer/RPC but obtains a fully detached copy without invoking any leave behavior.

`server/internal/transport/http.go::CharacterSummaryHandler` reads live state by caller-supplied player ID without authentication. `client/src/game-new/character/characterSummaryApi.ts` does not send an access token. `createAppRouter.ts` passes one captured token into immutable game options, but that value can expire while Supabase refreshes its browser session. Because the summary includes quests, inventory, magic, and progression, authenticated ownership and a per-request asynchronous current-token provider are part of completing this plan's privacy contract.

`client/src/game-new/quests/QuestController.ts` owns the private journal and acceptance request correlation. `CharacterModal` already places `ready_to_turn_in` under Active Quests and `completed` under Quest History. `ConversationModal` has no visible Close action, and `GameClient.applyCharacterRefreshRequired` does not apply non-level-up progression to the scene player. The completion response therefore carries a canonical quest summary plus authoritative player snapshot, and NPC quest conversations opt into an accessible non-continuation Close action. No Menu rewrite is required.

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

Add `client/src/game-new/ui/InformationDialogueModal.ts`. It owns only DOM lifecycle and selected-topic state. Its top area displays “Speaking with”, the information title, and the introduction. Its lower area is a two-column grid: a left navigation list of row buttons and a right scrollable detail region. Select the first topic on every `show`, mark the active button with `aria-pressed` or appropriate tab semantics, move focus predictably, expose a visible accessible Close button, stop scene click propagation, reset state on replacement, and remove listeners/elements on destruction. Topic selection replaces only the right title/text and sends no network message.

Add CSS matching the existing panel texture/colors. At desktop widths, use approximately one-third width for topics and two-thirds for detail. At the supported `844×390` landscape size, keep both columns with independent overflow and touch targets at least 40 CSS pixels high. At genuinely narrow non-rotated layouts, stack navigation above detail rather than clip. Respect the existing mobile landscape fallback and safe-area insets.

Mount/destroy the modal in `GameShell`, add `showInformationDialogue`, and replace `isConversationOpen` with `isBlockingInteractionOpen`, returning true when either conversation or information dialogue is open. Enforce the shell-level invariant that at most one blocking interaction modal is open: `showConversation` closes information first, `showInformationDialogue` closes conversation first, and replacement does not restore scene focus between modals. Closing or destroying either modal removes its listeners/backdrop and restores focus only when no replacement modal is opening. Update the one `GameClient.tick` caller so movement and Stage 1 tutorial input pause behind either modal. Add public non-continuation close methods for stale authoritative quest-action recovery. Extend `Conversation` with opt-in `closable` presentation state, defaulting false so existing onboarding remains unchanged; `NPCController` sets it true for server-authored NPC quest conversations. Render a visible labelled Close control for closable conversations, disable it only while an asynchronous choice is pending, and re-enable it after success/failure/timeout settlement. Closing increments the relevant generation, resets page/selection/pending/error state, never calls `onComplete`, and permits a ready player to postpone turn-in or leave a failed completion modal. Do not allow background scene taps through either backdrop.

Update shared types and `NPCController.applyStarted` to switch on `message.payload.interaction.type`. `quest_dialogue` keeps the current generic conversion/action path. `information_dialogue` calls the new shell method and contains no quest-specific branch, Crys string, or topic content. Preserve pending request IDs, timeouts, destruction generations, automatic Stage 2 Crystal interaction, and range feedback.

Acceptance: Crys and Crystal use the same authoritative `interact_npc` command and common zone/range checks, but open visibly different generic layouts; the client contains no Crys information prose; selecting every topic changes only the detail panel; both NPC modals have keyboard/touch-accessible close paths that do not advance dialogue; existing non-NPC onboarding closability is unchanged; movement pauses; TypeScript/build and server interaction/protocol tests pass.

### Milestone 3: Derive and durably record NPC-interaction requirement progress

Add `server/internal/questflow/service.go`. Move canonical progress validation and current-objective selection out of private transport/interaction helpers into this package. Define a pure planned mutation containing quest ID, requirement ID, expected next count, and expected next status for validating the persistence result. Given the player's journal and an interacted NPC ID, inspect only progress with status `active`, resolve each definition from the injected registry, reject malformed canonical progress, find the first ordered incomplete requirement, and plan `current + 1` capped at `RequiredCount` only when:

    talk_to_npc: requirement.TargetID == interacted NPC ID
    return_to_quest_giver: requirement.TargetID == interacted NPC ID and requirement.TargetID == quest.QuestGiverID

After applying the proposed count to a copy, choose `ready_to_turn_in` only when every requirement reaches its required count; otherwise retain `active`. Completed or ready quests, no quest, wrong NPC, already-complete requirements, and non-NPC future types produce no mutation. Return zero or one mutation. If more than one active quest would match, return an explicit invariant error and perform no persistence; do not partially advance a list. Add table-driven pure tests for all cases, including strict Quest 1 ordering, invalid progress, and the multiple-match rejection.

Extend `character.QuestRequirementProgress` with `RequiredCount` and `SequenceIndex`. These are the immutable accepted-definition snapshot needed to validate durable results; presentation type, target, text, and reward continue to come from `content.QuestDefinition`. Update Supabase loading to select both columns, sort each quest's requirements by `SequenceIndex`, and reject duplicates/gaps before constructing progress; update world defensive copies, progress validation, and protocol-building tests accordingly. Whenever a player enters the world or an RPC returns progress, require every persisted ID/count/order value to match the current registry definition exactly. Reject entry or the mutation with a stable invalid-progress error on mismatch rather than silently changing an accepted quest. This plan treats deployed quest definitions as immutable; versioned definition changes are explicitly deferred.

Replace the narrow acceptance-only transport field with a coherent `CharacterQuestStore` interface implemented by `SupabaseQuestStore`. `AcceptCharacterQuest` now accepts the authoritative `content.QuestDefinition`, serializes only ordered `{requirement_id, required_count, sequence_index}` rows, and passes that snapshot to the database; it never accepts requirement metadata from a client command. Add `AdvanceCharacterQuestRequirement` plus the completion method used in Milestone 4. Do not expose Supabase types to transport or put persistence calls in the pure quest-flow service.

Create additive migration `supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql`. Never edit the applied foundation migration. Alter `character_quest_requirements` to add `required_count` and `sequence_index`, alter `character_quests` to add `requirement_count`, and migrate safely by first adding nullable columns. Before backfill, require every existing quest parent to be Quest 1 with exactly one `speak_with_crys` and one `return_to_gateway_crystal` child and no extras; abort rather than guessing if historical state differs. Backfill those rows (`speak_with_crys` count `1`/index `0`; `return_to_gateway_crystal` count `1`/index `1`; parent count `2`), then apply `NOT NULL` and checks. Require positive required/parent counts, nonnegative sequence indexes, `current_count <= required_count`, and uniqueness of `(character_id, quest_id, sequence_index)`. This one-time historical validation/backfill is the only ongoing migration logic allowed to name Crys or the Crystal.

Replace the old two-argument `accept_character_quest` RPC with a service-role-only acceptance RPC that receives character ID, quest ID, and the JSON requirement snapshot. Avoid leaving an executable overloaded legacy signature that could initialize rows without metadata. In one transaction validate a nonempty array, trimmed/unique requirement IDs, positive required counts, and unique contiguous zero-based sequence indexes; insert the parent with `requirement_count`, insert every child at `current_count = 0`, and return deterministic canonical progress including the stored metadata. An acceptance retry must compare the complete incoming snapshot to the stored rows and return unchanged only when they match exactly; otherwise reject a definition mismatch. The RPC trusts only this service-role caller to have resolved the registry. Browser roles retain SELECT-only RLS access to their own rows and cannot create or alter the snapshot.

Add service-role-only `advance_character_quest_requirement(p_character_id uuid, p_quest_id text, p_requirement_id text) returns jsonb`; do not accept caller-supplied count, status, required count, sequence, or row count. Lock the parent and all requirement rows. Reject zero rows, a row count unequal to parent `requirement_count`, invalid bounds/order metadata, duplicate/gapped sequence, and inconsistent parent status/count/timestamp combinations. For `active`, identify the lowest sequence whose count is below `required_count`, increment only when the named requirement is that current objective, and derive `active` versus `ready_to_turn_in` from all resulting counts. For `ready_to_turn_in`, return unchanged only when every requirement is complete. For `completed`, return unchanged only when every requirement is complete and `completed_at` is valid. Repeating an already-complete named requirement returns canonical state without resetting counts/status/timestamps; every other inconsistent transition rejects. Revoke execute on all quest mutation signatures from `public`, `anon`, and `authenticated`; grant only `service_role`.

Implement the store calls over the existing service-role HTTP client and canonical progress decoder. Advancement arguments are character ID, quest ID, and requirement ID only. Validate returned IDs/current counts/required counts/sequence/status against both the expected `questflow` mutation and immutable registry definition; HTTP failures or malformed results must not fabricate progress. Add `httptest` coverage for acceptance snapshot serialization and retry mismatch, request path/body/headers, absence of client-authored progression fields, canonical mapping, failure, malformed result, and idempotent-shaped result.

Add protocol message:

    {
      "type": "quest_progressed",
      "payload": {
        "requestId": "npc-interaction-2",
        "requirementId": "speak_with_crys",
        "quest": { ...full canonical QuestSummary... }
      }
    }

In `handleInteractNPC`, keep payload/auth/bound-player/runtime-NPC validation. Use the interaction service's common validation before quest planning. If no mutation matches, resolve and send the interaction normally without calling the quest store. If the planner reports multiple matches/invariant failure, send a controlled failure and perform no write. If one mutation matches, require the store, persist before memory, validate the database-derived canonical progress against the expected mutation, upsert it into world state, rebuild/refetch the player copy, send `quest_progressed`, then resolve and send `npc_interaction_started` from the updated journal. If store configuration or persistence fails, send `npc_interaction_failed` with stable reason `quest_progress_unavailable` or `quest_progress_failed`, do not mutate memory, and do not open the modal. Never accept quest/requirement/character identity from the interaction payload.

If the database commits but the player leaves or either WebSocket write fails, do not roll back. Database state is authoritative. A reconnect loads it; a duplicate Crys/Crystal interaction sees the already-complete requirement in memory and performs no new write. If `quest_progressed` is delivered but the following interaction response fails, retrying opens the correct interaction without advancing again.

Extend `QuestController` with `applyProgressed`, using the existing full-summary upsert and Menu-refresh callback. Forward the new message in `GameClient` before the correlated interaction response naturally arrives. Do not add a client method for completing a requirement and do not add requirement IDs to `sendInteractNPC`.

Add real-WebSocket tests for no-quest Crys information without a store, active Crys progress, Crystal-before-Crys no-op, duplicate Crys no-op, Crys-then-Crystal ready transition, wrong/out-of-range/forged interactions, persistence-before-memory/response, failure rollback, disconnect after commit, request correlation, unicast/privacy, and the guarantee that nonmatching interactions make no persistence call.

Acceptance: accepting Quest 1 snapshots the registry's two bounds/order entries atomically; a valid active interaction with Crys durably changes only `speak_with_crys` to `1/1`; a later Crystal interaction durably changes only `return_to_gateway_crystal` and status to ready; the progression RPC contains no Quest-1-specific branch; the browser never names either requirement; unrelated information remains read-only and cheap.

### Milestone 4: Add explicit turn-in, lock-idempotent reward, keep-playing snapshot durability, and summary privacy

Extend dialogue actions with `complete_quest`, still requiring a quest ID. Update dialogue validation/cross-validation so the offer variant contains exactly one `accept_quest` action, the ready variant contains exactly one `complete_quest` action for the same linked quest on a non-final page, and active/completed variants contain neither action. Retain deep defensive copies.

Replace the ready Crystal dialogue with two canonical pages. Page one has `allowBack: false`, text `You have completed every objective in First Steps Beyond Stone. Claim your reward when you are ready.`, the existing quest task card, and one choice `complete_rookguard_first_steps_beyond_stone` labeled `Complete quest` with action `{type: complete_quest, questId: rookguard_first_steps_beyond_stone}`. Page two has `allowBack: false` and text `First Steps Beyond Stone is complete. The Crystal grants you 25 experience.` The completed interaction text remains neutral and canonical: `First Steps Beyond Stone is complete. The Crystal has recorded your success.`

In the new migration, also add service-role-only `complete_character_quest(p_character_id uuid, p_quest_id text) returns jsonb`. Lock the parent and all requirement rows. Use the stored definition snapshot rather than Quest 1 IDs: require a nonzero row count equal to parent `requirement_count`, valid unique contiguous sequence metadata, every count exactly `required_count`, and a parent status of ready/completed with consistent timestamp. If ready, atomically set status `completed` and `completed_at = now()`. If already completed, preserve counts and timestamps and return canonical state. Return the same deterministic canonical quest JSON shape used by acceptance and advancement, including required counts and sequence indexes. Do not lock or update `characters`; do not accept a reward/snapshot argument or return character progression fields. Revoke browser execution and grant only `service_role`.

Implement `CompleteCharacterQuest` on the store so it returns `character.QuestProgress`, using the existing canonical decoder and defensive validation rather than a completion-specific reward result. Add store tests for first completion, already-completed retry, service-role headers, HTTP/malformed failures, and canonical result validation.

Add `world.State.ApplyPlayerQuestCompletion(playerID, progress, experienceReward)` under one lock. Validate/find the player and locate the existing live quest. Award only when existing status is `ready_to_turn_in`, incoming status is `completed`, quest IDs and accepted-definition metadata match, and completion does not regress/alter canonical counts. For that transition, replace progress and call the existing `character.AwardCharacterXP`; if existing status is already `completed`, preserve character progression and apply zero reward. Reject every other transition. Return a fully detached `RuntimePlayer` snapshot captured after the mutation and the actual applied reward amount. The transport uses the delta only for invariant checks/logging; client level presentation is derived from the authoritative snapshot. Add sequential and concurrent duplicate-call tests, the 75/100 + 25 level boundary, canonical transition rejection, nested quest/skill/magic/inventory copy isolation, and absent-player behavior.

Complete `world.copyRuntimePlayer` as a persistence-safe deep copy by cloning every non-nil `PlayerStats.Skills` progress pointer in addition to existing quest, inventory, magic, and effect copies. Add mutation-after-copy tests for every persisted nested structure. The complete snapshot in this plan means every field currently projected by `SaveRuntimePlayer`: position, level/XP, HP/mana, specialization points, skills, equipment, inventory, elemental marks, paths, and learned marks. Quest rows remain immediately persisted by the quest store; selected target, cooldown timestamps, prepared spell, and active effects remain intentionally transient.

In the same additive migration, secure `save_runtime_character_state`. Revoke its existing signature from `public`, `anon`, and `authenticated`, grant only `service_role`, and replace its ownership predicate with a character-existence check suitable for a server-only writer; `auth.uid()` is not a valid service-role ownership identity. Retain `security definer`, a fixed `search_path`, the complete existing projection, and database constraints. Add a SQL authorization test proving an owning authenticated user can no longer execute it while service role can save a disposable character. The browser still reads its own rows through RLS and never receives the service-role key.

Split `server/internal/persistence/supabase_characters.go` by capability without duplicating serialization. Keep an anon-key/user-token character reader and `CharacterAuthorizer` for world entry and summary ownership. Add a service-role runtime saver, using existing `SUPABASE_SERVICE_ROLE_KEY`, whose `SaveRuntimePlayer(ctx, player)` accepts no access token. Wire loader/authorizer when URL plus anon key exist and wire saver when URL plus service-role key exist; log missing read versus write configuration separately. The server already needs the same service-role environment variable for quest persistence, and it must never enter a `VITE_` value.

Add a transport-owned keep-playing path `persistRuntimePlayerSnapshot(ctx, snapshot)`. It validates the configured server-owned `CharacterSaver` and detached snapshot identity, then calls `SaveRuntimePlayer`; it never reads/removes/re-adds world state or changes client/session/visibility state. Refactor `handleSaveAndLeaveWorld` to call the same narrow helper after its existing remove/freeze step so serialization/error mapping is not duplicated, while retaining restore-on-failure and leave side effects only in the leave handler. Remove the stale access-token prerequisite from both save paths. Add tests proving completion persistence invokes the complete service-role payload/RPC for the bound runtime player and never calls `RemovePlayer`, `ReleaseClientPlayerID`, or player-left broadcasting; authenticated clients cannot supply any saved field.

Add protocol commands/responses:

    complete_quest: {
      requestId,
      questId,
      npcId
    }

    quest_completed: {
      requestId,
      quest,
      rewardExperience,
      player
    }

    quest_complete_failed: {
      requestId,
      questId,
      reason
    }

Implement `handleCompleteQuest` with the same identity/giver/NPC validation discipline as acceptance. A first completion requires authenticated bound player, canonical ready progress with every requirement complete, the real giver runtime NPC, same zone, and inclusive current range. Resolve the canonical reward amount from the immutable quest definition. Call quest persistence before live mutation, without passing the reward or character snapshot. Validate the database-derived result including its accepted-definition metadata, then call `ApplyPlayerQuestCompletion`; the world method—not the handler—decides whether 25 or 0 XP applies internally and returns the detached post-mutation snapshot. Persist that complete snapshot through the service-role saver before acknowledgement. Only after both persistence calls succeed, project the saved snapshot to the existing full `PlayerSnapshot` shape and unicast `quest_completed` with canonical `rewardExperience: 25`, never the applied-this-call delta, plus the authoritative player. The quest-completion path does not need a separate `character_level_up` message: the client compares its previous level with the returned authoritative level and presents the transition once. Other gameplay's existing level-up message remains unchanged. Retain `character_refresh_required` only for controllers that need to refetch non-snapshot summary details.

If the complete snapshot save fails after the quest/live mutation, retain the completed live journal and one applied reward, send `quest_complete_failed` with stable reason `character_persistence_failed`, and keep the current modal action retryable; never roll back XP or the durable quest. A same-runtime retry validates the payload/quest/giver, calls `ApplyPlayerQuestCompletion` with the canonical completed progress (which returns zero new XP and a fresh snapshot), retries the full snapshot save, and acknowledges only after it succeeds. Closing instead of retrying leaves the reward in live state and the existing save-and-leave path remains a fallback. A client timeout/ignored response after the snapshot commit may safely retry; a real WebSocket write failure removes the runtime player, but both quest and character state are already durable. A process failure between the quest commit and snapshot commit remains the explicitly documented cross-RPC window.

Extend the TypeScript action union and `GameConnection.sendCompleteQuest`. Extract the pending-operation correlation/generation/timeout/late-response logic into a pure quest operation state object used by `QuestController`, with injected clock callbacks and no DOM/Pixi imports. It distinguishes acceptance and completion while retaining request IDs, journal upsert, callbacks, late authoritative updates, and teardown settlement. Keep 10 seconds for single-RPC acceptance and use a named 20-second completion timeout because the server performs two sequential five-second persistence requests. Add `complete(questId,npcId)` and `applyCompleted`/`applyCompleteFailed`. `NPCController` switches typed dialogue actions: acceptance delegates to `QuestController.accept`; completion delegates to `QuestController.complete`. Only a successful authoritative response lets `ConversationModal` advance to the reward page; `character_persistence_failed` leaves the action retryable without locally completing the journal, and the visible Close action is re-enabled after failure/timeout.

On every successful `quest_completed`, upsert the canonical quest and apply `payload.player` to `GameScene` and `GameShell` regardless of whether the level changed. Compare the previous and returned character levels before replacement and call the existing level-up presentation only for a positive transition; duplicate/late responses carrying the same level produce no second presentation. Synchronize magic/player controllers from the applied snapshot. Treat `rewardExperience` as immutable quest display data, so a successful retry still reports 25 while the world method correctly applied zero during that request.

Prevent stale actions after a late authoritative acceptance/completion. `QuestController` must report a late authoritative change through a narrow callback. If the currently displayed quest dialogue still contains an action made invalid by the new quest state, `NPCController` must invalidate/close it and re-interact with the same NPC to fetch canonical server dialogue when connected; if refresh cannot be sent, close it and show a status instead of retaining a stale button. Normal correlated success continues through the awaited choice and must not be replaced mid-advance. Preserve conversation-generation safety.

Add authenticated ownership to character summaries. Define a narrow `CharacterAuthorizer` transport capability implemented by the user-token character reader through an ownership-only RLS-filtered lookup; do not reload/replace live state. `CharacterSummaryHandler` requires `Authorization: Bearer <access token>`, validates the requested player ID and ownership before `State.PlayerCopy`, returns service unavailable without a configured authorizer, and returns the same non-enumerating unauthorized response for missing/malformed/expired/other-account credentials. Wire the capability when the reader is configured. Change game construction to inject `getAccessToken(): Promise<string | undefined>` backed by the current Supabase session rather than the route's captured string. Inject an authenticated summary-loader closure into character/magic controllers and the direct HUD refresh caller; each fetch awaits a fresh token immediately before adding the header. Never place the token in a query string or log it. Add HTTP/store/client tests for owned success, token rotation after game startup, absent sessions, and every rejection case; another runtime player ID must reveal neither summary nor existence. No WebSocket token-update message is added in this plan.

Add Vitest and a `pnpm test` script. Test the pure quest operation state with fake clock/connection callbacks for correlated acceptance/completion, timeout then late success, late failure, snapshot-persistence failure then retry, generation replacement, teardown settlement, duplicate messages, and stale-action invalidation signals. Keep DOM layout, Pixi rendering, and focus behavior in explicit manual tests; do not introduce jsdom or a rendering harness.

Add transport tests for active/not-ready rejection before persistence, wrong giver/NPC/zone/range, exact range, quest-persist-before-live-apply-before-snapshot-save-before-ack ordering, canonical SQL/store result validation, first runtime reward, full detached snapshot contents, authoritative non-level-up progression, client-derived one-time level-up presentation, sequential and concurrent duplicate completion, already-completed same-runtime snapshot retry returning canonical reward 25 with zero internal applied delta, forged character fields, quest-persistence failure without live mutation, snapshot-persistence failure retaining one live reward, client timeout/ignored response after both commits, actual write failure/disconnect after both commits, unicast/privacy, and completed journal/reward projection after reconnect. Assert an authenticated browser cannot invoke the character saver, a successful completion saves immediately through service role, and later logout remains idempotent.

Acceptance: the player can turn in only at the real Crystal after both requirements; the quest moves to history with a durable completion timestamp; the world lock awards 25 XP once in the single game-server process; the complete post-reward durable-runtime snapshot is saved through a server-only writer without logging the player out; a positive response means both saves completed and synchronizes authoritative player progression; sequential/concurrent/timeout retries cannot duplicate reward or level-up presentation; an actual post-save disconnect reloads completed quest and rewarded character state; no browser can forge runtime state and no HTTP or WebSocket path exposes another player's journal.

### Milestone 5: Verify the complete flow and record evidence

Run every automated and manual check below. Update `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` with timestamps, observed results, deviations, and concise transcripts. Do not mark complete merely because compilation passes.

Use source assertions to prove Crys prose exists only in server content/tests, the client never sends requirement IDs/counts/status, `NPCController` contains no `rookguard_crys` or Crys topic branches, and the two interaction types are the only allowed values. Inspect the built client and browser network traffic in addition to `rg`; string checks support but do not replace behavioral proof.

Update `docs/development.md` so `/dev/player/character-summary` is documented as requiring a current bearer token and returning only the authenticated owner's live character. Update `docs/architecture.md` so its persistence section distinguishes user-token/RLS loading and authorization from service-role-only quest/runtime writes, records the registry-derived accepted requirement snapshot, and qualifies reward idempotence by the existing one-process runtime assumption. Do not rename `.agent/PLANS.MD`; that uppercase filename is the path tracked by Git.

### Work explicitly deferred to future ExecPlans

Do not turn the quest-triggered snapshot helper into periodic persistence. A future runtime-persistence ExecPlan must design dirty-player tracking, scheduling, retries/backoff, shutdown flushes, per-player serialization, snapshot revisions or compare-and-swap, and crash recovery before any timer or background writer is introduced.

Do not claim atomic durability across quest completion and the character reward snapshot. A future durability/reconciliation ExecPlan must choose among one database transaction, a durable reward-delivery/outbox marker, completion revisions, or explicit repair of a completed quest whose reward snapshot did not commit. This plan retains and documents that narrow cross-RPC process-failure window.

Do not add distributed coordination. A future scaling ExecPlan must own session leases, duplicate-session protection across processes, versioned saves, cross-process reward idempotence, and zone ownership/routing. This plan remains correct for the documented one-Go-process deployment.

Do not mutate accepted quest definitions in place. A future quest-versioning/catalog ExecPlan must define immutable versions or new quest IDs, migration of in-progress journals, definition hashes or durable catalog tables, repeatable quests, and parallel versus sequential objective groups. Until then, requirement ID/count/order is immutable after deployment and registry/persisted mismatches fail explicitly.

Do not advance several quests from one gameplay event or add WebSocket token refresh here. Atomic multi-quest batching needs its own transaction and reconciliation semantics. WebSocket reauthentication belongs with automatic reconnect/session-lifecycle work; this plan needs only a current-token provider for independent authenticated HTTP summaries.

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
    gofmt -w internal/character/quest.go internal/questflow/service.go internal/questflow/service_test.go internal/persistence/supabase_quests.go internal/persistence/supabase_quests_test.go internal/protocol/quest_messages.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_npcs_test.go internal/world/state_quests.go
    go test ./internal/questflow ./internal/persistence ./internal/protocol ./internal/interaction ./internal/transport ./internal/world

Implement and verify Milestone 4:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w cmd/game-server/main.go internal/content/dialogue.go internal/content/registry.go internal/content/*_test.go internal/persistence/supabase_characters.go internal/persistence/supabase_characters_test.go internal/persistence/supabase_quests.go internal/persistence/supabase_quests_test.go internal/protocol/quest_messages.go internal/transport/http.go internal/transport/http_test.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_quests_test.go internal/world/state_players.go internal/world/state_players_test.go internal/world/state_quests.go internal/world/state_quests_test.go
    go test ./internal/content ./internal/character ./internal/questflow ./internal/persistence ./internal/protocol ./internal/interaction ./internal/transport ./internal/world
    cd ../client
    pnpm install
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

Add `supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql` as a transactional/pgTAP contract test for historical Quest 1 metadata backfill, generic registry-snapshot acceptance, acceptance retry mismatch, required-count bounds, contiguous order, missing/extra row counts, explicit active/ready/completed transition behavior, premature readiness, idempotent advancement/completion, timestamp stability, and browser-role denial. It must also prove that authenticated—even owning—users cannot execute `save_runtime_character_state`, while service role can save a disposable character. It must create and clean up only disposable test data. The repository currently has no `supabase/config.toml`; if a local Supabase CLI and Docker are already available, initialize and review a local-only config (never add a project reference or secret), then execute the complete migration chain and SQL test without linking a remote project:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    supabase init
    supabase start
    supabase db reset
    supabase test db supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql

Do not install tooling silently or substitute the linked remote project. If local prerequisites are unavailable, record that fact in `Progress`, provide the same executable test file to the user, and keep remote SQL validation pending the manual checkpoint below.

Do not apply the migration remotely from this plan's implementation session. After authoring the untracked file, provide the exact path, full diff, and checksum for the user's review:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff --no-index -- /dev/null supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql
    shasum -a 256 supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql

`git diff --no-index` exits `1` when it successfully reports differences; treat that documented status as expected, not as validation failure. The user owns linking/selecting the development project and applying the SQL manually. The implementer must not run `supabase login`, `supabase link`, `supabase db push`, or remote SQL, and must not ask for Supabase credentials or expanded permission. Record in `Progress` that remote database and in-game persistence validation are waiting for user confirmation, while continuing every local/unit check that does not require the migration. After the user confirms successful application, run the connected smoke scenarios below only through an already-configured development runtime or with separate explicit authorization; otherwise give the user the exact migration test procedure and record the results they report. Never reapply the migration as part of validation.

Run final repository gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...
    cd ../client
    pnpm test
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

Before final handoff, inspect the documentation changes alongside code and migration changes:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff -- docs/development.md docs/architecture.md .agent/02-crys-information-dialogue-quest-one-completion.md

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
- More than one matching active quest is rejected before persistence; no partial multi-quest promise remains.
- Matching progress persists before live state and responses; failure leaves live state unchanged and prevents a misleading modal.
- The client never supplies character, quest, requirement, count, or status fields in `interact_npc` beyond existing request/NPC identity.
- Quest progress and interaction responses are unicast and leak no other player's journal.
- Quest acceptance snapshots required counts and contiguous sequence indexes from the server registry, rejects empty/duplicate/invalid metadata, and rejects a retry whose definition differs from stored progress.
- The migration backfills the two historical Quest 1 rows correctly, but the ongoing advancement/completion RPC bodies contain no Crys/Crystal requirement branch.
- The advancement RPC accepts no next count/status/definition metadata, uses stored bounds/order, derives status itself, and rejects row-count, sequence, bound, timestamp, and parent-status inconsistencies.
- Loaded/RPC-returned snapshot metadata must match the current immutable registry definition; mismatches fail world entry or the mutation rather than rendering changed semantics.

Automated completion acceptance must prove:

- `complete_quest` is accepted only from the ready dialogue and references the linked quest.
- Active/incomplete quests, forged NPCs/givers, wrong zone/range, missing authentication, invalid progress, and malformed persistence results fail before live mutation.
- The database operation marks completed and sets completion time while touching only quest progression tables; it never updates the `characters` row.
- Completion rejects missing/extra/excessive/incomplete requirement rows even if the parent status was forged ready.
- An already-completed retry preserves timestamps/counts and reports canonical success without another transition.
- `ApplyPlayerQuestCompletion` inspects existing status under its lock; exactly one of concurrent duplicate ready-to-completed calls adds the definition's 25 XP and all others add zero.
- Go's existing character threshold remains authoritative; at level 1 with 75 XP, the live reward produces level 2 with 0 current XP and applying the successful authoritative completion snapshot produces one client level-up presentation even after a failed-save retry.
- The world method returns a fully detached post-reward snapshot; mutating live skills, quests, inventory, magic, or scalar progression after capture cannot change the saver payload.
- The keep-playing persistence path writes the entire existing durable projection through service role after reward application and performs none of save-and-leave's removal/session/broadcast behavior.
- `save_runtime_character_state` is unavailable to `anon` and `authenticated`, including the owning user; both keep-playing and save-and-leave use the server-only writer and accept no client snapshot or access token.
- A snapshot-save failure returns `character_persistence_failed`, retains one live reward/completed journal, and a same-runtime retry persists a fresh snapshot without another reward.
- A client timeout/ignored late response after both commits preserves one reward and retry is harmless. A real WebSocket write failure removes the runtime player, but the already-saved reward reloads. A process failure between the separate quest and snapshot commits remains the explicit residual window.
- Every successful completion response reports canonical reward 25 and applies an authoritative player snapshot; a retry with zero internally applied XP never displays reward zero, and non-level-up XP updates the scene state.
- Completion uses a 20-second client timeout while acceptance retains 10 seconds; fake-clock tests cover responses between 10 and 20 seconds and timeout after 20.
- The completion response, visible non-continuation modal Close action, Menu partition, privacy, and late-authoritative stale-action recovery work.
- Missing/malformed/expired/other-owner bearer tokens cannot read `/dev/player/character-summary`; an owned current token can read only its character, authorization occurs before live-player lookup, and a refreshed token obtained after game startup succeeds where the captured expired token fails.
- The existing save-and-leave path uses the shared snapshot persistence helper and remains behaviorally unchanged.
- Pure client tests deterministically cover operation correlation, timeout/late messages, snapshot-save retry, generation replacement, teardown, duplicate messages, and stale-action signals.

Database authorization smoke acceptance uses a disposable development character after the user has manually applied the migration. Through an already-configured development runtime—or manually by the user if remote access has not been authorized—accept Quest 1, advance Crys, repeat Crys, advance Crystal, complete, and repeat completion. Verify:

    status after Crys: active
    speak_with_crys: 1
    speak_with_crys required_count/sequence_index: 1/0
    return_to_gateway_crystal: 0
    return_to_gateway_crystal required_count/sequence_index: 1/1
    parent requirement_count: 2
    status after Crystal: ready_to_turn_in
    both requirements: 1
    status after completion: completed
    completed_at: non-null and unchanged by retry
    live character XP delta after first completion: exactly 25
    durable character XP delta before quest_completed: exactly 25
    live/durable character XP delta after same-runtime repeated completion: exactly 0
    player remains bound, visible, and in world after snapshot save
    later save-and-leave preserves the same rewarded progression

After the user confirms manual migration application, attempt all quest mutation RPCs and `save_runtime_character_state` with anon and authenticated browser credentials and expect permission denied, including when authenticated owns the target character. Confirm the configured server can accept/progress/complete and save that bound character through service role. Direct authenticated table INSERT/UPDATE/DELETE remains denied; own-row SELECT remains allowed by RLS; another account sees no rows. The implementer records the user's application confirmation and the smoke-test evidence, not database credentials or permission changes.

Manual desktop acceptance at approximately `1280×800`:

1. Enter Stage 2 and confirm the existing Crystal and automatic offer are unchanged. Confirm Crys appears at the upper-left interior corner as an amber/gold circle labeled `Crys`, not as a player-colored or magenta fallback circle.
2. Confirm Crys occupies a real body at `(4,11)`: predicted and authoritative movement stop at the body without making the underlying dirt unwalkable. Confirm tapping empty space near Crys does not interact.
3. Before accepting Quest 1, walk within one unit and interact. Confirm the information modal opens, no quest appears/changes, and no persistence request occurs.
4. Inspect the modal: main purpose spans the top; five topic rows appear left; the first is selected; the right side shows its text. Select every topic and confirm only the right content changes, focus/active state is clear, content scrolls, and no extra WebSocket message is sent. Exercise programmatic replacement in both directions and confirm exactly one quest/information modal and backdrop remains, focus moves into the replacement, and the visible keyboard/touch Close action restores game input without running a dialogue continuation.
5. Accept Quest 1 from the Crystal. Confirm the journal begins `0/1` Crys and `0/1` Crystal and XP is unchanged.
6. Interact with the Crystal before Crys and confirm it reminds the player to speak with Crys without progressing return.
7. Walk to Crys and interact. Confirm the server sends `quest_progressed` before the information interaction, Menu shows Crys `1/1` and Crystal `0/1`, status remains active, and Crys's information modal still behaves identically.
8. Interact with Crys again and confirm no additional count/write. At the Crys interaction position, confirm the Crystal remains out of range; move back toward it before interacting.
9. Interact with the Crystal and confirm the return becomes `1/1`, status becomes ready, and the ready dialogue shows only `Complete quest`; no XP has yet been awarded.
10. Close the ready dialogue once and confirm the quest remains ready with no XP, then reopen and select `Complete quest`. Confirm the Close action is disabled only while the request is pending and the UI can wait beyond 10 seconds up to its 20-second completion deadline while the quest transaction, lock-owned reward, and service-role full character snapshot save run. On success, confirm the player remains present/controllable, no player-left event is broadcast, the UI advances to the 25 XP reward page, the quest moves to History, the authoritative scene/Menu/HUD progression updates even without a level, exactly 25 XP is both live and durable before acknowledgement, and level-up presentation appears once when applicable.
11. Reopen the Crystal and confirm completed dialogue has no turn-in action. Reopen Crys and confirm information remains available and causes no quest mutation.
12. Exercise quest-persistence failure before Crys progress and completion; confirm no live journal/XP mutation. Separately fail the post-reward character snapshot save; confirm the quest/live reward remain completed exactly once, the modal reports a retryable save failure without advancing, and its Close action is enabled. Retry after restoration and confirm the snapshot saves without another XP award while the successful response still presents the canonical 25 XP and authoritative progression. Close instead of retrying once and confirm normal save-and-leave still persists the retained live reward through the same server-only writer.
13. Exercise a client timeout/ignored response while the socket/runtime survives after both saves; confirm the late authoritative response or retry produces no duplicate. Separately force a real `quest_completed` write failure/disconnect after both saves; confirm the runtime is removed as today, reconnect reloads completed history and rewarded XP, and the test never claims the old runtime survived.
14. Use save-and-leave after successful completion and confirm it preserves the same rewarded progression without duplication. Record the residual process-failure behavior at each boundary: before quest commit nothing changes; after quest commit but before snapshot commit the quest may be durable without reward; after snapshot commit both reload correctly. Periodic persistence/reconciliation remains deferred.
15. With two Stage 2 characters, confirm Crys/Crystal remain shared visible colliders while quest updates and completion messages stay private. Call `/dev/player/character-summary` with no token, malformed/expired token, and player A's token for player B; expect the same unauthorized response and no existence leak. Let the initial access token expire/replace it in the fake or development auth session and confirm the next summary request obtains the current token and A can still read only A. Forge `characterId`, requirement/count/status fields, the old Crystal ID, Crys as giver, and unknown NPCs; confirm no unauthorized mutation. Attempt the full runtime-save RPC as A and confirm permission denied even for A's character.

Repeat the rendering, topic selection, progress, turn-in, and completed-history flow at supported `844×390` landscape and `390×844` portrait/fallback dimensions. Confirm two-column information layout remains usable in landscape, fallback rotation is aligned, stacked narrow behavior does not clip, both modal types block movement, touch targets are usable, and closing returns input to the game.

## Idempotence and Recovery

Content and placement initialization are deterministic. Default registries fail before the server accepts players when a type/content/target/placement is invalid. Runtime placement builds a temporary map and swaps it only after complete validation, so partial Crys initialization cannot create an invisible collider. Repositioning Crys later means changing only the world placement entry and its placement tests.

Information interaction without a matching active requirement is read-only and freely retryable. Topic selection is entirely local and resets to the first topic when reopened. Snapshot replacement recreates one view per NPC ID and never duplicates Crys.

Requirement advancement is monotonic and idempotent. The client cannot name a requirement. The quest-flow service returns at most one mutation from the first incomplete authoritative requirement. Acceptance atomically snapshots registry-derived required counts/order and expected row count; SQL thereafter validates this stored contract, increments only the lowest-sequence incomplete objective without exceeding its required count, and derives status. Repeating Crys or Crystal after their requirement is complete returns canonical state without a new transition. If the database commits and a response is lost, reconnect loads the committed count; retry opens the correct presentation without incrementing again. A registry/persistence metadata mismatch fails explicitly. A hypothetical multiple-match journal fails before any write until an atomic batch is deliberately designed.

Quest completion uses one quest-progression database transaction. The first ready-to-completed transition sets `completed_at`; an already-completed retry returns canonical state without changing counts or timestamps. The completion RPC validates stored row count, bounds, sequence, full completion, parent status, and timestamps and never updates the `characters` table. After it succeeds, `ApplyPlayerQuestCompletion` compares old/new journal states under the world lock. Only a real ready-to-completed transition applies the canonical reward; concurrent or sequential completed-to-completed calls apply zero in the one authoritative game-server process. The method returns the fully detached post-mutation player snapshot used for character persistence.

The keep-playing snapshot helper persists the returned complete durable projection with the server/service-role-only character saver and has no leave side effects or access-token dependency. Do not acknowledge completion until it succeeds. On failure, retain live completed/reward state and allow the same modal action to retry; the lock-owned transition returns zero new reward and a fresh snapshot. The successful response still carries canonical reward 25 and the authoritative saved player, so client presentation does not depend on the applied-this-call delta. If the player uses the visible Close action, ordinary save-and-leave still persists the retained state through the same server writer. Never roll back XP independently of quest status.

If a client merely times out after the dedicated 20-second completion budget or ignores the response after both commits, a retry is harmless. Applying the same authoritative player level twice produces no repeated level-up presentation. If the final WebSocket write fails, the handler exits and removes the live player, but reconnect loads both durable commits. A process failure after the quest transaction but before the character snapshot commit can still load completed without reward because the two RPCs are not atomic; record this residual boundary honestly. The future periodic/reconciliation plan may address it. Do not create a reward-only write, timer, autosave, or reward marker here.

`persistRuntimePlayerSnapshot` and save-and-leave share the server-owned serializer/saver helper, not lifecycle. Completion supplies a detached copy and keeps the player active; save-and-leave removes/freezes first and retains restore/release/broadcast behavior. The saver accepts neither a player access token nor client-authored projection. Because this plan introduces no periodic concurrent saver, the per-client WebSocket loop serializes these two calls. A future periodic saver must add per-player save ordering/revisions before it runs concurrently.

If implementation stops between milestones, update every living section and keep completed milestones passing. Do not edit an applied migration, apply the new migration on the user's behalf, or manually rerun it. Use disposable development characters for smoke tests after the user confirms application, and delete them through normal account/character cleanup so cascade removes quest rows. Never use destructive Git recovery; reverse only plan-owned hunks after inspecting the diff.

## Artifacts and Notes

The finished player flow is:

    accept at Crystal
      registry requirement snapshot persisted atomically:
        speak_with_crys required 1, sequence 0
        return_to_gateway_crystal required 1, sequence 1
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
      one lock-owned live transition: +25 XP and detached full snapshot
      keep-playing service-role SaveRuntimePlayer: complete durable projection persisted
      quest_completed acknowledgement: canonical 25 XP + authoritative player snapshot
      reward page, Quest History, character refresh/level-up when applicable

    continue playing in the same session
      player remains bound, visible, and controllable

Crys's position is intentionally temporary. Do not change either Stage 2 map JSON file in this plan. The final map expansion can move the placement and redesign paths without touching Crys's identity, information content, quest target, or protocols.

The client sends no requirement mutation message. The only relevant client commands remain:

    {"type":"interact_npc","payload":{"requestId":"npc-interaction-2","npcId":"rookguard_crys"}}

    {"type":"complete_quest","payload":{"requestId":"quest-complete-1","questId":"rookguard_first_steps_beyond_stone","npcId":"rookguard_gateway_crystal"}}

The second command is a deliberate turn-in action, not a claim that requirements are complete. The server revalidates ready status, giver identity, runtime presence, zone, range, registry-compatible accepted counts/order, and persistence result. The browser sends neither the accepted requirement snapshot nor any full character-save state.

## Interfaces and Dependencies

No new runtime library, art asset, map, service, environment variable, state framework, event bus, ECS, or scripting engine is required. Add Vitest as a client development dependency and a `pnpm test` script for pure quest-operation tests only. Use existing Go standard library, `github.com/coder/websocket`, Supabase REST conventions, browser WebSocket/DOM APIs, Pixi.js `Graphics`/`Text`, and existing CSS textures.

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

    type QuestRequirementProgress struct {
        RequirementID string
        CurrentCount  int
        RequiredCount int
        SequenceIndex int
    }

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
        AcceptCharacterQuest(context.Context, string, content.QuestDefinition) (character.QuestProgress, error)
        AdvanceCharacterQuestRequirement(context.Context, string, string, string) (character.QuestProgress, error)
        CompleteCharacterQuest(context.Context, string, string) (character.QuestProgress, error)
    }

    type CharacterSaver interface {
        SaveRuntimePlayer(context.Context, *world.RuntimePlayer) error
    }

    world.State.ApplyPlayerQuestCompletion(
        playerID string,
        progress character.QuestProgress,
        experienceReward int,
    ) (snapshot world.RuntimePlayer, appliedRewardExperience int, err error)

    type CharacterAuthorizer interface {
        AuthorizeCharacter(context.Context, string, string) error
    }

    Server.persistRuntimePlayerSnapshot(
        context.Context,
        world.RuntimePlayer,
    ) error

Define `CharacterQuestStore`, `CharacterSaver`, and `CharacterAuthorizer` in `server/internal/transport/server.go`, matching the repository's capability-interface pattern. Reuse `character.QuestProgress` plus its accepted requirement metadata for quest persistence; the completion RPC never writes character progression. The world method owns transition/reward idempotence and returns the snapshot to the transport helper. `CharacterAuthorizer` validates bearer-token ownership without importing concrete Supabase types into transport. `CharacterSaver` is implemented only by the service-role runtime writer and has no access-token parameter.

Stable completion protocol at completion includes:

    type QuestCompletedPayload struct {
        RequestID        string
        Quest            QuestSummary
        RewardExperience int
        Player           PlayerSnapshot
    }

`RewardExperience` is always the immutable registry reward for the completed quest. The internal applied reward returned by `ApplyPlayerQuestCompletion` is not serialized. `Player` is projected from the snapshot that was successfully persisted and is applied on every client success.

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
      pure operation-state delegate, journal application, Menu refresh callback

    QuestOperationState
      request correlation, operation kind, timeout/generation/late-message logic,
      10-second acceptance and 20-second completion budgets,
      deterministic tests with fake clock and connection callbacks

    ConversationModal
      linear quest-dialogue pages, asynchronous actions,
      opt-in visible non-continuation Close action

    InformationDialogueModal
      information header, topic selection, detail rendering, close/lifecycle

    GameShell
      owns both modals, enforces exactly-one blocking interaction,
      reports whether a blocking interaction is open

    CurrentAccessTokenProvider
      asynchronously reads the current Supabase browser session for each
      authenticated character-summary request; never reused for persistence

Keep NPC placement/body in `world`, immutable text/interaction type in `content`, requirement rules in `questflow`, durability in `persistence`, live copies in `world.State`, orchestration/security in `transport`, semantic JSON in `protocol`, and presentation state in client controllers/modals. That separation is the primary architectural acceptance criterion of this plan.

Plan revision note (2026-07-22 01:11Z): Initial research-only ExecPlan created after the two completed plans and current implementation were reviewed and the user finalized `quest_dialogue`/`information_dialogue`, circle rendering, server-derived interaction progress, and temporary existing-chamber placement. No application code was changed.

Plan revision note (2026-07-22 02:20Z): Made remote Supabase migration application a user-owned manual checkpoint; this plan authors and tests the migration locally but never applies it or requests database access. No application code was changed.

Plan revision note (2026-07-22 02:20Z): Corrected the reward interpretation after user clarification. Quest completion awards the canonical 25 XP immediately to live runtime character progression, while the completion RPC persists only quest progression. The existing logout/save-and-leave path later persists the updated runtime XP; immediate/periodic character persistence and reconciliation of the pre-logout loss window remain for a future ExecPlan. No application code was changed.

Plan revision note (2026-07-22 03:07Z): Incorporated the validated external-review findings and superseded the prior logout-only reward persistence boundary. This revision initially made SQL own a Quest-1-specific exact counts/order/status contract; the 04:42Z revision below replaces that ongoing hard-coding with a registry-derived accepted snapshot. The world lock owns reward idempotence, summaries require bearer-token ownership, progression is scoped to one mutation, blocking modals are mutually exclusive, focused Vitest state-machine coverage and SQL contract tests are required, and disconnect scenarios are distinguished precisely. Quest completion now captures and persists the complete post-reward durable-runtime snapshot through a keep-playing reuse of the existing character saver before positive acknowledgement; periodic persistence remains deferred. Remote Supabase application remains user-owned. No application code was changed.

Plan revision note (2026-07-22 04:42Z): Incorporated the second external review and the user's durable `required_count` recommendation. The accepted requirement contract now snapshots registry-derived required counts, sequence indexes, and expected row count so ongoing SQL is generic; only historical Quest 1 backfill names its two existing rows. Complete runtime writes are service-role-only and separated from token/RLS reads, character summaries obtain current tokens per request, NPC quest dialogue gains a visible non-continuation Close action, completion uses a 20-second timeout and returns canonical reward plus authoritative player snapshot, SQL parent-state transitions are explicit, and the one-process idempotence boundary is stated. Periodic/reconciled persistence, multi-process coordination, quest versioning/catalogs, multi-quest batching, and WebSocket reauthentication remain named future ExecPlans. `docs/development.md` and `docs/architecture.md` updates are part of implementation. Remote Supabase application remains user-owned. No application code was changed.
