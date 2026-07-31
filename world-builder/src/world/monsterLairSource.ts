import embeddedSnapshot from "./data/monster-lairs.json";
import {
  cloneMonsterLairSnapshot
} from "./canonicalizeMonsterLairs";
import type { MonsterLairSnapshotV1 } from "./types";

export type MonsterLairSource = {
  loadMonsterLairs(): Promise<MonsterLairSnapshotV1>;
};

export class EmbeddedMonsterLairSource implements MonsterLairSource {
  async loadMonsterLairs() {
    return cloneMonsterLairSnapshot(
      embeddedSnapshot as MonsterLairSnapshotV1
    );
  }
}
