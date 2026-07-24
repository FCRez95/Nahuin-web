# Expand RookGuard Stage 2 with an instructor village

This ExecPlan is a living document. The sections `Progress`, `Surprises & Discoveries`, `Decision Log`, and `Outcomes & Retrospective` must be kept current as implementation proceeds. Maintain this document in accordance with `.agent/PLANS.MD` from the repository root.

This work follows the completed `.agent/03-instructor-npcs-skill-learning-quests.md` ExecPlan. That plan created Crys, the four instructor NPCs, their quests, their dialogue, and temporary placements inside the Crystal chamber. This document restates every part of that result needed for the map work; an implementer should not need the earlier design conversation.

## Purpose / Big Picture

After this work, RookGuard Stage 2 is no longer a single room containing every NPC. The existing Gateway Crystal chamber remains at its current coordinates, but a three-tile opening in its north wall leads along a dirt path into a small grassy village. Four open-roof huts surround a central plaza. Each hut uses the existing blocked stone terrain tile for its walls and has one walkable doorway facing the plaza. One instructor stands inside each hut, while Crys stands in the village center. The Gateway Crystal and Stage 2 spawn stay where they are.

A player can see the result by entering `rookguard_zone2`, walking north from the Crystal chamber, passing through the new wall opening, visiting every hut through its doorway, and speaking with the instructor inside. The player can walk around Crys in the plaza, return through the same opening, and continue using the Crystal, quests, dialogue, movement, and save-and-leave behavior from ExecPlan 03 without any content or persistence change.

The huts are top-down, open-roof footprints made entirely from the existing `stone`, `dirt`, and `grass` terrain textures. This plan does not add roof art, building sprites, a second rendering layer, map objects, monsters, shops, or new NPCs.

## Progress

- [x] (2026-07-24 02:17Z) Read `.agent/PLANS.MD`, the completed Stage 2 chamber and instructor ExecPlans, both Stage 2 map copies, server/client map loading and coordinate code, camera behavior, NPC placement/collision code, affected tests, and the Running walkthrough.
- [x] (2026-07-24 02:17Z) Verified the focused clean baseline: `go test ./internal/world ./internal/protocol ./internal/transport`, all 20 client tests, and TypeScript checking pass; `git status --short` is empty.
- [x] (2026-07-24 02:17Z) Prototyped the exact connected map geometry in memory. The proposed map has 445 unique serialized cells, 156 blocked stone cells, 223 walkable dirt cells, 66 walkable grass cells, 289 total walkable cells, and no unreachable walkable cell from the unchanged Stage 2 spawn.
- [x] (2026-07-24 02:17Z) Created this research-only ExecPlan. No application code, map data, tests, or product/development documentation were changed.
- [x] (2026-07-24 02:31Z) Milestone 1: expanded both byte-identical Stage 2 map copies to the exact connected chamber-and-village blueprint while retaining the existing temporary NPC placements; verified 445 unique sorted cells, exact terrain counts, 289 reachable walkable cells, body-radius clearance, and focused Stage 2 map tests.
- [x] (2026-07-24 02:33Z) Milestone 2: moved Crys to the plaza and the four instructors to their assigned hut centers, strengthened canonical placement/approach/side-lane tests, updated protocol and transport coordinate coverage plus the Running walkthrough, and passed focused world, protocol, interaction, and transport tests.
- [x] (2026-07-24 02:52Z) Milestone 3 automated and local-renderer work: passed Go formatting, vet, full tests, focused race tests, all 20 client tests, TypeScript, production build, map byte comparison, and repository hygiene; used a temporary uncommitted smoke entry to verify the real renderer and NPC interaction stack at desktop and `390×844`, then removed it completely.
- [x] (2026-07-24 03:18Z) Milestone 3 authenticated production-route completion: the user completed the real-character walkthrough and confirmed the chamber-to-village experience, interactions, and responsive presentation are all working correctly.

## Surprises & Discoveries

- Observation: A Nahuin map is a flat list of terrain cells, not a layered editor export.
  Evidence: `server/data/maps/rookguard_zone2.json` contains only `zoneId`, dimensions, origin, and `tiles`; `client/src/game-new/map/renderMap.ts` creates one terrain sprite per serialized cell. Huts therefore need to be open-roof terrain footprints unless a new rendering system is introduced, which is outside this feature.

- Observation: Missing cells already provide a shared client/server hard boundary.
  Evidence: `server/internal/world/map.go::IsWalkableCell` returns false for a missing coordinate, while `client/src/game-new/map/coordinates.ts::isWalkablePosition` requires every sampled coordinate to be explicitly true. The village can retain one missing column at each side of the declared width without adding boundary code.

- Observation: North is increasing world `y`, even though JSON is naturally read from low `y` to high `y`.
  Evidence: `worldToStage` and `renderMap` use `map.height - y`, so larger world `y` appears higher on screen. Expanding from height 13 to height 29 and adding rows `y=13..28` places the village north of the current `y=12` wall.

- Observation: Changing the declared height moves every terrain/entity sprite by the same screen-space offset, while the camera continues following the player.
  Evidence: terrain, players, monsters, NPCs, and taps all use the same map height in their inverse `y` transforms, and `CameraController` derives its bounds from `map.height`. No coordinate conversion or camera change is required.

- Observation: Runtime NPC location is intentionally independent of immutable NPC, quest, and dialogue content.
  Evidence: the five movable positions are variables in `server/internal/world/state_npcs.go`; definitions in `server/internal/content` contain identity, body radius, interaction distance, visual ID, and content ID but no world coordinate. Relocation must not modify content IDs or quest targets.

- Observation: The existing instructor visuals need no building-specific art support.
  Evidence: `client/src/game-new/npcs/NPCSceneController.ts` renders Crys and each instructor from the `visualId` in the server snapshot. The same views will render at their new server-authored positions automatically.

- Observation: The prior colored sand/grass patches were aligned with temporary chamber placements and have no gameplay meaning.
  Evidence: the current temporary instructors occupy or sit near the only sand/grass accents in the chamber. Converting those accents to walkable dirt leaves walkability unchanged and lets the new grassy village own the visual distinction.

- Observation: Existing saved Stage 2 character positions do not need migration under the chosen north-only expansion.
  Evidence: every previously serialized chamber cell at `x=3..15`, `y=0..12` remains serialized; every previously walkable chamber cell remains walkable; the only chamber walkability change is that `(8,12)`, `(9,12)`, and `(10,12)` become newly walkable. The spawn `(9,4)` and Crystal `(9,6)` remain unchanged.

- Observation: One active development document contains a temporary instructor coordinate.
  Evidence: `docs/development.md` directs the Running walkthrough to the Essencial Skills Instructor at `(5,8)`. Historical ExecPlans also contain old coordinates, but they are records of completed decisions and should not be rewritten.

- Observation: The available in-app browser had no existing Nahuin session, so the normal authenticated character route stopped at the login form.
  Evidence: The production route rendered `Enter the world` with empty Email and Password fields. Creating an external account or entering credentials was not authorized. A temporary smoke-only entry exercised the same `GameClient`, Pixi renderer, server snapshot, NPC interaction, quest dialogue, and responsive UI without persistence; all temporary files were removed before the final hygiene check.

- Observation: Running Vite on fallback port `5174` while its configured port `5173` was already occupied produced a development-only HMR WebSocket warning.
  Evidence: The browser log reported an HMR connection attempt to `localhost:5173`; map loading, the game WebSocket proxied to the current server on `8081`, snapshots, NPC interactions, and screenshots still worked. This is not a production build failure or a village defect.

- Observation: The existing Magic region displayed `404 page not found` during the smoke walkthrough.
  Evidence: The message appeared in both desktop and narrow DOM snapshots while Stage 2 rendering and interactions remained functional. This plan does not change the Magic panel or routing, so the unrelated behavior was recorded rather than expanded into an unplanned fix.

## Decision Log

- Decision: Keep `width: 19`, `originX: 0`, and `originY: 0`, and expand only `height` from 13 to 29.
  Rationale: The current chamber and every saved coordinate remain stable. Rows `13..28` create enough northward space for four huts and a plaza without broadening the coordinate system or moving the spawn.
  Date/Author: 2026-07-24 / Codex.

- Decision: Open exactly `(8,12)`, `(9,12)`, and `(10,12)` in the chamber's north wall and continue a three-tile dirt road through the village.
  Rationale: A three-tile entrance reads clearly, accommodates the existing `0.35` player body, avoids a visual bottleneck around other online players, and aligns with the Crystal and spawn at `x=9`.
  Date/Author: 2026-07-24 / Codex.

- Decision: Use a grassy village footprint at `x=1..17`, `y=12..28`, bounded by blocked stone at `x=1`, `x=17`, and `y=28`, with the existing chamber wall forming its south boundary except at the opening.
  Rationale: Grass distinguishes the village from the dirt chamber, while the enclosing stone and missing side columns retain the simulated-Crystal setting and make all gameplay bounds explicit.
  Date/Author: 2026-07-24 / Codex.

- Decision: Build four `5×5` open-roof huts from blocked stone perimeter cells, one dirt doorway, and a `3×3` dirt interior.
  Rationale: This is the smallest footprint that visibly reads as a building, gives an instructor room to stand, gives the player an adjacent interaction position, and uses only the existing terrain/collision model.
  Date/Author: 2026-07-24 / Codex.

- Decision: Face every hut doorway toward the central road/plaza.
  Rationale: The entrances are immediately legible from the village center and do not require paths behind the huts.
  Date/Author: 2026-07-24 / Codex.

- Decision: Place Melee southwest at `(4,17)`, Ranged southeast at `(14,17)`, Essencial northwest at `(4,24)`, Effective northeast at `(14,24)`, and Crys at the plaza center `(9,21)`.
  Rationale: The two weapon instructors form the first row encountered from the chamber, the two defensive/support instructors form the second row, every instructor is centered in a hut interior, and Crys is the visible village guide. Each instructor can be reached and interacted with from a walkable adjacent interior cell.
  Date/Author: 2026-07-24 / Codex.

- Decision: Keep the Gateway Crystal at `(9,6)` and Stage 2 spawn at `(9,4)`.
  Rationale: The feature expands the world after the established onboarding rather than invalidating the existing entrance, Crystal interaction range, or saved chamber positions.
  Date/Author: 2026-07-24 / Codex.

- Decision: Remove the chamber's temporary sand and grass accents by changing them to walkable dirt.
  Rationale: Those accents marked the temporary instructor arrangement. A uniform chamber makes the new grass village and its dirt route visually meaningful without changing collision.
  Date/Author: 2026-07-24 / Codex.

- Decision: Do not add a migration, protocol field, content definition, asset, renderer, camera behavior, or new map schema.
  Rationale: Existing durable quest targets are NPC IDs, snapshots already carry NPC positions, both movement implementations already consume the map dimensions and cells, and existing procedural visuals render arbitrary server-authored positions.
  Date/Author: 2026-07-24 / Codex.

## Outcomes & Retrospective

Milestones 1 and 2 are complete. Stage 2 now contains the exact synchronized `19×29` chamber-and-village terrain, including the three-tile opening, road, plaza, four single-door huts, and 289 walkable cells reachable from the unchanged spawn. Focused map tests enforce the full geometry and body-radius clearance. Crys now occupies the plaza center, each instructor occupies the assigned hut center with a tested adjacent interaction position, both side lanes around Crys remain passable, and the Crystal remains in the original chamber.

The full automated gates pass after relocation, and active source/documentation contain no stale canonical temporary coordinate; the one stale-search match is an unrelated `PositionToCell` rounding fixture. Desktop rendering showed the unchanged chamber/Crystal below the three-tile opening and the full grassy village with all four open-roof huts, central road/plaza, correctly centered/legible NPCs, and both lanes around Crys. Crys opened the existing information dialogue. At `390×844`, the northwest hut and Essencial label remained legible, the instructor dialogue fit the viewport, and Running advanced through inspection and local-session acceptance. No screenshot, smoke harness, or generated output remains in the repository.

The normal authenticated production-route walkthrough is also complete. The user entered with a real character and confirmed everything is working correctly. ExecPlan 04 therefore meets its complete automated, desktop, narrow-viewport, map geometry, NPC placement, interaction, and authenticated player-visible acceptance contract. No feature work remains.

## Context and Orientation

Nahuin is a browser-based multiplayer RPG prototype. The TypeScript client under `client/src/game-new` renders terrain and entities through Pixi.js. The Go server under `server/internal` owns authoritative maps, world positions, NPC bodies, movement validation, interactions, quests, and combat. Both client and server load a copy of each JSON map, so their map files must remain byte-identical.

The authoritative authored map for this feature is `server/data/maps/rookguard_zone2.json`. Its delivery copy is `client/public/maps/rookguard_zone2.json`. `server/internal/world/map.go` loads the server copy and turns integer tile coordinates into walkability. `client/src/game-new/map/renderMap.ts` renders the client copy, and `client/src/game-new/map/coordinates.ts` supplies matching movement walkability and world/screen conversions. A tile coordinate is the center of a one-world-unit square. A body radius of `0.35` fits at the center of a normal one-tile doorway.

The completed Stage 2 map declares `19×29`. It preserves the centered chamber at `x=3..15`, `y=0..12`, with walkable dirt inside and a three-tile opening at `(8,12)`, `(9,12)`, and `(10,12)`. The grassy village occupies `x=1..17`, `y=12..28`, with a dirt road/plaza and four open-roof huts. The Gateway Crystal remains at `(9,6)` and the player still enters at `(9,4)`. Crys is at `(9,21)`. The instructors are at Melee `(4,17)`, Ranged `(14,17)`, Essencial `(4,24)`, and Effective `(14,24)`.

`server/internal/world/state_npcs.go` contains `RookGuardGatewayCrystalPosition`, `RookGuardCrysPosition`, the four instructor position variables, and the `defaultNPCPlacements` list. `State.InitializeNPCs` validates every placement against the real map with the definition's body radius, rejects same-zone body overlap, and swaps the complete NPC set only after all placements pass. NPC positions flow through `server/internal/protocol/snapshots.go` to `client/src/game-new/npcs/NPCSceneController.ts`; the browser does not contain a second instructor-coordinate table.

The content and behavior completed by ExecPlan 03 stay intact. The relevant immutable IDs are:

- Gateway Crystal: `rookguard_gateway_crystal`
- Crys: `rookguard_crys`
- Melee Weapons Instructor: `rookguard_melee_weapons_instructor`
- Ranged Weapons Instructor: `rookguard_ranged_weapons_instructor`
- Essencial Skills Instructor: `rookguard_support_skills_instructor`
- Effective Combat Instructor: `rookguard_effective_combat_instructor`

Quest 1 targets Crys and the Crystal by these IDs, not by coordinate. Instructor quests target their giver IDs the same way. Moving the runtime placements therefore changes where a player must walk but not journal data, quest requirements, dialogue resolution, rewards, or save data.

The map contains no Stage 2 monsters. This feature does not change that fact. Running remains the only instructor lesson naturally completable in the current production zone; combat lesson coverage remains deterministic server testing from ExecPlan 03.

Historical ExecPlans under `.agent/00-...` through `.agent/03-...` describe the coordinates that existed when those plans completed. Do not edit their old decisions or evidence. Update only current source, current tests, this living plan, and current product/development documentation.

The working tree may contain unrelated user changes during implementation. Inspect and preserve them. Never reset, discard, or recreate unrelated files wholesale.

## Target Map and Placement Contract

The final map metadata is:

    zoneId: rookguard_zone2
    width: 19
    height: 29
    originX: 0
    originY: 0

Serialize exactly 445 unique cells in ascending `y`, then ascending `x`. The final counts are:

    stone: 156, all walkable=false
    dirt: 223, all walkable=true
    grass: 66, all walkable=true
    sand: 0
    water: 0
    total walkable: 289

Apply the geometry rules in this order so overlaps are deterministic:

1. Preserve the chamber footprint `x=3..15`, `y=0..12`. Its west, east, and south perimeter cells remain blocked stone. Its north wall at `y=12` remains blocked stone except `(8,12)`, `(9,12)`, and `(10,12)`, which are walkable dirt. Every other chamber interior cell is walkable dirt.
2. Add the village rectangle `x=1..17`, `y=12..28`. The cells at `x=1`, `x=17`, or `y=28` are blocked stone. Its `y=12` boundary is blocked stone except for the same three entrance cells. All other village cells begin as walkable grass.
3. Make the north-south road `x=8..10`, `y=12..27` walkable dirt. Make the plaza `x=7..11`, `y=19..23` walkable dirt. Make the two doorway branches `x=6..12` at `y=17` and `y=24` walkable dirt.
4. Overlay the huts defined below. A hut perimeter is blocked stone except at its one doorway. Its doorway and all `3×3` interior cells are walkable dirt.

The huts and occupants are:

- Southwest/Melee hut: bounds `x=2..6`, `y=15..19`; east-facing doorway `(6,17)`; Melee at `(4,17)`.
- Southeast/Ranged hut: bounds `x=12..16`, `y=15..19`; west-facing doorway `(12,17)`; Ranged at `(14,17)`.
- Northwest/Essencial hut: bounds `x=2..6`, `y=22..26`; east-facing doorway `(6,24)`; Essencial at `(4,24)`.
- Northeast/Effective hut: bounds `x=12..16`, `y=22..26`; west-facing doorway `(12,24)`; Effective at `(14,24)`.
- Village center: Crys at `(9,21)`.
- Existing chamber: Gateway Crystal remains `(9,6)` and Stage 2 spawn remains `(9,4)`.

The following blueprint is normative. It is shown with north/high `y` first, matching what the player sees. `#` is blocked stone, `.` is walkable dirt, `,` is walkable grass, blanks are missing/blocked cells, and letters show runtime NPC overlays rather than different terrain. `G` is the Gateway Crystal, `C` is Crys, and `M`, `R`, `S`, and `E` are the four instructors.

    28  #################
    27  #,,,,,,...,,,,,,#
    26  ######,...,######
    25  ##...#,...,#...##
    24  ##.S.........E.##
    23  ##...#.....#...##
    22  ######.....######
    21  #,,,,,..C..,,,,,#
    20  #,,,,,.....,,,,,#
    19  ######.....######
    18  ##...#,...,#...##
    17  ##.M.........R.##
    16  ##...#,...,#...##
    15  ######,...,######
    14  #,,,,,,...,,,,,,#
    13  #,,,,,,...,,,,,,#
    12  #######...#######
    11    #...........#
    10    #...........#
    09    #...........#
    08    #...........#
    07    #...........#
    06    #.....G.....#
    05    #...........#
    04    #...........#
    03    #...........#
    02    #...........#
    01    #...........#
    00    #############

The blueprint's leading/trailing blanks are the missing `x=0` and `x=18` side cells around the village and the three missing columns on each side of the narrower chamber. JSON tiles remain sorted low `y` to high `y`; only the human blueprint reverses the rows.

## Plan of Work

### Milestone 1: Expand the synchronized map and prove its geometry

Replace `server/data/maps/rookguard_zone2.json` with the exact map described in `Target Map and Placement Contract`. Generate or edit the list through a coordinate-keyed representation so duplicate coordinates cannot occur, then sort it by ascending `y` and ascending `x`. Format the final JSON with two-space indentation and one trailing newline. Copy that complete file byte-for-byte to `client/public/maps/rookguard_zone2.json`; do not hand-edit the delivery copy separately.

Update `server/internal/world/map_test.go`. Retain `TestRookGuardStageTwoMapMatchesClientCopy`. Replace the obsolete square-only expectations in `TestRookGuardStageTwoMapHasSquareMainChamber` with a clearly named connected-chamber-and-village test.

The map test must assert the exact metadata, 445 unique cells, deterministic coordinate order, exact tile counts, legal tile IDs, and the invariant that every stone is blocked while every dirt/grass cell is walkable. It must prove the preserved chamber footprint and unchanged spawn/Crystal cells, the exact three-cell northern opening, the village boundary, the road, plaza, four hut bounds, each stone wall, each dirt doorway, and each dirt interior.

Use a four-direction flood fill from `(9,4)` to prove all 289 walkable cells are reachable. For every reachable cell center, also require `GameplayMap.IsWalkablePosition(center, 0.35)` so cell reachability cannot hide a body-radius problem. Explicitly prove all five future village NPC positions are walkable for radius `0.35`, the Gateway Crystal position remains walkable terrain for its runtime body, and representative wall cells reject the same radius.

Do not move the NPCs in this milestone. Their old coordinates remain walkable dirt, so an interrupted implementation still starts safely and all existing interactions remain available. No client source change is expected: the existing loader, coordinate transforms, camera, terrain renderer, NPC scene controller, and movement code already use the declared map height and tiles.

At the end of the milestone, focused world tests pass, both map copies compare byte-for-byte, and a local browser can walk from the still-populated chamber into the empty village and back.

### Milestone 2: Populate the huts and center without changing content behavior

In `server/internal/world/state_npcs.go`, keep the Crystal position unchanged and set:

    RookGuardCrysPosition                = Position{X: 9, Y: 21}
    RookGuardMeleeInstructorPosition     = Position{X: 4, Y: 17}
    RookGuardRangedInstructorPosition    = Position{X: 14, Y: 17}
    RookGuardSupportInstructorPosition   = Position{X: 4, Y: 24}
    RookGuardEffectiveInstructorPosition = Position{X: 14, Y: 24}

Do not change `defaultNPCPlacements`, NPC IDs, zone IDs, body radii, interaction distances, visual IDs, content registry entries, quest definitions, dialogue, or protocol fields. The existing placement table should pick up the new variables.

Strengthen `server/internal/world/state_npcs_test.go` so the canonical initialization test asserts all six exact positions by role, not only Crys and the Crystal. Keep the real-map walkability and non-overlap checks. Add or retain evidence that the NPC in each hut has at least one adjacent walkable interior interaction position, that Crys leaves the other two road columns passable, and that initialization remains atomic on invalid placement.

Update the literal Crys coordinates in `server/internal/protocol/snapshots_test.go` so the snapshot test proves `(9,21)` survives protocol construction. Update the Crys range cases and the pre-acceptance Crys interaction position in `server/internal/transport/websocket_npcs_test.go`: use `(10.01,21)` for just outside range, `(10,21)` for exactly one unit, and `(9,20)` for an in-range read-only interaction. Tests that already use `world.RookGuardCrysPosition` or another position variable should continue to do so.

Search active source, tests, and current documentation for all old temporary coordinates. Do not edit the completed historical ExecPlans. Update `docs/development.md` so the Running walkthrough directs the player to the Essencial Skills Instructor in the northwest hut at `(4,24)` and briefly tells the player to use the chamber's north opening.

Run the focused world, protocol, interaction, and transport tests. Acceptance for this milestone is a normal Stage 2 snapshot containing the same six NPC identities at their new positions; all existing dialogue/quest tests still pass; each instructor is reachable only through its intended door; Crys is in the center; and the Crystal remains in the original chamber.

### Milestone 3: Verify the complete player-visible result

Run all commands in `Concrete Steps`, then launch the Go server and Vite client with the existing authenticated development configuration. Use both a desktop viewport and a narrow/mobile viewport.

Enter Stage 2 at `(9,4)`. Confirm the spawn and Gateway Crystal presentation are unchanged, the chamber is now uniformly dirt inside, and the north wall visibly opens at three tiles. Walk through the opening and confirm the camera follows through the full map height without jumps, inverted input, clipping, or exposing walkable missing cells.

In the village, confirm grass surrounds a continuous dirt road/plaza. Walk into and out of every hut through only its plaza-facing doorway. Attempt to walk through representative exterior and hut stone walls and confirm predicted movement does not pass them and the server does not accept a wall crossing. Confirm the instructors are visibly centered inside their assigned huts, labels remain legible, NPC bodies block overlap, and each dialogue opens from the adjacent interior tile.

Confirm Crys appears at `(9,21)`, can be passed on either side of the three-tile road, opens the existing information dialogue, and still advances Quest 1 when applicable. Return through the opening and interact with the Gateway Crystal to prove the Quest 1 return route remains intact. Inspect/accept Running from the Essencial hut to prove the instructor flow remains intact; completing all 200 units is not required for this map-only smoke test if the full ExecPlan 03 flow has already passed unchanged automated tests.

Update this plan's living sections with timestamps, command evidence, any deviations, and the manual outcome. The final diff must contain only the two synchronized map copies, map/NPC-related tests and placement source, current documentation, and this ExecPlan unless a directly observed defect requires a narrowly documented additional fix.

## Concrete Steps

All commands begin in `/Users/fabiorezende/Documents/gihub/Nahuin-web` unless a command changes directory.

Before editing:

    git status --short
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

After generating the authoritative map and copying it to the client:

    jq '{zoneId,width,height,originX,originY,tileCount:(.tiles|length),counts:(.tiles|group_by(.tileId)|map({tileId:.[0].tileId,count:length}))}' server/data/maps/rookguard_zone2.json
    jq '[.tiles[] | "\(.x),\(.y)"] | length == (unique | length)' server/data/maps/rookguard_zone2.json
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json

The first command must report metadata `rookguard_zone2`, `19×29`, origin zero, 445 tiles, and counts `dirt=223`, `grass=66`, `stone=156`. The second and third commands must exit successfully and print `true` for uniqueness.

After Milestone 1:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go test ./internal/world -run 'TestRookGuardStageTwoMap'

After Milestone 2:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -w internal/world/state_npcs.go internal/world/state_npcs_test.go internal/world/map_test.go internal/protocol/snapshots_test.go internal/transport/websocket_npcs_test.go
    go test ./internal/world ./internal/protocol ./internal/interaction ./internal/transport

Search for stale temporary coordinates in active material, intentionally excluding historical ExecPlans:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    rg -n '\\(5,8\\)|X: 4, Y: 11|X: 5, Y: 11|X: 5, Y: 8|X: 13, Y: 8|X: 5, Y: 3|X: 13, Y: 3' server client docs README.md

The final search should return no stale production placement or walkthrough assertion. A result is acceptable only when the coordinate belongs to an unrelated test fixture and the surrounding test does not claim it is a canonical NPC position.

Run the final server gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    gofmt -l internal/world/state_npcs.go internal/world/state_npcs_test.go internal/world/map_test.go internal/protocol/snapshots_test.go internal/transport/websocket_npcs_test.go
    go vet ./...
    go test ./...
    go test -race ./internal/world ./internal/transport

`gofmt -l` must print nothing. All other commands must exit zero.

Run the final client gates:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm test
    pnpm exec tsc --noEmit
    pnpm run build

All 20 current tests plus any new tests must pass, TypeScript must report no errors, and the production build must complete. The existing Vite large-chunk warning is not a failure.

Run repository hygiene checks:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web
    cmp -s server/data/maps/rookguard_zone2.json client/public/maps/rookguard_zone2.json
    git diff --check
    git status --short
    git diff --stat

For the manual walkthrough, start the server from the required working directory:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/server
    go run ./cmd/game-server

In a second terminal:

    cd /Users/fabiorezende/Documents/gihub/Nahuin-web/client
    pnpm run dev

Open `http://localhost:5173`, use the existing Supabase-backed character flow, and perform the Milestone 3 walkthrough. Do not put `SUPABASE_SERVICE_ROLE_KEY` in the client environment.

## Validation and Acceptance

The implementation is accepted only when all of the following observable behaviors hold.

The server and client map files are byte-identical and describe the exact `19×29`, 445-cell blueprint. Automated tests reject a changed entrance, boundary, road, plaza, hut wall, doorway, interior, tile count, tile type, walkability flag, duplicate coordinate, unsorted coordinate, or unreachable walkable cell.

Every old walkable chamber coordinate remains walkable. The spawn and Gateway Crystal retain `(9,4)` and `(9,6)`. The three new north-wall cells connect the chamber to all 289 walkable cells. No database or saved-position migration is needed, and a character stored at any former valid chamber cell is not stranded.

Each instructor snapshot uses the same identity, name, visual, body radius, interaction distance, dialogue, quests, grants, and rewards as before, but appears at its assigned hut center. Each hut can be entered only at its intended door. Crys appears at `(9,21)`, remains an information NPC and Quest 1 target, and does not block both side columns of the central road.

The client renders and predicts walkability from the expanded map without new map/render/camera code. Authoritative server movement agrees with the client around outer walls, the chamber opening, hut walls, and doors. A correction does not reveal a client/server map mismatch.

Quest 1 and all eight instructor offer paths still pass their existing automated coverage. This feature adds no monster, shop, item, quest, dialogue, skill rule, save behavior, database write, or WebSocket shape.

The desktop and narrow-viewport manual scenario shows the chamber-to-village transition clearly, keeps NPC labels usable, permits all required interactions, and allows a return to the Crystal. The final server/client commands, byte comparison, and `git diff --check` pass.

## Idempotence and Recovery

The map transformation is deterministic. Re-running the same coordinate rules and JSON formatting must produce the same bytes and counts. Always regenerate or edit the server copy first, then overwrite the client delivery copy from it. If the files diverge, treat `server/data/maps/rookguard_zone2.json` as authoritative only after its geometry tests pass, then copy it again.

A temporary map-generation helper may live outside the repository, for example under `/tmp`, because writing 445 JSON objects by hand is error-prone. It must use a coordinate-keyed structure, apply the rules in the documented order, sort before serialization, and be deleted or left outside the final diff. Do not add a runtime dependency for generation.

Milestone 1 is a safe stopping point: the expanded village is empty, but all old NPC positions remain valid and the server still initializes. Milestone 2 changes all five movable placements together; `InitializeNPCs` already validates the complete candidate set before replacing live NPC state.

No destructive database command or migration belongs in this plan. Do not run `supabase db reset` for this feature. Existing player rows and quest journals are coordinate-compatible.

If a manual test exposes an invalid saved position that was not valid in the pre-change chamber, do not silently add arbitrary walkable terrain or a teleport migration. Record the evidence and request a separately scoped recovery decision. If a valid former chamber position becomes blocked, the map violates this plan and must be corrected before completion.

Preserve unrelated working-tree changes. Do not use destructive Git recovery. Revert a faulty map edit by correcting/regenerating only the two Stage 2 map files and rerunning the focused tests.

## Artifacts and Notes

The geometry prototype produced this concise evidence before implementation:

    width=19 height=29 serialized=445
    stone=156 dirt=223 grass=66
    walkable=289 reachable_from_9_4=289 unreachable=0

Milestone 1 produced matching post-change evidence:

    zoneId=rookguard_zone2 width=19 height=29 tileCount=445
    dirt=223 grass=66 stone=156
    unique_coordinates=true
    ok nahuin/server/internal/world

Milestone 2 produced:

    ok nahuin/server/internal/world
    ok nahuin/server/internal/protocol
    ok nahuin/server/internal/interaction
    ok nahuin/server/internal/transport

The stale-coordinate search returned only `server/internal/world/map_test.go:34`, where `(5,8)` is the expected cell for an unrelated coordinate-rounding case.

The final automated gates produced:

    gofmt -l ...                         # no output
    go vet ./...                         # exit 0
    go test ./...                        # all packages pass
    go test -race ./internal/world ./internal/transport
    ok nahuin/server/internal/world
    ok nahuin/server/internal/transport

    Test Files  8 passed (8)
    Tests       20 passed (20)
    pnpm exec tsc --noEmit               # exit 0
    pnpm run build                       # 812 modules transformed; build complete

    map_cmp_exit=0
    git diff --check                     # no output
    git status --short                   # clean before this plan update

The local renderer smoke produced these player-visible observations before its temporary files were removed:

    desktop 1440×900: chamber opening, road/plaza, four huts, five relocated NPCs,
    legible labels, open Crys information dialogue

    narrow 390×844: northwest hut and Essencial label visible, dialogue fully usable,
    Running offer visible, Accept lesson succeeded to the session-recorded confirmation

The focused pre-edit baseline was:

    ok nahuin/server/internal/world
    ok nahuin/server/internal/protocol
    ok nahuin/server/internal/transport

    Test Files  8 passed (8)
    Tests       20 passed (20)

TypeScript checking exited successfully with no output. These are baseline observations, not final acceptance evidence; replace or supplement them with post-change results in `Progress` and `Outcomes & Retrospective`.

Do not add screenshots or generated build output to the repository. A screenshot may be retained outside the working tree for visual review if useful.

## Interfaces and Dependencies

No new runtime interface or dependency is required.

`server/internal/world/map.go` and `client/src/shared/types.ts` retain their current map contract:

    type MapTile struct {
        X        int
        Y        int
        TileID   string
        Walkable bool
    }

    type GameplayMap struct {
        ZoneID  string
        Width   int
        Height  int
        OriginX int
        OriginY int
        Tiles   []MapTile
    }

The TypeScript equivalents retain `x`, `y`, `tileId`, and `walkable`. Do not introduce building, layer, roof, object, collision-shape, or NPC fields into the map JSON.

At completion, `server/internal/world/state_npcs.go` exposes these canonical position values:

    RookGuardGatewayCrystalPosition      = Position{X: 9, Y: 6}
    RookGuardCrysPosition                = Position{X: 9, Y: 21}
    RookGuardMeleeInstructorPosition     = Position{X: 4, Y: 17}
    RookGuardRangedInstructorPosition    = Position{X: 14, Y: 17}
    RookGuardSupportInstructorPosition   = Position{X: 4, Y: 24}
    RookGuardEffectiveInstructorPosition = Position{X: 14, Y: 24}

`world.RookGuardStageTwoStartPosition` remains `Position{X: 9, Y: 4}`. `State.InitializeNPCs`, `protocol.BuildWorldSnapshot`, and `NPCSceneController` keep their existing signatures and behavior.

Plan revision note (2026-07-24 02:17Z): Created the initial research-only plan for a northward Stage 2 expansion with a three-tile chamber opening, four exact stone-walled instructor huts, a central Crys plaza, synchronized map validation, NPC relocation, and no new assets or gameplay systems. No application code was changed.

Plan revision note (2026-07-24 02:31Z): Recorded completion of Milestone 1 after generating the exact synchronized map, replacing the obsolete square-chamber test with full geometry and reachability coverage, and passing the focused map gates. NPC relocation remains intentionally pending for the next safe checkpoint.

Plan revision note (2026-07-24 02:33Z): Recorded completion of Milestone 2 after relocating all five movable NPCs, adding exact role placement and village access assertions, updating coordinate-sensitive protocol/transport tests and the Running walkthrough, and passing the focused server packages.

Plan revision note (2026-07-24 02:52Z): Recorded the green final automated gates and desktop/narrow real-renderer smoke evidence. Split Milestone 3 so the completed automated/local-renderer work is explicit and the remaining authenticated production-route walkthrough is not falsely marked complete. Documented the missing signed-in browser session, fallback-port HMR warning, and unrelated existing Magic-region 404; removed every temporary smoke file before the hygiene check.

Plan revision note (2026-07-24 03:18Z): Closed Milestone 3 after the user completed the authenticated real-character walkthrough and confirmed everything is working correctly. Updated the living context to describe the implemented `19×29` map and final NPC positions. ExecPlan 04 is complete with no remaining feature work.
