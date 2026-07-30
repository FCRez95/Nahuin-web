# Nahuin World Builder

This directory contains the standalone, offline World Builder application. Its
current version is a session-only tile editor for the three current Nahuin
maps. It does not require the game client, game server, Supabase, or any other
service.

## Requirements

- Node.js
- pnpm

## Run locally

```sh
pnpm install
pnpm run dev
```

Open `http://localhost:5174`.

The application starts without a selected map. Choose a map in the left panel
to create or resume its in-memory draft. Each map keeps an independent draft
while you switch between maps.

Choose one of the five terrain materials or Erase, then use:

- **Brush** to paint one cell with a click or paint continuously with a
  left-button drag.
- **Area** to preview and apply an inclusive rectangle with a left-button
  drag. A single click paints one cell. Escape cancels an active rectangle.
- **Erase** with either tool to delete serialized tiles and reveal void.

Terrain always applies its canonical walkability. Dirt, grass, and sand are
walkable; stone and water are not.

Use the width and height fields in the right panel to expand a map. Expansion
is grow-only: width adds void columns to the east, height adds void rows to the
north, and origin remains `(0,0)`. Painting never expands the map and cannot
write negative or out-of-bounds coordinates.

Use the mouse wheel or toolbar buttons to zoom. Pan with the middle mouse
button, or hold Space while dragging with the left mouse button. Choose Fit to
restore the complete declared map view. Reset current map restores only the
selected owned snapshot after confirmation.

Drafts are not saved. Reloading or closing the page discards every edit, and
the browser warns first when any draft is dirty. Saving, exporting, importing,
undo, redo, shrinking, and origin changes are intentionally deferred.

## Verify

```sh
pnpm test
pnpm run build
```

The maps and terrain images under this directory are editor-owned snapshots.
They are intentionally independent from the current copies used by the game
client and server. A later World Bundle implementation will replace this
temporary ownership model.
