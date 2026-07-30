# Build the standalone World Builder map browser

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. The repository-root `nahuin-world-builder-roadmap.html` records the broader five-stage direction, but this plan restates every fact and decision required for this first implementation slice.


## Purpose / Big Picture

After this work, a designer can start a dedicated Nahuin World Builder application without running the game client, game server, or Supabase. The application opens as a desktop three-panel workspace. Its left panel lists the three current maps, its center displays the selected map with the same terrain images and coordinate orientation as the game, and its right panel reports the selected map's basic metadata. The map starts fitted to the available canvas and can be inspected with wheel or button zoom, a Fit command, and mouse-and-keyboard panning.

This is intentionally a read-only foundation. It proves that the standalone application can own and safely load the current maps before later plans add painting, walkability editing, resize operations, import, export, revisions, checksums, or game-runtime integration. A human can see the result by running the application at `http://localhost:5174`, selecting each map, and inspecting the full declared map bounds.


## Progress

- [x] (2026-07-30 16:31Z) Read `.agent/PLANS.MD`, the World Builder roadmap, the existing client and server map loaders, all current map files, the Pixi rendering and camera code, current terrain assets, and the client build/test configuration.
- [x] (2026-07-30 16:31Z) Agreed the slice boundary and product decisions: read-only browsing; an independent vanilla TypeScript, Vite, Pixi.js, and Vitest web application; editor-owned map and terrain copies; explicit map selection; fit plus pan/zoom; a three-panel layout; summary metadata; and desktop-first input.
- [x] (2026-07-30 16:31Z) Created this self-contained ExecPlan before application implementation.
- [x] (2026-07-30 16:39Z) Milestone 1: scaffolded the independent package, pinned the existing client toolchain versions, installed an independent lockfile, and copied and byte-compared all three maps and five terrain assets.
- [x] (2026-07-30 16:43Z) Milestone 2: implemented the typed validating lazy catalog, recoverable request ordering, persistent Pixi renderer, sparse void/grid presentation, three-panel workspace, empty/loading/error/ready states, and summary inspector.
- [x] (2026-07-30 16:45Z) Milestone 3: implemented pure fit, anchored zoom, pan, clamp, resize, and coordinate functions; connected wheel, toolbar, middle-button, and Space-drag input; and added the 1024-by-640 desktop boundary.
- [x] (2026-07-30 16:52Z) Milestone 4: passed 25 Vitest tests and the production build, byte-verified owned snapshots, documented the application, and browser-smoke-tested startup, all maps, sparse rendering, metadata, rapid switching, fit, wheel/button zoom, desktop cutoff, failed loading, recovery, and the production artifact with no console errors.


## Surprises & Discoveries

- Observation: the current maps do not all use a dense tile array.
  Evidence: `server/data/maps/rookguard_zone1.json` declares a 27-by-26 map but serializes 209 tiles. `rookguard_zone2.json` and `zone_1.json` serialize all 2,500 and 676 declared cells respectively. The browser must therefore display absent cells as void rather than inventing a terrain tile.

- Observation: current client and server map copies are byte-for-byte equal, but only one server test protects one pair.
  Evidence: `cmp` succeeds for all three current pairs, while `server/internal/world/map_test.go::TestRookGuardStageTwoMapMatchesClientCopy` covers only `rookguard_zone2.json`. This plan deliberately creates editor-owned snapshots and does not change either legacy runtime copy.

- Observation: the current game map type declares `originX` and `originY`, but neither runtime applies them to rendering or collision lookup.
  Evidence: `client/src/game-new/map/renderMap.ts` renders directly from `tile.x`, `tile.y`, and `map.height`; `server/internal/world/map.go` indexes direct tile coordinates. Every current map has origin `(0,0)`, so this browser rejects non-zero origins rather than claiming unsupported behavior.

- Observation: the 50-by-50 map is 3,200 by 3,200 pixels at the game's 64-pixel tile size.
  Evidence: `client/src/game-new/constants.ts` defines the tile size as 64 and `rookguard_zone2.json` declares 50 tiles per axis. A useful read-only browser therefore requires fit, pan, and zoom in its first version.

- Observation: all current map tiles use five terrain IDs with a single walkability convention.
  Evidence: the maps contain only `dirt`, `grass`, `sand`, `stone`, and `water`. Dirt, grass, and sand are walkable; stone and water are not. The browser still treats serialized `walkable` as authoritative and only uses a dimmed rendering treatment to expose that value.

- Observation: pnpm 11 rejects ignored dependency build scripts instead of merely warning.
  Evidence: the first install fetched all packages but exited with `ERR_PNPM_IGNORED_BUILDS` for esbuild. Adding the package-local `pnpm-workspace.yaml` with the same `allowBuilds.esbuild` policy already used by `client/`, then reinstalling the pinned dependency versions, completed successfully.

- Observation: a generic Vite source name can collide with an old stylesheet in a long-lived browser cache even when the new application code loads.
  Evidence: the first local browser view loaded `client/src/styles.css` for the editor's generic `/src/styles.css` module URL and rendered the World Builder DOM without its layout. Renaming the editor module to `world-builder/src/world-builder.css` produced the intended three-panel computed styles and production build. The production preview referenced its own hashed CSS and emitted no warnings or errors.

- Observation: a failed lazy import remains recoverable without reloading the application.
  Evidence: stopping a cold local Vite origin before selecting `rookguard_zone2` displayed `Could not load RookGuard Gateway Crystal — Stage 2`, kept all three catalog buttons enabled, disabled view controls, and cleared metadata. Restarting the origin and selecting `rookguard_zone1` changed the live status to `Map ready.` with the correct 27-by-26 and 209-tile metadata.


## Decision Log

- Decision: create an independent application under `world-builder/` rather than another route in `client/`.
  Rationale: the roadmap requires an offline tool that does not depend on the game applications. A separate package proves that boundary immediately and prevents Supabase, game routing, WebSocket, and service-worker concerns from entering the editor.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: use vanilla TypeScript, Vite, Pixi.js, and Vitest, matching the game client's current rendering toolchain without introducing a component framework.
  Rationale: Pixi already renders the same 64-pixel terrain textures and is suitable for later interactive map editing. Vanilla TypeScript keeps this first read-only slice small.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: copy the three server maps and five used terrain textures into the editor and treat them as editor-owned snapshots.
  Rationale: the user chose source independence over temporary deduplication. The later World Bundle migration will deliberately consolidate authored ownership; this slice must not change current client or server loading.
  Date/Author: 2026-07-30 / User.

- Decision: lazy-load one map module only after explicit selection.
  Rationale: the startup state should make map selection visible and establish the same loader boundary later editing and bundle work will use. It also provides meaningful loading, stale-request, and failure behavior even though the current files are small.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: preserve sparse maps and represent missing cells as visible void within the declared rectangular bounds.
  Rationale: synthesizing grass or any other tile would change authored content and hide an important property of `rookguard_zone1`.
  Date/Author: 2026-07-30 / Codex.

- Decision: use a three-panel desktop workspace with the map catalog on the left, Pixi viewport in the center, and read-only metadata on the right.
  Rationale: this is useful now and reserves stable surfaces for future palettes and object inspectors without requiring a later application-shell rewrite.
  Date/Author: 2026-07-30 / User.

- Decision: reserve ordinary left-click for future editing by panning only with middle-button drag or Space plus left-button drag.
  Rationale: changing the primary pointer meaning after painting is introduced would create avoidable interaction churn.
  Date/Author: 2026-07-30 / Codex.

- Decision: reject malformed maps with actionable recoverable errors instead of using the game client's unknown-terrain fallback.
  Rationale: an authoring tool must not silently display incorrect content. The catalog must remain usable after a failed selection.
  Date/Author: 2026-07-30 / Codex.

- Decision: make this application local-only and do not add Sites hosting metadata or deploy it.
  Rationale: the requested deliverable is an offline repository application run on port 5174, not a public or remotely hosted site.
  Date/Author: 2026-07-30 / User and Codex.


## Outcomes & Retrospective

The standalone World Builder map browser is complete. It owns exact initial snapshots of the three current maps and five terrain textures, starts without a selected map, and presents a polished three-panel desktop workspace. Every current map loads through its own lazy chunk, passes strict render-safety validation, displays the full declared bounds with correct vertical orientation, and updates metadata and view controls atomically. The sparse first RookGuard map visibly preserves its large void area instead of receiving synthesized terrain.

The pure geometry and validation seams kept Pixi and DOM behavior small and testable. All 25 tests pass, TypeScript and Vite produce the production artifact, every owned snapshot still matches its initial source, and the production browser preview loads `rookguard_zone2` with 2,500 tiles and no console warnings or errors. Live browser testing also proved explicit empty startup, rapid newest-selection wins, button and pointer-centered wheel zoom, Fit restoration, the desktop-only cutoff, and failed-import recovery. The browser automation surface could not hold a middle mouse button or Space key across a drag, so the pan gesture itself remains a short human smoke check; its input handlers are present and all pan/clamp mathematics are covered automatically.

No client, server, Supabase, persistence, bundle, checksum, revision, editing, or deployment behavior changed. The next plan can build map selection or painting on the reserved ordinary left-click while reusing `MapViewport`, the owned map types, and the three-panel inspector shell.


## Context and Orientation

Nahuin currently has two runnable applications. `client/` is a Vite and Pixi.js browser game, while `server/` is the authoritative Go game server. The server reads `server/data/maps/*.json` through `server/internal/world/map.go`; its entrypoint names each file explicitly in `server/cmd/game-server/main.go`. The client keeps separate copies in `client/public/maps/*.json` and fetches `/maps/{zoneId}.json` from `client/src/game-new/map/loadMap.ts`.

Each map JSON object has `zoneId`, positive integer `width` and `height`, integer `originX` and `originY`, and a `tiles` array. Each tile has integer `x` and `y`, string `tileId`, and boolean `walkable`. A sparse map omits cells from `tiles`; omission currently makes a cell unrendered on the client and non-walkable on the server. All current origins are zero. World `y` coordinates increase upward, while browser canvas `y` coordinates increase downward, so the existing client renders a tile at pixel `y = (map.height - 1 - tile.y) * 64`.

The new `world-builder/` directory is a third, independently runnable package. It owns its maps under `world-builder/src/maps/data/` so Vite can split dynamic JSON imports into lazy chunks. It owns its terrain PNG files under `world-builder/public/assets/terrain/`. These are intentional snapshots, not the final World Bundle. No file under `client/`, `server/`, or `supabase/` changes in this plan.

The viewport uses a Pixi world container. A transform consists of a uniform scale and pixel translations `x` and `y`. “Fit” means choosing the smaller available-width or available-height scale so the full declared rectangle is visible with padding, never initially enlarging above 100%. “Pointer-anchored zoom” means the map point under the mouse remains under the mouse while scale changes, except when clamping must center an axis whose scaled map is smaller than its viewport.


## Plan of Work

Milestone 1 creates `world-builder/package.json`, TypeScript and Vite configuration, the HTML entrypoint, base source structure, independent lockfile, and application documentation. Use the same dependency versions already proven by `client/package.json`: Pixi.js 8.14, TypeScript 5.9, Vite 7.2, and Vitest 4.1. Set the development server to strict port 5174 and add no proxy. Copy the three server JSON files and the five used client terrain images byte-for-byte. Verify the copied files before continuing. This milestone is complete when dependency installation succeeds and a minimal production build can resolve the owned assets and data.

Milestone 2 defines editor-owned `MapTile` and `GameplayMap` types, a fixed three-entry catalog, and a validating async loader. The loader must return detached typed values, allow omitted cells, and reject a catalog/JSON ID mismatch, invalid dimensions, non-zero origins, duplicate or out-of-bounds coordinates, non-boolean walkability, and tile IDs outside the five-texture catalog. Build the application shell with semantic buttons and status regions. Start with no selected map. On selection, show loading, start the map and texture promises, ignore stale completion using an incrementing request token, then update the canvas and metadata together. A failure clears ambiguous metadata, displays an actionable error, and leaves every catalog button available for recovery.

The Pixi renderer creates a persistent application and replaces only map display objects on selection. Draw the entire declared map rectangle with a dark void background, subtle cell grid, and clear boundary before adding terrain sprites. Place sprites with the game's inverted `y` convention. Use alpha 1 for walkable tiles and a clearly dimmer alpha for non-walkable tiles. Do not fill missing cells and do not substitute unknown textures. The empty, loading, error, and ready states are DOM overlays around the canvas so a rendering failure cannot make the application controls inaccessible.

Milestone 3 implements pure viewport functions separately from Pixi. `fitTransform` computes scale and centered translation with 32 pixels of padding and a 100% fit cap. `zoomAt` preserves an anchor point while clamping scale to 10–400%. `panBy` changes translation. `clampTransform` centers a scaled axis smaller than the viewport and otherwise prevents panning beyond the map's edges. A pure tile-position helper proves the vertical inversion.

Connect those functions to toolbar zoom-out, zoom-in, and Fit buttons; pointer-centered wheel zoom; middle-button drag; and Space plus left-button drag. Keep the map fitted through viewport changes until the user manually navigates. After manual navigation, preserve the current scale and clamp the map after resize. Update the inspector's zoom percentage after every transform. Prevent browser scrolling only while a viewport navigation gesture actually consumes wheel or Space input. Below a 1024-by-640 viewport, cover the workspace with a concise desktop-only notice rather than presenting a compressed editor.

Milestone 4 adds pure Vitest coverage for catalog order and map loading, every validation failure class, sparse-map acceptance, all current dimensions, fit limits, anchored zoom, panning, resize clamping, and vertical conversion. The browser smoke test begins on the empty prompt, selects all three maps, compares visible metadata with the source declarations, exercises controls, rapidly changes selection, simulates one failed lazy request, and proves recovery by selecting a healthy map. Finish by running tests and a production build and updating this plan with exact evidence.


## Concrete Steps

Work from `/Users/fabiorezende/Documents/gihub/Nahuin-web`.

Create the plan and application files, then install dependencies:

    cd world-builder
    pnpm install

Before modifying any owned snapshot, verify initial copies from the repository root:

    cmp server/data/maps/rookguard_zone1.json world-builder/src/maps/data/rookguard_zone1.json
    cmp server/data/maps/rookguard_zone2.json world-builder/src/maps/data/rookguard_zone2.json
    cmp server/data/maps/zone_1.json world-builder/src/maps/data/zone_1.json
    cmp client/public/assets/terrain/dirt.png world-builder/public/assets/terrain/dirt.png
    cmp client/public/assets/terrain/grass.png world-builder/public/assets/terrain/grass.png
    cmp client/public/assets/terrain/sand.png world-builder/public/assets/terrain/sand.png
    cmp client/public/assets/terrain/stone.png world-builder/public/assets/terrain/stone.png
    cmp client/public/assets/terrain/water.png world-builder/public/assets/terrain/water.png

Run automated checks from `world-builder/`:

    pnpm test
    pnpm run build

Both commands must exit zero. The test transcript must name passing catalog, validation, and viewport suites. The build must produce `world-builder/dist/index.html`, JavaScript/CSS assets, lazy map chunks, and the five terrain PNGs.

The completed automated transcript is:

    Test Files  3 passed (3)
         Tests  25 passed (25)

    vite v7.2.4 building client environment for production...
    ✓ 684 modules transformed.
    dist/assets/rookguard_zone1-....js
    dist/assets/rookguard_zone2-....js
    dist/assets/zone_1-....js
    ✓ built

For the human-visible acceptance test, keep this command running:

    pnpm run dev

Open `http://localhost:5174`. The first view must show three map choices and the selection prompt with no loaded map. Select each map and confirm its declared dimensions and tile count. Exercise zoom buttons, pointer-centered wheel zoom, middle-button drag, Space plus left-button drag, Fit, rapid switching, and viewport resize. Confirm a load failure is recoverable and that choosing a valid map afterward restores the ready state.


## Validation and Acceptance

Automated acceptance requires all new Vitest tests and the TypeScript/Vite production build to pass. The catalog test must load exactly `rookguard_zone1`, `rookguard_zone2`, and `zone_1` in that order, with respective declarations 27-by-26 and 209 tiles, 50-by-50 and 2,500 tiles, and 26-by-26 and 676 tiles. Validation tests must prove that sparse data succeeds while each malformed category in this plan fails with a useful message.

Human acceptance requires the standalone application to run while the game client and server are stopped. The startup canvas is empty and asks for a selection. Every map choice renders its full declared bounds with actual terrain textures, including the void surrounding the sparse first RookGuard map. Metadata changes atomically with the selected map. Fit shows the whole map; zoom stays within 10–400%; pointer-anchored wheel zoom and both pan gestures work; resizing does not lose the map; and the Fit button restores the full-map view. A failed selection never makes the catalog unusable, and an older async selection can never overwrite the newest choice.

The existing game applications are outside this change. `git diff -- client server supabase` produced no output. The tracked change set consists of this plan, the new `world-builder/` package, and the root README discovery/run instructions. The separate user-authored `nahuin-world-builder-roadmap.html` remains untouched and untracked.


## Idempotence and Recovery

All implementation steps are additive. Re-running `pnpm install`, tests, builds, or the development server is safe. The editor-owned files must not be recopied automatically after implementation because they are intentionally independent snapshots; if an initial copy is interrupted, recopy only the named explicit file and rerun `cmp`.

Map selection is recoverable by design: each selection has a monotonically increasing in-memory request token, and only the newest token may update ready or error state. Rendering replaces the previous map only after the new map and terrain textures have loaded and validated. A failed selection clears the viewport rather than leaving mismatched metadata and pixels.

No database, server state, client state, or external service is changed. Build output in `world-builder/dist/` and dependency content in `world-builder/node_modules/` can be regenerated from the tracked package files and lockfile.


## Artifacts and Notes

The initial map facts that must remain visible in tests are:

    rookguard_zone1  width=27  height=26  tiles=209
    rookguard_zone2  width=50  height=50  tiles=2500
    zone_1           width=26  height=26  tiles=676

The supported terrain IDs are:

    dirt
    grass
    sand
    stone
    water

The editor deliberately does not copy `gateway_crystal_1.png` because no current map references it as a `tileId`; it is an entity presentation asset, not one of this slice's terrain definitions.


## Interfaces and Dependencies

In `world-builder/src/maps/types.ts`, define:

    export type TerrainTileId = "dirt" | "grass" | "sand" | "stone" | "water";

    export type MapTile = {
      x: number;
      y: number;
      tileId: TerrainTileId;
      walkable: boolean;
    };

    export type GameplayMap = {
      zoneId: string;
      width: number;
      height: number;
      originX: number;
      originY: number;
      tiles: MapTile[];
    };

In `world-builder/src/maps/catalog.ts`, expose:

    export type MapCatalogEntry = {
      zoneId: string;
      displayName: string;
      load: () => Promise<GameplayMap>;
    };

    export const MAP_CATALOG: readonly MapCatalogEntry[];

In `world-builder/src/maps/validateMap.ts`, expose:

    export function validateGameplayMap(
      input: unknown,
      expectedZoneId: string
    ): GameplayMap;

In `world-builder/src/viewport/geometry.ts`, expose pure transform primitives:

    export type Point = { x: number; y: number };
    export type Size = { width: number; height: number };
    export type ViewTransform = { x: number; y: number; scale: number };

    export function fitTransform(mapSize: Size, viewportSize: Size): ViewTransform;
    export function zoomAt(
      transform: ViewTransform,
      requestedScale: number,
      anchor: Point,
      mapSize: Size,
      viewportSize: Size
    ): ViewTransform;
    export function panBy(
      transform: ViewTransform,
      delta: Point,
      mapSize: Size,
      viewportSize: Size
    ): ViewTransform;
    export function clampTransform(
      transform: ViewTransform,
      mapSize: Size,
      viewportSize: Size
    ): ViewTransform;
    export function tilePixelPosition(mapHeight: number, tile: Point): Point;

`MapViewport` owns the Pixi application and translates these pure values into the world container's `position` and `scale`. `WorldBuilderApp` owns catalog selection, async request ordering, DOM state, and metadata. Neither module imports code from `client/` or contacts `server/`.

Use Pixi.js only for the canvas and terrain rendering. Use DOM and CSS for application panels, controls, status, metadata, and the desktop-only notice. Use Vitest only for deterministic modules; browser smoke testing is performed against the real Vite application without adding an end-to-end test dependency in this slice.


Revision note: created on 2026-07-30 to record the approved first World Builder implementation slice before application code was added.

Revision note: updated on 2026-07-30 after implementation to record all completed milestones, dependency and browser discoveries, exact automated evidence, browser acceptance, the remaining manual pan-gesture check, and the final outcome.
