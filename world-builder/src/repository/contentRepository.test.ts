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
  validateAndCanonicalizeContentRegistry
} from "../registry/validateRegistry";
import {
  serializeNPCPlacementSnapshot
} from "../world/canonicalizeNPCPlacements";
import type {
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
  it("loads the current saved registry and writes maps plus registry atomically", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath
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

  it("rejects changed top-level membership before replacing any file", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath
    );
    const registry = await repository.loadRegistry();
    registry.items.pop();

    await expect(
      repository.saveAllChanges([map("rookguard_zone1", "water")], registry)
    ).rejects.toThrow(/missing item|preserve the existing item membership/);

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
      operations
    );
    const registry = await repository.loadRegistry();
    registry.npcs[0]!.name = "Would have changed";
    const placements = await repository.loadNPCPlacements();
    placements.placements[0]!.position = { x: 2, y: 2 };

    await expect(
      repository.saveAllChanges(
        [map("rookguard_zone1", "water")],
        registry,
        placements
      )
    ).rejects.toThrow("injected placement replacement failure");

    expect(await snapshotRepository(fixture)).toEqual(before);
  });

  it("allows registry-only saves and rejects an empty change request", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath
    );
    const registry = await repository.loadRegistry();
    registry.items[0]!.description = "Changed description";

    const result = await repository.saveAllChanges([], registry);

    expect(result.maps).toEqual([]);
    expect(result.registry?.items[0]!.description).toBe("Changed description");
    await expect(repository.saveAllChanges([])).rejects.toThrow(
      /requires a dirty map, registry, or NPC placement draft/
    );
  });

  it("loads and writes placement-only changes deterministically", async () => {
    const fixture = await createRepository();
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath
    );
    const placements = await repository.loadNPCPlacements();
    placements.placements.push({
      placementId: "rookguard_crys_2",
      npcId: "rookguard_crys",
      zoneId: "rookguard_zone2",
      position: { x: 2, y: 2 }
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

  it("rejects a prospective map change that invalidates saved placements", async () => {
    const fixture = await createRepository();
    const before = await snapshotRepository(fixture);
    const repository = new FileContentRepository(
      fixture.mapDirectory,
      fixture.registryPath,
      fixture.npcPlacementsPath
    );

    await expect(
      repository.saveAllChanges([
        map("rookguard_zone2", "water")
      ])
    ).rejects.toThrow(/does not fit entirely on serialized walkable terrain/);

    expect(await snapshotRepository(fixture)).toEqual(before);
  });
});

async function createRepository() {
  const directory = await mkdtemp(join(tmpdir(), "nahuin-content-repository-"));
  temporaryDirectories.push(directory);
  const mapDirectory = join(directory, "maps");
  const registryPath = join(directory, "registry.json");
  const npcPlacementsPath = join(directory, "npc-placements.json");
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
  return {
    directory,
    mapDirectory,
    registryPath,
    npcPlacementsPath
  };
}

async function snapshotRepository(fixture: Awaited<ReturnType<typeof createRepository>>) {
  return Promise.all([
    readFile(join(fixture.mapDirectory, "rookguard_zone1.json"), "utf8"),
    readFile(join(fixture.mapDirectory, "rookguard_zone2.json"), "utf8"),
    readFile(join(fixture.mapDirectory, "zone_1.json"), "utf8"),
    readFile(fixture.registryPath, "utf8"),
    readFile(fixture.npcPlacementsPath, "utf8")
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
