# Add repository-backed monster lair authoring to World Builder

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.md`. The current map editor, content registry, repository transaction, NPC placement authoring, and maps-only World Bundle are implemented under `world-builder/`; the game runtime remains outside this change.


## Purpose / Big Picture

After this work, an author can select a saved map, switch the right inspector to Monster Lairs, create or edit a lair hierarchy, and place stable monster spawn points on valid terrain. Lair and respawn-location anchors organize the hierarchy visually; population records choose a monster definition and respawn delay; spawn points define the future runtime population.

The observable result is a map that displays the two current RookGuard lairs, supports adding and editing nested lair content, validates terrain and NPC collisions, and retains the result after Save all changes and reload. World Bundle schema version 1 remains maps-only and the game continues using its current hard-coded lairs.


## Progress

- [x] (2026-07-31 00:21Z) Read `.agent/PLANS.md`, inspected the current World Builder and runtime lair architecture, recorded the approved plan, and confirmed the 114-test baseline.
- [x] (2026-07-31 00:32Z) Added the canonical two-lair snapshot, fixed-order serialization, parsing, cross-content validation, detached drafts, stable provisional IDs, reset/commit operations, and spatial tests.
- [x] (2026-07-31 00:35Z) Extended development and embedded sources, Vite middleware, prospective repository validation, deterministic writes, and four-content atomic rollback.
- [x] (2026-07-31 00:41Z) Added the Monster Lairs accordion, per-map composer, complete nested editor, mutually exclusive canvas mode, markers, connections, placement and drag gestures, lifecycle, and dirty-state integration.
- [x] (2026-07-31 00:52Z) Updated documentation and completed 142 automated tests, production build, formatting checks, development and preview browser smoke tests, and a reversible real repository save with exact checksum restoration.


## Surprises & Discoveries

- Observation: the runtime lair model stores no lair or respawn-location position.
  Evidence: `server/internal/world/monster_lairs.go` stores only lair and location IDs plus population spawn positions. This plan therefore treats lair and location positions as editor-only organizational anchors.

- Observation: runtime monster IDs depend on population array order.
  Evidence: `InitializeMonsterLairs` generates `<lair>/<location>/<monsterType>/<one-based index>`. Stable population and spawn-point IDs are added to the authoring format now so a later runtime migration need not preserve index-based identity.

- Observation: controls were still visually locked after a successful save because the inspector was rendered while the operation lock was active.
  Evidence: the reversible browser save completed and promoted the baseline, but inputs remained disabled. Making `MonsterLairEditorView.setLocked` render on lock-state transitions restored the controls as soon as the operation ended.

- Observation: a transient composer field needed to retain its value before its final `change` event.
  Evidence: browser smoke testing showed an entered lair ID could be lost when immediately switching accordions. Composer inputs now update their per-map model on `input`, while validation and rendering settle on `change`.


## Decision Log

- Decision: store stable IDs for populations and spawn points, and derive population maximum from the number of spawn points.
  Rationale: identity does not change when entries are reordered and redundant maximum data cannot diverge from authored slots.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: lair and respawn-location positions are authoring anchors and require only an in-bounds cell.
  Rationale: the current runtime does not consume those positions; only spawn points need walkable body-radius validation.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: Map tools, NPCs, and Monster Lairs are mutually exclusive canvas modes.
  Rationale: ordinary left-button input has one unambiguous owner while panning remains identical.
  Date/Author: 2026-07-30 / User.

- Decision: the empty new-lair composer remains transient until a complete valid lair is committed.
  Rationale: opening the tool must not create invalid repository dirtiness, while existing drafts may still be edited through temporarily invalid states.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: persist lairs now but leave World Bundle version 1 unchanged.
  Rationale: the complete maps, registry, NPC placements, and lairs bundle contract is the next schema-versioned slice.
  Date/Author: 2026-07-30 / User.

- Decision: validate NPC and monster-spawn collisions in both directions against the prospective repository.
  Rationale: saving either content type alone must not bypass the invariant, and a terrain, map, registry, placement, or lair change must immediately expose the same invalid state.
  Date/Author: 2026-07-31 / Codex.

- Decision: keep composer edits transient and per-map even while navigating between maps and inspector modes.
  Rationale: unfinished hierarchy design should be recoverable during a session without making repository content dirty or activating the unload warning.
  Date/Author: 2026-07-31 / User and Codex.


## Outcomes & Retrospective

Monster-lair authoring is complete. The editor owns a deterministic snapshot
seeded from all current runtime lairs, displays the hierarchy on the map, and
supports transient composition plus structured editing of saved and drafted
lairs. Authors can set and drag organizational anchors, create populations,
place stable spawn points, resolve inline validation, reset one lair or one
map, and save mixed map, registry, NPC-placement, and lair changes in one
transaction.

Validation now spans maps, monster definitions, NPC placements, and all lair
hierarchy and spatial constraints. The development bridge re-reads and writes
the repository snapshot; the production preview embeds and displays identical
content without mutation controls. World Bundle v1 remains byte-compatible and
maps-only.

The final suite contains 142 passing tests across 15 files. The production
build succeeds, `git diff --check` is clean, and browser smoke testing covered
seeded lairs, nested details, new-lair composition, per-map composer retention,
gesture cancellation, successful save/unlock, and read-only preview. A real
save temporarily changed a population, then all six authoring source checksums
were restored exactly; `monster-lairs.json` returned to
`d1585478e0f939396c4528ffa802a0da4110bd122891ab74d7714c4b23b57319`.


## Context and Orientation

`world-builder/src/app/WorldBuilderApp.ts` coordinates map selection, drafts, Save all changes, unload protection, and maps-only export. `world-builder/src/renderer/MapViewport.ts` owns Pixi layers and pointer gestures. `world-builder/src/repository/contentRepository.ts` validates and atomically replaces repository files. `world-builder/src/world/` contains the parallel NPC placement types, validator, draft, source, editor view, and tests that this implementation should follow.

The current hard-coded lairs live in `server/internal/world/monster_lairs.go`. There are two lairs in `rookguard_zone2`, three locations per lair, one population per location, and five spawn positions per population. Runtime walkability uses a fixed monster radius of `0.35` and `floor(value + 0.5)` position-to-cell conversion.


## Plan of Work

Add editor-owned lair types and `world-builder/src/world/data/monster-lairs.json`. Canonical serialization sorts lairs by ID, preserves semantically authored child order, uses fixed property order, four spaces, and one trailing newline. Seed the two current lairs, six locations, and thirty spawn points exactly, adding only editor anchors and stable child IDs.

Build pure parsing, canonicalization, validation, and draft modules. Validation covers schema and identifiers, scoped uniqueness, hierarchy cardinality, map and monster references, positive safe delays, in-bounds anchors, spawn body-radius walkability, spawn overlap, and NPC overlap. Draft operations create, edit, reorder, remove, reset, compare, serialize, and commit lairs while tracking persisted IDs.

Extend the source abstraction and Vite repository with `GET /__world-builder/monster-lairs`. Extend the atomic content transaction with an optional complete lair snapshot. Every save forms and validates the prospective repository from incoming and untouched maps, registry, NPC placements, and lairs before staging. All affected files share rollback.

Add a third inspector accordion and `monster-lair` viewport mode. The panel contains the nested lair editor followed by the current-map list. A per-map transient composer builds a valid new lair before committing. Existing lairs support structured hierarchy editing, scoped provisional IDs, map-position tools, direct marker drag, removal, reorder, selected reset, and zone reset.

Render lair anchors, location anchors, connections, spawn markers, body-radius outline, selections, dirty and invalid states, and valid or invalid ghosts. Keep other world markers visible but non-interactive outside their owning mode. Refresh cross-content validation after terrain, expansion, registry, NPC, or lair mutations.

Keep World Bundle v1 functions unchanged. Lair dirtiness does not block maps-only export when map drafts are clean, and lair bytes never enter the bundle checksum.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Implement and test the data and repository layers:

    cd world-builder
    pnpm test

Implement UI and renderer integration, then run:

    pnpm test
    pnpm run build

Exercise authoring and preview separately on loopback port 5174:

    pnpm run dev
    pnpm run preview

Finish from the repository root:

    git diff --check
    git status --short


## Validation and Acceptance

Pure tests prove seed parity, deterministic serialization, fixed property order, child-order preservation, scoped stable IDs, derived maximum, hierarchy mutations, composer behavior, reset isolation, dirty comparison, and every validation failure. Spatial tests prove body-radius walkability, exact-touch acceptance, spawn collision, NPC collision, vertical conversion, drag rollback, and repair of one invalid entry while unrelated issues remain.

Repository tests use temporary directories to prove development loading, lair-only and mixed saves, prospective cross-content validation, deterministic formatting, complete staging, and rollback after partial replacement. Browser acceptance proves the third accordion, both seeded lairs, creation, nested editing, markers, movement, removal, resets, map switching, invalidation, reload persistence, and read-only preview.

Run `pnpm test` and require all tests to pass. Run `pnpm run build` and require TypeScript and Vite success. Run `git diff --check` and require no output. For a real save exercise, record source checksums first, make reversible changes through the UI, verify reload persistence, restore through the UI, and require every original checksum to return.


## Idempotence and Recovery

Automated repository tests use temporary directories. Development saving writes temporary files and retains backups until every replacement succeeds. A failed load or save advances no draft baseline and does not discard edits. Terrain remains browseable if auxiliary content fails, but placement editing and repository saving remain unavailable until the prospective repository can be validated.


## Artifacts and Notes

- `world-builder/src/world/data/monster-lairs.json` contains two lairs, six
  locations, six populations, and thirty spawn points matching
  `DefaultRookGuardMonsterLairs()`.
- `world-builder/src/world/validateMonsterLairs.ts` and
  `world-builder/src/world/validateNPCPlacements.ts` enforce the bidirectional
  spatial and cross-content invariants.
- `world-builder/src/world/MonsterLairEditorView.ts` and
  `world-builder/src/renderer/MapViewport.ts` implement the hierarchy editor,
  markers, connections, ghosts, drag behavior, and read-only preview.
- `world-builder/src/repository/contentRepository.ts` stages and rolls back
  maps, registry, NPC placements, and monster lairs as one save operation.
- Verification on 2026-07-31: `pnpm test` passed 142 tests, `pnpm run build`
  succeeded, and `git diff --check` produced no output.


## Interfaces and Dependencies

Define:

    type MapPosition = { x: number; y: number };

    type MonsterSpawnPoint = {
      spawnPointId: string;
      position: MapPosition;
    };

    type MonsterPopulation = {
      populationId: string;
      monsterId: string;
      respawnDelayMs: number;
      spawnPoints: MonsterSpawnPoint[];
    };

    type MonsterRespawnLocation = {
      locationId: string;
      position: MapPosition;
      populations: MonsterPopulation[];
    };

    type MonsterLair = {
      lairId: string;
      zoneId: string;
      position: MapPosition;
      locations: MonsterRespawnLocation[];
    };

    type MonsterLairSnapshotV1 = {
      schemaVersion: 1;
      lairs: MonsterLair[];
    };

Extend repository requests and responses with optional `monsterLairs: MonsterLairSnapshotV1`. Define `MonsterLairSource.loadMonsterLairs()`. Extend `MapEditorMode` with `"monster-lair"` and add renderer callbacks and render state for lair selection, target validation, placement, movement, and cancellation.

Use only the existing TypeScript, Vite, Vitest, DOM, Pixi, and Node filesystem dependencies.


Revision note (2026-07-31): Created the living plan from the approved ExecPlan 25 and recorded the current runtime, editor, validation, persistence, and World Bundle boundaries before implementation.

Revision note (2026-07-31): Completed the implementation, recorded browser-discovered lifecycle fixes, verification evidence, exact source restoration, and final outcomes.
