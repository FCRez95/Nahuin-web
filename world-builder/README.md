# Nahuin World Builder

This directory contains the standalone, offline World Builder application. Its
first version is a read-only browser for the three current Nahuin maps. It does
not require the game client, game server, Supabase, or any other service.

## Requirements

- Node.js
- pnpm

## Run locally

```sh
pnpm install
pnpm run dev
```

Open `http://localhost:5174`.

The application starts without a selected map. Choose a map in the left panel,
then use the mouse wheel or toolbar buttons to zoom. Pan with the middle mouse
button, or hold Space while dragging with the left mouse button. Choose Fit to
restore the complete map view.

## Verify

```sh
pnpm test
pnpm run build
```

The maps and terrain images under this directory are editor-owned snapshots.
They are intentionally independent from the current copies used by the game
client and server. A later World Bundle implementation will replace this
temporary ownership model.
