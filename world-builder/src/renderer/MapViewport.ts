import {
  Application,
  Container,
  Graphics,
  Sprite,
  Text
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
import type { NPCDefinition } from "../registry/types";
import type {
  MapEditorMode,
  MonsterLair,
  MonsterLairMapAction,
  MonsterLairSelection,
  NPCPlacement
} from "../world/types";
import { MONSTER_BODY_RADIUS } from "../world/validateMonsterLairs";
import {
  TILE_SIZE,
  cellCenterPixelPosition,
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
  onNPCPlaceRequest: (npcId: string, cell: MapCell) => void;
  onNPCMoveRequest: (placementId: string, cell: MapCell) => void;
  onNPCSelectionChange: (placementId: string | undefined) => void;
  onNPCCancel: () => void;
  validateNPCTarget: (
    request:
      | { kind: "place"; npcId: string; cell: MapCell }
      | { kind: "move"; placementId: string; cell: MapCell }
  ) => { valid: boolean; message?: string };
  onMonsterLairMapPoint: (
    action: MonsterLairMapAction,
    cell: MapCell
  ) => void;
  onMonsterLairMoveRequest: (
    selection: MonsterLairSelection,
    cell: MapCell
  ) => void;
  onMonsterLairSelectionChange: (
    selection: MonsterLairSelection | undefined
  ) => void;
  onMonsterLairCancel: () => void;
  validateMonsterLairTarget: (
    request:
      | {
          kind: "action";
          action: MonsterLairMapAction;
          cell: MapCell;
        }
      | {
          kind: "move";
          selection: MonsterLairSelection;
          cell: MapCell;
        }
  ) => { valid: boolean; message?: string };
};

export type NPCPlacementRenderState = {
  placements: readonly NPCPlacement[];
  definitions: readonly NPCDefinition[];
  dirtyPlacementIds: ReadonlySet<string>;
  invalidPlacementIds: ReadonlySet<string>;
  selectedPlacementId?: string;
  armedNpcId?: string;
  editable: boolean;
};

export type MonsterLairRenderState = {
  lairs: readonly MonsterLair[];
  dirtyLairIds: ReadonlySet<string>;
  invalidReferences: ReadonlySet<string>;
  selected?: MonsterLairSelection;
  armedAction?: MonsterLairMapAction;
  editable: boolean;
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
  private placementLayer?: Container;
  private npcPreviewLayer?: Container;
  private monsterLairLayer?: Container;
  private monsterLairPreviewLayer?: Container;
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
  private editorMode: MapEditorMode = "terrain";
  private npcPlacements: NPCPlacement[] = [];
  private npcDefinitions = new Map<string, NPCDefinition>();
  private dirtyPlacementIds = new Set<string>();
  private invalidPlacementIds = new Set<string>();
  private selectedPlacementId?: string;
  private armedNpcId?: string;
  private npcEditable = false;
  private npcPointerId?: number;
  private draggedPlacementId?: string;
  private npcPreviewCell?: MapCell;
  private npcPreviewValid = false;
  private npcPreviewMessage?: string;
  private monsterLairs: MonsterLair[] = [];
  private dirtyLairIds = new Set<string>();
  private invalidLairReferences = new Set<string>();
  private selectedMonsterLair?: MonsterLairSelection;
  private armedMonsterLairAction?: MonsterLairMapAction;
  private monsterLairEditable = false;
  private monsterLairPointerId?: number;
  private draggedMonsterLairSelection?: MonsterLairSelection;
  private monsterLairPreviewCell?: MapCell;
  private monsterLairPreviewValid = false;
  private monsterLairPreviewMessage?: string;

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
    this.cancelNPCGesture();
    this.destroyMapChildren();
    this.currentMap = map;
    this.currentTextures = textures;
    this.createMapLayers();

    for (const tile of map.tiles) {
      this.upsertTileSprite(tile);
    }
    this.drawMapBounds();
    this.renderMonsterLairs();
    this.renderNPCPlacements();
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
    this.renderMonsterLairs();
    this.renderNPCPlacements();
    this.fit();
  }

  setEditingMode(tool: EditTool, material: PaintMaterial | undefined) {
    this.cancelEditGesture();
    this.editTool = tool;
    this.paintMaterial = material;
    this.updateEditingCursor();
  }

  setEditorMode(mode: MapEditorMode) {
    this.cancelEditGesture();
    this.cancelNPCGesture();
    this.cancelMonsterLairGesture();
    this.editorMode = mode;
    this.renderMonsterLairs();
    this.renderNPCPlacements();
    this.updateEditingCursor();
  }

  setNPCPlacementState(state: NPCPlacementRenderState) {
    this.npcPlacements = state.placements.map((placement) => ({
      ...placement,
      position: { ...placement.position }
    }));
    this.npcDefinitions = new Map(
      state.definitions.map((definition) => [
        definition.npcId,
        definition
      ])
    );
    this.dirtyPlacementIds = new Set(state.dirtyPlacementIds);
    this.invalidPlacementIds = new Set(state.invalidPlacementIds);
    this.selectedPlacementId = state.selectedPlacementId;
    this.armedNpcId = state.armedNpcId;
    this.npcEditable = state.editable;
    this.renderNPCPlacements();
    this.updateEditingCursor();
  }

  setMonsterLairState(state: MonsterLairRenderState) {
    this.monsterLairs = state.lairs.map((lair) => structuredClone(lair));
    this.dirtyLairIds = new Set(state.dirtyLairIds);
    this.invalidLairReferences = new Set(state.invalidReferences);
    this.selectedMonsterLair = state.selected
      ? { ...state.selected }
      : undefined;
    this.armedMonsterLairAction = state.armedAction
      ? structuredClone(state.armedAction)
      : undefined;
    this.monsterLairEditable = state.editable;
    this.renderMonsterLairs();
    this.updateEditingCursor();
  }

  clear() {
    this.cancelEditGesture();
    this.cancelNPCGesture();
    this.cancelMonsterLairGesture();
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

    this.monsterLairLayer = new Container();
    this.monsterLairLayer.label = "monster-lairs";
    this.world.addChild(this.monsterLairLayer);

    this.placementLayer = new Container();
    this.placementLayer.label = "npc-placements";
    this.world.addChild(this.placementLayer);

    this.npcPreviewLayer = new Container();
    this.npcPreviewLayer.label = "npc-placement-preview";
    this.world.addChild(this.npcPreviewLayer);

    this.monsterLairPreviewLayer = new Container();
    this.monsterLairPreviewLayer.label = "monster-lair-preview";
    this.world.addChild(this.monsterLairPreviewLayer);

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

  private renderMonsterLairs() {
    const layer = this.monsterLairLayer;
    const map = this.currentMap;
    if (!layer || !map) return;
    destroyContainerChildren(layer);

    for (const lair of this.monsterLairs) {
      if (lair.zoneId !== map.zoneId) continue;
      const selectedLair =
        this.selectedMonsterLair?.lairId === lair.lairId;
      const dimmed =
        this.editorMode !== "monster-lair" ||
        Boolean(this.selectedMonsterLair && !selectedLair);
      const dirty = this.dirtyLairIds.has(lair.lairId);
      const lairPosition = cellCenterPixelPosition(map.height, lair.position);
      const connections = new Graphics();
      for (const location of lair.locations) {
        const locationPosition = cellCenterPixelPosition(
          map.height,
          location.position
        );
        connections
          .moveTo(lairPosition.x, lairPosition.y)
          .lineTo(locationPosition.x, locationPosition.y);
        for (const population of location.populations) {
          for (const spawn of population.spawnPoints) {
            const spawnPosition = cellCenterPixelPosition(
              map.height,
              spawn.position
            );
            connections
              .moveTo(locationPosition.x, locationPosition.y)
              .lineTo(spawnPosition.x, spawnPosition.y);
          }
        }
      }
      connections.stroke({
        color: dirty ? 0xe1ad55 : 0x6ea99a,
        width: 2,
        alpha: dimmed ? 0.12 : 0.34
      });
      layer.addChild(connections);

      const lairSelection: MonsterLairSelection = { lairId: lair.lairId };
      const lairMarker = createMonsterLairMarker({
        kind: "lair",
        label: "L",
        selected: selectionsEqual(
          this.selectedMonsterLair,
          lairSelection
        ),
        dirty,
        invalid: this.invalidLairReferences.has(lair.lairId),
        dimmed
      });
      lairMarker.position.set(lairPosition.x, lairPosition.y);
      lairMarker.label = `monster-lair:${lair.lairId}`;
      layer.addChild(lairMarker);

      for (const location of lair.locations) {
        const locationSelection: MonsterLairSelection = {
          lairId: lair.lairId,
          locationId: location.locationId
        };
        const locationRef = selectionReference(locationSelection);
        const locationMarker = createMonsterLairMarker({
          kind: "location",
          label: "R",
          selected: selectionsEqual(
            this.selectedMonsterLair,
            locationSelection
          ),
          dirty,
          invalid: this.invalidLairReferences.has(locationRef),
          dimmed
        });
        const locationPosition = cellCenterPixelPosition(
          map.height,
          location.position
        );
        locationMarker.position.set(
          locationPosition.x,
          locationPosition.y
        );
        locationMarker.label = `monster-location:${locationRef}`;
        layer.addChild(locationMarker);

        for (const population of location.populations) {
          for (const spawn of population.spawnPoints) {
            const selection: MonsterLairSelection = {
              ...locationSelection,
              populationId: population.populationId,
              spawnPointId: spawn.spawnPointId
            };
            const reference = selectionReference(selection);
            const marker = createMonsterLairMarker({
              kind: "spawn",
              label: monsterInitials(population.monsterId),
              selected: selectionsEqual(
                this.selectedMonsterLair,
                selection
              ),
              dirty,
              invalid: this.invalidLairReferences.has(reference),
              dimmed
            });
            const position = cellCenterPixelPosition(
              map.height,
              spawn.position
            );
            marker.position.set(position.x, position.y);
            marker.label = `monster-spawn:${reference}`;
            layer.addChild(marker);
          }
        }
      }
    }
    this.renderMonsterLairPreview();
  }

  private renderMonsterLairPreview() {
    const layer = this.monsterLairPreviewLayer;
    const map = this.currentMap;
    if (!layer) return;
    destroyContainerChildren(layer);
    if (
      this.editorMode !== "monster-lair" ||
      !map ||
      !this.monsterLairPreviewCell
    ) {
      return;
    }
    const action = this.armedMonsterLairAction;
    const dragged = this.draggedMonsterLairSelection;
    if (!action && !dragged) return;
    const kind = dragged
      ? markerKindForSelection(dragged)
      : markerKindForAction(action!);
    const marker = createMonsterLairMarker({
      kind,
      label: kind === "lair" ? "L" : kind === "location" ? "R" : "M",
      selected: true,
      dirty: true,
      invalid: !this.monsterLairPreviewValid,
      ghost: true
    });
    const position = cellCenterPixelPosition(
      map.height,
      this.monsterLairPreviewCell
    );
    marker.position.set(position.x, position.y);
    layer.addChild(marker);
  }

  private renderNPCPlacements() {
    const layer = this.placementLayer;
    const map = this.currentMap;
    if (!layer || !map) {
      return;
    }
    destroyContainerChildren(layer);

    for (const placement of this.npcPlacements) {
      if (placement.zoneId !== map.zoneId) {
        continue;
      }
      const definition = this.npcDefinitions.get(placement.npcId);
      if (!definition) {
        continue;
      }
      const marker = createNPCMarker({
        definition,
        selected: placement.placementId === this.selectedPlacementId,
        dirty: this.dirtyPlacementIds.has(placement.placementId),
        invalid: this.invalidPlacementIds.has(placement.placementId),
        dimmed: this.editorMode !== "npc"
      });
      const position = cellCenterPixelPosition(
        map.height,
        placement.position
      );
      marker.position.set(position.x, position.y);
      marker.label = `npc-placement:${placement.placementId}`;
      layer.addChild(marker);
    }
    this.renderNPCPreview();
  }

  private renderNPCPreview() {
    const layer = this.npcPreviewLayer;
    const map = this.currentMap;
    if (!layer) {
      return;
    }
    destroyContainerChildren(layer);
    if (
      this.editorMode !== "npc" ||
      !map ||
      !this.npcPreviewCell
    ) {
      return;
    }

    const placement = this.draggedPlacementId
      ? this.npcPlacements.find(
          ({ placementId }) => placementId === this.draggedPlacementId
        )
      : undefined;
    const npcId = placement?.npcId ?? this.armedNpcId;
    const definition = npcId
      ? this.npcDefinitions.get(npcId)
      : undefined;
    if (!definition) {
      return;
    }

    const marker = createNPCMarker({
      definition,
      selected: true,
      dirty: true,
      invalid: !this.npcPreviewValid,
      ghost: true
    });
    const position = cellCenterPixelPosition(
      map.height,
      this.npcPreviewCell
    );
    marker.position.set(position.x, position.y);
    layer.addChild(marker);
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

  private cancelNPCGesture(event?: PointerEvent) {
    const pointerId = event?.pointerId ?? this.npcPointerId;
    if (
      pointerId !== undefined &&
      this.app.canvas.hasPointerCapture(pointerId)
    ) {
      this.app.canvas.releasePointerCapture(pointerId);
    }
    this.npcPointerId = undefined;
    this.draggedPlacementId = undefined;
    this.npcPreviewCell = undefined;
    this.npcPreviewValid = false;
    this.npcPreviewMessage = undefined;
    this.app.canvas.classList.remove("is-npc-dragging");
    destroyContainerChildren(this.npcPreviewLayer);
  }

  private cancelMonsterLairGesture(event?: PointerEvent) {
    const pointerId = event?.pointerId ?? this.monsterLairPointerId;
    if (
      pointerId !== undefined &&
      this.app.canvas.hasPointerCapture(pointerId)
    ) {
      this.app.canvas.releasePointerCapture(pointerId);
    }
    this.monsterLairPointerId = undefined;
    this.draggedMonsterLairSelection = undefined;
    this.monsterLairPreviewCell = undefined;
    this.monsterLairPreviewValid = false;
    this.monsterLairPreviewMessage = undefined;
    this.app.canvas.classList.remove("is-monster-lair-dragging");
    destroyContainerChildren(this.monsterLairPreviewLayer);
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
    this.monsterLairLayer = undefined;
    this.placementLayer = undefined;
    this.npcPreviewLayer = undefined;
    this.monsterLairPreviewLayer = undefined;
    this.previewLayer = undefined;
  }

  private updateEditingCursor() {
    const terrainActive = this.editorMode === "terrain";
    this.app.canvas.classList.toggle(
      "is-paint-ready",
      Boolean(terrainActive && this.currentMap && this.paintMaterial)
    );
    this.app.canvas.classList.toggle(
      "is-area-ready",
      Boolean(
        terrainActive &&
          this.currentMap &&
          this.paintMaterial &&
          this.editTool === "area"
      )
    );
    this.app.canvas.classList.toggle(
      "is-npc-ready",
      Boolean(
        this.editorMode === "npc" &&
          this.currentMap &&
          this.armedNpcId &&
          this.npcEditable
      )
    );
    this.app.canvas.classList.toggle(
      "is-monster-lair-ready",
      Boolean(
        this.editorMode === "monster-lair" &&
          this.currentMap &&
          this.armedMonsterLairAction &&
          this.monsterLairEditable
      )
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
      this.cancelNPCGesture();
      this.cancelMonsterLairGesture();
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
    if (this.editorMode === "npc") {
      this.handleNPCPointerDown(event);
      return;
    }
    if (this.editorMode === "monster-lair") {
      this.handleMonsterLairPointerDown(event);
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

    if (this.editorMode === "npc") {
      this.handleNPCPointerMove(event);
      return;
    }
    if (this.editorMode === "monster-lair") {
      this.handleMonsterLairPointerMove(event);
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
    if (event.pointerId === this.npcPointerId) {
      const placementId = this.draggedPlacementId;
      const cell = this.npcPreviewCell;
      const valid = this.npcPreviewValid;
      const message = this.npcPreviewMessage;
      this.cancelNPCGesture(event);
      if (placementId && cell && valid) {
        this.callbacks.onNPCMoveRequest(placementId, cell);
      } else if (placementId && message) {
        this.callbacks.onEditMessage(message);
      }
      return;
    }
    if (event.pointerId === this.monsterLairPointerId) {
      const selection = this.draggedMonsterLairSelection;
      const cell = this.monsterLairPreviewCell;
      const valid = this.monsterLairPreviewValid;
      const message = this.monsterLairPreviewMessage;
      this.cancelMonsterLairGesture(event);
      if (selection && cell && valid) {
        this.callbacks.onMonsterLairMoveRequest(selection, cell);
      } else if (selection && message) {
        this.callbacks.onEditMessage(message);
      }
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
    if (event.pointerId === this.npcPointerId) {
      this.cancelNPCGesture(event);
      this.callbacks.onEditMessage(
        "NPC movement cancelled; the placement was not changed."
      );
    }
    if (event.pointerId === this.monsterLairPointerId) {
      this.cancelMonsterLairGesture(event);
      this.callbacks.onEditMessage(
        "Monster lair movement cancelled; no position changed."
      );
    }
  };

  private readonly handleKeyDown = (event: KeyboardEvent) => {
    if (
      event.code === "Escape" &&
      this.editorMode === "npc" &&
      (this.npcPointerId !== undefined || this.armedNpcId)
    ) {
      event.preventDefault();
      this.cancelNPCGesture();
      this.callbacks.onNPCCancel();
      this.callbacks.onEditMessage("NPC placement cancelled.");
      return;
    }
    if (
      event.code === "Escape" &&
      this.editorMode === "monster-lair" &&
      (this.monsterLairPointerId !== undefined ||
        this.armedMonsterLairAction)
    ) {
      event.preventDefault();
      this.cancelMonsterLairGesture();
      this.callbacks.onMonsterLairCancel();
      this.callbacks.onEditMessage("Monster lair map tool cancelled.");
      return;
    }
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

  private readonly handlePointerLeave = () => {
    if (
      this.editorMode === "npc" &&
      this.npcPointerId === undefined
    ) {
      this.npcPreviewCell = undefined;
      this.renderNPCPreview();
    }
    if (
      this.editorMode === "monster-lair" &&
      this.monsterLairPointerId === undefined
    ) {
      this.monsterLairPreviewCell = undefined;
      this.renderMonsterLairPreview();
    }
  };

  private handleNPCPointerDown(event: PointerEvent) {
    const cell = this.cellAtPointer(event);
    if (!cell || !this.currentMap) {
      return;
    }
    event.preventDefault();
    this.app.canvas.focus({ preventScroll: true });

    const existing = this.npcPlacements.find(
      (placement) =>
        placement.zoneId === this.currentMap?.zoneId &&
        placement.position.x === cell.x &&
        placement.position.y === cell.y
    );
    if (existing) {
      this.callbacks.onNPCSelectionChange(existing.placementId);
      if (!this.npcEditable) {
        return;
      }
      this.npcPointerId = event.pointerId;
      this.draggedPlacementId = existing.placementId;
      const validation = this.callbacks.validateNPCTarget({
        kind: "move",
        placementId: existing.placementId,
        cell
      });
      this.npcPreviewCell = cell;
      this.npcPreviewValid = validation.valid;
      this.npcPreviewMessage = validation.message;
      this.app.canvas.setPointerCapture(event.pointerId);
      this.app.canvas.classList.add("is-npc-dragging");
      this.renderNPCPreview();
      return;
    }

    if (!this.armedNpcId) {
      this.callbacks.onNPCSelectionChange(undefined);
      this.callbacks.onEditMessage(
        this.npcEditable
          ? "Choose an NPC definition to place, or select an existing marker."
          : "Select an existing NPC marker to inspect it."
      );
      return;
    }
    if (!this.npcEditable) {
      return;
    }
    const validation = this.callbacks.validateNPCTarget({
      kind: "place",
      npcId: this.armedNpcId,
      cell
    });
    if (!validation.valid) {
      this.callbacks.onEditMessage(
        validation.message ?? "That NPC cannot be placed on this cell."
      );
      return;
    }
    this.callbacks.onNPCPlaceRequest(this.armedNpcId, cell);
  }

  private handleNPCPointerMove(event: PointerEvent) {
    const dragging =
      event.pointerId === this.npcPointerId && this.draggedPlacementId;
    if (!dragging && !this.armedNpcId) {
      return;
    }
    const cell = this.cellAtPointer(event);
    if (!cell) {
      this.npcPreviewCell = undefined;
      this.renderNPCPreview();
      return;
    }
    if (
      this.npcPreviewCell?.x === cell.x &&
      this.npcPreviewCell.y === cell.y
    ) {
      return;
    }

    const request = dragging
      ? {
          kind: "move" as const,
          placementId: this.draggedPlacementId!,
          cell
        }
      : {
          kind: "place" as const,
          npcId: this.armedNpcId!,
          cell
        };
    const validation = this.callbacks.validateNPCTarget(request);
    this.npcPreviewCell = cell;
    this.npcPreviewValid = validation.valid;
    this.npcPreviewMessage = validation.message;
    this.renderNPCPreview();
  }

  private handleMonsterLairPointerDown(event: PointerEvent) {
    const cell = this.cellAtPointer(event);
    if (!cell || !this.currentMap) return;
    event.preventDefault();
    this.app.canvas.focus({ preventScroll: true });

    if (this.armedMonsterLairAction) {
      if (!this.monsterLairEditable) return;
      const validation = this.callbacks.validateMonsterLairTarget({
        kind: "action",
        action: this.armedMonsterLairAction,
        cell
      });
      if (!validation.valid) {
        this.callbacks.onEditMessage(
          validation.message ?? "That lair entry cannot use this cell."
        );
        return;
      }
      this.callbacks.onMonsterLairMapPoint(
        this.armedMonsterLairAction,
        cell
      );
      return;
    }

    const selection = this.monsterLairSelectionAtCell(cell);
    this.callbacks.onMonsterLairSelectionChange(selection);
    if (!selection || !this.monsterLairEditable) {
      if (!selection) {
        this.callbacks.onEditMessage(
          this.monsterLairEditable
            ? "Choose a lair map tool or select an existing marker."
            : "Select a monster lair marker to inspect it."
        );
      }
      return;
    }
    this.monsterLairPointerId = event.pointerId;
    this.draggedMonsterLairSelection = selection;
    const validation = this.callbacks.validateMonsterLairTarget({
      kind: "move",
      selection,
      cell
    });
    this.monsterLairPreviewCell = cell;
    this.monsterLairPreviewValid = validation.valid;
    this.monsterLairPreviewMessage = validation.message;
    this.app.canvas.setPointerCapture(event.pointerId);
    this.app.canvas.classList.add("is-monster-lair-dragging");
    this.renderMonsterLairPreview();
  }

  private handleMonsterLairPointerMove(event: PointerEvent) {
    const dragging =
      event.pointerId === this.monsterLairPointerId &&
      this.draggedMonsterLairSelection;
    if (!dragging && !this.armedMonsterLairAction) return;
    const cell = this.cellAtPointer(event);
    if (!cell) {
      this.monsterLairPreviewCell = undefined;
      this.renderMonsterLairPreview();
      return;
    }
    if (
      this.monsterLairPreviewCell?.x === cell.x &&
      this.monsterLairPreviewCell.y === cell.y
    ) {
      return;
    }
    const request = dragging
      ? {
          kind: "move" as const,
          selection: this.draggedMonsterLairSelection!,
          cell
        }
      : {
          kind: "action" as const,
          action: this.armedMonsterLairAction!,
          cell
        };
    const validation = this.callbacks.validateMonsterLairTarget(request);
    this.monsterLairPreviewCell = cell;
    this.monsterLairPreviewValid = validation.valid;
    this.monsterLairPreviewMessage = validation.message;
    this.renderMonsterLairPreview();
  }

  private monsterLairSelectionAtCell(cell: MapCell) {
    const map = this.currentMap;
    if (!map) return undefined;
    for (const lair of this.monsterLairs) {
      if (lair.zoneId !== map.zoneId) continue;
      for (const location of lair.locations) {
        for (const population of location.populations) {
          for (const spawn of population.spawnPoints) {
            if (
              spawn.position.x === cell.x &&
              spawn.position.y === cell.y
            ) {
              return {
                lairId: lair.lairId,
                locationId: location.locationId,
                populationId: population.populationId,
                spawnPointId: spawn.spawnPointId
              };
            }
          }
        }
      }
      for (const location of lair.locations) {
        if (
          location.position.x === cell.x &&
          location.position.y === cell.y
        ) {
          return {
            lairId: lair.lairId,
            locationId: location.locationId
          };
        }
      }
      if (
        lair.position.x === cell.x &&
        lair.position.y === cell.y
      ) {
        return { lairId: lair.lairId };
      }
    }
    return undefined;
  }

  private installInputHandlers() {
    this.app.canvas.addEventListener("wheel", this.handleWheel, {
      passive: false
    });
    this.app.canvas.addEventListener("pointerdown", this.handlePointerDown);
    this.app.canvas.addEventListener("pointermove", this.handlePointerMove);
    this.app.canvas.addEventListener("pointerup", this.handlePointerUp);
    this.app.canvas.addEventListener("pointerleave", this.handlePointerLeave);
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
      "pointerleave",
      this.handlePointerLeave
    );
    this.app.canvas.removeEventListener(
      "pointercancel",
      this.handlePointerCancel
    );
    window.removeEventListener("keydown", this.handleKeyDown);
    window.removeEventListener("keyup", this.handleKeyUp);
  }
}

function createNPCMarker(options: {
  definition: NPCDefinition;
  selected?: boolean;
  dirty?: boolean;
  invalid?: boolean;
  dimmed?: boolean;
  ghost?: boolean;
}) {
  const marker = new Container();
  const color = npcInteractionColor(options.definition.interactionType);
  const scale = 1;
  const bodyRadius = Math.max(
    8,
    options.definition.bodyRadius * TILE_SIZE * scale
  );
  if (options.selected || options.ghost) {
    marker.addChild(
      new Graphics()
        .circle(0, 0, bodyRadius)
        .stroke({
          color: options.invalid ? 0xf3695f : 0xf1d58a,
          width: 2,
          alpha: options.ghost ? 0.9 : 0.68
        })
    );
  }

  const badge = new Graphics()
    .circle(0, 0, 20)
    .fill({
      color: options.invalid ? 0x9f2e2b : color,
      alpha: options.ghost ? 0.68 : 0.96
    })
    .stroke({
      color: options.selected
        ? 0xffe6a5
        : options.dirty
          ? 0xf0b95b
          : 0xe4eee7,
      width: options.selected ? 4 : 2,
      alpha: 0.96
    });
  marker.addChild(badge);

  const label = new Text({
    text: npcInitials(options.definition.name),
    style: {
      fill: 0xffffff,
      fontFamily: "Inter, system-ui, sans-serif",
      fontSize: 14,
      fontWeight: "700"
    }
  });
  label.anchor.set(0.5);
  marker.addChild(label);
  marker.alpha = options.dimmed ? 0.38 : 1;
  return marker;
}

function createMonsterLairMarker(options: {
  kind: "lair" | "location" | "spawn";
  label: string;
  selected?: boolean;
  dirty?: boolean;
  invalid?: boolean;
  dimmed?: boolean;
  ghost?: boolean;
}) {
  const marker = new Container();
  const radius =
    options.kind === "lair" ? 24 : options.kind === "location" ? 17 : 13;
  if (
    options.kind === "spawn" &&
    (options.selected || options.ghost)
  ) {
    marker.addChild(
      new Graphics()
        .circle(0, 0, MONSTER_BODY_RADIUS * TILE_SIZE)
        .stroke({
          color: options.invalid ? 0xf3695f : 0xe9c96f,
          width: 2,
          alpha: options.ghost ? 0.95 : 0.72
        })
    );
  }
  const color =
    options.kind === "lair"
      ? 0x8b4f34
      : options.kind === "location"
        ? 0x39796f
        : 0x735a99;
  const badge = new Graphics()
    .circle(0, 0, radius)
    .fill({
      color: options.invalid ? 0xa33331 : color,
      alpha: options.ghost ? 0.65 : 0.96
    })
    .stroke({
      color: options.selected
        ? 0xffe29a
        : options.dirty
          ? 0xe7aa4f
          : 0xe1ebe5,
      width: options.selected ? 4 : 2,
      alpha: 0.96
    });
  marker.addChild(badge);
  const label = new Text({
    text: options.label || "M",
    style: {
      fill: 0xffffff,
      fontFamily: "Inter, system-ui, sans-serif",
      fontSize: options.kind === "spawn" ? 10 : 12,
      fontWeight: "700"
    }
  });
  label.anchor.set(0.5);
  marker.addChild(label);
  marker.alpha = options.dimmed ? 0.34 : 1;
  return marker;
}

function selectionsEqual(
  left: MonsterLairSelection | undefined,
  right: MonsterLairSelection
) {
  return Boolean(
    left &&
      left.lairId === right.lairId &&
      left.locationId === right.locationId &&
      left.populationId === right.populationId &&
      left.spawnPointId === right.spawnPointId
  );
}

function selectionReference(selection: MonsterLairSelection) {
  return [
    selection.lairId,
    selection.locationId,
    selection.populationId,
    selection.spawnPointId
  ].filter(Boolean).join("/");
}

function markerKindForSelection(
  selection: MonsterLairSelection
): "lair" | "location" | "spawn" {
  return selection.spawnPointId
    ? "spawn"
    : selection.locationId
      ? "location"
      : "lair";
}

function markerKindForAction(
  action: MonsterLairMapAction
): "lair" | "location" | "spawn" {
  switch (action.kind) {
    case "set-lair-anchor":
      return "lair";
    case "add-location":
    case "set-location-anchor":
      return "location";
    case "add-spawn":
    case "set-spawn-position":
      return "spawn";
  }
}

function monsterInitials(monsterId: string) {
  return monsterId
    .split("_")
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("") || "M";
}

function npcInteractionColor(interactionType: NPCDefinition["interactionType"]) {
  switch (interactionType) {
    case "quest_dialogue":
      return 0xc58a3e;
    case "information_dialogue":
      return 0x468b84;
    case "action_dialogue":
      return 0x775ca9;
    case "merchant":
      return 0x527cac;
  }
}

function npcInitials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("");
}

function destroyContainerChildren(container: Container | undefined) {
  if (!container) {
    return;
  }
  for (const child of container.removeChildren()) {
    child.destroy({ children: true });
  }
}

function isInteractiveTarget(target: EventTarget | null) {
  return (
    target instanceof HTMLElement &&
    target.matches("button, input, select, textarea, a, [contenteditable=true]")
  );
}
