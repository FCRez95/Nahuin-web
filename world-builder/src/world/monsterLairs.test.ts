import { describe, expect, it } from "vitest";
import rookguardZone1 from "../maps/data/rookguard_zone1.json";
import rookguardZone2 from "../maps/data/rookguard_zone2.json";
import zone1 from "../maps/data/zone_1.json";
import type { GameplayMap } from "../maps/types";
import registrySnapshot from "../registry/data/registry.json";
import type { ContentRegistryV1 } from "../registry/types";
import npcSnapshot from "./data/npc-placements.json";
import lairSnapshot from "./data/monster-lairs.json";
import {
  canonicalizeMonsterLairSnapshot,
  cloneMonsterLairSnapshot,
  serializeMonsterLairSnapshot
} from "./canonicalizeMonsterLairs";
import {
  addMonsterLair,
  addMonsterPopulation,
  addMonsterSpawnPoint,
  addRespawnLocation,
  commitSavedMonsterLairs,
  createMonsterLairDraft,
  derivedPopulationMaximum,
  isMonsterLairDraftDirty,
  isMonsterLairZoneDirty,
  moveMonsterSpawnPoint,
  removeMonsterLairEntry,
  renameUnsavedMonsterLair,
  reorderMonsterLairEntry,
  resetMonsterLair,
  resetMonsterLairsForZone,
  updateMonsterPopulation
} from "./monsterLairDraft";
import type {
  MonsterLairSnapshotV1,
  NPCPlacementSnapshotV1
} from "./types";
import {
  validateAndCanonicalizeMonsterLairSnapshot,
  validateMonsterLairSnapshot,
  type MonsterLairValidationContext
} from "./validateMonsterLairs";

const snapshot = lairSnapshot as MonsterLairSnapshotV1;
const context: MonsterLairValidationContext = {
  maps: [
    rookguardZone1,
    rookguardZone2,
    zone1
  ] as GameplayMap[],
  registry: registrySnapshot as ContentRegistryV1,
  npcPlacements: npcSnapshot as NPCPlacementSnapshotV1
};

describe("monster lair snapshot", () => {
  it("matches the current two-lair, six-location, thirty-spawn runtime content", () => {
    const canonical = validateAndCanonicalizeMonsterLairSnapshot(
      snapshot,
      context
    );
    expect(canonical.lairs.map(({ lairId }) => lairId)).toEqual([
      "rookguard_slime_lair",
      "rookguard_wolf_lair"
    ]);
    expect(canonical.lairs.flatMap(({ locations }) => locations)).toHaveLength(6);
    const populations = canonical.lairs.flatMap(({ locations }) =>
      locations.flatMap(({ populations }) => populations)
    );
    expect(populations).toHaveLength(6);
    expect(populations.every(({ respawnDelayMs }) => respawnDelayMs === 10_000))
      .toBe(true);
    expect(
      populations.reduce(
        (total, population) =>
          total + derivedPopulationMaximum(population),
        0
      )
    ).toBe(30);
    expect(canonical.lairs[0]!.position).toEqual({ x: 6, y: 36 });
    expect(canonical.lairs[1]!.position).toEqual({ x: 45, y: 4 });
    expect(
      canonical.lairs.flatMap((lair) =>
        lair.locations.map((location) => ({
          lairId: lair.lairId,
          locationId: location.locationId,
          anchor: location.position,
          populationId: location.populations[0]!.populationId,
          monsterId: location.populations[0]!.monsterId,
          spawnIds: location.populations[0]!.spawnPoints.map(
            ({ spawnPointId }) => spawnPointId
          ),
          spawnPositions: location.populations[0]!.spawnPoints.map(
            ({ position }) => position
          )
        }))
      )
    ).toEqual([
      seededLocation(
        "rookguard_slime_lair",
        "slime_west",
        "slime_population",
        "slime",
        3,
        34
      ),
      seededLocation(
        "rookguard_slime_lair",
        "slime_east",
        "slime_population",
        "slime",
        10,
        34
      ),
      seededLocation(
        "rookguard_slime_lair",
        "slime_north",
        "slime_population",
        "slime",
        6,
        38
      ),
      seededLocation(
        "rookguard_wolf_lair",
        "wolf_west",
        "wolf_population",
        "wolf",
        43,
        2
      ),
      seededLocation(
        "rookguard_wolf_lair",
        "wolf_east",
        "wolf_population",
        "wolf",
        47,
        2
      ),
      seededLocation(
        "rookguard_wolf_lair",
        "wolf_north",
        "wolf_population",
        "wolf",
        45,
        7
      )
    ]);
  });

  it("serializes deterministically with fixed property order and child order", () => {
    const reversed = cloneMonsterLairSnapshot(snapshot);
    reversed.lairs.reverse();
    reversed.lairs[0]!.locations[0]!.populations[0]!.spawnPoints.reverse();
    const first = serializeMonsterLairSnapshot(reversed);
    const second = serializeMonsterLairSnapshot(
      canonicalizeMonsterLairSnapshot(reversed)
    );
    expect(first).toBe(second);
    expect(first.endsWith("\n")).toBe(true);
    expect(first.indexOf('"lairId"')).toBeLessThan(first.indexOf('"zoneId"'));
    expect(
      JSON.parse(first).lairs[0].lairId
    ).toBe("rookguard_slime_lair");
    expect(
      JSON.parse(first).lairs[1].locations[0].populations[0].spawnPoints[0]
        .spawnPointId
    ).toBe("north");
  });
});

describe("monster lair validation", () => {
  it.each([
    ["malformed lair ID", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.lairId = "Bad lair";
    }, /lowercase underscore/],
    ["duplicate lair ID", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[1]!.lairId = draft.lairs[0]!.lairId;
    }, /duplicated/],
    ["missing map", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.zoneId = "missing_zone";
    }, /missing gameplay map/],
    ["out-of-bounds anchor", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.position.x = 100;
    }, /outside map/],
    ["no locations", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations = [];
    }, /at least one respawn location/],
    ["duplicate location", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[1]!.locationId =
        draft.lairs[0]!.locations[0]!.locationId;
    }, /duplicated in this lair/],
    ["malformed location ID", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.locationId = "Bad location";
    }, /lowercase underscore/],
    ["no populations", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations = [];
    }, /at least one population/],
    ["duplicate population ID", (draft: MonsterLairSnapshotV1) => {
      const location = draft.lairs[0]!.locations[0]!;
      location.populations.push(structuredClone(location.populations[0]!));
      location.populations[1]!.monsterId = "wolf";
    }, /duplicated in this location/],
    ["duplicate monster population", (draft: MonsterLairSnapshotV1) => {
      const location = draft.lairs[0]!.locations[0]!;
      const duplicate = structuredClone(location.populations[0]!);
      duplicate.populationId = "slime_population_2";
      duplicate.spawnPoints.forEach((spawn, index) => {
        spawn.position.x += index + 15;
      });
      location.populations.push(duplicate);
    }, /already has a population/],
    ["unknown monster", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations[0]!.monsterId = "dragon";
    }, /missing monster definition/],
    ["invalid delay", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations[0]!.respawnDelayMs = 0;
    }, /positive safe integer/],
    ["no spawn points", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations[0]!.spawnPoints = [];
    }, /at least one spawn point/],
    ["duplicate spawn ID", (draft: MonsterLairSnapshotV1) => {
      const points =
        draft.lairs[0]!.locations[0]!.populations[0]!.spawnPoints;
      points[1]!.spawnPointId = points[0]!.spawnPointId;
    }, /duplicated in this population/],
    ["fractional spawn coordinate", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations[0]!.spawnPoints[0]!
        .position.x = 3.5;
    }, /non-negative safe integer/],
    ["void spawn", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations[0]!.spawnPoints[0]!.position =
        { x: 0, y: 49 };
    }, /does not fit entirely/],
    ["overlapping spawns", (draft: MonsterLairSnapshotV1) => {
      const points =
        draft.lairs[0]!.locations[0]!.populations[0]!.spawnPoints;
      points[1]!.position = { ...points[0]!.position };
    }, /Overlaps monster spawn/],
    ["NPC overlap", (draft: MonsterLairSnapshotV1) => {
      draft.lairs[0]!.locations[0]!.populations[0]!.spawnPoints[0]!.position =
        { ...context.npcPlacements.placements[0]!.position };
    }, /Overlaps NPC placement/]
  ])("rejects %s", (_label, mutate, expected) => {
    const changed = cloneMonsterLairSnapshot(snapshot);
    mutate(changed);
    expect(
      validateMonsterLairSnapshot(changed, context)
        .map(({ message }) => message)
        .join("\n")
    ).toMatch(expected);
  });

  it("allows spawn circles to touch exactly", () => {
    const changed = cloneMonsterLairSnapshot(snapshot);
    const first =
      changed.lairs[0]!.locations[0]!.populations[0]!.spawnPoints[0]!;
    const second =
      changed.lairs[0]!.locations[0]!.populations[0]!.spawnPoints[1]!;
    first.position = { x: 20, y: 20 };
    second.position = { x: 21, y: 20 };
    expect(
      validateMonsterLairSnapshot(changed, context).filter(({ message }) =>
        message.includes("Overlaps monster spawn")
      )
    ).toEqual([]);
  });
});

function seededLocation(
  lairId: string,
  locationId: string,
  populationId: string,
  monsterId: string,
  x: number,
  y: number
) {
  return {
    lairId,
    locationId,
    anchor: { x, y },
    populationId,
    monsterId,
    spawnIds: ["center", "west", "east", "south", "north"],
    spawnPositions: [
      { x, y },
      { x: x - 1, y },
      { x: x + 1, y },
      { x, y: y - 1 },
      { x, y: y + 1 }
    ]
  };
}

describe("monster lair draft", () => {
  it("creates, edits, reorders, resets, and commits independent zone state", () => {
    const draft = createMonsterLairDraft(snapshot, context);
    const newLair = cloneMonsterLairSnapshot(snapshot).lairs[0]!;
    newLair.lairId = "zone_1_slime_lair";
    newLair.zoneId = "zone_1";
    newLair.position = { x: 5, y: 1 };
    newLair.locations = [{
      locationId: "location_1",
      position: { x: 5, y: 1 },
      populations: [{
        populationId: "population_1",
        monsterId: "slime",
        respawnDelayMs: 10_000,
        spawnPoints: [{
          spawnPointId: "spawn_1",
          position: { x: 5, y: 1 }
        }]
      }]
    }];
    addMonsterLair(draft, newLair, context);
    expect(isMonsterLairZoneDirty(draft, "zone_1")).toBe(true);
    expect(isMonsterLairZoneDirty(draft, "rookguard_zone2")).toBe(false);

    renameUnsavedMonsterLair(
      draft,
      "zone_1_slime_lair",
      "zone_1_training_lair",
      context
    );
    const selection = {
      lairId: "zone_1_training_lair",
      locationId: "location_1",
      populationId: "population_1"
    };
    const second = addMonsterSpawnPoint(
      draft,
      selection,
      { x: 6, y: 1 },
      context
    );
    reorderMonsterLairEntry(draft, second, -1, context);
    expect(
      draft.working.lairs
        .find(({ lairId }) => lairId === selection.lairId)!
        .locations[0]!.populations[0]!.spawnPoints[0]!.spawnPointId
    ).toBe("spawn_2");

    resetMonsterLairsForZone(draft, "rookguard_zone2", context);
    expect(isMonsterLairZoneDirty(draft, "rookguard_zone2")).toBe(false);
    commitSavedMonsterLairs(draft, draft.working, context);
    expect(isMonsterLairDraftDirty(draft)).toBe(false);
    expect(() =>
      renameUnsavedMonsterLair(
        draft,
        "zone_1_training_lair",
        "renamed",
        context
      )
    ).toThrow(/immutable/);
  });

  it("supports incomplete nested edits while blocking serialization", () => {
    const draft = createMonsterLairDraft(snapshot, context);
    const location = addRespawnLocation(
      draft,
      "rookguard_slime_lair",
      { x: 15, y: 15 },
      context
    );
    const population = addMonsterPopulation(
      draft,
      "rookguard_slime_lair",
      location.locationId,
      context
    );
    expect(draft.issues.map(({ message }) => message).join("\n"))
      .toMatch(/missing monster definition|at least one spawn point/);
    updateMonsterPopulation(
      draft,
      {
        lairId: "rookguard_slime_lair",
        locationId: location.locationId,
        populationId: population.populationId
      },
      { monsterId: "wolf" },
      context
    );
    addMonsterSpawnPoint(
      draft,
      {
        lairId: "rookguard_slime_lair",
        locationId: location.locationId,
        populationId: population.populationId
      },
      { x: 15, y: 15 },
      context
    );
    expect(
      draft.issues.filter(
        ({ locationId }) => locationId === location.locationId
      )
    ).toEqual([]);
    resetMonsterLair(draft, "rookguard_slime_lair", context);
    expect(isMonsterLairDraftDirty(draft)).toBe(false);
  });

  it("rejects invalid spawn moves atomically and removes nested entries", () => {
    const draft = createMonsterLairDraft(snapshot, context);
    const selection = {
      lairId: "rookguard_slime_lair",
      locationId: "slime_west",
      populationId: "slime_population",
      spawnPointId: "center"
    };
    const before = cloneMonsterLairSnapshot(draft.working);
    expect(() =>
      moveMonsterSpawnPoint(draft, selection, { x: 0, y: 49 }, context)
    ).toThrow(/does not fit entirely/);
    expect(draft.working).toEqual(before);
    removeMonsterLairEntry(draft, selection, context);
    expect(isMonsterLairDraftDirty(draft)).toBe(true);
  });
});
