import { describe, expect, it } from "vitest";
import {
  FIT_PADDING,
  MAX_ZOOM,
  MIN_ZOOM,
  TILE_SIZE,
  cellCenterPixelPosition,
  clampTransform,
  fitTransform,
  mapPixelSize,
  minimumZoomForMap,
  panBy,
  screenPointToMapCell,
  tilePixelPosition,
  zoomAt,
  type Size
} from "./geometry";

describe("viewport geometry", () => {
  it.each([
    [26, 26],
    [27, 26],
    [50, 50]
  ])("fits a %d×%d map inside the available viewport", (width, height) => {
    const mapSize = mapPixelSize(width, height);
    const viewportSize = { width: 1200, height: 760 };
    const transform = fitTransform(mapSize, viewportSize);

    expect(transform.scale).toBeGreaterThanOrEqual(MIN_ZOOM);
    expect(transform.scale).toBeLessThanOrEqual(1);
    expect(mapSize.width * transform.scale).toBeLessThanOrEqual(
      viewportSize.width - FIT_PADDING * 2 + 0.0001
    );
    expect(mapSize.height * transform.scale).toBeLessThanOrEqual(
      viewportSize.height - FIT_PADDING * 2 + 0.0001
    );
  });

  it("never enlarges a small map when fitting", () => {
    expect(
      fitTransform({ width: 100, height: 100 }, { width: 1000, height: 800 })
        .scale
    ).toBe(1);
  });

  it("fits an extremely expanded map below the normal 10% floor", () => {
    const mapSize = mapPixelSize(10_000, 8_000);
    const viewportSize = { width: 1200, height: 760 };
    const fit = fitTransform(mapSize, viewportSize);

    expect(fit.scale).toBeLessThan(MIN_ZOOM);
    expect(minimumZoomForMap(mapSize, viewportSize)).toBe(fit.scale);
    expect(
      zoomAt(
        fit,
        fit.scale / 2,
        { x: 600, y: 380 },
        mapSize,
        viewportSize,
        minimumZoomForMap(mapSize, viewportSize)
      ).scale
    ).toBe(fit.scale);
  });

  it("keeps the anchored world point stable while zooming", () => {
    const transform = { x: -100, y: -200, scale: 0.5 };
    const anchor = { x: 400, y: 300 };
    const mapSize = { width: 3200, height: 3200 };
    const viewportSize = { width: 800, height: 600 };
    const before = worldPoint(transform, anchor);

    const result = zoomAt(
      transform,
      1,
      anchor,
      mapSize,
      viewportSize
    );

    expect(worldPoint(result, anchor)).toEqual(before);
  });

  it("clamps zoom to the supported range", () => {
    const mapSize = { width: 3200, height: 3200 };
    const viewportSize = { width: 800, height: 600 };
    const transform = { x: 0, y: 0, scale: 1 };
    const anchor = { x: 400, y: 300 };

    expect(
      zoomAt(transform, 0.001, anchor, mapSize, viewportSize).scale
    ).toBe(MIN_ZOOM);
    expect(
      zoomAt(transform, 100, anchor, mapSize, viewportSize).scale
    ).toBe(MAX_ZOOM);
  });

  it("clamps panning so a large map cannot leave the viewport", () => {
    const mapSize = { width: 3200, height: 3200 };
    const viewportSize = { width: 800, height: 600 };
    const transform = { x: -300, y: -400, scale: 1 };

    expect(
      panBy(
        transform,
        { x: 10000, y: 10000 },
        mapSize,
        viewportSize
      )
    ).toEqual({ x: 0, y: 0, scale: 1 });
    expect(
      panBy(
        transform,
        { x: -10000, y: -10000 },
        mapSize,
        viewportSize
      )
    ).toEqual({ x: -2400, y: -2600, scale: 1 });
  });

  it("centers a map axis that becomes smaller after a viewport resize", () => {
    const result = clampTransform(
      { x: -500, y: -500, scale: 0.5 },
      { width: 1000, height: 800 },
      { width: 1200, height: 900 }
    );

    expect(result).toEqual({ x: 350, y: 250, scale: 0.5 });
  });

  it("converts bottom-left world cells to top-left pixels", () => {
    expect(tilePixelPosition(26, { x: 0, y: 0 })).toEqual({
      x: 0,
      y: 25 * TILE_SIZE
    });
    expect(tilePixelPosition(26, { x: 4, y: 25 })).toEqual({
      x: 4 * TILE_SIZE,
      y: 0
    });
  });

  it("places cell-centered content through vertical inversion", () => {
    expect(cellCenterPixelPosition(26, { x: 4, y: 25 })).toEqual({
      x: 4 * TILE_SIZE + TILE_SIZE / 2,
      y: TILE_SIZE / 2
    });
    expect(cellCenterPixelPosition(26, { x: 0, y: 0 })).toEqual({
      x: TILE_SIZE / 2,
      y: 25 * TILE_SIZE + TILE_SIZE / 2
    });
  });

  it("converts screen points through pan, zoom, and vertical inversion", () => {
    const transform = { x: 100, y: 50, scale: 2 };

    expect(
      screenPointToMapCell(
        {
          x: 100 + (2 * TILE_SIZE + 1) * 2,
          y: 50 + (1 * TILE_SIZE + 1) * 2
        },
        transform,
        4,
        3
      )
    ).toEqual({ x: 2, y: 1 });
  });

  it("rejects outside cells strictly and clamps an area drag to bounds", () => {
    const transform = { x: 0, y: 0, scale: 1 };

    expect(
      screenPointToMapCell({ x: -1, y: 10 }, transform, 4, 3)
    ).toBeUndefined();
    expect(
      screenPointToMapCell({ x: -1, y: -1 }, transform, 4, 3, true)
    ).toEqual({ x: 0, y: 2 });
    expect(
      screenPointToMapCell({ x: 9999, y: 9999 }, transform, 4, 3, true)
    ).toEqual({ x: 3, y: 0 });
  });
});

function worldPoint(
  transform: { x: number; y: number; scale: number },
  screen: { x: number; y: number }
) {
  return {
    x: (screen.x - transform.x) / transform.scale,
    y: (screen.y - transform.y) / transform.scale
  };
}
