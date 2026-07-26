# Add consumable and ingredient gameplay to the unified Items interface

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.md`. This plan builds on the completed `.agent/09-item-catalog-foundation.md`. ExecPlan 09 introduced the aggregate-owned immutable item catalog, the `equipment`, `consumable`, and `ingredient` item kinds, nested category definitions, canonical descriptions, category-aware protocol projections, and one unified runtime inventory. Do not repeat or undo that foundation. This plan adds the first production consumable and ingredient, makes fixed health restoration authoritative, modernizes equipment and consumable actions into one correlated item-action flow, and updates the Character Menu from an Equipment tab to an Items tab.

## Purpose / Big Picture

After this work, a player can buy a Weak Health Potion from the existing RookGuard Shop Keeper, carry it in the same inventory as equipment, select it in the Character Menu's Items tab, and press Use to restore up to 25 life. The server, not the browser, decides which item was used, how much life it restores, whether the player is alive, whether life is already full, and whether one unit leaves the stack. The result immediately reconciles the Character Menu and the in-world life display without a timed HTTP refresh.

Wolves can also drop Redvein Root. It stacks in the same inventory, uses its supplied `redvein_root.png` image, and displays its canonical description and ingredient category in Loot and Items views. It has no usable effect, crafting recipe, merchant entry, or other gameplay behavior in this plan.

The Character Menu tab currently called Equipment becomes Items. Its three-column layout remains recognizable: the left column remains Equipment, the middle column remains Details, and the right column remains Inventory. The middle column becomes contextual. An inventory equipment selection offers Equip, an equipped selection offers Unequip, a Weak Health Potion offers Use, and a Redvein Root explains that no action is available. Equip, unequip, and use share one request-correlated, server-authoritative protocol instead of equipment's current 250 ms refresh guess.

The player-visible inventory remains unlimited for game-design purposes. There is no slot cap or per-stack balance cap. A technical ceiling of 2,147,483,647 units per item is enforced because the persisted PostgreSQL `integer` quantity cannot represent a larger value. All additions become atomic: when an addition would exceed that technical ceiling, no coins, loot, equipment, quest state, or inventory quantity changes.

## Progress

- [x] (2026-07-26 04:02Z) Re-read `.agent/PLANS.md`, the completed `.agent/09-item-catalog-foundation.md`, and the current item, inventory, equipment, battle-stat, merchant, loot, persistence, protocol, transport, Character Menu, scene, and client-controller paths.
- [x] (2026-07-26 04:02Z) Verified the two user-authored assets exist at `client/public/assets/items/weak_health_potion.png` and `client/public/assets/items/redvein_root.png`; both are 128 by 128 RGBA PNGs and are intentionally untracked at plan-creation time.
- [x] (2026-07-26 04:02Z) Reconfirmed the completed ExecPlan 09 baseline: the client has 19 passing test files and 48 passing tests, TypeScript and the production build pass, and the full Go sweep retains exactly the four already-documented action-six failures in `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts`.
- [x] (2026-07-26 04:02Z) Resolved the remaining content and behavior values for this implementation-ready plan: a 25-life Weak Health Potion at the current one-coin buy/sell placeholder price, a one-unit Redvein Root wolf drop at 25 percent, full-life use rejection without consumption, and an explicit technical inventory quantity ceiling.
- [x] (2026-07-26 04:02Z) Created this implementation-ready ExecPlan. No application code, test behavior, database schema, map content, or supplied image asset was changed.
- [x] (2026-07-26 04:27Z) Milestone 1: made inventory additions, loot pickup, quest acceptance grants, merchant purchases, and equipment displacement atomic and quantity-safe; aligned runtime, save, and protocol bounds; added the correlated merchant `inventory_limit` failure; and passed focused and race suites.
- [x] (2026-07-26 04:31Z) Milestone 2: added and validated the exact Weak Health Potion and Redvein Root definitions, the final Shop Keeper potion entry, the wolf root drop, deterministic mixed-category projections, and updated Crys item guidance; preserved both supplied PNG byte hashes.
- [x] (2026-07-26 04:38Z) Milestone 3: implemented the server-authoritative equip, unequip, and use transaction; added correlated private success/failure and minimal same-zone healing effect messages; retired legacy equipment transport and public world entry points; and passed focused and race suites.
- [x] (2026-07-26 04:56Z) Milestone 4: renamed the Character Menu tab to Items, added contextual item actions and scoped status, reconciled private and observer authority without timed retries, expanded category-neutral client tests, updated architecture, and completed every credential-free validation; authenticated walkthrough steps 1–11 remain pending because Supabase credentials are unavailable.

## Surprises & Discoveries

- Observation: The current inventory addition helper can overflow a stack and cannot report failure.
  Evidence: `server/internal/character/inventory.go::AddInventoryItem` directly evaluates `existing.Quantity += item.Quantity` and returns no value. The merchant buy path performs its own precheck, but loot and quest-grant paths cannot know whether an addition succeeded.

- Observation: Loot is removed before inventory addition.
  Evidence: `server/internal/world/state_loot.go::PickupLoot` calls `TakeAllItems` or `TakeItem`, then calls `AddInventoryItem`. A failed future capacity check added only inside `AddInventoryItem` would therefore lose the selected loot unless pickup becomes a preflight-and-commit transaction.

- Observation: runtime and save validation currently disagree with protocol validation about the largest legal stack.
  Evidence: `server/internal/world/runtime_validation.go::validateRuntimeItems` and `server/internal/persistence/supabase_characters.go::validateSaveItems` require only `Quantity > 0`, while `server/internal/protocol/merchant_messages.go::validateInventorySummary` rejects a quantity above `world.MaxCharacterCoins`. The database column in `supabase/migrations/20260604120000_initial_game_schema.sql` is PostgreSQL `integer`, whose positive maximum is 2,147,483,647.

- Observation: equipment commands are the remaining uncorrelated Character Menu mutation flow.
  Evidence: `client/src/game-new/character/CharacterController.ts` sends `equip_item` or `unequip_item`, sets one Boolean pending flag, and schedules a summary refresh after 250 ms. `server/internal/transport/websocket_handlers.go` sends only `character_refresh_required` on success and sends no structured failure.

- Observation: the current equipment request includes a client-supplied player ID even though the server correctly ignores it.
  Evidence: `client/src/game-new/network/GameConnection.ts::sendEquipItem` and `sendUnequipItem` send `playerId`, while `handleEquipItem` and `handleUnequipItem` use `client.PlayerID`. The new item-action request should omit this misleading field.

- Observation: the completed item presentation already handles synthetic consumables and ingredients safely.
  Evidence: `client/src/game-new/ui/itemDetails.ts` switches on `itemKind`, and its tests prove that health restoration and ingredient metadata do not read equipment fields. Merchant and Loot views use the same formatter and image-path helper. Plan 10 needs contextual behavior and production content, not another item presentation model.

- Observation: several production-content tests intentionally hard-code the ExecPlan 09 baseline.
  Evidence: content-source and aggregate tests expect ten items, merchant and interaction tests expect ten Shop Keeper entries, and `TestDefaultItemContentAndReferencesAreCanonical` assumes every merchant and monster-loot entry is equipment. These assertions are useful and must be revised to the new exact mixed-category content rather than weakened.

- Observation: `CharacterSummaryResponse` already contains every private field needed to reconcile the Items interface.
  Evidence: it includes current and maximum life and mana, coins, final battle stats, equipment IDs, resolved equipped definitions, and resolved inventory. Sending a fresh summary in a successful item-action response avoids a second HTTP request and keeps equip, unequip, and use on one authoritative path.

- Observation: the current healer action establishes the multiplayer convention for visible healing.
  Evidence: a successful healer action broadcasts capped life values inside the player's current zone, and the client updates local or remote vitals and displays green floating healing text. Potion use must similarly update nearby observers without broadcasting the user's private inventory or Character Summary.

- Observation: the supplied images already follow the catalog's path convention.
  Evidence: `itemImageUrl("weak_health_potion")` resolves to `/assets/items/weak_health_potion.png`, and the corresponding rule holds for `redvein_root`. No image manifest or import is required.

- Observation: Persistence and transport tests require local loopback listeners that the default workspace sandbox blocks.
  Evidence: the first focused run failed in `httptest.NewServer` with `listen tcp6 [::1]:0: bind: operation not permitted`; rerunning the same named packages with local-listener permission passed, including the race suite.

- Observation: the default Go build cache is also outside the writable workspace sandbox.
  Evidence: the final `go vet ./...` first failed while opening entries under `~/Library/Caches/go-build`; rerunning with the plan's isolated `GOCACHE=/tmp/nahuin-go-cache` passed with no diagnostics.

- Observation: authenticated browser persistence acceptance cannot run in the credential-free workspace.
  Evidence: the smoke server reported both token-backed character loading and service-role saving disabled because the required Supabase variables were absent. The health endpoint, both asset endpoints, persistence unit tests, and transport tests passed, but they do not substitute for walkthrough steps 1–11.

## Decision Log

- Decision: Keep every item category in the existing unified `RuntimePlayer.Inventory`.
  Rationale: ExecPlan 09 deliberately reduced runtime stacks to instance ID, canonical item ID, and quantity, while the installed catalog supplies category data. Equipment, consumables, and ingredients therefore share storage, persistence, merchant projection, loot projection, and one Items view without parallel inventories or per-category merchant services.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Rename the Character Menu's top-level Equipment tab to Items, but retain the first column heading Equipment.
  Rationale: the tab now contains all item categories, while the left column still represents the six equipped slots. The middle Details column remains the place for context-sensitive actions and the right Inventory column remains the complete unified inventory.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add exactly two new production definitions: `weak_health_potion` and `redvein_root`.
  Rationale: one usable fixed-healing consumable and one inert stackable ingredient prove the category model end to end without inventing food, mana restoration, alchemy, recipes, cooldowns, rarity, or effect scripting.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Weak Health Potion restores a fixed 25 life.
  Rationale: base life is 100, so 25 is visibly useful while remaining appropriately weak. The existing nested `ConsumableDefinition.HealthRestoreAmount` directly represents the behavior and requires no generalized effect engine.
  Date/Author: 2026-07-26 / Codex.

- Decision: A successful potion use restores `min(25, maxLife-currentLife)` and consumes exactly one unit.
  Rationale: the server must cap life at the current final maximum and report the actual restored amount. A partial final heal is still a successful use and consumes one potion.
  Date/Author: 2026-07-26 / Codex.

- Decision: Reject potion use when current life is already at or above maximum, and do not consume the item.
  Rationale: consuming a finite item for no effect would be surprising. Existing runtime records can temporarily contain life above a recalculated maximum, so the rule deliberately covers both equality and the above-maximum case.
  Date/Author: 2026-07-26 / Codex.

- Decision: Reject every item action for a player whose current life is zero or below.
  Rationale: current equipment, merchant, loot, magic, and NPC-action state methods already use this definition of a dead runtime player. The check is available and requires no broader death-flow refactor.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Allow a living injured player to use a potion anywhere, including during combat.
  Rationale: no cooldown, cast time, safe-zone restriction, NPC proximity rule, or combat lock was approved. Adding any of them would invent gameplay beyond this feature.
  Date/Author: 2026-07-26 / Codex.

- Decision: Ingredient selection has no action.
  Rationale: Redvein Root exists to prove acquisition, stacking, persistence, and presentation. Its eventual alchemy or other use is explicitly deferred.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Append Weak Health Potion to the existing Shop Keeper catalog with a player buy price of one coin and sell price of one coin.
  Rationale: all ten current merchant entries deliberately use the same placeholder price. Keeping that convention isolates item gameplay from an economy-balancing pass and makes manual purchase easy. Redvein Root is not a merchant entry in this plan.
  Date/Author: 2026-07-26 / Codex.

- Decision: Append Redvein Root to the wolf loot table with drop chance `0.25`, minimum quantity one, and maximum quantity one.
  Rationale: the root should be a recurring but non-guaranteed wolf ingredient drop. A one-unit authored stack exercises normal stacking across repeated drops without introducing quantity balancing.
  Date/Author: 2026-07-26 / Codex.

- Decision: Preserve the user-authored 128 by 128 PNG files unchanged.
  Rationale: the files already match the catalog ID convention and existing item artwork dimensions. Implementation must add them to version control but must not regenerate, resize, recolor, or overwrite them.
  Date/Author: 2026-07-26 / User.

- Decision: Treat 2,147,483,647 as a technical stack ceiling named `character.MaxInventoryItemQuantity`, not as a player-facing inventory cap.
  Rationale: PostgreSQL `integer` cannot persist more, JavaScript can safely represent this number exactly, and all current Go targets can represent it in `int`. Future carry weight will provide the gameplay capacity rule. Reusing `world.MaxCharacterCoins` would encode the wrong domain meaning.
  Date/Author: 2026-07-26 / Codex.

- Decision: Replace void inventory addition with result-returning, all-or-nothing helpers and use a batch form for loot pickup.
  Rationale: a caller must be able to reject an overflowing operation before changing coins, quest state, equipment, a loot container, or the player's inventory. Pickup-all must fail as one transaction if any selected addition is invalid.
  Date/Author: 2026-07-26 / Codex.

- Decision: Preserve current stack identity semantics.
  Rationale: the first acquired stack's `InstanceID` remains while later acquisitions of the same `ItemID` increase its quantity. If a stack is completely removed, a later acquisition may establish a new instance ID. Persistence continues to store only item ID and quantity.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Use one `perform_item_action` request for equip, unequip, and use.
  Rationale: the Character Menu already presents these as contextual actions on the same item surface. One discriminated request prevents three mutation protocols from drifting and permits one correlated success/failure controller.
  Date/Author: 2026-07-26 / Codex.

- Decision: Do not include player ID, item ID, healing amount, quantity, price, or any effect values in an item-action request.
  Rationale: the server derives the player from the authenticated WebSocket binding, resolves the selected stack by instance ID, resolves the canonical definition from `content.ItemRegistry`, and reads the fixed effect there. Only the action, request ID, selected stack ID when relevant, and equipment slot when relevant are client choices.
  Date/Author: 2026-07-26 / Codex.

- Decision: Use request IDs for correlation, not durable server-side idempotency.
  Rationale: the WebSocket client sends at most one pending item action and does not automatically retry. This matches the current merchant pattern. A request timeout triggers authoritative refresh rather than resending a command that could consume twice.
  Date/Author: 2026-07-26 / Codex.

- Decision: Retain a timed-out request's generation only until a response arrives, the menu closes, or a newer item action begins.
  Rationale: a late private success remains authoritative while no newer item action is pending. Once a newer action starts, the older response must remain ignored and retaining its correlation indefinitely would create unnecessary controller state.
  Date/Author: 2026-07-26 / Codex.

- Decision: Return a complete authoritative `CharacterSummaryResponse` and local `PlayerSnapshot` in item-action success.
  Rationale: the summary updates inventory, equipment details, final battle stats, life, mana, and coins without the current 250 ms HTTP race. The player snapshot updates the in-world local scene and HUD. Both are private to the requester.
  Date/Author: 2026-07-26 / Codex.

- Decision: Broadcast a separate public `player_item_effect_applied` message to other clients in the same zone after successful potion use.
  Rationale: nearby clients need current life and visible healing, but must not receive the requester's private inventory, coins, quests, magic state, or full Character Summary. The requester applies the private success and is excluded from this public broadcast to avoid duplicate healing text.
  Date/Author: 2026-07-26 / Codex.

- Decision: Stop using `character_refresh_required` for equipment actions but retain it for unrelated existing flows.
  Rationale: magic specialization currently uses the message and is outside this refactor. Equip and unequip move to direct authoritative item-action success and no longer need a delayed summary reload.
  Date/Author: 2026-07-26 / Codex.

- Decision: Do not save after every item action.
  Rationale: current runtime mutations are persisted through the existing save-and-leave flow. Potion quantities and healed life must participate in that flow without creating a new persistence policy.
  Date/Author: 2026-07-26 / Codex.

- Decision: Keep the exported mutable monster loot table for now.
  Rationale: ExecPlan 09 explicitly deferred immutable loot ownership or aggregation into `content.Registry`. This plan adds a validated category-neutral entry but does not reopen that independent refactor.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Keep current exact equipment slot validation.
  Rationale: every current equipment definition supports one exact slot. `AllowedSlots` remains a slice so a future dual-wield feature can widen the weapon rule together with the required combat and equip behavior; this plan does not implement dual wielding.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Retire the legacy public `world.State.EquipItem` and `world.State.UnequipItem` entry points while retaining the atomic pure character helpers.
  Rationale: all network equipment mutations now require correlated item-action results and domain-specific failures from `PerformItemAction`. The character helpers remain useful isolated proofs of candidate-based transfer behavior, but no public world mutation path can bypass the coordinated protocol.
  Date/Author: 2026-07-26 / Codex.

- Decision: Defer food, fed timers, life and mana recovery activation, level-based recovery modifiers, weight, carry capacity, alchemy, crafting, generalized consumable effects, cooldowns, and quick slots.
  Rationale: the user identified food recovery as a larger separate feature. This plan implements only the minimum fixed-healing consumable and inert ingredient needed now.
  Date/Author: 2026-07-25 / User and Codex.

## Outcomes & Retrospective

ExecPlan 10 is implemented. Inventory additions share one technical quantity boundary and commit detached candidates atomically. Loot pickup-all cannot partially empty a container, quest acceptance cannot append progress after a failed grant, merchant purchases cannot spend coins before inventory succeeds, and equipment displacement or unequip cannot change either side when a stack is full.

The aggregate catalog contains twelve exact definitions: the ten unchanged equipment items, Weak Health Potion as a fixed 25-life consumable, and Redvein Root as an inert ingredient. The Shop Keeper exposes eleven entries with the potion last at one coin in each direction. Wolves retain both equipment entries and add the exact 25-percent one-root drop; slime loot is unchanged. Both supplied 128×128 PNGs retained their original hashes and returned HTTP 200 through Vite.

Equip, unequip, and use now pass through one authoritative `perform_item_action` transaction and return correlated private success or stable failure. Potion use derives its effect from the installed registry, caps at current maximum, rejects dead or full-life players without consumption, reconciles the local scene, HUD, Character Summary, inventory and selection directly, and sends only narrow healing state to other players in the same zone. Legacy equipment commands, payloads, handlers, public world methods, client send methods, and the 250 ms refresh guess are gone.

The Character Menu now exposes Items while retaining Equipment, Details, and Inventory columns. Its Details action is category- and origin-aware: inventory equipment equips, equipped items unequip, consumables use, and ingredients show no action. Item and magic pending state are independent. One structured item request may be pending; send failure and correlated domain failure render immediately, timeout performs an authenticated summary refresh without retry, late authority reconciles only when its generation remains valid, and closing the menu invalidates modal-only late results.

Final credential-free validation passed: `gofmt -l cmd internal` was empty, `go vet ./...` passed with the isolated cache, all named non-combat packages passed, and the race sweep passed. The full Go sweep still fails only the same four documented action-six weapon-lesson subtests. The client passes 20 test files and 58 tests, TypeScript emits no errors, and the production build transforms 819 modules with only the existing large-chunk warning. The server health endpoint returned HTTP 200 with `{"status":"ok"}`, and both item assets returned HTTP 200. All four legacy-source audits and `git diff --check` are empty/clean.

Authenticated walkthrough steps 1–11, including save/reconnect observation, remain pending because no Supabase URL, anonymous key, or service-role key is configured. Persistence and transport unit coverage is green, but this plan intentionally does not claim that as manual authenticated acceptance.

## Context and Orientation

The repository contains a Go server under `server` and a TypeScript/Vite client under `client`. The server owns all authoritative runtime state. The browser sends commands over one WebSocket and receives projections of server state. Supabase persists characters when the current save-and-leave flow runs.

The completed item foundation is centered in these server files:

`server/internal/content/item.go` defines `ItemKind`, `ItemDefinition`, `EquipmentDefinition`, `ConsumableDefinition`, equipment slots, and helper methods. A consumable already has `HealthRestoreAmount`; an ingredient intentionally has no nested definition. Do not replace this closed shape with a generic effect list.

`server/internal/content/item_registry.go` validates and deep-copies item definitions. `server/internal/content/item_content.go` authors the ten production equipment items. `server/internal/content/registry.go` installs the resulting immutable `ItemRegistry` in the aggregate `content.Registry`.

`server/internal/character/inventory.go` defines a runtime `InventoryItem` as `InstanceID`, `ItemID`, and `Quantity`. The inventory is a slice with one semantic stack per item ID. `AddInventoryItem` currently merges by item ID without a limit or return result. `TakeInventoryItemQuantity` removes an exact amount or leaves the inventory unchanged.

`server/internal/character/equipment.go` contains the current equip and unequip mutation helpers. `server/internal/world/state_equipment.go` locks the world state, checks that the player exists and is alive, and delegates. The current equip helper removes the selected unit before every later validation and attempts to add it back on ordinary validation failure. The new transactional implementation must validate and mutate candidate values before committing.

`server/internal/world/runtime_validation.go` validates players on authoritative entry. `server/internal/persistence/supabase_characters.go` loads and validates saved characters and emits item ID and quantity through save-and-leave. The existing `character_inventory` table is category-neutral, so no database migration is needed. Its `quantity` column is PostgreSQL `integer`, which motivates the technical maximum.

Merchant definitions live in `server/internal/content/merchant_content.go`. The Shop Keeper currently exposes all ten equipment items in authored order at one coin in each direction. `server/internal/world/state_merchants.go` revalidates the bound player, range, life, catalog entry, coins, stack quantity, and arithmetic under the world lock. `server/internal/transport/websocket_merchants.go` maps domain errors to correlated private success or failure messages. `client/src/game-new/merchants/MerchantController.ts` provides the client pattern for one pending request, a generated request ID, a ten-second timeout, strict correlation, and applying returned authoritative inventory.

Monster loot content lives in the exported `server/internal/content/loot.go::MonsterLootTables`. Default-registry construction validates its initial item references, chances, and quantity ranges. `server/internal/world/loot.go` materializes rolls through the installed item registry. `server/internal/world/state_loot.go` picks container items into the unified inventory. Loot table ownership remains mutable and outside the aggregate by an explicit prior decision.

The current Character Menu server projection is `server/internal/protocol/character_messages.go::CharacterSummaryResponse`, built by `server/internal/protocol/snapshots.go::BuildCharacterSummaryResponse`. It includes current life and mana, maximum values, final battle statistics, equipment, canonical equipped definitions, inventory summaries, coins, magic, and quests. The HTTP loader in `client/src/game-new/character/characterSummaryApi.ts` fetches this shape.

The Character Menu implementation is split between `client/src/game-new/character/CharacterController.ts`, `client/src/game-new/ui/CharacterModal.ts`, `client/src/game-new/ui/GameShell.ts`, and `client/src/styles.css`. `CharacterController` owns selection, loading, and current pending state. `CharacterModal` renders the three item columns. `itemDetails.ts` is the shared category-aware detail formatter used by Character, Loot, and Merchant views.

`client/src/game-new/GameClient.ts` routes incoming WebSocket messages and coordinates scene and UI controllers. `client/src/game-new/scene/GameScene.ts` can apply a local `PlayerSnapshot`, update local or remote player vitals, and display floating text. `client/src/game-new/npcs/NPCActionController.ts` shows how authoritative healing is applied for local and remote players.

The two supplied assets are:

    client/public/assets/items/weak_health_potion.png
    client/public/assets/items/redvein_root.png

Both are untracked user work at plan creation. Preserve them. The helper `client/src/game-new/ui/itemDetails.ts::itemImageUrl` resolves them automatically from their item IDs.

The baseline at commit `b4284ef` is intentionally not fully green. This command:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./...

passes every package except `server/internal/combat`, where the axe, sword, club, and distance subtests of `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` fail at action six. This is prior documented debt. Do not alter combat timing or weaken those tests under this plan. All new tests and all currently passing packages must pass, and the full sweep must contain no failure beyond those same four.

At plan creation, this client command succeeds with 19 files and 48 tests, then a clean typecheck and production build:

    cd client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

The build transforms 819 modules and reports only the existing large-chunk warning.

## Scope Boundaries

This plan changes production item content, safe inventory mutation, equipment action transport, fixed health-potion use, Character Menu behavior, category-aware Shop and Loot fixtures, content dialogue text, and active architecture documentation.

This plan does not add a separate inventory, inventory slots, maximum carried weight, item weight, food, a fed state, regeneration scheduling, recovery modifiers, mana potions, damage consumables, targetable consumables, cooldowns, cast times, animation assets, hotbars, drag and drop, alchemy, crafting, recipes, ingredient selling, loot-registry ownership, a database migration, immediate per-action persistence, two-handed behavior, dual wielding, or new NPC interaction types.

Do not make Redvein Root usable merely to share a button path. Do not add a disabled Equip button for non-equipment. Do not make every ingredient automatically sellable. Do not add Weak Health Potion to monster loot. Do not add Redvein Root to the Shop Keeper.

## Canonical New Content

Add the following two definitions to the slice returned by `server/internal/content/item_content.go::itemContent`. Add small sibling constructors only if they improve clarity; `consumableItem` and `ingredientItem` are appropriate, but a generalized effect builder is not.

The Weak Health Potion definition is exactly:

    ItemID:      "weak_health_potion"
    Name:        "Weak Health Potion"
    Description: "A small vial of crimson tonic that restores a modest amount of life."
    ItemKind:    ItemKindConsumable
    Equipment:   nil
    Consumable:  &ConsumableDefinition{HealthRestoreAmount: 25}

The Redvein Root definition is exactly:

    ItemID:      "redvein_root"
    Name:        "Redvein Root"
    Description: "A tough root threaded with crimson veins and valued for alchemical study."
    ItemKind:    ItemKindIngredient
    Equipment:   nil
    Consumable:  nil

`ItemRegistry.All()` remains sorted by item ID, so the exact default sequence becomes:

    battle_axe
    cloth_boots
    cloth_hood
    cloth_pants
    cloth_tunic
    redvein_root
    training_axe
    training_club
    training_spear
    training_sword
    weak_health_potion
    wooden_shield

Append `weak_health_potion` after `wooden_shield` in the authored Shop Keeper list. Give it distinct buy and sell price pointers, both containing one. The existing ten entries and their order and prices remain unchanged.

Append this entry after `wooden_shield` in `MonsterLootTables["wolf"]`:

    LootTableEntry{
        ItemID:      "redvein_root",
        DropChance:  0.25,
        MinQuantity: 1,
        MaxQuantity: 1,
    }

The slime table remains unchanged. The wolf Training Axe and Wooden Shield entries remain unchanged. Startup validation remains category-neutral: it requires that the root exists, but it must not require monster loot to be equipment.

## Inventory Transaction Contract

Define the technical maximum in `server/internal/character/inventory.go`:

    const MaxInventoryItemQuantity = 2_147_483_647

Introduce exported sentinel errors whose names clearly distinguish an invalid mutation from a quantity-limit failure. The final names may follow existing character-package conventions, but the behavior must support `errors.Is` at world call sites. A suitable target is:

    var (
        ErrInvalidInventoryMutation = errors.New("inventory mutation is invalid")
        ErrInventoryQuantityLimit   = errors.New("inventory quantity limit exceeded")
    )

Replace `AddInventoryItem` with:

    func AddInventoryQuantity(
        inventory *[]InventoryItem,
        addition InventoryItem,
    ) error

and add a batch form:

    func AddInventoryQuantities(
        inventory *[]InventoryItem,
        additions []InventoryItem,
    ) error

Both helpers are atomic. They validate the entire current slice and all additions against non-empty trimmed instance and item IDs, positive quantities, one existing row per item ID, and the technical maximum. Use `int64` for every addition precheck. They construct a detached candidate slice, apply additions there, and assign the candidate to `*inventory` only when all additions succeed. A nil inventory pointer or malformed existing/addition row is an invalid mutation. An empty additions slice is a successful no-op that leaves the inventory unchanged.

When an addition matches an existing item ID, increase that row and retain its current `InstanceID`. When no row exists, append one using the addition's instance ID. Multiple additions for the same new item in one batch merge into the first new row and retain the first addition's instance ID. The helper must never reorder existing rows.

Change:

    func AddItemDefinitionToInventory(
        inventory *[]InventoryItem,
        definition content.ItemDefinition,
        quantity int,
    ) error

so it constructs the canonical item-ID stack request and returns the underlying result. Update every caller; do not ignore the new error.

`TakeInventoryItem` and `TakeInventoryItemQuantity` can retain their current signatures and all-or-nothing removal behavior. Add validation tests if their behavior is used while assembling candidate transactions.

Update runtime validation, save validation, and protocol inventory validation to require:

    0 < Quantity && Quantity <= character.MaxInventoryItemQuantity

Remove every inventory comparison against `world.MaxCharacterCoins`; coin and inventory limits are separate concepts.

Update merchant buy to call `AddItemDefinitionToInventory` on a candidate inventory before deducting coins. Map `ErrInventoryQuantityLimit` to a new merchant domain error and wire reason `inventory_limit`. Existing `coin_limit` remains specific to selling when the coin balance would overflow. Update client failure copy for the new inventory-limit case.

Update quest acceptance so all acceptance items are validated and applied to a candidate inventory before appending the quest progress. Even though current acceptance logic avoids granting a duplicate owned training item, it must not ignore an addition error.

Update equip and unequip as described in the item-action contract below. Displacing or removing equipment can add a unit to inventory and must fail without changing either equipment or inventory if the target stack is at the technical maximum.

Rewrite loot pickup as preflight and commit. Resolve the selected item or detached selected batch without changing the container. Apply all additions to a candidate copy of the player's inventory. Only after that succeeds should the function commit the candidate inventory, remove exactly the selected container items, and return its current update/removal result. If any addition fails, both player inventory and loot container remain byte-for-byte equivalent to their prior semantic state. A pickup-all request is all-or-nothing.

No UI needs to display the technical maximum. It is an integrity boundary, not a design capacity.

## Authoritative Item Action Contract

Define a domain action type in a focused server file such as `server/internal/world/state_items.go`:

    type ItemAction string

    const (
        ItemActionEquip   ItemAction = "equip"
        ItemActionUnequip ItemAction = "unequip"
        ItemActionUse     ItemAction = "use"
    )

    type ItemActionRequest struct {
        PlayerID       string
        Action         ItemAction
        InventoryItemID string
        EquipmentSlot  content.EquipmentSlot
    }

    type ItemActionResult struct {
        Action          ItemAction
        Player          RuntimePlayer
        ItemID          string
        EquipmentSlot   content.EquipmentSlot
        HealthRestored  int
    }

The authoritative entry point is:

    func (s *State) PerformItemAction(
        request ItemActionRequest,
        items *content.ItemRegistry,
        now time.Time,
    ) (ItemActionResult, error)

Use named sentinel domain errors so transport can map stable failure reasons. Required distinctions are registry/state unavailable, player not found, dead player, item unavailable, action unavailable for the selected kind, invalid equipment slot, level requirement not met, inventory quantity limit, and life already full.

Map registry/state unavailable to the public `action_unavailable` reason while logging the internal error. It is a server invariant problem, not a new client-recoverable category.

The method acquires the world lock once, validates the installed item registry and bound player, rejects a dead player, applies exactly one action to candidate inventory/equipment/life values, commits only on success, and returns `copyRuntimePlayer(player)` after commit. No branch invokes persistence.

For `equip`, require a non-empty inventory instance ID and a recognized equipment slot. Resolve the current stack by instance ID and its canonical definition from the supplied registry. Require equipment kind, `CanEquipIn(slot)`, and sufficient character level. Preflight removal of one selected unit and addition of the displaced slot item, if any, in a candidate inventory. Set the candidate equipment slot, then commit inventory and equipment together. Return the newly equipped item ID and slot.

For `unequip`, require no inventory instance ID and a recognized equipment slot. Resolve the currently equipped item and canonical definition. Preflight adding one unit to candidate inventory, clear the candidate slot, and commit together. Return the removed item ID and slot. An empty slot is item unavailable.

For `use`, require a non-empty inventory instance ID and no equipment slot. Resolve the stack and canonical definition. Require consumable kind and non-nil consumable data. Compute current final maximum life through `PlayerFinalBattleStats(player, items, now.UnixMilli())`. If `CurrentHP >= MaxHP`, return life-already-full without changing inventory or life. Otherwise calculate:

    restored := min(definition.Consumable.HealthRestoreAmount, maxHP-player.CurrentHP)

Require `restored > 0`, preflight taking exactly one unit from candidate inventory, then commit the candidate inventory and `CurrentHP += restored`. Return the consumed item ID and actual restored amount. Never trust an effect amount from the request.

An ingredient, equipment item sent to use, or consumable sent to equip returns action unavailable without mutation. Unknown item IDs in runtime stacks remain invariant failures and must not be substituted or silently removed.

Refactor or retire `server/internal/character/equipment.go::EquipItem`, `UnequipItem`, `server/internal/world/state_equipment.go::EquipItem`, and `UnequipItem` so there is one transactional implementation. Pure candidate helpers may remain in `character`, but no public world path may mutate inventory before all registry, slot, level, displacement, and quantity checks succeed.

## Coordinated WebSocket Contract

Create `server/internal/protocol/item_action_messages.go`. The request wire shape is:

    {
      "type": "perform_item_action",
      "payload": {
        "requestId": "item-action-1",
        "action": "use",
        "inventoryItemId": "weak_health_potion"
      }
    }

The three legal payload forms are:

    equip:
      requestId, action, inventoryItemId, equipmentSlot

    unequip:
      requestId, action, equipmentSlot

    use:
      requestId, action, inventoryItemId

Require trimmed non-empty request IDs and supplied IDs of at most 128 bytes. Require each conditional field exactly as described and require irrelevant known fields to be empty. JSON unknown fields can remain ignored under existing repository convention. A spoofed extra `playerId`, `itemId`, `healthRestoreAmount`, or `quantity` has no effect.

Add protocol types equivalent to:

    type PerformItemActionPayload struct {
        RequestID        string                `json:"requestId"`
        Action           world.ItemAction      `json:"action"`
        InventoryItemID  string                `json:"inventoryItemId,omitempty"`
        EquipmentSlot    content.EquipmentSlot `json:"equipmentSlot,omitempty"`
    }

    type ItemActionSucceededPayload struct {
        RequestID       string                   `json:"requestId"`
        Action          world.ItemAction         `json:"action"`
        ItemID          string                   `json:"itemId"`
        EquipmentSlot   content.EquipmentSlot    `json:"equipmentSlot,omitempty"`
        HealthRestored  int                      `json:"healthRestored,omitempty"`
        Player          PlayerSnapshot           `json:"player"`
        Summary         CharacterSummaryResponse `json:"summary"`
    }

    type ItemActionFailedPayload struct {
        RequestID string           `json:"requestId"`
        Action    world.ItemAction `json:"action,omitempty"`
        Reason    string           `json:"reason"`
    }

The message types are `item_action_succeeded` and `item_action_failed`. The closed failure reason set is:

    invalid_payload
    player_not_in_world
    player_dead
    item_unavailable
    action_unavailable
    invalid_slot
    level_requirement
    inventory_limit
    health_full

An `invalid_payload` failure may contain an empty request ID or action when those fields could not be validated. Every other failure carries the validated request ID and action. Protocol builders validate the action-specific success shape: use has a positive `HealthRestored` and no slot; equip and unequip have a valid slot and zero health restoration. The item ID, player snapshot identity, and summary identity must be valid and agree with the bound player.

Add a public zone message:

    type PlayerItemEffectAppliedPayload struct {
        PlayerID        string `json:"playerId"`
        ItemID          string `json:"itemId"`
        HealthRestored  int    `json:"healthRestored"`
        CurrentHP       int    `json:"currentHp"`
        MaxHP           int    `json:"maxHp"`
    }

with type `player_item_effect_applied`. It contains no inventory, request ID, coins, quests, magic, or equipment. It is emitted only for successful use and only to other clients in the same zone.

Create a focused handler file such as `server/internal/transport/websocket_items.go`. Add `perform_item_action` to the central switch in `server/internal/transport/websocket.go`. The handler validates the payload, derives the player ID through the existing WebSocket persistence binding, calls `State.PerformItemAction`, maps domain errors to the closed reason set, builds an authoritative `PlayerSnapshot` and `CharacterSummaryResponse` from the returned player copy, and writes success only to the requester.

After a successful use, call `BroadcastJSONToZoneExcept` with the result zone and player ID to send `player_item_effect_applied` to observers. Do not broadcast the private success. Equip and unequip need no new public broadcast in this plan.

Remove `equip_item` and `unequip_item` from the WebSocket switch and remove their old payloads and handlers after all callers migrate. Remove the client send methods with those names. Do not retain parallel compatibility paths.

Keep `character_refresh_required` and its GameClient handler because magic specialization still uses it. Equipment success must no longer emit it.

## Client Items Interface and Reconciliation

In `client/src/shared/types.ts`, add the coordinated discriminated request and message types. `ItemAction` is exactly `"equip" | "unequip" | "use"`. `ItemActionFailureReason` is the closed server reason union. Add the three new server messages to `ServerMessage`.

In `client/src/game-new/network/GameConnection.ts`, replace `sendEquipItem` and `sendUnequipItem` with one method:

    sendPerformItemAction(
      requestId: string,
      request:
        | { action: "equip"; inventoryItemId: string; equipmentSlot: EquipmentSlot }
        | { action: "unequip"; equipmentSlot: EquipmentSlot }
        | { action: "use"; inventoryItemId: string }
    ): boolean

It sends no player ID or effect values and returns the underlying WebSocket send result.

In `CharacterModal.ts`, rename the local tab identifier from `"equipment"` to `"items"` and the visible tab label from Equipment to Items. Rename rendering methods and state names where doing so improves clarity, but existing CSS class names may remain when they describe the three-column layout rather than protocol semantics. The first heading remains Equipment, the middle heading remains Details, and the right heading remains Inventory.

Add `onUseSelected` to the modal/controller action binding. In the middle Details column:

An inventory equipment definition renders the current Equip button. An equipped definition renders Unequip. A consumable definition renders an enabled Use button labeled `Use Weak Health Potion` when no item action is pending. An ingredient definition renders plain explanatory text such as `No action is available for this ingredient.` and no action button. Never render `Cannot Equip` for consumables or ingredients.

Render a scoped item-action status below the contextual action. It uses `role="status"` and distinguishes normal and error tone. On successful use it may say `Restored 25 life.` using the actual server amount. On `health_full`, show `Your life is already full.` On dead, show `Dead characters cannot use items.` On missing item, show `That item is no longer available.` On level failure, show `Your level is too low to equip that item.` On inventory limit, explain that the inventory stack cannot accept another item. Use a generic message for invalid or unavailable actions without exposing internal errors.

Refactor `CharacterController` from the shared `pendingAction` Boolean used by item and magic operations. Preserve magic's current behavior, but give item actions a structured pending record containing request ID, action, selected instance/slot, controller generation, and timeout handle. Use a ten-second timeout matching merchant and NPC action controllers. Permit only one pending item action. Do not automatically resend on timeout.

Generate request IDs as `item-action-<sequence>`. When send fails, clear the pending state and show a local error immediately. When a correlated failure arrives, clear the timer and pending state, retain the current summary, and show the mapped error. When a request times out, clear pending state, show that the action was not confirmed, and trigger the existing authenticated summary refresh to reconcile a possible late server mutation.

When a success arrives, `GameClient` first applies its `PlayerSnapshot` to the local `GameScene`, updates `GameShell`, and synchronizes dependent magic state. For a use success, it shows one green `+<healthRestored>` floating text at the local player. Then it gives the message to `CharacterController`, which replaces its cached summary with the authoritative response, clears a correlated pending action, reconciles selection, and renders.

If a consumed stack remains, keep it selected and display the decremented quantity. If quantity reaches zero, `ensureSelectionExists` clears the selection. Equip and unequip update the equipment grid, inventory, details, and final stats from the same success without scheduling or issuing an HTTP refresh.

A late valid private success after timeout is still authoritative. Apply its player state. If the Character Menu is open and there is no newer pending item action, apply its summary as reconciliation. Ignore an unmatched old response while a newer pending item action exists. Closing the Character Menu clears its item-action timer and increments a generation so a late response cannot reopen or corrupt modal-only status; reopening performs the normal fresh summary load.

When `GameClient` receives `player_item_effect_applied`, update only the matching remote player's vitals and show one green floating healing number. The requester is excluded server-side, so local healing is not rendered twice. Ignore an effect for a player not currently present in the scene.

Update `client/src/styles.css` only as necessary for the contextual no-action copy, status row, disabled/pending state, and responsive Items tab. Preserve the current three-column desktop layout and its existing responsive behavior.

## Plan of Work

### Milestone 1: Make inventory and equipment mutations atomic

Begin by characterizing the current successful stack identity, merchant purchase, quest grant, loot pickup, equip, and unequip behavior. Add `server/internal/character/equipment_test.go` before changing production signatures where existing equipment behavior is not already pinned.

In `server/internal/character/inventory.go`, add the technical maximum, sentinel errors, `AddInventoryQuantity`, `AddInventoryQuantities`, and a result-returning `AddItemDefinitionToInventory`. Use detached candidates and `int64` checks. Expand `server/internal/character/inventory_test.go` to prove ordinary merge, exact-maximum merge, overflow rejection without mutation, invalid addition rejection, batch rollback, duplicate additions in one batch, row order, and instance-ID retention.

Migrate merchant, quest, loot, equipment, runtime validation, save validation, and protocol validation. Add domain-specific error mapping rather than ignoring a character-package error. Rework loot selection so it is not removed until the full candidate inventory succeeds. Rework equipment helpers so displacement additions and selected removal commit together.

At the end of this milestone, no new content or Use command exists. Every existing successful behavior is unchanged, while technical overflow and malformed additions fail without any partial mutation.

Run from `server`:

    gofmt -w internal/character/inventory.go internal/character/inventory_test.go \
      internal/character/equipment.go internal/world/state_equipment.go \
      internal/world/state_loot.go internal/world/state_merchants.go \
      internal/world/state_quests.go internal/world/runtime_validation.go \
      internal/persistence/supabase_characters.go \
      internal/protocol/merchant_messages.go
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/character ./internal/world ./internal/persistence \
      ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race \
      ./internal/character ./internal/world ./internal/persistence \
      ./internal/protocol ./internal/transport

Adjust the `gofmt` file list to include every touched Go test. Expect all listed packages to pass.

Audit from the repository root:

    rg -n 'AddInventoryItem\\(' server
    rg -n 'Quantity > world\\.MaxCharacterCoins|Quantity > MaxCharacterCoins' server/internal

Both searches must return no inventory implementation or caller. Coin comparisons remain legal when they concern coins or trade totals.

Review the milestone diff, stage only the reviewed server paths from this milestone, and commit it separately. Do not stage unrelated work:

    git status --short
    git diff -- server
    git add server/internal/character/equipment_test.go
    git add -p -- server
    git diff --cached --check
    git commit -m "refactor: make inventory item mutations atomic"

### Milestone 2: Install the first consumable and ingredient content

Add the exact Weak Health Potion and Redvein Root definitions to `item_content.go`. Add the exact Shop Keeper and wolf entries. Preserve both supplied PNG files without modifying their bytes.

Revise production-content tests comprehensively. The aggregate has twelve items. Quest acceptance items remain equipment. The merchant contains eleven entries, with ten equipment definitions and one consumable. Wolf loot contains two equipment entries and one ingredient. Monster-loot validation remains category-neutral. Update source-isolation tests, registry counts, merchant interaction projections, and any exact fixture order.

Add deterministic assertions for the exact potion effect, descriptions, kinds, nil/non-nil nested data, exact merchant prices, and exact root drop chance and quantity. Update world loot materialization tests with an ingredient roll and prove its canonical definition reaches the container. Do not use a probabilistic test that can flake.

Update `server/internal/content/information_content.go` so its active player-facing guidance says the Shop Keeper buys and sells items or equipment and potions, and directs the player to the Menu's Items tab rather than Equipment tab.

At the end of this milestone, the potion can be bought and sold, and the root can be rolled, looted, stacked, projected, saved, and loaded. The potion is not usable until Milestone 3.

Run from `server`:

    gofmt -w internal/content/item_content.go internal/content/loot.go \
      internal/content/merchant_content.go internal/content/information_content.go \
      internal/content/item_registry_test.go internal/content/content_sources_test.go \
      internal/content/merchant_test.go internal/content/registry_test.go \
      internal/world/loot_test.go internal/interaction/service_test.go \
      internal/protocol/merchant_messages_test.go
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/content ./internal/world ./internal/interaction \
      ./internal/protocol ./internal/transport ./internal/persistence

Verify the supplied assets from the repository root:

    file client/public/assets/items/weak_health_potion.png \
      client/public/assets/items/redvein_root.png

Expect each file to report a 128 by 128 RGBA PNG.

Review the milestone diff, stage only the reviewed content/test paths plus the two exact user assets, and commit them together:

    git status --short
    git diff -- server
    git add -p -- server
    git add client/public/assets/items/weak_health_potion.png \
      client/public/assets/items/redvein_root.png
    git diff --cached --check
    git commit -m "feat: add health potion and redvein root content"

### Milestone 3: Add authoritative item actions and retire equipment's legacy protocol

Create the world item-action type, request, result, errors, and `PerformItemAction`. Use candidate values under one lock and return a detached player copy. Add `server/internal/world/state_items_test.go` with table-driven failure cases and explicit no-mutation comparisons.

Required world tests include a 25-life partial heal, a capped heal smaller than 25, decrementing a multi-unit stack, removing a one-unit stack, full-life rejection, above-maximum-life rejection, dead-player rejection, missing stack, unknown definition, equipment-use rejection, ingredient-use rejection, nil registry, invalid slot, low level, successful equip, successful unequip, displacement, and inventory-limit rollback. Construct a custom immutable item registry with a different potion amount to prove the supplied registry is the authority.

Create protocol builders and tests for all three success variants, every failure reason, invalid IDs, mismatched player/summary identity, and illegal conditional fields. Add the focused WebSocket handler, replace switch cases, derive the bound player, and emit requester-private success/failure plus observer-only public potion effect.

Create `server/internal/transport/websocket_item_actions_test.go`. Prove that spoofed player/effect fields are ignored, malformed payloads fail, a dead or full-life player loses no item, a successful request changes only the bound player, requester success contains authoritative summary and player state, inventory is not broadcast, same-zone observers receive only the public effect, other zones receive nothing, and equipment actions no longer depend on `character_refresh_required`.

Remove the old Go payloads, handlers, and switch cases only after the new transport tests pass.

Run from `server`:

    gofmt -w internal/world/state_items.go internal/world/state_items_test.go \
      internal/protocol/item_action_messages.go \
      internal/protocol/item_action_messages_test.go \
      internal/transport/websocket_items.go \
      internal/transport/websocket_item_actions_test.go \
      internal/transport/websocket.go internal/transport/websocket_handlers.go
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/character ./internal/content ./internal/world \
      ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test -race \
      ./internal/character ./internal/content ./internal/world \
      ./internal/protocol ./internal/transport

Audit from the repository root:

    rg -n 'case "equip_item"|case "unequip_item"|type EquipItemPayload|type UnequipItemPayload' server

Expect no matches. `character_refresh_required` may remain for magic specialization.

Stage the two new item-action files and their tests explicitly, use patch staging for reviewed edits to existing server files, and commit the milestone separately:

    git status --short
    git add server/internal/world/state_items.go \
      server/internal/world/state_items_test.go \
      server/internal/protocol/item_action_messages.go \
      server/internal/protocol/item_action_messages_test.go \
      server/internal/transport/websocket_items.go \
      server/internal/transport/websocket_item_actions_test.go
    git add -p -- server
    git diff --cached --check
    git commit -m "feat: add authoritative item actions"

### Milestone 4: Build the contextual Items interface and complete integration

Coordinate `shared/types.ts`, `GameConnection.ts`, `GameClient.ts`, `CharacterController.ts`, `CharacterModal.ts`, `GameScene.ts` only if a small remote-update helper is needed, and `styles.css`.

Rename the local tab identifier and visible label to Items. Add the contextual Use and no-action states. Replace equipment's Boolean/timer refresh with a structured request-correlated pending record and direct authoritative result. Keep magic's existing pending/failure behavior separate. Add public methods on `CharacterController` for successful and failed item-action messages, and route the three new server messages in `GameClient`.

Add a clock abstraction to the item-action pending implementation so timeout tests do not wait ten real seconds. Add `client/src/game-new/character/CharacterController.test.ts` to prove correlation, failure, timeout refresh, close-generation invalidation, late authoritative reconciliation, one pending action, send failure, and stack selection after quantity reaches zero. Keep the dependency surface narrow with `Pick<GameConnection, "sendPerformItemAction">` and the minimum shell/player callbacks needed for tests.

Expand `CharacterModal.test.ts` with a pure contextual-action helper or DOM-level tests supported by the existing test environment. Prove inventory equipment maps to Equip, equipped content maps to Unequip, consumable maps to Use, ingredient maps to no action, pending disables actions, and multiple allowed equipment slots still respect the preferred selection helper. Keep the existing synthetic category tests.

Expand merchant view-model/controller fixtures so buying and selling a consumable is category-neutral. Existing shared `itemDetails.test.ts` already proves consumable and ingredient detail rendering; update only if the exact labels or copy change.

Update `docs/architecture.md` to describe twelve default items, fixed server-authoritative potion use, inert ingredients, the Items tab, correlated item actions, atomic technical stack bounds, and the continued deferral of food recovery, weight, alchemy, and immutable loot ownership.

Run from `client`:

    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

Expect all tests and typechecking to pass. The build may retain the existing chunk-size warning but must have no new warning or error attributable to this feature.

Audit from the repository root:

    rg -n 'sendEquipItem|sendUnequipItem|scheduleActionRefresh' client/src
    rg -n 'data-character-tab="equipment"|activeTab = "equipment"' client/src

Expect no matches. Equipment remains a valid item kind, column heading, slot model, and CSS concept, so do not search for or remove the word globally.

Run the complete validation matrix described below. Update `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` with actual results and final counts. Review the diff, stage only the named client, documentation, test, and plan files changed for this milestone, and commit them:

    git status --short
    git diff -- client docs .agent/10-consumable-and-ingredient-items.md
    git add client/src/game-new/character/CharacterController.test.ts
    git add -p -- client docs .agent/10-consumable-and-ingredient-items.md
    git diff --cached --check
    git commit -m "feat: add contextual consumable item interface"

If implementation required a final plan-only retrospective commit, use:

    git add .agent/10-consumable-and-ingredient-items.md
    git diff --cached --check
    git commit -m "docs: complete consumable items execplan"

## Concrete Steps

All commands assume the repository root is `/Users/fabiorezende/Documents/gihub/Nahuin-web`.

Before implementation, preserve the user-authored assets and inspect the working tree:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short
    file client/public/assets/items/weak_health_potion.png \
      client/public/assets/items/redvein_root.png

At plan creation, the expected untracked files are those two PNGs plus this ExecPlan before it is committed. Do not clean or overwrite them.

Run the server baseline:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Before implementation and until the unrelated combat debt is fixed elsewhere, the expected final portion contains only:

    --- FAIL: TestEveryWeaponLessonCanReachCompletionThroughCombatFacts
        --- FAIL: .../rookguard_axe_fighting_initiation
        --- FAIL: .../rookguard_sword_fighting_initiation
        --- FAIL: .../rookguard_club_fighting_initiation
        --- FAIL: .../rookguard_distance_fighting_initiation

Every other package passes. If another test fails, stop and diagnose it as plan work or unrelated concurrent work before continuing.

Run the client baseline:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

At plan creation the expected test summary is:

    Test Files  19 passed (19)
    Tests       48 passed (48)

After implementation, record the new exact counts in this plan.

After every milestone, run focused tests named in that milestone. Before final acceptance, run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -l cmd internal
    go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test \
      ./internal/character ./internal/content ./internal/interaction \
      ./internal/magic ./internal/persistence ./internal/protocol \
      ./internal/questflow ./internal/transport ./internal/world
    GOCACHE=/tmp/nahuin-go-cache go test -race \
      ./internal/character ./internal/content ./internal/world \
      ./internal/interaction ./internal/protocol ./internal/transport
    GOCACHE=/tmp/nahuin-go-cache go test ./...

`gofmt -l cmd internal` must print nothing. `go vet`, the explicit non-combat package sweep, and the race sweep must pass. The last full sweep may contain only the same four known combat subtest failures.

Then run:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

Finally audit:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n 'AddInventoryItem\\(' server
    rg -n 'case "equip_item"|case "unequip_item"|type EquipItemPayload|type UnequipItemPayload' server
    rg -n 'sendEquipItem|sendUnequipItem|scheduleActionRefresh' client/src
    rg -n 'data-character-tab="equipment"|activeTab = "equipment"' client/src
    git diff --check
    git status --short

The four source audits must be empty. `git diff --check` must pass. The final status must contain only intentional implementation and plan changes until they are committed.

For a credential-free server smoke test, use one terminal:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    ADDR=127.0.0.1:18080 go run ./cmd/game-server

In another terminal:

    curl -i http://127.0.0.1:18080/healthz

Expect HTTP 200 and the existing healthy JSON response. Startup proves that the twelve-item aggregate, eleven-entry merchant, and updated monster loot all validate.

Run the client against that exact server port:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    NAHUIN_SERVER_URL=http://127.0.0.1:18080 \
      pnpm exec vite --host 127.0.0.1 --port 15173 --strictPort

Verify the assets:

    curl -I http://127.0.0.1:15173/assets/items/weak_health_potion.png
    curl -I http://127.0.0.1:15173/assets/items/redvein_root.png

Expect HTTP 200 for both.

The authenticated walkthrough requires a Supabase project with all checked-in migrations applied. Configure `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` for the client. Configure `SUPABASE_URL`, `SUPABASE_ANON_KEY`, and server-only `SUPABASE_SERVICE_ROLE_KEY` for the server. Never expose the service-role key through a `VITE_` variable.

With an authenticated RookGuard Stage 2 character:

1. Open the Menu and confirm the tab reads Items. Confirm its headings are Equipment, Details, and Inventory.
2. Select an inventory equipment item and equip it. Confirm the grid, inventory quantity, details, and battle stats update directly with no 250 ms delayed flicker.
3. Select an equipped item and unequip it. Confirm the same direct reconciliation.
4. Speak with the Shop Keeper. Confirm Weak Health Potion appears with its supplied image, consumable type, description, `25 HP` restoration detail, and one-coin buy/sell prices.
5. Obtain at least one coin through the existing merchant flow and buy a potion. Confirm it appears in the same Inventory grid and can be selected.
6. While at full life, press Use. Confirm the UI reports that life is full, quantity does not change, and no healing number appears.
7. Allow a living character to take damage, then use the potion. Confirm one unit disappears or decrements, life increases by the lesser of 25 and missing life, the HUD and Character Summary agree immediately, and one green healing number appears.
8. If a second browser is available in the same zone, confirm it receives the updated life and one healing number but cannot observe the user's inventory. A player in another zone receives no event.
9. Kill wolves until a Redvein Root appears naturally. Confirm the Loot view uses `redvein_root.png`, calls it an Ingredient, shows the canonical description, and permits normal pickup. Repeat when possible and confirm quantities stack.
10. Select Redvein Root in Items. Confirm details render and no Equip or Use button exists.
11. Save and leave, reconnect, and confirm potion/root quantities and the post-use life value persist through the existing flow.

If credentials or a migrated test project are unavailable, record steps 1–11 as pending rather than inferring them from automated tests. The health check, asset checks, focused WebSocket tests, persistence unit tests, and client tests are useful evidence but are not a substitute for authenticated save/reconnect acceptance.

## Validation and Acceptance

The content implementation is accepted when the aggregate contains exactly twelve canonical definitions, including the exact potion and root fields in this plan; all ten existing equipment definitions are unchanged; the Shop Keeper has exactly eleven authored entries with the potion last at one coin in each direction; the wolf table has the exact root entry; and slime loot is unchanged.

The inventory implementation is accepted when a player-facing stack has no design cap, the technical maximum is defined in the character inventory domain, every runtime/save/protocol layer enforces the same positive bound, additions preserve current instance identity, and single or batch overflow leaves every involved state unchanged. In particular, pickup-all cannot remove one loot item when another selected item would overflow.

The consumable implementation is accepted when the server derives the bound player and canonical item effect, a living injured player restores at most 25 life and loses exactly one potion, current life never exceeds current maximum due to the action, a partial final heal consumes one, and full-life, dead, missing, unknown, equipment, and ingredient use produce stable failure without mutation.

The equipment modernization is accepted when equip and unequip preserve all current legal behavior and battle-stat outcomes, but now return correlated authoritative success or a specific failure. A displaced or unequipped item that cannot enter inventory prevents the whole action. The old request messages, payload types, switch cases, send methods, and timed equipment refresh are gone.

The client implementation is accepted when the visible tab is Items, the first column still reads Equipment, all categories share the Inventory grid, the Details action is selected by item category and origin, ingredients show no button, successful actions update from returned authority, timeouts do not retry, late authority reconciles safely, and local/private versus observer/public potion messages do not leak or duplicate data.

Persistence is accepted without a schema migration when unit tests prove the generic item rows validate and save, and the authenticated walkthrough confirms that potion/root quantity and healed current life survive save-and-reconnect.

No acceptance criterion requires food recovery, a fed timer, recovery scaling, carry weight, alchemy, root selling, quick-use slots, item cooldowns, generalized effects, or loot ownership migration.

## Idempotence and Recovery

Content source functions return fresh definitions and registries deep-copy them, so repeated construction is safe. Do not mutate definitions returned from an installed registry to author new content; edit the explicit source literals.

Inventory helpers operate on detached candidates and commit only on success. Tests must compare before and after state for every failure. If a migration step fails to compile because a caller still expects a void addition helper, migrate that caller explicitly; do not temporarily discard the error.

During loot refactoring, never use container removal as the preflight mechanism. Select or copy candidate items first. If a test exposes partial container mutation, restore the candidate-and-commit structure rather than adding compensating reinsert logic that can reorder instance IDs.

During equipment refactoring, keep inventory and equipment candidate values local until all checks pass. Do not remove an item and then try to compensate on each failure branch.

The supplied PNGs are user work. Before any asset operation, verify their paths explicitly. Do not run bulk image generation or formatting over `client/public/assets/items`.

The plan requires no database migration and no destructive Supabase operation. Existing save-and-leave tests and migrations remain the recovery authority.

If the private item-action success is lost after the server commits, the client timeout performs a summary refresh and does not resend. A late success can reconcile. This prevents accidental double consumption.

If implementation is interrupted between coordinated server and client protocol commits, resume from the current milestone and keep both sides on the same final message names before running the full app. Milestone commits provide safe checkpoints; do not use destructive reset commands around unrelated user work.

## Artifacts and Notes

The final successful-use exchange should resemble:

    client -> server:
      perform_item_action {
        requestId: "item-action-4",
        action: "use",
        inventoryItemId: "weak_health_potion"
      }

    server -> requester only:
      item_action_succeeded {
        requestId: "item-action-4",
        action: "use",
        itemId: "weak_health_potion",
        healthRestored: 25,
        player: { playerId: "...", currentHp: 75, ... },
        summary: { currentHp: 75, inventory: [...], ... }
      }

    server -> other clients in the same zone:
      player_item_effect_applied {
        playerId: "...",
        itemId: "weak_health_potion",
        healthRestored: 25,
        currentHp: 75,
        maxHp: 100
      }

A full-life failure should resemble:

    server -> requester only:
      item_action_failed {
        requestId: "item-action-5",
        action: "use",
        reason: "health_full"
      }

and the authoritative inventory and life remain unchanged.

The exact new content summary is:

    default item count: 12
    Shop Keeper item count: 11
    potion heal: 25
    potion buy/sell: 1 / 1
    root wolf chance: 0.25
    root quantity: 1 / 1

At plan creation, the user-supplied asset evidence is:

    weak_health_potion.png: PNG image data, 128 x 128, 8-bit/color RGBA
    redvein_root.png:       PNG image data, 128 x 128, 8-bit/color RGBA

## Interfaces and Dependencies

Do not add a third-party dependency. Use the Go standard library, existing content registry, world mutex, protocol envelope, transport writers, TypeScript types, browser WebSocket, existing Vite/Vitest toolchain, and current DOM/Pixi helpers.

The required server inventory surface at completion is:

    package character

    const MaxInventoryItemQuantity = 2_147_483_647

    func AddInventoryQuantity(
        inventory *[]InventoryItem,
        addition InventoryItem,
    ) error

    func AddInventoryQuantities(
        inventory *[]InventoryItem,
        additions []InventoryItem,
    ) error

    func AddItemDefinitionToInventory(
        inventory *[]InventoryItem,
        definition content.ItemDefinition,
        quantity int,
    ) error

The required world action surface is:

    package world

    type ItemAction string

    const (
        ItemActionEquip   ItemAction = "equip"
        ItemActionUnequip ItemAction = "unequip"
        ItemActionUse     ItemAction = "use"
    )

    type ItemActionRequest struct {
        PlayerID        string
        Action          ItemAction
        InventoryItemID string
        EquipmentSlot   content.EquipmentSlot
    }

    type ItemActionResult struct {
        Action         ItemAction
        Player         RuntimePlayer
        ItemID         string
        EquipmentSlot  content.EquipmentSlot
        HealthRestored int
    }

    func (s *State) PerformItemAction(
        request ItemActionRequest,
        items *content.ItemRegistry,
        now time.Time,
    ) (ItemActionResult, error)

The required request and private response wire names are:

    perform_item_action
    item_action_succeeded
    item_action_failed

The required public observer wire name is:

    player_item_effect_applied

The required client send surface is:

    sendPerformItemAction(
      requestId: string,
      request:
        | { action: "equip"; inventoryItemId: string; equipmentSlot: EquipmentSlot }
        | { action: "unequip"; equipmentSlot: EquipmentSlot }
        | { action: "use"; inventoryItemId: string }
    ): boolean

The private success contains both `PlayerSnapshot` and `CharacterSummaryResponse`. This is intentional. The first updates local in-world state; the second replaces the full Items/Overview authority. The public observer event contains only the minimum visible healing state.

If exact helper names need a small change to match an established package convention discovered during implementation, update every occurrence in this living plan and record the reason in `Decision Log`. Do not change the wire names, content IDs, content values, failure semantics, or user-visible behavior without revising the plan first.

Plan creation note (2026-07-26 04:02Z): Created the implementation-ready Consumable and Ingredient Items ExecPlan after completion and review of ExecPlan 09. The plan preserves one unified inventory, adds exact Weak Health Potion and Redvein Root content using the supplied assets, makes technical stack additions atomic, replaces legacy equipment messages with one correlated item-action protocol, implements fixed capped server-authoritative healing, renames the Character Menu tab to Items while retaining its Equipment column, and explicitly defers food recovery, carry weight, alchemy, generalized effects, and loot-registry ownership. No application code, tests, schema, maps, or image bytes were changed.

Plan implementation note (2026-07-26 04:27Z): Completed Milestone 1. `character.AddInventoryQuantity` and `AddInventoryQuantities` now validate detached candidates, preserve stack order and instance identity, and reject malformed or overflowing single and batch additions without mutation. Merchant buy, quest acceptance, loot pickup, equip, and unequip commit only after their complete inventory transition succeeds. Runtime, persistence, and protocol validation share `character.MaxInventoryItemQuantity`; merchant transport and client copy distinguish `inventory_limit`. Focused character, world, persistence, protocol, and transport suites pass, their race sweep passes, and client tests increased to 49 with typechecking green.

Plan implementation note (2026-07-26 04:31Z): Completed Milestone 2. The default item registry now has twelve sorted mixed-category definitions, the Shop Keeper has eleven authored entries with Weak Health Potion last at one-coin buy/sell prices, and the wolf table has the exact Redvein Root entry after Wooden Shield. Tests pin both new canonical definitions, nested data, merchant projection and prices, exact root chance and quantity, unchanged slime membership, and category-neutral ingredient loot materialization. Crys now directs players to the Items tab and describes equipment and potion sales. All named server packages pass. Both supplied assets remain 128×128 RGBA PNGs with their original SHA-256 hashes `532f353a…ec74` and `db45b855…4875`.

Plan implementation note (2026-07-26 04:38Z): Completed Milestone 3. `world.State.PerformItemAction` now owns equip, unequip, and use under one lock and returns detached authoritative state with stable errors. Protocol builders enforce exact conditional request/success fields, closed failure reasons, player/summary identity agreement, inventory validity, and the minimal public effect. The WebSocket handler derives the bound player, ignores spoofed player/item/effect fields, writes private success only to the requester, and broadcasts potion visibility only to same-zone observers. Focused transport tests prove full/dead rollback, bound-player authority, no persistence, no inventory leakage, zone isolation, and direct equipment reconciliation without `character_refresh_required`. Character, content, world, protocol, transport, and their race suites pass; legacy equipment wire and public world audits are empty.

Plan implementation note (2026-07-26 04:56Z): Completed Milestone 4 and all credential-free acceptance. The Character Menu now presents Items with contextual Equip, Unequip, Use, and ingredient no-action states. `CharacterController` uses a generation-checked, request-correlated ten-second pending record independent from magic, never retries a timed-out mutation, and applies returned Character Summary authority directly. `GameClient` applies the private Player Snapshot before modal reconciliation, displays one local green healing number, and processes the narrow observer effect only for known remote players. Client coverage increased to 20 files and 58 tests, typechecking and the 819-module build pass, all server non-combat and race suites pass, the full sweep retains only the four known combat subtest failures, `/healthz` and both assets return HTTP 200, and all legacy audits are empty. The authenticated eleven-step browser and save/reconnect walkthrough remains pending because the workspace has no configured Supabase credentials.
