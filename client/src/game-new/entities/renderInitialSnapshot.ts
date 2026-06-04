import { Container, Graphics, Text } from "pixi.js";
import { PLAYER_RADIUS, TILE_SIZE } from "../../game/constants";
import type {
  GameplayMap,
  PlayerSnapshot,
  WorldSnapshotMessage
} from "../../shared/types";
import { setDisplayPosition } from "../map/coordinates";
import { createMonsterView, type MonsterView } from "../monsters/monsterViews";

export type PlayerView = {
  container: Container;
  snapshot: PlayerSnapshot;
};

export type SnapshotViews = {
  player?: PlayerView;
  monsters: Map<string, MonsterView>;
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
    const view = createMonsterView(entityLayer, map, monster);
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
