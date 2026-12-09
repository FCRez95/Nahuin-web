# Enforce WebSocket session authorization

Maintain this ExecPlan in accordance with `.agent/PLANS.MD`.

## Purpose / Big Picture

An open game connection needs a current Supabase sign-in. Players who receive a refreshed access token can continue on the same connection. When authorization expires or Supabase revokes the sign-in, the server ends the game connection and saves progress already accepted by the world. A new connection can enter through the usual character selection flow.

## Progress

- [x] (2026-12-09) Fetched `main` at `418ddb1`, created the fix branch, and traced entry, routing, persistence, and browser sign-in events.
- [x] (2026-12-09) Added the Supabase authorization function and Go client for it.
- [x] (2026-12-09) Implemented authorization deadlines, refresh, and recheck in Go.
- [x] (2026-12-09) Connected refreshed tokens and sign-out events to the browser socket.
- [x] (2026-12-09) Applied every migration in a disposable Supabase database and passed all 152 database assertions.
- [x] (2026-12-09) Passed the full Go suite, the Linux build, all 179 client tests, and the client build.
- [x] (2026-12-09) Passed the focused session, persistence, and Supabase adapter tests under the Go race detector.
- [x] (2026-12-09) Passed the complete transport and persistence suites under the Go race detector.

## Surprises & Discoveries

The server already has a disconnect path in `server/internal/transport/websocket.go` that checks persistence ownership and detaches the last live snapshot. The game authorization state can expire separately from that ownership and use the existing cleanup.

The first Go suite run found a save-and-leave test that observed a persistent world through the legacy string entry. Its observer now enters through the authenticated path used by persistent players. The client suite and build passed before the new regression tests were added.

## Decision Log

On 2026-12-09, chose a read-only database function called with the user access token. Supabase verifies the token before running the function. The function checks the signed expiry, the owning account, and the `auth.sessions` row for the signed session ID. This supports existing Supabase signing configurations and keeps the service-role key out of the authorization path.

On 2026-12-09, chose one-minute session rechecks and a five-second bound on each Supabase call. The server checks an in-memory deadline while dispatching gameplay. This keeps ordinary messages independent of Supabase latency and gives revocation a bounded delay.

On 2026-12-09, assigned WebSocket close code `4001` to an ended authorization. The existing sole writer discards queued frames and sends the close. The browser uses the same terminal view for this code and local sign-out.

## Outcomes & Retrospective

Persistent gameplay now uses a verified, expiring sign-in. The browser rotates access tokens without reconnecting. Session expiry closes an idle connection and preserves accepted character changes. Database and client checks, the full Go suite, and the transport and persistence race suites passed. The temporary Supabase project was stopped after testing.

## Context and Orientation

`client/src/router/createAppRouter.ts` starts the game page after reading the browser's Supabase session. `client/src/game-new/network/GameConnection.ts` owns the WebSocket and sends the access token in its `enter_world` message. `server/internal/transport/websocket_handlers.go` loads the owned character, and `server/internal/transport/websocket.go` dispatches messages on the same open connection. `server/internal/persistence/supabase_characters.go` reads character data using the user's token. Its separate runtime saver persists trusted world data with the server's service role. Character and session identity are UUIDs, or unique database identifiers. `auth.sessions` is the Supabase table that records sign-ins and loses a row when the associated session is signed out.

## Plan of Work

First add `public.authorize_game_session` in `supabase/migrations/20261209000000_websocket_session_authorization.sql`. It returns the account ID, session ID, and token expiry only for the caller's current session and owned character. Grant execution to authenticated callers and scope the function to signed claims. Add `AuthorizeGameSession` to the Go character store using its existing authenticated HTTP path. Add a SQL test for grants, ownership, expiry, and revocation.

Then wire that check in `server/cmd/game-server/main.go` and create a connection-owned authorization in `server/internal/transport/websocket_session.go`. Gate persistent entry and each subsequent message against the deadline. Allow a `refresh_session` frame with the replacement access token from the same account and session. Recheck in the background and end the connection on expiry or verification failure. Keep the persistence ticket until disconnect cleanup runs. The local in-memory fixture can still enter using its legacy string payload when persistence is disabled.

Finally subscribe to Supabase auth changes for the game connection's lifetime in `client/src/router/createAppRouter.ts` and pass those events through the game page and client. Send valid refreshed access tokens on the same socket. End and clean up the connection on local sign-out. Cover the change with existing test harnesses on both sides.

## Concrete Steps

From the repository root, create the new migration and update the Go and TypeScript paths listed above. Run the Go suite and the game server build from `server`.

    go test ./...
    go test -race ./internal/transport ./internal/persistence
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/nahuin-game-server ./cmd/game-server

From `client`, run both `pnpm test` and `pnpm run build`. For database verification, copy `supabase/config.toml`, the migrations, and the SQL tests into a disposable Supabase project with a unique project ID and an unused database port. From that project run `supabase db start`, then `supabase test db --local`. Use `supabase stop --no-backup` to remove the disposable database after verification.

## Validation and Acceptance

The tests should show that valid entry can receive gameplay, a same-session replacement keeps the connection open beyond the first token's expiry, and a different or revoked session ends the connection. An idle expired connection should close on its own. Disconnect cleanup should preserve progress already accepted by the server. Browser tests should exercise token rotation, sign-out, and subscription disposal. The database should return no grant for missing or expired claims, a different owner, or a revoked session.

## Idempotence and Recovery

The database migration adds a read-only function. Apply it before rolling out the new server and client. The previous application can still use the existing database interfaces after the migration. Missing Supabase authorization results cause authenticated entry to fail closed. The test commands can be rerun without a live project or credentials for a hosted database.

## Artifacts and Notes

The disposable Supabase project ran six test files with 152 assertions. The client ran 179 tests across 39 files. The `linux/amd64` game server built with `go1.26.11`. A loopback WebSocket test observed the authorization close code after token renewal and verified that the persistence coordinator saved accepted progress.

The complete race checks passed. The transport suite took 326 seconds and the persistence suite took just over two seconds.

## Interfaces and Dependencies

Use Supabase's signed JWT claims through `auth.jwt()` and its `auth.sessions` records. A JWT is a signed access token whose expiry and session ID the database can read after Supabase verifies the signature. Go uses its existing Supabase HTTP client and WebSocket library. The browser uses its existing Supabase client and the `onAuthStateChange` subscription.

2026-12-09. Created the plan after tracing the current clients and disconnect path.

2026-12-09. Recorded the implementation and the authenticated observer change discovered during verification.

2026-12-09. Recorded the database, client, and server build results from the isolated checks.

2026-12-09. Recorded race coverage for the authorization changes and persistence regression.

2026-12-09. Recorded the complete transport and persistence race suite results.
