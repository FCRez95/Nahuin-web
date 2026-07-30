import { describe, expect, it } from "vitest";
import type { GameplayMap } from "../maps/types";
import {
  MAX_SAFE_MAP_DIMENSION,
  commitSavedMap,
  createMapDraft,
  expandMapDraft,
  getDraftTile,
  isDraftDirty,
  paintDraftCells,
  resetMapDraft,
  serializeMapDraft
} from "./draft";

describe("editable map drafts", () => {
  it.each([
    ["dirt", true],
    ["grass", true],
    ["sand", true],
    ["stone", false],
    ["water", false]
  ] as const)("paints %s with its canonical walkability", (tileId, walkable) => {
    const draft = createMapDraft(exampleMap());

    const result = paintDraftCells(draft, [{ x: 1, y: 1 }], tileId);

    expect(result.updates).toHaveLength(1);
    expect(getDraftTile(draft, { x: 1, y: 1 })).toEqual({
      x: 1,
      y: 1,
      tileId,
      walkable
    });
  });

  it("replaces noncanonical walkability and avoids duplicate coordinates", () => {
    const map = exampleMap();
    map.tiles.push({ x: 2, y: 1, tileId: "water", walkable: true });
    const draft = createMapDraft(map);

    paintDraftCells(draft, [{ x: 2, y: 1 }], "water");

    expect(getDraftTile(draft, { x: 2, y: 1 })?.walkable).toBe(false);
    expect(serializeMapDraft(draft).tiles).toHaveLength(2);
  });

  it("erases to sparse void and treats an empty erase as a no-op", () => {
    const draft = createMapDraft(exampleMap());

    expect(paintDraftCells(draft, [{ x: 0, y: 0 }], "erase").updates).toEqual([
      { x: 0, y: 0 }
    ]);
    expect(paintDraftCells(draft, [{ x: 2, y: 2 }], "erase").updates).toEqual(
      []
    );
    expect(serializeMapDraft(draft).tiles).toEqual([]);
  });

  it("ignores negative, fractional, and out-of-bounds coordinates", () => {
    const draft = createMapDraft(exampleMap());
    const result = paintDraftCells(
      draft,
      [
        { x: -1, y: 0 },
        { x: 0, y: -1 },
        { x: 4, y: 0 },
        { x: 0, y: 3 },
        { x: 1.5, y: 1 }
      ],
      "grass"
    );

    expect(result).toEqual({ updates: [], ignoredCoordinates: 5 });
    expect(isDraftDirty(draft)).toBe(false);
  });

  it("deduplicates coordinates and clears cell dirtiness when restored", () => {
    const draft = createMapDraft(exampleMap());

    expect(
      paintDraftCells(
        draft,
        [
          { x: 0, y: 0 },
          { x: 0, y: 0 }
        ],
        "stone"
      ).updates
    ).toHaveLength(1);
    expect(isDraftDirty(draft)).toBe(true);

    paintDraftCells(draft, [{ x: 0, y: 0 }], "grass");
    expect(isDraftDirty(draft)).toBe(false);
  });

  it("serializes deterministically by y then x", () => {
    const draft = createMapDraft(exampleMap());
    paintDraftCells(
      draft,
      [
        { x: 3, y: 2 },
        { x: 2, y: 0 },
        { x: 1, y: 2 }
      ],
      "sand"
    );

    expect(
      serializeMapDraft(draft).tiles.map(({ x, y }) => [x, y])
    ).toEqual([
      [0, 0],
      [2, 0],
      [1, 2],
      [3, 2]
    ]);
  });

  it("expands east and north without synthesizing tiles", () => {
    const draft = createMapDraft(exampleMap());

    expandMapDraft(draft, 8, 6);

    expect(serializeMapDraft(draft)).toMatchObject({
      width: 8,
      height: 6,
      originX: 0,
      originY: 0,
      tiles: [{ x: 0, y: 0, tileId: "grass", walkable: true }]
    });
    expect(isDraftDirty(draft)).toBe(true);
  });

  it.each([
    ["shrink width", 3, 3, /Shrinking/],
    ["shrink height", 4, 2, /Shrinking/],
    ["unchanged", 4, 3, /larger width or height/],
    ["fraction", 4.5, 3, /positive safe integer/],
    ["zero", 4, 0, /positive safe integer/],
    ["unsafe pixels", MAX_SAFE_MAP_DIMENSION + 1, 3, /too large/]
  ])("rejects %s expansion", (_name, width, height, expected) => {
    const draft = createMapDraft(exampleMap());
    expect(() => expandMapDraft(draft, width, height)).toThrow(expected);
    expect(serializeMapDraft(draft)).toMatchObject({ width: 4, height: 3 });
  });

  it("resets dimensions, tiles, and dirty state to the owned snapshot", () => {
    const draft = createMapDraft(exampleMap());
    paintDraftCells(draft, [{ x: 2, y: 2 }], "water");
    expandMapDraft(draft, 7, 5);

    resetMapDraft(draft);

    expect(serializeMapDraft(draft)).toEqual(exampleMap());
    expect(isDraftDirty(draft)).toBe(false);
  });

  it("promotes a saved map to the reset baseline in place", () => {
    const draft = createMapDraft(exampleMap());
    paintDraftCells(draft, [{ x: 2, y: 2 }], "water");
    expandMapDraft(draft, 7, 5);
    const saved = serializeMapDraft(draft);

    commitSavedMap(draft, saved);

    expect(isDraftDirty(draft)).toBe(false);
    expect(serializeMapDraft(draft)).toEqual(saved);
    paintDraftCells(draft, [{ x: 2, y: 2 }], "sand");
    resetMapDraft(draft);
    expect(serializeMapDraft(draft)).toEqual(saved);
  });

  it("does not advance the baseline for a mismatched save response", () => {
    const draft = createMapDraft(exampleMap());
    paintDraftCells(draft, [{ x: 2, y: 2 }], "water");
    const mismatch = serializeMapDraft(draft);
    mismatch.tiles[1]!.tileId = "sand";

    expect(() => commitSavedMap(draft, mismatch)).toThrow(
      /tiles do not match/
    );
    expect(isDraftDirty(draft)).toBe(true);
    resetMapDraft(draft);
    expect(serializeMapDraft(draft)).toEqual(exampleMap());
  });
});

function exampleMap(): GameplayMap {
  return {
    zoneId: "test_zone",
    width: 4,
    height: 3,
    originX: 0,
    originY: 0,
    tiles: [{ x: 0, y: 0, tileId: "grass", walkable: true }]
  };
}
