export type MapPosition = {
  x: number;
  y: number;
};

export type NPCPlacement = {
  placementId: string;
  npcId: string;
  zoneId: string;
  position: MapPosition;
};

export type NPCPlacementSnapshotV1 = {
  schemaVersion: 1;
  placements: NPCPlacement[];
};

export type NPCPlacementValidationIssue = {
  path: string;
  message: string;
  placementId?: string;
};

export type MonsterSpawnPoint = {
  spawnPointId: string;
  position: MapPosition;
};

export type MonsterPopulation = {
  populationId: string;
  monsterId: string;
  respawnDelayMs: number;
  spawnPoints: MonsterSpawnPoint[];
};

export type MonsterRespawnLocation = {
  locationId: string;
  position: MapPosition;
  populations: MonsterPopulation[];
};

export type MonsterLair = {
  lairId: string;
  zoneId: string;
  position: MapPosition;
  locations: MonsterRespawnLocation[];
};

export type MonsterLairSnapshotV1 = {
  schemaVersion: 1;
  lairs: MonsterLair[];
};

export type MonsterLairValidationIssue = {
  path: string;
  message: string;
  lairId?: string;
  locationId?: string;
  populationId?: string;
  spawnPointId?: string;
};

export type MonsterLairSelection = {
  lairId: string;
  locationId?: string;
  populationId?: string;
  spawnPointId?: string;
};

export type MonsterLairMapAction =
  | {
      kind: "set-lair-anchor";
      target: "composer" | "draft";
      selection?: MonsterLairSelection;
    }
  | {
      kind: "add-location";
      target: "composer" | "draft";
      selection?: MonsterLairSelection;
    }
  | {
      kind: "set-location-anchor";
      target: "composer" | "draft";
      selection: MonsterLairSelection;
    }
  | {
      kind: "add-spawn";
      target: "composer" | "draft";
      selection: MonsterLairSelection;
    }
  | {
      kind: "set-spawn-position";
      target: "composer" | "draft";
      selection: MonsterLairSelection;
    };

export type MapEditorMode = "terrain" | "npc" | "monster-lair";
