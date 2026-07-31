import type { GameplayMap } from "../maps/types";
import type { ContentRegistryV1 } from "../registry/types";
import type {
  MonsterLairSnapshotV1,
  NPCPlacementSnapshotV1
} from "../world/types";
import {
  validateAndCanonicalizeSavedWorldContent,
  type SavedWorldContentV2
} from "./savedWorldContent";
import { sha256Hex, type Sha256Hex } from "./worldBundle";

const SHA256_PATTERN = /^[0-9a-f]{64}$/;

export const COMPLETE_WORLD_BUNDLE_SCHEMA_VERSION = 2 as const;

export type WorldBundleV2 = {
  schemaVersion: typeof COMPLETE_WORLD_BUNDLE_SCHEMA_VERSION;
  revision: string;
  checksum: string;
  maps: GameplayMap[];
  registry: ContentRegistryV1;
  npcPlacements: NPCPlacementSnapshotV1;
  monsterLairs: MonsterLairSnapshotV1;
};

export type WorldBundleContentSummary = {
  mapCount: number;
  tileCount: number;
  npcDefinitionCount: number;
  itemDefinitionCount: number;
  monsterDefinitionCount: number;
  questDefinitionCount: number;
  npcPlacementCount: number;
  monsterLairCount: number;
  respawnLocationCount: number;
  monsterPopulationCount: number;
  spawnPointCount: number;
};

export type CompleteWorldBundleArtifact = {
  bundle: WorldBundleV2;
  canonicalPayload: string;
  json: string;
  filename: string;
  summary: WorldBundleContentSummary;
};

export async function createCompleteWorldBundle(
  input: unknown,
  hash: Sha256Hex = sha256Hex
): Promise<CompleteWorldBundleArtifact> {
  const content = validateAndCanonicalizeSavedWorldContent(input);
  const checksumPayload = canonicalChecksumPayload(content);
  const canonicalPayload = JSON.stringify(checksumPayload);
  const digest = (await hash(canonicalPayload)).toLowerCase();
  if (!SHA256_PATTERN.test(digest)) {
    throw new Error("SHA-256 hashing returned an invalid digest.");
  }

  const contentId = digest.slice(0, 12);
  const bundle: WorldBundleV2 = {
    schemaVersion: COMPLETE_WORLD_BUNDLE_SCHEMA_VERSION,
    revision: `world-${contentId}`,
    checksum: `sha256:${digest}`,
    maps: content.maps,
    registry: content.registry,
    npcPlacements: content.npcPlacements,
    monsterLairs: content.monsterLairs
  };

  return {
    bundle,
    canonicalPayload,
    json: `${JSON.stringify(bundle, null, 2)}\n`,
    filename: `nahuin-world-${contentId}.json`,
    summary: summarizeWorldContent(content)
  };
}

export function canonicalChecksumPayload(
  content: SavedWorldContentV2
): {
  schemaVersion: typeof COMPLETE_WORLD_BUNDLE_SCHEMA_VERSION;
  maps: GameplayMap[];
  registry: ContentRegistryV1;
  npcPlacements: NPCPlacementSnapshotV1;
  monsterLairs: MonsterLairSnapshotV1;
} {
  return {
    schemaVersion: COMPLETE_WORLD_BUNDLE_SCHEMA_VERSION,
    maps: content.maps,
    registry: content.registry,
    npcPlacements: content.npcPlacements,
    monsterLairs: content.monsterLairs
  };
}

export function summarizeWorldContent(
  content: SavedWorldContentV2
): WorldBundleContentSummary {
  let respawnLocationCount = 0;
  let monsterPopulationCount = 0;
  let spawnPointCount = 0;
  for (const lair of content.monsterLairs.lairs) {
    respawnLocationCount += lair.locations.length;
    for (const location of lair.locations) {
      monsterPopulationCount += location.populations.length;
      for (const population of location.populations) {
        spawnPointCount += population.spawnPoints.length;
      }
    }
  }

  return {
    mapCount: content.maps.length,
    tileCount: content.maps.reduce(
      (total, map) => total + map.tiles.length,
      0
    ),
    npcDefinitionCount: content.registry.npcs.length,
    itemDefinitionCount: content.registry.items.length,
    monsterDefinitionCount: content.registry.monsters.length,
    questDefinitionCount: content.registry.quests.length,
    npcPlacementCount: content.npcPlacements.placements.length,
    monsterLairCount: content.monsterLairs.lairs.length,
    respawnLocationCount,
    monsterPopulationCount,
    spawnPointCount
  };
}
