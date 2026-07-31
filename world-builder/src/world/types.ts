export type NPCPlacement = {
  placementId: string;
  npcId: string;
  zoneId: string;
  position: {
    x: number;
    y: number;
  };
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

export type MapEditorMode = "terrain" | "npc";

