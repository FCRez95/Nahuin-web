# ExecPlan 28: World Bundle v2 Map Initialization

This ExecPlan is a living document. The sections `Progress`, `Surprises &
Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to
date as work proceeds. Maintain this document in accordance with
`.agent/PLANS.MD`.

## Purpose / Big Picture

Before this plan, the game initialized its maps from a schema-v1, maps-only
World Bundle and returned that entire artifact to the browser. World Builder
can now export a schema-v2 bundle containing maps, the content registry, NPC
placements, and monster lairs. This slice makes that complete artifact the
server's private startup input while leaving every non-map gameplay system on
its current hard-coded data.

After this change, the server accepts only a complete, structurally valid v2
bundle, verifies its full content address before listening, installs all three
maps, and generates a public map projection for the browser. The browser
independently verifies that projection and uses its `worldRevision` for entry
compatibility. Registry, placement, and lair data are retained but remain
dormant for later migration slices.

## Progress

- [x] (2026-07-31) Inspected the existing v1 server/client loaders, complete
  exporter, canonicalization rules, installed and temporary artifacts, startup
  sequence, endpoint, entry revision flow, tests, and documentation.
- [x] (2026-07-31) Agreed the migration boundaries: v2-only server input,
  server-private complete artifact, public checksummed map projection, strict
  dormant wire validation, current hard-coded registry/NPC/lair runtime, and
  correctness-only large-map acceptance.
- [x] (2026-07-31) Created this living ExecPlan before implementation.
- [x] (2026-07-31) Installed the supplied complete bundle at the stable server
  path and removed the verified temporary root artifacts.
- [x] (2026-07-31) Implemented strict v2 wire loading, full identity
  verification, dormant content retention, and deterministic public projection
  generation.
- [x] (2026-07-31) Migrated the HTTP and client boundaries to the public
  projection.
- [x] (2026-07-31) Refreshed transitional hard-coded expectations and
  publication/architecture documentation.
- [x] (2026-07-31) Passed all Go tests, 166 client tests and build, 167 World
  Builder tests and build, runtime endpoint inspection, and repository
  consistency checks.
- [ ] Perform the credentialed Stage 1/Stage 2 visual traversal. The local
  browser has no authenticated Supabase session; automated installed-map,
  collision, scene-transition, and endpoint tests cover the same code paths.

## Surprises & Discoveries

- Observation: the three maps in the complete bundle are semantically
  identical to the currently installed expanded v1 maps.
  Evidence: their independently computed maps-only identity is
  `world-cc2981fc4a24`, while the complete artifact identity is
  `world-bb8e724a8ed1`.

- Observation: returning the complete v2 artifact through the existing endpoint
  would disclose content that is not currently a public runtime contract.
  Evidence: the artifact contains quests, dialogues, merchant prices, monster
  spawn structure, and loot probabilities.

- Observation: Stage 2 now contains 21,600 dense tiles at 180 by 120, while the
  client still renders one Pixi sprite per tile.
  Evidence: the saved map and complete artifact both contain those dimensions
  and tile count. Renderer optimization is intentionally deferred in this
  slice.

- Observation: the current transitional runtime has already removed two wolf
  locations and moved the brother NPC independently of authored v2 content.
  Evidence: `monster_lairs.go` retains only the north wolf location and
  `state_npcs.go` places the brother at `(15,47)`.

- Observation: the artifact's authoritative checksum suffix differed from an
  early analysis note while retaining the same twelve-character revision.
  Evidence: both the embedded value and the independent Go reconstruction are
  `sha256:bb8e724a8ed1ad302a44d48c7d3eea5c8fc544bed79dc72ba97138adfbdc854f`.
  The implementation and this plan use the artifact value.

- Observation: the final public projection is 1,125,226 compact bytes; its
  checksum input, which excludes the checksum field, is 1,125,141 bytes.
  Evidence: independent Node construction, Go construction, browser
  inspection, and the served response agree on checksum
  `sha256:c548a1062383c562f8f4111b517c8fbc729b811b09e0b19305b4635de60c01a9`.

- Observation: credential-free browser acceptance reaches the authentication
  route but cannot construct a `GameClient`.
  Evidence: the local browser displayed the login form. The same browser
  successfully inspected the Vite-proxied public projection and found no
  private fields.

## Decision Log

- Decision: accept only schema v2 at the server startup boundary.
  Rationale: schema v1 is now an explicit compatibility export for older game
  builds and must not silently omit future authoritative content.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: expose a generated schema-v1 client map projection rather than the
  complete source artifact.
  Rationale: the browser needs maps and the authoritative revision, not private
  future gameplay definitions.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: hash `{schemaVersion, worldRevision, maps}` for the projection.
  Rationale: the client-visible maps must be cryptographically bound to the
  complete world revision used by WebSocket entry.
  Date/Author: 2026-07-31 / Codex.

- Decision: strictly validate dormant v2 wire structure now but defer its
  gameplay semantics.
  Rationale: startup should detect corrupted or incompatible exports without
  prematurely coupling this map slice to later registry, lair, or NPC
  initialization designs.
  Date/Author: 2026-07-31 / User and Codex.

- Decision: keep current hard-coded registry, NPC, and lair initialization.
  Rationale: authored content activation belongs to later ordered migration
  slices.
  Date/Author: 2026-07-31 / User and Codex.

## Outcomes & Retrospective

Stage 1 is implemented. The server now treats the complete schema-v2 artifact
as private startup input, strictly validates its full wire structure and
content identity, retains dormant registry/placement/lair content, and installs
only its three maps. It generates one compact public map projection whose
checksum binds the maps to the authoritative full-world revision.

The client independently validates that projection, rejects a leaked complete
v2 artifact, indexes all maps locally, and sends `worldRevision` during entry.
Current hard-coded content registries, NPCs, and the two transitional lairs
remain authoritative.

Final automated evidence:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    # all packages pass

    cd client
    pnpm test
    # 37 files, 166 tests pass
    pnpm run build
    # TypeScript and Vite production build pass

    cd world-builder
    pnpm test
    # 19 files, 167 tests pass
    pnpm run build
    # TypeScript and Vite production build pass

The runtime server logged revision `world-bb8e724a8ed1` and three maps before
listening. HTTP inspection returned JSON/no-store headers, ETag
`"world-bb8e724a8ed1"`, and 1,125,226 projection bytes. Browser inspection
confirmed exact root fields `schemaVersion`, `worldRevision`, `checksum`, and
`maps`; three maps; 180-by-120 Stage 2; 21,600 Stage 2 tiles; and no private
sections. Because `renderMap` still creates one sprite per tile, the Stage 2
terrain sprite count is 21,600. Render timing and visual traversal remain a
credentialed manual follow-up; optimization has not been introduced.

## Context and Orientation

`world-builder/src/bundle/completeWorldBundle.ts` is the source of truth for the
schema-v2 envelope and checksum payload. Registry property ordering is defined
by `world-builder/src/registry/canonicalizeRegistry.ts`; placement and lair
ordering are defined by their corresponding canonicalizers. Maps are ordered by
zone ID and their tiles by `y` then `x`.

`server/internal/worldbundle` currently decodes schema v1 directly into gameplay
map structs and retains the source bytes for the HTTP endpoint. It must instead
use dedicated v2 wire DTOs, construct gameplay maps only after validation, keep
the complete artifact private, and retain a deterministic client projection.

`server/cmd/game-server/main.go` loads the bundle before constructing the
listener and already installs its map registry atomically. The transport server
already stores the active revision and rejects incompatible normal object-form
entry before authorization or persistence work.

`client/src/game-new/map/WorldBundleRepository.ts` performs independent strict
validation and indexes maps. Its public contract changes from the old source
artifact fields to `schemaVersion`, `worldRevision`, `checksum`, and `maps`.

## Plan of Work

First, install the supplied `nahuin-world-bb8e724a8ed1.json` bytes at
`server/data/world/nahuin-world.json`. Compare the installed bytes and file
SHA-256 before removing both root artifacts.

Second, model the exact schema-v2 wire shape in Go. Decode one JSON value with
unknown-field rejection, validate required fields and primitive kinds including
the schema's explicit nullable fields, require canonical top-level collection
ordering, and fully validate maps. Re-encode the fixed-order checksum payload,
verify SHA-256 and revision, retain the dormant documents, and construct the
detached indexed gameplay map registry.

Third, generate compact public JSON with exact root fields
`schemaVersion`, `worldRevision`, `checksum`, and `maps`. Its checksum input is
the same object without `checksum`, in fixed property order. Retain those bytes
at startup and serve them through the existing public GET handler with the full
world revision as ETag.

Fourth, update the client validator and registry to consume that projection.
The projection checksum is verified independently, but `worldRevision` is sent
to `GameConnection`. Existing one-shot loading, exact local map lookup,
terminal unknown-zone behavior, and revision-mismatch presentation remain.

Finally, update focused tests, transitional hard-coded expectations, and
documentation. Record Stage 2 sprite count and initial render observations
without adding a performance threshold or renderer changes.

## Concrete Steps

Work from `/Users/fabiorezende/Documents/gihub/Nahuin-web`.

After server wire and projection work:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/worldbundle ./cmd/game-server

After HTTP integration:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/transport

After client migration:

    cd ../client
    pnpm test
    pnpm run build

Final verification:

    cd ../server
    GOCACHE=/tmp/nahuin-go-cache go test ./...

    cd ../client
    pnpm test
    pnpm run build

    cd ../world-builder
    pnpm test
    pnpm run build

## Validation and Acceptance

Server tests cover the installed v2 artifact, v1 rejection, exact wire shape,
primitive and null failures, checksum and revision mismatches, canonical
collection order, malformed maps, and identity changes in every dormant
section. Startup must install all three maps before a listener can be created.

HTTP tests prove deterministic projection bytes and checksum, public GET access,
JSON/no-store/revision-ETag headers, method rejection, and absence of all
private sections.

Client tests cover exact projection fields, malformed JSON, HTTP failure,
unsupported schema, checksum changes caused by either revision or maps,
canonical maps, duplicate cells, one-time loading, local lookup, complete-v2
artifact rejection, and revision transmission.

Automated and manual acceptance must show the 180-by-120 Stage 2 map is
renderable and collidable, `/world-bundle` is requested once, and `/maps/` is
never requested. Performance measurements are informational only.

## Idempotence and Recovery

Bundle installation is safe to retry: if the stable file already byte-matches
the exported artifact, leave it in place. Remove root artifacts only after the
stable file compares equal. A previously valid complete bundle can restore
startup if a future replacement is invalid.

Tests mutate only in-memory fixtures or temporary files. Do not rewrite World
Builder authoring JSON. Preserve current hard-coded runtime content until its
later migration stage.

## Artifacts and Notes

Complete candidate:

    filename: nahuin-world-bb8e724a8ed1.json
    file bytes: 2,747,807
    file SHA-256: 636b1175c662c827ac6984bce24df735a914fb635a331cfe11247d41300d9a2e
    bundle revision: world-bb8e724a8ed1
    bundle checksum: sha256:bb8e724a8ed1ad302a44d48c7d3eea5c8fc544bed79dc72ba97138adfbdc854f
    maps: rookguard_zone1, rookguard_zone2, zone_1

Expected projection for this artifact:

    checksum: sha256:c548a1062383c562f8f4111b517c8fbc729b811b09e0b19305b4635de60c01a9
    compact checksum-payload bytes: 1,125,141
    compact final-projection bytes: 1,125,226

## Interfaces and Dependencies

No third-party dependency is required.

The private installed contract is:

    type WorldBundleV2 = {
      schemaVersion: 2;
      revision: string;
      checksum: string;
      maps: GameplayMap[];
      registry: ContentRegistryV1;
      npcPlacements: NPCPlacementSnapshotV1;
      monsterLairs: MonsterLairSnapshotV1;
    };

The public browser contract is:

    type ClientWorldMapBundleV1 = {
      schemaVersion: 1;
      worldRevision: string;
      checksum: string;
      maps: GameplayMap[];
    };

The endpoint remains:

    GET /world-bundle
    Content-Type: application/json; charset=utf-8
    Cache-Control: no-store
    ETag: "world-<12 lowercase hex characters>"

Revision note (2026-07-31): Created before implementation from the approved
Stage 1 plan and recorded the inspected complete-export and transitional-runtime
facts.

Revision note (2026-07-31): Completed the private v2 loader, public projection,
client migration, artifact installation, transitional test refresh,
documentation, and automated/runtime validation. Corrected the full checksum
from the source artifact and left only credentialed visual traversal as a
manual acceptance item.
