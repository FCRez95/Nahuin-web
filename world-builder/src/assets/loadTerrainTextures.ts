import { Assets, Texture } from "pixi.js";
import { TERRAIN_DEFINITIONS } from "../maps/terrain";
import type { TerrainTileId } from "../maps/types";

export type TerrainTextures = Record<TerrainTileId, Texture>;

export async function loadTerrainTextures(): Promise<TerrainTextures> {
  const entries = await Promise.all(
    TERRAIN_DEFINITIONS.map(async ({ tileId, texturePath }) => {
      try {
        const texture = await Assets.load<Texture>(texturePath);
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
