# Add item and monster membership authoring to World Builder

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.md`. The World Builder under `world-builder/` already edits saved maps, normalized registry definitions, NPC placements, and monster lairs through one atomic development repository transaction. The game runtime and maps-only World Bundle remain outside this change.


## Purpose / Big Picture

After this work, an author can open the Items or Monsters registry, compose a new stable definition, edit it with the existing typed inspector, and save it into the World Builder repository. Authors can also safely remove unreferenced items or monsters, see every blocking dependency, restore a pending deletion before save, and navigate to content that must be redirected first.

The observable result is that a created item or monster survives Save all changes and reload, a saved deletion disappears only after save, and no deletion can create broken loot, merchant, quest, or monster-lair references. NPC membership, the game runtime, and World Bundle schema version 1 remain unchanged.


## Progress

- [x] (2026-07-31 01:53Z) Read `.agent/PLANS.md`, inspected registry ownership and membership validation, recorded the approved plan, captured all six authoring-file checksums, and ran the existing test baseline.
- [x] (2026-07-31 02:06Z) Implemented pure creation templates, identity and kind mutation, reference indexing, deletion/restoration, membership-aware reset and commit behavior, relaxed prospective membership validation, and focused tests.
- [x] (2026-07-31 02:13Z) Added transient Items and Monsters composers, New/Dirty/Invalid and pending-deletion states, typed provisional controls, blocker details, and navigation to registry or map/lair owners.
- [x] (2026-07-31 02:18Z) Completed atomic repository coverage, documentation, mutable-snapshot test hardening, browser authoring and preview smoke tests, and a real create/save/delete/save cycle that restored all six authoring checksums exactly.


## Surprises & Discoveries

- Observation: three editor-owned authoring snapshots already contain legitimate saved changes, but four tests still require the original seed content.
  Evidence: the initial `pnpm test` run passed 138 tests and failed exact NPC/lair seed assertions after `rookguard_zone2.json`, `npc-placements.json`, and `monster-lairs.json` changed through normal authoring. These data files must be preserved; mutable repository snapshot tests will be converted to structural tests or immutable fixtures.

- Observation: Vite server middleware is not hot-replaced when repository validation code changes.
  Evidence: the first browser save reached an already-running pre-feature middleware instance and was rejected. After restarting Vite, the updated middleware accepted membership changes. A stale browser tab then rejected the valid response client-side, while a cache-busted reload loaded the new saved membership correctly.

- Observation: preview browsing and preview mutation have different locking requirements.
  Evidence: applying the authoring lock to the entire registry list initially disabled entry selection in preview. Registry rows and reference-navigation actions now remain browseable while creation, editing, deletion, reset, restoration, and save stay disabled.


## Decision Log

- Decision: block deletion instead of cascading into independently authored content.
  Rationale: an item or monster should never silently remove quest, merchant, loot, or lair work.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: use transient creation composers and require a valid unique ID before inserting a working registry entry.
  Rationale: identifiers are collection keys and reference targets; invalid key text should not destabilize the normalized draft.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: allow IDs and item kinds to change only before first save, and rewrite provisional references transactionally.
  Rationale: authors can correct new content without creating broken references, while persisted identity remains stable.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: represent saved deletions as the difference between baseline and working membership.
  Rationale: pending deletion and restoration require no new repository schema or persisted tombstone format.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: keep Content Registry schema version 1 and World Bundle version 1 unchanged.
  Rationale: the normalized registry arrays already support variable membership, and the bundle remains intentionally maps-only until the complete content contract is designed.
  Date/Author: 2026-07-31 / User.

- Decision: treat current editor-owned NPC-placement and monster-lair JSON as mutable repository state in tests.
  Rationale: author saves are the product behavior; tests must validate the saved snapshot structurally and keep seed-parity assertions in isolated fixtures rather than rejecting legitimate content changes.
  Date/Author: 2026-07-31 / Codex.


## Outcomes & Retrospective

World Builder now supports repository-backed item and monster membership
authoring without changing NPC membership, runtime content, or World Bundle
v1. Authors can compose every item structure and monsters, edit provisional
identity and item kind, inspect and navigate blockers, stage deletion, restore
pending content, and atomically save membership changes.

Automated validation passes 150 Vitest tests and the production build. Browser
validation covered equipment, weapon, consumable, ingredient, and monster
creation; required weapon skill gating; canonical defaults; provisional kind
conversion; item and monster blocker navigation; pending deletion and restore;
read-only preview; and a real reversible repository save. The final repository
hashes exactly match the captured starting hashes, so validation left no test
content behind.


## Context and Orientation

`world-builder/src/registry/draft.ts` owns detached registry baselines, dirty comparison, reset, and save promotion. `world-builder/src/registry/validateRegistry.ts` validates definitions and currently requires exact top-level membership. `world-builder/src/registry/RegistryEditorView.ts` renders grouped lists and typed inspectors. `world-builder/src/app/WorldBuilderApp.ts` coordinates registry selection, placement and lair drafts, navigation, unload protection, Save all changes, and maps-only export. `world-builder/src/repository/contentRepository.ts` validates the complete prospective repository before atomically replacing source files.

An item can be referenced by monster loot, merchant rows, quest acceptance items, quest reveal requirements, or quest rewards. A monster can be referenced by a monster-lair population. A monster loot table is owned by its monster and therefore moves, deletes, and restores with that definition.

A provisional entry is one present in the working draft but absent from the saved baseline. A pending deletion is one present in the saved baseline but absent from the working draft. Neither concept is serialized separately.


## Plan of Work

Add pure membership templates and reference indexing under `world-builder/src/registry/`. Item templates create structurally valid conditional payloads while leaving authored name and description empty. Monster templates create conservative valid statistics plus an empty owned loot table. Reference indexing reports human-readable owners, stable paths, and navigation targets across the working registry and monster-lair draft.

Extend the registry draft with atomic create, rename, kind-change, delete, restore, reset, compare, serialize, and commit operations. Provisional renames validate before mutation, rewrite item references inside the registry, and rewrite monster references in both the loot table and monster-lair draft. Persisted IDs and item kinds remain immutable. Pending IDs remain reserved until save.

Replace exact item, monster, and loot-table membership assertions with prospective invariants: other top-level memberships stay exact, persisted item kinds stay fixed, and every monster owns exactly one loot table with no orphan. Repository saving continues to validate the complete prospective maps, registry, NPC placements, and lairs before staging.

Add Items and Monsters creation composers above their grouped lists. A committed entry becomes selected and uses the existing inspector, with provisional ID and item-kind controls. Add reference-aware delete or discard actions, a pending-deletions list with Restore, New/Dirty/Invalid states, and navigation callbacks to owning monsters, NPCs, or lair populations. Preview exposes saved content without mutation controls.

Update mutable authoring-snapshot tests so they validate current files structurally and use immutable test fixtures for original-seed behavior. Update the README and preserve maps-only export behavior.


## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Implement the pure registry layer and run focused tests:

    cd world-builder
    pnpm test src/registry/registry.test.ts src/world/monsterLairs.test.ts src/world/npcPlacements.test.ts

Implement UI, app, and repository integration, then run:

    pnpm test
    pnpm run build

Exercise development authoring and production preview on loopback, then finish from the repository root:

    git diff --check
    git status --short


## Validation and Acceptance

Tests must prove every item subtype and equipment type receives the approved defaults; monster creation owns one empty loot table; invalid and duplicate identifiers do not partially mutate drafts; provisional renames rewrite every reference; saved identifiers and item kinds are immutable; and item-kind changes rebuild only the conditional payload.

Deletion tests must cover every item reference source, monster-lair populations, saved confirmation, unsaved discard, pending restoration, ID reservation, monster loot ownership, baseline promotion, unload protection, mixed atomic saves, rollback, and read-only preview. Existing authoring snapshots must validate regardless of legitimate saved membership and position changes.

Browser acceptance requires creating each item kind and a monster, editing provisional identity, following a blocker to its owner, deleting and restoring saved content, saving and reloading reversible changes, and confirming preview controls are read-only. World Bundle v1 bytes must remain dependent only on maps.


## Idempotence and Recovery

Creation composers are transient and do not affect unload protection. Draft mutations remain in memory until the existing atomic save succeeds. A failed save advances no baseline. Saved deletion can be restored until save. Browser save validation must record current source checksums first and restore those exact starting bytes; the existing modified map, NPC-placement, and lair snapshots belong to the user and must not be replaced with historical seed data.


## Artifacts and Notes

Initial authoring checksums:

    rookguard_zone1.json   05cca3d8bc6e30ec6941ef6d741ac2a66026dbff1bf7f386906ea17ae2e261f7
    rookguard_zone2.json   2f51c04de94283d8a4eb1a894d227807d866fd885b79c0768f23cd4d8f1801d5
    zone_1.json            a4746080307619aa83a9047bb342ff61a1b4d9a41f6289881a9339ba7bdaac6d
    registry.json          22307f762d55ad5aa6e2285b2cdec2a89124286dd6125f3907de6a969dbe9f99
    npc-placements.json    576551e56ebcfa24f3e7953a4eb8a35c4dc10a30f66949d8c9c23d845b153650
    monster-lairs.json     3d7a706ee83d12b101b3ba7a5cc67606e462e8c3ccdd50d0c76b34a023c1236c


## Interfaces and Dependencies

Define an editor-owned registry reference carrying its target category and ID, reference kind, owner label, stable path, and optional registry or monster-lair navigation target. Add pure functions for default definition creation, provisional-state detection, reference indexing, membership mutation, reference rewriting, pending deletion, reset, and commit.

Creation defaults are exactly those in the approved plan: blank item name and description; level 1 and zero bonuses for equipment; canonical non-weapon slots; main hand, interval 1, range 1, and an explicitly selected skill for weapons; restoration 1 for consumables; no payload for ingredients; and monster positive fields set to 1 with all nonnegative rewards, combat modifiers, regeneration, chances, and defense set to zero.

Use only the existing TypeScript, DOM, Vite, Pixi, Vitest, and Node filesystem dependencies.


Revision note (2026-07-31): Created the living plan from approved ExecPlan 26, recorded current architecture and decisions, captured user-owned authoring checksums, and documented the mutable-snapshot baseline test discovery.

Revision note (2026-07-31): Completed implementation, recorded the Vite
middleware reload and preview-browsing discoveries, documented the final
authoring workflow, and captured automated plus reversible browser validation.
