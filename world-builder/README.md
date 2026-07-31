# Nahuin World Builder

This directory contains the standalone, offline World Builder application. Its
current version is a repository-backed map and content-registry editor plus a
deterministic map-bundle exporter. Development mode saves edits back to the
World Builder's owned source snapshots. It does not require the game client,
game server, or Supabase.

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

The right inspector has two mutually exclusive sections. **Map tools** owns
terrain painting and expansion. **NPCs** disables terrain input and displays
the saved NPC definitions grouped as Quest Givers, Information, Actions, and
Merchants. Choose a definition and click a valid map cell to create a
cell-centered instance. Multiple placements may reference the same NPC
definition, each with its own placement ID. A new ID can be adjusted until its
first successful save; saved placement IDs are immutable.

In NPC mode, click a marker to inspect it and drag it to move it. Invalid drop
targets leave the original placement unchanged. Markers require serialized
walkable support for the NPC's complete body radius and cannot overlap another
NPC body circle. Remove placement deletes one instance, while **Reset NPC
placements on this map** restores only the selected zone's saved placement
baseline. Returning to Map tools dims the markers and restores the remembered
terrain tool and material. Middle-button and Space-plus-left-button panning
work in both modes.

Use the mouse wheel or toolbar buttons to zoom. Pan with the middle mouse
button, or hold Space while dragging with the left mouse button. Choose Fit to
restore the complete declared map view. Reset current map restores only the
selected map's last saved repository version after confirmation.

## Edit the content registry

The **Registry** section in the left catalog opens the saved NPCs, Items, or
Monsters without selecting an entry automatically. NPCs are grouped into
Quest Givers, Information, Actions, and Merchants; items are grouped into
Equipment, Consumables, and Ingredients; monsters are listed alphabetically.
Selecting a record opens a structured inspector rather than raw JSON.

NPC inspectors include the content owned by their fixed interaction:

- Quest givers include quests, requirements, rewards, lessons, dialogue sets,
  dialogue pages, choices, navigation, and actions.
- Information NPCs include their ordered topic hierarchy and dialogue text.
- Action NPCs include dialogue pages, choices, navigation, and actions.
- Merchants include greeting text and ordered inventory prices.

Item inspectors expose common fields and the fields belonging to their fixed
kind. Monster inspectors expose combat statistics, elemental affinities, and
ordered loot rows. Stable record IDs, NPC interaction bindings, and item kinds
are read-only in this slice. Nested controls can add, remove, and reorder
owned rows. Invalid drafts remain editable and show validation feedback, but
cannot be saved until the complete registry is valid.

**Reset selected entry** restores only the selected record and its owned
content to the last saved baseline. Map drafts and other registry entries are
left unchanged.

Choose **Save all changes** to atomically overwrite every dirty map under
`src/maps/data/` and, when changed, the complete normalized registry at
`src/registry/data/registry.json`, plus the complete placement snapshot at
`src/world/data/npc-placements.json` when placements changed. All affected
files are validated and staged before replacement; a failed transaction
leaves every draft and saved file unchanged. A successful save clears the
affected dirty indicators and makes the returned content the new Reset
baseline. Reloading or closing discards only unsaved draft changes, and the
browser warns first when any map, registry, or placement draft is dirty. Save
is available only under `pnpm dev`.

## Export a World Bundle

Choose **Export world bundle** in the left catalog. Export is available before
selecting a map and always includes exactly:

- `rookguard_zone1`
- `rookguard_zone2`
- `zone_1`

Export is disabled while any map draft is dirty. Once map changes are saved,
the exporter re-reads all three repository files rather than using drafts.
Registry and NPC placement drafts do not block export because World Bundle
schema v1 remains maps-only; the export panel makes those exclusions visible.
Registry and placement changes never enter the checksum payload or alter its
revision. The browser downloads `nahuin-world-<12 checksum characters>.json`;
export does not modify repository maps, registry content, or placements.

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

The preview at `http://127.0.0.1:5174` browses the maps, registry, and NPC
placements embedded by the latest build and can export those embedded maps.
Painting, expansion, registry editing, placement mutation, Reset, and Save are
disabled. Run `pnpm dev` for repository-backed authoring.

## Verify

```sh
pnpm test
pnpm run build
```

The maps, terrain images, registry snapshot, and NPC placement snapshot under
this directory are editor-owned. Saving changes only World Builder source
files; exporting downloads a map-only candidate, and installing that candidate at
`server/data/world/nahuin-world.json` is the explicit runtime publication
step. The game does not consume `src/registry/data/registry.json` yet.
It also does not consume `src/world/data/npc-placements.json`; runtime NPC
initialization remains hard-coded until a later World Bundle migration.
