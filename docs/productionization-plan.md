# Productionization Plan

Nahuin is currently a technical prototype. It demonstrates a server-authoritative multiplayer loop, realtime state synchronization, Supabase-backed character persistence, and a playable browser client. It is not production software and should not be described as shipped, validated, or used by real players.

This plan documents what would need to change before treating the project as production-ready.

## Current Prototype Status

Implemented:

- Browser client with Pixi.js rendering, input, UI, and WebSocket networking.
- Go server with authoritative in-memory world state.
- WebSocket message handling for entering the world, movement, targeting, loot, equipment, magic, combat, and save-and-leave.
- Server movement validation for walkability, monster collision, player collision in online zones, speed, and dead-player state.
- Server-ticked monster movement, attacks, status effects, and player auto attacks.
- Loot-complete replace-all zone snapshots with snapshot-first bootstrapping and route-aware broadcasts.
- Normalized realtime ownership with private self state, minimal public player state, complete monster/loot upserts, explicit removals, state-free zone presentation, and private correlated results.
- Process-lifetime safe-integer entity revisions with per-kind/per-ID browser convergence, revisioned tombstones, complete snapshot-map replacement, and newer same-ID respawn.
- Bounded three-lane per-connection and process-wide logical delivery, semantic bootstrap transfer, same-key state coalescing, TTL presentation, fair sole-writer scheduling, oldest-pressure terminalization, and cleanup-timeout abort.
- Six-tile authoritative simulation broad phases and camera-centered online interest with filtered snapshots, 13/15-tile visibility hysteresis, 16-tile presentation routing, explicit nonauthoritative visibility exit, and reservation-accounted lifecycle sequencing.
- Disposable one-shot game sessions with blocking terminal presentation, manual fresh entry, and typed Gate P refusal while a disconnect snapshot is pending.
- Supabase Auth, character CRUD, migrations, RLS policies, and runtime character save RPC.
- Tests for many core Go systems.

Not production-ready:

- No deployed production environment.
- No public demo mode independent of Supabase credentials.
- No crash-safe autosave.
- No reconnect/resume flow.
- No structured observability.
- No production-representative load testing or capacity targets.
- No horizontal scaling design.
- No production security hardening pass.

## Missing Production Features

- Public deployment configuration for client and server.
- Environment separation for local, staging, and production.
- CI pipeline for Go tests, client build, migration checks, and static analysis.
- Browser automation for critical gameplay flows.
- Load tests for movement, combat ticks, monster broadcasts, and persistence.
- Automatic reconnect, replay, and session resume after tab refresh, network drop, or server restart. The current safe behavior is terminal teardown followed by a manual fresh entry.
- Durable recovery and operator tooling for terminal persistence conflicts.
- Broader user-facing recovery for failed saves, repeated manual-entry failure, and stale sessions. The current terminal flow covers unsafe realtime failure and exact persistence-pending refusal only.
- Content tooling for maps, monsters, loot tables, items, and magic graph changes.
- Admin tooling for inspecting live sessions and character state.
- Schema/type generation or validation for the WebSocket protocol.
- A first-class demo path if reviewers or testers should run the game without Supabase setup.

## Reliability Gaps

- Live world state is process-local memory.
- Character progress is autosaved on a staggered cadence and final dirty snapshots are submitted on explicit leave, abrupt disconnect, and graceful shutdown.
- A hard process or host crash can still lose changes since the last successful autosave.
- Permanent snapshot conflicts retain only an in-process terminal reservation; restart loses the retained losing branch because branch recovery tooling does not yet exist.
- Persistence fencing assumes one authoritative game-server process and is not a distributed ownership lease.
- There is no heartbeat/timeout policy beyond WebSocket lifecycle behavior.
- Slow clients and failed writes terminate through bounded semantic per-connection pressure, write deadlines, and a process-wide logical budget. Global exhaustion reclaims presentation and then terminally sheds the oldest obligated disposable connection; the default thresholds still lack production tuning.
- Online changed-entity projections and visible presentation are spatially interest-routed, but reconciliation, the world lock, JSON encoding, and the single-process owner still need production-representative measurement.
- One logical mutation may publish several role-specific revisioned-state, presentation, and private-result messages. Pending same-key state can coalesce and classes are fairly scheduled, but the mutation is not atomic on the wire or acknowledged by the browser.
- Entity revisions reset with the process and disposable sessions. There is no replay log, tombstone journal, or resumable-session protocol.
- Logical delivery bytes bound per-recipient obligations, not exact heap. Each concurrent in-flight monster aggregate can temporarily allocate one maximum frame plus bounded metadata.

Production work:

- Define reconnect semantics and session recovery windows.
- Measure and tune semantic lane weights, TTL, client/global ceilings, and oldest-pressure behavior with representative traffic.
- Add session epochs, replay/resnapshot rules, and command idempotency before automatic session reuse.
- Add durable inspection/export/merge policy for terminal conflicting branches.
- Add distributed character ownership before running multiple authoritative game-server processes.

## Security Gaps

- WebSocket origin patterns currently allow all origins.
- There is no per-connection or per-account message rate limiting.
- Payload validation is mostly JSON decode plus domain logic, not a complete schema validation layer.
- Anti-cheat protections are limited to server authority and movement validation.
- No abuse detection, moderation tools, or audit trail exist.
- No production secret-management story is included.
- No CSP, security headers, or deployment proxy hardening is documented.
- No dependency vulnerability scanning is configured.

Production work:

- Restrict WebSocket origins to known client domains.
- Require HTTPS/WSS.
- Add rate limits per IP, account, character, and message type.
- Add schema validation for every inbound message.
- Add suspicious movement/action telemetry and enforcement thresholds.
- Add security headers and dependency scanning in CI.
- Review Supabase RLS and RPC `security definer` behavior before launch.
- Keep all service secrets out of client builds.

## Deployment Plan

A reasonable production path would be:

1. Containerize the Go server.
2. Build the Vite client into static assets.
3. Serve the client through a CDN/static host.
4. Route `/ws`, `/healthz`, and server HTTP endpoints to the Go service through a reverse proxy that supports WebSocket upgrades.
5. Use HTTPS/WSS only.
6. Manage `SUPABASE_URL`, `SUPABASE_ANON_KEY`, and deployment configuration through environment-specific secret storage.
7. Run Supabase migrations through CI/CD or a controlled release process.
8. Add staging before production.
9. Add smoke tests for auth, character creation, world entry, movement, save-and-leave, and health checks.

The current repo does not yet include Dockerfiles, deployment manifests, hosted environment config, or CI.

## Observability And Debugging Plan

Current state:

- Basic logs.
- `/healthz`.
- Fixed-cardinality `/debug/persistence-metrics`.
- Fixed-cardinality `/debug/delivery-metrics` with actual socket counters; current/peak global, per-class, and in-flight logical obligations; semantic replacement/coverage/conflict and aggregation savings; expiry/reclaim/purge; scheduler; and global-pressure evidence.
- The delivery endpoint also reports fixed-cardinality world-cell queries, viewer/entity reconciliations, visibility transitions, stale geometry rejections, sequencer waiters, nonvisible skips, presentation candidates/recipients, initial dynamic entities, and estimated zone-wide versus interest-routed recipient and logical-byte totals.
- No production metrics exporter, traces, dashboards, or frontend error reporting.

Needed signals:

- active WebSocket connections
- active players by zone
- session enters/leaves/failures
- duplicate session rejection count
- inbound message rate by type
- outbound message rate by type
- tick duration and tick overrun count
- state lock wait time if contention appears
- player correction count by reason
- combat result counts and error paths
- spell creation/casting failures by reason
- loot pickup failures
- Supabase load/save latency and failure rate
- reconnect/disconnect reasons
- frontend runtime errors and failed network requests

Needed tools:

- Structured logs with request/session/player correlation IDs.
- Metrics endpoint for Prometheus or equivalent.
- Dashboards for server health, gameplay health, and persistence health.
- Error reporting for browser runtime exceptions.
- Trace spans around enter-world, save-and-leave, and high-latency Supabase calls.
- Debug commands or admin views for active zones, players, monsters, and dirty character state.

## Scaling Risks

Current scaling model:

- Single Go process.
- Single shared `world.State`.
- Mutex-protected maps.
- Zone ownership with six-tile camera-interest routing for online dynamic entities and presentation; offline routes remain deliberately coarse.
- JSON messages.
- Supabase used for character persistence, not high-frequency state sync.

Risks:

- One process is a hard ceiling for shared-zone capacity.
- The global state lock can become a bottleneck.
- Monster movement and combat outer loops still scale with active monsters even though nearby-player and collision candidate work uses world cells.
- Interest reconciliation reduces recipients but still scales with affected holders and nearby viewers, and it remains single-process.
- Semantic outboxes and a process logical budget bound recipient obligations, but the defaults are uncalibrated and the byte limit is not an exact heap ceiling.
- Multiple server instances would need sticky routing or zone ownership.
- Cross-instance player visibility and zone transfer are not designed.
- A mass disconnect can build persistence backlog and dirty age even though active database writes remain capped.

Production options:

- Partition runtime state by zone or instance.
- Run one authoritative owner per zone.
- Add sticky routing for WebSocket sessions.
- Use a broker only for cross-zone/global events, not per-frame gameplay.
- Consider deltas only after measuring the implemented complete-projection interest path; retain semantic coalescing and exact per-entity purge within each scope.
- Measure world-cell selectivity, interest reconciliation cost, sequencer waiters, and avoided recipient obligations before raising zone population or per-connection bounds.
- Add binary or compressed protocol only after measuring message pressure.
- Load test before choosing infrastructure.

## Next Milestones

1. Add CI for `go test ./...` and `pnpm run build`.
2. Add a documented demo path or seed flow so reviewers can run the game without private Supabase setup.
3. Add browser smoke tests for auth, character creation, world entry, movement correction, combat, loot, and save-and-leave.
4. Add durable inspection, export, and resolution for terminal persistence branches.
5. Run representative delivery/gameplay load tests and tune the implemented semantic lane weights, TTL, logical ceilings, and oldest-pressure policy.
6. Harden WebSocket origin checks and inbound message validation.
7. Export the existing fixed-cardinality debug evidence into structured production metrics and logging.
8. Containerize the server and document deployment.
9. Measure tick duration, message rate, correction behavior, transient aggregate allocation, and global-pressure frequency.
10. Introduce zone ownership or partitioning only after the implemented interest-managed single-process ceiling is measured.
11. Expand the magic/content systems with tests and tooling rather than hand-editing every behavior.

## Production Readiness Definition

Before calling Nahuin production-ready, the project should be able to demonstrate:

- repeatable deployment
- passing CI
- migration discipline
- authenticated WebSocket access with origin controls
- autosave and crash-recovery behavior
- reconnect/resume behavior
- tested critical gameplay flows
- basic load-test results
- metrics and logs sufficient to debug realtime failures
- clear rollback and incident response procedures

Until then, the honest framing is: a technical prototype that proves architecture, judgement, and implementation depth, not a shipped multiplayer product.
