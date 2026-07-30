# Add session-only tile painting to the World Builder

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. This work builds on the checked-in standalone browser described by `.agent/19-world-builder-standalone-map-browser.md`, but this document restates the current behavior and every decision required for the editing slice.


## Purpose / Big Picture

After this work, a designer can run the independent World Builder at `http://localhost:5174`, choose any owned map, select a terrain or Erase, and change the map with either a continuous one-cell brush or an inclusive click-and-drag rectangle. The designer can also grow the map eastward or northward without inventing terrain in the new space. Each map keeps its own in-memory draft while the designer switches between maps, and Reset current map restores only the selected owned snapshot.

This remains a deliberately temporary authoring surface. Edits live only in the browser session, so there is no save, import, export, revision, game-runtime, server, or Supabase integration. The application must make that limitation visible and warn before a reload or close discards edited drafts.


## Progress

- [x] (2026-07-30 17:40Z) Reviewed `.agent/PLANS.MD`, ExecPlan 19, the current map catalog and validation, viewport geometry and Pixi renderer, application shell, styles, tests, and run documentation.
- [x] (2026-07-30 17:40Z) Recorded the agreed product decisions: continuous one-cell brush, inclusive drag rectangle, Erase as sparse void, explicit grow-only expansion, canonical terrain walkability, per-map session drafts, Reset current map, no arbitrary map-dimension cap, a 50,000-cell area-operation cap, no initially selected material, and a dirty reload warning.
- [x] (2026-07-30 17:50Z) Milestone 1: added pure terrain definitions, editable drafts, session isolation, gesture geometry, expansion validation, dynamic fit and coordinate conversion, with 57 total tests passing.
- [x] (2026-07-30 17:56Z) Milestone 2: added incremental Pixi tile updates, brush/area gestures, clipped area preview, adaptive visible-grid rendering, height-expansion repositioning, and map-specific zoom floors.
- [x] (2026-07-30 17:58Z) Milestone 3: added the editing toolbar, terrain/erase palette, live feedback, dirty markers, expansion/reset controls, unload protection, and updated run documentation.
- [x] (2026-07-30 18:02Z) Milestone 4: passed 57 Vitest tests, TypeScript and the Vite production build, `git diff --check`, and the desktop browser smoke walkthrough with no console warnings or errors.


## Surprises & Discoveries

- Observation: expanding map height changes every existing tile's Pixi `y` position even though its gameplay coordinate does not change.
  Evidence: `world-builder/src/viewport/geometry.ts::tilePixelPosition` computes display `y` as `(mapHeight - 1 - tile.y) * 64`. The renderer must therefore reposition existing sprites after northward expansion.

- Observation: the current grid renderer loops over every declared row and column.
  Evidence: `world-builder/src/renderer/MapViewport.ts::setMap` creates one line per `width` and `height`. Because this slice deliberately has no arbitrary dimension maximum, grid drawing must instead be bounded by the visible viewport and omitted when cells are too small to be useful.

- Observation: the existing 10% minimum zoom cannot fit an arbitrarily expanded sparse map.
  Evidence: `fitTransform` currently clamps its result to `MIN_ZOOM`. The new behavior must use the smaller of 10% and the current map's actual fit scale as its map-specific minimum.


## Decision Log

- Decision: represent each working map with coordinate-keyed base and current tile indexes rather than editing the loaded tile array.
  Rationale: coordinate replacement and sparse erasure become deterministic and cannot create duplicate serialized cells.
  Date/Author: 2026-07-30 / Codex and user.

- Decision: reset material selection whenever a map is selected, while keeping Brush as the selected tool.
  Rationale: an explicit material choice prevents an ordinary click immediately after navigation from modifying a draft.
  Date/Author: 2026-07-30 / Codex and user.

- Decision: reject an area larger than 50,000 cells atomically before enumerating or mutating it.
  Rationale: map dimensions remain unrestricted by a product maximum while one accidental drag cannot synchronously allocate an extreme number of sprites.
  Date/Author: 2026-07-30 / Codex and user.

- Decision: expansion changes only width and height, keeps origin `(0,0)`, adds east or north void, and never shrinks.
  Rationale: it preserves the game's non-negative bottom-left coordinate convention and makes every expansion direction explicit.
  Date/Author: 2026-07-30 / Codex and user.


## Outcomes & Retrospective

The standalone browser is now a session-only tile editor. Every owned map receives an independent draft; Brush and Area can paint canonical terrain or erase back to sparse void; declared bounds grow east and north; reset restores only the current snapshot; and dirty drafts are visible and protected by `beforeunload`.

The final browser walkthrough painted a single void cell, filled gaps during a fast brush drag, painted and erased the same 3-by-3 rectangle, expanded Stage 1 from 27-by-26 to 30-by-28 without adding tiles, resumed that draft after visiting Stage 2, and reset it to 209 tiles. A separate 300-by-200 expansion fitted at 3.21%; dragging its full 60,000-cell declaration was rejected atomically with the expected 50,000-cell message. All three maps loaded, material selection reset on each map selection, and the browser console remained empty.

The intended boundaries remain: there is no durable save/export, undo/redo, shrinking, origin movement, or independent walkability tool.


## Context and Orientation

The independent Vite application is rooted at `world-builder/`. `src/app/WorldBuilderApp.ts` builds the three-panel DOM, loads maps and terrain, manages asynchronous selection, and updates metadata. `src/maps/catalog.ts` lazily loads the three editor-owned JSON snapshots and validates them with `src/maps/validateMap.ts`. `src/maps/types.ts` defines `GameplayMap` and `MapTile`; a missing tile coordinate is already valid and renders as void.

`src/renderer/MapViewport.ts` owns one persistent Pixi application. It renders the selected map and implements wheel/button zoom plus middle-button or Space-and-left-button panning. `src/viewport/geometry.ts` contains browser-independent fit, zoom, pan, and vertical-coordinate conversion. Gameplay `x` increases rightward and gameplay `y` increases upward, while Pixi pixels start at the top-left.

An “owned snapshot” means the immutable map loaded from `world-builder/src/maps/data/`. A “draft” means a detached, memory-only working copy. “Erase” means deleting a coordinate from the draft; it does not paint a special tile. “Inclusive rectangle” means that both the pressed cell and released cell are included.


## Plan of Work

First add centralized terrain definitions with the five IDs, user-facing labels, texture paths, preview colors, and canonical walkability: dirt, grass, and sand are walkable; stone and water are not. Add an Erase paint material and Brush/Area tool types.

Create a pure draft module. A draft stores its base dimensions and tile index plus its current dimensions and tile index. Painting validates every coordinate against `0 <= x < width` and `0 <= y < height`, replaces terrain and walkability from the selected definition, or deletes the coordinate for Erase. It returns only coordinates whose rendered state changed. Dirty state compares current dimensions and per-cell values with the base, so repainting a cell back to its original value clears that difference. Deterministic serialization sorts tiles by `y`, then `x`.

Create pure gesture helpers for inclusive rectangle counts/enumeration and integer line rasterization. Count a rectangle before allocating its coordinates and reject more than 50,000 cells. Extend viewport geometry with screen-to-gameplay-cell conversion through the active transform and vertical flip. Strict conversion returns no cell outside declared bounds; clamped conversion is used only while extending an already-started area preview to a boundary.

Refactor `MapViewport` into persistent void, tile, grid, and preview layers. Index sprites by coordinate. Full `setMap` remains for selection and reset, while paint updates add, replace, or destroy only changed sprites. Expansion updates dimensions and bounds, repositions sprites after height growth, and fits the new declaration. Grid rendering draws only currently visible lines when a cell is large enough on screen, so work is proportional to viewport size rather than total map dimensions.

Add left-button editing without changing navigation precedence. Brush presses and drags dispatch rasterized cells and stop bridging after the pointer leaves map bounds. Area presses establish a start, pointer movement draws a clipped translucent preview, and release dispatches one rectangle. Pointer cancellation, Escape, selection/tool/material changes, reset, and expansion cancel unfinished gestures. Panning wins whenever the middle button is used or Space was held at left-button press.

Extend `WorldBuilderApp` with a draft cache keyed by zone ID, current tool and material, and viewport edit callbacks. A successful first load creates a draft only if that selection request is still current; later selections reuse the cached draft. Reset material selection on every selection. Paint callbacks mutate only the current draft, forward changed coordinates to Pixi, and refresh metadata and dirty markers.

Update the interface with Brush and Area controls, terrain swatches plus Erase, live editing feedback, dirty markers, grow-only width/height inputs, Apply Expansion, and confirmed Reset current map. Disable edit controls while no map is ready. Add a `beforeunload` listener only when at least one cached draft is dirty. Rewrite the README around session-only editing and its controls.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

After each pure-model milestone, run:

    cd world-builder
    pnpm test

After all implementation work, run:

    pnpm test
    pnpm run build
    pnpm run dev

The dev command must report a local Vite URL on port 5174. The final production build must complete without TypeScript or Vite errors.


## Validation and Acceptance

Automated tests must prove terrain defaults, erase/no-op behavior, stable serialization, dirty comparison, reset isolation, expansion validation, inclusive rectangle directions, fast brush interpolation, operation limits, strict and clamped screen-coordinate conversion, dynamic fit below 10%, and all pre-existing catalog/validation/navigation behavior.

For browser acceptance, open `http://localhost:5174` at a desktop viewport. The app starts empty and visibly session-only. Select each map and confirm no material begins selected. Paint with one click and a fast Brush drag; select Area and drag in multiple directions; select Erase and reveal void. Confirm metadata and dirty badges update. Switch away and back to see the draft preserved. Expand width and height, observe east/north void and a fitted view, then paint in the expanded bounds. Confirm a shrink attempt and an area over 50,000 cells show recoverable feedback without mutation. Reset one map and confirm other dirty drafts remain. Reload with a dirty map and confirm the browser warning appears. Panning, zooming, rapid selection, load-error recovery, and the desktop cutoff must remain functional.


## Idempotence and Recovery

All map changes are in memory, so implementation and validation never rewrite the owned JSON snapshots. Unit tests and builds are safe to repeat. A failed paint validation leaves the draft untouched. A failed selection leaves all previously created drafts intact and keeps the catalog usable. Reset current map is the only destructive editor action and requires confirmation; it reconstructs that draft from the already validated owned snapshot.


## Artifacts and Notes

Final automated evidence:

    Test Files  6 passed (6)
         Tests  57 passed (57)

    vite v7.2.4 building client environment for production...
    ✓ 688 modules transformed.
    ✓ built in 2.06s

The production artifact retained three lazy map chunks and the existing terrain assets. `git diff --check` reported no whitespace errors. The browser smoke result and oversized-operation evidence are summarized in `Outcomes & Retrospective`.


## Interfaces and Dependencies

Use only the existing TypeScript, Vite, Pixi.js, and Vitest dependencies. Do not add a state library, canvas library, backend, or persistence service.

The implementation must expose editor-owned equivalents of:

    type PaintMaterial = TerrainTileId | "erase";
    type EditTool = "brush" | "area";

    type TerrainDefinition = {
      tileId: TerrainTileId;
      displayName: string;
      texturePath: string;
      defaultWalkable: boolean;
      previewColor: number;
    };

The pure draft API must provide creation, painting, expansion, reset, dirty inspection, tile lookup/count, and deterministic `GameplayMap` serialization. The pure gesture API must provide line rasterization, inclusive rectangle count/enumeration, and the 50,000-cell constant. The viewport must accept the current tool/material and report edit requests without owning draft mutation. Game client and server interfaces remain unchanged.
