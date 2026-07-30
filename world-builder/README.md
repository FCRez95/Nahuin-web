# Nahuin World Builder

This directory contains the standalone, offline World Builder application. Its
current version is a repository-backed tile editor and deterministic
map-bundle exporter for the three current Nahuin maps. Development mode saves
edits back to the World Builder's repository map files. It does not require
the game client, game server, or Supabase.

## Requirements

- Node.js
- pnpm

## Run locally

```sh
pnpm install
pnpm run dev
```

Open `http://localhost:5174`.

The application starts without a selected map. Choose a saved repository map
in the left panel to create or resume its in-memory draft. Each map keeps an
independent draft while you switch between maps.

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
selected map's last saved repository version after confirmation.

Choose **Save all changes** to overwrite every dirty map under
`src/maps/data/`. A successful save clears dirty indicators and makes the
saved maps the new Reset baselines. Reloading or closing discards only unsaved
draft changes, and the browser warns first when any draft is dirty. Save is
available only under `pnpm dev`.

## Export a World Bundle

Choose **Export world bundle** in the left catalog. Export is available before
selecting a map and always includes exactly:

- `rookguard_zone1`
- `rookguard_zone2`
- `zone_1`

Export is disabled while any draft is dirty. Once all changes are saved, the
exporter re-reads all three repository files rather than using drafts. The
browser downloads `nahuin-world-<12 checksum characters>.json`; export does
not modify the repository maps.

The version-one JSON contract is:

```ts
type WorldBundleV1 = {
  schemaVersion: 1;
  revision: string;
  checksum: string;
  maps: GameplayMap[];
};
```

Maps are ordered lexicographically by zone ID and tiles are ordered by `y`,
then `x`. Sparse void remains absent. A compact JSON payload containing only
`schemaVersion` and `maps` is hashed with SHA-256; the full lower-case digest
is stored as `sha256:<digest>`, and the revision is
`world-<first 12 digest characters>`. The final file uses two-space
indentation and one trailing newline. There are no timestamps, so identical
map content creates identical JSON bytes, revision, checksum, and filename.

The checksum detects accidental content changes; it is not a cryptographic
signature. Terrain textures remain separate and tiles continue to reference
the five terrain IDs.

## Install the active game world

World content is startup-only. After finishing an edit:

1. Choose **Save all changes**.
2. Choose **Export world bundle**.
3. Replace `server/data/world/nahuin-world.json` with the downloaded artifact.
4. Restart the game server.

In short: **Save authoring maps → Export → replace active server bundle →
restart server**. The server validates the complete artifact before listening
and exposes those same validated bytes to the game client. There is no hot
reload or automatic publish step.

## Read-only production preview

After `pnpm run build`, run:

```sh
pnpm run preview
```

The preview at `http://127.0.0.1:5174` browses and exports the maps embedded by
the latest build. Painting, expansion, Reset, and Save are disabled. Run
`pnpm dev` for repository-backed authoring.

## Verify

```sh
pnpm test
pnpm run build
```

The maps and terrain images under this directory are editor-owned. Saving
changes only `world-builder/src/maps/data/`; exporting downloads a candidate,
and installing that candidate at `server/data/world/nahuin-world.json` is the
explicit runtime publication step.
