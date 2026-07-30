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
  return {
    width: width * TILE_SIZE,
    height: height * TILE_SIZE
  };
}

export function fitTransform(
  mapSize: Size,
  viewportSize: Size
): ViewTransform {
  requirePositiveSize(mapSize, "map");
  requirePositiveSize(viewportSize, "viewport");

  const availableWidth = Math.max(1, viewportSize.width - FIT_PADDING * 2);
  const availableHeight = Math.max(1, viewportSize.height - FIT_PADDING * 2);
  const scale = clamp(
    Math.min(
      1,
      availableWidth / mapSize.width,
      availableHeight / mapSize.height
    ),
    MIN_ZOOM,
    MAX_ZOOM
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
  viewportSize: Size
): ViewTransform {
  const scale = clamp(requestedScale, MIN_ZOOM, MAX_ZOOM);
  const worldX = (anchor.x - transform.x) / transform.scale;
  const worldY = (anchor.y - transform.y) / transform.scale;

  return clampTransform(
    {
      scale,
      x: anchor.x - worldX * scale,
      y: anchor.y - worldY * scale
    },
    mapSize,
    viewportSize
  );
}

export function panBy(
  transform: ViewTransform,
  delta: Point,
  mapSize: Size,
  viewportSize: Size
): ViewTransform {
  return clampTransform(
    {
      ...transform,
      x: transform.x + delta.x,
      y: transform.y + delta.y
    },
    mapSize,
    viewportSize
  );
}

export function clampTransform(
  transform: ViewTransform,
  mapSize: Size,
  viewportSize: Size
): ViewTransform {
  requirePositiveSize(mapSize, "map");
  requirePositiveSize(viewportSize, "viewport");

  const scale = clamp(transform.scale, MIN_ZOOM, MAX_ZOOM);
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
