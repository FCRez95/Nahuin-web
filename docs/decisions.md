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

**Decision:** Route most world events only to active connections in the affected zone; world membership alone does not make a connection a recipient.

**Why:** Even in a small prototype, clients should not receive irrelevant movement, monster, or combat updates from zones they cannot see.

**Tradeoffs:**

- The server must track both explicit zone visibility and per-connection inactive/bootstrapping/active route state correctly.
- Zone transitions require leave/join messaging.
- The current approach still sends complete changed-entity projections and presentation to every active connection in the zone.

**Production direction:** Build semantic coalescing, interest management, process-wide delivery limits, and bandwidth metrics on top of the implemented client-visible entity revisions.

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

## 12. Disposable One-Shot Game Sessions

**Decision:** One browser game page owns one `GameClient`, one `GameConnection`, and at most one WebSocket lifetime. The server accepts one `enter_world` attempt per WebSocket. Unexpected transport/protocol/application failure destroys the old game before showing one blocking return-to-characters action; it never reconnects or saves through the failed stream.

Server terminal handlers admit their final response before requesting the sole writer’s close, stop the reader immediately, and let the writer drain independently. Successful save-and-leave is terminal after its success response. A failed leave restored by Gate P remains live. Cleanup aborts a writer that exceeds its bounded grace period.

**Tradeoffs:** A transient network failure returns the player to selection and reconstructs the scene on manual entry instead of hiding the interruption. This intentionally avoids stale controllers, promises, queues, routes, and persistence tickets. Automatic reconnect and resume require later session epochs, replay, and idempotency work.

## 13. Complete Snapshot Before Route Activation

**Decision:** Initial entry and zone transition capture one detached baseline containing the local player, visible players, monsters, NPCs, quests, and all nonempty zone loot. The connection is bootstrapping until that snapshot is admitted first and every matching post-cut published frame is transferred behind it; only then is its route active.

A short publication gate divides state represented by the snapshot from work published afterward. The writer-invisible semantic bootstrap store and active outbox share one per-connection entry/byte budget, preserve each candidate’s original admission timestamp and single reservation ownership, and transfer retained work behind the snapshot barrier. Loot is replace-all on the browser, including selected-container/item/modal reconciliation.

**Tradeoffs:** The connection-local route generation is only a strictly monotonic bootstrap-attempt identifier, not the client-visible entity revision added later. Semantic delivery coalesces only explicitly published complete projections; it does not provide replay or automatic replication for mutations that publish no normalized message.

## 14. Typed Gate P Early Re-entry Refusal

**Decision:** Reuse Gate P’s immediate `ResolveBeforeEntry` barrier. Only `ErrPersistencePending` receives the stable optional `persistence_pending` wire code; sealed and unknown coordinator errors stay generic. The failed socket closes after the response drains, and the browser returns to character selection without polling.

**Tradeoffs:** The player must retry manually. A later attempt allocates fresh browser/server session objects and reloads the covered snapshot, which is safer than waiting on or reusing a socket that never established a valid world route.

## 15. Normalize Payload Ownership Before Entity Revisions

**Decision:** Give every server-to-browser gameplay payload one role independent from its eventual delivery class. Complete self, public-player, monster, loot, and baseline projections own replicated state; explicit lifecycle messages own removal; visible combat, spell, effect, death, and healing events are state-free presentation; correlated operation results and read-model refreshes are private; and local movement correction is a position-only ordered repair.

The owner receives a position-free `self_player_state` after the baseline, while observers receive a minimal `player_state` containing only public render/collision facts. The server computes maximum resources and the pre-transient movement-speed basis into detached realtime facts, validates runtime inputs before projection, and publishes exact post-mutation groups rather than recopying mutable world state later. Authoritative monster storage is separate from render views, ordinary monster batches only upsert, and deletion requires `monster_removed`.

**Why:** Mixed presentation and partial authority allowed delayed damage, healing, spell, quest, or level messages to overwrite selected fields and could move the predicted local player. Broad player snapshots also exposed private statistics, skills, equipment, request correlation, prepared-spell data, and cooldown to recipients that never used them. Normalization gives the revision ledger exactly one complete state path per audience and gives the semantic scheduler traffic it can safely replace or expire.

**Tradeoffs:** One logical mutation may publish several role-specific messages, so its projections and presentation are not atomic on the wire. Semantic delivery can remove obsolete pending state and expired presentation, while entity revisions make received authority converge. There is still no replay or visibility-radius filtering. Position correction remains outside the ledger.

## 16. World-Owned Entity Revisions And Browser Convergence

**Decision:** Maintain one process-lifetime safe-integer clock inside `world.State`. Allocate once under the world write lock for each logical normalized player, monster, loot, or removal group; assign that version to every changed entity and tombstone in the group; and carry it through total protocol projections. The browser keeps separate newest-revision maps for self players, public players, monsters, and loot.

Ordinary upserts and removals apply only when strictly newer for that kind and identifier. A removal retains its revision as authoritative absence, and a newer same-ID upsert recreates the entity. A complete validated snapshot replaces all four maps after its scene and loot baseline applies. Invalid required revisions terminalize the disposable session. Position-only correction, presentation, private results, refresh hints, route generations, and persistence revisions remain outside this ordering.

**Why:** World mutation order and concurrent transport enqueue order can differ. Capturing the revision with exact detached state under the world lock makes delayed frames harmless without coupling authority to scheduler timing. One shared transition revision covers departure and arrival; movement groups changed monsters per zone/tick; each lair slot transition has its own revision; and restoration returns the exact newly versioned player.

**Tradeoffs:** Revisions reset when the process restarts and every old session ends. The server stores no tombstone journal or replay log. Semantic delivery cannot retract authority that already completed a socket write, so the browser ledger remains necessary. Spatial interest can forget one local baseline for same-revision re-entry, but replay/resume and distributed world ownership remain future work.

## 17. Connection-Local Semantic Outbox And Global Logical Pressure

**Decision:** Prepare every outbound dispatch through a strict concrete-type, wire-type, and semantic-intent catalog. Unknown traffic defaults to ordered. Store each connection’s work in bounded ordered, latest-state, and ephemeral lanes; schedule them with a configurable weighted cycle that defaults to 2:2:1; and retain one per-recipient logical reservation until write completion or cancellation.

Ordered snapshots, lifecycle, repairs, control, correlated results, and unknown messages remain FIFO and protected. Latest state is keyed by route generation, zone, entity kind, and ID; a newer revision replaces pending state without resetting age, stale or identical work is covered, and conflicting equal revision is terminal. Private character refresh uses a player-scoped, revision-free key that survives route purge. Ephemeral presentation has a 750 ms default TTL and may be reclaimed. Ordinary monster state is stored per entity and reassembled into the unchanged wire array; lair respawn uses an explicit lifecycle intent on the same wire type.

Lifecycle eligibility is key- and revision-specific in both admission directions rather than a global priority. Snapshot eligibility uses a route-generation barrier. Bootstrap is a writer-invisible semantic outbox that shares the client budget and transfers candidates and reservations behind the snapshot.

**Why:** A slow connection should not accumulate obsolete copies of complete authority, cosmetic work should not displace protected results, and one pathological recipient should not multiply shared projection obligations without a process ceiling. Semantic metadata is safer than inferring scheduling from a wire string, especially because `monster_state` has both ordinary-state and respawn-lifecycle uses.

**Decision:** Bound logical obligations globally at 8,192 entries and 64 MiB by default, counted once per recipient through socket completion. Under protected global exhaustion, select the registered connection with the oldest outstanding obligation, break ties by monotonic registration order, reclaim all of its stored ephemeral work, retry, and terminally cancel that disposable connection only if pressure remains. Incoming ephemeral work drops. Checked atomic reservations enforce the ceilings without a global lock in the outbox path.

**Tradeoffs:** Logical bytes are not exact Go heap. Immutable projections may share storage while accounting remains deliberately per recipient, and each concurrent monster aggregate may transiently allocate up to one maximum frame plus bounded metadata. Socket-write success is not application acknowledgement. There is no replay, automatic resume, session epoch, or inbound admission policy. Numeric weights and ceilings need production observation.

## 18. Two-Layer World-Cell Spatial Interest

**Decision:** Use one generic six-tile world-cell grid implementation under two independent owners. `world.State` indexes authoritative players, monsters, NPCs, and nonempty loot for broad-phase simulation and snapshot queries. Transport indexes active or bootstrapping viewer camera centers and owns exact route-generation visible sets, reverse holders, geometry watermarks, and lifecycle sequences. Every cell result is followed by the existing exact squared-distance or gameplay predicate.

Online visibility is measured from the deterministic virtual 956-by-440 camera center, not directly from the player. A nonholder enters at 13 tiles, a holder exits only beyond 15, and state-free presentation uses 16 tiles around typed anchors. Offline zones retain their previous complete local routing. The browser stage is capped and centered, and scene input is stage-local while the fixed joystick remains shell-local.

**Decision:** Make visibility exit distinct from authoritative removal. `entity_visibility_exit` carries a closed entity kind, ID, and zone but no revision. Its ordered admission purges pending latest state, removes the projection, and forgets only the matching browser ledger entry. Re-entry is a complete ordered projection and may reuse the same authoritative revision. True removals retain revisioned tombstone semantics and go only to current holders.

A reservation-accounted per-route/entity sequencer orders entry, state, exit, re-entry, and removal before the unchanged semantic outbox. Stale entity and camera plans are rejected by watermarks. Online target selection and loot pickup require current visible membership in addition to their existing exact authoritative rules.

**Why:** World cells reduce simulation candidates without changing combat or collision meaning, while per-connection interest bounds recipient multiplication before Stage 4 delivery accounting. Separate owners avoid coupling world-lock mutation to connection teardown. Camera-centered hysteresis prevents edge popping and boundary flicker, and the nonauthoritative exit preserves the Stage 3 tombstone contract.

**Tradeoffs:** Interest state, watermarks, and visible sets are process-local and reconstructed from canonical state and a new snapshot after restart. The fixed maximum viewport can conservatively deliver entities just outside a smaller phone’s pixels. Reconciliation still runs in one process under shared publication coordination, and a deterministic 100-viewer fixture is correctness and reduction evidence rather than a production capacity measurement.
