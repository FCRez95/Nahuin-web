# Development

This guide covers the current local development workflow for the Nahuin prototype.

## Prerequisites

- Go 1.24.x
- Node.js
- pnpm
- A Supabase project if you want the normal auth and character persistence flow

The repo contains two independently runnable parts:

- `server/` - Go game server
- `client/` - Vite/Pixi browser client

## Environment Variables

### Server

The server reads:

```sh
ADDR=0.0.0.0:8080
SUPABASE_URL=...
SUPABASE_ANON_KEY=...
SUPABASE_SERVICE_ROLE_KEY=...
NAHUIN_VALIDATE_PLAYER_SPEED=true
```

Notes:

- `ADDR` defaults to `0.0.0.0:8080`.
- Supabase persistence is disabled when `SUPABASE_URL` and `SUPABASE_ANON_KEY` are missing.
- Quest acceptance is disabled when `SUPABASE_SERVICE_ROLE_KEY` is missing. This key is server-only; never put it in `client/.env.local` or a `VITE_` variable.
- `NAHUIN_VALIDATE_PLAYER_SPEED` defaults to true.
- The server also accepts `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` as fallback names for local convenience.

### Client

Create `client/.env.local` when using Supabase:

```sh
VITE_SUPABASE_URL=...
VITE_SUPABASE_ANON_KEY=...
```

The Vite proxy target can be overridden:

```sh
NAHUIN_SERVER_URL=http://localhost:8080
```

By default, the client proxies `/ws`, `/dev`, and `/healthz` to `http://localhost:8080`.

## Install Dependencies

Client dependencies:

```sh
cd client
pnpm install
```

Go dependencies are resolved by Go commands:

```sh
cd server
go test ./...
```

## Run Locally

Start the server from the `server` directory. This matters because the current entrypoint loads maps from relative paths like `data/maps/zone_1.json`.

```sh
cd server
go run ./cmd/game-server
```

In another terminal, start the client:

```sh
cd client
pnpm run dev
```

Open:

```text
http://localhost:5173
```

## Supabase Setup

Database changes live in `supabase/migrations`.

With the Supabase CLI:

```sh
supabase login
supabase link
supabase db push
```

Without the CLI, apply the SQL files through the Supabase dashboard SQL editor.

The current application flow expects Supabase configuration for login, signup, character creation, character selection, and entering the game from the UI. The server still has `/dev/player` support for development state creation, but the current browser router does not expose a polished no-auth demo route.

## Useful Endpoints

Server:

- `GET /healthz` - returns `{"status":"ok"}`.
- `GET /dev/player` - creates/adds a development player in memory and returns its summary.
- `GET /dev/player/character-summary?playerId=...` - returns the in-memory runtime character summary.
- `GET /ws` - WebSocket endpoint.

## Verification

Run Go tests:

```sh
cd server
go test ./...
```

Run the client production build:

```sh
cd client
pnpm run build
```

There are no committed frontend unit tests, browser automation tests, or load tests yet.

## Development Workflow Notes

- Keep gameplay authority on the server when adding mechanics that affect shared or durable state.
- Keep client-side movement responsive, but make server corrections explicit.
- Add or update shared TypeScript protocol types when message payloads change.
- Add Go tests for world-state rules, combat rules, persistence mapping, and transport edge cases.
- Apply Supabase migrations in order; they encode the durable shape expected by the Go persistence adapter and the client character screens.

## Troubleshooting

### Client Cannot Connect To WebSocket

- Confirm the Go server is running.
- Confirm Vite is proxying to the right `NAHUIN_SERVER_URL`.
- Check `/healthz` through the Vite dev server and directly on the Go server.

### Auth Page Says Supabase Env Is Missing

- Add `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` to `client/.env.local`.
- Restart the Vite dev server after changing env files.

### Enter World Fails

- Confirm the server has Supabase env vars when using the authenticated flow.
- Confirm the selected character belongs to the signed-in Supabase user.
- Check server logs for `enter_world failed`.
- Make sure only one browser tab/session is using the same character.

### Map Load Fails On Server Start

- Run `go run ./cmd/game-server` from inside `server/`.
- The current map paths are relative to the server working directory.

### Character Does Not Persist

- Use the in-game save-and-leave flow.
- Confirm `SUPABASE_URL` and `SUPABASE_ANON_KEY` are configured in the server environment.
- Check whether `save_and_leave_world_failed` is returned to the client.

## Repo Areas

- `client/src/game-new/` - gameplay client, Pixi scene, controllers, UI, networking.
- `client/src/auth/` - Supabase auth page and client setup.
- `client/src/characters/` - character CRUD and selection.
- `server/internal/transport/` - HTTP, WebSocket, game loop, message handlers.
- `server/internal/world/` - runtime world state, movement validation, maps, zones, loot.
- `server/internal/combat/` - attacks, spells in combat, status effects, magic progression rewards.
- `server/internal/magic/` - spell graph, validation, prepared spell building.
- `server/internal/persistence/` - Supabase character load/save adapter.
- `supabase/migrations/` - schema, RLS policies, RPCs.
