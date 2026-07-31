import embeddedSnapshot from "./data/npc-placements.json";
import {
  cloneNPCPlacementSnapshot
} from "./canonicalizeNPCPlacements";
import type { NPCPlacementSnapshotV1 } from "./types";

export type NPCPlacementSource = {
  loadNPCPlacements(): Promise<NPCPlacementSnapshotV1>;
};

export class EmbeddedNPCPlacementSource implements NPCPlacementSource {
  async loadNPCPlacements() {
    return cloneNPCPlacementSnapshot(
      embeddedSnapshot as NPCPlacementSnapshotV1
    );
  }
}

