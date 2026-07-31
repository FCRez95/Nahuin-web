# Add repository-backed NPC placement authoring to World Builder

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. The current map editor, content registry, repository transaction, and maps-only World Bundle are implemented under `world-builder/`; the game runtime remains outside this change.


## Purpose / Big Picture

After this work, an author can select a saved map, switch the right inspector from terrain editing to NPC placement, choose any saved NPC definition, and create multiple cell-centered instances. Existing markers can be selected, dragged to another valid cell, removed, or restored for the current map. Save all changes persists maps, registry data, and NPC placements as one repository transaction.

The observable result is a map that displays the ten current RookGuard NPCs, supports placing a second instance of the same NPC definition with its own stable placement ID, and retains those placements after save and reload. World Bundle schema version 1 remains maps-only and the game continues using its current hard-coded NPC initialization.


## Progress

- [x] (2026-07-30 23:26Z) Read `.agent/PLANS.MD`, inspected the current World Builder draft, repository, renderer, save/export, and hard-coded runtime NPC placement architecture, and recorded the approved product decisions.
- [x] (2026-07-30 23:40Z) Milestone 1: added the canonical ten-placement snapshot, deterministic serialization, complete spatial validation, draft operations, and focused tests.
- [x] (2026-07-30 23:41Z) Milestone 2: extended development and embedded sources plus prospective repository validation, placement-only/mixed saving, and all-file rollback.
- [x] (2026-07-30 23:48Z) Milestone 3: added mutually exclusive Map tools/NPCs inspector modes, grouped palette and details, Pixi marker/ghost layers, placement creation and movement, reset, dirty state, and lifecycle integration.
- [x] (2026-07-30 23:56Z) Milestone 4: updated documentation; completed 114 automated tests, production build, formatting checks, reversible development saving, persistence reload, map-only export, and read-only preview acceptance.


## Surprises & Discoveries

- Observation: the game type named `RuntimeNPC` has no distinct runtime identifier.
  Evidence: `server/internal/world/state_npcs.go` stores `NPCID`, `ZoneID`, `Position`, and `BodyRadius`, keys state by `NPCID`, and rejects duplicate NPC placements. The new editor-owned `placementId` intentionally prepares a future runtime identity without changing the game now.

- Observation: World Bundle schema version 1 rejects additional top-level fields.
  Evidence: `server/internal/worldbundle/bundle.go` disallows unknown JSON fields and requires exactly `schemaVersion`, `revision`, `checksum`, and `maps`. Placement persistence must therefore remain outside the current artifact.

- Observation: an expanded map-inspector panel placed the second accordion trigger below a long scrolling terrain form.
  Evidence: the first development screenshot made NPC tools inaccessible without scrolling the complete Map tools form. The final layout keeps both triggers fixed at the top and scrolls only the selected panel.

- Observation: read-only preview initially disabled placement-selection chips together with mutation controls.
  Evidence: the preview DOM showed every placement ID button disabled. The final control policy leaves placement selection available for inspection while definition arming, ID edits, remove, reset, drag, and Save remain disabled.


## Decision Log

- Decision: model each instance with a unique `placementId` and a reusable registry `npcId`.
  Rationale: authors can place multiple instances immediately, while the later game migration can key runtime state by `placementId` and resolve interaction content through `npcId`.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: generate `<npcId>_<number>` IDs, allow adjustment until the first successful save, and then make the ID immutable.
  Rationale: IDs remain author-controlled without creating reference-safe rename behavior for already durable instances.
  Date/Author: 2026-07-30 / User.

- Decision: Map tools and NPCs are mutually exclusive inspector and canvas modes.
  Rationale: ordinary left-button input must have one unambiguous owner; panning remains identical in both modes and remembered terrain selections return when Map tools is reactivated.
  Date/Author: 2026-07-30 / User.

- Decision: existing markers move by direct drag, invalid drops restore the original position, and deletion is explicit and confirmed.
  Rationale: this is efficient for spatial authoring while avoiding partial invalid movement.
  Date/Author: 2026-07-30 / User.

- Decision: registry NPC definitions may remain unplaced.
  Rationale: definitions can be reusable or temporarily unused; the palette reports placement counts and an Unplaced state rather than coupling registry validity to spatial membership.
  Date/Author: 2026-07-30 / User.

- Decision: Reset NPC placements restores the selected map only.
  Rationale: it gives a useful recovery boundary without discarding placement work in other maps or changing terrain and registry drafts.
  Date/Author: 2026-07-30 / User.

- Decision: loaded placement markers remain visible but dim and non-interactive during Map tools mode.
  Rationale: terrain authors retain world context while left-button painting remains unambiguous.
  Date/Author: 2026-07-30 / User.

- Decision: persist placements now but leave maps-only World Bundle version 1 unchanged.
  Rationale: monster lairs and respawns are still missing; the complete schema will be designed after all required authoring sources exist.
  Date/Author: 2026-07-30 / User.


## Outcomes & Retrospective

The World Builder now owns a deterministic `npc-placements.json` seeded from all ten runtime NPC positions. Development mode renders those placements, permits multiple instances of a definition, validates placement footprints and overlaps, and saves maps, registry content, and placements atomically. Preview embeds the same markers and details but keeps mutation disabled. World Bundle v1 and the game runtime remain unchanged.

Validation completed with 14 Vitest files and 114 passing tests, a successful TypeScript/Vite production build, and a clean `git diff --check`. Browser acceptance covered the ten initial markers, all four NPC groups, duplicate-kind creation, provisional-ID editing, placement-only saving, fresh-session persistence, removal, restored clean state, preview inspection, disabled preview mutations, and preview map-only export. The exported map-only revision remained `world-91ab50b39a3b`.

The reversible save exercise added `rookguard_crys_2`, saved it, verified eleven placements after a fresh load, removed it, and saved again. The final snapshot contains the original ten placements. Map and registry checksums after the exercise were:

    rookguard_zone1.json  05cca3d8bc6e30ec6941ef6d741ac2a66026dbff1bf7f386906ea17ae2e261f7
    rookguard_zone2.json  4285bdbac5dd8ab4b9645853f524f3b33de8511b25de5dced96a6acce81ca903
    zone_1.json           a4746080307619aa83a9047bb342ff61a1b4d9a41f6289881a9339ba7bdaac6d
    registry.json         22307f762d55ad5aa6e2285b2cdec2a89124286dd6125f3907de6a969dbe9f99

The final canonical placement snapshot checksum is `0f85ddf1d8d6464a8994a3b204a5b2bff028dd014a3e9cc343e8f0de5dca086d`.


## Context and Orientation

`world-builder/src/app/WorldBuilderApp.ts` is the shared application shell. It coordinates map selection, map drafts, the registry workspace, Save all changes, unload protection, and maps-only export. `world-builder/src/renderer/MapViewport.ts` owns Pixi terrain layers and pointer gestures. `world-builder/src/repository/contentRepository.ts` validates and atomically replaces dirty map and registry files. `world-builder/src/maps/mapSource.ts` provides the development HTTP repository and production embedded sources.

The placement snapshot will live at `world-builder/src/world/data/npc-placements.json`. A placement is a durable authored instance. Its `placementId` identifies that instance; its `npcId` references one definition in `world-builder/src/registry/data/registry.json`. Its integer `position` is the center of one map cell. Increasing `x` moves east/right and increasing `y` moves north/up, while Pixi converts that upward-positive coordinate into its downward-positive display axis.

The current hard-coded source of truth for initial placement parity is `server/internal/world/state_npcs.go`. It contains ten NPCs, all in `rookguard_zone2`. This implementation copies those placements into the editor snapshot but does not edit or consume the game file.


## Plan of Work

Create editor-owned placement types, canonical serialization, validation, and draft operations under `world-builder/src/world/`. The snapshot has schema version 1 and a `placements` array sorted lexicographically by `placementId`. Seed the ten current positions with IDs formed by appending `_1` to each NPC definition ID.

Validation must work independently from Pixi and the DOM. It validates identifiers, unique placement IDs, NPC and map references, integer in-bounds coordinates, serialized walkable terrain, body-radius footprint walkability using the game’s `floor(value + 0.5)` position-to-cell convention, and pairwise NPC overlap within each zone. Multiple placements may share `npcId`; zero placements for a definition are valid.

Maintain one placement draft containing baseline, working snapshot, validation issues, and the IDs that have already been saved. New placements receive the next available `<npcId>_<number>` and remain renameable until committed. Add, move, remove, reset-one-zone, serialize, assert-saved-response, and commit operations are pure or state-focused and fully tested. Invalid place and drag gestures do not mutate; edits to maps or registry definitions may invalidate existing placements and must block repository saving.

Extend the development repository with `GET /__world-builder/npc-placements` and extend `PUT /__world-builder/content` with an optional complete placement snapshot. Before staging, form the prospective repository from incoming dirty maps and registry content plus untouched saved sources, then validate the prospective placement snapshot against it. Even a map-only or registry-only save must validate the saved placements against the prospective repository. Stage and roll back maps, registry, and placement JSON together. Preview imports the placement snapshot embedded by the latest build.

Refactor the map inspector into mutually exclusive accessible accordions. Map tools retains all current controls. NPCs groups the registry definitions by interaction type, reports total/current-map counts, arms new placement, and shows selected placement details. Opening NPCs cancels terrain gestures without forgetting selected terrain; returning to Map tools cancels NPC gestures and restores terrain editing.

Add a Pixi placement layer above terrain and grid. Markers use editor graphics, interaction-type colors, a short label, and body-radius outline. The layer supports selected, dirty, invalid, dimmed, ghost, and invalid-drop presentation. NPC mode gives existing markers hit priority, supports click selection and drag-to-move, and uses ordinary left-click on empty cells for the armed definition. Panning retains priority. Escape, pointer cancellation, map change, mode change, save, and reset cancel pending gestures.

Extend application lifecycle so the registry and placement sources load after the first successful map selection without preventing the terrain map from becoming usable if auxiliary content fails. Preserve the placement draft across map and registry navigation. Combine terrain and placement dirty state in map-list indicators, extend unload protection and Save all changes, validate every returned response before advancing any baseline, and update preview mode to show but not mutate placements.

Keep the existing World Bundle functions unchanged. Placement and registry dirtiness do not disable version-one export, placement bytes do not enter its checksum, and the interface states that these authoring sources are not included yet.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Implement and test the placement model and repository first:

    cd world-builder
    pnpm test

Implement the inspector and renderer integration, then run:

    pnpm test
    pnpm run build

Run development and preview acceptance separately because both use strict port 5174:

    pnpm run dev
    pnpm run preview

Finish from the repository root:

    git diff --check
    git status --short


## Validation and Acceptance

Pure tests prove the initial ten positions, deterministic property and record ordering, duplicate-kind placement, unplaced definitions, suggested IDs, pre-save rename, post-save immutability, add/move/remove/reset behavior, cross-map isolation, body-radius walkability, overlap checks, and complete validation failures.

Repository tests operate in temporary directories. They prove placement-only and mixed saves, prospective validation against incoming and untouched content, deterministic formatting, complete staging, rollback after partial replacement, and no browser baseline advancement after a mismatched response.

Renderer and geometry tests prove integer cell-center conversion, vertical-axis inversion, height-expansion repositioning, marker states, invalid drag rollback, mode cancellation, and pan precedence. Application or browser evidence proves mutually exclusive accordions, grouped definitions, current/total counts, multiple instances, provisional ID editing, removal confirmation, selected-map reset, retained drafts, invalidation after terrain edits, reload persistence, read-only preview, and recoverable auxiliary loading failures.

Run `pnpm test` and expect every Vitest file to pass. Run `pnpm run build` and expect TypeScript and Vite to complete successfully. Run `git diff --check` and expect no output.

Before real repository smoke testing, record SHA-256 checksums for every map, `registry.json`, and `npc-placements.json`. Make only reversible placement changes through the UI, save, verify reload persistence, restore through the UI, and require every checksum to match before completion.


## Idempotence and Recovery

Automated repository tests use temporary directories and do not touch authoring snapshots. The development save transaction writes temporary files first, keeps backups during replacement, and restores every replaced target if a later replacement fails. The browser advances no baseline until the complete response matches submitted drafts.

If placement or registry loading fails, map terrain remains browseable and editable; returning to NPCs retries the auxiliary load. Invalid placement drafts remain visible but Save all changes is disabled until repaired or reset.


## Artifacts and Notes

Evidence will be added here as milestones complete.


## Interfaces and Dependencies

Define:

    type NPCPlacement = {
      placementId: string;
      npcId: string;
      zoneId: string;
      position: {
        x: number;
        y: number;
      };
    };

    type NPCPlacementSnapshotV1 = {
      schemaVersion: 1;
      placements: NPCPlacement[];
    };

Extend repository requests and responses:

    type SaveRepositoryChangesRequest = {
      maps: GameplayMap[];
      registry?: ContentRegistryV1;
      npcPlacements?: NPCPlacementSnapshotV1;
    };

    type SaveRepositoryChangesResponse = {
      maps: GameplayMap[];
      registry?: ContentRegistryV1;
      npcPlacements?: NPCPlacementSnapshotV1;
    };

The placement source exposes `loadNPCPlacements(): Promise<NPCPlacementSnapshotV1>`. The placement validator receives the candidate snapshot, complete maps, and content registry so browser and repository boundaries use identical rules. `MapViewport` gains an explicit `"terrain"` or `"npc"` interaction mode and placement callbacks; terrain and NPC mutation can never be active simultaneously.

Use only the existing TypeScript, Vite, Vitest, DOM, Pixi, and Node filesystem dependencies.


Revision note (2026-07-30): Created the living plan from the approved ExecPlan 24, recorded all authoring decisions, and documented the current runtime and World Bundle constraints before implementation.

Revision note (2026-07-30): Completed all milestones, recorded browser-discovered UI corrections, automated/build evidence, reversible-save evidence, final checksums, and the unchanged maps-only export boundary.
