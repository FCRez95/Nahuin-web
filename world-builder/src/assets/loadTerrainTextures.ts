import { Assets, Texture } from "pixi.js";
import {
  TERRAIN_TILE_IDS,
  type TerrainTileId
} from "../maps/types";

export type TerrainTextures = Record<TerrainTileId, Texture>;

export async function loadTerrainTextures(): Promise<TerrainTextures> {
  const entries = await Promise.all(
    TERRAIN_TILE_IDS.map(async (tileId) => {
      try {
        const texture = await Assets.load<Texture>(
          `/assets/terrain/${tileId}.png`
        );
        return [tileId, texture] as const;
      } catch (error) {
        const reason = error instanceof Error ? error.message : String(error);
        throw new Error(
          `Unable to load terrain texture "${tileId}": ${reason}`
        );
      }
    })
  );

  return Object.fromEntries(entries) as TerrainTextures;
}
