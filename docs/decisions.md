# Decisions

This document records the important technical choices in the current Nahuin prototype. These are not claims that the choices are final for production; they explain why the prototype was built this way and what tradeoffs came with each choice.

## 1. Server-Authoritative Gameplay

**Decision:** Put shared gameplay authority in the Go server instead of trusting the browser.

**Why:** Movement, combat, loot, equipment, progression, and spells all affect shared or durable state. Keeping those decisions on the server demonstrates the right multiplayer boundary early, even before production hardening exists.

**Tradeoffs:**

- The client must handle correction messages and cannot treat local state as final.
- Server code becomes the center of gameplay complexity.
- Local feel requires some optimistic client behavior.

**Alternatives considered:** A client-only prototype would be faster to build and easier to demo, but it would prove less about realtime system design.

## 2. Optimistic Local Movement With Server Corrections

**Decision:** Let the client move the local player immediately, then send position updates for server validation.

**Why:** Keyboard and touch movement should feel responsive. Waiting for a round trip before moving would make the prototype feel worse and obscure the intended game loop.

**Tradeoffs:**

- The client can briefly show a position the server later rejects.
- Correction handling must be visible and reliable.
- True production movement would likely move toward input commands, server simulation, interpolation, and reconciliation history.

## 3. JSON WebSocket Protocol

**Decision:** Use JSON envelopes with `type` and `payload` over WebSockets.

**Why:** The protocol is readable, easy to inspect, and fast to iterate while the gameplay surface is still changing.

**Tradeoffs:**

- JSON is larger than a binary protocol.
- There is no formal schema generation between Go and TypeScript.
- Protocol drift must be managed with tests and discipline.

**Production direction:** Add schema validation and consider generated types or a compact protocol once message volume justifies it.

## 4. Single-Process In-Memory World State

**Decision:** Keep live world state in a single Go process behind a mutex.

**Why:** This makes server authority and realtime iteration straightforward. The prototype can focus on gameplay rules, state transitions, and synchronization without prematurely introducing distributed-state complexity.

**Tradeoffs:**

- Process crashes can lose runtime changes accepted since the last acknowledged autosave.
- Horizontal scaling is not possible for a shared zone without a new partitioning model.
- A single lock will eventually constrain throughput.

**Production direction:** Partition by zone/instance, introduce distributed ownership routing, add durable conflict-branch recovery, and load test before choosing a distributed architecture.

## 5. Zone-Scoped Broadcasting

**Decision:** Broadcast most world events only to clients in the affected zone.

**Why:** Even in a small prototype, clients should not receive irrelevant movement, monster, or combat updates from zones they cannot see.

**Tradeoffs:**

- The server must track zone membership correctly.
- Zone transitions require leave/join messaging.
- The current approach still sends full monster state for a zone when monsters change.

**Production direction:** Add more selective deltas, interest management, and bandwidth metrics.

## 6. Supabase For Accounts And Character Persistence

**Decision:** Use Supabase for Auth, Postgres storage, RLS policies, and RPCs, but not for live world synchronization.

**Why:** Supabase gives the prototype real account and persistence primitives without building custom auth. The Go server can still remain authoritative for live gameplay.

**Tradeoffs:**

- The server depends on Supabase availability for authenticated enter/save flows.
- Runtime state is checkpointed by autosave and final lifecycle snapshots, but a hard crash can still lose changes since the last acknowledged revision.
- Some character CRUD happens directly from the client, while runtime saves happen through the server.

**Production direction:** Add durable conflict-branch recovery and stronger distributed ownership before multi-process authority.

## 7. Explicit Save-And-Leave (Superseded By The Persistence Gate)

**Decision:** Save runtime character state when the player intentionally leaves the world.

**Why:** It is simple, testable, and enough to prove persistence mapping from live state to normalized database tables.

**Tradeoffs:**

- Before Gate P, a crash or disconnect before save could lose progress.
- Before Gate P, there was no periodic checkpoint or graceful shutdown drain.
- The player experience depends on the save response.

**Current direction:** The Persistence Gate now provides periodic autosave, disconnect handling, shutdown draining, idempotent saves, and conflict-safe database fencing. Explicit leave remains the synchronous user-visible durability barrier.

## 8. RookGuard As An Isolated First-Login Zone

**Decision:** Put new characters in `rookguard_zone1`, which hides other players and skips other-player collision, then move them to an online second stage.

**Why:** The prototype needed an onboarding/tutorial loop without other players interfering with basic movement and targeting lessons.

**Tradeoffs:**

- The tutorial has special zone rules.
- Some tutorial behavior is client-local, such as the Crystal Dummy used for targeting instruction.
- The first zone is not a proof of fully shared multiplayer interaction.

**Production direction:** Decide whether tutorial instances are private, party-based, or normal online zones with guided UI.

## 9. Magic As Mark Composition

**Decision:** Model magic as elemental marks, specialization paths, learned marks, and prepared spells rather than as a flat list of hardcoded spells.

**Why:** This creates a more interesting system-design problem and supports future build diversity. The server can validate spell paths and build spell outcomes from character progression.

**Tradeoffs:**

- The design space is larger than the current implemented slice.
- The UI and persistence model are more complex.
- Deeper paths and some mark categories are planned but not fully implemented.

**Production direction:** Keep the graph explicit, add content tooling, and gate future mechanics behind tests and balancing data.

## 10. Plain Logs Before Full Observability

**Decision:** Use simple server logs and `/healthz` during the prototype phase.

**Why:** The project needed fast iteration on gameplay architecture before investing in metrics, tracing, dashboards, and alerting.

**Tradeoffs:**

- Debugging realtime issues requires reading logs and reproducing locally.
- There are no production-grade indicators for tick health, message volume, save failures, or correction rates.

**Production direction:** Add structured logs, metrics, traces, frontend error reporting, and dashboards before any public production launch.

## 11. Revisioned Runtime Persistence Gate

**Decision:** Advance a signed 64-bit revision once per successful durable mutation under the world lock, derive dirty state from current versus persisted watermarks, and route every save trigger through one bounded per-player coordinator.

The database transaction compares the incoming revision, expected stored revision, process lineage, and canonical snapshot digest. Equal identical work and lower same-lineage work are covered without rewriting; divergent or stale cross-lineage work conflicts. An online permanent conflict quarantines the player rather than allowing non-durable gameplay.

**Tradeoffs:** Gate P is intentionally process-local. A restart clears terminal reservations and cannot recover a retained losing branch. Distributed ownership, resumable sessions, and branch-recovery tooling remain separate roadmap work.
