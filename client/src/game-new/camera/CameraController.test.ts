import { describe, expect, it } from "vitest";
import type { GameplayMap } from "../../shared/types";
import { calculateCameraGeometry } from "./CameraController";

const map: GameplayMap = {
  zoneId: "zone",
  width: 60,
  height: 40,
  originX: 0,
  originY: 0,
  tiles: []
};

describe("calculateCameraGeometry", () => {
  it("preserves the rounded anchored transform at the maximum viewport", () => {
    const geometry = calculateCameraGeometry(
      map,
      { width: 956, height: 440 },
      { x: 22.5 * 44, y: 18.5 * 44 }
    );
    expect(geometry.worldX).toBe(-512);
    expect(geometry.worldY).toBe(-559);
    expect(geometry.centerWorld.x).toBeCloseTo(22, 6);
    expect(geometry.centerWorld.y).toBeCloseTo(21.795455, 6);
  });

  it("uses JavaScript rounding after clamping negative half values", () => {
    const geometry = calculateCameraGeometry(
      map,
      { width: 956, height: 440 },
      { x: 478 + 1.5, y: 255.2 + 2.5 }
    );
    expect(geometry.worldX).toBe(-1);
    expect(geometry.worldY).toBe(-2);
  });

  it("centers maps smaller than the viewport", () => {
    const smallMap = { ...map, width: 10, height: 5 };
    expect(
      calculateCameraGeometry(
        smallMap,
        { width: 956, height: 440 },
        { x: 0, y: 0 }
      )
    ).toMatchObject({
      worldX: 0,
      worldY: 0
    });
  });
});
