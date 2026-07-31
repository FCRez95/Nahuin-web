import { afterEach, describe, expect, it, vi } from "vitest";
import type { MapCatalogEntry } from "./catalog";
import {
  DevelopmentMapRepository,
  EmbeddedMapSource
} from "./mapSource";
import type { GameplayMap } from "./types";
import type {
  MonsterLairSnapshotV1,
  NPCPlacementSnapshotV1
} from "../world/types";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("DevelopmentMapRepository", () => {
  it("loads one selected repository map lazily with no-cache fetch", async () => {
    const fetchMock = vi.fn(async () =>
      Response.json({ map: exampleMap("rookguard_zone1") })
    );
    vi.stubGlobal("fetch", fetchMock);
    const repository = new DevelopmentMapRepository();

    const loaded = await repository.load("rookguard_zone1");

    expect(loaded.zoneId).toBe("rookguard_zone1");
    expect(fetchMock).toHaveBeenCalledOnce();
    expect(fetchMock).toHaveBeenCalledWith(
      "/__world-builder/maps/rookguard_zone1",
      { cache: "no-store" }
    );
  });

  it("loads all saved maps for export", async () => {
    const maps = [
      exampleMap("rookguard_zone1"),
      exampleMap("rookguard_zone2"),
      exampleMap("zone_1")
    ];
    const fetchMock = vi.fn(async () => Response.json({ maps }));
    vi.stubGlobal("fetch", fetchMock);
    const repository = new DevelopmentMapRepository();

    expect((await repository.loadAll()).map(({ zoneId }) => zoneId)).toEqual([
      "rookguard_zone1",
      "rookguard_zone2",
      "zone_1"
    ]);
    expect(fetchMock).toHaveBeenCalledWith("/__world-builder/maps", {
      cache: "no-store"
    });
  });

  it("saves detached maps through one batch request", async () => {
    const input = [exampleMap("rookguard_zone1")];
    const fetchMock = vi.fn(async (_url: string, init: RequestInit) =>
      Response.json({
        maps: JSON.parse(String(init.body)).maps
      })
    );
    vi.stubGlobal("fetch", fetchMock);
    const repository = new DevelopmentMapRepository();

    const saved = await repository.saveAll(input);
    const [, init] = fetchMock.mock.calls[0]!;
    const request = JSON.parse(String(init.body)) as {
      maps: GameplayMap[];
    };

    expect(init).toMatchObject({
      method: "PUT",
      cache: "no-store",
      headers: { "Content-Type": "application/json" }
    });
    expect(request.maps).toEqual(input);
    saved[0]!.tiles[0]!.tileId = "water";
    expect(input[0]!.tiles[0]!.tileId).toBe("grass");
  });

  it("loads and saves NPC placements through the content bridge", async () => {
    const placements = examplePlacements();
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (url === "/__world-builder/npc-placements") {
        return Response.json({ npcPlacements: placements });
      }
      const request = JSON.parse(String(init?.body));
      return Response.json({
        maps: request.maps,
        npcPlacements: request.npcPlacements
      });
    });
    vi.stubGlobal("fetch", fetchMock);
    const repository = new DevelopmentMapRepository();

    expect(await repository.loadNPCPlacements()).toEqual(placements);
    const saved = await repository.saveAllChanges({
      maps: [],
      npcPlacements: placements
    });

    expect(saved.npcPlacements).toEqual(placements);
    expect(fetchMock.mock.calls[0]).toEqual([
      "/__world-builder/npc-placements",
      { cache: "no-store" }
    ]);
    expect(fetchMock.mock.calls[1]?.[0]).toBe("/__world-builder/content");
  });

  it("loads and saves monster lairs through the content bridge", async () => {
    const monsterLairs = exampleMonsterLairs();
    const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
      if (url === "/__world-builder/monster-lairs") {
        return Response.json({ monsterLairs });
      }
      const request = JSON.parse(String(init?.body));
      return Response.json({
        maps: request.maps,
        monsterLairs: request.monsterLairs
      });
    });
    vi.stubGlobal("fetch", fetchMock);
    const repository = new DevelopmentMapRepository();

    expect(await repository.loadMonsterLairs()).toEqual(monsterLairs);
    const saved = await repository.saveAllChanges({
      maps: [],
      monsterLairs
    });

    expect(saved.monsterLairs).toEqual(monsterLairs);
    expect(fetchMock.mock.calls[0]).toEqual([
      "/__world-builder/monster-lairs",
      { cache: "no-store" }
    ]);
    expect(fetchMock.mock.calls[1]?.[0]).toBe("/__world-builder/content");
  });

  it("surfaces actionable repository errors", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        Response.json(
          { error: "repository write failed" },
          { status: 500, statusText: "Internal Server Error" }
        )
      )
    );

    await expect(
      new DevelopmentMapRepository().load("rookguard_zone1")
    ).rejects.toThrow("repository write failed");
  });
});

describe("EmbeddedMapSource", () => {
  it("loads only the selected embedded map until loadAll is requested", async () => {
    const catalog: MapCatalogEntry[] = [
      entry("rookguard_zone1"),
      entry("rookguard_zone2"),
      entry("zone_1")
    ];
    const source = new EmbeddedMapSource(catalog);

    await source.load("rookguard_zone2");

    expect(catalog[0]!.load).not.toHaveBeenCalled();
    expect(catalog[1]!.load).toHaveBeenCalledOnce();
    expect(catalog[2]!.load).not.toHaveBeenCalled();

    await source.loadAll();
    expect(catalog[0]!.load).toHaveBeenCalledOnce();
    expect(catalog[1]!.load).toHaveBeenCalledTimes(2);
    expect(catalog[2]!.load).toHaveBeenCalledOnce();
  });
});

function entry(zoneId: string): MapCatalogEntry {
  return {
    zoneId,
    displayName: zoneId,
    load: vi.fn(async () => exampleMap(zoneId))
  };
}

function exampleMap(zoneId: string): GameplayMap {
  return {
    zoneId,
    width: 2,
    height: 2,
    originX: 0,
    originY: 0,
    tiles: [{ x: 0, y: 0, tileId: "grass", walkable: true }]
  };
}

function examplePlacements(): NPCPlacementSnapshotV1 {
  return {
    schemaVersion: 1,
    placements: [
      {
        placementId: "rookguard_crys_1",
        npcId: "rookguard_crys",
        zoneId: "rookguard_zone2",
        position: { x: 10, y: 1 }
      }
    ]
  };
}

function exampleMonsterLairs(): MonsterLairSnapshotV1 {
  return {
    schemaVersion: 1,
    lairs: [{
      lairId: "test_lair",
      zoneId: "rookguard_zone2",
      position: { x: 1, y: 1 },
      locations: [{
        locationId: "location_1",
        position: { x: 1, y: 1 },
        populations: [{
          populationId: "population_1",
          monsterId: "slime",
          respawnDelayMs: 10_000,
          spawnPoints: [{
            spawnPointId: "spawn_1",
            position: { x: 1, y: 1 }
          }]
        }]
      }]
    }]
  };
}
