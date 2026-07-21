import { MONSTER_RADIUS, PLAYER_RADIUS } from "../constants";
import type { GameplayMap, PlayerSnapshot, Vec2 } from "../../shared/types";
import {
  distance,
  isWalkablePosition,
  type WalkabilityIndex
} from "../map/coordinates";
import type { PlayerView } from "../entities/playerViews";
import type { MonsterView } from "../monsters/monsterViews";
import type { NPCView } from "../npcs/NPCSceneController";

export type PlayerMovementContext = {
  player: PlayerSnapshot;
  input: Vec2;
  deltaSeconds: number;
  map: GameplayMap;
  walkabilityIndex: WalkabilityIndex;
  monsters: Map<string, MonsterView>;
  players: Map<string, PlayerView>;
  npcs: Map<string, NPCView>;
};

export function nextPlayerPosition(context: PlayerMovementContext): Vec2 | undefined {
  const { player, input, deltaSeconds, map, walkabilityIndex, monsters, players, npcs } = context;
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

    if (isMovementBlockedByBody(
      player.position,
      position,
      monster.targetPosition,
      PLAYER_RADIUS + MONSTER_RADIUS
    )) {
      return undefined;
    }
  }

  for (const otherPlayer of players.values()) {
    if (otherPlayer.snapshot.currentHp <= 0) {
      continue;
    }

    if (isMovementBlockedByBody(
      player.position,
      position,
      otherPlayer.targetPosition,
      PLAYER_RADIUS * 2
    )) {
      return undefined;
    }
  }

  for (const npc of npcs.values()) {
    if (npc.snapshot.zoneId !== player.zoneId) {
      continue;
    }
    if (isMovementBlockedByBody(
      player.position,
      position,
      npc.snapshot.position,
      PLAYER_RADIUS + npc.snapshot.bodyRadius
    )) {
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
  const buffMovementSpeedPercent = activePlayerBuffMovementSpeedPercent(player);
  return levelAdjustedMovementSpeed *
    (1 + runningSpeedBonus) *
    (1 + buffMovementSpeedPercent / 100);
}

function activePlayerBuffMovementSpeedPercent(player: PlayerSnapshot) {
  const now = Date.now();
  return (player.activeEffects ?? []).reduce((total, effect) => {
    if (effect.effectType !== "buff") {
      return total;
    }
    if (effect.expiresAtUnix > 0 && now >= effect.expiresAtUnix) {
      return total;
    }
    return total + (effect.movementSpeedPercent ?? 0);
  }, 0);
}

function isMovementBlockedByBody(
  currentPosition: Vec2,
  nextPosition: Vec2,
  bodyPosition: Vec2,
  minDistance: number
) {
  const nextDistance = distance(nextPosition, bodyPosition);
  if (nextDistance >= minDistance) {
    return false;
  }

  const currentDistance = distance(currentPosition, bodyPosition);
  if (currentDistance < minDistance && nextDistance + 0.001 >= currentDistance) {
    return false;
  }

  return true;
}
