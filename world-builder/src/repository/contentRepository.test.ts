import {
  mkdir,
  mkdtemp,
  readFile,
  rename,
  rm,
  writeFile
} from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import snapshot from "../registry/data/registry.json";
import {
  serializeContentRegistry
} from "../registry/canonicalizeRegistry";
import {
  createDefaultItem,
  createDefaultMonster
} from "../registry/membership";
import {
  validateAndCanonicalizeContentRegistry
} from "../registry/validateRegistry";
import {
  serializeNPCPlacementSnapshot
} from "../world/canonicalizeNPCPlacements";
import {
  serializeMonsterLairSnapshot
} from "../world/canonicalizeMonsterLairs";
import type {
  MonsterLairSnapshotV1,
  NPCPlacementSnapshotV1
} from "../world/types";
import type { GameplayMap } from "../maps/types";
import { serializeRepositoryMap } from "./mapRepository";
import {
  FileContentRepository,
  type RepositoryFileOperations
} from "./contentRepository";

const temporaryDirectories: string[] = [];

afterEach(async () => {
  await Promise.all(
    temporaryDirectories.splice(0).map((directory) =>
      rm(directory, { recursive: true, force: true })
    )
  );
});

describe("FileContentRepository", () => {
  it("loads one canonical, cross-validated complete world", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );

    const content = await repository.loadAllContent();

    expect(content.maps.map(({ zoneId }) => zoneId)).toEqual([
      "rookguard_zone1",
      "rookguard_zone2",
      "zone_1"
    ]);
    expect(content.registry.npcs).toHaveLength(10);
    expect(content.npcPlacements.placements).toHaveLength(1);
    expect(content.monsterLairs.lairs).toHaveLength(1);
  });

  it("loads the current saved registry and writes maps plus registry atomically", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const loaded = await repository.loadRegistry();
    expect(loaded.npcs).toHaveLength(10);

    loaded.npcs[0]!.name = "Saved NPC name";
    const changedMap = map("rookguard_zone1", "water");
    const saved = await repository.saveAllChanges([changedMap], loaded);

    expect(saved.maps).toEqual([changedMap]);
    expect(saved.registry?.npcs[0]!.name).toBe("Saved NPC name");
    expect(await readFile(fixture.registryPath, "utf8")).toBe(
      serializeContentRegistry(loaded)
    );
    expect(
      await readFile(join(fixture.mapDirectory, "rookguard_zone1.json"), "utf8")
    ).toBe(serializeRepositoryMap(changedMap));
  });

  it("continues to reject changed fixed NPC membership before replacing any file", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const registry = await repository.loadRegistry();
    registry.npcs.pop();

    await expect(
      repository.saveAllChanges([map("rookguard_zone1", "water")], registry)
    ).rejects.toThrow(/missing NPC|preserve the existing NPC membership/);

    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("persists item and monster membership additions and removals", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const registry = await repository.loadRegistry();
    const item = createDefaultItem({
      itemId: "repository_test_item",
      itemKind: "ingredient"
    });
    item.name = "Repository Test Item";
    item.description = "Created by an isolated repository fixture.";
    registry.items.push(item);
    registry.monsters.push(createDefaultMonster("repository_test_monster"));
    registry.monsterLootTables.push({
      monsterId: "repository_test_monster",
      entries: []
    });

    const created = await repository.saveAllChanges([], registry);
    expect(
      created.registry?.items.some(
        ({ itemId }) => itemId === item.itemId
      )
    ).toBe(true);
    expect(
      created.registry?.monsters.some(
        ({ monsterId }) => monsterId === "repository_test_monster"
      )
    ).toBe(true);

    const afterCreate = await repository.loadRegistry();
    afterCreate.items = afterCreate.items.filter(
      ({ itemId }) => itemId !== item.itemId
    );
    afterCreate.monsters = afterCreate.monsters.filter(
      ({ monsterId }) => monsterId !== "repository_test_monster"
    );
    afterCreate.monsterLootTables =
      afterCreate.monsterLootTables.filter(
        ({ monsterId }) => monsterId !== "repository_test_monster"
      );
    const deleted = await repository.saveAllChanges([], afterCreate);

    expect(
      deleted.registry?.items.some(
        ({ itemId }) => itemId === item.itemId
      )
    ).toBe(false);
    expect(
      deleted.registry?.monsters.some(
        ({ monsterId }) => monsterId === "repository_test_monster"
      )
    ).toBe(false);
    expect(await readFile(fixture.registryPath, "utf8")).toBe(
      serializeContentRegistry(afterCreate)
    );
  });

  it("blocks monster deletion while a saved lair references it", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const registry = await repository.loadRegistry();
    registry.monsters = registry.monsters.filter(
      ({ monsterId }) => monsterId !== "slime"
    );
    registry.monsterLootTables =
      registry.monsterLootTables.filter(
        ({ monsterId }) => monsterId !== "slime"
      );

    await expect(
      repository.saveAllChanges([], registry)
    ).rejects.toThrow(/missing monster definition/);
    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("rolls back an already replaced map when registry replacement fails", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const operations: RepositoryFileOperations = {
      readFile,
      writeFile,
      rm,
      rename: vi.fn(async (source, destination) => {
        if (
          String(source).includes("registry.json.save-") &&
          String(source).endsWith(".tmp")
        ) {
          throw new Error("injected registry replacement failure");
        }
        await rename(source, destination);
      }) as typeof rename
    };
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath,
      operations
    );
    const registry = await repository.loadRegistry();
    registry.npcs[0]!.name = "Would have changed";

    await expect(
      repository.saveAllChanges([map("rookguard_zone1", "water")], registry)
    ).rejects.toThrow("injected registry replacement failure");

    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("rolls back maps, registry, and placements when the final replacement fails", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const operations: RepositoryFileOperations = {
      readFile,
      writeFile,
      rm,
      rename: vi.fn(async (source, destination) => {
        if (
          String(source).includes("npc-placements.json.save-") &&
          String(source).endsWith(".tmp")
        ) {
          throw new Error("injected placement replacement failure");
        }
        await rename(source, destination);
      }) as typeof rename
    };
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath,
      operations
    );
    const registry = await repository.loadRegistry();
    registry.npcs[0]!.name = "Would have changed";
    const placements = await repository.loadNPCPlacements();
    placements.placements[0]!.position = { x: 1, y: 2 };

    await expect(
      repository.saveAllChanges(
        [map("rookguard_zone1", "water")],
        registry,
        placements
      )
    ).rejects.toThrow("injected placement replacement failure");

    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("rolls back maps, registry, placements, and lairs when lair replacement fails", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const operations: RepositoryFileOperations = {
      readFile,
      writeFile,
      rm,
      rename: vi.fn(async (source, destination) => {
        if (
          String(source).includes("monster-lairs.json.save-") &&
          String(source).endsWith(".tmp")
        ) {
          throw new Error("injected lair replacement failure");
        }
        await rename(source, destination);
      }) as typeof rename
    };
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath,
      operations
    );
    const registry = await repository.loadRegistry();
    registry.npcs[0]!.name = "Would have changed";
    const placements = await repository.loadNPCPlacements();
    placements.placements[0]!.position = { x: 1, y: 2 };
    const lairs = await repository.loadMonsterLairs();
    lairs.lairs[0]!.position = { x: 3, y: 3 };

    await expect(
      repository.saveAllChanges(
        [map("rookguard_zone1", "water")],
        registry,
        placements,
        lairs
      )
    ).rejects.toThrow("injected lair replacement failure");

    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("allows registry-only saves and rejects an empty change request", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const registry = await repository.loadRegistry();
    registry.items[0]!.description = "Changed description";

    const result = await repository.saveAllChanges([], registry);

    expect(result.maps).toEqual([]);
    expect(result.registry?.items[0]!.description).toBe("Changed description");
    await expect(repository.saveAllChanges([])).rejects.toThrow(
      /requires a dirty map, registry, NPC placement, or monster lair draft/
    );
  });

  it("loads and writes placement-only changes deterministically", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const placements = await repository.loadNPCPlacements();
    placements.placements.push({
      placementId: "rookguard_crys_2",
      npcId: "rookguard_crys",
      zoneId: "rookguard_zone2",
      position: { x: 3, y: 3 }
    });

    const saved = await repository.saveAllChanges(
      [],
      undefined,
      placements
    );

    expect(saved.maps).toEqual([]);
    expect(saved.npcPlacements?.placements).toHaveLength(2);
    expect(await readFile(fixture.npcPlacementsPath, "utf8")).toBe(
      serializeNPCPlacementSnapshot(placements)
    );
  });

  it("loads and writes monster-lair-only changes deterministically", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const lairs = await repository.loadMonsterLairs();
    lairs.lairs[0]!.position = { x: 3, y: 3 };

    const saved = await repository.saveAllChanges(
      [],
      undefined,
      undefined,
      lairs
    );

    expect(saved.maps).toEqual([]);
    expect(saved.monsterLairs?.lairs[0]!.position).toEqual({ x: 3, y: 3 });
    expect(await readFile(fixture.monsterLairsPath, "utf8")).toBe(
      serializeMonsterLairSnapshot(lairs)
    );
  });

  it("rejects a prospective map change that invalidates saved placements", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );

    await expect(
      repository.saveAllChanges([
        map("rookguard_zone2", "water")
      ])
    ).rejects.toThrow(/does not fit entirely on serialized walkable terrain/);

    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("rejects prospective NPC and lair collisions before replacing files", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath,
      fixture.monsterLairsPath
    );
    const placements = await repository.loadNPCPlacements();
    placements.placements[0]!.position = { x: 2, y: 2 };
    await expect(
      repository.saveAllChanges([], undefined, placements)
    ).rejects.toThrow(/Overlaps (monster spawn|NPC placement)/);

    const lairs = await repository.loadMonsterLairs();
    lairs.lairs[0]!.locations[0]!.populations[0]!.spawnPoints[0]!.position =
      { x: 1, y: 1 };
    await expect(
      repository.saveAllChanges([], undefined, undefined, lairs)
    ).rejects.toThrow(/Overlaps NPC placement/);
    expect(await snapshotRepository(fixture)).toEqual(before);
  });
});

async function createRepository() {
  const directory = await mkdtemp(join(tmpdir(), "nahuin-content-repository-"));
  temporaryDirectories.push(directory);
  const mapDirectory = join(directory, "maps");
  const registryPath = join(directory, "registry.json");
  const npcPlacementsPath = join(directory, "npc-placements.json");
  const monsterLairsPath = join(directory, "monster-lairs.json");
  await mkdir(mapDirectory);
  for (const zoneId of [
    "rookguard_zone1",
    "rookguard_zone2",
    "zone_1"
  ]) {
    await writeFile(
      join(mapDirectory, `${zoneId}.json`),
      serializeRepositoryMap(map(zoneId, "grass")),
      "utf8"
    );
  }
  await writeFile(
    registryPath,
    serializeContentRegistry(validateAndCanonicalizeContentRegistry(snapshot)),
    "utf8"
  );
  await writeFile(
    npcPlacementsPath,
    serializeNPCPlacementSnapshot(fixturePlacements()),
    "utf8"
  );
  await writeFile(
    monsterLairsPath,
    serializeMonsterLairSnapshot(fixtureMonsterLairs()),
    "utf8"
  );
  return {
    directory,
    mapDirectory,
    registryPath,
    npcPlacementsPath,
    monsterLairsPath
  };
}

async function snapshotRepository(fixture: Awaited<ReturnType<typeof createRepository>>) {
  return Promise.all([
    readFile(join(fixture.mapDirectory, "rookguard_zone1.json"), "utf8"),
    readFile(join(fixture.mapDirectory, "rookguard_zone2.json"), "utf8"),
    readFile(join(fixture.mapDirectory, "zone_1.json"), "utf8"),
    readFile(fixture.registryPath, "utf8"),
    readFile(fixture.npcPlacementsPath, "utf8"),
    readFile(fixture.monsterLairsPath, "utf8")
  ]);
}

function map(zoneId: string, tileId: "grass" | "water"): GameplayMap {
  return {
    zoneId,
    width: 4,
    height: 4,
    originX: 0,
    originY: 0,
    tiles: Array.from({ length: 16 }, (_, index) => ({
      x: index % 4,
      y: Math.floor(index / 4),
      tileId,
      walkable: tileId === "grass"
    }))
  };
}

function fixturePlacements(): NPCPlacementSnapshotV1 {
  return {
    schemaVersion: 1,
    placements: [
      {
        placementId: "rookguard_crys_1",
        npcId: "rookguard_crys",
        zoneId: "rookguard_zone2",
        position: { x: 1, y: 1 }
      }
    ]
  };
}

function fixtureMonsterLairs(): MonsterLairSnapshotV1 {
  return {
    schemaVersion: 1,
    lairs: [{
      lairId: "test_lair",
      zoneId: "rookguard_zone2",
      position: { x: 2, y: 2 },
      locations: [{
        locationId: "test_location",
        position: { x: 2, y: 2 },
        populations: [{
          populationId: "slime_population",
          monsterId: "slime",
          respawnDelayMs: 10_000,
          spawnPoints: [{
            spawnPointId: "spawn_1",
            position: { x: 2, y: 2 }
          }]
        }]
      }]
    }]
  };
}
