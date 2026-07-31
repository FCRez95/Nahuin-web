# ExecPlan 27: Complete Deterministic World Bundle Export

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds. Maintain this document in accordance with `.agent/PLANS.md`.

## Purpose / Big Picture

World Builder currently exports a deterministic schema-v1 artifact containing only maps. After this change, authors can export a schema-v2 artifact containing every saved content document that World Builder can author: maps, registry definitions, NPC placements, and monster lairs. The complete export reads saved repository files in development or embedded snapshots in preview, validates their cross-references, and downloads one deterministic content-addressed JSON file. The existing maps-only schema-v1 export remains available until the game client and server are migrated.

The result is observable by starting World Builder, exporting a clean repository, and inspecting a downloaded JSON file whose root has `schemaVersion: 2`, all four content sections, a SHA-256 checksum, and a revision derived from that checksum. Unsaved content blocks the complete export, while the temporary legacy action continues exporting the unchanged schema-v1 maps-only format.

## Progress

- [x] (2026-07-31) Inspected the existing v1 exporter, repository sources, cross-content validators, application lifecycle, and strict game v1 loaders.
- [x] (2026-07-31) Created this living ExecPlan.
- [x] (2026-07-31) Added a unified, cross-validated saved-content source for development and preview.
- [x] (2026-07-31) Added pure schema-v2 canonicalization, validation, hashing, serialization, summary, and download boundaries.
- [x] (2026-07-31) Integrated complete v2 and legacy v1 export actions with independent dirty and stale-state rules.
- [x] (2026-07-31) Added tests and updated World Builder documentation.
- [x] (2026-07-31) Passed 167 tests, the production build, `git diff --check`, independent checksum inspection, and development/preview browser smoke validation.

## Surprises & Discoveries

- Observation: `PUT /__world-builder/content` already validates prospective maps, registry, NPC placements, and monster lairs together, but the route has no `GET` behavior.
  Evidence: `world-builder/src/repository/contentRepository.ts` performs the placement → lair → placement validation sequence during atomic save.

- Observation: the current server and client loaders are strict schema-v1 parsers and reject unknown root fields.
  Evidence: their bundle DTOs contain maps only, so adding fields to schema v1 would break the installed game bundle.

- Observation: repository-owned JSON files have user changes in the working tree.
  Evidence: initial inspection reported modified snapshots, but a refreshed status showed those definitions are the current repository baseline. Implementation still must not rewrite them during validation.

- Observation: four pre-existing tests encoded the older 13-item, two-monster, and seeded-lair snapshots even though the repository now contains 15 items, five monsters, and authored replacement lairs.
  Evidence: the first complete test run passed all new bundle tests but failed those four fixture assertions. The tests were updated to assert current registry membership or derive gesture targets from the saved snapshot.

## Decision Log

- Decision: Introduce schema v2 instead of extending schema v1.
  Rationale: strict existing loaders reject additional v1 fields, and a versioned envelope creates an explicit migration boundary.
  Date/Author: 2026-07-31 / Codex

- Decision: Preserve the existing v1 constructor and download behavior as a clearly labeled legacy export.
  Rationale: the game currently consumes maps through this exact format and must remain usable while runtime migration is deferred.
  Date/Author: 2026-07-31 / Codex

- Decision: Complete export reads only a `WorldContentSource`; draft objects are not accepted by its interfaces.
  Rationale: this structurally guarantees that downloaded content matches saved repository or embedded build state.
  Date/Author: 2026-07-31 / Codex

- Decision: Hard-coded transitions, zone visibility, assets, and engine vocabularies remain outside schema v2.
  Rationale: schema v2 represents all content currently authorable by World Builder, not engine configuration that has no editor-owned snapshot.
  Date/Author: 2026-07-31 / Codex

## Outcomes & Retrospective

World Builder now exports a deterministic schema-v2 artifact containing maps, the complete content registry, NPC placements, and monster lairs. Development export reads a single validated repository response, preview export assembles the corresponding embedded snapshots, and both produced revision `world-bb8e724a8ed1` for the same saved content during smoke validation. The downloaded JSON had the required seven root fields, one trailing newline, and an independently recomputed SHA-256 equal to its embedded checksum.

The existing schema-v1 map exporter remains available as a separately labeled compatibility action. Dirty maps block both artifacts, while registry, NPC-placement, and monster-lair drafts block only v2. Browser validation exercised empty-startup export, deterministic repeat export, aggregate status metadata, map and registry dirty gating, clean reset, legacy export, and read-only preview. Runner tests cover loading and hashing failures without entering the download boundary.

## Context and Orientation

`world-builder/src/bundle/worldBundle.ts` defines the existing maps-only schema-v1 artifact, canonical map ordering, SHA-256 checksum, revision, and filename. `world-builder/src/bundle/runWorldBundleExport.ts` loads maps from a `MapSource` and invokes the browser download boundary. These APIs must remain valid for the legacy export.

`world-builder/src/maps/mapSource.ts` contains development and embedded map sources plus the atomic content-save request. Registry, NPC placement, and monster-lair sources live in their respective feature directories. Development requests are served by `world-builder/src/repository/viteMapRepositoryPlugin.ts`, backed by `FileContentRepository`. Preview builds import editor-owned JSON snapshots.

`world-builder/src/registry/canonicalizeRegistry.ts`, `world-builder/src/world/canonicalizeNPCPlacements.ts`, and `world-builder/src/world/canonicalizeMonsterLairs.ts` already define deterministic property and collection ordering. Their validators enforce local and cross-content rules. The complete exporter must compose these existing rules rather than inventing a second validation policy.

`world-builder/src/app/WorldBuilderApp.ts` owns dirty state, operation locking, export status, and sidebar markup. Complete export must be blocked by every persisted draft type. Legacy export must remain blocked only by dirty maps.

## Plan of Work

First, add `SavedWorldContentV2` and `WorldContentSource`. Development will fetch `GET /__world-builder/content`; preview will assemble cloned embedded maps, registry, placements, and lairs. Add a repository method that loads all four documents and applies the same cross-validation sequence used by save. The GET route returns this canonical structure without mutating repository files.

Second, add a schema-v2 bundle module. It accepts unknown saved content, canonicalizes exact map membership and the three nested documents, validates placements without lairs, validates lairs against those placements, then validates placements against the canonical lairs. It constructs a compact checksum payload in fixed root order, hashes UTF-8 bytes through Web Crypto, and creates final JSON with two-space indentation and one trailing newline. The artifact also contains aggregate counts needed by the UI. Keep download and orchestration in separate functions so failures cannot accidentally create a browser download.

Third, update `WorldBuilderApp` dependencies and state to support a complete v2 source and exporter while retaining v1 dependencies. The primary action exports v2 and is disabled for any dirty persisted draft. A secondary legacy action exports v1 and is disabled only for dirty maps. Either export locks navigation and mutation and prevents concurrent work. Maintain separate latest-artifact and saved-source relationship feedback so a save of any content marks v2 ready for a new export, while only saved map changes make v1 stale.

Fourth, extend the sidebar details with v2 content counts and an explicitly temporary v1 section. Update documentation and add unit, source, repository, runner, and application-facing tests. Finish with production build and browser smoke validation without saving or altering repository snapshots.

## Concrete Steps

From `world-builder/`, run:

    pnpm test
    pnpm run build

From the repository root, run:

    git diff --check

For browser validation, start authoring mode with:

    cd world-builder
    pnpm dev

Open `http://127.0.0.1:5174`, export both artifact versions, inspect the v2 root sections and status counts, and independently calculate the checksum over the compact canonical payload. Run `pnpm preview` after the build and confirm both exports remain available while all editing controls remain read-only.

## Validation and Acceptance

Unit tests must prove repeated v2 exports produce identical bytes and metadata; changing maps, registry, placements, or lairs independently changes the content address; malformed cross-content references prevent download; and root/child ordering remains canonical. Repository tests must prove GET returns one fully validated world and fails atomically when any saved document is malformed. Source tests must prove development uses the unified endpoint and preview uses detached embedded snapshots.

In the application, complete export must work before workspace selection, show all aggregate counts, and be unavailable for every dirty persisted draft type with the exact save-first guidance. Legacy export must continue producing byte-identical v1 output and remain available during registry, placement, or lair-only edits. Any failure must restore controls and preserve previous success information and drafts.

Acceptance requires `pnpm test`, `pnpm run build`, and `git diff --check` to pass. Browser checks must demonstrate clean v2 export, repeat determinism, dirty blocking, save-then-export feedback, legacy compatibility, recoverable failure, and read-only preview export.

## Idempotence and Recovery

All construction and validation operations are read-only and repeatable. Export creates browser downloads only after loading, validation, serialization, and hashing succeed. It never writes repository files or advances draft baselines. Tests and browser validation must not invoke real saves; existing user changes in the repository snapshots must remain untouched.

If export fails, retry after correcting or saving source content. If an implementation change causes v1 test fixtures to differ, treat that as a regression and restore the original v1 behavior rather than updating the fixture.

## Artifacts and Notes

The schema-v2 root property order is:

    schemaVersion, revision, checksum, maps, registry, npcPlacements, monsterLairs

The compact checksum payload excludes revision and checksum:

    {"schemaVersion":2,"maps":[...],"registry":{...},"npcPlacements":{...},"monsterLairs":{...}}

## Interfaces and Dependencies

Define:

    type SavedWorldContentV2 = {
      maps: GameplayMap[];
      registry: ContentRegistryV1;
      npcPlacements: NPCPlacementSnapshotV1;
      monsterLairs: MonsterLairSnapshotV1;
    };

    type WorldContentSource = {
      loadAllContent(): Promise<SavedWorldContentV2>;
    };

    type WorldBundleV2 = {
      schemaVersion: 2;
      revision: string;
      checksum: string;
      maps: GameplayMap[];
      registry: ContentRegistryV1;
      npcPlacements: NPCPlacementSnapshotV1;
      monsterLairs: MonsterLairSnapshotV1;
    };

The v2 artifact must expose the bundle, compact canonical payload, final JSON, filename, and aggregate summary. Reuse the existing Web Crypto implementation and existing canonicalizers/validators. Add no runtime dependency and make no client, server, Supabase, or game-content changes.
