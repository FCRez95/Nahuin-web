import { Container, Graphics, Text } from "pixi.js";
import { INTERPOLATION_DURATION, PLAYER_RADIUS, TILE_SIZE } from "../constants";
import type {
  GameplayMap,
  LocalPlayerState,
  PublicPlayerState,
  Vec2
} from "../../shared/types";
import { setDisplayPosition } from "../map/coordinates";

export type PlayerViewRole = "local" | "remote";
export type PlayerRenderState = LocalPlayerState | PublicPlayerState;

export type PlayerView = {
  container: Container;
  label: Text;
  snapshot: PlayerRenderState;
  startPosition: Vec2;
  targetPosition: Vec2;
  interpolationTimer: number;
  isInterpolating: boolean;
};

export function createPlayerView(
  entityLayer: Container,
  map: GameplayMap,
  player: PlayerRenderState,
  role: PlayerViewRole
): PlayerView {
  const container = new Container();
  const body = new Graphics()
    .circle(0, 0, TILE_SIZE * PLAYER_RADIUS)
    .fill(role === "local" ? 0x2dd4bf : 0x60a5fa)
    .stroke({ color: role === "local" ? 0x042f2e : 0x172554, width: 3 });

  const label = createLabel(
    `${player.name} L${player.level}`,
    role === "local" ? "#e0f2fe" : "#dbeafe"
  );
  label.visible = role !== "local";
  label.y = -TILE_SIZE * 0.42;

  container.addChild(body, label);
  setDisplayPosition(container, map, player.position);
  entityLayer.addChild(container);

  return {
    container,
    label,
    snapshot: player,
    startPosition: { ...player.position },
    targetPosition: { ...player.position },
    interpolationTimer: 0,
    isInterpolating: false
  };
}

export function updatePlayerViewForSnapshot(
  view: PlayerView,
  map: GameplayMap,
  snapshot: PlayerRenderState
) {
  view.snapshot = snapshot;
  if (view.label.visible) {
    view.label.text = `${snapshot.name} L${snapshot.level}`;
  }
  view.startPosition = currentPlayerWorldPosition(map, view);
  view.targetPosition = { ...snapshot.position };
  view.interpolationTimer = 0;
  view.isInterpolating = distance(view.startPosition, view.targetPosition) > 0.001;
}

export function updatePlayerViewMetadata(
  view: PlayerView,
  snapshot: PlayerRenderState
) {
  view.snapshot = snapshot;
  if (view.label.visible) {
    view.label.text = `${snapshot.name} L${snapshot.level}`;
  }
}

export function updatePlayerInterpolation(
  view: PlayerView,
  map: GameplayMap,
  deltaSeconds: number
) {
  if (!view.isInterpolating) {
    return;
  }

  view.interpolationTimer += deltaSeconds;
  const t = Math.min(view.interpolationTimer / INTERPOLATION_DURATION, 1);
  const position = {
    x: lerp(view.startPosition.x, view.targetPosition.x, t),
    y: lerp(view.startPosition.y, view.targetPosition.y, t)
  };
  setDisplayPosition(view.container, map, position);

  if (t >= 1) {
    view.isInterpolating = false;
  }
}

export function setPlayerViewPosition(view: PlayerView, map: GameplayMap, position: Vec2) {
  view.snapshot.position = position;
  view.startPosition = { ...position };
  view.targetPosition = { ...position };
  view.interpolationTimer = 0;
  view.isInterpolating = false;
  setDisplayPosition(view.container, map, position);
}

export function setPlayerViewVitals(view: PlayerView, currentHp: number, maxHp: number) {
  if ("alive" in view.snapshot) {
    view.snapshot.alive = currentHp > 0 && maxHp > 0;
  }
}

export function removePlayerView(view: PlayerView) {
  view.container.destroy({ children: true });
}

function currentPlayerWorldPosition(map: GameplayMap, view: PlayerView): Vec2 {
  return {
    x: view.container.x / TILE_SIZE - 0.5,
    y: map.height - view.container.y / TILE_SIZE - 0.5
  };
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

function distance(a: Vec2, b: Vec2) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

function lerp(a: number, b: number, t: number) {
  return a + (b - a) * t;
}
