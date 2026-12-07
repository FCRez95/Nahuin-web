# Nahuin

Nahuin is a browser-based real-time RPG prototype built to explore server-authoritative multiplayer game architecture. It is not a production product and should be read as technical proof: a playable slice for movement, combat, loot, character progression, magic composition, persistence, and realtime synchronization.

The core engineering question behind the project is: how much of a multiplayer RPG loop can be moved out of the browser and into an authoritative backend while still keeping the client responsive?

## What The Prototype Is

Nahuin currently implements a small online RPG loop:

1. A player signs in with Supabase Auth and creates a character.
2. New characters start in a RookGuard tutorial zone.
3. The player moves around a tile-based Pixi.js world.
4. The server validates movement against map walkability, monsters, players, death state, and speed limits.
5. The player selects monsters, auto-attacks, compose and casts spells, receives combat results, earns XP, and can collect loot.
6. Equipment, inventory, skills, character level, magic state, zone, HP, mana, and position are checkpointed to Supabase by autosave and final disconnect/leave snapshots.

The playable surface is intentionally small. The deeper proof is in the client/server split, realtime state model, and prototype-to-production thinking.

## Core Gameplay Loop

- Create or select a character.
- Enter the world over a WebSocket session.
- Receive a replace-all `world_snapshot` containing the local player, visible players, monsters, NPCs, quests, and current nonempty zone loot.
- Move locally for responsiveness while sending position updates to the server.
- Accept server corrections when movement violates world rules.
- Select a target, let server-side combat ticks resolve attacks, and receive combat result messages.
- Cast magic built from elemental and specialization marks.
- Pick up loot, equip items, and refresh character state.
- Save runtime character state before returning to the character screen.
- If the realtime session becomes unsafe, return through a blocking terminal dialog; a later manual entry constructs a completely new game session rather than reconnecting the old one.

## Tech Stack

- **Client:** TypeScript, Vite, Pixi.js, Supabase JS, browser WebSocket API, PWA assets.
- **Server:** Go, `github.com/coder/websocket`, in-memory authoritative world state, fixed game loop.
- **Persistence:** Supabase Postgres migrations, Supabase Auth, row level security, RPCs for controlled character state mutation.
- **Content:** One deterministic complete World Bundle is the private runtime
  source for maps, the full immutable gameplay registry, and monster-lair
  topology. NPC definitions are bundle-authoritative; NPC placement IDs match
  the bundle while their coordinates remain transitional until Stage 5.
- **World Builder:** Standalone TypeScript, Vite, and Pixi.js offline authoring tool with repository-backed map editing and deterministic map-bundle export.

## Architecture Summary

The Go server is authoritative for mutable world state. The browser renders the game, captures input, performs local movement for feel, and sends intent/state updates. The server owns combat, loot, equipment changes, magic creation/casting, zone transitions, movement validation, duplicate session protection, and persistence writes.

At a high level:

```mermaid
flowchart LR
  Browser["Pixi/Vite browser client"] -->|"WebSocket messages"| Server["Go game server"]
  Server -->|"snapshots, corrections, combat, loot"| Browser
  Server -->|"load/save character state"| Supabase["Supabase Auth + Postgres"]
  Browser -->|"auth, character CRUD"| Supabase
```

See [docs/architecture.md](docs/architecture.md) for the detailed boundaries, synchronization model, and scaling assumptions.

## What Is Implemented

- Supabase-backed account login, character creation, character deletion, and first-login tracking.
- Disposable WebSocket game sessions with one entry attempt per connection and one active session per character.
- Loot-complete zone snapshots, exact snapshot-before-event routing, and bounded semantic per-connection delivery.
- Normalized realtime projections: private self state, minimal public player state, complete authoritative monster and loot state, explicit removals, and state-free presentation events.
- World-assigned safe-integer entity revisions, revisioned tombstones, complete snapshot rebaselines, and per-kind/per-ID browser convergence for self, public players, monsters, and loot.
- Ordered, latest-state, and short-lived presentation lanes with per-entity coalescing, bounded fair scheduling, semantic bootstrap transfer, and process-wide logical obligation limits through socket-write completion.
- Shared six-tile world-cell broad phases for authoritative simulation plus connection-owned online-zone interest with camera-centered 13-tile entry, 15-tile exit hysteresis, and 16-tile presentation routing.
- Terminal browser teardown with one return-to-characters action and no automatic reconnect.
- RookGuard tutorial zones, including an isolated first tutorial zone and a second online tutorial stage.
- Startup-validated private World Bundle loading, a public checksummed map
  projection for the browser, and revision-gated entry.
- First-class NPC placement identity across world state, WebSocket commands,
  and client rendering, distinct from reusable NPC definition identity.
- Server-side movement validation for walkability, collisions, living/dead state, and speed.
- Client-side optimistic local movement with server correction messages.
- Seven bundle-authored stable-slot monster lairs with 151 process-owned
  monsters and per-population respawn delays, plus wander, chase, return,
  status effects, and attacks.
- Player target selection and server-ticked auto attacks.
- Skill-gated mixed-weapon dual wielding with independent main/off-hand stats, cadence, range, results, progression, and post-defense damage scaling; Training Sword is the first explicitly dual-slot weapon.
- Production Dual Wielding acquisition through Brother's Errand, its Dual Coin item reward, and a server-hidden lesson that atomically consumes the coin on acceptance.
- Spell preparation and casting for the currently implemented magic slice.
- Loot container creation, pickup, inventory, equipment, character refresh, XP, skill level, and character level events.
- Revisioned Supabase persistence with staggered autosave, bounded retries, abrupt-disconnect snapshots, save-and-leave acknowledgement, and graceful shutdown draining.
- Typed temporary refusal while an abrupt-disconnect snapshot is still being saved; a later manual attempt loads the covered state through fresh browser and server objects.
- Go tests around transport/session behavior, world state rules, map validation, persistence mapping, protocol snapshots, combat, and magic progression.

Realtime payload meaning is independent from delivery scheduling. `world_snapshot` establishes a complete revision baseline; `self_player_state`, `player_state`, `monster_state`, loot state, and explicit revisioned removals own replicated state; combat, spell, effect, death, and healing messages are render-only presentation; correlated results and character refreshes stay private; and `player_position_correction` is a narrow ordered repair. In online zones, dynamic authority is routed only to connections whose deterministic virtual camera holds the entity, and presentation is sent to viewers within 16 tiles of an event anchor. Private request IDs, prepared-spell details, cooldowns, character summaries, and quest journals are never broadcast.

The server assigns one positive JSON-safe revision under the world lock to every logical normalized mutation group and shares it across the changed projections and tombstones in that group. The browser remembers the newest revision separately for self players, public players, monsters, and loot, rejects older or equal authority, retains removal revisions, accepts a newer same-ID respawn, and replaces all four maps after a complete validated snapshot applies. Invalid revisions terminate the disposable session. The local player position remains prediction-owned after the baseline: ordinary self-state refreshes omit position, and rejected movement uses the revision-free correction path.

Outbound dispatches pass through a strict type/wire/intent catalog. Snapshots, lifecycle, visibility entry/exit, repairs, correlated results, and unknown messages remain ordered; complete state replaces only an older pending value for the same route-scoped entity; the private `character_refresh_required` invalidation coalesces independently of zone; and state-free presentation expires after a short TTL. A per-route/entity pre-outbox sequencer preserves entry, state, visibility-exit, re-entry, and tombstone order while every waiting candidate remains charged to the existing delivery budgets. A visibility exit is not an authoritative tombstone: it purges pending state, removes only the local projection, and forgets that browser revision baseline so a complete same-revision re-entry is valid. Aggregate, identifier-free delivery, interest, spatial-query, and avoided-fan-out evidence is available at `/debug/delivery-metrics`.

## What Is Planned Or Incomplete

- A production deployment pipeline.
- Durable world state beyond character save data.
- Automatic reconnect, replay, and resumable sessions.
- Durable recovery of a terminal conflicting branch after process restart.
- Load testing and capacity targets.
- Horizontal scaling or multi-zone sharding.
- Structured observability, metrics, tracing, and frontend error reporting.
- Hardened WebSocket origin checks, rate limits, abuse controls, and full input validation.
- A public demo mode that does not require Supabase credentials.
- Complete magic progression beyond the implemented slice.
- Two-handed weapons and hand-specific combat animations.
- Production-grade content tooling and admin workflows.

See [docs/productionization-plan.md](docs/productionization-plan.md) for the full gap analysis.

## Running Locally

Prerequisites:

- Go 1.26.11 or newer
- Node.js and pnpm
- Supabase project credentials if you want the normal auth/character flow

Start the server from the `server` directory so the default active World
Bundle path `data/world/nahuin-world.json` resolves correctly:

```sh
cd server
go run ./cmd/game-server
```

Start the client:

```sh
cd client
pnpm install
pnpm run dev
```

Then open `http://localhost:5173`.

The Vite dev server proxies `/ws`, `/world-bundle`, `/dev`, and `/healthz` to `http://localhost:8080` by default. Override that with `NAHUIN_SERVER_URL` when needed.

The standalone World Builder does not require the client, server, or Supabase:

```sh
cd world-builder
pnpm install
pnpm run dev
```

Open `http://127.0.0.1:5174`, then choose one of the three saved World Builder
maps. Save all changes before exporting the deterministic complete World
Bundle. To publish it locally, replace
`server/data/world/nahuin-world.json` with the export and restart the server:
**Save authoring content → Export complete bundle → replace active server
bundle → restart server**. The server keeps the complete artifact private and
serves a checksummed map projection to the browser.

For Supabase-backed gameplay, set these in `client/.env.local` and in the server environment:

```sh
VITE_SUPABASE_URL=...
VITE_SUPABASE_ANON_KEY=...
SUPABASE_URL=...
SUPABASE_ANON_KEY=...
SUPABASE_SERVICE_ROLE_KEY=...
```

The server starts authenticated persistent gameplay only when the URL, anonymous key, and server-only service-role key are all present. With none of them it runs in development-only mode; a partial set is a startup error. Never place `SUPABASE_SERVICE_ROLE_KEY` in `client/.env.local` or expose it through a `VITE_` variable.

More setup detail is in [docs/development.md](docs/development.md).

## Verification

Server tests:

```sh
cd server
go test ./...
```

Client tests and build:

```sh
cd client
pnpm test
pnpm run build
```

World Builder tests and build:

```sh
cd world-builder
pnpm test
pnpm run build
```

The repository has Vitest browser-unit tests and a deterministic 100-viewer
interest-routing fixture, but no credentialed end-to-end browser automation or
production-representative load harness.

## Repository Map

- `client/` - TypeScript/Pixi browser client, auth screens, character screens, game rendering, input, UI, networking.
- `server/` - Go authoritative game server, transport, world state, combat, magic, content, persistence adapters.
- `world-builder/` - Independent TypeScript/Pixi offline world-authoring application.
- `supabase/migrations/` - Postgres schema, RLS policies, character/magic persistence RPCs.
- `docs/magic-system.md` - Broader magic-system design notes.
- `docs/architecture.md` - Current runtime architecture and state synchronization.
- `docs/development.md` - Local development workflow.
- `docs/decisions.md` - Key architecture and product-engineering tradeoffs.
- `docs/productionization-plan.md` - Honest path from prototype to production-ready system.

## Known Limitations

This repository is a prototype. It does not claim production usage, real-user validation, uptime, capacity, or business metrics. The server keeps live world state in memory, checkpoints dirty character state through a bounded revisioned persistence coordinator, bounds semantic delivery per connection and process, accepts WebSocket origins broadly, and exposes debug counters rather than production observability. Entity revisions reset on process restart together with every disposable session, and the server keeps no replay log. Socket-write success is not a browser acknowledgement; there is no automatic replay or resume, inbound rate admission, distributed zone ownership, or measured production capacity. Spatial interest is in-memory and reconstructed after restart; its deterministic test reduction is correctness evidence, not a capacity claim. The logical delivery byte ceiling bounds per-recipient obligations, not exact Go heap: each concurrent monster aggregate may transiently allocate up to one maximum frame plus bounded metadata.

Those limitations are visible by design. The goal of this repo is to show the engineering shape of a realtime multiplayer system and the judgement required to move it toward production honestly.
