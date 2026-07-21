# Deliver RookGuard Stage 2's first playable quest slice

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root. A future implementer should be able to start with only the working tree and this file; do not assume access to the research conversation that produced it.

## Purpose / Big Picture

After this work, a player entering `rookguard_zone2` for the first relevant time sees a visibly square, dirt-led tutorial chamber with the RookGuard Gateway Crystal at its center. The Crystal introduces Stage 2 as the place where the game's main mechanics are taught, offers one quest named “First Steps Beyond Stone,” and waits for an authoritative server acknowledgement before teaching the player to open Menu and select the Quests tab. The new tab shows the accepted quest under Active Quests and a deliberate empty state under Quest History. Clicking the Crystal again shows the current objective and never offers the same quest twice.

The quest acceptance is not merely browser state. A static Go content definition supplies the quest's immutable text, objectives, giver, and 25 XP reward; Supabase stores one per-character quest record and its requirement counts; the Go world state loads and owns the mutable copy; and the WebSocket server validates and persists acceptance before acknowledging it. The accepted record must therefore survive reconnecting, signing out, and restarting the server. This slice deliberately stops with the first objective at zero: it reserves Crys's identifier and the return-to-Crystal requirement but does not implement Crys, objective completion, turn-in, or reward granting.

The finished behavior is visible by entering Stage 2 in a browser, accepting the single offered quest, opening Menu → Quests, and reconnecting to confirm that the offer does not return. Automated Go tests prove content, map, protocol, state, transport, and persistence behavior; TypeScript compilation and the Vite build cover the client; database smoke checks prove ownership and row-level security; and desktop/mobile walkthroughs cover the user experience.

## Progress

- [x] (2026-07-21 05:23Z) Read `AGENTS.md` and `.agent/PLANS.MD` completely, inspected the requested design, client, server, persistence, migration, map, rendering, UI, and test files, and confirmed the initial worktree was clean on `main`, one commit ahead of `origin/main`.
- [x] (2026-07-21 05:23Z) Chose the exact chamber footprint, quest identifiers, 25 XP reward, persistence schema, wire contract, client ownership boundaries, and acceptance semantics recorded below.
- [x] (2026-07-21 05:38Z) Wrote and checked this research-only ExecPlan; the only worktree change is `.agent/rookguard-stage2-main-chamber.md`.
- [x] (2026-07-21 05:52Z) Completed independent read-only reviews and corrected the server-only mutation boundary, request correlation, non-backtrackable accepted dialogue, first-login ordering, Menu placement/label, RPC result contract, and milestone verification details.
- [x] (2026-07-21 07:03Z) Renamed the future Stage 2 guide to Crys throughout the content contract and clarified that speaking with him teaches the player about this stage and zone.
- [x] (2026-07-21 12:20Z) Milestone 1: replaced both Stage 2 map copies with the centered square chamber, added geometry/reachability/map-sync invariants, and rendered the Crystal in both RookGuard stages. Focused Go tests, TypeScript, and byte comparison pass.
- [x] (2026-07-21 12:42Z) Milestone 2: added the static quest registry, per-character quest domain state, normalized Supabase migration/RLS/service-role RPC, load mapping, and immediate acceptance store. Existing persistence fixtures now cover empty journal loading; additional focused edge-case tests described by the plan remain desirable.
- [x] (2026-07-21 12:51Z) Milestone 3: exposed the private journal in self snapshots and character summaries and added authenticated, bound-character, persist-before-acknowledgement `accept_quest` handling without adding quests to `PlayerSnapshot`.
- [x] (2026-07-21 13:03Z) Milestone 4: added automatic Stage 2 conversation, acknowledgement-gated Accept, Menu → Quests teaching/presentation, current-objective Crystal reminder, generic pending/error conversation behavior, and a visible Menu label.
- [x] (2026-07-21) Milestone 5: applied the migration to the development database, completed the manual authenticated validation matrix, and repeated the automated checks. The user confirmed the database, gameplay, durability, desktop/mobile, and automated scenarios are working.
- [x] (2026-07-21) Post-implementation review remediation: added focused content, nested state-copy, protocol privacy/partitioning, Supabase load/write/failure, and real-WebSocket acceptance tests; fixed late authoritative success replacing a stale offer; fixed Menu icon sizing precedence; and placed the four mobile Menu tabs on a dedicated second grid row.

## Surprises & Discoveries

- Observation: The first implementation passed the repository's pre-existing suites but had not added the focused authoritative acceptance coverage required by this plan; an independent review caught the coverage gap plus three client recovery/layout defects.
  Evidence: The remediation adds `server/internal/transport/websocket_quests_test.go`, `server/internal/persistence/supabase_quests_test.go`, `server/internal/world/state_quests_test.go`, and `server/internal/content/quest_test.go`, and extends protocol tests. The real-WebSocket suite blocks persistence and proves runtime state remains absent until release, then covers wrong-zone rejection, failure rollback, bound-character spoof resistance, duplicate idempotency, and unicast privacy.

- Observation: The map dimensions and the visible floor need not match. Stage 1 declares `27×26` but serializes only a `19×11` chamber; missing cells are neither rendered nor walkable on both client and server. This makes a centered sparse `13×13` Stage 2 chamber inside the existing `19×13` declaration a repository-native way to produce a square visible room without changing dimensions.
  Evidence: `server/internal/world/map.go` and `client/src/game-new/map/coordinates.ts` both treat absent cells as blocked, while `client/src/game-new/map/renderMap.ts` renders only serialized cells.

- Observation: The two existing Stage 2 map files are byte-identical but describe a grass-dominant rectangular field, not the requested chamber. The current counts are 60 stone, 31 dirt, 122 grass, 26 sand, and 8 water tiles.
  Evidence: `cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json` succeeds before implementation, and the map contains all 247 cells in its declared `19×13` extent.

- Observation: Stage 1 tutorial progress is browser-local, and `is_first_login` is cleared only after the client receives the Zone 2 transition snapshot. It cannot identify whether Quest 1 was accepted.
  Evidence: `client/src/game-new/GameClient.ts` owns `RookGuardStageOneLessonState` and calls `markRookGuardFirstLoginSeen` in Zone 2; `client/src/characters/characterRepository.ts` and `supabase/migrations/20260607143000_rookguard_first_login.sql` only expose the first-login flag/RPC.

- Observation: The current Stage 2 transition changes only the in-memory player's zone and position. It is not saved until the existing save-and-leave flow. An abrupt server stop immediately after transition can therefore reload the character in Stage 1 even though a separately persisted quest remains accepted.
  Evidence: `server/internal/transport/websocket_handlers.go::handleAdvanceRookGuardStage` calls `world.State.MovePlayerToZone` and sends a snapshot but does not call `CharacterSaver`; `handleSaveAndLeaveWorld` is the existing runtime checkpoint.

- Observation: Stage 2 remains an online multiplayer zone because only `rookguard_zone1` is excluded by `world.IsOnlinePlayerZone`. Quest data must not be added to `PlayerSnapshot`, because that type is reused in join and movement broadcasts to other clients.
  Evidence: `server/internal/world/zones.go`, `server/internal/protocol/snapshots.go`, and `server/internal/protocol/world_messages.go` show the current zone and broadcast boundaries.

- Observation: `ConversationModal` already has asynchronous choices, but every page after page zero adds a Back button, repeated clicks are not guarded, and the modal always advances after `onChoice`. Those behaviors are unsafe for an authoritative one-action offer.
  Evidence: `client/src/game-new/ui/ConversationModal.ts::render`, `createBackButton`, and `choose`.

- Observation: The unchanged Stage 2 spawn `(9,4)` is two world units from the chosen center Crystal `(9,6)`, while manual Crystal interaction uses a 1.75-tile radius. An automatic offer at arrival cannot use server-side proximity as an acceptance prerequisite.
  Evidence: `server/internal/world/zones.go` defines the spawn and `client/src/game-new/GameClient.ts` defines the interaction radius.

- Observation: The repository has comprehensive Go tests and HTTP mock patterns but no committed frontend unit or browser-automation harness. Client verification should use `pnpm exec tsc --noEmit`, `pnpm run build`, and explicit manual desktop/mobile scenarios rather than introducing a test framework for this slice.
  Evidence: root `README.md`, `client/package.json`, `server/internal/persistence/supabase_characters_test.go`, and `server/internal/transport/server_test.go`.

- Observation: Reusing the existing authenticated Supabase RPC pattern for quest mutation would let a browser call the database function directly and bypass the Go server's live-zone and bound-character checks. Quest reads can continue to use the player's bearer token, but quest writes need a server-only credential.
  Evidence: the browser already has the project URL, anon key, and its own JWT, while existing `SupabaseCharacterStore` RPC calls use that same JWT. A function granted to `authenticated` is therefore not an unforgeable game-server boundary.

## Decision Log

- Decision: Keep the Stage 2 declaration at `19×13`, but serialize a centered `13×13` chamber at `x=3..15`, `y=0..12`.
  Rationale: This preserves the existing map dimensions while making the visible, playable floor read as a square. It follows Stage 1's established sparse-map behavior and leaves equal three-column invisible margins on both sides.
  Date/Author: 2026-07-21 / Codex.

- Decision: Put the Stage 2 Crystal on one blocked stone tile at `(9,6)`, keep spawn `(9,4)`, and keep `(9,5)` as walkable dirt.
  Rationale: `(9,6)` is the geometric center of the existing `19×13` map. The spawn remains valid and close, and one step to `(9,5)` puts the player inside the existing 1.75-tile manual interaction radius. The single blocked footprint matches Stage 1.
  Date/Author: 2026-07-21 / Codex.

- Decision: Use stable IDs `rookguard_first_steps_beyond_stone`, `rookguard_stage2_gateway_crystal`, `rookguard_crys`, `speak_with_crys`, and `return_to_gateway_crystal`.
  Rationale: The IDs distinguish durable data from display text, reserve Crys and the giver interactions, and make ordered progress possible without adding scripting, branching, or localization systems. `Crys` evokes the Crystal while reading as a human name, and his content identifies him as the guide who can teach the player about this new stage and zone.
  Date/Author: 2026-07-21 / Codex.

- Decision: Give Quest 1 exactly 25 character XP and no item reward, store that reward only in static content, and do not grant it in this slice.
  Rationale: Level 1 requires 100 XP in `server/internal/character/progression.go`, and the existing slime grants 25 XP in `server/internal/content/monster.go`. One slime's value is meaningful for a tutorial task but modest. No repository evidence justifies an item, and omitting an unused item-reward abstraction keeps the foundation small.
  Date/Author: 2026-07-21 / Codex.

- Decision: Persist quests in normalized `character_quests` and `character_quest_requirements` tables rather than a JSON progress blob.
  Rationale: Existing character subsystems use normalized child tables, composite keys naturally enforce one quest and one counter per requirement, row-level security remains explicit, and later objective updates can target one count without replacing an opaque document. Static order, text, targets, and reward remain in Go and are not duplicated in rows.
  Date/Author: 2026-07-21 / Codex.

- Decision: Put `active`, `ready_to_turn_in`, and `completed` records in the same table and derive Active Quests and Quest History in the protocol builder.
  Rationale: Completed quest records already are the history. A second history system would create needless synchronization and violates the requested minimum.
  Date/Author: 2026-07-21 / Codex.

- Decision: Send the quest journal only in the self-only top level of `world_snapshot` and in `CharacterSummaryResponse`; never add it to `PlayerSnapshot` or broadcast quest messages to a zone.
  Rationale: This gives `GameClient` and the Menu the authoritative data they need while preserving Stage 2's current multiplayer traffic and keeping one player's journal out of other players' movement/join messages.
  Date/Author: 2026-07-21 / Codex.

- Decision: The `accept_quest` payload contains `questId` plus an opaque `requestId`; it contains no character or giver identity. The server derives the character from `Client.PlayerID`, requires the authenticated connection token, and derives the giver from static content.
  Rationale: There is no client-supplied character identity to spoof. The request ID correlates delayed retries without becoming gameplay authority. The existing legacy bare-string `enter_world` path has no access token and must therefore be unable to accept a durable quest.
  Date/Author: 2026-07-21 / Codex.

- Decision: Invoke the quest-acceptance RPC with a server-only `SUPABASE_SERVICE_ROLE_KEY`, revoke browser roles from that function, and keep ordinary quest reads under the player's JWT and RLS.
  Rationale: Zone and bound-character checks are meaningful only if the browser cannot bypass them by calling the mutation RPC itself. A separate writer also prevents the service-role secret from entering `client/.env.local` or ordinary character-loading requests. The database still allowlists exact quest/requirement IDs and returns canonical state.
  Date/Author: 2026-07-21 / Codex.

- Decision: First acceptance requires the bound player to be in `rookguard_zone2`, but it does not require proximity to the Crystal. Sequential duplicate requests for an already loaded quest return success even if the player has since changed zone.
  Rationale: The offer opens automatically at a spawn that is outside the 1.75-tile interaction radius, and existing Zone 2 characters can be anywhere when they receive the intro. Zone validation still prevents first acceptance elsewhere. Manual reinteraction remains client-range-checked. Returning the existing canonical record makes retries idempotent.
  Date/Author: 2026-07-21 / Codex.

- Decision: Persist before mutating in-memory quest state and before sending `quest_accepted`; make the database RPC itself idempotent with `ON CONFLICT DO NOTHING`.
  Rationale: A positive acknowledgement must mean the quest is durable. If the WebSocket write fails after the database commit, reconnect loads the accepted row. A retry cannot reset status, timestamps, or progress.
  Date/Author: 2026-07-21 / Codex.

- Decision: Automatic Stage 2 dialogue is gated by the absence of Quest 1 in the authoritative journal plus a one-`GameClient`-session “already shown” guard, never by `is_first_login`.
  Rationale: Persisted quest presence suppresses the offer across reconnects and restarts; the session guard prevents repeated unaccepted snapshots from reopening it; and an existing Zone 2 character with no row receives the same onboarding.
  Date/Author: 2026-07-21 / Codex.

- Decision: Treat any authoritative `quest_accepted` result as a one-way UI boundary: disable Back on the teaching page, correlate failures with request IDs, and replace any stale offer after a late success.
  Rationale: Idempotent storage alone is insufficient if the browser can visually return to an Accept action. A success means the quest is present regardless of which retry produced it, while stale failures must not resolve newer attempts.
  Date/Author: 2026-07-21 / Codex.

- Decision: Do not make the pre-existing Stage 2 zone transition crash-safe in this slice.
  Rationale: Quest acceptance has its own immediate durability boundary and survives independently. Changing the broader save/checkpoint contract is outside the requested quest foundation. Restart acceptance must therefore use a character whose Zone 2 position has already been saved, while the known transition limitation remains documented.
  Date/Author: 2026-07-21 / Codex.

## Outcomes & Retrospective

Milestones 1–4 are implemented. The working tree now contains the square Stage 2 chamber, dual-stage Crystal visual, static and mutable quest models, normalized database foundation, private protocol journal, trusted authoritative acceptance path, and the Stage 2 conversation/Menu experience. The full Go suite passes, TypeScript compilation and the Vite production build pass, map copies are byte-identical, and `git diff --check` is clean. Vite retains only the pre-existing large-chunk warning.

Milestone 5 is complete. The migration was applied to the development database and the user completed the manual authenticated validation and repeated the automated suite, confirming that everything is working. The implemented slice now satisfies the Purpose section end to end: Stage 2 presents the square chamber and Crystal quest flow, acceptance is durable and authoritative, Menu → Quests reflects the journal, and the offer remains suppressed after acceptance. Crys rendering/interaction, objective completion, return/turn-in, and XP granting remain intentionally outside this slice.

During implementation, update this section after each milestone with the behavior actually delivered, any deviations from the named interfaces, and concise command/test evidence. At final completion, compare the observed desktop/mobile flow and persistence behavior with the Purpose section, and explicitly list anything intentionally left for the future Crys/turn-in slice.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders a Pixi.js scene, collects input, displays HTML UI, and sends WebSocket messages. The Go server under `server/internal` owns live player/world state, validates gameplay actions, creates snapshots, and talks to Supabase. Supabase migrations under `supabase/migrations` define durable per-character tables, row-level security (RLS), and controlled database functions. RLS means PostgreSQL decides which rows a signed-in account may read; this plan reserves quest mutation for the server role.

The design source is `docs/RookGuard gateway crystal zone.md`. Its Stage 2 section describes a “Simulated World Trial” centered on the Gateway Crystal, with the Crystal as guide and quest source. Quest 1, “First Steps Beyond Stone,” is to speak with a future guide and return to the Crystal; this plan applies the superseding product decision to name that character Crys and explicitly establishes him as the guide for this new stage of the Crystal trials who can teach the player more about the zone. The later level-8 completion gate, later quests, monsters, shops, NPCs, Stage 3, and broader open questions are not part of this plan. The user's requested chamber resolves the design document's still-open Stage 2 visual direction for this first slice.

`client/src/game-new/GameClient.ts` is the gameplay coordinator. It applies self snapshots, routes scene taps, owns the existing local Stage 1 tutorial state, opens Crystal conversations, and initiates the transition to Stage 2. `client/src/game-new/network/GameConnection.ts` only serializes/deserializes WebSocket envelopes. `client/src/game-new/scene/GameScene.ts` loads `/maps/<zoneId>.json`, renders terrain, and currently draws the Crystal only in `rookguard_zone1` at `(9,5)`. `client/src/game-new/assets/loadGameAssets.ts`, `client/src/game-new/map/loadMap.ts`, `renderMap.ts`, and `coordinates.ts` already support all required tiles and the existing Crystal asset and should not need behavior changes.

`client/src/game-new/ui/GameShell.ts` composes the HUD, conversation modal, and character modal. Its top-right icon is currently announced as “Character,” but the requested teaching calls it Menu. `ConversationModal.ts` renders page sequences and optional choices. `CharacterController.ts` owns whether the character/menu modal is open, fetches `/dev/player/character-summary`, tracks the active tab, and already exposes `refreshIfOpen()`. `CharacterModal.ts` renders Overview, Equipment, and Magic Marks and must gain Quests. `client/src/styles.css` owns all of these responsive layouts. `client/src/characters/characterRepository.ts` owns Supabase character metadata, including `is_first_login`; do not change it for quest progress.

On the server, `server/internal/transport/websocket.go` dispatches message types. `websocket_handlers.go` binds authenticated sessions, builds world snapshots, moves Stage 1 players to Stage 2, and saves on explicit leave. `server/internal/transport/server.go` declares narrow persistence interfaces and tracks the character ID and access token bound to each socket. `server/internal/world/state_players.go` defines `RuntimePlayer` and protected state-copy/update helpers. `server/internal/world/zones.go` defines `rookguard_zone1`, `rookguard_zone2`, and the `(9,4)` Stage 2 spawn; only Stage 1 is offline, so Stage 2 must remain multiplayer-visible. `server/cmd/game-server/main.go` loads all three map files and wires one `SupabaseCharacterStore` as both character loader and saver.

`server/internal/persistence/supabase_characters.go` loads a character and related tables through Supabase REST using the account's bearer token, then maps them into `RuntimePlayer`. It fails world entry if a related-table read fails. Its save RPC replaces skills, equipment, inventory, and magic, but should not be expanded to replace quests: quest acceptance needs an immediate independent write that a later save cannot erase. Create a separate server-only quest writer that uses `SUPABASE_SERVICE_ROLE_KEY`; never expose that secret through a `VITE_` variable or client configuration. `server/internal/protocol/snapshots.go`, `world_messages.go`, and `character_messages.go` convert private runtime state into client-facing data. Static definitions belong under `server/internal/content`, following the existing item and monster registries; mutable per-character records belong under `server/internal/character` and `server/internal/world`.

The two Stage 1 map copies are identical and use a single blocked stone Crystal footprint at `(9,5)`. The two Stage 2 copies are also currently identical. `server/internal/world/map.go` and the client coordinate helpers agree that integer coordinates are tile centers and that missing cells are blocked. Keep `server/data/maps/rookguard_zone2.json` as the authored source and copy it byte-for-byte to `client/public/maps/rookguard_zone2.json` after every map edit.

This plan assumes no existing quest system and intentionally adds only acceptance and read/display foundations. Do not search for or build categories, repeatability, level ranges, localization, optional objectives, currencies, branches, scripting, Crys's NPC/rendering/interaction behavior, objective events, turn-in, reward granting, or a separate history store. Do not add a frontend testing framework or new runtime dependency. Do not refactor unrelated character-summary authentication, reconnect behavior, or save checkpoints.

## Assumptions and explicit boundaries

There are no unresolved content, map, protocol, or persistence-design choices in this plan. Implementation assumes the development Supabase project can provide a service-role key to the Go server; without it, ordinary character loading continues but quest acceptance deliberately fails closed. The key is an operational server secret, not a client setting.

The map change does not migrate arbitrary saved Stage 2 coordinates. The automatic conversation is position-independent, so every loaded `rookguard_zone2` character without Quest 1 still receives it as required. The manual existing-character scenario should use a saved walkable position inside the new chamber, normally `(9,4)`. If real deployed data later reveals stranded Zone 2 positions outside the chamber, handle relocation as a separately approved data migration rather than silently broadening this slice.

The existing Stage 2 transition remains an explicit-save checkpoint, not a crash-safe transition. Quest acceptance itself is immediately durable; restart verification first saves the character's Zone 2 position so the older zone behavior does not mask that result. Client timing and responsive behavior have no automated browser harness in this repository and therefore retain the manual probes named below.

## Target quest, state, and wire contract

Create `server/internal/content/quest.go` as the single static registry for this slice. Use strings as durable IDs and define exactly these constants and types:

    const (
        QuestIDRookGuardFirstStepsBeyondStone = "rookguard_first_steps_beyond_stone"
        QuestGiverIDRookGuardStageTwoGatewayCrystal = "rookguard_stage2_gateway_crystal"
        QuestTargetIDRookGuardCrys = "rookguard_crys"
        QuestRequirementIDSpeakWithCrys = "speak_with_crys"
        QuestRequirementIDReturnToGatewayCrystal = "return_to_gateway_crystal"
    )

    type QuestRequirementType string

    const (
        QuestRequirementTypeTalkToNPC QuestRequirementType = "talk_to_npc"
        QuestRequirementTypeReturnToQuestGiver QuestRequirementType = "return_to_quest_giver"
    )

    type QuestRequirementDefinition struct {
        RequirementID string
        Type QuestRequirementType
        TargetID string
        RequiredCount int
        Text string
    }

    type QuestRewardDefinition struct {
        Experience int
    }

    type QuestDefinition struct {
        QuestID string
        Title string
        Description string
        QuestGiverID string
        Requirements []QuestRequirementDefinition
        Rewards QuestRewardDefinition
    }

    func GetQuestDefinition(questID string) (QuestDefinition, bool)

The one registry entry must have title `First Steps Beyond Stone`, description `Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal.`, giver `rookguard_stage2_gateway_crystal`, and reward `{Experience: 25}`. Its ordered requirements are:

1. `speak_with_crys`, type `talk_to_npc`, target `rookguard_crys`, required count `1`, text `Speak with Crys and learn more about this zone.`
2. `return_to_gateway_crystal`, type `return_to_quest_giver`, target `rookguard_stage2_gateway_crystal`, required count `1`, text `Return to the RookGuard Gateway Crystal.`

Create `server/internal/character/quest.go` for mutable data. A zero `CompletedAtUnix` means the optional value is absent; every `Unix` value is milliseconds since the Unix epoch, matching existing client/server timestamp conventions.

    type QuestStatus string

    const (
        QuestStatusActive QuestStatus = "active"
        QuestStatusReadyToTurnIn QuestStatus = "ready_to_turn_in"
        QuestStatusCompleted QuestStatus = "completed"
    )

    func (status QuestStatus) Valid() bool

    type QuestRequirementProgress struct {
        RequirementID string
        CurrentCount int
    }

    type QuestProgress struct {
        QuestID string
        Status QuestStatus
        Requirements []QuestRequirementProgress
        AcceptedAtUnix int64
        CompletedAtUnix int64
    }

Add `Quests []character.QuestProgress` with `json:"-"` to `world.RuntimePlayer`. Extend `copyRuntimePlayer` to copy the quest slice and each nested requirements slice. Add `server/internal/world/state_quests.go` with locked helpers:

    func (s *State) PlayerQuestProgress(playerID string, questID string) (character.QuestProgress, bool)
    func (s *State) UpsertPlayerQuestProgress(playerID string, progress character.QuestProgress) bool

The getter returns a deep copy. The upsert replaces the matching quest ID or appends it exactly once, deep-copies nested progress, and returns false only when the player is absent. No requirement-update method belongs in this slice.

Create `server/internal/protocol/quest_messages.go`. It joins persisted counts to the static requirement order and defines the following JSON-facing Go types. The TypeScript definitions in `client/src/shared/types.ts` must mirror the property names and unions exactly.

    type QuestRequirementSummary struct {
        RequirementID string `json:"requirementId"`
        Type content.QuestRequirementType `json:"type"`
        TargetID string `json:"targetId"`
        RequiredCount int `json:"requiredCount"`
        CurrentCount int `json:"currentCount"`
        Text string `json:"text"`
    }

    type QuestRewardSummary struct {
        Experience int `json:"experience"`
    }

    type QuestSummary struct {
        QuestID string `json:"questId"`
        Title string `json:"title"`
        Description string `json:"description"`
        QuestGiverID string `json:"questGiverId"`
        Status character.QuestStatus `json:"status"`
        Requirements []QuestRequirementSummary `json:"requirements"`
        Rewards QuestRewardSummary `json:"rewards"`
        AcceptedAtUnix int64 `json:"acceptedAtUnix"`
        CompletedAtUnix int64 `json:"completedAtUnix,omitempty"`
    }

    type QuestJournalSummary struct {
        ActiveQuests []QuestSummary `json:"activeQuests"`
        QuestHistory []QuestSummary `json:"questHistory"`
    }

    func BuildQuestSummary(progress character.QuestProgress) (QuestSummary, bool)
    func BuildQuestJournalSummary(progress []character.QuestProgress) QuestJournalSummary

`BuildQuestSummary` must iterate the static definition, looking up each stored count by requirement ID, and default missing counts to zero. That preserves content order without persisting an order column. Unknown definitions are omitted rather than guessed. `BuildQuestJournalSummary` must allocate both slices so empty JSON is `[]`, put `active` and `ready_to_turn_in` in `activeQuests`, put `completed` in `questHistory`, and never create a second history data source.

Add `Quests QuestJournalSummary` with JSON name `quests` to the top-level `protocol.WorldSnapshotPayload` and `protocol.CharacterSummaryResponse`. Build it from the local `RuntimePlayer.Quests` in `BuildWorldSnapshot` and `BuildCharacterSummaryResponse`. Do not add quests to `protocol.PlayerSnapshot`.

The inbound and outbound WebSocket envelopes are exact. `requestId` is an opaque nonblank client-generated string of at most 128 characters; it is echoed, not trusted as identity:

    {"type":"accept_quest","payload":{"requestId":"quest-accept-1","questId":"rookguard_first_steps_beyond_stone"}}

    {"type":"quest_accepted","payload":{"requestId":"quest-accept-1","quest":{...the full QuestSummary...}}}

    {"type":"quest_accept_failed","payload":{"requestId":"quest-accept-1","questId":"rookguard_first_steps_beyond_stone","reason":"quest_not_available"}}

Define these protocol structs and builders in `quest_messages.go`:

    type AcceptQuestPayload struct {
        RequestID string `json:"requestId"`
        QuestID string `json:"questId"`
    }

    type QuestAcceptedPayload struct {
        RequestID string `json:"requestId"`
        Quest QuestSummary `json:"quest"`
    }

    type QuestAcceptedMessage struct {
        Type string `json:"type"`
        Payload QuestAcceptedPayload `json:"payload"`
    }

    type QuestAcceptFailedPayload struct {
        RequestID string `json:"requestId"`
        QuestID string `json:"questId"`
        Reason string `json:"reason"`
    }

    type QuestAcceptFailedMessage struct {
        Type string `json:"type"`
        Payload QuestAcceptFailedPayload `json:"payload"`
    }

    func BuildQuestAcceptedMessage(requestID string, quest QuestSummary) QuestAcceptedMessage
    func BuildQuestAcceptFailedMessage(requestID string, questID string, reason string) QuestAcceptFailedMessage

Stable failure reasons are `invalid_payload`, `player_not_in_world`, `missing_access_token`, `quest_not_found`, `quest_not_available`, `persistence_unavailable`, and `persistence_failed`. The client may map these codes to friendly text, but the server must not return database error details.

In TypeScript, use these exact shapes; add `quests: QuestJournalSummary` to both `WorldSnapshotMessage.payload` and `CharacterSummaryResponse`; and add both new messages to `ServerMessage`:

    export type QuestStatus = "active" | "ready_to_turn_in" | "completed";

    export type QuestRequirementType = "talk_to_npc" | "return_to_quest_giver";

    export type QuestRequirementSummary = {
      requirementId: string;
      type: QuestRequirementType;
      targetId: string;
      requiredCount: number;
      currentCount: number;
      text: string;
    };

    export type QuestRewardSummary = { experience: number };

    export type QuestSummary = {
      questId: string;
      title: string;
      description: string;
      questGiverId: string;
      status: QuestStatus;
      requirements: QuestRequirementSummary[];
      rewards: QuestRewardSummary;
      acceptedAtUnix: number;
      completedAtUnix?: number;
    };

    export type QuestJournalSummary = {
      activeQuests: QuestSummary[];
      questHistory: QuestSummary[];
    };

    export type QuestAcceptedMessage = {
      type: "quest_accepted";
      payload: { requestId: string; quest: QuestSummary };
    };

    export type QuestAcceptFailedMessage = {
      type: "quest_accept_failed";
      payload: { requestId: string; questId: string; reason: string };
    };

## Plan of Work

### Milestone 1: Build and prove the square chamber and shared Crystal rendering

Replace the tile array in `server/data/maps/rookguard_zone2.json` while retaining `zoneId: "rookguard_zone2"`, `width: 19`, `height: 13`, `originX: 0`, and `originY: 0`. Serialize tiles in deterministic `y`-then-`x` order for `x=3..15` and `y=0..12`. Every perimeter cell where `x` is 3 or 15 or `y` is 0 or 12 is `{tileId:"stone", walkable:false}`. The center `(9,6)` is also blocked stone. Use walkable grass only at `(5,9)`, `(6,9)`, `(5,10)`, `(12,2)`, `(13,2)`, and `(13,3)`. Use walkable sand only at `(12,9)`, `(13,9)`, `(13,8)`, `(5,2)`, `(6,2)`, and `(5,3)`. Every other interior cell is walkable dirt. This produces 169 serialized cells: 49 blocked stone, 108 dirt, 6 grass, 6 sand, and no water. Then copy the complete server file over `client/public/maps/rookguard_zone2.json`; do not hand-maintain two divergent tile arrays.

Extend `server/internal/world/map_test.go` with `TestRookGuardStageTwoMapMatchesClientCopy` and `TestRookGuardStageTwoMapHasSquareMainChamber`. Resolve repository-relative fixtures robustly from the package test directory. Assert byte identity, the unchanged declaration, the exact `13×13` footprint and tile counts, no serialized cells outside it, no water, a blocked stone perimeter and center, a walkable `(9,4)` spawn for the existing player radius `0.35`, and a walkable `(9,5)` approach cell. Also assert `(9,6)` is not walkable and use a four-direction flood fill from spawn to prove every walkable interior tile is reachable around the Crystal. The test names should match the focused command in Concrete Steps.

In `client/src/game-new/scene/GameScene.ts`, replace the single Stage 1 zone/cell constants with a lookup containing `rookguard_zone1 → (9,5)` and `rookguard_zone2 → (9,6)`. `renderGatewayCrystalVisual` should obtain the cell for the loaded zone and return for every other zone. Keep the existing asset, scale 3, anchor `(0.5,0.62)`, object layer, clear-on-map-change behavior, and call order unchanged.

Do not change `GameClient.ts` in this milestone; Stage 2 tap routing is added atomically with the quest UI in Milestone 4 so this milestone remains compilable and independently verifiable. No changes are expected in `loadGameAssets.ts`, `loadMap.ts`, `renderMap.ts`, `coordinates.ts`, `server/internal/world/map.go`, or `server/internal/world/zones.go`.

At the end of this milestone, the focused world tests and `pnpm exec tsc --noEmit` must pass, both JSON files must compare byte-for-byte, Stage 1 must still show its Crystal at `(9,5)`, and a Stage 2 snapshot must show the same Crystal visual over an impassable center tile at `(9,6)`.

### Milestone 2: Add durable quest content and per-character persistence

Create `server/internal/content/quest.go` and `server/internal/content/quest_test.go` with the exact registry contract above. `TestRookGuardFirstStepsBeyondStoneDefinition` must assert every ID, title, description, giver, requirement order/type/target/count/text, and the XP-only value 25. It should also prove a missing ID is rejected. Return a defensive copy of the requirements slice so callers cannot mutate registry content.

Create `server/internal/character/quest.go` with the status and progress types above. Add the `RuntimePlayer.Quests` field and deep copy support in `server/internal/world/state_players.go`; add `server/internal/world/state_quests.go` and `state_quests_test.go`. Tests must prove lookup returns an isolated copy, first upsert appends, repeated upsert replaces rather than duplicates, and changes to a returned nested requirement slice do not mutate authoritative state.

Create `supabase/migrations/20260721120000_rookguard_quest_foundation.sql`. Add `public.character_quests` with `character_id uuid not null references public.characters(id) on delete cascade`, `quest_id text not null`, `status text not null`, `accepted_at timestamptz not null default now()`, optional `completed_at timestamptz`, and primary key `(character_id, quest_id)`. Add checks for a nonblank quest ID, status in `active`, `ready_to_turn_in`, or `completed`, completed rows having a non-null completion timestamp, non-completed rows having a null completion timestamp, and completion not preceding acceptance.

In the same migration, add `public.character_quest_requirements` with `character_id uuid not null`, `quest_id text not null`, `requirement_id text not null`, `current_count integer not null default 0`, primary key `(character_id, quest_id, requirement_id)`, and a cascading composite foreign key to `character_quests`. Check that requirement IDs are nonblank and counts are nonnegative. Static content supplies order and required counts, so do not add a sequence, target, text, reward, or definition table.

Enable RLS on both tables. Add authenticated SELECT policies using the repository's existing `exists (select 1 from public.characters ... account_id = (select auth.uid()))` pattern. Explicitly revoke all table privileges from `anon` and `authenticated`, then grant only SELECT to `authenticated`; do not add direct INSERT, UPDATE, or DELETE policies. This makes browser mutation fail by privilege as well as by policy. Existing characters receive no backfill: a Zone 2 character with no Quest 1 row must be treated as unaccepted.

Add `public.accept_character_quest(p_character_id uuid, p_quest_id text) returns jsonb` as `language plpgsql security definer set search_path = public`. It must verify that the character exists, reject every quest ID except `rookguard_first_steps_beyond_stone`, insert an `active` parent row with `ON CONFLICT DO NOTHING`, insert the two stable requirement rows at zero with `ON CONFLICT DO NOTHING`, and return the canonical parent status/timestamps plus all current requirement IDs/counts as one JSON object. Existing rows must not have their status, `accepted_at`, `completed_at`, or counts reset. Revoke execute from `public`, `anon`, and `authenticated`, and grant it only to `service_role`. Do not check `characters.zone_id` inside the RPC: an authenticated browser cannot invoke it, and the game server validates the live in-memory zone before its trusted call. The server-only key must never be sent to the browser or logged.

The function's JSON result contract is exact. PostgreSQL timestamps are RFC3339-compatible strings and `completed_at` is JSON null until completion; order the two requirement entries as Crys then Crystal:

    {
      "quest_id": "rookguard_first_steps_beyond_stone",
      "status": "active",
      "accepted_at": "2026-07-21T05:00:00.000000+00:00",
      "completed_at": null,
      "requirements": [
        {"requirement_id": "speak_with_crys", "current_count": 0},
        {"requirement_id": "return_to_gateway_crystal", "current_count": 0}
      ]
    }

Mirror those snake-case keys with explicit Go JSON tags on the private RPC response structs in `supabase_quests.go`. Protocol conversion, not the database, changes them to camel case and Unix milliseconds.

Create `server/internal/persistence/supabase_quests.go`. Add REST row types for both tables and the RPC result. Add a `loadQuestProgress(ctx, characterID, accessToken) ([]character.QuestProgress, error)` helper that queries both tables, groups counters by quest ID, parses timestamps through the existing millisecond helper, validates status, and returns an empty non-nil slice for no rows. Treat either GET failure or malformed canonical data as an error so world entry fails closed rather than presenting an accepted quest as absent.

In `server/internal/persistence/supabase_characters.go::LoadRuntimePlayer`, call `loadQuestProgress`, include the count in the diagnostic log, and attach it to `RuntimePlayer.Quests`. Do not add quests to `saveRuntimeCharacterStatePayload` or the replace-all `save_runtime_character_state` RPC.

Define this narrow interface in `server/internal/transport/server.go` and add a `QuestAccepter CharacterQuestAccepter` field to `Server`:

    type CharacterQuestAccepter interface {
        AcceptCharacterQuest(
            ctx context.Context,
            characterID string,
            questID string,
        ) (character.QuestProgress, error)
    }

In `server/internal/persistence/supabase_quests.go`, define a separate `SupabaseQuestStore`, `NewSupabaseQuestStore(baseURL, serviceRoleKey string)`, and `NewSupabaseQuestStoreFromEnv() (*SupabaseQuestStore, bool)`. The environment constructor requires `SUPABASE_URL` (falling back to `VITE_SUPABASE_URL` only for the URL) and the server-only `SUPABASE_SERVICE_ROLE_KEY`; it must never fall back to an anon key for writes. `AcceptCharacterQuest` validates nonblank inputs, posts `{p_character_id, p_quest_id}` to `/rest/v1/rpc/accept_character_quest` with the service-role key in both `apikey` and `Authorization: Bearer ...`, decodes the exact JSON object above, converts timestamps to Unix milliseconds, validates the canonical quest ID/status/progress, and returns `QuestProgress`.

Keep `SupabaseCharacterStore` as the player-token reader/ordinary saver and `SupabaseQuestStore` as the trusted quest writer. In `server/cmd/game-server/main.go`, configure them independently: loader/saver continue to require URL plus anon key, while `server.QuestAccepter` is set only when URL plus service-role key exist. Log whether quest persistence is enabled without logging any key. Update root `README.md` and `docs/development.md` to document `SUPABASE_SERVICE_ROLE_KEY` as a server-only prerequisite for quest acceptance and explicitly forbid placing it in `client/.env.local` or any `VITE_` variable.

Create `server/internal/persistence/supabase_quests_test.go` and extend the fixture router in `supabase_characters_test.go`. Using `httptest.Server`, prove empty quest tables load as an empty slice; an `active` row and its two counters load even when `is_first_login` is false; timestamps/status/counts map correctly; either table failing aborts the load; acceptance sends the server-chosen character ID and quest ID to the exact RPC with the service-role key—not a player or anon token—in both required headers; canonical results decode; and HTTP or malformed responses never fabricate progress. Prove the quest writer is not configured without `SUPABASE_SERVICE_ROLE_KEY`. These tests are the repository-level persistence tests; database RLS is verified separately in Milestone 5.

At the end of this milestone, content, character/world, and persistence tests must pass. Repeating the trusted database RPC for one character must leave one parent row, two requirement rows, the original acceptance timestamp, and unchanged counts, while an authenticated browser role cannot execute the function at all.

### Milestone 3: Add private summaries and authoritative WebSocket acceptance

Create `server/internal/protocol/quest_messages.go`, then modify `world_messages.go`, `character_messages.go`, and `snapshots.go` according to the target contract. Update `server/internal/protocol/snapshots_test.go` to prove static definitions and progress join in static order; missing counts become zero; `active` and `ready_to_turn_in` appear under Active Quests; `completed` appears under Quest History with `completedAtUnix`; both empty lists serialize as arrays; self `world_snapshot` and character summary contain the same journal; and `PlayerSnapshot`, `player_joined`, and `player_moved` contain no quest field.

Add `accept_quest` dispatch to `server/internal/transport/websocket.go` and implement `handleAcceptQuest` in `websocket_handlers.go`. The exact order matters:

1. Decode `requestId` and `questId`, trim both, and send `invalid_payload` if JSON is malformed, either is empty, or the request ID exceeds 128 characters. Echo an empty request ID only when malformed input made correlation impossible.
2. Require `client.PlayerID` and `client.AccessToken`; use no character identity from JSON, including ignored extra fields.
3. Resolve the definition with `content.GetQuestDefinition`; reject unknown IDs.
4. Copy the bound player from `world.State`; reject an absent player.
5. If that player already has the quest in any of the three statuses, immediately return `quest_accepted` with the existing canonical summary and the request's ID. Do not call persistence again or reset anything, and do not reapply a zone check to a retry.
6. For first acceptance, require `player.ZoneID == world.ZoneRookGuard2`. Do not require Crystal proximity, for the automatic-arrival reasons recorded in the Decision Log.
7. Require `Server.QuestAccepter`, call the trusted writer with the bound character ID and quest ID, and do not mutate world state while it is pending. The player's access token proves this is an authenticated bound WebSocket session but is not forwarded to the service-role writer.
8. If persistence fails, log the internal error, send only `persistence_failed`, and leave in-memory state absent. If it succeeds, upsert the returned canonical progress into `world.State`, build its summary, and only then send `quest_accepted` to that one `Client` with `WriteJSON`.

Do not broadcast success, failure, or journal changes. Do not award XP, update a requirement, change quest status, alter the player's zone, or send a generic character-refresh broadcast. The handler's success response plus `GameClient`'s local upsert is the immediate client update, while `CharacterController.refreshIfOpen()` refreshes the open Menu from the same in-memory state.

Create `server/internal/transport/websocket_quests_test.go` using the existing Go WebSocket and `httptest` dependencies with fake character loader/accepter implementations. Cover malformed/missing/oversized request IDs and exact echoing; unknown quests; no bound player; the legacy `enter_world` form with no token; wrong-zone first acceptance; an existing unaccepted Stage 2 character positioned away from the Crystal; a spoofing attempt that adds `characterId` for another character on the same account; persistence failure leaving state unchanged; persistence blocking while state remains unchanged and success appearing only after release; sequential duplicate acceptance returning the same quest with one runtime record and one accepter call; and success/failure being unicast. Retain or extend `TestVisiblePlayerCopiesInZoneShowsOtherPlayersInRookGuardZone2` so two Stage 2 clients still see each other and movement/join snapshots remain quest-free.

At the end of this milestone, a raw authenticated client in Stage 2 can accept Quest 1 exactly once, receive the full summary after persistence, reconnect through the loader, and see it in the self snapshot and character summary. Another character cannot be named in the payload, and browser credentials cannot invoke the database mutation RPC.

### Milestone 4: Deliver the introduction, one-action acceptance, and Quests menu

Modify `client/src/shared/types.ts` with the exact quest types/messages described above. Add `GameConnection.sendAcceptQuest(questId: string, requestId: string): boolean` in `client/src/game-new/network/GameConnection.ts`; it sends only the exact `accept_quest` envelope and does not decide eligibility.

Enhance `client/src/game-new/ui/ConversationModal.ts` generically. Add `allowBack?: boolean` to `ConversationPage`, default true. Change `Conversation.onChoice` to return `void | boolean | Promise<void | boolean>`, where `false` leaves the current page in place and `true` or `void` follows the choice's normal navigation. Add a pending-choice guard, disable all actions while the callback is awaiting, expose `aria-busy`, catch thrown errors, and show their message in a live `.game-client-conversation-error` element without advancing. Reset pending/error state on `show`, page changes, completion, and `destroy`. Both the Quest 1 offer page and its post-acceptance teaching page set `allowBack: false`: the offer has only `Accept quest`, and accepted state can never navigate back to an offer. Server-side idempotency remains required even with disabled buttons.

In `GameClient.ts`, add the exact Quest 1 and entity constants, the two-zone Crystal-cell lookup and existing 1.75 interaction distance, an empty/current `QuestJournalSummary`, a `rookGuardStageTwoIntroShownThisSession` boolean, a `rookGuardStageTwoOfferOpen` boolean, and a monotonically increasing request sequence. Separate shared Crystal hit/distance detection from the existing Stage 1 lesson switch, preserve every Stage 1 branch, and route only an in-range Stage 2 tap to the quest behavior below. Do not broaden the clickable footprint to the decorative 3×3 sprite.

Use one exact private result/pending contract:

    type QuestAcceptanceResult = {
      accepted: boolean;
      reason?: string;
    };

    pendingQuestAcceptance?: {
      requestId: string;
      questId: string;
      resolve: (result: QuestAcceptanceResult) => void;
      timeoutId: number;
    };

Create request IDs such as `quest-accept-1`; create the pending record and 10-second timer before sending. A matching `quest_accept_failed` clears only that attempt, maps its stable reason to friendly text, and resolves `{accepted:false, reason}`. Ignore a stale failure whose request ID does not match the current attempt. Every `quest_accepted` upserts the authoritative summary and calls `characterController.refreshIfOpen()`. If its request ID matches the pending attempt, resolve success. If an older success arrives while a newer attempt is pending, the desired quest state is nevertheless authoritative, so resolve the newer attempt as success and ignore its eventual response. Clear/resolved pending state in `destroy`.

Track whether the Stage 2 offer conversation is currently shown. On every success, capture that flag and set it false immediately before resolving anything. If the success arrives after timeout with no pending attempt and the captured flag was true, replace the stale offer with a one-page accepted-teaching conversation; do not leave an enabled Accept control on screen. A normal matching success lets the awaiting choice advance to the non-backtrackable teaching page. The offer's choice callback must first check the local journal: if a late success already added Quest 1, advance without sending another request. Otherwise await the exact result; on failure throw `Error(friendlyReason)` so `ConversationModal` renders the error and remains on the offer, and on success return true. This is one unambiguous failure path—do not alternate between a silent false result and a thrown error.

At the beginning of `applyWorldSnapshot`, replace the local journal with `message.payload.quests` and compute/reserve the automatic-intro decision before the first `await`: when the incoming zone is `rookguard_zone2`, Quest 1 is absent from both lists, and the session guard is false, set the guard immediately and remember to show the intro after map application. This prevents overlapping async snapshots from opening it twice. After the scene has loaded and controllers refresh, recheck that the current zone is still Stage 2 and the quest is still absent, then show it. Do not read `options.isFirstLogin`, `firstLoginWelcomeShown`, `pendingRookGuardFirstLoginSeen`, local storage, or `characterRepository` to make this decision. Keep first-login clearing solely as transition bookkeeping, invoke it fire-and-forget after the quest decision, and never await it before opening the Stage 2 conversation.

Use the following five-page Crystal conversation, preserving the design document's controlled-trial tone. Small punctuation changes are acceptable, but the meaning and named UI path must remain exact:

1. `Welcome, adventurer. You have entered Stage 2 of the RookGuard Gateway Crystal.`
2. `This chamber is a controlled echo of the world beyond. Here, you will learn the main mechanics needed to survive outside the Crystal.`
3. `Your first lesson is quests. A quest gives you an objective, records your progress, and asks you to return when the work is done.`
4. `First Steps Beyond Stone asks you to speak with Crys, the guide for this new stage of the Crystal trials. He can teach you more about this zone. Then return to me for your reward.` Show a task card titled `First Steps Beyond Stone`, description `Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal.`, `allowBack: false`, and exactly one choice labeled `Accept quest` with local choice ID `accept_rookguard_first_steps_beyond_stone`.
5. Only after `quest_accepted`: `Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed.` Set `allowBack: false` on this page as well.

The offer choice creates the pending promise before calling `sendAcceptQuest`. A disconnected send resolves that attempt as failed immediately. A server failure or timeout follows the single thrown-error path above, keeping page 4 visible and enabled for retry. Never advance optimistically, and never expose page 4 again after local journal state contains the quest.

For an in-range Stage 2 Crystal tap, look for Quest 1 across active and history. If absent, reopen the offer flow regardless of the automatic session guard. If present, never include an acceptance choice. For an active quest, find the first ordered requirement whose `currentCount < requiredCount` and show its player-facing text as the current objective. In this slice that is `Speak with Crys and learn more about this zone.` at `0/1`. If seeded future data is `ready_to_turn_in`, state that its objectives are complete without granting or turning it in; if it is `completed`, state that the quest is complete. Stage 1 Crystal behavior remains delegated to its unchanged lesson switch.

In `client/src/game-new/ui/GameShell.ts`, retain the existing class and data attributes but turn the top-right icon into a visibly labeled Menu button: keep the image, add `<span class="game-client-character-button-label">Menu</span>`, set `aria-label="Menu"`, and add `title="Menu"`. In `CharacterModal.ts`, change the dialog/nav fallback labels from Character to Menu where appropriate, add `"quests"` to `CharacterModalTab` and `isCharacterModalTab`, add a Quests tab button, and add an explicit quests rendering branch before the current equipment fallback. Do not add quest mutation callbacks to `CharacterModalActions` or `CharacterController`; the controller remains responsible only for open/close, tab selection, summary fetch, and `refreshIfOpen()`.

Render two semantic sections from `state.summary.quests`: `Active Quests` shows both active and ready-to-turn-in summaries; `Quest History` shows completed summaries from the same records. A Quest card shows title, description, status, every ordered objective with `currentCount/requiredCount`, and `Reward: 25 XP`. Use the exact history empty state `No completed quests yet.` and an analogous clear active empty state. Do not render an Accept button in the Menu.

Add focused styles to `client/src/styles.css` for a two-column quests view, section/card/list/objective/reward/empty-state elements, disabled/pending conversation choices, and the conversation error. The existing Menu button is a fixed `54×54` grid with an image at 100%, so explicitly change it to two grid rows: `38px auto`, `64px` width, automatic height with at least `64px`, a 2px gap, and compact padding; constrain its image to `38×38`; and style `.game-client-character-button-label` as centered, uppercase, high-contrast text at 9px with line-height 1. At the existing mobile rule, use `32px auto`, a `54px` button width/minimum height, a `32×32` image, and an 8px label. At the existing `max-width: 520px` breakpoint, stack the quest sections, preserve scrolling, and put the four Menu tabs on a second grid row if they would clip rather than shrinking text to illegibility. Preserve the existing portrait-to-landscape mobile fallback.

No application changes are expected in `client/src/game-new/character/CharacterController.ts`, `client/src/characters/characterRepository.ts`, either first-login migration, `loadGameAssets.ts`, `loadMap.ts`, `renderMap.ts`, `coordinates.ts`, or `server/internal/world/map.go`. Their relevant behavior is consumed, not replaced.

At the end of this milestone, a fresh or existing unaccepted Stage 2 character sees the intro once per unaccepted client session, acceptance advances only after the durable acknowledgement, Menu → Quests immediately shows the active quest, history has an intentional empty state, and the Crystal reminder cannot offer the quest again.

### Milestone 5: Verify durability, authorization, responsive UI, and regressions

Run every command in Concrete Steps and record concise evidence in `Progress`, `Surprises & Discoveries`, and this section. Fix failures within the files named by this plan rather than broadening scope. Apply the migration to the linked São Paulo development Supabase project according to `supabase/README.md`; do not run authorization smoke checks against production accounts.

Use two disposable authenticated users, with two characters on user A and one on user B, to exercise transport binding and RLS. Through the game server, enter as A's first character and send acceptance twice; adding A's second character ID to the JSON must not affect it. From a secure server/admin shell—not a browser—call the service-role RPC twice for a separate disposable character and observe one parent, two counters, the same `accepted_at`, status `active`, and both counts zero; this directly proves the SQL function's idempotence rather than only the handler's in-memory fast path. With either user's browser JWT, direct execution of `accept_character_quest` and direct INSERT/UPDATE/DELETE on both quest tables must fail by privilege. User A may SELECT rows for A's characters but not B's; user B cannot see A's. Roll back disposable SQL transactions when possible or delete the disposable users afterward so cascading character deletion removes test quest rows.

Complete every manual scenario in Validation and Acceptance on desktop and mobile. Pay special attention to the distinction between quest durability and the pre-existing unsaved zone transition: before the restart test, save-and-leave once from Stage 2 so the character's zone itself is durable. Record that Quest 1 remains accepted and the automatic offer stays suppressed after reconnect, sign-out/sign-in, and a Go server restart. Also record the character XP immediately before and after acceptance; it must be unchanged because the 25 XP reward is definition/display data only.

## Concrete Steps

All paths and commands below assume the repository root is `/Users/fabiorezende/Documents/gihub/Nahuin-web`. Before implementation, repeat the baseline and confirm that any new unrelated user changes are preserved:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    git status --short --branch

The research-time output was:

    ## main...origin/main [ahead 1]

There were no modified or untracked files before this plan was created. Do not discard later user changes.

Prove the map milestone:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cp server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    cd server
    go test ./internal/world -run RookGuardStageTwoMap
    cd ../client
    pnpm exec tsc --noEmit

`cmp` is intentionally silent on success and exits zero. The focused Go command should report `ok` for `nahuin/server/internal/world` and the new tests must pass.

Exercise the server milestones incrementally:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/content/quest.go internal/content/quest_test.go internal/character/quest.go internal/world/map_test.go internal/world/state_players.go internal/world/state_quests.go internal/world/state_quests_test.go internal/protocol/quest_messages.go internal/protocol/world_messages.go internal/protocol/character_messages.go internal/protocol/snapshots.go internal/protocol/snapshots_test.go internal/persistence/supabase_characters.go internal/persistence/supabase_characters_test.go internal/persistence/supabase_quests.go internal/persistence/supabase_quests_test.go internal/transport/server.go internal/transport/websocket.go internal/transport/websocket_handlers.go internal/transport/websocket_quests_test.go cmd/game-server/main.go
    go test ./internal/content ./internal/persistence ./internal/protocol ./internal/transport ./internal/world
    go test ./...

Expect every package to report `ok` or `[no test files]` and no race, panic, or data leakage assertion. If implementation uses an existing test file instead of one of the proposed new test filenames, adjust only the `gofmt` file list and record the reason in the Decision Log; keep the named behavioral coverage.

Apply the migration only after reviewing the generated diff and targeting the development project:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    supabase login
    supabase link
    supabase db push

The repository's `supabase/README.md` says to link the São Paulo project. Expected evidence is that `20260721120000_rookguard_quest_foundation.sql` applies successfully. If the CLI is unavailable, run that migration once in the development project's SQL Editor and record that alternative in this plan. Do not repeatedly paste a migration that has already committed; test repeatability through the idempotent RPC instead.

For the trusted RPC smoke test, use a secure server/admin terminal and a disposable character ID. Never run this in browser DevTools and never copy the service-role key into client configuration. Set task-specific shell variables, call the same request twice, compare the returned `accepted_at`, then unset the secret:

    export NAHUIN_TEST_SUPABASE_URL=<development-url>
    export NAHUIN_TEST_SERVICE_ROLE_KEY=<development-service-role-key>
    export NAHUIN_TEST_CHARACTER_ID=<disposable-character-uuid>
    curl -sS "$NAHUIN_TEST_SUPABASE_URL/rest/v1/rpc/accept_character_quest" -H "apikey: $NAHUIN_TEST_SERVICE_ROLE_KEY" -H "Authorization: Bearer $NAHUIN_TEST_SERVICE_ROLE_KEY" -H "Content-Type: application/json" --data "{\"p_character_id\":\"$NAHUIN_TEST_CHARACTER_ID\",\"p_quest_id\":\"rookguard_first_steps_beyond_stone\"}"
    curl -sS "$NAHUIN_TEST_SUPABASE_URL/rest/v1/rpc/accept_character_quest" -H "apikey: $NAHUIN_TEST_SERVICE_ROLE_KEY" -H "Authorization: Bearer $NAHUIN_TEST_SERVICE_ROLE_KEY" -H "Content-Type: application/json" --data "{\"p_character_id\":\"$NAHUIN_TEST_CHARACTER_ID\",\"p_quest_id\":\"rookguard_first_steps_beyond_stone\"}"
    unset NAHUIN_TEST_SERVICE_ROLE_KEY

Both JSON responses must match except for immaterial object formatting and must contain the same acceptance timestamp and zeroed two-entry requirement list. In the development SQL Editor, verify one parent and two child rows. Repeat the RPC with the anon key plus an ordinary user JWT and expect HTTP 401/403. POST, PATCH, and DELETE attempts against both quest tables with the same browser credentials must also return 401/403 because the migration explicitly revoked those privileges; authenticated SELECT remains subject to the own-account policies.

Exercise the client milestones:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm exec tsc --noEmit
    pnpm run build

Both commands must exit zero. `pnpm run build` may retain the repository's existing Vite large-chunk warning; a new TypeScript error, missing asset, or build failure is not acceptable.

Run the final repository checks:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    diff -u server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    git diff --check
    git status --short

The `diff` and `git diff --check` commands should print nothing. Inspect `git status` and confirm every changed application file is named by this plan and no pre-existing user change was overwritten.

For manual play, provide ordinary Supabase URL/anon credentials to the client and server, and provide the service-role key only to the server process as documented by the implementation. In one terminal:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    SUPABASE_URL=<development-url> SUPABASE_ANON_KEY=<development-anon-key> SUPABASE_SERVICE_ROLE_KEY=<development-service-role-key> go run ./cmd/game-server

Expect logs containing `supabase character persistence enabled`, `supabase quest persistence enabled`, and `server listening on 0.0.0.0:8080`, with no secret value printed. In another terminal:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Open `http://localhost:5173`; Vite proxies `/ws`, `/dev`, and `/healthz` to port 8080. Use browser responsive mode for the mobile dimensions below.

## Validation and Acceptance

Automated acceptance is complete only when `go test ./...`, `pnpm exec tsc --noEmit`, `pnpm run build`, `cmp -s`, `diff -u`, and `git diff --check` all exit zero. The new Go tests must specifically prove map synchronization/geometry, registry content and 25 XP, nested state-copy isolation, persistence loading and immediate RPC mapping, active/history protocol partitioning, lack of quest data in other-player snapshots, authenticated bound-character acceptance, wrong-zone rejection, away-from-Crystal automatic acceptance, persistence-before-acknowledgement, idempotent duplicate handling, failure rollback, and unicast behavior.

On desktop at approximately `1280×800`, perform these observable scenarios:

1. Enter Stage 1 and confirm its existing Crystal still renders at `(9,5)`, its blocked footprint and tap radius still work, and the movement/targeting lesson path is unchanged.
2. Complete Stage 1 and enter Stage 2. Confirm the declared map still loads, but the visible floor is a centered square chamber dominated by dirt, with only the specified restrained grass/sand patches, a stone wall perimeter, and no water. Confirm the player spawns on walkable `(9,4)`, can step to `(9,5)`, cannot walk through the center `(9,6)`, and sees the Crystal centered there.
3. With a character that has no Quest 1 row, confirm the intro opens automatically after the Stage 2 snapshot and does not reopen on later snapshots. Confirm the content welcomes the adventurer, explains the controlled Stage 2 mechanics tutorial, introduces quests, names “First Steps Beyond Stone,” identifies Crys as this stage's guide who can teach the player more about the zone, and describes Crys then Crystal.
4. On the offer page, confirm the only visible action is `Accept quest`: there is no Back button, alternate response, Menu accept action, or optimistic page advance. Double-tap/click it and confirm only one request is effective. To exercise the failure path safely, run the server with URL/anon credentials but omit `SUPABASE_SERVICE_ROLE_KEY`; character loading should still work, acceptance should report unavailable persistence, and the offer should stay open with a readable retryable error.
5. Restart the server with the service-role key, accept, and confirm the Menu → Quests teaching page appears only after `quest_accepted`. Confirm this teaching page has no Back route to the offer, and that a delayed success after a timeout replaces any stale offer rather than leaving Accept visible. Record XP before and after; it must not change.
6. Open the visibly labeled top-right `Menu` button and choose `Quests`. Under Active Quests, confirm title, description, ordered `0/1` Crys then `0/1` Crystal objectives, and `Reward: 25 XP`. Confirm the description and first objective explain that Crys guides this new stage and can teach the player more about the zone. Under Quest History, confirm exactly `No completed quests yet.` No Accept or turn-in control should exist there.
7. Walk to `(9,5)` and click the Crystal. Confirm it says the current objective is to speak with Crys and learn more about the zone, and provides no quest offer. Click from farther than 1.75 tiles and confirm the existing “move closer” behavior. No objective count should change.
8. Save and leave, reconnect, sign out/in, and restart the Go server. Each time, confirm Quest 1 remains active and the automatic offer does not reopen. For the restart scenario, first save the Stage 2 zone as noted above so the unrelated zone-checkpoint limitation does not obscure quest durability.
9. Prepare an existing saved `rookguard_zone2` character with `is_first_login = false` and no Quest 1 row. Confirm it still receives the automatic intro. In browser DevTools, block the `mark_character_first_login_seen` RPC during a fresh transition and confirm the Stage 2 intro opens without waiting for that request; this proves first-login bookkeeping cannot gate quests.
10. Sign in with two characters in Stage 2. Confirm each still sees the other and normal movement/collision updates. Accept on character A and confirm character B receives no quest message and no journal field in A's player broadcasts. Confirm A cannot mutate B through an extra `characterId` field or the database RPC.

On mobile, test a touch-enabled `844×390` landscape viewport and `390×844` portrait viewport. The latter exercises `MobileGameMode`'s landscape fallback. Confirm the conversation fits and the Accept action is tappable; the four Menu tabs remain reachable; Active Quests and Quest History stack and scroll without clipping; objective/reward text remains legible; the top-right button visibly says and is announced as Menu; and Crystal tap/range behavior matches desktop.

For database authorization, use the disposable accounts/characters described in Milestone 5. Acceptance goes through the game server; browser credentials must be denied execution of the service-only RPC. Query afterward with authenticated REST/SQL sessions to verify RLS and with an administrative development session only to compare all row counts. Expected logical evidence is:

    character_quests rows for (character A, quest): 1
    character_quest_requirements rows for that quest: 2
    status: active
    accepted_at after second call: unchanged
    current_count values: 0, 0
    spoofed character B field over WebSocket: ignored; B unchanged
    authenticated direct RPC call: permission denied
    authenticated INSERT/UPDATE/DELETE: permission denied
    user B SELECT of user A rows: empty

## Idempotence and Recovery

The map edit is deterministic and recoverable: treat the server JSON as source, copy it to the client, and use byte comparison plus structural tests. Repeating the copy cannot drift. If a map test fails, inspect the exact coordinate/count assertion rather than changing dimensions or collision code.

The migration is additive. Once it has been recorded by Supabase, do not manually rerun the whole migration. The `accept_character_quest` RPC is safe to repeat: its parent/child inserts use primary keys and `ON CONFLICT DO NOTHING`, and it returns existing canonical state. It must never use an upsert that overwrites status, timestamps, or counts. Deleting a disposable character removes its quest rows through cascade.

Quest loading fails closed. If either quest table cannot be read, authenticated world entry fails instead of treating the journal as empty and reopening the offer. If the acceptance RPC fails, the handler leaves memory unchanged and the modal remains retryable. If the database commit succeeds but the WebSocket acknowledgement is lost, a reconnect loads the accepted row; a retry receives the same canonical quest. Request IDs prevent a stale failure from resolving a newer retry. A late success is terminal authoritative state: it updates the journal, resolves any same-quest retry, and replaces a stale offer with non-backtrackable teaching so Accept is never shown for an accepted quest.

Do not roll quest rows into `save_runtime_character_state`: a later explicit save must not delete or replace an immediately accepted quest. Do not use `is_first_login` as a recovery flag. Do not “fix” an acceptance test by backfilling all Stage 2 characters, because absence is intentionally how existing unaccepted characters receive the intro.

Before editing any file, inspect `git status --short`. Preserve unrelated modifications and make only file-scoped changes. If implementation stops between milestones, update `Progress` with completed and remaining work, add any new evidence to `Surprises & Discoveries`, and leave tests passing for the completed milestone. Never use a destructive Git reset to recover; reverse only the plan-owned hunk or restore from the reviewed diff.

## Artifacts and Notes

The exact Stage 2 visible chamber should read as follows from `y=12` at the top to `y=0` at the bottom. `s` is blocked stone, `D` is walkable dirt, `G` is walkable grass, `A` is walkable sand, and `.` is an omitted invisible/blocked cell. The center `s` on row 6 is the Crystal footprint; spawn is `(9,4)`.

    12 ...sssssssssssss...
    11 ...sDDDDDDDDDDDs...
    10 ...sDGDDDDDDDDDs...
     9 ...sDGGDDDDDAADs...
     8 ...sDDDDDDDDDADs...
     7 ...sDDDDDDDDDDDs...
     6 ...sDDDDDsDDDDDs...
     5 ...sDDDDDDDDDDDs...
     4 ...sDDDDDDDDDDDs...  spawn (9,4)
     3 ...sDADDDDDDDGDs...
     2 ...sDAADDDDDGGDs...
     1 ...sDDDDDDDDDDDs...
     0 ...sssssssssssss...

The research-time baseline was clean and healthy: `go test ./...` passed; `pnpm run build` passed with only the existing Vite large-chunk warning; and the two old Stage 2 files compared equal. Preserve that baseline while adding the behaviors in this plan.

The quest record intentionally starts as:

    questId: rookguard_first_steps_beyond_stone
    status: active
    acceptedAtUnix: <database now, in milliseconds>
    completedAtUnix: absent
    speak_with_crys: 0
    return_to_gateway_crystal: 0
    reward definition: 25 XP
    reward granted in this slice: no

## Interfaces and Dependencies

No new library, service, asset, tile type, frontend framework, or background process is needed. Use the repository's Go standard library, `github.com/coder/websocket`, browser WebSocket API, Pixi.js, Vite/TypeScript, existing Supabase REST conventions, and existing CSS. The one new operational input is `SUPABASE_SERVICE_ROLE_KEY`, held only by the Go server.

The stable server interfaces at completion are `content.GetQuestDefinition`, `character.QuestProgress`, `world.State.PlayerQuestProgress`, `world.State.UpsertPlayerQuestProgress`, `protocol.BuildQuestSummary`, `protocol.BuildQuestJournalSummary`, `persistence.SupabaseQuestStore.AcceptCharacterQuest`, and `transport.CharacterQuestAccepter` exactly as specified above. `server/cmd/game-server/main.go` injects `SupabaseCharacterStore` as the player-token loader/saver and the separately configured `SupabaseQuestStore` as the trusted quest accepter. This keeps transport dependent on a small capability rather than on Supabase directly.

`GameConnection` owns only serialization. `GameClient` owns automatic dialogue, Crystal routing, local journal synchronization, the single pending request, and the acknowledgement-to-conversation transition. `ConversationModal` owns generic choice navigation, pending/error rendering, and the no-Back option. `CharacterController` owns Menu lifetime and summary refresh but no quest mutations. `CharacterModal` owns journal presentation but no quest decisions. `GameScene` owns only the zone-to-Crystal visual location. Supabase owns durable rows and ownership enforcement; Go static content owns display text, objective order/targets/counts, and rewards.

The database function duplicates only the allowlisted quest and requirement IDs required to create safe rows. It must not duplicate title, description, player-facing objective text, required counts, giver metadata, or reward values. Browser roles cannot execute it; the protocol builder joins those immutable definitions to mutable counts at read time. That boundary is what keeps the system small while still making the game server authoritative.

Plan revision note (2026-07-21): Initial research-only ExecPlan created after reading the required files and baseline tests. It resolves the first playable Stage 2 chamber and Quest 1 architecture without implementing any application change.

Plan revision note (2026-07-21 05:52Z): Revised after read-only technical review to prevent direct browser RPC bypass, stale-response ambiguity, and post-acceptance navigation back to Accept; also corrected the Menu's top-right placement and made milestone/RLS verification executable. No application file was changed.

Plan revision note (2026-07-21 07:03Z): Renamed the future Stage 2 guide to Crys throughout display copy, stable identifiers, persistence examples, tests, and acceptance criteria. Clarified that he guides this new stage of the Crystal trials and can teach the player more about the zone. No application file was changed.

Plan revision note (2026-07-21 13:08Z): Implemented Milestones 1–4 and completed the local automated portion of Milestone 5. Updated progress and retrospective with passing command evidence and explicitly retained the development-database and authenticated desktop/mobile checks as unverified operational work.

Plan revision note (2026-07-21): Marked Milestone 5 and the ExecPlan complete after the user confirmed the development migration, full manual validation, and repeated automated checks all succeeded.

Plan revision note (2026-07-21): Updated after independent review. Added the missing authoritative quest test suites and corrected late-success conversation recovery, desktop Menu image sizing, and narrow-screen four-tab placement.
