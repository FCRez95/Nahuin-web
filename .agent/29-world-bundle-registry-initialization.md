# ExecPlan 29: World Bundle Registry Initialization

This ExecPlan is a living document. The sections `Progress`, `Surprises &
Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to
date as work proceeds. Maintain this document in accordance with
`.agent/PLANS.MD`.

## Purpose / Big Picture

The complete schema-v2 World Bundle already supplies all maps and authored
content, but the game currently activates only its maps. Content definitions
still come from compiled Go builders, and monster statistics and loot come from
mutable package globals. This plan makes the startup-validated bundle the sole
runtime source for the complete content registry.

After this work, NPC definitions, items, monsters, loot tables, quests,
dialogues, dialogue groups, information and action dialogues, and merchants are
all installed from the same bundle and revision as the maps. Current hard-coded
NPC positions and monster-lair topology remain transitional until their later
migration stages. The server rejects invalid or incompatible registry content
before listening.

## Progress

- [x] (2026-07-31) Audited the schema-v2 loader, content registries, monster and
  loot globals, startup order, hard-coded NPC/lair initialization, persistence
  validation, client assets, and test call sites.
- [x] (2026-07-31) Agreed the implementation boundaries: remove the hard-coded
  catalog completely, aggregate monsters and loot into `content.Registry`,
  require transitional runtime anchors, reject incompatible saved characters,
  fix current client item asset names, and activate bundle-authored slime/wolf
  balance immediately.
- [x] (2026-07-31) Created this living ExecPlan before implementation.
- [x] (2026-07-31) Implemented the immutable aggregate content registry,
  World Bundle wire-to-domain conversion, semantic validation, detached
  lookups, and installed-bundle catalog coverage.
- [x] (2026-07-31) Migrated startup, transport, lair initialization, monster
  construction, combat, respawn, and loot to explicit registry dependencies
  with no production fallback.
- [x] (2026-07-31) Removed the compiled content builders and mutable
  monster/loot catalogs, retained only engine-contract identifiers and the
  explicitly transitional NPC placement and lair definitions, and separated
  synthetic content tests from bundle-backed higher-level tests.
- [x] (2026-07-31) Renamed the two mismatched client assets, added installed
  bundle asset/visual consistency coverage, updated documentation, and
  completed the mandatory Go, race, client, World Builder, and diff validation
  matrix.

## Surprises & Discoveries

- Observation: the installed slime and wolf definitions differ materially from
  the old Go globals.
  Evidence: the bundle defines slime as 70 HP, 15 attack, and 10 defense and
  wolf as 100 HP, 20 attack, and 12 defense. Those values become active in this
  stage by explicit decision.

- Observation: the aggregate registry does not currently own all registry
  sections.
  Evidence: `content.Registry` owns item, quest, NPC, dialogue, information,
  action, and merchant registries, while `MonsterTypes` and
  `MonsterLootTables` are mutable package globals.

- Observation: the two newly authored item IDs do not match their client asset
  filenames.
  Evidence: `dripping_vines` maps to `dripping_vine.png`, and
  `support_training_sword` maps to the misspelled
  `support_trainning_sword.png`.

- Observation: production-content test construction is broadly duplicated.
  Evidence: the initial audit found 49 references to `NewDefaultRegistry`
  across server production and test code.

- Observation: importing `worldbundle` from the shared higher-level test
  helper would create a cycle because `worldbundle` constructs `content` and
  world-domain values.
  Evidence: `server/internal/testcontent/registry.go` instead reads only the
  installed artifact's registry JSON into test-only wire shapes and caches the
  resulting immutable registry with `sync.Once`; `internal/content` tests use
  synthetic `RegistryDefinitions` and do not read the artifact.

- Observation: authored slime and wolf balance changes alter characterization
  expectations even though the combat formula itself is unchanged.
  Evidence: the characterization fixture now derives its monster input from
  the installed registry, and the full Go and race suites pass with slime at
  70 HP / 15 attack / 10 defense and wolf at 100 HP / 20 attack / 12 defense.

- Observation: the complete installed bundle can remain private without
  weakening client compatibility checks.
  Evidence: the existing `/world-bundle` projection tests remain green, and
  entry still compares the client-supplied `worldRevision` to the full
  artifact revision.

## Decision Log

- Decision: remove the hard-coded content catalog and every runtime fallback in
  this stage.
  Rationale: retaining a second catalog would preserve drift and let a broken
  bundle start against unrelated content.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: add immutable monster and loot registries to the aggregate
  `content.Registry`.
  Rationale: combat, spawning, loot, persistence, quests, and items must resolve
  content from one installed world identity.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: preserve only transitional runtime anchors rather than exact item
  and monster membership.
  Rationale: World Builder intentionally supports item and monster membership
  evolution, while starter equipment and current hard-coded NPC/lair
  references must remain usable until later migration stages.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: activate bundle-authored slime and wolf statistics and loot now.
  Rationale: loading but not consuming those registry sections would not be a
  complete registry migration.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: reject an individual saved character that references removed
  content.
  Rationale: the current fail-closed admission behavior is safe and avoids a
  database scan, automatic repair, or implicit content migration.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: construct `internal/content` tests only from synthetic
  `RegistryDefinitions`, while higher-level packages use a cached
  installed-bundle registry helper.
  Rationale: this keeps domain validation tests independent of production
  catalog edits, preserves exact catalog assertions in `worldbundle`, and
  avoids package import cycles.
  Date/Author: 2026-07-31 / Codex.

- Decision: resolve a lair population's monster definition once during lair
  initialization and copy the installed statistics into every respawn slot.
  Rationale: respawn behavior must remain bound to the validated startup world
  and must not depend on a mutable global or a later lookup.
  Date/Author: 2026-07-31 / Codex.

## Outcomes & Retrospective

Stage 2 is complete. The installed schema-v2 artifact is now the only
production source for 15 items, five monster definitions, five monster loot
tables, 11 quests, 10 NPC definitions, 44 dialogues, 11 dialogue sets, seven
dialogue groups, one information dialogue, one action dialogue, and one
merchant. Maps and all registry content share revision
`world-bb8e724a8ed1`; authored NPC placements and monster-lair topology remain
dormant exactly as scoped.

Production no longer references `NewDefaultRegistry`, `MonsterTypes`,
`GetMonsterStats`, or global loot rolling. Startup constructs the full
registry only after source checksum verification, validates starter equipment
and transitional NPC/lair anchors, and passes that one registry through
transport and gameplay. Current lairs create 15 slimes and five wolves with
authored statistics and loot; orc, rat, and troll resolve from the registry but
are not spawned.

Automated validation completed successfully:

    cd server && go test ./...
    cd server && go test -race ./internal/content ./internal/world ./internal/combat ./internal/transport
    cd client && pnpm test
    cd client && pnpm run build
    cd world-builder && pnpm test
    cd world-builder && pnpm run build
    git diff --check

The client suite passed 167 tests in 38 files and the World Builder suite
passed 167 tests in 19 files. Both production builds succeeded; their existing
large-chunk warnings remain informational. Authenticated browser acceptance
was not claimed because no game credentials were available in this execution
environment. The automated transport, combat, loot, public-projection, and
asset-consistency tests cover the same changed contracts; entering Stage 2 and
observing combat remains a manual acceptance item when credentials are
available.

## Context and Orientation

`server/internal/worldbundle/` strictly decodes and validates the complete
schema-v2 artifact. It currently converts maps into gameplay-domain values but
retains registry, placement, and lair DTOs as dormant private data.

`server/internal/content/registry.go` constructs an aggregate registry from
nine positional definition slices and can construct a compiled default
catalog. Monster definitions in `monster.go` and loot tables in `loot.go` are
separate mutable globals. `server/cmd/game-server/main.go` loads the World
Bundle and then independently constructs that default catalog.

Runtime monsters copy their statistics at creation, so respawn slots can retain
the installed definition without consulting a global catalog later. Combat
already receives the aggregate registry for item, quest, and NPC behavior;
loot rolling and monster battle-stat calculation are the remaining global
content paths.

## Plan of Work

First, introduce `RegistryDefinitions`, `MonsterDefinition`,
`MonsterLootTableDefinition`, `MonsterRegistry`, and `MonsterLootRegistry`.
Change `NewRegistry` to accept the structured definition graph, build every
immutable subregistry, and validate all local and cross-registry semantics.
Every lookup and enumeration must return detached nested data.

Second, convert the already checksum-validated World Bundle registry DTOs into
domain definitions without using domain values for checksum reconstruction.
Store the resulting registry on `LoadedBundle`. Enforce World Builder semantic
parity plus concrete runtime safety, while leaving authored placement and lair
cross-validation deferred.

Third, require explicit registry dependencies in startup, transport,
hard-coded lair initialization, monster creation, combat, and loot. Resolve
monster definitions during lair installation, store copied statistics on
respawn slots, and derive battle stats from runtime monsters. Validate starter
equipment and current NPC/lair anchors before the listener is created.

Fourth, remove the compiled content builders and mutable monster/loot globals.
Move stable IDs still referenced by transitional gameplay into constant-only
files. Replace higher-level `NewDefaultRegistry` test usage with one cached
installed-bundle helper; keep content package unit tests synthetic to avoid an
import cycle.

Finally, repair the two item filenames, add installed-bundle client
compatibility tests, update documentation, and run the complete Go, race,
client, World Builder, and repository validation matrix.

## Concrete Steps

Work from the repository root:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web

Run focused Go tests while migrating:

    cd server
    go test ./internal/content ./internal/worldbundle
    go test ./internal/world ./internal/combat ./internal/transport

Run final validation:

    cd server
    go test ./...
    go test -race ./internal/content ./internal/world ./internal/combat ./internal/transport

    cd ../client
    pnpm test
    pnpm run build

    cd ../world-builder
    pnpm test
    pnpm run build

    cd ..
    git diff --check

## Validation and Acceptance

Registry unit tests cover every definition family, deep-copy isolation,
duplicates, malformed identifiers, conditional item fields, monster ranges and
elements, loot ownership, cross-references, dialogue graph semantics, and
runtime-safe numeric conversion.

World Bundle tests prove that the installed artifact constructs 10 NPCs, 15
items, five monsters and loot tables, 11 quests, 44 dialogues, 11 dialogue
sets, seven groups, one information dialogue, one action dialogue, and one
merchant. Re-checksummed semantically invalid registries must fail, while
registry construction must not alter the source identity or public projection.

Startup and runtime tests prove that missing starter, NPC, slime, or wolf
anchors fail before listening; current hard-coded lairs create 15 authored-stat
slimes and five authored-stat wolves; respawns retain those statistics; loot is
registry-backed; and orc, rat, and troll remain registered but unspawned.

Client consistency tests read the installed bundle and prove that every item
has an exact image and every NPC visual is supported. The HTTP endpoint remains
maps-only and byte-stable.

## Idempotence and Recovery

All automated content construction is read-only. The installed bundle is not
rewritten. Asset renames are ordinary tracked moves. If implementation stops
mid-migration, retain the last compiling milestone and update `Progress`; do
not introduce a runtime fallback to make a partial registry appear usable.

## Artifacts and Notes

The installed artifact remains
`server/data/world/nahuin-world.json`, revision `world-bb8e724a8ed1`. Its exact
bytes and public projection must remain unchanged.

## Interfaces and Dependencies

Define:

    type MonsterDefinition struct {
        MonsterID string
        Stats     MonsterStats
    }

    type MonsterLootTableDefinition struct {
        MonsterID string
        Entries   []LootTableEntry
    }

    type RegistryDefinitions struct {
        Items                []ItemDefinition
        Monsters             []MonsterDefinition
        MonsterLootTables    []MonsterLootTableDefinition
        Quests               []QuestDefinition
        NPCs                 []NPCDefinition
        Dialogues            []DialogueDefinition
        DialogueSets         []DialogueSetDefinition
        DialogueGroups       []QuestDialogueGroupDefinition
        InformationDialogues []InformationDialogueDefinition
        ActionDialogues      []ActionDialogueDefinition
        Merchants            []MerchantDefinition
    }

    func NewRegistry(RegistryDefinitions) (*Registry, error)
    func (*Registry) Monsters() *MonsterRegistry
    func (*Registry) MonsterLoot() *MonsterLootRegistry
    func (*LoadedBundle) ContentRegistry() *content.Registry

Transport constructors require one non-nil `*content.Registry`. Monster-lair
initialization requires one non-nil `*content.MonsterRegistry`. Loot rolling
requires the installed `MonsterLootRegistry`. Use only the Go standard library
and existing TypeScript dependencies.

Revision note (2026-07-31): Created the initial living ExecPlan from the
approved Stage 2 design after auditing the current bundle, content, runtime,
client, and test architecture.

Revision note (2026-07-31): Marked Stage 2 complete after implementing the
bundle-backed registry, explicit runtime dependency flow, hard-coded catalog
retirement, client asset consistency checks, documentation updates, and the
full automated validation matrix. Recorded the import-cycle-safe test helper
design and the authenticated-browser limitation so a future contributor can
reproduce the final state without prior conversation context.
