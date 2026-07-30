import { describe, expect, it } from "vitest";
import { MAP_CATALOG } from "./catalog";

describe("MAP_CATALOG", () => {
  it("lists the three owned maps in story order", () => {
    expect(MAP_CATALOG.map((entry) => entry.zoneId)).toEqual([
      "rookguard_zone1",
      "rookguard_zone2",
      "zone_1"
    ]);
  });

  it("lazy-loads and validates every owned map", async () => {
    const maps = await Promise.all(MAP_CATALOG.map((entry) => entry.load()));

    expect(
      maps.map((map) => ({
        zoneId: map.zoneId,
        width: map.width,
        height: map.height,
        tileCount: map.tiles.length
      }))
    ).toEqual([
      {
        zoneId: "rookguard_zone1",
        width: 27,
        height: 26,
        tileCount: 209
      },
      {
        zoneId: "rookguard_zone2",
        width: 50,
        height: 50,
        tileCount: 2500
      },
      {
        zoneId: "zone_1",
        width: 26,
        height: 26,
        tileCount: 676
      }
    ]);
  });
});
