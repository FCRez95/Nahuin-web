import {
  mkdtemp,
  readdir,
  readFile,
  rename,
  rm,
  writeFile
} from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { GameplayMap, TerrainTileId } from "../maps/types";
import {
  FileMapRepository,
  MAP_REPOSITORY_ZONE_IDS,
  serializeRepositoryMap,
  type MapRepositoryFileOperations
} from "./mapRepository";

const temporaryDirectories: string[] = [];

afterEach(async () => {
  await Promise.all(
    temporaryDirectories.splice(0).map((directory) =>
      rm(directory, { recursive: true, force: true })
    )
  );
});

describe("FileMapRepository", () => {
  it("loads the exact repository maps from current disk contents", async () => {
    const directory = await createRepository();
    const repository = new FileMapRepository(directory);

    await writeFile(
      mapPath(directory, "rookguard_zone1"),
      serializeRepositoryMap(map("rookguard_zone1", "water", 7)),
      "utf8"
    );
    const loaded = await repository.loadAll();

    expect(loaded.map(({ zoneId }) => zoneId)).toEqual([
      ...MAP_REPOSITORY_ZONE_IDS
    ]);
    expect(loaded[0]).toMatchObject({
      width: 7,
      tiles: [{ x: 0, y: 0, tileId: "water", walkable: false }]
    });
  });

  it("saves only supplied dirty maps with deterministic source formatting", async () => {
    const directory = await createRepository();
    const repository = new FileMapRepository(directory);
    const untouchedPath = mapPath(directory, "rookguard_zone2");
    const untouchedBefore = await readFile(untouchedPath, "utf8");
    const changed = map("rookguard_zone1", "sand", 8);
    changed.tiles.push({
      x: 2,
      y: 1,
      tileId: "stone",
      walkable: false
    });
    changed.tiles.reverse();

    const saved = await repository.saveAll([changed]);
    const savedText = await readFile(
      mapPath(directory, "rookguard_zone1"),
      "utf8"
    );

    expect(saved).toEqual([
      {
        ...changed,
        tiles: [
          { x: 0, y: 0, tileId: "sand", walkable: true },
          { x: 2, y: 1, tileId: "stone", walkable: false }
        ]
      }
    ]);
    expect(savedText).toBe(serializeRepositoryMap(changed));
    expect(savedText).toContain('\n    "zoneId": "rookguard_zone1"');
    expect(savedText.endsWith("\n")).toBe(true);
    expect(savedText.endsWith("\n\n")).toBe(false);
    expect(await readFile(untouchedPath, "utf8")).toBe(untouchedBefore);
  });

  it("validates the complete batch before replacing any source file", async () => {
    const directory = await createRepository();
    const repository = new FileMapRepository(directory);
    const before = await snapshotFiles(directory);
    const malformed = map("rookguard_zone2", "water");
    malformed.tiles[0]!.walkable = "yes" as unknown as boolean;

    await expect(
      repository.saveAll([
        map("rookguard_zone1", "sand"),
        malformed
      ])
    ).rejects.toThrow(/must be a boolean/);

    expect(await snapshotFiles(directory)).toEqual(before);
  });

  it("rolls back already replaced files when a later replacement fails", async () => {
    const directory = await createRepository();
    const before = await snapshotFiles(directory);
    const operations: MapRepositoryFileOperations = {
      readFile,
      writeFile,
      rm,
      rename: vi.fn(async (source, destination) => {
        if (
          String(source).includes("rookguard_zone2.json.save-") &&
          String(source).endsWith(".tmp")
        ) {
          throw new Error("injected second-map replacement failure");
        }
        await rename(source, destination);
      }) as typeof rename
    };
    const repository = new FileMapRepository(directory, operations);

    await expect(
      repository.saveAll([
        map("rookguard_zone1", "water"),
        map("rookguard_zone2", "sand")
      ])
    ).rejects.toThrow("injected second-map replacement failure");

    expect(await snapshotFiles(directory)).toEqual(before);
    expect((await readdir(directory)).sort()).toEqual(
      MAP_REPOSITORY_ZONE_IDS.map((zoneId) => `${zoneId}.json`).sort()
    );
  });

  it("rejects empty, duplicate, and unknown save targets", async () => {
    const directory = await createRepository();
    const repository = new FileMapRepository(directory);

    await expect(repository.saveAll([])).rejects.toThrow(/at least one/);
    await expect(
      repository.saveAll([
        map("rookguard_zone1", "grass"),
        map("rookguard_zone1", "water")
      ])
    ).rejects.toThrow(/duplicate map/);
    await expect(
      repository.saveAll([map("unknown_zone", "grass")])
    ).rejects.toThrow(/Unknown World Builder repository map/);
  });
});

describe("serializeRepositoryMap", () => {
  it("emits fixed map and tile property order sorted by y then x", () => {
    const input = map("zone_1", "grass");
    input.tiles.push({
      x: 1,
      y: 0,
      tileId: "water",
      walkable: false
    });
    input.tiles.reverse();

    const parsed = JSON.parse(serializeRepositoryMap(input)) as GameplayMap;

    expect(Object.keys(parsed)).toEqual([
      "zoneId",
      "width",
      "height",
      "originX",
      "originY",
      "tiles"
    ]);
    expect(parsed.tiles.map(({ x, y }) => [x, y])).toEqual([
      [0, 0],
      [1, 0]
    ]);
    expect(Object.keys(parsed.tiles[0]!)).toEqual([
      "x",
      "y",
      "tileId",
      "walkable"
    ]);
  });
});

async function createRepository() {
  const directory = await mkdtemp(join(tmpdir(), "nahuin-map-repository-"));
  temporaryDirectories.push(directory);
  await Promise.all(
    MAP_REPOSITORY_ZONE_IDS.map((zoneId, index) =>
      writeFile(
        mapPath(directory, zoneId),
        serializeRepositoryMap(
          map(zoneId, index === 0 ? "grass" : index === 1 ? "stone" : "sand")
        ),
        "utf8"
      )
    )
  );
  return directory;
}

async function snapshotFiles(directory: string) {
  return Promise.all(
    MAP_REPOSITORY_ZONE_IDS.map((zoneId) =>
      readFile(mapPath(directory, zoneId), "utf8")
    )
  );
}

function mapPath(directory: string, zoneId: string) {
  return join(directory, `${zoneId}.json`);
}

function map(
  zoneId: string,
  tileId: TerrainTileId,
  width = 4
): GameplayMap {
  return {
    zoneId,
    width,
    height: 3,
    originX: 0,
    originY: 0,
    tiles: [
      {
        x: 0,
        y: 0,
        tileId,
        walkable: tileId !== "stone" && tileId !== "water"
      }
    ]
  };
}
