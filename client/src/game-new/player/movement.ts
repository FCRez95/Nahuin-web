import { MONSTER_RADIUS, PLAYER_RADIUS } from "../../game/constants";
import type { GameplayMap, PlayerSnapshot, Vec2 } from "../../shared/types";
import type { SnapshotMonsterView } from "../entities/renderInitialSnapshot";
import {
  distance,
  isWalkablePosition,
  type WalkabilityIndex
} from "../map/coordinates";

export type PlayerMovementContext = {
  player: PlayerSnapshot;
  input: Vec2;
  deltaSeconds: number;
  map: GameplayMap;
  walkabilityIndex: WalkabilityIndex;
  monsters: Map<string, SnapshotMonsterView>;
};

export function nextPlayerPosition(context: PlayerMovementContext): Vec2 | undefined {
  const { player, input, deltaSeconds, map, walkabilityIndex, monsters } = context;
  if (input.x === 0 && input.y === 0) {
    return undefined;
  }

  const movementSpeed = finalMovementSpeed(player);
  const position = {
    x: player.position.x + input.x * movementSpeed * deltaSeconds,
    y: player.position.y + input.y * movementSpeed * deltaSeconds
  };

  if (!isWalkablePosition(walkabilityIndex, position, PLAYER_RADIUS)) {
    return undefined;
  }

  for (const monster of monsters.values()) {
    if (monster.snapshot.currentHp <= 0 || monster.snapshot.state === "dead") {
      continue;
    }

    if (distance(position, monster.targetPosition) < PLAYER_RADIUS + MONSTER_RADIUS) {
      return undefined;
    }
  }

  if (position.x < 0 || position.y < 0 || position.x >= map.width || position.y >= map.height) {
    return undefined;
  }

  return position;
}

export function finalMovementSpeed(player: PlayerSnapshot) {
  const levelBonus = Math.max(player.characterLevel.level - 1, 0);
  const levelMovementBonus = Math.min(levelBonus * 0.02, 1.5);
  const levelAdjustedMovementSpeed = player.stats.baseMovementSpeed + levelMovementBonus;
  const runningLevel = player.stats.skills?.running?.level ?? 0;
  const runningSpeedBonus = Math.min(runningLevel * 0.02, 1.5);
  return levelAdjustedMovementSpeed * (1 + runningSpeedBonus);
}
