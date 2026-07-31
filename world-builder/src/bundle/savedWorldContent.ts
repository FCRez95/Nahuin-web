import type { GameplayMap } from "../maps/types";
import type { ContentRegistryV1 } from "../registry/types";
import {
  validateAndCanonicalizeContentRegistry
} from "../registry/validateRegistry";
import type {
  MonsterLairSnapshotV1,
  NPCPlacementSnapshotV1
} from "../world/types";
import {
  validateAndCanonicalizeMonsterLairSnapshot
} from "../world/validateMonsterLairs";
import {
  validateAndCanonicalizeNPCPlacementSnapshot
} from "../world/validateNPCPlacements";
import { validateAndCanonicalizeWorldMaps } from "./worldBundle";

export type SavedWorldContentV2 = {
  maps: GameplayMap[];
  registry: ContentRegistryV1;
  npcPlacements: NPCPlacementSnapshotV1;
  monsterLairs: MonsterLairSnapshotV1;
};

export type WorldContentSource = {
  loadAllContent(): Promise<SavedWorldContentV2>;
};

export function validateAndCanonicalizeSavedWorldContent(
  input: unknown
): SavedWorldContentV2 {
  const record = readRecord(input);
  if (!Array.isArray(record.maps)) {
    throw new Error("Saved world content must contain a maps array.");
  }

  const maps = validateAndCanonicalizeWorldMaps(record.maps);
  const registry = validateAndCanonicalizeContentRegistry(record.registry);
  const placementsWithoutLairs =
    validateAndCanonicalizeNPCPlacementSnapshot(record.npcPlacements, {
      maps,
      registry
    });
  const monsterLairs = validateAndCanonicalizeMonsterLairSnapshot(
    record.monsterLairs,
    {
      maps,
      registry,
      npcPlacements: placementsWithoutLairs
    }
  );
  const npcPlacements = validateAndCanonicalizeNPCPlacementSnapshot(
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

export function cloneSavedWorldContent(
  content: SavedWorldContentV2
): SavedWorldContentV2 {
  return structuredClone(content);
}

function readRecord(input: unknown): Record<string, unknown> {
  if (typeof input !== "object" || input === null || Array.isArray(input)) {
    throw new Error("Saved world content must be a JSON object.");
  }
  return input as Record<string, unknown>;
}
