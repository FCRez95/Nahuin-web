# Architecture

Nahuin is a realtime multiplayer RPG prototype. The architecture favors a server-authoritative model over a fully client-side game because the interesting work is not only rendering a character on a map, but preserving consistent shared state across movement, combat, loot, progression, and persistence.

This document describes the current implementation, not a future idealized system.

## System Shape

```mermaid
flowchart TD
  Client["Browser client\nTypeScript + Pixi.js"] -->|"WebSocket /ws\nJSON envelopes"| Server["Go game server"]
  Server -->|"world snapshots\nstate deltas\ncorrections\ncombat results"| Client
  Client -->|"Supabase Auth\ncharacter CRUD"| Supabase["Supabase"]
  Server -->|"REST/RPC with user access token"| Supabase
  Server --> Maps["JSON gameplay maps"]
  Server --> Content["Go content registries"]
  Client --> Assets["sprites, terrain, map JSON"]
```

The browser owns presentation and input. The Go process owns live game rules. Supabase owns durable account and character data.

## Runtime Components

### Browser Client

The client lives under `client/src`.

Responsibilities:

- Render the Pixi.js scene, terrain, players, monsters, loot, floating text, UI, and mobile controls.
- Capture keyboard, pointer, and touch joystick input.
- Move the local player optimistically for responsive feel.
- Send WebSocket messages such as `enter_world`, `player_position`, `select_target`, `pickup_loot`, `equip_item`, `create_spell`, and `spell_cast`.
- Apply server messages such as `world_snapshot`, `monster_state`, `player_moved`, `player_position_correction`, `attack_result`, `spell_result`, and loot/progression updates.
- Use Supabase JS for login, signup, character creation, character deletion, and first-login flags.

The client is not trusted for combat, inventory, loot, magic results, equipment changes, or final movement validity.

### Go Game Server

The server lives under `server/`.

Responsibilities:

- Accept WebSocket connections on `/ws`.
- Bind each connection to one character after `enter_world`.
- Reject duplicate active sessions for the same character.
- Load runtime character state from Supabase when persistence is configured.
- Hold live world state in memory in `world.State`.
- Validate movement against terrain, monsters, other online-zone players, dead-player state, and speed.
- Run a fixed game loop every 100 ms for monster movement, monster status effects, monster attacks, and player auto attacks.
- Process authoritative combat, spell, loot, equipment, magic progression, and zone-transition mutations.
- Broadcast updates to clients, usually scoped by zone.
- Save character runtime state to Supabase when `save_and_leave_world` succeeds.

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
- Row level security policies so authenticated users can read and mutate only their own character data.
- RPCs such as `save_runtime_character_state` and `mark_character_first_login_seen`.

Supabase is not used as the realtime world-state engine. It is the durable backing store for character state.

## Server-Authoritative Design

The server is authoritative for all gameplay outcomes that can affect shared state or durable character state.

Examples:

- A client can request a movement update, but the server decides whether it is valid.
- A client can select a target, but the server decides when attacks happen, whether range checks pass, how much damage is dealt, and whether loot drops.
- A client can request an item pickup, but the server mutates the loot container and player inventory.
- A client can request spell creation/casting, but the server validates magic paths, mana, cooldown, target state, effects, and progression.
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
| Monster AI | Renders monsters | Owns wander, chase, return, attacks |
| Combat | Shows target UI and effects | Owns attack timing, range, damage, death |
| Magic | Builds UI and sends requested path | Validates path, mana, cooldown, effects |
| Loot | Displays containers and modals | Owns drops, pickup, inventory mutation |
| Equipment | Sends equip/unequip requests | Owns equipment mutation and stat refresh |
| Persistence | Auth and character list via Supabase | Runtime load/save via Supabase token |

## Networking Model

The protocol uses JSON messages with a top-level `type` and optional `payload`.

Connection flow:

1. Client opens `/ws`.
2. Server sends `welcome`.
3. Client sends `enter_world`.
4. Server binds the WebSocket to the character, loads runtime state if configured, initializes monsters as needed, and sends `world_snapshot`.
5. Client applies the snapshot and starts normal gameplay message exchange.

Important inbound messages:

- `enter_world`
- `save_and_leave_world`
- `advance_rookguard_stage`
- `player_position`
- `select_target`
- `clear_target`
- `pickup_loot`
- `equip_item`
- `unequip_item`
- `spend_magic_specialization_point`
- `create_spell`
- `spell_cast`

Important outbound messages:

- `world_snapshot`
- `player_joined`
- `player_moved`
- `player_left`
- `player_position_correction`
- `monster_state`
- `attack_result`
- `monster_attack_result`
- `spell_created`
- `spell_creation_failed`
- `spell_result`
- `loot_container_spawned`
- `loot_container_updated`
- `loot_container_removed`
- `character_level_up`
- `skill_level_up`
- `character_refresh_required`

The client sends player position updates at most every 150 ms and only after a minimum movement distance. The server broadcasts accepted movement to other clients in the same online zone. Rejected movement produces a direct correction message to the moving client.

## Realtime State Synchronization

State sync is snapshot-plus-events:

- `world_snapshot` hydrates the client with current zone, local player, visible players, and monsters.
- Incremental messages update players, monsters, loot containers, combat effects, and progression.
- Full monster-state payloads are broadcast when monster movement or status effects change.
- Zone-scoped broadcasts reduce noise by sending most world events only to clients in the affected zone.
- RookGuard stage one is intentionally not an online-player zone, so players there do not see each other or collide with each other.

There is no event replay log, deterministic rollback, delta compression, binary protocol, or server reconciliation history yet. Those are productionization topics, not current implementation.

## Data Model

### Runtime State

`world.State` contains:

- `Players map[string]*RuntimePlayer`
- `Monsters map[string]*RuntimeMonster`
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
- equipment
- inventory
- selected target
- magic state and specialization points
- prepared spell
- active effects
- transient timestamps for attack, spell cooldown, and movement validation

### Monster State

`RuntimeMonster` includes:

- monster ID and type
- zone and position
- spawn position
- HP and state
- stats and body radius
- active effects
- attack and wander timestamps

### Persistent State

Supabase stores durable character records, skills, equipment, inventory, elemental marks, magic paths, learned magic marks, first-login state, and magic specialization points.

The current save strategy is explicit: the client sends `save_and_leave_world`, the server removes the player from live state, calls Supabase RPC `save_runtime_character_state`, and only then confirms the leave. If the save fails, the server restores the player to memory and reports failure.

This is reasonable for a prototype. It is not crash-safe enough for production.

## Zones And Visibility

The server loads multiple gameplay maps:

- `zone_1`
- `rookguard_zone1`
- `rookguard_zone2`

`rookguard_zone1` is treated as a private tutorial zone. It hides other players and ignores other-player collision. Other zones are online zones where visible player lists and movement broadcasts include other players.

This gives the first-login tutorial a controlled onboarding flow without introducing a separate tutorial server.

## Performance And Scaling Assumptions

Current assumptions:

- One Go process owns all active runtime state.
- The state mutex is acceptable for a small prototype.
- A 100 ms server tick is enough for monster AI, attacks, and effects.
- JSON WebSocket messages are acceptable for readability and iteration speed.
- Broadcasting full monster snapshots on monster-state changes is acceptable for small zones.
- Supabase saves happen on explicit exit, not every tick.

Scaling risks:

- One process cannot horizontally scale shared zones without partitioning, sticky routing, or shared state infrastructure.
- A single state lock will become a bottleneck as player and monster counts grow.
- Full monster-state broadcasts waste bandwidth as zone populations and monster counts grow.
- There is no backpressure model for slow clients.
- There is no load shedding or per-client rate limiting.
- In-memory world state is lost on process crash.

## Security Model

Implemented security-relevant behavior:

- Supabase Auth is used for accounts and sessions.
- Supabase RLS restricts character data to the owning account.
- The server loads/saves character data using the player's access token.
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

Current observability is mostly plain logs and `/healthz`.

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
- Player movement validation: `server/internal/world/state_players.go`
- Monster movement: `server/internal/world/monster_movement.go`
- Combat: `server/internal/combat/`
- Magic: `server/internal/magic/`
- Supabase persistence: `server/internal/persistence/supabase_characters.go`
- Client connection: `client/src/game-new/network/GameConnection.ts`
- Client orchestration: `client/src/game-new/GameClient.ts`
- Shared TypeScript protocol types: `client/src/shared/types.ts`
