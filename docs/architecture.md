# Architecture

Nahuin is a realtime multiplayer RPG prototype. The architecture favors a server-authoritative model over a fully client-side game because the interesting work is not only rendering a character on a map, but preserving consistent shared state across movement, combat, loot, progression, and persistence.

This document describes the current implementation, not a future idealized system.

## System Shape

```mermaid
flowchart TD
  Client["Browser client\nTypeScript + Pixi.js"] -->|"WebSocket /ws\nJSON envelopes"| Server["Go game server"]
  Server -->|"world snapshots\nstate deltas\ncorrections\ncombat results"| Client
  Client -->|"Supabase Auth\ncharacter CRUD under RLS"| Supabase["Supabase"]
  Server -->|"token + RLS\nload and authorize"| Supabase
  Server -->|"service role\nfull save-and-leave snapshot"| Supabase
  Server --> Bundle["Private complete World Bundle v2"]
  Server -->|"GET /world-bundle\npublic map projection"| Client
  Bundle -->|"construct immutable definitions"| Content["Go content registries"]
  Content --> Server
  Client --> Assets["sprites and terrain textures"]
```

The browser owns presentation and input. The Go process owns live game rules. Supabase owns durable account and character data.

## Runtime Components

### Browser Client

The client lives under `client/src`.

Responsibilities:

- Render the Pixi.js scene, terrain, players, monsters, loot, floating text, UI, and mobile controls.
- Fetch and independently validate the public World Bundle map projection once
  before opening the WebSocket, then resolve every snapshot zone from its
  in-memory map registry.
- Capture keyboard, pointer, and touch joystick input.
- Move the local player optimistically for responsive feel.
- Send WebSocket messages such as `enter_world`, `player_position`, `interact_npc`, `perform_npc_action`, `perform_item_action`, `buy_from_merchant`, `sell_to_merchant`, `select_target`, `pickup_loot`, `create_spell`, and `spell_cast`.
- Apply complete baseline and entity projections such as `world_snapshot`, `self_player_state`, `player_state`, `monster_state`, `monster_removed`, and loot lifecycle messages separately from presentation, private results, and correction messages.
- Treat one `GameClient` and one `GameConnection` as disposable, one-shot objects. An unexpected close, socket error, invalid server JSON, or failed ordered message application destroys the complete game object graph before a standalone blocking terminal dialog is mounted.
- Offer exactly one terminal action: return to character selection without attempting save-and-leave or automatic reconnect. Normal route cleanup and successful navigation are expected closes and do not show that dialog.
- Use Supabase JS for login, signup, character creation, character deletion, and first-login flags.

The client is not trusted for combat, inventory, coins, merchant prices or results, loot, magic results, equipment changes, or final movement validity.

### Go Game Server

The server lives under `server/`.

Responsibilities:

- Accept WebSocket connections on `/ws`.
- Accept exactly one `enter_world` attempt per connection and bind a successful connection to one character.
- Load and validate the private complete World Bundle before listening,
  construct every gameplay map and content registry, generate the public map
  projection served at `/world-bundle`, and require the authoritative
  full-world revision on normal object-form entry.
- Reject duplicate active sessions for the same character.
- Load runtime character state from Supabase when persistence is configured.
- Hold live world state in memory in `world.State`.
- Explicitly install transitional NPC placement definitions, keyed by stable
  placement ID but retaining their current coordinates, then construct all
  bundle-authored monster lairs after maps, monster definitions, spawn terrain,
  and active/authored NPC collisions validate.
- Validate movement against terrain, monsters, other online-zone players, dead-player state, and speed.
- Run a fixed game loop every 150 ms for monster status effects, lair population reconciliation, monster movement, monster attacks, and player auto attacks.
- Process authoritative NPC interaction and action, merchant trade, quest, combat, spell, loot, item action, magic progression, and zone-transition mutations.
- Publish complete state projections and state-free visible presentation to the exact affected zone; publish correlated results and private refreshes only to the bound requester.
- Assign one process-lifetime JSON-safe entity revision under the world lock to each logical normalized mutation group, including exact revisioned removal tombstones.
- Keep gameplay delivery eligibility separate from world membership through inactive, bootstrapping, and active per-connection routes.
- Admit all direct and gameplay frames through one bounded connection-owned entry/byte budget and one sole writer.
- Advance a world-locked persistence revision for every accepted durable player mutation.
- Persist dirty players through one bounded coordinator for autosave, explicit leave, abrupt disconnect, online-conflict quarantine, and graceful shutdown.

The server currently runs as a single process with one in-memory world.

### Supabase

Supabase provides:

- Auth identities.
- `characters`.
- `character_skills`.
- `character_equipment`.
- `character_inventory`.
- `character_elemental_marks`.
- `character_magic_paths`.
- `character_learned_magic_marks`.
- `character_quests` and `character_quest_requirements`, including the accepted requirement count/order snapshot.
- Row level security policies so authenticated users can read and mutate only their own character data.
- Browser-appropriate RPCs such as `mark_character_first_login_seen`.
- The service-role-only versioned `save_runtime_character_state` RPC, which compares revision, expected base, process lineage, and canonical snapshot digest before replacing the complete durable character projection in one transaction. Historical quest-mutation RPCs remain physically present but their service-role execution is revoked.

Supabase is not used as the realtime world-state engine. It is the durable backing store for character state.

## Server-Authoritative Design

The server is authoritative for all gameplay outcomes that can affect shared state or durable character state.

Examples:

- A client can request a movement update, but the server decides whether it is valid.
- A client can select a target, but the server decides when attacks happen, whether range checks pass, how much damage is dealt, and whether loot drops.
- A dual-wielding client still selects only one target; the server snapshots main/off-hand stats, resolves each hand's cooldown, range, defense rolls, damage, progression, and result independently, and suppresses off hand when main hand kills.
- A client can request an item pickup, but the server mutates the loot container and player inventory.
- A client can request a merchant buy or sell by item identity and quantity, but the server derives the session player and immutable catalog price, revalidates the merchant and range, and mutates private coins and inventory atomically under the world lock.
- A client can request equip, unequip, or use through one correlated item action, but the server derives the bound player, canonical item category and effect, current maximum life, and every resulting inventory, equipment, and life mutation.
- A client can request spell creation/casting, but the server validates magic paths, mana, cooldown, target state, effects, and progression.
- A client can select an authored NPC action such as `heal`, but the server derives the bound player and authoritative maximum HP and revalidates the NPC, action ownership, zone, range, and living state in the same world lock that changes HP.
- A client can send a `playerId` in some payloads, but handlers use the player bound to the WebSocket session for sensitive actions.

This is important because the browser is a hostile environment in any real multiplayer game. Even in a prototype, the code demonstrates the boundary: the client may ask, but the server decides.

## Client/Server Boundary

| Concern | Client | Server |
| --- | --- | --- |
| Rendering | Owns Pixi scene and UI | Sends snapshots/results only |
| Input | Captures keyboard, pointer, touch | Receives intent/state messages |
| Local movement feel | Moves local player optimistically | Accepts or corrects position |
| Terrain collision | Mirrors map enough for local feel | Authoritative validation |
| Player collision | Applies rendered state | Authoritative in online zones |
| Monster AI and population | Renders the complete current roster | Owns spawn slots, respawn timing, wander, chase, return, attacks |
| Combat | Shows target UI and effects | Owns attack timing, range, damage, death |
| Magic | Builds UI and sends requested path | Validates path, mana, cooldown, effects |
| Loot | Displays containers and modals | Owns drops, pickup, inventory mutation |
| Items | Renders one Items tab and sends correlated equip/unequip/use intent | Owns atomic inventory, equipment, and fixed consumable effects |
| NPC interactions | Sends a placement ID and renders typed quest/information/action modals | Resolves the placed body, then its reusable NPC definition, content, and range |
| NPC actions | Sends request ID, placement ID, and canonical action ID | Revalidates ownership/player/placement/definition/zone/range and owns the mutation |
| Merchant trading | Sends request ID, placement ID, selected item identity, and quantity | Resolves the merchant through the placed NPC, derives the player and price, and atomically owns coin and inventory mutation |
| Quest progression | Sends interaction/accept/complete intent only | Derives requirements, validates, and rewards in live memory |
| Persistence | Auth, character CRUD, token/RLS reads | Token-backed load/authorization; one service-role save-and-leave snapshot |

## Networking Model

The protocol uses JSON messages with a top-level `type` and optional `payload`.

Connection flow:

1. Client opens `/ws`.
2. Server sends `welcome`.
3. Client sends `enter_world`.
4. Server authorizes, binds, loads, and reserves persistence ownership, then takes an exact detached zone cut. Global NPC and lair populations were initialized once during process startup; entry does not create or reset monsters.
5. The connection becomes bootstrapping. Matching post-cut work enters a writer-invisible semantic store where latest state can coalesce and presentation can expire. The server admits the complete `world_snapshot`, transfers every retained candidate behind its route barrier without changing reservation ownership or age, and only then marks that exact route generation active.
6. Client applies the snapshot as a baseline and the bounded application gate applies later messages in order.
7. Any entry failure is terminal for that socket: the server admits `enter_world_failed`, requests a writer-owned close, and stops the reader. A manual retry starts again at step 1 with fresh browser and server objects.

Each server `Client` owns a strictly monotonic route generation, but that number is only a connection-local bootstrap-attempt identifier. It is not the process-lifetime entity revision carried by normalized projections, is not sent on the wire, and may equal a generation used by another disposable client. Persistence revisions and outbox admission timestamps are separate again: none is used to order browser entity authority.

Terminal response handling separates reads from writes. A terminal handler stops its reader immediately so a pipelined command cannot be dispatched, while the independent sole writer drains already admitted responses before closing. Deferred cleanup has a bounded grace period; if the writer does not finish, cleanup aborts delivery and releases the remaining reservations without claiming the final response reached the browser.

Inbound handling is still one synchronous reader loop. There is no per-message inbound queue, command ID, replay-safe response journal, or rate-based admission policy; those remain later message-delivery work.

Important inbound messages:

- `enter_world`
- `save_and_leave_world`
- `advance_rookguard_stage`
- `accept_quest`
- `interact_npc`
- `perform_npc_action`
- `complete_quest`
- `player_position`
- `select_target`
- `clear_target`
- `pickup_loot`
- `perform_item_action`
- `spend_magic_specialization_point`
- `create_spell`
- `spell_cast`

Important outbound messages:

- `enter_world_failed`
- `world_snapshot`
- `self_player_state`
- `player_joined`
- `player_state`
- `player_left`
- `player_position_correction`
- `monster_state`
- `monster_removed`
- `attack_result`
- `monster_attack_result`
- `spell_created`
- `spell_creation_failed`
- `spell_result`
- `loot_container_spawned`
- `loot_container_updated`
- `loot_container_removed`
- `entity_visibility_exit`
- `character_level_up`
- `skill_level_up`
- `npc_interaction_started`
- `npc_action_succeeded`
- `npc_action_failed`
- `item_action_succeeded`
- `item_action_failed`
- `healing_applied`
- `quest_accepted`
- `quest_completed`
- `character_refresh_required`

The client sends player position updates at most every 150 ms and only after a minimum movement distance. The server publishes the mover's complete public projection to other clients in the same online zone. It does not echo ordinary accepted movement to the mover: local position remains prediction-owned. Rejected movement produces a direct, position-only correction that cannot overwrite unrelated self state.

Action dialogues are authored separately from quest dialogues even though both render through the same `ConversationModal`. Opening any NPC conversation uses `interact_npc` with a runtime `placementId`, performs the ordinary NPC-interaction quest fact with the placement's reusable definition `npcId`, and resolves a typed server-authored payload. Choosing an action sends a second `perform_npc_action` intent containing only a request ID, placement ID, and canonical action ID; it never contains a player ID, definition ID, HP amount, target HP, or spell.

`world.State.PerformNPCAction` repeats canonical action validity, authored ownership, runtime NPC, bound player, zone, range, and living-state checks under one state lock. The first action, `heal`, restores only missing HP to the calculated maximum. It is free, repeatable, succeeds with zero healing at full or above-maximum HP, and does not revive, restore mana, clear effects, or emit quest/skill facts. Nonzero healing advances the player's persistence revision under that lock but performs no database I/O in the gameplay handler. The requester receives the correlated action result and exact private refresh. The zone receives a state-free `healing_applied` presentation and the healed player's complete public state; zero healing emits neither. Autosave or a final lifecycle snapshot makes the resulting current HP durable.

Equip, unequip, and use share `perform_item_action`, with one request ID and an action-specific payload that contains no player ID or effect amount. The server validates and commits the complete candidate inventory/equipment/life change under one world lock. Off-hand weapons are admitted only when their immutable item definition explicitly permits `off_hand` and the runtime character has learned `dual_wielding`; the character helper, live action, runtime admission, and save projection all enforce the same invariant before mutation. Correlated success or failure and the Character Summary refresh remain private. A successful potion emits the same state-free `healing_applied` presentation used by NPC healing, plus complete self and public projections for their respective audiences. Inventory and request identity are never broadcast.

Player `attack_result` is state-free presentation and identifies `attackHand` as `main_hand` or `off_hand`. Normal attacks always report main hand. Active dual combat snapshots both final hand attacks and the Dual Wielding multiplier once per player tick, tries main before off, and emits a separate presentation for every hand that reaches a defense or damage roll. Each positive hand commits its own monster revision and applies its own native weapon-hit fact; a main-hand kill ends the pair so character XP, kill facts, and loot occur once. A hand on cooldown or outside its range does not prevent the other hand. Dodge, block, or zero final damage consumes only that hand's cooldown and grants no attack-skill XP.

## Realtime State Synchronization

Payload role and delivery class are separate concepts. Before recipient fan-out, a strict catalog verifies the concrete Go type, exact wire discriminator, semantic intent where one wire type has multiple meanings, and required entity fields. A recognized optimized message with mismatched facts fails; a genuinely unknown message conservatively remains ordered.

State sync is snapshot-plus-projections:

- `world_snapshot` replaces the current route baseline with the local player, camera-visible public players, monsters, and nonempty loot containers, plus every static NPC and the private quest journal. Each NPC carries a unique runtime `placementId` and reusable content `npcId`; the browser permits repeated definition IDs but rejects repeated placement IDs before scene mutation. It then replaces its self-player, public-player, monster, and loot revision maps after the scene and loot baseline apply.
- Snapshot loot is deeply detached and replace-all. The browser validates duplicate container IDs before any snapshot mutation, replaces rendered containers, and reconciles the selected container, selected item, and open loot modal before later incremental loot messages continue.
- `self_player_state` is the complete position-free realtime projection for the owner. It contains computed maximum resources, the equipment-adjusted pre-transient movement-speed basis, and the owner's visible active-effect facts. `player_state` is the minimal public projection used for remote rendering and collision.
- `monster_state` is complete per included monster and upsert-only. `monster_removed` is the only incremental removal signal. Authoritative monster storage is independent from render-view existence, so a dead or temporarily unrendered entity does not become an implicit deletion.
- Loot state messages are complete per container, and removal is explicit. Ordinary projection omission never means deletion.
- Every normalized self/public-player, monster, and loot upsert and every actual removal carries a positive revision no greater than `Number.MAX_SAFE_INTEGER`. The client accepts only a strictly newer revision for the same projection kind and identifier. A tombstone therefore dominates delayed old state, while a higher-revision same-ID upsert recreates the entity.
- Attack, spell, status-effect, death, and healing presentation carries its own render anchors and visual facts but cannot write player, monster, or loot authority. The browser presentation controllers expose render-only scene surfaces.
- Correlated action settlement, prepared-spell and cooldown state, Character Summary refreshes, quest journals, and personal level or skill cues are direct. Request identifiers and other private facts do not enter zone traffic.
- The gameplay HUD is event-driven: the world snapshot initializes it and complete self-state projections replace its realtime values. HTTP character summaries never replace scene or HUD state.
- Character and Magic panels may fetch a bearer-authenticated point-in-time summary. Each request obtains the current browser session token and updates only generation-checked panel-local state.
- Zone-scoped broadcasts reduce noise by sending most world events only to clients in the affected zone.
- RookGuard stage one is intentionally not an online-player zone, so players there do not see each other or collide with each other.

Online dynamic visibility is a second routing layer inside the zone boundary. A reusable grid divides every map into six-tile world cells. `world.State` owns an index of players, monsters, NPCs, and nonempty loot for simulation candidates and snapshot assembly; transport separately owns camera-center viewer cells, one visible set per exact connection route generation, and the reverse entity-to-holder relation. A cell lookup is only a broad phase. Simulation and delivery retain their exact squared-distance and gameplay predicates in tile units.

The browser stage is centered and capped at 956 by 440 logical CSS pixels, using 44 pixels per tile. Client and server apply the same clamped, post-clamp JavaScript-rounded camera transform with the player anchored at 50 percent horizontally and 58 percent vertically. Transport admits a nonholder at camera distance 13 tiles or less, retains a holder through 15 tiles, and routes state-free presentation to viewers within 16 tiles of any typed event anchor. Smaller actual viewports are nested inside this conservative virtual maximum.

Every dynamic entry is a complete ordered projection. Moving beyond the exit radius sends `entity_visibility_exit`, atomically purges pending latest state for that route/entity, removes the browser projection, closes selected-target or loot UI when relevant, and forgets only that kind-and-ID revision baseline. It is deliberately nonauthoritative and has no entity revision. A true death, despawn, disconnect, or zone departure still sends the existing revisioned tombstone only to current holders. Re-entering at 13 tiles may therefore send the same authoritative revision again.

A server-only route/entity visibility cycle and pre-outbox ticket sequence orders entry, ordinary state, visibility exit, re-entry, and removal before Stage 4’s unchanged FIFO. Tickets reserve local and global logical delivery capacity before waiting; route invalidation cancels them and releases reservations exactly once. Entity and camera revision watermarks reject stale geometry. Online target selection is exclusive across membership validation and world mutation, loot pickup requires current visible membership, and all existing exact action ranges remain authoritative.

Each connection has three bounded service lanes:

- Ordered work is a FIFO for snapshots, lifecycle, corrections, correlated results, control, diagnostics, and unknown messages. It is never replaced, expired, or silently reclaimed.
- Latest state stores one complete projection per route-scoped self/public-player/monster/loot key. A strictly newer revision replaces pending state while preserving its first-pending age and reservation identity. Stale state and byte-identical equal revisions are covered; a different equal-revision projection is a terminal invariant failure. The private `character_refresh_required` key is player-scoped rather than route-scoped and coalesces without an entity revision.
- Ephemeral work contains only state-free attack, monster-attack, spell, healing, character-level, and skill-level presentation. Its default TTL is 750 ms, it expires normally, and it is reclaimed before protected work is rejected.

The one socket writer serves these lanes with a checked configurable weighted cycle. The default `ordered, latest, ordered, latest, ephemeral` cycle gives ordered and latest work two opportunities each and presentation one opportunity without imposing global lifecycle priority. Empty or barrier-blocked lanes are skipped. Within the latest lane, ordinary `monster_state` is encoded and retained per monster, selection chooses an exact bounded subset, and the writer purely wraps those immutable fragments into the unchanged array envelope. Lair respawn deliberately uses the same wire type with an explicit ordered-lifecycle intent.

Lifecycle establishes a key-specific causal barrier by authoritative revision in both admission directions. Newer same-key state waits for every lower-revision lifecycle predecessor even when the state arrived first; state at or below a pending lifecycle revision is covered. Unrelated entity state remains eligible. A snapshot establishes a route-generation barrier for every post-cut state or cue, and the sole writer cannot select later work until the snapshot selection has completed successfully.

An exact initial or transition baseline is created under a short exclusive publication gate. Mutations that publish gameplay work use the shared side for mutation and publication. State committed before the cut is represented in the detached snapshot; matching work published after the cut enters a writer-invisible semantic bootstrap outbox. That store uses the same lanes, replacement, TTL, client budget, stable admission identities, and first-pending ages as the active outbox. Activation purges old-scope latest state and presentation but explicitly retains connection-private refresh and old ordered work, admits the snapshot, transfers bootstrap candidates behind its barrier without release/re-reserve, and then activates the route. A short-lived satisfied-barrier record handles a writer that completes the snapshot before transfer finalization.

Mutation methods return detached logical publication groups with their exact zone, private recipient, changed self/public/monster/loot projections, removals, presentation, and world-assigned version. Transport never reconstructs post-mutation authority from a later world lookup. One accepted action shares one revision across every changed normalized entity and tombstone, but its role-specific messages are still not an atomic browser transaction. Pending same-key state may coalesce before bandwidth; correlated and lifecycle order is preserved.

The world clock starts at one, never wraps, and is independent from persistence and routing counters. `EntityVersion.ChangedAtUnix` makes the projection of one entity revision stable across later encode time; active-effect expiration is an explicit newer mutation. Monster movement produces one detached group per changed zone/tick, with only changed monsters sharing that group revision. Lair deletion or respawn produces one ordered group per slot, so a stable-ID respawn is newer than its removal. One accepted zone transition shares a revision across the old-scope tombstone, destination player, owner snapshot, and destination public join. Persistence restoration assigns and returns an exact newer live player rather than republishing its pre-removal version.

Runtime validators reject inconsistent loaded player or snapshot facts before publication, and browser validators throw before applying malformed normalized authority. That failure terminalizes the application gate; the page destroys the old client and offers only return to character selection.

Active, bootstrap, detached, assembling, and socket-write-in-progress obligations share one per-client logical budget and one process-wide logical budget. Defaults are 256 entries/2 MiB per client and 8,192 entries/64 MiB globally, with ordered reserve and ephemeral sublimits. Shared immutable bytes are charged once per recipient because each slow connection is an independent obligation. Selection and transfer do not release a reservation; successful write, write or assembly failure, route invalidation, unregistration abort, or terminal cancellation releases it exactly once. `Client` owns the detached selection and active write cancel function so global pressure can retire even a connection whose only remaining obligation is blocked socket I/O.

Global protected admission failure is handled only after all outbox locks unwind. The server snapshots registered client obligations, selects the oldest first-pending obligation with monotonic registration order as the tie-break, expires and reclaims all stored ephemeral work from that connection, and retries. If pressure remains, a fresh snapshot verifies the victim still owes work, then terminally cancels that disposable connection and retries. Incoming ephemeral work drops instead of evicting protected work. The global byte count is a conservative logical ceiling, not an exact Go heap ceiling: each concurrent in-flight aggregate may temporarily add at most one `MaxFrameBytes` allocation plus bounded metadata, and concurrent aggregates are themselves bounded by the global entry limit.

Entity revisions reset on process restart, when every old session also terminates. There is no delivery acknowledgement, event replay log, deterministic rollback, delta compression, binary protocol, or server reconciliation history. Socket-write success does not prove browser application; the Stage 3 revision ledger remains the convergence defense for stale state already written before a newer update was pending.

## Data Model

### Runtime State

`world.State` contains:

- `Players map[string]*RuntimePlayer`
- `Monsters map[string]*RuntimeMonster`
- `MonsterLairs map[string]*RuntimeMonsterLair`
- `NPCs map[string]*RuntimeNPC`, keyed by unique placement ID; each value also
  carries its reusable registry definition ID
- `LootContainers map[string]*LootContainer`
- loaded gameplay maps by zone
- counters for generated loot container IDs

Access is protected by a mutex. Most gameplay mutations happen inside state methods or combat functions that lock the state while applying rules.

### Player State

`RuntimePlayer` includes:

- character identity and name
- zone and position
- HP and mana
- character level and XP
- skill progress
- accepted quest progress
- equipment
- inventory
- private non-negative coins
- selected target
- magic state and specialization points
- prepared spell
- active effects
- transient timestamps for attack, spell cooldown, and movement validation
- a separate runtime-only off-hand attack timestamp when dual wielding is active

### Item Catalog And Inventory

The aggregate `content.Registry` owns one immutable, validated twelve-item catalog: ten equipment definitions, Weak Health Potion, and Redvein Root. Each definition has common identity, name, description, and an `equipment`, `consumable`, or `ingredient` discriminator. Category-specific data is nested: equipment contains its equipment type, slots, level, combat values, weapon skill, and skill bonuses, while Weak Health Potion contains a fixed 25-life restoration amount. Weapon definitions may opt into main hand, off hand, or both; non-weapons retain one exact canonical slot. Training Sword is currently the only weapon that opts into both hands. Redvein Root is deliberately inert: wolves may drop it, but it has no use, recipe, or merchant entry.

Catalog construction deep-copies authored definitions, and reads return deep copies, so callers cannot mutate the installed authority through nested pointers or allowed-slot slices. Aggregate startup validation resolves quest grants, merchant entries, starter equipment, and the initial monster-loot table against that exact catalog. Equipment, combat, movement, healing, loot materialization, merchants, protocol projection, runtime validation, and persistence save validation receive the installed item registry explicitly rather than consulting package-global defaults.

Runtime inventory remains one unified stack collection for every item category. A stack stores only its current-session instance ID, canonical item ID, and positive quantity; names, descriptions, kinds, and category details are neither duplicated in memory nor persisted. Protocol projections resolve those fields from the installed catalog and fail closed if any stack references an unknown item instead of returning a partial inventory. Loot likewise carries the canonical projected definition without duplicating its name or equipment type. Additions are preflighted on detached candidates and enforce the PostgreSQL-compatible technical maximum of 2,147,483,647. Batch quest grants, purchases, loot pickup, and displaced equipment therefore either commit fully or leave all involved state unchanged.

There is no separate equipment, consumable, or ingredient bag and no gameplay capacity or weight limit. The Character Menu's Items tab keeps Equipment, Details, and Inventory columns. Details offers Equip for inventory equipment, Unequip for equipped items, Use for consumables, and explanatory no-action copy for ingredients. Weak Health Potion use restores the lesser of 25 and missing life, consumes exactly one unit, and rejects dead or full-life players without mutation. Food recovery, carry weight, alchemy and crafting, generalized consumable effects, and immutable aggregate ownership of authored loot tables remain deferred.

### Monster State

`RuntimeMonster` includes:

- monster ID and type
- zone and position
- spawn position
- HP and state
- stats and body radius
- active effects
- attack and wander timestamps
- server-only lair, respawn-location, and stable-slot ownership

### Monster Lairs

RookGuard Stage 2 has seven bundle-authored process-owned runtime lairs with 30
locations, 52 populations, and 151 durable spawn slots. The installed totals
are 36 slimes, 59 wolves, 21 rats, 10 orcs, and 25 trolls. Population size is
exactly its authored spawn-point count; there is no runtime cap. A slot's
stable ID and monster ID are
`lairId/locationId/populationId/spawnPointId`, so identity does not depend on
array position.

The 150 ms game loop performs one stable-ID lookup per slot. When it observes a
dead lair monster, it emits one revisioned removal group for that slot, removes
the corpse from the authoritative roster, clears player selections of that ID,
and starts that slot's authored population delay. At the deadline it recreates
one full-health monster at the authored spawn point with the same ID and
startup-copied registry statistics in a newer one-slot upsert group. The later
movement phase may move that respawn in its own still-newer changed-zone group
during the same outer tick. Runtime occupancy does not delay the due spawn; the
existing movement collision rule permits already-overlapping bodies to
separate.

Lairs, monsters, slots, and deadlines are not protocol fields and are not
persisted. Process restart reconstructs the full 151-monster population and
resets timers. Entering and changing zones never create or reset lairs. The
old fixed `zone_1` spawn list has been retired, so legacy `zone_1` and
`/dev/player` are intentionally monster-free until that test zone is rebuilt.

### Persistent State

Supabase stores durable character records including non-negative coins, skills, equipment, inventory, elemental marks, magic paths, learned magic marks, first-login state, magic specialization points, and quest journals. `dual_wielding` participates in both the `character_skills` table constraint and the current inner JSON replacement allowlist. The inner unversioned save remains revoked from every application role; only the service-role versioned wrapper can persist it through the normal revision, lineage, and digest gate.

Authenticated entry authorizes before claiming the character binding, revision-fences the multi-request Supabase load, reserves coordinator capacity before world visibility, initializes both world persistence watermarks from the loaded revision, and records `Client.PersistenceAuthorized` only after activation. Legacy string-form entry can render existing development state but cannot invoke character persistence.

Online quest and item-action state is memory-authoritative. Quest acceptance snapshots every canonical requirement ID, required count, and sequence index into `RuntimePlayer.Quests`. Movement, combat, and NPC interaction produce server-only action facts; the Go quest-flow layer validates and applies them under the existing world lock. Inventory-gated offers use the same canonical item-quantity rule in dialogue resolution and acceptance. New acceptance rechecks the inventory under the world lock, consumes configured reveal items from a detached candidate by item ID, and commits inventory plus journal together. Completion resolves its canonical definition from the complete registry and atomically applies item quantities, character XP, learned skills, and status. Acceptance and completion replays return canonical progress without repeating grants or consumption. Equip, unequip, potion use, loot pickup, and trading likewise change the live runtime player. Successful durable mutations advance one revision under the same lock; they never perform database I/O.

The Character Menu obtains a bearer-authorized point-in-time summary from the live `world.State` player every time it opens. This exposes current unsaved quests, skills, inventory, and coins without copying private coin balances into shared player snapshots or polling after ordinary progress. The requester-only Shop Keeper interaction and trade responses also carry the authoritative current balance and inventory. `skill_level_up` remains a lower-frequency exception: it identifies the changed skill and level, updates Running prediction immediately, and retains the existing Character/Magic summary refreshes.

The persistence coordinator polls online revision status on staggered 30-second phases, allows one in-flight save per player and four globally by default, coalesces to the newest complete snapshot, and retries transient failures with bounded exponential backoff and jitter. Explicit leave atomically removes the player and waits up to 25 seconds for its required revision; a live transient failure restores the exact snapshot and keeps the session active. Durable leave success admits its success response and then terminally closes the socket. Abrupt disconnect and graceful shutdown transfer the atomically removed final snapshot to the same coordinator.

If a fresh manual entry arrives while an abrupt-disconnect snapshot is still owned by Gate P, `ResolveBeforeEntry` refuses immediately. Only `ErrPersistencePending` maps to the optional stable wire code `persistence_pending`; a sealed or unavailable coordinator remains a generic terminal entry failure. The browser shows fixed “still saving” copy and returns to character selection without polling. Once the save is covered and the reservation reclaimed, a later manual attempt allocates a fresh `GameClient`, `GameConnection`, WebSocket, server `Client`, outbox, writer, route, and persistence ticket and loads the saved state.

Each save carries the immutable revision, the coordinator's expected database revision, a runtime-generation lineage UUID, and a SHA-256 digest of every persisted field, including durable quest and elemental-mark timestamps. PostgreSQL locks the character row and either applies, idempotently covers, or explicitly conflicts the snapshot. A delayed request therefore cannot overwrite a newer accepted revision. A permanent online conflict removes the player, closes the session, and retains a terminal in-process reservation rather than permitting knowingly non-durable play.

Gate P remains a single-authoritative-process design. The database fencing chooses one crash-overlapping branch but does not merge it, persist the losing in-memory branch, or provide distributed ownership leases. Resumable sessions, replay, and multi-process ownership remain later roadmap stages.

Dual Wielding has a production acquisition path. Brother's Errand awards one `dual_coin` and 25 character XP on completion. The dedicated Dual Wielding Instructor group returns a structurally inert refusal while the unaccepted player lacks that inventory item; eligible players receive the full hidden lesson offer. Acceptance consumes one coin atomically, and completing the lesson awards 25 character XP and learns `dual_wielding`. Registry startup requires each reveal-gated quest to own exactly one dedicated giver-linked set/group and one separate inert unavailable dialogue, preventing shared-offer metadata leakage. Inventory, both quest completions, and learned skill use the existing whole-character persistence snapshot. Two-handed weapon semantics and hand-specific client animations remain outside the current model.

## Zones And Visibility

The server loads one startup-only complete schema-v2 World Bundle whose map
section contains exactly:

- `zone_1`
- `rookguard_zone1`
- `rookguard_zone2`

Player visibility is classified explicitly and fails closed. `rookguard_zone1` is private/offline and hides other players and other-player collision. `rookguard_zone2` and `zone_1` are online and use camera-centered spatial interest for public players, monsters, loot, and presentation. An unknown zone does not silently become multiplayer-visible. Private-zone clients keep the complete existing monster, combat, and loot route after activation rather than acquiring connection interest state.

The active `rookguard_zone2` map is `180×120`. Its southwest Crystal chamber
and Stage 2 start connect to the authored village containing Crys, five
instructors, the Dual Wielding Instructor's Brother, the Healer, and the Shop
Keeper. Startup validates every transitional NPC placement, transition, lair
anchor, and monster spawn against the installed map. Lair/location anchors need only be
in-bounds metadata; each spawn must fit walkable terrain at radius `0.35`.
Missing zones and sparse, absent cells fail closed rather than borrowing
another zone's terrain.

The active artifact is `server/data/world/nahuin-world.json` by default, with
`NAHUIN_WORLD_BUNDLE_PATH` available for deployment-specific installation.
The server recomputes the complete artifact's SHA-256 content identity before
creating the HTTP listener. Maps, the complete registry, and monster-lair
topology are active runtime authorities. Authored NPC placements remain
dormant but participate in lair collision validation. The runtime's
transitional placement definitions already use the authored placement IDs,
while current hard-coded coordinates remain active until Stage 5. Placement
identity keys world bodies, spatial entries, snapshots, client views, and all
NPC-targeting commands; definition identity resolves names, visuals, collision
radii, dialogues, quests, actions, and merchants. The browser never
receives any private registry, placement, or lair section. It independently
validates a projection whose checksum covers
`schemaVersion`, the authoritative `worldRevision`, and maps, sends that
revision in `enter_world`, and treats a mismatch as a terminal incompatibility
that requires a fresh client from character selection. `zone_1` remains a
compatibility/development zone inside the bundle; it is not a separate runtime
file.

## Performance And Scaling Assumptions

Current assumptions:

- One Go process owns all active runtime state.
- The state mutex is acceptable for a small prototype.
- The 150 ms server cycle currently reconciles 151 stable bundle-authored
  slots. Spatial interest prevents an ordinary Stage 2 snapshot from receiving
  the full population; the installed hotspot test observes at most 20 initial
  monsters with the current camera geometry.
- JSON WebSocket messages are acceptable for readability and iteration speed.
- Complete changed-entity projections are camera-interest-routed within online zones and remain complete rather than delta encoded.
- Supabase runtime saves are staggered per dirty player and final lifecycle snapshot, not synchronously on each quest, movement, or combat mutation.
- Quest reward idempotence is guaranteed only inside this one authoritative process; distributed ownership and cross-process reconciliation are not implemented.

Scaling risks:

- One process cannot horizontally scale shared zones without partitioning, sticky routing, or shared state infrastructure.
- A single state lock will become a bottleneck as player and monster counts grow.
- The six-tile grids reduce candidate and recipient scans, but the single world lock and per-publication reconciliation still need representative production measurement.
- Per-connection and process-wide logical delivery obligations are bounded, same-key state coalesces, presentation expires, and oldest pressured connections are terminally shed. The defaults still need production load observation.
- Offline zones deliberately retain coarse routing, and there is no inbound command rate limiting.
- In-memory world state is lost on process crash.

## Security Model

Implemented security-relevant behavior:

- Supabase Auth is used for accounts and sessions.
- Supabase RLS restricts browser reads and permitted account/character operations to the owning account.
- The server loads and authorizes characters using the player's access token, while the complete save-and-leave write uses only the server-side service role.
- Service-role writes require a token-authenticated `PersistenceAuthorized` binding whose target, bound, loaded, and snapshot character IDs agree.
- `/dev/player/character-summary` validates bearer-token ownership before looking up live state; missing, malformed, expired, and other-owner tokens share a non-enumerating unauthorized response.
- Duplicate active sessions for the same character are rejected.
- Sensitive server handlers use the WebSocket-bound character rather than trusting payload `playerId` values.
- Movement speed validation is enabled by default through `NAHUIN_VALIDATE_PLAYER_SPEED`.

Known security gaps:

- WebSocket origin patterns currently allow `*`.
- There is no message rate limiting.
- Payload validation is basic JSON decoding plus domain checks, not a full schema validation layer.
- There is no abuse detection, moderation tooling, or audit trail.
- Anti-cheat is limited to server ownership plus movement validation.
- Production deployment must require HTTPS/WSS and careful secret handling.

## Observability

Current observability is mostly plain logs, `/healthz`, and fixed-cardinality debug endpoints. `/debug/persistence-metrics` reports persistence coordination. `/debug/delivery-metrics` reports actual socket writes plus aggregate current/peak logical obligations and in-flight work by class; admission, replacement, coverage/conflict, aggregation savings, expiry/reclaim/purge, scheduler, pressure, and active-write cancellation counters. Its `interest` section adds world-cell query totals, reconciliations, transitions, stale-plan rejections, sequencer waiters, nonvisible skips, purged state, presentation fan-out, initial dynamic population, and estimated zone-wide versus interest-routed recipient/byte totals. It exposes no player, connection, entity, route, key, payload, map, zone, or close-reason values. There are no production dashboards, traces, or frontend error reports.

Useful future signals:

- active connections
- players per zone
- tick duration and skipped ticks
- inbound/outbound message rate
- correction rate by reason
- combat and spell error rates
- Supabase load/save latency and failure rate
- WebSocket close reasons
- frontend runtime errors

## Implementation References

- Server entrypoint: `server/cmd/game-server/main.go`
- WebSocket transport: `server/internal/transport/websocket.go`
- Message handlers: `server/internal/transport/websocket_handlers.go`
- Game loop: `server/internal/transport/gameloop.go`
- Runtime state: `server/internal/world/state.go`
- Item actions: `server/internal/world/state_items.go`
- Player movement validation: `server/internal/world/state_players.go`
- Monster movement: `server/internal/world/monster_movement.go`
- Monster lairs: `server/internal/world/monster_lairs.go`
- Combat: `server/internal/combat/`
- Magic: `server/internal/magic/`
- Supabase persistence: `server/internal/persistence/supabase_characters.go`
- Quest loading: `server/internal/persistence/supabase_quests.go`
- Quest flow validation: `server/internal/questflow/service.go`
- Client connection: `client/src/game-new/network/GameConnection.ts`
- Client orchestration: `client/src/game-new/GameClient.ts`
- Quest client state: `client/src/game-new/quests/QuestController.ts`
- Monotonic progression merge: `client/src/game-new/progression/playerProgression.ts`
- Shared TypeScript protocol types: `client/src/shared/types.ts`
