import { Assets, Texture } from "pixi.js";

export type GameAssets = {
  terrainTextures: Record<string, Texture>;
};

export async function loadGameAssets(): Promise<GameAssets> {
  const [grass, dirt, sand, stone, water] = await Promise.all([
    Assets.load<Texture>("/assets/terrain/grass.png"),
    Assets.load<Texture>("/assets/terrain/dirt.png"),
    Assets.load<Texture>("/assets/terrain/sand.png"),
    Assets.load<Texture>("/assets/terrain/stone.png"),
    Assets.load<Texture>("/assets/terrain/water.png")
  ]);

  return {
    terrainTextures: {
      dirt,
      grass,
      sand,
      stone,
      water
    }
  };
}
