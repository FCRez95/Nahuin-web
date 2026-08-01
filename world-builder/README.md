# Nahuin World Builder

This directory contains the standalone, offline World Builder application. Its
current version is a repository-backed map and content-registry editor plus a
deterministic complete-world exporter. Development mode saves edits back to the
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

The right inspector has three mutually exclusive sections. **Map tools** owns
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
work in every mode.

## Author monster lairs

Open **Monster Lairs** in the map inspector to create and edit the future
runtime spawn hierarchy:

```text
Monster lair
└── Respawn location
    └── Monster population
        └── Spawn point
```

Lair and respawn-location positions are organizational anchors. They make the
hierarchy visible and selectable on the map, but only population spawn points
represent future monster positions. Each population references a saved
monster definition, stores a positive respawn delay in milliseconds, and
derives its runtime maximum from its number of spawn points.

Choose **New lair** to open the per-map composer. Set a lair ID and anchor,
add at least one respawn location, add at least one population with a monster
selection, and place at least one spawn point. Composer work is transient and
does not activate the unload warning until **Create lair draft** commits the
complete valid hierarchy.

Selecting a saved or drafted lair exposes its complete hierarchy. Structured
controls add, remove, and reorder locations, populations, and spawn points.
Map buttons arm one operation at a time for setting anchors or placing spawn
points. Existing anchor and spawn markers can also be dragged. Escape, map or
section changes, and pointer cancellation cancel the active gesture.

Spawn points require serialized walkable terrain for the fixed `0.35` monster
body radius. Monster spawn circles may touch but cannot overlap one another or
NPC body circles. Lair and location anchors require only an in-bounds cell.
Terrain, map expansion, registry, NPC-placement, and lair changes recompute
these validations immediately. Invalid existing content stays editable for
repair, while an invalid map drop returns to its original position.

Saved lair and child IDs are immutable. New IDs may be adjusted until their
first successful save. **Reset selected lair** restores one hierarchy;
**Reset Monster Lairs on this map** restores every lair on the selected zone
without changing terrain, NPCs, registry drafts, or other maps.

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

Item inspectors expose common fields and the fields belonging to their kind.
Monster inspectors expose combat statistics, elemental affinities, and
ordered loot rows. Nested controls can add, remove, and reorder owned rows.
Invalid drafts remain editable and show validation feedback, but cannot be
saved until the complete registry is valid.

### Create and remove items and monsters

Use **New item** or **New monster** above the corresponding registry list.
The transient composer does not dirty the repository or activate the unload
warning. An item composer requires a unique lowercase-underscore ID and kind;
equipment additionally requires its equipment type, and weapons require a
trainable weapon skill. A monster composer requires only its unique ID.

Creating the draft opens the normal typed inspector. New items intentionally
start with empty, invalid name and description fields. Equipment, consumable,
and monster payloads receive conservative canonical defaults. Every new
monster also owns an empty loot table. A new ID—and a new item's kind—can be
changed until the first successful save. Provisional renames rewrite working
loot, merchant, quest, and monster-lair references after confirmation. A kind
change replaces only the kind-specific payload with its defaults. After save,
IDs and item kinds become immutable.

Deleting saved content never cascades. Item deletion is blocked by monster
loot, merchant inventory, quest acceptance items, reveal requirements, and
quest rewards. Monster deletion is blocked by monster-lair populations.
Every blocker shows its owner and repository path and can open the owning
monster, NPC, or lair when a navigation target exists. A monster's loot table
is owned by that monster and is removed or restored with it.

Confirmed saved deletions appear under **Pending deletions** and can be
restored until Save all changes succeeds. Their IDs stay reserved while
pending. Unsaved definitions use **Discard new item/monster** and need no
confirmation. Reset restores a saved entry to its repository baseline or
discards an unsaved entry.

**Reset selected entry** restores only the selected record and its owned
content to the last saved baseline. Map drafts and other registry entries are
left unchanged.

Choose **Save all changes** to atomically overwrite every dirty map under
`src/maps/data/` and, when changed, the complete normalized registry at
`src/registry/data/registry.json`, plus the complete placement snapshot at
`src/world/data/npc-placements.json` and monster-lair snapshot at
`src/world/data/monster-lairs.json` when those records changed. The prospective
maps, registry, NPC placements, and lairs are cross-validated before any file
is replaced. All affected files are staged in one transaction; a failure
restores every replaced file and leaves all drafts and baselines unchanged. A
successful save clears the affected dirty indicators and makes the returned
content the new Reset baseline. Reloading or closing discards only unsaved
draft changes, and the browser warns first when any authoring draft is dirty.
Save is available only under `pnpm dev`.

## Export a World Bundle

Choose **Export complete World Bundle** in the left catalog. Export is
available before selecting a map and contains the saved maps, registry, NPC
placements, and monster lairs. It always includes exactly these maps:

- `rookguard_zone1`
- `rookguard_zone2`
- `zone_1`

Complete export is disabled while any map, registry, NPC-placement, or
monster-lair draft is dirty. Choose **Save all changes** first. The exporter
then loads every saved document afresh through the repository bridge under
`pnpm dev`, or from the snapshots embedded by the latest production build
under `pnpm preview`. Draft objects and transient item, monster, or lair
composers cannot enter the artifact.

The complete version-two JSON contract is:

```ts
type WorldBundleV2 = {
  schemaVersion: 2;
  revision: string;
  checksum: string;
  maps: GameplayMap[];
  registry: ContentRegistryV1;
  npcPlacements: NPCPlacementSnapshotV1;
  monsterLairs: MonsterLairSnapshotV1;
};
```

The nested registry, placement, and lair documents retain their own
`schemaVersion: 1`. Maps are ordered lexicographically by zone ID and tiles
are ordered by `y`, then `x`. Registry records, placements, and lairs use
their established canonical ID ordering, while semantic child order such as
dialogue pages, merchant rows, loot rows, respawn locations, populations, and
spawn points is preserved. Sparse void remains absent.

A compact JSON payload containing `schemaVersion`, `maps`, `registry`,
`npcPlacements`, and `monsterLairs`, in that order, is hashed with SHA-256.
The full lowercase digest is stored as `sha256:<digest>`, the revision is
`world-<first 12 digest characters>`, and the downloaded filename is
`nahuin-world-<first 12 digest characters>.json`. The final file uses
two-space indentation and one trailing newline. It contains no timestamps, so
identical saved content produces identical bytes, checksum, revision, and
filename.

Export is read-only. It does not save drafts, advance Reset baselines, install
the bundle, or replace the editor-owned snapshots. World Builder cannot yet
import a downloaded bundle.

### Maps-only compatibility export for older builds

Older game builds accept the strict maps-only version-one contract:

```ts
type WorldBundleV1 = {
  schemaVersion: 1;
  revision: string;
  checksum: string;
  maps: GameplayMap[];
};
```

Use **Export legacy map bundle** only when maintaining one of those older
builds. The current game server accepts only the complete schema-v2 artifact.
This secondary action reads saved maps only and is blocked only by dirty map
drafts. Unsaved or saved registry, placement, and lair content cannot change
its bytes. It retains the original compact checksum payload containing only
`schemaVersion` and `maps`.

The checksum detects accidental content changes; it is not a cryptographic
signature. Terrain textures remain separate and tiles continue to reference
the five terrain IDs. The current runtime accepts the v2 envelope and activates
its maps, complete registry, and monster-lair topology. NPC definitions are
bundle-authoritative. The runtime already distinguishes each authored
`placementId` from its reusable definition `npcId` and its transitional
placement IDs match this export, while authored coordinates remain deferred
until Stage 5. The legacy
action can be removed once older builds no longer need it.

## Install the active game world

World content is startup-only. After finishing an edit:

1. Choose **Save all changes**.
2. Choose **Export complete World Bundle**.
3. Replace `server/data/world/nahuin-world.json` with the downloaded artifact.
4. Restart the game server.

The workflow is **Save authoring content → Export complete bundle → replace
active server bundle → restart server**. The current server validates the
complete v2 artifact before listening and exposes only a checksummed map
projection to the game client. There is no hot reload or automatic publish
step.

## Read-only production preview

After `pnpm run build`, run:

```sh
pnpm run preview
```

The preview at `http://127.0.0.1:5174` browses the maps, registry, NPC
placements, and monster lairs embedded by the latest build and can export
both the complete embedded world and the temporary maps-only v1 artifact.
Painting, expansion, registry editing, placement and lair mutation, Reset,
and Save are disabled. Run `pnpm dev` for repository-backed authoring.

## Verify

```sh
pnpm test
pnpm run build
```

The maps, terrain images, registry, NPC placements, and monster-lair snapshots
under this directory are editor-owned. Saving changes only World Builder
source files. Complete export downloads the schema-v2 artifact installed at
`server/data/world/nahuin-world.json`; legacy export exists only for older game
builds. The game consumes the exported maps, complete registry, and
monster-lair layouts. All authored spawn points activate without a population
cap, and their population delays and four-level IDs drive process-local
respawn. Authored NPC placements remain inactive until their migration stage,
so NPC coordinates are the only remaining transitional world section. Runtime
placement identity and the coordinated placement-targeting protocol are already
active.
