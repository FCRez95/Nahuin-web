import {
  canonicalizeNPCPlacementSnapshot,
  cloneNPCPlacementSnapshot
} from "./canonicalizeNPCPlacements";
import type {
  NPCPlacement,
  NPCPlacementSnapshotV1,
  NPCPlacementValidationIssue
} from "./types";
import {
  validateAndCanonicalizeNPCPlacementSnapshot,
  validateNPCPlacementSnapshot,
  type NPCPlacementValidationContext
} from "./validateNPCPlacements";

export type NPCPlacementDraft = {
  baseline: NPCPlacementSnapshotV1;
  working: NPCPlacementSnapshotV1;
  persistedIds: Set<string>;
  issues: NPCPlacementValidationIssue[];
  revision: number;
};

export function createNPCPlacementDraft(
  input: unknown,
  context: NPCPlacementValidationContext
): NPCPlacementDraft {
  const snapshot = validateAndCanonicalizeNPCPlacementSnapshot(input, context);
  return {
    baseline: cloneNPCPlacementSnapshot(snapshot),
    working: cloneNPCPlacementSnapshot(snapshot),
    persistedIds: new Set(snapshot.placements.map(({ placementId }) => placementId)),
    issues: [],
    revision: 0
  };
}

export function refreshNPCPlacementDraft(
  draft: NPCPlacementDraft,
  context: NPCPlacementValidationContext
) {
  draft.issues = validateNPCPlacementSnapshot(draft.working, context);
  draft.revision++;
}

export function isNPCPlacementDraftDirty(
  draft: NPCPlacementDraft | undefined
) {
  return draft
    ? comparable(draft.working) !== comparable(draft.baseline)
    : false;
}

export function isNPCPlacementZoneDirty(
  draft: NPCPlacementDraft | undefined,
  zoneId: string
) {
  if (!draft) return false;
  return (
    comparableZone(draft.working, zoneId) !==
    comparableZone(draft.baseline, zoneId)
  );
}

export function isNPCPlacementDirty(
  draft: NPCPlacementDraft,
  placementId: string
) {
  const working = draft.working.placements.find(
    (placement) => placement.placementId === placementId
  );
  const baseline = draft.baseline.placements.find(
    (placement) => placement.placementId === placementId
  );
  return JSON.stringify(working) !== JSON.stringify(baseline);
}

export function suggestNPCPlacementId(
  draft: NPCPlacementDraft,
  npcId: string
) {
  const ids = new Set(
    draft.working.placements.map(({ placementId }) => placementId)
  );
  let suffix = 1;
  while (ids.has(`${npcId}_${suffix}`)) {
    suffix++;
  }
  return `${npcId}_${suffix}`;
}

export function addNPCPlacement(
  draft: NPCPlacementDraft,
  npcId: string,
  zoneId: string,
  position: { x: number; y: number },
  context: NPCPlacementValidationContext
) {
  const placement: NPCPlacement = {
    placementId: suggestNPCPlacementId(draft, npcId),
    npcId,
    zoneId,
    position: { x: position.x, y: position.y }
  };
  const candidate = cloneNPCPlacementSnapshot(draft.working);
  candidate.placements.push(placement);
  assertPlacementMutationValid(candidate, placement.placementId, context);
  draft.working = canonicalizeNPCPlacementSnapshot(candidate);
  refreshNPCPlacementDraft(draft, context);
  return { ...placement, position: { ...placement.position } };
}

export function moveNPCPlacement(
  draft: NPCPlacementDraft,
  placementId: string,
  position: { x: number; y: number },
  context: NPCPlacementValidationContext
) {
  const candidate = cloneNPCPlacementSnapshot(draft.working);
  const placement = requirePlacement(candidate, placementId);
  placement.position = { x: position.x, y: position.y };
  assertPlacementMutationValid(candidate, placementId, context);
  draft.working = canonicalizeNPCPlacementSnapshot(candidate);
  refreshNPCPlacementDraft(draft, context);
}

export function renameUnsavedNPCPlacement(
  draft: NPCPlacementDraft,
  placementId: string,
  nextPlacementId: string,
  context: NPCPlacementValidationContext
) {
  if (draft.persistedIds.has(placementId)) {
    throw new Error("Saved placement IDs are immutable.");
  }
  const candidate = cloneNPCPlacementSnapshot(draft.working);
  const placement = requirePlacement(candidate, placementId);
  placement.placementId = nextPlacementId;
  assertPlacementMutationValid(candidate, nextPlacementId, context);
  draft.working = canonicalizeNPCPlacementSnapshot(candidate);
  refreshNPCPlacementDraft(draft, context);
}

export function removeNPCPlacement(
  draft: NPCPlacementDraft,
  placementId: string,
  context: NPCPlacementValidationContext
) {
  const index = draft.working.placements.findIndex(
    (placement) => placement.placementId === placementId
  );
  if (index < 0) {
    throw new Error(`Unknown NPC placement "${placementId}".`);
  }
  draft.working.placements.splice(index, 1);
  refreshNPCPlacementDraft(draft, context);
}

export function resetNPCPlacementsForZone(
  draft: NPCPlacementDraft,
  zoneId: string,
  context: NPCPlacementValidationContext
) {
  const otherZones = draft.working.placements.filter(
    (placement) => placement.zoneId !== zoneId
  );
  const restored = draft.baseline.placements.filter(
    (placement) => placement.zoneId === zoneId
  );
  draft.working = canonicalizeNPCPlacementSnapshot({
    schemaVersion: 1,
    placements: [...otherZones, ...structuredClone(restored)]
  });
  refreshNPCPlacementDraft(draft, context);
}

export function serializeNPCPlacementDraft(
  draft: NPCPlacementDraft,
  context: NPCPlacementValidationContext
) {
  return validateAndCanonicalizeNPCPlacementSnapshot(
    draft.working,
    context
  );
}

export function assertSavedNPCPlacementsMatchDraft(
  draft: NPCPlacementDraft,
  savedInput: unknown,
  context: NPCPlacementValidationContext
) {
  const saved = validateAndCanonicalizeNPCPlacementSnapshot(
    savedInput,
    context
  );
  const working = serializeNPCPlacementDraft(draft, context);
  if (comparable(saved) !== comparable(working)) {
    throw new Error(
      "Saved NPC placement response does not match the submitted draft."
    );
  }
  return saved;
}

export function commitSavedNPCPlacements(
  draft: NPCPlacementDraft,
  savedInput: unknown,
  context: NPCPlacementValidationContext
) {
  const saved = assertSavedNPCPlacementsMatchDraft(
    draft,
    savedInput,
    context
  );
  draft.baseline = cloneNPCPlacementSnapshot(saved);
  draft.working = cloneNPCPlacementSnapshot(saved);
  draft.persistedIds = new Set(
    saved.placements.map(({ placementId }) => placementId)
  );
  draft.issues = [];
  draft.revision++;
}

export function placementIssues(
  draft: NPCPlacementDraft,
  placementId: string
) {
  return draft.issues.filter((entry) => entry.placementId === placementId);
}

function assertPlacementMutationValid(
  candidate: NPCPlacementSnapshotV1,
  placementId: string,
  context: NPCPlacementValidationContext
) {
  const issues = validateNPCPlacementSnapshot(candidate, context).filter(
    (entry) => entry.placementId === placementId
  );
  if (issues.length > 0) {
    throw new Error(issues[0]!.message);
  }
}

function requirePlacement(
  snapshot: NPCPlacementSnapshotV1,
  placementId: string
) {
  const placement = snapshot.placements.find(
    (candidate) => candidate.placementId === placementId
  );
  if (!placement) {
    throw new Error(`Unknown NPC placement "${placementId}".`);
  }
  return placement;
}

function comparable(snapshot: NPCPlacementSnapshotV1) {
  return JSON.stringify(canonicalizeNPCPlacementSnapshot(snapshot));
}

function comparableZone(
  snapshot: NPCPlacementSnapshotV1,
  zoneId: string
) {
  return JSON.stringify(
    canonicalizeNPCPlacementSnapshot({
      schemaVersion: 1,
      placements: snapshot.placements.filter(
        (placement) => placement.zoneId === zoneId
      )
    })
  );
}

