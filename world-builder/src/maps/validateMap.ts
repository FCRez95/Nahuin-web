import {
  TERRAIN_TILE_IDS,
  type GameplayMap,
  type MapTile,
  type TerrainTileId
} from "./types";

const terrainTileIds = new Set<string>(TERRAIN_TILE_IDS);
const TILE_SIZE = 64;
const MAX_SAFE_MAP_DIMENSION = Math.floor(
  Number.MAX_SAFE_INTEGER / TILE_SIZE
);

export function validateGameplayMap(
  input: unknown,
  expectedZoneId: string
): GameplayMap {
  const value = record(input, `map ${expectedZoneId}`);
  const zoneId = text(value.zoneId, "zoneId");
  if (zoneId !== expectedZoneId) {
    throw new Error(
      `Map catalog expected zoneId "${expectedZoneId}" but the file declares "${zoneId}".`
    );
  }

  const width = positiveInteger(value.width, "width");
  const height = positiveInteger(value.height, "height");
  const originX = integer(value.originX, "originX");
  const originY = integer(value.originY, "originY");
  if (originX !== 0 || originY !== 0) {
    throw new Error(
      `Map "${zoneId}" has unsupported origin (${originX}, ${originY}); this browser supports only origin (0, 0).`
    );
  }

  if (!Array.isArray(value.tiles)) {
    throw new Error(`Map "${zoneId}" field "tiles" must be an array.`);
  }

  const occupiedCells = new Set<string>();
  const tiles = value.tiles.map((tile, index) =>
    validateTile(tile, index, zoneId, width, height, occupiedCells)
  );

  return {
    zoneId,
    width,
    height,
    originX,
    originY,
    tiles
  };
}

function validateTile(
  input: unknown,
  index: number,
  zoneId: string,
  width: number,
  height: number,
  occupiedCells: Set<string>
): MapTile {
  const value = record(input, `tile ${index}`);
  const x = integer(value.x, `tile ${index} x`);
  const y = integer(value.y, `tile ${index} y`);

  if (x < 0 || x >= width || y < 0 || y >= height) {
    throw new Error(
      `Map "${zoneId}" tile ${index} coordinate (${x}, ${y}) is outside ${width}×${height}.`
    );
  }

  const cellKey = `${x},${y}`;
  if (occupiedCells.has(cellKey)) {
    throw new Error(
      `Map "${zoneId}" contains duplicate tile coordinate (${x}, ${y}).`
    );
  }
  occupiedCells.add(cellKey);

  const tileId = text(value.tileId, `tile ${index} tileId`);
  if (!terrainTileIds.has(tileId)) {
    throw new Error(
      `Map "${zoneId}" tile (${x}, ${y}) references unsupported terrain "${tileId}".`
    );
  }

  if (typeof value.walkable !== "boolean") {
    throw new Error(
      `Map "${zoneId}" tile (${x}, ${y}) field "walkable" must be a boolean.`
    );
  }

  return {
    x,
    y,
    tileId: tileId as TerrainTileId,
    walkable: value.walkable
  };
}

function record(value: unknown, label: string): Record<string, unknown> {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new Error(`${label} must be a JSON object.`);
  }
  return value as Record<string, unknown>;
}

function text(value: unknown, label: string): string {
  if (typeof value !== "string" || value.trim() === "") {
    throw new Error(`${label} must be a non-empty string.`);
  }
  return value;
}

function integer(value: unknown, label: string): number {
  if (typeof value !== "number" || !Number.isInteger(value)) {
    throw new Error(`${label} must be an integer.`);
  }
  return value;
}

function positiveInteger(value: unknown, label: string): number {
  const result = integer(value, label);
  if (result <= 0) {
    throw new Error(`${label} must be a positive integer.`);
  }
  if (!Number.isSafeInteger(result)) {
    throw new Error(`${label} must be a safe integer.`);
  }
  if (result > MAX_SAFE_MAP_DIMENSION) {
    throw new Error(
      `${label} is too large for 64-pixel map coordinates.`
    );
  }
  return result;
}
