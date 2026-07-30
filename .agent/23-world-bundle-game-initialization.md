# Initialize the game from one installed World Bundle

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept up to date as work proceeds.

Maintain this document in accordance with `.agent/PLANS.MD`. The World Builder roadmap and `.agent/21-world-builder-map-bundle-export.md` define the deterministic schema-version-one artifact, while `.agent/22-world-builder-durable-map-save.md` establishes that saved files under `world-builder/src/maps/data/` are the authoring source. This plan installs that artifact into the game without changing later NPC, monster, loot, or quest ownership.


## Purpose / Big Picture

After this work, a designer saves the World Builder maps, exports one deterministic World Bundle, installs it at `server/data/world/nahuin-world.json`, and restarts the server. The server independently validates the complete artifact before listening, constructs every gameplay map from it, and exposes the same validated map-only revision at `GET /world-bundle`. A fresh browser game session loads that bundle before opening its WebSocket, renders maps from an in-memory zone registry, and reports the revision in `enter_world`.

The old runtime copies under `client/public/maps/` and `server/data/maps/` disappear. The World Builder's individual saved map files remain because they are editable authoring sources. The legacy `zone_1` zone remains a member of bundle v1 and continues to support development behavior, but it no longer has separate client and server files.


## Progress

- [x] (2026-07-30 20:12Z) Re-read `.agent/PLANS.MD`, the completed World Builder plans, the exported artifact, current client/server loaders, startup sequence, service worker, WebSocket entry path, map fallback behavior, placement initialization, test fixtures, and development documentation.
- [x] (2026-07-30 20:12Z) Agreed the runtime decisions: one stable server-installed bundle; public server delivery to the client; `NAHUIN_WORLD_BUNDLE_PATH` override; exact v1 three-zone membership; `zone_1` retained; required revision match for normal object-form entry; legacy string entry retained; and the temporary root artifact moved into the active path.
- [x] (2026-07-30 21:04Z) Moved the supplied artifact to `server/data/world/nahuin-world.json`; its 1,023,591 bytes and file SHA-256 `37dbda40047e226670de9134d8e9255abea61714371b583169c735e79a9b26a5` are unchanged.
- [x] (2026-07-30 21:04Z) Implemented strict Go bundle decoding, exact-field and primitive validation, canonical SHA-256 identity verification, validated indexed map construction, atomic registry installation, and fail-closed movement/push/interest behavior.
- [x] (2026-07-30 21:04Z) Loaded the bundle before listener creation, served the retained validated bytes at public `GET /world-bundle`, required matching normal-entry revisions before dependencies, and rejected incompatible persisted placement before reservation or insertion.
- [x] (2026-07-30 21:04Z) Implemented one-shot client fetch and independent validation, concurrent bundle/Pixi initialization, in-memory scene zone lookup, revision-bearing entry, unknown-zone application failure, mismatch-specific terminal presentation, Vite proxying, and service-worker bypass.
- [x] (2026-07-30 21:04Z) Removed both runtime map directories and the old client/server loaders, relaxed mutable World Builder catalog assertions, and documented the manual publication workflow.
- [x] (2026-07-30 21:04Z) Passed `go test ./...`, client 164 tests and production build, and World Builder 92 tests and production build. Verified startup logs report revision `world-91ab50b39a3b` and three maps, and the local client shell starts through Vite.
- [x] (2026-07-30 21:18Z) Fixed the browser-only `fetch` receiver failure found during real entry: the default repository fetch is now invoked through `globalThis.fetch`, with a regression test that throws unless the global receiver is preserved.
- [ ] Perform the credentialed manual browser portion: enter a persisted character, visually traverse Stage 1 and Stage 2, and inspect the browser Network panel for one `/world-bundle` and zero `/maps/` requests. This cannot be completed in the current credential-free local environment; automated repository, scene-transition, collision, endpoint, and build-artifact checks cover the same code paths.


## Surprises & Discoveries

- Observation: the installed candidate is already a valid deterministic artifact for the saved authoring source.
  Evidence: `nahuin-world-91ab50b39a3b.json` recomputes to checksum `sha256:91ab50b39a3b61fb65817f01bdf39b0c695a7127affe9c37cdd7e67a2499989a`; all three maps match `world-builder/src/maps/data/` semantically.

- Observation: Stage 2 has intentionally changed from the legacy runtime copy.
  Evidence: the bundle declares `rookguard_zone2` as 100 by 80 with 8,000 tiles, while the client and server runtime copies remain 50 by 50 with 2,500 tiles.

- Observation: unknown-zone behavior currently fails open in more than one place.
  Evidence: `State.gameplayMapForZoneLocked` falls back to the singular `GameplayMap`, which defaults to `zone_1`; player and monster movement also skip terrain rejection when the selected map is nil.

- Observation: the client service worker caches ordinary same-origin resources cache-first.
  Evidence: without an explicit `/world-bundle` bypass, a stable bundle URL could survive a server revision change despite fetch-side cache options.

- Observation: the current World Builder catalog test treats editable content dimensions as a code invariant.
  Evidence: the saved 100-by-80 Stage 2 map causes only `src/maps/catalog.test.ts` to fail; 91 other World Builder tests pass.

- Observation: several focused world/combat tests depended on the former implicit rule that a nil map meant open terrain.
  Evidence: the first fail-closed run rejected player movement and Air push fixtures as blocked terrain until those tests installed explicit sparse walkable maps.

- Observation: two interaction boundary fixtures used `(12,6)` relative to the Gateway Crystal, but that coordinate is blocked stone in the exported 100-by-80 Stage 2 map.
  Evidence: persisted-entry validation correctly rejected those fixtures; the same six-tile boundary assertions now use the authored walkable north coordinate `(6,12)`.

- Observation: the authenticated game route cannot be reached in a credential-free browser session.
  Evidence: the running Vite client rendered the disabled auth screen because no Supabase configuration/session was present. The final credentialed Stage 1/Stage 2 visual traversal remains a manual follow-up.

- Observation: passing bare `window.fetch` as a default constructor argument and later calling it through `this.fetchWorldBundle(...)` changes its receiver to the repository instance.
  Evidence: a real browser raised `TypeError: Failed to execute 'fetch' on 'Window': Illegal invocation` before opening the WebSocket. Calling `globalThis.fetch(...)` inside an arrow wrapper preserves the required browser receiver.


## Decision Log

- Decision: install one active bundle on the server and let the browser fetch that server-owned revision.
  Rationale: one runtime artifact removes client/server map drift and makes the server the natural source for the public map projection.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: use the stable default path `server/data/world/nahuin-world.json` with `NAHUIN_WORLD_BUNDLE_PATH` as an override.
  Rationale: an export can replace the active file without changing source code or a checksum-named configuration; deployment packaging can still choose an explicit path.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: require `worldRevision` in authenticated object-form `enter_world` and reject a mismatch before external authorization or world mutation.
  Rationale: this detects stale proxies, service workers, or rolling deployments even though the normal local topology serves both transports from one process.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: keep legacy string-form entry without a revision.
  Rationale: it is a development-only path over a player already created in authoritative server memory; the normal browser uses the revision-gated object form.
  Date/Author: 2026-07-30 / Codex.

- Decision: retain `zone_1` in schema v1 while deleting its duplicate runtime files.
  Rationale: development players, online-zone classification, tests, and possible persisted characters still reference that stable zone identifier. Removing it is a separate topology and persistence migration.
  Date/Author: 2026-07-30 / User and Codex.

- Decision: reject a persisted player's missing zone or blocked saved body position instead of relocating it.
  Rationale: bundle v1 does not author safe fallback spawns, so silent relocation would invent content and mutate durable meaning.
  Date/Author: 2026-07-30 / Codex.

- Decision: make `worldRevision` mandatory for every object-form entry even when a transport server was constructed outside the production entrypoint.
  Rationale: allowing an empty active revision in an embedded/test server would weaken the public protocol contract. Transport test servers now install the artifact revision explicitly; only legacy string entry bypasses the gate.
  Date/Author: 2026-07-30 / Codex.

- Decision: validate JSON primitive kinds separately in Go in addition to decoding into typed structs.
  Rationale: Go's JSON decoder accepts `null` into numeric and boolean value fields as zero values. Exact v1 validation must distinguish a real zero/false from a missing type, especially for origins, coordinates, and walkability.
  Date/Author: 2026-07-30 / Codex.


## Outcomes & Retrospective

The implementation is complete. The server and client now share one validated, revisioned runtime map artifact while independently verifying its content. All three zones remain present, Stage 2 is the authored 100-by-80 map, and missing maps/cells fail closed. Normal object-form entry is revision-gated before authorization and persistence work, while legacy development string entry remains compatible. The client repository's default fetch path also preserves the browser's required global receiver.

The old `client/public/maps/`, `server/data/maps/`, and `client/src/game-new/map/loadMap.ts` inputs are gone. The World Builder authoring files remain editable and its catalog test no longer pins ordinary dimensions or tile counts. The documented publication sequence is now “Save authoring maps → Export → replace active server bundle → restart server.”

Final automated evidence:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./...
    # all packages pass

    cd client
    pnpm test
    # 37 files, 165 tests pass
    pnpm run build
    # TypeScript and Vite production build pass; no /maps/ file or source reference

    cd world-builder
    pnpm test
    # 11 files, 92 tests pass
    pnpm run build
    # TypeScript and Vite production build pass

The server runtime smoke test logged `active World Bundle loaded: revision=world-91ab50b39a3b maps=3` before `server listening`. The browser shell also started through the Vite proxy. A full authenticated visual traversal remains manual because this environment has no Supabase credentials/session; that limitation does not leave an implementation or automated-test gap.


## Context and Orientation

The deterministic map-only exporter lives in `world-builder/src/bundle/worldBundle.ts`. Its checksum input is compact JSON containing exactly `schemaVersion` and canonical `maps`. Maps are ordered lexicographically by zone ID; tiles are ordered by `y` then `x`; and object property order is fixed. The final artifact adds `revision` and `checksum`, uses two-space indentation, and ends with one newline.

The Go entrypoint `server/cmd/game-server/main.go` currently loads three relative JSON files and installs them into `world.State`. `server/internal/world/map.go` builds an unexported walkability index but does not validate the files. `server/internal/world/state.go` also retains a singular fallback map. NPC initialization in `state_npcs.go` and lair initialization in `monster_lairs.go` already validate their hard-coded placements against installed maps.

The browser currently waits for Pixi assets, opens a WebSocket, receives `world_snapshot`, then fetches `/maps/{zoneId}.json` from `GameScene`. The replacement loads the complete bundle before `GameConnection.connect`, passes its revision into the normal `enter_world` payload, and gives `GameScene` an exact map registry. A disposable game session owns one bundle load; returning to character selection and entering again creates a new load.


## Plan of Work

First move the supplied root artifact to `server/data/world/nahuin-world.json` and verify its file checksum is unchanged. Add a Go `internal/worldbundle` package that strictly decodes one JSON value with no unknown fields or trailing data, validates schema version one, validates canonical map and tile order and exact membership, reconstructs the exporter's compact checksum payload, verifies the full SHA-256 checksum and twelve-character revision, and returns the original validated bytes plus detached indexed maps. Add a validated `world.GameplayMap` constructor so the bundle package does not reach into the private collision index.

Remove the singular map fallback from `world.State`. Exact map lookup returns nil for an unknown zone, missing maps block movement, and monster push/movement cannot borrow another zone's map. Install the complete validated registry before server construction. Normal entry verifies that a loaded player's zone exists and its saved body position remains walkable before persistence reservation or insertion.

The main process resolves `NAHUIN_WORLD_BUNDLE_PATH` or the stable default, loads the bundle before constructing state and transport, logs revision/map count, and registers a read-only `/world-bundle` handler over the in-memory validated bytes. The handler serves JSON with `Cache-Control: no-store` and a revision ETag. Transport stores the active revision and requires the object-form `EnterWorldPayload.worldRevision` to match before authorization, persistence coordination, or client identity reservation. A mismatch returns typed code `world_revision_mismatch`; legacy string entry remains unchanged.

On the client, add a pure validating bundle repository. It fetches `/world-bundle` with `cache: "no-store"`, validates the same v1 structural and canonical rules, recomputes SHA-256 with Web Crypto, and indexes maps by zone. `GameClient.start` loads Pixi assets and the bundle concurrently and does not create/connect the WebSocket until both finish. `GameScene` receives the loaded registry and uses exact synchronous lookup for every snapshot zone. `GameConnection` includes the loaded revision in object-form entry. A typed mismatch maps to a specific terminal presentation explaining that game content changed and a fresh entry will reload it.

Add the Vite development proxy for `/world-bundle` and exclude that path from the service worker's cache handler. Delete the two legacy map directories and old loaders after every call site and test fixture uses the installed bundle or focused in-memory maps. Update the World Builder catalog test to validate catalog membership and loadability without pinning editable dimensions. Update the repository and development documentation with the manual save, export, install, restart sequence.


## Concrete Steps

Work from `/Users/fabiorezende/Documents/gihub/Nahuin-web`.

After the Go loader and state milestone:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./internal/worldbundle ./internal/world

After transport integration:

    GOCACHE=/tmp/nahuin-go-cache go test ./internal/protocol ./internal/transport

After client integration:

    cd ../client
    pnpm test
    pnpm run build

After cleanup:

    cd ../world-builder
    pnpm test
    pnpm run build

Final verification from each package:

    cd server
    GOCACHE=/tmp/nahuin-go-cache go test ./...

    cd ../client
    pnpm test
    pnpm run build

    cd ../world-builder
    pnpm test
    pnpm run build


## Validation and Acceptance

Go bundle tests must cover the installed artifact and focused malformed fixtures: missing file, malformed/trailing JSON, unknown fields, unsupported schema, malformed or mismatched checksum/revision, missing/duplicate/unexpected zones, noncanonical map/tile order, invalid zone IDs, invalid or unsafe dimensions, non-zero origins, duplicate or out-of-bounds cells, unsupported terrain, and malformed walkability. The valid artifact must expose all three maps and make the current hard-coded NPC, lair, and transition placements legal in the expanded Stage 2 map.

HTTP tests must prove exact validated bytes, content type, no-store behavior, revision ETag, public GET access, and method rejection. Entry tests must prove matching normal entry, mismatch rejection before loader/authorizer/persistence calls, legacy development entry, missing saved zone rejection, and blocked saved-position rejection without authoritative insertion.

Client tests must prove successful validation and indexing, every structural/integrity failure class, fetch/status failure, one request per disposable game client, exact zone lookup, pre-WebSocket failure, revision transmission, mismatch presentation, and no per-zone fetch during snapshots or transitions. The production client build must contain no legacy `public/maps` artifacts.

Manual acceptance starts the server from `server/` with the default bundle and the client from `client/`. Browser network inspection must show one `/world-bundle` request and no `/maps/` requests. A character must render Stage 1 and transition to the 100-by-80 Stage 2 map with server/client collision agreement. A forced incorrect entry revision must receive the typed incompatibility result and the specific terminal presentation. A corrupted copy supplied through `NAHUIN_WORLD_BUNDLE_PATH` must prevent server startup.


## Idempotence and Recovery

The installed bundle is immutable during a process lifetime. Startup reads and validates it once; retries require correcting or replacing the file and restarting. The original artifact's file checksum must be recorded before and after the move. Tests mutate only in-memory fixtures or temporary files. Do not rewrite the user's existing `world-builder/src/maps/data/rookguard_zone2.json` edit.

If a malformed active artifact prevents startup, restore a previously valid exported bundle at the stable path or point `NAHUIN_WORLD_BUNDLE_PATH` at one. The legacy runtime files are removed only after tests no longer depend on them; Git can recover those tracked files if rollback is required.


## Artifacts and Notes

Initial candidate:

    filename: nahuin-world-91ab50b39a3b.json
    file bytes: 1,023,591
    file SHA-256: 37dbda40047e226670de9134d8e9255abea61714371b583169c735e79a9b26a5
    bundle revision: world-91ab50b39a3b
    bundle checksum: sha256:91ab50b39a3b61fb65817f01bdf39b0c695a7127affe9c37cdd7e67a2499989a
    maps: rookguard_zone1, rookguard_zone2, zone_1


## Interfaces and Dependencies

No new third-party dependency is required.

The installed wire contract remains:

    type WorldBundleV1 = {
      schemaVersion: 1;
      revision: string;
      checksum: string;
      maps: GameplayMap[];
    };

Normal entry adds:

    type EnterWorldPayload = {
      characterId: string;
      accessToken: string;
      worldRevision: string;
    };

The public HTTP boundary is:

    GET /world-bundle
    Content-Type: application/json; charset=utf-8
    Cache-Control: no-store
    ETag: "world-<12 lowercase hex characters>"

The Go bundle boundary returns the validated revision, checksum, original artifact bytes, and a complete zone-keyed gameplay-map registry. The client boundary returns the same revision and an exact zone-keyed `GameplayMap` registry.


Revision note (2026-07-30): Created the living implementation plan after the user approved the server-served stable-file architecture, retained `zone_1`, required normal-entry revision matching, and authorized moving the temporary root artifact into the active server path.

Revision note (2026-07-30): Completed the server, client, cleanup, documentation, and automated verification milestones. Recorded legacy fail-open fixture discoveries, made object-form revision matching unconditional, and retained the credentialed browser traversal as the only manual acceptance item.

Revision note (2026-07-30): Corrected the browser-native fetch receiver after the first credentialed entry exposed an illegal invocation that Node's receiver-insensitive fetch implementation did not reveal.
