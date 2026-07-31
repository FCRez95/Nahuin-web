import { describe, expect, it } from "vitest";
import rookguardOne from "../maps/data/rookguard_zone1.json";
import rookguardTwo from "../maps/data/rookguard_zone2.json";
import zoneOne from "../maps/data/zone_1.json";
import type { GameplayMap } from "../maps/types";
import registrySnapshot from "../registry/data/registry.json";
import type { ContentRegistryV1 } from "../registry/types";
import placementSnapshot from "./data/npc-placements.json";
import {
  cloneNPCPlacementSnapshot,
  serializeNPCPlacementSnapshot
} from "./canonicalizeNPCPlacements";
import {
  addNPCPlacement,
  commitSavedNPCPlacements,
  createNPCPlacementDraft,
  isNPCPlacementDraftDirty,
  isNPCPlacementZoneDirty,
  moveNPCPlacement,
  removeNPCPlacement,
  renameUnsavedNPCPlacement,
  resetNPCPlacementsForZone
} from "./npcPlacementDraft";
import type { NPCPlacementSnapshotV1 } from "./types";
import {
  isWalkableNPCPosition,
  validateAndCanonicalizeNPCPlacementSnapshot,
  validateNPCPlacementSnapshot
} from "./validateNPCPlacements";

const maps = [
  rookguardOne,
  rookguardTwo,
  zoneOne
] as GameplayMap[];
const registry = registrySnapshot as ContentRegistryV1;
const context = { maps, registry };
const snapshot = placementSnapshot as NPCPlacementSnapshotV1;

describe("owned NPC placement snapshot", () => {
  it("matches all ten current hard-coded runtime positions", () => {
    const canonical = validateAndCanonicalizeNPCPlacementSnapshot(
      snapshot,
      context
    );
    expect(canonical.placements).toHaveLength(10);
    expect(
      Object.fromEntries(
        canonical.placements.map((placement) => [
          placement.npcId,
          placement.position
        ])
      )
    ).toEqual({
      rookguard_crys: { x: 30, y: 31 },
      rookguard_dual_wielding_instructor: { x: 31, y: 31 },
      rookguard_dual_wielding_instructor_brother: { x: 2, y: 47 },
      rookguard_effective_combat_instructor: { x: 38, y: 34 },
      rookguard_gateway_crystal: { x: 6, y: 6 },
      rookguard_healer: { x: 28, y: 41 },
      rookguard_melee_weapons_instructor: { x: 25, y: 27 },
      rookguard_ranged_weapons_instructor: { x: 38, y: 27 },
      rookguard_shop_keeper: { x: 35, y: 41 },
      rookguard_support_skills_instructor: { x: 25, y: 34 }
    });
    expect(
      canonical.placements.every(
        (placement) => placement.placementId === `${placement.npcId}_1`
      )
    ).toBe(true);
  });

  it("serializes deterministically while preserving multiple instances and unplaced definitions", () => {
    const changed = cloneNPCPlacementSnapshot(snapshot);
    changed.placements.reverse();
    changed.placements.push({
      placementId: "rookguard_healer_2",
      npcId: "rookguard_healer",
      zoneId: "rookguard_zone2",
      position: { x: 12, y: 8 }
    });
    const first = serializeNPCPlacementSnapshot(changed);
    const second = serializeNPCPlacementSnapshot(
      cloneNPCPlacementSnapshot(changed)
    );
    expect(second).toBe(first);
    expect(first.endsWith("\n")).toBe(true);
    expect(first.endsWith("\n\n")).toBe(false);
    const parsed = JSON.parse(first) as NPCPlacementSnapshotV1;
    expect(parsed.placements.at(-1)?.placementId).toBe(
      "rookguard_support_skills_instructor_1"
    );
    expect(
      parsed.placements.filter(({ npcId }) => npcId === "rookguard_healer")
    ).toHaveLength(2);

    const noCrys = cloneNPCPlacementSnapshot(snapshot);
    noCrys.placements = noCrys.placements.filter(
      ({ npcId }) => npcId !== "rookguard_crys"
    );
    expect(validateNPCPlacementSnapshot(noCrys, context)).toEqual([]);
  });

  it("rejects malformed references, coordinates, terrain, radius footprints, and overlaps", () => {
    const duplicate = cloneNPCPlacementSnapshot(snapshot);
    duplicate.placements[1]!.placementId =
      duplicate.placements[0]!.placementId;
    expect(validateNPCPlacementSnapshot(duplicate, context)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ message: expect.stringContaining("duplicated") })
      ])
    );

    const missing = cloneNPCPlacementSnapshot(snapshot);
    missing.placements[0]!.npcId = "missing_npc";
    missing.placements[1]!.zoneId = "missing_zone";
    expect(validateNPCPlacementSnapshot(missing, context)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ message: "References a missing NPC definition." }),
        expect.objectContaining({ message: "References a missing gameplay map." })
      ])
    );

    const outside = cloneNPCPlacementSnapshot(snapshot);
    outside.placements[0]!.position.x = -1;
    expect(validateNPCPlacementSnapshot(outside, context)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({
          message: "Must be a non-negative safe integer."
        })
      ])
    );

    const voidMap = fixtureMap("void_zone", 4, 4, []);
    expect(
      isWalkableNPCPosition(voidMap, { x: 1, y: 1 }, 0.35)
    ).toBe(false);
    const footprintMap = fixtureMap("footprint_zone", 4, 4, [
      [1, 1],
      [2, 1]
    ]);
    expect(
      isWalkableNPCPosition(footprintMap, { x: 1, y: 1 }, 0.6)
    ).toBe(false);

    const overlap = cloneNPCPlacementSnapshot(snapshot);
    overlap.placements[1]!.position = {
      ...overlap.placements[0]!.position
    };
    expect(validateNPCPlacementSnapshot(overlap, context)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ message: expect.stringContaining("Overlaps") })
      ])
    );
  });
});

describe("NPC placement drafts", () => {
  it("adds duplicate kinds, renames only provisional IDs, moves, and commits", () => {
    const draft = createNPCPlacementDraft(snapshot, context);
    const placement = addNPCPlacement(
      draft,
      "rookguard_healer",
      "rookguard_zone2",
      { x: 10, y: 1 },
      context
    );
    expect(placement.placementId).toBe("rookguard_healer_2");
    expect(isNPCPlacementDraftDirty(draft)).toBe(true);
    renameUnsavedNPCPlacement(
      draft,
      placement.placementId,
      "village_healer",
      context
    );
    moveNPCPlacement(draft, "village_healer", { x: 11, y: 1 }, context);
    expect(
      draft.working.placements.find(
        ({ placementId }) => placementId === "village_healer"
      )?.position
    ).toEqual({ x: 11, y: 1 });

    commitSavedNPCPlacements(draft, draft.working, context);
    expect(isNPCPlacementDraftDirty(draft)).toBe(false);
    expect(() =>
      renameUnsavedNPCPlacement(
        draft,
        "village_healer",
        "renamed_again",
        context
      )
    ).toThrow(/immutable/);
  });

  it("rejects invalid placement and movement without partial mutation", () => {
    const draft = createNPCPlacementDraft(snapshot, context);
    const before = cloneNPCPlacementSnapshot(draft.working);
    expect(() =>
      addNPCPlacement(
        draft,
        "rookguard_healer",
        "rookguard_zone2",
        { x: 30, y: 31 },
        context
      )
    ).toThrow(/Overlaps/);
    expect(draft.working).toEqual(before);
    expect(() =>
      moveNPCPlacement(
        draft,
        "rookguard_healer_1",
        { x: -1, y: 0 },
        context
      )
    ).toThrow(/non-negative/);
    expect(draft.working).toEqual(before);
  });

  it("removes and resets only the selected zone", () => {
    const draft = createNPCPlacementDraft(snapshot, context);
    addNPCPlacement(
      draft,
      "rookguard_healer",
      "zone_1",
      { x: 3, y: 3 },
      context
    );
    removeNPCPlacement(draft, "rookguard_crys_1", context);
    expect(isNPCPlacementZoneDirty(draft, "zone_1")).toBe(true);
    expect(isNPCPlacementZoneDirty(draft, "rookguard_zone2")).toBe(true);

    resetNPCPlacementsForZone(draft, "rookguard_zone2", context);
    expect(isNPCPlacementZoneDirty(draft, "rookguard_zone2")).toBe(false);
    expect(isNPCPlacementZoneDirty(draft, "zone_1")).toBe(true);
    expect(
      draft.working.placements.some(
        ({ placementId }) => placementId === "rookguard_crys_1"
      )
    ).toBe(true);
  });
});

function fixtureMap(
  zoneId: string,
  width: number,
  height: number,
  walkableCells: Array<[number, number]>
): GameplayMap {
  return {
    zoneId,
    width,
    height,
    originX: 0,
    originY: 0,
    tiles: walkableCells.map(([x, y]) => ({
      x,
      y,
      tileId: "grass",
      walkable: true
    }))
  };
}
