import { Container } from "pixi.js";
import type {
  GameplayMap,
  WorldSnapshotMessage
} from "../../shared/types";
import { createMonsterView, type MonsterView } from "../monsters/monsterViews";
import { createPlayerView, type PlayerView } from "./playerViews";

export type SnapshotViews = {
  player?: PlayerView;
  players: Map<string, PlayerView>;
  monsters: Map<string, MonsterView>;
};

export function renderInitialSnapshot(
  entityLayer: Container,
  map: GameplayMap,
  snapshot: WorldSnapshotMessage["payload"]
): SnapshotViews {
  clearLayer(entityLayer);

  const views: SnapshotViews = {
    players: new Map(),
    monsters: new Map()
  };

  views.player = createPlayerView(entityLayer, map, {
    ...snapshot.player,
    position: { ...snapshot.player.position }
  }, "local");

  for (const player of snapshot.players) {
    if (player.playerId === snapshot.player.playerId) {
      continue;
    }

    const view = createPlayerView(entityLayer, map, player, "remote");
    views.players.set(player.playerId, view);
  }

  for (const monster of snapshot.monsters) {
    const view = createMonsterView(entityLayer, map, monster);
    if (view) {
      views.monsters.set(monster.monsterId, view);
    }
  }

  return views;
}

function clearLayer(layer: Container) {
  const children = layer.removeChildren();
  for (const child of children) {
    child.destroy({ children: true });
  }
}
