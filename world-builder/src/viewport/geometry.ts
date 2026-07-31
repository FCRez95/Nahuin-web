export const TILE_SIZE = 64;
export const MIN_ZOOM = 0.1;
export const MAX_ZOOM = 4;
export const FIT_PADDING = 32;

export type Point = {
  x: number;
  y: number;
};

export type Size = {
  width: number;
  height: number;
};

export type ViewTransform = Point & {
  scale: number;
};

export function mapPixelSize(width: number, height: number): Size {
  const size = {
    width: width * TILE_SIZE,
    height: height * TILE_SIZE
  };
  if (
    !Number.isSafeInteger(width) ||
    !Number.isSafeInteger(height) ||
    width <= 0 ||
    height <= 0 ||
    !Number.isSafeInteger(size.width) ||
    !Number.isSafeInteger(size.height)
  ) {
    throw new Error("Map dimensions must convert to safe 64-pixel sizes.");
  }
  return size;
}

export function fitTransform(
  mapSize: Size,
  viewportSize: Size
): ViewTransform {
  requirePositiveSize(mapSize, "map");
  requirePositiveSize(viewportSize, "viewport");

  const availableWidth = Math.max(1, viewportSize.width - FIT_PADDING * 2);
  const availableHeight = Math.max(1, viewportSize.height - FIT_PADDING * 2);
  const scale = Math.min(
    1,
    availableWidth / mapSize.width,
    availableHeight / mapSize.height
  );

  return {
    scale,
    x: (viewportSize.width - mapSize.width * scale) / 2,
    y: (viewportSize.height - mapSize.height * scale) / 2
  };
}

export function zoomAt(
  transform: ViewTransform,
  requestedScale: number,
  anchor: Point,
  mapSize: Size,
  viewportSize: Size,
  minimumScale = MIN_ZOOM
): ViewTransform {
  const scale = clamp(requestedScale, minimumScale, MAX_ZOOM);
  const worldX = (anchor.x - transform.x) / transform.scale;
  const worldY = (anchor.y - transform.y) / transform.scale;

  return clampTransform(
    {
      scale,
      x: anchor.x - worldX * scale,
      y: anchor.y - worldY * scale
    },
    mapSize,
    viewportSize,
    minimumScale
  );
}

export function panBy(
  transform: ViewTransform,
  delta: Point,
  mapSize: Size,
  viewportSize: Size,
  minimumScale = MIN_ZOOM
): ViewTransform {
  return clampTransform(
    {
      ...transform,
      x: transform.x + delta.x,
      y: transform.y + delta.y
    },
    mapSize,
    viewportSize,
    minimumScale
  );
}

export function clampTransform(
  transform: ViewTransform,
  mapSize: Size,
  viewportSize: Size,
  minimumScale = MIN_ZOOM
): ViewTransform {
  requirePositiveSize(mapSize, "map");
  requirePositiveSize(viewportSize, "viewport");

  const scale = clamp(transform.scale, minimumScale, MAX_ZOOM);
  return {
    scale,
    x: clampAxis(transform.x, mapSize.width * scale, viewportSize.width),
    y: clampAxis(transform.y, mapSize.height * scale, viewportSize.height)
  };
}

export function tilePixelPosition(mapHeight: number, tile: Point): Point {
  return {
    x: tile.x * TILE_SIZE,
    y: (mapHeight - 1 - tile.y) * TILE_SIZE
  };
}

export function cellCenterPixelPosition(
  mapHeight: number,
  cell: Point
): Point {
  const topLeft = tilePixelPosition(mapHeight, cell);
  return {
    x: topLeft.x + TILE_SIZE / 2,
    y: topLeft.y + TILE_SIZE / 2
  };
}

export function minimumZoomForMap(mapSize: Size, viewportSize: Size) {
  return Math.min(MIN_ZOOM, fitTransform(mapSize, viewportSize).scale);
}

export function screenPointToMapCell(
  screen: Point,
  transform: ViewTransform,
  mapWidth: number,
  mapHeight: number,
  clampToBounds = false
): Point | undefined {
  const mapSize = mapPixelSize(mapWidth, mapHeight);
  const worldX = (screen.x - transform.x) / transform.scale;
  const worldY = (screen.y - transform.y) / transform.scale;
  if (
    !clampToBounds &&
    (worldX < 0 ||
      worldX >= mapSize.width ||
      worldY < 0 ||
      worldY >= mapSize.height)
  ) {
    return undefined;
  }

  const x = clamp(Math.floor(worldX / TILE_SIZE), 0, mapWidth - 1);
  const rowFromTop = clamp(
    Math.floor(worldY / TILE_SIZE),
    0,
    mapHeight - 1
  );
  return {
    x,
    y: mapHeight - 1 - rowFromTop
  };
}

function clampAxis(offset: number, contentSize: number, viewportSize: number) {
  if (contentSize <= viewportSize) {
    return (viewportSize - contentSize) / 2;
  }
  return clamp(offset, viewportSize - contentSize, 0);
}

function requirePositiveSize(size: Size, label: string) {
  if (
    !Number.isFinite(size.width) ||
    !Number.isFinite(size.height) ||
    size.width <= 0 ||
    size.height <= 0
  ) {
    throw new Error(`${label} size must be positive and finite.`);
  }
}

function clamp(value: number, minimum: number, maximum: number) {
  return Math.min(maximum, Math.max(minimum, value));
}
