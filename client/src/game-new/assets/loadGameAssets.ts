import { Assets, Texture } from "pixi.js";

export type GameAssets = {
  lootTexture: Texture;
  terrainTextures: Record<string, Texture>;
};

export async function loadGameAssets(): Promise<GameAssets> {
  const [grass, dirt, sand, stone, water, lootTexture] = await Promise.all([
    Assets.load<Texture>("/assets/terrain/grass.png"),
    Assets.load<Texture>("/assets/terrain/dirt.png"),
    Assets.load<Texture>("/assets/terrain/sand.png"),
    Assets.load<Texture>("/assets/terrain/stone.png"),
    Assets.load<Texture>("/assets/terrain/water.png"),
    Assets.load<Texture>("/assets/items/loot_bag.png")
  ]);

  return {
    lootTexture,
    terrainTextures: {
      dirt,
      grass,
      sand,
      stone,
      water
    }
  };
}
