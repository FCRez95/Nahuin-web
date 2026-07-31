import type { GameplayMap } from "../maps/types";
import type { ContentRegistryV1 } from "../registry/types";
import {
  canonicalizeNPCPlacementSnapshot
} from "./canonicalizeNPCPlacements";
import type {
  NPCPlacement,
  NPCPlacementSnapshotV1,
  NPCPlacementValidationIssue,
  MonsterLairSnapshotV1
} from "./types";

const IDENTIFIER = /^[a-z0-9]+(?:_[a-z0-9]+)*$/;

export type NPCPlacementValidationContext = {
  maps: readonly GameplayMap[];
  registry: ContentRegistryV1;
  monsterLairs?: MonsterLairSnapshotV1;
};

export function parseNPCPlacementSnapshot(
  input: unknown
): NPCPlacementSnapshotV1 {
  if (!isRecord(input) || input.schemaVersion !== 1) {
    throw new Error("NPC placement snapshot must declare schemaVersion 1.");
  }
  if (!Array.isArray(input.placements)) {
    throw new Error("NPC placement snapshot must contain a placements array.");
  }
  const placements = input.placements.map((rawPlacement, index) => {
    if (!isRecord(rawPlacement) || !isRecord(rawPlacement.position)) {
      throw new Error(`NPC placement ${index} must be an object with a position.`);
    }
    return {
      placementId: rawPlacement.placementId,
      npcId: rawPlacement.npcId,
      zoneId: rawPlacement.zoneId,
      position: {
        x: rawPlacement.position.x,
        y: rawPlacement.position.y
      }
    } as NPCPlacement;
  });
  return canonicalizeNPCPlacementSnapshot({
    schemaVersion: 1,
    placements
  });
}

export function validateAndCanonicalizeNPCPlacementSnapshot(
  input: unknown,
  context: NPCPlacementValidationContext
): NPCPlacementSnapshotV1 {
  const issues = validateNPCPlacementSnapshot(input, context);
  if (issues.length > 0) {
    const first = issues[0]!;
    const remaining = issues.length - 1;
    throw new Error(
      `NPC placement validation failed at ${first.path}: ${first.message}${
        remaining > 0
          ? ` (${remaining} more ${remaining === 1 ? "issue" : "issues"})`
          : ""
      }`
    );
  }
  return canonicalizeNPCPlacementSnapshot(
    input as NPCPlacementSnapshotV1
  );
}

export function validateNPCPlacementSnapshot(
  input: unknown,
  context: NPCPlacementValidationContext
): NPCPlacementValidationIssue[] {
  if (!isRecord(input)) {
    return [
      {
        path: "npcPlacements",
        message: "NPC placement snapshot must be an object."
      }
    ];
  }
  const issues: NPCPlacementValidationIssue[] = [];
  if (input.schemaVersion !== 1) {
    issue(issues, "schemaVersion", "Schema version must be 1.");
  }
  if (!Array.isArray(input.placements)) {
    issue(issues, "placements", "Placements must be an array.");
    return issues;
  }

  const mapByZone = new Map(context.maps.map((map) => [map.zoneId, map]));
  const npcById = new Map(
    context.registry.npcs.map((npc) => [npc.npcId, npc])
  );
  const seenIds = new Set<string>();
  const validPlacements: Array<{
    placement: NPCPlacement;
    index: number;
    bodyRadius: number;
  }> = [];

  input.placements.forEach((rawPlacement, index) => {
    const path = `placements[${index}]`;
    if (!isRecord(rawPlacement)) {
      issue(issues, path, "Placement must be an object.");
      return;
    }
    const placementId =
      typeof rawPlacement.placementId === "string"
        ? rawPlacement.placementId
        : undefined;
    identifier(
      issues,
      `${path}.placementId`,
      rawPlacement.placementId,
      placementId
    );
    if (placementId) {
      if (seenIds.has(placementId)) {
        issue(
          issues,
          `${path}.placementId`,
          `Placement ID "${placementId}" is duplicated.`,
          placementId
        );
      }
      seenIds.add(placementId);
    }
    identifier(
      issues,
      `${path}.npcId`,
      rawPlacement.npcId,
      placementId
    );
    identifier(
      issues,
      `${path}.zoneId`,
      rawPlacement.zoneId,
      placementId
    );
    if (!isRecord(rawPlacement.position)) {
      issue(
        issues,
        `${path}.position`,
        "Position must be an object.",
        placementId
      );
      return;
    }
    integerCoordinate(
      issues,
      `${path}.position.x`,
      rawPlacement.position.x,
      placementId
    );
    integerCoordinate(
      issues,
      `${path}.position.y`,
      rawPlacement.position.y,
      placementId
    );

    const npc =
      typeof rawPlacement.npcId === "string"
        ? npcById.get(rawPlacement.npcId)
        : undefined;
    if (!npc) {
      issue(
        issues,
        `${path}.npcId`,
        "References a missing NPC definition.",
        placementId
      );
    }
    const gameplayMap =
      typeof rawPlacement.zoneId === "string"
        ? mapByZone.get(rawPlacement.zoneId)
        : undefined;
    if (!gameplayMap) {
      issue(
        issues,
        `${path}.zoneId`,
        "References a missing gameplay map.",
        placementId
      );
    }
    if (
      !placementId ||
      !npc ||
      !gameplayMap ||
      !Number.isSafeInteger(rawPlacement.position.x) ||
      !Number.isSafeInteger(rawPlacement.position.y)
    ) {
      return;
    }
    const placement = rawPlacement as unknown as NPCPlacement;
    const { x, y } = placement.position;
    if (x < 0 || x >= gameplayMap.width || y < 0 || y >= gameplayMap.height) {
      issue(
        issues,
        `${path}.position`,
        `Position (${x}, ${y}) is outside map "${gameplayMap.zoneId}".`,
        placementId
      );
      return;
    }
    if (
      !isWalkableNPCPosition(
        gameplayMap,
        placement.position,
        npc.bodyRadius
      )
    ) {
      issue(
        issues,
        `${path}.position`,
        "NPC body radius does not fit entirely on serialized walkable terrain.",
        placementId
      );
    }
    validPlacements.push({
      placement,
      index,
      bodyRadius: npc.bodyRadius
    });
  });

  for (let leftIndex = 0; leftIndex < validPlacements.length; leftIndex++) {
    const left = validPlacements[leftIndex]!;
    for (
      let rightIndex = leftIndex + 1;
      rightIndex < validPlacements.length;
      rightIndex++
    ) {
      const right = validPlacements[rightIndex]!;
      if (
        left.placement.zoneId !== right.placement.zoneId ||
        !placementsOverlap(
          left.placement,
          left.bodyRadius,
          right.placement,
          right.bodyRadius
        )
      ) {
        continue;
      }
      const message = `Overlaps placement "${right.placement.placementId}".`;
      issue(
        issues,
        `placements[${left.index}].position`,
        message,
        left.placement.placementId
      );
      issue(
        issues,
        `placements[${right.index}].position`,
        `Overlaps placement "${left.placement.placementId}".`,
        right.placement.placementId
      );
    }
  }
  if (context.monsterLairs) {
    for (const placement of validPlacements) {
      for (const lair of context.monsterLairs.lairs) {
        if (lair.zoneId !== placement.placement.zoneId) continue;
        for (const location of lair.locations) {
          for (const population of location.populations) {
            for (const spawn of population.spawnPoints) {
              if (
                Math.hypot(
                  placement.placement.position.x - spawn.position.x,
                  placement.placement.position.y - spawn.position.y
                ) >= placement.bodyRadius + 0.35
              ) {
                continue;
              }
              issue(
                issues,
                `placements[${placement.index}].position`,
                `Overlaps monster spawn "${lair.lairId}/${location.locationId}/${population.populationId}/${spawn.spawnPointId}".`,
                placement.placement.placementId
              );
            }
          }
        }
      }
    }
  }
  return issues;
}

export function isWalkableNPCPosition(
  gameplayMap: GameplayMap,
  position: { x: number; y: number },
  bodyRadius: number
) {
  if (
    !Number.isFinite(bodyRadius) ||
    bodyRadius <= 0 ||
    !Number.isFinite(position.x) ||
    !Number.isFinite(position.y)
  ) {
    return false;
  }
  const walkable = new Map(
    gameplayMap.tiles.map((tile) => [
      `${tile.x},${tile.y}`,
      tile.walkable
    ])
  );
  const offsets = [
    [0, 0],
    [bodyRadius, 0],
    [-bodyRadius, 0],
    [0, bodyRadius],
    [0, -bodyRadius],
    [bodyRadius, bodyRadius],
    [bodyRadius, -bodyRadius],
    [-bodyRadius, bodyRadius],
    [-bodyRadius, -bodyRadius]
  ];
  return offsets.every(([offsetX, offsetY]) => {
    const x = Math.floor(position.x + offsetX! + 0.5);
    const y = Math.floor(position.y + offsetY! + 0.5);
    return walkable.get(`${x},${y}`) === true;
  });
}

export function placementsOverlap(
  left: NPCPlacement,
  leftRadius: number,
  right: NPCPlacement,
  rightRadius: number
) {
  const deltaX = left.position.x - right.position.x;
  const deltaY = left.position.y - right.position.y;
  return Math.hypot(deltaX, deltaY) < leftRadius + rightRadius;
}

function identifier(
  issues: NPCPlacementValidationIssue[],
  path: string,
  value: unknown,
  placementId?: string
) {
  if (
    typeof value !== "string" ||
    !IDENTIFIER.test(value) ||
    new TextEncoder().encode(value).length > 128
  ) {
    issue(
      issues,
      path,
      "Must be a lowercase underscore-separated identifier.",
      placementId
    );
  }
}

function integerCoordinate(
  issues: NPCPlacementValidationIssue[],
  path: string,
  value: unknown,
  placementId?: string
) {
  if (!Number.isSafeInteger(value) || (value as number) < 0) {
    issue(
      issues,
      path,
      "Must be a non-negative safe integer.",
      placementId
    );
  }
}

function issue(
  issues: NPCPlacementValidationIssue[],
  path: string,
  message: string,
  placementId?: string
) {
  issues.push({
    path,
    message,
    ...(placementId ? { placementId } : {})
  });
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
