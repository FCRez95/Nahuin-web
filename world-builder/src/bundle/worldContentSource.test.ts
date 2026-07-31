import { afterEach, describe, expect, it, vi } from "vitest";
import rookguardZone1 from "../maps/data/rookguard_zone1.json";
import rookguardZone2 from "../maps/data/rookguard_zone2.json";
import zone1 from "../maps/data/zone_1.json";
import registry from "../registry/data/registry.json";
import monsterLairs from "../world/data/monster-lairs.json";
import npcPlacements from "../world/data/npc-placements.json";
import {
  DevelopmentWorldContentSource,
  EmbeddedWorldContentSource
} from "./worldContentSource";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("WorldContentSource", () => {
  it("loads and validates one complete development repository response", async () => {
    const responseBody = content();
    const fetchMock = vi.fn(async () => Response.json(responseBody));
    vi.stubGlobal("fetch", fetchMock);

    const loaded =
      await new DevelopmentWorldContentSource().loadAllContent();

    expect(fetchMock).toHaveBeenCalledWith("/__world-builder/content", {
      cache: "no-store"
    });
    expect(loaded.maps).toHaveLength(3);
    expect(loaded.registry.items.length).toBeGreaterThan(0);
    expect(loaded.npcPlacements.placements.length).toBeGreaterThan(0);
    expect(loaded.monsterLairs.lairs.length).toBeGreaterThan(0);
    loaded.registry.items[0]!.description = "Detached";
    expect(responseBody.registry.items[0]!.description).not.toBe("Detached");
  });

  it("assembles and validates preview content from embedded snapshots", async () => {
    const mapSource = {
      load: vi.fn(),
      loadAll: vi.fn(async () =>
        structuredClone([rookguardZone1, rookguardZone2, zone1]) as never
      )
    };

    const loaded =
      await new EmbeddedWorldContentSource(mapSource).loadAllContent();

    expect(mapSource.load).not.toHaveBeenCalled();
    expect(mapSource.loadAll).toHaveBeenCalledOnce();
    expect(loaded.maps.map(({ zoneId }) => zoneId)).toEqual([
      "rookguard_zone1",
      "rookguard_zone2",
      "zone_1"
    ]);
  });

  it("surfaces actionable development repository errors", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        Response.json(
          { error: "complete repository is invalid" },
          { status: 500, statusText: "Internal Server Error" }
        )
      )
    );

    await expect(
      new DevelopmentWorldContentSource().loadAllContent()
    ).rejects.toThrow("complete repository is invalid");
  });
});

function content() {
  return structuredClone({
    maps: [rookguardZone1, rookguardZone2, zone1],
    registry,
    npcPlacements,
    monsterLairs
  });
}
