import {
  CAMERA_PLAYER_X_RATIO,
  CAMERA_PLAYER_Y_RATIO,
  TILE_SIZE
} from "../constants";
import type { GameplayMap } from "../../shared/types";
import type { PixiGameApp } from "../app/createPixiGameApp";
import { clamp } from "../map/coordinates";

export type CameraGeometry = {
  worldX: number;
  worldY: number;
  centerWorld: { x: number; y: number };
};

export function calculateCameraGeometry(
  map: GameplayMap,
  viewport: { width: number; height: number },
  target?: { x: number; y: number }
): CameraGeometry {
  const mapWidth = map.width * TILE_SIZE;
  const mapHeight = map.height * TILE_SIZE;
  const minX = Math.min(0, viewport.width - mapWidth);
  const minY = Math.min(0, viewport.height - mapHeight);
  const worldX = Math.round(
    clamp(
      target
        ? viewport.width * CAMERA_PLAYER_X_RATIO - target.x
        : (viewport.width - mapWidth) / 2,
      minX,
      0
    )
  );
  const worldY = Math.round(
    clamp(
      target
        ? viewport.height * CAMERA_PLAYER_Y_RATIO - target.y
        : (viewport.height - mapHeight) / 2,
      minY,
      0
    )
  );
  return {
    worldX,
    worldY,
    centerWorld: {
      x: viewport.width * 0.5 / TILE_SIZE - worldX / TILE_SIZE - 0.5,
      y:
        map.height -
        (viewport.height * 0.5 / TILE_SIZE - worldY / TILE_SIZE) -
        0.5
    }
  };
}

export class CameraController {
  constructor(
    private readonly pixi: PixiGameApp,
    private readonly map: GameplayMap
  ) {}

  update(target?: { x: number; y: number }) {
    const geometry = calculateCameraGeometry(
      this.map,
      this.pixi.app.screen,
      target
    );
    this.pixi.world.x = geometry.worldX;
    this.pixi.world.y = geometry.worldY;
  }
}
