import {
  ERASE_MATERIAL,
  getTerrainDefinition,
  type PaintMaterial
} from "../maps/terrain";
import type { GameplayMap, MapTile } from "../maps/types";

const TILE_SIZE = 64;
export const MAX_SAFE_MAP_DIMENSION = Math.floor(
  Number.MAX_SAFE_INTEGER / TILE_SIZE
);

export type MapCell = {
  x: number;
  y: number;
};

export type TileUpdate = MapCell & {
  tile?: MapTile;
};

export type EditableMapDraft = {
  readonly zoneId: string;
  readonly originX: 0;
  readonly originY: 0;
  baseWidth: number;
  baseHeight: number;
  baseTiles: ReadonlyMap<string, MapTile>;
  width: number;
  height: number;
  tiles: Map<string, MapTile>;
  changedCells: Set<string>;
};

export type PaintResult = {
  updates: TileUpdate[];
  ignoredCoordinates: number;
};

export function createMapDraft(map: GameplayMap): EditableMapDraft {
  if (map.originX !== 0 || map.originY !== 0) {
    throw new Error("Editable map drafts support only origin (0, 0).");
  }

  const baseTiles = indexTiles(map.tiles);
  return {
    zoneId: map.zoneId,
    originX: 0,
    originY: 0,
    baseWidth: map.width,
    baseHeight: map.height,
    baseTiles,
    width: map.width,
    height: map.height,
    tiles: cloneTileIndex(baseTiles),
    changedCells: new Set()
  };
}

export function paintDraftCells(
  draft: EditableMapDraft,
  coordinates: Iterable<MapCell>,
  material: PaintMaterial
): PaintResult {
  const updates: TileUpdate[] = [];
  const visited = new Set<string>();
  let ignoredCoordinates = 0;

  for (const coordinate of coordinates) {
    if (!isIntegerCell(coordinate) || !isCellInDraft(draft, coordinate)) {
      ignoredCoordinates += 1;
      continue;
    }

    const key = cellKey(coordinate);
    if (visited.has(key)) {
      continue;
    }
    visited.add(key);

    const current = draft.tiles.get(key);
    const next =
      material === ERASE_MATERIAL
        ? undefined
        : createPaintedTile(coordinate, material);
    if (tilesEqual(current, next)) {
      continue;
    }

    if (next) {
      draft.tiles.set(key, next);
    } else {
      draft.tiles.delete(key);
    }
    synchronizeCellDirtyState(draft, key);
    updates.push(next ? { ...coordinate, tile: { ...next } } : { ...coordinate });
  }

  return { updates, ignoredCoordinates };
}

export function expandMapDraft(
  draft: EditableMapDraft,
  width: number,
  height: number
) {
  validateDimension(width, "Width");
  validateDimension(height, "Height");

  if (width < draft.width || height < draft.height) {
    throw new Error("Shrinking is not available in this editor slice.");
  }
  if (width === draft.width && height === draft.height) {
    throw new Error("Enter a larger width or height to expand the map.");
  }

  draft.width = width;
  draft.height = height;
}

export function resetMapDraft(draft: EditableMapDraft) {
  draft.width = draft.baseWidth;
  draft.height = draft.baseHeight;
  draft.tiles = cloneTileIndex(draft.baseTiles);
  draft.changedCells.clear();
}

export function assertSavedMapMatchesDraft(
  draft: EditableMapDraft,
  savedMap: GameplayMap
) {
  if (savedMap.zoneId !== draft.zoneId) {
    throw new Error(
      `Saved map "${savedMap.zoneId}" does not match draft "${draft.zoneId}".`
    );
  }
  if (savedMap.originX !== 0 || savedMap.originY !== 0) {
    throw new Error("Saved map baselines support only origin (0, 0).");
  }
  if (savedMap.width !== draft.width || savedMap.height !== draft.height) {
    throw new Error(
      `Saved map "${savedMap.zoneId}" dimensions do not match its draft.`
    );
  }

  const savedTiles = indexTiles(savedMap.tiles);
  if (savedTiles.size !== draft.tiles.size) {
    throw new Error(
      `Saved map "${savedMap.zoneId}" tiles do not match its draft.`
    );
  }
  for (const [key, tile] of draft.tiles) {
    if (!tilesEqual(tile, savedTiles.get(key))) {
      throw new Error(
        `Saved map "${savedMap.zoneId}" tiles do not match its draft.`
      );
    }
  }
}

export function commitSavedMap(
  draft: EditableMapDraft,
  savedMap: GameplayMap
) {
  assertSavedMapMatchesDraft(draft, savedMap);
  draft.baseWidth = savedMap.width;
  draft.baseHeight = savedMap.height;
  draft.baseTiles = indexTiles(savedMap.tiles);
  draft.changedCells.clear();
}

export function isDraftDirty(draft: EditableMapDraft) {
  return (
    draft.width !== draft.baseWidth ||
    draft.height !== draft.baseHeight ||
    draft.changedCells.size > 0
  );
}

export function getDraftTile(
  draft: EditableMapDraft,
  coordinate: MapCell
): MapTile | undefined {
  const tile = draft.tiles.get(cellKey(coordinate));
  return tile ? { ...tile } : undefined;
}

export function serializeMapDraft(draft: EditableMapDraft): GameplayMap {
  return {
    zoneId: draft.zoneId,
    width: draft.width,
    height: draft.height,
    originX: draft.originX,
    originY: draft.originY,
    tiles: [...draft.tiles.values()]
      .map((tile) => ({ ...tile }))
      .sort((left, right) => left.y - right.y || left.x - right.x)
  };
}

export function cellKey(coordinate: MapCell) {
  return `${coordinate.x},${coordinate.y}`;
}

function validateDimension(value: number, label: string) {
  if (!Number.isSafeInteger(value) || value <= 0) {
    throw new Error(`${label} must be a positive safe integer.`);
  }
  if (value > MAX_SAFE_MAP_DIMENSION) {
    throw new Error(
      `${label} is too large to convert safely into 64-pixel map coordinates.`
    );
  }
}

function createPaintedTile(
  coordinate: MapCell,
  tileId: Exclude<PaintMaterial, typeof ERASE_MATERIAL>
): MapTile {
  return {
    ...coordinate,
    tileId,
    walkable: getTerrainDefinition(tileId).defaultWalkable
  };
}

function isIntegerCell(coordinate: MapCell) {
  return Number.isInteger(coordinate.x) && Number.isInteger(coordinate.y);
}

function isCellInDraft(draft: EditableMapDraft, coordinate: MapCell) {
  return (
    coordinate.x >= 0 &&
    coordinate.x < draft.width &&
    coordinate.y >= 0 &&
    coordinate.y < draft.height
  );
}

function synchronizeCellDirtyState(
  draft: EditableMapDraft,
  key: string
) {
  if (tilesEqual(draft.baseTiles.get(key), draft.tiles.get(key))) {
    draft.changedCells.delete(key);
  } else {
    draft.changedCells.add(key);
  }
}

function tilesEqual(left: MapTile | undefined, right: MapTile | undefined) {
  if (!left || !right) {
    return left === right;
  }
  return (
    left.x === right.x &&
    left.y === right.y &&
    left.tileId === right.tileId &&
    left.walkable === right.walkable
  );
}

function indexTiles(tiles: readonly MapTile[]) {
  return new Map(
    tiles.map((tile) => [cellKey(tile), { ...tile }] as const)
  );
}

function cloneTileIndex(tiles: ReadonlyMap<string, MapTile>) {
  return new Map(
    [...tiles].map(([key, tile]) => [key, { ...tile }] as const)
  );
}
