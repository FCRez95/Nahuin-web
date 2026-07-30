# Save repository maps before exporting World Bundles

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. This correction builds on the session editor and map-only exporter in `.agent/20-world-builder-tile-painting.md` and `.agent/21-world-builder-map-bundle-export.md`, but it restates the current architecture and the complete new persistence contract.


## Purpose / Big Picture

After this work, World Builder edits have a durable save boundary. A designer runs `pnpm dev`, edits one or more maps, and chooses Save all changes. That command overwrites the corresponding editor-owned JSON files under `world-builder/src/maps/data/`, promotes the saved content to each draft's reset baseline, and clears the unsaved indicators. Export remains unavailable until every draft has been saved, then constructs the deterministic World Bundle by re-reading the repository files rather than inspecting drafts.

The observable workflow is `repository files → drafts → Save all changes → repository files → Export World Bundle`. Reloading after Save shows the saved edits, Reset current map restores the last saved version, and a bundle can never accidentally contain unsaved session changes.


## Progress

- [x] (2026-07-30 19:08Z) Reviewed `.agent/PLANS.MD`, the completed painting/export plans, current draft and session models, bundle assembly, app lifecycle, Vite configuration, repository map formatting, and installed Vite server hooks.
- [x] (2026-07-30 19:08Z) Recorded the product decisions: save all dirty maps, overwrite without conflict detection, use a development-only local repository bridge, export only saved maps, block dirty export, and make production preview read-only with export from build-time snapshots.
- [x] (2026-07-30 19:13Z) Milestone 1: added and tested the repository model, deterministic source serialization, development middleware, map-source adapters, and rollback behavior.
- [x] (2026-07-30 19:16Z) Milestone 2: added and tested saved-baseline promotion, Save all changes, dirty export blocking, and source-only bundle export.
- [x] (2026-07-30 19:17Z) Milestone 3: added read-only preview behavior and updated user-facing documentation.
- [x] (2026-07-30 19:32Z) Milestone 4: passed 92 Vitest tests, the production build, endpoint checks, authoring and preview browser acceptance, deterministic repeat export, save-failure recovery, and byte-for-byte restoration of all repository maps.


## Surprises & Discoveries

- Observation: the current export deliberately gives loaded drafts precedence over owned map loaders.
  Evidence: `world-builder/src/bundle/collectWorldMaps.ts` receives `capturedDrafts`, and `WorldBuilderApp::exportWorldBundle` captures the session before asynchronous loading. Both interfaces must be removed so draft export becomes structurally impossible.

- Observation: Vite 7.2 exposes `configureServer` and `configurePreviewServer` hooks, but only the development hook is needed under the chosen product boundary.
  Evidence: the installed `vite/dist/node/index.d.ts` declares both hooks. Authoring uses `pnpm dev`; the built preview must not expose file writes.

- Observation: the owned snapshots had mixed source formatting before this implementation.
  Evidence: `rookguard_zone1.json` and `zone_1.json` used four-space indentation, while `rookguard_zone2.json` used two spaces. The repository contract intentionally normalizes every saved file to four spaces and a trailing newline; the browser smoke therefore restored its reversible test files from the verified clean Git baseline after validating semantic restoration through the editor.

- Observation: stopping the authoring server is a practical browser-level save-failure fixture.
  Evidence: a dirty draft remained visible, Export stayed disabled, the UI reported `Save failed: Failed to fetch`, and restarting the loopback server allowed the same retained draft to save successfully.


## Decision Log

- Decision: save the individual checked-in World Builder map files, not a browser database or separate working-bundle file.
  Rationale: the designer wants the editor's own map repository to become the durable authoring source before immutable bundle export.
  Date/Author: 2026-07-30 / User.

- Decision: Save all changes persists every dirty draft in one batch and Export is disabled until the batch succeeds.
  Rationale: this makes the saved repository the only bundle input and prevents mixed saved/unsaved revisions.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: do not detect external file conflicts or ask for overwrite confirmation.
  Rationale: this is a single-user local tool; an explicit save always replaces the allowlisted source map file.
  Date/Author: 2026-07-30 / User.

- Decision: repository writing exists only under `pnpm dev`; `pnpm preview` is read-only but can browse and export its build-time map snapshots.
  Rationale: the tool will not be hosted, while production preview remains useful for build and deterministic-export verification without pretending it can persist source edits.
  Date/Author: 2026-07-30 / User.

- Decision: successful save changes the draft baseline in place.
  Rationale: the selected viewport and camera should remain stable, while dirty comparison and Reset immediately refer to the newly saved source.
  Date/Author: 2026-07-30 / Codex.


## Outcomes & Retrospective

Implemented the repository-first authoring boundary. Development selection and export read through the loopback repository bridge, Save all changes persists only dirty drafts as one rollback-capable batch, successful saves promote new reset baselines, and the bundle runner has no draft input. Production preview uses build-time snapshots with editing, expansion, reset, and Save disabled.

Automated validation passes with 11 test files and 92 tests. `pnpm run build` succeeds and embeds all three maps. Browser acceptance exercised a two-map batch save, dirty export blocking, reload persistence, reset to the promoted baseline, a changed saved-source revision, deterministic repeat export, retained drafts after a failed save, successful retry, and preview export. The three repository map SHA-256 values were restored to their pre-smoke values, and the map directory has no Git changes.


## Context and Orientation

The standalone Vite application lives under `world-builder/`. `src/app/WorldBuilderApp.ts` owns selection, editing gestures, dirty state, metadata, reset, export, and the three-panel DOM. `src/editor/draft.ts` represents one map as an immutable base plus mutable current dimensions and coordinate-keyed tiles. `src/editor/session.ts` caches one draft per selected zone.

The durable source files are `world-builder/src/maps/data/rookguard_zone1.json`, `rookguard_zone2.json`, and `zone_1.json`. `src/maps/catalog.ts` currently lazy-loads those files with dynamic JSON imports. `src/bundle/runWorldBundleExport.ts` currently combines captured drafts with lazy catalog loaders before hashing. This plan replaces that input with a `MapSource`: an object that can load one saved map or all saved maps but cannot expose editor drafts.

A “repository bridge” is local Vite development middleware: browser requests on the existing port are handled by Node code that can read and write the three allowlisted files. It is not the game server, a hosted API, Supabase, or a new separately run service.


## Plan of Work

Add a Node-side repository module that owns the exact zone-to-file allowlist, reads and validates source JSON, canonicalizes map and tile property order, and writes four-space JSON with one trailing newline. Batch save first validates and stages every requested map in the same directory. It then replaces targets while retaining backups; any ordinary replacement failure restores earlier targets and removes temporary files. Tests use temporary fixture directories and injected filesystem operations so tracked maps are never mutated.

Add a Vite plugin in `vite.config.ts` using `configureServer`. It serves `GET /__world-builder/maps/:zoneId`, `GET /__world-builder/maps`, and `PUT /__world-builder/maps`. The batch request and response contain `maps: GameplayMap[]`; errors contain `error: string` with suitable 400, 404, or 500 status. Only catalog IDs map to files. Configure the development server on loopback port 5174 and ignore source map files in its watcher so Save does not trigger a page reload.

Create browser-side `MapSource` and `WritableMapRepository` interfaces. The development adapter uses no-cache fetches against the bridge. The preview adapter wraps the existing embedded dynamic imports and has no `saveAll`. Selection uses the active source, preserving lazy loading. Export calls `loadAll` and never accepts captured drafts.

Make draft base dimensions and tiles replaceable only through `commitSavedMap`. The operation validates that saved zone and current serialized content agree, installs detached base dimensions and tiles, and clears changed cells without replacing current dimensions/tiles. Extend `MapDraftSession` with deterministic dirty-map capture for Save and batch commit of returned maps; remove its export capture API.

Refactor `WorldBuilderApp` around explicit authoring versus preview mode and separate saving/exporting state. Add Save all changes, cancel active edit gestures, and lock mutation/selection while saving. On success commit every returned map, refresh dirty/reset/save/export controls, retain viewport transform, and report how many maps were saved. On failure keep every baseline and dirty draft unchanged.

Dirty changes disable Export and replace export feedback with “Save all changes before exporting.” Resetting all edits back to the saved baseline re-enables Export without changing the prior exported revision. A successful Save marks saved repository content as ready for a new export. A successful export marks its revision current. Export before any map selection remains valid because `loadAll` reads the source directly.

In preview builds, use embedded catalog maps, change the visible mode to Read-only preview, disable editing/reset/expansion/Save, and retain navigation plus export. Update `world-builder/README.md`, root discovery text if needed, and stale HTML metadata around the repository-backed workflow and the fact that client/server maps remain untouched.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Run focused and full validation from the World Builder:

    cd world-builder
    pnpm test
    pnpm run build
    pnpm run dev
    pnpm run preview

Authoring runs at `http://127.0.0.1:5174`. Stop one mode before starting the other because both use the same strict port.


## Validation and Acceptance

Repository tests must prove current-disk loading, exact allowlist membership, deterministic four-space source serialization, sparse preservation, dirty-only writes, validation before replacement, and rollback after an injected later-file replacement failure.

Draft/session tests must prove saved-baseline promotion clears dirty state, Reset returns to the saved map, one saved draft does not damage another, captured save maps are detached, and a failed save response cannot advance baselines.

Export tests must prove its API has no draft parameter, all maps come from `MapSource.loadAll`, source failure prevents download, repeated saved content remains deterministic, and edited-but-unsaved drafts cannot affect produced bytes. Application control tests or browser evidence must prove dirty export is disabled, Save is enabled only for dirty authoring drafts, and concurrent save/export/selection is prevented.

For browser acceptance, edit two maps in authoring mode and observe Export disabled. Save all, verify both repository files, dirty clearing, Export enabling, and reload persistence. Make a reversible change after Save and confirm Reset returns to the saved baseline. Export and inspect that the JSON reflects saved files. Restore the original map contents through the editor and Save again, then byte-compare or checksum all three repository files against the pre-smoke baseline. Build and start preview, verify its read-only notice and disabled editing/Save controls, and export the embedded saved maps.


## Idempotence and Recovery

Automated repository tests use temporary directories. Before browser authoring validation, record all three source checksums. The smoke sequence must restore original content and confirm those checksums before completion. If validation is interrupted after a real Save, use the editor to restore the reversible cells/dimensions when possible or restore the explicit files from their recorded pre-test copies; never reset unrelated user changes.

An ordinary batch replacement error rolls back files and leaves drafts dirty. A bridge read/write or export error is recoverable in the existing UI and does not make the catalog unusable. Preview never writes files.


## Artifacts and Notes

- `pnpm test`: 11 files and 92 tests passed.
- `pnpm run build`: TypeScript and Vite production build passed; all three map chunks were emitted.
- Development endpoints: single-map GET returned `rookguard_zone1`; collection GET returned the three allowlisted zones in repository order.
- Development browser: two dirty maps disabled Export; Save cleared both drafts; reload preserved saved content; Reset restored the promoted baseline; saved-source export changed from `world-355ffa6726f5` to `world-96f70853f0f5`; repeat export produced the same revision and checksum.
- Failure recovery: stopping the authoring server made Save fail without clearing the draft; restarting it allowed Save to succeed.
- Preview browser: the visible Read-only preview notice, disabled painting/expansion/reset/Save controls, enabled navigation, and embedded-map export were confirmed. The restored baseline exported as `world-355ffa6726f5`.
- Restored repository map SHA-256 values:
  - `rookguard_zone1.json`: `05cca3d8bc6e30ec6941ef6d741ac2a66026dbff1bf7f386906ea17ae2e261f7`
  - `rookguard_zone2.json`: `e4b60796bb832b8dbc0638e194dc8fcef47608f1ff708eddb82d0d02348cddad`
  - `zone_1.json`: `a4746080307619aa83a9047bb342ff61a1b4d9a41f6289881a9339ba7bdaac6d`


## Interfaces and Dependencies

Use only existing TypeScript, Vite, Vitest, DOM, Node filesystem, and Web Crypto dependencies.

The browser-side contracts are:

    type MapSource = {
      load(zoneId: string): Promise<GameplayMap>;
      loadAll(): Promise<GameplayMap[]>;
    };

    type WritableMapRepository = MapSource & {
      saveAll(maps: readonly GameplayMap[]): Promise<GameplayMap[]>;
    };

    type SaveMapsRequest = { maps: GameplayMap[] };
    type SaveMapsResponse = { maps: GameplayMap[] };

The draft contract adds:

    commitSavedMap(
      draft: EditableMapDraft,
      savedMap: GameplayMap
    ): void;

The bundle runner accepts a `MapSource`, bundle builder, and download adapter. It does not accept a draft, draft session, draft map, or draft lookup.


Revision note (2026-07-30): Created the living plan after the user corrected the workflow from draft-first export to durable repository saving followed by saved-source-only export.

Revision note (2026-07-30): Marked implementation complete after automated and reversible browser validation; documented mixed legacy formatting and final acceptance evidence.
