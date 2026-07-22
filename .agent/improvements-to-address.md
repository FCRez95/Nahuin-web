# Improvements to Address in Future ExecPlans

This file is the central backlog for improvements deliberately left outside the scope of current and completed ExecPlans. An entry here is not an implementation plan or authorization to make a change. Before implementation, turn the relevant entry into a self-contained ExecPlan that follows `.agent/PLANS.MD`, re-check the improvement against the current codebase, and define its own scope, milestones, validation, and acceptance criteria.

When a new ExecPlan discovers work that should be handled later, add or update an entry here. When an ExecPlan fully addresses an entry, mark it addressed and link the implementing plan rather than deleting the history.

## Open Improvements

### Movement and collision

- [ ] Design continuous swept collision consistently across player/player, player/monster, player/NPC, monster/monster, monster/NPC, forced movement, knockback, and client prediction. Establish shared numerical tolerances and replace the current endpoint-only collision model without special-casing NPCs. This is needed to prevent sufficiently large movement steps from tunneling through bodies.
  - Source: `.agent/01-gameplay-interactions-registries-refactor.md`, `Deferred Follow-on ExecPlans`, item 1.

### Frontend testing infrastructure

- [ ] Establish reusable frontend test infrastructure with a TypeScript test runner, controller fakes, DOM support, explicit Pixi boundaries or mocks, and CI integration. Use it to backfill deterministic coverage for controller lifecycle, input arbitration, movement prediction, request correlation, and other client behavior that currently depends on build checks and manual browser scenarios.
  - Source: `.agent/01-gameplay-interactions-registries-refactor.md`, `Deferred Follow-on ExecPlans`, item 2.

### NPC identity and reusable definitions

- [ ] Introduce reusable NPC definitions with distinct runtime `instanceId` and `definitionId` semantics when the first repeated NPC type is required. Define lookup, snapshot, interaction, placement, and cross-reference rules without prematurely treating the two identifiers as interchangeable.
  - Source: `.agent/01-gameplay-interactions-registries-refactor.md`, `Deferred Follow-on ExecPlans`, item 3.

### Interaction context and concurrency

- [ ] Design versioned interaction contexts and appropriate single-flight or distributed quest coordination when moving NPCs, concurrent message handling, multiple active server owners, or additional quest mutations require them. The design must specify how authorization is revalidated across asynchronous work and how stale interaction results are rejected.
  - Source: `.agent/01-gameplay-interactions-registries-refactor.md`, `Deferred Follow-on ExecPlans`, item 4.

### Runtime persistence

- [ ] Design periodic runtime persistence before introducing any timer or background writer. Cover dirty-player tracking, scheduling, retry and backoff behavior, shutdown flushing, per-player write serialization, snapshot revisions or compare-and-swap, ordering with save-and-leave and quest-triggered saves, and crash recovery.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

### Quest reward durability and reconciliation

- [ ] Close the process-failure window between durable quest completion and persistence of the character reward snapshot. Evaluate and select an explicit consistency model, such as one database transaction, a durable reward-delivery or outbox marker, completion revisions, or repair/reconciliation of completed quests whose reward snapshot did not commit. Define idempotence, retry, reconnect, and crash-recovery behavior.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

### Multi-process scaling and ownership

- [ ] Design distributed runtime coordination for more than one game-server process. Cover session leases, duplicate-session protection, authoritative character ownership, versioned saves, cross-process reward idempotence, zone ownership and routing, takeover and lease expiry, and recovery from partial failure.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

### Player-state revisions and message ordering

- [ ] Determine whether delayed cross-message ordering requires a global player-state revision or a shared mutation-to-notification sequencer. Address absolute combat and movement messages comprehensively rather than adding a completion-only mechanism. Define stale-message rejection, reconnect initialization, monotonic fields, and compatibility with narrow authoritative WebSocket results.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

### Quest versioning and catalogs

- [ ] Design immutable quest versions or replacement quest IDs and a durable catalog/version contract. Cover definition hashes or durable catalog tables, migration of in-progress journals, compatibility validation, repeatable quests, and parallel versus sequential objective groups. Until this is implemented, deployed requirement IDs, counts, and order must be treated as immutable.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

### Atomic multi-quest progression

- [ ] Design how one gameplay event can advance multiple quests atomically. Define server-side matching, database transaction boundaries, ordering, idempotence, response shape, in-memory application, persistence reconciliation, retry behavior, and partial-failure handling before enabling multi-quest batching.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

### WebSocket authentication and session lifecycle

- [ ] Design WebSocket reauthentication together with automatic reconnect and session lifecycle. Cover access-token rotation and expiry, rebinding authorization, reconnect backoff, request generations and pending operations, stale connection invalidation, state resynchronization, and behavior during save, leave, or server takeover.
  - Source: `.agent/02-crys-information-dialogue-quest-one-completion.md`, `Work explicitly deferred to future ExecPlans`.

## Addressed Improvements

None recorded yet.
