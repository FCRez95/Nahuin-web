# Bound character summary requests

Maintain this ExecPlan in accordance with `.agent/PLANS.MD`.

## Purpose / Big Picture

Players can still load their current character summary. A burst of requests to the summary route can consume only a bounded amount of the Supabase capacity shared with game entry and session verification.

## Progress

- [x] (2026-12-09) Fetched `main` at `414e719`, created the fix branch, and traced the summary request through Supabase ownership verification.
- [x] (2026-12-09) Added bounded input checks, request budgets, and proxy-aware source selection.
- [x] (2026-12-09) Verified owner access, rate limits, concurrency, and timeout recovery. Ran the full server and client suites and built the Linux server.

## Surprises & Discoveries

`main` registers `/dev/player/character-summary` in `server/cmd/game-server/main.go`. The browser uses that path. The limits belong to the handler so they apply wherever the handler is mounted.

## Decision Log

On 2026-12-09, chose to validate a canonical character UUID and the shape and size of the signed-in user's bearer token before doing any remote work. Supabase still verifies the token and ownership before the server reads live state.

On 2026-12-09, chose a budget of four lookup starts per second per source with a burst of eight, and 20 per second for the process with a burst of 20. At most eight character-summary lookups may run together. Each lookup gets up to five seconds. A source entry expires after a minute of inactivity and the process tracks at most 4,096 addresses.

On 2026-12-09, chose direct peer addresses by default and an explicit list of trusted proxy IPs for forwarded addresses. A trusted proxy must overwrite the forwarded header with one client IP. This lets a proxy serve multiple players while direct clients are counted by their own source address.

## Outcomes & Retrospective

The handler now checks input and budgets before starting a Supabase lookup. The tests verified that owner access still works, malformed or over-budget requests skip the lookup, and canceled or timed-out requests free their lookup slots. When the game server is behind a reverse proxy, requests share its source budget until the trusted proxy setting and forwarded header are configured.

## Context and Orientation

`server/internal/transport/http.go` owns `CharacterSummaryHandler`. It calls the `CharacterAuthorizer` interface before taking a copy of the live character. `server/internal/persistence/supabase_characters.go` implements the authorizer with an authenticated Supabase query. A bearer token is the signed Supabase access token sent by `client/src/game-new/character/characterSummaryApi.ts` in the `Authorization` header.

## Plan of Work

Add helper code in `server/internal/transport/character_summary_limits.go` for bounded input parsing, source selection, and the shared lookup budgets. A token bucket permits an immediate burst and earns back availability at a fixed rate. The process and source buckets spend a token only once a request has an available concurrency slot and both budgets allow it. Store the limiter on `Server`. Enable optional exact proxy IPs at startup in `server/cmd/game-server/main.go` and document the setting in `docs/development.md`.

Update the handler to reject invalid input locally, return `429` when a rate budget is exhausted, and return `503` when the concurrency slots are occupied. Send `Retry-After` for both budget responses. Keep ownership verification in Supabase. Take the concurrency slot just before the lookup and release it regardless of the result. Verify the behavior with synthetic HTTP requests and a fake character authorizer in transport tests.

## Concrete Steps

From `server`, run the Go test suite and a Linux build. From `client`, run `pnpm test --reporter=dot`.

    go test ./...
    go test -race ./internal/transport -run 'TestCharacterSummary'
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/nahuin-game-server ./cmd/game-server

## Validation and Acceptance

An owner with a valid request receives the existing JSON response. Invalid identifiers and malformed or oversized headers are rejected without an authorization call. Repeated valid requests reach their source budget and a spread of sources still reaches the process budget. With eight blocked mock lookups, the next otherwise eligible request receives `503` promptly. A completed, canceled, or timed-out lookup makes its slot available again. Only an explicitly trusted proxy can provide the source address, and the source table remains bounded.

## Idempotence and Recovery

There are no schema changes. The tests run with fake upstream authorization. A restart clears the in-memory budgets. The proxy setting is optional and only applies to the character summary handler.

## Artifacts and Notes

On 2026-12-09, the focused race-enabled transport tests and the full Go suite passed under Go 1.26.11. The Linux amd64 server built successfully, and 179 client tests passed.

## Interfaces and Dependencies

Use Go's standard library for HTTP handling, address parsing, and synchronization. Reuse the existing `CharacterAuthorizer` interface and the character summary response shape.

2026-12-09. Created the plan after checking the route, ownership lookup, and startup configuration.

2026-12-09. Recorded the verified behavior and the proxy configuration needed for separate client budgets.
