# Add instructor NPCs and save-and-leave skill quests

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer must be able to complete the work from only the working tree and this file; do not assume access to the design conversation that produced it.

## Purpose / Big Picture

After this work, the second RookGuard trial contains four instructor NPCs. The Melee Weapons Instructor teaches Axe Fighting, Sword Fighting, and Club Fighting. The Ranged Weapons Instructor teaches Distance Fighting. The Essencial Skills Instructor teaches Running and Shield. The Effective Combat Instructor teaches Blocking and Dodging. Each lesson is an ordinary quest, and an instructor permits at most one of that instructor's lessons (quests) to be active or ready for turn-in at a time. A player may still train with different instructors concurrently.

Accepting a lesson gives the player the basic equipment needed for it when equipment is required. Completing it gives 25 character experience and teaches its named skill at level 1 with zero skill experience. Repeating an acceptance or completion action in one online session cannot duplicate equipment, experience, or learning. Fresh characters begin with no learned skills. Unarmed Combat is an innate, instructor-independent skill: the first unarmed attack that deals positive damage learns it at level 1 and awards the standard 5 skill experience, so it begins at 5/50. Other missing skills never appear merely because an untrained player performed a related action. Magic follows that no-automatic-learning rule but is deliberately absent from this tutorial's quests and dialogue.

Quest state is authoritative in server memory while a character is online. Acceptance, action progress, returns, completion, equipment grants, learned skills, and Running experience perform no database write during gameplay. A confirmed successful save-and-leave writes the complete durable character projection—including every quest in the journal and all of its requirement progress—in one PostgreSQL transaction. Runtime-only combat targets, effects, timers, prepared actions, connection state, and first-login flags are not part of this durability contract. Consequently, every durable field in one successfully committed projection becomes durable together. Local validation failure or a definite PostgreSQL error means nothing was saved. A timeout or connection loss after dispatch has an indeterminate outcome: it may have committed, and a later successful save does not prove that an older in-flight request cannot subsequently commit stale state. This plan deliberately does not add save versions, compare-and-swap, or session ordering, so overlapping an indeterminate save with another save is not claimed to be safe. An unexpected network disconnect, browser termination, server crash, or process restart can lose every change since the previous confirmed successful save-and-leave, except that a prior indeterminate save attempt may in fact have committed. These limitations are intentional for this feature and must be visible in development documentation; ordered online persistence and crash recovery belong to a future ExecPlan.

Each weapon lesson requires 20 damaging hits and 5 killing blows with the matching equipped weapon type, followed by a return to the instructor. Running requires 200 server-accepted world units and a return. Shield requires 30 enemy attacks that connect, including attacks whose final damage is reduced to zero, and a return. Blocking and Dodging each require five successful corresponding defenses and a return. Gameplay objectives within a quest progress concurrently. Only the final return is gated on all earlier objectives. One killing weapon attack therefore supplies both its hit and kill facts to one atomic quest-journal update within the already-resolved combat action.

Running is the live end-to-end teaching demonstration. After Running is learned, every 100 server-accepted world units award 5 Running experience, and excess distance remains toward the next award. The 200 units traveled before learning Running satisfy only the quest and are never banked as later skill experience. Save-and-leave preserves both quest distance fractions and the post-learning Running remainder.

All eight quest definitions and all four instructors are created now, and every lesson is available for acceptance in production Stage 2. Because Stage 2 does not yet contain the combat prerequisites, Running is the only lesson that can be completed naturally in the current zone. An accepted combat lesson remains in the journal, including zero requirement counts, and occupies that instructor's one-current-lesson slot until later zone content makes its actions possible. This deliberate developer-stage limitation adds no availability flag, warning dialogue, abandonment flow, or temporary shortcut. Controlled tests construct deterministic monsters to prove the complete combat event, equipment, reward, and learning paths.

Shield retains its existing name and passive meaning. It represents knowing how to use armor, a weapon, angles, and protected areas so connected attacks deal less damage. It does not require a physical shield and remains distinct from Blocking and Dodging, which prevent an attack from connecting. Direct item statistics always work, but an equipment bonus to a named skill contributes only after that skill has been learned; equipping the Wooden Shield cannot bootstrap unlearned Shield knowledge.

Crys's flat Skills paragraph becomes a shallow hierarchy. The Skills root explains learning, while child topics explain the learning rule and the four current instructors. Existing information topics remain roots. Optional parent IDs extend the existing flat payload without creating recursive server data or additional dialogue requests.

The completed behavior is visible by entering Stage 2, speaking with the Essencial Skills Instructor, accepting Running, walking 200 valid units, returning, completing the lesson, observing Running appear at level 1, and then walking another 100 units to reach 5/50 Running experience. The current journal and skill progress are visible when the Character Menu requests a fresh live character summary. This feature adds no dedicated quest-progress or non-leveling skill-progress gameplay message and performs no Character Menu refresh for ordinary non-leveling progress. The existing summary refresh triggered by an actual `skill_level_up` remains in place; removing that lower-frequency request belongs to a later protocol/performance ExecPlan. Existing broad scene snapshots may still incidentally serialize skill XP, and narrowing those legacy projections is deferred to the same later work. After save-and-leave and reconnect, the quest history, character XP, learned Running skill, and remainder are still present. A fresh character initially shows no skills; in an environment with a valid target, the first positive-damage unarmed hit makes Unarmed Combat appear at 5/50. Crys explains the instructor-learning rule, the action-discovered Unarmed exception, and all four instructors.

## Progress

- [x] (2026-07-22 11:46Z) Read `.agent/PLANS.MD`, the three existing ExecPlans, and the current content, dialogue, interaction, quest-flow, skill, combat, movement, persistence, protocol, client controller/modal, map, migration, and documentation implementations.
- [x] (2026-07-22 11:46Z) Verified the clean baseline: `go test ./...`, focused race tests, all 9 Vitest cases, TypeScript checking, production build, Stage 2 map byte comparison, and `git diff --check` pass. Vite retains only the existing 656.36 kB chunk-size warning.
- [x] (2026-07-22 11:46Z) Recorded the initial instructor, quest, explicit-learning, Running, Shield, content, and current-zone definitions. No application code was changed.
- [x] (2026-07-22 12:12Z) Renamed the player-facing instructor for Running and Shield to Essencial Skills Instructor while retaining support-skills internal identifiers.
- [x] (2026-07-22 21:31Z) Replaced mid-session quest RPCs and checkpoints with one atomic save-and-leave durability boundary after reviewing the concurrency/recovery cost. Added the explicit save-and-leave crash-loss behavior, server-authoritative quest progression, initial movement baseline, atomic multi-requirement action facts, and unlearned equipment-bonus rule. No application code was changed.
- [x] (2026-07-22 21:48Z) Completed the post-review consistency pass: prescribed the exact full-save signature and detached validation order, revoked dormant quest-write access, made milestone activation gates safe, completed the canonical quest/dialogue catalog, and tightened idempotency, movement, and rollback tests. No application code was changed.
- [x] (2026-07-23 17:10Z) Reconciled the plan with the latest definitions: all lessons are acceptable, no dedicated quest/ordinary-skill progress projection or menu refresh is added, `skill_level_up` identifies the leveled skill, and Unarmed Combat is learned by its first positive-damage action with 5 XP. Clarified that atomic action facts update only runtime state and are unrelated to database batching. No application code was changed.
- [x] (2026-07-23 20:49Z) Incorporated the second design review: documented unresolved indeterminate-save ordering without adding persistence versioning; separated server ownership of immutable content from gameplay's borrowed registry access; made action-fact application copy-then-return and lock-safe; replaced the client journal replica with world-snapshot presence plus command correlation; specified dialogue groups/navigation, optional skill-level outcomes, strict Running remainder invariants, disposable-development migration scope, and the deterministic 25+74+1 remainder test. No application code was changed.
- [x] (2026-07-23 23:06Z) Reconciled the third design review: fixed one-lesson dialogue identity, made action-fact grammar and quest-journal-only failure atomicity explicit, added a deterministic combat roll seam, closed post-acceptance Back navigation, required detached mutation results and non-null protocol collections, and tightened TypeScript/manual verification contracts. Deferred new client response-disposition ownership and removal of existing `skill_level_up` summary refreshes; declined an additional completed-quest/learned-skill load invariant. No application code was changed.
- [x] (2026-07-23 23:33Z) Milestone 1: centralized the existing skill IDs, added explicit idempotent learning helpers, expanded quest definitions and fractional requirement progress, and implemented validated copy-return atomic runtime quest-action facts without changing the live Quest 1 path. `go test ./...` passes.
- [x] (2026-07-23 23:59Z) Milestone 2: extended the full runtime save/load snapshot with every quest and requirement plus Running remainders; migrated Quest 1 acceptance, NPC progression, and completion to detached in-memory mutations; and made save-and-leave the only quest write. The complete Go suite and both 16- and 43-assertion pgTAP suites pass.
- [x] (2026-07-24 00:15Z) Milestone 3: added four unplaced instructor definitions, all eight acceptable canonical lessons, universal deep-copied dialogue groups, local lesson navigation, inactive future Crys hierarchy content, replay-aware reward payloads, and four tested procedural instructor visuals. The complete Go suite, 16 client tests, TypeScript check, and production build pass.
- [x] (2026-07-24 00:33Z) Milestone 4: removed implicit skill learning and default learned skills; added explicit first-damaging-hit Unarmed acquisition, learned-only equipment bonuses, Running distance awards, atomic movement/combat quest facts, identified level-up messages, deterministic combat rolls, all four runtime instructor placements, and the production Crys Skills hierarchy. The complete Go suite, focused race suite, 20 client tests, TypeScript check, and production build pass.
- [ ] (2026-07-24 00:42Z) Milestone 5 automated and documentation work is complete: the disposable database reset applied all migrations; pgTAP passed 16 and 43 assertions; Go format/vet/full/race gates, 20 client tests, TypeScript, production build, source assertions, map comparison, all eight production acceptances, and seven deterministic combat lesson completions pass. `docs/architecture.md` and `docs/development.md` now describe the save-and-leave boundary, Running walkthrough, loss/ordering limitations, and named follow-up plans. The authenticated visual, save/reconnect, and deliberate unsaved-loss walkthrough remains unchecked because both repository env files target a non-local Supabase project and the disposable full local Supabase stack failed health checks; no remote data was touched.

## Surprises & Discoveries

- Observation: A quest-dialogue NPC currently references one dialogue set, and that set references one quest.
  Evidence: `server/internal/content/npc.go::NPCDefinition.InteractionContentID`, `server/internal/content/dialogue.go::DialogueSetDefinition.QuestID`, and `server/internal/interaction/service.go::resolveQuestDialogue` all resolve one set and one quest. Multi-lesson instructors need a first-class dialogue group.

- Observation: The client dialogue modal already supports local page navigation, but quest-dialogue resolution currently discards that capability.
  Evidence: `ConversationModal` understands `nextPageIndex`, while the server's quest-dialogue choice model, resolved protocol payload, and `NPCController` quest path retain only semantic quest actions. Multi-lesson instructors need navigation choices carried end to end, but no new modal or browser-authored quest rule.

- Observation: Current quest progression is strictly sequential, which conflicts with hits and kills progressing from the same attack.
  Evidence: `questflow.ValidateProgressSnapshot`, `ValidateAdvancementTransition`, and `advance_character_quest_requirement` reject later progress while an earlier row is incomplete. Sequence indexes must become stable display order while only the final return remains gated.

- Observation: Current acceptance, NPC progress, and completion each call a quest RPC, while the full save does not include quests.
  Evidence: `handleAcceptQuest`, `handleInteractNPC`, and `handleCompleteQuest` call `CharacterQuestStore`; `save_runtime_character_state` replaces character/skills/equipment/inventory/magic but omits `character_quests` and `character_quest_requirements`. This revision removes gameplay calls to the quest store and adds the journal to the one save-and-leave snapshot.

- Observation: A complete replacement snapshot avoids splitting one acceptance or completion across several database writes, but replacement alone does not order concurrent or indeterminate saves.
  Evidence: one snapshot captures a quest, grant, learned skill, and XP together. However, without a stored revision/CAS, an older timed-out request can remain in flight and overwrite a newer successful save. This feature accepts that development-stage limitation instead of claiming that a later retry resolves it.

- Observation: The current full-save builders silently omit some malformed rows.
  Evidence: `buildInventorySaveRows` skips blank item IDs and nonpositive quantities, and other builders use similar filtering. Because the full snapshot is the only durability boundary in this plan, payload construction must return an error rather than silently discard state.

- Observation: Skill XP functions currently teach missing skills as a side effect.
  Evidence: `server/internal/character/xp.go::ensureProgress` allocates level-1 progress before awarding XP. Removing that behavior is the central learning-rule change.

- Observation: Character creation inserts no skill row, which already matches the revised fresh-character rule.
  Evidence: `client/src/characters/characterRepository.ts::createCharacter` inserts only the character, while the full saver can persist an empty `character_skills` collection. Unarmed must therefore be learned by its qualifying action rather than injected by creation or persistence.

- Observation: Running affects movement speed but has no XP-award path or durable distance accumulator.
  Evidence: `CalculatePlayerFinalBattleStats` and `client/src/game-new/player/movement.ts` read Running level, but no `AwardRunningXP` exists and `RuntimePlayer` has no Running remainder.

- Observation: The first loaded movement can bypass speed validation.
  Evidence: loaded players have `LastPositionUnix == 0`, and `canPlayerMoveAtRequestedSpeed` returns true in that case. Authenticated world binding must establish the server timestamp before any displacement can count toward Running.

- Observation: The disposable local database can reset and run pgTAP while the full local Supabase application stack is not healthy in this environment.
  Evidence: `supabase db reset` applied every migration and both required pgTAP files passed 16 and 43 assertions. A later `supabase start` stopped after analytics, vector, realtime, storage, pg-meta, studio, and related containers failed health checks. Both repository `.env.local` files point to a non-local Supabase URL, so the authenticated browser walkthrough was deliberately not redirected to those environments.

- Observation: Shield's current battle-stat effect already matches its clarified passive meaning.
  Evidence: `CalculatePlayerFinalBattleStats` applies `skills.Shield` without checking for equipped shield. An actual shield separately changes block/dodge tradeoffs. Preserve that separation while stopping unlearned Shield XP and skill-bonus effects.

- Observation: The item registry already contains all basic training equipment.
  Evidence: `training_axe`, `training_sword`, `training_club`, `training_spear`, and `wooden_shield` exist in `server/internal/content/item_registry.go`; no new item art or definition is required.

- Observation: The Character summary HTTP endpoint authorizes against Supabase but renders the current live world player.
  Evidence: `CharacterSummaryHandler` calls `State.PlayerCopy` before `BuildCharacterSummaryResponse`. Opening the Character Menu can therefore load authoritative unsaved quests and skills without continuous gameplay projections.

- Observation: Existing general player snapshots serialize the complete `PlayerStats`, including skill XP.
  Evidence: `PlayerToSnapshot` is reused by world, join, movement, and character-level messages. This plan avoids adding dedicated progress traffic but deliberately leaves narrowing those existing projections to a later message/performance ExecPlan.

- Observation: The existing `skill_level_up` message does not identify which skill leveled, and several gameplay outcomes discard that identity before transport.
  Evidence: combat, defensive, spell/status-effect, and movement paths reduce a skill change to a boolean. The client needs Running's resulting level for movement prediction, so each producer must capture an optional skill ID/level value while its mutation lock is held and carry it to transport.

- Observation: Movement and both combat processors already hold the non-reentrant world mutex, while `world.State` does not own the content registry.
  Evidence: `State.UpdatePlayerPosition`, player auto-attacks, and monster attacks mutate the player under the world lock, while immutable content is owned by `transport.Server` as `s.Content`. Calling a second public lock-taking State mutation from those paths would deadlock; the pure questflow helper must instead run inside the existing critical section with `s.Content` borrowed explicitly.

- Observation: Quest observation happens inside movement/combat code that may already have changed non-quest state.
  Evidence: accepted movement updates position/timestamps, and combat can update HP, XP, death, and loot before quest facts are applied. Copy-then-commit can make the quest journal failure-atomic, but it cannot truthfully promise rollback of the entire gameplay action.

- Observation: Defensive combat outcomes cannot be forced reliably through content probabilities.
  Evidence: `server/internal/combat/combat.go` calls global randomness directly, while defensive probabilities are capped. Deterministic real-path dodge, block, connected-hit, exact-damage, and kill tests require a non-global injected roll source.

- Observation: Go result structs can still alias locked world state through nested slices and pointers.
  Evidence: copying a `QuestProgress` or `RuntimePlayer` value does not detach requirement slices, inventory slices, skill pointers, or sibling `EventApplication` values. Results serialized after the lock is released must therefore be deep copies.

- Observation: `ConversationModal` automatically supplies sequential Back navigation on later pages unless the resolved page explicitly disables it.
  Evidence: disabling Back only on lesson detail pages still lets the shared post-acceptance confirmation navigate into an adjacent lesson detail. The confirmation page also needs `AllowBack=false`.

- Observation: The initial `world_snapshot` does not embed the whole runtime character in one player object.
  Evidence: `payload.player` contains the scene-facing player snapshot, while quest summaries are carried separately in `payload.quests`; magic/inventory also have separate delivery paths. Stage 2's “already has Quest 1” check can derive one boolean from `payload.quests`, but the client still needs a request-correlation controller for acceptance/completion command lifecycles.

- Observation: A valid post-learning Running distance remainder has a stronger invariant than merely finite and nonnegative.
  Evidence: awards occur every 100 accepted units, so canonical remainder is in `[0,100)`, and it must be zero while Running is unlearned so pre-learning movement can never be banked.

- Observation: Crys information is flat from content through the DOM.
  Evidence: content, protocol, shared TypeScript, and `InformationDialogueModal` carry one ordered topic array. Optional parent IDs plus root/child presentation are a contained change.

- Observation: Stage 2 has a walkable rectangle containing the Crystal at `(9,6)` and Crys at `(4,11)` but no monsters or respawn system.
  Evidence: both synchronized map files contain the walkable cells; production initializes monsters only in `zone_1`. Instructor placements `(5,3)`, `(13,3)`, `(5,8)`, and `(13,8)` are walkable and non-overlapping, while combat lessons cannot currently be completed naturally.

- Observation: Unexpected disconnect cleanup already has a player-ID ownership race and does not save runtime state.
  Evidence: `WebsocketHandler` unregisters the client before removing the world player. This plan deliberately adds no disconnect save or asynchronous checkpoint coordinator, so it does not enlarge that race. Session epochs, quiescing, unexpected-disconnect saves, and stale-outcome rejection remain a dedicated future ExecPlan.

- Observation: A PL/pgSQL local named `requirement_count` became ambiguous inside a `jsonb_to_recordset` query that exposed a column with the same name.
  Evidence: the first historical pgTAP run failed inside the new full-save RPC with SQLSTATE `42702`. Renaming the local to `requirement_row_count` made name resolution explicit; a clean local reset and both quest pgTAP suites then passed.

## Decision Log

- Decision: Add four instructors and exactly eight skill-teaching quests grouped as Melee (Axe, Sword, Club), Ranged (Distance), Essencial (Running, Shield), and Effective Combat (Blocking, Dodging).
  Rationale: This is the approved tutorial taxonomy and keeps related lessons discoverable through one NPC.
  Date/Author: 2026-07-22 / User.

- Decision: An instructor permits at most one quest in `active` or `ready_to_turn_in`; completed lessons do not occupy the slot, and different instructors may each have one current lesson.
  Rationale: The rule keeps an instructor conversation unambiguous without preventing parallel exploration of different groups.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: All eight instructor quests are acceptable in production even though the seven combat lessons cannot yet progress naturally in Stage 2.
  Rationale: The missing gameplay prerequisites will arrive through later zone-content work. This feature intentionally accepts the resulting same-instructor lesson soft lock and adds no temporary availability state, warning copy, or abandonment behavior.
  Date/Author: 2026-07-23 / User.

- Decision: Every quest-dialogue NPC owns a dialogue group, including a giver with one quest. A multi-quest instructor first presents stable lesson choices that navigate locally to a lesson detail page; the detail page has an explicit `Accept lesson` action and a Back choice.
  Rationale: A skill-name button should let the player inspect requirements before accepting and risking the same-instructor lock. Existing modal page navigation is sufficient once navigation metadata is preserved through content and protocol. No new request type or modal is needed.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Preserve the Gateway Crystal as a one-entry dialogue group without changing its visible flow.
  Rationale: The group's ID and its sole dialogue-set ID may both use the existing Crystal ID because groups and sets live in separate registry maps. Its current `InteractionContentID`, dialogue pages, choice behavior, and IDs remain compatible; a one-quest group does not gain an instructor-style selection page.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Weapon quests require 20 damaging hits and 5 matching killing blows, Running requires 200 valid units, Shield requires 30 connected attacks, and Blocking/Dodging require five successes. Every lesson ends with return to its giver.
  Rationale: These are the approved action lessons and make the instructor deliver the reward consistently.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Non-return objectives progress concurrently; return remains zero until all other objectives are complete.
  Rationale: A killing attack belongs to the same action stream as a hit and must advance both.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: A weapon hit requires positive damage and matching equipped `WeaponSkillType`; a kill requires the matching weapon to deal the killing blow. A Shield hit is neither dodged nor blocked, even when final damage is zero.
  Rationale: Hits exclude avoided or ineffective player attacks, while zero post-defense damage still demonstrates mitigation of a connected enemy attack.
  Date/Author: 2026-07-22 / Codex.

- Decision: Keep Shield passive and independent of physical shield equipment; keep Blocking and Dodging separate.
  Rationale: Shield models mitigation after connection. Equipped shields independently affect defense, block, and dodge configuration.
  Date/Author: 2026-07-22 / User.

- Decision: Equipment skill bonuses contribute only when the named skill is learned; direct equipment statistics remain active.
  Rationale: A Wooden Shield may provide defense and influence block/dodge without granting Shield knowledge before instruction.
  Date/Author: 2026-07-22 / Codex.

- Decision: Fresh characters start with no skills. Unarmed Combat is innate in the sense that it needs no instructor: the first unarmed attack that deals positive damage learns it at level 1 and awards the normal 5 XP, producing 5/50. Missed, dodged, blocked, zero-damage, armed, and unknown weapon-skill actions do not learn it.
  Rationale: This preserves action discovery for the default combat ability without allowing gameplay actions to bootstrap instructor-taught skills.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Magic obeys the no-XP-before-learning invariant but has no instructor, quest, Crys topic, or acquisition path here.
  Rationale: Magic introduction is explicitly deferred to later tutorial content.
  Date/Author: 2026-07-22 / User.

- Decision: Completing a lesson learns its skill at level 1, zero current XP, and `ExperienceToNextSkillLevel(1)`, and awards 25 character XP. Learning an existing skill is an idempotent no-op.
  Rationale: This gives every instructor a consistent modest reward without resetting existing progress.
  Date/Author: 2026-07-22 / Codex.

- Decision: Acceptance equipment is permanent and granted only when absent from both live inventory and equipment: Axe → Training Axe, Sword → Training Sword, Club → Training Club, Distance → Training Spear, Blocking → Wooden Shield; Running, Shield, and Dodging grant none.
  Rationale: Existing basic items satisfy the lessons without loan cleanup or duplicates.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: During an online session, quest state and its rewards exist only in memory. The only runtime character/quest persistence boundary in this feature is one full save-and-leave transaction containing the entire journal and complete durable character projection.
  Rationale: This eliminates frequent gameplay writes and prevents one quest mutation from being intentionally split across multiple calls without introducing session fencing, receipts, background checkpoints, or a durable event log into a content-focused feature. It does not solve ordering between an older indeterminate save and a newer save.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Unexpected disconnects and crashes do not save. All changes since the last confirmed successful save-and-leave may be lost.
  Rationale: The user accepted this durability tradeoff so online persistence can be designed later as one coherent session/recovery feature rather than piecemeal here.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Running awards 5 XP per 100 accepted units after learning, preserves excess distance, and does not bank pre-learning movement.
  Rationale: A substantial threshold avoids awarding on every movement message while remaining visible and tunable through named constants.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: One validated gameplay action produces its complete fact set and applies it to a deep copy of the runtime journal under one existing world lock; the caller assigns the returned journal only after the whole operation validates successfully.
  Rationale: A killing hit must advance its hit and kill requirements atomically, and an error must leave the original journal unchanged. This guarantee applies only to the quest journal: an otherwise valid movement or combat action remains applied if quest observation fails. “Commit” here means one in-memory journal assignment, not a database write, batch, whole-gameplay rollback, or persistence queue.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: This feature adds no dedicated quest-progress or non-leveling skill-XP messages and triggers no Character summary reload from ordinary progress. The Character Menu requests a fresh live summary when it opens. The existing `skill_level_up` message gains `skillId` and authoritative `level` so Running's prediction-critical level stays current in the scene.
  Rationale: Quests are not visible outside the Character Menu, and all non-Running gameplay is server-authoritative. The current summary refresh on an actual `skill_level_up` is deliberately retained; removing that lower-frequency request and narrowing broad player envelopes are separate performance/transport optimizations.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Accept only four closed action-fact bundle families and validate the complete bundle before journal mutation: positive finite movement distance; one weapon hit optionally paired with one same-skill kill; exactly one incoming-hit/block/dodge result; or one registered NPC interaction.
  Rationale: Facts are server-produced but still need a precise internal contract so one action cannot double-count, report contradictory defense outcomes, qualify a kill with another weapon, or omit Quest 1's `talk_to_npc` progression.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Use a non-global injectable random-roll source for combat tests, while production wrappers continue to use normal randomness.
  Rationale: Fixed queued rolls make the existing production combat path deterministic without changing probability caps or introducing a mutable package-global test hook that could race.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: One-lesson groups reuse their sole lesson set's offer and completed dialogue IDs; specifically, the Ranged group's completed ID is `rookguard_distance_fighting_initiation_completed`. A shared active-dialogue implementation is a template instantiated into separate definitions, and every multi-lesson post-acceptance confirmation disables automatic Back.
  Rationale: This removes contradictory identity rules, preserves direct one-quest flow, keeps definition IDs/speakers distinct, and prevents navigation from a successful acceptance into another lesson.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Every quest-mutation result added or changed here is detached and shape-stable: `QuestAcceptanceResult`, `QuestCompletionResult`, and `EventApplication` nested data never alias live state or sibling results, and `QuestAcceptedPayload.grantedItems` encodes as `[]` rather than `null`.
  Rationale: Transport consumes results after releasing the world lock, so shared slices/pointers could permit unlocked mutation or races. Non-null arrays also keep the Go JSON and TypeScript contracts aligned for no-item acceptances and replays.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Defer a new acceptance/completion disposition handoff for exact duplicate-response presentation suppression, and retain the existing `skill_level_up` summary refresh.
  Rationale: Server command idempotency, replay `Newly...` flags, and existing quest correlation remain sufficient for this feature's agreed scope. Broader client response-presentation ownership and lower-frequency message-load optimization can be designed later.
  Date/Author: 2026-07-23 / User.

- Decision: Do not add a load/save validator requiring every completed instructor quest to imply that its reward skill is present.
  Rationale: Normal completion must still teach the configured skill, but there are no real players and incompatible development data is disposable, so rejecting that additional corrupted historical-state combination is outside this plan.
  Date/Author: 2026-07-23 / User.

- Decision: `transport.Server` continues to own the immutable content registry and passes `s.Content` explicitly into movement and combat entry points; gameplay borrows the registry but does not own it.
  Rationale: The gameplay producers need content to apply quest facts, while making `world.State` own a second registry or invoking a lock-taking mutation while already holding its non-reentrant mutex would create unclear ownership or deadlock.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Derive Stage 2's `hasFirstQuest` presence flag from `world_snapshot.payload.quests`; do not keep a replicated quest journal in the client quest controller.
  Rationale: The server owns quest progression, and the initial world snapshot already provides the quest summaries needed for this one client tutorial decision. A small command controller remains necessary for request IDs, pending accept/complete commands, timeouts, and correlated or late responses.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Replace boolean-only skill-level outcomes with an optional value containing the canonical skill ID and resulting level.
  Rationale: Transport cannot construct a correct `skill_level_up` message after identity has been discarded. Weapon/Unarmed, defensive, Magic direct/status-effect, and Running producers must capture the value while the player mutation is locked.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Running remainder must be finite and satisfy `0 <= remainder < 100`, and it must be zero whenever Running is unlearned.
  Rationale: This is the canonical remainder after each 100-unit award and prevents pre-learning distance from becoming post-learning XP.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Existing development quest data need not survive this migration.
  Rationale: There are no real players. The migration may rebuild or clear incompatible development quest rows if that simplifies the final schema; correctness of the resulting schema and transactional save remains required.
  Date/Author: 2026-07-23 / User.

- Decision: Use optional parent IDs for a one-level Crys hierarchy.
  Rationale: It provides one Skills root with focused children without recursive protocol structures or more network requests.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Use role names, procedural labeled circles, and temporary positions Melee `(5,3)`, Ranged `(13,3)`, Essencial `(5,8)`, Effective `(13,8)`.
  Rationale: Personal lore and custom art were not specified; functional placeholders are explicit and testable without map edits.
  Date/Author: 2026-07-22 / Codex.

## Outcomes & Retrospective

Milestone 1 established canonical IDs for all ten existing skills, explicit learning that preserves existing progress, richer quest requirement/reward definitions, and a pure action-fact operation that treats its journal input as immutable. Tests cover all four valid fact families, atomic hit-plus-kill updates, different-giver concurrency, fractional distance, gated returns, detached results, and invalid-bundle/journal failure atomicity. The live Quest 1 interaction and temporary automatic-XP learning behavior remain intentionally unchanged until Milestones 2 and 4.

Milestone 2 moved the complete quest journal into `RuntimePlayer`'s one full-save projection and added a canonical Running remainder with load/save validation. Quest acceptance, NPC facts, and completion now mutate only locked world state and return detached, replay-aware results; Quest 1 has no mid-session persistence path or progress message. Save-and-leave validates the exact detached snapshot, persists all durable collections and quest requirements in one service-role-only SQL transaction, and reattaches the unchanged snapshot on definite failure. Go tests cover idempotency, detachment, cross-player isolation, no persistence during gameplay, one save at leave, failed-save recovery, unexpected-disconnect loss, and remainder loading. pgTAP covers the exact RPC contract, revoked legacy quest writers, empty/full snapshots, semantic replay, bounds, and late-failure rollback.

Milestone 3 made dialogue groups the universal quest-conversation identity while preserving the Gateway Crystal's exact one-lesson behavior. Default content now contains the eight authored lessons and four instructor definitions, but runtime placement remains limited to the Crystal and Crys. Multi-lesson groups use immutable selection/detail/confirmation pages with validated navigation and success indices; one-lesson Ranged reuses its direct set identities. Resolution produces deterministic concurrent objectives, filters completed lesson choices without remapping pages, and substitutes canonical quest/skill copy. Protocol and client types now carry navigation, non-null acceptance grants, replay flags, optional learned-skill progress, all eight requirement types, and one-level information parents. The client removed its quest journal replica, derives only the Quest 1 snapshot-presence flag, navigates dialogue pages locally, and has pure tests for Crys hierarchy state and all four instructor visual styles. The future Crys Skills hierarchy is fixture-validated but not exposed in production until Milestone 4.

Milestone 4 activated the feature. Fresh stats now contain no learned skills, ordinary XP awards cannot create progress, the first positive-damage unarmed hit learns Unarmed Combat at exactly 5/50, and equipment skill bonuses remain inactive until their named skill is learned. Accepted movement advances distance quests under the world lock and awards learned Running every 100 units with a durable remainder; authenticated and legacy entry plus zone transitions establish a zero-distance timestamp baseline. Player attacks apply matching hit and kill facts as one journal operation, while monster attacks emit exactly one dodge, block, or connected-hit fact, including connected zero-damage attacks. Questflow failures leave nested journals unchanged without rolling back resolved movement, health, skill XP, kills, or loot. Every producer carries `SkillLevelChange{SkillID, Level}` through transport; the client applies only identified Running levels immediately and monotonically reconciles replayed learned-Running completion progress. Deterministic tests drive all four weapon and three defensive lessons through combat facts to completion, cover direct/status-effect Magic identity, and verify multi-threshold Running reports the final level. The four instructors now occupy the approved Stage 2 positions, all eight production acceptances and grants are transport-tested, and Crys exposes the instructor Skills hierarchy.

Milestone 5's non-visual gates are complete. The final local reset applied the full migration chain, the legacy Crys suite passed 16 assertions, and the save-and-leave journal suite passed 43. Server formatting, vet, complete tests, and focused race tests pass; the client has 20 passing tests and passes TypeScript and production build with only the pre-existing large-chunk warning. Map bytes match, forbidden checkpoint/legacy gameplay-write/progress-message/Stage-2-monster searches are empty, and instructor prose remains server-authored. Architecture and development documentation now state that online quests are memory-authoritative, only a confirmed save-and-leave is durable, atomicity does not order an older indeterminate request against a newer save, and unexpected disconnects/crashes lose unsaved state. The authenticated browser walkthrough remains the sole acceptance item not executed because the safe disposable full local Supabase stack was unhealthy and the configured environments are non-local.

At final completion, compare the Running walkthrough, all eight production acceptance paths, and seven deterministic combat paths against the Purpose section. State plainly that online progress is durable only after save-and-leave, an indeterminate save has unresolved ordering until the future persistence plan, legacy broad player snapshots remain unoptimized, and only Running is naturally completable in current Stage 2.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript/Pixi client under `client/src/game-new` renders the world and presents HTML modals. The Go server under `server/internal` owns authoritative live state, movement, combat, content resolution, and quest rules. Supabase migrations under `supabase/migrations` persist characters, inventory, skills, magic, and quests. One Go process owns one in-memory `world.State`.

In this plan, an RPC (remote procedure call) is a PostgreSQL function invoked through Supabase's HTTP API. The Supabase service role is the server-only credential allowed to call privileged write RPCs; the browser never receives it. A replacement snapshot is the complete durable character projection, replacing its prior stored scalar fields and collections in one transaction; it is not every ephemeral `RuntimePlayer` field. An idempotent operation can be repeated without applying its effect twice when no differently ordered write overlaps it. A future session epoch is a unique token identifying one particular connection for a character; quiescing means stopping new mutations while that session is detached for persistence. Compare-and-swap (CAS) means rejecting a save unless it is based on the latest stored version. Save revisioning/CAS and ordering an older indeterminate call against a newer call are deferred here.

An online character is a `world.RuntimePlayer` in `server/internal/world/state_players.go`. It contains stats, equipment, inventory, magic, and a quest journal. `SupabaseCharacterStore.LoadRuntimePlayer` reconstructs it from database rows. `handleSaveAndLeaveWorld` removes a detached snapshot from the world, calls `CharacterSaver.SaveRuntimePlayer`, reattaches it if saving fails, and releases the client binding only after success. This plan makes that existing flow the sole write boundary for quests.

Current quest mutations are split across three service-role RPCs. `server/internal/transport/websocket_handlers.go` calls `AcceptCharacterQuest`, `AdvanceCharacterQuestRequirement`, and `CompleteCharacterQuest`; completion then separately saves the character. `server/internal/persistence/supabase_quests.go` contains both quest loading and those write adapters. Remove the write-side adapter and `transport.CharacterQuestStore` usage, but retain and extend quest loading. Earlier SQL functions remain physically present in historical migrations, because applied migrations are immutable, but the new migration revokes their `service_role` execution so save-and-leave is the sole application/runtime quest-write path. Physical removal, online checkpoints, session ownership, and crash recovery belong to a future persistence ExecPlan.

The current full saver is `server/internal/persistence/supabase_characters.go::SaveRuntimePlayer` calling `public.save_runtime_character_state`. That SQL function deletes and rebuilds skills, equipment, inventory, and magic in one transaction but does not include quests or Running remainder. A new development-stage migration replaces the callable full-save signature during a stopped-server local/remote cutover and adds quest snapshot replacement to the same transaction. Existing quest-table data need not be preserved because there are no real players; the migration may rebuild or clear incompatible development quest rows. The browser cannot call this function; it remains service-role-only. Applying any linked remote migration remains an explicit user-owned action despite the disposable-data assumption.

Static quest/NPC/dialogue identity belongs in `server/internal/content`. Runtime NPC placement/body state belongs in `server/internal/world/state_npcs.go`. The current Stage 2 content defines the Gateway Crystal's “First Steps Beyond Stone” quest, the Crystal quest NPC/dialogues, Crys as an information NPC, and five flat topics. The default placements are Crystal `(9,6)` and Crys `(4,11)`. Both Stage 2 map copies are byte-identical and require no edit.

Skills in `server/internal/character/skills.go` are optional pointers: nil means unlearned. `server/internal/character/xp.go::ensureProgress` currently defeats that model by allocating missing progress. `NewDefaultSkills` also currently allocates every skill, although production loading starts from base stats and applies stored rows. Final production initialization uses an empty skill set. Only the explicit qualifying unarmed-hit path may create missing Unarmed; instructor completion is the only path here that creates any of the eight taught skills.

`character.CalculatePlayerFinalBattleStats` reads learned skill level plus equipment skill bonuses. Change the helper so nil progress yields effective level zero regardless of bonus. Flat `DefenseBonus`, `AttackPowerBonus`, attack range, and shield-specific block/dodge tradeoffs still apply.

`server/internal/character/quest.go` stores quest status, timestamps, and ordered requirement progress. `server/internal/questflow/service.go` currently plans one sequential NPC increment. Expand it into pure matching over all facts produced by one action. The operation validates the entire fact bundle, deep-copies its journal input, performs every mutation on the copy, validates the result, and returns the candidate journal plus detached applications. Callers assign that candidate only on success, so any error leaves the complete original quest journal unchanged. This is journal failure atomicity, not whole-gameplay rollback: position/timestamps, HP, XP, monster death, loot, Running awards, and any other already-resolved movement or combat effects remain applied. A fact is a server-observed consequence such as “matching axe dealt positive damage,” “that attack killed the monster,” “0.4 units of movement were accepted,” or “enemy attack was dodged.” Facts are not browser messages, persistence events, or database rows.

Movement is accepted in `world.State.UpdatePlayerPosition` under the world lock. Establish `LastPositionUnix` during authenticated world entry, then count only accepted old-to-new Euclidean distance. Rejected moves, corrections, zone-transition placement, dead-player attempts, and arbitrary initial jumps count zero. Preserve a per-requirement fractional count so small movements eventually become whole quest units. Preserve a separate post-learning Running remainder for XP, always in `[0,100)` and always zero while Running is unlearned. `transport.Server` calls the movement entry point with its immutable `s.Content`; the locked movement code calls the pure, non-locking questflow operation and assigns its returned journal before releasing that same lock.

The game loop in `server/internal/transport/gameloop.go` calls monster attacks and player auto-attacks. Combat already mutates state under the world lock and returns outcomes. The server passes `s.Content` explicitly into both combat entry points; this is borrowed read-only access, not registry ownership. Extend one authoritative action to collect all facts, call the pure non-locking questflow helper before releasing the existing lock, assign the returned candidate journal only on success, and return one final application per quest. Never call a public lock-taking `State.ApplyPlayerQuestActionFacts` from movement or combat while they hold the mutex. A killing weapon hit therefore yields hit plus kill changes atomically.

Quest acceptance remains a browser intent `{requestId, questId, npcId}`. The handler validates request shape, player identity, range, and that the named NPC owns the quest, then calls a world mutation. Under the world lock, that mutation first returns canonical state for an existing quest; only a new acceptance evaluates the one-current-lesson rule before adding the quest and missing eligible equipment. Completion validates giver/range/ready status and calls a world mutation that marks completed, grants configured XP, and calls `LearnSkill` only when the definition has a nonempty learned-skill reward. Neither path calls Supabase. In-memory status checks make repeated commands no-ops with canonical responses.

The Character summary endpoint performs token-backed authorization and then reads the live world player, so it can show unsaved state. The Character Menu loads this summary when it opens; it does not maintain a dedicated continuously projected quest or skill-progress cache. Acceptance and completion responses still carry the direct result needed to finish dialogue and present grants/rewards, but ordinary non-leveling progress emits no dedicated quest/skill-progress message and triggers no summary reload. An actual `skill_level_up` keeps its existing Character/Magic summary refresh in this ExecPlan. Existing scene/player envelopes continue to use their broad `PlayerSnapshot` during this feature and may incidentally carry skill XP.

At initial entry, `world_snapshot.payload.player` is the scene-facing player snapshot and `world_snapshot.payload.quests` is the separate authoritative `QuestJournalSummary` with `activeQuests` and `questHistory`; the payload is not one full runtime-character object. The game scene derives `hasFirstQuest` with `[...quests.activeQuests, ...quests.questHistory].some(quest => quest.questId === Quest1ID)`, which covers active/ready entries and completed history, then passes only the boolean into `RookGuardStageTwoController.applyWorldSnapshot(zoneId, hasFirstQuest)`. The client removes its journal-copy methods (`replaceJournal`, `quest`, `upsertQuest`, and `applyProgressed`). A small quest command controller remains for request IDs, accept/complete sends, pending state, timeouts, and correlated or late responses; it does not decide quest progress.

The Stage 2 map has no monsters. Production content nevertheless offers all seven combat quests. Tests construct deterministic monsters through existing test controls. Do not add Stage 2 monster spawns, respawning, death recovery, temporary completion shortcuts, availability warnings, or abandonment.

The working tree may contain unrelated user changes during implementation. Inspect and preserve them. Never reset, discard, or recreate unrelated files wholesale.

## Plan of Work

### Milestone 1: Establish explicit learning and atomic runtime action facts without activating the feature

This milestone adds the domain vocabulary and pure rules while leaving existing live quest persistence and instructor visibility unchanged. At its end, tests can model every lesson and reward, but production still follows its prior runtime behavior until the save boundary is ready.

Add `server/internal/content/skill.go` to centralize the skill ID strings that already exist across the database, character model, items, and combat code. Define the general `SkillID` constants `running`, `dodging`, `blocking`, `unarmed_combat`, `axe_fighting`, `sword_fighting`, `club_fighting`, `distance_fighting`, `shield`, and `magic`; do not invent new persisted values. Provide `Valid`, stable ordered `AllSkillIDs`, and explicit mapping from existing `WeaponSkillType` to `SkillID` through `SkillIDForWeaponSkill`; no reverse mapping is required. A general ID is still required because `WeaponSkillType` does not represent Running, Shield, Blocking, or Dodging and cannot type quest rewards or protocol payloads.

Add `SkillProgress`, `HasLearnedSkill`, and idempotent `LearnSkill` in `server/internal/character`. Do not add a default or innate-skill constructor: an empty `Skills` value is valid. At this stopping point, keep the old XP allocation path only as explicitly temporary behavior; final removal happens in Milestone 4 when every live producer is migrated. Test the new helpers independently, including invalid IDs, empty skills, and preservation of existing higher progress.

Extend `server/internal/content/quest.go` with requirement types `weapon_hits`, `monster_kills`, `distance_traveled`, `incoming_hits`, `successful_blocks`, and `successful_dodges`; optional required skill ID where relevant; acceptance item IDs; and completion learned-skill ID. Quest 1 may have an empty learned-skill reward. Every instructor quest requires one valid nonempty learned-skill reward. Definitions must deep-copy new slices and reject invalid skills/items/counts, wrong qualifiers, and instructor quests without exactly one final return. Do not add an acceptance-availability field or prerequisite-warning model.

Add the pure, non-locking operation `questflow.ApplyActionFacts(registry, journal, facts)`. Treat the supplied journal as immutable: validate the original journal and the complete nonempty fact bundle before mutation, deep-copy every quest and nested requirement slice, apply every matching incomplete non-return requirement to the copy, clamp counts, union changed requirement IDs, validate the complete candidate, and return the candidate journal plus at most one final application per affected quest.

A valid fact bundle is exactly one of four closed forms. A movement bundle contains one `distance_traveled` fact with finite `Distance > 0` and no skill or NPC fields. A player-attack bundle contains exactly one `weapon_hit`, optionally paired with exactly one `monster_kill`; both facts carry the same valid `WeaponSkillType`-mapped `SkillID`, and a kill without its hit is invalid. A monster-attack bundle contains exactly one of `incoming_hit`, `successful_block`, or `successful_dodge` with no qualifiers. An NPC bundle contains exactly one `npc_interaction` naming a trimmed, registered NPC ID and no other fields. Reject empty bundles, unknown fact types, duplicate types, cross-family mixtures, NaN/infinite/zero/negative distances, unknown skill or NPC IDs, mismatched hit/kill skills, and any irrelevant populated field.

An NPC interaction advances every incomplete `talk_to_npc` requirement whose target matches that NPC, including Quest 1's Crys objective. It advances `return_to_quest_giver` only when the NPC is that quest's giver and all earlier requirements are complete; Crystal before Crys therefore cannot finish Quest 1, Crys advances its talk objective once, and the following Crystal interaction advances the return. If any validation or application step fails, return an error without changing the supplied journal; callers “commit” a successful result only by assigning `player.Quests = updatedJournal` under their existing world lock. Leave the existing Quest 1 operation untouched in this milestone; Milestone 2 migrates Quest 1 to the new operation and then removes the old path instead of building compatibility wrappers around both. `ValidateProgressSnapshot` accepts concurrent non-return counts but rejects an early return, status/count mismatch, or malformed timestamps; action validation, which has both old and new state, rejects decreases.

Add a runtime-only `PartialCount float64` to distance requirement progress. Require `0 <= PartialCount < 1`, preserve it through copies and the final save snapshot, and clear it when complete.

Run from `server/`:

    go test ./...

Acceptance: pure tests prove explicit learning, every requirement fact, all four valid bundle forms, one atomic hit-plus-kill journal update, distance fractions, concurrent objectives, early-return rejection, completed no-ops, and different-giver concurrency. Invalid-bundle tests cover every rejected shape above. For every error class, compare the original journal deeply before and after the call and prove it is unchanged; a successful call returns independent nested slices rather than aliasing the input, and each returned `EventApplication` is independent from both the supplied journal and the returned candidate journal. Existing Quest 1 tests remain unchanged because it still uses its old operation at this stopping point. No instructor is reachable and no production behavior changes yet.

### Milestone 2: Make save-and-leave the sole quest durability boundary

This milestone establishes the complete snapshot before instructors become reachable. At its end, existing Quest 1 accepts, progresses, completes, rewards, saves, and reloads through in-memory mutations plus the one full save-and-leave transaction. No gameplay quest command calls a database write.

Create `supabase/migrations/20260722130000_save_and_leave_quest_journal.sql` and `supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql`. Never edit earlier migrations. This is a pre-player development migration: it may rebuild or clear incompatible quest-table data, and no upgrade-preservation harness is required.

Add `characters.running_distance_remainder double precision not null default 0` with finite `0 <= value < 100` validation. Runtime/registry validation additionally requires this value to equal zero when Running is unlearned. Add `character_quest_requirements.partial_count double precision not null default 0` with finite `0 <= value < 1` validation. Rows retained through the development migration receive zero defaults.

Replace the old callable `save_runtime_character_state` signature with exactly these required, non-defaulted arguments in order: `p_character_id uuid`, `p_zone_id text`, `p_position_x double precision`, `p_position_y double precision`, `p_level integer`, `p_current_experience integer`, `p_current_hp integer`, `p_current_mana integer`, `p_magic_specialization_points integer`, `p_running_distance_remainder double precision`, `p_skills jsonb`, `p_equipment jsonb`, `p_inventory jsonb`, `p_elemental_marks jsonb`, `p_magic_paths jsonb`, `p_learned_magic_marks jsonb`, and `p_quests jsonb`. The Go payload always sends every collection, using `[]` rather than `null`, so no omitted/defaulted argument can erase stored state. Because changing arguments creates a PostgreSQL overload, explicitly revoke and drop the old 15-argument full-save signature in this new migration before creating/granting only the new 17-argument function. pgTAP queries `pg_proc` to prove the old signature is absent and exactly one new signature exists, then proves only `service_role` can execute it while `public`, `anon`, and `authenticated` cannot. Apply this migration only while the matching Go server is stopped; deployment is a maintenance cutover, not a rolling release.

The quest payload contains quest ID, status, accepted/completed timestamps, declared requirement count, and ordered requirements containing ID, current/required counts, sequence index, and partial count. Go encodes non-null timestamps as UTC RFC3339 strings; SQL parses them as `timestamptz`, requires `accepted_at`, permits `completed_at` only for completed status, and accepts JSON `null` otherwise. SQL rejects malformed arrays, duplicates, invalid bounds/order, timestamp/status mismatch, a nonzero final ordered return while any earlier row is incomplete, active quests with every row complete, ready/completed quests with incomplete rows, orphan rows, and any completed requirement whose `partial_count` is nonzero. It also validates durable scalar bounds, finite coordinates, and `0 <= running_distance_remainder < 100`. Both validation layers enforce the semantic invariant: Go checks learned Running in the runtime model, while SQL inspects `p_skills` and rejects a nonzero remainder unless exactly one valid `running` skill row is present. Go's registry-aware layer additionally proves the final quest row is actually the definition's return; SQL enforces the generic final-row gate. The function deletes and rebuilds this character's child and parent quest rows inside the same transaction as all other durable collections. Test the final schema and transactional replacement directly; do not spend this ExecPlan building an in-place preservation test for disposable development data.

Add one central registry-aware `ValidateRuntimePlayerSnapshot(registry, player)` (exact package/name may follow local ownership) that rejects unknown quest, requirement, item, skill, and magic references and mismatches runtime quest metadata against immutable content. It also requires a finite Running remainder in `[0,100)` and exactly zero while Running is unlearned. Do not add the separately considered cross-field rule that a loaded completed instructor quest must imply its reward skill is present; normal completion still creates both, while inconsistent development data remains disposable. Call the validator on the detached snapshot before persistence. Refactor `buildSaveRuntimeCharacterStatePayload` to return `(payload, error)` and perform serialization/structural validation without silently filtering: reject blank IDs, duplicate inventory IDs, nonpositive quantities, incompatible equipment shape, invalid skill progress, negative or nonfinite character values/remainders, and malformed quest rows. An empty learned-skill collection is valid only with zero Running remainder. The builder does not independently rediscover injected content registries. Preserve deterministic collection order and serialize an empty journal and every other empty collection as `[]`, never `null`. Load both remainder fields from Supabase and reject invalid stored values rather than normalizing them. Test the registry-aware and structural layers separately. Rewrite `supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql` for the final schema: replace its old service-role grant expectation and functional calls to the three now-dormant quest RPCs with revocation assertions plus direct Quest 1-compatible row fixtures/full-save coverage, and update every full-save call/signature assertion to the new 17-argument contract. Test files are not applied migrations and must describe the final schema after the full migration chain; Go tests now own Quest 1 acceptance/progression/completion behavior.

Move acceptance, NPC progression, and completion into world-owned in-memory mutations under the world lock. For a new quest, acceptance checks same-giver busy state and missing eligible items; it assigns server timestamps and returns canonical progress plus newly granted item summaries. For an existing quest, it returns canonical state and an initialized empty grant slice. NPC interaction applies its action facts and returns canonical applications for dialogue resolution. Completion permits only ready-to-completed, awards the definition's character XP, and calls `LearnSkill` only for a configured nonempty learned-skill reward. Its result distinguishes canonical reward state from effects applied by this invocation: first instructor completion reports `NewlyCompleted=true`, applied reward XP 25, and the canonical learned-skill summary with `NewlyLearned=true`. For canonical state produced by that normal completion path, replay reports `NewlyCompleted=false`, applied reward XP 0, and the same current learned-skill progress with `NewlyLearned=false`. This lets a client recover its Running movement level after a lost response without presenting or applying another grant/reward. Because this plan deliberately does not validate completed instructor quests against learned skills on load, inconsistent disposable development state has no learned-skill replay guarantee. Inject or pass `time.Time` into timestamped mutations so idempotency and status-transition tests do not depend on wall-clock timing. Preserve Quest 1's existing XP reward with no skill-learning call, and add a regression proving that completion succeeds without a learned-skill reward.

Every result from the quest mutations introduced or changed in this milestone is a detached value before the world lock is released. Deep-copy `QuestAcceptanceResult.Progress.Requirements`, `GrantedItems`, `QuestCompletionResult.Progress`, every nested collection and skill pointer in `QuestCompletionResult.Player`, `LearnedSkill`, and every `EventApplication` including its nested requirements and changed-ID slice. An application must alias neither the candidate journal assigned into the live player nor any sibling result. Apply this rule to first execution and replay. Tests mutate every nested returned value after each call and prove `State.PlayerCopy` and all sibling results remain unchanged.

Refactor `handleAcceptQuest`, `handleInteractNPC`, and `handleCompleteQuest` to call those mutations and never call persistence. Migrate Quest 1 to `ApplyActionFacts`, remove its old transition path, and retire the existing `quest_progressed` outbound message and client handler. After applying an NPC return fact, `handleInteractNPC` resolves and sends the authoritative resulting dialogue; no separate quest-progress message is needed. Acceptance and completion keep their explicit correlated result messages. Remove `transport.CharacterQuestStore`, `Server.QuestStore`, pending quest-persistence markers, quest-store construction from `server/cmd/game-server/main.go`, and the write-side `SupabaseQuestStore` adapter/tests while retaining `loadQuestProgress`. In the new migration revoke `service_role` execution on `accept_character_quest`, `advance_character_quest_requirement`, and `complete_character_quest` in addition to their existing browser-role revocations; leave physical function removal to the future persistence cleanup plan.

In `handleSaveAndLeaveWorld`, first detach/remove the player under the world lock so no later gameplay mutation can change that snapshot. While retaining the client/session binding, run registry-aware and structural validation against that exact detached full snapshot, then save it. On any validation or RPC failure—including a timeout whose database outcome is unknown—reattach that same snapshot and retain the binding; on confirmed success, release the binding. This protects the detached in-process snapshot but does not order database requests. The existing UI may allow another attempt, but neither code nor documentation may claim that a later successful retry makes the older indeterminate call safe or conclusively establishes the newest durable state. Test a gameplay mutation racing save initiation and prove the snapshot sent is exactly the detached state that passed validation, with the mutation either wholly before detachment and included or wholly after detachment and rejected. Do not add CAS/revisions in this ExecPlan.

Tests must prove no persistence capability is invoked on accept, interaction, or completion; exactly one full saver call occurs on save-and-leave; the saver payload contains Quest 1 and the complete durable projection; an empty journal serializes as `[]` and a fresh character saves; a definitely failed save reattaches unchanged live state; repeating the exact same snapshot with no overlapping save is semantically idempotent; save/reload retains active, ready, and completed journals; accepted equipment and completion reward persist together with their quest; and unexpected disconnect calls no saver. Add a deterministic Running-remainder persistence round trip: a player with learned Running and remainder 25 reloads with exactly 25. The 74+1 gameplay continuation is added in Milestone 4 after Running awards exist. Reject a remainder of 100 and every nonzero remainder while Running is unlearned at both Go and SQL layers; pgTAP calls the full-save function with nonzero remainder and no `running` entry in `p_skills` and proves the whole transaction rolls back. pgTAP also proves the three dormant quest-write RPCs are not executable by `service_role`, the exact full-save signature/privileges above, the Running numeric bound, and rejection of nonzero partial count on a completed requirement. Separate failure layers: malformed runtime state is rejected before any RPC call, while a direct pgTAP call with a late-invalid collection or quest row proves the SQL transaction rolls back already-attempted character, inventory, skill, and quest replacements. Grant-to-equip-before-save must work with the existing temporary in-memory item instance ID, and reconnect may replace it with the database-generated instance ID without losing the equipped item or creating a duplicate; compare semantic item/quantity/equipment state rather than database-generated inventory UUIDs. No test may claim to resolve ordering after an indeterminate RPC.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    supabase db start
    supabase db reset
    supabase test db supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql
    supabase test db supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql
    supabase stop

Acceptance: Quest 1 remains behaviorally correct while online, creates no quest write request until save-and-leave, and survives reconnect only after that save. SQL proves journal, inventory, skills, XP, magic, and remainders commit or roll back together. A fresh character round-trips with zero learned skills, and a later learned Unarmed row round-trips without special persistence treatment.

### Milestone 3: Build instructor content and live presentation without world activation

This milestone creates all content, protocols, and client presentation while keeping instructors absent from runtime placement. At its end, fixture tests can render and interact with every instructor state, but no player can reach unfinished gameplay before Milestone 4.

Refactor every quest-dialogue NPC to reference a `QuestDialogueGroupDefinition`, even when it owns only one quest. Keep quest-specific active, ready, and completed state in the existing `DialogueSetDefinition`; each set still names exactly one quest. A group owns one giver, stable ordered `LessonSetIDs`, an offer dialogue, and an all-completed dialogue. Store groups and sets in separate `DialogueRegistry` maps, expose defensive-copy `Group(id)` and stable ordered `Groups()` accessors alongside existing `Set`/`Sets`, and change construction to `NewDialogueRegistry(dialogues, sets, groups)` with the top-level `NewRegistry` passing all three collections. Extend `copyDialogueDefinition` to deep-copy `Navigation`, `Action`, and the nested `Action.SuccessPageIndex` value rather than retaining caller-owned pointers. Validate that all referenced sets/dialogues exist, every lesson quest belongs to the group's giver, IDs are unique, and each quest-dialogue NPC references exactly one group. Mutation-after-construction and mutation-after-`Get` tests must prove neither group slices nor nested choice/action/navigation pointers can change later resolution.

Choose authored all-in-one group offer pages rather than runtime concatenation. For a multi-lesson group, `QuestDialogueGroupDefinition.OfferDialogueID` references one `DialogueDefinition` whose page 0 is the selection, whose next pages are the stable lesson details in `LessonSetIDs` order, and whose final page is the shared post-acceptance confirmation. Every member set keeps its existing `OfferDialogueID` field for structural compatibility but must point to this same group offer dialogue; the group resolver, not an individual set, selects it when no lesson is current. Navigation indices therefore address one immutable page array and require no runtime remapping. Registry validation proves that each page-0 lesson choice names the corresponding member quest and targets that quest's detail page; that detail contains exactly one `accept_quest` action for the same quest whose validated `SuccessPageIndex` targets the shared final confirmation; its explicit Back choice returns to page 0; and the shared confirmation has `AllowBack=false`. It also validates all indices are in range and no cross-group quest appears.

At interaction time, resolve one current active/ready lesson first and use that lesson set's active/ready dialogue. Otherwise resolve the authored group offer dialogue, removing only page-0 choices for completed lessons while retaining the stable detail pages and indices. Selecting a remaining skill navigates locally to its detail/requirements page; that page sets `AllowBack=false` to suppress the modal's sequential previous-page Back button and instead provides an explicit `Accept lesson` semantic action plus a navigation choice labeled `Back` targeting selection index 0. The shared post-acceptance confirmation also sets `AllowBack=false`, so a successful Axe acceptance cannot navigate backward into Club, Sword, or any other lesson detail. When every lesson is completed, resolve the group's all-completed dialogue. The browser never decides lesson availability. Reject malformed journals with multiple current quests for one group. Extend authenticated world-entry validation to reject a loaded journal with more than one active/ready quest from the same immutable giver before installing the player.

Preserve the Gateway Crystal's current visible behavior by wrapping it in a one-entry group whose group ID may equal the existing `DialogueSetIDRookGuardGatewayCrystal`; separate registry maps make that unambiguous. Keep the Crystal NPC's `InteractionContentID`, sole dialogue-set ID, page IDs, text, actions, and automatic interaction behavior unchanged. For every one-quest group, the group offer/all-completed IDs equal that set's existing offer/completed IDs, and resolution delegates directly to the set's offer/active/ready/completed flow without adding a selection page. The Ranged group therefore uses `rookguard_distance_fighting_initiation_completed` as its `AllCompletedDialogueID`, not a second `rookguard_ranged_weapons_instructor_all_completed` definition.

Interaction-resolution matrix tests cover every unaccepted lesson becoming a navigation choice followed by its explicit `accept_quest` detail-page action, successful action routing to the one shared confirmation page with `AllowBack=false`, failed action remaining on the same detail page, invalid/cross-group navigation or success-index rejection, explicit detail-to-selection Back navigation, completed lessons disappearing from selections without changing remaining page indices, active and ready lessons resolving their corresponding dialogue, completed Running exposing Shield as an ordinary selectable lesson, and all-completed text appearing only after every lesson in that group is completed. Multi-lesson modal regression coverage proves the confirmation renders no automatic Back control and cannot enter another lesson. A content test asserts the exact Ranged group/set offer and completed IDs. Crystal regression tests compare its pre/post-refactor resolved pages and actions and prove it has no new selection page.

Add all eight exact quest definitions and four NPC definitions from `Artifacts and Notes`. Use one shared active-dialogue template/builder that lists the currently actionable unfinished objectives, but instantiate eight separate `DialogueDefinition` values so each has its own `<quest_id>_active` ID and correct instructor speaker. Add one ready dialogue per lesson and role-specific group offer/all-completed copy. Extend the existing dialogue placeholder resolver without removing `{{currentObjective}}`: add `{{currentObjectives}}`, `{{questTitle}}`, and `{{skillName}}`, reject every unknown or unused replacement, and validate which variants may use each key. Build `currentObjectives` deterministically from quest-definition order. While any non-return objective is incomplete, include every incomplete non-return objective; after they all complete, include only the final return. For each entry, trim its trailing period, append ` (current/required)`, join entries with `; `, and append one final period. Thus Axe at 3 hits/1 kill renders `Land 20 damaging hits with an axe (3/20); Defeat 5 monsters with an axe (1/5).` Ready resolution supplies the immutable quest title and canonical skill display name. Add procedural labeled-circle instructor rendering branches to `NPCSceneController`: bronze/red for Melee, green for Ranged, blue for Essencial, and violet for Effective Combat. Reuse the existing dark outline/readable-label conventions, but do not add the four placements yet. Unknown visual IDs retain the conspicuous fallback.

Extend information topics with optional `ParentTopicID`, validate one-level parents/cycles/order, and construct the new Crys Skills hierarchy from `Artifacts and Notes` in fixture/alternate-registry tests. Keep the production default Crys Skills content unchanged in this milestone so it does not advertise unplaced instructors. Update protocol and shared TypeScript types. `InformationDialogueModal` shows roots, child buttons, and Back-to-Skills navigation from one local payload. Automate pure hierarchy/selection state; verify focus restoration, ARIA, modal replacement, reset, and responsive layout manually because the repository has no DOM harness and this plan adds no browser-test dependency. Server content tests assert the exact future root/child order and canonical text, the action-discovered Unarmed rule with 5 XP, absence of Magic, and “Once learned” Shield wording.

Add protocol fields for acceptance granted items and completion learned-skill projection. The Go protocol builder always initializes `QuestAcceptedPayload.GrantedItems`, so no-item acceptance and replay encode `"grantedItems":[]`, never `null`; the TypeScript field remains a required non-null array. A content choice still has exactly one semantic kind: `Action` or `Navigation`. A navigation choice resolves to no action plus required `nextPageIndex`. An action choice resolves to its action and, when `DialogueActionDefinition.SuccessPageIndex` is configured, also carries that validated index so `ConversationModal` routes only after the command succeeds. TypeScript represents those two local variants explicitly. Map the server-authored `nextPageIndex` into each `ConversationChoice`. `NPCController.onChoice` returns success without sending a quest command for navigation, allowing `ConversationModal` to change pages locally; for an action it sends the existing accept/complete command and returns true only on success, after which the same modal uses the configured success page. Change the completion failure copy to `The quest could not be completed. Please try again.` because completion no longer saves. These are server-authored response data; no browser payload may contain requirement counts, reward XP, learned skill IDs, granted item IDs, or arbitrary navigation targets. Do not add `quest_progress_updated`, `skill_progress_updated`, a local journal overlay, or a repository-wide closed-message-union refactor. Existing general unknown-message handling remains outside this feature.

Extend `client/src/shared/types.ts::QuestRequirementType` with `weapon_hits`, `monster_kills`, `distance_traveled`, `incoming_hits`, `successful_blocks`, and `successful_dodges`, retaining `talk_to_npc` and `return_to_quest_giver`. Serialization/type tests cover all eight values and prove `grantedItems` is an array for Running acceptance and for an idempotent acceptance replay.

Reduce `QuestController` to quest-command coordination: request ID creation, accept/complete sends, pending operations, timeout cleanup, and its existing correlated or late response delivery to dialogue-facing callbacks. Remove its journal replica and the methods `replaceJournal`, `quest`, `upsertQuest`, and `applyProgressed`. Do not add a new acceptance/completion disposition return consumed by `GameClient`, and do not claim exact duplicate WebSocket-delivery presentation suppression in this ExecPlan; broader presentation ownership is deferred. On initial `world_snapshot`, derive `hasFirstQuest` by searching both `payload.quests.activeQuests` and `payload.quests.questHistory` for Quest 1, then call `RookGuardStageTwoController.applyWorldSnapshot(zoneId, hasFirstQuest)`; do not query `QuestController` for presence and do not reopen the Crystal when Quest 1 is already accepted, ready, or completed. Make every Character Menu open request a fresh summary from `CharacterSummaryHandler`, which reads the live world player after authorization. Ordinary non-leveling progress, acceptance, and completion do not automatically refresh an already-open Character Menu; closing and reopening retrieves the authoritative state. Preserve the existing summary refreshes when `skill_level_up` is received. Any non-nil `LearnedSkillSummary` for Running reconciles the scene monotonically to `LearnedSkillSummary.Progress.Level`, even when a timed-out completion is replayed with `NewlyLearned=false`; use that flag only to suppress duplicate “learned” presentation for a new replay command. Test world snapshots with missing/active/ready/completed Quest 1, existing command timeout/correlation/late-response behavior without a journal, zero dedicated ordinary-progress messages and zero ordinary non-leveling progress-triggered summary loads, one load per menu open with latest live state, and no duplicate item/reward/learning presentation when the server handles a replay command and returns its non-new flags. Add the exact recovery case: completion mutates live state but its response times out, a new completion request returns canonical Running with `NewlyLearned=false`, the scene still reconciles from level 0 to the returned progress level, and no second reward or learned notification appears. Do not add an exact duplicate-delivery presentation test.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Acceptance: default content contains Quest 1 plus eight acceptable lesson definitions, two existing runtime placements, four unplaced instructor definitions, exact rewards/equipment, universal quest-dialogue groups, and a behavior-compatible one-entry Crystal group, while production Crys still exposes its pre-feature text. Multi-lesson fixtures prove selection → detail → explicit acceptance → confirmation without automatic Back, plus the authored detail-to-selection Back navigation. The one-entry Ranged group reuses its sole set's exact offer/completed IDs. Alternate-registry/payload tests prove the exact future Crys hierarchy and fixture client tests show the four instructor visuals. Ordinary non-leveling progress causes zero Character summary-loader calls and sends no dedicated progress message; existing `skill_level_up` refreshes remain permitted.

### Milestone 4: Wire validated gameplay outcomes into in-memory quest progression and activate the instructors

This milestone turns the fully supported content on. At its end, all eight lessons are acceptable in the live chamber, Running works end to end there, and deterministic tests prove all combat paths.

Remove `ensureProgress` and the temporary XP compatibility behavior. Migrate every character-initialization caller from `NewDefaultSkills` to an empty `Skills` value (or a plainly named empty constructor only if one is structurally necessary), update tests that need learned skills to construct them explicitly, then remove `NewDefaultSkills`. Every ordinary award function no-ops when its target is nil and preserves existing behavior for learned skills, including Magic specialization points.

Add one explicit Unarmed acquisition path to the authoritative player-attack outcome. If the player has no equipped weapon, the attack is classified explicitly as Unarmed Combat, and it deals positive damage, call an idempotent helper that learns missing Unarmed at level 1 and awards the standard 5 XP from that same action. This helper replaces the ordinary weapon-XP call for that action rather than running in addition to it, so the first qualifying hit produces exactly 5/50, not 10/50; subsequent qualifying hits use normal learned-skill XP behavior. Missed, dodged, blocked, zero-damage, and armed attacks do not learn Unarmed. Unknown or blank `WeaponSkillType` values return no mapping and must never fall through to Unarmed. Test those negative cases and prove that a previously learned higher Unarmed value is never reset.

At the same activation boundary, change `effectiveSkillLevel` so nil progress returns zero even when equipment supplies a named-skill bonus. Test that flat Wooden Shield defense remains but its `Shield +1` contributes only after Shield is learned, and apply the same rule to every equipment skill-bonus field.

Set `LastPositionUnix` to the server binding time for both authenticated and legacy/dev world entry rather than leaving it zero. Server snapshot placement and zone transitions establish position and a fresh timestamp baseline but award zero distance. Change the transport call to `s.State.UpdatePlayerPosition(..., s.Content)`: `transport.Server` owns the immutable registry, while movement borrows it explicitly. `State.UpdatePlayerPosition` already owns the world lock; after every movement validation passes, it computes accepted distance, calls the pure non-locking `ApplyActionFacts`, assigns the returned candidate journal only on success, and updates learned Running remainder/XP before releasing that same lock. It must not call the public lock-taking quest mutation from inside this critical section. A questflow error leaves the complete journal unchanged but does not undo the accepted position/timestamp or Running remainder/XP effects; report it as an internal quest-progression failure rather than claiming that movement was rejected. Support multiple 100-unit awards in one valid movement and normalize the remainder to `[0,100)`. Pre-learning movement leaves the skill remainder exactly zero. Return detached runtime applications and the optional skill-level change needed by transport; do not emit dedicated quest or non-leveling skill-progress messages. Add an automated regression in which authenticated Stage 2 entry establishes a nonzero baseline and an immediate oversized first movement packet is rejected with correction while adding zero quest distance, Running remainder, and Running XP. Complete the cross-milestone persistence behavior test here: load learned Running with the Milestone 2 remainder of 25, apply 74 accepted units and observe no XP plus remainder 99, then apply one more accepted unit and observe exactly +5 XP plus remainder 0.

Change the game-loop calls to `combat.ProcessPlayerAutoAttacks(s.State, s.Content)` and `combat.ProcessMonsterAttacks(s.State, s.Content)`. As with movement, `transport.Server` owns the registry and combat borrows it read-only. Both combat processors already hold the non-reentrant world mutex, so they collect facts, call the pure non-locking `ApplyActionFacts`, and assign the returned journal within their existing critical section; they never re-enter a public lock-taking State method. One positive matching player hit yields a weapon-hit fact and, if it kills, a monster-kill fact in that single call. Monster dodge yields only dodge, block yields only block, and a connected branch yields incoming-hit even at zero final damage.

Introduce a non-global combat roll interface equivalent to `type RollSource interface { Float64() float64 }`. Keep the production entry points above as wrappers using normal randomness, and delegate to the same internal processors that accept the roll source. Package tests pass a queued fixed-roll source into those processors to force dodge with the first roll, block after a failed dodge, connection after failed dodge/block, exact positive damage, and killing damage. Feed the source through both defensive resolution and rolled-damage calculation. Do not use mutable package-global overrides or change production probability caps.

A world test for a killing matching attack must observe one final detached runtime application containing both hit and kill requirement IDs and their final counts, never a hit-only intermediate state. Inject a questflow validation failure in movement and each combat producer and prove two facts together: the player's original nested journal remains byte/deep equal, while the already-resolved position/timestamp, HP, XP, monster death/loot, Running award, or other applicable gameplay effects remain applied. A questflow failure is an internal quest-progression failure and does not roll back or relabel the resolved combat action as rejected.

Replace boolean-only level-up results with an optional `SkillLevelChange{SkillID, Level}` captured while the world mutation lock is held. Carry it through player weapon/Unarmed combat, Shield/Blocking/Dodging outcomes, direct Magic and status-effect awards, and Running movement so notification code never has to infer which skill changed after the fact. Extend the existing `skill_level_up` message to carry that canonical `skillId` and authoritative resulting `level`. Emit it only when an award actually raises a skill level; a 5/50 Running award sends nothing. The client uses the payload to update the scene's Running level for movement prediction and retains the existing level-up presentation and Character/Magic summary refresh behavior. Other skills need no new scene handling and appear through the refreshed or next-opened Character Menu summary, although unchanged legacy broad player snapshots may incidentally contain their progress. Removing those existing level-up-triggered summary requests is deferred. A single action that crosses several thresholds for one skill emits one final message with the resulting level. Tests cover weapon/Unarmed, all defensive skills, Magic direct/status-effect, and Running identity propagation.

Add the four runtime placements and activate the canonical Crys Skills hierarchy in the production registry in the same change, so its instructor text never precedes the instructors it describes. Update world tests to require exactly six Stage 2 NPCs at the approved positions, non-overlap, walkability, deterministic copies, and no map changes. Acceptance transport tests use production content to prove every lesson succeeds, each equipment mapping is exact, the same-giver busy rule and different-giver concurrency hold, repeated commands are idempotent, and state never leaks across players.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...
    go test -race ./internal/questflow ./internal/world ./internal/combat ./internal/transport

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Acceptance: the live server offers all eight lessons, keeps their progress in the runtime player, gates return, learns Running once, awards 5/50 at 100 post-learning units without a dedicated progress message or summary refresh because no level was crossed, and performs no save until save-and-leave. A later actual `skill_level_up` retains the existing summary refresh. A fresh Character Menu load shows current progress. Deterministic tests complete all seven combat lessons through real movement/combat/world paths.

### Milestone 5: Validate the complete feature and document the durability boundary

Run every command and manual scenario below. Update all living sections with timestamps and evidence. Do not call the work complete merely because compilation passes.

Update `docs/architecture.md` to describe memory-authoritative online quests, one atomic full save-and-leave snapshot, Character Menu reads from live server state, and the absence of online checkpointing. State explicitly that “atomic” describes the fields within one committed database transaction, not ordering among overlapping requests: after a timed-out/connection-lost save, a later successful save does not prove an older in-flight request cannot commit stale state. Update `docs/development.md` with the Running walkthrough, the fact that current Stage 2 naturally completes only Running, the save requirement, and explicit unexpected-disconnect/crash/indeterminate-save limitations. Name a future “Durable Online Quest Progress and Session Recovery” ExecPlan for checkpoints, save revisions and ordering, session epochs/quiescing, acceptance/completion reconciliation, physical removal of the now-revoked legacy quest RPCs, unexpected-disconnect saves, autosave, version-checked CAS saves or a reward ledger, and multi-process ownership. Also name a separate later protocol/performance cleanup for narrowing broad world/join/move/character-level player snapshots and removing the existing `skill_level_up` summary refreshes; this feature promises no new dedicated ordinary-progress messages, not total absence of skill XP from every legacy envelope or all level-up-triggered loads. Exact duplicate-response presentation ownership is also deferred rather than added to the quest command controller here.

Use source assertions to prove the browser cannot submit progress/reward fields, production contains no Stage 2 monster path, no gameplay handler calls the old quest store, and ordinary non-leveling progress does not refresh the Character summary. The assertion must permit the existing `skill_level_up` summary refresh. Searches must exclude intended test fixtures and allow instructor visual IDs only in `NPCSceneController`/shared fixtures.

Acceptance is the complete `Validation and Acceptance` section below, including local SQL, server/client gates, a successful fresh Running flow, save/reconnect persistence, deliberate unsaved-loss observation on a disposable character, Crys hierarchy, all eight production acceptance paths, and simulated combat quests.

### Work explicitly deferred to future ExecPlans

Do not implement mid-session quest database writes, checkpoint thresholds, background flush workers, unexpected-disconnect saves, session epochs, quiescing, mutation fences, acceptance receipts, completion reconciliation, ordered indeterminate-save recovery, snapshot CAS/versioning, reward ledgers, generalized autosave, durable gameplay event logs, multi-process coordination, distributed locks, narrowing legacy world/join/move/character-level player snapshots, removing existing `skill_level_up` summary refreshes, a new acceptance/completion disposition handoff or exact duplicate-delivery presentation framework, quest abandonment/reset, generic environmental prerequisite graphs, Stage 2 monsters/spawns/respawning, player death/recovery, hunting-area expansion, custom NPC art, personal instructor lore, item trading, Magic acquisition, a repository-wide DOM/browser harness, or generated runtime protocol schemas.

Do not add temporary combat shortcuts, hidden quest-only combat modifiers, prerequisite warnings, or availability gates. Later content work supplies the actions needed to progress the already acceptable combat quests; later lifecycle work can define abandonment and item disposition.

## Concrete Steps

All commands start from the repository root unless a command changes directory. Before editing:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short
    git diff --check

Preserve unrelated changes. Implement milestone by milestone and update this document at every stopping point.

After Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...

After authoring the migration, inspect its complete contents and privileges:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    sed -n '1,$p' supabase/migrations/20260722130000_save_and_leave_quest_journal.sql
    sed -n '1,$p' supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql
    rg -n "save_runtime_character_state|grant execute|revoke all|drop function|service_role|authenticated|anon" supabase/migrations/20260722130000_save_and_leave_quest_journal.sql

Run the disposable local database only. Verify the CLI is not targeting a destructive remote reset:

    supabase db start
    supabase db reset
    supabase test db supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql
    supabase test db supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql
    supabase stop

Every listed pgTAP file must finish with `Result: PASS`. If the local database service is unavailable, record the exact limitation; source inspection does not replace the SQL gate. Never apply a linked remote migration without the user's separate approval.

Run complete Go validation:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -l $(rg --files -g '*.go')
    go vet ./...
    go test ./...
    go test -race ./internal/questflow ./internal/world ./internal/combat ./internal/transport

The `gofmt -l` inspection must print nothing. If it names an intentionally edited file, run `gofmt -w` with that explicit file path and rerun the inspection; never mechanically format unrelated Go files. Expected package tests finish with `ok`; race tests report no race.

Run complete client validation:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

The build may retain the pre-existing chunk-size warning but must succeed.

Verify source and map boundaries:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    rg -n "ensureProgress" server client
    rg -n "AcceptCharacterQuest|AdvanceCharacterQuestRequirement|CompleteCharacterQuest|NewSupabaseQuestStore|QuestStore" server --glob '*.go' --glob '!**/*_test.go'
    rg -n "quest_progressed" server client
    rg -n "checkpoint_character_quest|QuestCheckpoint|FlushQuest|FlushPlayer" server supabase/migrations/20260722130000_save_and_leave_quest_journal.sql
    rg -n "CreateMonsterInZone\(.*rookguard_zone2|Initialize.*RookGuard.*Monster|respawn" server/internal server/cmd --glob '!**/*_test.go'
    rg -n "Melee Weapons Instructor|Ranged Weapons Instructor|Essencial Skills Instructor|Effective Combat Instructor" client/src/game-new --glob '!**/*.test.ts' --glob '!**/NPCSceneController.ts'
    git diff --check
    git status --short

All `rg` commands above are expected to print nothing except that the quest-store search may show only the retained read loader if its local type name contains the searched text; it must show no runtime write call, adapter, or field. Historical SQL migrations are outside the Go search. The retired `quest_progressed` search prints nothing. Instructor prose must remain server-authored; visual IDs are allowed in `NPCSceneController`. The production monster search excludes test fixtures.

For the authenticated walkthrough, the user owns migration application and environment secrets. Start server and client as documented:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Use a fresh character. Complete Stage 1 to enter Stage 2, then speak with the Crystal to see its unchanged direct Quest 1 offer; confirm the one-entry group introduced no selection page. Quest 1 is not required to reach Stage 2 and does not gate the instructors. Confirm all six NPCs render without overlap or fallback visuals.

Walk to the Essencial Skills Instructor at `(5,8)`. Confirm the first page offers Running and Shield as lesson-navigation choices. Open Running, inspect its description and requirements, use Back once, reopen it, and select the explicit `Accept lesson` action. Confirm Running remains unlearned. Open the Character Menu and confirm the journal shows Travel `0/200`, Return `0/1`; close it before continuing. Ordinary progress sends no dedicated progress update and performs no Character summary request.

Walk valid paths. Rejected/corrected movement and an arbitrary first-packet jump count zero. Stop once at a non-integral active-quest distance, use save-and-leave, reconnect, and finish the next whole unit to prove the quest requirement's fractional `PartialCount` survived. Reopen the Character Menu at chosen checkpoints to observe current live progress. Continue to 200; Travel is complete but Return remains zero. Interact with the instructor, confirm its resulting dialogue reflects Return `1/1`, then complete. Reopen the Character Menu and confirm 25 character XP, Running level 1 at `0/50`, completed history, and no duplicate reward on repeated interaction.

Walk 99 accepted units, reopen the Character Menu, and confirm Running remains 0/50. Cross 100 accepted units; no dedicated skill-progress message or progress-triggered summary request is expected. Reopen the menu and confirm Running is 5/50. Travel another 125 units, reopen again, and confirm a second award with about 25 units retained toward the next award. Existing broad scene snapshots are allowed to incidentally serialize skill XP during this feature and are not evidence of a new progress protocol. The automated fake-saver test, rather than an environment-dependent manual database query, proves these gameplay actions invoked no saver. Automated movement/client tests cross a Running level boundary and prove `skill_level_up` carries `skillId: "running"` plus the authoritative new level used by movement prediction.

Use save-and-leave after the preceding extra post-learning travel, then reconnect and confirm Quest History, character XP, and Running survived. Continue valid movement and use fresh Character Menu loads to observe that the next 5-XP award still occurs after reconnect; do not infer an exact next-unit boundary from an approximate manual route. The deterministic automated test, not the manual walkthrough, establishes the exact saved-remainder sequence 25 → 99 → 0 from 74+1 accepted units. The active quest fraction was proved by the earlier separate save because completion clears it before Running XP can accumulate. On a separate disposable character, make unsaved quest progress and terminate the connection without save-and-leave; reconnect and confirm state returns to a database-committed snapshot. Do not deliberately manufacture an indeterminate overlapping-save scenario; record its unresolved ordering as a documented limitation.

Speak with Crys. Select Skills, open every child, use Back, close/reopen, and confirm reset. Verify Unarmed is described as an innate skill learned by using an unarmed attack, all four instructors and skills are listed, Shield is passive connected-hit mitigation, and Magic is not introduced.

On disposable characters, confirm every combat lesson can be selected and reaches a production detail page with an explicit acceptance action; Ranged's single lesson may use the direct one-quest offer. Accept an Axe lesson, receive one Training Axe, and confirm Sword and Club are then withheld by the Melee instructor's one-current-lesson rule; use Melee rather than Ranged because Ranged has only one lesson. Accept representative lessons from the other instructors and confirm their exact equipment grants or absence of a grant. Save-and-leave, reconnect, and verify every accepted quest—including requirements still at zero—persists. Do not add monsters or invoke a shortcut. Deterministic automated tests prove combat progression and completion.

After manual checks, record exact command outputs, database suite totals, visible results, and deviations in this plan. Stop local processes/services cleanly.

## Validation and Acceptance

The implementation is accepted only when all behaviors below are demonstrated.

Content construction must reject invalid skill IDs, wrong requirement qualifiers, missing items, duplicate quests, missing/duplicate/cross-giver dialogue-set references, mismatched groups/NPCs, invalid navigation/success targets, mixed action/navigation definitions, a multi-lesson shared confirmation that permits automatic Back, invalid or unused placeholders, invalid information parents/cycles/depth, or instructor quests without one final return. `Group(id)` and `Groups()` return defensive, stable-order copies. Default content yields Quest 1 plus eight acceptable lessons, a quest-dialogue group for every quest giver, four instructor definitions, and six Stage 2 runtime NPCs only after activation. The one-entry Crystal group resolves to the exact existing visible flow with no selection page; the one-entry Ranged group reuses `rookguard_distance_fighting_initiation_completed`; multi-lesson instructors resolve selection → detail → explicit accept → shared confirmation with no automatic Back, while retaining only the explicit detail-to-selection Back choice.

Skill tests prove fresh characters have no skills; the first positive-damage unarmed hit creates Unarmed exactly once at level 1 and awards 5 XP; a second qualifying hit reaches 10/50; missed, dodged, blocked, zero-damage, armed, and unknown-skill actions do not learn it. Absent Axe/Sword/Club/Distance/Running/Shield/Blocking/Dodging/Magic never appear from ordinary XP actions; `LearnSkill` creates instructor skills exactly once; existing higher progress is never reset; learned skills keep existing XP behavior; and equipment skill bonuses are zero while their skill is absent. Shield remains passive without requiring shield equipment.

Quest-flow tests prove all counts/qualifiers, all four closed action-bundle forms, one atomic hit-plus-kill journal update, wrong-weapon no-op, connected zero-damage Shield progress, exclusive dodge/block outcomes, fractional distance accumulation, Quest 1 `talk_to_npc` followed by gated Crystal return, early-return rejection, concurrent objectives, idempotent completed no-ops, same-giver busy, and different-giver concurrency. Invalid bundles cover empty, duplicate, contradictory, cross-family, incorrectly populated, kill-only, unknown-reference, invalid-distance, and mismatched-skill input before mutation. The pure function returns a deep-copied candidate journal plus separately detached applications; applications alias neither the candidate journal nor sibling applications. Every validation/application error leaves the supplied journal and all nested requirement slices unchanged.

Persistence tests prove the full snapshot round-trips active, ready, and completed quests; zero and partial requirement progress; partial quest distance; Running remainder; accepted equipment; character/skill XP; learned skills; inventory/equipment; and magic. Include Quest 1 plus at most one current lesson from each instructor and completed history. Empty journals/collections encode as `[]`, a fresh character with no skills and zero Running remainder saves, and action-learned Unarmed round-trips normally. Registry-invalid or structurally malformed runtime state makes no RPC call; a late SQL-invalid row rolls back every already-attempted replacement. Enforce `0 <= RunningDistanceRemainder < 100` and zero while Running is unlearned. After saving/reloading learned Running with remainder 25, 74 accepted units award no XP and yield remainder 99, while the next unit awards exactly 5 XP and yields zero. Repeating an identical full save with no overlapping request is semantically idempotent even if database-generated row UUIDs differ. Existing development quest rows need not survive migration. No gameplay handler performs a database write, and no test claims that a newer successful save orders an older indeterminate request.

Transport/WebSocket tests prove authenticated binding, giver/range checks, all eight production acceptance actions, one-current-lesson behavior, exact item grants and completion reward projection, repeated accept/complete idempotency, no dedicated quest or non-leveling skill-progress message from gameplay, `skill_level_up` skill identity and resulting level, one save only on save-and-leave, definite save-failure reattachment, no saver call on unexpected disconnect, and no cross-player journal/item leakage. Acceptance payload tests prove `grantedItems` is always an array and exactly `[]`, never `null`, for Running, Shield, Dodging, and an idempotent acceptance replay. Outcome tests carry optional skill-level identity from weapon/Unarmed, defensive, Magic direct/status-effect, and Running producers. Browser-supplied fake counts, skill IDs, XP, item IDs, or navigation indices are ignored/rejected because inbound protocol defines none. Legacy broad player snapshots may still contain skill XP and existing `skill_level_up` summary refreshes remain permitted; both optimizations are outside this feature.

Combat/world tests use production quest definitions and queued deterministic rolls to complete every combat lesson through the same internal event producers used by the normal-random production wrappers. They prove positive-damage qualification, equipped skill matching, hit+kill aggregation, Shield connected hits, dodge/block exclusivity, exact positive/killing damage, Unarmed acquisition at 5/50, exact equipment/reward learning, and zero distance/remainder/XP for rejected initial synchronization or oversized movement. Transport passes its owned immutable registry explicitly into movement and both combat entry points; those already-locked producers use the pure non-locking helper and never re-enter the State mutex. Injected fact-application failures leave the complete player journal unchanged while the applicable accepted movement position/timestamp, Running award, combat damage, HP/XP, monster death, loot, and other resolved effects remain applied. Mutating returned applications, requirements, items, learned-skill pointers, or nested player values does not change `State.PlayerCopy`, the installed candidate journal, or sibling results. Production contains no Stage 2 monster creation even though every lesson is acceptable.

Client tests prove ordinary non-leveling progress sends no dedicated message and causes zero summary-loader calls, every Character Menu open performs one live summary load, acceptance/completion responses do not automatically reload an open summary, `newlyAccepted=false` empty-grant replay and zero-reward/non-newly-learned completion replay show no duplicate presentation for a new replay command, granted-item presentation works, and `skill_level_up` identifies the skill and updates Running to the authoritative level while retaining its existing summary refresh behavior. Exact duplicate delivery is not a required presentation test. Any non-nil learned-Running completion summary reconciles scene movement level monotonically to `LearnedSkillSummary.Progress.Level`, including a timeout followed by a new replay command whose `newlyLearned` flag is false, while that flag suppresses a second learned presentation. World-snapshot tests derive `hasFirstQuest` from `payload.quests` for absent/active/ready/completed states; the quest command controller retains its existing correlation/timeouts but no journal and gains no new disposition handoff to `GameClient`. Instructor choices remain server-content-driven, local navigation sends no quest command, explicit Accept does and routes only on success to the shared confirmation page with no automatic Back, failure stays on the detail page, the completion failure says `The quest could not be completed. Please try again.`, Crystal behavior is unchanged, all eight `QuestRequirementType` values type-check, and Crys hierarchy state works. Existing broad player-snapshot exposure and actual-level-up summary refreshes are permitted until the later optimization plan. Focus/ARIA/mobile layout remain manual until a future DOM harness.

The manual scenario passes on desktop and narrow/mobile viewports. It visibly demonstrates six NPCs, all eight offers, Running `0..200` through fresh menu loads, return gating, one learned skill/reward, 5/50 post-learning XP, successful save/reconnect durability for both progressed and zero-progress quests, expected unsaved loss, Crys hierarchy, and no Magic tutorial text.

All final commands pass, Stage 2 map copies remain byte-identical, `git diff --check` is clean, and the final diff contains no unrelated changes.

## Idempotence and Recovery

Source changes are ordinary file-scoped edits. Inspect current diffs and never use destructive Git recovery on unrelated work.

The new migration replaces the callable full-save signature and may rebuild or clear incompatible quest data because this is a pre-player development database. Apply it only with the matching server stopped. Local `supabase db reset` is safe only for the disposable local stack. Never apply it to a linked remote project without the user's separate explicit approval. On remote failure, keep the application stopped, inspect exact state, and create a reviewed forward corrective migration rather than editing an applied migration.

In-memory acceptance is idempotent because an existing journal entry returns canonical state and grants no item. Completion is idempotent because only ready-to-completed applies XP/learning; completed replay returns current data. `LearnSkill` never resets progress. Single WebSocket command processing and the one-session reservation are the authority boundary for this feature.

Repeating the exact same full snapshot is semantically idempotent only when no differently ordered save overlaps it, although delete/reinsert can generate different database row UUIDs. If the database response is lost, the handler reattaches the detached snapshot because the outcome is unknown. A subsequent success does not conclusively resolve that older request: without a persisted revision/CAS, the older request could still commit afterward and overwrite newer state. This plan documents and defers that ordering hole; it does not promise safe “same or newer” retries. Local validation failure makes no RPC call, and a definite PostgreSQL error rolls back the transaction; both safely reattach the unchanged detached player.

Unexpected disconnect and process crash do not invoke the saver. They may lose accepted quests, progress, equipment grants, completion history, XP, learned skills, and Running remainder accumulated since the last confirmed successful save-and-leave. Do not promise a bounded loss window. Reconnect loads the latest database-committed snapshot: normally the previous confirmed save, but possibly the state from an indeterminate timed-out/connection-lost save attempt. This is the explicit recovery behavior until a future online-persistence/session ExecPlan.

Quest partial distance and Running remainder survive successful save-and-leave. They need not survive unsaved termination. Zone transitions and ordinary gameplay do not persist them.

If implementation stops after a milestone, leave tests passing and production behavior safe for that milestone. Milestone 1 retains the old XP compatibility path; Milestone 3 keeps instructors unplaced. Do not activate instructors or remove automatic learning until Milestone 4. Record any partial compatibility code in `Progress` and remove it at activation.

## Artifacts and Notes

The canonical instructor/quest catalog is as follows. Every quest is acceptable in production; only Running is naturally completable in current Stage 2.

All four instructor `NPCDefinition` values use `BodyRadius: 0.35`, `InteractionDistance: 1`, `VisualID` equal to the NPC ID, `InteractionType: quest_dialogue`, and `InteractionContentID` equal to the listed group ID. Each lesson's dialogue-set ID is `<quest_id>_dialogues`. Each lesson's active, ready, and completed dialogue IDs are `<quest_id>_active`, `<quest_id>_ready_to_turn_in`, and `<quest_id>_completed`. A multi-lesson instructor group whose ID ends in `_dialogues` derives its shared group offer and all-completed IDs by replacing that suffix with `_offer` and `_all_completed`, and every member set's `OfferDialogueID` is the shared group offer ID. A one-lesson group instead reuses its sole set's direct offer and completed IDs for `OfferDialogueID` and `AllCompletedDialogueID`; it does not create a redundant `<group>_all_completed` dialogue. The Gateway Crystal retains every existing ID unchanged.

- Melee Weapons Instructor (`rookguard_melee_weapons_instructor`) at `(5,3)` owns group `rookguard_melee_weapons_instructor_dialogues`.
  `rookguard_axe_fighting_initiation` is titled “Axe Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with an axe, then return to the Melee Weapons Instructor.” Its ordered requirements are `land_20_axe_hits` (`weapon_hits`, required skill `axe_fighting`, count 20), `defeat_5_monsters_with_axe` (`monster_kills`, required skill `axe_fighting`, count 5), and `return_to_melee_weapons_instructor` (`return_to_quest_giver`, target `rookguard_melee_weapons_instructor`, count 1). Acceptance grants `training_axe` if absent; completion grants 25 XP and learns `axe_fighting`.
  `rookguard_sword_fighting_initiation` is titled “Sword Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with a sword, then return to the Melee Weapons Instructor.” Its ordered requirements are `land_20_sword_hits` (`weapon_hits`, required skill `sword_fighting`, count 20), `defeat_5_monsters_with_sword` (`monster_kills`, required skill `sword_fighting`, count 5), and `return_to_melee_weapons_instructor` (`return_to_quest_giver`, target `rookguard_melee_weapons_instructor`, count 1). Acceptance grants `training_sword` if absent; completion grants 25 XP and learns `sword_fighting`.
  `rookguard_club_fighting_initiation` is titled “Club Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with a club, then return to the Melee Weapons Instructor.” Its ordered requirements are `land_20_club_hits` (`weapon_hits`, required skill `club_fighting`, count 20), `defeat_5_monsters_with_club` (`monster_kills`, required skill `club_fighting`, count 5), and `return_to_melee_weapons_instructor` (`return_to_quest_giver`, target `rookguard_melee_weapons_instructor`, count 1). Acceptance grants `training_club` if absent; completion grants 25 XP and learns `club_fighting`.

- Ranged Weapons Instructor (`rookguard_ranged_weapons_instructor`) at `(13,3)` owns group `rookguard_ranged_weapons_instructor_dialogues`.
  `rookguard_distance_fighting_initiation` is titled “Distance Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with a distance weapon, then return to the Ranged Weapons Instructor.” Its ordered requirements are `land_20_distance_hits` (`weapon_hits`, required skill `distance_fighting`, count 20), `defeat_5_monsters_with_distance_weapon` (`monster_kills`, required skill `distance_fighting`, count 5), and `return_to_ranged_weapons_instructor` (`return_to_quest_giver`, target `rookguard_ranged_weapons_instructor`, count 1). Acceptance grants `training_spear` if absent; completion grants 25 XP and learns `distance_fighting`. Its one-entry group and set share the direct offer ID `rookguard_distance_fighting_initiation_offer` and completed ID `rookguard_distance_fighting_initiation_completed`; `rookguard_ranged_weapons_instructor_all_completed` does not exist.

- Essencial Skills Instructor (`rookguard_support_skills_instructor`) at `(5,8)` owns group `rookguard_support_skills_instructor_dialogues`.
  `rookguard_running_initiation` is titled “Running Initiation” and described as “Travel 200 world units through valid movement, then return to the Essencial Skills Instructor.” Its ordered requirements are `travel_200_world_units` (`distance_traveled`, no skill qualifier, count 200) and `return_to_support_skills_instructor` (`return_to_quest_giver`, target `rookguard_support_skills_instructor`, count 1). Acceptance grants no item; completion grants 25 XP and learns `running`.
  `rookguard_shield_initiation` is titled “Shield Initiation” and described as “Receive 30 connected enemy attacks, using your equipment and positioning to reduce their impact, then return to the Essencial Skills Instructor.” Its ordered requirements are `receive_30_connected_attacks` (`incoming_hits`, no skill qualifier, count 30) and `return_to_support_skills_instructor_after_shield` (`return_to_quest_giver`, target `rookguard_support_skills_instructor`, count 1). Acceptance grants no item; completion grants 25 XP and learns `shield`.

- Effective Combat Instructor (`rookguard_effective_combat_instructor`) at `(13,8)` owns group `rookguard_effective_combat_instructor_dialogues`.
  `rookguard_blocking_initiation` is titled “Blocking Initiation” and described as “Successfully block 5 enemy attacks, then return to the Effective Combat Instructor.” Its ordered requirements are `block_5_enemy_attacks` (`successful_blocks`, no skill qualifier, count 5) and `return_to_effective_combat_instructor_after_blocking` (`return_to_quest_giver`, target `rookguard_effective_combat_instructor`, count 1). Acceptance grants `wooden_shield` if absent; completion grants 25 XP and learns `blocking`.
  `rookguard_dodging_initiation` is titled “Dodging Initiation” and described as “Successfully dodge 5 enemy attacks, then return to the Effective Combat Instructor.” Its ordered requirements are `dodge_5_enemy_attacks` (`successful_dodges`, no skill qualifier, count 5) and `return_to_effective_combat_instructor_after_dodging` (`return_to_quest_giver`, target `rookguard_effective_combat_instructor`, count 1). Acceptance grants no item; completion grants 25 XP and learns `dodging`.

Requirement IDs are unique within a quest. Sequence order is display/snapshot order. Every non-return requirement is concurrent, and return is final.

Canonical requirement display text is:

    land_20_axe_hits: Land 20 damaging hits with an axe.
    defeat_5_monsters_with_axe: Defeat 5 monsters with an axe.
    land_20_sword_hits: Land 20 damaging hits with a sword.
    defeat_5_monsters_with_sword: Defeat 5 monsters with a sword.
    land_20_club_hits: Land 20 damaging hits with a club.
    defeat_5_monsters_with_club: Defeat 5 monsters with a club.
    return_to_melee_weapons_instructor: Return to the Melee Weapons Instructor.
    land_20_distance_hits: Land 20 damaging hits with a distance weapon.
    defeat_5_monsters_with_distance_weapon: Defeat 5 monsters with a distance weapon.
    return_to_ranged_weapons_instructor: Return to the Ranged Weapons Instructor.
    travel_200_world_units: Travel 200 world units through valid movement.
    return_to_support_skills_instructor: Return to the Essencial Skills Instructor.
    receive_30_connected_attacks: Receive 30 connected enemy attacks.
    return_to_support_skills_instructor_after_shield: Return to the Essencial Skills Instructor.
    block_5_enemy_attacks: Successfully block 5 enemy attacks.
    return_to_effective_combat_instructor_after_blocking: Return to the Effective Combat Instructor.
    dodge_5_enemy_attacks: Successfully dodge 5 enemy attacks.
    return_to_effective_combat_instructor_after_dodging: Return to the Effective Combat Instructor.

Canonical offer copy is role-specific:

    Melee: I teach Axe Fighting, Sword Fighting, and Club Fighting. You may have only one of my lessons underway at a time. I provide the matching basic weapon when you accept.
    Ranged: I teach Distance Fighting. You may have only one of my lessons underway at a time. I provide a basic distance weapon when you accept.
    Essencial: I teach Running and Shield. You may have only one of my lessons underway at a time. Choose the lesson you want to begin.
    Effective: I teach Blocking and Dodging. You may have only one of my lessons underway at a time. I provide basic equipment when a lesson requires it.

For a multi-lesson instructor, page 0 is the selection page. Its choice labels are the exact skill names, and each choice navigates to that lesson's stable detail page without sending a quest command. A detail page shows the canonical quest description and requirement text, suppresses sequential Back, and offers `Accept lesson` plus an explicit `Back` navigation to page 0; only `Accept lesson` sends `accept_quest`, and success routes directly to the shared final confirmation page. That final confirmation also sets `AllowBack=false` and contains no explicit Back choice, so it cannot enter an adjacent lesson after acceptance. Once another lesson from that instructor is active or ready, the server resolves that lesson instead of the selection. A one-lesson group—including the Ranged instructor and Gateway Crystal—uses its existing direct offer/action flow and adds no redundant selection page. Post-acceptance text is:

    Your lesson is recorded for this session. If I provided training equipment, open Menu → Equipment and equip it. Menu → Quests shows every objective. Use save-and-leave when you want to make your progress durable.

Active text is `Your unfinished objectives: {{currentObjectives}}`. Ready text is `You completed {{questTitle}}. Complete the lesson to learn {{skillName}} and receive 25 experience.` All-completed text is `You have completed every lesson I offer.` Exact substitutions are content-tested.

Crys retains roots The Gateway Crystal, People and services, Hunting areas, Skills, and Shops and equipment. Skills contains:

    skills (root), label “Skills”
    Skills must be learned before practice can improve them. Instructors teach physical skills through quests. Once learned, related actions grant skill experience. Quest progress is saved when you use save-and-leave.

    learning_skills (parent skills), label “Learning skills”
    Some skills are innate and do not need an instructor. Unarmed Combat is learned the first time an unarmed attack deals damage, and that hit also grants its first 5 skill experience. The skills taught by the current instructors remain unlearned until you complete the matching lesson.

    melee_weapons_instructor (parent skills), label “Melee Weapons Instructor”
    Teaches Axe Fighting, Sword Fighting, and Club Fighting, one lesson at a time, and provides the matching basic weapon when a lesson is accepted.

    ranged_weapons_instructor (parent skills), label “Ranged Weapons Instructor”
    Teaches Distance Fighting and provides a basic distance weapon when its lesson is accepted.

    support_skills_instructor (parent skills), label “Essencial Skills Instructor”
    Teaches Running and Shield. Running improves through distance after learning. Once learned, Shield is passively active at all times to reduce connected-hit damage.

    effective_combat_instructor (parent skills), label “Effective Combat Instructor”
    Teaches Blocking and Dodging. Blocking stops an attack; Dodging avoids it. Both differ from Shield, which reduces damage after connection.

The expected Running flow is:

    accept Running
      runtime journal Travel 0/200, Return 0/1
      quest_accepted reports the correlated result
      no database write

    valid movement
      runtime player progresses; no dedicated quest progress message
      a fresh Character Menu summary shows current progress
      no database write

    return and complete
      authoritative NPC dialogue reflects Return 1/1
      quest_completed reports +25 XP and learned Running 1 at 0/50
      client immediately uses Running level 1 for movement prediction
      no database write

    post-learning movement
      99 units: Running 0/50
      cross 100: runtime Running becomes 5/50; no dedicated progress message
      Character Menu reload shows 5/50
      a later level crossing emits skill_level_up with Running and its new level

    save-and-leave
      one full snapshot transaction writes every quest/requirement plus XP, skills, items, and remainders
      reconnect loads the completed result
      if saved with Running remainder 25, the next 74 units award nothing and the following 1 unit awards exactly 5 XP

The revised existing level-up message is a complete decoder-valid envelope:

    {"type":"skill_level_up","payload":{"skillId":"running","level":2}}

Example quest save payload shape is internal server-to-Supabase data. This is a complete valid active Running entry; timestamps are UTC RFC3339 and `completed_at` is JSON null until completion:

    [{"quest_id":"rookguard_running_initiation","status":"active","accepted_at":"2026-07-22T21:00:00Z","completed_at":null,"requirement_count":2,"requirements":[{"requirement_id":"travel_200_world_units","current_count":25,"required_count":200,"sequence_index":0,"partial_count":0.5},{"requirement_id":"return_to_support_skills_instructor","current_count":0,"required_count":1,"sequence_index":1,"partial_count":0}]}]

## Interfaces and Dependencies

No new runtime library, service, map, image asset, state framework, or browser dependency is required. Use the Go standard library, existing WebSocket/Supabase conventions, existing Vitest, Pixi `Graphics`/`Text`, and DOM/CSS primitives. Database tests use the existing Supabase CLI/pgTAP workflow.

Stable skill/content interfaces include:

    package content

    type SkillID string

    type QuestRequirementDefinition struct {
        RequirementID   string
        Type            QuestRequirementType
        TargetID        string
        RequiredSkillID SkillID
        RequiredCount   int
        Text            string
    }

    type QuestDefinition struct {
        QuestID            string
        Title              string
        Description        string
        QuestGiverID       string
        Requirements       []QuestRequirementDefinition
        AcceptanceItemIDs  []string
        RewardExperience   int
        RewardLearnedSkill SkillID
    }

    type DialogueActionDefinition struct {
        Type             string
        QuestID          string
        SuccessPageIndex *int
    }

    type DialogueNavigationDefinition struct {
        QuestID      string
        NextPageIndex int
    }

    type DialogueChoiceDefinition struct {
        ChoiceID   string
        Label      string
        Action     *DialogueActionDefinition
        Navigation *DialogueNavigationDefinition
    }

    type QuestDialogueGroupDefinition struct {
        ID                     string
        QuestGiverID           string
        OfferDialogueID        string
        AllCompletedDialogueID string
        LessonSetIDs           []string
    }

    func (id SkillID) Valid() bool
    func AllSkillIDs() []SkillID
    func SkillIDForWeaponSkill(WeaponSkillType) (SkillID, bool)
    func SkillDisplayName(SkillID) (string, bool)
    func NewDialogueRegistry(
        dialogues []DialogueDefinition,
        sets []DialogueSetDefinition,
        groups []QuestDialogueGroupDefinition,
    ) (*DialogueRegistry, error)
    func (r *DialogueRegistry) Group(id string) (QuestDialogueGroupDefinition, bool)
    func (r *DialogueRegistry) Groups() []QuestDialogueGroupDefinition

Exactly one of `DialogueChoiceDefinition.Action` and `Navigation` is non-nil. For navigation, `QuestID` identifies the owning lesson for both selection-to-detail and that detail page's Back-to-selection choice; it lets the server filter completed lessons and validate membership, while `NextPageIndex` is checked against the authored all-in-one group offer dialogue. `DialogueActionDefinition.SuccessPageIndex` is optional for existing direct flows; when present, it is validated in range and becomes the resolved action choice's post-success `nextPageIndex`. A multi-lesson success index must target the one shared page whose `AllowBack` is false. `Group`/`Groups` deep-copy `LessonSetIDs`, while dialogue copying allocates fresh `Action`, `Navigation`, and nested success-index values; groups and dialogue sets use separate maps, so the Crystal's existing ID can name both its one-entry group and its one quest set without collision. `NewDialogueRegistry` copies all three input collections and validates their cross-references; the top-level `NewRegistry` supplies them and verifies one group for every quest-dialogue NPC. Construction guarantees stable group/set order. A one-entry group reuses its sole set's direct offer/completed IDs; only multi-lesson groups derive `<group>_offer` and `<group>_all_completed`.

Stable character helpers include:

    type SkillAwardResult struct {
        Progress     Progress
        NewlyLearned bool
        LevelChange  *SkillLevelChange
    }

    type SkillLevelChange struct {
        SkillID content.SkillID
        Level   int
    }

    func SkillProgress(skills *Skills, skillID content.SkillID) *Progress
    func HasLearnedSkill(skills *Skills, skillID content.SkillID) bool
    func LearnSkill(skills *Skills, skillID content.SkillID) (bool, error)
    func LearnAndAwardUnarmedHitXP(skills *Skills) (SkillAwardResult, error)

`LearnAndAwardUnarmedHitXP` is called only after the authoritative combat path has proved an explicitly unarmed, positive-damage hit. `AwardWeaponSkillXP`, `AwardMagicSkillXP`, `AwardShieldXP`, `AwardDodgingXP`, and `AwardBlockingXP` never allocate missing progress. Unknown weapon-skill values map to `(SkillID, false)` rather than defaulting to Unarmed. Add named constants for 100 Running units and 5 XP in one server package.

Every movement, combat, defensive, spell, and status-effect outcome that currently collapses a skill change to `SkillLeveledUp bool` replaces that boolean with:

    SkillLevelChange *character.SkillLevelChange

Nil means no level changed. A non-nil value is captured before the lock is released and always contains the canonical skill ID plus final authoritative level.

Stable atomic runtime action-fact interfaces include:

    type ActionFactType string

    const (
        ActionFactWeaponHit        ActionFactType = "weapon_hit"
        ActionFactMonsterKill      ActionFactType = "monster_kill"
        ActionFactDistanceTraveled ActionFactType = "distance_traveled"
        ActionFactIncomingHit      ActionFactType = "incoming_hit"
        ActionFactSuccessfulBlock  ActionFactType = "successful_block"
        ActionFactSuccessfulDodge  ActionFactType = "successful_dodge"
        ActionFactNPCInteraction   ActionFactType = "npc_interaction"
    )

    type ActionFact struct {
        Type          ActionFactType
        WeaponSkillID content.SkillID
        Distance      float64
        NPCID         string
    }

    type EventApplication struct {
        Quest                 character.QuestProgress
        ChangedRequirementIDs []string
    }

    func ApplyActionFacts(
        registry *content.Registry,
        journal []character.QuestProgress,
        facts []ActionFact,
    ) (
        updatedJournal []character.QuestProgress,
        applications []EventApplication,
        err error,
    )

One producer action passes all of its facts at once. Before copying or mutation, the function requires exactly one of these nonempty bundles: one positive finite distance fact; one weapon hit optionally paired with one same-skill kill; exactly one incoming hit, successful block, or successful dodge; or one registered NPC interaction. All irrelevant fields must hold their zero value. Empty/duplicate/cross-family facts, invalid distance, unknown IDs, kill without hit, and mismatched hit/kill skills are errors. NPC interaction advances matching `talk_to_npc` requirements as well as an eligible final `return_to_quest_giver`, so Quest 1 progresses Crys before the later Crystal return.

The function performs no I/O and never mutates the supplied journal: it deep-copies nested quest/requirement data, validates and changes only the copy, and returns that copy after full validation. On error, callers discard all return values and the original journal remains unchanged; already-resolved non-quest gameplay state is not rolled back. On success, the lock-owning caller assigns `player.Quests = updatedJournal`. Every `EventApplication`, its changed-ID slice, and its nested quest requirements are detached from both the input and `updatedJournal`.

Stable world mutation behavior includes methods equivalent to:

    type QuestAcceptanceResult struct {
        Progress     character.QuestProgress
        GrantedItems []character.InventoryItem
        NewlyAccepted bool
    }

    type QuestCompletionResult struct {
        Progress       character.QuestProgress
        Player         RuntimePlayer
        LearnedSkill   *character.Progress
        RewardExperience int
        NewlyCompleted bool
        NewlyLearned   bool
    }

    func (s *State) AcceptPlayerQuest(
        playerID string,
        registry *content.Registry,
        definition content.QuestDefinition,
        now time.Time,
    ) (QuestAcceptanceResult, error)

    func (s *State) ApplyPlayerQuestActionFacts(
        playerID string,
        registry *content.Registry,
        facts []questflow.ActionFact,
    ) ([]questflow.EventApplication, error)

    func (s *State) CompletePlayerQuest(
        playerID string,
        definition content.QuestDefinition,
        now time.Time,
    ) (QuestCompletionResult, error)

`AcceptPlayerQuest` receives the immutable registry exactly as shown because existing journal entries contain quest IDs rather than giver IDs, and the same-giver busy check must remain inside the atomic world mutation. The public `ApplyPlayerQuestActionFacts` acquires the State lock and is suitable for NPC interaction paths that do not already hold it; internally it delegates to the pure helper and assigns only after success. Movement and combat must not call that public method. Every result leaving one of these lock-taking methods is a deep detached value: requirement/item/changed-ID slices, skill pointers, nested `RuntimePlayer` collections, and sibling result values share no mutable backing data with the live player or with one another. `GrantedItems` is initialized even when empty. Their entry points receive the registry explicitly from the owner:

    s.State.UpdatePlayerPosition(..., s.Content)
    combat.ProcessPlayerAutoAttacks(s.State, s.Content)
    combat.ProcessMonsterAttacks(s.State, s.Content)

Those producers already hold the State mutex during player mutation and therefore call `questflow.ApplyActionFacts` directly before assigning the candidate journal. `s.Content` remains owned by `transport.Server`; passing it into gameplay is borrowed immutable access, not transferred ownership. Quest-journal copy-then-commit does not roll back position, timestamps, HP, XP, death, loot, Running awards, or other already-resolved gameplay state when fact application fails. Other local method names may follow repository style, but this ownership, lock boundary, journal-only failure atomicity, detached-result guarantee, and no-I/O behavior are fixed.

Combat uses an injectable, non-global random source:

    type RollSource interface {
        Float64() float64
    }

The exported production processors instantiate/delegate with normal randomness. The same internal processors accept `RollSource`, feed it through defense and damage rolls, and are called by package tests with queued fixed values. A mutable global test override is forbidden.

`RuntimePlayer` adds:

    RunningDistanceRemainder float64 `json:"-"`

Quest requirement progress adds:

    PartialCount float64 `json:"-"`

Stable persistence behavior keeps one capability:

    type CharacterSaver interface {
        SaveRuntimePlayer(context.Context, *world.RuntimePlayer) error
    }

`buildSaveRuntimeCharacterStatePayload` returns `(saveRuntimeCharacterStatePayload, error)` and includes ordered `QuestSaveRow`/`QuestRequirementSaveRow` values plus Running remainder. There is no runtime `CharacterQuestStore`, checkpoint interface, or completion persistence interface.

Stable protocol additions include:

    type ResolvedDialogueChoice struct {
        ChoiceID     string                    `json:"choiceId"`
        Label        string                    `json:"label"`
        Action       *ResolvedDialogueAction   `json:"action,omitempty"`
        NextPageIndex *int                     `json:"nextPageIndex,omitempty"`
    }

    type LearnedSkillSummary struct {
        SkillID      content.SkillID    `json:"skillId"`
        Progress     character.Progress `json:"progress"`
        NewlyLearned bool               `json:"newlyLearned"`
    }

    type SkillLevelUpPayload struct {
        SkillID content.SkillID `json:"skillId"`
        Level   int             `json:"level"`
    }

    type QuestAcceptedPayload struct {
        RequestID    string                 `json:"requestId"`
        Quest        QuestSummary           `json:"quest"`
        GrantedItems []InventoryItemSummary `json:"grantedItems"`
        NewlyAccepted bool                  `json:"newlyAccepted"`
    }

    type QuestCompletedPayload struct {
        RequestID        string                    `json:"requestId"`
        Quest            QuestSummary              `json:"quest"`
        RewardExperience int                       `json:"rewardExperience"`
        NewlyCompleted   bool                      `json:"newlyCompleted"`
        LearnedSkill     *LearnedSkillSummary      `json:"learnedSkill,omitempty"`
        Progression      PlayerProgressionSnapshot `json:"progression"`
    }

Protocol construction normalizes `QuestAcceptedPayload.GrantedItems` to a non-nil empty slice, so JSON always contains an array. The corresponding TypeScript types include:

    type QuestRequirementType =
      | "talk_to_npc"
      | "return_to_quest_giver"
      | "weapon_hits"
      | "monster_kills"
      | "distance_traveled"
      | "incoming_hits"
      | "successful_blocks"
      | "successful_dodges";

    type QuestAcceptedPayload = {
      requestId: string;
      quest: QuestSummary;
      grantedItems: InventoryItemSummary[];
      newlyAccepted: boolean;
    };

The resolved server and TypeScript dialogue-choice models distinguish `{action: undefined, nextPageIndex: number}` navigation from `{action, nextPageIndex?: number}` command choices. Navigation never emits an accept/complete request. An action's optional index is applied only after the correlated command succeeds, so every instructor detail page can reach the one shared post-acceptance page without sequentially falling into another lesson; that shared page has `allowBack: false`. TypeScript also extends its existing `skill_level_up` message shape with `skillId` and `level`. The game scene applies the new level only when `skillId === "running"`; other skills need no new scene-specific handling and appear through the existing level-up refresh or the next Character Menu summary. Existing broad player snapshots remain unchanged and may incidentally carry their progress, and existing `skill_level_up` summary refreshes remain. Any non-nil learned-Running summary reconciles the scene monotonically to `LearnedSkillSummary.Progress.Level` immediately after completion or a new replay command; `NewlyLearned` controls only one-time presentation for that command. Do not add a new operation-disposition handoff to `GameClient` or claim suppression of presentation from an exact duplicate message delivery.

Keep immutable identities/text/rewards and dialogue groups/sets in `content`; learned progress in `character`; pure copy-return fact matching in `questflow`; lock-taking online commands and runtime copies in `world`; already-locked validated action producers in movement/combat; the one durable snapshot in `persistence`; semantic request/result/navigation JSON in `protocol`; and command correlation plus on-demand presentation state in client controllers/modals. `transport.Server` owns and lends the immutable registry to gameplay. That ownership separation is an acceptance criterion.

Plan revision note (2026-07-22 11:46Z): Created the initial research-only plan for four instructors, eight action quests, explicit skill learning, passive Shield, Running progression, Crys hierarchy, and the no-monster boundary. No application code was changed.

Plan revision note (2026-07-22 12:12Z): Changed the player-facing Running/Shield instructor name to Essencial Skills Instructor while retaining support-skills internal IDs. No application code was changed.

Plan revision note (2026-07-22 21:31Z): After evaluating an external review and discussing scope with the user, replaced all mid-session quest acceptance/progress/completion persistence and checkpoints with one complete save-and-leave snapshot. Explicitly accepted loss since the last save on unexpected disconnect/crash and moved online durability, session linearization, receipts, reconciliation, and physical legacy quest RPC removal to a future ExecPlan. Added full-snapshot validation, movement baseline, atomic action facts, and learned-only equipment skill bonuses. No application code was changed.

Plan revision note (2026-07-22 21:48Z): Tightened the save-only design after structure, persistence, domain, and client audits. The plan now validates the exact detached snapshot, uses a prescribed no-default 17-argument saver, revokes dormant quest-write RPC access, separates known failure from indeterminate outcome, keeps Crys activation aligned with instructor placement, and adds regression coverage for replays, rollback, and initial movement. No application code was changed.

Plan revision note (2026-07-23 17:10Z): Replaced production lesson availability gates with eight ordinary acceptance paths; generalized the save contract to every quest and requirement; removed continuous quest/skill progress messages, client overlays, and unrelated closed-union work; and made Character Menu opening the authoritative live read. Centralized existing skill IDs, renamed batching to atomic runtime action facts, and changed Unarmed from a creation/save invariant to an action-discovered skill whose first positive-damage hit awards 5 XP. The existing `skill_level_up` message now carries skill identity and resulting level so Running movement prediction stays current. No application code was changed.

Plan revision note (2026-07-23 20:49Z): Incorporated the latest review decisions without expanding into the future persistence or message-optimization work. The plan now acknowledges unresolved ordering after an indeterminate save, permits legacy broad player snapshots, gives `transport.Server` clear registry ownership and already-locked gameplay a pure deep-copy questflow helper, derives Stage 2 quest presence from `world_snapshot.payload.quests`, keeps only client command correlation, propagates optional skill ID/level outcomes, enforces canonical Running remainder bounds, treats existing database rows as disposable development data, defines universal dialogue groups with explicit multi-lesson preview/navigation while preserving the Crystal, and requires the exact saved-remainder 25 → 74 → 1 test. No application code was changed.

Plan revision note (2026-07-23 23:06Z): Applied the user's final third-review decisions. One-lesson groups now reuse their sole set identities, including canonical Ranged completion; active dialogue reuse is template-based; multi-lesson confirmations cannot navigate Back. Action facts now have a closed validated grammar, advance Quest 1's talk interaction, and promise atomicity only for the journal while resolved gameplay remains applied. Combat tests use injected queued rolls, all escaped world results are deeply detached, `grantedItems` is always an array, client requirement types cover all eight values, Running reconciliation uses the returned progress level, and manual remainder verification no longer infers an exact boundary from approximate travel. New response-disposition presentation ownership and removal of existing `skill_level_up` summary refreshes remain deferred, and no completed-quest/implied-skill load validator was added. No application code was changed.

Plan revision note (2026-07-23 23:33Z): Completed Milestone 1. Added canonical skill IDs and display/mapping helpers, explicit idempotent learning, action-oriented quest definition fields and validation, fractional distance progress, concurrent snapshot validation with a gated final return, and the pure deep-copy `ApplyActionFacts` operation with closed-bundle validation and detached applications. The complete Go suite passes; production activation remains deferred to later milestones.

Plan revision note (2026-07-23 23:59Z): Completed Milestone 2. Quest 1 now uses the locked in-memory acceptance/action/completion operations, and gameplay no longer holds a quest persistence capability. The full saver validates and atomically replaces character state, all durable collections, the complete quest journal, and the Running remainder; loader validation rejects malformed stored rows. The exact service-role-only SQL signature and dormant-writer revocations are covered by pgTAP, including transaction rollback after late invalid data. The complete Go suite and both quest SQL suites pass.

Plan revision note (2026-07-24 00:15Z): Completed Milestone 3 without activating the new NPCs. Added all eight canonical lesson definitions, four instructor content definitions, universal group-based dialogue resolution, immutable local navigation, deterministic objective rendering, hierarchical information payload support, replay-aware grants/learned-skill results, and procedural visual styles. Production Crys remains on its original flat copy and runtime placement remains at two NPCs. The complete Go suite, 16 client tests, TypeScript check, and production build pass.
