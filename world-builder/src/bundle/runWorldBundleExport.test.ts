import { describe, expect, it, vi } from "vitest";
import type { MapSource } from "../maps/mapSource";
import type { GameplayMap, TerrainTileId } from "../maps/types";
import { collectWorldMaps } from "./collectWorldMaps";
import { runWorldBundleExport } from "./runWorldBundleExport";
import { createWorldBundle } from "./worldBundle";

describe("runWorldBundleExport", () => {
  it("exports all saved maps before any map has been selected", async () => {
    const source = fixtureSource();
    const download = vi.fn();

    const artifact = await runWorldBundleExport(
      source,
      {
        collectWorldMaps,
        createWorldBundle,
        downloadWorldBundle: download
      }
    );

    expect(source.load).not.toHaveBeenCalled();
    expect(source.loadAll).toHaveBeenCalledOnce();
    expect(artifact.bundle.maps).toHaveLength(3);
    expect(download).toHaveBeenCalledOnce();
    expect(download).toHaveBeenCalledWith(artifact);
  });

  it("cannot substitute an edited draft for saved source content", async () => {
    const source = fixtureSource();
    const unsavedDraft = map("rookguard_zone1", "water", 5);
    const download = vi.fn();

    const artifact = await runWorldBundleExport(
      source,
      {
        collectWorldMaps,
        createWorldBundle,
        downloadWorldBundle: download
      }
    );

    expect(artifact.bundle.maps[0]!.width).toBe(2);
    expect(artifact.bundle.maps[0]!.tiles[0]!.tileId).toBe("grass");
    expect(unsavedDraft.tiles[0]!.tileId).toBe("water");
  });

  it("never enters the download boundary after loading or hashing fails", async () => {
    const loadingDownload = vi.fn();
    const loadingSource = fixtureSource();
    vi.mocked(loadingSource.loadAll).mockRejectedValueOnce(
      new Error("repository failed")
    );

    await expect(
      runWorldBundleExport(loadingSource, {
        collectWorldMaps,
        createWorldBundle,
        downloadWorldBundle: loadingDownload
      })
    ).rejects.toThrow("repository failed");
    expect(loadingDownload).not.toHaveBeenCalled();

    const hashingDownload = vi.fn();
    const hashingFailure = vi.fn(async () => {
      throw new Error("hashing failed");
    });
    await expect(
      runWorldBundleExport(fixtureSource(), {
        collectWorldMaps,
        createWorldBundle: hashingFailure,
        downloadWorldBundle: hashingDownload
      })
    ).rejects.toThrow("hashing failed");
    expect(hashingDownload).not.toHaveBeenCalled();
  });
});

function fixtureSource(): MapSource {
  const maps = [
    map("rookguard_zone1", "grass"),
    map("rookguard_zone2", "stone"),
    map("zone_1", "sand")
  ];
  return {
    load: vi.fn(async (zoneId: string) => {
      const found = maps.find((candidate) => candidate.zoneId === zoneId);
      if (!found) {
        throw new Error(`missing ${zoneId}`);
      }
      return cloneMap(found);
    }),
    loadAll: vi.fn(async () => maps.map(cloneMap))
  };
}

function map(
  zoneId: string,
  tileId: TerrainTileId,
  width = 2
): GameplayMap {
  return {
    zoneId,
    width,
    height: 2,
    originX: 0,
    originY: 0,
    tiles: [
      {
        x: 0,
        y: 0,
        tileId,
        walkable: !["stone", "water"].includes(tileId)
      }
    ]
  };
}

function cloneMap(value: GameplayMap): GameplayMap {
  return {
    ...value,
    tiles: value.tiles.map((tile) => ({ ...tile }))
  };
}
