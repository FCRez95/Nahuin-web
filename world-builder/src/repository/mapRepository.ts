import {
  readFile,
  rename,
  rm,
  writeFile
} from "node:fs/promises";
import { join } from "node:path";
import type { GameplayMap, MapTile } from "../maps/types";
import { validateGameplayMap } from "../maps/validateMap";

export const MAP_REPOSITORY_ZONE_IDS = [
  "rookguard_zone1",
  "rookguard_zone2",
  "zone_1"
] as const;

export type MapRepositoryZoneId =
  (typeof MAP_REPOSITORY_ZONE_IDS)[number];

export type MapRepositoryFileOperations = {
  readFile: typeof readFile;
  writeFile: typeof writeFile;
  rename: typeof rename;
  rm: typeof rm;
};

const defaultFileOperations: MapRepositoryFileOperations = {
  readFile,
  writeFile,
  rename,
  rm
};

export class FileMapRepository {
  private transactionSequence = 0;

  constructor(
    private readonly mapDirectory: string,
    private readonly fileOperations: MapRepositoryFileOperations =
      defaultFileOperations
  ) {}

  async load(zoneId: string): Promise<GameplayMap> {
    assertRepositoryZoneId(zoneId);
    const contents = await this.fileOperations.readFile(
      this.pathFor(zoneId),
      "utf8"
    );
    let input: unknown;
    try {
      input = JSON.parse(contents);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      throw new Error(`Map "${zoneId}" contains invalid JSON: ${message}`);
    }
    return canonicalizeRepositoryMap(input, zoneId);
  }

  async loadAll(): Promise<GameplayMap[]> {
    return Promise.all(
      MAP_REPOSITORY_ZONE_IDS.map((zoneId) => this.load(zoneId))
    );
  }

  async saveAll(inputMaps: readonly unknown[]): Promise<GameplayMap[]> {
    if (inputMaps.length === 0) {
      throw new Error("Save all changes requires at least one dirty map.");
    }

    const maps = validateSaveMaps(inputMaps);
    const transactionId = `${Date.now()}-${this.transactionSequence++}`;
    const staged = maps.map((map) => ({
      map,
      target: this.pathFor(map.zoneId),
      temporary: this.pathFor(map.zoneId, `.save-${transactionId}.tmp`),
      backup: this.pathFor(map.zoneId, `.save-${transactionId}.bak`)
    }));

    try {
      await Promise.all(
        staged.map((entry) =>
          this.fileOperations.writeFile(
            entry.temporary,
            serializeRepositoryMap(entry.map),
            "utf8"
          )
        )
      );
    } catch (error) {
      await this.removeTransactionFiles(staged);
      throw error;
    }

    const committed: typeof staged = [];
    let backupOnly: (typeof staged)[number] | undefined;
    try {
      for (const entry of staged) {
        await this.fileOperations.rename(entry.target, entry.backup);
        backupOnly = entry;
        await this.fileOperations.rename(entry.temporary, entry.target);
        committed.push(entry);
        backupOnly = undefined;
      }
    } catch (error) {
      const rollbackErrors: unknown[] = [];
      if (backupOnly) {
        try {
          await this.fileOperations.rename(
            backupOnly.backup,
            backupOnly.target
          );
        } catch (rollbackError) {
          rollbackErrors.push(rollbackError);
        }
      }
      for (const entry of committed.reverse()) {
        try {
          await this.fileOperations.rm(entry.target, { force: true });
          await this.fileOperations.rename(entry.backup, entry.target);
        } catch (rollbackError) {
          rollbackErrors.push(rollbackError);
        }
      }
      if (rollbackErrors.length > 0) {
        await Promise.allSettled(
          staged.map((entry) =>
            this.fileOperations.rm(entry.temporary, { force: true })
          )
        );
        throw new AggregateError(
          [error, ...rollbackErrors],
          "Map save failed and repository rollback was incomplete."
        );
      }
      await this.removeTransactionFiles(staged);
      throw error;
    }

    await Promise.allSettled(
      staged.map((entry) =>
        this.fileOperations.rm(entry.backup, { force: true })
      )
    );
    return maps.map(cloneGameplayMap);
  }

  private pathFor(zoneId: string, suffix = "") {
    assertRepositoryZoneId(zoneId);
    return join(this.mapDirectory, `${zoneId}.json${suffix}`);
  }

  private async removeTransactionFiles(
    entries: readonly {
      temporary: string;
      backup: string;
    }[]
  ) {
    await Promise.allSettled(
      entries.flatMap((entry) => [
        this.fileOperations.rm(entry.temporary, { force: true }),
        this.fileOperations.rm(entry.backup, { force: true })
      ])
    );
  }
}

export function serializeRepositoryMap(input: unknown): string {
  const zoneId = readZoneId(input);
  const map = canonicalizeRepositoryMap(input, zoneId);
  return `${JSON.stringify(map, null, 4)}\n`;
}

export function isRepositoryZoneId(
  zoneId: string
): zoneId is MapRepositoryZoneId {
  return (MAP_REPOSITORY_ZONE_IDS as readonly string[]).includes(zoneId);
}

function validateSaveMaps(inputMaps: readonly unknown[]) {
  const seen = new Set<string>();
  const maps = inputMaps.map((input) => {
    const zoneId = readZoneId(input);
    assertRepositoryZoneId(zoneId);
    if (seen.has(zoneId)) {
      throw new Error(`Save contains duplicate map "${zoneId}".`);
    }
    seen.add(zoneId);
    return canonicalizeRepositoryMap(input, zoneId);
  });
  return maps.sort(compareMaps);
}

function canonicalizeRepositoryMap(
  input: unknown,
  expectedZoneId: string
): GameplayMap {
  const map = validateGameplayMap(input, expectedZoneId);
  return {
    zoneId: map.zoneId,
    width: map.width,
    height: map.height,
    originX: map.originX,
    originY: map.originY,
    tiles: map.tiles.map(canonicalTile).sort(compareTiles)
  };
}

function canonicalTile(tile: MapTile): MapTile {
  return {
    x: tile.x,
    y: tile.y,
    tileId: tile.tileId,
    walkable: tile.walkable
  };
}

function cloneGameplayMap(map: GameplayMap): GameplayMap {
  return {
    zoneId: map.zoneId,
    width: map.width,
    height: map.height,
    originX: map.originX,
    originY: map.originY,
    tiles: map.tiles.map(canonicalTile)
  };
}

function compareMaps(left: GameplayMap, right: GameplayMap) {
  return left.zoneId < right.zoneId ? -1 : left.zoneId > right.zoneId ? 1 : 0;
}

function compareTiles(left: MapTile, right: MapTile) {
  return left.y - right.y || left.x - right.x;
}

function assertRepositoryZoneId(
  zoneId: string
): asserts zoneId is MapRepositoryZoneId {
  if (!isRepositoryZoneId(zoneId)) {
    throw new Error(`Unknown World Builder repository map "${zoneId}".`);
  }
}

function readZoneId(input: unknown) {
  if (typeof input !== "object" || input === null || Array.isArray(input)) {
    throw new Error("Saved map must be a JSON object.");
  }
  const zoneId = (input as Record<string, unknown>).zoneId;
  if (typeof zoneId !== "string" || zoneId === "") {
    throw new Error("Saved map zoneId must be a non-empty string.");
  }
  return zoneId;
}
