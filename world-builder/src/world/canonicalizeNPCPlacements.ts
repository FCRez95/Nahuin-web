import type {
  NPCPlacement,
  NPCPlacementSnapshotV1
} from "./types";

export function canonicalizeNPCPlacementSnapshot(
  snapshot: NPCPlacementSnapshotV1
): NPCPlacementSnapshotV1 {
  return {
    schemaVersion: 1,
    placements: snapshot.placements
      .map(canonicalPlacement)
      .sort((left, right) =>
        left.placementId.localeCompare(right.placementId)
      )
  };
}

export function cloneNPCPlacementSnapshot(
  snapshot: NPCPlacementSnapshotV1
) {
  return canonicalizeNPCPlacementSnapshot(structuredClone(snapshot));
}

export function serializeNPCPlacementSnapshot(
  snapshot: NPCPlacementSnapshotV1
) {
  return `${JSON.stringify(canonicalizeNPCPlacementSnapshot(snapshot), null, 4)}\n`;
}

function canonicalPlacement(placement: NPCPlacement): NPCPlacement {
  return {
    placementId: placement.placementId,
    npcId: placement.npcId,
    zoneId: placement.zoneId,
    position: {
      x: placement.position.x,
      y: placement.position.y
    }
  };
}

