import { describe, expect, it, vi } from "vitest";
import type { MapSource } from "../maps/mapSource";
import type { GameplayMap } from "../maps/types";
import { collectWorldMaps } from "./collectWorldMaps";

describe("collectWorldMaps", () => {
  it("loads only saved source maps and returns detached values", async () => {
    const saved = [
      exampleMap("first", "grass"),
      exampleMap("second", "stone")
    ];
    const source: MapSource = {
      load: vi.fn(),
      loadAll: vi.fn(async () => saved)
    };

    const result = await collectWorldMaps(source);

    expect(source.load).not.toHaveBeenCalled();
    expect(source.loadAll).toHaveBeenCalledOnce();
    expect(result.map((map) => map.tiles[0]?.tileId)).toEqual([
      "grass",
      "stone"
    ]);

    result[0]!.tiles[0]!.tileId = "dirt";
    expect(saved[0]!.tiles[0]!.tileId).toBe("grass");
  });

  it("propagates a saved-source loading failure", async () => {
    const source: MapSource = {
      load: vi.fn(),
      loadAll: vi.fn(async () => {
        throw new Error("repository unavailable");
      })
    };

    await expect(collectWorldMaps(source)).rejects.toThrow(
      "repository unavailable"
    );
  });
});

function exampleMap(
  zoneId: string,
  tileId: "dirt" | "grass" | "sand" | "stone" | "water"
): GameplayMap {
  return {
    zoneId,
    width: 2,
    height: 2,
    originX: 0,
    originY: 0,
    tiles: [{ x: 0, y: 0, tileId, walkable: tileId !== "water" }]
  };
}
