import {
  readFile,
  rename,
  rm,
  writeFile
} from "node:fs/promises";
import { join } from "node:path";
import type { GameplayMap } from "../maps/types";
import {
  MAP_REPOSITORY_ZONE_IDS,
  serializeRepositoryMap
} from "./mapRepository";
import {
  serializeContentRegistry
} from "../registry/canonicalizeRegistry";
import type { ContentRegistryV1 } from "../registry/types";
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
import {
  validateAndCanonicalizeNPCPlacementSnapshot
} from "../world/validateNPCPlacements";
import {
  validateAndCanonicalizeMonsterLairSnapshot
} from "../world/validateMonsterLairs";
import type { SavedWorldContentV2 } from "../bundle/savedWorldContent";

export type RepositoryFileOperations = {
  readFile: typeof readFile;
  writeFile: typeof writeFile;
  rename: typeof rename;
  rm: typeof rm;
};

const defaultFileOperations: RepositoryFileOperations = {
  readFile,
  writeFile,
  rename,
  rm
};

export type SaveRepositoryChangesResult = {
  maps: GameplayMap[];
  registry?: ContentRegistryV1;
  npcPlacements?: NPCPlacementSnapshotV1;
  monsterLairs?: MonsterLairSnapshotV1;
};

export class FileContentRepository {
  private transactionSequence = 0;

  constructor(
    private readonly mapDirectory: string,
    private readonly registryPath: string,
    private readonly npcPlacementsPath: string,
    private readonly monsterLairsPath: string,
    private readonly fileOperations: RepositoryFileOperations =
      defaultFileOperations
  ) {}

  async loadRegistry() {
    const contents = await this.fileOperations.readFile(
      this.registryPath,
      "utf8"
    );
    let input: unknown;
    try {
      input = JSON.parse(contents);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      throw new Error(`Content registry contains invalid JSON: ${message}`);
    }
    return validateAndCanonicalizeContentRegistry(input);
  }

  async loadNPCPlacements(
    maps?: readonly GameplayMap[],
    registry?: ContentRegistryV1,
    monsterLairs?: MonsterLairSnapshotV1
  ) {
    const contents = await this.fileOperations.readFile(
      this.npcPlacementsPath,
      "utf8"
    );
    let input: unknown;
    try {
      input = JSON.parse(contents);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      throw new Error(
        `NPC placement snapshot contains invalid JSON: ${message}`
      );
    }
    return validateAndCanonicalizeNPCPlacementSnapshot(input, {
      maps: maps ?? (await this.loadAllMaps()),
      registry: registry ?? (await this.loadRegistry()),
      ...(monsterLairs ? { monsterLairs } : {})
    });
  }

  async loadMonsterLairs(
    maps?: readonly GameplayMap[],
    registry?: ContentRegistryV1,
    npcPlacements?: NPCPlacementSnapshotV1
  ) {
    const contents = await this.fileOperations.readFile(
      this.monsterLairsPath,
      "utf8"
    );
    let input: unknown;
    try {
      input = JSON.parse(contents);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      throw new Error(
        `Monster lair snapshot contains invalid JSON: ${message}`
      );
    }
    const prospectiveMaps = maps ?? (await this.loadAllMaps());
    const prospectiveRegistry = registry ?? (await this.loadRegistry());
    const prospectiveNPCPlacements = npcPlacements ??
      (await this.loadNPCPlacements(prospectiveMaps, prospectiveRegistry));
    return validateAndCanonicalizeMonsterLairSnapshot(input, {
      maps: prospectiveMaps,
      registry: prospectiveRegistry,
      npcPlacements: prospectiveNPCPlacements
    });
  }

  async loadAllContent(): Promise<SavedWorldContentV2> {
    const maps = await this.loadAllMaps();
    const registry = await this.loadRegistry();
    const placementsWithoutLairs = await this.loadNPCPlacements(
      maps,
      registry
    );
    const monsterLairs = await this.loadMonsterLairs(
      maps,
      registry,
      placementsWithoutLairs
    );
    const npcPlacements =
      validateAndCanonicalizeNPCPlacementSnapshot(
        placementsWithoutLairs,
        {
          maps,
          registry,
          monsterLairs
        }
      );

    return {
      maps,
      registry,
      npcPlacements,
      monsterLairs
    };
  }

  async saveAllChanges(
    inputMaps: readonly unknown[],
    inputRegistry?: unknown,
    inputNPCPlacements?: unknown,
    inputMonsterLairs?: unknown
  ): Promise<SaveRepositoryChangesResult> {
    if (
      inputMaps.length === 0 &&
      inputRegistry === undefined &&
      inputNPCPlacements === undefined &&
      inputMonsterLairs === undefined
    ) {
      throw new Error(
        "Save all changes requires a dirty map, registry, NPC placement, or monster lair draft."
      );
    }

    const maps = validateMaps(inputMaps);
    const prospectiveMaps = await this.loadAllMaps();
    const prospectiveByZone = new Map(
      prospectiveMaps.map((map) => [map.zoneId, map])
    );
    maps.forEach((map) => prospectiveByZone.set(map.zoneId, map));

    const baselineRegistry = await this.loadRegistry();
    let registry: ContentRegistryV1 | undefined;
    if (inputRegistry !== undefined) {
      registry = validateAndCanonicalizeContentRegistry(
        inputRegistry,
        baselineRegistry
      );
    }
    const prospectiveRegistry = registry ?? baselineRegistry;
    const prospectiveMapList = [...prospectiveByZone.values()].sort(
      (left, right) => left.zoneId.localeCompare(right.zoneId)
    );
    let npcPlacements: NPCPlacementSnapshotV1 | undefined;
    let prospectiveNPCPlacements: NPCPlacementSnapshotV1;
    if (inputNPCPlacements !== undefined) {
      npcPlacements = validateAndCanonicalizeNPCPlacementSnapshot(
        inputNPCPlacements,
        {
          maps: prospectiveMapList,
          registry: prospectiveRegistry
        }
      );
      prospectiveNPCPlacements = npcPlacements;
    } else {
      prospectiveNPCPlacements = await this.loadNPCPlacements(
        prospectiveMapList,
        prospectiveRegistry
      );
    }
    let monsterLairs: MonsterLairSnapshotV1 | undefined;
    let prospectiveMonsterLairs: MonsterLairSnapshotV1;
    if (inputMonsterLairs !== undefined) {
      monsterLairs = validateAndCanonicalizeMonsterLairSnapshot(
        inputMonsterLairs,
        {
          maps: prospectiveMapList,
          registry: prospectiveRegistry,
          npcPlacements: prospectiveNPCPlacements
        }
      );
      prospectiveMonsterLairs = monsterLairs;
    } else {
      prospectiveMonsterLairs = await this.loadMonsterLairs(
        prospectiveMapList,
        prospectiveRegistry,
        prospectiveNPCPlacements
      );
    }
    prospectiveNPCPlacements =
      validateAndCanonicalizeNPCPlacementSnapshot(
        prospectiveNPCPlacements,
        {
          maps: prospectiveMapList,
          registry: prospectiveRegistry,
          monsterLairs: prospectiveMonsterLairs
        }
      );

    const transactionId = `${Date.now()}-${this.transactionSequence++}`;
    const entries: StagedEntry[] = maps.map((map) => {
      const target = join(this.mapDirectory, `${map.zoneId}.json`);
      return {
        target,
        temporary: `${target}.save-${transactionId}.tmp`,
        backup: `${target}.save-${transactionId}.bak`,
        contents: serializeRepositoryMap(map)
      };
    });
    if (registry) {
      entries.push({
        target: this.registryPath,
        temporary: `${this.registryPath}.save-${transactionId}.tmp`,
        backup: `${this.registryPath}.save-${transactionId}.bak`,
        contents: serializeContentRegistry(registry)
      });
    }
    if (npcPlacements) {
      entries.push({
        target: this.npcPlacementsPath,
        temporary: `${this.npcPlacementsPath}.save-${transactionId}.tmp`,
        backup: `${this.npcPlacementsPath}.save-${transactionId}.bak`,
        contents: serializeNPCPlacementSnapshot(npcPlacements)
      });
    }
    if (monsterLairs) {
      entries.push({
        target: this.monsterLairsPath,
        temporary: `${this.monsterLairsPath}.save-${transactionId}.tmp`,
        backup: `${this.monsterLairsPath}.save-${transactionId}.bak`,
        contents: serializeMonsterLairSnapshot(monsterLairs)
      });
    }

    try {
      await Promise.all(
        entries.map((entry) =>
          this.fileOperations.writeFile(
            entry.temporary,
            entry.contents,
            "utf8"
          )
        )
      );
    } catch (error) {
      await this.removeTransactionFiles(entries);
      throw error;
    }

    const committed: StagedEntry[] = [];
    let backupOnly: StagedEntry | undefined;
    try {
      for (const entry of entries) {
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
          entries.map((entry) =>
            this.fileOperations.rm(entry.temporary, { force: true })
          )
        );
        throw new AggregateError(
          [error, ...rollbackErrors],
          "Content save failed and repository rollback was incomplete."
        );
      }
      await this.removeTransactionFiles(entries);
      throw error;
    }

    await Promise.allSettled(
      entries.map((entry) =>
        this.fileOperations.rm(entry.backup, { force: true })
      )
    );
    return {
      maps: maps.map((map) => structuredClone(map)),
      ...(registry ? { registry: structuredClone(registry) } : {}),
      ...(npcPlacements
        ? { npcPlacements: structuredClone(npcPlacements) }
        : {}),
      ...(monsterLairs
        ? { monsterLairs: structuredClone(monsterLairs) }
        : {})
    };
  }

  private async loadAllMaps() {
    return Promise.all(
      MAP_REPOSITORY_ZONE_IDS.map(async (zoneId) => {
        const contents = await this.fileOperations.readFile(
          join(this.mapDirectory, `${zoneId}.json`),
          "utf8"
        );
        let input: unknown;
        try {
          input = JSON.parse(contents);
        } catch (error) {
          const message =
            error instanceof Error ? error.message : String(error);
          throw new Error(
            `Repository map "${zoneId}" contains invalid JSON: ${message}`
          );
        }
        return JSON.parse(serializeRepositoryMap(input)) as GameplayMap;
      })
    );
  }

  private async removeTransactionFiles(entries: readonly StagedEntry[]) {
    await Promise.allSettled(
      entries.flatMap((entry) => [
        this.fileOperations.rm(entry.temporary, { force: true }),
        this.fileOperations.rm(entry.backup, { force: true })
      ])
    );
  }
}

type StagedEntry = {
  target: string;
  temporary: string;
  backup: string;
  contents: string;
};

function validateMaps(inputMaps: readonly unknown[]) {
  const seen = new Set<string>();
  return inputMaps
    .map((input) => {
      const serialized = serializeRepositoryMap(input);
      const map = JSON.parse(serialized) as GameplayMap;
      if (
        !(MAP_REPOSITORY_ZONE_IDS as readonly string[]).includes(map.zoneId)
      ) {
        throw new Error(
          `Unknown World Builder repository map "${map.zoneId}".`
        );
      }
      if (seen.has(map.zoneId)) {
        throw new Error(`Save contains duplicate map "${map.zoneId}".`);
      }
      seen.add(map.zoneId);
      return map;
    })
    .sort((left, right) => left.zoneId.localeCompare(right.zoneId));
}
