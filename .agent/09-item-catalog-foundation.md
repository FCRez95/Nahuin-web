# Build an immutable, category-aware item catalog

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root.

This work follows the completed `.agent/05-content-source-composition-refactor.md` and `.agent/08-rookguard-stage2-shop-keeper-and-merchant-gameplay.md` ExecPlans. Those plans established the explicit aggregate `content.Registry`, source composition, the Shop Keeper's immutable merchant catalog, unified stack inventory, durable coins, and authoritative merchant trades. This document restates every part of that result needed for the item-catalog refactor. A reader must be able to implement this plan from the current repository and this file without access to the design conversation.

## Purpose / Big Picture

After this refactor, Nahuin has one immutable, validated item catalog owned by the aggregate `content.Registry`. An item says whether it is equipment, a consumable, or an ingredient. Common identity and description fields live at the top level, while equipment-only and consumable-only data live in distinct nested definitions. All ten existing equipment items retain their IDs, names, equipment behavior, combat values, quest rewards, loot behavior, and Shop Keeper availability.

This is the foundation for later consumable and ingredient gameplay, not that gameplay itself. This plan adds no health potion, ingredient, food, fed timer, item-use command, contextual Use button, carry weight, or new inventory bag. The current Equipment tab remains named `Equipment`, and its three columns remain Equipment, Details, and Inventory. Existing item details gain authored descriptions and read the new schema, but current equipment actions behave exactly as before.

A player can observe the finished result by opening the Character Menu's Equipment tab, selecting any equipped or inventory item, and seeing its new description while equip and unequip continue working. The same category-aware definition appears in Loot and Shop details. A developer can observe the architectural result by constructing two independent content registries, proving their item catalogs cannot mutate one another, and by finding no package-global item-definition map or package-global `GetItemDefinition` lookup.

## Progress

- [x] (2026-07-26 01:44Z) Read `AGENTS.md`, `.agent/PLANS.md`, the completed content-source and merchant ExecPlans, and the current content, character, combat, world, protocol, transport, persistence, client item-view, documentation, and test paths.
- [x] (2026-07-26 01:44Z) Confirmed the approved design: one unified inventory; aggregate-owned immutable item definitions; `ItemKind` values for equipment, consumable, and ingredient; `EquipmentType` replacing the misleading equipment-only `ItemType`; common descriptions; nested equipment and consumable definitions; unchanged stack and instance-ID semantics; and no new item or item-use behavior in this plan.
- [x] (2026-07-26 01:44Z) Mapped every current global item lookup, including the less obvious battle-stat, movement-speed, healing, spell, persistence, quest-reward, monster-loot, merchant, and protocol paths.
- [x] (2026-07-26 01:44Z) Verified the authoring baseline. Every non-combat Go package passes. The full Go sweep retains exactly the four previously documented action-six weapon-lesson failures. All 17 client test files and 42 tests pass, TypeScript passes, and the production build transforms 819 modules with only the existing large-chunk warning. The worktree was clean before this plan file was created.
- [x] (2026-07-26 01:44Z) Created this implementation-ready ExecPlan. No application code, test behavior, database schema, map data, item asset, or active documentation was changed.
- [x] (2026-07-26 02:30Z) Revised the plan after review: aligned milestone audits with their migration boundaries, added an exact client proxy command and Supabase prerequisites, removed the dormant two-handed field from the target schema, restricted equipment weapons to the four currently supported item weapon skills, and explicitly deferred immutable loot-table ownership while retaining startup and runtime defenses.
- [x] (2026-07-26 03:00Z) Revised the plan after a second review: made current slot validation exact while leaving the schema extensible for future dual wielding, narrowed prepared-spell and monster-status consumers to `*content.ItemRegistry`, made unknown inventory projection an explicit propagated error, and added exact pre-refactor battle-stat characterization vectors.
- [x] (2026-07-26 03:08Z) Before Milestone 1: added and passed the four-vector battle-stat characterization test against the pre-refactor global catalog and `hasShield` signature.
- [x] (2026-07-26 03:13Z) Milestone 1: defined the final item model and immutable registry, installed it in `content.Registry`, moved item cross-references to aggregate validation, validated default monster loot at startup, and passed the content package and ownership audit. Downstream server callers intentionally remain for Milestone 2.
- [x] (2026-07-26 03:23Z) Milestone 2: migrated every authoritative server consumer to the installed item registry, simplified runtime inventory and loot records, propagated projection errors, injected persistence validation, passed all listed non-combat and race suites, and retained only the four documented action-six combat baseline failures.
- [x] (2026-07-26 03:29Z) Milestone 3: migrated the TypeScript contract and shared item presentation, added descriptions, preserved current actions, updated architecture documentation, passed all automated and credential-free acceptance checks, and recorded the authenticated Character/Loot/Shop/save walkthrough as pending because this environment has no Supabase credentials.

## Surprises & Discoveries

- Observation: The current item “registry” is an exported package-global mutable map rather than a registry value.
  Evidence: `server/internal/content/item_registry.go` declares `var ItemRegistry = map[string]ItemDefinition` and `GetItemDefinition` reads it directly. Any package can replace entries, delete entries, or mutate an entry's shared `AllowedSlots` backing array.

- Observation: Returning an `ItemDefinition` map value is not a deep copy.
  Evidence: Go copies the struct, but the copied `AllowedSlots` slice header still points to the same backing array. The future nested `Equipment *EquipmentDefinition` and `Consumable *ConsumableDefinition` pointers would also share memory unless construction and lookup explicitly copy them.

- Observation: The aggregate registry currently owns quests, NPCs, quest dialogues, information dialogues, action dialogues, and merchants, but not items.
  Evidence: `server/internal/content/registry.go::Registry`, `contentDefinitions`, `mergeContentDefinitions`, `NewRegistry`, and `NewDefaultRegistry` have no item field or item constructor argument.

- Observation: Quest and merchant subregistries currently reach sideways into the global item map during their own structural validation.
  Evidence: `validateQuestDefinition` reads `ItemRegistry` for acceptance rewards, while `validateMerchantDefinition` calls `GetItemDefinition`. Once item catalogs are registry instances, those cross-catalog checks belong in `Registry.validateCrossReferences`; the standalone quest and merchant registries can still validate ID syntax, duplicates, prices, and all of their own internal rules.

- Observation: Equipment-derived battle statistics hide a global content dependency several layers below the server.
  Evidence: `character.CalculatePlayerFinalBattleStats` calls package-level equipment helpers, `world.PlayerFinalBattleStats` calls that function, and snapshots, movement speed, player attacks, monster attacks, healing, and spells call the world or character helper. Removing the global lookup therefore requires explicit item-registry propagation through these paths, not only edits in `content`.

- Observation: `AllowedSlots` is executable authority, not presentation-only metadata.
  Evidence: `character.EquipItem` accepts a requested slot when `ItemDefinition.CanEquipIn` finds it in `AllowedSlots`, and `PlayerEquipment.SetItemIDForSlot` then writes any recognized slot. Without exact catalog validation, a malformed helmet containing both `head` and `main_hand` would be equippable in the main hand.

- Observation: Most top-level gameplay services already possess the aggregate registry.
  Evidence: `transport.Server` stores `Content *content.Registry`; world movement, NPC actions, merchants, runtime validation, quest acceptance, player auto-attacks, monster attacks, interaction, world snapshots, and character summaries already accept the aggregate registry. Prepared spells, monster status effects, equipment mutation, and several projection helpers are the principal signatures that still need the dependency added.

- Observation: Runtime inventory contains redundant presentation fields that are not durable authority.
  Evidence: `character.InventoryItem` stores `Name` and `ItemType`, but Supabase persists only `item_id` and `quantity`. Loading hydrates the presentation fields from the global registry, while character, merchant, and quest summaries resolve the complete definition again from `ItemID`. Inventory mutation stacks by `ItemID`, not by either redundant field.

- Observation: `InventoryItem.InstanceID` is a current runtime stack handle, not the item definition ID and not a durable identity promise.
  Evidence: loaded stacks use the Supabase row UUID; loot uses its loot-item instance ID; newly granted or purchased stacks begin with the item ID; `AddInventoryItem` merges by `ItemID`; and save-and-leave deletes and recreates inventory rows. A client must use the instance ID from its current authoritative summary, but code must not rewrite every instance ID to the item ID.

- Observation: The current inventory already supports non-equipment stacks at the storage level.
  Evidence: `AddInventoryItem` merges any `InventoryItem` by `ItemID`, `TakeInventoryItemQuantity` removes a requested quantity by current instance ID, persistence stores item ID and quantity without an equipment discriminator, and runtime validation requires one positive stack per item ID. No second inventory or schema migration is needed.

- Observation: Monster loot tables are already item-category agnostic, but loot-container projection assumes equipment.
  Evidence: `content.LootTableEntry` contains only item ID, chance, and quantity bounds. `content.RollLoot` returns only item ID and quantity. The later `world.NewLootContainer` calls the global item lookup and copies `Name` and equipment-only `ItemType` into `LootItemInstance`.

- Observation: Unknown monster-loot item IDs are currently discarded at runtime instead of failing content startup.
  Evidence: `world.NewLootContainer` continues when `GetItemDefinition(roll.ItemID)` fails. The default loot tables should be checked against the installed default item registry during startup while retaining the current table and rolling algorithm, and the runtime rejection path must remain tested because the exported table is still mutable.

- Observation: The current monster-loot table is exported mutable state and `RollLoot` reads it for every roll.
  Evidence: `server/internal/content/loot.go` declares `var MonsterLootTables = map[string][]LootTableEntry`, and `RollLoot` indexes that map directly. No current production caller mutates it, so immutable ownership is deferred, but startup validation is only a check of the initial authored state and cannot prove that later mutation is impossible.

- Observation: The protocol already sends complete item definitions in every important private item view.
  Evidence: `InventoryItemSummary`, `MerchantCatalogItemPayload`, and `LootItemInstance` include `content.ItemDefinition`; `CharacterSummaryResponse.EquippedItems` also contains definitions. Runtime inventory does not need to duplicate presentation fields for the client to render an item.

- Observation: Inventory projection currently has inconsistent unknown-item handling.
  Evidence: `protocol.BuildInventorySummary` silently skips a runtime row when the global lookup fails. Merchant projection notices the shortened result through a separate length check, while Character Summary and quest-grant projection can return a partial inventory. The final shared helper must return an error so every caller follows one no-omission rule.

- Observation: Existing battle-stat tests do not characterize the complete result before the dependency refactor.
  Evidence: `server/internal/character/battle_stats_learning_test.go` checks one exact unlearned shield defense and one relative learned-shield increase, but it does not lock the complete `FinalBattleStats` vector for the base, starter, weapon-only, or shield-only loadout.

- Observation: The shared client item renderer assumes every definition is equipment.
  Evidence: `client/src/game-new/ui/itemDetails.ts` reads `itemType`, required level, allowed slots, attack values, weapon skill, the dormant `twoHanded` flag, and skill bonuses without a kind check. `CharacterController` and `targetSlotForInventoryItem` also read top-level `allowedSlots`. No production item sets `twoHanded`, and no server equipment rule gives it gameplay meaning.

- Observation: The current equipment command path is intentionally provisional but is not modernized here.
  Evidence: `CharacterController` schedules a 250 ms HTTP refresh after equip or unequip, and the server responds with `character_refresh_required` rather than a correlated authoritative result. The approved consumables-and-ingredients plan will modernize equip/unequip alongside item-use requests; changing it here would mix two independently reviewable refactors.

- Observation: No database migration is required for the catalog or runtime-inventory cleanup.
  Evidence: `character_inventory` and the full-save RPC already persist only `item_id` and `quantity`, while `character_equipment` persists slot and item ID. The new description, item kind, and nested definitions are immutable server content projected over existing responses.

- Observation: Stack quantity is gameplay-unlimited at this stage.
  Evidence: there is no slot count, item stack cap, weight, or carry capacity. Existing durable quantities must remain positive and within the database integer's technical range, but this plan does not add a gameplay limit, split stacks by item kind, or introduce weight-aware atomic addition.

- Observation: The current baseline is intentionally not fully green.
  Evidence: `GOCACHE=/tmp/nahuin-go-cache go test ./...` fails only the axe, sword, club, and distance subtests of `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` because action six finds the slime already dead. Every non-combat package passes. The client has 17 passing files and 42 passing tests, and its production build transforms 819 modules.

- Observation: Focused combat fixtures that formerly passed a nil aggregate registry still resolved equipment through the removed global catalog.
  Evidence: After explicit registry injection, the armed branch of `TestUnarmedCombatIsLearnedOnlyByPositiveUnarmedDamage` initially interpreted `training_sword` as unarmed because the test passed nil content. Supplying the default aggregate registry restored the intended armed fixture while the truly unarmed branches continue to use a nil item registry and fail closed.

- Observation: The real server can validate default catalog construction and serve health without Supabase, but this workspace cannot perform the authenticated persistence walkthrough.
  Evidence: The real process constructed `NewDefaultRegistry`, loaded the maps, and returned `200 {"status":"ok"}` on port 18080 while reporting that `SUPABASE_URL`, `SUPABASE_ANON_KEY`, and `SUPABASE_SERVICE_ROLE_KEY` were unavailable. Per the plan, manual Character, Loot, Shop, quest-grant, and save/reconnect steps 2–10 remain pending rather than being inferred from automated tests.

## Decision Log

- Decision: Keep one player inventory for equipment, consumables, and ingredients.
  Rationale: The existing inventory and persistence model is already a generic stack collection keyed by item ID. Separate bags would duplicate persistence, merchant, loot, summary, and validation flows without providing a current gameplay benefit.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add the item catalog to the aggregate `content.Registry` as an immutable `ItemRegistry`.
  Rationale: The running server should have one explicitly constructed content authority. This removes package-global mutation, permits isolated registry fixtures, and lets aggregate startup validation prove quest, merchant, and default loot references against the exact installed catalog.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Remove the exported global `ItemRegistry` map and package-level `GetItemDefinition` in the final state; do not retain a second default-catalog compatibility authority.
  Rationale: A compatibility global would preserve the ambiguity this refactor is meant to remove and could let a custom aggregate registry validate against one catalog while gameplay resolves another.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Use the top-level discriminator `ItemKind` with exact values `equipment`, `consumable`, and `ingredient`.
  Rationale: Equipment slot type and broad item category are different concepts. A dedicated kind makes the distinction explicit in Go, JSON, TypeScript, validation, and future contextual UI actions.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Rename the existing equipment-only `ItemType` concept to `EquipmentType` and move it into `EquipmentDefinition`.
  Rationale: Names such as helmet, chest, weapon, and shield identify kinds of equipment, not kinds of all items. The nested name prevents future confusion with item kind.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Put `ItemID`, `Name`, `Description`, and `ItemKind` on `ItemDefinition`; put equipment-only and consumable-only fields behind optional nested pointers.
  Rationale: Common presentation and identity should be available for every item, while impossible combinations should be rejected rather than represented by many irrelevant zero-value fields.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Give the initial `ConsumableDefinition` one fixed `HealthRestoreAmount` field and do not build a general effect engine.
  Rationale: The next gameplay plan needs one fixed-health potion. A closed, minimal value expresses that approved behavior without inventing cooldowns, scripts, effect lists, food recovery, mana restoration, or future alchemy semantics.
  Date/Author: 2026-07-25 / Codex.

- Decision: Require deep copies at item-registry construction and on `Get` and `All`.
  Rationale: Copying only the outer Go struct would retain caller-owned nested pointers and `AllowedSlots` backing arrays. Both ingress and egress copying are required to make canonical installed content effectively immutable.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Do not add special deep-copy code for `SkillBonuses`.
  Rationale: `SkillBonuses` currently contains only integer value fields, so copying its containing equipment definition copies it completely. If it later gains a slice, map, or pointer, the copy helper must be extended then.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Move item-existence checks for quest acceptance rewards and merchant catalog entries to `Registry.validateCrossReferences`.
  Rationale: Standalone subregistries own structural validation; the aggregate owns references between catalogs. This preserves reusable fixtures and ensures checks use the exact installed item registry rather than a hidden default.
  Date/Author: 2026-07-25 / Codex.

- Decision: Preserve the current exported mutable monster-loot table and rolling algorithm in this plan, validate its startup state against the installed default item registry, and use that registry when materializing loot; defer immutable loot ownership or aggregation into `content.Registry`.
  Rationale: Loot entries already reference item IDs and therefore support every item kind, and no current production caller mutates the table. Startup validation still catches invalid authored defaults, while the runtime unknown-item guard remains necessary and tested because validation cannot make the exported map immutable.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Remove the dormant `TwoHanded` field from the new Go and TypeScript item schemas and remove its unused detail row instead of adding validation for unsupported two-handed equipment.
  Rationale: No current item sets the flag and no equip, slot-reconciliation, combat, or inventory behavior implements it. Keeping an accepted but behaviorless flag would describe a state the game cannot honor; a future two-handed feature should introduce its data and rules together.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Make milestone audits match the migration boundary that can satisfy them.
  Rationale: Milestone 1 deliberately leaves downstream callers for Milestone 2, so only the content package can be required to have removed legacy declarations at that checkpoint. Repository-wide server caller removal is a Milestone 2 acceptance condition.
  Date/Author: 2026-07-25 / Codex.

- Decision: Use one exact server/client port pairing in manual validation and distinguish credential-free checks from the authenticated persistence walkthrough.
  Rationale: The server smoke command binds port 18080 while Vite otherwise proxies to 8080. Authenticated entry and save-and-reconnect also require configured Supabase client and server credentials, so those steps cannot be claimed when only the health check and automated tests ran.
  Date/Author: 2026-07-25 / Codex.

- Decision: Require exactly one currently supported slot for every equipment definition: helmet/head, chest/chest, legs/legs, boots/feet, shield/off hand, and weapon/main hand.
  Rationale: The server trusts `AllowedSlots` when equipping, so authoring discipline alone cannot provide a validated catalog. Keeping the field as a slice preserves the model needed for future dual wielding; that feature will expand the weapon rule to off hand or both hands together with the required equip, stat, and combat behavior.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Pass `*content.ItemRegistry`, not the aggregate `*content.Registry`, to prepared-spell and monster-status processing.
  Rationale: These combat paths need item definitions for final-stat calculation and loot materialization but do not consume quests, NPCs, dialogues, or merchants. The server remains the aggregate owner and supplies `s.Content.Items()` as the narrow explicit dependency.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Make inventory projection return and propagate an error for every unknown item rather than filtering invalid rows.
  Rationale: Runtime validation is not performed before every projection, and a partial private inventory can conceal an authoritative-state defect. One fallible helper gives Character, quest, and merchant responses the same fail-closed behavior and identifying diagnostic.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add exact battle-stat characterization tests before changing item lookup or function signatures.
  Rationale: Numeric before/after assertions independently prove that explicit registry injection preserves current combat semantics; a later test written only after the refactor could accidentally encode changed behavior as the new expectation.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Remove `Name` and `ItemType` from runtime `character.InventoryItem`.
  Rationale: They are derived presentation data, are not persisted, and can disagree with canonical content. `InstanceID`, `ItemID`, and `Quantity` are the complete current runtime stack record.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Preserve current inventory stack and `InstanceID` semantics.
  Rationale: One stack per item ID already supports the approved feature. The instance ID remains an opaque current-session stack handle that may change after persistence/reconnect; changing it to a durable item identity would be a separate inventory redesign.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Keep stack quantities gameplay-unlimited and defer weight/carry capacity.
  Rationale: A later system will limit total carried weight rather than impose arbitrary per-item stack caps. This plan retains positive quantities and existing technical integer safeguards but adds no capacity rule or weight field.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Keep the Character Menu tab named `Equipment` and preserve its current three-column labels and equip/unequip behavior.
  Rationale: The later consumables-and-ingredients plan will rename the tab to `Items`, retain `Equipped Items` as the first-column heading, and add contextual actions. No new production non-equipment item exists at the end of this foundation plan.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Migrate the shared client renderer to the nested schema and show descriptions now.
  Rationale: Every current item receives a description in this plan, and Loot, Character, and Merchant views share the same definition. The renderer must discriminate safely before non-equipment definitions can be introduced, even though contextual Use/no-action behavior remains deferred.
  Date/Author: 2026-07-25 / Codex.

- Decision: Defer equip/unequip request IDs, authoritative success/failure payloads, direct state reconciliation, and removal of the 250 ms refresh guess to the consumables-and-ingredients ExecPlan.
  Rationale: That modernization is best implemented once beside the new item-use authority and contextual action controller. This plan changes only how existing equipment definitions are owned and represented.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add no production item in this plan.
  Rationale: `Weak Health Potion` and `Redvein Root`, including their prices, healing amount, and wolf drop bounds, belong to the next ExecPlan. Keeping the default catalog at ten equipment items makes this refactor's behavioral preservation measurable.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add no food, fed state, periodic health/mana recovery, weight, crafting, alchemy, durability, unique instances, cooldown, or database migration.
  Rationale: Each is a distinct gameplay system. In particular, existing `HPRegen` and `ManaRegen` stats have no complete player game-loop behavior and will be addressed by a separate future plan.
  Date/Author: 2026-07-25 / User and Codex.

## Outcomes & Retrospective

The item-catalog foundation is implemented. The default aggregate owns exactly ten validated equipment definitions with canonical descriptions, while the model and coordinated TypeScript union can represent equipment, consumables, and ingredients. Focused tests prove constructor, `Get`, and `All` deep-copy isolation, independent same-ID registries, exact equipment-slot rules, malformed category rejection, and deterministic production content. No package-global item map or fallback lookup remains.

Every mapped authoritative caller now receives the installed item registry. Runtime inventory stores only instance ID, item ID, and quantity; loot removes duplicated name/equipment-type data; projections resolve canonical definitions and return no partial inventory on an unknown ID; and persistence validates through the injected catalog while retaining the existing item-ID/quantity database contract. Default quest, merchant, starter-equipment, and initial monster-loot references validate against the aggregate catalog. Runtime loot still defends against an unknown synthetic roll because immutable ownership of the exported loot table remains deliberately deferred.

The client wire contract is coordinated with the server. Character, Loot, and Merchant presentation uses one category-aware formatter and canonical definitions for names, images, accessible labels, descriptions, quantities, and legal category details. Equipment slot selection narrows on the equipment branch; synthetic consumable and ingredient tests prove non-equipment definitions render safely and have no equip target. The Equipment tab, its three column labels, equip/unequip behavior, and the absence of a Use action remain unchanged.

All listed non-combat and focused race suites pass, the four complete battle-stat vectors are unchanged, and the client finishes with 19 passing files and 48 passing tests, a clean typecheck, and an 819-module production build. The full Go sweep retains only the four action-six weapon-lesson failures documented before implementation. The real server starts with the default registry and returns a healthy response. The only incomplete acceptance evidence is the authenticated manual Character/Loot/Shop/quest-grant/save-and-reconnect walkthrough, which requires Supabase credentials and a migrated test project absent from this workspace. No production consumable or ingredient, item-use behavior, carry-weight system, database migration, or loot-table ownership refactor was added.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The authoritative Go server is under `server`; the TypeScript/Pixi client is under `client`. Supabase stores durable character state. Runtime gameplay is memory-authoritative until explicit save-and-leave.

`server/internal/content/item.go` currently defines equipment slots, `ItemType`, weapon-skill types, `SkillBonuses`, one flat `ItemDefinition`, player equipment slots, and helpers such as `CanEquipIn`. `server/internal/content/item_registry.go` currently combines two responsibilities: it authors all ten production definitions in a global map and provides global equipment lookup/stat helpers.

The current ten item IDs, in the Shop Keeper's authored order, are:

    cloth_hood
    cloth_tunic
    cloth_pants
    cloth_boots
    training_sword
    training_axe
    battle_axe
    training_club
    training_spear
    wooden_shield

`server/internal/content/registry.go` is the aggregate content construction boundary. `contentDefinitions` gathers definitions returned by explicit source functions. `mergeContentDefinitions` concatenates each field. `NewRegistry` constructs subregistries, then `validateCrossReferences` checks relationships between them. `NewDefaultRegistry` composes the production sources. This plan adds items to that established pattern rather than creating a second composition mechanism.

`server/internal/character/inventory.go` owns stack records and quantity operations. “Stack” means the one runtime inventory row for one item ID. `AddInventoryItem` merges by `ItemID`; `TakeInventoryItemQuantity` removes from a stack found by `InstanceID`. Persistence in `server/internal/persistence/supabase_characters.go` stores only item ID and quantity. Do not alter database rows or the full-save RPC.

`server/internal/character/equipment.go` performs the pure inventory/equipment transfer. `server/internal/world/state_equipment.go` holds the world lock and rejects missing/dead players. Equipment changes are requested in `server/internal/transport/websocket_handlers.go`. The browser currently refreshes the Character Summary after a short delay; that protocol stays unchanged in this plan.

Equipment affects much more than the Equipment tab. `server/internal/character/battle_stats.go` derives attack, defense, weapon timing/range, movement, dodge, and block values. `server/internal/world/player_effects.go` adds active status effects. Combat, movement validation, healing, spells, player snapshots, progression snapshots, and the Character Summary call those functions. Every final-stat calculation must use the item registry installed in the current aggregate registry.

Quest acceptance items are authored in `QuestDefinition.AcceptanceItemIDs` and granted in `server/internal/world/state_quests.go`. Merchant items are authored in `MerchantDefinition.Items`, resolved for interaction in `server/internal/protocol/merchant_messages.go`, and bought/sold in `server/internal/world/state_merchants.go`. Both catalogs continue to contain only item IDs and must resolve those IDs from `registry.Items()`.

Monster loot is authored in `server/internal/content/loot.go`. `RollLoot` is category-neutral. `server/internal/combat/combat.go` creates a `world.LootContainer`, and `server/internal/world/state_loot.go` transfers selected loot into inventory. The final loot instance carries canonical definition data for rendering but no duplicated name or equipment type.

`server/internal/protocol/snapshots.go` builds player, world, character, equipped-item, and inventory projections. `server/internal/protocol/merchant_messages.go` builds Shop payloads. These functions must not construct a new default registry internally; they receive the installed item registry or aggregate registry from their caller.

`client/src/shared/types.ts` owns the wire-facing item types. `client/src/game-new/ui/itemDetails.ts` is the common item-detail formatter used by `CharacterModal`, `LootModal`, and `MerchantModal`. `CharacterController` and `CharacterModal.targetSlotForInventoryItem` decide which equipment slot an inventory selection can use. These paths must narrow on `itemKind === "equipment"` and a present equipment definition before accessing slots.

The working tree may acquire unrelated user changes during implementation. Inspect `git status --short` before every milestone, preserve unrelated edits, and never use destructive Git recovery. Historical ExecPlans under `.agent/00-...` through `.agent/08-...` record the architecture that existed when they completed; do not rewrite them.

## Target Item Model

In `server/internal/content/item.go`, replace `ItemType` with:

    type ItemKind string

    const (
        ItemKindEquipment  ItemKind = "equipment"
        ItemKindConsumable ItemKind = "consumable"
        ItemKindIngredient ItemKind = "ingredient"
    )

    type EquipmentType string

    const (
        EquipmentTypeHelmet EquipmentType = "helmet"
        EquipmentTypeChest  EquipmentType = "chest"
        EquipmentTypeLegs   EquipmentType = "legs"
        EquipmentTypeBoots  EquipmentType = "boots"
        EquipmentTypeWeapon EquipmentType = "weapon"
        EquipmentTypeShield EquipmentType = "shield"
    )

Use these definition shapes:

    type ItemDefinition struct {
        ItemID      string                 `json:"itemId"`
        Name        string                 `json:"name"`
        Description string                 `json:"description"`
        ItemKind    ItemKind               `json:"itemKind"`
        Equipment   *EquipmentDefinition   `json:"equipment,omitempty"`
        Consumable  *ConsumableDefinition  `json:"consumable,omitempty"`
    }

    type EquipmentDefinition struct {
        EquipmentType   EquipmentType  `json:"equipmentType"`
        RequiredLevel    int            `json:"requiredLevel"`
        AllowedSlots     []EquipmentSlot `json:"allowedSlots"`
        AttackPowerBonus int            `json:"attackPowerBonus"`
        DefenseBonus     int            `json:"defenseBonus"`
        AttackInterval   float64        `json:"attackInterval"`
        AttackRange      float64        `json:"attackRange"`
        WeaponSkillType  WeaponSkillType `json:"weaponSkillType"`
        SkillBonuses     SkillBonuses   `json:"skillBonuses"`
    }

    type ConsumableDefinition struct {
        HealthRestoreAmount int `json:"healthRestoreAmount"`
    }

Apply `gofmt`; alignment in the source will be handled by the formatter.

`ItemDefinition.CanEquipIn`, `IsWeapon`, and `IsShield` remain convenient methods, but each returns false unless `ItemKind` is equipment and `Equipment` is non-nil. They read slots and type from the nested equipment definition. `PlayerEquipment`, `EquipmentSlot`, `EquipmentStatBonuses`, `SkillBonuses`, and `WeaponSkillType` remain in their existing package with their existing meanings.

An `ItemDefinition` is a small discriminated union. “Discriminated union” means the `ItemKind` value determines which nested pointer is legal:

- Equipment requires non-nil `Equipment` and nil `Consumable`.
- Consumable requires nil `Equipment` and non-nil `Consumable`.
- Ingredient requires both pointers nil.
- Any other kind or pointer combination is invalid.

This plan does not add a food definition or a generic effect collection. `HealthRestoreAmount` is the only approved consumable data and must be positive. The exact Weak Health Potion amount is deliberately not selected here.

## Target Immutable Item Registry

Keep `server/internal/content/item_registry.go`, but replace the global map with:

    type ItemRegistry struct {
        definitions map[string]ItemDefinition
        itemIDs      []string
    }

Provide:

    func NewItemRegistry(definitions []ItemDefinition) (*ItemRegistry, error)
    func (registry *ItemRegistry) Get(itemID string) (ItemDefinition, bool)
    func (registry *ItemRegistry) All() []ItemDefinition

Construction validates each definition, rejects duplicate item IDs, deep-copies the accepted definition, stores it by ID, and sorts a detached `itemIDs` slice. `Get` returns `(ItemDefinition{}, false)` for a nil registry or unknown ID and otherwise returns a deep copy. `All` returns a non-nil empty slice for a nil/empty registry and otherwise returns definitions sorted by item ID, each obtained through the copying lookup.

Common validation requires a trimmed non-empty item ID through the existing identifier helper, a required trimmed name within the existing short-content limit, a required trimmed description within the existing dialogue-text limit, and one valid item kind.

Equipment validation requires a valid equipment type, required level of at least one, exactly one valid equipment slot, finite non-negative attack/defense/timing/range values, and non-negative skill bonuses. Enforce `len(AllowedSlots) == 1` and these exact current mappings: helmet to `EquipmentSlotHead`, chest to `EquipmentSlotChest`, legs to `EquipmentSlotLegs`, boots to `EquipmentSlotFeet`, shield to `EquipmentSlotOffHand`, and weapon to `EquipmentSlotMainHand`. Reject both a wrong slot and an extra otherwise-valid slot. `AllowedSlots` intentionally remains a slice so a future dual-wield feature can expand the weapon rule to off hand or both hands when its equip, stat, and combat behavior exists; do not accept that unsupported state in this plan.

A weapon requires positive attack interval and range, and its weapon skill must be exactly `WeaponSkillAxeFighting`, `WeaponSkillSwordFighting`, `WeaponSkillClubFighting`, or `WeaponSkillDistanceFighting`. `WeaponSkillMagic` and `WeaponSkillUnarmedCombat` are known progression values but are not valid equipped-weapon skills. Non-weapons retain zero attack interval/range and the existing empty or `WeaponSkillNone` value. Remove the current unused `TwoHanded` field rather than carrying unsupported two-handed data into the new model; remove the corresponding TypeScript field and detail row as part of the coordinated wire migration.

Consumable validation requires `HealthRestoreAmount > 0`. Ingredient validation has no kind-specific scalar yet.

Define an unexported:

    func copyItemDefinition(definition ItemDefinition) ItemDefinition

It copies the outer value, clones `Equipment` when present, clones `Equipment.AllowedSlots`, and clones `Consumable` when present. `SkillBonuses` needs no special handling because it is value-only. Use this helper both when constructing the registry and when returning a definition.

Move production item literals into a fresh explicit source, preferably `server/internal/content/item_content.go`:

    func itemContent() contentDefinitions

Each call returns newly allocated definitions and nested values. Add:

    items []ItemDefinition

to `contentDefinitions`, merge it in `mergeContentDefinitions`, and call `itemContent()` first in `NewDefaultRegistry`.

Extend `Registry` with:

    items *ItemRegistry

Expose:

    func (registry *Registry) Items() *ItemRegistry

Add `itemDefinitions []ItemDefinition` as the first argument to `NewRegistry`, construct the item registry before every registry that can reference items, wrap constructor failures as `item registry: ...`, install it on the aggregate, and update every direct `NewRegistry` call. An empty item slice is valid for focused registries that contain no item references.

The final package must not contain:

    var ItemRegistry = ...
    func GetItemDefinition(...)

Do not make `Items()` construct defaults lazily. Do not use `init`, reflection, filesystem loading, or mutable registration.

## Canonical Existing Item Definitions

The production item count remains exactly ten. Every definition has `ItemKindEquipment`, a non-nil equipment definition, nil consumable definition, and required level one. Preserve every current ID, name, slot, combat value, weapon skill, and skill bonus. The old always-false `TwoHanded` field is deliberately absent from the new definition rather than preserved as speculative data.

Use these exact descriptions:

    cloth_hood:
    A simple cloth hood that offers modest protection to a new adventurer.

    cloth_tunic:
    A plain cloth tunic that cushions the wearer against light blows.

    cloth_pants:
    Sturdy cloth pants made for the first steps of an adventurer.

    cloth_boots:
    Simple cloth boots that protect the feet without hindering movement.

    training_sword:
    A balanced practice sword made for learning the fundamentals of sword fighting.

    training_axe:
    A blunt-edged practice axe made for learning the fundamentals of axe fighting.

    battle_axe:
    A heavy battle axe built to deliver powerful chopping blows.

    training_club:
    A weighted practice club made for learning the fundamentals of club fighting.

    training_spear:
    A long practice spear made for learning to strike from a distance.

    wooden_shield:
    A basic wooden shield that helps its bearer turn aside incoming attacks.

The exact nested equipment values are:

    cloth_hood:      helmet, head, defense 1
    cloth_tunic:     chest, chest, defense 2
    cloth_pants:     legs, legs, defense 1
    cloth_boots:     boots, feet, defense 1
    training_sword:  weapon, main_hand, attack 5, interval 2.5, range 1, sword_fighting
    training_axe:    weapon, main_hand, attack 6, interval 2.7, range 1, axe_fighting
    battle_axe:      weapon, main_hand, attack 10, interval 2.6, range 1, axe_fighting
    training_club:   weapon, main_hand, attack 7, interval 3, range 1, club_fighting
    training_spear:  weapon, main_hand, attack 8, interval 3.5, range 3, distance_fighting
    wooden_shield:   shield, off_hand, defense 3, Shield skill bonus +1

All unlisted numeric bonuses remain zero. Preserve the current non-weapon weapon-skill zero value rather than changing gameplay or presentation under cover of the refactor.

## Target Cross-Catalog Validation

`NewQuestRegistry` continues validating acceptance item ID syntax and duplicates but stops deciding whether an ID exists. `NewMerchantRegistry` continues validating item ID syntax, duplicate catalog entries, price direction, and positive prices but stops resolving item definitions. Update their focused tests to reflect structural responsibility.

In `Registry.validateCrossReferences`:

- Require every `QuestDefinition.AcceptanceItemIDs` entry to resolve through `registry.items`.
- Require every `MerchantDefinition.Items` entry to resolve through `registry.items`.
- Preserve every existing NPC, dialogue, quest, action, and merchant cross-reference rule.
- Return errors that identify the owning quest or merchant and missing item ID.

The default Shop Keeper retains exactly the current ten explicit entries and their current order and one-coin buy/sell prices. Registry construction must not automatically add future items to that catalog.

Keep the exported mutable `MonsterLootTables`, `LootTableEntry`, `RollLoot`, and `rollQuantity` as the current loot system; do not create a `LootRegistry`, copy the table into `Registry`, or otherwise migrate loot ownership in this plan. Add an unexported `validateMonsterLootTables(tables map[string][]LootTableEntry, items *ItemRegistry) error` that checks each authored monster type exists, each table item ID resolves through the supplied item registry, item IDs are unique within one monster table, `0 < DropChance <= 1`, `MinQuantity > 0`, and `MaxQuantity >= MinQuantity`. Invoke it with `MonsterLootTables` and the just-constructed item registry in `NewDefaultRegistry` before returning. An invalid initial default table must make server startup fail with an identifying error. Test invalid synthetic table maps directly through the helper; do not mutate the production global to manufacture a construction failure or run mutation-based tests in parallel.

Keep the runtime unknown-definition guard in loot materialization as defensive programming and test that an unknown synthetic roll is rejected rather than silently substituted or materialized. Startup validation does not make this path unreachable because `MonsterLootTables` remains exported and mutable. Record immutable loot-table ownership or aggregation into `content.Registry` as deferred technical debt for a later ExecPlan.

## Target Registry-Backed Equipment Helpers

Convert the current package-level item/equipment lookup helpers into methods on `*ItemRegistry`:

    func (registry *ItemRegistry) GetEquippedItemDefinitions(
        equipment PlayerEquipment,
    ) []ItemDefinition

    func (registry *ItemRegistry) HasShieldEquipped(
        equipment PlayerEquipment,
    ) bool

    func (registry *ItemRegistry) GetMainHandWeapon(
        equipment PlayerEquipment,
    ) (ItemDefinition, bool)

    func (registry *ItemRegistry) CalculateEquipmentStatBonuses(
        equipment PlayerEquipment,
    ) EquipmentStatBonuses

Nil or missing registries fail closed: no equipped definitions, no shield or weapon, and zero bonuses. Definitions whose kind is not equipment must never affect equipment stats even if malformed runtime equipment references them. Valid construction and runtime validation should reject such references earlier.

Change `character.CalculatePlayerFinalBattleStats` to receive the installed `*content.ItemRegistry` and derive equipment bonuses, main-hand weapon, and shield presence from it. Remove the separate caller-authored `hasShield` argument so one registry owns all three interpretations. Change `world.PlayerFinalBattleStats` to receive the item registry as well.

Before changing either function or any content lookup, add `server/internal/character/battle_stats_characterization_test.go` against the current signature. Use `character.NewBasePlayerStats()`, character level one, no learned skills, and table-driven fixtures that assert the complete `FinalBattleStats` value. Under the old signature, pass `hasShield == true` only for the starter and wooden-shield-only fixtures and `false` for the no-equipment and training-axe-only fixtures. Compare floating-point fields with a small test tolerance. Lock these exact vectors:

    no equipment:
      MaxHP 100, MaxMana 100, AttackPower 1, Defense 1,
      DodgeChance 0.02, BlockChance 0.01,
      AttackInterval 3.0, AttackRange 1, MovementSpeed 1

    starter loadout from content.NewStarterEquipment():
      MaxHP 100, MaxMana 100, AttackPower 7, Defense 9,
      DodgeChance 0.01, BlockChance 0.02,
      AttackInterval 2.7, AttackRange 1, MovementSpeed 1

    wooden shield only:
      MaxHP 100, MaxMana 100, AttackPower 1, Defense 4,
      DodgeChance 0.01, BlockChance 0.02,
      AttackInterval 3.0, AttackRange 1, MovementSpeed 1

    training axe only:
      MaxHP 100, MaxMana 100, AttackPower 7, Defense 1,
      DodgeChance 0.02, BlockChance 0.01,
      AttackInterval 2.7, AttackRange 1, MovementSpeed 1

Run and record this test while it still exercises the pre-refactor global lookup and `hasShield` argument. During Milestone 2, migrate only its dependency setup and call signature to the constructed item registry. Do not change the expected vectors.

Thread that explicit dependency through:

- movement-speed validation in `server/internal/world/state_players.go`;
- player and monster attacks;
- weapon-skill XP selection;
- spell healing and buff/stat calculations;
- NPC healing;
- player snapshots, progression snapshots, join/move messages, world snapshots, and character summaries;
- every affected focused test.

Top-level functions that already receive `*content.Registry` should use `registry.Items()`. Functions that need only item content should accept `*content.ItemRegistry`; do not pass unrelated quest/NPC registries into the character math layer.

## Target Authoritative Caller Migration

Migrate every global lookup to the installed item registry. At minimum, update the following paths and all tests that call their changed signatures.

In `server/internal/character`:

- `EquipItem` and `UnequipItem` receive `*content.ItemRegistry`.
- `CalculatePlayerFinalBattleStats` receives `*content.ItemRegistry`.
- `AddItemDefinitionToInventory` may retain its name and accepts the new definition shape; it copies only item ID, current instance ID convention, and quantity into runtime inventory.

In `server/internal/world`:

- `State.EquipItem` and `State.UnequipItem` receive the installed registry or item registry from transport and pass it under the existing world lock.
- `TradeWithMerchant` requires `registry.Items()` and uses it for buy/sell definition checks.
- quest acceptance resolves rewards through `registry.Items()`.
- `ValidateRuntimePlayerSnapshot` resolves inventory and equipped IDs through `registry.Items()`.
- `NewLootContainer` receives `*content.ItemRegistry`.
- `PlayerFinalBattleStats`, movement validation, NPC action healing, and related helpers receive the same installed item authority.

In `server/internal/combat`:

- Continue using the registry already supplied to player and monster attack processing.
- Add `*content.ItemRegistry` to `ProcessPreparedSpellCast` and `ProcessMonsterStatusEffects`.
- Pass the item registry to final-stat calculations and loot-container creation.
- Change `createLootContainerForMonsterLocked` to receive the installed item registry rather than reading defaults.
- Update the game loop and WebSocket spell handler to pass `s.Content.Items()`, not the aggregate registry.

In `server/internal/protocol`:

- `PlayerToSnapshot`, `PlayerToProgressionSnapshot`, `BuildPlayerJoinedMessage`, and `BuildPlayerMovedMessage` receive the item registry.
- `BuildWorldSnapshot` uses `registry.Items()` internally.
- `BuildCharacterSummaryResponse` continues receiving the aggregate registry because it also projects quests, but now returns `(CharacterSummaryResponse, error)` and propagates inventory projection failure.
- `BuildInventorySummary` has the exact signature `func BuildInventorySummary(items *content.ItemRegistry, inventory []character.InventoryItem) ([]InventoryItemSummary, error)`. A nil registry or unknown item ID returns an identifying error and no partial summary.
- `BuildMerchantInteractionPayload` receives `*content.ItemRegistry`; interaction passes `service.Registry.Items()`.
- Merchant interaction and trade response construction resolve returned inventory with the same server registry and propagate the shared projection error instead of comparing result lengths.
- Quest acceptance projects granted items with the same helper. If projection fails, log the internal error and do not send a partial success payload.

In `server/internal/transport`:

- Pass `s.Content.Items()` or `s.Content` through equipment, spell, movement, summary, join/move, game-loop, quest-grant, merchant, and snapshot builders as their final signatures require.
- Treat Character Summary inventory projection failure as an internal server error and do not encode a partial response. Preserve existing user-safe failure messages for WebSocket quest and merchant flows while logging the identifying internal projection error.
- Do not construct a default registry in a request handler.
- Keep current equip/unequip wire messages and `character_refresh_required` behavior unchanged.

In `server/internal/persistence`:

- Stop hydrating `InventoryItem.Name` and `InventoryItem.ItemType` while loading; those fields no longer exist.
- Preserve the loader's current item ID, Supabase row UUID, quantity, and later aggregate runtime validation.
- Give `SupabaseRuntimeCharacterSaver` an injected `*content.ItemRegistry`, accepted by `NewSupabaseRuntimeCharacterSaver`, `NewSupabaseRuntimeCharacterSaverFromEnv`, and their test fixtures.
- Change `buildSaveRuntimeCharacterStatePayload` and its item-validation helper to receive that registry. `SaveRuntimePlayer` supplies the saver field. A nil registry or unknown item fails before the RPC.
- Pass `registry.Items()` from `server/cmd/game-server/main.go`.
- Do not change the `CharacterSaver` interface, database columns, RPC parameter JSON, SQL migrations, or Supabase tests.

Use repository-wide search and compiler failures to find every remaining caller. The final implementation must have no gameplay resolution through a default/global item catalog.

## Target Runtime Inventory and Loot Shape

Change `character.InventoryItem` to:

    type InventoryItem struct {
        InstanceID string `json:"instanceId"`
        ItemID     string `json:"itemId"`
        Quantity   int    `json:"quantity"`
    }

Do not add `ItemKind`, `EquipmentType`, name, description, price, weight, or a nested definition to runtime inventory. Those values resolve from the installed registry at an authority or projection boundary.

Preserve:

- one stack per item ID;
- merging by item ID;
- removal by the current stack instance ID;
- partial/exact quantity removal;
- loaded Supabase UUIDs;
- loot-provided instance IDs for new stacks;
- definition item IDs used by current quest/merchant-created stacks;
- possible instance-ID change after save/reconnect.

Do not rewrite old or loaded instance IDs. Do not persist instance IDs as a new contract. Do not add a second bag or separate inventory field.

Change `world.LootItemInstance` to remove duplicated `Name` and equipment-only `ItemType`. Keep:

    InstanceID
    ItemID
    Quantity
    Definition

`Definition` is required and comes from the installed item registry. Loot pickup adds only instance ID, item ID, and quantity to the player's inventory. `InventoryItemSummary` remains instance ID, quantity, and complete definition.

The current loot-table item IDs and chances remain unchanged in this plan:

    slime: cloth_boots 0.99, cloth_pants 0.99
    wolf:  training_axe 0.20, wooden_shield 0.12

Do not add `redvein_root` yet.

## Target TypeScript and Presentation Contract

In `client/src/shared/types.ts`, define:

    export type ItemKind = "equipment" | "consumable" | "ingredient";

    export type EquipmentType =
      | "helmet"
      | "chest"
      | "legs"
      | "boots"
      | "weapon"
      | "shield";

    export type EquipmentDefinition = {
      equipmentType: EquipmentType;
      requiredLevel: number;
      allowedSlots: EquipmentSlot[];
      attackPowerBonus: number;
      defenseBonus: number;
      attackInterval: number;
      attackRange: number;
      weaponSkillType: string;
      skillBonuses: SkillBonuses;
    };

    export type ConsumableDefinition = {
      healthRestoreAmount: number;
    };

Represent `ItemDefinition` as a discriminated union with common `itemId`, `name`, `description`, and `itemKind` fields:

- the equipment branch requires `equipment` and excludes `consumable`;
- the consumable branch requires `consumable` and excludes `equipment`;
- the ingredient branch excludes both.

Change `LootItem` to require `definition` and contain only `instanceId`, `itemId`, `quantity`, and `definition`. Remove its duplicated `name` and `itemType`.

Refactor `client/src/game-new/ui/itemDetails.ts` so callers pass the canonical `ItemDefinition` plus optional quantity. For existing equipment, preserve the familiar human-readable equipment type and every currently observable stat row, reading them from `definition.equipment`. Delete the dormant conditional two-handed row together with the removed schema field. Add the exact common description to the details. For a synthetic consumable definition, render its type, description, quantity when supplied, and fixed health restoration without reading equipment fields. For an ingredient, render its type, description, quantity when supplied, and item ID without inventing an effect.

Update `CharacterModal`, `LootModal`, and `MerchantModal` to use the canonical definition for names, accessible labels, image item IDs, and details. Do not duplicate kind-specific formatting inside each modal.

Update `CharacterController.reconcileSelectedEquipmentSlot` and `targetSlotForInventoryItem` to return no target unless the selected definition is equipment with a valid nested equipment value. The existing ten production items continue returning their current slots. If a synthetic non-equipment item reaches the current Equipment tab during tests, its button may remain selectable for details but its current action is the disabled `Cannot Equip`; do not add Use or ingredient-specific action text yet.

Keep these exact current presentation boundaries:

- The top tab label remains `Equipment`.
- The first column heading remains `Equipment`.
- The middle heading remains `Details`.
- The third heading remains `Inventory`, with the current separate coin balance.
- Existing equipped-item selection still offers Unequip.
- Existing inventory equipment still offers Equip.
- No Use button exists.

Add focused pure tests for category-aware item detail rows and equipment slot selection. Update merchant view-model/controller fixtures to use the new equipment branch and remove their obsolete `twoHanded` values. Do not add a DOM emulation dependency solely for this work.

## Plan of Work

### Milestone 1: Establish the final model and aggregate-owned catalog

Create the final `ItemKind`, `EquipmentType`, nested definition types, item validation, deep-copy helper, `ItemRegistry`, and `itemContent()` source. Rewrite the ten current definitions with their exact nested values and descriptions. Extend `contentDefinitions`, merging, `Registry`, `NewRegistry`, `NewDefaultRegistry`, and all direct constructor fixtures with the item definitions argument and `Items()` accessor.

Move quest and merchant item-existence validation to the aggregate cross-reference pass. Add default monster-loot validation against the constructed default item registry without creating a separate loot registry. Convert equipment lookup/stat helpers to item-registry methods.

Create `server/internal/content/item_registry_test.go` with focused coverage. Prove valid synthetic equipment, consumable, and ingredient definitions; every invalid discriminator/pointer combination; invalid IDs/names/descriptions; invalid equipment types/slots/levels/stats/weapon rules; exact one-slot mappings for all six equipment types; rejection of both a wrong slot and an additional otherwise-valid slot; rejection of magic and unarmed-combat equipment weapons; non-positive consumable healing; duplicate IDs; deterministic `All`; nil behavior; exact production count/order/content; and deep isolation of constructor inputs, `Get`, and `All`, including nested pointers and the allowed-slot slice.

Update quest and merchant tests so their standalone registries test structural rules and aggregate registry tests prove missing item cross-references. Prove all current quest rewards, Shop Keeper entries, starter equipment IDs, equipped slots, and default monster loot IDs resolve to equipment definitions.

At the end of this milestone, `server/internal/content` passes with the final model. Other packages may require the caller migrations in Milestone 2 before the complete server compiles; do not deploy or stop at this checkpoint without recording that condition in `Progress`.

### Milestone 2: Migrate authoritative server consumers and runtime records

First migrate the already-passing battle-stat characterization test from the old signature to the constructed default item registry without changing any expected value. Then thread the installed item registry through character equipment and battle-stat helpers, world equipment and final stats, movement, healing, combat, spell/status processing, loot materialization, quest grants, merchant trades, runtime validation, persistence save validation, interaction merchant projection, protocol summaries, snapshots, WebSocket handlers, and the game loop. Use the aggregate already owned by the server and services; never reconstruct defaults below startup. Prepared-spell and monster-status processing receive only `*content.ItemRegistry`, supplied as `s.Content.Items()`. Add a focused loot-materialization test proving an unknown synthetic roll is rejected by the runtime guard even though the authored defaults are validated during startup.

Remove `Name` and `ItemType` from `InventoryItem`, remove load-time hydration, simplify all inventory construction, and remove duplicated name/equipment type from `LootItemInstance`. Preserve stack/instance behavior and every current durable row.

Update all Go tests for new signatures and shapes. Add regression coverage that two independently constructed aggregate registries can contain different same-ID item definitions and that projections, equipment stats, runtime validation, merchants, loot, and persistence use the explicitly supplied registry rather than a hidden default. Add protocol tests proving `BuildInventorySummary` returns no partial result for an unknown ID and that Character Summary, quest-grant, merchant-interaction, and trade call paths propagate that error. This is the key proof that global ownership is gone and malformed runtime inventory is never hidden.

Run formatting plus the content, character, world, combat, interaction, persistence, protocol, questflow, and transport suites. The four exact battle-stat vectors recorded before refactoring must pass unchanged through the new registry-backed signatures. Prove default loot still materializes all four existing item IDs and pickup stacks them.

At the end of this milestone, the Go server builds against the final catalog and the existing database schema. The checked-in TypeScript client still needs the coordinated wire update in Milestone 3 and must not be deployed against this intermediate server.

### Milestone 3: Migrate the client, document the architecture, and prove behavior

Replace the flat TypeScript definition with the discriminated union, simplify `LootItem`, and refactor the shared item-details, Character, Loot, Merchant, controller, and view-model code described above. Add all focused pure tests, then run the full client test, type, and build gates.

Update `docs/architecture.md` to describe aggregate item ownership, category-aware immutable definitions, ID-only runtime inventory, registry-resolved projections, unified stack storage, explicit item authority in equipment/combat/loot/merchant paths, and the intentionally deferred consumable action and carry-weight systems. Update `docs/development.md` only if its current Equipment/Shop walkthrough needs wording to mention descriptions; do not rename the current tab in documentation.

Run every final gate below, start the real server with `NewDefaultRegistry`, and complete the manual Character/Loot/Shop walkthrough. Record concise evidence in `Progress`, `Surprises & Discoveries`, `Outcomes & Retrospective`, and `Artifacts and Notes`. Do not add the potion/root or begin the second ExecPlan.

## Concrete Steps

All paths and commands are relative to `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command changes directory explicitly.

Before every milestone:

    git status --short --branch

Expected before implementation after this plan file is created:

    ## quests-npc
    ?? .agent/09-item-catalog-foundation.md

If the plan is committed first, the expected output is the clean branch line only. Preserve unrelated changes that appear later.

Before editing the content model or any lookup signature, add the characterization test described under Target Registry-Backed Equipment Helpers, then run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/character/battle_stats_characterization_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/character -run TestCalculatePlayerFinalBattleStatsCharacterization -count=1

Expected:

    ok   nahuin/server/internal/character

Record that this passing run used the pre-refactor `CalculatePlayerFinalBattleStats` signature and global catalog. If any listed vector differs, stop and reconcile the plan with the current baseline before changing production code; do not rewrite an expected value merely to make the test pass.

For Milestone 1, edit the content model, registry, sources, validation, and tests, then run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w \
      internal/content/item.go \
      internal/content/item_registry.go \
      internal/content/item_content.go \
      internal/content/registry.go \
      internal/content/quest.go \
      internal/content/merchant.go \
      internal/content/item_registry_test.go \
      internal/content/registry_test.go \
      internal/content/content_sources_test.go \
      internal/content/action_dialogue_test.go \
      internal/content/merchant_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content

Expected: the content package passes; the default registry reports ten item definitions, nine quests, eight NPCs, thirty-five quest dialogues, nine dialogue sets, five dialogue groups, one information dialogue, one action dialogue, and one merchant.

Audit ownership and schema:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n "var ItemRegistry|GetItemDefinition|type ItemType|ItemTypeHelmet|ItemTypeWeapon" server/internal/content
    rg -n "type ItemRegistry|NewItemRegistry|func \\(registry \\*ItemRegistry\\) Get|func \\(registry \\*Registry\\) Items" server/internal/content
    rg -n "ItemKindEquipment|ItemKindConsumable|ItemKindIngredient|EquipmentType|Description|HealthRestoreAmount" server/internal/content

Expected: the first command returns no legacy declaration or caller inside `server/internal/content`; downstream callers may still appear elsewhere in `server` until Milestone 2. The later commands find the final registry and nested schema. If temporary compile work leaves a compatibility adapter inside the content package, it must be deleted before this milestone is marked complete.

For Milestone 2, format the actual touched Go files and run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w \
      cmd/game-server/main.go \
      internal/character/battle_stats.go \
      internal/character/equipment.go \
      internal/character/inventory.go \
      internal/combat/combat.go \
      internal/combat/monster_combat.go \
      internal/combat/monster_status_effects.go \
      internal/combat/spell_combat.go \
      internal/interaction/service.go \
      internal/persistence/supabase_characters.go \
      internal/protocol/merchant_messages.go \
      internal/protocol/snapshots.go \
      internal/transport/gameloop.go \
      internal/transport/websocket_handlers.go \
      internal/transport/websocket_merchants.go \
      internal/world/loot.go \
      internal/world/player_effects.go \
      internal/world/runtime_validation.go \
      internal/world/state_equipment.go \
      internal/world/state_loot.go \
      internal/world/state_merchants.go \
      internal/world/state_npc_actions.go \
      internal/world/state_players.go \
      internal/world/state_quests.go

Add every touched Go test file to the `gofmt -w` invocation before running the suites; do not format unrelated user changes.

Then run:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/interaction ./internal/magic ./internal/persistence ./internal/protocol ./internal/questflow ./internal/transport ./internal/world
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/character ./internal/world ./internal/interaction ./internal/protocol ./internal/transport

Expected: formatting produces no output when checked again; every listed non-combat package and focused race package passes.

Run focused combat tests except the documented unrelated progression scenario as useful during iteration, then run the complete baseline:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/combat
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Expected until an unrelated fix lands: only the four action-six subtests under `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` fail. Any new item, equipment-stat, spell, loot, or combat failure is a regression and must be fixed. Do not change slime health, weapon stats, combat facts, or that unrelated test in this plan.

Audit explicit authority and runtime shape:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n "GetItemDefinition|content\\.ItemRegistry\\[|var ItemRegistry|type ItemType|ItemTypeHelmet|ItemTypeWeapon" server
    rg -n "Name\\s+string|ItemType" server/internal/character/inventory.go server/internal/world/loot.go
    rg -n "Items\\(\\)|\\*content\\.ItemRegistry" server/internal | sed -n '1,260p'

Expected: the first command finds no legacy server lookup, global item map, or equipment-only `ItemType` declaration/caller. The second command finds no redundant runtime fields. The final command shows explicit item-registry dependencies across the mapped consumers.

Confirm no database contract changed:

    git diff -- supabase
    rg -n "item_id|quantity" server/internal/persistence/supabase_characters.go

Expected: the Supabase diff is empty; persistence still maps item ID and quantity.

For Milestone 3:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n "twoHanded|TwoHanded" server client/src

Expected: every client test passes, TypeScript emits no error, and Vite builds successfully with at most the existing large-chunk warning. The baseline is 17 files and 42 tests; the count should increase with item-model/detail tests. The final search returns no result because the unused two-handed field and presentation row were removed from both coordinated schemas.

Run final Go and hygiene gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -l $(rg --files cmd internal -g '*.go')
    GOCACHE=/tmp/nahuin-go-cache go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/interaction ./internal/magic ./internal/persistence ./internal/protocol ./internal/questflow ./internal/transport ./internal/world
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/character ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Expected: formatting and vet produce no output; all non-combat and race packages pass; the full sweep has no new failure beyond the documented four if they still exist.

Then:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff --check
    git status --short
    git diff --stat
    rg -n "weak_health_potion|redvein_root|fed|carry weight|carry_weight|HealthRestoreAmount" server client/src docs

Expected: no whitespace errors; changes remain within this plan; no potion, root, fed, or weight implementation exists. `HealthRestoreAmount` appears only in the new model, validation, TypeScript contract, synthetic tests, and architecture explanation.

Start the real server from `server` because it loads map files relative to that directory:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    ADDR=127.0.0.1:18080 go run ./cmd/game-server

In another terminal:

    curl -i http://127.0.0.1:18080/healthz

Expected:

    HTTP/1.1 200 OK
    {"status":"ok"}

Startup must fail instead if a test fixture deliberately introduces an unknown default quest, merchant, or monster-loot item reference. Do not mutate production content to demonstrate that failure manually; automated construction tests are sufficient.

Start the client in another terminal with an explicit proxy target matching the server above:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    NAHUIN_SERVER_URL=http://127.0.0.1:18080 pnpm exec vite --host 127.0.0.1 --port 15173 --strictPort

Open `http://127.0.0.1:15173`. Do not omit `NAHUIN_SERVER_URL`: Vite otherwise proxies `/ws`, `/dev`, and `/healthz` to its default `http://localhost:8080`, which does not match this plan's server command.

The health check, automated Go tests, client tests, typecheck, and production build do not require Supabase credentials. The authenticated Character, Loot, Shop, and save-and-reconnect walkthrough does require a Supabase project with all checked-in migrations applied. Configure `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` for the client. Configure `SUPABASE_URL`, `SUPABASE_ANON_KEY`, and the server-only `SUPABASE_SERVICE_ROLE_KEY` for the server; never expose the service-role key to the client or in a `VITE_` variable. If these credentials or a migrated test project are unavailable, record manual steps 2–10 as pending and report only the health check and automated evidence. Those limited checks are useful but are not equivalent to passing authenticated persistence acceptance.

## Validation and Acceptance

Catalog acceptance:

- `content.NewDefaultRegistry().Items().All()` contains exactly the ten existing definitions sorted by item ID.
- All ten are equipment and contain the exact IDs, names, descriptions, equipment types, slots, levels, combat values, weapon skills, and skill bonuses specified here.
- Every equipment definition has exactly one allowed slot with the current exact mapping: helmet/head, chest/chest, legs/legs, boots/feet, shield/off hand, and weapon/main hand. A wrong slot or an extra otherwise-valid slot fails registry construction.
- The dormant `TwoHanded`/`twoHanded` field and its client detail row no longer exist; no two-handed item behavior is introduced.
- No production consumable or ingredient exists.
- Invalid common fields, invalid kind/nested combinations, malformed equipment, malformed consumables, and duplicate item IDs fail construction.
- Mutating original inputs, `Get` results, or `All` results cannot change the installed catalog.
- Two independent item/aggregate registries cannot affect one another.
- No package-global item map or global item-definition lookup remains.

Cross-reference acceptance:

- Every current quest acceptance item resolves through the installed item registry.
- Every Shop Keeper catalog entry resolves through the same registry and retains authored order and one-coin prices.
- Every starter equipment ID resolves and is valid for its slot.
- Every existing monster-loot entry references a known item and valid chance/quantity range.
- A missing quest or merchant item reference fails aggregate construction with an identifying error; a missing initial default loot item fails the loot-table validator, and the same startup-state validation is mandatory during default construction.
- An unknown synthetic runtime loot roll is rejected by the defensive materialization guard. The plan does not claim later mutation of the still-exported `MonsterLootTables` map is impossible.
- Standalone quest and merchant registries still reject their own malformed IDs, duplicates, and invalid prices without consulting hidden global content.

Inventory and persistence acceptance:

- Runtime inventory contains only instance ID, item ID, and quantity.
- `BuildInventorySummary` returns an error and no partial summary for a nil registry or any unknown item ID; no Character, quest, or merchant projection silently omits the row.
- Inventory remains one stack per item ID and quantity operations retain existing partial/exact behavior.
- Current instance IDs remain unchanged during ordinary runtime operations and are still allowed to change after persistence/reconnect.
- Supabase load uses the row UUID as current instance ID and does not hydrate derived fields.
- Save validates item IDs against the injected item registry and persists the same item ID/quantity rows.
- No migration, new column, changed RPC parameter, or second inventory collection exists.
- Stack quantity has no new gameplay cap, weight, or capacity rule.

Equipment and stat acceptance:

- Every existing item can be equipped only in its current allowed slot and at its current required level.
- Non-equipment definitions fail `CanEquipIn`, `IsWeapon`, and `IsShield`.
- The pre-refactor characterization test passes before lookup changes and retains the same expectations after registry injection.
- No equipment produces `{MaxHP:100, MaxMana:100, AttackPower:1, Defense:1, DodgeChance:0.02, BlockChance:0.01, AttackInterval:3.0, AttackRange:1, MovementSpeed:1}`.
- Starter equipment produces `{MaxHP:100, MaxMana:100, AttackPower:7, Defense:9, DodgeChance:0.01, BlockChance:0.02, AttackInterval:2.7, AttackRange:1, MovementSpeed:1}`.
- Wooden shield only produces `{MaxHP:100, MaxMana:100, AttackPower:1, Defense:4, DodgeChance:0.01, BlockChance:0.02, AttackInterval:3.0, AttackRange:1, MovementSpeed:1}`.
- Training axe only produces `{MaxHP:100, MaxMana:100, AttackPower:7, Defense:1, DodgeChance:0.02, BlockChance:0.01, AttackInterval:2.7, AttackRange:1, MovementSpeed:1}`.
- Weapon attack intervals/ranges and weapon-skill XP selection remain exact.
- Equipment weapon definitions accept only axe, sword, club, or distance fighting; magic and unarmed combat are rejected as equipped-weapon skills.
- `ProcessPreparedSpellCast` and `ProcessMonsterStatusEffects` receive the installed `*content.ItemRegistry`; their callers pass `s.Content.Items()` rather than the unrelated aggregate content registry.
- Shield defense, skill bonus, dodge/block relationship, player movement speed, healing maximum, spell healing, and buffed stats remain exact.
- Dead-player equipment rejection and current equip/unequip request/refresh behavior remain unchanged.

Loot, quest, and merchant acceptance:

- Slimes and wolves retain their current equipment drop entries and probabilities.
- Rolled loot materializes definitions through the installed registry and renders without duplicated name/equipment-type fields.
- Picking one or all loot adds the same item IDs and quantities to unified inventory.
- Quest acceptance grants and stacks the same training items.
- Shop opening contains the same ten definitions, prices, coins, and inventory.
- Buying and selling retain their current server authority, stack behavior, privacy, and save-and-leave durability.
- No default resolution path silently uses a different item catalog.

Client acceptance:

- The TypeScript item definition narrows safely among equipment, consumable, and ingredient.
- Equipment details show the same type/stat rows plus the exact new description.
- Synthetic consumable and ingredient detail tests render only their legal fields and never dereference equipment data.
- The client schema and shared item renderer contain no speculative two-handed field or detail row.
- Character, Loot, and Merchant views use the shared canonical definition for name, image, accessibility label, and details.
- The tab and columns still read `Equipment`, `Equipment`, `Details`, and `Inventory`.
- Existing inventory equipment still offers Equip and equipped items still offer Unequip.
- A synthetic non-equipment inventory item has no equip target and cannot emit an equip request.
- No Use button, ingredient action, or `Items` tab label exists yet.

Manual walkthrough:

1. Start the real server and client with the exact matching-port commands above and, for the full walkthrough, the stated Supabase credentials and migrated project.
2. Enter a character and open Menu → Equipment.
3. Confirm the top tab still reads `Equipment`; the three columns retain their current names and the coin balance remains beside Inventory.
4. Select cloth armor, a weapon, and the wooden shield from equipped slots or inventory. Confirm each exact description appears and every prior stat row remains correct.
5. Equip and unequip representative items. Confirm their slots, final battle stats, and current refresh behavior are unchanged.
6. Open the Shop Keeper. Confirm all ten current items and prices remain present, and selecting items shows the same descriptions and nested equipment details.
7. Kill a slime or wolf, inspect its Loot modal, and confirm the dropped equipment name, image, description, stats, quantity, selected pickup, pickup-all, and resulting inventory stack work.
8. Accept one instructor quest that grants equipment if a suitable test character is available. Confirm the reward definition and inventory stack are correct.
9. Use save-and-leave and reconnect. Confirm inventory and equipment survive without any persisted description or item-kind column.
10. Confirm no health potion, Redvein Root, Use action, food state, or carry-weight UI appears.

## Idempotence and Recovery

Registry and source construction are deterministic and safe to repeat. Deep-copy tests should mutate only local test values, never package production state. Loot validation tests must pass synthetic table maps directly to the validator and must not mutate the exported production `MonsterLootTables`, especially from parallel tests. No migration, external write, or live database cleanup is involved.

The implementation should proceed in small compiling edits, but the final state must not retain a global compatibility catalog. If a temporary adapter is used while migrating callers, mark it explicitly in `Progress` and remove it before Milestone 2 completion.

If implementation stops after Milestone 1, the content package may use the final model while downstream packages still require migration. Record that the repository is not deployable and continue with Milestone 2; do not present that checkpoint as feature-complete. If implementation stops after Milestone 2, the Go server is internally complete but must not be paired with the old TypeScript client because the item JSON shape changed. Milestone 3 restores the coordinated server/client contract.

If a caller lacks the installed registry, propagate it from the existing startup/server/service owner. Do not recover by calling `NewDefaultRegistry` inside gameplay code, using a package global, accepting client-authored definitions, or caching a second catalog.

If a default cross-reference test fails, fix the owning authored ID or fixture. Do not silently omit an invalid quest reward, merchant item, equipped item, inventory row, or loot entry.

Preserve unrelated work and use ordinary source edits to recover from mistakes. Never reset the repository or rewrite historical ExecPlans.

## Artifacts and Notes

Authoring baseline:

    $ git status --short --branch
    ## quests-npc

    $ git log -1 --oneline
    1c8fdbb feat: activate RookGuard shop keeper

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/interaction ./internal/magic ./internal/persistence ./internal/protocol ./internal/questflow ./internal/transport ./internal/world
    all listed packages: ok

    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    only TestEveryWeaponLessonCanReachCompletionThroughCombatFacts action 6:
      rookguard_axe_fighting_initiation
      rookguard_sword_fighting_initiation
      rookguard_club_fighting_initiation
      rookguard_distance_fighting_initiation

    $ cd client
    $ pnpm test
    Test Files  17 passed (17)
    Tests       42 passed (42)

    $ pnpm exec tsc --noEmit
    exit 0

    $ pnpm run build
    ✓ 819 modules transformed.
    ✓ built in 28.31s
    (!) Some chunks are larger than 500 kB after minification.

Append concise implementation evidence here after each milestone. Include item count and deep-copy tests, exact-slot rejection tests, the pre-refactor and post-migration runs of the four battle-stat vectors, explicit-registry fixture proof, inventory-projection error propagation, loot validation, persistence no-diff evidence, client test/build output, real server health, and manual Character/Loot/Shop observations. Do not paste full noisy logs.

Pre-refactor characterization checkpoint:

    $ cd server
    $ gofmt -w internal/character/battle_stats_characterization_test.go
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/character -run TestCalculatePlayerFinalBattleStatsCharacterization -count=1
    ok  	nahuin/server/internal/character	0.680s

This passing run used the original package-global item lookup and the original caller-provided `hasShield` argument. It locks the no-equipment, starter-loadout, wooden-shield-only, and training-axe-only vectors before production lookup or signature changes.

Milestone 1:

    $ cd server
    $ gofmt -w internal/content/<touched files>
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/content
    ok  	nahuin/server/internal/content	0.534s

    $ rg -n "var ItemRegistry|GetItemDefinition|type ItemType|ItemTypeHelmet|ItemTypeWeapon" server/internal/content
    no matches

The focused catalog tests cover all three legal item kinds; invalid discriminator combinations; common-field limits; exact slot mappings; weapon, scalar, and skill rules; deterministic sorting; nil behavior; constructor/Get/All deep-copy isolation; the exact ten production definitions; independent same-ID registries; aggregate quest and merchant references; and valid and invalid monster-loot tables. The rest of the server is not yet deployable at this checkpoint because Milestone 2 owns its caller migration.

Milestone 2:

    $ cd server
    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/interaction ./internal/magic ./internal/persistence ./internal/protocol ./internal/questflow ./internal/transport ./internal/world
    all listed packages: ok

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/character ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
    all listed packages: ok

    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/character -run 'TestCalculatePlayerFinalBattleStats(Characterization|UsesSuppliedItemRegistry)' -count=1
    ok  	nahuin/server/internal/character	0.248s

    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    only TestEveryWeaponLessonCanReachCompletionThroughCombatFacts action 6:
      rookguard_axe_fighting_initiation
      rookguard_sword_fighting_initiation
      rookguard_club_fighting_initiation
      rookguard_distance_fighting_initiation

The server-wide legacy lookup and redundant runtime-field audits return no matches, `git diff -- supabase` is empty, and `git diff --check` passes. Focused tests prove supplied-registry behavior for battle stats, runtime validation, inventory projection, merchant trading, loot materialization, and persistence save validation. Loot tests materialize all four existing table item IDs, reject an unknown synthetic roll, and preserve unified stack and current-instance semantics during pickup. At this checkpoint the checked-in TypeScript client remained intentionally incompatible pending Milestone 3.

Milestone 3 and final gates:

    $ cd client
    $ pnpm test
    Test Files  19 passed (19)
    Tests       48 passed (48)

    $ pnpm exec tsc --noEmit
    exit 0

    $ pnpm run build
    ✓ 819 modules transformed.
    ✓ built in 3.37s
    (!) Some chunks are larger than 500 kB after minification.

    $ rg -n "twoHanded|TwoHanded" server client/src
    no matches

    $ cd server
    $ gofmt -l $(rg --files cmd internal -g '*.go')
    no output

    $ GOCACHE=/tmp/nahuin-go-cache go vet ./...
    no output

    $ GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/interaction ./internal/magic ./internal/persistence ./internal/protocol ./internal/questflow ./internal/transport ./internal/world
    all listed packages: ok

    $ GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/character ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
    all listed packages: ok

    $ GOCACHE=/tmp/nahuin-go-cache go test ./...
    only the four documented TestEveryWeaponLessonCanReachCompletionThroughCombatFacts action-six failures

    $ ADDR=127.0.0.1:18080 go run ./cmd/game-server
    server listening on 127.0.0.1:18080

    $ curl -i http://127.0.0.1:18080/healthz
    HTTP/1.1 200 OK
    {"status":"ok"}

The final legacy lookup, redundant runtime-field, two-handed-field, Supabase-diff, and whitespace audits are empty. Server startup explicitly reported missing Supabase load/save credentials, so authenticated manual walkthrough steps 2–10 were not run and remain pending.

## Interfaces and Dependencies

No new Go module, client package, database service, migration, runtime process, or external API is required. Use the existing Go standard library, TypeScript, Vitest, Pixi client, Supabase persistence model, and repository content-validation helpers. Use `pnpm` for all client commands.

The final stable content interfaces are:

    content.NewItemRegistry(
        definitions []content.ItemDefinition,
    ) (*content.ItemRegistry, error)

    (*content.ItemRegistry).Get(
        itemID string,
    ) (content.ItemDefinition, bool)

    (*content.ItemRegistry).All() []content.ItemDefinition

    (*content.Registry).Items() *content.ItemRegistry

    content.NewRegistry(
        itemDefinitions []content.ItemDefinition,
        questDefinitions []content.QuestDefinition,
        npcDefinitions []content.NPCDefinition,
        dialogueDefinitions []content.DialogueDefinition,
        dialogueSetDefinitions []content.DialogueSetDefinition,
        dialogueGroupDefinitions []content.QuestDialogueGroupDefinition,
        informationDialogueDefinitions []content.InformationDialogueDefinition,
        actionDialogueDefinitions []content.ActionDialogueDefinition,
        merchantDefinitions []content.MerchantDefinition,
    ) (*content.Registry, error)

The final item discriminants are:

    content.ItemKindEquipment
    content.ItemKindConsumable
    content.ItemKindIngredient

The final equipment discriminants are:

    content.EquipmentTypeHelmet
    content.EquipmentTypeChest
    content.EquipmentTypeLegs
    content.EquipmentTypeBoots
    content.EquipmentTypeWeapon
    content.EquipmentTypeShield

The final runtime inventory value is:

    character.InventoryItem{
        InstanceID string
        ItemID     string
        Quantity   int
    }

The final narrow combat and projection interfaces include:

    combat.ProcessPreparedSpellCast(
        state *world.State,
        items *content.ItemRegistry,
        playerID string,
    ) (combat.SpellCastOutcome, bool)

    combat.ProcessMonsterStatusEffects(
        state *world.State,
        items *content.ItemRegistry,
    ) combat.MonsterStatusEffectsResult

    protocol.BuildInventorySummary(
        items *content.ItemRegistry,
        inventory []character.InventoryItem,
    ) ([]protocol.InventoryItemSummary, error)

    protocol.BuildCharacterSummaryResponse(
        registry *content.Registry,
        player *world.RuntimePlayer,
    ) (protocol.CharacterSummaryResponse, error)

The persistence saver receives the same installed item authority:

    persistence.NewSupabaseRuntimeCharacterSaverFromEnv(
        items *content.ItemRegistry,
    ) (*persistence.SupabaseRuntimeCharacterSaver, bool)

    persistence.NewSupabaseRuntimeCharacterSaver(
        baseURL string,
        serviceRoleKey string,
        items *content.ItemRegistry,
    ) *persistence.SupabaseRuntimeCharacterSaver

    buildSaveRuntimeCharacterStatePayload(
        items *content.ItemRegistry,
        player *world.RuntimePlayer,
    ) (saveRuntimeCharacterStatePayload, error)

The final client item types are:

    ItemKind
    EquipmentType
    EquipmentDefinition
    ConsumableDefinition
    ItemDefinition

Keep item prices in `MerchantDefinition`, not `ItemDefinition`. Keep item quantities and instance IDs in runtime inventory, not immutable definitions. Keep item definitions out of persistence rows. Keep the aggregate registry out of the client. Keep consumable mutation out of this plan.

Plan revision note (2026-07-26 01:44Z): Created the initial implementation-ready Item Catalog Foundation ExecPlan from the approved design. It aggregates an immutable item registry into `content.Registry`, introduces item kinds and nested equipment/consumable definitions, renames equipment-only `ItemType` to `EquipmentType`, adds exact descriptions to all ten existing items, removes redundant runtime inventory and loot presentation fields, explicitly migrates every authoritative lookup, validates current monster loot against the installed catalog, preserves unified stack and instance-ID semantics, and defers new items, contextual actions, equipment protocol modernization, food recovery, weight, and alchemy. No application code, tests, schema, map, asset, or active documentation changed.

Plan revision note (2026-07-26 02:30Z): Revised the plan after independent review and user decisions. Milestone 1 now audits only the content package while Milestone 2 owns the repository-wide server caller audit. Manual validation now supplies matching server/client ports and states the Supabase credentials and migration prerequisite, with a clearly limited credential-free fallback. The target Go and TypeScript schemas remove the unused two-handed flag and renderer row, while equipment weapon validation names the exact supported axe, sword, club, and distance skills. The exported mutable monster loot tables remain in place by explicit deferral; startup validation is described as an initial-state check, and the runtime unknown-item guard is retained and tested rather than called unreachable. No application code was changed by this revision.

Plan revision note (2026-07-26 03:00Z): Revised the plan after a second independent review and user decisions. Item validation now enforces exactly one current type-specific slot and explains how the slice and rule can expand with future dual wielding. Prepared-spell and monster-status processing receive the narrow installed item registry rather than the aggregate content registry. Inventory projection now returns an identifying error and no partial summary, with propagation defined for Character, quest, and merchant paths. A new pre-refactor characterization checkpoint locks four complete `FinalBattleStats` vectors and carries them unchanged through the signature migration. No application code was changed by this revision.

Plan implementation note (2026-07-26 03:08Z): Added and passed `server/internal/character/battle_stats_characterization_test.go` before changing production code. The test records all four exact `FinalBattleStats` vectors against the old global item catalog and old `hasShield` signature so Milestone 2 can prove behavior preservation after explicit registry injection.

Plan implementation note (2026-07-26 03:13Z): Completed Milestone 1. The content package now owns an immutable `ItemRegistry`, composes ten exact category-aware equipment definitions from `itemContent()`, validates item shapes and deep-copy isolation, moves quest and merchant item existence checks to aggregate construction, and validates the initial exported monster-loot tables against the installed catalog. `go test ./internal/content` passes, and the content-package legacy ownership audit is empty. Downstream callers still require Milestone 2 and the repository is not deployable at this checkpoint.

Plan implementation note (2026-07-26 03:23Z): Completed Milestone 2. All authoritative Go consumers now receive the aggregate-owned item registry explicitly; runtime inventory and loot no longer duplicate presentation fields; unknown inventory projection returns no partial response; prepared spells and monster effects receive the narrow item registry; and Supabase save validation is registry-injected without a schema or RPC change. Non-combat and focused race suites pass, the post-migration four-vector characterization remains exact, and the full sweep retains only the four documented action-six combat failures. The TypeScript wire contract still requires Milestone 3 before deployment.

Plan implementation note (2026-07-26 03:29Z): Completed Milestone 3 and the available final acceptance checks. The client now uses a category-aware discriminated union and canonical nested definitions across Character, Loot, and Merchant views; shared pure tests cover all three kinds and non-equipment slot rejection; architecture documentation records aggregate ownership, ID-only unified stacks, injected authority, and deferred item-use/weight systems. Client tests increased from 17 files/42 tests to 19 files/48 tests, typecheck and build pass, final Go formatting/vet/non-combat/race gates pass, the full sweep retains only the four baseline weapon-lesson failures, and the real server returns `200 {"status":"ok"}`. Supabase credentials are absent, so the authenticated manual walkthrough is recorded as pending rather than claimed.
