# Add RookGuard merchant trading and durable coins

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root.

This work follows the completed `.agent/05-content-source-composition-refactor.md`, `.agent/06-rookguard-stage2-monster-lairs.md`, and `.agent/07-rookguard-stage2-healer-and-map-expansion.md` ExecPlans. Those plans established explicit immutable content sources, active loot-producing monster lairs, action-dialogue NPCs, the Healer, and the current `50×50` Stage 2 village. This document restates every part of that result needed for merchant gameplay. A reader must be able to implement this plan from the current repository and this file without access to the design conversation.

## Purpose / Big Picture

After this work, RookGuard Stage 2 contains a Shop Keeper in the north-east village hut at `(35,41)`. A player begins with zero coins, earns coins by looting monsters and selling items to the Shop Keeper, and spends coins buying items from the same catalog. The Shop Keeper commercializes every one of the ten item definitions that exist when this plan is written. Every item costs exactly one coin to buy and returns exactly one coin when sold so the first implementation can be exercised and verified without economy-balancing noise.

Coins are a non-negative durable character scalar. They live on the authoritative `world.RuntimePlayer`, load from and save to the `public.characters` row in Supabase, appear in the authenticated Character Menu summary, and remain private rather than entering player snapshots broadcast to nearby clients. The Equipment tab presents an `Inventory` heading with a separate right-aligned `Coins: 1,000` style balance. The Shop Keeper modal also presents the authoritative current balance.

The Shop Keeper is a new `merchant` interaction type, not an action-dialogue NPC. Immutable merchant content is stored in a dedicated `MerchantRegistry`. Each `MerchantDefinition` owns one ordered catalog and merchant-specific prices, allowing later merchants to buy and sell different items for different amounts. The initial registry represents unlimited catalog availability and pricing policy; it does not create runtime merchant stock, restocking, scarcity, or a merchant-owned inventory.

Buying and selling are server-authoritative. The browser sends a request ID, NPC ID, selected item identity, and quantity. It never sends a player ID, price, resulting balance, item definition, or stock value. At transaction time the server revalidates the connection-bound living player, runtime NPC, immutable merchant binding, zone, range, requested catalog direction, quantity, coins, and inventory under the same world lock that applies the mutation. A successful trade changes coins and inventory together and returns a requester-only authoritative balance and inventory summary. A failed trade changes nothing.

Merchant request IDs remain correlation values only. The implementation does not add an in-memory replay cache, durable idempotency table, automatic mutation retry, immediate trade persistence, or exactly-once guarantee across reconnects. The current WebSocket loop processes a connection serially, the Shop controller permits one pending trade, and a timed-out trade closes the shop and requires a fresh merchant interaction before another attempt. Trades become durable through the existing explicit save-and-leave projection, exactly like loot, equipment, combat state, and ordinary runtime inventory changes.

No merchant quest, buy/sell quest requirement, transaction action fact, starting-coin grant, rich Shop Keeper dialogue, price balancing, or additional merchant is included. Opening the Shop Keeper remains an ordinary NPC interaction and therefore retains the existing generic `npc_interaction` action fact; no current quest targets this NPC.

A player can observe the finished behavior by entering Stage 2 with zero coins, opening the Character Menu and seeing `Coins: 0` beside `Inventory`, trying and failing to buy an item, looting a monster, selling one looted item for one coin, seeing the Shop Keeper balance and inventory update, buying any catalog item for one coin, and using save-and-leave to preserve the resulting coins and inventory. Reconnecting and opening both the Character Menu and Shop Keeper proves the durable result.

## Progress

- [x] (2026-07-25 01:55Z) Read `.agent/PLANS.MD`, the completed content-composition and Healer ExecPlans, and the current content, NPC interaction, action-dialogue, inventory, equipment, world state, protocol, transport, persistence, Supabase, client controller, modal, map, placement, architecture, and development paths.
- [x] (2026-07-25 01:55Z) Resolved the design with the user: a dedicated merchant registry, the simple player-facing name `Shop Keeper`, zero starting coins, all ten current items explicitly cataloged, buy and sell prices of one coin, unlimited stock, quantity trading, inventory-only selling, no merchant quests, save-and-leave durability, private coin presentation, and deferred replay protection.
- [x] (2026-07-25 01:55Z) Confirmed that the current code contains no partial merchant implementation, placeholder buy/sell action IDs, or merchant-specific runtime branch. The existing action-dialogue registry, action content, Healer action, world mutation, protocol, controller, and visuals remain live and must not be removed or repurposed.
- [x] (2026-07-25 01:55Z) Verified the baseline. All Go packages except `internal/combat` pass; the full Go sweep retains exactly the four recorded action-six weapon-lesson failures. All 13 client test files and 31 tests pass. TypeScript and the Vite production build pass with only the existing large-chunk warning. The local Supabase stack is stopped, so no database test was run during plan authoring. The worktree was clean before this plan file was created.
- [x] (2026-07-25 01:55Z) Created this implementation-ready ExecPlan. No application code, map data, migration, database record, active documentation, or test behavior was changed.
- [ ] Milestone 1: add the merchant content model, registry, interaction discriminant, and unplaced Shop Keeper content while leaving live gameplay unchanged.
- [ ] Milestone 2: add zero-start durable coins across runtime validation, Supabase load/save, authenticated character summaries, and the Character Menu Inventory header.
- [ ] Milestone 3: add merchant interaction payloads, atomic world transactions, requester-only WebSocket commands, the correlated Shop controller, and the responsive Shop modal while keeping the Shop Keeper unplaced in production.
- [ ] Milestone 4: activate the Shop Keeper at `(35,41)`, add the merchant visual and current Crys information, update active documentation, pass all automated gates, and complete the authenticated gameplay walkthrough.

## Surprises & Discoveries

- Observation: The current character has no currency field at any layer.
  Evidence: `server/internal/world/state_players.go::RuntimePlayer`, `server/internal/persistence/supabase_characters.go::characterRow`, `saveRuntimeCharacterStatePayload`, `server/internal/protocol/character_messages.go::CharacterSummaryResponse`, and `public.characters` contain HP, mana, progression, and other scalars but no coins.

- Observation: `PlayerSnapshot` cannot safely carry coins because the same type is used for the local player and nearby players.
  Evidence: `server/internal/protocol/snapshots.go::BuildWorldSnapshot` calls `PlayerToSnapshot` for both `Payload.Player` and every entry in `Payload.Players`; join and movement broadcasts also use it. Coins must therefore remain in the authenticated character summary and requester-only merchant payloads.

- Observation: The current aggregate content registry contains seven fields and four explicit production content sources.
  Evidence: `server/internal/content/registry.go::contentDefinitions` carries quests, NPCs, quest dialogues, dialogue sets, dialogue groups, information dialogues, and action dialogues. `NewDefaultRegistry` composes Gateway, information, instructor, and action content. Merchants require an eighth definitions field, a fifth explicit source, and an eighth constructor argument.

- Observation: The global item catalog is not part of the aggregate registry.
  Evidence: `server/internal/content/item_registry.go` exposes the package-global `ItemRegistry` map and `GetItemDefinition`. The merchant registry can validate item cross-references through that existing lookup without broadening this plan into an item-registry refactor.

- Observation: Exactly ten item definitions currently exist, and every current monster drop resolves to one of them.
  Evidence: `item_registry.go` contains cloth hood, tunic, pants, and boots; training sword, axe, club, and spear; battle axe; and wooden shield. `server/internal/content/loot.go` drops cloth boots, cloth pants, training axe, and wooden shield. The production merchant source should list all ten item IDs explicitly instead of relying on nondeterministic Go map iteration.

- Observation: Runtime inventory is one stack per item ID, but commands identify the stack by its current instance ID.
  Evidence: `character.AddInventoryItem` merges by `ItemID`; runtime validation rejects duplicate inventory item IDs. Loaded rows use the Supabase UUID as `InstanceID`, while newly granted definitions initially use the item ID. A sale command should name `inventoryItemId`, resolve that stack under the lock, and price it by the stack's canonical `ItemID`.

- Observation: The existing inventory helper removes only one item.
  Evidence: `character.TakeInventoryItem` decrements one unit and removes the row at zero. Quantity sales need an all-or-nothing quantity removal helper; the existing one-unit function can delegate to it to preserve equipment behavior.

- Observation: Equipment changes already reject dead players.
  Evidence: `world.State.EquipItem` and `UnequipItem` require `CurrentHP > 0`. Merchant transactions should use the same living-player boundary, while opening the merchant UI remains an ordinary NPC interaction with no initial living check.

- Observation: Opening an NPC and performing a later mutation are separate authority boundaries.
  Evidence: `handleInteractNPC` validates and resolves a point-in-time interaction, but the player may move, change zone, die, spend coins, or change inventory while the modal remains open. Every buy and sell command must revalidate all mutable conditions under the world lock rather than trusting the opening payload.

- Observation: The interaction resolver currently receives only a quest journal after validation.
  Evidence: `interaction.Service.Resolve` accepts `[]character.QuestProgress`. A merchant response also needs current coins and inventory. Refactoring `Interact` and `Resolve` to accept the complete copied `RuntimePlayer` lets quest resolution continue using `player.Quests` and merchant resolution use the private current state without adding a second ad hoc lookup.

- Observation: The completed action-NPC implementation is not stale merchant scaffolding.
  Evidence: `NPCActionID.Valid()` accepts only `heal`; `actionContent()` owns only the Healer; `ActionDialogueRegistry`, `NPCOffersAction`, `PerformNPCAction`, `perform_npc_action`, and `NPCActionController` are all used by live healing. A merchant requires runtime item and quantity selection, so it should coexist as a separate interaction family rather than weakening the fixed authored-action contract.

- Observation: The north-east village hut is already complete and walkable.
  Evidence: the Stage 2 map and tests require a dirt door at `(35,39)` and a dirt interior center at `(35,41)`. The Healer plan intentionally left this hut empty. Activating the Shop Keeper requires no server or client map JSON edit, only placement, occupancy assertions, visuals, and documentation changes.

- Observation: Several active assertions will truthfully become obsolete only when the Shop Keeper is placed.
  Evidence: `state_npcs_test.go` requires seven runtime NPCs and an empty north-east interior; `map_test.go` calls `(35,41)` an empty center; Crys calls merchants future content; `docs/architecture.md` and `docs/development.md` describe the north-east hut as empty. These are required integration edits, not abandoned application code. Historical completed ExecPlans remain unchanged.

- Observation: Save-and-leave is the only online durability boundary.
  Evidence: `handleSaveAndLeaveWorld` detaches the runtime player, validates the full projection, calls the service-role `save_runtime_character_state` RPC, and reattaches the exact snapshot on definite failure. Ordinary loot, equipment, quest, healing, and combat mutations perform no immediate database write. Coins and trades should follow this model.

- Observation: An unexpected WebSocket disconnect removes the unsaved runtime player.
  Evidence: `WebsocketHandler` unregisters the client and removes the player in its deferred cleanup without calling the character saver. Durable per-trade idempotency would not make the surrounding unsaved runtime projection durable and is therefore intentionally deferred with all other unexpected-disconnect recovery.

- Observation: The WebSocket command loop is serial for one connection.
  Evidence: `server/internal/transport/websocket.go` reads one message, awaits its handler, and only then reads the next. The browser controller can additionally allow one pending trade. TCP/WebSocket delivery does not duplicate application frames by itself, so no automatic retry or replay ledger is needed for this milestone.

- Observation: The current full-save SQL test freezes the exact RPC signature.
  Evidence: `supabase/tests/20260722130000_save_and_leave_quest_journal_test.sql` asserts that exactly one current `save_runtime_character_state` overload exists and invokes it in every success/failure scenario. The coin migration must replace the service-role-only signature, and the prior full-save test must be updated to pass and assert `p_coins`; adding only a new coin test would leave the older test failing against the new schema.

- Observation: The browser test suite uses the default Node Vitest environment and has no DOM emulator dependency.
  Evidence: current tests exercise controllers, pure state, wire types, and visual lookup helpers but do not instantiate the HTML modals. Merchant controller and pure view-model behavior should receive automated coverage without adding an unrelated DOM library; exact responsive modal rendering remains a build plus real-browser acceptance check.

- Observation: The current integer formatter does not add thousands separators.
  Evidence: `client/src/game-new/ui/itemDetails.ts::formatNumber` returns `String(value)` for integers. The coin presentation needs a dedicated deterministic formatter so `1000` renders as `1,000` without changing combat/item number presentation.

- Observation: The current baseline is intentionally not fully green.
  Evidence: `GOCACHE=/tmp/nahuin-go-cache go test ./...` fails only `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` for axe, sword, club, and distance lessons because action six finds the slime already dead. All other Go packages pass. The client has 13 passing files and 31 passing tests; its build transforms 814 modules and retains only the known chunk-size warning.

- Observation: Local database validation was unavailable during plan authoring.
  Evidence: `supabase status` reports `No such container: supabase_db_Nahuin-web`. Implementation must start/reset the local stack before running the new pgTAP coverage; this is an environment condition, not an accepted missing validation gate.

## Decision Log

- Decision: Add a separate `MerchantRegistry` and `merchantContent()` source.
  Rationale: Per-merchant catalogs and prices are immutable content with the same validation and composition needs as dialogues. Keeping them outside `NPCDefinition` prevents the generic NPC model from accumulating feature-specific arrays and lets later merchant NPCs reference different definitions.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add `NPCInteractionTypeMerchant = "merchant"` instead of modeling buy and sell as action-dialogue actions.
  Rationale: Action dialogues select fixed server-known actions such as `heal`. A shop dynamically selects direction, item, and quantity and requires a dedicated two-sided interface. The existing action system remains correct and active.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Use the player-facing NPC name `Shop Keeper`, NPC ID `rookguard_shop_keeper`, merchant ID `rookguard_shop_keeper_merchant`, and visual ID `rookguard_shop_keeper`.
  Rationale: The user wants simple placeholder content now and will improve NPC identity and prose later. Stable distinct content IDs preserve room for that future work.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Place the Shop Keeper at `(35,41)` in the existing north-east hut and use `(35,40)` as its proven one-tile approach.
  Rationale: The prior map plan deliberately created and left this hut empty. It is symmetric with the Healer at `(28,41)`, already walkable, and needs no map rewrite.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Define merchant prices from the player's perspective as optional `PlayerBuyPrice *int` and `PlayerSellPrice *int`.
  Rationale: The names remove the ambiguity of “merchant buy price.” Optional directions allow a future merchant to sell without buying back, or buy an item it does not sell, without changing the model. At least one direction must exist and every present price must be positive.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Explicitly catalog all ten current items with both prices equal to one coin.
  Rationale: This implements the requested complete validation catalog and makes manual buy/sell testing deterministic. An authored order avoids map iteration and does not silently commercialize future items without a content decision.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Treat the merchant definition as unlimited catalog availability and pricing policy, not runtime inventory.
  Rationale: Stock, depletion, restocking, persistence, and shared-player contention are separate systems. Unlimited stock is sufficient for the tutorial economy and future merchant definitions can still vary catalogs and prices.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Add `Coins int` to `RuntimePlayer`, start all existing and new characters at zero, and bound valid balances to PostgreSQL `integer` range.
  Rationale: Players must sell loot before buying. A scalar is simpler and safer than pretending currency is an inventory item. Matching the database integer range prevents Go/runtime values that the durable schema cannot store.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Persist coins only through the existing complete save-and-leave snapshot.
  Rationale: Inventory, loot, equipment, and most gameplay mutations already share this boundary. Immediate trade persistence would introduce a stronger and incompatible durability model without solving whole-player crash recovery.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Keep coin balances out of `PlayerSnapshot`.
  Rationale: The same snapshot type is sent to the owner and other visible players. Coins are private character state and belong only in the bearer-authorized character summary and requester-only merchant messages.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Render `Inventory` and a separate right-aligned `Coins: <formatted value>` in the Equipment tab.
  Rationale: Coins are economically tied to inventory, but combining them into one long heading harms hierarchy and narrow-screen layout. The dedicated balance may wrap beneath the title while the semantic section heading remains stable.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Support positive integer quantities for both buying and selling.
  Rationale: Inventory is already stack-based and a quantity-aware protocol avoids redesign when stack sizes grow. The server validates multiplication, balance, stack quantity, and database-range bounds before mutation.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Permit sales only from inventory stacks, never directly from equipment.
  Rationale: A sale request names an inventory instance ID. An equipped item has no inventory stack and must be unequipped first, preserving the existing equipment ownership path and preventing hidden equipment mutation.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Require a living player at trade time but allow the initial merchant interaction to resolve for any spatially valid player.
  Rationale: Equipment mutation already requires a living player, and the future death presentation is outside this plan. Action-time validation remains authoritative if the player dies after opening the shop.
  Date/Author: 2026-07-25 / Codex.

- Decision: Send separate `buy_from_merchant` and `sell_to_merchant` request shapes and unified `merchant_trade_succeeded` / `merchant_trade_failed` responses.
  Rationale: Separate commands make illegal client payload combinations harder to express—buy identifies a catalog item, while sell identifies an inventory stack. A unified result lets one controller apply the same authoritative balance and inventory replacement.
  Date/Author: 2026-07-25 / Codex.

- Decision: Keep trade success and failure requester-only.
  Rationale: Coins and inventory are private, and a trade does not visibly change equipment or the world. Nearby players require no update.
  Date/Author: 2026-07-25 / Codex.

- Decision: Do not emit quest or skill action facts for a trade.
  Rationale: This plan adds no merchant quest semantics. Opening the NPC retains the generic interaction fact, but the economic mutation itself must not accidentally progress future quests without an explicit later design.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Defer replay protection and keep request IDs as correlation only.
  Rationale: The current connection loop is serial, the client permits one pending trade, no automatic mutation retry is allowed, and a timeout forces a fresh read-only merchant interaction. Durable replay protection belongs with immediate persistence or reconnect-safe retry semantics, neither of which exists here.
  Date/Author: 2026-07-25 / User and Codex.

- Decision: Keep completed historical ExecPlans unchanged.
  Rationale: The Healer plan truthfully records that the north-east hut was empty when that milestone completed and explicitly deferred currency transfers. Active code, tests, and product/development documentation will be updated; history will not be rewritten.
  Date/Author: 2026-07-25 / Codex.

## Outcomes & Retrospective

At plan creation, the merchant design is implementation-ready but no merchant or coin code exists. The repository remains at the completed Healer baseline: seven runtime NPCs, the empty north-east hut, no currency field, no merchant registry, and no trade protocol.

The intended outcome is intentionally narrower than a complete economy. It delivers a reusable content seam, private durable coins, one atomic unlimited-stock merchant, a dedicated shop interface, and observable buy/sell/save behavior. It does not settle long-term NPC identity, prices, quests, stock, replay, autosave, dynamic economics, or crash recovery. Update this section after every milestone with what was delivered, gaps discovered, and any divergence from that boundary.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript/Pixi client under `client/src/game-new` renders the world and HTML modals, while the Go server under `server/internal` owns immutable content, live world state, character mutation, validation, and WebSocket protocols. Supabase stores durable character rows and child collections. Runtime gameplay is memory-authoritative until explicit save-and-leave.

Immutable content lives in `server/internal/content`. `NPCDefinition` in `npc.go` stores identity, visual ID, body radius, interaction range, interaction type, and one `InteractionContentID`. It deliberately does not store a position; `server/internal/world/state_npcs.go` owns production runtime placements. The aggregate `content.Registry` constructs subregistries and rejects broken references at startup. `contentDefinitions` and `mergeContentDefinitions` assemble explicit source functions in `NewDefaultRegistry` without `init`, filesystem discovery, mutable plugin registration, or reflection.

The current interaction families are:

- `quest_dialogue`, backed by `DialogueRegistry`.
- `information_dialogue`, backed by `InformationDialogueRegistry`.
- `action_dialogue`, backed by `ActionDialogueRegistry`.

`server/internal/interaction/service.go` validates NPC identity, zone, and range and resolves one discriminated `protocol.NPCInteractionPayload`. `handleInteractNPC` applies the generic `ActionFactNPCInteraction`, re-reads the player, resolves the interaction, and unicasts `npc_interaction_started`. The TypeScript `NPCInteraction` union and `NPCController.applyStarted` select the matching presentation.

An action dialogue is authored page-and-choice content whose action names a fixed `NPCActionID`. The Healer is its current user. `perform_npc_action` sends only request ID, NPC ID, and `heal`; `world.State.PerformNPCAction` revalidates action ownership and mutates HP. Merchant trade must not enter this system.

Items are immutable `ItemDefinition` values from `server/internal/content/item_registry.go`. Inventory stacks are `character.InventoryItem` values with `InstanceID`, `ItemID`, presentation fields, and quantity. `AddInventoryItem` stacks by item ID. `TakeInventoryItem` removes one unit by instance ID. Runtime and persistence validation require positive quantities, known item definitions, and no duplicate item IDs.

The exact initial Shop Keeper catalog, in authored UI order, is:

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

For every entry, `PlayerBuyPrice` and `PlayerSellPrice` are both present and equal to `1`.

Live players are `world.RuntimePlayer` values protected by `world.State.mu`. The state provides copied read contexts and locked mutation methods. `copyRuntimePlayer` deeply copies nested slices and pointers; an integer coin scalar copies naturally. Save-and-leave removes the player before persistence so no mutation can race the snapshot, validates it with `ValidateRuntimePlayerSnapshot`, and calls `CharacterSaver.SaveRuntimePlayer`. A definite persistence failure reattaches the exact player. An unexpected disconnect removes the unsaved player and does not save.

Supabase persistence is implemented in `server/internal/persistence/supabase_characters.go`. `characterRow` maps selected `public.characters` columns into a runtime player. `saveRuntimeCharacterStatePayload` maps a validated player into service-role RPC parameters. The latest migration, `supabase/migrations/20260722130000_save_and_leave_quest_journal.sql`, owns the current complete `save_runtime_character_state` signature and transaction. The new migration must replace this exact function while retaining its validation, replacement order, transactionality, `security definer`, fixed `search_path`, and service-role-only execute privileges.

The bearer-authorized Character Menu endpoint is `/dev/player/character-summary`. Despite the development-looking route name, `CharacterSummaryHandler` requires `CharacterAuthorizer` ownership before reading the live player and returns `protocol.CharacterSummaryResponse`. `CharacterController` fetches this point-in-time summary when the modal opens or refreshes. `CharacterModal.renderEquipment` currently creates three columns named Equipment, Details, and Inventory.

The Shop UI will be another blocking modal managed by `GameShell`. `GameClient` constructs controllers, forwards discriminated server messages, and destroys controllers in reverse lifecycle order. `NPCController` remains responsible for starting an interaction; a new `MerchantController` owns shop state, trade correlation, timeout behavior, and success/failure application. A new `MerchantModal` owns presentation and emits only user intents.

Stage 2 is a complete `50×50` map. The Healer occupies the north-west hut center `(28,41)`. The north-east hut has a south-facing door `(35,39)`, a valid one-tile approach `(35,40)`, and a dirt center `(35,41)`. No map cell changes are required. `state_npcs.go` must add the eighth placement only after all merchant behavior is tested with injected state.

## Target Content Contract

Create `server/internal/content/merchant.go` with these public model shapes:

    type MerchantItemDefinition struct {
        ItemID          string
        PlayerBuyPrice  *int
        PlayerSellPrice *int
    }

    type MerchantDefinition struct {
        ID       string
        Greeting string
        Items    []MerchantItemDefinition
    }

    type MerchantRegistry struct {
        definitions map[string]MerchantDefinition
        merchantIDs  []string
    }

Provide:

    func NewMerchantRegistry(definitions []MerchantDefinition) (*MerchantRegistry, error)
    func (registry *MerchantRegistry) Get(id string) (MerchantDefinition, bool)
    func (registry *MerchantRegistry) All() []MerchantDefinition

Construction validates trimmed non-empty IDs and greeting text using existing content limits, a non-empty item list, known and unique item IDs, at least one price direction per item, and positive present prices. Do not accept zero as “disabled”; absence is represented by `nil`. Sort merchant IDs for deterministic `All` output while retaining each merchant's authored item order. Deep-copy item slices and both optional price pointers during construction and lookup.

Extend `contentDefinitions` with:

    merchants []MerchantDefinition

Extend `Registry` with:

    merchants *MerchantRegistry

Expose:

    func (registry *Registry) Merchants() *MerchantRegistry

Add `merchantDefinitions []MerchantDefinition` as the eighth and final argument to `NewRegistry`. Construct merchants before aggregate cross-reference validation and wrap errors as `merchant registry: ...`. Extend the merge helper, every test fixture constructor call, source membership tests, order-independence tests, duplicate tests, and defensive-copy tests for the eighth field.

Add:

    NPCInteractionTypeMerchant NPCInteractionType = "merchant"

to `server/internal/content/npc.go` and accept it in `valid()`. In `Registry.validateCrossReferences`, require every merchant NPC's `InteractionContentID` to resolve through `registry.merchants`. All other interaction branches remain unchanged.

Create `server/internal/content/merchant_content.go` with:

    NPCIDRookGuardShopKeeper      = "rookguard_shop_keeper"
    MerchantIDRookGuardShopKeeper = "rookguard_shop_keeper_merchant"

`merchantContent()` returns one `NPCDefinition` and one `MerchantDefinition`. The NPC fields are:

    NPCID:                NPCIDRookGuardShopKeeper
    Name:                 "Shop Keeper"
    BodyRadius:           0.35
    InteractionDistance:  1
    VisualID:             NPCIDRookGuardShopKeeper
    InteractionType:      NPCInteractionTypeMerchant
    InteractionContentID: MerchantIDRookGuardShopKeeper

Use this exact placeholder greeting:

    Buy what you need, or sell what you no longer need.

The source explicitly returns the ten catalog entries in the order listed under `Context and Orientation`, each with independent buy and sell pointers whose value is `1`. Add `merchantContent()` after `actionContent()` in `NewDefaultRegistry`.

The final production catalog counts are:

    quests:                 9
    NPCs:                   8
    quest dialogues:       35
    dialogue sets:          9
    dialogue groups:        5
    information dialogues: 1
    action dialogues:      1
    merchants:             1

At the end of Milestone 1, default immutable content contains eight NPC definitions but runtime initialization still places only seven NPCs. The unplaced Shop Keeper cannot be reached.

## Target Coin And Persistence Contract

Add this scalar to `world.RuntimePlayer` near inventory/equipment durable state:

    Coins int `json:"-"`

Use `json:"-"` because runtime players are copied internally and projected through explicit protocol types; do not accidentally expose coins through raw runtime serialization. Define one shared Go upper bound equal to PostgreSQL signed `integer` maximum, `2_147_483_647`, in the world or character domain and use it for runtime/save/trade validation. Valid coins satisfy:

    0 <= Coins <= 2_147_483_647

`BuildDevPlayer` and zero-value test players begin at zero without a special grant. `copyRuntimePlayer` needs no custom coin logic beyond its scalar copy. Add negative and above-maximum cases to runtime snapshot validation and persistence payload validation.

Create:

    supabase/migrations/20260725020000_rookguard_merchant_coins.sql

The migration:

1. Adds `public.characters.coins integer not null default 0`.
2. Adds a named check constraint requiring `coins >= 0`.
3. Revokes the current full-save overload from every role before dropping it.
4. Drops only the exact old `save_runtime_character_state` signature introduced by the 20260722130000 migration.
5. Recreates the complete function with `p_coins integer` immediately after `p_current_mana`.
6. Rejects `p_coins is null` or `p_coins < 0` as `invalid_character_snapshot`.
7. Writes `coins = p_coins` in the same `public.characters` update as HP, mana, progression, and other scalars.
8. Preserves every existing JSON collection validation, quest invariant, delete/insert order, transaction boundary, `security definer`, and `set search_path = public`.
9. Revokes execute from `public`, `anon`, and `authenticated` and grants execute only to `service_role`.

PostgreSQL itself rejects values above signed integer maximum before function execution. Go validates the same maximum before constructing the payload.

Update `server/internal/persistence/supabase_characters.go`:

- Add `Coins int` with JSON name `coins` to `characterRow`.
- Add `coins` to the explicit character select list.
- Copy the row value into `RuntimePlayer.Coins`.
- Add `Coins int` with JSON name `p_coins` to `saveRuntimeCharacterStatePayload`.
- Copy the runtime value into the payload after validation.
- Include coins in relevant load/save log summaries only if doing so does not expose sensitive details unnecessarily; exact balances need not be logged.

Update `server/internal/persistence/supabase_characters_test.go` to prove a nonzero loaded balance, a nonzero emitted `p_coins`, zero default behavior, and negative/above-bound rejection without filtering or mutation.

Update the existing full-save pgTAP file for the new exact signature and argument order. Add focused assertions in:

    supabase/tests/20260725020000_rookguard_merchant_coins_test.sql

The focused test proves the column exists with default zero and not-null behavior, existing rows receive zero, the check constraint rejects a negative direct update, the old RPC overload is absent, exactly one new overload exists, only service role can execute it, a service-role save persists a positive coin value with inventory, and a negative `p_coins` call rolls back both coin and inventory changes. Adjust each test's pgTAP plan count exactly.

The migration is a coordinated development cutover. Apply it before running a server binary that selects or saves coins. Do not attempt mixed old/new application and function signatures. For rollback, leaving the additive `coins` column in place is harmless, but the prior application requires restoration of the prior exact RPC signature before it can save again.

## Target Character Summary Presentation

Add:

    Coins int `json:"coins"`

to `protocol.CharacterSummaryResponse` and populate it in `BuildCharacterSummaryResponse`. Add `coins: number` to the TypeScript `CharacterSummaryResponse`. Do not add coins to Go or TypeScript `PlayerSnapshot`, world snapshots, player joined/moved messages, dev player response, or zone broadcasts.

In `client/src/game-new/ui/CharacterModal.ts`, replace the Inventory column's single `sectionTitle("Inventory")` node with a dedicated header container:

    Inventory                         Coins: 1,000

The left child is still an `h3` with exact text `Inventory`. The right child is a non-interactive text element with accessible label `Total coins: 1,000` and visible text `Coins: 1,000`. Add a deterministic `formatCoinAmount` helper using `Intl.NumberFormat("en-US", { maximumFractionDigits: 0 })` or an equivalent stable integer formatter; require `formatCoinAmount(0) == "0"` and `formatCoinAmount(1000) == "1,000"`. Do not change the existing generic item/combat `formatNumber`.

Style the header as a two-column row with the balance right-aligned and visually secondary but readable. On narrow screens it may wrap to a second line beneath `Inventory`; it must not overflow the Inventory column or shrink the item grid. Add pure formatter/header-state coverage without introducing a DOM emulation dependency, and verify the exact layout in the browser at desktop and narrow widths.

## Target Merchant Interaction And Wire Contract

Create `server/internal/protocol/merchant_messages.go`. Add these projection types:

    type MerchantCatalogItemPayload struct {
        Definition      content.ItemDefinition `json:"definition"`
        PlayerBuyPrice  *int                   `json:"playerBuyPrice,omitempty"`
        PlayerSellPrice *int                   `json:"playerSellPrice,omitempty"`
    }

    type MerchantInteractionPayload struct {
        MerchantID string                       `json:"merchantId"`
        Greeting   string                       `json:"greeting"`
        Coins      int                          `json:"coins"`
        Items      []MerchantCatalogItemPayload `json:"items"`
        Inventory  []InventoryItemSummary       `json:"inventory"`
    }

Add:

    Merchant *MerchantInteractionPayload `json:"merchant,omitempty"`

to `NPCInteractionPayload`. For `type: "merchant"`, require Merchant to be non-nil and Dialogue, ActionDialogue, and Information to be nil. For every existing branch, require Merchant to be nil. TypeScript adds the matching discriminated branch:

    { type: "merchant"; merchant: MerchantInteraction }

Build the merchant payload only from a canonical `MerchantDefinition` and a copied authoritative player. Resolve every item through `GetItemDefinition`, preserve authored catalog order, deep-copy optional prices, require valid coins, and return full `BuildInventorySummary(player.Inventory)`. The browser may filter the Sell view by catalog entries with a sell price, but the server remains authoritative.

Refactor:

    interaction.Service.Interact(player, npc)
    interaction.Service.Resolve(npc, npcDefinition, player)

to accept the complete copied `world.RuntimePlayer` instead of a separate journal. Quest resolution passes `player.Quests` to its existing helper. The merchant branch looks up `registry.Merchants().Get(npcDefinition.InteractionContentID)` and returns the merchant payload. Update tests to put journals on the player. Keep `Validate` unchanged and keep `handleInteractNPC`'s sequence: validate, apply generic NPC interaction fact, re-read player, resolve. This ensures the merchant opening reflects quest-fact effects and the latest coins/inventory.

Define separate request payloads:

    type BuyFromMerchantPayload struct {
        RequestID string `json:"requestId"`
        NPCID     string `json:"npcId"`
        ItemID    string `json:"itemId"`
        Quantity  int    `json:"quantity"`
    }

    type SellToMerchantPayload struct {
        RequestID       string `json:"requestId"`
        NPCID           string `json:"npcId"`
        InventoryItemID string `json:"inventoryItemId"`
        Quantity        int    `json:"quantity"`
    }

The browser sends `buy_from_merchant` and `sell_to_merchant`. Neither contains `playerId`, price, merchant ID, item definition, coin balance, or expected result.

Use a shared direction on result messages:

    type MerchantTradeDirection string

    const (
        MerchantTradeDirectionBuy  MerchantTradeDirection = "buy"
        MerchantTradeDirectionSell MerchantTradeDirection = "sell"
    )

Define the success payload:

    type MerchantTradeSucceededPayload struct {
        RequestID  string                     `json:"requestId"`
        NPCID      string                     `json:"npcId"`
        MerchantID string                     `json:"merchantId"`
        Direction  MerchantTradeDirection     `json:"direction"`
        ItemID     string                     `json:"itemId"`
        Quantity   int                        `json:"quantity"`
        UnitPrice  int                        `json:"unitPrice"`
        TotalPrice int                        `json:"totalPrice"`
        Coins      int                        `json:"coins"`
        Inventory  []InventoryItemSummary     `json:"inventory"`
    }

and message type `merchant_trade_succeeded`. Define failure with request ID, NPC ID, direction when known, and stable reason, under `merchant_trade_failed`. Validate success builders: all IDs trimmed and bounded to 128 UTF-8 bytes, canonical direction, positive quantity/unit/total, `totalPrice == unitPrice * quantity` without overflow, valid balance, and a valid inventory summary.

Map failures to these exact public reasons:

    invalid_payload
    player_not_in_world
    npc_not_found
    trade_unavailable
    item_unavailable
    wrong_zone
    out_of_range
    player_dead
    insufficient_coins
    insufficient_quantity
    coin_limit

Malformed/blank/oversized fields, non-positive quantity, and multiplication outside the supported range are `invalid_payload`. A missing runtime NPC is `npc_not_found`. A non-merchant NPC, missing merchant registry/definition, or invalid internal direction is `trade_unavailable`. An unknown item, unlisted item, missing price direction, or unresolved inventory item definition is `item_unavailable`. Selling a valid stack with too little quantity is `insufficient_quantity`. Selling above the maximum supported balance is `coin_limit`.

Extend `ServerMessage` with exact TypeScript success/failure types; do not rely on the final `{ type: string }` escape branch for merchant behavior.

## Target Authoritative Transaction Contract

Create `server/internal/world/state_merchants.go` with:

    type MerchantTradeRequest struct {
        PlayerID       string
        NPCID          string
        Direction      protocol-free world direction type
        ItemID         string
        InventoryItemID string
        Quantity       int
    }

Do not import the protocol package into world. Define the direction in `world` or `content` and convert it when building protocol messages.

Return:

    type MerchantTradeResult struct {
        PlayerID  string
        NPCID     string
        MerchantID string
        Direction MerchantTradeDirection
        ItemID    string
        Quantity  int
        UnitPrice int
        TotalPrice int
        Coins     int
        Inventory []character.InventoryItem
    }

Expose:

    func (s *State) TradeWithMerchant(
        request MerchantTradeRequest,
        registry *content.Registry,
    ) (MerchantTradeResult, error)

Use stable sentinel errors internally so transport can map the public reasons without string parsing. Validate and mutate while holding `State.mu` once:

1. Require non-nil state and merchant/NPC registries.
2. Resolve the player from `request.PlayerID`.
3. Resolve the runtime NPC and immutable NPC definition.
4. Require `NPCInteractionTypeMerchant` and resolve exactly the merchant named by `InteractionContentID`.
5. Require same non-empty zone and distance less than or equal to the definition's interaction distance.
6. Require `CurrentHP > 0`.
7. Require one valid request direction and exactly the relevant item identity field.
8. Require positive quantity and safe `int64` multiplication within the supported maximum.
9. For buy, resolve the catalog item and buy price, require enough coins, and prove the resulting stack quantity fits the database integer range.
10. For sell, resolve the inventory stack by instance ID, resolve its catalog entry and sell price, require sufficient stack quantity, and prove the resulting coin balance fits the maximum.
11. Only after every check succeeds, apply both sides of the transfer.
12. Return copied inventory and the new scalar balance.

Add `character.TakeInventoryItemQuantity(inventory, inventoryItemID, quantity)` or an equivalently named all-or-nothing helper. It returns the removed item with the requested quantity, changes no state when the stack is absent or insufficient, decrements a larger stack, and removes an exact stack. Make the existing `TakeInventoryItem` delegate with quantity one so equipment retains behavior and one removal implementation owns the invariants.

For buy, use the canonical item definition and existing stack behavior after overflow prevalidation. For sell, remove only the requested inventory quantity. Never inspect or mutate `PlayerEquipment`; equipped items are unsellable until the existing unequip path returns them to inventory.

Every error must leave a deep copy of the complete player unchanged: coins, inventory, equipment, HP, mana, progression, skills, magic, quests, targets, effects, cooldowns, and prepared spell. A success changes only coins and inventory. It emits no quest or skill action fact and invokes no persistence adapter.

Add `handleBuyFromMerchant` and `handleSellToMerchant` in a focused `server/internal/transport/websocket_merchants.go`. Both derive player identity only from `persistenceBinding`, construct the world request, map sentinel errors, build one validated success, and call `WriteJSON` only for the requester. Do not use `BroadcastJSON`, `WriteJSONToPlayer` loops, `character_refresh_required`, or the HTTP character summary as the trade acknowledgement.

## Target Client Shop Experience

Add TypeScript types for merchant catalog items, interaction state, trade requests, and results in `client/src/shared/types.ts`. Add `sendBuyFromMerchant` and `sendSellToMerchant` to `GameConnection`; neither method accepts a player ID or price.

Create `client/src/game-new/merchants/MerchantController.ts`. It owns:

- The active NPC snapshot and merchant interaction payload.
- Buy or Sell tab selection.
- Selected catalog item ID or inventory instance ID.
- A positive quantity reset to one when selection or direction changes.
- At most one pending trade.
- A monotonically increasing request sequence with IDs such as `merchant-trade-1`.
- A controller generation invalidating stale modal work.
- A ten-second timeout.
- Inline current success or recoverable failure text.

The controller opens from `NPCController.applyStarted` when the interaction discriminant is `merchant`. `NPCController` invalidates quest, action, and merchant generations appropriately so opening one interaction cannot leave a stale mutation handler from another. Opening a quest, information, or action dialogue closes any current Shop modal; opening a merchant closes conversation and information modals.

For a buy, the controller sends NPC ID, catalog item ID, selected quantity, and request ID. For a sell, it sends NPC ID, selected inventory instance ID, selected quantity, and request ID. Disable tabs, item selection, quantity controls, and the transaction button while pending so double clicks cannot create concurrent requests.

Correlate a success by request ID, active generation, NPC ID, merchant ID, direction, selected item identity, and expected quantity. On a correlated success, replace coins and inventory from the authoritative response, reconcile the selected stack, clamp/reset quantity to one, and show:

    Bought <Item Name> x<quantity> for <total> coin(s).

or:

    Sold <Item Name> x<quantity> for <total> coin(s).

Use grammatically correct singular/plural display but do not localize in this plan.

On `insufficient_coins`, `insufficient_quantity`, `item_unavailable`, or `coin_limit`, settle the pending request, retain the modal, and show a clear inline error. On `player_not_in_world`, `npc_not_found`, `trade_unavailable`, `wrong_zone`, `out_of_range`, or `player_dead`, settle, close the modal, and use `GameShell.setStatus` to require a new interaction.

On timeout, do not resend. Close the Shop modal, invalidate its generation, and display:

    Trade result was not confirmed. Speak with the Shop Keeper again before trading.

A late response after close is ignored for presentation. Reopening the Shop Keeper performs a new read-only `interact_npc` and receives the authoritative current coins and inventory. This is the explicit recovery mechanism while replay protection is deferred.

Create `client/src/game-new/ui/MerchantModal.ts`. It is a blocking accessible dialog with:

- Title `Shop Keeper`.
- The authored greeting.
- A prominent `Coins: <formatted amount>` balance.
- Buy and Sell tabs.
- A scrollable item-slot list reusing existing item image URLs and visual language.
- A details pane using existing item detail helpers plus unit price and owned quantity.
- A quantity stepper with decrement, value, and increment.
- One action button labeled with the direction and total, such as `Buy for 3 coins`.
- An inline status/error region.
- A close button.

The Buy tab lists catalog entries with `PlayerBuyPrice`. The Sell tab derives rows from current inventory whose item ID has `PlayerSellPrice`; unsupported or buy-only future items do not become actionable. The server still revalidates every selection. The decrement control stops at one. Sell increment stops at stack quantity. Buy increment stops at the current affordable quantity when price is positive; when coins are insufficient even for one, keep quantity one but disable the Buy button and show the insufficient balance. There is no inventory-capacity limit.

Add pure merchant view-model helpers and Vitest coverage for catalog order, buy/sell filtering, total calculation, affordability, stack maximum, quantity clamping, singular/plural messages, `1,000` formatting, and disabled states. Do not add jsdom solely for this plan.

Mount, bind, close, and destroy the modal through `GameShell`. Include it in `isBlockingInteractionOpen` so movement/tutorial ticks pause while the Shop is open. Make modal mutual exclusion explicit: Shop, conversation, and information panels cannot remain open over one another. Preserve existing Loot and Character Menu behavior; scene taps cannot reach the world through the modal overlay.

Construct and destroy `MerchantController` in `GameClient`, pass it into `NPCController`, and forward `merchant_trade_succeeded` and `merchant_trade_failed`. Ensure destruction cancels its timeout and makes late messages harmless.

## Target Placement, Visual, And Current Content

After Milestones 1–3 pass with an injected runtime merchant, add to `state_npcs.go`:

    RookGuardShopKeeperPosition = Position{X: 35, Y: 41}

and add the eighth default placement in `ZoneRookGuard2`.

Create `client/src/game-new/npcs/merchantNPCVisuals.ts` with this simple procedural style:

    visual ID: rookguard_shop_keeper
    fill:      0xa16207
    outline:   0x422006
    text:      #fef3c7
    label:     Shop Keeper

Integrate it as its own branch in `NPCSceneController`, beside rather than inside `actionNPCVisuals` or `instructorVisuals`. Preserve the unsupported magenta fallback. Add a focused visual lookup test.

Update the Crys topics in `server/internal/content/information_content.go` only when the Shop Keeper becomes live. Use these exact replacement texts:

For `people_and_services`:

    The village's instructors teach physical skills through quests, the Healer restores the health of living adventurers, and the Shop Keeper buys and sells equipment for coins. Speak with each one to learn what service or lesson they provide. As the trial expands, the Crystal may simulate scouts and other people who represent roles found in the outside world.

For `shops_and_equipment`:

    The Shop Keeper in the north-east village hut buys and sells equipment. Sell loot to earn coins, then spend those coins on any item in the current catalog. Open the Menu's Equipment tab to inspect your inventory and coin balance.

No dedicated Shop Keeper information topic or quest dialogue is added.

Update map and placement tests without changing either map JSON file. Rename the principal Stage 2 map test so it mentions the Shop Keeper. Continue proving `(35,41)` is walkable dirt, but stop calling it empty. Keep only the isolated northwest hut center `(2,47)` in empty-hut assertions. Require exactly eight runtime NPCs, the Shop Keeper's exact placement/body/zone, deterministic sorting, pairwise non-overlap, and the one-tile `(35,40)` approach. Retain every terrain count, reachability count, door, gap, lair, and collision assertion.

## Plan of Work

### Milestone 1: Establish merchant content without activating the Shop Keeper

Create the merchant definition types, validation, deep-copy helpers, deterministic registry, eighth aggregate field, new interaction type, cross-reference branch, constants, and `merchantContent()` described above. Extend `NewRegistry`, `NewDefaultRegistry`, `mergeContentDefinitions`, source tests, registry tests, all direct constructor calls, and test helpers.

Add focused `server/internal/content/merchant_test.go` coverage. Prove valid independent buy/sell optionality with at least one synthetic one-way entry; reject blank IDs/greeting, empty catalog, unknown/duplicate items, neither price, zero/negative prices, and duplicate merchant IDs. Prove sorted `All`, authored item order, deep defensive copies of slices and both price pointers, fresh production source calls, exact ten-item catalog membership/order/prices, missing merchant cross-reference rejection, wrong content ID rejection, reverse-source order equivalence, and canonical aggregate counts.

Do not add the Shop Keeper to `defaultNPCPlacements`, protocol payloads, client types, visuals, Crys current prose, or active map documentation yet. Existing runtime initialization must still create seven NPCs. A synthetic or content-only test may prove the new NPC definition, but no live player can interact with it.

Run Go formatting and the focused content tests. Run the content consumers to prove the eighth constructor argument was propagated. This is a safe checkpoint because production contains one unplaced immutable definition and no new durable or runtime behavior.

### Milestone 2: Add durable coins and Character Menu presentation

Add `RuntimePlayer.Coins`, its range validation, persistence row/payload mapping, explicit select field, save validation, and test coverage. Create the coin migration and pgTAP file, then update the existing full-save test for the new exact signature and value assertions.

Start the local Supabase stack, reset it so every migration applies in order, and run `supabase test db`. If Docker/Supabase startup fails for an environmental reason, record exact evidence in `Surprises & Discoveries` and continue other safe work, but do not mark the database portion complete until pgTAP passes.

Add coins to `CharacterSummaryResponse` in Go and TypeScript, populate the authenticated summary, and render the separate responsive Inventory header balance. Add focused protocol/HTTP assertions that the owner summary contains coins. Add a privacy regression that marshaled `PlayerSnapshot`, world snapshots for both owner and other players, join messages, and move messages contain no `coins` key.

Add pure formatting coverage for zero and thousands. Build the client and manually inspect a fixture or authenticated zero-balance character at desktop and narrow width: the Equipment tab must show `Inventory` and `Coins: 0`, not a combined overflowing heading.

Do not place the Shop Keeper or add trade commands. At this checkpoint, characters load/save zero or existing coins, the menu exposes the private balance, and all gameplay remains unchanged. Deployment requires the migration before this server version; local implementation must respect that cutover.

### Milestone 3: Implement authoritative merchant interaction and trading while unplaced

Add merchant interaction projection and the fourth NPC payload branch. Refactor the interaction service to accept a copied player, keeping quest behavior byte-for-byte equivalent. Add protocol validation and JSON-discrimination tests proving every branch contains exactly one payload and existing quest/information/action JSON remains unchanged except for the new union possibility.

Add the quantity-aware inventory helper and exhaustive character tests. Implement `TradeWithMerchant` and focused world tests using a synthetic/injected runtime Shop Keeper. Cover missing state/registry/player/NPC/definition, non-merchant NPC, wrong merchant reference, wrong zone, exact-range success, just-outside failure, dead player after opening, invalid direction/field combinations, zero/negative/huge quantity, multiplication overflow, unknown/unlisted items, direction without a configured price, insufficient coins, exact coins, multi-quantity buy, existing-stack buy, stack overflow, missing inventory instance, insufficient/exact/partial quantity sale, row removal, maximum coin balance, equipped-only item rejection, and catalog price use rather than client values. Every failure compares a deep before/after player; every success proves only coins and inventory changed.

Add the two WebSocket request handlers and requester-only response builders. Integration tests inject the runtime Shop Keeper because production placement is still absent. Prove malformed/oversized fields, unbound client, forged player identity impossibility, stale range/zone/death after initial interaction, price and quantity authority, stable error mapping, request correlation, no persistence call, no quest/skill fact from trades, ordinary talk fact from opening, and no message delivered to another player in the same or another zone.

Add TypeScript merchant types, connection senders, controller, pure view model, modal, shell lifecycle, NPC adapter, and GameClient forwarding. Test one-pending behavior, exact request fields, success correlation, mismatched/late response rejection, buy/sell state replacement, recoverable errors, authority-loss closure, send failure, timeout closure with exact message, no automatic retry, generation invalidation, destruction, quantity boundaries, filtering, and formatting.

Run focused Go race tests across content, character, world, interaction, protocol, and transport. Run all client tests, TypeScript, and the production build. At this checkpoint, complete merchant gameplay works with injected test state but the default world still contains seven NPCs, so production users cannot reach the unfinished presentation.

### Milestone 4: Activate the Shop Keeper and prove the complete gameplay

Add the position and eighth default placement, merchant visual, exact Crys replacements, map/placement assertion updates, and active architecture/development documentation. Do not modify either Stage 2 map JSON file or any monster/lair definition.

Update `docs/architecture.md` with the separate merchant registry and interaction branch, private coin boundary, atomic in-memory trade mutation, requester-only results, save-and-leave durability, eight-NPC Stage 2 population, unlimited-stock scope, and deferred replay/stock/quest systems. Update `docs/development.md` with the occupied north-east hut, coin migration deployment order, the Shop Keeper walkthrough, timeout refresh behavior, and save-and-leave persistence. Update README only if its current feature list becomes false or materially incomplete.

Run all automated gates listed below. Start the real server with its normal default registry and map; startup must construct one merchant definition and initialize eight non-overlapping NPCs before `/healthz` returns HTTP 200.

Complete the authenticated browser walkthrough. Record exact observations in `Progress` and `Artifacts and Notes`. This manual step must exercise zero coins, insufficient purchase, real monster loot, sale, purchase, quantity controls where inventory permits, Character Menu formatting, timeout/reopen behavior if safely reproducible without modifying the server, responsive layout, persistence, and unchanged Healer/action behavior.

## Concrete Steps

All paths and commands are relative to `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command changes directory explicitly.

Before each milestone:

    git status --short --branch

Expected before implementation begins:

    ## quests-npc
    ?? .agent/08-rookguard-stage2-shop-keeper-and-merchant-gameplay.md

Preserve any unrelated user changes that appear later. Never reset or overwrite them.

For Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/merchant.go internal/content/merchant_content.go internal/content/npc.go internal/content/registry.go internal/content/merchant_test.go internal/content/content_sources_test.go internal/content/registry_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/interaction ./internal/protocol ./internal/world ./internal/transport

Adjust the `gofmt` file list to the actual touched Go files. Expected: all listed packages pass and default runtime placement tests still report seven NPCs.

Audit the content seam:

    rg -n "MerchantDefinition|MerchantRegistry|merchantContent|NPCInteractionTypeMerchant|rookguard_shop_keeper" server/internal
    rg -n "NewRegistry\\(" server/internal

Expected: the model is in generic merchant content, the exact Shop Keeper literals are in `merchant_content.go`, every direct constructor has the eighth merchant argument, and there is no merchant placement or trade handler yet.

For Milestone 2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    supabase start
    supabase db reset
    supabase test db

Expected: every migration applies, every pgTAP file reports success, zero is the default coin balance, negative coins fail, and only the new service-role full-save signature exists. Applying the remote migration is a user-owned deployment operation; do not expose or request service-role secrets in the plan log.

Then:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/world/state_players.go internal/world/runtime_validation.go internal/world/runtime_validation_test.go internal/persistence/supabase_characters.go internal/persistence/supabase_characters_test.go internal/protocol/character_messages.go internal/protocol/snapshots.go internal/protocol/snapshots_test.go
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/world ./internal/persistence ./internal/protocol ./internal/transport

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    npm test
    npx tsc --noEmit
    npm run build

Expected: Go passes; the client test count increases from the 31-test baseline; TypeScript passes; Vite retains at most the known large-chunk warning.

Audit privacy:

    rg -n "Coins|coins|p_coins" server/internal supabase/migrations supabase/tests client/src
    rg -n "coins" server/internal/protocol/player_messages.go server/internal/protocol/world_messages.go

Expected: coins appear in runtime, persistence, authenticated summary, merchant preparation, and Character Menu code. The second command finds no coin field in shared player/world snapshot structures.

For Milestone 3:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/character/inventory.go internal/character/inventory_test.go internal/content/merchant.go internal/interaction/service.go internal/interaction/service_test.go internal/protocol/merchant_messages.go internal/protocol/npc_messages.go internal/protocol/npc_messages_test.go internal/world/state_merchants.go internal/world/state_merchants_test.go internal/transport/websocket.go internal/transport/websocket_merchants.go internal/transport/websocket_merchants_test.go
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/character ./internal/world ./internal/interaction ./internal/protocol ./internal/transport

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    npm test
    npx tsc --noEmit
    npm run build

Expected: all focused race packages pass; every client test/type/build gate passes; the production placement remains seven NPCs.

Audit command authority:

    rg -n "buy_from_merchant|sell_to_merchant|merchant_trade_succeeded|merchant_trade_failed" server/internal client/src
    rg -n "playerId|playerBuyPrice|playerSellPrice|unitPrice|totalPrice" client/src/game-new/merchants client/src/game-new/network/GameConnection.ts

Expected: outbound requests include no player ID or price. Prices appear only in server-authored interaction/success payloads and display state.

For Milestone 4:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/information_content.go internal/world/state_npcs.go internal/world/state_npcs_test.go internal/world/map_test.go
    gofmt -l cmd internal
    go vet ./...
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/content ./internal/character ./internal/interaction ./internal/magic ./internal/persistence ./internal/protocol ./internal/questflow ./internal/transport ./internal/world
    GOCACHE=/tmp/nahuin-go-cache go test -race ./internal/content ./internal/character ./internal/world ./internal/interaction ./internal/protocol ./internal/transport

Expected: formatting and vet produce no output and every non-combat package passes.

Run the full baseline comparison:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    GOCACHE=/tmp/nahuin-go-cache go test ./...

Expected until an unrelated combat fix lands: only the four action-six subtests under `TestEveryWeaponLessonCanReachCompletionThroughCombatFacts` fail. Any new failure is a merchant regression and must be fixed. Do not alter slime health, weapon balance, combat facts, or that unrelated test in this plan.

Run the client:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    npm test
    npx tsc --noEmit
    npm run build

Compare map copies even though this plan must not edit them:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

Expected: exit status zero and no output.

Inspect hygiene:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff --check
    git status --short
    git diff --stat
    git diff -- . ':(exclude).agent/00-rookguard-stage2-main-chamber.md' ':(exclude).agent/01-gameplay-interactions-registries-refactor.md' ':(exclude).agent/02-crys-information-dialogue-quest-one-completion.md' ':(exclude).agent/03-instructor-npcs-skill-learning-quests.md' ':(exclude).agent/04-rookguard-stage2-instructor-village.md' ':(exclude).agent/05-content-source-composition-refactor.md' ':(exclude).agent/06-rookguard-stage2-monster-lairs.md' ':(exclude).agent/07-rookguard-stage2-healer-and-map-expansion.md'

Expected: no whitespace errors; no map JSON, historical ExecPlan, unrelated combat, magic, monster, or quest-content changes.

Start the real server on an unused loopback port using the repository's normal environment procedure, then:

    curl -i http://127.0.0.1:<port>/healthz

Expected:

    HTTP/1.1 200 OK
    {"status":"ok"}

Startup logs or focused tests must prove eight runtime NPCs and one merchant registry definition.

## Validation and Acceptance

Content acceptance:

- The aggregate registry exposes one merchant definition and eight NPC definitions.
- The Shop Keeper NPC references the canonical merchant definition through `InteractionContentID`.
- Every current item ID appears exactly once in the authored order with buy and sell prices equal to one.
- Missing, duplicate, unknown, nil-direction, zero, and negative merchant content fails registry construction.
- Registry/source callers cannot mutate installed or later definitions.
- Existing quest, information, and action-dialogue registries retain their exact semantics.

Currency and persistence acceptance:

- New and migrated characters have zero coins.
- A valid runtime player may have any coin balance from zero through `2_147_483_647`.
- Negative or above-bound runtime/save state fails before persistence.
- Supabase rejects negative direct values and negative RPC input.
- The new full-save RPC remains service-role-only and atomically saves coins with inventory and all prior state.
- A failed save reattaches the exact runtime player including coins.
- Reconnect after confirmed save-and-leave loads the saved balance.
- Unexpected disconnect retains the documented unsaved-progress loss behavior.

Privacy acceptance:

- The authenticated Character Summary contains `coins`.
- Merchant interaction and trade responses contain the requester's coins.
- Owner/other-player world snapshots, join/move messages, and zone broadcasts do not contain `coins`.
- Trade responses are not observable by another player in the same zone.

Transaction acceptance:

- Buy and sell use the immutable merchant price, never client-authored values.
- A zero-coin player cannot buy.
- Selling one looted item removes exactly one unit and adds exactly one coin.
- Buying one item removes exactly one coin and adds exactly one unit.
- Quantity trades calculate `unit price × quantity` safely.
- Exact stack sales remove the row; partial sales decrement it.
- Existing-stack purchases increase one canonical stack.
- Equipped-only items cannot be sold.
- Moving away, changing zones, or dying after opening makes the trade fail without mutation.
- Every failure leaves the complete player unchanged.
- Every success changes only coins and inventory.
- Trades call no persistence adapter and emit no quest/skill action facts.
- Opening the Shop Keeper still emits the generic NPC interaction fact.

Client acceptance:

- Tapping the live Shop Keeper at `(35,41)` within one tile opens a blocking Shop modal.
- The modal displays the exact greeting, buy/sell tabs, all appropriate items, quantity controls, item details, total price, and current coins.
- The zero-coin Buy button is disabled or returns a clear insufficient-coins state without mutation.
- Only one trade may be pending.
- A correlated success replaces balance and inventory from the server response.
- A mismatched or stale message cannot mutate current modal state.
- A timeout sends no retry, closes the modal, displays the exact recovery message, and requires speaking again.
- `Inventory` remains the semantic Equipment-tab section heading and `Coins: 1,000` is separately right-aligned; on narrow screens the balance wraps without clipping the grid.
- The Shop modal and existing conversation/information modals are mutually exclusive.
- Existing Healer decline, heal, terminal confirmation, and zone-visible HP update remain unchanged.

World acceptance:

- Stage 2 initializes exactly eight canonical NPCs.
- The Shop Keeper is at `(35,41)`, on walkable dirt, radius `0.35`, in `rookguard_zone2`.
- `(35,40)` is a walkable adjacent approach exactly one unit away.
- The isolated northwest hut remains empty.
- All NPCs remain pairwise non-overlapping.
- Both map copies remain byte-identical and every existing terrain/reachability count remains unchanged.

Manual end-to-end walkthrough:

1. Apply the coin migration before starting the new server.
2. Enter an existing or new character and confirm the database/default runtime balance is zero.
3. Open Menu → Equipment. Confirm the Inventory header shows a separate `Coins: 0`.
4. Enter the north-east hut through `(35,39)`, approach `(35,41)`, and open `Shop Keeper`.
5. Confirm all ten catalog items appear at one coin and the Shop balance is zero.
6. Attempt to buy one item. Confirm no item or coin mutation and a clear insufficient-coins result.
7. Kill a slime or wolf, loot at least one item, and return to the Shop Keeper.
8. Use Sell, select a looted inventory stack, keep quantity one, and sell. Confirm the stack decrements or disappears and balance becomes one.
9. Switch to Buy and buy a different item for one coin. Confirm balance returns to zero and the purchased item appears in inventory.
10. If a stack quantity greater than one is available, exercise increment/decrement and prove the displayed total and applied quantity agree. Do not manufacture database state merely for this optional manual branch; automated tests cover it.
11. Close the Shop and open Menu → Equipment. Confirm inventory matches and `Coins: 0` is formatted in the header. Use a development fixture or automated formatter assertion to prove `1000` displays as `1,000` if normal play does not reach that balance.
12. Take damage and verify the adjacent Healer behavior still works exactly as before.
13. Use save-and-leave, reconnect, reopen Menu and Shop Keeper, and confirm the final balance and inventory persist.
14. On desktop and a narrow viewport, verify the Shop modal is usable, scrollable, non-overflowing, keyboard/focus accessible, and blocks scene interaction.

## Idempotence and Recovery

Registry construction, content sources, payload projection, and runtime NPC initialization are deterministic and repeatable. The migration is intended to run once through Supabase migration tracking. Local recovery uses `supabase db reset`, not manual partial schema edits.

A trade is atomic in one live process but is intentionally not replay-idempotent. Request IDs correlate one response to one pending browser operation. The client never automatically retries. If the ten-second timeout fires, it closes the Shop and requires a new `interact_npc`; that read-only interaction reveals whether the earlier authoritative mutation was applied before another intent can be submitted.

If the WebSocket disconnects, current server cleanup removes the unsaved player and no trade is saved. Reconnecting reloads the last confirmed save-and-leave projection. This is consistent with all current runtime progress and is not repaired here.

If save-and-leave fails definitively, the server reattaches the exact detached player, including coins and inventory, so the user may retry. If the save result is indeterminate because the connection times out, retain the repository's existing warning not to overlap blind save retries.

If implementation stops after Milestone 1, the Shop Keeper exists only in immutable content and is unreachable. If it stops after Milestone 2, durable coins and the Character Menu balance work but remain zero without trades. If it stops after Milestone 3, full trading is tested with injected runtime state but production still has seven placed NPCs. Each is a safe checkpoint.

For deployment, apply `20260725020000_rookguard_merchant_coins.sql` before the corresponding server version. If the new application must be rolled back, keep the additive coin column but restore the previous full-save RPC signature and privileges from the prior migration before using the old server. Never leave public/browser execute privileges on either full-save function.

## Artifacts and Notes

Plan-authoring baseline:

    $ git status --short --branch
    ## quests-npc

    $ cd server && GOCACHE=/tmp/nahuin-go-cache go test ./...
    ...
    --- FAIL: TestEveryWeaponLessonCanReachCompletionThroughCombatFacts
        --- FAIL: .../rookguard_axe_fighting_initiation
        --- FAIL: .../rookguard_sword_fighting_initiation
        --- FAIL: .../rookguard_club_fighting_initiation
        --- FAIL: .../rookguard_distance_fighting_initiation
    all other packages: ok

    $ cd client && npm test
    Test Files  13 passed (13)
    Tests       31 passed (31)

    $ cd client && npm run build
    ✓ 814 modules transformed.
    ✓ built
    (!) Some chunks are larger than 500 kB after minification.

    $ supabase status
    failed to inspect container health: ... No such container: supabase_db_Nahuin-web

Append concise implementation transcripts here after each milestone: focused tests, pgTAP output, privacy JSON evidence, real server health, final catalog/placement counts, and authenticated walkthrough observations. Do not paste full noisy logs.

## Interfaces and Dependencies

No new Go module, npm package, runtime service, or external API is required. Use the existing Go standard library, Coder WebSocket package, TypeScript, Vitest, Pixi, Supabase CLI, PostgreSQL, and pgTAP setup.

The final stable content interfaces are:

    content.NewMerchantRegistry([]content.MerchantDefinition) (*content.MerchantRegistry, error)
    (*content.MerchantRegistry).Get(string) (content.MerchantDefinition, bool)
    (*content.MerchantRegistry).All() []content.MerchantDefinition
    (*content.Registry).Merchants() *content.MerchantRegistry

The final interaction interface is:

    interaction.Service.Interact(player world.RuntimePlayer, npc world.RuntimeNPC) (interaction.Result, error)
    interaction.Service.Resolve(npc world.RuntimeNPC, definition content.NPCDefinition, player world.RuntimePlayer) (interaction.Result, error)

The final world mutation interface is:

    (*world.State).TradeWithMerchant(
        request world.MerchantTradeRequest,
        registry *content.Registry,
    ) (world.MerchantTradeResult, error)

The final character inventory addition is:

    character.TakeInventoryItemQuantity(
        inventory *[]character.InventoryItem,
        inventoryItemID string,
        quantity int,
    ) (character.InventoryItem, bool)

The final WebSocket request types are:

    buy_from_merchant
    sell_to_merchant

The final response types are:

    merchant_trade_succeeded
    merchant_trade_failed

The final client components are:

    client/src/game-new/merchants/MerchantController.ts
    client/src/game-new/merchants/merchantViewModel.ts
    client/src/game-new/ui/MerchantModal.ts
    client/src/game-new/npcs/merchantNPCVisuals.ts

Keep domain direction types out of `protocol` dependencies in `world`. Keep persistence out of world trade mutation. Keep item prices out of `ItemDefinition`. Keep Shop rendering out of `NPCController`; that controller only dispatches the resolved interaction. Keep coin balances out of shared player snapshots.

Plan revision note (2026-07-25 01:55Z): Created the initial implementation-ready ExecPlan from the approved design: a dedicated merchant registry and `merchant` interaction, simple Shop Keeper at `(35,41)`, explicit ten-item one-coin catalog, zero-start private durable coins, save-and-leave persistence, atomic quantity buy/sell, inventory-only sales, separate responsive Shop modal, Equipment-tab coin balance, no quests or stock, and deferred replay protection. Recorded the current four-test combat baseline and stopped local Supabase condition. No application code, map data, migration, database record, active documentation, or test behavior was changed.
