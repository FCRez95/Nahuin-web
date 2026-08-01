# ExecPlan 30: World Bundle Monster-Lair Initialization

This ExecPlan is a living document. The sections `Progress`, `Surprises &
Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must remain current
under `.agent/PLANS.MD`.

## Purpose / Big Picture

The complete schema-v2 World Bundle already owns the game's maps and content
registry, but the server still creates monsters from two compiled transitional
lair layouts. This stage makes the private `monsterLairs` section authoritative
for every lair, population, spawn point, and respawn delay while retaining the
existing combat, loot, interest, and client wire contracts.

After completion, startup creates all 151 authored Stage 2 monsters before
listening. Their definitions and loot come from the already installed registry,
their stable runtime IDs come from authored hierarchy IDs, and invalid lair
content fails startup atomically. Hard-coded NPC positions remain active until
the later NPC-placement migration.

## Progress

- [x] (2026-07-31) Audited the bundle wire shape, World Builder validation,
  runtime lair lifecycle, startup ordering, client presentation, interest
  geometry, documentation, and the installed seven-lair artifact.
- [x] (2026-07-31) Locked product decisions: activate all 151 spawn points,
  preserve `wolfslimes_noth_village`, respawn when due despite occupancy, keep
  current labeled-circle rendering, and record performance without a gate.
- [x] (2026-07-31) Created this living ExecPlan before implementation.
- [x] (2026-07-31) Convert and semantically validate the bundle lair hierarchy and expose
  detached domain definitions.
- [x] (2026-07-31) Migrate runtime initialization and stable slot identity to authored data.
- [x] (2026-07-31) Retire transitional lair builders and add installed-world coverage and
  non-gating benchmarks.
- [x] (2026-07-31) Update documentation and complete the full validation matrix.

## Surprises & Discoveries

- Observation: the authored world expands the active population from 20 to
  151 monsters.
  Evidence: the bundle contains seven lairs, 30 locations, 52 populations, and
  spawn totals of 36 slimes, 59 wolves, 21 rats, 10 orcs, and 25 trolls.

- Observation: lair and location anchors are editor metadata rather than spawn
  cells.
  Evidence: two current `orc_cave` location anchors are blocked, while every
  actual spawn point is authored to fit the map with radius 0.35.

- Observation: authored identity already supplies a stable composite key.
  Evidence: all 151 `lair/location/population/spawn` references are unique and
  the longest installed ID is 55 bytes.

- Observation: the densest initial interest area does not contain the entire
  population.
  Evidence: at most 28 authored spawn points fall within the transport's
  15-tile exit radius at one map position.

- Observation: current camera geometry narrows the installed initial snapshot
  further than the static exit-radius estimate.
  Evidence: the bundle-backed transport test measured a maximum of 20 visible
  monsters while evaluating every authored monster position as a viewer
  position.

- Observation: the 151-slot topology remains a small part of one 150 ms cycle
  on the development machine.
  Evidence: repeatable Apple M2 benchmarks measured approximately 0.444 ms for
  complete lair initialization, 0.002 ms for steady reconciliation, and
  0.270 ms for the benchmarked monster effects/reconciliation/movement/attack
  cycle. These observations are intentionally non-gating.

## Decision Log

- Decision: generate monster IDs as
  `{lairId}/{locationId}/{populationId}/{spawnPointId}`.
  Rationale: identity survives child-array reordering and remains directly
  traceable to authored content.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: allow an empty global lair list but require non-empty children for
  every declared lair, location, and population.
  Rationale: a world may intentionally contain no monsters, while partial
  hierarchy nodes cannot create meaningful runtime state.
  Date/Author: 2026-07-31 / Codex.

- Decision: preserve due-time respawning even when runtime occupancy exists.
  Rationale: this is current gameplay behavior and prevents indefinite slot
  starvation; existing movement rules let overlapping bodies separate.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: validate against authored and currently active NPC positions but
  activate only the hard-coded positions in this stage.
  Rationale: the lairs must be safe now and compatible with the later NPC
  migration without prematurely changing NPC gameplay.
  Date/Author: 2026-07-31 / User and Codex.

## Outcomes & Retrospective

The server now accepts only the startup-validated bundle definitions as its
monster-lair source. The installed artifact produces seven lairs, 30
locations, 52 populations, and 151 monsters with stable authored composite
IDs. Slime, wolf, rat, orc, and troll totals match the artifact, restart
reconstruction preserves IDs and statistics, and every population retains its
own delay. The compiled transitional builders and index-generated slot IDs are
gone.

The complete Go suite, required race suites, client tests/build, World Builder
tests/build, benchmarks, source audits, and diff checks pass. Client coverage
proves all five installed types continue through the generic labeled-circle
path, and transport coverage proves an initial viewer does not receive all 151
monsters.

Authenticated browser acceptance remains manual: the available browser reached
the local login page, but no authenticated session or credentials were
available. No claim is made for interactive combat, loot, or authored-region
inspection in that browser run.

## Context and Orientation

`server/internal/worldbundle/` strictly validates the source identity and
currently retains lair DTOs without converting them. `server/internal/world/
monster_lairs.go` owns runtime slots, death removal, independent deadlines, and
same-ID respawn, but also contains the compiled transitional definitions.
`server/cmd/game-server/main.go` loads the bundle, constructs NPCs through the
transport server, and then installs those transitional lairs before opening the
listener.

The World Builder lair snapshot has four identity levels: lair, location,
population, and spawn point. Lair and location positions are visual grouping
anchors. Population `monsterId` references the bundle registry and
`respawnDelayMs` applies to every spawn point in that population.

## Plan of Work

First, expand the world-domain definitions to preserve anchors and all authored
IDs. Convert the DTO hierarchy only after checksum verification, enforce map,
registry, duration, collision, and NPC semantics, store detached definitions on
`LoadedBundle`, and prove the public projection is unchanged.

Second, update runtime initialization to derive one slot from each authored
spawn point. Preserve the flattened runtime slot model while carrying authored
population and spawn-point identity for diagnostics. Add explicit initialization
state so an empty snapshot is installed once. Keep construction atomic and copy
registry monster stats into each slot.

Third, switch startup to the bundle accessor, remove the compiled layouts, log
aggregate counts, migrate runtime tests to the installed artifact, and add
benchmarks for initialization and the 150 ms core monster cycle.

Finally, update documentation, retain generic client rendering, run every Go,
race, client, World Builder, benchmark, and diff check, and record authenticated
browser acceptance as manual if credentials are unavailable.

## Concrete Steps

From the repository root, use focused tests during implementation:

    cd server
    go test ./internal/worldbundle ./internal/world
    go test ./cmd/game-server ./internal/transport ./internal/combat

Run final validation:

    cd server
    go test ./...
    go test -race ./internal/worldbundle ./internal/world ./internal/combat ./internal/transport
    go test -run '^$' -bench 'MonsterLair|InstalledWorldMonster' -benchmem ./internal/world ./internal/transport
    cd ../client && pnpm test && pnpm run build
    cd ../world-builder && pnpm test && pnpm run build
    cd .. && git diff --check

## Validation and Acceptance

The installed artifact must expose exactly seven detached definitions and
initialize exactly 151 monsters with the documented per-type totals. Semantic
mutations that are validly re-checksummed must fail for missing references,
unsafe numbers, bad hierarchy, blocked cells, overlaps, and duration overflow.
Runtime tests must demonstrate atomicity, stable composite IDs, authored delay,
copied statistics, unconditional occupied respawn, empty one-time installation,
and unchanged publication ordering.

Transport tests must prove interest filtering avoids sending the whole zone to
ordinary viewers and that no private lair data enters the public bundle.
Benchmarks record allocation and timing evidence but impose no machine-dependent
CI limit. Browser acceptance visits authored hotspots and exercises every
monster type when credentials are available.

## Idempotence and Recovery

The installed artifact is read-only and remains revision
`world-bb8e724a8ed1`. Startup constructs candidate lairs and monsters before
committing either map. Retrying tests or restarting the server is safe; runtime
timers are intentionally reconstructed. No fallback or partial installation is
permitted.

## Artifacts and Notes

The source bundle remains `server/data/world/nahuin-world.json`. Its public map
projection and checksum must remain byte-stable. The authored typo
`wolfslimes_noth_village` is intentionally part of stable runtime identity.

## Interfaces and Dependencies

Define the four-level domain hierarchy from the approved plan and add:

    func (*LoadedBundle) MonsterLairDefinitions() []world.MonsterLairDefinition

`State.InitializeMonsterLairs` continues to require an explicit immutable
`*content.MonsterRegistry` and a startup time. It accepts empty definitions,
rejects a second invocation, and has no default source. Use only the Go standard
library and existing project dependencies.

Revision note (2026-07-31): Created the initial living ExecPlan from the
approved Stage 3 design and recorded the artifact counts and product decisions
that govern implementation.

Revision note (2026-07-31): Completed bundle conversion, runtime activation,
installed-world validation, generic-client coverage, documentation, and
non-gating measurements. Recorded authenticated browser acceptance as a manual
limitation.
