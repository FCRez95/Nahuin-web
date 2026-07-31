import type { MapCatalogEntry } from "./catalog";
import type { GameplayMap } from "./types";
import { validateGameplayMap } from "./validateMap";
import type {
  ContentRegistryV1
} from "../registry/types";
import {
  validateAndCanonicalizeContentRegistry
} from "../registry/validateRegistry";
import type { RegistrySource } from "../registry/registrySource";
import type {
  MonsterLairSnapshotV1,
  NPCPlacementSnapshotV1
} from "../world/types";
import type {
  NPCPlacementSource
} from "../world/npcPlacementSource";
import {
  parseNPCPlacementSnapshot
} from "../world/validateNPCPlacements";
import type {
  MonsterLairSource
} from "../world/monsterLairSource";
import {
  parseMonsterLairSnapshot
} from "../world/validateMonsterLairs";

const MAPS_ENDPOINT = "/__world-builder/maps";
const REGISTRY_ENDPOINT = "/__world-builder/registry";
const NPC_PLACEMENTS_ENDPOINT = "/__world-builder/npc-placements";
const MONSTER_LAIRS_ENDPOINT = "/__world-builder/monster-lairs";
const CONTENT_ENDPOINT = "/__world-builder/content";

export type MapSource = {
  load: (zoneId: string) => Promise<GameplayMap>;
  loadAll: () => Promise<GameplayMap[]>;
};

export type WritableMapRepository = MapSource & {
  saveAll: (maps: readonly GameplayMap[]) => Promise<GameplayMap[]>;
};

export type SaveRepositoryChangesRequest = {
  maps: GameplayMap[];
  registry?: ContentRegistryV1;
  npcPlacements?: NPCPlacementSnapshotV1;
  monsterLairs?: MonsterLairSnapshotV1;
};

export type SaveRepositoryChangesResponse = {
  maps: GameplayMap[];
  registry?: ContentRegistryV1;
  npcPlacements?: NPCPlacementSnapshotV1;
  monsterLairs?: MonsterLairSnapshotV1;
};

export type WritableContentRepository = MapSource &
  RegistrySource &
  NPCPlacementSource &
  MonsterLairSource & {
    saveAllChanges(
      changes: SaveRepositoryChangesRequest
    ): Promise<SaveRepositoryChangesResponse>;
  };

export type SaveMapsRequest = {
  maps: GameplayMap[];
};

export type SaveMapsResponse = {
  maps: GameplayMap[];
};

export class DevelopmentMapRepository
  implements
    WritableMapRepository,
    WritableContentRepository,
    NPCPlacementSource,
    MonsterLairSource
{
  async load(zoneId: string) {
    const response = await requestJson<{ map: unknown }>(
      `${MAPS_ENDPOINT}/${encodeURIComponent(zoneId)}`
    );
    return validateGameplayMap(response.map, zoneId);
  }

  async loadAll() {
    const response = await requestJson<{ maps: unknown[] }>(MAPS_ENDPOINT);
    if (!Array.isArray(response.maps)) {
      throw new Error("Map repository response must contain a maps array.");
    }
    return response.maps.map((map, index) => {
      const zoneId = readZoneId(map, `repository map ${index}`);
      return validateGameplayMap(map, zoneId);
    });
  }

  async saveAll(maps: readonly GameplayMap[]) {
    const body: SaveMapsRequest = {
      maps: maps.map(cloneGameplayMap)
    };
    const response = await requestJson<SaveMapsResponse>(MAPS_ENDPOINT, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
    if (!Array.isArray(response.maps)) {
      throw new Error("Map save response must contain a maps array.");
    }
    return response.maps.map((map, index) => {
      const zoneId = readZoneId(map, `saved map ${index}`);
      return validateGameplayMap(map, zoneId);
    });
  }

  async loadRegistry() {
    const response = await requestJson<{ registry: unknown }>(
      REGISTRY_ENDPOINT
    );
    return validateAndCanonicalizeContentRegistry(response.registry);
  }

  async loadNPCPlacements() {
    const response = await requestJson<{ npcPlacements: unknown }>(
      NPC_PLACEMENTS_ENDPOINT
    );
    return parseNPCPlacementSnapshot(response.npcPlacements);
  }

  async loadMonsterLairs() {
    const response = await requestJson<{ monsterLairs: unknown }>(
      MONSTER_LAIRS_ENDPOINT
    );
    return parseMonsterLairSnapshot(response.monsterLairs);
  }

  async saveAllChanges(changes: SaveRepositoryChangesRequest) {
    const body: SaveRepositoryChangesRequest = {
      maps: changes.maps.map(cloneGameplayMap),
      ...(changes.registry
        ? {
            registry: validateAndCanonicalizeContentRegistry(
              changes.registry
            )
          }
        : {}),
      ...(changes.npcPlacements
        ? {
            npcPlacements: parseNPCPlacementSnapshot(
              changes.npcPlacements
            )
          }
        : {}),
      ...(changes.monsterLairs
        ? {
            monsterLairs: parseMonsterLairSnapshot(
              changes.monsterLairs
            )
          }
        : {})
    };
    const response = await requestJson<SaveRepositoryChangesResponse>(
      CONTENT_ENDPOINT,
      {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body)
      }
    );
    if (!Array.isArray(response.maps)) {
      throw new Error("Content save response must contain a maps array.");
    }
    return {
      maps: response.maps.map((map, index) => {
        const zoneId = readZoneId(map, `saved map ${index}`);
        return validateGameplayMap(map, zoneId);
      }),
      ...(response.registry
        ? {
            registry: validateAndCanonicalizeContentRegistry(
              response.registry
            )
          }
        : {}),
      ...(response.npcPlacements
        ? {
            npcPlacements: parseNPCPlacementSnapshot(
              response.npcPlacements
            )
          }
        : {}),
      ...(response.monsterLairs
        ? {
            monsterLairs: parseMonsterLairSnapshot(
              response.monsterLairs
            )
          }
        : {})
    };
  }
}

export class EmbeddedMapSource implements MapSource {
  constructor(private readonly catalog: readonly MapCatalogEntry[]) {}

  async load(zoneId: string) {
    const entry = this.catalog.find((candidate) => candidate.zoneId === zoneId);
    if (!entry) {
      throw new Error(`Unknown embedded map "${zoneId}".`);
    }
    return cloneGameplayMap(await entry.load());
  }

  async loadAll() {
    return Promise.all(
      this.catalog.map(async (entry) => cloneGameplayMap(await entry.load()))
    );
  }
}

async function requestJson<T>(
  input: string,
  init: RequestInit = {}
): Promise<T> {
  const response = await fetch(input, {
    ...init,
    cache: "no-store"
  });
  const body = (await response.json().catch(() => undefined)) as
    | { error?: unknown }
    | undefined;
  if (!response.ok) {
    const detail =
      typeof body?.error === "string"
        ? body.error
        : `${response.status} ${response.statusText}`;
    throw new Error(`World Builder repository request failed: ${detail}`);
  }
  return body as T;
}

function readZoneId(input: unknown, label: string) {
  if (typeof input !== "object" || input === null || Array.isArray(input)) {
    throw new Error(`${label} must be an object.`);
  }
  const zoneId = (input as Record<string, unknown>).zoneId;
  if (typeof zoneId !== "string" || zoneId === "") {
    throw new Error(`${label} must declare a zoneId.`);
  }
  return zoneId;
}

function cloneGameplayMap(map: GameplayMap): GameplayMap {
  return {
    zoneId: map.zoneId,
    width: map.width,
    height: map.height,
    originX: map.originX,
    originY: map.originY,
    tiles: map.tiles.map((tile) => ({ ...tile }))
  };
}
