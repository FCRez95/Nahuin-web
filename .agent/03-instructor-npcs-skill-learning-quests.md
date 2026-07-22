# Add instructor NPCs, skill-learning quests, and batched quest progress

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer must be able to complete the work from only the working tree and this file; do not assume access to the design conversation that produced it.

## Purpose / Big Picture

After this work, the second RookGuard trial contains four instructor NPCs. The Melee Weapons Instructor teaches Axe Fighting, Sword Fighting, and Club Fighting. The Ranged Weapons Instructor teaches Distance Fighting. The Essencial Skills Instructor teaches Running and Shield. The Effective Combat Instructor teaches Blocking and Dodging. Each lesson is an independently accepted quest, and each instructor permits at most one of their lessons to be active or ready for turn-in at a time. A player can still train with different instructors concurrently.

Accepting a lesson gives the player the basic equipment needed for that lesson when equipment is required. Completing it gives 25 character experience and teaches its named skill at level 1 with zero skill experience. Quest acceptance, equipment grants, batched requirement checkpoints, completion, skill learning, and character experience are server-authoritative and retry-safe. Repeating an acceptance or completion request cannot duplicate equipment, experience, or a learned skill.

Skills no longer appear merely because an untrained player performed a related action. Unarmed Combat remains innate and is present on every new character. Every other existing skill, including Magic, gains experience only when its progress already exists. Magic is deliberately absent from this tutorial's dialogue and quests; its acquisition flow remains future work. Shield retains its existing name and passive behavior: it represents knowing how to angle a weapon, use armor, and present protected areas so connected attacks deal less damage. It is always active, does not require a physical shield, and is distinct from Blocking or Dodging, which prevent an attack from connecting.

The action requirements are authoritative gameplay observations rather than browser claims. Each weapon lesson requires 20 damaging hits and 5 killing blows with the matching equipped weapon type, followed by a return to the instructor. Running requires 200 accepted world units of movement and a return. Shield requires 30 connected enemy attacks, even if equipment reduces final damage to zero, and a return. Blocking and Dodging require five successful corresponding defenses and a return. Gameplay objectives within one quest progress concurrently; only the final return is gated on all earlier objectives being complete. A killing weapon attack can therefore advance both its hit and kill requirements.

Frequent gameplay events update the online player's in-memory journal immediately and update the UI immediately, but they do not each issue a database request. The server coalesces changed requirements and persists absolute high-water marks in larger checkpoints: five discrete actions or 25 traveled units, immediate requirement completion, a maximum dirty age of 60 seconds, and forced flushes before return, completion, clean logout, or disconnect removal. Absolute counts make a retry idempotent. A process crash can lose only the bounded unflushed window; eliminating that window would require a durable event log and is explicitly outside this plan.

Running becomes the first live end-to-end skill-teaching demonstration. After Running is learned, every 100 server-accepted world units award 5 Running experience while preserving excess distance toward the next award. The 200 units traveled before learning Running satisfy only the quest and are never banked as post-learning skill experience. The Running distance remainder is durable across a normal save and reconnect.

All eight quests, their combat/movement event rules, persistence, equipment rewards, NPCs, dialogue, client presentation, and deterministic integration tests are in scope. Stage 2 monster spawns, monster respawning, death recovery, hunting-area expansion, and custom character art are not. Consequently, Running is the only lesson required to be manually completable in the current live map. Combat lessons remain visible and acceptable, provide their equipment when needed, and are proven with controlled tests that create the required monsters. Because there is no abandonment flow, accepting an unavailable combat lesson intentionally occupies that instructor's lesson slot until later zone content makes it completable.

Crys's flat Skills paragraph becomes a shallow information hierarchy. The Skills root explains learning, and child topics explain the learning rule and the four current instructors. Existing information topics remain roots. The hierarchy uses optional parent IDs in the existing flat payload rather than recursive data, so it is a contained extension rather than a new dialogue engine.

The completed live behavior is visible on a fresh character by reaching Stage 2, speaking with the Essencial Skills Instructor, accepting Running, walking a cumulative 200 valid units, returning, completing the lesson, observing Running appear at level 1 alongside innate Unarmed Combat, and then walking another 100 units to receive 5 Running experience. Crys explains the same rules and lists all four instructors. Automated tests demonstrate the seven combat lessons, one-active-lesson restriction, equipment grants, batching thresholds, retries, atomic durable completion, and absence of automatic learning.

## Progress

- [x] (2026-07-22 11:46Z) Read `.agent/PLANS.MD`, the three existing ExecPlans, and the current content, dialogue, interaction, quest-flow, skill, combat, movement, persistence, protocol, client controller/modal, map, migration, and documentation implementations.
- [x] (2026-07-22 11:46Z) Verified the clean baseline: `go test ./...`, focused race tests, all 9 Vitest cases, TypeScript checking, production build, Stage 2 map byte comparison, and `git diff --check` pass. Vite retains only the existing 656.36 kB chunk-size warning.
- [x] (2026-07-22 11:46Z) Recorded the settled feature rules, content boundary, batching/durability contract, equipment behavior, Shield semantics, Running progression, and current-zone limitation in this first implementation-ready ExecPlan. No application code was changed.
- [x] (2026-07-22 12:12Z) Renamed the player-facing instructor for Running and Shield to Essencial Skills Instructor throughout the plan while retaining the existing support-skills internal identifiers and grouping.
- [ ] Milestone 1: establish canonical skill IDs, explicit learning, concurrent requirement/event rules, and innate Unarmed Combat behavior.
- [ ] Milestone 2: add quest-giver dialogue groups, the four instructors, eight quests, placements, procedural visuals, and hierarchical Crys content.
- [ ] Milestone 3: add the additive Supabase migration and adapters for idempotent acceptance equipment, absolute batched checkpoints, Running remainder, and atomic completion plus reward persistence.
- [ ] Milestone 4: connect movement and combat facts to immediate live progress, Running experience, the coalescing checkpoint coordinator, forced lifecycle flushes, and reward application.
- [ ] Milestone 5: update protocol and client behavior for live progress, granted items, learned skills, multi-quest instructor choices, hierarchical information, and refresh behavior.
- [ ] Milestone 6: run database/server/client verification, complete the Running walkthrough, verify the non-completable combat lesson boundary, update documentation, and record evidence.

## Surprises & Discoveries

- Observation: An NPC of type `quest_dialogue` currently references exactly one `DialogueSetDefinition`, and that set references exactly one quest.
  Evidence: `server/internal/content/npc.go::NPCDefinition.InteractionContentID`, `server/internal/content/dialogue.go::DialogueSetDefinition.QuestID`, and `server/internal/interaction/service.go::resolveQuestDialogue` all resolve one set and one quest. A multi-lesson instructor needs a first-class quest-dialogue group rather than a slice added only to the client.

- Observation: Dialogue choices already support multiple buttons in the UI, so an instructor can offer several quests without a new modal or nested navigation protocol.
  Evidence: `ConversationModal` renders every page choice, and `NPCController` dispatches a typed quest action for the selected choice. A group offer page can contain one direct `accept_quest` choice per still-unaccepted lesson, followed by one generic post-accept page.

- Observation: Current quest progression is strictly sequential in Go validation and SQL, which is incompatible with weapon hits and kills progressing together.
  Evidence: `questflow.ValidateProgressSnapshot`, `ValidateAdvancementTransition`, and `advance_character_quest_requirement` reject progress in a later sequence while any earlier count is incomplete. This plan changes sequence indexes to stable display/snapshot order, allows concurrent non-return objectives, and gates only `return_to_quest_giver`.

- Observation: Every existing quest advancement is an interaction and writes one `+1` database mutation synchronously.
  Evidence: `handleInteractNPC` calls `PlanNPCInteraction`, then `AdvanceCharacterQuestRequirement`, then replaces live progress. Movement updates arrive as often as every 150 ms on the client, so applying that pattern to distance or combat would create unnecessary HTTP/RPC and row-update volume.

- Observation: Retrying additive deltas after a network timeout can double-count, whereas retrying an absolute high-water mark is naturally idempotent.
  Evidence: the current adapter sends only a requirement ID and SQL increments the stored row. The replacement checkpoint contract sends the desired absolute count; SQL validates it and stores `greatest(stored, submitted)`.

- Observation: Skill XP functions currently teach missing skills as a side effect.
  Evidence: `server/internal/character/xp.go::ensureProgress` allocates level 1 progress for nil Axe, Sword, Club, Distance, Unarmed, Magic, Shield, Dodging, and Blocking pointers before awarding XP. Removing this helper from XP paths is the central learning-rule change.

- Observation: Production-loaded characters begin with exactly the skill rows stored in Supabase, while the browser's character creation inserts no skill row.
  Evidence: `SupabaseCharacterStore.LoadRuntimePlayer` starts from `NewBasePlayerStats` and calls `applySkillRows`; `client/src/characters/characterRepository.ts::createCharacter` inserts only the character. A database trigger/backfill, not a client convention, must guarantee innate Unarmed Combat.

- Observation: Running affects movement speed but has no experience-award path or durable distance accumulator.
  Evidence: `character.CalculatePlayerFinalBattleStats` and `client/src/game-new/player/movement.ts` read Running level, but no `AwardRunningXP` exists. `RuntimePlayer` and `characters` have no running-distance remainder.

- Observation: Shield's existing final-stat effect already matches the clarified design better than its name initially suggests.
  Evidence: `CalculatePlayerFinalBattleStats` applies `skills.Shield` as a general defense multiplier regardless of `HasShieldEquipped`; an actual shield changes the block/dodge tradeoff separately. The existing connected-attack branch calls `AwardShieldXP` regardless of actual shield equipment. This plan preserves that passive distinction while preventing unlearned Shield from being created.

- Observation: Quest acceptance currently cannot durably grant equipment, and completing a quest currently uses separate quest and character transactions.
  Evidence: `AcceptCharacterQuest` snapshots only requirements. `handleCompleteQuest` first calls `CompleteCharacterQuest`, then mutates live XP, then calls `SaveRuntimePlayer`. The current architecture document explicitly records a process-crash window between those transactions. This plan makes acceptance plus its item insert one transaction and completion plus its full rewarded character snapshot one transaction.

- Observation: The item registry already contains every required basic training item.
  Evidence: `server/internal/content/item_registry.go` defines `training_axe`, `training_sword`, `training_club`, `training_spear` with Distance Fighting, and `wooden_shield`. No new item definition or art asset is required.

- Observation: The current Character screen already hides absent skills and shows only non-nil positive progress.
  Evidence: `CharacterModal.renderSkills` skips missing progress and renders “No learned skills” only when no rows exist. No locked-skill UI redesign is required; a narrow learned-skill completion payload is sufficient to update Running movement prediction immediately.

- Observation: Crys information is flat from content through the DOM.
  Evidence: `InformationDialogueTopicDefinition`, its protocol projection, the shared TypeScript type, and `InformationDialogueModal` all contain a single ordered topic array. An optional `ParentTopicID` plus root/child selection and Back navigation touches each layer but does not require recursive structs or server round trips.

- Observation: Stage 2 has a simple walkable rectangle from x=4..14 and y=1..11, with the Crystal at `(9,6)` and Crys at `(4,11)`.
  Evidence: both synchronized `rookguard_zone2.json` files describe that rectangle. Temporary placements `(5,3)`, `(13,3)`, `(5,8)`, and `(13,8)` are walkable, separated from existing bodies, and require no map edit.

- Observation: Stage 2 currently has no monster spawns or respawn system, and the production server initializes monsters only in `zone_1`.
  Evidence: `world.InitializeZone1Monsters` creates finite zone-1 monsters; no Stage 2 equivalent exists. Manual acceptance must therefore use Running first if the Essencial instructor is to remain usable, while controlled tests construct monsters for combat requirements.

- Observation: Unexpected WebSocket disconnect currently unregisters and removes the live player without saving the character or flushing quest state.
  Evidence: the deferred cleanup in `server/internal/transport/websocket.go::WebsocketHandler` calls `UnregisterClient` before `State.RemovePlayer` and performs no persistence. This plan adds a bounded best-effort quest-checkpoint flush before authorization/binding is cleared; general crash-safe character autosave remains outside scope.

## Decision Log

- Decision: Add four instructor NPCs and exactly eight skill-teaching quests grouped as Melee (Axe, Sword, Club), Ranged (Distance), Support (Running, Shield), and Effective Combat (Blocking, Dodging).
  Rationale: This is the user-approved tutorial taxonomy and keeps related lessons discoverable through one NPC without conflating the actual learned skills.
  Date/Author: 2026-07-22 / User.

- Decision: An instructor permits at most one quest in `active` or `ready_to_turn_in` state, while completed lessons do not occupy the slot. Different instructors can each have one current lesson.
  Rationale: The restriction keeps each instructor conversation unambiguous while allowing parallel exploration of different skill groups. A ready quest still represents unfinished business until its reward is claimed.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Enforce the one-current-lesson rule in authenticated world-entry validation and server acceptance/interaction logic, not with a new database giver column or browser state.
  Rationale: Giver membership is immutable Go content, service-role quest writes are reachable only through the one-process server, duplicate live character sessions are rejected, and one WebSocket reader serializes that player's accept commands. Snapshotting giver identity solely for a partial SQL uniqueness index would duplicate content and require a historical backfill without improving the current authority boundary.
  Date/Author: 2026-07-22 / Codex.

- Decision: Instructor offer pages contain direct acceptance choices for every never-accepted remaining lesson; they do not add a new quest-selection request or modal.
  Rationale: Existing semantic dialogue choices already provide the required interaction. A server-owned quest-dialogue group can filter completed choices and resolve the one active lesson without broad client navigation changes.
  Date/Author: 2026-07-22 / Codex.

- Decision: Weapon quests require 20 damaging hits plus 5 killing blows with the matching equipped weapon type, Running requires 200 valid world units, Shield requires 30 connected attacks, and Blocking/Dodging require five successes. Every lesson ends with return to its giver.
  Rationale: These are the user-approved action lessons. Adding the return to all quests makes teaching and reward delivery consistent and provides a durable synchronization point before completion.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Non-return requirements in one quest progress concurrently; the final return remains zero until all preceding gameplay objectives are complete.
  Rationale: Hits and kills describe the same stream of attacks and must both count. Stable sequence indexes remain useful for display and accepted-definition validation without imposing an unrelated serial progression rule.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: A weapon hit requires positive damage and a matching main-hand `WeaponSkillType`; a weapon kill requires the matching weapon to deal the killing blow. A Shield hit is an enemy attack that was neither dodged nor blocked, even when final damage is zero.
  Rationale: “Land a hit” should exclude dodges, blocks, and fully ineffective player attacks. Shield represents mitigating a connected impact, so zero post-defense damage is evidence of successful mitigation rather than grounds to discard the event.
  Date/Author: 2026-07-22 / Codex, resolving the user-approved definitions.

- Decision: Keep the name `Shield`; make it a passive general damage-mitigation skill that neither requires nor checks for an equipped shield. Keep Blocking and Dodging separate.
  Rationale: Shield models using armor, weapons, body position, and protected areas to reduce connected-hit damage. The existing battle-stat formula already applies it passively, while actual shield equipment independently favors block chance and penalizes dodge chance.
  Date/Author: 2026-07-22 / User.

- Decision: Unarmed Combat is innate. XP awards never allocate missing skill progress. Existing learned rows are preserved, while new and existing characters missing Unarmed receive level 1 Unarmed Combat through an additive migration and future-character trigger.
  Rationale: A character needs a default combat ability, but performing unrelated actions must not silently teach instructor skills. Preserving existing rows avoids a destructive reset of development characters.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Magic follows the same “no XP before learned” invariant but has no instructor, quest, Crys topic, or new acquisition path in this plan.
  Rationale: The user explicitly deferred introducing Magic in this tutorial. Existing characters with a durable Magic skill continue progressing; new characters wait for a later feature.
  Date/Author: 2026-07-22 / User.

- Decision: Completing a teaching quest learns the skill at level 1, zero current XP, and `ExperienceToNextSkillLevel(1)`; learning an existing skill is an idempotent no-op. Every lesson also awards 25 character XP.
  Rationale: This matches the existing quest's modest reward and gives all instructors one consistent acquisition contract without overwriting previously learned progress.
  Date/Author: 2026-07-22 / Codex, resolving the requested experience-plus-skill reward.

- Decision: Acceptance equipment is a permanent, quest-specific eligible grant: Axe → Training Axe, Sword → Training Sword, Club → Training Club, Distance → Training Spear, Blocking → Wooden Shield; Running, Shield, and Dodging need no item. Immediately before first persistence, the server grants only eligible items absent from both the live inventory and equipment. Replays never grant.
  Rationale: Those are the existing basic items needed or pedagogically useful for the lesson. Checking authoritative live ownership honors “if required,” avoids an unnecessary duplicate when a player already owns/equips the item, and permanent items avoid loan cleanup. Blocking can occur without a shield, but its instructor supplies one when missing to teach the favorable configuration.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Persist requirement progress as absolute high-water marks, coalesced at five discrete events or 25 travel units, immediate requirement completion, 60-second maximum dirty age, and forced lifecycle/turn-in boundaries.
  Rationale: This substantially reduces frequent movement/hit writes and request overhead. Absolute counts make lost-response retries safe, and the time boundary limits ordinary disconnect loss without pretending to provide a durable event log.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Live journal/UI progress changes immediately before its database checkpoint. A temporary checkpoint failure retains dirty state and retries; turn-in/completion waits for a successful forced flush.
  Rationale: Persistence batching must not make gameplay feedback lag. Reward delivery must never proceed from progress that has not reached the durable journal.
  Date/Author: 2026-07-22 / Codex.

- Decision: Running awards 5 XP for every 100 accepted world units after the skill is learned, preserves the sub-threshold remainder durably, and does not bank pre-learning movement.
  Rationale: Movement messages are frequent, so a substantial threshold is required. One hundred units is easy to tune through named constants, while preserving the remainder makes behavior fair across movement segments and reconnects.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Add optional parent topic IDs to flat information topics and support only a shallow, validated hierarchy in this slice.
  Rationale: Crys needs one Skills root with five focused children. Flat IDs preserve immutable copies and simple JSON while enabling root/child presentation without recursive content or a hard dialogue refactor.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Do not add monsters, respawns, recovery, hunting areas, quest abandonment, custom NPC art, or completion shortcuts. Running is the only required live completion; controlled tests prove every other event path.
  Rationale: The user will introduce environmental prerequisites gradually while expanding the zone. This plan builds the complete quest/skill foundation without inventing temporary production gameplay that will be discarded.
  Date/Author: 2026-07-22 / User.

- Decision: Use role names and procedural labeled circles for the first instructor version, with temporary placements Melee `(5,3)`, Ranged `(13,3)`, Support `(5,8)`, and Effective Combat `(13,8)`.
  Rationale: No instructor character art or personal names were specified. Explicit functional labels and distinct colors are testable, accessible placeholders consistent with Crys's current procedural presentation, and positions remain world-owned rather than immutable content.
  Date/Author: 2026-07-22 / Codex.

- Decision: Replace the current two-transaction completion path for all quests with one service-role SQL transaction that validates/completes the quest and writes the rewarded full runtime snapshot. Plan the rewarded snapshot without mutating live state, then commit the reward to current live state after the database returns canonical completion.
  Rationale: Teaching a skill introduces another durable reward and should not widen the known “completed quest but character save failed” window. PostgreSQL can call the existing full-state writer inside the completion transaction. Planning a detached snapshot keeps database I/O outside the world lock; applying the reward to current live state after success preserves intervening runtime mutations.
  Date/Author: 2026-07-22 / Codex.

## Outcomes & Retrospective

This section is intentionally empty at initial authoring. At the end of each milestone, record what became observable, test evidence, deviations from the interfaces below, remaining environmental limitations, and lessons that should shape later zone or persistence work. At final completion, compare the Running walkthrough and seven simulated combat lessons against the Purpose section and state plainly that current Stage 2 still has no live combat prerequisites.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript/Pixi client under `client/src/game-new` renders the world, gathers input, and presents HTML modals. The Go server under `server/internal` owns authoritative live state, combat, movement validation, content resolution, and quest rules. Supabase migrations under `supabase/migrations` persist characters, inventory, skills, and quests. The deployment model in `docs/architecture.md` is one Go process with one in-memory `world.State`; this plan does not add distributed coordination.

The current Stage 2 content lives primarily in `server/internal/content/registry.go`. It defines the Gateway Crystal's “First Steps Beyond Stone” quest, the Crystal quest NPC/dialogues, Crys as an information NPC, and five flat Crys topics. `server/internal/content/quest.go` defines requirement and reward shapes. `server/internal/content/dialogue.go` defines one quest per dialogue set. `server/internal/content/npc.go` gives each NPC one interaction content ID. `server/internal/interaction/service.go` selects offer, active, ready, or completed dialogue for that one quest.

Static NPC identity belongs in `content`; runtime zone/position/body belongs in `server/internal/world/state_npcs.go`. The current default placements are the Crystal `(9,6)` and Crys `(4,11)`. The server and client Stage 2 map files are byte-identical and need no change. `client/src/game-new/npcs/NPCSceneController.ts` has special visuals for the Crystal and Crys plus an obvious error fallback. This plan adds four procedural instructor visual IDs to that controller, not image files.

`server/internal/character/skills.go` represents whether a skill is learned with a pointer: nil means absent, non-nil means learned progress. `NewDefaultSkills` currently allocates all skills, while persisted character loading correctly starts from empty base stats and creates only stored skill rows. `server/internal/character/xp.go` defeats that absence model by calling `ensureProgress` before every skill award. `server/internal/character/battle_stats.go` treats a nil skill as level zero. The client `Skills` type already makes every property optional and `CharacterModal` already hides absent entries.

Items are immutable definitions in `server/internal/content/item_registry.go`; runtime inventory entries are `character.InventoryItem`. `character.AddItemDefinitionToInventory` and `AddInventoryItem` provide existing merge behavior. The full character saver serializes inventory without relying on instance IDs, and Supabase generates durable instance IDs on insert. Acceptance equipment must be inserted by the quest-acceptance SQL transaction and then mirrored into live inventory from the canonical response. A committed acceptance whose socket disappears before the live update is safe because reconnect reloads the database item and quest.

`server/internal/character/quest.go` stores accepted progress with status, accepted/completed timestamps, and ordered requirement rows. `server/internal/questflow/service.go` currently validates strict sequence and plans only an NPC interaction increment. `server/internal/world/state_quests.go` replaces canonical quest progress and applies completion XP. This plan expands `questflow` into pure event matching and transition validation while keeping live journal mutation under `world.State` or an already-held world lock.

A quest event is an authoritative fact produced by accepted server gameplay, such as “this player traveled 0.4 units,” “this matching weapon dealt positive damage,” or “this monster attack was dodged.” It is not a client message and it is not stored as an event row. The event matcher finds active requirements, increments/clamps their live counts, records fractional distance below one whole unit in runtime-only progress, and returns detached changed quest snapshots. It never accepts a quest, grants a reward, or calls Supabase.

The server's 100 ms game loop in `server/internal/transport/gameloop.go` invokes monster status effects, movement, monster attacks, and player auto-attacks. `combat.ProcessPlayerAutoAttacks` and `ProcessMonsterAttacks` already mutate players while holding the world lock and return outcomes to transport. Extend those outcome paths with changed quest snapshots produced inside the same lock, so an action cannot be counted for a quest accepted only after the action. `State.UpdatePlayerPosition` validates and applies movement under the same lock; extend its result with accepted distance, Running level-up, and changed quest snapshots by passing the immutable content registry into the authoritative update call.

The browser sends position at most every 150 ms after a minimum displacement. Only the server's accepted old-to-new Euclidean distance counts. Rejected moves, correction responses, teleport/zone-transition placement, and dead-player attempts count zero. The Running quest has a runtime fractional remainder per requirement so many sub-unit movements eventually increment its integer `currentCount`; losing less than one quest unit on a process crash is acceptable. The separate `RuntimePlayer.RunningDistanceRemainder` is durable because it affects post-learning XP fairness.

The current quest adapter in `server/internal/persistence/supabase_quests.go` calls service-role RPCs for acceptance, one-requirement `+1`, and completion. `supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql` stores accepted IDs, required counts, sequence indexes, and parent row count. Never edit that applied migration. Create a new additive migration that preserves existing quest history, adds Running remainder and innate Unarmed initialization, replaces the acceptance signature, replaces additive advancement with absolute checkpoint batches, and adds atomic completion-plus-runtime-save. The new migration must work with existing Quest 1 rows and must not require empty quest tables.

A checkpoint is a durable absolute count, not a gameplay event. A dirty requirement is one whose live count exceeds the coordinator's acknowledged database count. The coordinator lives at the server/transport orchestration boundary because it owns persistence timing and player notifications, not content matching. It keeps per-player/quest/requirement acknowledged counts, dirty timestamps, a flushing flag, and retry scheduling. The live journal remains the gameplay source while online; Supabase remains the reconnect source.

The checkpoint SQL function receives a character ID and a JSON array of quest/requirement absolute counts. It locks affected quest rows in deterministic quest/sequence order, validates accepted rows and bounds, stores `greatest(current_count, submitted_count)`, recalculates each affected parent status, and returns canonical progress for every affected quest. Submitted values above `required_count`, unknown IDs, malformed duplicates, or completed-quest mutation fail the whole transaction. Lower/equal values are harmless retry replays. The function does not trust the browser and remains service-role-only.

Immediate live progress uses a new unsolicited `quest_progress_updated` message containing a full authoritative quest summary and all requirement IDs changed by one event. It has no request ID because no browser request caused it. NPC interaction may still cause a forced durable update before `npc_interaction_started`; the same summary message keeps the client journal current. The old `quest_progressed` request-shaped message is retired after tests and clients migrate.

Quest acceptance remains a browser intent `{requestId, questId, npcId}`. The handler validates the bound player, giver, range, current journal, and the one-current-lesson rule, then compares the quest's eligible items with the live inventory and equipment and derives the still-needed item IDs. The new acceptance RPC snapshots requirements and inserts only those server-derived equipment IDs when it inserts the parent quest. It returns canonical quest progress plus `granted_items`; a replay returns the existing quest and an empty grant list. The handler atomically mirrors both into the live player under the world lock, sends `quest_accepted`, and asks open character UI to refresh.

Quest completion remains a browser intent at the giver. Before completion, transport force-flushes the complete live quest and requires the returned durable counts/status to equal live ready progress. `world.State.PlanPlayerQuestCompletion` makes a fully detached copy, applies the immutable 25 XP and `LearnSkill` only to that copy, and supplies it to `CompleteCharacterQuestWithSnapshot`. SQL validates ready counts, calls the full runtime-state write inside the same transaction, marks the quest completed, and returns canonical progress. Only after that succeeds does `CommitPlayerQuestCompletion` apply the reward idempotently to current live state and install canonical quest progress. If the first call committed but its HTTP response was lost, retry sees database `completed`, returns it without rewriting the snapshot, and the live ready-to-completed transition applies the reward once.

`save_runtime_character_state` currently deletes and rewrites skills/equipment/inventory/magic from a detached snapshot. Extract its SQL body into a private helper or call it from the new security-definer completion function so the two operations share one PostgreSQL transaction. Keep both externally callable wrappers service-role-only. Do not hold the world mutex over network I/O. The snapshot is explicitly a capture-point save; gameplay mutations after capture remain live and are saved by later normal persistence.

`server/internal/transport/websocket.go` removes a player on unexpected disconnect without persistence. Before clearing `PersistenceAuthorized` or removing the player, call the checkpoint coordinator with a short bounded context (five seconds) to flush dirty quest counts. A failure is logged and the maximum dirty-age/threshold policy remains the normal durability guarantee; this plan does not claim to save every other runtime field on unexpected disconnect.

On the client, `QuestController` owns the private journal and request correlation. Add immediate update handling and acceptance grants without giving it gameplay-rule authority. `GameClient` forwards the new messages, applies the narrow learned-skill completion projection to the local player without regressing newer progress, refreshes open character/magic summaries, and uses existing progression presentation. `NPCController` already handles multiple semantic choices. `InformationDialogueModal` gains root/child state and Back navigation while retaining one local payload and no follow-up network requests.

The current Stage 2 map has no monsters. Do not add any. Server/unit/WebSocket tests may construct monsters in `rookguard_zone2` and drive deterministic outcomes directly. The manual acceptance criterion uses a fresh character and chooses Running before Shield so the Essencial instructor is not locked by an unavailable lesson. This limitation must be stated in `docs/development.md` until environmental content arrives.

The working tree may gain unrelated user changes while this plan is implemented. Inspect and preserve them. Never reset, discard, or recreate unrelated files wholesale.

## Plan of Work

### Milestone 1: Make learning explicit and model concurrent gameplay requirements

This milestone establishes domain rules without changing live content presentation or database behavior. At its end, nil means unlearned everywhere, Unarmed Combat is the only innate in-memory default, quest definitions can describe the new requirements/rewards, and pure tests prove every authoritative event match and gated return. Existing Quest 1 remains valid.

Add `server/internal/content/skill.go` with a canonical `SkillID` string type and constants for `running`, `dodging`, `blocking`, `unarmed_combat`, `axe_fighting`, `sword_fighting`, `club_fighting`, `distance_fighting`, `shield`, and `magic`. Provide `Valid`, a stable ordered `AllSkillIDs`, and mapping between the existing `WeaponSkillType` values and their skill IDs. Keep IDs equal to current database `skill_id` strings. `content` owns the identifiers because `character` already imports `content`; putting them in `character` would create a package cycle when quest rewards reference them.

Refactor `server/internal/character/skills.go` and `xp.go`. `NewDefaultSkills` must return only level-1 Unarmed Combat, or be renamed `NewInnateSkills` with all callers migrated and the old ambiguous constructor removed. Add `SkillProgress(skills, skillID)`, `HasLearnedSkill`, and `LearnSkill`. `LearnSkill` validates the ID, allocates level 1/0 XP/50-to-next only when nil, and reports whether learning occurred. It never resets existing progress. Remove `ensureProgress`. Every award function returns without mutation when its target pointer is nil. Preserve existing XP amounts and Magic specialization-point behavior for already learned Magic. Add tests for every skill ID, idempotent learning, invalid IDs, unlearned no-op awards, learned level-ups, existing row preservation, and Unarmed-only defaults.

Extend `server/internal/content/quest.go`. Add requirement types `weapon_hits`, `monster_kills`, `distance_traveled`, `incoming_hits`, `successful_blocks`, and `successful_dodges` alongside the two existing NPC types. Add `RequiredSkillID SkillID` to a requirement; require it only for weapon hit/kill and reject it elsewhere. Define completion rewards as character `Experience` plus one optional `LearnedSkillID`. Define acceptance rewards as ordered item IDs. Deep-copy every new slice and validate IDs, nonnegative XP, valid learned skills, valid item definitions, relevant weapon/skill compatibility, nonempty requirements, and exactly one final `return_to_quest_giver` for every instructor quest. Quest 1 retains no learned skill or acceptance item and its existing two requirements.

Replace the strict-sequence logic in `server/internal/questflow/service.go` with pure event matching. Define a small `EventType` and `Event` carrying only fields needed for validation: event type, weapon skill ID, integer count or floating distance. Define an application result with changed requirement IDs and detached next progress. Gameplay events may update every matching incomplete non-return requirement in the one active quest. Clamp at required count. A return event matches only the giver's final return and only after all other requirements are complete. `ready_to_turn_in` occurs only when every count is complete. `ValidateProgressSnapshot` accepts concurrent earlier counts but rejects a nonzero return while another requirement is incomplete. Replace exact `+1` transition validation with monotonic multi-requirement validation that allows jumps and completion clamps while rejecting decreases, unrelated metadata changes, status regression, or reward-driven completion.

Distance events accumulate fractional values without changing public integer counts until a full unit is reached. Add a runtime-only `PartialCount float64` (excluded from protocol/database serialization) to `QuestRequirementProgress`, or an equivalently scoped per-requirement accumulator owned alongside live progress. Require `0 <= PartialCount < 1`, clear it when the requirement completes, and omit it from accepted-definition equality. Copies must preserve it in memory but persistence adapters initialize it to zero.

Add table-driven `questflow` tests covering each event, wrong weapon, zero-damage omission at the combat producer boundary, one killing attack advancing hit and kill, concurrent counts in either order, distance fractions, clamp/replay, return gating, two active quests from different givers, one active lesson per giver as a separate acceptance rule, completed quest no-ops, and unchanged Quest 1 NPC behavior.

Run from `server/`:

    go test ./internal/character ./internal/content ./internal/questflow

Acceptance: tests prove that an unlearned skill stays absent after its ordinary XP action, learning creates exactly level 1 once, weapon objectives progress concurrently, and return cannot progress early. No migration or client change is required yet.

### Milestone 2: Add instructor content, grouped quest dialogue, placements, visuals, and Crys hierarchy

This milestone makes all four instructors and eight lesson definitions resolvable and visible from immutable content. It also makes multi-quest NPC interaction a generic server capability and adds the hierarchical information contract. At its end, server/content/world/interaction tests can open every instructor state, and the client renders all NPC bodies and Crys hierarchy using fixture payloads, even before durable acceptance changes land.

Refactor dialogue grouping in `server/internal/content/dialogue.go`. A `QuestDialogueSetDefinition` should link one quest to its active and ready dialogue IDs. Add `QuestDialogueGroupDefinition` with group ID, quest giver ID, ordered set IDs, a group offer dialogue ID, and an all-completed dialogue ID. Every quest-dialogue NPC's `InteractionContentID` names one group. The group must contain exactly every quest for that giver once. The offer dialogue must contain exactly one `accept_quest` action for every grouped quest, on non-final pages; no other quest actions are allowed there. Each ready dialogue must contain exactly one completion action for its quest. Active dialogues contain no action. The group-completed dialogue contains no quest action.

Preserve the Gateway Crystal's external content/dialogue IDs and exact visible behavior by wrapping its one existing quest in a one-entry group. In `interaction.Service.resolveQuestDialogue`, reject malformed journals with more than one active/ready quest for the group. If one exists, resolve its active or ready set. If none exists and any grouped quest has never been accepted, resolve the group offer and defensively filter accept choices for already accepted/completed quests. If every group quest is completed, resolve the all-completed dialogue. Join all incomplete gameplay requirement texts for the active placeholder instead of selecting only the first; when only return remains, show it alone.

In authenticated world-entry validation and the acceptance handler, find every journal quest whose immutable definition has the same giver and reject a malformed journal containing more than one `active`/`ready_to_turn_in` quest for that giver. After existing identity/giver/range checks and before persistence, reject a different current quest with reason `instructor_busy`. Retrying the same accepted quest remains idempotent; completed lessons do not block a different unaccepted lesson. The client maps `instructor_busy` to “Finish your current lesson with this instructor first.”

Create the four NPC definitions with body radius `0.35`, interaction distance `1.0`, functional Name and VisualID values, type `quest_dialogue`, and group IDs:

    rookguard_melee_weapons_instructor       / Melee Weapons Instructor
    rookguard_ranged_weapons_instructor      / Ranged Weapons Instructor
    rookguard_support_skills_instructor      / Essencial Skills Instructor
    rookguard_effective_combat_instructor    / Effective Combat Instructor

Add placements in `server/internal/world/state_npcs.go`:

    Melee Weapons Instructor      rookguard_zone2 (5,3)
    Ranged Weapons Instructor     rookguard_zone2 (13,3)
    Essencial Skills Instructor   rookguard_zone2 (5,8)
    Effective Combat Instructor   rookguard_zone2 (13,8)

Retain the Crystal and Crys placements. Startup validation already checks walkability and overlap; expand its tests to six exact Stage 2 NPCs, deterministic ordering, reachability, and no map edit. Render instructors in `NPCSceneController` as labeled procedural circles with distinct stable palettes: bronze/red for Melee, green for Ranged, blue for Support, and violet for Effective Combat. Factor shared circle/label construction so Crys and instructors do not duplicate Pixi boilerplate. Unknown visuals keep the conspicuous fallback.

Add the eight quest definitions with exact IDs, giver, ordered requirements, acceptance items, and rewards listed in `Artifacts and Notes`. Use 25 XP for each completion. Generate repeated active/ready dialogue definitions through content construction helpers only if the resulting immutable definitions are still explicit, validated, and covered by exact-content tests. Offer dialogue must tell the player that only one lesson from that instructor may be active, show one choice per remaining lesson, and explain that required basic equipment is provided on acceptance. Its post-choice page tells the player to inspect/equip the granted item and review objectives in Menu → Quests. Active dialogue lists all unfinished objectives. Ready dialogue offers completion and names the learned skill plus 25 XP. Group-completed dialogue recognizes completion of every lesson.

Extend `InformationDialogueTopicDefinition` with optional `ParentTopicID`. Registry validation requires a parent to exist in the same definition, forbids self-parenting/cycles, preserves deterministic declared order, and limits depth to one child level for this plan. Update defensive-copy tests. Rewrite Crys's Skills content to the exact hierarchy in `Artifacts and Notes`; do not introduce Magic. The other four root topics remain.

Update protocol/shared information types with optional `parentTopicId`. Update `InformationDialogueModal` to show only root buttons initially. Selecting a root with children shows its text plus child buttons; selecting a child shows its text and a visible Back-to-Skills action. Closing/reopening resets to the first root. Preserve keyboard focus, ARIA labels, responsive two-column behavior, modal mutual exclusion, and no network call on navigation. Add focused pure helpers/tests for hierarchy validation/presentation if this avoids a DOM harness; manual layout remains Milestone 6.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./internal/content ./internal/world ./internal/interaction ./internal/protocol

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Acceptance: default content contains exactly nine total quests (Quest 1 plus eight lessons), six Stage 2 NPCs, four instructor groups, exact reward/equipment mappings, a one-entry Crystal group, and validated Crys parents. Interaction tests prove mixed completed/unaccepted choices, one active resolution, ready resolution, all-completed resolution, and busy rejection. The live map bytes remain unchanged.

### Milestone 3: Add durable acceptance grants, absolute checkpoints, Running remainder, and atomic completion

This milestone changes durable contracts. At its end, local PostgreSQL tests prove that item grants happen once with acceptance, frequent requirement progress can jump safely to absolute counts, Running remainder participates in full saves, and quest completion plus its rewarded character snapshot either both commit or both roll back. Do not apply a remote migration on the user's behalf.

Create `supabase/migrations/20260722130000_instructor_skill_quests_and_batched_progress.sql` and a corresponding transactional pgTAP file `supabase/tests/20260722130000_instructor_skill_quests_and_batched_progress_test.sql`. Never edit earlier migrations. The migration is additive and must accept existing Quest 1 data.

Add `characters.running_distance_remainder double precision not null default 0` with finite/nonnegative validation. Backfill every existing character missing `unarmed_combat` with level 1 and zero XP using `on conflict do nothing`. Add a `security definer`, fixed-`search_path` `after insert` trigger/function that inserts the same innate row for future characters even though the browser has no direct skill-table write privilege. Revoke direct function access as appropriate; ordinary character creation continues through the existing RLS-protected character insert.

Replace `accept_character_quest(uuid,text,jsonb)` with a service-role-only signature that also receives ordered item IDs the server found missing from live inventory/equipment. Keep all current accepted-definition validation. Only when the parent quest is newly inserted, insert one inventory row of quantity 1 per supplied item and return those rows as `granted_items` beside canonical quest progress. A duplicate acceptance validates the stored requirement definition, returns the existing quest, and returns `[]` grants. Reject malformed, duplicate, or blank item IDs, but remember that trusted item catalog and eligibility validation belongs in Go because PostgreSQL does not own the Go registry.

Replace the one-at-a-time `advance_character_quest_requirement` RPC with `checkpoint_character_quest_progress(p_character_id uuid, p_checkpoints jsonb)`. Each checkpoint contains `quest_id`, `requirement_id`, and absolute `current_count`. In one transaction, reject duplicate checkpoint keys, missing/blank IDs, negative or above-required counts, missing rows, parent/row-count corruption, and mutation of completed quests. Lock affected parents and requirements in stable lexical/sequence order. Set each count to `greatest(stored, submitted)`. Recalculate `active` versus `ready_to_turn_in` from all stored counts. Return a deterministic JSON array of canonical affected quest snapshots. Equal/lower replay is success without regression. Drop/revoke the old function only after the new adapter and tests are ready in the same application release.

Refactor the SQL body of `save_runtime_character_state` into a private helper or otherwise make it safely callable inside another security-definer function. Add `p_running_distance_remainder` to the saved character projection and validate all snapshot inputs as the current saver does. Create service-role-only `complete_character_quest_with_snapshot`, taking quest ID plus the same complete runtime projection. It locks and validates the accepted quest and all requirement rows. If already completed, return canonical quest progress without rewriting character state. If ready, call the full-state writer and update `status='completed', completed_at=now()` in the same transaction, then return canonical progress. Any invalid skill row, inventory row, state snapshot, or quest transition rolls back both character and quest changes.

Do not allow `authenticated`, `anon`, or `public` to execute any quest checkpoint, acceptance-grant, full runtime save, or combined completion function. Retain authenticated/RLS reads. Add privilege assertions to pgTAP.

Refactor `server/internal/persistence/supabase_characters.go` to extract a reusable `buildSaveRuntimeCharacterStatePayload`, load/save `running_distance_remainder`, validate finite/nonnegative values, and pass the new argument. Refactor `supabase_quests.go` to decode granted items, call the new acceptance signature, call checkpoint batches, and call combined completion using the reusable full snapshot payload. Use deterministic request order. Update `transport.CharacterQuestStore` to the stable interfaces in `Interfaces and Dependencies` and remove the obsolete single-increment method after callers migrate.

Database and adapter tests must prove: the migration contains no delete/update of existing quest rows and post-migration Quest 1-compatible fixtures still load/progress; existing/future characters receive Unarmed exactly once; first acceptance creates exact requirements and only the server-requested missing item rows; acceptance replay grants nothing; malformed acceptance rolls back; checkpoint `0→5→5→3→20` stores `5`, `5`, `5`, then `20`; one batch can change hit and kill; out-of-range/unknown/completed updates roll back; ready derives only when every count including return is complete; Running remainder round-trips; first combined completion persists XP and learned-skill row with completion; injected invalid snapshot rolls back completion; and completed replay does not rewrite or duplicate rewards. A normal full-chain pgTAP run cannot recreate a pre-migration database mid-run, so do not falsely claim it proves an in-place historical upgrade; use migration source inspection plus compatible post-migration fixtures unless a separate local before/after harness is deliberately added.

Run locally from the repository root, using the database-only Supabase service documented by the previous plan:

    supabase db start
    supabase db reset
    supabase test db supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql
    supabase test db supabase/tests/20260722130000_instructor_skill_quests_and_batched_progress_test.sql
    supabase stop

Also run:

    cd server
    go test ./internal/persistence ./internal/transport

Acceptance: the full migration chain and both SQL suites pass from a clean local database. A negative completion test demonstrates atomic rollback, not merely successful happy-path writes. No linked/remote project is changed by Codex; remote application remains an explicit user-owned checkpoint after review.

### Milestone 4: Connect authoritative gameplay events and the coalescing checkpoint coordinator

This milestone makes movement/combat drive quests and makes batching observable. At its end, live counters update on every authoritative action, database calls occur only at defined boundaries, Running learns/earns XP correctly, and return/completion cannot outrun durable progress.

Add runtime support for applying quest events under the same lock as the authoritative action. Extend player-attack processing so a positive-damage attack records the equipped weapon skill ID, a killing blow also records the matching kill, and changed quest snapshots are returned in `PlayerAttackOutcome`. Extend monster attacks so a dodge records only a dodge event, a block only a block event, and a connected branch records a Shield incoming-hit event even when calculated damage is zero. Preserve existing skill-XP award locations, but the refactored award functions now no-op for unlearned skills. Controlled combat tests must inject deterministic defensive outcomes rather than depend on random rolls.

Extend `State.UpdatePlayerPosition` (and its result) with the immutable registry needed to apply distance events after all validation and before releasing the world lock. Compute distance from the stored accepted position to the accepted new position. Count zero for rejected moves, corrections, zone transitions, and dead players. Apply that distance to every matching active Running quest. If Running is learned, add it to `RunningDistanceRemainder`; for each complete 100-unit interval subtract 100 and award 5 Running XP, supporting multiple intervals in one accepted move. If Running is absent, keep its remainder at zero. Return whether Running leveled and all changed quest snapshots. Update both server and client constants/tests together if later tuning changes 100 or 5.

Add a server-owned checkpoint coordinator, preferably `server/internal/transport/quest_checkpoints.go` plus focused tests. Initialize acknowledged high-water marks from a player's loaded/accepted journal. `Observe` receives detached changed progress, sends immediate `quest_progress_updated` to the bound player, marks counts dirty, and non-blockingly schedules a flush when a discrete count is at least 5 beyond acknowledgement, distance is at least 25 beyond acknowledgement, or a requirement just completed. A one-second worker tick flushes any dirty key whose oldest dirty time reaches 60 seconds. Only one batch per player may be in flight. New events during a flush remain dirty. On success, advance acknowledgement only to returned canonical counts and leave any newer live gap dirty. On failure, retain dirty state, log, and retry with bounded backoff.

The coordinator must know the requirement type from immutable content so persistence thresholds are not stored in quest definitions or database rows. NPC talk/return events are rare and always use synchronous forced flush. Batch every dirty requirement for one player into one RPC even if several quests/instructors changed. Deterministic ordering prevents flaky payloads and database lock order.

Revise `handleInteractNPC`. Validate interaction, apply the NPC event to live journal, then force-flush every changed quest before resolving dialogue. A return event does nothing until earlier objectives are complete. On flush failure, return `npc_interaction_failed` with `persistence_failed`, keep dirty live progress, and allow retry. On success, send `quest_progress_updated`, refresh the player copy, and resolve the correct active/ready instructor dialogue. Quest 1's Crys and Crystal interactions retain their behavior through this generic path.

Revise `handleAcceptQuest` to use the group busy rule, derive missing eligible items from a detached live inventory/equipment snapshot, call atomic acceptance with only those IDs, and apply canonical quest plus returned granted items to live state under one lock. Revalidate that every returned item was eligible, then add trusted item definitions/names to runtime inventory. Do not auto-equip. A committed response followed by lost acknowledgement remains safe; a retry returns canonical progress and no grant.

Replace completion orchestration. First force-flush the quest and require persisted/live equality and ready status. Call `State.PlanPlayerQuestCompletion` to create a fully detached rewarded snapshot without changing live state. Call `CompleteCharacterQuestWithSnapshot`. Validate the returned transition. Then call `State.CommitPlayerQuestCompletion`, which on a live ready quest awards 25 XP, calls `LearnSkill`, installs canonical completion, and returns a fresh narrow character progression plus learned skill. A live completed replay returns current data without reapplying. If the database reports completed after an earlier unknown response while live remains ready, commit applies once. Remove the old quest-then-`CharacterSaver` completion sequence and obsolete pending-character-save marker.

Wire changed quest snapshots from game-loop combat outcomes and movement handlers into the coordinator and send skill-level notifications as before. Add a distinct “Skill learned: Running” status/floating notification on completion rather than mislabeling it as a level-up.

Force `FlushQuest` before completion, `FlushPlayer` before `save_and_leave_world` removes/saves the player, and a best-effort five-second `FlushPlayer` before unexpected disconnect clears persistence binding/removes the player. Stop/clear coordinator state after removal. The background worker exits with its context. Do not add a general character autosave or hold `Client.WriteMu`/world locks during Supabase I/O.

Focused fake-store tests must prove exact call counts: 24 travel units produce no checkpoint, 25 produces one, 200 produces at most eight threshold batches plus the forced return boundary, four connected hits produce none, five produce one, 20 hits produce four, and one hit+kill flush can contain both requirements. Also prove 60-second age flush, in-flight coalescing, failed retry, lower high-water replay, newer-live-state preservation, forced-flush error blocking return/completion, clean logout flush ordering, disconnect flush before authorization removal, and no calls for unrelated gameplay.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./internal/character ./internal/questflow ./internal/world ./internal/combat ./internal/transport
    go test -race ./internal/world ./internal/combat ./internal/transport

Acceptance: tests prove immediate live progress with fewer persistence calls, exact Running threshold/remainder behavior, all seven simulated combat quest paths, Shield connected-hit semantics, and atomic completion planning/commit under concurrent game-loop mutation.

### Milestone 5: Project equipment, progress, and learned skills to the client

This milestone completes the browser contract. At its end, instructor choices behave like ordinary quest actions, live journal progress appears immediately, accepted equipment becomes visible without reconnecting, a newly learned Running skill updates local movement prediction, and Crys hierarchy is usable on desktop/mobile.

Extend `server/internal/protocol/quest_messages.go` and `client/src/shared/types.ts`. Quest summaries include acceptance item definitions/IDs and completion `learnedSkillId`. `quest_accepted` includes the items granted by this invocation. Add unsolicited `quest_progress_updated` with the full quest and changed requirement IDs. `quest_completed` includes the existing narrow character progression plus an optional `learnedSkill` containing canonical skill ID and progress. Retire `quest_progressed` after all senders/tests migrate. Empty arrays serialize as `[]`, not null.

Update `QuestController` to apply unsolicited updates monotonically/idempotently, preserve request correlation for accept/complete, retain authoritative failure reasons long enough to invoke a presentation callback, and trigger journal refresh callbacks. Acceptance applies canonical quest even when no item was newly granted. `GameClient` responds to granted items and completion by refreshing an open Character panel and sending an explicit user status such as “Received Training Sword” or, only when the completion transition actually created the skill, “Learned Running.” Do not synthesize inventory client-side as gameplay authority; the open panel refetches the authenticated server summary, while runtime inventory is already authoritative on the Go server.

Add a pure learned-skill merge helper. It maps the canonical `SkillID` to the existing optional camelCase property, inserts incoming level-1 progress only when absent, and never overwrites a client skill with higher level/XP. Apply it before the existing progression merge so Running's local movement calculation immediately uses level 1. Refresh Character/Magic panel summaries after completion, but never use an HTTP summary to replace scene/HUD state.

`NPCController` needs no instructor-specific prose. It renders every filtered offer choice and dispatches existing `accept_quest`/`complete_quest` actions. Use the QuestController failure callback to map `instructor_busy` and persistence errors to focused messages while keeping the pure operation-state correlation contract. After a successful acceptance/completion, allow the current server-authored post-action page to finish; the next interaction resolves from the updated journal.

Finish the `InformationDialogueModal` hierarchy begun in Milestone 2. Root selection, Skills child selection, Back, Close, focus restoration, modal replacement, and reopen reset must be deterministic. Child labels are local navigation, not dialogue actions. Add or extend CSS only as necessary for a compact child list and mobile stacking; do not redesign unrelated modals.

Extend `NPCSceneController` procedural rendering tests or manual inspection fixtures to verify all four labels/colors and fallback visibility. Keep body/tap/interaction radii distinct.

Add Vitest cases for immediate quest upsert, duplicate/lower update handling, learned-skill merge, Running movement speed after learning, acceptance/complete late responses, group choice dispatch, and pure information hierarchy selection. Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

Acceptance: the client compiles with exhaustive message types; a fixture completion adds Running once without regressing newer data; Crys root/child navigation works without requests; and instructor offers require no role-specific branching in `NPCController` or `GameClient`.

### Milestone 6: Verify the full foundation and the live Running slice

Run every command and manual scenario below. Update `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` with timestamps and concise evidence. Do not mark the plan complete merely because compilation passes. The live acceptance target is Running; combat lesson acceptance/equipment is live, while completion is test-only until monsters arrive.

Update `docs/architecture.md` to describe explicit skill learning, quest event versus checkpoint, absolute coalesced persistence, the atomic completion transaction, Running remainder, and the bounded process-crash loss window. Update `docs/development.md` with the new migration, service-role restrictions, local SQL tests, fresh-character Running walkthrough, the one-lesson rule, and the current no-monster limitation. Update `supabase/README.md` only if the local database test commands need clarification.

Use `rg` source assertions to prove no browser command can submit requirement counts, distance, weapon IDs, learned skills, experience rewards, or granted item IDs; these are server-derived/content-derived only. Prove `ensureProgress` is gone, instructor prose exists only in server content/tests, and no Stage 2 monster/respawn implementation slipped into scope.

Acceptance is the complete `Validation and Acceptance` section below, including local SQL, all Go/client gates, a successful fresh Running flow, Crys hierarchy, equipment acceptance/retry, busy instructor behavior, save/reconnect persistence, and explicit observation that combat quests cannot currently complete naturally.

### Work explicitly deferred to future ExecPlans

Do not implement Stage 2 monsters, spawn catalogs, respawning, player death/recovery, hunting-area maps, quest abandonment, quest availability gates, temporary combat shortcuts, NPC sprite art, personal instructor lore/names, item trading, Magic acquisition, generalized autosave, a durable gameplay event log, multi-process checkpoint coordination, or distributed quest locks. Do not retune the approved counts/chances by adding hidden quest-only combat modifiers. Later zone work can add environmental prerequisites without changing these quest IDs or skill reward semantics.

## Concrete Steps

All commands start from the repository root unless a command explicitly changes directory.

Before editing:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short
    git diff --check
    gofmt -w only files intentionally edited after reviewing their diffs

Do not create a new branch unless the user asks. Preserve unrelated working-tree changes. Implement milestone by milestone, run the focused commands embedded above, and update this document at every stopping point.

After Milestones 1–2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./internal/character ./internal/content ./internal/questflow ./internal/world ./internal/interaction ./internal/protocol

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

After authoring the migration, inspect it before any database command:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    sed -n '1,420p' supabase/migrations/20260722130000_instructor_skill_quests_and_batched_progress.sql
    sed -n '1,420p' supabase/tests/20260722130000_instructor_skill_quests_and_batched_progress_test.sql
    rg -n "grant execute|revoke all|security definer|service_role|authenticated|anon" supabase/migrations/20260722130000_instructor_skill_quests_and_batched_progress.sql

Run the database-only local environment. `supabase db reset` is destructive only to the disposable local Supabase database; verify the CLI is not linked to a remote operation and never run a remote reset:

    supabase db start
    supabase db reset
    supabase test db supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql
    supabase test db supabase/tests/20260722130000_instructor_skill_quests_and_batched_progress_test.sql
    supabase stop

Expected evidence resembles:

    Files=1, Tests=<new suite count>
    Result: PASS

If `supabase db start` is unavailable, record that exact limitation and continue non-database gates; do not pretend source inspection replaces the SQL acceptance gate. Do not apply the remote migration without the user's separate explicit action/approval.

Run complete Go validation:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w <only the changed Go files>
    go vet ./...
    go test ./...
    go test -race ./internal/questflow ./internal/world ./internal/combat ./internal/transport

Expected package tests finish with `ok`; packages without tests may report `[no test files]`. Race tests must report no race.

Run complete client validation:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

The build may retain the pre-existing chunk-size warning, but must finish successfully.

Verify maps and source boundaries:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    rg -n "ensureProgress" server client
    rg -n "rookguard_.*_instructor|Axe Fighting Initiation|Running Initiation" client/src/game-new --glob '!**/*.test.ts'
    rg -n "CreateMonsterInZone\(.*rookguard_zone2|Initialize.*RookGuard.*Monster|respawn" server/internal server/cmd
    git diff --check
    git status --short

The `ensureProgress` and client instructor-prose searches should print nothing. Instructor IDs in shared protocol test fixtures are acceptable only when necessary; production client orchestration must remain content-neutral. The monster search should show no new Stage 2 production spawn/respawn path.

For the authenticated manual walkthrough, the user owns migration application and environment secrets. Start the server from `server/` and client from `client/` as documented in `docs/development.md`:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Use a fresh character or one whose Essencial instructor has no accepted lesson. Complete Stage 1 and Quest 1 to reach Stage 2 as normal. Walk to Essencial Skills Instructor at `(5,8)`. Confirm its offer lists Running and Shield. Accept Running first. Confirm no equipment grant is shown, Running remains absent from learned skills, and the journal shows Travel `0/200` plus Return `0/1`.

Walk repeated valid paths within the chamber. Confirm progress updates immediately, rejected/corrected movement does not count, and database/network observation shows checkpoint writes in larger jumps rather than one write per position message. At 200, confirm Travel is complete but the quest remains active until returning. Speak with the instructor; confirm Return becomes `1/1` and ready dialogue appears. Complete it; confirm 25 character XP, Running level 1 at `0/50`, Quest History, and no duplicate reward on reinteraction/retry.

Then walk 99 accepted units and confirm Running stays `0/50`; cross 100 and confirm it becomes `5/50`; travel an additional 125 and confirm a second award with approximately 25 units retained. Use save-and-leave, reconnect, and finish the remainder to prove it survived. Exact manual path segments need not be integral; server distance is cumulative.

Speak with Crys. Select Skills, open every child, use Back, close/reopen, and confirm the selection resets. Verify Unarmed is described as innate, practice-before-learning gives no XP, all four instructors and their skills are listed, Shield is described as passive connected-hit mitigation, and Magic is not introduced.

On a separate disposable/fresh character or after completing Running, accept one weapon lesson. Confirm the exact basic item is granted once and can be equipped. Retry/reinteract and confirm no duplicate. Confirm another quest from that same instructor is unavailable/busy, while a lesson from a different instructor can be accepted. Confirm the combat quest remains active because Stage 2 has no monsters; do not add or invoke a completion shortcut.

After manual checks, record exact commands, relevant counts, database suite totals, visible results, and any deviations in this plan. Stop local processes/services cleanly.

## Validation and Acceptance

The implementation is accepted only when all of the following behaviors are demonstrated.

Content construction must fail for invalid skill IDs, wrong requirement qualifiers, missing item IDs, duplicate quests, mismatched giver groups, group offers missing or duplicating an accept action, invalid information parents/cycles/depth, or an instructor quest without a final return. Default construction must yield Quest 1 unchanged plus exactly eight lesson quests and exactly six Stage 2 NPCs at the positions above.

Skill tests must prove only Unarmed is innate; absent Axe/Sword/Club/Distance/Running/Shield/Blocking/Dodging/Magic never appear from XP awards; `LearnSkill` creates each exactly once; existing higher progress is never reset; and already learned skills keep current XP behavior. Shield remains a passive defense multiplier without an equipment check.

Quest-flow tests must prove all approved counts and qualifiers, simultaneous weapon hit/kill progress, wrong-weapon no-op, connected zero-damage Shield progress, exclusive dodge/block outcomes, fractional distance accumulation, early-return rejection, concurrent objectives, completed no-ops, and separate-giver concurrency.

Persistence tests must prove acceptance equipment exactly once, absolute checkpoint idempotence and monotonicity, multi-requirement batches, rollback on any malformed row, deterministic responses, status derivation, Running remainder round-trip, innate trigger/backfill, service-role-only privileges, and atomic completion plus full rewarded snapshot. The failure test must query both quest and character tables after an injected invalid completion input and show neither changed.

Coordinator tests must assert persistence call counts rather than merely final counts. Fast movement and incoming hits must coalesce. A 60-second dirty-age flush and forced return/logout/disconnect flush must work. Failed/in-flight batches must not lose newer live counts, duplicate, or regress. No database request occurs for unrelated actions or completed quests.

Transport/WebSocket tests must prove authenticated binding, giver/range checks, instructor busy behavior, granted-item projection, immediate unsolicited progress privacy, persistence-before-ready/completion, forced-flush failure, lost acceptance acknowledgement, lost completion response, replay idempotence, and no cross-player journal/item leakage. Browser-supplied fake count/skill/item fields are ignored or rejected because the inbound protocol does not define them.

Client tests must prove journal upserts for immediate events, accept/complete timeout/late-response behavior, learned-skill monotonic merge, Running speed update, granted-item refresh, instructor choice dispatch without hard-coded roles, hierarchical Crys navigation, modal focus/lifecycle, and exhaustive message handling.

The manual Running scenario must pass on desktop and a narrow/mobile viewport. The UI must visibly show six non-overlapping NPCs, readable labels/fallback-free visuals, one-current-lesson messaging, immediate `0..200` progress, return gating, Running learned at completion, post-learning 100-unit XP, retained remainder across save/reconnect, Crys's hierarchy, and no Magic tutorial text.

The seven combat lessons are accepted as technically implemented when deterministic Go, persistence, and WebSocket integration tests drive their real server event paths and pass. The current live map is expected not to complete them. Documentation must make this environmental boundary explicit rather than calling the entire zone content finished.

All final commands in `Concrete Steps` must pass, the Stage 2 map copies must remain byte-identical, `git diff --check` must be clean, and the final diff must contain no unrelated changes.

## Idempotence and Recovery

Content/Go/client changes are ordinary source edits and can be reapplied or reverted by file-scoped patches. Do not use destructive Git recovery. Inspect the current diff before touching a file that already has user changes.

The migration is additive and timestamped; never edit it after remote application. Locally, `supabase db reset` safely recreates only the disposable local schema. On a remote migration failure, keep the matching application deployment stopped, inspect the exact partial state, and write a reviewed forward corrective migration. Do not blindly rerun statements or delete character data. The migration deliberately preserves existing quests and learned skills.

Acceptance is idempotent because the character/quest primary key determines whether the quest was newly inserted, and equipment rows are inserted only in that branch. An already accepted quest returns no grants. The server mirrors only returned grants. A committed-but-unacknowledged acceptance is recovered by reconnect or retry.

Checkpoints are idempotent because they submit absolute counts and SQL stores `greatest(stored, submitted)`. A timed-out request may be resent exactly. Never change this to unkeyed additive deltas. The coordinator clears only the portion proven canonical by the response; counts observed while a request is in flight remain dirty.

Completion is idempotent at three layers: SQL does not rewrite a completed quest/snapshot, `CommitPlayerQuestCompletion` applies rewards only from live ready to canonical completed, and `LearnSkill` never resets existing progress. A committed-but-lost response can be retried; canonical completed state causes one live reward application if needed and no second database save.

A normal checkpoint failure keeps live progress and retries. A return/completion forced-flush failure blocks the durable transition and shows an error; the player can interact again. Clean logout fails rather than discard dirty progress if its forced flush fails. Unexpected disconnect gets a bounded best-effort flush but may lose the documented unflushed window. A process crash may also lose the running quest's sub-unit fraction and all dirty counts since the last checkpoint, but cannot duplicate persisted counts on restart.

Running skill remainder is part of the full runtime character snapshot. Normal save-and-leave and atomic quest completion preserve it. Unexpected disconnect character autosave remains outside scope; do not overstate that guarantee.

If implementation stops after a milestone, leave the repository compiling/tests passing for that milestone, record partial work precisely in `Progress`, and describe any temporary compatibility adapter. Do not leave an application revision that calls an unapplied RPC without calling out the migration/application lockstep in `Outcomes & Retrospective` and deployment docs.

## Artifacts and Notes

The canonical instructor/quest catalog is:

- Melee Weapons Instructor (`rookguard_melee_weapons_instructor`) at `(5,3)` owns group `rookguard_melee_weapons_instructor_dialogues`.
  Axe quest `rookguard_axe_fighting_initiation` is titled “Axe Fighting Initiation.” Its description is “Land 20 damaging hits and defeat 5 monsters with an axe, then return to the Melee Weapons Instructor.” Requirements are `land_20_axe_hits` (`weapon_hits`, Axe Fighting, 20), `defeat_5_monsters_with_axe` (`monster_kills`, Axe Fighting, 5), and `return_to_melee_weapons_instructor` (return, 1). Acceptance provides `training_axe` if the player does not already own/equip it; completion grants 25 XP and Axe Fighting.
  Sword quest `rookguard_sword_fighting_initiation` uses the same wording/counts with `land_20_sword_hits`, `defeat_5_monsters_with_sword`, `return_to_melee_weapons_instructor`, `training_sword` if missing, and Sword Fighting.
  Club quest `rookguard_club_fighting_initiation` uses `land_20_club_hits`, `defeat_5_monsters_with_club`, `return_to_melee_weapons_instructor`, `training_club` if missing, and Club Fighting.

- Ranged Weapons Instructor (`rookguard_ranged_weapons_instructor`) at `(13,3)` owns group `rookguard_ranged_weapons_instructor_dialogues`.
  Quest `rookguard_distance_fighting_initiation` is titled “Distance Fighting Initiation.” Its description is “Land 20 damaging hits and defeat 5 monsters with a distance weapon, then return to the Ranged Weapons Instructor.” Requirements are `land_20_distance_hits`, `defeat_5_monsters_with_distance_weapon`, and `return_to_ranged_weapons_instructor`. Acceptance provides `training_spear` if missing; completion grants 25 XP and Distance Fighting.

- Essencial Skills Instructor (`rookguard_support_skills_instructor`) at `(5,8)` owns group `rookguard_support_skills_instructor_dialogues`.
  Quest `rookguard_running_initiation` is titled “Running Initiation.” Its description is “Travel 200 world units through valid movement, then return to the Essencial Skills Instructor.” Requirements are `travel_200_world_units` (`distance_traveled`, 200) and `return_to_support_skills_instructor` (return, 1). It grants no acceptance item; completion grants 25 XP and Running.
  Quest `rookguard_shield_initiation` is titled “Shield Initiation.” Its description is “Receive 30 connected enemy attacks, using your equipment and positioning to reduce their impact, then return to the Essencial Skills Instructor.” Requirements are `receive_30_connected_attacks` (`incoming_hits`, 30) and the same return ID scoped uniquely as `return_to_support_skills_instructor_after_shield`. It grants no acceptance item; completion grants 25 XP and Shield.

- Effective Combat Instructor (`rookguard_effective_combat_instructor`) at `(13,8)` owns group `rookguard_effective_combat_instructor_dialogues`.
  Quest `rookguard_blocking_initiation` is titled “Blocking Initiation.” Its description is “Successfully block 5 enemy attacks, then return to the Effective Combat Instructor.” Requirements are `block_5_enemy_attacks` and `return_to_effective_combat_instructor_after_blocking`. Acceptance provides `wooden_shield` if missing; completion grants 25 XP and Blocking.
  Quest `rookguard_dodging_initiation` is titled “Dodging Initiation.” Its description is “Successfully dodge 5 enemy attacks, then return to the Effective Combat Instructor.” Requirements are `dodge_5_enemy_attacks` and `return_to_effective_combat_instructor_after_dodging`. It grants no acceptance item; completion grants 25 XP and Dodging.

Requirement IDs need only be unique within a quest, but the explicit IDs above make logs/tests readable. Sequence order is the order written. All gameplay requirements before return are concurrent.

Canonical group offer text is role-specific but follows one contract:

    I teach <listed disciplines>. Choose one lesson. You may have only one of my lessons underway at a time. I will provide the basic equipment required for the lesson you accept.

The offer choice labels are the skill names. The next page says:

    Your lesson is recorded. If I provided training equipment, open Menu → Equipment and equip it. Menu → Quests shows every objective. Practice until the objectives are complete, then return to me.

Active text is:

    Your unfinished objectives: {{currentObjectives}}

Ready text names the quest and says completion teaches the skill and awards 25 experience. All-completed text says the player has completed every lesson offered by that instructor. Exact role/skill substitutions must be asserted in content tests so future copy edits are deliberate.

Crys retains existing root topics The Gateway Crystal, People and services, Hunting areas, Skills, and Shops and equipment. Skills uses these canonical topics:

    skills (root), label “Skills”
    Skills must be learned before practice can improve them. The instructors in this trial teach physical skills through quests. Once a skill is learned, actions related to it grant skill experience and raise its level.

    learning_skills (parent skills), label “Learning skills”
    Unarmed Combat is innate, so every adventurer begins with it. Other physical skills remain unlearned until you complete the matching instructor quest. Performing an action for an unlearned skill grants no experience.

    melee_weapons_instructor (parent skills), label “Melee Weapons Instructor”
    The Melee Weapons Instructor teaches Axe Fighting, Sword Fighting, and Club Fighting. You may undertake only one of those lessons at a time. Each lesson provides its basic training weapon when accepted.

    ranged_weapons_instructor (parent skills), label “Ranged Weapons Instructor”
    The Ranged Weapons Instructor teaches Distance Fighting and provides a basic distance weapon when you accept the lesson.

    support_skills_instructor (parent skills), label “Essencial Skills Instructor”
    The Essencial Skills Instructor teaches Running and Shield. Running improves through distance traveled after it is learned. Shield is always active: it represents using armor, weapons, angles, and protected areas to reduce the damage of attacks that connect.

    effective_combat_instructor (parent skills), label “Effective Combat Instructor”
    The Effective Combat Instructor teaches Blocking and Dodging. Blocking stops an attack with a successful block; Dodging avoids it completely. These are different from Shield, which reduces damage after an attack connects.

The expected batched flow for Running is:

    accept Running
      durable quest + requirements, no item
      live Travel 0/200, Return 0/1

    valid movement events
      live UI updates on whole-unit progress
      durable checkpoints around 25, 50, 75, 100, 125, 150, 175, 200
      Running skill XP remains absent because Running is unlearned

    interact with Essencial instructor
      return event allowed because Travel is complete
      forced absolute flush stores Return 1/1 and ready status

    choose Complete
      detached snapshot plans +25 XP and Running level 1
      one SQL transaction saves full rewarded snapshot and completes quest
      live commit applies +25 XP and Running once
      response carries narrow progression plus learned Running

    move after learning
      99 units: Running 0/50
      cross 100: Running 5/50, remainder preserved

Example server-originated progress JSON is semantic and contains no client-authored delta:

    {"type":"quest_progress_updated","payload":{"changedRequirementIds":["travel_200_world_units"],"quest":{"questId":"rookguard_running_initiation","status":"active"}}}

The actual quest summary includes the full fields defined by protocol. Example checkpoint input is internal server-to-Supabase data:

    [{"quest_id":"rookguard_running_initiation","requirement_id":"travel_200_world_units","current_count":25}]

## Interfaces and Dependencies

No new runtime library, service, map, image asset, state framework, or browser dependency is required. Use the Go standard library, existing `github.com/coder/websocket`, existing Supabase REST adapter conventions, existing Vitest, Pixi `Graphics`/`Text`, and DOM/CSS primitives. Database tests use the existing Supabase CLI/pgTAP workflow.

Stable skill/content interfaces at completion include:

    package content

    type SkillID string

    const (
        SkillIDRunning          SkillID = "running"
        SkillIDDodging          SkillID = "dodging"
        SkillIDBlocking         SkillID = "blocking"
        SkillIDUnarmedCombat    SkillID = "unarmed_combat"
        SkillIDAxeFighting      SkillID = "axe_fighting"
        SkillIDSwordFighting    SkillID = "sword_fighting"
        SkillIDClubFighting     SkillID = "club_fighting"
        SkillIDDistanceFighting SkillID = "distance_fighting"
        SkillIDShield           SkillID = "shield"
        SkillIDMagic            SkillID = "magic"
    )

    func (id SkillID) Valid() bool
    func AllSkillIDs() []SkillID
    func SkillIDForWeaponSkill(WeaponSkillType) (SkillID, bool)

    type QuestRequirementDefinition struct {
        RequirementID  string
        Type           QuestRequirementType
        TargetID       string
        RequiredSkillID SkillID
        RequiredCount  int
        Text           string
    }

    type QuestAcceptanceRewardDefinition struct {
        ItemIDs []string
    }

    type QuestRewardDefinition struct {
        Experience     int
        LearnedSkillID SkillID
    }

    type QuestDefinition struct {
        QuestID          string
        Title            string
        Description      string
        QuestGiverID     string
        Requirements     []QuestRequirementDefinition
        AcceptanceRewards QuestAcceptanceRewardDefinition
        Rewards          QuestRewardDefinition
    }

Stable character helpers include:

    func NewInnateSkills() Skills
    func SkillProgress(skills *Skills, skillID content.SkillID) *Progress
    func HasLearnedSkill(skills *Skills, skillID content.SkillID) bool
    func LearnSkill(skills *Skills, skillID content.SkillID) (learned bool, err error)

`AwardWeaponSkillXP`, `AwardMagicSkillXP`, `AwardShieldXP`, `AwardDodgingXP`, and `AwardBlockingXP` retain their current public purpose but never allocate progress. Add named constants for Running's 100-unit threshold and 5 XP award in one server package; do not duplicate tunable values across domain packages. The client may mirror only the movement-speed formula, not XP authority.

Stable dialogue grouping includes:

    type QuestDialogueSetDefinition struct {
        ID                string
        QuestID           string
        ActiveDialogueID  string
        ReadyDialogueID   string
    }

    type QuestDialogueGroupDefinition struct {
        ID                    string
        QuestGiverID          string
        QuestDialogueSetIDs   []string
        OfferDialogueID       string
        CompletedDialogueID   string
    }

    (*DialogueRegistry).Group(id)
    (*DialogueRegistry).Groups()

The exact method names may follow current naming style, but the ownership and behavior are fixed: NPC content IDs resolve groups, groups enumerate every giver quest, offer choices are filtered server-side, and only one active/ready set resolves.

Stable information content adds:

    type InformationDialogueTopicDefinition struct {
        TopicID       string
        ParentTopicID string
        Label         string
        Text          string
    }

Stable quest events include:

    type EventType string

    const (
        EventWeaponHit     EventType = "weapon_hit"
        EventMonsterKill   EventType = "monster_kill"
        EventDistance      EventType = "distance"
        EventIncomingHit   EventType = "incoming_hit"
        EventBlock         EventType = "block"
        EventDodge         EventType = "dodge"
        EventNPCInteraction EventType = "npc_interaction"
    )

    type Event struct {
        Type          EventType
        WeaponSkillID content.SkillID
        Distance      float64
        NPCID         string
    }

    type EventApplication struct {
        Quest                 character.QuestProgress
        ChangedRequirementIDs []string
    }

    questflow.ApplyEvent(registry, journal, event) []EventApplication

The actual application function may mutate a live journal only while its caller owns the world lock, or return detached next states for the caller to install. It must not perform I/O.

Stable persistence interfaces at the transport boundary include:

    type QuestRequirementCheckpoint struct {
        QuestID       string
        RequirementID string
        CurrentCount  int
    }

    type QuestAcceptanceResult struct {
        Progress     character.QuestProgress
        GrantedItems []QuestGrantedItem
    }

    type QuestGrantedItem struct {
        ItemID   string
        Quantity int
    }

    type CharacterQuestStore interface {
        AcceptCharacterQuest(
            context.Context,
            string,
            content.QuestDefinition,
            []string,
        ) (QuestAcceptanceResult, error)

        CheckpointCharacterQuestProgress(
            context.Context,
            string,
            []QuestRequirementCheckpoint,
        ) ([]character.QuestProgress, error)

        CompleteCharacterQuestWithSnapshot(
            context.Context,
            string,
            content.QuestDefinition,
            world.RuntimePlayer,
        ) (character.QuestProgress, error)
    }

These DTOs may live in `persistence` and be referenced by the transport capability interface if that avoids duplication. Transport must not depend on concrete Supabase types.

Stable world completion behavior includes:

    func (s *State) PlanPlayerQuestCompletion(
        playerID string,
        definition content.QuestDefinition,
    ) (rewardedSnapshot RuntimePlayer, err error)

    func (s *State) CommitPlayerQuestCompletion(
        playerID string,
        canonical character.QuestProgress,
        definition content.QuestDefinition,
    ) (responsePlayer RuntimePlayer, learnedSkill *character.Progress, applied bool, newlyLearned bool, err error)

The planner deep-copies and mutates only the detached snapshot. The committer uses current live state and applies only ready-to-completed. Exact return types may use a named result struct, but they must expose whether the transition was newly applied and the canonical learned-skill progress.

`RuntimePlayer` adds:

    RunningDistanceRemainder float64 `json:"-"`

Quest requirement progress adds a runtime-only sub-unit distance remainder or equivalent private state. Every player-copy/persistence path must make the ownership clear.

Stable coordinator behavior includes methods equivalent to:

    Observe(playerID string, applications []questflow.EventApplication)
    FlushQuest(ctx context.Context, playerID, questID string) error
    FlushPlayer(ctx context.Context, playerID string) error
    ForgetPlayer(playerID string)
    Run(ctx context.Context)

The coordinator takes a small quest-store capability, content registry, live-state reader, and player-message callback rather than importing the concrete server cyclically. One player's flushes are serialized; different players may flush independently.

Stable protocol additions include:

    type QuestProgressUpdatedPayload struct {
        ChangedRequirementIDs []string     `json:"changedRequirementIds"`
        Quest                 QuestSummary `json:"quest"`
    }

    type LearnedSkillSummary struct {
        SkillID      content.SkillID   `json:"skillId"`
        Progress     character.Progress `json:"progress"`
        NewlyLearned bool              `json:"newlyLearned"`
    }

    type QuestGrantedItemSummary struct {
        ItemID   string `json:"itemId"`
        Quantity int    `json:"quantity"`
    }

    type QuestAcceptedPayload struct {
        RequestID    string                    `json:"requestId"`
        Quest        QuestSummary              `json:"quest"`
        GrantedItems []QuestGrantedItemSummary `json:"grantedItems"`
    }

    type QuestCompletedPayload struct {
        RequestID        string                    `json:"requestId"`
        Quest            QuestSummary              `json:"quest"`
        RewardExperience int                       `json:"rewardExperience"`
        LearnedSkill     *LearnedSkillSummary      `json:"learnedSkill,omitempty"`
        Progression      PlayerProgressionSnapshot `json:"progression"`
    }

On the TypeScript side, `SkillId` is the corresponding string union. A pure mapping converts snake-case IDs to existing optional `Skills` fields. No inbound browser payload contains checkpoint counts, rewards, or item grants.

Keep immutable identities/text/reward definitions in `content`, learned progress in `character`, event matching in `questflow`, live mutation/copies in `world`, combat facts in `combat`, batching and security orchestration at the server/transport boundary, durable SQL/HTTP in `persistence`, semantic JSON in `protocol`, and presentation state in client controllers/modals. This separation is a primary acceptance criterion, not incidental organization.

Plan revision note (2026-07-22 11:46Z): Created the first research-only implementation plan after the user finalized four instructors, eight action quests, one current lesson per instructor, acceptance equipment, explicit learning, passive Shield semantics, Running distance/XP, absolute batched persistence, shallow Crys hierarchy, and the current no-monster boundary. Chose functional instructor names, temporary existing-map placements, procedural colors, 25 XP per lesson, 100 units/5 Running XP, and an atomic completion-plus-character snapshot transaction to resolve remaining implementation details. No application code was changed.

Plan revision note (2026-07-22 12:12Z): Changed the player-facing name of the Running and Shield instructor to Essencial Skills Instructor at the user's request. Kept `rookguard_support_skills_instructor`, related requirement IDs, dialogue IDs, and the Support Skills taxonomy unchanged because this revision changes content naming rather than internal identity or feature structure.
