import { Container, Sprite } from "pixi.js";
import { TILE_SIZE } from "../../game/constants";
import type { GameplayMap } from "../../shared/types";
import type { GameAssets } from "../assets/loadGameAssets";

export function renderMap(
  tileLayer: Container,
  map: GameplayMap,
  assets: GameAssets
) {
  tileLayer.removeChildren();

  for (const tile of map.tiles) {
    const texture = assets.terrainTextures[tile.tileId] ?? assets.terrainTextures.grass;
    const sprite = new Sprite(texture);
    sprite.width = TILE_SIZE;
    sprite.height = TILE_SIZE;
    sprite.x = tile.x * TILE_SIZE;
    sprite.y = (map.height - 1 - tile.y) * TILE_SIZE;
    sprite.alpha = tile.walkable ? 1 : 0.86;
    tileLayer.addChild(sprite);
  }
}
