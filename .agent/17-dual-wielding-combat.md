# Add skill-gated dual-wielding combat without changing normal attacks

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. A contributor should be able to implement and verify the entire feature using only the repository and this file. The plan deliberately does not define the quest that teaches Dual Wielding; that content will be designed separately. The feature must nevertheless be testable through automated fixtures and a development-only database setup described below.


## Purpose / Big Picture

After this work, a player who has learned the new `dual_wielding` skill can equip a weapon that explicitly permits the `off_hand` slot and attack with both hands. Each hand keeps its own attack power, attack interval, attack range, weapon type, cooldown, dodge roll, block roll, damage roll, progression, and result message. The main hand is processed first whenever both hands are ready. A player with an off-hand weapon and an empty main hand still dual wields: the main hand attacks with unarmed combat and the off hand attacks with its weapon.

Dual wielding trades immediate per-hit damage for additional attacks. Every hand uses a damage penalty of 70 percentage points minus 0.5 percentage points for each Dual Wielding level. Equivalently, a hand deals 30% plus 0.5 percentage points per level of its otherwise final damage, capped at 100%. Level 1 therefore deals 30.5%, level 100 deals 80%, and level 140 or above deals 100%. The calculation may reduce a positive normal damage result to zero.

Every successful hand attack whose final post-penalty damage is greater than zero awards 5 XP to Dual Wielding. An equipped weapon's already-learned native fighting skill receives 3 XP for that hand. An unlearned native weapon skill contributes no stat modifier and receives no XP. The empty-main-hand unarmed exception preserves today's behavior: the first damaging unarmed hit learns Unarmed Combat, and a damaging unarmed hit awards its normal 5 XP, while the same hit also awards 5 XP to Dual Wielding. Existing behavior for zero damage, dodge, block, quests, loot, character XP, and level notifications remains unchanged except that it can happen independently for either hand.

The Training Sword becomes the first weapon allowed in both `main_hand` and `off_hand`, providing a concrete way to see the feature. A player without Dual Wielding sees a clear failure and no inventory or equipment mutation when trying to equip that sword off hand. A player with the skill can equip two Training Swords, or mix the off-hand Training Sword with a different main-hand weapon, and see separate main- and off-hand statistics and attack results.


## Progress

- [x] (2026-07-30 00:10Z) Read `.agent/PLANS.MD` and traced the current skill, equipment, item registry, battle-stat, player attack, quest fact, transport, persistence, migration, client type, modal, and test paths.
- [x] (2026-07-30 00:10Z) Resolved the gameplay rules and compatibility boundaries in this plan, including mixed weapon types, per-hand scheduling, damage scaling, XP, unarmed fallback, multiple level-ups, and quest acquisition being out of scope.
- [x] (2026-07-30 00:10Z) Recorded the clean planning baseline and the current timing constants that must not be accidentally reverted: `monsterMovementTick` is 150 ms, `POSITION_SEND_INTERVAL_MS` is 220, and `INTERPOLATION_DURATION` is 0.21.
- [x] (2026-07-30 00:28Z) Recorded a fresh clean baseline before implementation: all 12 tested Go packages passed, all 34 client files/127 client tests passed, local Supabase reset applied all existing migrations, and all 4 pgTAP files/122 assertions passed.
- [x] (2026-07-30 00:37Z) Milestone 1: added Dual Wielding throughout Go, TypeScript, detached runtime copies, and PostgreSQL persistence while deliberately adding no acquisition quest. Focused Go/client tests pass; local reset applies the guarded migration; all 5 pgTAP files/141 assertions pass.
- [x] (2026-07-30 00:45Z) Milestone 2: generalized weapon hand-slot declarations, made only Training Sword legal in both hands, and enforced the learned-skill requirement atomically in character helpers, live item actions, runtime admission, and save projection. Protocol, transport, controller, and selected-slot tests pass.
- [x] (2026-07-30 01:08Z) Milestone 3: added detached main- and off-hand attack statistics, independent weapon bonuses/native skill modifiers, exact capped Dual Wielding multipliers, empty-main unarmed stats, and value-safe both-hand attack-speed buffs. Existing non-dual characterization values remain unchanged.
- [x] (2026-07-30 01:16Z) Milestone 4: refactored player attacks through one per-hand resolver and added ordered dual scheduling, post-defense scaling, independent cooldown/range/defense rolls, native plus Dual Wielding progression, per-hand quest facts, consecutive mutations, attack-hand payloads, and multiple same-hit skill level changes. Focused normal/race tests pass.
- [x] (2026-07-30 01:17Z) Milestone 5: exposed required attack-hand results and optional off-hand final stats to the client, preserved sequential presentations, rendered main/off stats plus per-hand damage, and kept existing non-dual labels. All 34 files/131 client tests, TypeScript checks, and the production build pass.
- [x] (2026-07-30 01:34Z) Milestone 6: completed focused and full Go normal/race/static checks, client tests/typecheck/build, a fresh database reset, all pgTAP tests, backend health verification, and an unauthenticated client boot check. The authenticated mixed-weapon/two-sword UI exercise was not run because the configured environment points at remote Supabase and lacks the required service-role credential and a disposable offline character; deterministic server, transport, client, persistence, and database tests cover those acceptance cases without mutating remote data.
- [x] (2026-07-30 01:34Z) Updated `docs/architecture.md`, `docs/development.md`, and the implemented/planned feature summaries in `README.md`, explicitly recording that acquisition content, two-handed weapons, and hand-specific animation are not part of this feature.
- [x] (2026-07-30 01:34Z) Completed `Outcomes & Retrospective` with exact commands, results, compatibility conclusions, remaining manual-environment limitation, and deferred follow-up work.


## Surprises & Discoveries

- Observation: the current item model already stores `AllowedSlots`, and the client already honors a user-selected compatible slot. The server registry validator, rather than the item shape or modal, is what currently restricts every equipment type to exactly one slot.
  Evidence: `server/internal/content/item.go` defines `EquipmentDefinition.AllowedSlots` and `CanEquipIn`; `server/internal/content/item_registry.go` currently requires a one-element list equal to `equipmentSlotForType`; `client/src/game-new/ui/CharacterModal.ts` prefers the selected slot when the item permits it.

- Observation: current aggregate equipment attack power includes every equipped item's attack bonus before the main-hand weapon skill multiplier is applied. Simply allowing a weapon in the off hand would therefore leak the off-hand weapon's attack bonus into the main-hand calculation.
  Evidence: `CalculateEquipmentStatBonuses` sums every equipped `AttackPowerBonus`, and `CalculatePlayerFinalBattleStats` applies the one selected main-hand skill multiplier to that aggregate.

- Observation: the current buff model has no direct attack-power or final-damage modifier. Fire magic modifies attack speed and movement speed. The “damage buffs affect both hands” rule is therefore a forward-compatible calculation boundary; the immediately observable buff requirement is that attack speed modifies both hand intervals.
  Evidence: `character.StatBuffModifiers` contains attack speed, movement speed, defense, dodge, and block fields, and `ApplyStatBuffModifiers` currently changes only the scalar main-hand `AttackInterval`.

- Observation: the current game loop already iterates over a slice of player attack outcomes, so two outcomes from one player in one tick fit the delivery path. The internal outcome only carries one skill level change, which is insufficient when a weapon skill and Dual Wielding cross level thresholds on the same hit.
  Evidence: `combat.ProcessPlayerAutoAttacks` returns `[]PlayerAttackOutcome`; `transport.StartGameLoop` loops over it; `PlayerAttackOutcome.SkillLevelChange` is currently one pointer.

- Observation: quest progression is already expressed as one weapon-hit fact per damaging attack and accepts the native weapon skill ID. Treating each hand as a separate attack naturally preserves this model and avoids making Dual Wielding a weapon type.
  Evidence: `processPlayerAttackLocked` applies `ActionFactWeaponHit` and optionally `ActionFactMonsterKill` using the mapped native weapon skill.

- Observation: the latest versioned save function delegates skill replacement to a revoked inner function named `save_runtime_character_state_unversioned`. Updating only the table check constraint would still cause runtime saves containing Dual Wielding to discard or reject that skill.
  Evidence: `supabase/migrations/20260727230000_message_delivery_persistence_gate.sql` renames and revokes the inner function, then calls it from the service-role versioned wrapper.

- Observation: `monsterMovementTick`, `POSITION_SEND_INTERVAL_MS`, and `INTERPOLATION_DURATION` have intentional current values even though dual-wield work only needs to touch the surrounding game-loop file.
  Evidence: at planning time the values are 150 ms, 220, and 0.21 respectively. Preserve them unless a separate request changes them.

- Observation: the focused persistence package uses `httptest` loopback listeners, which the managed filesystem/network sandbox does not permit even though the same tests passed in the pre-edit baseline.
  Evidence: the sandboxed focused run failed at `httptest.NewServer` with `listen tcp6 [::1]:0: bind: operation not permitted`; rerunning `GOCACHE=/tmp/nahuin-go-cache go test ./internal/persistence` with approved loopback access passed in 0.904s.

- Observation: current production slime and wolf definitions have zero block chance, so an integration-level player-attack test cannot naturally observe a monster block.
  Evidence: `content.MonsterTypes` defines `BlockChance: 0` for both current monsters. The deterministic combat test temporarily supplies a nonzero slime block chance with `t.Cleanup` restoration, while production content remains unchanged.

- Observation: the checked-in local environment is intentionally insufficient for an authenticated persistence smoke test: the client and server Supabase URLs identify a remote project, while the server environment has no service-role credential.
  Evidence: starting the server with the available Supabase variables fails closed with `persistent gameplay requires SUPABASE_URL, SUPABASE_ANON_KEY, and SUPABASE_SERVICE_ROLE_KEY together`. Starting without those variables reaches development-only mode, and the already-running backend answers `GET /healthz` with `200 {"status":"ok"}`. The local client boots to the Nahuin authentication screen, but no remote character or credentials were used.


## Decision Log

- Decision: model `dual_wielding` as a standalone `SkillID`, not as a `WeaponSkillType`.
  Rationale: Dual Wielding controls the combat mode and damage penalty, while each hand still uses Axe, Sword, Club, Distance, or Unarmed Combat for native stat modifiers, XP, and quest facts. Making it a weapon type would erase that distinction.
  Date/Author: 2026-07-30 / user and Codex

- Decision: activate dual combat only when an off-hand weapon is equipped and Dual Wielding is learned.
  Rationale: an empty off hand or a shield must preserve normal combat exactly. An invalid persisted state with an off-hand weapon but no skill must fail validation; combat also fails closed to normal main-hand behavior rather than accidentally granting dual attacks.
  Date/Author: 2026-07-30 / user and Codex

- Decision: let each weapon definition independently declare `main_hand`, `off_hand`, or both, with no rule requiring both hands to use the same weapon type.
  Rationale: mixed combinations are an intended part of the gameplay. Only explicitly opted-in weapons are legal off hand. No two-handed item concept exists in scope.
  Date/Author: 2026-07-30 / user

- Decision: make only Training Sword legal in both hands in this change; leave every other current weapon main-hand-only.
  Rationale: this creates a safe, focused test item without silently changing the identity or balance of existing weapons.
  Date/Author: 2026-07-30 / user

- Decision: retain the current scalar `AttackPower`, `AttackInterval`, and `AttackRange` as the main-hand-compatible fields in `FinalBattleStats`, and add an optional detached `OffHandAttack` value.
  Rationale: monsters, normal combat, existing clients, and many tests already consume the scalar fields. An additive optional block provides off-hand data while minimizing regression risk and keeping non-dual JSON unchanged.
  Date/Author: 2026-07-30 / Codex

- Decision: apply base attack power, character-level attack bonus, and any non-weapon attack bonus to both hands; apply each weapon's attack bonus and native learned skill multiplier only to its own hand.
  Rationale: this matches the agreed character-growth model while preventing the current aggregate equipment calculation from double-counting or cross-multiplying weapon bonuses.
  Date/Author: 2026-07-30 / user and Codex

- Decision: calculate each hand's base interval, range, and skill modifiers from that hand's weapon. An empty main hand uses the current unarmed interval, range, and learned Unarmed Combat modifier.
  Rationale: the two hands must be independently meaningful, including mixed fast/slow or melee/distance weapons.
  Date/Author: 2026-07-30 / user

- Decision: apply attack-speed buffs to both hand intervals. If a direct attack-power or damage buff is added later, apply it to both hands before the random damage roll and dual penalty.
  Rationale: buffs describe the character rather than one slot. The current implementation has attack-speed buffs but no direct damage buff, so no speculative new buff field is added now.
  Date/Author: 2026-07-30 / user and Codex

- Decision: use `multiplier = min(1, 0.30 + 0.005 * dualWieldingLevel)`, applied after the existing random attack-power roll and target defense, then truncate toward zero.
  Rationale: this is algebraically the requested 70% penalty reduced by 0.5 percentage points per level. Applying it to the already defensive result means defense is still assessed independently for both attacks, and a positive normal result may become zero as explicitly requested.
  Date/Author: 2026-07-30 / user

- Decision: track `LastAttackUnix` for the main hand and add runtime-only `LastOffHandAttackUnix` for the off hand. Do not reset either timestamp on weapon swaps.
  Rationale: each hand needs its own weapon/skill-derived cadence. Retaining timestamps prevents an equipment-swap cooldown exploit and requires no persistence format change.
  Date/Author: 2026-07-30 / Codex

- Decision: process a due main hand first, then a due off hand. A hand being on cooldown or out of its own range does not stop the other hand. If the main hand kills the target, suppress the off-hand attack.
  Rationale: main-first order is an explicit gameplay rule. Suppressing a second attack after death prevents duplicate kill XP and loot. Independent readiness is required for per-hand intervals to matter.
  Date/Author: 2026-07-30 / user and Codex

- Decision: snapshot both hands' final stats and Dual Wielding multiplier once at the start of that player's auto-attack processing. Skill XP or a level-up from the main hit affects the next loop, not the paired off-hand calculation already in progress.
  Rationale: both hands then describe one coherent combat-state snapshot, share one buff timestamp, and do not gain an extra main-first statistical advantage when a threshold is crossed between the two ordered hits.
  Date/Author: 2026-07-30 / Codex

- Decision: a dodge, block, or zero final damage consumes that hand's cooldown but grants no skill XP and no weapon-hit quest fact, preserving current progression semantics.
  Rationale: the user explicitly requested the current zero-damage behavior. Each hand is a normal attack attempt with its own defensive result.
  Date/Author: 2026-07-30 / user

- Decision: every positive dual hand hit grants 5 Dual Wielding XP and 3 XP to that equipped weapon's learned native fighting skill. An empty main hand retains normal unarmed learning and 5 XP, in addition to 5 Dual Wielding XP.
  Rationale: these are the agreed progression values. Keeping the unarmed exception avoids silently changing the established first-hit learning behavior.
  Date/Author: 2026-07-30 / user and Codex

- Decision: represent player-attack level changes as an ordered slice, with the native weapon or unarmed level change first and Dual Wielding second, and emit one existing `skill_level_up` message per entry.
  Rationale: one damaging hit can cross both thresholds. A deterministic order makes tests and UI behavior stable without changing the public level-up message schema or unrelated spell/defense outcomes.
  Date/Author: 2026-07-30 / Codex

- Decision: add `attackHand: "main_hand" | "off_hand"` to player `attack_result` payloads. Normal attacks report `main_hand`.
  Rationale: two results can be produced in one tick and clients, logs, and tests need an unambiguous way to distinguish them. This does not require a separate message type or animation in this milestone.
  Date/Author: 2026-07-30 / user and Codex

- Decision: enforce the off-hand skill requirement before any inventory or equipment mutation, and repeat the invariant in runtime-load and save validation.
  Rationale: the server is authoritative. Checking only the UI would allow crafted messages or invalid database snapshots; checking after item movement could lose or displace items on failure.
  Date/Author: 2026-07-30 / Codex

- Decision: do not add a quest, NPC lesson, starter grant, or production command that teaches Dual Wielding in this feature.
  Rationale: the user will define acquisition requirements later. Automated fixtures and a clearly labeled development-only database insert provide testability without making temporary acquisition content part of the game.
  Date/Author: 2026-07-30 / user

- Decision: do not use the configured remote Supabase project to manufacture a manual test character or grant Dual Wielding during this implementation run.
  Rationale: the environment lacks the service-role credential required by the persistent server, and no disposable offline character was supplied. The automated suites exercise the complete mixed-weapon, two-sword, persistence, UI projection, and delivery contracts without risking durable remote state.
  Date/Author: 2026-07-30 / Codex


## Outcomes & Retrospective

Milestones 1 and 2 are complete. `dual_wielding` is now a closed-set skill in the Go domain and TypeScript client, detached runtime copies retain it, the character modal can display it, and a guarded migration extends both the table constraint and the current revoked inner save implementation. The new pgTAP test proves direct and versioned persistence, invalid-snapshot atomicity, and unchanged inner/outer permissions. No production acquisition path was introduced.

Weapons can now explicitly declare main hand, off hand, or both; every non-weapon retains its prior exact slot. Only Training Sword opts into both. One character-domain policy enforces the learned Dual Wielding requirement, and live actions run it before inventory or equipment mutation. Runtime-load and durable-save validation consume the same policy. Focused tests prove unlearned atomic failure, learned two-sword and mixed equipment, shield displacement, inventory accounting, malformed slot rejection, protocol mapping, and client-selected slot behavior.

Milestone 3 adds the combat-stat projection without yet changing attack scheduling. Existing scalar attack fields remain the main hand. A detached optional off-hand block is present only for a learned Dual Wielding character with an off-hand weapon. Character base/level attack applies fully to both hands, weapon bonuses and native learned skill multipliers stay hand-local, and the multiplier helper returns 0.305/0.80/1.00 at levels 1/100/140. Attack-speed buffs copy and modify the optional off-hand stats rather than mutating caller-owned state. All pre-existing non-dual expected values still pass.

Milestone 4 activates those stats through one common per-hand resolver. Normal attacks still use one main-hand specification with multiplier 1 and 5 native XP. Active dual combat snapshots both hands once, tries main then off with one timestamp, uses independent readiness/range/dodge/block/damage rolls, applies the multiplier after defense, and commits one authoritative monster mutation per positive hand. Native weapon changes precede Dual Wielding changes; empty main retains normal unarmed learning/5 XP. Deterministic tests cover same-type and mixed progression, unlearned native skills, multiplier truncation, cooldown/range independence, defensive results, main-kill suppression, quest facts, consecutive revisions, and paired-stat snapshot behavior. Transport tests prove both presentations and both same-hit skill notifications remain ordered and deliverable. The 150 ms monster movement tick remains unchanged.

Milestone 5 makes the feature legible without introducing new animation logic. TypeScript now requires `attackHand` on player attack results, and the existing presentation controller processes main/off messages independently even when attacker and target IDs match. Normal character summaries retain `Attack`, `Attack Speed`, and `Range`; dual summaries instead show distinct main/off attack, interval, and range rows plus `Per-hand Damage` (30.5% at level 1). The item panel lists both explicit Training Sword slots, and preferred main/off selection plus main-hand default remain covered.

Milestone 6 closes the feature with the complete validation matrix and documentation. All existing normal-combat characterization expectations remain value-for-value compatible. The table constraint and versioned runtime save path both retain `dual_wielding`, while unknown skill IDs remain rejected and the revoked inner save function remains inaccessible. Unskilled off-hand equip is proven atomic at the live action boundary and rejected again at runtime/save admission. Two positive same-type weapon hits produce +10 Dual Wielding XP and +6 native weapon XP; mixed weapons progress their own learned native skills. A main-hand kill suppresses the off-hand attack, loot, quest facts, and XP. No acquisition quest, starter grant, two-handed weapon model, or hand-specific animation was added.

The only incomplete human exercise is the authenticated mixed-weapon/two-sword browser walkthrough. It requires a local persistent Supabase configuration and disposable offline character that this environment does not provide. The development guide now contains the reviewed local-only SQL grant and eight-step walkthrough so it can be performed when those prerequisites exist. This is a manual-environment limitation rather than an unverified behavior gap: deterministic combat, transport, client projection, save, and pgTAP tests cover the planned acceptance outcomes.


## Context and Orientation

The server is a Go application under `server/`. The browser client is a TypeScript application under `client/`. Supabase schema migrations and pgTAP database tests live under `supabase/`. Content such as skill IDs and item definitions is compiled into the Go server; durable character state is stored in Supabase and projected to TypeScript through WebSocket messages.

A “learned skill” is represented by a non-nil `*character.Progress` field. An absent pointer means the player does not know that skill. `server/internal/content/skill.go` owns the closed set of skill IDs and display names. `server/internal/character/skills.go` owns the corresponding pointer fields, lookup, learned check, and learning mutation. `server/internal/world/state_players.go` copies those explicit fields when detaching runtime state. The client mirrors this closed shape in `client/src/shared/types.ts`, and `client/src/game-new/ui/CharacterModal.ts` enumerates the rows shown to the player.

A “weapon skill type” is a property of a weapon such as Sword Fighting or Axe Fighting. It maps to a learned `SkillID` for stats, progression, and weapon-hit quest facts. Dual Wielding is not a weapon skill type: it governs using two hands, while the weapon in each hand retains its own type.

An item definition is in `server/internal/content/item.go`. Equipment definitions have an `AllowedSlots` list, and `ItemDefinition.CanEquipIn` answers whether a slot is declared. The default item catalog is in `server/internal/content/item_content.go`. Registry validation and equipment aggregation live in `server/internal/content/item_registry.go`. At present, `validateEquipmentDefinition` requires every equipment type to list exactly the single slot returned by `equipmentSlotForType`, so weapons cannot yet opt into off hand. `GetMainHandWeapon` exists, but no symmetric `GetOffHandWeapon` does.

There are three important equipment admission paths. `server/internal/world/state_items.go` handles live player item actions and must return a protocol-visible reason without mutating inventory on failure. `server/internal/world/runtime_validation.go` validates a detached runtime snapshot when a player is admitted. `server/internal/persistence/supabase_characters.go` validates before durable save. `server/internal/character/equipment.go` also has an equipment helper used by tests and must not be allowed to retain different rules. Keep structural slot legality in content and put the character-dependent “off-hand weapon requires learned Dual Wielding” policy in one reusable character-level helper, then use it at all four boundaries.

The live item-action protocol is in `server/internal/protocol/item_action_messages.go`, with server error mapping in `server/internal/transport/websocket_items.go`. The TypeScript failure union and friendly message are in `client/src/shared/types.ts` and `client/src/game-new/character/CharacterController.ts`. The character modal already lets a selected compatible slot win over the item's first allowed slot, so after Training Sword declares both slots the UI can equip it into a selected off-hand slot without a new drag-and-drop system.

`server/internal/character/battle_stats.go` calculates final player stats. Its scalar attack fields are currently the one main-hand attack. `CalculateEquipmentStatBonuses` sums bonuses from every equipped definition, which is correct for defense and skill bonuses but insufficient for hand-specific weapon attack power. The refactor must separate shared attack power from the two weapon-specific bonuses before applying each hand's skill multiplier. Existing defense, dodge, block, movement, shield behavior, and main-only results must not change.

`server/internal/world/player_effects.go` gathers active stat modifiers, and `world.PlayerFinalBattleStats` applies them. At present Fire can increase attack speed; `character.ApplyStatBuffModifiers` must modify a detached off-hand attack copy as well as the main interval. Do not add a direct damage buff merely to anticipate a future mechanic.

`server/internal/combat/combat.go` owns player auto-attacks. `ProcessPlayerAutoAttacks` locks world state and currently calls `processPlayerAttackLocked` at most once for each selected target. That function combines readiness, range, dodge, block, random damage, cooldown, native skill XP, unarmed learning, quest facts, monster death, character XP, loot, persistence revisions, entity revisions, and publication assembly. The implementation must extract a common hand resolver rather than copy this logic. A “due” hand means its current timestamp minus its last-attack timestamp is at least that hand's final attack interval. Range is also checked per hand.

`PlayerAttackOutcome` carries one presentation and associated authoritative mutations. Returning one outcome per attempted hand fits `server/internal/transport/gameloop.go`, which already loops over a slice. The transport currently accepts one skill level change, so player attack outcomes need an ordered slice while unrelated monster, spell, movement, and status-effect paths keep the existing pointer helper. The player attack result payload is in `server/internal/protocol/combat_messages.go`, mirrored in `client/src/shared/types.ts`, and consumed by `client/src/game-new/combat/BattleController.ts`.

Entity revisions are authoritative sequence numbers attached to world mutations. A positive-damage hand commits its own monster mutation, so two damaging hands in one loop tick may create two consecutive monster revisions and two presentation messages. This is desirable. The delivery layer may coalesce obsolete latest-state snapshots, but must retain both ephemeral attack presentations. A dodge, block, or zero-damage attempt has a presentation and consumes cooldown but does not commit a monster mutation, matching current behavior.

Durable skills are constrained twice in PostgreSQL. The `character_skills` table has a check constraint created in `supabase/migrations/20260604120000_initial_game_schema.sql`. Runtime saves pass JSON to the versioned `public.save_runtime_character_state` function, which delegates replacement to the revoked inner `public.save_runtime_character_state_unversioned` function established by `supabase/migrations/20260727230000_message_delivery_persistence_gate.sql`. A new migration must extend both allowlists without weakening current function permissions or bypassing persistence lineage checks.

The current planning baseline is clean. `server/internal/transport/gameloop.go` contains `monsterMovementTick = 150 * time.Millisecond`; `client/src/game-new/constants.ts` contains `POSITION_SEND_INTERVAL_MS = 220` and `INTERPOLATION_DURATION = 0.21`. Preserve these values when editing nearby files.


## Plan of Work

### Milestone 1: Persist and project the new skill

Add `content.SkillIDDualWielding` with serialized ID `dual_wielding` in `server/internal/content/skill.go`. Include it in `allSkillIDs`, `SkillID.Valid`, and `SkillDisplayName` as “Dual Wielding”. Do not add it to `SkillIDForWeaponSkill`, because it is not a weapon type.

Add `DualWielding *Progress` with JSON key `dualWielding` to `character.Skills` in `server/internal/character/skills.go`. Extend `SkillProgress` and `LearnSkill`. Extend every explicit skill-copy or equality fixture, especially `copySkills` in `server/internal/world/state_players.go`. The generic persistence loops over `content.AllSkillIDs`, so once the mappings are complete, load/save code can recognize the skill without a special database column.

Mirror the ID, optional progress field, and character-modal row in `client/src/shared/types.ts` and `client/src/game-new/ui/CharacterModal.ts`. Ensure summaries or test fixtures that explicitly enumerate all skills include it. Do not add a lesson, quest requirement, instructor option, or starter skill.

Create `supabase/migrations/20260730001000_dual_wielding_skill.sql`, or choose a later unused timestamp if that path exists when implementation begins. Drop and recreate the named `character_skills_skill_id_valid` constraint with all existing IDs plus `dual_wielding`.

In the same migration, update the exact existing inner function rather than replacing the versioned wrapper. Resolve this regprocedure:

    public.save_runtime_character_state_unversioned(
      uuid,text,double precision,double precision,integer,integer,integer,integer,
      integer,integer,double precision,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb,jsonb
    )

Use a guarded `DO` block that obtains `pg_get_functiondef`, replaces the exact old skill allowlist with the same list plus `dual_wielding`, asserts that one replacement occurred, and executes the resulting `CREATE OR REPLACE FUNCTION`. Follow the guarded function-rewrite pattern already used by a later migration in this repository rather than copying an old function body and accidentally dropping newer fields. Revoke permissions again defensively after replacement. Do not grant direct access to the inner function; the versioned outer function remains the service-role entry point.

Add a timestamp-matched pgTAP test under `supabase/tests/`. It must prove that a direct `character_skills` row accepts `dual_wielding`, an unknown ID is rejected, a versioned runtime save accepts and persists the new skill, an invalid skill makes the save atomic, the inner unversioned function remains inaccessible to `public`, `anon`, `authenticated`, and `service_role`, and the outer function retains its intended service-role execution permission. Run the test in a transaction and roll it back.

This milestone is complete when Go skill tests, client type/modal tests, a clean `supabase db reset`, and `supabase test db` all recognize the new skill while no production player receives it automatically.


### Milestone 2: Allow explicitly compatible off-hand weapons and enforce the skill gate

Refactor `validateEquipmentDefinition` in `server/internal/content/item_registry.go`. For non-weapon equipment, preserve the exact current one-slot requirement. For weapons, require a nonempty `AllowedSlots` list containing only unique `content.EquipmentSlotMainHand` and/or `content.EquipmentSlotOffHand`. Reject empty lists, duplicates, armor slots, and invalid slots. Continue requiring positive attack interval/range and one valid native weapon skill type. This allows main-only, off-only, and both-hand future definitions without inventing two-handed behavior.

Change only the Training Sword in `server/internal/content/item_content.go` to:

    AllowedSlots: []content.EquipmentSlot{
        content.EquipmentSlotMainHand,
        content.EquipmentSlotOffHand,
    }

Use the actual package-local qualifier style of that file. Do not change its attack bonus, 2.5-second interval, range, price, required level, quest behavior, or Sword Fighting type. Leave Training Axe and every other current weapon main-hand-only.

Add `(*ItemRegistry).GetOffHandWeapon(equipment PlayerEquipment) (ItemDefinition, bool)` next to `GetMainHandWeapon`. It returns false for an empty slot, a shield, an unknown definition, or any non-weapon.

Create one character-domain policy helper in `server/internal/character/equipment.go`, with this behavior:

    func CanEquipItemInSlot(
        definition content.ItemDefinition,
        slot content.EquipmentSlot,
        skills *Skills,
    ) bool

It first requires `definition.CanEquipIn(slot)`. If the slot is `off_hand` and the item is a weapon, it additionally requires `HasLearnedSkill(skills, content.SkillIDDualWielding)`. All other structurally valid items keep their current requirements. If an existing helper needs a richer result to distinguish structural failure from skill failure, define a small error-returning helper and make the boolean wrapper delegate to it; do not duplicate the policy.

Change `character.EquipItem` to receive the player's `*Skills` alongside character level, and make it call this policy before taking the inventory item. Update its test-only call sites. Although live equipment currently uses the world action path instead of `character.EquipItem`, leaving this older helper unaware of the skill would create contradictory domain behavior.

In `server/internal/world/state_items.go`, add `ErrItemActionSkillRequirement`. Check this requirement after resolving the item and structural slot compatibility but before removing inventory quantity, displacing current equipment, or advancing persistence state. Thus a crafted off-hand equip from an unlearned player fails atomically. Preserve current error precedence: an invalid item or slot remains `invalid_item` or `invalid_slot`; a structurally legal off-hand weapon without the skill becomes `skill_requirement`.

Add `"skill_requirement"` to `validItemActionFailureReason` in `server/internal/protocol/item_action_messages.go`, map the world error to that string in `server/internal/transport/websocket_items.go`, extend the TypeScript union in `client/src/shared/types.ts`, and add a friendly `CharacterController` message such as “Learn Dual Wielding before equipping an off-hand weapon.” Keep the protocol file's current string-literal style rather than introducing a one-off constant.

Apply the same cross-field invariant in `server/internal/world/runtime_validation.go` and the save-item validation in `server/internal/persistence/supabase_characters.go`: if `equipment.OffHand` resolves to a weapon, the snapshot must contain learned Dual Wielding. Keep database table constraints catalog-agnostic; the database stores item IDs and slots but does not own Go's item catalog.

Tests must cover both copies of Training Sword equipped in different slots, a mixed main-hand weapon and off-hand Training Sword, shield behavior, inventory quantity accounting, failure atomicity, unknown/duplicate/armor weapon slot declarations, runtime admission, durable save validation, protocol serialization, transport mapping, controller copy, and modal selected-slot behavior. Existing one-slot equipment definitions and all non-dual equipment tests must keep passing.

This milestone is complete when a learned fixture can equip Training Sword off hand, an unlearned fixture cannot, and the failed attempt leaves both inventory and equipment exactly unchanged.


### Milestone 3: Calculate independent hand stats without regressing normal characters

In `server/internal/character/battle_stats.go`, add:

    type FinalAttackStats struct {
        AttackPower    float64 `json:"attackPower"`
        AttackInterval float64 `json:"attackInterval"`
        AttackRange    float64 `json:"attackRange"`
    }

Extend `FinalBattleStats` additively:

    OffHandAttack              *FinalAttackStats `json:"offHandAttack,omitempty"`
    DualWieldDamageMultiplier  float64           `json:"dualWieldDamageMultiplier,omitempty"`

Keep the existing scalar `AttackPower`, `AttackInterval`, and `AttackRange` as the effective main-hand attack. Do not nest or rename them in this feature. `OffHandAttack` is non-nil only when an off-hand weapon exists and Dual Wielding is learned. `DualWieldDamageMultiplier` is nonzero only in the same active mode. A shield or empty off hand leaves both absent from JSON.

Extract a helper that calculates a `FinalAttackStats` from a shared attack-power base, one optional weapon, that hand's base unarmed values when appropriate, the character's learned skills, and equipment skill bonuses. Use the current formulas exactly: attack power multiplier `1 + skillLevel * 0.04`; interval reduction `min(skillLevel * 0.005, 0.5)`. `effectiveSkillLevel` already returns zero when the native skill is not learned, even if equipment advertises a bonus, and that property must remain.

Separate shared and weapon-specific attack power. Starting from the existing aggregate equipment bonuses, subtract the main weapon's `AttackPowerBonus` and off-hand weapon's `AttackPowerBonus` to obtain non-weapon equipment attack power. Then calculate:

    sharedAttackPower =
        BaseAttackPower
        + character level attack bonus
        + non-weapon equipment attack bonus

    mainRawAttackPower =
        sharedAttackPower
        + main weapon attack bonus, if present

    offHandRawAttackPower =
        sharedAttackPower
        + off-hand weapon attack bonus

Apply the main native skill multiplier only to `mainRawAttackPower` and the off-hand native skill multiplier only to `offHandRawAttackPower`. Do not let one weapon's attack bonus or skill multiplier affect the other. Continue aggregating defense and non-attack equipment bonuses as today.

When main hand is empty, its scalar stats use the current unarmed base interval, range, and learned Unarmed Combat modifier. This remains true whether or not dual wielding is active. Off hand always has a weapon when `OffHandAttack` exists; no off-hand unarmed attack is generated.

Add a pure helper for the penalty:

    func DualWieldDamageMultiplier(level int) float64

It returns zero for an unlearned/nonpositive level if called directly, otherwise `math.Min(1, 0.30+0.005*float64(level))`. The active stat calculation obtains the actual Dual Wielding progress level and does not use native item skill bonuses for it.

Update `ApplyStatBuffModifiers` so attack speed reduces both the scalar main interval and a detached copy of `OffHandAttack`. Because the input and output are value types but the off-hand value is a pointer, never mutate the caller's pointed-to struct in place. Copy it first, modify the copy, and point the returned stats at the copy. This preserves the function's existing value semantics. Future direct damage modifiers belong in this same both-hand boundary, but add none now.

Mirror `FinalAttackStats`, optional `offHandAttack`, and optional `dualWieldDamageMultiplier` in `client/src/shared/types.ts`. Add characterization tests before or alongside the refactor. Existing no-equipment, starter, shield, main Axe, learned/unlearned skill, level bonus, and Fire buff expected values must remain identical. New cases must prove:

- Two Training Swords plus learned level-1 Dual Wielding and unlearned Sword Fighting produce independent main/off raw attack power and multiplier 0.305, with no Sword modifier.
- Learned Sword Fighting modifies both sword hands independently.
- Mixed Axe/Sword applies Axe level only to main and Sword level only to off hand.
- Character base attack and level attack bonus appear fully in both hands.
- Neither weapon's attack bonus leaks into the other hand.
- Fire attack-speed percentage reduces both intervals.
- Level 100 produces 0.80 and level 140 or higher caps at 1.00.
- An empty main hand plus off-hand Training Sword calculates unarmed main stats and sword off-hand stats.
- The input `FinalBattleStats.OffHandAttack` remains unchanged after calling `ApplyStatBuffModifiers`.

This milestone is complete when old non-dual expected values are unchanged and all new two-hand stat cases pass without combat changes.


### Milestone 4: Resolve and schedule attacks per hand

Refactor `server/internal/combat/combat.go` around one common hand resolver. Do not copy the current `processPlayerAttackLocked` into main and off variants. Introduce an internal hand specification with at least:

    type playerHandAttackSpec struct {
        Hand                  content.EquipmentSlot
        Stats                 character.FinalAttackStats
        WeaponSkillType       content.WeaponSkillType
        DamageMultiplier      float64
        WeaponSkillXP         int
        AwardDualWieldingXP   bool
        LastAttackUnix        *int64
    }

The exact private name may vary, but the common resolver must receive all behavior that legitimately differs by hand and continue to own readiness, range, dodge, block, rolled damage, cooldown consumption, native progression, quest facts, death, character XP, loot, persistence revision, entity mutation, and outcome construction.

Change rolled damage to accept a hand's attack power, or construct the smallest compatible stats value, while preserving the existing random formula:

    normalDamage = int(
        attackPower * (0.8 + roll * 0.4)
        - targetDefense
    )

Clamp negative values to zero exactly as today. For a dual hand, then calculate:

    finalDamage = int(float64(normalDamage) * dualMultiplier)

This truncates toward zero and intentionally allows a positive `normalDamage` to become zero. For a normal attack use multiplier 1.0, so the calculation is unchanged.

Add `LastOffHandAttackUnix int64` with `json:"-"` to `world.RuntimePlayer` beside `LastAttackUnix`. It is runtime-only. The existing detach/copy behavior should retain it as a scalar, but it must not enter save JSON, public player state, or database functions.

Keep `LastAttackUnix` as main-hand/normal cooldown. Each attack attempt updates only its referenced timestamp when it reaches the defensive or damage roll. Being on cooldown or out of range does not consume cooldown. Dodge, block, and zero damage do consume it, exactly as the current attack does.

Build two thin orchestration paths:

1. Normal mode runs only a main-hand specification with the scalar main stats, multiplier 1.0, current 5-XP weapon behavior, and no Dual Wielding award.
2. Active dual mode computes final stats once and uses one shared `now` value. It tries main hand first with scalar main stats, then, if the monster is still alive, tries off hand with `OffHandAttack`. A main hand that is not due or is out of its own range does not prevent the off hand. An off hand that is not due or is out of range does not affect main.

Determine native skill type independently from the actual item in each slot. Main with no weapon uses `WeaponSkillUnarmedCombat`; off hand uses its weapon type. In active dual mode, an equipped learned native weapon skill receives exactly 3 XP on a positive final-damage hit. An unlearned native weapon skill receives none. An empty main hand calls the existing learn-and-award unarmed path and therefore receives 5 Unarmed Combat XP, including first-hit learning. Every positive final-damage hand also calls a new `character.AwardDualWieldingXP` worth exactly 5 XP.

Refactor `server/internal/character/xp.go` without changing normal constants. Keep `AwardWeaponSkillXP` at 5 for normal combat. Add named constants `dualWieldingXPPerDamageAction = 5` and `dualWieldWeaponSkillXPPerDamageAction = 3`, an `AwardDualWieldingXP` function, and an amount-aware weapon award used only by dual weapon hands. The amount-aware function must keep the current allowlist that prevents unrelated skills from receiving weapon XP. Magic combat remains on its existing spell path and is not altered merely because `WeaponSkillMagic` exists.

Replace `PlayerAttackOutcome.SkillLevelChange *character.SkillLevelChange` with `SkillLevelChanges []character.SkillLevelChange`. Append a native/unarmed change first if one occurs, then a Dual Wielding change. Other attack outcome types keep their existing single pointer. In `server/internal/transport/gameloop.go`, add a player-attack-specific helper that sends the character-level notification once and loops over all skill changes to emit the existing `skill_level_up` messages. Do not broaden the change to spell, monster, movement, or status-effect producers. Preserve `monsterMovementTick = 150 * time.Millisecond`.

Add `AttackHand content.EquipmentSlot` with JSON key `attackHand` to `protocol.AttackResultPayload`. Every player result sets either `main_hand` or `off_hand`; normal attacks set `main_hand`. Monster attack result messages do not gain this field.

Retain one authoritative mutation per positive hand hit. If both hands deal damage, the server produces two ordered outcomes, two independent monster revisions, and two attack presentations. The first outcome can carry its own quest application and private refresh, followed by the second. If main kills, stop before off hand so character XP, kill facts, target clearing, and loot occur once. If main dodges, blocks, misses through zero damage, is on cooldown, or is out of range while the target remains alive, off hand may still attempt.

Automated tests in `server/internal/combat/` must use deterministic roll sources and prove:

- Existing normal unarmed and every normal weapon behavior is unchanged, including 5 native XP.
- Both due hands create exactly two outcomes in main/off order and reduce HP twice.
- Dodge and block rolls are independent per hand.
- Main on cooldown with off due yields only off; off on cooldown with main due yields only main.
- Per-hand ranges are checked independently.
- A main kill yields one outcome, one character reward, one kill fact, and at most one loot container.
- A main dodge, block, zero damage, cooldown, or out-of-range result does not incorrectly suppress a valid off attack.
- Damage multipliers are 0.305 at Dual level 1, 0.80 at level 100, and 1.00 at level 140 or above.
- A positive normal damage of 1 can truncate to zero after the dual penalty, consumes cooldown, and grants neither XP nor hit fact.
- Two learned same-type weapon hits grant +6 total native XP and +10 Dual Wielding XP.
- Mixed learned Axe/Sword hits grant +3 to each native skill and +10 to Dual Wielding.
- An unlearned weapon type grants only Dual Wielding XP and contributes no stat modifier.
- Empty-main dual combat learns/awards normal Unarmed Combat and awards Dual Wielding, then processes the off-hand weapon.
- When native and Dual Wielding both level on one hit, the outcome contains two changes in native-then-dual order.
- A main-hit level-up does not change the already-snapshotted off-hand damage or interval until the next auto-attack loop.
- Each damaging hand applies its own native weapon-hit quest fact. Only the hand that kills applies the kill fact.

Add transport tests showing two player attack outcomes generate two `attack_result` messages and that two same-hit skill level changes generate two `skill_level_up` messages in deterministic order. Existing semantic-delivery tests must continue to classify attack results as presentations rather than latest state.

This milestone is complete when the dual path is observable entirely through deterministic server tests and all existing non-dual combat tests still pass.


### Milestone 5: Make the behavior legible in the client

Extend `AttackResultMessage` in `client/src/shared/types.ts` with required `attackHand: "main_hand" | "off_hand"` in its payload. Update fixtures and protocol normalization tests that construct exact attack results. `client/src/game-new/combat/BattleController.ts` may continue to render the same damage numbers and dodge/block text; it does not need separate hand animations in this feature. It must tolerate two sequential presentation messages naturally and must not deduplicate them because attacker and target IDs match.

In the Character modal overview, preserve the current `Attack`, `Attack Speed`, and `Range` rows when `offHandAttack` is absent. When it is present, label the scalar fields `Main Attack`, `Main Attack Speed`, and `Main Range`; add `Off-hand Attack`, `Off-hand Attack Speed`, and `Off-hand Range`; and show the effective per-hand damage percentage derived from `dualWieldDamageMultiplier`, for example `30.5%`. Do not describe this value as total damage or add the two hand values together.

The equipment UI should already let a selected off-hand slot receive Training Sword after its allowed slots change. Add tests proving that selecting off hand uses `off_hand`, selecting main hand uses `main_hand`, and an unselected Training Sword retains the current first-allowed-slot default of main hand. Ensure the item detail panel shows both allowed slots without implying that every weapon is now off-hand compatible.

Update `CharacterController` failure handling so `skill_requirement` is clear to a player and does not trigger speculative local equipment state. Existing invalid-slot, missing-item, inventory, and level messages remain unchanged.

This milestone is complete when client tests prove both new presentation fields and when a dual character's modal visibly distinguishes the two attacks while a normal character's overview remains unchanged.


### Milestone 6: Document and verify the complete feature

Update `docs/architecture.md` with the server-authoritative invariant, per-hand stat and scheduling model, and persistence boundary. Update `docs/development.md` with the development-only procedure below. Update the implemented feature summary in `README.md` to mention skill-gated mixed-weapon dual wielding and the Training Sword compatibility. State explicitly that two-handed weapons, hand-specific animations, and the acquisition quest are deferred.

For an authenticated manual development test, stop or log out the target character before altering durable skills. Use the local Supabase SQL editor or `psql` against the development database, replacing the placeholder UUID:

    insert into public.character_skills (
      character_id,
      skill_id,
      level,
      current_experience
    )
    values (
      '<development-character-uuid>',
      'dual_wielding',
      1,
      0
    )
    on conflict (character_id, skill_id) do update
    set
      level = excluded.level,
      current_experience = excluded.current_experience;

This is a development-only acquisition method and must not be added to production UI or gameplay. Re-enter the world so the runtime snapshot loads the skill. Use the existing Sword Fighting lesson to obtain one Training Sword and the merchant to buy another if needed. A mixed test can keep Training Axe main hand and put Training Sword off hand.

Verify manually:

1. Before granting Dual Wielding, select the off-hand equipment slot and attempt to equip Training Sword. Observe the friendly skill-requirement failure and confirm the sword quantity and existing off-hand item are unchanged.
2. Grant the skill while offline and re-enter. Equip Training Sword off hand, including displacing a shield through the normal equipment flow. Confirm the modal shows separate main/off stats and a 30.5% level-1 multiplier.
3. Fight a sufficiently healthy monster with mixed Training Axe/Training Sword. Observe main-hand results before off-hand results when both are due, and observe that their intervals can make only one due on later ticks.
4. Compare skill summaries before and after positive hits. One positive hand adds 5 Dual Wielding XP. A learned weapon type adds 3 XP for its hand. Dodge, block, and final zero damage add none.
5. Equip two Training Swords using two copies. Confirm both slots retain the same item ID independently and both attacks use Sword Fighting when learned.
6. Test an empty main hand with Training Sword off hand. Confirm the main result is unarmed, can learn Unarmed Combat, and is followed by the off-hand sword result when both are due.
7. Apply the existing Fire attack-speed buff and confirm both displayed intervals decrease.
8. Leave and re-enter. Confirm Dual Wielding and the legal off-hand equipment persist.

Use a monster with enough HP to survive the main attack when observing both results. Separately use a low-HP monster to confirm a main kill produces no off-hand result, duplicate character XP, or duplicate loot.


## Concrete Steps

All commands in this section run from `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless the command starts with `cd`. Update the `Progress`, `Surprises & Discoveries`, and `Artifacts and Notes` sections after each stopping point.

First record repository state and the baseline. Do not reset or overwrite unrelated work:

    git status --short
    git diff --check
    cd server && GOCACHE=/tmp/nahuin-go-cache go test ./...
    cd ../client && pnpm test
    cd ..

Expect no `git diff --check` diagnostics. Record exact test totals rather than copying the planning-time counts, because the suite may grow before implementation. If a baseline test fails, capture the exact package/test and prove later that this feature did not conceal it.

Implement Milestone 1 and format only changed Go files:

    gofmt -w <changed-go-files>
    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/world ./internal/persistence
    cd ../client
    pnpm test -- CharacterModal
    cd ..
    supabase db reset
    supabase test db

The database reset is destructive to the local development database. Confirm it is the disposable local Supabase instance before running it; never point this command at a remote or production project. Expect every migration to apply in timestamp order and every pgTAP assertion to pass.

Implement Milestone 2 and run focused item tests:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/world ./internal/persistence ./internal/protocol ./internal/transport
    cd ../client
    pnpm test -- CharacterModal CharacterController itemDetails
    cd ..

Implement Milestone 3 and run stat characterization:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/character ./internal/world
    cd ../client
    pnpm test -- CharacterModal
    cd ..

Implement Milestone 4 and run combat and transport tests normally and with the race detector:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/combat ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/combat ./internal/transport
    cd ..

Implement Milestone 5, then run the complete client suite and type/build checks:

    cd client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build
    cd ..

After documentation and manual setup are ready, run the full final matrix:

    test -z "$(gofmt -l $(rg --files server -g '*.go'))"
    cd server
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    cd ../client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build
    cd ..
    supabase db reset
    supabase test db
    git diff --check
    git status --short

The first command should emit nothing. Go commands should end with successful package lines and no race reports. Client tests should report zero failures, TypeScript should emit no diagnostics, and the build should complete. Record warnings separately; do not call a warning pre-existing without baseline evidence.

For manual exercise, use two terminals:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

and:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Use the URL printed by the client development server. Follow the development-only skill insert and the eight manual checks in Milestone 6. Capture concise evidence such as the displayed stats, skill XP deltas, and ordered `attackHand` payloads; do not include access tokens or character credentials.


## Validation and Acceptance

The feature is accepted only when all of the following user-visible and compatibility behaviors are demonstrated.

A player without Dual Wielding cannot equip Training Sword in `off_hand`. The server returns `item_action_failed` with reason `skill_requirement`, the client explains that Dual Wielding must be learned, and neither inventory nor equipment changes. The same sword remains legal in `main_hand`. Shields and all existing armor slots behave as before.

A player with Dual Wielding can equip Training Sword in either hand, can equip two copies in both hands, and can mix it with any structurally legal main-hand weapon. The server does not require weapon types to match. Current non-Training-Sword weapons remain main-hand-only unless their own content definitions explicitly opt in later.

An off-hand weapon plus learned Dual Wielding activates dual combat. Empty off hand or shield uses the existing normal one-attack path. An off-hand weapon plus empty main hand generates an unarmed main attack and a weapon off-hand attack. Invalid persisted off-hand-weapon-without-skill snapshots are rejected at load/save and do not gain dual behavior.

The character summary and modal expose the established scalar main attack and an optional off-hand attack. Each hand uses the character's full base and level attack contribution, only its own weapon attack bonus, and only its own already-learned native skill modifier. Mixed weapon types show different calculations where their definitions or learned levels differ. Attack-speed buffs decrease both hand intervals. Normal characters retain the existing JSON shape and existing displayed labels.

Every hand uses its own cooldown and range. When both are ready, attack presentations are ordered `main_hand`, then `off_hand`. One hand being unavailable does not suppress the other. Dodge, block, damage, and cooldown consumption are independent. A main-hand kill suppresses off hand and awards kill XP, kill fact, and loot at most once.

The dual damage multiplier is exactly 30.5% at learned level 1, 80% at level 100, and capped at 100% at level 140 and beyond. It is applied after normal random damage and defense. A resulting zero is allowed and follows existing zero-damage progression behavior.

Each positive final-damage dual hand grants exactly 5 Dual Wielding XP. Each equipped learned native weapon skill grants exactly 3 XP for its hand. Two positive same-type weapon hits therefore grant +10 Dual Wielding and +6 native XP; a positive mixed pair grants +10 Dual Wielding and +3 to each learned native type. An unlearned native type gets neither stats nor XP. Empty-main unarmed preserves its normal 5 XP/first-hit learning and also grants 5 Dual Wielding. Dodge, block, and final zero grant no attack-skill XP or weapon-hit facts.

One hand can level both its native skill and Dual Wielding. The player receives two existing `skill_level_up` messages in native-then-dual order. Two attack results with the same attacker/target in one loop tick both reach the client and identify their hand.

`dual_wielding` survives a versioned save and reload. The database check accepts it and rejects unknown skill IDs. The inner unversioned save function remains revoked, and the outer persistence-revision gate remains the only service-role save entry point. Legal off-hand equipment survives save/re-entry.

All existing normal attack, monster attack, spell, shield, unarmed, quest lesson, loot, character XP, persistence revision, delivery, equipment, and UI tests pass. No two-handed behavior or acquisition quest is present.


## Idempotence and Recovery

Source edits and test commands are repeatable. Use `apply_patch` or careful file-scoped edits, format only touched Go files during milestones, and inspect `git diff` after each milestone. Never use `git reset --hard` or `git checkout --` to clear failures; unrelated changes belong to the user.

The SQL migration is immutable after it has been shared or applied outside a disposable local database. During local-only development it is safe to edit the not-yet-shared migration and repeat `supabase db reset`. If the timestamp has already been applied to a non-disposable environment, create a later corrective migration rather than changing history. The migration's function rewrite must fail loudly if the expected old allowlist is absent, preventing a silent partial update.

`supabase db reset` destroys local development data. Run it only against the local stack after verifying the target. The pgTAP file rolls its own fixture transaction back. The development-only `INSERT ... ON CONFLICT` is repeatable and only resets that test character's Dual Wielding level/XP to the stated values; run it while the character is offline to avoid a live runtime snapshot later overwriting it.

If implementation stops after the new skill but before the equipment gate, the skill is harmless and no item permits off hand. If it stops after Training Sword slot generalization but before combat, do not merge: the equipment admission and runtime/save invariant must land in the same milestone so an unusable or invalid off-hand state cannot persist. If it stops during the combat refactor, keep the normal wrapper passing its characterization tests before adding dual orchestration.

Do not reset `LastAttackUnix` or `LastOffHandAttackUnix` on item swaps as a recovery mechanism. They are runtime-only and naturally reset when a new runtime player session is constructed. A server restart therefore resets attack cooldowns just as it resets the current main attack cooldown; no database repair is required.

If a manual test character becomes invalid because an off-hand weapon was inserted before the skill, either grant `dual_wielding` to that offline development character or unequip/delete only that explicit off-hand equipment row through a reviewed local SQL statement. Do not bulk-delete equipment or character state.


## Artifacts and Notes

At planning time:

    $ git status --short
    <no output>

    $ rg -n "POSITION_SEND_INTERVAL_MS|INTERPOLATION_DURATION|monsterMovementTick" \
        client/src/game-new/constants.ts server/internal/transport/gameloop.go
    server/internal/transport/gameloop.go:14:const monsterMovementTick = 150 * time.Millisecond
    client/src/game-new/constants.ts:8:export const POSITION_SEND_INTERVAL_MS = 220;
    client/src/game-new/constants.ts:10:export const INTERPOLATION_DURATION = 0.21;

Useful arithmetic examples for deterministic tests:

    level 1:   penalty = 0.70 - 0.005 = 0.695; multiplier = 0.305
    level 100: penalty = 0.70 - 0.500 = 0.200; multiplier = 0.800
    level 140: penalty = 0.70 - 0.700 = 0.000; multiplier = 1.000
    level 200: raw multiplier = 1.300; capped multiplier = 1.000

    normal post-defense damage 10 at level 1:
      int(10 * 0.305) = 3

    normal post-defense damage 1 at level 1:
      int(1 * 0.305) = 0
      cooldown consumed; no XP; no weapon-hit fact

Do not treat two hands as one combined attack:

    main readiness -> main range -> main dodge -> main block -> main damage -> main progression
    if target alive:
      off readiness -> off range -> off dodge -> off block -> off damage -> off progression

The latest-state monster publication may be coalesced by the delivery system, but these two `attack_result` presentations must remain separately deliverable.

Append focused test names, concise passing output, and manual observations here as implementation proceeds. Never paste secrets, full WebSocket authorization headers, or production character identifiers.

Fresh implementation baseline (2026-07-30 00:28Z):

    $ git status --short
    <no output>

    $ git diff --check
    <no output>

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test ./...
    ok  nahuin/server/internal/{character,combat,content,interaction,magic,persistence,protocol,questflow,spatial,transport,world}
    ?   nahuin/server/cmd/game-server [no test files]

    $ cd client && pnpm test
    Test Files  34 passed (34)
    Tests       127 passed (127)

    $ supabase db reset
    Finished supabase db reset on branch quests-npc.

    $ supabase test db
    Files=4, Tests=122
    Result: PASS

Milestone 1 verification (2026-07-30 00:37Z):

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/content ./internal/character ./internal/world
    ok  nahuin/server/internal/{content,character,world}

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test ./internal/persistence
    ok  nahuin/server/internal/persistence  0.904s

    $ cd client && pnpm test -- CharacterModal
    Test Files  34 passed (34)
    Tests       127 passed (127)

    $ supabase db reset
    Applying migration 20260730001000_dual_wielding_skill.sql...
    Finished supabase db reset on branch quests-npc.

    $ supabase test db
    Files=5, Tests=141
    Result: PASS

Milestone 2 verification (2026-07-30 00:45Z):

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/content ./internal/character ./internal/world ./internal/protocol
    ok  nahuin/server/internal/{content,character,world,protocol}

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/persistence ./internal/transport
    ok  nahuin/server/internal/persistence  0.828s
    ok  nahuin/server/internal/transport    2.322s

    $ cd client && pnpm test -- CharacterModal CharacterController itemDetails
    Test Files  34 passed (34)
    Tests       128 passed (128)

Milestone 3 verification (2026-07-30 01:08Z):

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/character ./internal/world
    ok  nahuin/server/internal/character  1.181s
    ok  nahuin/server/internal/world      0.824s

    $ cd client && pnpm exec tsc --noEmit
    <no output>

Milestone 4 verification (2026-07-30 01:16Z):

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test \
        ./internal/combat ./internal/protocol ./internal/transport
    ok  nahuin/server/internal/combat
    ok  nahuin/server/internal/protocol   0.770s
    ok  nahuin/server/internal/transport  1.743s

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test -race \
        ./internal/combat ./internal/transport
    ok  nahuin/server/internal/combat     1.493s
    ok  nahuin/server/internal/transport  7.669s

Milestone 5 verification (2026-07-30 01:17Z):

    $ cd client && pnpm test
    Test Files  34 passed (34)
    Tests       131 passed (131)

    $ cd client && pnpm exec tsc --noEmit
    <no output>

    $ cd client && pnpm run build
    ✓ 825 modules transformed.
    ✓ built in 2.37s

The client build emitted Vite's chunk-size advisory for the 699.75 kB main JavaScript bundle. It is a non-failing optimization warning; this plan does not change code splitting or bundle architecture.

Milestone 6 verification (2026-07-30 01:34Z):

    $ cd server && rg --files -g '*.go' | xargs gofmt -l
    <no output>

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go vet ./...
    <no output>

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test ./...
    all packages passed

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test -race ./...
    all packages passed

    $ cd client && pnpm test
    Test Files  34 passed (34)
    Tests       131 passed (131)

    $ cd client && pnpm exec tsc --noEmit
    <no output>

    $ cd client && pnpm run build
    ✓ 825 modules transformed.
    ✓ built in 2.37s

    $ supabase db reset
    Applying migration 20260730001000_dual_wielding_skill.sql...
    Finished supabase db reset on branch quests-npc.

    $ supabase test db
    Files=5, Tests=141
    Result: PASS

    $ curl -sS -i http://localhost:8080/healthz
    HTTP/1.1 200 OK
    {"status":"ok"}

    $ browser smoke at http://localhost:5173/
    title: Nahuin
    final URL: http://localhost:5173/auth
    visible region: Enter the world

The browser smoke proves the client bundle renders and routes to authentication. It deliberately does not claim the authenticated combat walkthrough: the available server environment lacks `SUPABASE_SERVICE_ROLE_KEY`, and the configured Supabase endpoints are remote. No access token, credential, remote character, or durable remote row was read or changed.


## Interfaces and Dependencies

No new third-party dependency is required. Use Go's existing `math` package for clamping/truncation, the current content registry and character progress abstractions, Vitest for client tests, Go's standard test/race tooling, and Supabase pgTAP for database behavior.

The following public or cross-package interfaces must exist by completion.

In `server/internal/content/skill.go`:

    const SkillIDDualWielding SkillID = "dual_wielding"

`SkillIDDualWielding` must participate in `AllSkillIDs`, `Valid`, and `SkillDisplayName`, but not `SkillIDForWeaponSkill`.

In `server/internal/character/skills.go`:

    type Skills struct {
        // existing fields remain
        DualWielding *Progress `json:"dualWielding,omitempty"`
    }

`SkillProgress`, `HasLearnedSkill`, `LearnSkill`, and detached copies must support it.

In `server/internal/content/item_registry.go`:

    func (registry *ItemRegistry) GetOffHandWeapon(
        equipment PlayerEquipment,
    ) (ItemDefinition, bool)

Weapon definitions may list one or both of `main_hand` and `off_hand`; non-weapons retain exact current slots. Training Sword lists both.

In `server/internal/character/equipment.go`, expose one reusable character-dependent admission policy equivalent to:

    func CanEquipItemInSlot(
        definition content.ItemDefinition,
        slot content.EquipmentSlot,
        skills *Skills,
    ) bool

If an error-returning variant is needed for protocol mapping, it remains the single source of truth. Live actions, runtime admission, save validation, and character helper tests must consume the same rule.

Update the existing helper signature so it cannot equip without the relevant character skills:

    func EquipItem(
        items *content.ItemRegistry,
        inventory *[]InventoryItem,
        equipment *content.PlayerEquipment,
        characterLevel Progress,
        skills *Skills,
        inventoryItemID string,
        slot content.EquipmentSlot,
    ) bool

In `server/internal/character/battle_stats.go`:

    type FinalAttackStats struct {
        AttackPower    float64 `json:"attackPower"`
        AttackInterval float64 `json:"attackInterval"`
        AttackRange    float64 `json:"attackRange"`
    }

    type FinalBattleStats struct {
        // every existing field remains
        OffHandAttack             *FinalAttackStats `json:"offHandAttack,omitempty"`
        DualWieldDamageMultiplier float64           `json:"dualWieldDamageMultiplier,omitempty"`
    }

    func DualWieldDamageMultiplier(level int) float64

The helper returns zero for nonpositive levels and caps positive results at one. `ApplyStatBuffModifiers` preserves value semantics for the optional pointer.

In `server/internal/world/state_players.go`:

    LastOffHandAttackUnix int64 `json:"-"`

In `server/internal/character/xp.go`, provide behavior equivalent to:

    func AwardDualWieldingXP(skills *Skills) *SkillLevelChange

    func AwardWeaponSkillXPAmount(
        skills *Skills,
        weaponSkillType content.WeaponSkillType,
        amount int,
    ) *SkillLevelChange

The amount-aware name may remain unexported if only combat needs it through a purpose-specific exported `AwardDualWieldWeaponSkillXP`; choose the narrowest interface. Normal `AwardWeaponSkillXP` remains exactly 5 XP.

In `server/internal/combat/combat.go`:

    type PlayerAttackOutcome struct {
        // existing fields remain
        SkillLevelChanges []character.SkillLevelChange
    }

The old singular player-attack field is removed after all its call sites and tests migrate. Do not alter similarly named fields in spell, monster, movement, or status-effect outcomes.

In `server/internal/protocol/combat_messages.go`:

    type AttackResultPayload struct {
        // existing fields remain
        AttackHand content.EquipmentSlot `json:"attackHand"`
    }

Only player attack results use this payload; `MonsterAttackResultPayload` remains unchanged.

In `server/internal/protocol/item_action_messages.go`, `validItemActionFailureReason` accepts the exact new literal:

    "skill_requirement"

The transport maps only `world.ErrItemActionSkillRequirement` to that reason, and the client mirrors the exact string.

In `client/src/shared/types.ts`, add structures equivalent to:

    export type SkillId =
      // existing IDs
      | "dual_wielding";

    export interface FinalAttackStats {
      attackPower: number;
      attackInterval: number;
      attackRange: number;
    }

    export interface FinalBattleStats {
      // existing fields remain
      offHandAttack?: FinalAttackStats;
      dualWieldDamageMultiplier?: number;
    }

    export interface Skills {
      // existing fields remain
      dualWielding?: Progress;
    }

The existing attack-result payload gains:

    attackHand: "main_hand" | "off_hand";

The item-action failure union gains:

    "skill_requirement"

The database migration must preserve the exact versioned save signature and permissions. It changes only the valid skill set understood by `character_skills` and the inner JSON replacement function. There is no new table, column, trigger, RPC, package, WebSocket message type, or external service.


Revision note (2026-07-30, Codex): Created the initial self-contained ExecPlan after repository-wide design research and the completed gameplay discussion. It includes Training Sword dual-slot compatibility, exact per-hand damage and progression rules, an additive battle-stat/protocol design, persistence migration safeguards, compatibility boundaries, and automated plus development-only manual acceptance paths. No gameplay implementation was made while authoring this plan.

Revision note (2026-07-30, Codex): Recorded the clean implementation baseline required before source edits, including Go, client, local migration reset, pgTAP results, and the preserved timing constants.

Revision note (2026-07-30, Codex): Marked Milestone 1 complete and recorded its implementation, database-permission coverage, exact verification results, and the loopback-listener requirement discovered in focused persistence tests.

Revision note (2026-07-30, Codex): Marked Milestone 2 complete and recorded the generalized weapon-slot contract, the shared character-dependent skill gate, atomic admission boundaries, and focused verification evidence.

Revision note (2026-07-30, Codex): Marked Milestone 3 complete and recorded the additive per-hand stat model, damage multiplier boundary cases, value-safe buff behavior, and unchanged non-dual characterization evidence.

Revision note (2026-07-30, Codex): Marked Milestone 4 complete and recorded the shared per-hand resolver, independent scheduling and progression semantics, deterministic combat/transport coverage, race-detector results, and the unchanged 150 ms game-loop timing.

Revision note (2026-07-30, Codex): Marked Milestone 5 complete and recorded the client protocol/UI behavior, preserved normal labels, dual per-hand presentation, exact client verification totals, and the non-failing Vite bundle-size advisory.

Revision note (2026-07-30, Codex): Marked Milestone 6 and the ExecPlan complete after the full Go, race, static, client, build, migration, pgTAP, backend-health, and client-boot checks. Recorded the safe refusal to mutate remote Supabase without a service-role credential/disposable character, the automated acceptance substitutes, final compatibility conclusions, documentation coverage, and explicit deferred scope.
