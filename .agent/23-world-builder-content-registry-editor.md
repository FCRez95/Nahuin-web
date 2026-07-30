# Add a repository-backed content registry editor to World Builder

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. The existing standalone World Builder, map painting, map-only bundle export, and repository saving behavior are documented in `.agent/19-world-builder-standalone-map-browser.md` through `.agent/22-world-builder-durable-map-save.md`, but this plan restates the architecture needed for this feature.


## Purpose / Big Picture

After this work, a content author can run `pnpm dev` in `world-builder/`, open a Registry section beside the existing maps, browse every current NPC, item, and monster, and edit each definition through structured controls. NPC-owned quest, information, action, and merchant content is edited from the NPC that owns it; monster loot is edited from its monster. One Save all changes command persists valid map and registry drafts to editor-owned repository JSON, and Reset selected entry restores only the selected content graph.

The production preview remains read-only. The game client and server remain unchanged, and World Bundle schema version 1 remains maps-only so registry edits cannot accidentally alter its checksum or revision.


## Progress

- [x] (2026-07-30 22:16Z) Read `.agent/PLANS.MD`, inspected the current map draft, source, repository, application, export, and Vite middleware architecture, and reviewed the game content models.
- [x] (2026-07-30 22:16Z) Recorded the user decisions: existing top-level records only, fixed NPC interaction bindings and item kinds, full NPC-owned quest/content editing, nested child lifecycle controls, monster loot editing, one atomic Save all changes command, invalid drafts retained but unsavable, and selected-entry reset.
- [x] (2026-07-30 22:45Z) Milestone 1: created the 99,351-byte editor-owned normalized registry snapshot, TypeScript contracts and constants, deterministic canonicalization, ownership traversal, complete-graph validation, and registry draft operations.
- [x] (2026-07-30 22:45Z) Milestone 2: added the development registry source, embedded preview source, and staged mixed map/registry repository transaction with rollback coverage.
- [x] (2026-07-30 22:45Z) Milestone 3: added Registry navigation, grouped NPC/item/monster lists, typed conditional inspectors, nested content controls, dirty/invalid/reset lifecycle, global persistence coordination, and the maps-only export boundary.
- [x] (2026-07-30 22:45Z) Milestone 4: updated documentation; passed 103 Vitest tests, the TypeScript/Vite production build, `git diff --check`, authoring browser acceptance, read-only preview acceptance, and byte-for-byte restoration checks after the reversible save test.
- [x] (2026-07-30 22:57Z) Follow-up polish: widened the registry-only inspector column responsively without changing the map workspace proportions; the production build and whitespace validation remain clean.


## Surprises & Discoveries

- Observation: `.agent/23-world-bundle-game-initialization.md` already uses the number 23 for a separate completed slice.
  Evidence: the `.agent/` directory contains that file. The user explicitly requested `.agent/23-world-builder-content-registry-editor.md`, so both descriptive filenames coexist without changing prior history.

- Observation: the current World Builder application is a 1,236-line DOM controller with map-only selectors embedded in one HTML template.
  Evidence: `wc -l world-builder/src/app/WorldBuilderApp.ts` reports 1,236 lines. Registry behavior will be isolated in registry modules and a dedicated view controller while the shell remains responsible for persistence and mode switching.

- Observation: Go's assembled content includes nil slices that serialize as `null`, while the editor contract needs stable array semantics. One legacy field also arrived as `targetID`.
  Evidence: the snapshot materialization encountered both forms. `normalizeRegistryCollections` converts known null collections to empty arrays and translates `targetID` to the editor-owned `targetId` before validation and canonical serialization.

- Observation: multiple lesson sets owned by one quest-giver intentionally share the group's offer dialogue.
  Evidence: current instructor dialogue sets point to one group-level offer dialogue. Ownership validation therefore enforces one owning NPC, not one owning dialogue set, so this legitimate sharing is preserved without permitting ambiguous cross-NPC ownership.

- Observation: browser confirmation testing can leave an automation tab waiting on the native dialog even though the application correctly called `window.confirm`.
  Evidence: the initial Reset click opened the expected confirmation but timed out in the browser harness. Reset isolation is covered by pure tests, while the rest of the browser acceptance continued in a fresh tab without bypassing the confirmation.


## Decision Log

- Decision: store the normalized registry in one editor-owned `world-builder/src/registry/data/registry.json` file.
  Rationale: NPC editing spans quests, dialogue sets, dialogues, and merchants, so one canonical file gives Save a single cross-reference validation boundary while retaining normalized top-level arrays.
  Date/Author: 2026-07-30 / Codex.

- Decision: load the registry only when the first Registry category is opened, then retain one normalized draft graph for the session.
  Rationale: category lists need the complete graph for grouping and cross-reference controls, while lazy first access preserves the existing lightweight map startup.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: preserve normalized storage while exposing linked records only through their owning NPC.
  Rationale: this matches the user's content-authoring model without duplicating dialogue, quest, merchant, or action data.
  Date/Author: 2026-07-30 / User.

- Decision: keep all existing record identifiers, NPC interaction bindings, quest ownership, and item kinds immutable.
  Rationale: this slice edits current content without introducing orphan cleanup, type conversion, or top-level creation/deletion semantics.
  Date/Author: 2026-07-30 / User.

- Decision: permit temporarily invalid form state but prevent the repository Save all changes operation until the entire registry validates.
  Rationale: authors can make multi-field changes naturally while the durable saved repository never contains a partial or inconsistent content graph.
  Date/Author: 2026-07-30 / User.

- Decision: map-only export eligibility depends only on dirty map drafts.
  Rationale: registry content is deliberately excluded from schema version 1, so registry changes must neither change nor block an artifact whose bytes cannot contain them. The interface will state this boundary visibly.
  Date/Author: 2026-07-30 / User and Codex.


## Outcomes & Retrospective

The World Builder now has one repository-backed content registry spanning all 10 NPCs, 13 items, two monsters and loot tables, 11 quests, 44 dialogues, 11 dialogue sets, seven quest-dialogue groups, one information dialogue, one action dialogue, and one merchant. The World Catalog switches cleanly between map and registry workspaces, and every category opens with no selected entry. Typed inspectors expose the current conditional content graph while immutable identifiers and classifications remain fixed.

One Save all changes operation now carries dirty maps and the optional complete registry through one staged repository transaction. Successful responses are fully checked before any browser baseline advances. Invalid registry drafts remain editable but cannot be saved; dirty registry drafts extend unload protection and can be reset per selected owner. Registry edits intentionally neither block nor alter World Bundle v1 export because that artifact remains maps-only.

Automated acceptance finished with 13 passing Vitest files and 103 passing tests, followed by a successful TypeScript/Vite build and clean `git diff --check`. Browser acceptance covered all category groupings, representative quest-giver/information/action/merchant, equipment/consumable/ingredient, monster and loot forms, nested addition and validation recovery, dirty/invalid indicators, export availability during a registry edit, durable save baseline promotion, reload behavior, and read-only preview controls. Browser console warnings and errors were empty in both development and preview.

The reversible real-repository smoke test restored every content file exactly. Final SHA-256 values are `22307f762d55ad5aa6e2285b2cdec2a89124286dd6125f3907de6a969dbe9f99` for `registry.json`, `05cca3d8bc6e30ec6941ef6d741ac2a66026dbff1bf7f386906ea17ae2e261f7` for `rookguard_zone1`, `4285bdbac5dd8ab4b9645853f524f3b33de8511b25de5dced96a6acce81ca903` for `rookguard_zone2`, and `a4746080307619aa83a9047bb342ff61a1b4d9a41f6289881a9339ba7bdaac6d` for `zone_1`.

The planned boundaries remain intact: no game code consumes this registry, top-level content creation/deletion/reassignment is absent, placements and runtime IDs are deferred, and World Bundle schema v1 contains maps only.


## Context and Orientation

The standalone Vite application is under `world-builder/`. `src/app/WorldBuilderApp.ts` currently renders and coordinates the entire three-panel map editor. `src/editor/draft.ts` and `src/editor/session.ts` own map drafts. `src/maps/mapSource.ts` chooses a development HTTP repository or embedded production snapshots. `src/repository/mapRepository.ts` and `src/repository/viteMapRepositoryPlugin.ts` provide deterministic, rollback-capable map saving. `src/bundle/` constructs the existing map-only World Bundle.

The game’s current hard-coded content is under `server/internal/content/`. An NPC definition has an immutable NPC ID, visual and interaction fields, and an interaction type that points to either a quest-dialogue group, information dialogue, action dialogue, or merchant. Quest-giver NPCs own one dialogue group whose lesson sets point to quest definitions and dialogue variants. Items are equipment, consumables, or ingredients. Monsters are keyed statistics plus separate loot tables. The new JSON is an editor-owned semantic snapshot of those definitions; no runtime code reads it in this slice.

A “draft” is a detached in-memory copy that may differ from the last saved JSON. A “baseline” is the last saved canonical copy used for dirty comparison and Reset. “Canonical” means a validated copy with fixed object-property ordering, lexicographically sorted top-level records, preserved semantic child ordering, four-space JSON indentation, and one trailing newline.


## Plan of Work

Create `src/registry/types.ts` with the normalized `ContentRegistryV1` graph and editor-owned string-literal constants. Materialize `src/registry/data/registry.json` from the current Go definitions, including NPCs, items, monsters, loot, quests, all dialogue variants/sets/groups, information dialogues, action dialogues, and merchants. Add pure cloning and canonicalization that sort top-level definitions by immutable identifiers while preserving nested arrays.

Create `src/registry/validateRegistry.ts` to validate primitive fields, immutable membership on repository Save, conditional item payloads, monster and loot values, quest requirement shape and ordering, dialogue navigation/actions, every cross-reference, and unique NPC ownership. Validation returns field-addressable issues for the browser and can also throw one actionable aggregate error at repository boundaries.

Create `src/registry/draft.ts` to hold baseline and working graphs, compute dirty and invalid ownership per sidebar entry, reset one NPC-owned graph/item/monster, promote a successful canonical save, and expose safe field and nested-array mutations. Existing IDs remain read-only. New nested rows receive collision-free suggested IDs. Page moves remap navigation/success indices by logical page identity; deletion refuses a page targeted by a choice until the reference is redirected.

Add browser `RegistrySource` and writable repository contracts. Development loads `GET /__world-builder/registry`; preview imports the JSON snapshot. Replace the browser’s map-only save interface with one `saveAllChanges` request carrying dirty maps and an optional complete registry. The Vite plugin adds `PUT /__world-builder/content`, validates all inputs first, stages every affected file, replaces them with backups, and rolls back all targets on failure. Existing map GET endpoints and map-only export source remain intact.

Add a `RegistryEditorView` that renders grouped category lists in the center panel and a scrollable typed form in the right panel. NPC forms expose common definition fields plus the complete fixed-owned content graph. Item forms are conditional on immutable item kind. Monster forms include statistics, elements, and loot. Shared reusable field and ordered-array controls provide add, remove, and move behavior. List entries show saved/dirty/invalid state; switching entries preserves drafts. The shell switches between the existing map DOM and registry DOM, coordinates operation locks and Save, extends unload protection, and provides confirmed selected-entry Reset.

Keep invalid values visible with inline issue messages. Save all changes is enabled only when authoring, something is dirty, no selection/save/export operation is active, and the full registry is valid. A successful mixed save advances all returned baselines only after the whole server transaction succeeds. Registry dirty state does not affect World Bundle version 1 availability or bytes, and the export panel explicitly says registry data is not included yet.

Update `world-builder/README.md` with category navigation, immutable IDs/types, NPC content ownership, nested controls, validation, Reset, atomic Save, read-only preview, and the maps-only bundle boundary.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Implement and validate incrementally:

    cd world-builder
    pnpm test
    pnpm run build

Run authoring and preview acceptance separately because both use strict port 5174:

    pnpm run dev
    pnpm run preview

Finish from the repository root:

    git diff --check
    git status --short


## Validation and Acceptance

Pure registry tests prove that the checked-in snapshot has the expected current identifiers and representative values; canonical output is deterministic; nested order is preserved; malformed primitive, conditional, ownership, navigation, and cross-reference cases are rejected; page moves preserve logical targets; targeted page deletion is blocked; dirty ownership is accurate; selected reset is isolated; and successful commit advances the baseline.

Repository tests use temporary directories and injected filesystem failures. They prove development reads current disk contents, preview uses embedded content, top-level membership is immutable, registry formatting is deterministic, a mixed map/registry operation stages before replacement, and failure after any replacement restores all original files.

UI tests or browser evidence prove the empty category state; NPC and item group ordering; monster alphabetical ordering; each conditional form; retained edits across navigation; dirty and invalid badges; invalid Save blocking; selected-entry reset; mixed Save; reload persistence; read-only preview; and recoverable load/save failures. Dialogue tests include nested add/remove/move, index remapping, and referenced-page deletion refusal.

Run `pnpm test` and expect every Vitest file to pass. Run `pnpm run build` and expect TypeScript plus Vite production output to succeed. Run `git diff --check` and expect no whitespace errors. Browser smoke tests may make reversible registry edits, but must restore and byte-verify `registry.json` and all map files before completion.

World Bundle regression tests prove that changing or saving registry content does not change version 1 checksum, revision, filename, map count, tile count, or bytes. Dirty registry content alone does not disable map-only export, while dirty maps continue to do so.


## Idempotence and Recovery

Automated repository tests operate only in temporary directories. Before real authoring smoke tests, record checksums for `registry.json` and all map JSON files. Restore through the editor where practical and compare checksums afterward. Never overwrite unrelated user modifications.

The server stages and validates the complete requested change before replacement. If replacement fails, backups restore every target. The browser promotes no baseline unless the complete response succeeds, so retrying Save is safe. Loading or validation errors remain recoverable through category or map navigation.


## Artifacts and Notes

The normalized snapshot and pure registry code live under `world-builder/src/registry/`. `RegistryEditorView.ts` owns the registry list and inspector DOM; `draft.ts`, `validateRegistry.ts`, and `canonicalizeRegistry.ts` remain browser-independent. `world-builder/src/repository/contentRepository.ts` owns the mixed file transaction, and the existing Vite repository plugin exposes the registry and content endpoints only under the loopback-bound development server.

Final validation commands:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/world-builder
    pnpm test
    # Test Files  13 passed (13)
    # Tests       103 passed (103)

    pnpm run build
    # tsc && vite build
    # 700 modules transformed
    # built successfully

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git diff --check
    # no output


## Interfaces and Dependencies

Use the existing TypeScript, Vite, Vitest, DOM, Pixi, and Node filesystem dependencies. Do not add a backend, database, game runtime dependency, or new production package.

The saved registry contract is:

    type ContentRegistryV1 = {
      schemaVersion: 1;
      npcs: NPCDefinition[];
      items: ItemDefinition[];
      monsters: MonsterDefinition[];
      monsterLootTables: MonsterLootTableDefinition[];
      quests: QuestDefinition[];
      dialogues: DialogueDefinition[];
      dialogueSets: DialogueSetDefinition[];
      questDialogueGroups: QuestDialogueGroupDefinition[];
      informationDialogues: InformationDialogueDefinition[];
      actionDialogues: ActionDialogueDefinition[];
      merchants: MerchantDefinition[];
    };

The browser source and mixed-save contracts are:

    type RegistrySource = {
      loadRegistry(): Promise<ContentRegistryV1>;
    };

    type SaveRepositoryChangesRequest = {
      maps: GameplayMap[];
      registry?: ContentRegistryV1;
    };

    type SaveRepositoryChangesResponse = {
      maps: GameplayMap[];
      registry?: ContentRegistryV1;
    };

The normalized registry stores linked records once. Ownership traversal maps a selected NPC to its fixed root and all reachable quest/dialogue or merchant records; an item to one item definition; and a monster to its statistics plus loot table.


Revision note (2026-07-30): Created the living plan and recorded the implementation decisions after inspecting the current World Builder and game content registries.

Revision note (2026-07-30 22:45Z): Completed all four milestones, recorded normalization and ownership discoveries, hardened malformed-input validation, documented automated and browser acceptance, and captured the restored repository checksums.

Revision note (2026-07-30 22:57Z): Recorded the responsive registry inspector-width follow-up requested after acceptance.
