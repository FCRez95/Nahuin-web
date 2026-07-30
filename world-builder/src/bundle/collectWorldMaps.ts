import type { MapSource } from "../maps/mapSource";
import type { GameplayMap } from "../maps/types";

export async function collectWorldMaps(
  source: MapSource
): Promise<GameplayMap[]> {
  return (await source.loadAll()).map(cloneGameplayMap);
}

function cloneGameplayMap(map: GameplayMap): GameplayMap {
  return {
    zoneId: map.zoneId,
    width: map.width,
    height: map.height,
    originX: map.originX,
    originY: map.originY,
    tiles: map.tiles.map((tile) => ({
      x: tile.x,
      y: tile.y,
      tileId: tile.tileId,
      walkable: tile.walkable
    }))
  };
}
