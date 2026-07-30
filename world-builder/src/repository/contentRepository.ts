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
};

export class FileContentRepository {
  private transactionSequence = 0;

  constructor(
    private readonly mapDirectory: string,
    private readonly registryPath: string,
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

  async saveAllChanges(
    inputMaps: readonly unknown[],
    inputRegistry?: unknown
  ): Promise<SaveRepositoryChangesResult> {
    if (inputMaps.length === 0 && inputRegistry === undefined) {
      throw new Error(
        "Save all changes requires a dirty map or registry draft."
      );
    }

    const maps = validateMaps(inputMaps);
    let registry: ContentRegistryV1 | undefined;
    if (inputRegistry !== undefined) {
      const baseline = await this.loadRegistry();
      registry = validateAndCanonicalizeContentRegistry(
        inputRegistry,
        baseline
      );
    }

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
      ...(registry ? { registry: structuredClone(registry) } : {})
    };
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
