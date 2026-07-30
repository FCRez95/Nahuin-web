import { describe, expect, it } from "vitest";
import {
  MAX_AREA_PAINT_CELLS,
  inclusiveRectangleCellCount,
  inclusiveRectangleCells,
  rasterizeCellLine,
  rasterizedLineCellCount
} from "./gestures";

describe("paint gestures", () => {
  it.each([
    [{ x: 1, y: 2 }, { x: 3, y: 4 }],
    [{ x: 3, y: 4 }, { x: 1, y: 2 }],
    [{ x: 1, y: 4 }, { x: 3, y: 2 }],
    [{ x: 3, y: 2 }, { x: 1, y: 4 }]
  ])("enumerates an inclusive rectangle in every drag direction", (start, end) => {
    expect(inclusiveRectangleCellCount(start, end)).toBe(9);
    expect(inclusiveRectangleCells(start, end)).toEqual([
      { x: 1, y: 2 },
      { x: 2, y: 2 },
      { x: 3, y: 2 },
      { x: 1, y: 3 },
      { x: 2, y: 3 },
      { x: 3, y: 3 },
      { x: 1, y: 4 },
      { x: 2, y: 4 },
      { x: 3, y: 4 }
    ]);
  });

  it("treats an area click as one cell", () => {
    expect(inclusiveRectangleCells({ x: 7, y: 9 }, { x: 7, y: 9 })).toEqual([
      { x: 7, y: 9 }
    ]);
  });

  it("rejects an oversized area before allocation", () => {
    const end = { x: MAX_AREA_PAINT_CELLS, y: 0 };
    expect(inclusiveRectangleCellCount({ x: 0, y: 0 }, end)).toBe(
      MAX_AREA_PAINT_CELLS + 1
    );
    expect(() => inclusiveRectangleCells({ x: 0, y: 0 }, end)).toThrow(
      /the limit is 50,000/
    );
  });

  it.each([
    [
      { x: 0, y: 0 },
      { x: 4, y: 0 },
      [
        { x: 0, y: 0 },
        { x: 1, y: 0 },
        { x: 2, y: 0 },
        { x: 3, y: 0 },
        { x: 4, y: 0 }
      ]
    ],
    [
      { x: 0, y: 0 },
      { x: 3, y: 3 },
      [
        { x: 0, y: 0 },
        { x: 1, y: 1 },
        { x: 2, y: 2 },
        { x: 3, y: 3 }
      ]
    ],
    [
      { x: 3, y: 3 },
      { x: 1, y: 0 },
      [
        { x: 3, y: 3 },
        { x: 2, y: 2 },
        { x: 2, y: 1 },
        { x: 1, y: 0 }
      ]
    ]
  ])("rasterizes brush movement without gaps", (start, end, expected) => {
    expect(rasterizeCellLine(start, end)).toEqual(expected);
    expect(rasterizedLineCellCount(start, end)).toBe(expected.length);
  });
});
