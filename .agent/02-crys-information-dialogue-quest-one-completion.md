# Add Crys's information dialogue and complete the first RookGuard quest

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer should be able to start with only the working tree and this file; do not assume access to the design conversation that produced it.

## Purpose / Big Picture

After this work, Stage 2 contains a second authoritative runtime NPC named Crys. Crys is a humanoid construct created by the RookGuard Gateway Crystal to represent the people an adventurer will meet outside the trial. Until character art exists, the client renders Crys as a clearly labeled circle distinct from local and remote player circles. Crys temporarily stands at `(4,11)` in the existing `rookguard_zone2` Crystal chamber; moving him after the zone map expands requires changing one placement entry rather than changing content, protocol, or quest logic.

Interacting with Crys opens a server-authored information dialogue rather than the Crystal's page-by-page quest dialogue. The information dialogue shows Crys's purpose across the top and a lower two-column layout: topic buttons in rows on the left and the selected topic's information on the right. Crys explains the Gateway Crystal, simulated people and services, future hunting areas, skills, and shops/equipment. Topic selection is local presentation state and causes no additional WebSocket request.

The same interaction completes the first requirement of “First Steps Beyond Stone” when that quest is active. The player then returns to the Gateway Crystal. That authoritative interaction completes the return requirement and changes the quest to `ready_to_turn_in`. When the quest is accepted, the server snapshots each registry requirement's ID, required count, and sequence into the character's durable quest rows. Later SQL progression derives bounds, ordering, and readiness from that accepted snapshot rather than duplicating Crys- or Crystal-specific rules. The Crystal presents a `Complete quest` action. Completing the quest durably changes its status to `completed` and records its completion time. Under the world-state lock, the server then recognizes the actual live `ready_to_turn_in → completed` transition, awards the existing 25 XP exactly once within the repository's single-game-server runtime assumption, and captures a detached complete durable-runtime snapshot. A new server-owned keep-playing persistence path saves that full snapshot through a service-role-only character saver before the server acknowledges completion; it does not remove the player, release the client binding, broadcast a departure, or close the session. The Menu moves the quest from Active Quests to Quest History with authoritative character progression and the reward already durable.

The client never claims that a quest requirement is complete. It sends ordinary gameplay actions such as `interact_npc` and `complete_quest`. A server-side quest-flow service derives consequences from the authenticated player, runtime NPC, immutable quest definition, and in-memory journal. Unrelated NPC interactions perform only an in-memory no-op check and make no database call.

The completed behavior is visible by accepting Quest 1 from the Crystal, walking to Crys, opening and browsing his information dialogue, observing Crys become `1/1`, returning to the Crystal, turning in the quest, seeing 25 XP added to character progression and the quest appear in Quest History, and repeating concurrent/retry/lost-response cases without duplicate progress or reward. A positive `quest_completed` response means both the quest transaction and a complete post-reward `world.RuntimePlayer` persistence snapshot succeeded. After that save returns, the handler obtains a fresh live player copy but sends only a narrow authoritative progression projection—character level/experience and derived maximum HP/mana—with the canonical 25 XP reward. The complete persistence snapshot and narrow response deliberately serve different purposes: the former contains every durable runtime field at the completion capture point, while the latter cannot overwrite newer or unrelated browser state such as HP, position, equipment, or effects. The client applies this projection through the same monotonic progression helper used by the existing `character_level_up` message. The new path is invoked specifically by quest completion; periodic dirty-player persistence, global state-message revisions, cross-RPC reconciliation, multi-process authority, quest-definition versioning, multi-quest batches, and WebSocket reauthentication remain later ExecPlans.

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
- [x] (2026-07-22 05:38Z) Incorporated the final review decisions: an empty-quest-table development cutover instead of historical backfill, explicit authenticated persistence binding, separate complete persistence and fresh response snapshots, game-loop concurrency coverage, nonempty quest definitions, world-entry definition validation, a stable pure client operation-state contract, and independently verifiable database/server/client milestones.
- [x] (2026-07-22 06:40Z) Consolidated the last reviews: replaced full completion snapshots and special write locking with a narrow monotonic progression response, added transient failed-save retry state, made advancement replay and RPC transition validation exact, unified level-up presentation, and required map-aware transport test fixtures. Deliberately retained source review rather than adding the removed negative migration harness.
- [x] (2026-07-22 07:09Z) Removed asynchronous character-summary-to-HUD synchronization from the design, made HUD updates exclusively authoritative and event-driven, restricted summaries to panel-local state, and restored Git's actual `.agent/PLANS.MD` casing.
- [x] (2026-07-22 07:56Z) Milestone 1: added the two explicit NPC interaction types, immutable/validated five-topic Crys content, strict deterministic Stage 2 placement, and amber/gold circle rendering with label.
- [x] (2026-07-22 07:56Z) Milestone 2: delivered the discriminated server-authored interaction protocol, dedicated responsive information modal, modal mutual exclusion, visible Close behavior, and shared movement blocking.
- [x] (2026-07-22 07:56Z) Milestone 3: delivered the empty-history generic migration, transactional pgTAP contract file, accepted-definition snapshot adapters/RPCs, and separate service-role character saver. Go persistence tests and migration source assertions passed; the initially unavailable local pgTAP execution was completed under Milestone 6 at 09:47Z.
- [x] (2026-07-22 07:56Z) Milestone 4: implemented server-derived ordered progression, exact RPC replay/transition validation, explicit turn-in, authenticated persistence binding, pending-save retry state, lock-idempotent 25 XP delivery, detached keep-playing full saves, narrow completion responses, authenticated summaries, and real-WebSocket legacy-binding denial coverage.
- [x] (2026-07-22 07:56Z) Milestone 5: implemented the 10/20-second client operation state, accept/complete retry and late-authoritative recovery, current-token panel summaries, monotonic progression synchronization, event-driven HUD ownership, and nine focused Vitest cases.
- [x] (2026-07-22 09:47Z) Milestone 6: all local automated, source-boundary, map, privacy, retry, concurrency, static-analysis, build, and database gates pass. The user confirmed successful remote migration application and completed the authenticated desktop/mobile quest flow, authorization/privilege, failure/retry, timeout, and disconnect/reconnect scenarios. A database-only OrbStack run applied the complete migration chain and the transactional pgTAP suite reported `Files=1, Tests=24` and `Result: PASS`. No remote database operation was performed by Codex.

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
  Evidence: `character_quest_requirements` stores only `requirement_id` and nonnegative `current_count`; `character_quests` does not remember how many requirement rows acceptance created. Adding only `required_count` would reject `2/1`, but SQL would still have to hard-code Crys-before-Crystal ordering and could mistake a missing row for a complete quest. This plan therefore snapshots registry-derived `required_count` and `sequence_index` on each requirement plus `requirement_count` on the parent. Because the game is development-only and characters are disposable, the migration requires empty quest tables instead of encoding Quest 1 in a historical backfill; every ongoing acceptance/progression RPC is generic over the stored snapshot.

- Observation: A normal full-chain local database reset is sufficient only after historical backfill is removed.
  Evidence: running a candidate migration and then a pgTAP file cannot recreate the pre-migration schema needed to prove an in-place backfill. The accepted development cutover avoids that false test: stop the server, remove disposable character/quest history, require both quest tables to be empty, apply the migration, and start the matching application. The complete migration chain can then be tested from a clean database without Quest-1-specific fixtures or mixed-version compatibility.

- Observation: Quest completion and the complete character snapshot remain two database transactions, so no ordering can make them fully atomic without a broader persistence redesign.
  Evidence: both writes become server/service-role-owned, but quest completion and `save_runtime_character_state` remain separate RPCs. This plan persists the quest first, then applies the live reward and saves the detached post-reward snapshot before acknowledgement. A process failure between those commits can still leave a completed quest without the reward; the plan narrows and tests that window but does not claim cross-RPC atomicity.

- Observation: The existing character saver already persists the complete durable runtime projection, but its current transport path removes the player before invoking it.
  Evidence: `SupabaseCharacterStore.SaveRuntimePlayer` writes position, level/XP, HP/mana, specialization points, skills, equipment, inventory, and magic through `save_runtime_character_state`. `handleSaveAndLeaveWorld` supplies a removed/frozen player. Quest completion needs a detached snapshot and the same saver without the leave-specific removal, client release, or broadcast behavior.

- Observation: The existing full character-save RPC violates the server-authoritative gameplay boundary.
  Evidence: `save_runtime_character_state` accepts caller-supplied level, XP, skills, equipment, inventory, and magic, checks only `auth.uid()` ownership, and grants execute to `authenticated`. A player can invoke it directly from browser tools and forge their own state. The new migration must revoke browser execution and make a service-role-only server writer; loading and ownership authorization remain user-token/RLS-based.

- Observation: `world.State.PlayerCopy` is not currently a fully detached persistence snapshot because `PlayerStats.Skills` contains `*character.Progress` pointers that are shallow-copied.
  Evidence: `copyRuntimePlayer` deep-copies quests, inventory, magic, and effects but not skill progress pointers. The new keep-playing save performs I/O after releasing the state lock, so all persisted nested mutable data must be deeply copied before the saver receives it.

- Observation: The independent game loop can mutate a live player and queue an older absolute-value notification while quest completion waits for Supabase; `Client.WriteMu` orders writes but does not version the mutations that produced them.
  Evidence: `server/internal/transport/gameloop.go::StartGameLoop` mutates state and constructs combat/level messages before acquiring the client writer, while `GameScene.applyPlayerSnapshot` replaces the whole player. A full completion `PlayerSnapshot` could therefore overwrite unrelated live state, or itself be followed by an older queued absolute message. This plan avoids that cross-domain race by returning only character progression and merging it monotonically; a global player-state revision/sequencer is unnecessary for Quest 1 and remains future work.

- Observation: Neither the protocol `PlayerSnapshot` nor the new progression projection is the complete database persistence projection.
  Evidence: the existing save serializer consumes `world.RuntimePlayer` and includes inventory, every skill and its experience, specialization points, equipment, and full magic state. Quest completion must keep the fully detached `persistenceSnapshot` as save input. Its response needs only `CharacterLevel`, derived `MaxHP`, and derived `MaxMana`; returning the rest would broaden stale-message conflicts without improving durability.

- Observation: Service-role authority makes authenticated socket binding an explicit security boundary.
  Evidence: the legacy string form of `enter_world` can bind an ID without token-backed `LoadRuntimePlayer`, while the new quest/runtime writers no longer revalidate an access token at save time. A client-level `PersistenceAuthorized` flag must be set only after successful authenticated loading and ID equality, cleared with the binding, and required with a matching bound/snapshot player ID for every service-role write. Merely having a nonempty `Client.PlayerID` is not sufficient proof.

- Observation: Registry validation currently allows a quest with zero requirements even though the accepted-snapshot RPC rejects an empty definition.
  Evidence: `server/internal/content/quest.go` validates requirements by iterating them but has no nonempty-length check. Content construction and SQL acceptance must agree, and authenticated world entry must validate every loaded accepted snapshot against the registry before adding the player to live state.

- Observation: The runtime character-summary endpoint bypasses the privacy guarantees claimed for quest messages and Supabase rows.
  Evidence: `/dev/player/character-summary` accepts an arbitrary `playerId`, performs no authentication or ownership check, is mounted unconditionally, and includes the full quest journal plus other private character data. This plan must require a bearer token and verify character ownership before reading live state.

- Observation: The game client captures one access-token string when the `/game` route is rendered, so that string can expire during a long session even though Supabase refreshes its browser session.
  Evidence: `createAppRouter.ts` passes `session.access_token` into immutable `GameClient` options and `GameConnection` sends it once at world entry. Server-owned saves remove the token from persistence, but authenticated character-summary requests must call an asynchronous current-token provider immediately before each fetch. A WebSocket token-update protocol is not needed until automatic reconnect or mid-session reauthorization is implemented.

- Observation: A WebSocket write failure does not preserve a retryable live player.
  Evidence: a handler write error exits `WebsocketHandler`; deferred unregister removes the runtime player without saving. Validation must distinguish a client timeout/ignored or late response while the socket survives from an actual write failure/disconnect after persistence.

- Observation: Applying a migration to the linked Supabase project is intentionally outside the implementer's authority for this plan.
  Evidence: the user will study and execute the database change manually. The implementation may author, review, and locally test the new migration, but must not run `supabase link`, `supabase db push`, a remote SQL command, delete remote characters, reset the remote database, or request credentials/expanded database permission.

- Observation: `ConversationModal` is intentionally a linear page/action UI and should not be rewritten into a universal panel.
  Evidence: it owns page index, Back behavior, asynchronous choice locking, error state, and conversation generations. Crys needs stable topic selection rather than page advancement, so a separate information-dialogue modal preserves both responsibilities.

- Observation: movement currently pauses only while `GameShell.isConversationOpen()` is true.
  Evidence: `GameClient.tick` checks that method before advancing player and Stage 1 tutorial input. A separate Crys modal must participate in a generalized blocking-interaction check or keyboard movement would continue behind it.

- Observation: there is no committed frontend test harness, but quest completion now introduces enough correlation/timeout/generation behavior that manual verification alone is insufficient.
  Evidence: `client/package.json` has development, build, and preview scripts only. This plan adds only a small Vitest-based pure state-machine seam with fake clock/connection callbacks; it does not add a DOM, browser, or Pixi harness.

- Observation: The ready quest page and asynchronous failure state currently provide no user-visible escape from `ConversationModal`.
  Evidence: the modal has no Close button, and the ready page disables Back and offers only Complete. A public programmatic `close()` cannot satisfy the promised “close, keep playing, then save-and-leave” recovery. Server-authored NPC quest conversations need an accessible visible Close action that uses the non-continuation path; onboarding conversations may retain their current unclosable default.

- Observation: A non-level-up quest reward would leave browser progression stale, and the existing full-snapshot `character_level_up` path can duplicate level-up presentation when two authoritative messages describe the same transition.
  Evidence: `character_refresh_required` does not apply character progression to `GameScene`, while `GameClient.applyCharacterLevelUp` currently presents “LEVEL UP” unconditionally and then replaces the full player snapshot. After a failed post-reward save, the retry applies zero new XP even though the canonical quest reward remains 25. Both `quest_completed` and `character_level_up` must feed one monotonic `(level, currentExperience)` merge helper, and only that helper may present a newly observed higher level.

- Observation: Live `completed` status alone cannot distinguish a failed character-save retry from an arbitrary duplicate after a successful save.
  Evidence: both paths have the same completed quest journal, but only the former should invoke the privileged full-character saver again. A small transport-owned pending-persistence marker is sufficient because one WebSocket read loop serializes commands for a bound client; it remains set after save failure, is cleared before a successful acknowledgement, and is discarded with the client binding.

- Observation: The existing asynchronous HUD summary refresh can bypass every narrow-message ordering safeguard.
  Evidence: `GameClient.refreshPlayerHudFromCharacterSummary` captures the entire player before awaiting HTTP, later spreads that old value with summary fields, and passes it to `GameScene.applyPlayerSnapshot`, which replaces the whole scene player. Movement, effects, vitals, equipment, or progression may change while the request is pending. Even re-reading the scene after the await would leave summary HP/mana/equipment unordered. The safe contract is to remove this HUD refresh entirely: WebSocket messages update their owned HUD fields immediately, while authenticated summaries update only Character/Magic panel-local state.

- Observation: The repository records the ExecPlan guide as uppercase `.agent/PLANS.MD` even though lowercase lookups succeed on the current machine.
  Evidence: `git ls-files .agent/PLANS.MD` returns the tracked file. The current macOS filesystem is case-insensitive, so the lowercase spelling appeared valid locally but would fail on a case-sensitive filesystem.

- Observation: Strict map validation during automatic NPC initialization changes how transport tests must construct a server.
  Evidence: production loads all gameplay maps before `transport.NewServer`, but several transport tests call `NewServer(world.NewState())`. Once Crys placement requires `rookguard_zone2`, those tests would panic for the right production invariant. Shared test-state/server helpers must install the real required maps before construction instead of weakening `InitializeNPCs`.

- Observation: The completion client's current 10-second deadline is not larger than the server path's two sequential five-second HTTP deadlines.
  Evidence: quest persistence and full character persistence each use a five-second HTTP client. Two slow-but-valid calls plus processing can complete immediately after the client declares failure. Completion receives a dedicated 20-second client budget; single-RPC operations may keep the existing 10 seconds.

- Observation: Reward idempotence is process-local by design in the current architecture.
  Evidence: `docs/architecture.md` explicitly states that one Go process owns all active runtime state. This plan guarantees one live reward under that assumption and records distributed session leases, versioned saves, and cross-process idempotence for a future scaling ExecPlan rather than importing them into the Crys feature.

- Observation: Full local Supabase startup is unnecessary for database contract testing, and optional-service health failures can obscure a healthy database.
  Evidence: at 2026-07-22 07:56Z the implementation environment could not execute pgTAP because the CLI/runtime were unavailable. After the user installed Supabase CLI 2.109.1 and supplied a running OrbStack Docker context, `supabase start` applied every migration but reported unhealthy Analytics, Vector, Storage, PG Meta, and Studio services. `supabase db start` started only the required PostgreSQL service, applied the complete migration chain, and `supabase test db supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql` completed all 24 assertions with `Result: PASS`. `supabase stop` then shut down the local environment; no linked or remote project was used.

- Observation: Adding Vitest refreshed compatible lockfile resolutions and increased the existing production chunk while retaining the same warning category.
  Evidence: the manifest still permits Vite `^7.2.4`, while `pnpm` resolved Vite 7.3.5 alongside Vitest 4.1.10. The final production bundle is 656.36 kB (184.38 kB gzip), compared with the 648.11 kB baseline, and retains only Vite's pre-existing greater-than-500-kB chunk warning.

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
  Rationale: Mark that quest's character persistence pending on the authenticated client before the first full save. A failed save leaves the marker and live completed/reward state in place; the serialized retry calls the lock-idempotent world method again, receives zero new reward plus a fresh detached snapshot, and retries the save. Clear the marker before sending success. A later duplicate with no marker returns canonical completed success without another privileged full save. An actual disconnect removes unsaved live state and the transient marker under current lifecycle; the unavoidable process-failure window between separate RPCs remains documented.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Make advancement replay-safe for Quest 1 and validate exact before-to-after persistence transitions in Go.
  Rationale: For an active quest, SQL increments the named lowest-sequence incomplete row. Naming an already-complete earlier row returns the canonical state unchanged, which repairs memory when a one-count objective committed but its response was lost. Naming a later incomplete row is out of order and fails. The server separately requires immutable quest ID, acceptance time, metadata, row membership/order, and unchanged non-target counts; completion preserves counts/acceptance and only performs or replays the valid completion timestamp/status transition. Structural validity alone would not detect a malformed RPC response that also changed another objective.
  Date/Author: 2026-07-22 / Codex.

- Decision: Snapshot registry-derived requirement bounds and order when a character accepts a quest, and make progression SQL generic over that durable snapshot.
  Rationale: Add `required_count` and `sequence_index` to `character_quest_requirements`, add parent `requirement_count`, and have the service-role server pass the immutable registry snapshot during acceptance. SQL can then enforce count bounds, first-incomplete ordering, missing/extra row counts, and active/ready status without duplicating Crys/Crystal logic. The migration itself contains no Quest 1 requirement IDs because disposable development quest history is removed before application. App-accessible mutations cannot alter IDs, bounds, order, or row membership after acceptance. A future versioned catalog may replace per-character snapshots, but it is not required for this non-repeatable quest.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Treat accepted quest requirement IDs, required counts, and order as immutable for this prototype.
  Rationale: The runtime registry remains the source from which acceptance initializes persistence, while the accepted durable snapshot governs that character's later SQL transitions. Content validation requires at least one requirement. In `handleEnterWorld`, immediately after token-backed `LoadRuntimePlayer` and before `State.AddOrUpdatePlayer`, validate every loaded quest ID/count/order value against the current registry; release the binding and fail entry on mismatch. Apply the same validation to RPC results. Changing deployed quests, migrating existing progress, definition hashes, repeatability, and formal quest versions belong to a future quest-versioning ExecPlan.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Require empty quest tables for the development migration instead of backfilling existing Quest 1 rows.
  Rationale: The user confirmed that this game is development-only and disposable players may be deleted. A migration precondition that aborts unless both quest tables are empty removes Quest-1-specific SQL and the impossible post-reset historical-backfill test. Use a maintenance cutover—stop the server, optionally retain a development backup, delete/reset disposable character data until quest tables are empty, apply the migration manually, deploy the matching server/client, and smoke test—rather than staged compatibility RPCs.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Make complete runtime-character writes server/service-role-only while retaining user-token/RLS reads and ownership checks.
  Rationale: An authenticated browser must not be able to submit arbitrary XP, level, inventory, equipment, skills, or magic. The migration revokes `save_runtime_character_state` from browser roles and exposes it only to `service_role`; its body checks target existence rather than `auth.uid()`. A read/authorizer adapter keeps the anon key and player token, while a separate runtime saver uses the existing server-only service-role key. `Client.PersistenceAuthorized` records that the current binding came from successful token-backed loading; every service-role write requires that flag plus equality among requested character ID, bound player ID, loaded/snapshot player ID. Legacy unauthenticated bindings may render the development world but cannot persist anything.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Persist a complete detached `persistenceSnapshot`, then respond with only a fresh narrow progression projection through the ordinary WebSocket writer.
  Rationale: `world.RuntimePlayer` is the save input and contains every durable runtime field at capture time. After saving it without holding the world lock, take a fresh `State.PlayerCopy` and project only character level/experience plus derived maximum HP/mana. Do not return or merge HP, mana, position, equipment, skills, inventory, magic, or effects. Because existing state mutations can precede their acquisition of `Client.WriteMu`, that mutex alone is not a state-version guarantee; narrowing the response and applying progression monotonically removes the relevant regression without a special writer or new lock hierarchy.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Require authenticated ownership for `GET /dev/player/character-summary` before reading live state.
  Rationale: WebSocket binding and Supabase RLS do not protect an independent unauthenticated HTTP route. The browser must obtain the current Supabase access token asynchronously for every request and send `Authorization: Bearer …`; a narrow server capability validates that the token owns the requested character. Missing, malformed, expired, and other-account tokens fail without revealing whether another live player exists. The original token captured at game startup is not reused for these HTTP requests.
  Date/Author: 2026-07-22 / Codex.

- Decision: Make `quest_completed.rewardExperience` the canonical quest reward and route both completion and `character_level_up` through one monotonic progression helper.
  Rationale: A persistence retry can apply zero new live XP while still completing a quest whose reward is 25 XP. The actual applied delta remains internal proof of world-lock idempotence. Compare incoming and applied `(level, currentExperience)` lexicographically, ignore equal/older projections, merge only character progression and derived maximum HP/mana, and present level-up only when an accepted incoming level is greater. This synchronizes non-level-up XP, prevents either message order from duplicating a level-up, and prevents either full message from regressing unrelated scene state.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Remove `GameClient.refreshPlayerHudFromCharacterSummary`; gameplay summaries must never mutate `GameScene` or the HUD.
  Rationale: HTTP summaries are authoritative only at their server copy time and have no ordering relationship with later WebSocket mutations. The HUD already derives from the current scene player: `world_snapshot` initializes it; combat, spell, and effect messages update current vitals/effects; and `quest_completed`/`character_level_up` monotonically update level, XP, and derived maximum resources. Each accepted WebSocket mutation immediately calls `GameShell.setPlayer` with the current scene player. Character and Magic panels may fetch authenticated summaries into panel-local state, but a missing HUD update must be fixed with a narrow authoritative gameplay message rather than a delayed full-summary replacement.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Synchronize persistence authorization, bound identity, and pending completion-save markers through server helpers guarded by `clientsMu`; keep socket writes on the existing `WriteJSON` path.
  Rationale: These fields describe the server's client binding rather than the connection's output stream. Reading or mutating them through one existing mutex avoids races and clears all transient authority/retry state atomically on release/unregister. The completion response no longer needs to hold both binding and write locks, so this plan introduces no new multi-lock ordering contract.
  Date/Author: 2026-07-22 / Codex.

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

- Decision: Use the CLI's database-only local startup for the final pgTAP gate.
  Rationale: The contract suite exercises PostgreSQL schema, functions, roles, and transactions only; it does not require Studio, Storage, Analytics, Vector, or the other full-stack services that failed their health checks under OrbStack. `supabase db start` therefore provides the smallest faithful environment, while `supabase stop` preserves a clean shutdown. This remains strictly local and does not link, reset, or mutate the user's remote project.
  Date/Author: 2026-07-22 / User and Codex.

## Outcomes & Retrospective

Milestones 1–5 shipped with the planned authority boundaries. Crys is a second typed runtime NPC at `(4,11)` with canonical server-owned information content and a dedicated modal. NPC interactions now propose ordered quest mutations through `questflow`; accepted snapshots and exact transitions are validated before live state changes. The Crystal exposes explicit completion, and the world lock awards the canonical 25 XP once while returning a detached full persistence snapshot. A service-role saver persists that complete snapshot before the server returns only fresh narrow progression. The client correlates, times out, retries, and reconciles authoritative quest results without polling a full summary into the HUD.

The planned security boundary is covered in implementation and tests: token/RLS reads establish `PersistenceAuthorized`; legacy WebSocket bindings cannot reach quest or character writes; full runtime saves and quest mutations are service-role-only; and character summaries authorize before live lookup using a fresh per-request token. A transient completion-save marker supports same-runtime retry without duplicate reward or post-success privileged calls. The guarantee remains intentionally scoped to one game-server process and retains the documented cross-RPC crash window.

At 2026-07-22 08:06Z, `go vet ./...`, `go test ./...`, `go test -race ./internal/transport ./internal/world`, all 9 Vitest cases, TypeScript checking, the production build, map byte comparison, tracked/untracked whitespace checks, and all four negative source-boundary assertions passed. The migration and pgTAP checksums are `ddfbeb15d5b923afd01b2936429dae6c7117d80042a46ca93da197736a930fdc` and `6045f823263413eade5988ac11cce244024d8587628fa5541a6ee58b80dcf1aa`. No runtime interface required a material deviation from the final plan.

At 2026-07-22 09:47Z, the user reported that the reviewed remote migration applied successfully and that the full authenticated manual guide passed, including the main quest flow, all five information topics, desktop/mobile layouts, persistence and canonical 25 XP, replay idempotence, summary ownership, browser-role RPC denial, injected failure/retry behavior, timeout handling, and disconnect/reconnect durability. The local database-only OrbStack run then applied the entire migration chain and the pgTAP artifact passed all 24 assertions in one transactional file. The local Supabase environment was stopped after testing. Milestone 6 and this ExecPlan are complete. The documented cross-RPC process-crash window and future periodic/distributed persistence work remain explicit out-of-scope architectural follow-ups, not unfinished requirements of this feature.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders a Pixi.js world, gathers input, displays HTML modals, and exchanges JSON WebSocket messages. The Go server under `server/internal` owns live state and validates gameplay. Supabase migrations under `supabase/migrations` provide durable character and quest storage. The finished authority boundary is: browser access tokens and row-level security load/authorize only the player's own character, while the Go process uses the existing server-only service-role key for every quest mutation and complete runtime-character write. `docs/architecture.md` declares that one Go process owns all active runtime state; every exactly-once claim in this plan is scoped to that deployment model.

`.agent/00-rookguard-stage2-main-chamber.md` delivered the Stage 2 chamber, durable Quest 1 acceptance, private journal, and Menu presentation. `.agent/01-gameplay-interactions-registries-refactor.md` delivered immutable quest/NPC/dialogue registries, the runtime Crystal NPC, server-resolved quest dialogue, authoritative range validation, collision, snapshot rendering, and separated client controllers. Both plans are complete and form the behavioral baseline.

`server/internal/content/registry.go` constructs the default Quest 1 and Crystal. Quest 1 already has requirements `speak_with_crys`, type `talk_to_npc`, target `rookguard_crys`, and `return_to_gateway_crystal`, type `return_to_quest_giver`, target `rookguard_gateway_crystal`. Its canonical reward is already 25 XP and is awarded to live runtime progression by this plan. The default registry currently contains no Crys definition and permits the missing target through a special case. `server/internal/content/quest.go` iterates requirement validation but currently permits an empty requirements slice; this plan makes a nonempty quest definition a registry invariant so content and database acceptance agree.

`server/internal/world/state_npcs.go` defines `RuntimeNPC`, owns placement/collision bodies, and initializes exactly one Crystal at `(9,6)`. The rest of world and client code already consumes arbitrary NPC collections. `server/data/maps/rookguard_zone2.json` and `client/public/maps/rookguard_zone2.json` are synchronized. `(4,11)` is walkable dirt and requires no map edit. Production `cmd/game-server/main.go` loads maps before `transport.NewServer`, but transport tests often construct `NewServer(world.NewState())`; shared test helpers must load/install the real required maps before server construction once NPC placement rejects a missing zone map.

`server/internal/interaction/service.go` validates the runtime NPC and resolves a quest dialogue based on journal status. It currently assumes every NPC has a quest dialogue. `server/internal/protocol/npc_messages.go` similarly returns a mandatory `dialogue` field. `client/src/game-new/npcs/NPCController.ts` always converts that field into `ConversationModal` pages and supports only `accept_quest`.

`server/internal/character/quest.go` and `server/internal/world/state_quests.go` hold mutable quest progress. `server/internal/persistence/supabase_quests.go` loads quest rows and exposes acceptance only. `supabase/migrations/20260721120000_rookguard_quest_foundation.sql` created parent/requirement tables, statuses, timestamps, ownership policies, and a Quest-1-specific two-argument acceptance RPC. Its requirement rows currently lack `required_count` and `sequence_index`, and the parent lacks `requirement_count`. Never edit that already-applied migration. The new migration first aborts unless both quest tables are empty, then adds and constrains those columns, replaces acceptance with a registry-snapshot input, and adds generic advancement/completion functions. The migration names no Quest 1 requirement because existing development quest history is deliberately discarded before the manual cutover.

`server/internal/persistence/supabase_characters.go::SaveRuntimePlayer` projects a `world.RuntimePlayer` into the complete currently durable runtime state and calls authenticated RPC `save_runtime_character_state`. That RPC currently allows an owning authenticated browser to supply arbitrary level, XP, skills, equipment, inventory, and magic, so ownership alone does not make it gameplay-authoritative. Split the adapter responsibilities: the existing anon-key plus player-token reader continues loading and authorizing, while a service-role runtime saver owns the serializer/write RPC and takes no player token. `handleSaveAndLeaveWorld` currently obtains its snapshot by removing the player, restores it on failure, and releases/broadcasts only after success. The new keep-playing path reuses the secured serializer/RPC but obtains a fully detached `persistenceSnapshot` without invoking any leave behavior.

`server/internal/transport/websocket_handlers.go::handleEnterWorld` supports a legacy string payload that binds a player ID without authenticated loading and an object payload that calls `LoadRuntimePlayer` with an access token. `server/internal/transport/server.go::Client` currently records only `PlayerID` and `AccessToken`; either binding therefore looks sufficient to later transport code. Add `PersistenceAuthorized bool` plus transient per-quest pending character-persistence state, set authorization only after the object-form load returns a player whose ID equals the requested/bound ID and loaded quests pass registry validation, and clear all authority/pending state in `ReleaseClientPlayerID` and `UnregisterClient`. Access these binding fields only through server helpers protected by `clientsMu`. Every service-role quest or runtime write must check this proof and ID equality. The legacy path remains a development convenience but cannot accept, advance, complete, save, or save-and-leave durable state.

`server/internal/transport/gameloop.go::StartGameLoop` runs independently of WebSocket message handlers and may change HP, XP, skills, inventory, effects, or other live fields while an HTTP persistence call is pending. It mutates/copies before acquiring `Client.WriteMu`, so write serialization is not a general state-revision mechanism. `world.RuntimePlayer` remains the complete durable save projection. Completion first saves its detached capture-point `persistenceSnapshot`; after success it takes a fresh live copy, projects only `CharacterLevel`, derived `MaxHP`, and derived `MaxMana`, and sends that narrow value through ordinary `WriteJSON`. The client monotonically merges this projection, so the completion path neither overwrites unrelated live fields nor needs a special locking writer.

`server/internal/transport/http.go::CharacterSummaryHandler` reads live state by caller-supplied player ID without authentication. `client/src/game-new/character/characterSummaryApi.ts` does not send an access token. `createAppRouter.ts` passes one captured token into immutable game options, but that value can expire while Supabase refreshes its browser session. Because the summary includes quests, inventory, magic, and progression, authenticated ownership and a per-request asynchronous current-token provider are part of completing this plan's privacy contract. Summary responses are point-in-time panel data, not an ordered gameplay stream, and therefore must never be applied to `GameScene` or the HUD.

`client/src/game-new/quests/QuestController.ts` owns the private journal and acceptance request correlation. `CharacterModal` already places `ready_to_turn_in` under Active Quests and `completed` under Quest History. `ConversationModal` has no visible Close action, and `GameClient.applyCharacterLevelUp` currently presents unconditionally, replaces the whole player, then starts `refreshPlayerHudFromCharacterSummary`. That asynchronous helper captures a pre-request player and later replaces the scene with it, so it can undo intervening gameplay. Remove it. The completion response carries a canonical quest summary plus a narrow authoritative progression projection, and both completion and the existing level-up path use one monotonic merge/presentation helper. Current HP/mana and effects continue through their existing combat/magic/effect WebSocket handlers; each handler updates `GameScene` and immediately calls `GameShell.setPlayer`. Character and Magic summary refreshes remain panel-local. NPC quest conversations opt into an accessible non-continuation Close action. No Menu rewrite is required.

An “information dialogue” in this plan is a non-linear server-authored interaction containing a title, one introductory purpose message, and ordered selectable topics. A “quest dialogue” is the existing page-by-page interaction with optional task cards and typed asynchronous choices. A “quest-flow service” is pure domain code that maps an already-validated gameplay event to proposed quest progress; it is not an event bus, persistence adapter, UI controller, or world-state owner.

The working tree may gain unrelated user changes after this plan is created. Inspect and preserve them. Never reset, discard, or recreate unrelated files wholesale.

## Plan of Work

### Milestone 1: Add explicit interaction types, Crys content, placement, and circle rendering

Refactor `server/internal/content/npc.go` to define `NPCInteractionType` with exactly `quest_dialogue` and `information_dialogue`. Replace `NPCDefinition.DialogueSetID` with `InteractionType NPCInteractionType` and `InteractionContentID string`. Validate both values, reject unknown interaction types, and retain all existing ID/name/radius/range/visual validation.

Add `server/internal/content/information_dialogue.go`. Define immutable `InformationDialogueDefinition` with `ID`, `Title`, `Introduction`, and ordered `Topics`; define `InformationDialogueTopicDefinition` with `TopicID`, `Label`, and `Text`. Define registry methods `Get` and `All`, deterministic ID order, deep defensive copies, and construction validation. Require 1–16 topics, unique trimmed topic IDs, trimmed nonempty title/introduction/labels/text, identifiers/labels/title no longer than 128 UTF-8 bytes, and introduction/topic text no longer than 2,048 bytes. Reject placeholder syntax because information text has no interpolation in this slice.

Extend `content.Registry` and `NewRegistry` to own/access the information-dialogue registry. Cross-validation switches on each NPC's `InteractionType`: `quest_dialogue` content IDs must name dialogue sets and retain the giver/quest rules; `information_dialogue` content IDs must name information definitions and need no quest-giver link. Strengthen quest construction so every quest has at least one requirement; an empty slice fails before the server starts, matching the database acceptance contract. Every quest requirement target of type `talk_to_npc` must now name a registered NPC. Remove the reserved-Crys exception.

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

Add shared map-aware helpers in `server/internal/transport/test_helpers_test.go`: one loads the repository's real `zone_1`, `rookguard_zone1`, and `rookguard_zone2` maps, installs them on a fresh `world.State`, and returns it; another passes that state to `NewServer`. Migrate transport tests that currently call `NewServer(world.NewState())` to the helper, while allowing tests to mutate the prepared state before server construction when their scenario requires it. Do not make production `NewServer` silently skip placement validation or synthesize walkable maps just to preserve old tests.

On the client, keep `NPCSnapshot` unchanged. In `NPCSceneController`, handle visual ID `rookguard_crys` explicitly with a Pixi `Graphics` circle sized from `snapshot.bodyRadius`, amber/gold fill `0xd6a84b`, dark outline `0x4a2c12`, and a readable `Crys` label above it using the existing label style conventions. Do not use the unsupported fallback, add an asset, or load `idle_character.png`. The existing fixed tap radius stays separate from the body and interaction distances.

Acceptance: registry and world tests prove the two types and two NPCs; Stage 2 snapshots include both; Crys is a visible labeled circle and an authoritative collider at `(4,11)`; Stage 1 includes neither Stage 2 NPC; transport tests construct servers with real maps; no map file or art asset changes.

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

### Milestone 3: Establish the final database and server-owned persistence contracts

Extend `character.QuestRequirementProgress` with `RequiredCount` and `SequenceIndex`. These fields are the immutable accepted-definition snapshot; presentation type, target, text, and reward continue to come from `content.QuestDefinition`. Update Supabase loading to select both columns, sort by `SequenceIndex`, and reject duplicate or gapped indexes. Add `ValidateProgressSnapshot`, which compares any loaded or RPC-returned progress object with the current registry definition and canonical state rules: quest ID, exact row count, IDs, required counts, order, count bounds, status, acceptance/completion timestamps, and completion implied by counts. Also add exact transition validators used after mutations. `ValidateAdvancementTransition(before, after, requirementID)` requires identical quest ID, acceptance timestamp, accepted metadata, row membership/order, and every non-target count; the target may advance by exactly one when it was the first incomplete row or remain unchanged when replaying an already-complete earlier one, and status must be exactly derived. `ValidateCompletionTransition(before, after)` preserves all counts, metadata, and acceptance time while allowing only the canonical ready-to-completed timestamp/status transition or an unchanged completed replay. Milestone 4 invokes structural validation during world entry and both structural and transition validation after RPCs.

Create migration `supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql` without editing the applied foundation migration. Begin with a precondition that raises a clear exception unless both `character_quests` and `character_quest_requirements` are empty. Because the development cutover removes disposable history, add `required_count` and `sequence_index` to child rows and `requirement_count` to parents directly as `NOT NULL` constrained columns; do not add nullable transitional columns, backfill data, or name Quest 1, Crys, or the Crystal. Require positive required/parent counts, nonnegative sequence indexes, `current_count <= required_count`, and uniqueness of `(character_id, quest_id, sequence_index)`.

Replace the old two-argument `accept_character_quest` RPC with a service-role-only function receiving character ID, quest ID, and a JSON requirement snapshot. Do not leave an executable legacy overload. In one transaction require a nonempty array, trimmed unique IDs, positive required counts, and unique contiguous zero-based indexes; insert the parent count and zeroed children. A retry returns unchanged only if the complete incoming definition equals the stored snapshot. Browser roles retain own-row SELECT through RLS but cannot mutate the accepted contract.

Add service-role-only `advance_character_quest_requirement(character, quest, requirement)` and `complete_character_quest(character, quest)`. Neither accepts current/next counts, status, bounds, order, reward, or character progression. Both lock the parent and all children and reject zero/missing/extra rows, invalid bounds/order, duplicate/gapped indexes, and inconsistent status/count/timestamp combinations. For an active parent, advancement has three explicit branches: naming the lowest-sequence incomplete row increments it by exactly one and derives active versus ready; naming an already-complete lower-sequence row returns canonical state unchanged so a lost-response retry can repair live memory; naming a later incomplete row rejects as out of order. When every row is already complete, ready/completed parents return unchanged only if their counts and timestamps are canonical; a completed row always preserves `completed_at`. Completion requires every count to equal its required count; ready becomes completed with `completed_at = now()`, and completed retries preserve the original timestamp. Return one deterministic canonical JSON shape from acceptance, advancement, and completion. Revoke every quest mutation signature from `public`, `anon`, and `authenticated`; grant only `service_role`.

In the same migration, revoke `save_runtime_character_state` from `public`, `anon`, and `authenticated`, grant it only to `service_role`, and replace its `auth.uid()` ownership predicate with a target-character existence check appropriate to a server-only writer. Retain `security definer`, a fixed `search_path`, the complete existing projection, and database constraints. The browser never receives the service-role key.

Replace the narrow acceptance adapter with `CharacterQuestStore` implemented by `SupabaseQuestStore`. Acceptance takes the authoritative `content.QuestDefinition` and serializes only ordered `{requirement_id, required_count, sequence_index}` rows. Advancement sends only character, quest, and requirement IDs. Completion sends only character and quest IDs. Decode all three through the same structurally defensive canonical progress decoder. The adapter rejects malformed JSON/rows; the transport/domain validators in Milestone 4 compare the returned progress with both the registry and the exact before-to-after transition. HTTP failures or malformed results never fabricate progress.

Split `server/internal/persistence/supabase_characters.go` by capability without duplicating serialization. Keep the anon-key/user-token reader and `CharacterAuthorizer` for world entry and summary ownership. Add a service-role runtime saver using `SUPABASE_SERVICE_ROLE_KEY`; its `SaveRuntimePlayer(ctx, player)` takes no access token and serializes the same complete `world.RuntimePlayer` projection used by save-and-leave: position, level/XP, HP/mana, every skill level/XP, equipment, inventory, specialization points, elemental marks, paths, and learned marks/progress. Wire read and write capabilities independently and log missing configuration separately.

Add SQL tests for clean-schema migration results, generic accepted snapshots, acceptance mismatch, required-count bounds, contiguous order, missing/extra row counts, every active/ready/completed transition, named-complete replay, later-objective rejection, premature completion, timestamp stability, and browser-role denial. Prove an owning authenticated user cannot execute the full character saver while service role can save disposable data. Add `httptest` adapter coverage for request paths, bodies, headers, canonical decoding, complete character serialization, failures, malformed responses, and absence of client-authored state. The SQL suite exercises the clean full migration chain and the migration guard remains source-reviewed; do not add a separate harness that applies only historical migrations and expects the nonempty-table guard to fail.

Acceptance: a full local reset applies the migration with empty quest tables; the resulting schema and RPC tests pass without any Quest-1-specific SQL; only service role can accept/advance/complete quests or save a full runtime player; the persistence adapters are independently verified before transport orchestration begins.

### Milestone 4: Implement authoritative server progression, completion, persistence binding, and narrow responses

Add `server/internal/questflow/service.go`. Move progress validation/current-objective selection into pure domain code. Given a journal and interacted NPC ID, inspect active quests, validate against the registry, and plan only the first ordered incomplete requirement when `talk_to_npc` targets that NPC or `return_to_quest_giver` targets both that NPC and the quest giver. The planned mutation contains quest ID, requirement ID, expected next count, and expected derived status. Return zero or one mutation; multiple matches are an invariant error with no write. Add table-driven tests for strict Quest 1 ordering, no-ops, invalid progress, and multiple-match rejection.

Add `PersistenceAuthorized bool` and a transient set of quest IDs whose completed character snapshot still needs persistence to `transport.Client`. In object-form `handleEnterWorld`, bind the requested ID, load with the supplied token, require the loaded `RuntimePlayer.PlayerID` to equal both requested and bound IDs, validate every loaded accepted quest against the registry, and only then set `PersistenceAuthorized = true` and call `State.AddOrUpdatePlayer`. Every failure releases the binding. `ReleaseClientPlayerID` and `UnregisterClient` atomically clear player ID, token, authorization, and pending quest-save markers. The legacy string-form entry never sets authorization. Centralize short server methods guarded by `clientsMu` to snapshot/validate a binding and to mark, query, or clear pending persistence; do not read these fields unsynchronized and do not use `Client.WriteMu` for them. Hold `clientsMu` only for those in-memory reads/updates, never across quest/character HTTP calls, world mutations, or `WriteJSON`. Require authorization plus exact bound/request/snapshot ID equality before every service-role acceptance, advancement, completion, keep-playing save, and save-and-leave call. Add real-WebSocket tests proving a legacy/unauthenticated binding cannot cause any service-role write.

Add `quest_progressed` carrying request ID, requirement ID, and full canonical quest summary:

    {
      "type": "quest_progressed",
      "payload": {
        "requestId": "npc-interaction-2",
        "requirementId": "speak_with_crys",
        "quest": { ...full canonical QuestSummary... }
      }
    }

In `handleInteractNPC`, perform common runtime NPC validation first, then ask `questflow` for a consequence. A no-op resolves the interaction without a database call. A match requires persistence authorization and the quest store, persists before memory, validates the returned snapshot and exact transition against the pre-call live progress, upserts live progress, unicasts `quest_progressed`, then resolves `npc_interaction_started` from the updated journal. Stable failures do not mutate memory or open a misleading modal. Add a lost-response case where the database committed Crys but the adapter timed out before memory changed: retrying the same Crys interaction returns canonical unchanged database state, passes the replay transition validator, repairs live memory, and does not advance the Crystal objective. If a commit succeeds but a WebSocket write fails, do not roll back; reconnect loads the database result.

Extend dialogue actions with `complete_quest`. The ready Crystal dialogue contains the canonical task page and a `Complete quest` action followed by the 25-XP reward page; completed dialogue contains no action. Validate that offer has exactly one linked acceptance action, ready exactly one linked completion action on a non-final page, and active/completed variants neither.

Add `world.State.ApplyPlayerQuestCompletion(playerID, progress, experienceReward)` under one world lock. Only an existing live `ready_to_turn_in` journal receiving canonical completed progress applies the reward and replaces progress. A completed-to-completed retry preserves progression and returns zero applied reward. Reject every other transition. Return a deeply detached `world.RuntimePlayer` named `persistenceSnapshot` plus the internal applied delta. Complete `copyRuntimePlayer` by cloning every skill-progress pointer and verify every persisted nested quest, skill, equipment, inventory, magic, and scalar field remains isolated after capture. Add sequential and concurrent duplicate tests and the 75/100 + 25 level boundary.

Add `persistRuntimePlayerSnapshot(ctx, client, persistenceSnapshot)`. It runs the centralized authorization/ID guard and invokes the configured service-role saver; it never removes/re-adds world state, changes the binding, or broadcasts. Refactor save-and-leave to use the same saver/serializer only after its existing remove/freeze step, preserving restore/release/broadcast lifecycle. Completion and leave share persistence mechanics, not lifecycle.

Implement `complete_quest`, `quest_completed`, and `quest_complete_failed`. `handleCompleteQuest` validates the authorized bound player, real giver NPC, zone, inclusive range, and canonical fully satisfied requirements. A first call requires live status `ready_to_turn_in`: persist/confirm canonical quest completion, run the exact completion transition validator, call the lock-owned world method, then mark that quest's character persistence pending before invoking the complete snapshot saver. A live `completed` request may invoke the quest store/world/saver again only when the same authenticated client binding has that quest marked pending after `character_persistence_failed`. If that retry save fails, retain the marker, durable quest, and one live reward and return the same retryable failure; it receives a fresh detached snapshot with zero additional XP. When the full save succeeds, clear the marker before attempting the acknowledgement. A completed request with no marker is a post-success/lost-acknowledgement duplicate: validate the canonical live quest and return canonical success without calling either privileged persistence adapter. A forged repeated completed request therefore cannot trigger unbounded service-role full saves.

After persistence succeeds—or immediately for a canonical completed request with no pending marker—call `State.PlayerCopy`, project it with `protocol.PlayerToProgressionSnapshot`, and send `quest_completed` through the existing `WriteJSON` helper. `PlayerProgressionSnapshot` contains only `CharacterLevel character.Progress`, derived `MaxHP`, and derived `MaxMana`; it contains no current HP/mana, position, equipment, skills, inventory, magic, quests, or effects. No world lock is held during Supabase I/O or WebSocket I/O. The payload reports canonical `rewardExperience: 25`, never the applied-this-call delta. Ordinary `WriteJSON` continues to own `Client.WriteMu`; no dedicated direct-`wsjson.Write` helper or new binding/write lock order is introduced. A write failure follows the existing disconnect lifecycle after both database writes succeeded and after the pending marker was cleared.

Add a blocking `CharacterSaver` test double. It records the detached `persistenceSnapshot`, signals that the simulated HTTP call started, and waits on a test channel. While it is blocked, mutate live character progression and unrelated HP, position, equipment, and effects through `world.State`, wait for those mutations to finish, then release the saver. Assert the database argument remains the complete capture-point snapshot, the handler held no world lock, and the response contains the newer narrow progression but none of the unrelated fields. Separately prove the response can be applied without changing the client's unrelated current state. This test models a slow Supabase request; it does not replace or narrow the full-save contract.

The quest-triggered save is complete for the capture point, not for mutations that occur while its HTTP request is in flight. If the test persists HP 80 and live regeneration reaches HP 85 during the wait, the database correctly receives the complete HP-80 snapshot, while the completion response says nothing about current HP and therefore leaves the browser's newer HP untouched. If character progression also advances during the wait, the fresh narrow response carries that newer monotonic value. All newer mutations remain in runtime and are persisted by later save-and-leave or the future periodic-persistence feature; this plan does not freeze the player, compare-and-retry the snapshot, or start a second save.

Secure `CharacterSummaryHandler` with bearer-token ownership through `CharacterAuthorizer`, authorizing before live lookup and returning the same non-enumerating rejection for missing, malformed, expired, or other-owner credentials. Do not reload or replace live state. Add HTTP/store tests for owned success, absent configuration, and every rejection.

Add server tests for no-quest Crys information, Crys/Crystal ordered progress, database-commit/response-loss replay, exact transition rejection when another row or timestamp changes, duplicates/no-ops, authorization and identity guards, synchronized binding cleanup, world-entry registry mismatch, persistence-before-memory, failure behavior, completion ordering, pending-marker retry/clear behavior, post-success duplicate without saver invocation, narrow response concurrency, first and duplicate reward, complete serialized snapshot contents, absence of leave side effects, timeout/ignored response, actual post-save write failure, reconnect, and unicast privacy. Use the shared map-aware transport fixture everywhere a default server is constructed.

Acceptance: the server derives and persists Quest 1 from ordinary NPC interactions, repairs a lost one-count advancement response without advancing the next objective, and rejects malformed multi-field RPC transitions; only an authenticated loaded binding may perform service-role writes; the world owner awards 25 XP once; failed character persistence is retryable only while explicitly pending; completion saves the full capture-point runtime projection while keeping the player online; and its narrow response synchronizes fresh progression without replacing unrelated live presentation state.

### Milestone 5: Implement client completion, current-token summaries, and deterministic operation-state behavior

Extend shared TypeScript messages/action unions and `GameConnection.sendCompleteQuest`. Add `QuestController.applyProgressed`, `complete`, `applyCompleted`, and `applyCompleteFailed`. `NPCController` delegates typed acceptance/completion actions and contains no requirement IDs or Crys-specific information branch. Only authoritative success advances the conversation to its reward page; persistence failure and timeout leave the action retryable and re-enable the visible Close control.

Create a pure `QuestOperationState` with no DOM/Pixi/network imports. Its stable contract is:

    type QuestOperationKind = "accept" | "complete";
    type QuestOperationDisposition =
      | "correlated_success"
      | "correlated_failure"
      | "late_success"
      | "late_failure"
      | "duplicate_or_unknown";

    type QuestOperationClock = {
      setTimeout(callback: () => void, delayMs: number): unknown;
      clearTimeout(handle: unknown): void;
    };

    type QuestOperationSettle = (succeeded: boolean) => void;

    new QuestOperationState(clock: QuestOperationClock)
    QuestOperationState.begin(kind, requestId, timeoutMs, settle: QuestOperationSettle): boolean
    QuestOperationState.sendFailed(requestId): void
    QuestOperationState.receive(kind, requestId, succeeded): QuestOperationDisposition
    QuestOperationState.invalidateGeneration(): void
    QuestOperationState.destroy(): void

`begin` refuses a second pending operation, records kind/request/generation, installs the injected clock, and owns exactly-once Promise settlement. Timeout or generation invalidation settles the pending UI false but retains a fixed-size recent history (for example, at most 32 request records) so `receive` can classify a later authoritative result without growing forever. `sendFailed` settles a matching unsent operation. `receive` settles a live correlation, classifies timed-out/replaced success as late, ignores duplicate/unknown messages, and never edits the journal. `destroy` clears timers and settles pending work once. `QuestController` always applies an authoritative success payload to its journal/progression state before consulting the disposition, then emits a narrow late-authoritative-change callback only for `late_success`. Acceptance uses 10 seconds; completion uses 20.

Add `client/src/game-new/progression/playerProgression.ts` with one pure progression merge used by both `quest_completed` and the existing `character_level_up` handler. It accepts the current `PlayerSnapshot` plus a `PlayerProgressionSnapshot`; the level-up handler first projects its legacy full `PlayerSnapshot` payload down to the same shape. Compare incoming and currently applied `(level, currentExperience)` lexicographically. Ignore equal or older tuples. For a newer tuple, return a copy merging only `characterLevel`, `stats.maxHp`, and `stats.maxMana`, plus whether the level increased. `GameClient` applies that returned player to the scene/shell/magic controller and asks `ProgressionController` to present “LEVEL UP” only for that reported positive level transition. Never replace current HP/mana, position, equipment, skills, effects, name, or zone from either progression path. On every successful completion, upsert the canonical quest and pass `payload.progression` through this helper; treat reward 25 as immutable display data. The database already contains every durable field through the complete `persistenceSnapshot`.

Delete `GameClient.refreshPlayerHudFromCharacterSummary`, its direct `fetchCharacterSummary` import, and every invocation. Do not replace it with a post-await `scene.playerSnapshot()` merge: summary HP, mana, equipment, and progression would still be unordered relative to WebSocket events. Make HUD synchronization exclusively event-driven. `world_snapshot` initializes the scene and HUD; accepted `quest_completed` and `character_level_up` progression merges immediately call `GameShell.setPlayer`; the existing combat, healing, magic-vital, and player-effect handlers continue updating only their owned scene fields and immediately call `GameShell.setPlayer`. A future mutation that changes a HUD field without a message must add a narrow authoritative WebSocket result at that mutation source. Reconnect recovery remains a new `world_snapshot`.

Keep `character_refresh_required` and authenticated summaries only for Character/Magic panel-local data. Their asynchronous responses may update controller/modal models after request-generation/abort checks but must not call `GameScene.applyPlayerSnapshot`, `GameScene.updatePlayerVitals`, or `GameShell.setPlayer`, and must not be used as a fallback HUD refresh. This stronger ownership boundary removes the unsafe asynchronous scene path rather than attempting to version it.

If a late success invalidates a currently visible action, close it and re-interact with the same NPC for canonical dialogue when connected; otherwise close and show status. Correlated success continues its awaited choice normally. Preserve modal generation and exactly-one-blocking-modal rules.

Change game construction to inject `getAccessToken(): Promise<string | undefined>` backed by the current Supabase session. Every character-summary fetch awaits it immediately before setting `Authorization: Bearer ...`; never use the captured startup token, put tokens in query strings, log them, or reuse this provider for persistence. Inject one authenticated summary-loader closure into the Character and Magic panel controllers only; `GameClient` and the gameplay HUD do not consume it for scene synchronization.

Add Vitest and `pnpm test`. Fake-clock tests cover correlated acceptance/completion, send failure, timeout then late success/failure, persistence failure then retry, generation invalidation, teardown, duplicate/unknown messages, exactly-once settlement, and stale-action signals. Pure progression tests cover non-level XP, level increase, equal/older rejection, preservation of position/effects/vitals/equipment, `quest_completed` followed by same-level `character_level_up`, the reverse message order, and a newer progression arriving between them. Client tests cover token rotation and absent session. Add a source-boundary assertion that `GameClient.ts` contains neither `fetchCharacterSummary` nor `refreshPlayerHudFromCharacterSummary`; because no asynchronous summary path can reach the scene, a Pixi deferred-summary harness is unnecessary. Keep DOM/Pixi layout and focus verification manual rather than adding jsdom.

Acceptance: TypeScript tests deterministically prove request/race behavior; a non-level-up reward updates scene/HUD progression; both authoritative message orders produce at most one level-up and never regress unrelated state; combat/magic/effect messages remain the only writers of their HUD fields; delayed summaries are panel-local and cannot mutate the scene/HUD; retry still displays canonical 25 without duplication; current tokens protect panel refreshes; and the client never authors quest progress or durable character fields.

### Milestone 6: Verify the complete flow and record evidence

Run every automated and manual check below. Update `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` with timestamps, observed results, deviations, and concise transcripts. Do not mark complete merely because compilation passes.

Use source assertions to prove Crys prose exists only in server content/tests, the client never sends requirement IDs/counts/status, `NPCController` contains no `rookguard_crys` or Crys topic branches, and the two interaction types are the only allowed values. Inspect built client traffic in addition to `rg`; string checks support but do not replace behavior.

Update `docs/development.md` with the bearer-token summary contract, service-role-only write boundary, and manual development migration cutover: stop the server, optionally retain a development backup, delete/reset disposable data until both quest tables are empty, apply the reviewed migration manually, deploy/start the matching server/client, and smoke test. State that old/new mixed application/database versions are intentionally unsupported for this development-only cutover. Update `docs/architecture.md` to distinguish token/RLS loading from service-role writes, define `PersistenceAuthorized` and the transient pending quest-save marker, record accepted requirement snapshots and exact transition validation, distinguish the complete persistence snapshot from the narrow progression response, define the event-driven HUD versus panel-summary boundary, and qualify reward idempotence by one process. Keep `.agent/PLANS.MD` at its Git-tracked case-sensitive path.

### Work explicitly deferred to future ExecPlans

Do not turn the quest-triggered snapshot helper into periodic persistence. A future runtime-persistence ExecPlan must design dirty-player tracking, scheduling, retries/backoff, shutdown flushes, per-player serialization, snapshot revisions or compare-and-swap, and crash recovery before any timer or background writer is introduced.

Do not claim atomic durability across quest completion and the character reward snapshot. A future durability/reconciliation ExecPlan must choose among one database transaction, a durable reward-delivery/outbox marker, completion revisions, or explicit repair of a completed quest whose reward snapshot did not commit. This plan retains and documents that narrow cross-RPC process-failure window.

Do not add distributed coordination. A future scaling ExecPlan must own session leases, duplicate-session protection across processes, versioned saves, cross-process reward idempotence, and zone ownership/routing. This plan remains correct for the documented one-Go-process deployment.

Do not add a global player-state revision or common mutation-to-notification sequencer solely for completion. Absolute combat and movement messages may eventually need such a protocol when delayed cross-message ordering is addressed comprehensively. This plan makes completion safe by returning a narrow monotonic progression projection and leaves the broader transport contract unchanged.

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
    gofmt -w internal/content/npc.go internal/content/information_dialogue.go internal/content/registry.go internal/content/*_test.go internal/world/state_npcs.go internal/world/state_npcs_test.go internal/transport/test_helpers_test.go internal/transport/*_test.go
    go test ./internal/content ./internal/world ./internal/protocol ./internal/transport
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
    gofmt -w internal/character/quest.go internal/content/quest.go internal/content/*_test.go internal/persistence/supabase_characters.go internal/persistence/supabase_characters_test.go internal/persistence/supabase_quests.go internal/persistence/supabase_quests_test.go
    go test ./internal/content ./internal/character ./internal/persistence

Add `supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql` as a transactional/pgTAP contract test for the final clean-schema contract: generic registry-snapshot acceptance, acceptance retry mismatch, required-count bounds, contiguous order, missing/extra row counts, explicit active/ready/completed transition behavior, premature readiness, idempotent advancement/completion, timestamp stability, and browser-role denial. It must also prove that authenticated—even owning—users cannot execute `save_runtime_character_state`, while service role can save a disposable character. It must create and clean up only disposable test data. Do not claim to test historical backfill; none exists. The repository currently has no `supabase/config.toml`; if a local Supabase CLI and Docker are already available, initialize and review a local-only config (never add a project reference or secret), then execute the complete migration chain and SQL test without linking a remote project:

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

`git diff --no-index` exits `1` when it successfully reports differences; treat that documented status as expected, not as validation failure. Do not apply remotely at Milestone 3: the migration and adapters are independently complete once their local tests pass, while the development database must remain compatible with the old application until Milestones 4 and 5 are ready. The user owns the later cutover.

Implement and verify Milestone 4:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w cmd/game-server/main.go internal/content/dialogue.go internal/content/registry.go internal/content/*_test.go internal/questflow/service.go internal/questflow/service_test.go internal/protocol/quest_messages.go internal/transport/http.go internal/transport/http_test.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_npcs_test.go internal/transport/websocket_quests_test.go internal/world/state_players.go internal/world/state_players_test.go internal/world/state_quests.go internal/world/state_quests_test.go
    go test ./internal/content ./internal/character ./internal/questflow ./internal/persistence ./internal/protocol ./internal/interaction ./internal/transport ./internal/world
    go test -race ./internal/transport ./internal/world

Implement and verify Milestone 5:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm install
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build
    if rg -n "fetchCharacterSummary|refreshPlayerHudFromCharacterSummary" src/game-new/GameClient.ts
    then
      echo "asynchronous character summary is still connected to GameClient/HUD" >&2
      exit 1
    fi

Only after Milestones 3–5 pass locally, present the reviewed migration and matching application changes for the user-owned development cutover. The user stops the game server and either deletes disposable development characters through normal cleanup or resets the development database so both quest tables are empty; the migration aborts if that precondition is false. The matching server/client start only after application. No old/new mixed-version operation is supported or tested. The implementer must not run `supabase login`, `supabase link`, `supabase db push`, remote SQL, character deletion, or database reset on the user's project, and must not ask for credentials or expanded permission. Record in `Progress` that remote database and in-game persistence validation await confirmation while continuing all local checks. After the user confirms the cutover, run connected smoke scenarios only through an already-configured development runtime or with separate explicit authorization; otherwise provide the exact procedure and record results the user reports. Never reapply the migration as part of validation.

Implement Milestone 6 by running final repository gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...
    go test -race ./internal/transport ./internal/world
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
    if rg -n "fetchCharacterSummary|refreshPlayerHudFromCharacterSummary" client/src/game-new/GameClient.ts
    then
      echo "asynchronous character summary is still connected to GameClient/HUD" >&2
      exit 1
    fi
    if rg -n "speak_with_crys|return_to_gateway_crystal|rookguard_crys" supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql
    then
      echo "unexpected Quest-1-specific branch in generic migration" >&2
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
- Every quest definition contains at least one requirement; empty content fails before server startup and can never reach SQL acceptance.
- Every nested topic/dialogue/action/requirement lookup is a defensive copy and deterministic.
- The Crystal is a quest-dialogue NPC; Crys is an information-dialogue NPC; wrong content-type references fail construction.
- Every `talk_to_npc` target, including Crys, must exist; the old reserved exception is gone.
- Runtime placement creates the Crystal at `(9,6)` and Crys at `(4,11)`, validates map/body fit and non-overlap, and is deterministic.
- Shared transport test helpers install the real required gameplay maps before `NewServer`; missing-map production validation remains strict.
- The unchanged map copies remain byte-identical and `(4,11)` is reachable from Stage 2 spawn.
- Stage 2 snapshots include both NPCs; Stage 1 excludes them; missing content fails loudly.
- Crys collision works automatically for players, monsters, forced movement, and prediction through the existing generic paths.

Automated interaction/quest acceptance must prove:

- Crystal responses carry only `quest_dialogue`; Crys responses carry only `information_dialogue`; malformed mixed payloads cannot be built.
- Both types share bound-player, same-zone, and inclusive-range validation.
- Crys works as read-only information before quest acceptance and makes no persistence call.
- With active Quest 1 at `0/0`, valid Crys interaction plans/persists exactly `speak_with_crys = 1` and leaves return/status active.
- If Crys advancement commits but its response is lost before live memory changes, repeating Crys returns canonical unchanged SQL state, repairs live Crys to `1/1`, and does not increment or skip to the Crystal objective.
- Crystal interaction before Crys produces no progress. After Crys, it persists return `1` and ready status.
- Duplicate interactions, wrong NPC, wrong zone, out-of-range, completed/ready status, and unrelated quests produce no incorrect write.
- More than one matching active quest is rejected before persistence; no partial multi-quest promise remains.
- Matching progress persists before live state and responses; failure leaves live state unchanged and prevents a misleading modal.
- The client never supplies character, quest, requirement, count, or status fields in `interact_npc` beyond existing request/NPC identity.
- Quest progress and interaction responses are unicast and leak no other player's journal.
- Quest acceptance snapshots required counts and contiguous sequence indexes from the server registry, rejects empty/duplicate/invalid metadata, and rejects a retry whose definition differs from stored progress.
- Source review confirms the migration begins with the explicit empty-table precondition; a clean full-chain reset succeeds without historical fixtures, and no migration/RPC body contains a Crys/Crystal requirement branch. Remote application remains stopped if the precondition raises.
- The advancement RPC accepts no next count/status/definition metadata, uses stored bounds/order, derives status itself, returns an already-complete earlier named row unchanged, rejects a later incomplete named row as out of order, and rejects row-count, sequence, bound, timestamp, and parent-status inconsistencies.
- Exact Go transition validators reject a response that changes another requirement, acceptance time, accepted metadata, row membership/order, or an unrelated timestamp/status even when the returned snapshot is structurally canonical.
- Object-form world entry validates loaded player identity and every accepted snapshot against the immutable registry before `State.AddOrUpdatePlayer`; mismatches release the binding and fail entry. RPC-result mismatches fail the mutation rather than rendering changed semantics.

Automated completion acceptance must prove:

- `complete_quest` is accepted only from the ready dialogue and references the linked quest.
- Active/incomplete quests, forged NPCs/givers, wrong zone/range, missing authentication, invalid progress, and malformed persistence results fail before live mutation.
- The database operation marks completed and sets completion time while touching only quest progression tables; it never updates the `characters` row.
- Completion rejects missing/extra/excessive/incomplete requirement rows even if the parent status was forged ready.
- An already-completed retry preserves timestamps/counts and reports canonical success without another transition.
- `ApplyPlayerQuestCompletion` inspects existing status under its lock; exactly one of concurrent duplicate ready-to-completed calls adds the definition's 25 XP and all others add zero.
- Go's existing character threshold remains authoritative; at level 1 with 75 XP, the live reward produces level 2 with 0 current XP and applying the successful completion progression produces one client level-up presentation even after a failed-save retry.
- The world method returns a fully detached post-reward `persistenceSnapshot`; mutating live skills, quests, inventory, magic, or scalar progression after capture cannot change the saver payload.
- The keep-playing persistence path writes the entire existing durable projection through service role after reward application and performs none of save-and-leave's removal/session/broadcast behavior.
- `save_runtime_character_state` is unavailable to `anon` and `authenticated`, including the owning user; both keep-playing and save-and-leave use the server-only writer and accept no client snapshot or access token.
- Only `Client.PersistenceAuthorized` established by successful token-backed loading may invoke any service-role write; a legacy string-form binding, mismatched loaded ID, released binding, or snapshot for another player performs no persistence. Race-enabled tests prove binding/authorization/pending fields are accessed under `clientsMu` helpers and cleared together.
- A snapshot-save failure returns `character_persistence_failed`, retains one live reward/completed journal, and a same-runtime retry persists a fresh snapshot without another reward.
- The failed save leaves a transient pending marker on that authenticated client/quest; success clears it before acknowledgement. A completed request with no marker returns canonical success without invoking the quest store or full-character saver, so post-success duplicates cannot cause repeated privileged saves.
- A client timeout/ignored late response after both commits preserves one reward and retry is harmless. A real WebSocket write failure removes the runtime player, but the already-saved reward reloads. A process failure between the separate quest and snapshot commits remains the explicit residual window.
- A blocking-saver test records the complete capture-point persistence snapshot, completes live progression and unrelated HP/position/equipment/effect mutations during the simulated Supabase wait, and proves the response contains newer progression only; the HTTP wait holds no world lock and the saved snapshot stays detached.
- Every successful completion response reports canonical reward 25 and applies a fresh `PlayerProgressionSnapshot`; a retry with zero internally applied XP never displays reward zero, non-level-up XP updates progression, and unrelated current player fields remain unchanged. Inventory, skill XP, specialization, equipment, HP/mana, and full magic are nevertheless persisted from `world.RuntimePlayer` even though the narrow response omits them.
- The common client progression helper compares `(level, currentExperience)` monotonically. `quest_completed` then same-level `character_level_up`, the reverse order, equal duplicates, and older messages produce at most one level-up presentation and never regress progression or unrelated scene state.
- `GameClient.refreshPlayerHudFromCharacterSummary` and the direct `fetchCharacterSummary` import/calls are removed. No asynchronous character-summary response can call `applyPlayerSnapshot`, update scene vitals, or call `GameShell.setPlayer`.
- HUD ownership is event-driven: `world_snapshot` initializes it; completion/level-up messages update progression and maximum resources through the monotonic helper; existing combat/magic/effect handlers update current vitals/effects; every accepted mutation immediately renders the current scene player. A missing future HUD update requires a narrow authoritative WebSocket result rather than summary polling.
- Character and Magic summary responses update only request-generation-checked panel/controller models. Resolving a delayed panel summary after position, effects, vitals, equipment, and progression change leaves `GameScene` and the HUD byte-for-byte unchanged.
- Completion uses a 20-second client timeout while acceptance retains 10 seconds; fake-clock tests cover responses between 10 and 20 seconds and timeout after 20.
- The completion response, visible non-continuation modal Close action, Menu partition, privacy, and late-authoritative stale-action recovery work.
- Missing/malformed/expired/other-owner bearer tokens cannot read `/dev/player/character-summary`; an owned current token can read only its character, authorization occurs before live-player lookup, and a refreshed token obtained after game startup succeeds where the captured expired token fails.
- The existing save-and-leave path uses the shared snapshot persistence helper and remains behaviorally unchanged.
- Pure client tests exercise the documented `QuestOperationState` methods/dispositions and deterministically cover exactly-once settlement, operation correlation, timeout/late messages, snapshot-save retry, generation replacement, teardown, duplicate/unknown messages, and stale-action signals.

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
10. Close the ready dialogue once and confirm the quest remains ready with no XP, then reopen and select `Complete quest`. Confirm the Close action is disabled only while the request is pending and the UI can wait beyond 10 seconds up to its 20-second completion deadline while the quest transaction, lock-owned reward, and service-role full character snapshot save run. On success, confirm the player remains present/controllable, no player-left event is broadcast, the UI advances to the 25 XP reward page, the quest moves to History, the authoritative scene/Menu/HUD progression updates immediately even without a level, no character-summary HTTP request is used to update the HUD, exactly 25 XP is both live and durable before acknowledgement, and level-up presentation appears once when applicable.
11. Reopen the Crystal and confirm completed dialogue has no turn-in action. Reopen Crys and confirm information remains available and causes no quest mutation.
12. Exercise quest-persistence failure before Crys progress and completion; confirm no live journal/XP mutation. Separately fail the post-reward character snapshot save; confirm the quest/live reward remain completed exactly once, the modal reports a retryable save failure without advancing, and its Close action is enabled. Retry after restoration and confirm the pending snapshot saves without another XP award while the successful response still presents the canonical 25 XP and authoritative progression. Close instead of retrying once and confirm normal save-and-leave still persists the retained live reward through the same server-only writer.
13. Exercise a client timeout/ignored response while the socket/runtime survives after both saves; confirm the late authoritative response or retry produces no duplicate and the post-success duplicate does not invoke either persistence adapter. Separately force a real `quest_completed` write failure/disconnect after both saves; confirm the runtime is removed as today, reconnect reloads completed history and rewarded XP, and the test never claims the old runtime survived.
14. Use save-and-leave after successful completion and confirm it preserves the same rewarded progression without duplication. Record the residual process-failure behavior at each boundary: before quest commit nothing changes; after quest commit but before snapshot commit the quest may be durable without reward; after snapshot commit both reload correctly. Periodic persistence/reconciliation remains deferred.
15. With two Stage 2 characters, confirm Crys/Crystal remain shared visible colliders while quest updates and completion messages stay private. Call `/dev/player/character-summary` with no token, malformed/expired token, and player A's token for player B; expect the same unauthorized response and no existence leak. Let the initial access token expire/replace it in the fake or development auth session and confirm the next Character/Magic panel summary request obtains the current token and A can still read only A. While delaying one panel summary response, move, take damage, change an effect, and receive progression; when the response resolves, confirm panel-local content may refresh but scene position/effects/vitals/progression and the HUD do not regress. Forge `characterId`, requirement/count/status fields, the old Crystal ID, Crys as giver, and unknown NPCs; confirm no unauthorized mutation. In an automated real-WebSocket test, bind through the legacy string-form `enter_world` and confirm acceptance, progression, completion, and save-and-leave cannot invoke any service-role store. Attempt the full runtime-save RPC as authenticated player A and confirm permission denied even for A's character.

Repeat the rendering, topic selection, progress, turn-in, and completed-history flow at supported `844×390` landscape and `390×844` portrait/fallback dimensions. Confirm two-column information layout remains usable in landscape, fallback rotation is aligned, stacked narrow behavior does not clip, both modal types block movement, touch targets are usable, and closing returns input to the game.

## Idempotence and Recovery

Content and placement initialization are deterministic. Default registries fail before the server accepts players when a type/content/target/placement is invalid. Runtime placement builds a temporary map and swaps it only after complete validation, so partial Crys initialization cannot create an invisible collider. Repositioning Crys later means changing only the world placement entry and its placement tests.

Information interaction without a matching active requirement is read-only and freely retryable. Topic selection is entirely local and resets to the first topic when reopened. Snapshot replacement recreates one view per NPC ID and never duplicates Crys.

Requirement advancement is monotonic and replay-safe for Quest 1's one-count objectives. The client cannot name a requirement. The quest-flow service returns at most one mutation from the first incomplete authoritative requirement. Acceptance atomically snapshots registry-derived required counts/order and expected row count; SQL thereafter validates this stored contract. Naming the first incomplete objective increments it without exceeding its required count and derives status; naming an already-complete earlier objective returns canonical state unchanged; naming a later incomplete objective is rejected as out of order. If the database commits Crys progress but its response is lost before memory changes, the same interaction retry repairs memory from the unchanged canonical response rather than advancing Crystal. Exact transition validation rejects any unrelated row, metadata, acceptance-time, status, or timestamp change. Reconnect also loads the committed count. A registry/persistence metadata mismatch fails explicitly. A hypothetical multiple-match journal fails before any write until an atomic batch is deliberately designed.

Quest completion uses one quest-progression database transaction. The first ready-to-completed transition sets `completed_at`; an already-completed retry returns canonical state without changing counts or timestamps. The completion RPC validates stored row count, bounds, sequence, full completion, parent status, and timestamps and never updates the `characters` table. After it succeeds, `ApplyPlayerQuestCompletion` compares old/new journal states under the world lock. Only a real ready-to-completed transition applies the canonical reward; concurrent or sequential completed-to-completed calls apply zero in the one authoritative game-server process. The method returns the fully detached post-mutation `persistenceSnapshot`; the later response comes from a separate fresh live copy.

The keep-playing snapshot helper persists the returned complete durable `persistenceSnapshot` with the server/service-role-only character saver and has no leave side effects or access-token dependency. It requires `PersistenceAuthorized` and exact bound/snapshot identity. Before the first full save, mark that quest pending on the client binding. On failure, retain both marker and live completed/reward state; only this pending state permits the same modal action to call the quest/world/saver path again, where the lock-owned transition returns zero new reward and a fresh persistence snapshot. Clear the marker before a successful acknowledgement. A completed request with no marker returns canonical success without another persistence call. After save success, obtain a fresh live copy and respond only with its narrow progression projection. The response still carries canonical reward 25, so presentation depends on neither the applied-this-call delta nor stale unrelated scene state. If the player uses the visible Close action after a failure, ordinary save-and-leave still persists the retained state through the same server writer. Never roll back XP independently of quest status.

If a client merely times out after the dedicated 20-second completion budget or ignores the response after both commits, a retry is harmless and performs no further full save because the pending marker was already cleared. Both authoritative progression message types use the same monotonic helper, so either order produces no repeated level-up presentation. If the final WebSocket write fails, the handler exits and removes the live player, but reconnect loads both durable commits. A process failure after the quest transaction but before the character snapshot commit can still load completed without reward because the two RPCs are not atomic; the transient marker cannot repair a process restart and does not pretend to be a durable reward marker. Record this residual boundary honestly. The future periodic/reconciliation plan may address it. Do not create a reward-only write, timer, autosave, or durable reward marker here.

The gameplay HUD is never repaired from an HTTP character summary. While connected, each authoritative WebSocket message updates only the scene fields it owns and immediately re-renders the HUD from the current scene player; after a disconnect, a new `world_snapshot` reinitializes both. Character/Magic panel summaries may be retried independently because their results remain panel-local. If a HUD-changing gameplay action lacks a corresponding message, add that narrow message rather than broadening summary ownership.

`persistRuntimePlayerSnapshot` and save-and-leave share the server-owned serializer/saver helper, not lifecycle. Completion supplies a detached copy and keeps the player active; save-and-leave removes/freezes first and retains restore/release/broadcast behavior. The saver accepts neither a player access token nor client-authored projection. The per-client WebSocket loop serializes client commands, so a binding-scoped pending marker is sufficient to distinguish the only permitted retry. The independent game loop can still mutate live state while Supabase is pending; the detached save input and narrow monotonic response handle completion without claiming to order every state notification. A future periodic saver must additionally add per-player save ordering/revisions before two persistence calls may run concurrently.

State created after the completion capture point is not falsely described as part of that save. It remains authoritative live runtime state and follows the ordinary later save-and-leave path. The fresh response may therefore contain newer character progression than the completion persistence snapshot, but deliberately contains no current HP/mana, position, equipment, or effects. This does not weaken the guarantee that every field in the captured `RuntimePlayer` was saved.

If implementation stops between milestones, update every living section and keep completed milestones passing. Do not edit an applied migration, apply the new migration on the user's behalf, delete characters, or reset the user's database. The development migration intentionally refuses nonempty quest tables. The user performs the one-time cutover with the server stopped and confirms the tables are empty/application succeeded before connected smoke tests resume. If application fails before any schema change, remove remaining disposable quest history and retry the reviewed migration; if it fails after partial schema change, keep the server stopped, inspect the exact database error, and fix forward with a reviewed corrective migration rather than rerunning blindly. Never use destructive Git recovery; reverse only plan-owned hunks after inspecting the diff.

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
      one lock-owned live transition: +25 XP and detached full persistenceSnapshot
      transient client/quest marker: character persistence pending
      keep-playing service-role SaveRuntimePlayer: complete capture-point projection persisted
      pending marker cleared before acknowledgement
      fresh live progression projection obtained
      quest_completed acknowledgement: canonical 25 XP + character level/max HP/max mana
      shared monotonic progression merge: reward page, Quest History, one level-up when applicable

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
    questflow.Service.ValidateProgressSnapshot(definition, progress)
    questflow.Service.ValidateAdvancementTransition(before, after, requirementID)
    questflow.Service.ValidateCompletionTransition(before, after)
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
    ) (persistenceSnapshot world.RuntimePlayer, appliedRewardExperience int, err error)

    type CharacterAuthorizer interface {
        AuthorizeCharacter(context.Context, string, string) error
    }

    func (s *Server) persistRuntimePlayerSnapshot(
        ctx context.Context,
        client *Client,
        persistenceSnapshot world.RuntimePlayer,
    ) error

    type Client struct {
        // existing connection, write mutex, player ID, and token fields
        PersistenceAuthorized bool
        pendingQuestPersistence map[string]struct{}
    }

    func (s *Server) requirePersistenceAuthorization(
        client *Client,
        targetPlayerID string,
    ) error

    func (s *Server) markQuestPersistencePending(client *Client, questID string) error
    func (s *Server) isQuestPersistencePending(client *Client, questID string) bool
    func (s *Server) clearQuestPersistencePending(client *Client, questID string)

Define `CharacterQuestStore`, `CharacterSaver`, and `CharacterAuthorizer` in `server/internal/transport/server.go`, matching the repository's capability-interface pattern. Reuse `character.QuestProgress` plus its accepted requirement metadata for quest persistence; the completion RPC never writes character progression. The world method owns transition/reward idempotence and returns the complete persistence snapshot to the transport helper. `CharacterAuthorizer` validates bearer-token ownership without importing concrete Supabase types into transport. `CharacterSaver` is implemented only by the service-role runtime writer and has no access-token parameter. Shared transport binding helpers check `PersistenceAuthorized`, identity, and pending state under `clientsMu`; release/unregister clear them together. Completion responses use ordinary `WriteJSON`, which remains the sole owner of `Client.WriteMu`.

Stable completion protocol at completion includes:

    type PlayerProgressionSnapshot struct {
        CharacterLevel character.Progress `json:"characterLevel"`
        MaxHP          int                `json:"maxHp"`
        MaxMana        int                `json:"maxMana"`
    }

    func PlayerToProgressionSnapshot(player world.RuntimePlayer) PlayerProgressionSnapshot

    type QuestCompletedPayload struct {
        RequestID        string
        Quest            QuestSummary
        RewardExperience int
        Progression      PlayerProgressionSnapshot
    }

`RewardExperience` is always the immutable registry reward for the completed quest. The internal applied reward returned by `ApplyPlayerQuestCompletion` is not serialized. `Progression` is projected from a fresh live player copy after the complete `persistenceSnapshot` succeeds, or from current live state for a post-success duplicate. It is a presentation DTO, not the database save input, and its intentionally narrow fields are monotonically merged on every client success.

Stable client ownership at completion is:

    GameClient
      message/tap forwarding and lifecycle only; never fetches a character
      summary or applies an asynchronous summary to GameScene/HUD

    NPCSceneController
      Crystal sprite, Crys circle/label, fallback visuals, spatial lookup

    NPCController
      interaction correlation, discriminated presentation dispatch,
      typed accept/complete action dispatch, stale dialogue invalidation

    QuestController
      private journal, accept/complete requests, progress/completion responses,
      pure operation-state delegate, journal application, Menu refresh callback

    mergePlayerProgression
      pure lexicographic level/XP comparison and narrow max-HP/max-mana merge,
      used by quest_completed and character_level_up in either message order

        export type PlayerProgressionSnapshot = {
          characterLevel: Progress;
          maxHp: number;
          maxMana: number;
        };

        export type PlayerProgressionMerge = {
          player: PlayerSnapshot;
          applied: boolean;
          leveledUp: boolean;
        };

        export function mergePlayerProgression(
          current: PlayerSnapshot,
          incoming: PlayerProgressionSnapshot
        ): PlayerProgressionMerge;

    QuestOperationState
      begin/sendFailed/receive/invalidateGeneration/destroy contract,
      correlated/late/duplicate dispositions and exactly-once settlement,
      10-second acceptance and 20-second completion budgets,
      deterministic tests with an injected fake clock

    ConversationModal
      linear quest-dialogue pages, asynchronous actions,
      opt-in visible non-continuation Close action

    InformationDialogueModal
      information header, topic selection, detail rendering, close/lifecycle

    GameShell
      owns both modals, enforces exactly-one blocking interaction,
      reports whether a blocking interaction is open, and renders HUD state
      only from the current PlayerSnapshot supplied after WebSocket mutations

    CurrentAccessTokenProvider
      asynchronously reads the current Supabase browser session for each
      authenticated Character/Magic panel summary request; never used by the
      gameplay HUD and never reused for persistence

Keep NPC placement/body in `world`, immutable text/interaction type in `content`, requirement rules in `questflow`, durability in `persistence`, live copies in `world.State`, orchestration/security in `transport`, semantic JSON in `protocol`, and presentation state in client controllers/modals. That separation is the primary architectural acceptance criterion of this plan.

Plan revision note (2026-07-22 01:11Z): Initial research-only ExecPlan created after the two completed plans and current implementation were reviewed and the user finalized `quest_dialogue`/`information_dialogue`, circle rendering, server-derived interaction progress, and temporary existing-chamber placement. No application code was changed.

Plan revision note (2026-07-22 02:20Z): Made remote Supabase migration application a user-owned manual checkpoint; this plan authors and tests the migration locally but never applies it or requests database access. No application code was changed.

Plan revision note (2026-07-22 02:20Z): Corrected the reward interpretation after user clarification. Quest completion awards the canonical 25 XP immediately to live runtime character progression, while the completion RPC persists only quest progression. The existing logout/save-and-leave path later persists the updated runtime XP; immediate/periodic character persistence and reconciliation of the pre-logout loss window remain for a future ExecPlan. No application code was changed.

Plan revision note (2026-07-22 03:07Z): Incorporated the validated external-review findings and superseded the prior logout-only reward persistence boundary. This revision initially made SQL own a Quest-1-specific exact counts/order/status contract; the 04:42Z revision below replaces that ongoing hard-coding with a registry-derived accepted snapshot. The world lock owns reward idempotence, summaries require bearer-token ownership, progression is scoped to one mutation, blocking modals are mutually exclusive, focused Vitest state-machine coverage and SQL contract tests are required, and disconnect scenarios are distinguished precisely. Quest completion now captures and persists the complete post-reward durable-runtime snapshot through a keep-playing reuse of the existing character saver before positive acknowledgement; periodic persistence remains deferred. Remote Supabase application remains user-owned. No application code was changed.

Plan revision note (2026-07-22 04:42Z): Incorporated the second external review and the user's durable `required_count` recommendation. At that revision, the accepted requirement contract snapshotted registry-derived required counts, sequence indexes, and expected row count while a historical Quest 1 backfill initialized existing rows; the 05:38Z revision below supersedes that backfill with an empty-table development cutover. Complete runtime writes became service-role-only and separated from token/RLS reads, character summaries obtained current tokens per request, NPC quest dialogue gained a visible non-continuation Close action, completion gained a 20-second timeout, SQL parent-state transitions became explicit, and the one-process idempotence boundary was stated. Periodic/reconciled persistence, multi-process coordination, quest versioning/catalogs, multi-quest batching, and WebSocket reauthentication remain named future ExecPlans. `docs/development.md` and `docs/architecture.md` updates are part of implementation. Remote Supabase application remains user-owned. No application code was changed.

Plan revision note (2026-07-22 05:38Z): Incorporated the final external-review evaluation and user clarifications. The development-only migration now aborts unless quest tables are empty and contains no historical Quest 1 backfill; the user owns a stopped-server disposable-data cutover. Service-role writes require explicit token-backed `Client.PersistenceAuthorized` binding and exact identity. Completion persists a fully detached complete `world.RuntimePlayer` named `persistenceSnapshot`, then obtains a fresh live `responsePlayer` inside the final client-write ordering boundary so slow Supabase I/O cannot regress newer browser state. A blocking-saver/game-loop concurrency test proves both halves. Content rejects zero-requirement quests, authenticated world entry validates loaded definitions before adding live state, the pure `QuestOperationState` now has a stable interface/disposition contract, and database, server, client, and end-to-end milestones are independently verifiable. Full inventory, equipment, every skill/XP, character XP, specialization, and magic remain part of the quest-completion save even though the smaller response `PlayerSnapshot` omits some of them. No application code was changed.

Plan revision note (2026-07-22 06:40Z): Consolidated the final two agent reviews and the user's direction, superseding the 05:38Z full-response/write-order design. Completion still persists the fully detached complete `world.RuntimePlayer`, but `quest_completed` now carries only fresh character progression and derived maximum HP/mana through ordinary `WriteJSON`; one pure monotonic helper also handles the existing `character_level_up` message, preventing duplicate presentation and unrelated state regression in either order without global revisions or special locking. A transient authenticated client/quest marker permits only failed full-save retries and prevents post-success duplicates from re-invoking privileged persistence. Advancement explicitly replays an already-complete earlier objective, exact transition validators reject unrelated RPC changes, and shared map-aware fixtures preserve strict NPC placement validation in transport tests. Per the user's instruction, no dedicated negative migration-guard harness was added; source review plus the clean full-chain SQL suite and manual stopped-server cutover remain the migration evidence. No application code was changed.

Plan revision note (2026-07-22 07:09Z): Incorporated the last review. Removed `refreshPlayerHudFromCharacterSummary` and all direct GameClient summary consumption from the target design; HUD state now comes only from `world_snapshot` and narrow authoritative WebSocket mutations, while authenticated current-token summaries are restricted to Character/Magic panel-local state. Added source assertions, event-ownership acceptance, delayed-panel-summary manual verification, and documentation requirements so asynchronous HTTP cannot replace newer scene state or bypass monotonic progression. Restored every actual ExecPlan guide reference to Git's case-sensitive `.agent/PLANS.MD`; the prior lowercase spelling only appeared valid on the local case-insensitive filesystem. No application code was changed.

Plan revision note (2026-07-22 08:06Z): Implemented Milestones 1–5, added automated content/world/protocol/persistence/transport/client coverage, authored the generic empty-history migration and pgTAP contract, and updated architecture/development documentation. All locally available automated gates pass. Milestone 6 remains open only for local pgTAP execution and the explicit user-owned migration/database/desktop/mobile checkpoint; no remote database operation was attempted.

Plan revision note (2026-07-22 09:47Z): Closed Milestone 6 after the user confirmed successful migration application and all authenticated manual scenarios, including the remaining security, retry, timeout, and reconnect checks. With Supabase CLI 2.109.1 and OrbStack available, used `supabase db start` to avoid unrelated optional-service health failures, applied the complete local migration chain, and ran the transactional pgTAP suite with `Files=1, Tests=24` and `Result: PASS`; `supabase stop` cleaned up afterward. The ExecPlan is complete, no application code changed in this final documentation update, and Codex performed no remote database operation.
