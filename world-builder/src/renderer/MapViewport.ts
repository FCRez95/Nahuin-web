import {
  Application,
  Container,
  Graphics,
  Sprite
} from "pixi.js";
import type { TerrainTextures } from "../assets/loadTerrainTextures";
import {
  cellKey,
  type MapCell,
  type TileUpdate
} from "../editor/draft";
import {
  MAX_AREA_PAINT_CELLS,
  rasterizeCellLine,
  rasterizedLineCellCount
} from "../editor/gestures";
import {
  ERASE_MATERIAL,
  getTerrainDefinition,
  type EditTool,
  type PaintMaterial
} from "../maps/terrain";
import type { GameplayMap, MapTile } from "../maps/types";
import {
  TILE_SIZE,
  fitTransform,
  mapPixelSize,
  minimumZoomForMap,
  panBy,
  screenPointToMapCell,
  tilePixelPosition,
  zoomAt,
  type Point,
  type Size,
  type ViewTransform
} from "../viewport/geometry";

const GRID_VISIBILITY_THRESHOLD = 8;

export type ViewportEditRequest =
  | { kind: "brush"; cells: MapCell[] }
  | { kind: "area"; start: MapCell; end: MapCell };

export type MapViewportCallbacks = {
  onZoomChange: (zoom: number | undefined) => void;
  onEditRequest: (request: ViewportEditRequest) => void;
  onEditMessage: (message: string) => void;
};

export class MapViewport {
  private readonly world = new Container();
  private readonly resizeObserver: ResizeObserver;
  private readonly tileSprites = new Map<string, Sprite>();
  private currentMap?: GameplayMap;
  private currentTextures?: TerrainTextures;
  private currentTransform?: ViewTransform;
  private voidLayer?: Graphics;
  private tileLayer?: Container;
  private gridLayer?: Graphics;
  private previewLayer?: Graphics;
  private fitMode = false;
  private editTool: EditTool = "brush";
  private paintMaterial?: PaintMaterial;
  private spacePressed = false;
  private panPointerId?: number;
  private previousPointer?: Point;
  private editPointerId?: number;
  private previousBrushCell?: MapCell;
  private areaStart?: MapCell;
  private areaEnd?: MapCell;

  private constructor(
    private readonly host: HTMLElement,
    private readonly app: Application,
    private readonly callbacks: MapViewportCallbacks
  ) {
    this.world.label = "map-world";
    this.app.stage.addChild(this.world);
    this.app.canvas.className = "map-canvas";
    this.app.canvas.setAttribute("aria-label", "Selected map editor viewport");
    this.app.canvas.tabIndex = 0;
    this.host.prepend(this.app.canvas);

    this.resizeObserver = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (entry) {
        this.resize(entry.contentRect.width, entry.contentRect.height);
      }
    });
    this.resizeObserver.observe(this.host);
    this.installInputHandlers();
  }

  static async create(
    host: HTMLElement,
    callbacks: MapViewportCallbacks
  ) {
    const app = new Application();
    await app.init({
      width: Math.max(1, Math.floor(host.clientWidth)),
      height: Math.max(1, Math.floor(host.clientHeight)),
      antialias: false,
      background: "#090f0e",
      resolution: Math.min(window.devicePixelRatio || 1, 2),
      autoDensity: true
    });
    return new MapViewport(host, app, callbacks);
  }

  setMap(map: GameplayMap, textures: TerrainTextures) {
    this.cancelEditGesture();
    this.destroyMapChildren();
    this.currentMap = map;
    this.currentTextures = textures;
    this.createMapLayers();

    for (const tile of map.tiles) {
      this.upsertTileSprite(tile);
    }
    this.drawMapBounds();
    this.updateEditingCursor();
    this.fit();
  }

  applyTileUpdates(updates: readonly TileUpdate[]) {
    if (!this.currentMap || !this.currentTextures) {
      return;
    }
    for (const update of updates) {
      if (update.tile) {
        this.upsertTileSprite(update.tile);
      } else {
        this.removeTileSprite(update);
      }
    }
  }

  expandMap(map: GameplayMap) {
    if (!this.currentMap) {
      return;
    }
    this.cancelEditGesture();
    this.currentMap = map;
    this.drawMapBounds();
    this.repositionAllTiles();
    this.fit();
  }

  setEditingMode(tool: EditTool, material: PaintMaterial | undefined) {
    this.cancelEditGesture();
    this.editTool = tool;
    this.paintMaterial = material;
    this.updateEditingCursor();
  }

  clear() {
    this.cancelEditGesture();
    this.destroyMapChildren();
    this.currentMap = undefined;
    this.currentTextures = undefined;
    this.currentTransform = undefined;
    this.fitMode = false;
    this.updateEditingCursor();
    this.callbacks.onZoomChange(undefined);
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
        viewportSize,
        minimumZoomForMap(mapSize, viewportSize)
      )
    );
  }

  destroy() {
    this.resizeObserver.disconnect();
    this.removeInputHandlers();
    this.destroyMapChildren();
    this.app.destroy(true);
  }

  private createMapLayers() {
    this.voidLayer = new Graphics();
    this.voidLayer.label = "void-background";
    this.world.addChild(this.voidLayer);

    this.tileLayer = new Container();
    this.tileLayer.label = "terrain-tiles";
    this.world.addChild(this.tileLayer);

    this.gridLayer = new Graphics();
    this.gridLayer.label = "map-grid";
    this.world.addChild(this.gridLayer);

    this.previewLayer = new Graphics();
    this.previewLayer.label = "paint-preview";
    this.world.addChild(this.previewLayer);
  }

  private drawMapBounds() {
    const mapSize = this.getMapSize();
    if (!mapSize || !this.voidLayer) {
      return;
    }
    this.voidLayer
      .clear()
      .rect(0, 0, mapSize.width, mapSize.height)
      .fill({ color: 0x111b18 });
    this.drawGrid();
  }

  private drawGrid() {
    const mapSize = this.getMapSize();
    const transform = this.currentTransform;
    const grid = this.gridLayer;
    if (!mapSize || !transform || !grid) {
      return;
    }

    grid.clear();
    if (transform.scale * TILE_SIZE >= GRID_VISIBILITY_THRESHOLD) {
      const viewportSize = this.getViewportSize();
      const visibleLeft = Math.max(0, -transform.x / transform.scale);
      const visibleTop = Math.max(0, -transform.y / transform.scale);
      const visibleRight = Math.min(
        mapSize.width,
        (viewportSize.width - transform.x) / transform.scale
      );
      const visibleBottom = Math.min(
        mapSize.height,
        (viewportSize.height - transform.y) / transform.scale
      );
      const firstColumn = Math.max(0, Math.floor(visibleLeft / TILE_SIZE));
      const lastColumn = Math.min(
        this.currentMap?.width ?? 0,
        Math.ceil(visibleRight / TILE_SIZE)
      );
      const firstRow = Math.max(0, Math.floor(visibleTop / TILE_SIZE));
      const lastRow = Math.min(
        this.currentMap?.height ?? 0,
        Math.ceil(visibleBottom / TILE_SIZE)
      );

      for (let x = firstColumn; x <= lastColumn; x += 1) {
        grid
          .moveTo(x * TILE_SIZE, visibleTop)
          .lineTo(x * TILE_SIZE, visibleBottom);
      }
      for (let y = firstRow; y <= lastRow; y += 1) {
        grid
          .moveTo(visibleLeft, y * TILE_SIZE)
          .lineTo(visibleRight, y * TILE_SIZE);
      }
      grid.stroke({
        color: 0xb8c8bc,
        width: 1 / transform.scale,
        alpha: 0.12
      });
    }

    grid
      .rect(0, 0, mapSize.width, mapSize.height)
      .stroke({
        color: 0xc7d8cc,
        width: 3 / transform.scale,
        alpha: 0.72
      });
  }

  private upsertTileSprite(tile: MapTile) {
    if (!this.currentMap || !this.currentTextures || !this.tileLayer) {
      return;
    }

    const key = cellKey(tile);
    let sprite = this.tileSprites.get(key);
    if (!sprite) {
      sprite = new Sprite(this.currentTextures[tile.tileId]);
      sprite.width = TILE_SIZE;
      sprite.height = TILE_SIZE;
      this.tileSprites.set(key, sprite);
      this.tileLayer.addChild(sprite);
    } else {
      sprite.texture = this.currentTextures[tile.tileId];
    }

    const position = tilePixelPosition(this.currentMap.height, tile);
    sprite.position.set(position.x, position.y);
    sprite.alpha = tile.walkable ? 1 : 0.56;
  }

  private removeTileSprite(coordinate: MapCell) {
    const key = cellKey(coordinate);
    const sprite = this.tileSprites.get(key);
    if (!sprite) {
      return;
    }
    this.tileSprites.delete(key);
    sprite.removeFromParent();
    sprite.destroy();
  }

  private repositionAllTiles() {
    if (!this.currentMap) {
      return;
    }
    for (const [key, sprite] of this.tileSprites) {
      const [x, y] = key.split(",").map(Number);
      const position = tilePixelPosition(this.currentMap.height, { x, y });
      sprite.position.set(position.x, position.y);
    }
  }

  private drawAreaPreview(start: MapCell, end: MapCell) {
    if (!this.currentMap || !this.previewLayer || !this.paintMaterial) {
      return;
    }
    const minimumX = Math.min(start.x, end.x);
    const maximumX = Math.max(start.x, end.x);
    const minimumY = Math.min(start.y, end.y);
    const maximumY = Math.max(start.y, end.y);
    const position = tilePixelPosition(this.currentMap.height, {
      x: minimumX,
      y: maximumY
    });
    const color =
      this.paintMaterial === ERASE_MATERIAL
        ? 0xcf6555
        : getTerrainDefinition(this.paintMaterial).previewColor;

    this.previewLayer
      .clear()
      .rect(
        position.x,
        position.y,
        (maximumX - minimumX + 1) * TILE_SIZE,
        (maximumY - minimumY + 1) * TILE_SIZE
      )
      .fill({ color, alpha: 0.34 })
      .stroke({
        color: this.paintMaterial === ERASE_MATERIAL ? 0xffa090 : 0xf4dd9c,
        width: 3 / (this.currentTransform?.scale ?? 1),
        alpha: 0.95
      });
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

    const viewportSize = this.getViewportSize();
    this.applyTransform(
      zoomAt(
        this.currentTransform,
        this.currentTransform.scale,
        {
          x: viewportSize.width / 2,
          y: viewportSize.height / 2
        },
        mapSize,
        viewportSize,
        minimumZoomForMap(mapSize, viewportSize)
      )
    );
  }

  private applyTransform(transform: ViewTransform) {
    this.currentTransform = transform;
    this.world.position.set(transform.x, transform.y);
    this.world.scale.set(transform.scale);
    this.drawGrid();
    if (this.areaStart && this.areaEnd) {
      this.drawAreaPreview(this.areaStart, this.areaEnd);
    }
    this.callbacks.onZoomChange(transform.scale);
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

  private pointerPosition(event: Pick<MouseEvent, "clientX" | "clientY">) {
    const bounds = this.app.canvas.getBoundingClientRect();
    return {
      x: event.clientX - bounds.left,
      y: event.clientY - bounds.top
    };
  }

  private cellAtPointer(event: PointerEvent, clampToBounds = false) {
    if (!this.currentMap || !this.currentTransform) {
      return undefined;
    }
    return screenPointToMapCell(
      this.pointerPosition(event),
      this.currentTransform,
      this.currentMap.width,
      this.currentMap.height,
      clampToBounds
    );
  }

  private cancelEditGesture() {
    if (
      this.editPointerId !== undefined &&
      this.app.canvas.hasPointerCapture(this.editPointerId)
    ) {
      this.app.canvas.releasePointerCapture(this.editPointerId);
    }
    this.editPointerId = undefined;
    this.previousBrushCell = undefined;
    this.areaStart = undefined;
    this.areaEnd = undefined;
    this.previewLayer?.clear();
    this.app.canvas.classList.remove("is-painting");
  }

  private finishPan(event?: PointerEvent) {
    if (
      event &&
      this.app.canvas.hasPointerCapture(event.pointerId)
    ) {
      this.app.canvas.releasePointerCapture(event.pointerId);
    }
    this.panPointerId = undefined;
    this.previousPointer = undefined;
    this.app.canvas.classList.remove("is-panning");
  }

  private destroyMapChildren() {
    this.tileSprites.clear();
    for (const child of this.world.removeChildren()) {
      child.destroy({ children: true });
    }
    this.voidLayer = undefined;
    this.tileLayer = undefined;
    this.gridLayer = undefined;
    this.previewLayer = undefined;
  }

  private updateEditingCursor() {
    this.app.canvas.classList.toggle(
      "is-paint-ready",
      Boolean(this.currentMap && this.paintMaterial)
    );
    this.app.canvas.classList.toggle(
      "is-area-ready",
      Boolean(this.currentMap && this.paintMaterial && this.editTool === "area")
    );
  }

  private readonly handleWheel = (event: WheelEvent) => {
    if (!this.currentMap) {
      return;
    }
    event.preventDefault();
    this.zoomBy(Math.exp(-event.deltaY * 0.0015), this.pointerPosition(event));
  };

  private readonly handlePointerDown = (event: PointerEvent) => {
    const mayPan =
      this.currentMap &&
      (event.button === 1 || (event.button === 0 && this.spacePressed));
    if (mayPan) {
      event.preventDefault();
      this.cancelEditGesture();
      this.panPointerId = event.pointerId;
      this.previousPointer = { x: event.clientX, y: event.clientY };
      this.app.canvas.setPointerCapture(event.pointerId);
      this.app.canvas.classList.add("is-panning");
      this.fitMode = false;
      return;
    }

    if (!this.currentMap || event.button !== 0) {
      return;
    }
    if (!this.paintMaterial) {
      this.callbacks.onEditMessage(
        "Choose a terrain or Erase before painting."
      );
      return;
    }

    const cell = this.cellAtPointer(event);
    if (!cell) {
      return;
    }

    event.preventDefault();
    this.app.canvas.focus({ preventScroll: true });
    this.editPointerId = event.pointerId;
    this.app.canvas.setPointerCapture(event.pointerId);
    this.app.canvas.classList.add("is-painting");

    if (this.editTool === "brush") {
      this.previousBrushCell = cell;
      this.callbacks.onEditRequest({ kind: "brush", cells: [cell] });
      return;
    }

    this.areaStart = cell;
    this.areaEnd = cell;
    this.drawAreaPreview(cell, cell);
  };

  private readonly handlePointerMove = (event: PointerEvent) => {
    if (
      event.pointerId === this.panPointerId &&
      this.previousPointer &&
      this.currentTransform
    ) {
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
          this.getViewportSize(),
          minimumZoomForMap(mapSize, this.getViewportSize())
        )
      );
      return;
    }

    if (event.pointerId !== this.editPointerId) {
      return;
    }

    if (this.editTool === "brush") {
      const cell = this.cellAtPointer(event);
      if (!cell) {
        this.previousBrushCell = undefined;
        return;
      }
      if (
        this.previousBrushCell?.x === cell.x &&
        this.previousBrushCell.y === cell.y
      ) {
        return;
      }

      const previous = this.previousBrushCell;
      this.previousBrushCell = cell;
      if (!previous) {
        this.callbacks.onEditRequest({ kind: "brush", cells: [cell] });
        return;
      }
      if (
        rasterizedLineCellCount(previous, cell) > MAX_AREA_PAINT_CELLS
      ) {
        this.callbacks.onEditMessage(
          "That brush jump exceeds 50,000 cells and was skipped."
        );
        return;
      }
      this.callbacks.onEditRequest({
        kind: "brush",
        cells: rasterizeCellLine(previous, cell)
      });
      return;
    }

    if (!this.areaStart) {
      return;
    }
    const cell = this.cellAtPointer(event, true);
    if (!cell) {
      return;
    }
    this.areaEnd = cell;
    this.drawAreaPreview(this.areaStart, cell);
  };

  private readonly handlePointerUp = (event: PointerEvent) => {
    if (event.pointerId === this.panPointerId) {
      this.finishPan(event);
      return;
    }
    if (event.pointerId !== this.editPointerId) {
      return;
    }

    const areaRequest =
      this.editTool === "area" && this.areaStart && this.areaEnd
        ? {
            kind: "area" as const,
            start: this.areaStart,
            end: this.areaEnd
          }
        : undefined;
    this.cancelEditGesture();
    if (areaRequest) {
      this.callbacks.onEditRequest(areaRequest);
    }
  };

  private readonly handlePointerCancel = (event: PointerEvent) => {
    if (event.pointerId === this.panPointerId) {
      this.finishPan(event);
    }
    if (event.pointerId === this.editPointerId) {
      this.cancelEditGesture();
    }
  };

  private readonly handleKeyDown = (event: KeyboardEvent) => {
    if (event.code === "Escape" && this.editPointerId !== undefined) {
      event.preventDefault();
      this.cancelEditGesture();
      this.callbacks.onEditMessage("Area paint cancelled.");
      return;
    }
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
    this.app.canvas.addEventListener(
      "pointercancel",
      this.handlePointerCancel
    );
    window.addEventListener("keydown", this.handleKeyDown);
    window.addEventListener("keyup", this.handleKeyUp);
  }

  private removeInputHandlers() {
    this.app.canvas.removeEventListener("wheel", this.handleWheel);
    this.app.canvas.removeEventListener("pointerdown", this.handlePointerDown);
    this.app.canvas.removeEventListener("pointermove", this.handlePointerMove);
    this.app.canvas.removeEventListener("pointerup", this.handlePointerUp);
    this.app.canvas.removeEventListener(
      "pointercancel",
      this.handlePointerCancel
    );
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
