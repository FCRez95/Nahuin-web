# Export deterministic map-only World Bundles

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. The standalone application and its session-only editing behavior were delivered by `.agent/19-world-builder-standalone-map-browser.md` and `.agent/20-world-builder-tile-painting.md`; this document restates the context needed to add export without changing the game client or server.


## Purpose / Big Picture

After this work, a designer can open the standalone World Builder and download one deterministic JSON artifact containing all three current maps. A loaded map contributes its current session draft, including tile painting, erasure, and expanded dimensions. A map that has never been selected is loaded from the editor-owned snapshot during export. Exporting the same map content repeatedly produces byte-identical JSON, checksum, revision, and filename.

The downloaded bundle is the map-only artifact intended for a later game-initialization implementation. This slice does not install the artifact into the client or server, persist editor drafts, import bundles, or copy terrain texture bytes into the JSON.


## Progress

- [x] (2026-07-30 18:35Z) Reviewed `.agent/PLANS.MD`, ExecPlan 20, the current draft/session model, catalog validation, application shell, documentation, and tests; confirmed the working tree contains no partial ExecPlan 21 implementation.
- [x] (2026-07-30 18:39Z) Milestone 1: implemented canonical map collection, complete-bundle validation, SHA-256 content addressing, deterministic serialization, and failure-boundary tests.
- [x] (2026-07-30 18:39Z) Milestone 2: added the always-available export action, control locking, download boundary, success/error/stale feedback, and draft-preserving lifecycle behavior.
- [x] (2026-07-30 18:39Z) Milestone 3: updated `world-builder/README.md` and this living plan with the completed bundle contract and operational evidence.
- [x] (2026-07-30 18:43Z) Milestone 4: passed 77 Vitest tests, TypeScript/Vite production build, `git diff --check`, and desktop browser smoke testing with independent baseline and edited-download checksum inspection.


## Surprises & Discoveries

- Observation: deterministic draft serialization already exists.
  Evidence: `world-builder/src/editor/draft.ts::serializeMapDraft` clones tiles and sorts them by `y`, then `x`; the bundle boundary can reuse it while still revalidating and canonicalizing every map.

- Observation: exports must be possible before Pixi or a map selection contributes any draft state.
  Evidence: `world-builder/src/maps/catalog.ts` exposes one lazy asynchronous loader per owned snapshot, so collection must combine captured drafts with catalog loads independently from the viewport.

- Observation: the editor's three owned maps currently contain 3,385 serialized tiles, while the intentionally sparse `rookguard_zone1` contributes only 209 of them.
  Evidence: both the empty-startup browser export and the edited-dimension export reported 3,385 total tiles; expanding Stage 1 from 27×26 to 29×26 retained 209 tiles because expansion declares void rather than synthesizing terrain.

- Observation: browser download success has no post-download acknowledgement in the DOM API.
  Evidence: `downloadWorldBundle` can catch Blob, object-URL, anchor, or synchronous click failures, while a successful programmatic click is the final observable browser-side boundary. Smoke validation therefore inspected the actual files written to `/Users/fabiorezende/Downloads` in addition to checking editor success state.


## Decision Log

- Decision: hash compact JSON containing exactly `schemaVersion` and canonical `maps`, then write the final human-readable bundle separately.
  Rationale: integrity metadata must not hash itself, and compact canonical bytes avoid whitespace becoming an implicit contract while the final artifact remains inspectable.
  Date/Author: 2026-07-30 / Codex and user.

- Decision: capture every existing draft as a detached `GameplayMap` before the first export `await`.
  Rationale: asynchronous lazy loading and hashing cannot observe edits made after the export click; locking mutation plus a detached capture gives the operation one coherent content snapshot.
  Date/Author: 2026-07-30 / Codex and user.

- Decision: keep browser download initiation in a small adapter outside bundle construction.
  Rationale: map collection, validation, hashing, filenames, and JSON bytes remain testable without a DOM, and a failure before the adapter creates no download.
  Date/Author: 2026-07-30 / Codex and user.

- Decision: disable export while a map selection is still loading in addition to disabling selection and mutation during export.
  Rationale: this avoids racing a partially completed selection against the synchronous draft capture; the initial empty state and every stable ready/error state still allow export.
  Date/Author: 2026-07-30 / Codex.


## Outcomes & Retrospective

The World Builder now downloads deterministic schema-version-one map bundles from the empty startup state or from a mix of edited drafts and untouched lazy snapshots. The artifact boundary canonicalizes and revalidates all maps, hashes only compact `{schemaVersion,maps}` content, and writes a readable final file with stable ordering and one trailing newline. Export lifecycle state prevents overlap, preserves dirty drafts and the unload warning, and tells the user when subsequent editing has made the latest export stale.

The browser baseline produced `nahuin-world-355ffa6726f5.json`; independent Node SHA-256 calculation exactly matched `sha256:355ffa6726f59cb7772dfe35d47e02c6813f6e4bfa34a5ae1549254b2d56396d`. Repeating unchanged content kept the same identity. Expanding `rookguard_zone1` from 27×26 to 29×26 without adding terrain produced `nahuin-world-5a8d0e111736.json`; inspection confirmed dimensions 29×26, 209 Stage 1 tiles, 3,385 total tiles, a valid checksum, and exactly one trailing newline.

The intended boundary remains: export is a manual download and does not save the session back into the editor or change game initialization. Bundle import and client/server consumption remain later work.


## Context and Orientation

The independent TypeScript/Vite application lives under `world-builder/`. `src/app/WorldBuilderApp.ts` builds the three-panel editor and coordinates lazy map selection, Pixi rendering, session editing, metadata, and unload protection. `src/maps/catalog.ts` lists exactly `rookguard_zone1`, `rookguard_zone2`, and `zone_1`; each entry owns an asynchronous loader for the corresponding JSON in `src/maps/data/`. `src/maps/validateMap.ts` validates one loaded map. `src/maps/types.ts` defines `GameplayMap` and `MapTile`.

`src/editor/session.ts` stores at most one draft per loaded zone. `src/editor/draft.ts::serializeMapDraft` returns a detached `GameplayMap` with tiles ordered by `y` and then `x`. Missing coordinates are valid sparse void and must stay absent from the exported tiles array.

A “canonical” value here means one whose array order and object property order are explicitly controlled. “Content-addressed” means the artifact revision and filename are derived from a SHA-256 digest of its map content. SHA-256 is an integrity checksum in this feature, not a signature and not proof of authorship.


## Plan of Work

Create `world-builder/src/bundle/worldBundle.ts` for the map-only schema, exact expected membership, canonical validation, compact checksum payload, Web Crypto hashing, revision derivation, and final two-space JSON serialization. Validate stable lower-case underscore zone IDs, positive safe dimensions whose 64-pixel size is safe, zero origins, unique in-bounds integer coordinates, one of the five terrain IDs, and boolean walkability. Canonical maps are lexicographically ordered by `zoneId`; every tile object is emitted in `x`, `y`, `tileId`, `walkable` property order after sorting by `y`, then `x`.

Create `world-builder/src/bundle/collectWorldMaps.ts` to combine a detached map of draft snapshots with catalog loaders. A draft snapshot wins for its zone and prevents that owned loader from running. Clone every result so validation and bundle construction cannot mutate either draft or catalog data.

Create `world-builder/src/bundle/downloadWorldBundle.ts` as the only DOM-dependent step. It creates an `application/json` Blob, a temporary anchor with the derived filename, invokes the browser download, removes the anchor, and revokes the object URL. No download adapter call occurs until collection, complete-set validation, hashing, and serialization all succeed.

Extend `MapDraftSession` with a method that captures serialized, detached drafts. In `WorldBuilderApp`, capture these snapshots synchronously, lock map selection and every edit control while export is running, collect untouched catalog maps, construct the artifact, and invoke the download adapter. Reject a concurrent export click. Restore controls in `finally` for either success or failure.

Add a visible export panel to the left catalog so it remains usable in the initial no-map state. During export it reports progress. Success reports revision, full checksum, filename, map count, and serialized tile count. A later content mutation retains those details but replaces the success summary with a clear “session changed since export” indication. Export does not reset drafts or disable the existing dirty unload warning. Errors are recoverable and leave the catalog usable.

Update `world-builder/README.md` with the schema, deterministic rules, filename, manual handoff, session behavior, and present limitations.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

After the pure bundle milestone:

    cd world-builder
    pnpm test

After UI integration:

    pnpm test
    pnpm run build
    pnpm run dev

The development command must serve the World Builder at `http://localhost:5174`. The final build must complete without TypeScript or Vite errors and retain the three lazy-owned JSON chunks and five terrain assets.


## Validation and Acceptance

Unit tests prove exact three-zone membership and lexicographic order; stable tile order and fixed object shape; sparse preservation; edited draft precedence over lazy snapshots; successful export before any selection; byte-identical repeated output; checksum agreement with an independent Node SHA-256 calculation; checksum change after a tile change; and rejection of missing, duplicate, unexpected, or malformed zones, invalid or unsafe dimensions, non-zero origins, duplicate or out-of-bounds coordinates, unsupported terrain, and non-boolean walkability. Failure tests show source drafts are unchanged and no download boundary is entered.

For browser acceptance, open `http://localhost:5174` at a desktop size. Export from the empty startup state and inspect the downloaded JSON: it contains the three lexicographically sorted zones, a `world-` revision, and a full `sha256:` checksum. Select a map, paint, erase, or expand it, then export and verify the draft appears in the artifact while untouched maps also remain. Re-export unchanged content and compare bytes and filename. Confirm success details, dirty indicators, and unload protection remain. Make another edit and observe the “changed since export” feedback. During export, selection and editing controls must be disabled and another export must not start.


## Idempotence and Recovery

Export is read-only with respect to owned JSON and session drafts. It can be repeated safely because it contains no timestamp or stored counter. An asynchronous loader, validation, Web Crypto, Blob, or download preparation error reports a recoverable message and unlocks controls; retrying runs a fresh capture. The generated browser download is the only output and can be deleted without affecting the editor. No client or server file is changed.


## Artifacts and Notes

Final automated evidence:

    Test Files  9 passed (9)
         Tests  77 passed (77)

    vite v7.2.4 building client environment for production...
    ✓ 692 modules transformed.
    ✓ built in 1.95s

The build retained separate lazy chunks for `rookguard_zone1`, `rookguard_zone2`, and `zone_1`. `git diff --check` produced no output.

Downloaded baseline evidence:

    bytes: 387537
    revision: world-355ffa6726f5
    checksum matches independent calculation: true
    zone order: rookguard_zone1, rookguard_zone2, zone_1
    total serialized tiles: 3385
    exactly one trailing newline: true

Downloaded edited evidence:

    revision: world-5a8d0e111736
    rookguard_zone1 dimensions: 29 × 26
    rookguard_zone1 serialized tiles: 209
    checksum matches independent calculation: true
    exactly one trailing newline: true


## Interfaces and Dependencies

Use only the current TypeScript, Vite, Vitest, DOM, and Web Crypto APIs. Do not add a package, backend, service worker, signing key, or server proxy.

Define the public editor-owned shapes and boundaries:

    type WorldBundleV1 = {
      schemaVersion: 1;
      revision: string;
      checksum: string;
      maps: GameplayMap[];
    };

    type WorldBundleArtifact = {
      bundle: WorldBundleV1;
      canonicalPayload: string;
      json: string;
      filename: string;
      totalTileCount: number;
    };

    async function collectWorldMaps(
      catalog: readonly MapCatalogEntry[],
      capturedDrafts: ReadonlyMap<string, GameplayMap>
    ): Promise<GameplayMap[]>;

    async function createWorldBundle(
      maps: readonly unknown[]
    ): Promise<WorldBundleArtifact>;

    function downloadWorldBundle(artifact: WorldBundleArtifact): void;

The checksum input is `JSON.stringify({schemaVersion: 1, maps: canonicalMaps})` with no extra whitespace. The final JSON object property order is `schemaVersion`, `revision`, `checksum`, `maps`; each map is `zoneId`, `width`, `height`, `originX`, `originY`, `tiles`; each tile is `x`, `y`, `tileId`, `walkable`. The final JSON ends with exactly one newline.


Revision note (2026-07-30): Created the living plan after verifying that ExecPlan 21 had no existing partial implementation. It records the user-approved contract and the integration points found in the completed session editor.

Revision note (2026-07-30): Marked all milestones complete after automated and real-browser validation; recorded exact downloaded artifact evidence, stable lifecycle behavior, and the still-manual game-initialization boundary.
