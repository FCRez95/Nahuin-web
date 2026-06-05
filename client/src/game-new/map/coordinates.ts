import { TILE_SIZE } from "../../game/constants";
import type { GameplayMap, Vec2 } from "../../shared/types";

export type WalkabilityIndex = Map<string, boolean>;

export function worldToStage(map: GameplayMap, position: Vec2): Vec2 {
  return {
    x: (position.x + 0.5) * TILE_SIZE,
    y: (map.height - position.y - 0.5) * TILE_SIZE
  };
}

export function stageToWorld(map: GameplayMap, position: Vec2): Vec2 {
  return {
    x: position.x / TILE_SIZE - 0.5,
    y: map.height - position.y / TILE_SIZE - 0.5
  };
}

export function setDisplayPosition(
  container: { position: { set: (x: number, y: number) => void } },
  map: GameplayMap,
  position: Vec2
) {
  const stagePosition = worldToStage(map, position);
  container.position.set(stagePosition.x, stagePosition.y);
}

export function createWalkabilityIndex(map: GameplayMap): WalkabilityIndex {
  const walkableByCell = new Map<string, boolean>();
  for (const tile of map.tiles) {
    walkableByCell.set(`${tile.x},${tile.y}`, tile.walkable);
  }

  return walkableByCell;
}

export function isWalkablePosition(
  walkabilityIndex: WalkabilityIndex,
  position: Vec2,
  radius: number
) {
  const points: Vec2[] = [
    position,
    { x: position.x + radius, y: position.y },
    { x: position.x - radius, y: position.y },
    { x: position.x, y: position.y + radius },
    { x: position.x, y: position.y - radius },
    { x: position.x + radius, y: position.y + radius },
    { x: position.x + radius, y: position.y - radius },
    { x: position.x - radius, y: position.y + radius },
    { x: position.x - radius, y: position.y - radius }
  ];

  return points.every((point) => {
    const cellX = Math.floor(point.x + 0.5);
    const cellY = Math.floor(point.y + 0.5);
    return walkabilityIndex.get(`${cellX},${cellY}`) === true;
  });
}

export function distance(a: Vec2, b: Vec2) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

export function clamp(value: number, min: number, max: number) {
  return Math.min(max, Math.max(min, value));
}
