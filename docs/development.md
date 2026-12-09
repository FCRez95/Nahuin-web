# Development

This guide covers the current local development workflow for the Nahuin prototype.

## Prerequisites

- Go 1.26.11 or newer
- Node.js
- pnpm
- A Supabase project if you want the normal auth and character persistence flow

The repo contains three independently runnable parts:

- `server/` - Go game server
- `client/` - Vite/Pixi browser client
- `world-builder/` - Vite/Pixi repository-backed map authoring tool

## Environment Variables

### Server

The server reads:

```sh
ADDR=0.0.0.0:8080
SUPABASE_URL=...
SUPABASE_ANON_KEY=...
SUPABASE_SERVICE_ROLE_KEY=...
NAHUIN_VALIDATE_PLAYER_SPEED=true
NAHUIN_WORLD_BUNDLE_PATH=data/world/nahuin-world.json
```

Notes:

- `ADDR` defaults to `0.0.0.0:8080`.
- URL, anonymous key, and service-role key must be configured together for authenticated persistent gameplay. No credentials selects development-only mode; a partial set fails startup.
- `SUPABASE_SERVICE_ROLE_KEY` is server-only; never put it in `client/.env.local` or a `VITE_` variable.
- `NAHUIN_VALIDATE_PLAYER_SPEED` defaults to true.
- `NAHUIN_WORLD_BUNDLE_PATH` overrides the startup-only World Bundle path. It
  defaults to `data/world/nahuin-world.json`, relative to the server working
  directory.
- The server also accepts `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` as fallback names for local convenience.
- The character-summary route allows four Supabase lookups per second per source address with a burst of eight. The server allows 20 per second overall with a burst of 20 and at most eight simultaneous lookups, each with a five-second deadline. A rate limit returns `429` and full lookup slots return `503`. Both include `Retry-After: 1`.
- The route uses the connection's source IP by default. Clients behind the same reverse proxy share its budget. To give each client a separate budget, set `NAHUIN_SUMMARY_TRUSTED_PROXIES` to the exact IP addresses of proxies that overwrite `X-Forwarded-For` with a single client IP. For a proxy on the same host, the list could be `127.0.0.1,::1`.
- Persistence defaults are a 30-second autosave interval, four concurrent saves, a five-second attempt timeout, four total attempts, a 25-second save-and-leave deadline, and 4096 tracked players. Override them with the `NAHUIN_PERSISTENCE_*` variables defined in `server/internal/persistence/runtime_config.go`.
- WebSocket delivery defaults to 256 logical obligations and 2 MiB per connection, a 1 MiB maximum frame, a two-second protected maximum age, and a two-second write timeout. The semantic defaults are 16 ordered-reserve entries, ordered-reserve bytes equal to the final maximum frame size, 64 ephemeral entries/256 KiB, a 750 ms presentation TTL, at most 64 monster candidates per aggregate, scheduler weights 2:2:1, and process-wide limits of 8,192 logical entries/64 MiB.
- Existing delivery overrides are `NAHUIN_WS_OUTBOX_MAX_ENTRIES`, `NAHUIN_WS_OUTBOX_MAX_BYTES`, `NAHUIN_WS_MAX_FRAME_BYTES`, `NAHUIN_WS_OUTBOX_MAX_AGE`, and `NAHUIN_WS_WRITE_TIMEOUT`. Semantic overrides are `NAHUIN_WS_ORDERED_RESERVE_ENTRIES`, `NAHUIN_WS_ORDERED_RESERVE_BYTES`, `NAHUIN_WS_EPHEMERAL_MAX_ENTRIES`, `NAHUIN_WS_EPHEMERAL_MAX_BYTES`, `NAHUIN_WS_EPHEMERAL_TTL`, `NAHUIN_WS_STATE_BATCH_MAX_ENTRIES`, `NAHUIN_WS_ORDERED_WEIGHT`, `NAHUIN_WS_STATE_WEIGHT`, `NAHUIN_WS_EPHEMERAL_WEIGHT`, `NAHUIN_WS_GLOBAL_MAX_ENTRIES`, and `NAHUIN_WS_GLOBAL_MAX_BYTES`.
- Startup rejects inconsistent values: reserve must be smaller than the client total, ephemeral limits must fit nonordered capacity, TTL cannot exceed protected maximum age, monster batch count cannot exceed total entries, scheduler weights must be positive with a checked sum no greater than 64, and global limits must cover at least one complete client allowance. If ordered-reserve bytes are unset, they follow the final configured maximum frame size.

### Client

Create `client/.env.local` when using Supabase:

```sh
VITE_SUPABASE_URL=...
VITE_SUPABASE_ANON_KEY=...
```

The Vite proxy target can be overridden:

```sh
NAHUIN_SERVER_URL=http://localhost:8080
```

By default, the client proxies `/ws`, `/world-bundle`, `/dev`, and `/healthz`
to `http://localhost:8080`.

## Install Dependencies

Client dependencies:

```sh
cd client
pnpm install
```

Go dependencies are resolved by Go commands:

```sh
cd server
go test ./...
```

## Run Locally

Start the server from the `server` directory. This matters because the default
active World Bundle path is relative:

```sh
cd server
go run ./cmd/game-server
```

In another terminal, start the client:

```sh
cd client
pnpm run dev
```

Open:

```text
http://localhost:5173
```

The server validates the complete schema-v2
`data/world/nahuin-world.json` before it creates its HTTP listener. It keeps
that source artifact private and generates a checksummed map projection for the
browser. The browser validates the projection once before opening its WebSocket
and includes its authoritative `worldRevision` in normal `enter_world`. A
missing, corrupt, or incompatible source bundle prevents server startup; a
browser/server revision mismatch returns the player to character selection
without automatic reconnect.

The validated bundle is authoritative for gameplay maps, the full content
registry, and monster-lair topology. Items, monsters, loot tables, quests, NPC
definitions, dialogues, merchants, lair anchors, populations, spawn points,
and respawn delays all come from the installed artifact. Authored NPC
placements remain inactive. The engine installs transitional placement
definitions whose IDs match the bundle, but still supplies their current
coordinates. Startup validates both those active positions and the dormant
authored positions against the lairs.

## Publish World Builder world changes

Editable maps, registry definitions, NPC placements, and monster lairs live
under `world-builder/src/`. Runtime publication is intentionally manual and
startup-only:

1. Run the World Builder and choose **Save all changes**.
2. Choose **Export complete World Bundle**.
3. Replace `server/data/world/nahuin-world.json` with the exported file.
4. Restart the game server.

The short workflow is: **Save authoring content → Export complete bundle →
replace active server bundle → restart server**. Do not recreate client or
server per-zone map files; they are no longer runtime inputs. **Export legacy
map bundle** is only for older game builds that still consume schema v1.

## Supabase Setup

Database changes live in `supabase/migrations`.

With the Supabase CLI:

```sh
supabase login
supabase link
supabase db push
```

Without the CLI, apply the SQL files through the Supabase dashboard SQL editor.

The Crys/Quest 1 migration at `supabase/migrations/20260722010000_crys_quest_progression_and_completion.sql` is a development cutover and intentionally does not support mixed old/new application and database versions. It aborts unless both quest progression tables are empty. Apply it with this maintenance sequence:

1. Stop the game server.
2. Optionally retain a development backup.
3. Delete/reset disposable development data until `character_quests` and `character_quest_requirements` are both empty.
4. Review and apply the migration manually.
5. Deploy or start the matching server and client revisions together.
6. Smoke test acceptance, Crys progression, Crystal return/turn-in, the 25 XP reward, retry, and save-and-leave.

The later `supabase/migrations/20260722130000_save_and_leave_quest_journal.sql` migration folds the complete quest journal and Running remainder into `save_runtime_character_state`. Browser access tokens and RLS remain responsible for loading and authorizing a character. The full save RPC is a service-role-only write made by the Go server after an authenticated character binding; historical quest mutation RPCs are no longer used and have service-role execution revoked. Never expose the service-role key to the browser or call server persistence RPCs from client code.

The merchant migration at `supabase/migrations/20260725020000_rookguard_merchant_coins.sql` adds a non-negative zero-default `characters.coins` balance. The Persistence Gate migration at `supabase/migrations/20260727230000_message_delivery_persistence_gate.sql` then adds revision, lineage, and digest fencing and replaces the public save RPC with its versioned result-bearing signature. The Dual Wielding migration at `supabase/migrations/20260730001000_dual_wielding_skill.sql` extends the durable skill constraint and guarded inner JSON allowlist without granting access to that revoked inner function. Coins, skills, and inventory change in live memory and become durable through periodic autosave or a final lifecycle snapshot. The versioned RPC remains the service-role-only save entry point.

Apply `supabase/migrations/20261209000000_websocket_session_authorization.sql` before rolling out the updated game server and client. Persistent WebSockets authorize an owned character against the user's Supabase sign-in. The browser sends refreshed access tokens over the existing WebSocket, and the server checks the sign-in record every minute with a five-second lookup deadline. Expiry or revocation closes the socket and uses the normal disconnect save path. Development-only string entry remains available when persistence is disabled.

Inspect fixed-cardinality runtime persistence health at `GET /debug/persistence-metrics`. The endpoint reports dirty/pending/active counts, dirty age, attempts, retries, conflicts, terminal reservations, leave timeouts, and shutdown remainder without character IDs, lineages, digests, or snapshot contents.

The current application flow expects Supabase configuration for login, signup, character creation, character selection, and entering the game from the UI. The server still has `/dev/player` support for development state creation, but the current browser router does not expose a polished no-auth demo route.

## Terminal Session And Re-entry Smoke Test

Each visit to the game route creates a disposable `GameClient`, `GameConnection`, browser WebSocket, server client, outbox/writer, route, and persistence ticket. There is no automatic reconnect and a server WebSocket accepts only one entry attempt.

1. Select a character, enter the world, and confirm the initial scene includes any pre-existing nonempty loot in the zone.
2. Terminate the server or abruptly close the game socket. Confirm the old scene/input/UI are destroyed before a blocking terminal dialog appears.
3. Confirm the dialog has one action, returns to character selection, and does not issue save-and-leave.
4. Start the server if needed and select the character again. Confirm a new socket is created and a complete snapshot rebuilds the local player, visible players, monsters, NPCs, quests, and loot.
5. To exercise Gate P’s saving interval deterministically, run `TestPersistencePendingReentryUsesFreshDisposableSessions`. It blocks the disconnect-owned store call, proves a second connection receives exactly `persistence_pending` and closes without loading, then releases the store and proves a third fresh connection loads the saved mutation and current loot.

Expected route cleanup or navigation remains silent. Unexpected socket close/error, malformed server JSON, and ordered-application failure are terminal. On the server, a terminal response is admitted before the reader stops; the sole writer drains independently and cleanup aborts only if its bounded grace period expires.

## Running Instructor, Healer, And Shop Keeper Walkthrough

Stage 2 is the bundle-authored `180×120` online map. Its southwest chamber
starts the player at `(6,4)` with the Gateway Crystal at `(6,6)`. Current
transitional NPC positions remain active, including Crys `(30,31)`, the Dual
Wielding Instructor `(31,31)`, the instructor's Brother `(15,47)`, the Healer
`(28,41)`, and the Shop Keeper `(35,41)`. The bundle installs seven authored
lairs containing 30 locations, 52 populations, and 151 monsters: 36 slimes, 59
wolves, 21 rats, 10 orcs, and 25 trolls. A dead monster disappears on the next
150 ms game-loop reconciliation and returns at full health to its exact
authored spawn point after that population's delay.

1. Complete Stage 1 and enter Stage 2. The first movement packet is speed-validated from the server entry timestamp; rejected movement adds no quest distance or Running progress.
2. Use the three-tile opening in the chamber's north wall, follow the two-tile road northeast to the village's northwest hut, and speak with the Essencial Skills Instructor at `(25,34)`. Inspect Running and use the explicit `Accept lesson` action. Running remains unlearned while the journal starts at Travel `0/200`, Return `0/1`.
3. Follow valid paths for 200 accepted world units. Open the Character Menu at checkpoints to fetch the latest live summary. Ordinary movement sends no dedicated quest-progress message and does not trigger a summary request.
4. Travel completes before Return. Interact with the instructor to reach Return `1/1`, then complete the lesson. Completion awards 25 character XP and learns Running at level 1 with `0/50` skill XP. Repeating the command does not duplicate the reward or learning.
5. After learning, each 100 accepted units awards 5 Running XP and retains excess distance. At 99 units Running is still `0/50`; crossing 100 produces `5/50` without a dedicated non-leveling progress message. An actual level crossing emits `skill_level_up` with `skillId: "running"` and the authoritative level.
6. Use save-and-leave to make the complete state durable, then enter again from character selection and confirm Quest History, character XP, Running, partial quest distance, and Running remainder survive. Automated tests establish the exact saved-remainder continuation `25 + 74 = 99`, then `+1` awards 5 XP and resets the remainder to zero.
7. On desktop and a narrow viewport, walk both eight-column instructor gaps, the northern two-column gap, both south-facing northern doors, the Shop Keeper's northeast hut, and the isolated northwest hut around the instructor's brother. Confirm predicted and authoritative collision agree at every wall and that the old `x=40`/`y=40` boundaries are open interior terrain where no hut wall replaces them.
8. Take positive monster damage while remaining alive, enter the Healer's northwest hut, stand within one tile of `(28,41)`, and speak with `Healer`. The offer reads `I am the village Healer. I can restore your health. Would you like to be healed?`
9. Choose `No, thanks` once. The browser closes the conversation locally, sends no action command, and current HP does not change.
10. Reopen the dialogue and choose `Yes, please!`. The browser sends only request ID, runtime placement ID, and `heal`; the server resolves the reusable Healer definition through that placement, restores authoritative HP to its calculated maximum, sends the placement-correlated result and complete self state directly, and publishes a state-free healing cue whose `sourceId` is the placement ID plus complete public player state to the zone. The confirmation reads `There, you are fully healed.` and has Continue but no Back.
11. Press Continue to close locally, then repeat healing at full HP. The repeated action succeeds harmlessly with zero applied healing and displays no `+0`. Healing remains available during combat and does not change mana or active effects. Dead-player rejection is covered by automated transport tests rather than a destructive manual scenario.
12. Take damage, heal again, use save-and-leave, enter again from character selection, and confirm the healed current HP persists through the complete runtime snapshot. Repeat with an abrupt WebSocket close and confirm the disconnect-owned final snapshot persists after a later manual entry.
13. Open Menu → Equipment and confirm the `Inventory` heading has a separate balance beginning at `Coins: 0`.
14. Enter the northeast hut through `(35,39)`, stand at the one-tile approach `(35,40)`, and speak with `Shop Keeper` at `(35,41)`. Confirm the blocking Shop shows all ten current items, one-coin buy/sell prices, and the authoritative zero balance.
15. Attempt to buy an item with zero coins. Confirm no coin or inventory mutation and a clear insufficient-coins result.
16. Kill and loot a slime or wolf, return to the Shop Keeper, select the inventory stack on the Sell tab, and sell quantity one. Confirm the stack decrements or disappears and the balance becomes one.
17. Switch to Buy and buy a different catalog item. Confirm the balance returns to zero and the authoritative inventory contains the purchase. The browser request must never author a player ID or price.
18. Close the Shop and reopen Menu → Equipment. Confirm its inventory and coin balance match the Shop. On desktop and a narrow rotated viewport, confirm the Shop remains scrollable, focusable, and blocks scene interaction without clipping.
19. Use save-and-leave, enter again from character selection, then reopen both Menu and the Shop Keeper. Confirm coins and inventory match the last confirmed save. A thousand-coin separator is covered by the formatter test if ordinary play does not reach `Coins: 1,000`.

Autosave checkpoints a continuously dirty player about every configured interval. Explicit save-and-leave waits for its required revision; abrupt disconnect submits the atomically removed final snapshot; graceful shutdown drains transferred snapshots. A hard process or host crash can still lose changes since the last successful checkpoint. Version, lineage, expected-base, and digest checks make overlapping retries explicit covered results or conflicts instead of allowing a late request to overwrite newer data.

Runtime lairs are independent of character persistence. Server restart
reconstructs all 151 Stage 2 monsters and resets their authored timers.
Entering again with a fresh session and transitioning zones do not add
monsters or reset those timers. Every runtime ID is the stable authored
`lair/location/population/spawn` identity, so death and respawn reuse it even
if child arrays are reordered. Due respawns are unconditional even when the
spawn is occupied. Legacy `zone_1` and `/dev/player` currently have no
monsters.

ExecPlan 14 completed authoritative entity revisions. The server assigns one process-lifetime safe-integer revision under the world lock to each normalized mutation group and projects it through self/public-player, monster, loot, snapshot, and explicit-removal authority. The browser keeps per-kind/per-ID revision maps, retains tombstones, accepts a newer same-ID respawn, and replaces all maps after a complete validated snapshot applies. Missing, zero, negative, fractional, or unsafe revisions fail the application gate and destroy the disposable client before the terminal modal.

Route generation and Gate P persistence revisions remain separate from entity revision. Position correction remains an ordered position-only repair outside the ledger, and presentation/private controllers still cannot mutate normalized authority.

ExecPlan 15 completed the connection-local semantic outbox. Strict type/wire/intent preparation classifies protected FIFO work, keyed latest state, private character refresh, and TTL presentation. Ordinary monster entries coalesce independently and reaggregate into the unchanged wire array; revision-based lifecycle and route-generation snapshot barriers prevent causal crossings. Active and writer-invisible bootstrap stores share one client budget, and old-route purge excludes private refresh and ordered work. Reservations remain charged while detached or blocked in socket I/O and also count toward the global logical ceiling. Global pressure reclaims presentation from the oldest obligated connection before terminally canceling it.

ExecPlan 16 completed two-layer world-cell spatial interest. The authoritative world and transport viewer index share six-tile grid geometry but retain separate locks and lifecycle ownership. Online snapshots and state use a virtual 956-by-440 camera center with 13-tile entry and 15-tile exit hysteresis; typed presentation anchors use 16 tiles. `entity_visibility_exit` is a nonauthoritative local removal that purges pending state and forgets one browser ledger entry, while actual removals remain revisioned tombstones. A pre-outbox per-route/entity ticket sequence keeps visibility lifecycle ordered and reservation-accounted. Offline-zone behavior and every exact simulation/action radius remain unchanged. Later stages still own resumable sessions, replay, session epochs, inbound admission, command idempotency, distributed character ownership, and durable recovery tooling for a losing persistence branch.

The 64 MiB default is a logical per-recipient obligation ceiling, not an exact heap promise. Each concurrent in-flight monster aggregate may temporarily add at most one `NAHUIN_WS_MAX_FRAME_BYTES` allocation plus bounded candidate/reservation metadata; the number of such aggregates cannot exceed the global entry limit. Socket-write success also is not browser application acknowledgement, and the server keeps no replay log.

## Dual Wielding Development Walkthrough

Dual Wielding is acquired through normal Stage 2 gameplay. Training Sword is the only current weapon that explicitly supports both hands; every other current weapon remains main-hand-only.

1. Use a fresh or disposable character without Dual Wielding and without a Dual Coin. Talk to the Dual Wielding Instructor immediately east of Crys at `(31,31)`. Confirm the conversation contains only `I have nothing to say to you.`, the hidden lesson is absent from Quests, and trying to equip Training Sword off hand still says to learn Dual Wielding.
2. Enter the isolated northwest hut through `(2,45)` and talk to the Dual Wielding Instructor's Brother at `(2,47)`. Accept Brother's Errand, talk to Crys, return to the brother, and complete the quest. Confirm the character receives 25 XP and one ingredient named `Dual Coin` with description exactly `Mysterious coin`.
3. Return to the Dual Wielding Instructor. Confirm the hidden `Dual Wielding Initiation` offer is now visible. Close it once and verify the coin remains, then reopen and accept. Acceptance consumes exactly one coin and creates the active lesson.
4. Talk to the Melee Weapons Instructor, return to the Dual Wielding Instructor, and complete the lesson. Confirm another 25 character XP is awarded and Dual Wielding is learned at level 1 with zero current skill XP. Repeating acceptance or completion does not duplicate XP, coins, progress, or learning.
5. Equip Training Sword off hand. Confirm a shield is displaced through normal inventory handling and the Character overview shows main/off attack, speed, range, and `Per-hand Damage: 30.5%`.
6. Use Training Axe main hand and Training Sword off hand against a healthy monster. When both are due, confirm `attack_result` presents `main_hand` before `off_hand`; later ticks may contain only the hand whose independent interval is ready. Each damaging hand grants 5 Dual Wielding XP, and each already-learned native weapon skill grants 3 XP for its own hand. Dodge, block, and post-penalty zero damage grant none.
7. Equip two Training Swords from a quantity-two stack and confirm both slots retain `training_sword` independently and both use Sword Fighting when learned. Then leave main hand empty with Training Sword off hand; confirm main attacks unarmed while the off-hand sword remains independent.
8. Apply the existing Fire attack-speed buff and confirm both displayed intervals decrease. Use a low-HP monster separately to confirm a main-hand kill produces no off-hand result, duplicate character XP, kill fact, or loot.
9. Save and leave, then re-enter. Confirm both quests remain completed, Dual Wielding and legal off-hand equipment persist, and the consumed coin does not return.

### Emergency/Test Fixture

For an isolated combat test that deliberately skips acquisition, stop or sign out the disposable character first so a live runtime snapshot cannot overwrite the edit. Then use the local Supabase SQL editor or local `psql`:

```sql
insert into public.character_skills (
  character_id,
  skill_id,
  level,
  current_experience
)
values (
  '<development-character-uuid>',
  'dual_wielding',
  1,
  0
)
on conflict (character_id, skill_id) do update
set
  level = excluded.level,
  current_experience = excluded.current_experience;
```

Re-enter so the runtime snapshot loads the skill. This grant is development-only and bypasses both quests and the coin gate; it is not the normal acquisition path. Two-handed weapons and distinct hand animations remain deferred.

## Useful Endpoints

Server:

- `GET /healthz` - returns `{"status":"ok"}`.
- `GET /world-bundle` - publicly returns a checksummed map projection generated
  from the startup-validated complete artifact, with `Cache-Control: no-store`
  and the authoritative full-world revision as its ETag.
- `GET /dev/player` - creates/adds a development player in memory and returns its summary.
- `GET /dev/player/character-summary?playerId=...` - returns the in-memory runtime character summary only when `Authorization: Bearer <current Supabase access token>` owns `playerId`. Authorization happens before the live-player lookup, so unauthorized responses do not reveal whether a player is online.
- `GET /debug/delivery-metrics` - returns fixed-cardinality aggregate socket, logical obligation, class, replacement, batching, expiry/reclaim, scheduling, global-pressure, world-cell, interest-transition, sequencer, presentation, and estimated avoided-fan-out counters. It contains no player, connection, entity, zone, map, key, route, payload, or close-reason value.
- `GET /debug/persistence-metrics` - returns fixed-cardinality persistence-coordinator counters.
- `GET /ws` - WebSocket endpoint.

## Verification

Run Go tests:

```sh
cd server
gofmt -l $(rg --files -g '*.go')
go vet ./...
go test ./...
go test -race ./...
```

Run client tests, type checking, and the production build:

```sh
cd client
pnpm test
pnpm exec tsc --noEmit
pnpm run build
```

The committed frontend tests cover one-shot connection termination, destroy-before-modal page ownership, exact persistence-pending presentation, fresh page reconstruction, bounded ordered application, per-entity revision convergence, tombstone/reappearance ordering, visibility-exit ledger forgetting, complete snapshot-map replacement before later frames, invalid-revision termination, complete loot replacement and selection reconciliation, camera rounding and stage/shell pointer coordinates, quest-operation correlation/timeouts, NPC-action correlation/timeouts/late authority/local and remote vitals, progression and Running-level merging, instructor information/navigation state, instructor and Healer visuals, requirement types, and current-token summary loading. The Go suite includes randomized grid-versus-brute-force queries and a deterministic queued-writer fixture with 100 viewers; that fixture reports 699 zone-wide versus 225 interest-routed recipient estimates and 142,729 versus 39,842 logical bytes for its fixed publications. These are regression-fixture reductions, not production capacity figures. Browser layout and authenticated Supabase end-to-end persistence still require manual smoke testing.

## Development Workflow Notes

- Keep gameplay authority on the server when adding mechanics that affect shared or durable state.
- Keep client-side movement responsive, but make server corrections explicit.
- Add or update shared TypeScript protocol types when message payloads change.
- Add Go tests for world-state rules, combat rules, persistence mapping, and transport edge cases.
- Apply Supabase migrations in order; they encode the durable shape expected by the Go persistence adapter and the client character screens.

## Troubleshooting

### Client Cannot Connect To WebSocket

- Confirm the Go server is running.
- Confirm Vite is proxying to the right `NAHUIN_SERVER_URL`.
- Check `/healthz` through the Vite dev server and directly on the Go server.

### Auth Page Says Supabase Env Is Missing

- Add `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` to `client/.env.local`.
- Restart the Vite dev server after changing env files.

### Enter World Fails

- Confirm the server has Supabase env vars when using the authenticated flow.
- Confirm the selected character belongs to the signed-in Supabase user.
- Check server logs for `enter_world failed`.
- Make sure only one browser tab/session is using the same character.
- If the terminal dialog says the character is still saving, return to selection and retry manually after the disconnect-owned final snapshot completes. The failed socket is intentionally not reusable and the browser does not poll.

### Map Load Fails On Server Start

- Run `go run ./cmd/game-server` from inside `server/`.
- Confirm `data/world/nahuin-world.json` exists, or set
  `NAHUIN_WORLD_BUNDLE_PATH` to an exported bundle.
- Check the startup error for schema, checksum, revision, zone membership,
  canonical ordering, or placement incompatibility.

### Character Does Not Persist

- Use the in-game save-and-leave flow.
- Confirm `SUPABASE_URL`, `SUPABASE_ANON_KEY`, and the server-only `SUPABASE_SERVICE_ROLE_KEY` are configured in the server environment.
- Confirm the character entered through the authenticated object-form `enter_world` flow. The legacy string form is read-only and cannot invoke service-role writes.
- Check whether `save_and_leave_world_failed` is returned to the client.

### Character Summary Returns Unauthorized

- Confirm the request includes a current Supabase access token rather than the token captured when the game first opened.
- Confirm the token owns the requested `playerId`.
- Character and Magic panels obtain a fresh session token per summary request; the gameplay HUD does not use summary polling.

## Repo Areas

- `client/src/game-new/` - gameplay client, Pixi scene, controllers, UI, networking.
- `client/src/auth/` - Supabase auth page and client setup.
- `client/src/characters/` - character CRUD and selection.
- `server/internal/transport/` - HTTP, WebSocket, game loop, message handlers.
- `server/internal/world/` - runtime world state, movement validation, maps, zones, loot.
- `server/internal/worldbundle/` - strict private schema-v2 parsing, checksum
  validation, immutable content-registry construction, public map-projection
  generation, and indexed map construction.
- `server/data/world/nahuin-world.json` - the installed private runtime
  artifact.
- `server/internal/combat/` - attacks, spells in combat, status effects, magic progression rewards.
- `server/internal/magic/` - spell graph, validation, prepared spell building.
- `server/internal/persistence/` - Supabase character load/save adapter.
- `supabase/migrations/` - schema, RLS policies, RPCs.
