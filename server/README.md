# Game server

The Go server treats `data/world/nahuin-world.json` as its startup-only
authority for all gameplay maps and the complete content registry. Startup
strictly validates the schema-v2 artifact, recomputes its checksum and
revision, builds immutable registries, checks transitional NPC and lair
compatibility, and only then opens the HTTP listener.

The source bundle remains private. `GET /world-bundle` exposes only the
checksummed map projection used by the browser. NPC definitions, items,
monsters, loot tables, quests, dialogues, and merchants never leave through
that endpoint.

NPC positions and monster-lair locations/populations are still transitional
engine definitions. They resolve NPC and monster IDs through the installed
registry; authored `npcPlacements` and `monsterLairs` sections will become
active in later migration stages.

To publish content:

1. Save all authoring content in World Builder.
2. Export the complete World Bundle.
3. Replace `data/world/nahuin-world.json`.
4. Restart the server.

Run server tests from this directory with `go test ./...`.
