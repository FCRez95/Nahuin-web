import type { Container } from "pixi.js";
import type { AuthoritativeMonsterState, GameplayMap } from "../../shared/types";
import {
  createMonsterView,
  isDeadMonster,
  removeMonsterView,
  updateMonsterInterpolation,
  updateMonsterViewForSnapshot,
  type MonsterView
} from "./monsterViews";

export type MonsterControllerOptions = {
  entityLayer: Container;
  map: GameplayMap;
  monsters: Map<string, MonsterView>;
};

export class MonsterController {
  constructor(private readonly options: MonsterControllerOptions) {}

  replace(monsters: Map<string, MonsterView>) {
    this.options.monsters = monsters;
  }

  applyUpserts(snapshots: AuthoritativeMonsterState[]) {
    for (const snapshot of snapshots) {
      const monster = this.options.monsters.get(snapshot.monsterId);

      if (isDeadMonster(snapshot)) {
        if (monster) {
          removeMonsterView(monster);
          this.options.monsters.delete(snapshot.monsterId);
        }
        continue;
      }

      if (!monster) {
        const spawned = createMonsterView(this.options.entityLayer, this.options.map, snapshot);
        if (spawned) {
          this.options.monsters.set(snapshot.monsterId, spawned);
        }
        continue;
      }

      updateMonsterViewForSnapshot(monster, this.options.map, snapshot);
    }
  }

  remove(monsterId: string) {
    const monster = this.options.monsters.get(monsterId);
    if (!monster) {
      return false;
    }
    removeMonsterView(monster);
    this.options.monsters.delete(monsterId);
    return true;
  }

  tick(deltaSeconds: number) {
    for (const monster of this.options.monsters.values()) {
      updateMonsterInterpolation(monster, this.options.map, deltaSeconds);
    }
  }

  monsters() {
    return this.options.monsters;
  }
}
