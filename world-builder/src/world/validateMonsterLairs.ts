import type { GameplayMap } from "../maps/types";
import type { ContentRegistryV1 } from "../registry/types";
import {
  canonicalizeMonsterLairSnapshot
} from "./canonicalizeMonsterLairs";
import type {
  MapPosition,
  MonsterLair,
  MonsterLairSnapshotV1,
  MonsterLairValidationIssue,
  MonsterPopulation,
  MonsterRespawnLocation,
  MonsterSpawnPoint,
  NPCPlacementSnapshotV1
} from "./types";
import { isWalkableNPCPosition } from "./validateNPCPlacements";

export const MONSTER_BODY_RADIUS = 0.35;

const IDENTIFIER = /^[a-z0-9]+(?:_[a-z0-9]+)*$/;

export type MonsterLairValidationContext = {
  maps: readonly GameplayMap[];
  registry: ContentRegistryV1;
  npcPlacements: NPCPlacementSnapshotV1;
};

type ValidSpawn = {
  lairId: string;
  locationId: string;
  populationId: string;
  spawnPointId: string;
  zoneId: string;
  position: MapPosition;
  path: string;
};

export function parseMonsterLairSnapshot(
  input: unknown
): MonsterLairSnapshotV1 {
  if (!isRecord(input) || input.schemaVersion !== 1) {
    throw new Error("Monster lair snapshot must declare schemaVersion 1.");
  }
  if (!Array.isArray(input.lairs)) {
    throw new Error("Monster lair snapshot must contain a lairs array.");
  }
  return canonicalizeMonsterLairSnapshot({
    schemaVersion: 1,
    lairs: input.lairs.map((rawLair, lairIndex) =>
      parseLair(rawLair, lairIndex)
    )
  });
}

export function validateAndCanonicalizeMonsterLairSnapshot(
  input: unknown,
  context: MonsterLairValidationContext
): MonsterLairSnapshotV1 {
  const issues = validateMonsterLairSnapshot(input, context);
  if (issues.length > 0) {
    const first = issues[0]!;
    const remaining = issues.length - 1;
    throw new Error(
      `Monster lair validation failed at ${first.path}: ${first.message}${
        remaining > 0
          ? ` (${remaining} more ${remaining === 1 ? "issue" : "issues"})`
          : ""
      }`
    );
  }
  return canonicalizeMonsterLairSnapshot(
    input as MonsterLairSnapshotV1
  );
}

export function validateMonsterLairSnapshot(
  input: unknown,
  context: MonsterLairValidationContext
): MonsterLairValidationIssue[] {
  if (!isRecord(input)) {
    return [{
      path: "monsterLairs",
      message: "Monster lair snapshot must be an object."
    }];
  }
  const issues: MonsterLairValidationIssue[] = [];
  if (input.schemaVersion !== 1) {
    issue(issues, "schemaVersion", "Schema version must be 1.");
  }
  if (!Array.isArray(input.lairs)) {
    issue(issues, "lairs", "Lairs must be an array.");
    return issues;
  }

  const maps = new Map(context.maps.map((map) => [map.zoneId, map]));
  const monsterIds = new Set(
    context.registry.monsters.map((monster) => monster.monsterId)
  );
  const npcDefinitions = new Map(
    context.registry.npcs.map((npc) => [npc.npcId, npc])
  );
  const seenLairs = new Set<string>();
  const validSpawns: ValidSpawn[] = [];

  input.lairs.forEach((rawLair, lairIndex) => {
    const path = `lairs[${lairIndex}]`;
    if (!isRecord(rawLair)) {
      issue(issues, path, "Lair must be an object.");
      return;
    }
    const lairId = stringValue(rawLair.lairId);
    identifier(issues, `${path}.lairId`, rawLair.lairId, { lairId });
    if (lairId) {
      if (seenLairs.has(lairId)) {
        issue(
          issues,
          `${path}.lairId`,
          `Lair ID "${lairId}" is duplicated.`,
          { lairId }
        );
      }
      seenLairs.add(lairId);
    }
    const zoneId = stringValue(rawLair.zoneId);
    identifier(issues, `${path}.zoneId`, rawLair.zoneId, { lairId });
    const gameplayMap = zoneId ? maps.get(zoneId) : undefined;
    if (!gameplayMap) {
      issue(
        issues,
        `${path}.zoneId`,
        "References a missing gameplay map.",
        { lairId }
      );
    }
    validatePosition(
      issues,
      `${path}.position`,
      rawLair.position,
      gameplayMap,
      { lairId }
    );

    if (!Array.isArray(rawLair.locations)) {
      issue(
        issues,
        `${path}.locations`,
        "Locations must be an array.",
        { lairId }
      );
      return;
    }
    if (rawLair.locations.length === 0) {
      issue(
        issues,
        `${path}.locations`,
        "A lair needs at least one respawn location.",
        { lairId }
      );
    }
    const seenLocations = new Set<string>();
    rawLair.locations.forEach((rawLocation, locationIndex) => {
      const locationPath = `${path}.locations[${locationIndex}]`;
      if (!isRecord(rawLocation)) {
        issue(
          issues,
          locationPath,
          "Respawn location must be an object.",
          { lairId }
        );
        return;
      }
      const locationId = stringValue(rawLocation.locationId);
      const owner = { lairId, locationId };
      identifier(
        issues,
        `${locationPath}.locationId`,
        rawLocation.locationId,
        owner
      );
      if (locationId) {
        if (seenLocations.has(locationId)) {
          issue(
            issues,
            `${locationPath}.locationId`,
            `Location ID "${locationId}" is duplicated in this lair.`,
            owner
          );
        }
        seenLocations.add(locationId);
      }
      validatePosition(
        issues,
        `${locationPath}.position`,
        rawLocation.position,
        gameplayMap,
        owner
      );
      validatePopulations(
        issues,
        rawLocation.populations,
        `${locationPath}.populations`,
        owner,
        zoneId,
        gameplayMap,
        monsterIds,
        validSpawns
      );
    });
  });

  validateSpawnOverlaps(issues, validSpawns);
  validateNPCOverlaps(
    issues,
    validSpawns,
    context.npcPlacements,
    npcDefinitions
  );
  return issues;
}

export function spawnPointReference(
  lairId: string,
  locationId: string,
  populationId: string,
  spawnPointId: string
) {
  return `${lairId}/${locationId}/${populationId}/${spawnPointId}`;
}

function validatePopulations(
  issues: MonsterLairValidationIssue[],
  rawPopulations: unknown,
  path: string,
  owner: { lairId?: string; locationId?: string },
  zoneId: string | undefined,
  gameplayMap: GameplayMap | undefined,
  monsterIds: ReadonlySet<string>,
  validSpawns: ValidSpawn[]
) {
  if (!Array.isArray(rawPopulations)) {
    issue(issues, path, "Populations must be an array.", owner);
    return;
  }
  if (rawPopulations.length === 0) {
    issue(
      issues,
      path,
      "A respawn location needs at least one population.",
      owner
    );
  }
  const seenPopulationIds = new Set<string>();
  const seenMonsterIds = new Set<string>();
  rawPopulations.forEach((rawPopulation, populationIndex) => {
    const populationPath = `${path}[${populationIndex}]`;
    if (!isRecord(rawPopulation)) {
      issue(
        issues,
        populationPath,
        "Population must be an object.",
        owner
      );
      return;
    }
    const populationId = stringValue(rawPopulation.populationId);
    const populationOwner = { ...owner, populationId };
    identifier(
      issues,
      `${populationPath}.populationId`,
      rawPopulation.populationId,
      populationOwner
    );
    if (populationId) {
      if (seenPopulationIds.has(populationId)) {
        issue(
          issues,
          `${populationPath}.populationId`,
          `Population ID "${populationId}" is duplicated in this location.`,
          populationOwner
        );
      }
      seenPopulationIds.add(populationId);
    }
    const monsterId = stringValue(rawPopulation.monsterId);
    identifier(
      issues,
      `${populationPath}.monsterId`,
      rawPopulation.monsterId,
      populationOwner
    );
    if (monsterId && !monsterIds.has(monsterId)) {
      issue(
        issues,
        `${populationPath}.monsterId`,
        "References a missing monster definition.",
        populationOwner
      );
    }
    if (monsterId) {
      if (seenMonsterIds.has(monsterId)) {
        issue(
          issues,
          `${populationPath}.monsterId`,
          `Monster "${monsterId}" already has a population in this location.`,
          populationOwner
        );
      }
      seenMonsterIds.add(monsterId);
    }
    if (
      !Number.isSafeInteger(rawPopulation.respawnDelayMs) ||
      (rawPopulation.respawnDelayMs as number) <= 0
    ) {
      issue(
        issues,
        `${populationPath}.respawnDelayMs`,
        "Respawn delay must be a positive safe integer in milliseconds.",
        populationOwner
      );
    }
    validateSpawnPoints(
      issues,
      rawPopulation.spawnPoints,
      `${populationPath}.spawnPoints`,
      populationOwner,
      zoneId,
      gameplayMap,
      validSpawns
    );
  });
}

function validateSpawnPoints(
  issues: MonsterLairValidationIssue[],
  rawSpawnPoints: unknown,
  path: string,
  owner: {
    lairId?: string;
    locationId?: string;
    populationId?: string;
  },
  zoneId: string | undefined,
  gameplayMap: GameplayMap | undefined,
  validSpawns: ValidSpawn[]
) {
  if (!Array.isArray(rawSpawnPoints)) {
    issue(issues, path, "Spawn points must be an array.", owner);
    return;
  }
  if (rawSpawnPoints.length === 0) {
    issue(
      issues,
      path,
      "A population needs at least one spawn point.",
      owner
    );
  }
  const seenSpawnPointIds = new Set<string>();
  rawSpawnPoints.forEach((rawSpawn, spawnIndex) => {
    const spawnPath = `${path}[${spawnIndex}]`;
    if (!isRecord(rawSpawn)) {
      issue(issues, spawnPath, "Spawn point must be an object.", owner);
      return;
    }
    const spawnPointId = stringValue(rawSpawn.spawnPointId);
    const spawnOwner = { ...owner, spawnPointId };
    identifier(
      issues,
      `${spawnPath}.spawnPointId`,
      rawSpawn.spawnPointId,
      spawnOwner
    );
    if (spawnPointId) {
      if (seenSpawnPointIds.has(spawnPointId)) {
        issue(
          issues,
          `${spawnPath}.spawnPointId`,
          `Spawn point ID "${spawnPointId}" is duplicated in this population.`,
          spawnOwner
        );
      }
      seenSpawnPointIds.add(spawnPointId);
    }
    const position = validatePosition(
      issues,
      `${spawnPath}.position`,
      rawSpawn.position,
      gameplayMap,
      spawnOwner
    );
    if (
      position &&
      gameplayMap &&
      !isWalkableNPCPosition(
        gameplayMap,
        position,
        MONSTER_BODY_RADIUS
      )
    ) {
      issue(
        issues,
        `${spawnPath}.position`,
        "Monster body radius does not fit entirely on serialized walkable terrain.",
        spawnOwner
      );
    }
    if (
      position &&
      zoneId &&
      owner.lairId &&
      owner.locationId &&
      owner.populationId &&
      spawnPointId
    ) {
      validSpawns.push({
        lairId: owner.lairId,
        locationId: owner.locationId,
        populationId: owner.populationId,
        spawnPointId,
        zoneId,
        position,
        path: `${spawnPath}.position`
      });
    }
  });
}

function validateSpawnOverlaps(
  issues: MonsterLairValidationIssue[],
  spawns: readonly ValidSpawn[]
) {
  for (let leftIndex = 0; leftIndex < spawns.length; leftIndex++) {
    const left = spawns[leftIndex]!;
    for (
      let rightIndex = leftIndex + 1;
      rightIndex < spawns.length;
      rightIndex++
    ) {
      const right = spawns[rightIndex]!;
      if (
        left.zoneId !== right.zoneId ||
        distance(left.position, right.position) >= 2 * MONSTER_BODY_RADIUS
      ) {
        continue;
      }
      const leftRef = spawnRef(left);
      const rightRef = spawnRef(right);
      issue(issues, left.path, `Overlaps monster spawn "${rightRef}".`, left);
      issue(issues, right.path, `Overlaps monster spawn "${leftRef}".`, right);
    }
  }
}

function validateNPCOverlaps(
  issues: MonsterLairValidationIssue[],
  spawns: readonly ValidSpawn[],
  placements: NPCPlacementSnapshotV1,
  definitions: ReadonlyMap<string, { bodyRadius: number }>
) {
  for (const spawn of spawns) {
    for (const placement of placements.placements) {
      const npc = definitions.get(placement.npcId);
      if (
        !npc ||
        placement.zoneId !== spawn.zoneId ||
        distance(placement.position, spawn.position) >=
          npc.bodyRadius + MONSTER_BODY_RADIUS
      ) {
        continue;
      }
      issue(
        issues,
        spawn.path,
        `Overlaps NPC placement "${placement.placementId}".`,
        spawn
      );
    }
  }
}

function validatePosition(
  issues: MonsterLairValidationIssue[],
  path: string,
  rawPosition: unknown,
  gameplayMap: GameplayMap | undefined,
  owner: Omit<MonsterLairValidationIssue, "path" | "message">
): MapPosition | undefined {
  if (!isRecord(rawPosition)) {
    issue(issues, path, "Position must be an object.", owner);
    return undefined;
  }
  const x = rawPosition.x;
  const y = rawPosition.y;
  if (!Number.isSafeInteger(x) || (x as number) < 0) {
    issue(
      issues,
      `${path}.x`,
      "Must be a non-negative safe integer.",
      owner
    );
  }
  if (!Number.isSafeInteger(y) || (y as number) < 0) {
    issue(
      issues,
      `${path}.y`,
      "Must be a non-negative safe integer.",
      owner
    );
  }
  if (!Number.isSafeInteger(x) || !Number.isSafeInteger(y)) {
    return undefined;
  }
  const position = { x: x as number, y: y as number };
  if (
    gameplayMap &&
    (position.x >= gameplayMap.width || position.y >= gameplayMap.height)
  ) {
    issue(
      issues,
      path,
      `Position (${position.x}, ${position.y}) is outside map "${gameplayMap.zoneId}".`,
      owner
    );
    return undefined;
  }
  return position;
}

function parseLair(rawLair: unknown, index: number): MonsterLair {
  if (
    !isRecord(rawLair) ||
    !isRecord(rawLair.position) ||
    !Array.isArray(rawLair.locations)
  ) {
    throw new Error(
      `Monster lair ${index} must be an object with a position and locations.`
    );
  }
  return {
    lairId: rawLair.lairId as string,
    zoneId: rawLair.zoneId as string,
    position: parsePosition(rawLair.position),
    locations: rawLair.locations.map((location, locationIndex) =>
      parseLocation(location, index, locationIndex)
    )
  };
}

function parseLocation(
  rawLocation: unknown,
  lairIndex: number,
  locationIndex: number
): MonsterRespawnLocation {
  if (
    !isRecord(rawLocation) ||
    !isRecord(rawLocation.position) ||
    !Array.isArray(rawLocation.populations)
  ) {
    throw new Error(
      `Monster lair ${lairIndex} location ${locationIndex} must have a position and populations.`
    );
  }
  return {
    locationId: rawLocation.locationId as string,
    position: parsePosition(rawLocation.position),
    populations: rawLocation.populations.map((population, populationIndex) =>
      parsePopulation(
        population,
        lairIndex,
        locationIndex,
        populationIndex
      )
    )
  };
}

function parsePopulation(
  rawPopulation: unknown,
  lairIndex: number,
  locationIndex: number,
  populationIndex: number
): MonsterPopulation {
  if (!isRecord(rawPopulation) || !Array.isArray(rawPopulation.spawnPoints)) {
    throw new Error(
      `Monster lair ${lairIndex} location ${locationIndex} population ${populationIndex} must have spawn points.`
    );
  }
  return {
    populationId: rawPopulation.populationId as string,
    monsterId: rawPopulation.monsterId as string,
    respawnDelayMs: rawPopulation.respawnDelayMs as number,
    spawnPoints: rawPopulation.spawnPoints.map((spawnPoint, spawnIndex) =>
      parseSpawnPoint(
        spawnPoint,
        lairIndex,
        locationIndex,
        populationIndex,
        spawnIndex
      )
    )
  };
}

function parseSpawnPoint(
  rawSpawnPoint: unknown,
  lairIndex: number,
  locationIndex: number,
  populationIndex: number,
  spawnIndex: number
): MonsterSpawnPoint {
  if (!isRecord(rawSpawnPoint) || !isRecord(rawSpawnPoint.position)) {
    throw new Error(
      `Monster lair ${lairIndex} location ${locationIndex} population ${populationIndex} spawn ${spawnIndex} must have a position.`
    );
  }
  return {
    spawnPointId: rawSpawnPoint.spawnPointId as string,
    position: parsePosition(rawSpawnPoint.position)
  };
}

function parsePosition(position: Record<string, unknown>): MapPosition {
  return {
    x: position.x as number,
    y: position.y as number
  };
}

function identifier(
  issues: MonsterLairValidationIssue[],
  path: string,
  value: unknown,
  owner: Omit<MonsterLairValidationIssue, "path" | "message">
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
      owner
    );
  }
}

function issue(
  issues: MonsterLairValidationIssue[],
  path: string,
  message: string,
  owner: Omit<MonsterLairValidationIssue, "path" | "message"> = {}
) {
  issues.push({ path, message, ...definedOwner(owner) });
}

function definedOwner(
  owner: Omit<MonsterLairValidationIssue, "path" | "message">
) {
  return {
    ...(owner.lairId !== undefined ? { lairId: owner.lairId } : {}),
    ...(owner.locationId !== undefined
      ? { locationId: owner.locationId }
      : {}),
    ...(owner.populationId !== undefined
      ? { populationId: owner.populationId }
      : {}),
    ...(owner.spawnPointId !== undefined
      ? { spawnPointId: owner.spawnPointId }
      : {})
  };
}

function spawnRef(spawn: ValidSpawn) {
  return spawnPointReference(
    spawn.lairId,
    spawn.locationId,
    spawn.populationId,
    spawn.spawnPointId
  );
}

function stringValue(value: unknown) {
  return typeof value === "string" ? value : undefined;
}

function distance(left: MapPosition, right: MapPosition) {
  return Math.hypot(
    left.x - right.x,
    left.y - right.y
  );
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
