# Game server

The Go server treats `data/world/nahuin-world.json` as its startup-only
authority for all gameplay maps and the complete content registry. Startup
strictly validates the schema-v2 artifact, recomputes its checksum and
revision, builds immutable registries, checks transitional NPC compatibility,
constructs all bundle-authored monster lairs, and only then opens the HTTP
listener.

The source bundle remains private. `GET /world-bundle` exposes only the
checksummed map projection used by the browser. NPC definitions, items,
monsters, loot tables, quests, dialogues, and merchants never leave through
that endpoint.

NPCs have separate runtime placement and reusable content identities. State,
spatial lookup, snapshots, and commands use `placementId`; names, visuals,
collision radii, dialogues, quests, actions, and merchants resolve through
`npcId`. The transitional placement list uses the bundle's placement IDs but
retains the current coordinates until Stage 5. The private `monsterLairs`
section is active: the
installed artifact creates seven lairs, 30 locations, 52 populations, and 151
stable monster slots. Runtime IDs are
`lairId/locationId/populationId/spawnPointId`; each population uses its
authored respawn delay. Lairs and monsters remain process-local and are
reconstructed on restart.

To publish content:

1. Save all authoring content in World Builder.
2. Export the complete World Bundle.
3. Replace `data/world/nahuin-world.json`.
4. Restart the server.

Run server tests from this directory with `go test ./...`.
