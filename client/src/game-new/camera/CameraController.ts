import { TILE_SIZE } from "../../game/constants";
import type { GameplayMap } from "../../shared/types";
import type { PixiGameApp } from "../app/createPixiGameApp";
import { clamp } from "../map/coordinates";

export class CameraController {
  constructor(
    private readonly pixi: PixiGameApp,
    private readonly map: GameplayMap
  ) {}

  update(target?: { x: number; y: number }) {
    const mapWidth = this.map.width * TILE_SIZE;
    const mapHeight = this.map.height * TILE_SIZE;
    const minX = Math.min(0, this.pixi.app.screen.width - mapWidth);
    const minY = Math.min(0, this.pixi.app.screen.height - mapHeight);

    if (!target) {
      this.pixi.world.x = Math.round(
        clamp((this.pixi.app.screen.width - mapWidth) / 2, minX, 0)
      );
      this.pixi.world.y = Math.round(
        clamp((this.pixi.app.screen.height - mapHeight) / 2, minY, 0)
      );
      return;
    }

    const targetX = this.pixi.app.screen.width * 0.5 - target.x;
    const targetY = this.pixi.app.screen.height * 0.5 - target.y;
    this.pixi.world.x = Math.round(clamp(targetX, minX, 0));
    this.pixi.world.y = Math.round(clamp(targetY, minY, 0));
  }
}
