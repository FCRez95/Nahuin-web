import { createHash } from "node:crypto";
import { describe, expect, it } from "vitest";
import type { GameplayMap } from "../maps/types";
import {
  createWorldBundle,
  sha256Hex,
  validateAndCanonicalizeWorldMaps,
  WORLD_BUNDLE_ZONE_IDS
} from "./worldBundle";

describe("World Bundle construction", () => {
  it("canonicalizes exact membership, map order, tile order, and sparse maps", async () => {
    const maps = fixtureMaps();
    maps.reverse();
    maps[2]!.tiles.reverse();

    const artifact = await createWorldBundle(maps);

    expect(artifact.bundle.maps.map((map) => map.zoneId)).toEqual([
      ...WORLD_BUNDLE_ZONE_IDS
    ]);
    expect(artifact.bundle.maps[0]!.tiles.map(({ x, y }) => [x, y])).toEqual([
      [0, 0],
      [1, 0],
      [2, 1]
    ]);
    expect(artifact.bundle.maps[0]!.tiles).toHaveLength(3);
    expect(artifact.totalTileCount).toBe(5);
    expect(Object.keys(artifact.bundle)).toEqual([
      "schemaVersion",
      "revision",
      "checksum",
      "maps"
    ]);
    expect(Object.keys(artifact.bundle.maps[0]!)).toEqual([
      "zoneId",
      "width",
      "height",
      "originX",
      "originY",
      "tiles"
    ]);
    expect(Object.keys(artifact.bundle.maps[0]!.tiles[0]!)).toEqual([
      "x",
      "y",
      "tileId",
      "walkable"
    ]);
    expect(artifact.json.endsWith("\n")).toBe(true);
    expect(artifact.json.endsWith("\n\n")).toBe(false);
  });

  it("produces byte-identical content metadata repeatedly", async () => {
    const first = await createWorldBundle(fixtureMaps());
    const second = await createWorldBundle(fixtureMaps());

    expect(second.json).toBe(first.json);
    expect(second.bundle.checksum).toBe(first.bundle.checksum);
    expect(second.bundle.revision).toBe(first.bundle.revision);
    expect(second.filename).toBe(first.filename);
    expect(first.bundle.checksum).toMatch(/^sha256:[0-9a-f]{64}$/);
    expect(first.bundle.revision).toMatch(/^world-[0-9a-f]{12}$/);
    expect(first.filename).toMatch(/^nahuin-world-[0-9a-f]{12}\.json$/);
  });

  it("matches an independent SHA-256 calculation", async () => {
    const artifact = await createWorldBundle(fixtureMaps());
    const independent = createHash("sha256")
      .update(artifact.canonicalPayload, "utf8")
      .digest("hex");

    expect(artifact.bundle.checksum).toBe(`sha256:${independent}`);
    expect(artifact.bundle.revision).toBe(
      `world-${independent.slice(0, 12)}`
    );
  });

  it("changes content addressing when one tile changes", async () => {
    const before = await createWorldBundle(fixtureMaps());
    const changed = fixtureMaps();
    changed[0]!.tiles[1]!.tileId = "water";
    changed[0]!.tiles[1]!.walkable = false;
    const after = await createWorldBundle(changed);

    expect(after.bundle.checksum).not.toBe(before.bundle.checksum);
    expect(after.bundle.revision).not.toBe(before.bundle.revision);
    expect(after.filename).not.toBe(before.filename);
  });

  it("uses Web Crypto-compatible UTF-8 SHA-256", async () => {
    expect(await sha256Hex("Nahuin")).toBe(
      "00823e6cb6510b7bd4750295513af3812610ac4440e82c685a32df10fe931155"
    );
  });
});

describe("World Bundle validation", () => {
  it("rejects missing, duplicate, unexpected, and malformed zone IDs", () => {
    expect(() =>
      validateAndCanonicalizeWorldMaps(fixtureMaps().slice(0, 2))
    ).toThrow(/missing zone_1/);
    expect(() =>
      validateAndCanonicalizeWorldMaps([
        ...fixtureMaps(),
        fixtureMaps()[0]
      ])
    ).toThrow(/duplicate zone "rookguard_zone1"/);

    const unexpected = fixtureMaps();
    unexpected[2]!.zoneId = "bonus_zone";
    expect(() => validateAndCanonicalizeWorldMaps(unexpected)).toThrow(
      /missing zone_1; unexpected bonus_zone/
    );

    const malformed = fixtureMaps();
    malformed[2]!.zoneId = "Zone 1";
    expect(() => validateAndCanonicalizeWorldMaps(malformed)).toThrow(
      /malformed zoneId/
    );
  });

  it.each([
    ["zero dimensions", (map: GameplayMap) => (map.width = 0), /positive integer/],
    [
      "unsafe dimensions",
      (map: GameplayMap) => (map.width = Number.MAX_SAFE_INTEGER),
      /too large for 64-pixel/
    ],
    ["non-zero origin", (map: GameplayMap) => (map.originY = 1), /only origin/],
    [
      "duplicate coordinates",
      (map: GameplayMap) => map.tiles.push({ ...map.tiles[0]! }),
      /duplicate tile coordinate/
    ],
    [
      "out-of-bounds coordinates",
      (map: GameplayMap) => (map.tiles[0]!.x = map.width),
      /is outside/
    ],
    [
      "unknown terrain",
      (map: GameplayMap) =>
        ((map.tiles[0] as unknown as { tileId: string }).tileId = "lava"),
      /unsupported terrain/
    ],
    [
      "malformed walkability",
      (map: GameplayMap) =>
        ((map.tiles[0] as unknown as { walkable: string }).walkable = "yes"),
      /must be a boolean/
    ]
  ])("rejects %s", (_label, mutate, expected) => {
    const maps = fixtureMaps();
    mutate(maps[0]!);
    expect(() => validateAndCanonicalizeWorldMaps(maps)).toThrow(expected);
  });

  it("rejects invalid hashing before producing an artifact", async () => {
    await expect(
      createWorldBundle(fixtureMaps(), async () => "not-a-digest")
    ).rejects.toThrow("invalid digest");
  });
});

function fixtureMaps(): GameplayMap[] {
  return [
    {
      zoneId: "rookguard_zone1",
      width: 4,
      height: 3,
      originX: 0,
      originY: 0,
      tiles: [
        { x: 2, y: 1, tileId: "water", walkable: false },
        { x: 1, y: 0, tileId: "grass", walkable: true },
        { x: 0, y: 0, tileId: "dirt", walkable: true }
      ]
    },
    {
      zoneId: "rookguard_zone2",
      width: 3,
      height: 2,
      originX: 0,
      originY: 0,
      tiles: [{ x: 2, y: 1, tileId: "stone", walkable: false }]
    },
    {
      zoneId: "zone_1",
      width: 2,
      height: 2,
      originX: 0,
      originY: 0,
      tiles: [{ x: 1, y: 1, tileId: "sand", walkable: true }]
    }
  ];
}
