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

    expect(maps.map((map) => map.zoneId)).toEqual(
      MAP_CATALOG.map((entry) => entry.zoneId)
    );
    for (const map of maps) {
      expect(map.width).toBeGreaterThan(0);
      expect(map.height).toBeGreaterThan(0);
      expect(map.tiles.length).toBeLessThanOrEqual(map.width * map.height);
    }
  });
});
