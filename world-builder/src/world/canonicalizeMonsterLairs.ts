import type {
  MonsterLair,
  MonsterLairSnapshotV1,
  MonsterPopulation,
  MonsterRespawnLocation,
  MonsterSpawnPoint
} from "./types";

export function canonicalizeMonsterLairSnapshot(
  snapshot: MonsterLairSnapshotV1
): MonsterLairSnapshotV1 {
  return {
    schemaVersion: 1,
    lairs: snapshot.lairs
      .map(canonicalLair)
      .sort((left, right) => left.lairId.localeCompare(right.lairId))
  };
}

export function cloneMonsterLairSnapshot(
  snapshot: MonsterLairSnapshotV1
) {
  return canonicalizeMonsterLairSnapshot(structuredClone(snapshot));
}

export function serializeMonsterLairSnapshot(
  snapshot: MonsterLairSnapshotV1
) {
  return `${JSON.stringify(canonicalizeMonsterLairSnapshot(snapshot), null, 4)}\n`;
}

function canonicalLair(lair: MonsterLair): MonsterLair {
  return {
    lairId: lair.lairId,
    zoneId: lair.zoneId,
    position: {
      x: lair.position.x,
      y: lair.position.y
    },
    locations: lair.locations.map(canonicalLocation)
  };
}

function canonicalLocation(
  location: MonsterRespawnLocation
): MonsterRespawnLocation {
  return {
    locationId: location.locationId,
    position: {
      x: location.position.x,
      y: location.position.y
    },
    populations: location.populations.map(canonicalPopulation)
  };
}

function canonicalPopulation(
  population: MonsterPopulation
): MonsterPopulation {
  return {
    populationId: population.populationId,
    monsterId: population.monsterId,
    respawnDelayMs: population.respawnDelayMs,
    spawnPoints: population.spawnPoints.map(canonicalSpawnPoint)
  };
}

function canonicalSpawnPoint(
  spawnPoint: MonsterSpawnPoint
): MonsterSpawnPoint {
  return {
    spawnPointId: spawnPoint.spawnPointId,
    position: {
      x: spawnPoint.position.x,
      y: spawnPoint.position.y
    }
  };
}
