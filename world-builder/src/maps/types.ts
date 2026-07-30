export const TERRAIN_TILE_IDS = [
  "dirt",
  "grass",
  "sand",
  "stone",
  "water"
] as const;

export type TerrainTileId = (typeof TERRAIN_TILE_IDS)[number];

export type MapTile = {
  x: number;
  y: number;
  tileId: TerrainTileId;
  walkable: boolean;
};

export type GameplayMap = {
  zoneId: string;
  width: number;
  height: number;
  originX: number;
  originY: number;
  tiles: MapTile[];
};
