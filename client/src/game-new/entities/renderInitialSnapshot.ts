import { Container, Graphics, Text } from "pixi.js";
import { MONSTER_RADIUS, PLAYER_RADIUS, TILE_SIZE } from "../../game/constants";
import type {
  GameplayMap,
  MonsterSnapshot,
  PlayerSnapshot,
  WorldSnapshotMessage
} from "../../shared/types";
import { setDisplayPosition } from "../map/coordinates";

export type PlayerView = {
  container: Container;
  snapshot: PlayerSnapshot;
};

export type SnapshotMonsterView = {
  container: Container;
  snapshot: MonsterSnapshot;
  targetPosition: { x: number; y: number };
};

export type SnapshotViews = {
  player?: PlayerView;
  monsters: Map<string, SnapshotMonsterView>;
};

export function renderInitialSnapshot(
  entityLayer: Container,
  map: GameplayMap,
  snapshot: WorldSnapshotMessage["payload"]
): SnapshotViews {
  clearLayer(entityLayer);

  const views: SnapshotViews = {
    monsters: new Map()
  };

  if (snapshot.player) {
    views.player = renderPlayer(entityLayer, map, snapshot.player);
  }

  for (const monster of snapshot.monsters) {
    const view = renderMonster(entityLayer, map, monster);
    if (view) {
      views.monsters.set(monster.monsterId, view);
    }
  }

  return views;
}

function renderPlayer(
  entityLayer: Container,
  map: GameplayMap,
  player: PlayerSnapshot
): PlayerView {
  const container = new Container();
  const body = new Graphics()
    .circle(0, 0, TILE_SIZE * PLAYER_RADIUS)
    .fill(0x2dd4bf)
    .stroke({ color: 0x042f2e, width: 3 });

  const label = createLabel(`${player.name} L${player.characterLevel.level}`, "#e0f2fe");
  label.y = -TILE_SIZE * 0.42;

  container.addChild(body, label);
  setDisplayPosition(container, map, player.position);
  entityLayer.addChild(container);
  return {
    container,
    snapshot: player
  };
}

function renderMonster(
  entityLayer: Container,
  map: GameplayMap,
  monster: MonsterSnapshot
): SnapshotMonsterView | undefined {
  if (monster.currentHp <= 0 || monster.state === "dead") {
    return undefined;
  }

  const container = new Container();
  const body = new Graphics()
    .circle(0, 0, TILE_SIZE * MONSTER_RADIUS)
    .fill(monsterColor(monster.monsterType))
    .stroke({ color: 0x111827, width: 3 });

  const hpBack = new Graphics()
    .roundRect(-20, -31, 40, 5, 2)
    .fill(0x1f2937)
    .stroke({ color: 0x020617, width: 1 });
  const hpFillWidth = monster.maxHp > 0
    ? Math.max(0, Math.min(monster.currentHp / monster.maxHp, 1)) * 40
    : 0;
  const hpFill = new Graphics()
    .roundRect(-20, -31, hpFillWidth, 5, 2)
    .fill(0xef4444);

  container.addChild(body, hpBack, hpFill);
  setDisplayPosition(container, map, monster.position);
  entityLayer.addChild(container);
  return {
    container,
    snapshot: monster,
    targetPosition: { ...monster.position }
  };
}

function clearLayer(layer: Container) {
  const children = layer.removeChildren();
  for (const child of children) {
    child.destroy({ children: true });
  }
}

function createLabel(text: string, fill: string) {
  const label = new Text({
    text,
    style: {
      fill,
      fontSize: 13,
      fontWeight: "700",
      stroke: { color: "#082f49", width: 3 }
    }
  });
  label.anchor.set(0.5, 1);
  return label;
}

function monsterColor(monsterType: string) {
  switch (monsterType) {
    case "slime":
      return 0x84cc16;
    case "wolf":
      return 0x94a3b8;
    default:
      return 0xf97316;
  }
}
