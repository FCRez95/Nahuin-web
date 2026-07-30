import {
  Application,
  Container,
  Graphics,
  Sprite
} from "pixi.js";
import type { TerrainTextures } from "../assets/loadTerrainTextures";
import type { GameplayMap } from "../maps/types";
import {
  fitTransform,
  mapPixelSize,
  panBy,
  tilePixelPosition,
  zoomAt,
  type Point,
  type Size,
  type ViewTransform
} from "../viewport/geometry";

type ZoomListener = (zoom: number | undefined) => void;

export class MapViewport {
  private readonly world = new Container();
  private readonly resizeObserver: ResizeObserver;
  private currentMap?: GameplayMap;
  private currentTransform?: ViewTransform;
  private fitMode = false;
  private spacePressed = false;
  private panPointerId?: number;
  private previousPointer?: Point;

  private constructor(
    private readonly host: HTMLElement,
    private readonly app: Application,
    private readonly onZoomChange: ZoomListener
  ) {
    this.world.label = "map-world";
    this.app.stage.addChild(this.world);
    this.app.canvas.className = "map-canvas";
    this.app.canvas.setAttribute("aria-label", "Selected map viewport");
    this.app.canvas.tabIndex = 0;
    this.host.prepend(this.app.canvas);

    this.resizeObserver = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (!entry) {
        return;
      }
      this.resize(entry.contentRect.width, entry.contentRect.height);
    });
    this.resizeObserver.observe(this.host);
    this.installInputHandlers();
  }

  static async create(host: HTMLElement, onZoomChange: ZoomListener) {
    const app = new Application();
    await app.init({
      width: Math.max(1, Math.floor(host.clientWidth)),
      height: Math.max(1, Math.floor(host.clientHeight)),
      antialias: false,
      background: "#090f0e",
      resolution: Math.min(window.devicePixelRatio || 1, 2),
      autoDensity: true
    });
    return new MapViewport(host, app, onZoomChange);
  }

  setMap(map: GameplayMap, textures: TerrainTextures) {
    this.destroyMapChildren();
    this.currentMap = map;

    const mapSize = mapPixelSize(map.width, map.height);
    const voidLayer = new Graphics()
      .rect(0, 0, mapSize.width, mapSize.height)
      .fill({ color: 0x111b18 });
    voidLayer.label = "void-background";
    this.world.addChild(voidLayer);

    const tileLayer = new Container();
    tileLayer.label = "terrain-tiles";
    for (const tile of map.tiles) {
      const sprite = new Sprite(textures[tile.tileId]);
      const position = tilePixelPosition(map.height, tile);
      sprite.position.set(position.x, position.y);
      sprite.width = 64;
      sprite.height = 64;
      sprite.alpha = tile.walkable ? 1 : 0.56;
      tileLayer.addChild(sprite);
    }
    this.world.addChild(tileLayer);

    const grid = new Graphics();
    for (let x = 0; x <= map.width; x += 1) {
      grid.moveTo(x * 64, 0).lineTo(x * 64, mapSize.height);
    }
    for (let y = 0; y <= map.height; y += 1) {
      grid.moveTo(0, y * 64).lineTo(mapSize.width, y * 64);
    }
    grid.stroke({ color: 0xb8c8bc, width: 1, alpha: 0.12 });
    grid
      .rect(0, 0, mapSize.width, mapSize.height)
      .stroke({ color: 0xc7d8cc, width: 3, alpha: 0.72 });
    grid.label = "map-grid";
    this.world.addChild(grid);

    this.fit();
  }

  clear() {
    this.destroyMapChildren();
    this.currentMap = undefined;
    this.currentTransform = undefined;
    this.fitMode = false;
    this.onZoomChange(undefined);
  }

  fit() {
    const mapSize = this.getMapSize();
    if (!mapSize) {
      return;
    }
    this.fitMode = true;
    this.applyTransform(fitTransform(mapSize, this.getViewportSize()));
  }

  zoomBy(factor: number, anchor?: Point) {
    const mapSize = this.getMapSize();
    if (!mapSize || !this.currentTransform) {
      return;
    }

    const viewportSize = this.getViewportSize();
    this.fitMode = false;
    this.applyTransform(
      zoomAt(
        this.currentTransform,
        this.currentTransform.scale * factor,
        anchor ?? {
          x: viewportSize.width / 2,
          y: viewportSize.height / 2
        },
        mapSize,
        viewportSize
      )
    );
  }

  destroy() {
    this.resizeObserver.disconnect();
    this.removeInputHandlers();
    this.destroyMapChildren();
    this.app.destroy(true);
  }

  private resize(width: number, height: number) {
    const roundedWidth = Math.max(1, Math.floor(width));
    const roundedHeight = Math.max(1, Math.floor(height));
    if (
      this.app.renderer.width !== roundedWidth ||
      this.app.renderer.height !== roundedHeight
    ) {
      this.app.renderer.resize(roundedWidth, roundedHeight);
    }

    const mapSize = this.getMapSize();
    if (!mapSize || !this.currentTransform) {
      return;
    }

    if (this.fitMode) {
      this.applyTransform(fitTransform(mapSize, this.getViewportSize()));
      return;
    }

    this.applyTransform(
      zoomAt(
        this.currentTransform,
        this.currentTransform.scale,
        {
          x: this.getViewportSize().width / 2,
          y: this.getViewportSize().height / 2
        },
        mapSize,
        this.getViewportSize()
      )
    );
  }

  private applyTransform(transform: ViewTransform) {
    this.currentTransform = transform;
    this.world.position.set(transform.x, transform.y);
    this.world.scale.set(transform.scale);
    this.onZoomChange(transform.scale);
  }

  private getMapSize(): Size | undefined {
    if (!this.currentMap) {
      return undefined;
    }
    return mapPixelSize(this.currentMap.width, this.currentMap.height);
  }

  private getViewportSize(): Size {
    return {
      width: this.app.screen.width,
      height: this.app.screen.height
    };
  }

  private destroyMapChildren() {
    for (const child of this.world.removeChildren()) {
      child.destroy({ children: true });
    }
  }

  private readonly handleWheel = (event: WheelEvent) => {
    if (!this.currentMap) {
      return;
    }
    event.preventDefault();
    const bounds = this.app.canvas.getBoundingClientRect();
    const anchor = {
      x: event.clientX - bounds.left,
      y: event.clientY - bounds.top
    };
    this.zoomBy(Math.exp(-event.deltaY * 0.0015), anchor);
  };

  private readonly handlePointerDown = (event: PointerEvent) => {
    const mayPan =
      this.currentMap &&
      (event.button === 1 || (event.button === 0 && this.spacePressed));
    if (!mayPan) {
      return;
    }

    event.preventDefault();
    this.panPointerId = event.pointerId;
    this.previousPointer = { x: event.clientX, y: event.clientY };
    this.app.canvas.setPointerCapture(event.pointerId);
    this.app.canvas.classList.add("is-panning");
    this.fitMode = false;
  };

  private readonly handlePointerMove = (event: PointerEvent) => {
    if (
      event.pointerId !== this.panPointerId ||
      !this.previousPointer ||
      !this.currentTransform
    ) {
      return;
    }

    const mapSize = this.getMapSize();
    if (!mapSize) {
      return;
    }

    const delta = {
      x: event.clientX - this.previousPointer.x,
      y: event.clientY - this.previousPointer.y
    };
    this.previousPointer = { x: event.clientX, y: event.clientY };
    this.applyTransform(
      panBy(
        this.currentTransform,
        delta,
        mapSize,
        this.getViewportSize()
      )
    );
  };

  private readonly handlePointerUp = (event: PointerEvent) => {
    if (event.pointerId !== this.panPointerId) {
      return;
    }
    if (this.app.canvas.hasPointerCapture(event.pointerId)) {
      this.app.canvas.releasePointerCapture(event.pointerId);
    }
    this.panPointerId = undefined;
    this.previousPointer = undefined;
    this.app.canvas.classList.remove("is-panning");
  };

  private readonly handleKeyDown = (event: KeyboardEvent) => {
    if (event.code !== "Space" || isInteractiveTarget(event.target)) {
      return;
    }
    if (this.currentMap) {
      event.preventDefault();
      this.spacePressed = true;
      this.app.canvas.classList.add("is-pan-ready");
    }
  };

  private readonly handleKeyUp = (event: KeyboardEvent) => {
    if (event.code !== "Space") {
      return;
    }
    this.spacePressed = false;
    this.app.canvas.classList.remove("is-pan-ready");
  };

  private installInputHandlers() {
    this.app.canvas.addEventListener("wheel", this.handleWheel, {
      passive: false
    });
    this.app.canvas.addEventListener("pointerdown", this.handlePointerDown);
    this.app.canvas.addEventListener("pointermove", this.handlePointerMove);
    this.app.canvas.addEventListener("pointerup", this.handlePointerUp);
    this.app.canvas.addEventListener("pointercancel", this.handlePointerUp);
    window.addEventListener("keydown", this.handleKeyDown);
    window.addEventListener("keyup", this.handleKeyUp);
  }

  private removeInputHandlers() {
    this.app.canvas.removeEventListener("wheel", this.handleWheel);
    this.app.canvas.removeEventListener("pointerdown", this.handlePointerDown);
    this.app.canvas.removeEventListener("pointermove", this.handlePointerMove);
    this.app.canvas.removeEventListener("pointerup", this.handlePointerUp);
    this.app.canvas.removeEventListener("pointercancel", this.handlePointerUp);
    window.removeEventListener("keydown", this.handleKeyDown);
    window.removeEventListener("keyup", this.handleKeyUp);
  }
}

function isInteractiveTarget(target: EventTarget | null) {
  return (
    target instanceof HTMLElement &&
    target.matches("button, input, select, textarea, a, [contenteditable=true]")
  );
}
