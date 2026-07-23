# Add instructor NPCs and save-and-leave skill quests

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer must be able to complete the work from only the working tree and this file; do not assume access to the design conversation that produced it.

## Purpose / Big Picture

After this work, the second RookGuard trial contains four instructor NPCs. The Melee Weapons Instructor teaches Axe Fighting, Sword Fighting, and Club Fighting. The Ranged Weapons Instructor teaches Distance Fighting. The Essencial Skills Instructor teaches Running and Shield. The Effective Combat Instructor teaches Blocking and Dodging. Each lesson is an ordinary quest, and an instructor permits at most one of that instructor's lessons (quests) to be active or ready for turn-in at a time. A player may still train with different instructors concurrently.

Accepting a lesson gives the player the basic equipment needed for it when equipment is required. Completing it gives 25 character experience and teaches its named skill at level 1 with zero skill experience. Repeating an acceptance or completion action in one online session cannot duplicate equipment, experience, or learning. Fresh characters begin with no learned skills. Unarmed Combat is an innate, instructor-independent skill: the first unarmed attack that deals positive damage learns it at level 1 and awards the standard 5 skill experience, so it begins at 5/50. Other missing skills never appear merely because an untrained player performed a related action. Magic follows that no-automatic-learning rule but is deliberately absent from this tutorial's quests and dialogue.

Quest state is authoritative in server memory while a character is online. Acceptance, action progress, returns, completion, equipment grants, learned skills, and Running experience perform no database write during gameplay. A confirmed successful save-and-leave writes the complete durable character projection—including all accepted and completed quests and all of their requirement progress—in one PostgreSQL transaction. Runtime-only combat targets, effects, timers, prepared actions, connection state, and first-login flags are not part of this durability contract. Consequently, every durable field in that projection becomes committed together. Local validation failure or a definite PostgreSQL error means nothing was saved; a timeout or connection loss after dispatch has an indeterminate outcome until the live snapshot is retried successfully. An unexpected network disconnect, browser termination, server crash, or process restart can lose every change since the previous confirmed successful save-and-leave, except that a prior indeterminate save attempt may in fact have committed. This limitation is intentional for this feature and must be visible in development documentation; online checkpoints and crash recovery belong to a future ExecPlan.

Each weapon lesson requires 20 damaging hits and 5 killing blows with the matching equipped weapon type, followed by a return to the instructor. Running requires 200 server-accepted world units and a return. Shield requires 30 enemy attacks that connect, including attacks whose final damage is reduced to zero, and a return. Blocking and Dodging each require five successful corresponding defenses and a return. Gameplay objectives within a quest progress concurrently. Only the final return is gated on all earlier objectives. One killing weapon attack therefore supplies both its hit and kill facts to one atomic runtime mutation.

Running is the live end-to-end teaching demonstration. After Running is learned, every 100 server-accepted world units award 5 Running experience, and excess distance remains toward the next award. The 200 units traveled before learning Running satisfy only the quest and are never banked as later skill experience. Save-and-leave preserves both quest distance fractions and the post-learning Running remainder.

All eight quest definitions and all four instructors are created now, and every lesson is available for acceptance in production Stage 2. Because Stage 2 does not yet contain the combat prerequisites, Running is the only lesson that can be completed naturally in the current zone. An accepted combat lesson remains in the journal, including zero requirement counts, and occupies that instructor's one-current-lesson slot until later zone content makes its actions possible. This deliberate developer-stage limitation adds no availability flag, warning dialogue, abandonment flow, or temporary shortcut. Controlled tests construct deterministic monsters to prove the complete combat event, equipment, reward, and learning paths.

Shield retains its existing name and passive meaning. It represents knowing how to use armor, a weapon, angles, and protected areas so connected attacks deal less damage. It does not require a physical shield and remains distinct from Blocking and Dodging, which prevent an attack from connecting. Direct item statistics always work, but an equipment bonus to a named skill contributes only after that skill has been learned; equipping the Wooden Shield cannot bootstrap unlearned Shield knowledge.

Crys's flat Skills paragraph becomes a shallow hierarchy. The Skills root explains learning, while child topics explain the learning rule and the four current instructors. Existing information topics remain roots. Optional parent IDs extend the existing flat payload without creating recursive server data or additional dialogue requests.

The completed behavior is visible by entering Stage 2, speaking with the Essencial Skills Instructor, accepting Running, walking 200 valid units, returning, completing the lesson, observing Running appear at level 1, and then walking another 100 units to reach 5/50 Running experience. The current journal and skill progress are visible when the Character Menu requests a fresh live character summary; ordinary gameplay does not continuously project either to the browser. After save-and-leave and reconnect, the quest history, character XP, learned Running skill, and remainder are still present. A fresh character initially shows no skills; in an environment with a valid target, the first positive-damage unarmed hit makes Unarmed Combat appear at 5/50. Crys explains the instructor-learning rule, the action-discovered Unarmed exception, and all four instructors.

## Progress

- [x] (2026-07-22 11:46Z) Read `.agent/PLANS.MD`, the three existing ExecPlans, and the current content, dialogue, interaction, quest-flow, skill, combat, movement, persistence, protocol, client controller/modal, map, migration, and documentation implementations.
- [x] (2026-07-22 11:46Z) Verified the clean baseline: `go test ./...`, focused race tests, all 9 Vitest cases, TypeScript checking, production build, Stage 2 map byte comparison, and `git diff --check` pass. Vite retains only the existing 656.36 kB chunk-size warning.
- [x] (2026-07-22 11:46Z) Recorded the initial instructor, quest, explicit-learning, Running, Shield, content, and current-zone definitions. No application code was changed.
- [x] (2026-07-22 12:12Z) Renamed the player-facing instructor for Running and Shield to Essencial Skills Instructor while retaining support-skills internal identifiers.
- [x] (2026-07-22 21:31Z) Replaced mid-session quest RPCs and checkpoints with one atomic save-and-leave durability boundary after reviewing the concurrency/recovery cost. Added the explicit save-and-leave crash-loss behavior, server-authoritative quest progression, initial movement baseline, atomic multi-requirement action facts, and unlearned equipment-bonus rule. No application code was changed.
- [x] (2026-07-22 21:48Z) Completed the post-review consistency pass: prescribed the exact full-save signature and detached validation order, revoked dormant quest-write access, made milestone activation gates safe, completed the canonical quest/dialogue catalog, and tightened idempotency, movement, and rollback tests. No application code was changed.
- [x] (2026-07-23 17:10Z) Reconciled the plan with the latest definitions: all lessons are acceptable, quest and ordinary skill progress stay server-side until the Character Menu loads live state, `skill_level_up` identifies the leveled skill, and Unarmed Combat is learned by its first positive-damage action with 5 XP. Clarified that atomic action facts update only runtime state and are unrelated to database batching. No application code was changed.
- [ ] Milestone 1: centralize the existing skill IDs, add explicit learning helpers, and define atomic runtime quest-action facts without changing live production behavior.
- [ ] Milestone 2: extend the full runtime save/load snapshot with every quest and requirement plus Running remainders, and move existing Quest 1 acceptance/progress/completion to in-memory mutations saved only on save-and-leave.
- [ ] Milestone 3: add the four instructors, eight acceptable fixture-tested quests, grouped dialogue, hierarchical Crys content, completion reward payloads, and procedural visuals without placing the instructors in the live world yet.
- [ ] Milestone 4: connect movement and combat facts, enforce instructor-only learning except the action-discovered Unarmed skill, activate all four instructors and all eight offers, and include skill identity in level-up messages.
- [ ] Milestone 5: run database/server/client verification, complete the Running walkthrough and save/reconnect proof, verify every combat acceptance and the deterministic combat paths, update documentation, and record evidence.

## Surprises & Discoveries

- Observation: A quest-dialogue NPC currently references one dialogue set, and that set references one quest.
  Evidence: `server/internal/content/npc.go::NPCDefinition.InteractionContentID`, `server/internal/content/dialogue.go::DialogueSetDefinition.QuestID`, and `server/internal/interaction/service.go::resolveQuestDialogue` all resolve one set and one quest. Multi-lesson instructors need a first-class dialogue group.

- Observation: Dialogue choices already support multiple buttons.
  Evidence: `ConversationModal` renders every page choice and `NPCController` dispatches the selected semantic quest action. No new instructor-selection modal or browser-authored quest rule is necessary.

- Observation: Current quest progression is strictly sequential, which conflicts with hits and kills progressing from the same attack.
  Evidence: `questflow.ValidateProgressSnapshot`, `ValidateAdvancementTransition`, and `advance_character_quest_requirement` reject later progress while an earlier row is incomplete. Sequence indexes must become stable display order while only the final return remains gated.

- Observation: Current acceptance, NPC progress, and completion each call a quest RPC, while the full save does not include quests.
  Evidence: `handleAcceptQuest`, `handleInteractNPC`, and `handleCompleteQuest` call `CharacterQuestStore`; `save_runtime_character_state` replaces character/skills/equipment/inventory/magic but omits `character_quests` and `character_quest_requirements`. This revision removes gameplay calls to the quest store and adds the journal to the one save-and-leave snapshot.

- Observation: A single complete replacement snapshot avoids the uncertain-outcome split introduced by separate acceptance and completion writes.
  Evidence: when an in-memory accepted quest, granted item, completed status, learned skill, and XP are captured together, a save retry writes the same or a newer complete durable projection. There is no durable quest result for stale live memory to erase before save-and-leave.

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

- Observation: Shield's current battle-stat effect already matches its clarified passive meaning.
  Evidence: `CalculatePlayerFinalBattleStats` applies `skills.Shield` without checking for equipped shield. An actual shield separately changes block/dodge tradeoffs. Preserve that separation while stopping unlearned Shield XP and skill-bonus effects.

- Observation: The item registry already contains all basic training equipment.
  Evidence: `training_axe`, `training_sword`, `training_club`, `training_spear`, and `wooden_shield` exist in `server/internal/content/item_registry.go`; no new item art or definition is required.

- Observation: The Character summary HTTP endpoint authorizes against Supabase but renders the current live world player.
  Evidence: `CharacterSummaryHandler` calls `State.PlayerCopy` before `BuildCharacterSummaryResponse`. Opening the Character Menu can therefore load authoritative unsaved quests and skills without continuous gameplay projections.

- Observation: The existing `skill_level_up` message does not identify which skill leveled.
  Evidence: the client needs Running's level for movement prediction, while every other current skill consumer can wait for the next Character Menu summary. Adding skill ID and authoritative new level to this existing message is sufficient; non-leveling XP awards remain server-only.

- Observation: Crys information is flat from content through the DOM.
  Evidence: content, protocol, shared TypeScript, and `InformationDialogueModal` carry one ordered topic array. Optional parent IDs plus root/child presentation are a contained change.

- Observation: Stage 2 has a walkable rectangle containing the Crystal at `(9,6)` and Crys at `(4,11)` but no monsters or respawn system.
  Evidence: both synchronized map files contain the walkable cells; production initializes monsters only in `zone_1`. Instructor placements `(5,3)`, `(13,3)`, `(5,8)`, and `(13,8)` are walkable and non-overlapping, while combat lessons cannot currently be completed naturally.

- Observation: Unexpected disconnect cleanup already has a player-ID ownership race and does not save runtime state.
  Evidence: `WebsocketHandler` unregisters the client before removing the world player. This plan deliberately adds no disconnect save or asynchronous checkpoint coordinator, so it does not enlarge that race. Session epochs, quiescing, unexpected-disconnect saves, and stale-outcome rejection remain a dedicated future ExecPlan.

## Decision Log

- Decision: Add four instructors and exactly eight skill-teaching quests grouped as Melee (Axe, Sword, Club), Ranged (Distance), Essencial (Running, Shield), and Effective Combat (Blocking, Dodging).
  Rationale: This is the approved tutorial taxonomy and keeps related lessons discoverable through one NPC.
  Date/Author: 2026-07-22 / User.

- Decision: An instructor permits at most one quest in `active` or `ready_to_turn_in`; completed lessons do not occupy the slot, and different instructors may each have one current lesson.
  Rationale: The rule keeps an instructor conversation unambiguous without preventing parallel exploration of different groups.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: All eight instructor quests are acceptable in production even though the seven combat lessons cannot yet progress naturally in Stage 2.
  Rationale: The missing gameplay prerequisites will arrive through later zone-content work. This feature intentionally accepts the resulting one-instructor-lesson soft lock and adds no temporary availability state, warning copy, or abandonment behavior.
  Date/Author: 2026-07-23 / User.

- Decision: Instructor offer pages use existing semantic choices; no new quest-selection request or modal is added.
  Rationale: The server can build choices from immutable group content while the existing client dispatches ordinary accept/complete actions.
  Date/Author: 2026-07-22 / Codex.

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
  Rationale: This eliminates frequent writes and the acceptance/completion uncertain-outcome split without introducing session fencing, receipts, background checkpoints, or a durable event log into a content-focused feature.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Unexpected disconnects and crashes do not save. All changes since the last confirmed successful save-and-leave may be lost.
  Rationale: The user accepted this durability tradeoff so online persistence can be designed later as one coherent session/recovery feature rather than piecemeal here.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Running awards 5 XP per 100 accepted units after learning, preserves excess distance, and does not bank pre-learning movement.
  Rationale: A substantial threshold avoids awarding on every movement message while remaining visible and tunable through named constants.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: One validated gameplay action produces its complete fact set and applies it to the runtime player under one world lock.
  Rationale: A killing hit must advance its hit and kill requirements atomically. This is a runtime consistency rule, not database batching or a persistence queue.
  Date/Author: 2026-07-22 / Codex.

- Decision: Quest progress and non-leveling skill XP remain server-side. The Character Menu requests a fresh live summary when it opens. The existing `skill_level_up` message gains `skillId` and authoritative `level` so only Running's prediction-critical level must stay current in the scene.
  Rationale: Quests are not visible outside the Character Menu, and all non-Running gameplay is server-authoritative. This avoids redundant continuous projections and summary reloads.
  Date/Author: 2026-07-23 / User and Codex.

- Decision: Use optional parent IDs for a one-level Crys hierarchy.
  Rationale: It provides one Skills root with focused children without recursive protocol structures or more network requests.
  Date/Author: 2026-07-22 / User and Codex.

- Decision: Use role names, procedural labeled circles, and temporary positions Melee `(5,3)`, Ranged `(13,3)`, Essencial `(5,8)`, Effective `(13,8)`.
  Rationale: Personal lore and custom art were not specified; functional placeholders are explicit and testable without map edits.
  Date/Author: 2026-07-22 / Codex.

## Outcomes & Retrospective

This section is intentionally empty at revision time. At each milestone, record the observable behavior, test evidence, deviations, and remaining limitations. At final completion, compare the Running walkthrough, all eight production acceptance paths, and seven deterministic combat paths against the Purpose section, and state plainly that online progress is durable only after save-and-leave and that only Running is naturally completable in current Stage 2.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript/Pixi client under `client/src/game-new` renders the world and presents HTML modals. The Go server under `server/internal` owns authoritative live state, movement, combat, content resolution, and quest rules. Supabase migrations under `supabase/migrations` persist characters, inventory, skills, magic, and quests. One Go process owns one in-memory `world.State`.

In this plan, an RPC (remote procedure call) is a PostgreSQL function invoked through Supabase's HTTP API. The Supabase service role is the server-only credential allowed to call privileged write RPCs; the browser never receives it. A replacement snapshot is the complete durable character projection, replacing its prior stored scalar fields and collections in one transaction; it is not every ephemeral `RuntimePlayer` field. An idempotent operation can be repeated without applying its effect twice. A future session epoch is a unique token identifying one particular connection for a character; quiescing means stopping new mutations while that session is detached for persistence. Compare-and-swap (CAS) means rejecting a save unless it is based on the latest stored version; CAS is deferred here.

An online character is a `world.RuntimePlayer` in `server/internal/world/state_players.go`. It contains stats, equipment, inventory, magic, and a quest journal. `SupabaseCharacterStore.LoadRuntimePlayer` reconstructs it from database rows. `handleSaveAndLeaveWorld` removes a detached snapshot from the world, calls `CharacterSaver.SaveRuntimePlayer`, reattaches it if saving fails, and releases the client binding only after success. This plan makes that existing flow the sole write boundary for quests.

Current quest mutations are split across three service-role RPCs. `server/internal/transport/websocket_handlers.go` calls `AcceptCharacterQuest`, `AdvanceCharacterQuestRequirement`, and `CompleteCharacterQuest`; completion then separately saves the character. `server/internal/persistence/supabase_quests.go` contains both quest loading and those write adapters. Remove the write-side adapter and `transport.CharacterQuestStore` usage, but retain and extend quest loading. Earlier SQL functions remain physically present in historical migrations, because applied migrations are immutable, but the new migration revokes their `service_role` execution so save-and-leave is the sole application/runtime quest-write path. Physical removal, online checkpoints, session ownership, and crash recovery belong to a future persistence ExecPlan.

The current full saver is `server/internal/persistence/supabase_characters.go::SaveRuntimePlayer` calling `public.save_runtime_character_state`. That SQL function deletes and rebuilds skills, equipment, inventory, and magic in one transaction but does not include quests or Running remainder. A new additive migration replaces the callable full-save signature during a stopped-server local/remote cutover and adds quest snapshot replacement to the same transaction. The browser cannot call this function; it remains service-role-only.

Static quest/NPC/dialogue identity belongs in `server/internal/content`. Runtime NPC placement/body state belongs in `server/internal/world/state_npcs.go`. The current Stage 2 content defines the Gateway Crystal's “First Steps Beyond Stone” quest, the Crystal quest NPC/dialogues, Crys as an information NPC, and five flat topics. The default placements are Crystal `(9,6)` and Crys `(4,11)`. Both Stage 2 map copies are byte-identical and require no edit.

Skills in `server/internal/character/skills.go` are optional pointers: nil means unlearned. `server/internal/character/xp.go::ensureProgress` currently defeats that model by allocating missing progress. `NewDefaultSkills` also currently allocates every skill, although production loading starts from base stats and applies stored rows. Final production initialization uses an empty skill set. Only the explicit qualifying unarmed-hit path may create missing Unarmed; instructor completion is the only path here that creates any of the eight taught skills.

`character.CalculatePlayerFinalBattleStats` reads learned skill level plus equipment skill bonuses. Change the helper so nil progress yields effective level zero regardless of bonus. Flat `DefenseBonus`, `AttackPowerBonus`, attack range, and shield-specific block/dodge tradeoffs still apply.

`server/internal/character/quest.go` stores quest status, timestamps, and ordered requirement progress. `server/internal/questflow/service.go` currently plans one sequential NPC increment. Expand it into pure matching over all facts produced by one action. A fact is a server-observed consequence such as “matching axe dealt positive damage,” “that attack killed the monster,” “0.4 units of movement were accepted,” or “enemy attack was dodged.” Facts are not browser messages, persistence events, or database rows.

Movement is accepted in `world.State.UpdatePlayerPosition` under the world lock. Establish `LastPositionUnix` during authenticated world entry, then count only accepted old-to-new Euclidean distance. Rejected moves, corrections, zone-transition placement, dead-player attempts, and arbitrary initial jumps count zero. Preserve a per-requirement fractional count so small movements eventually become whole quest units. Preserve a separate post-learning Running remainder for XP.

The game loop in `server/internal/transport/gameloop.go` calls monster attacks and player auto-attacks. Combat already mutates state under the world lock and returns outcomes. Extend one authoritative action to collect all facts, apply them before releasing the lock, and return one final application per quest. A killing weapon hit therefore yields hit plus kill changes atomically.

Quest acceptance remains a browser intent `{requestId, questId, npcId}`. The handler validates request shape, player identity, range, and that the named NPC owns the quest, then calls a world mutation. Under the world lock, that mutation first returns canonical state for an existing quest; only a new acceptance evaluates the one-current-lesson rule before adding the quest and missing eligible equipment. Completion validates giver/range/ready status and calls a world mutation that marks completed, grants configured XP, and calls `LearnSkill` only when the definition has a nonempty learned-skill reward. Neither path calls Supabase. In-memory status checks make repeated commands no-ops with canonical responses.

The Character summary endpoint performs token-backed authorization and then reads the live world player, so it can show unsaved state. The Character Menu loads this summary when it opens; it does not maintain a continuously projected quest or skill-progress cache. Acceptance and completion responses still carry the direct result needed to finish dialogue and present grants/rewards, but ordinary progress emits no quest message and triggers no summary reload.

The Stage 2 map has no monsters. Production content nevertheless offers all seven combat quests. Tests construct deterministic monsters through existing test controls. Do not add Stage 2 monster spawns, respawning, death recovery, temporary completion shortcuts, availability warnings, or abandonment.

The working tree may contain unrelated user changes during implementation. Inspect and preserve them. Never reset, discard, or recreate unrelated files wholesale.

## Plan of Work

### Milestone 1: Establish explicit learning and atomic runtime action facts without activating the feature

This milestone adds the domain vocabulary and pure rules while leaving existing live quest persistence and instructor visibility unchanged. At its end, tests can model every lesson and reward, but production still follows its prior runtime behavior until the save boundary is ready.

Add `server/internal/content/skill.go` to centralize the skill ID strings that already exist across the database, character model, items, and combat code. Define the general `SkillID` constants `running`, `dodging`, `blocking`, `unarmed_combat`, `axe_fighting`, `sword_fighting`, `club_fighting`, `distance_fighting`, `shield`, and `magic`; do not invent new persisted values. Provide `Valid`, stable ordered `AllSkillIDs`, and explicit mapping to/from existing `WeaponSkillType`. A general ID is still required because `WeaponSkillType` does not represent Running, Shield, Blocking, or Dodging and cannot type quest rewards or protocol payloads.

Add `SkillProgress`, `HasLearnedSkill`, and idempotent `LearnSkill` in `server/internal/character`. Do not add a default or innate-skill constructor: an empty `Skills` value is valid. At this stopping point, keep the old XP allocation path only as explicitly temporary behavior; final removal happens in Milestone 4 when every live producer is migrated. Test the new helpers independently, including invalid IDs, empty skills, and preservation of existing higher progress.

Extend `server/internal/content/quest.go` with requirement types `weapon_hits`, `monster_kills`, `distance_traveled`, `incoming_hits`, `successful_blocks`, and `successful_dodges`; optional required skill ID where relevant; acceptance item IDs; and completion learned-skill ID. Quest 1 may have an empty learned-skill reward. Every instructor quest requires one valid nonempty learned-skill reward. Definitions must deep-copy new slices and reject invalid skills/items/counts, wrong qualifiers, and instructor quests without exactly one final return. Do not add an acceptance-availability field or prerequisite-warning model.

Add the pure operation `questflow.ApplyActionFacts(registry, journal, facts)`. It accepts the complete fact set from one validated action, applies every matching incomplete non-return requirement, clamps counts, unions changed requirement IDs, and returns at most one final application per affected quest. NPC return matches only the giver's final return after every other requirement completes. Leave the existing Quest 1 operation untouched in this milestone; Milestone 2 migrates Quest 1 to the new operation and then removes the old path instead of building compatibility wrappers around both. `ValidateProgressSnapshot` accepts concurrent non-return counts but rejects an early return, status/count mismatch, or malformed timestamps; action validation, which has both old and new state, rejects decreases.

Add a runtime-only `PartialCount float64` to distance requirement progress. Require `0 <= PartialCount < 1`, preserve it through copies and the final save snapshot, and clear it when complete.

Run from `server/`:

    go test ./...

Acceptance: pure tests prove explicit learning, every requirement fact, one atomic hit-plus-kill action, distance fractions, concurrent objectives, early-return rejection, completed no-ops, and different-giver concurrency. Existing Quest 1 tests remain unchanged because it still uses its old operation at this stopping point. No instructor is reachable and no production behavior changes yet.

### Milestone 2: Make save-and-leave the sole quest durability boundary

This milestone establishes the complete snapshot before instructors become reachable. At its end, existing Quest 1 accepts, progresses, completes, rewards, saves, and reloads through in-memory mutations plus the one full save-and-leave transaction. No gameplay quest command calls a database write.

Create `supabase/migrations/20260722130000_save_and_leave_quest_journal.sql` and `supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql`. Never edit earlier migrations. The migration must preserve existing quest rows.

Add `characters.running_distance_remainder double precision not null default 0` with finite/nonnegative validation. Add `character_quest_requirements.partial_count double precision not null default 0` with finite `0 <= value < 1` validation. Existing rows backfill to zero.

Replace the old callable `save_runtime_character_state` signature with exactly these required, non-defaulted arguments in order: `p_character_id uuid`, `p_zone_id text`, `p_position_x double precision`, `p_position_y double precision`, `p_level integer`, `p_current_experience integer`, `p_current_hp integer`, `p_current_mana integer`, `p_magic_specialization_points integer`, `p_running_distance_remainder double precision`, `p_skills jsonb`, `p_equipment jsonb`, `p_inventory jsonb`, `p_elemental_marks jsonb`, `p_magic_paths jsonb`, `p_learned_magic_marks jsonb`, and `p_quests jsonb`. The Go payload always sends every collection, using `[]` rather than `null`, so no omitted/defaulted argument can erase stored state. Because changing arguments creates a PostgreSQL overload, explicitly revoke and drop the old 15-argument full-save signature in this new migration before creating/granting only the new 17-argument function. pgTAP queries `pg_proc` to prove the old signature is absent and exactly one new signature exists, then proves only `service_role` can execute it while `public`, `anon`, and `authenticated` cannot. Apply this migration only while the matching Go server is stopped; deployment is a maintenance cutover, not a rolling release.

The quest payload contains quest ID, status, accepted/completed timestamps, declared requirement count, and ordered requirements containing ID, current/required counts, sequence index, and partial count. Go encodes non-null timestamps as UTC RFC3339 strings; SQL parses them as `timestamptz`, requires `accepted_at`, permits `completed_at` only for completed status, and accepts JSON `null` otherwise. SQL rejects malformed arrays, duplicates, invalid bounds/order, timestamp/status mismatch, a nonzero final ordered return while any earlier row is incomplete, active quests with every row complete, ready/completed quests with incomplete rows, orphan rows, and any completed requirement whose `partial_count` is nonzero. It also validates durable scalar bounds and finite coordinates/remainders. Go's registry-aware layer proves the final row is actually the definition's return; SQL enforces the generic final-row gate. The function deletes and rebuilds this character's child and parent quest rows inside the same transaction as all other durable collections. The migration itself must not delete or rewrite existing quest rows when it is applied. A normal full-chain `supabase db reset` cannot prove an in-place upgrade because no fixtures predate the migration; verify preservation through source inspection showing no migration-time quest deletion plus post-migration fixtures compatible with existing Quest 1 rows, unless implementation deliberately adds a separate before/after migration harness.

Add one central registry-aware `ValidateRuntimePlayerSnapshot(registry, player)` (exact package/name may follow local ownership) that rejects unknown quest, requirement, item, skill, and magic references and mismatches runtime quest metadata against immutable content. Call it on the detached snapshot before persistence. Refactor `buildSaveRuntimeCharacterStatePayload` to return `(payload, error)` and perform serialization/structural validation without silently filtering: reject blank IDs, duplicate inventory IDs, nonpositive quantities, incompatible equipment shape, invalid skill progress, negative or nonfinite character values/remainders, and malformed quest rows. An empty learned-skill collection is valid. The builder does not independently rediscover injected content registries. Preserve deterministic collection order and serialize an empty journal and every other empty collection as `[]`, never `null`. Load both remainder fields from Supabase. Test the registry-aware and structural layers separately. Rewrite `supabase/tests/20260722010000_crys_quest_progression_and_completion_test.sql` for the final schema: replace its old service-role grant expectation and functional calls to the three now-dormant quest RPCs with revocation assertions plus direct Quest 1-compatible row fixtures/full-save coverage, and update every full-save call/signature assertion to the new 17-argument contract. Test files are not applied migrations and must describe the final schema after the full migration chain; Go tests now own Quest 1 acceptance/progression/completion behavior.

Move acceptance, NPC progression, and completion into world-owned in-memory mutations under the world lock. For a new quest, acceptance checks same-giver busy state and missing eligible items; it assigns server timestamps and returns canonical progress plus newly granted item summaries. For an existing quest, it returns canonical state and grants nothing. NPC interaction applies its action facts and returns canonical applications for dialogue resolution. Completion permits only ready-to-completed, awards the definition's character XP, and calls `LearnSkill` only for a configured nonempty learned-skill reward. Its result distinguishes canonical reward definition from effects applied by this invocation: first instructor completion reports `NewlyCompleted=true` and applied reward XP 25; replay reports `NewlyCompleted=false` and applied reward XP 0 while still returning canonical quest/player state. Repeated acceptance/completion therefore cannot display or apply another grant/reward. Inject or pass `time.Time` into timestamped mutations so idempotency and status-transition tests do not depend on wall-clock timing. Preserve Quest 1's existing XP reward with no skill-learning call, and add a regression proving that completion succeeds without a learned-skill reward.

Refactor `handleAcceptQuest`, `handleInteractNPC`, and `handleCompleteQuest` to call those mutations and never call persistence. Migrate Quest 1 to `ApplyActionFacts`, remove its old transition path, and retire the existing `quest_progressed` outbound message and client handler. After applying an NPC return fact, `handleInteractNPC` resolves and sends the authoritative resulting dialogue; no separate quest-progress message is needed. Acceptance and completion keep their explicit correlated result messages. Remove `transport.CharacterQuestStore`, `Server.QuestStore`, pending quest-persistence markers, quest-store construction from `server/cmd/game-server/main.go`, and the write-side `SupabaseQuestStore` adapter/tests while retaining `loadQuestProgress`. In the new migration revoke `service_role` execution on `accept_character_quest`, `advance_character_quest_requirement`, and `complete_character_quest` in addition to their existing browser-role revocations; leave physical function removal to the future persistence cleanup plan.

In `handleSaveAndLeaveWorld`, first detach/remove the player under the world lock so no later gameplay mutation can change that snapshot. While retaining the client/session binding, run registry-aware and structural validation against that exact detached full snapshot, then save it. On any validation or RPC failure, reattach that same snapshot and retain the binding; on confirmed success, release the binding. A timeout after a committed replacement is safe because the reattached snapshot contains the same semantic state and a later retry writes the same or a newer complete snapshot. Test a gameplay mutation racing save initiation and prove the snapshot sent is exactly the detached state that passed validation, with the mutation either wholly before detachment and included or wholly after detachment and rejected.

Tests must prove no persistence capability is invoked on accept, interaction, or completion; exactly one full saver call occurs on save-and-leave; the saver payload contains Quest 1 and the complete durable projection; an empty journal serializes as `[]` and a fresh character saves; failed save reattaches unchanged live state; retry is semantically idempotent; save/reload retains active, ready, and completed journals; accepted equipment and completion reward persist together with their quest; and unexpected disconnect calls no saver. pgTAP also proves the three dormant quest-write RPCs are not executable by `service_role`, the exact full-save signature/privileges above, and rejection of nonzero partial count on a completed requirement. Separate failure layers: malformed runtime state is rejected before any RPC call, while a direct pgTAP call with a late-invalid collection or quest row proves the SQL transaction rolls back already-attempted character, inventory, skill, and quest replacements. Grant-to-equip-before-save must work with the existing temporary in-memory item instance ID, and reconnect may replace it with the database-generated instance ID without losing the equipped item or creating a duplicate; compare semantic item/quantity/equipment state rather than database-generated inventory UUIDs.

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

Refactor dialogue content into a `QuestDialogueGroupDefinition` owned by one giver and ordered lesson dialogue sets. Preserve the Gateway Crystal's external IDs/behavior by wrapping its one quest in a one-entry group. Resolve one current active/ready lesson; otherwise show an acceptance choice for every unaccepted lesson, or all-completed dialogue when none remain. Reject malformed journals with multiple current quests for one group. Extend authenticated world-entry validation to reject a loaded journal with more than one active/ready quest from the same immutable giver before installing the player.

Interaction-resolution matrix tests cover every unaccepted lesson becoming an `accept_quest` action, completed lessons disappearing from offers, active and ready lessons resolving their corresponding dialogue, completed Running exposing Shield as an ordinary offer, and all-completed text appearing only after every lesson in that group is completed.

Add all eight exact quest definitions and four NPC definitions from `Artifacts and Notes`. Use one generic active dialogue that lists all unfinished concurrent objectives, one ready dialogue per lesson, and role-specific group offer/all-completed copy. Add procedural labeled-circle instructor rendering branches to `NPCSceneController`: bronze/red for Melee, green for Ranged, blue for Essencial, and violet for Effective Combat. Reuse the existing dark outline/readable-label conventions, but do not add the four placements yet. Unknown visual IDs retain the conspicuous fallback.

Extend information topics with optional `ParentTopicID`, validate one-level parents/cycles/order, and construct the new Crys Skills hierarchy from `Artifacts and Notes` in fixture/alternate-registry tests. Keep the production default Crys Skills content unchanged in this milestone so it does not advertise unplaced instructors. Update protocol and shared TypeScript types. `InformationDialogueModal` shows roots, child buttons, and Back-to-Skills navigation from one local payload. Automate pure hierarchy/selection state; verify focus restoration, ARIA, modal replacement, reset, and responsive layout manually because the repository has no DOM harness and this plan adds no browser-test dependency. Server content tests assert the exact future root/child order and canonical text, the action-discovered Unarmed rule with 5 XP, absence of Magic, and “Once learned” Shield wording.

Add protocol fields for acceptance granted items and completion learned-skill projection. Those are server-authored response data; no browser payload may contain requirement counts, reward XP, learned skill IDs, or granted item IDs. Do not add `quest_progress_updated`, `skill_progress_updated`, a local journal overlay, or a repository-wide closed-message-union refactor. Existing general unknown-message handling remains outside this feature.

Keep `QuestController` responsible only for correlating acceptance/completion responses and dialogue-facing outcomes; it does not maintain a continuously updated journal. Make every Character Menu open request a fresh summary from `CharacterSummaryHandler`, which reads the live world player after authorization. Ordinary progress, acceptance, and completion do not automatically refresh an already-open Character Menu; closing and reopening retrieves the authoritative state. Completion still updates the scene's Running skill immediately when `LearnedSkillSummary` reports newly learned Running, because movement prediction needs level 1 before the next movement. Test that ordinary progress sends no quest/skill-progress message and causes zero summary-loader calls, that each menu open makes one load and sees the latest live state, and that acceptance/completion replays produce no duplicate item/reward/learning presentation.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Acceptance: default content contains Quest 1 plus eight acceptable lesson definitions, two existing runtime placements, four unplaced instructor definitions, exact rewards/equipment, and a one-entry Crystal group, while production Crys still exposes its pre-feature text. Alternate-registry/payload tests prove the exact future Crys hierarchy and fixture client tests show the four instructor visuals. Ordinary progress causes zero Character summary-loader calls and sends no progress message.

### Milestone 4: Connect gameplay facts and activate the instructors

This milestone turns the fully supported content on. At its end, all eight lessons are acceptable in the live chamber, Running works end to end there, and deterministic tests prove all combat paths.

Remove `ensureProgress` and the temporary XP compatibility behavior. Migrate every character-initialization caller from `NewDefaultSkills` to an empty `Skills` value (or a plainly named empty constructor only if one is structurally necessary), update tests that need learned skills to construct them explicitly, then remove `NewDefaultSkills`. Every ordinary award function no-ops when its target is nil and preserves existing behavior for learned skills, including Magic specialization points.

Add one explicit Unarmed acquisition path to the authoritative player-attack outcome. If the player has no equipped weapon, the attack is classified explicitly as Unarmed Combat, and it deals positive damage, call an idempotent helper that learns missing Unarmed at level 1 and awards the standard 5 XP from that same action. This helper replaces the ordinary weapon-XP call for that action rather than running in addition to it, so the first qualifying hit produces exactly 5/50, not 10/50; subsequent qualifying hits use normal learned-skill XP behavior. Missed, dodged, blocked, zero-damage, and armed attacks do not learn Unarmed. Unknown or blank `WeaponSkillType` values return no mapping and must never fall through to Unarmed. Test those negative cases and prove that a previously learned higher Unarmed value is never reset.

At the same activation boundary, change `effectiveSkillLevel` so nil progress returns zero even when equipment supplies a named-skill bonus. Test that flat Wooden Shield defense remains but its `Shield +1` contributes only after Shield is learned, and apply the same rule to every equipment skill-bonus field.

Set `LastPositionUnix` to the server binding time for both authenticated and legacy/dev world entry rather than leaving it zero. Server snapshot placement and zone transitions establish position and a fresh timestamp baseline but award zero distance. Extend `State.UpdatePlayerPosition` to compute accepted distance only after every validation passes, apply one distance action fact, and update learned Running remainder/XP under the same lock. Support multiple 100-unit awards in one valid movement. Pre-learning movement leaves the skill remainder zero. Return the final runtime applications and any skill-level change needed by the transport; do not emit quest or non-leveling skill-progress messages. Add an automated regression in which authenticated Stage 2 entry establishes a nonzero baseline and an immediate oversized first movement packet is rejected with correction while adding zero quest distance, Running remainder, and Running XP.

Extend player attack processing so one positive matching hit yields a weapon-hit fact and, if it kills, a monster-kill fact in the same `ApplyActionFacts` call. Extend monster attacks so dodge yields only dodge, block yields only block, and a connected branch yields incoming-hit even at zero final damage. Use deterministic test controls rather than random probabilities. A world test for a killing matching attack must observe one final runtime application containing both hit and kill requirement IDs and their final counts, never a hit-only intermediate state.

Extend the existing `skill_level_up` message to carry the canonical `skillId` and authoritative resulting `level`. Emit it only when an award actually raises a skill level; a 5/50 Running award sends nothing. The client uses the payload to update the scene's Running level for movement prediction and may retain the existing level-up presentation, while other skill progress remains server-side until the Character Menu next opens. Do not patch an already-open Character summary from this message. A movement operation that crosses several thresholds and levels emits one final message with the resulting Running level.

Add the four runtime placements and activate the canonical Crys Skills hierarchy in the production registry in the same change, so its instructor text never precedes the instructors it describes. Update world tests to require exactly six Stage 2 NPCs at the approved positions, non-overlap, walkability, deterministic copies, and no map changes. Acceptance transport tests use production content to prove every lesson succeeds, each equipment mapping is exact, the same-giver busy rule and different-giver concurrency hold, repeated commands are idempotent, and state never leaks across players.

Run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./...
    go test -race ./internal/questflow ./internal/world ./internal/combat ./internal/transport

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit

Acceptance: the live server offers all eight lessons, keeps their progress in the runtime player, gates return, learns Running once, awards 5/50 at 100 post-learning units without a progress message, and performs no save until save-and-leave. A fresh Character Menu load shows current progress. Deterministic tests complete all seven combat lessons through real movement/combat/world paths.

### Milestone 5: Validate the complete feature and document the durability boundary

Run every command and manual scenario below. Update all living sections with timestamps and evidence. Do not call the work complete merely because compilation passes.

Update `docs/architecture.md` to describe memory-authoritative online quests, one atomic full save-and-leave snapshot, Character Menu reads from live server state, and the absence of online checkpointing. Update `docs/development.md` with the Running walkthrough, the fact that current Stage 2 naturally completes only Running, the save requirement, and explicit unexpected-disconnect/crash loss. Name a future “Durable Online Quest Progress and Session Recovery” ExecPlan for checkpoints, session epochs/quiescing, acceptance/completion reconciliation, physical removal of the now-revoked legacy quest RPCs, unexpected-disconnect saves, autosave, version-checked CAS saves or a reward ledger, and multi-process ownership.

Use source assertions to prove the browser cannot submit progress/reward fields, production contains no Stage 2 monster path, no gameplay handler calls the old quest store, and ordinary progress does not refresh the Character summary. Searches must exclude intended test fixtures and allow instructor visual IDs only in `NPCSceneController`/shared fixtures.

Acceptance is the complete `Validation and Acceptance` section below, including local SQL, server/client gates, a successful fresh Running flow, save/reconnect persistence, deliberate unsaved-loss observation on a disposable character, Crys hierarchy, all eight production acceptance paths, and simulated combat quests.

### Work explicitly deferred to future ExecPlans

Do not implement mid-session quest database writes, checkpoint thresholds, background flush workers, unexpected-disconnect saves, session epochs, quiescing, mutation fences, acceptance receipts, completion reconciliation, snapshot CAS/versioning, reward ledgers, generalized autosave, durable gameplay event logs, multi-process coordination, distributed locks, quest abandonment/reset, generic environmental prerequisite graphs, Stage 2 monsters/spawns/respawning, player death/recovery, hunting-area expansion, custom NPC art, personal instructor lore, item trading, Magic acquisition, a repository-wide DOM/browser harness, or generated runtime protocol schemas.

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

Use a fresh character. Complete Stage 1 to enter Stage 2, then speak with the Crystal to see its Quest 1 offer. Quest 1 is not required to reach Stage 2 and does not gate the instructors. Confirm all six NPCs render without overlap or fallback visuals.

Walk to the Essencial Skills Instructor at `(5,8)`. Confirm both Running and Shield have acceptance actions. Accept Running. Confirm Running remains unlearned. Open the Character Menu and confirm the journal shows Travel `0/200`, Return `0/1`; close it before continuing. Ordinary progress sends no browser update and performs no Character summary request.

Walk valid paths. Rejected/corrected movement and an arbitrary first-packet jump count zero. Stop once at a non-integral active-quest distance, use save-and-leave, reconnect, and finish the next whole unit to prove the quest requirement's fractional `PartialCount` survived. Reopen the Character Menu at chosen checkpoints to observe current live progress. Continue to 200; Travel is complete but Return remains zero. Interact with the instructor, confirm its resulting dialogue reflects Return `1/1`, then complete. Reopen the Character Menu and confirm 25 character XP, Running level 1 at `0/50`, completed history, and no duplicate reward on repeated interaction.

Walk 99 accepted units, reopen the Character Menu, and confirm Running remains 0/50. Cross 100 accepted units; no skill progress message is expected. Reopen the menu and confirm Running is 5/50. Travel another 125 units, reopen again, and confirm a second award with about 25 units retained toward the next award. The automated fake-saver test, rather than an environment-dependent manual database query, proves these gameplay actions invoked no saver. Automated movement/client tests cross a Running level boundary and prove `skill_level_up` carries `skillId: "running"` plus the authoritative new level used by movement prediction.

Use save-and-leave, reconnect, and confirm Quest History, character XP, Running, and the post-learning Running remainder survived; finish that remainder after reconnect. The active quest fraction was proved by the earlier separate save because completion clears it before Running XP can accumulate. On a separate disposable character, make unsaved quest progress and terminate the connection without save-and-leave; reconnect and confirm state returns to the latest database-committed snapshot. Record this as expected behavior, not a failure.

Speak with Crys. Select Skills, open every child, use Back, close/reopen, and confirm reset. Verify Unarmed is described as an innate skill learned by using an unarmed attack, all four instructors and skills are listed, Shield is passive connected-hit mitigation, and Magic is not introduced.

On disposable characters, confirm every combat lesson has a production acceptance action. Accept an Axe lesson, receive one Training Axe, and confirm Sword and Club are then withheld by the Melee instructor's one-current-lesson rule; use Melee rather than Ranged because Ranged has only one lesson. Accept representative lessons from the other instructors and confirm their exact equipment grants or absence of a grant. Save-and-leave, reconnect, and verify every accepted quest—including requirements still at zero—persists. Do not add monsters or invoke a shortcut. Deterministic automated tests prove combat progression and completion.

After manual checks, record exact command outputs, database suite totals, visible results, and deviations in this plan. Stop local processes/services cleanly.

## Validation and Acceptance

The implementation is accepted only when all behaviors below are demonstrated.

Content construction must reject invalid skill IDs, wrong requirement qualifiers, missing items, duplicate quests, mismatched groups, invalid information parents/cycles/depth, or instructor quests without one final return. Default content yields Quest 1 plus eight acceptable lessons, four instructor definitions, and six Stage 2 runtime NPCs only after activation.

Skill tests prove fresh characters have no skills; the first positive-damage unarmed hit creates Unarmed exactly once at level 1 and awards 5 XP; a second qualifying hit reaches 10/50; missed, dodged, blocked, zero-damage, armed, and unknown-skill actions do not learn it. Absent Axe/Sword/Club/Distance/Running/Shield/Blocking/Dodging/Magic never appear from ordinary XP actions; `LearnSkill` creates instructor skills exactly once; existing higher progress is never reset; learned skills keep existing XP behavior; and equipment skill bonuses are zero while their skill is absent. Shield remains passive without requiring shield equipment.

Quest-flow tests prove all counts/qualifiers, one atomic hit-plus-kill action, wrong-weapon no-op, connected zero-damage Shield progress, exclusive dodge/block outcomes, fractional distance accumulation, early-return rejection, concurrent objectives, idempotent completed no-ops, same-giver busy, and different-giver concurrency.

Persistence tests prove the full snapshot round-trips active, ready, and completed quests; zero and partial requirement progress; partial quest distance; Running remainder; accepted equipment; character/skill XP; learned skills; inventory/equipment; and magic. Include Quest 1 plus at most one current lesson from each instructor and completed history. Empty journals/collections encode as `[]`, a fresh character with no skills saves, and action-learned Unarmed round-trips normally. Registry-invalid or structurally malformed runtime state makes no RPC call; a late SQL-invalid row rolls back every already-attempted replacement. Repeating an identical full save is semantically idempotent even if database-generated row UUIDs differ. Migration source inspection proves the migration itself performs no quest-data deletion, while post-migration Quest 1 fixtures prove schema compatibility. No gameplay handler performs a database write.

Transport/WebSocket tests prove authenticated binding, giver/range checks, all eight production acceptance actions, one-current-lesson behavior, exact item grants and completion reward projection, repeated accept/complete idempotency, no quest or non-leveling skill-progress message from gameplay, `skill_level_up` skill identity and resulting level, one save only on save-and-leave, save failure reattachment, no saver call on unexpected disconnect, and no cross-player journal/item leakage. Browser-supplied fake counts, skill IDs, XP, or item IDs are ignored/rejected because inbound protocol defines none.

Combat/world tests use production quest definitions and deterministic outcomes to complete every combat lesson through real event producers. They prove positive-damage qualification, equipped skill matching, hit+kill aggregation, Shield connected hits, dodge/block exclusivity, Unarmed acquisition at 5/50, exact equipment/reward learning, and zero distance/remainder/XP for rejected initial synchronization or oversized movement. Production contains no Stage 2 monster creation even though every lesson is acceptable.

Client tests prove ordinary progress sends no message and causes zero summary-loader calls, every Character Menu open performs one live summary load, acceptance/completion responses do not automatically reload an open summary, `newlyAccepted=false` empty-grant replay and zero-reward/non-newly-learned completion replay show no duplicate presentation, granted-item presentation works, newly learned Running immediately updates scene movement level, `skill_level_up` identifies the skill and updates Running to the authoritative level, other skill levels remain server-authoritative until menu open, instructor choices remain content-driven, and Crys hierarchy state works. Focus/ARIA/mobile layout remain manual until a future DOM harness.

The manual scenario passes on desktop and narrow/mobile viewports. It visibly demonstrates six NPCs, all eight offers, Running `0..200` through fresh menu loads, return gating, one learned skill/reward, 5/50 post-learning XP, successful save/reconnect durability for both progressed and zero-progress quests, expected unsaved loss, Crys hierarchy, and no Magic tutorial text.

All final commands pass, Stage 2 map copies remain byte-identical, `git diff --check` is clean, and the final diff contains no unrelated changes.

## Idempotence and Recovery

Source changes are ordinary file-scoped edits. Inspect current diffs and never use destructive Git recovery on unrelated work.

The new migration is additive with respect to stored character/quest data but replaces the callable full-save signature. Apply it only with the matching server stopped. Local `supabase db reset` is safe only for the disposable local stack. On remote failure, keep the application stopped, inspect exact state, and create a reviewed forward corrective migration; never delete character data or edit an applied migration.

In-memory acceptance is idempotent because an existing journal entry returns canonical state and grants no item. Completion is idempotent because only ready-to-completed applies XP/learning; completed replay returns current data. `LearnSkill` never resets progress. Single WebSocket command processing and the one-session reservation are the authority boundary for this feature.

The full save is a semantically idempotent replacement snapshot. If the database commits but the HTTP response is lost, the handler may reattach the same detached snapshot; retry writes the same or a newer complete durable projection, although delete/reinsert can generate different database row UUIDs. There is no earlier durable acceptance/completion result for a later live save to erase. Local validation failure makes no RPC call; a definite PostgreSQL error rolls back the transaction. Both reattach the unchanged detached player.

Unexpected disconnect and process crash do not invoke the saver. They may lose accepted quests, progress, equipment grants, completion history, XP, learned skills, and Running remainder accumulated since the last confirmed successful save-and-leave. Do not promise a bounded loss window. Reconnect loads the latest database-committed snapshot: normally the previous confirmed save, but possibly the state from an indeterminate timed-out/connection-lost save attempt. This is the explicit recovery behavior until a future online-persistence/session ExecPlan.

Quest partial distance and Running remainder survive successful save-and-leave. They need not survive unsaved termination. Zone transitions and ordinary gameplay do not persist them.

If implementation stops after a milestone, leave tests passing and production behavior safe for that milestone. Milestone 1 retains the old XP compatibility path; Milestone 3 keeps instructors unplaced. Do not activate instructors or remove automatic learning until Milestone 4. Record any partial compatibility code in `Progress` and remove it at activation.

## Artifacts and Notes

The canonical instructor/quest catalog is as follows. Every quest is acceptable in production; only Running is naturally completable in current Stage 2.

- Melee Weapons Instructor (`rookguard_melee_weapons_instructor`) at `(5,3)` owns group `rookguard_melee_weapons_instructor_dialogues`.
  `rookguard_axe_fighting_initiation` is titled “Axe Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with an axe, then return to the Melee Weapons Instructor.” Its ordered requirements are `land_20_axe_hits` (`weapon_hits`, required skill `axe_fighting`, count 20), `defeat_5_monsters_with_axe` (`monster_kills`, required skill `axe_fighting`, count 5), and `return_to_melee_weapons_instructor` (`return_to_quest_giver`, target `rookguard_melee_weapons_instructor`, count 1). Acceptance grants `training_axe` if absent; completion grants 25 XP and learns `axe_fighting`.
  `rookguard_sword_fighting_initiation` is titled “Sword Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with a sword, then return to the Melee Weapons Instructor.” Its ordered requirements are `land_20_sword_hits` (`weapon_hits`, required skill `sword_fighting`, count 20), `defeat_5_monsters_with_sword` (`monster_kills`, required skill `sword_fighting`, count 5), and `return_to_melee_weapons_instructor` (`return_to_quest_giver`, target `rookguard_melee_weapons_instructor`, count 1). Acceptance grants `training_sword` if absent; completion grants 25 XP and learns `sword_fighting`.
  `rookguard_club_fighting_initiation` is titled “Club Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with a club, then return to the Melee Weapons Instructor.” Its ordered requirements are `land_20_club_hits` (`weapon_hits`, required skill `club_fighting`, count 20), `defeat_5_monsters_with_club` (`monster_kills`, required skill `club_fighting`, count 5), and `return_to_melee_weapons_instructor` (`return_to_quest_giver`, target `rookguard_melee_weapons_instructor`, count 1). Acceptance grants `training_club` if absent; completion grants 25 XP and learns `club_fighting`.

- Ranged Weapons Instructor (`rookguard_ranged_weapons_instructor`) at `(13,3)` owns group `rookguard_ranged_weapons_instructor_dialogues`.
  `rookguard_distance_fighting_initiation` is titled “Distance Fighting Initiation” and described as “Land 20 damaging hits and defeat 5 monsters with a distance weapon, then return to the Ranged Weapons Instructor.” Its ordered requirements are `land_20_distance_hits` (`weapon_hits`, required skill `distance_fighting`, count 20), `defeat_5_monsters_with_distance_weapon` (`monster_kills`, required skill `distance_fighting`, count 5), and `return_to_ranged_weapons_instructor` (`return_to_quest_giver`, target `rookguard_ranged_weapons_instructor`, count 1). Acceptance grants `training_spear` if absent; completion grants 25 XP and learns `distance_fighting`.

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

Choice labels are the exact skill names. Every unaccepted lesson is an ordinary `accept_quest` choice unless another lesson from that instructor is active or ready. Post-acceptance text is:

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
      runtime player progresses; no quest progress message
      a fresh Character Menu summary shows current progress
      no database write

    return and complete
      authoritative NPC dialogue reflects Return 1/1
      quest_completed reports +25 XP and learned Running 1 at 0/50
      client immediately uses Running level 1 for movement prediction
      no database write

    post-learning movement
      99 units: Running 0/50
      cross 100: runtime Running becomes 5/50; no message
      Character Menu reload shows 5/50
      a later level crossing emits skill_level_up with Running and its new level

    save-and-leave
      one full snapshot transaction writes every quest/requirement plus XP, skills, items, and remainders
      reconnect loads the completed result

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

    func (id SkillID) Valid() bool
    func AllSkillIDs() []SkillID
    func SkillIDForWeaponSkill(WeaponSkillType) (SkillID, bool)

Stable character helpers include:

    type SkillAwardResult struct {
        Progress     Progress
        NewlyLearned bool
        LeveledUp    bool
    }

    func SkillProgress(skills *Skills, skillID content.SkillID) *Progress
    func HasLearnedSkill(skills *Skills, skillID content.SkillID) bool
    func LearnSkill(skills *Skills, skillID content.SkillID) (bool, error)
    func LearnAndAwardUnarmedHitXP(skills *Skills) (SkillAwardResult, error)

`LearnAndAwardUnarmedHitXP` is called only after the authoritative combat path has proved an explicitly unarmed, positive-damage hit. `AwardWeaponSkillXP`, `AwardMagicSkillXP`, `AwardShieldXP`, `AwardDodgingXP`, and `AwardBlockingXP` never allocate missing progress. Unknown weapon-skill values map to `(SkillID, false)` rather than defaulting to Unarmed. Add named constants for 100 Running units and 5 XP in one server package.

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
    ) ([]EventApplication, error)

One producer action passes all of its facts at once. The function updates only the supplied runtime journal and performs no I/O.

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

`AcceptPlayerQuest` receives the immutable registry exactly as shown because existing journal entries contain quest IDs rather than giver IDs, and the same-giver busy check must remain inside the atomic world mutation. Other local method names may follow repository style, but this registry ownership, atomicity, and no-I/O behavior are fixed.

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

TypeScript extends its existing `skill_level_up` message shape with `skillId` and `level`. The game scene applies the new level only when `skillId === "running"`; other skills remain server-authoritative and appear through the next Character Menu summary. The completion payload's learned Running summary establishes level 1 immediately after that quest finishes.

Keep immutable identities/text/rewards in `content`, learned progress in `character`, pure fact matching in `questflow`, atomic online mutations/copies in `world`, validated action facts in movement/combat, the one durable snapshot in `persistence`, semantic request/result JSON in `protocol`, and on-demand presentation state in client controllers/modals. That ownership separation is an acceptance criterion.

Plan revision note (2026-07-22 11:46Z): Created the initial research-only plan for four instructors, eight action quests, explicit skill learning, passive Shield, Running progression, Crys hierarchy, and the no-monster boundary. No application code was changed.

Plan revision note (2026-07-22 12:12Z): Changed the player-facing Running/Shield instructor name to Essencial Skills Instructor while retaining support-skills internal IDs. No application code was changed.

Plan revision note (2026-07-22 21:31Z): After evaluating an external review and discussing scope with the user, replaced all mid-session quest acceptance/progress/completion persistence and checkpoints with one complete save-and-leave snapshot. Explicitly accepted loss since the last save on unexpected disconnect/crash and moved online durability, session linearization, receipts, reconciliation, and physical legacy quest RPC removal to a future ExecPlan. Added full-snapshot validation, movement baseline, atomic action facts, and learned-only equipment skill bonuses. No application code was changed.

Plan revision note (2026-07-22 21:48Z): Tightened the save-only design after structure, persistence, domain, and client audits. The plan now validates the exact detached snapshot, uses a prescribed no-default 17-argument saver, revokes dormant quest-write RPC access, separates known failure from indeterminate outcome, keeps Crys activation aligned with instructor placement, and adds regression coverage for replays, rollback, and initial movement. No application code was changed.

Plan revision note (2026-07-23 17:10Z): Replaced production lesson availability gates with eight ordinary acceptance paths; generalized the save contract to every quest and requirement; removed continuous quest/skill progress messages, client overlays, and unrelated closed-union work; and made Character Menu opening the authoritative live read. Centralized existing skill IDs, renamed batching to atomic runtime action facts, and changed Unarmed from a creation/save invariant to an action-discovered skill whose first positive-damage hit awards 5 XP. The existing `skill_level_up` message now carries skill identity and resulting level so Running movement prediction stays current. No application code was changed.
