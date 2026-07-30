import { describe, expect, it } from "vitest";
import { validateGameplayMap } from "./validateMap";

describe("validateGameplayMap", () => {
  it("accepts sparse maps without synthesizing missing cells", () => {
    const map = validateGameplayMap(validMap(), "test_zone");

    expect(map.tiles).toEqual([
      { x: 0, y: 0, tileId: "grass", walkable: true }
    ]);
    expect(map.width * map.height).toBe(12);
  });

  it("returns detached map and tile objects", () => {
    const input = validMap();
    const map = validateGameplayMap(input, "test_zone");

    expect(map).not.toBe(input);
    expect(map.tiles).not.toBe(input.tiles);
    expect(map.tiles[0]).not.toBe(input.tiles[0]);
  });

  it("rejects a catalog and file zone mismatch", () => {
    expect(() => validateGameplayMap(validMap(), "another_zone")).toThrow(
      /expected zoneId "another_zone"/
    );
  });

  it.each([
    ["zero width", { width: 0 }, /width must be a positive integer/],
    ["fractional height", { height: 2.5 }, /height must be an integer/],
    ["non-zero x origin", { originX: 1 }, /unsupported origin/],
    ["non-zero y origin", { originY: -1 }, /unsupported origin/]
  ])("rejects %s", (_name, patch, expected) => {
    expect(() =>
      validateGameplayMap({ ...validMap(), ...patch }, "test_zone")
    ).toThrow(expected);
  });

  it("rejects duplicate tile coordinates", () => {
    const input = validMap();
    input.tiles.push({ ...input.tiles[0] });

    expect(() => validateGameplayMap(input, "test_zone")).toThrow(
      /duplicate tile coordinate/
    );
  });

  it.each([
    ["negative x", { x: -1, y: 0 }, /outside 4×3/],
    ["x equal to width", { x: 4, y: 0 }, /outside 4×3/],
    ["negative y", { x: 0, y: -1 }, /outside 4×3/],
    ["y equal to height", { x: 0, y: 3 }, /outside 4×3/]
  ])("rejects %s", (_name, coordinate, expected) => {
    const input = validMap();
    input.tiles[0] = { ...input.tiles[0], ...coordinate };

    expect(() => validateGameplayMap(input, "test_zone")).toThrow(expected);
  });

  it("rejects unknown terrain", () => {
    const input = validMap();
    input.tiles[0].tileId = "lava";

    expect(() => validateGameplayMap(input, "test_zone")).toThrow(
      /unsupported terrain "lava"/
    );
  });

  it("rejects malformed walkability", () => {
    const input: Record<string, unknown> = validMap();
    input.tiles = [
      { x: 0, y: 0, tileId: "grass", walkable: "sometimes" }
    ];

    expect(() => validateGameplayMap(input, "test_zone")).toThrow(
      /"walkable" must be a boolean/
    );
  });
});

function validMap() {
  return {
    zoneId: "test_zone",
    width: 4,
    height: 3,
    originX: 0,
    originY: 0,
    tiles: [{ x: 0, y: 0, tileId: "grass", walkable: true }]
  };
}
