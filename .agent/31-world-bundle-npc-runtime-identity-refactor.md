# ExecPlan 31: Introduce First-Class NPC Placement Identity

This ExecPlan is a living document. The sections `Progress`, `Surprises &
Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must remain current
under `.agent/PLANS.MD`.

## Purpose / Big Picture

The World Builder can author several placed instances of one reusable NPC
definition, but the game currently treats the definition's `npcId` as both the
content identity and the unique runtime entity identity. This prevents duplicate
placements and makes activating the bundle's placement section unsafe.

After this stage, every runtime NPC has a unique `placementId` used for world
state, spatial indexing, rendering, selection, and commands, plus an `npcId`
used to resolve its reusable dialogue, quest, action, merchant, visual, and
collision definition. The current ten compiled coordinates remain active so the
identity refactor can be verified independently from the later placement
activation.

## Progress

- [x] (2026-07-31 19:07Z) Audited the current World Builder placement model,
  server runtime, protocol messages, interaction handlers, spatial index,
  client controllers, tutorial automation, installed artifact, and dirty
  worktree.
- [x] (2026-07-31 19:07Z) Locked the two-stage migration and coordinated
  protocol-break decisions with the user.
- [x] (2026-07-31 19:07Z) Created this living ExecPlan without altering the
  installed World Bundle or the in-progress Stage 3 changes.
- [x] (2026-07-31 19:41Z) Refactored server placement initialization, runtime
  identity, spatial indexing, and explicit startup installation while
  preserving all Stage 3 changes.
- [x] (2026-07-31 19:41Z) Migrated protocol and transport commands from
  definition `npcId` targets to runtime `placementId` targets and added a
  six-command legacy-wire rejection regression.
- [x] (2026-07-31 19:41Z) Migrated client validation, rendering, controllers,
  networking, and the automatic Gateway Crystal interaction.
- [x] (2026-07-31 20:21Z) Updated the development, architecture, server, root,
  and World Builder documentation and passed the complete Go, race, client,
  World Builder, build, formatting, and diff validation matrix. Browser
  acceptance reached the local login screen but could not enter an
  authenticated character without credentials.

## Surprises & Discoveries

- Observation: placement activation is not merely a coordinate-source swap.
  Evidence: `State.NPCs`, the spatial index, every NPC command, merchant and
  action correlation, quest range validation, and the client's render map are
  all currently keyed by the reusable definition `npcId`.

- Observation: the installed bundle deliberately differs from three active
  transitional coordinates.
  Evidence: the bundle places Crys at `(31,25)`, the Dual Wielding Instructor
  at `(110,46)`, and his brother at `(7,81)`, while this stage must retain
  `(30,31)`, `(31,31)`, and `(15,47)` respectively.

- Observation: the automatic Stage 2 tutorial currently reaches directly into
  the client scene by definition ID.
  Evidence: `RookGuardStageTwoController` calls `npcById` and `interact` with
  `rookguard_gateway_crystal`, so it must first resolve a runtime placement
  after the protocol split.

- Observation: interaction failure correlation still used only the request ID
  after the initial client migration.
  Evidence: a response for a different placement could settle
  `NPCController`'s current request; the focused regression now proves the
  controller ignores that response until both request and placement match.

- Observation: transport tests require real loopback HTTP and WebSocket
  listeners.
  Evidence: the focused and full transport checks must run outside the
  filesystem/network sandbox; after doing so the migrated transport suite
  passed.

- Observation: the complete race-enabled transport package is much slower
  than its ordinary run but remains clean.
  Evidence: ordinary `go test ./...` completed the transport package in
  `25.507s`; `go test -race` completed it in `310.115s` with no race report.

- Observation: the available browser session has no authenticated Nahuin
  account.
  Evidence: the local client and server both returned HTTP 200 and the browser
  rendered the login form, but entering Stage 2 would require transmitting
  account credentials or creating an account, neither of which was available
  or authorized.

## Decision Log

- Decision: split the remaining migration into an identity refactor followed
  by bundle placement activation.
  Rationale: this keeps the broad protocol/runtime change independently
  verifiable while preserving current gameplay coordinates.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: use an explicit coordinated wire break.
  Rationale: snapshots should expose both meanings without overloading
  `npcId`; all commands will target `placementId`, and no ambiguous
  definition-ID fallback will survive when duplicate placements become active.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: keep quest ownership and NPC-interaction action facts keyed by
  definition `npcId`.
  Rationale: multiple placements of one definition intentionally share the
  same authored quest, dialogue, action, and merchant behavior.
  Date/Author: 2026-07-31 / Codex.

- Decision: resolve the automatic Gateway Crystal interaction from the
  snapshot's definition ID and then target the nearest placement.
  Rationale: this avoids compiling a World Builder placement ID into the client
  while still sending an unambiguous runtime entity identity.
  Date/Author: 2026-07-31 / Codex.

## Outcomes & Retrospective

Stage 4 is complete. Runtime NPCs now expose unique placement identity and
reusable definition identity; state storage, deterministic copies, spatial
entries, interaction targeting, actions, merchant trading, healing source
identity, snapshots, client views, pending correlation, and automatic tutorial
interaction all use the placement identity where entity identity is required.
Quest ownership, NPC-interaction action facts, dialogue, visual, radius,
action, and merchant resolution continue to use the definition identity.

The transitional builder retains all ten current coordinates while using the
installed bundle's placement IDs. Initialization is explicit, atomic, ordered
before lairs, and one-time even for an empty collection. Server construction no
longer creates fallback NPCs, and all six old `npcId`-only target commands fail
as `invalid_payload`.

Automated validation passed:

    cd server && go test ./...
    cd server && go test -race ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
    cd client && pnpm test
    cd client && pnpm run build
    cd world-builder && pnpm test
    cd world-builder && pnpm run build
    git diff --check
    gofmt -l server

The client reported 39 passing files and 176 passing tests. World Builder
reported 19 passing files and 167 passing tests. Both production builds
completed with their existing non-gating large-chunk warnings. The installed
artifact still reports revision `world-bb8e724a8ed1` and was not modified.

Authenticated browser gameplay remains a manual limitation because the
available local browser stopped at the login form and no credentials were
available. Stage 5 remains responsible for converting, fully validating, and
activating the private bundle placement section and deleting the transitional
coordinates.

## Context and Orientation

`world-builder/src/world/types.ts` defines a placement as a stable
`placementId`, a referenced definition `npcId`, a zone, and a position. The
installed complete bundle contains ten such placements, but
`server/internal/world/state_npcs.go` still defines a private hard-coded list
without placement identity. `RuntimeNPC` contains only `NPCID`, and
`State.NPCs` is keyed by that field.

The Go protocol under `server/internal/protocol/` projects NPC snapshots and
defines interaction, quest, action, and merchant request payloads. Transport
handlers under `server/internal/transport/` use the incoming `npcId` both to
find a runtime body and to resolve content. The client mirrors that assumption
in `client/src/shared/types.ts`, `client/src/game-new/npcs/`, merchant and quest
controllers, and `GameConnection`.

A placement identity identifies one static body in the world. A definition
identity identifies reusable content in `content.Registry`. This stage changes
only the identity plumbing. The private bundle, public maps-only projection,
world revision `world-bb8e724a8ed1`, and all ten current coordinates remain
unchanged.

## Plan of Work

First, define `world.NPCPlacementDefinition`, add `PlacementID` to
`RuntimeNPC`, and replace the private hard-coded list with a detached
`DefaultRookGuardNPCPlacements` transitional builder. Change
`InitializeNPCs` to accept definitions and a registry, reject duplicate
placement IDs while permitting duplicate NPC IDs, validate the whole candidate
set, require it to run before lair initialization, and install it atomically.
Track explicit one-time NPC initialization so an intentionally empty world is
distinguishable from an uninitialized state.

Second, key all world and spatial operations by placement ID. Remove the
transport constructor fallback and have production and tests initialize NPCs
explicitly before server construction. Range, collision, and entity lookup use
the selected placement, while registry lookups use `RuntimeNPC.NPCID`.

Third, change the wire contract. NPC snapshots contain `placementId` and
definition `npcId`. Interaction, quest, action, buy, and sell requests target
`placementId`; correlated action, merchant, and interaction responses use the
same field. An old request containing only `npcId` lacks the required target
and fails as `invalid_payload`.

Fourth, key client views and pending operations by placement ID. Snapshot
validation requires unique placement IDs and allows repeated definition IDs.
The Stage 2 tutorial finds the nearest Gateway Crystal definition in the
current snapshot, then interacts with its placement ID.

Finally, document the contract and deferred activation boundary, add duplicate
definition and legacy-wire regression tests, and run the complete Go, race,
client, World Builder, build, and diff checks.

## Concrete Steps

Use focused checks while implementing from the repository root:

    cd server
    go test ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
    cd ../client
    pnpm test

Run final validation:

    cd server
    go test ./...
    go test -race ./internal/world ./internal/interaction ./internal/protocol ./internal/transport
    cd ../client && pnpm test && pnpm run build
    cd ../world-builder && pnpm test && pnpm run build
    cd .. && git diff --check

## Validation and Acceptance

World tests must prove that two placements can reference one definition,
placement IDs are unique and spatially addressable, invalid candidates do not
partially mutate state, empty initialization is valid and one-time, and
initialization after lairs fails. Server construction must fail when NPC state
was never explicitly initialized.

Protocol and transport tests must prove snapshots carry both IDs, all NPC
commands target placements, quest giver and action-fact semantics still use
definition IDs, and old `npcId`-only commands fail closed. Client tests must
render duplicate-definition placements independently, correlate operations by
placement ID, reject duplicate placement IDs, and resolve the automatic
Gateway Crystal interaction through a snapshot placement.

Manual browser acceptance keeps all ten NPCs at their existing positions and
confirms conversations, quests, healing, and merchant trading send
`placementId`. Authenticated acceptance may be recorded as unavailable if no
credentials exist; automated acceptance remains mandatory.

## Idempotence and Recovery

All source edits are retryable. NPC initialization builds a detached candidate
map and only commits after validation. The installed artifact is read-only and
must not be regenerated. Existing dirty Stage 3 files belong to the preceding
work and must be preserved; overlapping edits must extend rather than revert
them.

## Artifacts and Notes

The stable source artifact is `server/data/world/nahuin-world.json`. Stage 4
uses placement IDs matching that artifact in the transitional builder but does
not read its placement section at runtime. Stage 5 will add the bundle accessor
and activate the authored coordinates.

## Interfaces and Dependencies

Define in the world package:

    type NPCPlacementDefinition struct {
        PlacementID string
        NPCID       string
        ZoneID      string
        Position    Position
    }

    func DefaultRookGuardNPCPlacements() []NPCPlacementDefinition

    func (*State) InitializeNPCs(
        []NPCPlacementDefinition,
        *content.Registry,
    ) error

`RuntimeNPC` exposes both `PlacementID` and `NPCID`. `NPCSnapshot` mirrors both.
No new third-party dependency, database schema, HTTP endpoint, or World Bundle
schema is introduced.

Revision note (2026-07-31): Created the initial living ExecPlan from the
approved Stage 4 design and recorded the dirty-worktree preservation boundary.

Revision note (2026-07-31): Recorded the completed runtime, protocol, and
client migrations, the placement-aware interaction correlation fix, and the
remaining final validation work.

Revision note (2026-07-31): Marked Stage 4 complete with automated validation
evidence, preserved-artifact confirmation, and the authenticated-browser
limitation.
