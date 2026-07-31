import {
  canonicalizeMonsterLairSnapshot,
  cloneMonsterLairSnapshot
} from "./canonicalizeMonsterLairs";
import type {
  MapPosition,
  MonsterLair,
  MonsterLairSelection,
  MonsterLairSnapshotV1,
  MonsterLairValidationIssue,
  MonsterPopulation,
  MonsterRespawnLocation
} from "./types";
import {
  validateAndCanonicalizeMonsterLairSnapshot,
  validateMonsterLairSnapshot,
  type MonsterLairValidationContext
} from "./validateMonsterLairs";

export type MonsterLairDraft = {
  baseline: MonsterLairSnapshotV1;
  working: MonsterLairSnapshotV1;
  persistedLairIds: Set<string>;
  persistedLocationKeys: Set<string>;
  persistedPopulationKeys: Set<string>;
  persistedSpawnPointKeys: Set<string>;
  issues: MonsterLairValidationIssue[];
  revision: number;
};

export function createMonsterLairDraft(
  input: unknown,
  context: MonsterLairValidationContext
): MonsterLairDraft {
  const snapshot = validateAndCanonicalizeMonsterLairSnapshot(input, context);
  return {
    baseline: cloneMonsterLairSnapshot(snapshot),
    working: cloneMonsterLairSnapshot(snapshot),
    ...persistedKeys(snapshot),
    issues: [],
    revision: 0
  };
}

export function refreshMonsterLairDraft(
  draft: MonsterLairDraft,
  context: MonsterLairValidationContext
) {
  draft.issues = validateMonsterLairSnapshot(draft.working, context);
  draft.revision++;
}

export function isMonsterLairDraftDirty(
  draft: MonsterLairDraft | undefined
) {
  return draft
    ? comparable(draft.working) !== comparable(draft.baseline)
    : false;
}

export function isMonsterLairZoneDirty(
  draft: MonsterLairDraft | undefined,
  zoneId: string
) {
  if (!draft) return false;
  return comparableZone(draft.working, zoneId) !==
    comparableZone(draft.baseline, zoneId);
}

export function isMonsterLairDirty(
  draft: MonsterLairDraft,
  lairId: string
) {
  return JSON.stringify(findLair(draft.working, lairId)) !==
    JSON.stringify(findLair(draft.baseline, lairId));
}

export function monsterLairIssues(
  draft: MonsterLairDraft,
  lairId: string
) {
  return draft.issues.filter((entry) => entry.lairId === lairId);
}

export function monsterLairSelectionIssues(
  draft: MonsterLairDraft,
  selection: MonsterLairSelection
) {
  return draft.issues.filter((entry) =>
    entry.lairId === selection.lairId &&
    (!selection.locationId || entry.locationId === selection.locationId) &&
    (!selection.populationId ||
      entry.populationId === selection.populationId) &&
    (!selection.spawnPointId ||
      entry.spawnPointId === selection.spawnPointId)
  );
}

export function addMonsterLair(
  draft: MonsterLairDraft,
  lair: MonsterLair,
  context: MonsterLairValidationContext
) {
  const candidate = cloneMonsterLairSnapshot(draft.working);
  candidate.lairs.push(structuredClone(lair));
  const canonical = validateAndCanonicalizeMonsterLairSnapshot(
    candidate,
    context
  );
  draft.working = canonical;
  refreshMonsterLairDraft(draft, context);
}

export function renameUnsavedMonsterLair(
  draft: MonsterLairDraft,
  lairId: string,
  nextLairId: string,
  context: MonsterLairValidationContext
) {
  if (draft.persistedLairIds.has(lairId)) {
    throw new Error("Saved lair IDs are immutable.");
  }
  const lair = requireLair(draft.working, lairId);
  lair.lairId = nextLairId;
  refreshMonsterLairDraft(draft, context);
}

export function moveMonsterLairAnchor(
  draft: MonsterLairDraft,
  lairId: string,
  position: MapPosition,
  context: MonsterLairValidationContext
) {
  const candidate = cloneMonsterLairSnapshot(draft.working);
  requireLair(candidate, lairId).position = { ...position };
  assertTargetValid(candidate, { lairId }, context, ".position");
  draft.working = candidate;
  refreshMonsterLairDraft(draft, context);
}

export function addRespawnLocation(
  draft: MonsterLairDraft,
  lairId: string,
  position: MapPosition,
  context: MonsterLairValidationContext
) {
  const lair = requireLair(draft.working, lairId);
  const location: MonsterRespawnLocation = {
    locationId: suggestScopedId(
      lair.locations.map(({ locationId }) => locationId),
      "location"
    ),
    position: { ...position },
    populations: []
  };
  lair.locations.push(location);
  refreshMonsterLairDraft(draft, context);
  return structuredClone(location);
}

export function renameUnsavedRespawnLocation(
  draft: MonsterLairDraft,
  lairId: string,
  locationId: string,
  nextLocationId: string,
  context: MonsterLairValidationContext
) {
  if (draft.persistedLocationKeys.has(locationKey(lairId, locationId))) {
    throw new Error("Saved respawn location IDs are immutable.");
  }
  requireLocation(draft.working, lairId, locationId).locationId =
    nextLocationId;
  refreshMonsterLairDraft(draft, context);
}

export function moveRespawnLocationAnchor(
  draft: MonsterLairDraft,
  selection: Pick<MonsterLairSelection, "lairId" | "locationId">,
  position: MapPosition,
  context: MonsterLairValidationContext
) {
  if (!selection.locationId) {
    throw new Error("A respawn location must be selected.");
  }
  const candidate = cloneMonsterLairSnapshot(draft.working);
  requireLocation(
    candidate,
    selection.lairId,
    selection.locationId
  ).position = { ...position };
  assertTargetValid(candidate, selection, context, ".position");
  draft.working = candidate;
  refreshMonsterLairDraft(draft, context);
}

export function addMonsterPopulation(
  draft: MonsterLairDraft,
  lairId: string,
  locationId: string,
  context: MonsterLairValidationContext
) {
  const location = requireLocation(draft.working, lairId, locationId);
  const population: MonsterPopulation = {
    populationId: suggestScopedId(
      location.populations.map(({ populationId }) => populationId),
      "population"
    ),
    monsterId: "",
    respawnDelayMs: 10_000,
    spawnPoints: []
  };
  location.populations.push(population);
  refreshMonsterLairDraft(draft, context);
  return structuredClone(population);
}

export function updateMonsterPopulation(
  draft: MonsterLairDraft,
  selection: Pick<
    MonsterLairSelection,
    "lairId" | "locationId" | "populationId"
  >,
  change: Partial<
    Pick<MonsterPopulation, "populationId" | "monsterId" | "respawnDelayMs">
  >,
  context: MonsterLairValidationContext
) {
  if (!selection.locationId || !selection.populationId) {
    throw new Error("A monster population must be selected.");
  }
  const population = requirePopulation(
    draft.working,
    selection.lairId,
    selection.locationId,
    selection.populationId
  );
  if (
    change.populationId !== undefined &&
    draft.persistedPopulationKeys.has(
      populationKey(
        selection.lairId,
        selection.locationId,
        selection.populationId
      )
    )
  ) {
    throw new Error("Saved population IDs are immutable.");
  }
  Object.assign(population, change);
  refreshMonsterLairDraft(draft, context);
}

export function addMonsterSpawnPoint(
  draft: MonsterLairDraft,
  selection: Pick<
    MonsterLairSelection,
    "lairId" | "locationId" | "populationId"
  >,
  position: MapPosition,
  context: MonsterLairValidationContext
) {
  if (!selection.locationId || !selection.populationId) {
    throw new Error("A monster population must be selected.");
  }
  const candidate = cloneMonsterLairSnapshot(draft.working);
  const population = requirePopulation(
    candidate,
    selection.lairId,
    selection.locationId,
    selection.populationId
  );
  const spawnPointId = suggestScopedId(
    population.spawnPoints.map((spawn) => spawn.spawnPointId),
    "spawn"
  );
  population.spawnPoints.push({
    spawnPointId,
    position: { ...position }
  });
  const target = { ...selection, spawnPointId };
  assertTargetValid(candidate, target, context, ".position");
  draft.working = candidate;
  refreshMonsterLairDraft(draft, context);
  return target;
}

export function renameUnsavedMonsterSpawnPoint(
  draft: MonsterLairDraft,
  selection: MonsterLairSelection,
  nextSpawnPointId: string,
  context: MonsterLairValidationContext
) {
  const resolved = requireSpawnSelection(selection);
  if (
    draft.persistedSpawnPointKeys.has(
      spawnPointKey(
        resolved.lairId,
        resolved.locationId,
        resolved.populationId,
        resolved.spawnPointId
      )
    )
  ) {
    throw new Error("Saved spawn point IDs are immutable.");
  }
  requireSpawnPoint(
    draft.working,
    resolved.lairId,
    resolved.locationId,
    resolved.populationId,
    resolved.spawnPointId
  ).spawnPointId = nextSpawnPointId;
  refreshMonsterLairDraft(draft, context);
}

export function moveMonsterSpawnPoint(
  draft: MonsterLairDraft,
  selection: MonsterLairSelection,
  position: MapPosition,
  context: MonsterLairValidationContext
) {
  const resolved = requireSpawnSelection(selection);
  const candidate = cloneMonsterLairSnapshot(draft.working);
  requireSpawnPoint(
    candidate,
    resolved.lairId,
    resolved.locationId,
    resolved.populationId,
    resolved.spawnPointId
  ).position = { ...position };
  assertTargetValid(candidate, resolved, context, ".position");
  draft.working = candidate;
  refreshMonsterLairDraft(draft, context);
}

export function removeMonsterLairEntry(
  draft: MonsterLairDraft,
  selection: MonsterLairSelection,
  context: MonsterLairValidationContext
) {
  if (selection.spawnPointId) {
    const resolved = requireSpawnSelection(selection);
    const population = requirePopulation(
      draft.working,
      resolved.lairId,
      resolved.locationId,
      resolved.populationId
    );
    population.spawnPoints = population.spawnPoints.filter(
      ({ spawnPointId }) => spawnPointId !== resolved.spawnPointId
    );
  } else if (selection.populationId && selection.locationId) {
    const location = requireLocation(
      draft.working,
      selection.lairId,
      selection.locationId
    );
    location.populations = location.populations.filter(
      ({ populationId }) => populationId !== selection.populationId
    );
  } else if (selection.locationId) {
    const lair = requireLair(draft.working, selection.lairId);
    lair.locations = lair.locations.filter(
      ({ locationId }) => locationId !== selection.locationId
    );
  } else {
    draft.working.lairs = draft.working.lairs.filter(
      ({ lairId }) => lairId !== selection.lairId
    );
  }
  refreshMonsterLairDraft(draft, context);
}

export function reorderMonsterLairEntry(
  draft: MonsterLairDraft,
  selection: MonsterLairSelection,
  direction: -1 | 1,
  context: MonsterLairValidationContext
) {
  if (selection.spawnPointId) {
    const resolved = requireSpawnSelection(selection);
    const population = requirePopulation(
      draft.working,
      resolved.lairId,
      resolved.locationId,
      resolved.populationId
    );
    reorderById(
      population.spawnPoints,
      "spawnPointId",
      resolved.spawnPointId,
      direction
    );
  } else if (selection.populationId && selection.locationId) {
    const location = requireLocation(
      draft.working,
      selection.lairId,
      selection.locationId
    );
    reorderById(
      location.populations,
      "populationId",
      selection.populationId,
      direction
    );
  } else if (selection.locationId) {
    const lair = requireLair(draft.working, selection.lairId);
    reorderById(
      lair.locations,
      "locationId",
      selection.locationId,
      direction
    );
  } else {
    throw new Error("Top-level lairs use deterministic ID ordering.");
  }
  refreshMonsterLairDraft(draft, context);
}

export function resetMonsterLair(
  draft: MonsterLairDraft,
  lairId: string,
  context: MonsterLairValidationContext
) {
  const baseline = findLair(draft.baseline, lairId);
  draft.working.lairs = draft.working.lairs.filter(
    (lair) => lair.lairId !== lairId
  );
  if (baseline) {
    draft.working.lairs.push(structuredClone(baseline));
  }
  draft.working = canonicalizeMonsterLairSnapshot(draft.working);
  refreshMonsterLairDraft(draft, context);
}

export function resetMonsterLairsForZone(
  draft: MonsterLairDraft,
  zoneId: string,
  context: MonsterLairValidationContext
) {
  const otherZones = draft.working.lairs.filter(
    (lair) => lair.zoneId !== zoneId
  );
  const restored = draft.baseline.lairs.filter(
    (lair) => lair.zoneId === zoneId
  );
  draft.working = canonicalizeMonsterLairSnapshot({
    schemaVersion: 1,
    lairs: [...otherZones, ...structuredClone(restored)]
  });
  refreshMonsterLairDraft(draft, context);
}

export function serializeMonsterLairDraft(
  draft: MonsterLairDraft,
  context: MonsterLairValidationContext
) {
  return validateAndCanonicalizeMonsterLairSnapshot(
    draft.working,
    context
  );
}

export function assertSavedMonsterLairsMatchDraft(
  draft: MonsterLairDraft,
  savedInput: unknown,
  context: MonsterLairValidationContext
) {
  const saved = validateAndCanonicalizeMonsterLairSnapshot(
    savedInput,
    context
  );
  const working = serializeMonsterLairDraft(draft, context);
  if (comparable(saved) !== comparable(working)) {
    throw new Error(
      "Saved monster lair response does not match the submitted draft."
    );
  }
  return saved;
}

export function commitSavedMonsterLairs(
  draft: MonsterLairDraft,
  savedInput: unknown,
  context: MonsterLairValidationContext
) {
  const saved = assertSavedMonsterLairsMatchDraft(
    draft,
    savedInput,
    context
  );
  draft.baseline = cloneMonsterLairSnapshot(saved);
  draft.working = cloneMonsterLairSnapshot(saved);
  Object.assign(draft, persistedKeys(saved));
  draft.issues = [];
  draft.revision++;
}

export function isPersistedMonsterLairSelection(
  draft: MonsterLairDraft,
  selection: MonsterLairSelection
) {
  if (selection.spawnPointId && selection.locationId && selection.populationId) {
    return draft.persistedSpawnPointKeys.has(
      spawnPointKey(
        selection.lairId,
        selection.locationId,
        selection.populationId,
        selection.spawnPointId
      )
    );
  }
  if (selection.populationId && selection.locationId) {
    return draft.persistedPopulationKeys.has(
      populationKey(
        selection.lairId,
        selection.locationId,
        selection.populationId
      )
    );
  }
  if (selection.locationId) {
    return draft.persistedLocationKeys.has(
      locationKey(selection.lairId, selection.locationId)
    );
  }
  return draft.persistedLairIds.has(selection.lairId);
}

export function derivedPopulationMaximum(population: MonsterPopulation) {
  return population.spawnPoints.length;
}

function assertTargetValid(
  candidate: MonsterLairSnapshotV1,
  selection: MonsterLairSelection,
  context: MonsterLairValidationContext,
  pathSuffix: string
) {
  const issues = validateMonsterLairSnapshot(candidate, context).filter(
    (entry) =>
      entry.lairId === selection.lairId &&
      (!selection.locationId ||
        entry.locationId === selection.locationId) &&
      (!selection.populationId ||
        entry.populationId === selection.populationId) &&
      (!selection.spawnPointId ||
        entry.spawnPointId === selection.spawnPointId) &&
      entry.path.includes(pathSuffix)
  );
  if (issues.length > 0) {
    throw new Error(issues[0]!.message);
  }
}

function persistedKeys(snapshot: MonsterLairSnapshotV1) {
  const persistedLairIds = new Set<string>();
  const persistedLocationKeys = new Set<string>();
  const persistedPopulationKeys = new Set<string>();
  const persistedSpawnPointKeys = new Set<string>();
  for (const lair of snapshot.lairs) {
    persistedLairIds.add(lair.lairId);
    for (const location of lair.locations) {
      persistedLocationKeys.add(locationKey(lair.lairId, location.locationId));
      for (const population of location.populations) {
        persistedPopulationKeys.add(
          populationKey(
            lair.lairId,
            location.locationId,
            population.populationId
          )
        );
        for (const spawn of population.spawnPoints) {
          persistedSpawnPointKeys.add(
            spawnPointKey(
              lair.lairId,
              location.locationId,
              population.populationId,
              spawn.spawnPointId
            )
          );
        }
      }
    }
  }
  return {
    persistedLairIds,
    persistedLocationKeys,
    persistedPopulationKeys,
    persistedSpawnPointKeys
  };
}

function suggestScopedId(ids: readonly string[], prefix: string) {
  const used = new Set(ids);
  let suffix = 1;
  while (used.has(`${prefix}_${suffix}`)) suffix++;
  return `${prefix}_${suffix}`;
}

function requireLair(snapshot: MonsterLairSnapshotV1, lairId: string) {
  const lair = findLair(snapshot, lairId);
  if (!lair) throw new Error(`Unknown monster lair "${lairId}".`);
  return lair;
}

function findLair(snapshot: MonsterLairSnapshotV1, lairId: string) {
  return snapshot.lairs.find((lair) => lair.lairId === lairId);
}

function requireLocation(
  snapshot: MonsterLairSnapshotV1,
  lairId: string,
  locationId: string
) {
  const location = requireLair(snapshot, lairId).locations.find(
    (candidate) => candidate.locationId === locationId
  );
  if (!location) {
    throw new Error(`Unknown respawn location "${locationId}".`);
  }
  return location;
}

function requirePopulation(
  snapshot: MonsterLairSnapshotV1,
  lairId: string,
  locationId: string,
  populationId: string
) {
  const population = requireLocation(
    snapshot,
    lairId,
    locationId
  ).populations.find(
    (candidate) => candidate.populationId === populationId
  );
  if (!population) {
    throw new Error(`Unknown monster population "${populationId}".`);
  }
  return population;
}

function requireSpawnPoint(
  snapshot: MonsterLairSnapshotV1,
  lairId: string,
  locationId: string,
  populationId: string,
  spawnPointId: string
) {
  const spawn = requirePopulation(
    snapshot,
    lairId,
    locationId,
    populationId
  ).spawnPoints.find(
    (candidate) => candidate.spawnPointId === spawnPointId
  );
  if (!spawn) throw new Error(`Unknown monster spawn "${spawnPointId}".`);
  return spawn;
}

function requireSpawnSelection(selection: MonsterLairSelection) {
  if (
    !selection.locationId ||
    !selection.populationId ||
    !selection.spawnPointId
  ) {
    throw new Error("A monster spawn point must be selected.");
  }
  return {
    lairId: selection.lairId,
    locationId: selection.locationId,
    populationId: selection.populationId,
    spawnPointId: selection.spawnPointId
  };
}

function reorderById<T, K extends keyof T>(
  entries: T[],
  key: K,
  id: T[K],
  direction: -1 | 1
) {
  const index = entries.findIndex((entry) => entry[key] === id);
  const target = index + direction;
  if (index < 0) throw new Error(`Unknown entry "${String(id)}".`);
  if (target < 0 || target >= entries.length) return;
  const [entry] = entries.splice(index, 1);
  entries.splice(target, 0, entry!);
}

function locationKey(lairId: string, locationId: string) {
  return `${lairId}/${locationId}`;
}

function populationKey(
  lairId: string,
  locationId: string,
  populationId: string
) {
  return `${locationKey(lairId, locationId)}/${populationId}`;
}

function spawnPointKey(
  lairId: string,
  locationId: string,
  populationId: string,
  spawnPointId: string
) {
  return `${populationKey(lairId, locationId, populationId)}/${spawnPointId}`;
}

function comparable(snapshot: MonsterLairSnapshotV1) {
  return JSON.stringify(canonicalizeMonsterLairSnapshot(snapshot));
}

function comparableZone(
  snapshot: MonsterLairSnapshotV1,
  zoneId: string
) {
  return JSON.stringify(
    canonicalizeMonsterLairSnapshot({
      schemaVersion: 1,
      lairs: snapshot.lairs.filter((lair) => lair.zoneId === zoneId)
    })
  );
}
