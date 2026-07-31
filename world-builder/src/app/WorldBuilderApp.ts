import {
  loadTerrainTextures,
  type TerrainTextures
} from "../assets/loadTerrainTextures";
import { collectWorldMaps } from "../bundle/collectWorldMaps";
import { downloadWorldBundle } from "../bundle/downloadWorldBundle";
import { runWorldBundleExport } from "../bundle/runWorldBundleExport";
import {
  createWorldBundle,
  type WorldBundleArtifact
} from "../bundle/worldBundle";
import {
  expandMapDraft,
  isDraftDirty,
  paintDraftCells,
  resetMapDraft,
  serializeMapDraft,
  type EditableMapDraft
} from "../editor/draft";
import { inclusiveRectangleCells } from "../editor/gestures";
import { MapDraftSession } from "../editor/session";
import { MAP_CATALOG, type MapCatalogEntry } from "../maps/catalog";
import {
  DevelopmentMapRepository,
  EmbeddedMapSource,
  type MapSource,
  type WritableContentRepository
} from "../maps/mapSource";
import {
  ERASE_MATERIAL,
  TERRAIN_DEFINITIONS,
  type EditTool,
  type PaintMaterial
} from "../maps/terrain";
import {
  MapViewport,
  type ViewportEditRequest
} from "../renderer/MapViewport";
import {
  assertSavedRegistryMatchesDraft,
  commitSavedRegistry,
  createRegistryDraft,
  isRegistryDraftDirty,
  isRegistrySelectionDirty,
  selectionValidationIssues,
  serializeRegistryDraft,
  type RegistryDraft
} from "../registry/draft";
import {
  EmbeddedRegistrySource,
  type RegistrySource
} from "../registry/registrySource";
import {
  RegistryEditorView
} from "../registry/RegistryEditorView";
import type {
  ContentRegistryV1,
  RegistryCategory
} from "../registry/types";
import {
  NPCPlacementEditorView
} from "../world/NPCPlacementEditorView";
import {
  addNPCPlacement,
  assertSavedNPCPlacementsMatchDraft,
  commitSavedNPCPlacements,
  createNPCPlacementDraft,
  isNPCPlacementDraftDirty,
  isNPCPlacementDirty,
  isNPCPlacementZoneDirty,
  moveNPCPlacement,
  refreshNPCPlacementDraft,
  removeNPCPlacement,
  renameUnsavedNPCPlacement,
  resetNPCPlacementsForZone,
  serializeNPCPlacementDraft,
  suggestNPCPlacementId,
  type NPCPlacementDraft
} from "../world/npcPlacementDraft";
import {
  EmbeddedNPCPlacementSource,
  type NPCPlacementSource
} from "../world/npcPlacementSource";
import type { MapEditorMode } from "../world/types";
import {
  validateNPCPlacementSnapshot,
  type NPCPlacementValidationContext
} from "../world/validateNPCPlacements";

type WorldBuilderDependencies = {
  mapSource: MapSource;
  registrySource: RegistrySource;
  placementSource: NPCPlacementSource;
  contentRepository?: WritableContentRepository;
  authoring: boolean;
  collectWorldMaps: typeof collectWorldMaps;
  createWorldBundle: typeof createWorldBundle;
  downloadWorldBundle: typeof downloadWorldBundle;
};

const developmentRepository = new DevelopmentMapRepository();
const defaultDependencies: WorldBuilderDependencies = {
  mapSource: import.meta.env.DEV
    ? developmentRepository
    : new EmbeddedMapSource(MAP_CATALOG),
  registrySource: import.meta.env.DEV
    ? developmentRepository
    : new EmbeddedRegistrySource(),
  placementSource: import.meta.env.DEV
    ? developmentRepository
    : new EmbeddedNPCPlacementSource(),
  contentRepository: import.meta.env.DEV ? developmentRepository : undefined,
  authoring: import.meta.env.DEV,
  collectWorldMaps,
  createWorldBundle,
  downloadWorldBundle
};

export class WorldBuilderApp {
  private readonly draftSession = new MapDraftSession();
  private readonly dependencies: WorldBuilderDependencies;
  private viewport?: MapViewport;
  private registryView?: RegistryEditorView;
  private placementView?: NPCPlacementEditorView;
  private registryDraft?: RegistryDraft;
  private placementDraft?: NPCPlacementDraft;
  private registryLoadPromise?: Promise<RegistryDraft>;
  private placementLoadPromise?: Promise<NPCPlacementDraft>;
  private savedMaps = new Map<string, ReturnType<typeof serializeMapDraft>>();
  private workspaceMode: "map" | "registry" = "map";
  private mapEditorMode: MapEditorMode = "terrain";
  private texturePromise?: Promise<TerrainTextures>;
  private currentTextures?: TerrainTextures;
  private selectedEntry?: MapCatalogEntry;
  private selectedDraft?: EditableMapDraft;
  private selectedTool: EditTool = "brush";
  private selectedMaterial?: PaintMaterial;
  private selectedPlacementId?: string;
  private armedNpcId?: string;
  private selectionRequest = 0;
  private selectionInProgress = false;
  private saveInProgress = false;
  private exportInProgress = false;
  private latestExport?: WorldBundleArtifact;
  private savedSourceChangedSinceExport = false;

  constructor(
    private readonly root: HTMLElement,
    dependencies: Partial<WorldBuilderDependencies> = {}
  ) {
    this.dependencies = { ...defaultDependencies, ...dependencies };
  }

  async start() {
    this.root.innerHTML = applicationMarkup(this.dependencies.authoring);
    this.registryView = new RegistryEditorView(
      this.requireElement<HTMLElement>("[data-registry-list-host]"),
      this.requireElement<HTMLElement>("[data-registry-inspector-host]"),
      this.dependencies.authoring,
      {
        onChange: () => this.registryDraftChanged(),
        onMessage: (message, error) =>
          this.showRegistryMessage(message, error)
      }
    );
    this.placementView = new NPCPlacementEditorView(
      this.requireElement<HTMLElement>("[data-npc-placement-host]"),
      this.dependencies.authoring,
      {
        onArmNPC: (npcId) => this.armNPC(npcId),
        onSelectPlacement: (placementId) =>
          this.selectNPCPlacement(placementId),
        onRenamePlacement: (placementId, nextPlacementId) =>
          this.renameNPCPlacement(placementId, nextPlacementId),
        onRemovePlacement: (placementId) =>
          this.removeNPCPlacement(placementId),
        onResetZone: () => this.resetNPCPlacementsOnCurrentMap()
      }
    );
    const viewportHost = this.requireElement<HTMLElement>("[data-viewport]");
    this.viewport = await MapViewport.create(viewportHost, {
      onZoomChange: (zoom) => this.updateZoom(zoom),
      onEditRequest: (request) => this.applyEditRequest(request),
      onEditMessage: (message) => this.showEditMessage(message),
      onNPCPlaceRequest: (npcId, cell) =>
        this.placeNPC(npcId, cell),
      onNPCMoveRequest: (placementId, cell) =>
        this.moveNPC(placementId, cell),
      onNPCSelectionChange: (placementId) =>
        this.selectNPCPlacement(placementId),
      onNPCCancel: () => this.cancelNPCPlacement(),
      validateNPCTarget: (request) =>
        this.validateNPCTarget(request)
    });
    viewportHost
      .querySelector("canvas")
      ?.setAttribute(
        "aria-label",
        this.dependencies.authoring
          ? "Selected map editor viewport"
          : "Selected map preview viewport"
      );
    this.bindControls();
    this.switchWorkspace("map");
    this.switchMapEditorMode("terrain");
    this.setEditingControlsDisabled(true);
    this.updatePersistenceAvailability();
    window.addEventListener("beforeunload", this.handleBeforeUnload);
  }

  private bindControls() {
    for (const entry of MAP_CATALOG) {
      this.requireElement<HTMLButtonElement>(
        `[data-map-id="${entry.zoneId}"]`
      ).addEventListener("click", () => {
        void this.selectMap(entry);
      });
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-registry-category]"
    )) {
      button.addEventListener("click", () => {
        const category = button.dataset.registryCategory;
        if (
          category === "npcs" ||
          category === "items" ||
          category === "monsters"
        ) {
          void this.selectRegistryCategory(category);
        }
      });
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-editor-mode]"
    )) {
      button.addEventListener("click", () => {
        const mode = button.dataset.mapEditorMode;
        if (mode === "terrain" || mode === "npc") {
          this.switchMapEditorMode(mode);
        }
      });
    }

    this.requireElement<HTMLButtonElement>("[data-zoom-out]").addEventListener(
      "click",
      () => this.viewport?.zoomBy(1 / 1.25)
    );
    this.requireElement<HTMLButtonElement>("[data-zoom-in]").addEventListener(
      "click",
      () => this.viewport?.zoomBy(1.25)
    );
    this.requireElement<HTMLButtonElement>("[data-fit]").addEventListener(
      "click",
      () => this.viewport?.fit()
    );

    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-tool]"
    )) {
      button.addEventListener("click", () => {
        const tool = button.dataset.tool;
        if (tool === "brush" || tool === "area") {
          this.selectTool(tool);
        }
      });
    }

    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-material]"
    )) {
      button.addEventListener("click", () => {
        const material = button.dataset.material;
        if (isPaintMaterial(material)) {
          this.selectMaterial(material);
        }
      });
    }

    this.requireElement<HTMLFormElement>("[data-expansion-form]").addEventListener(
      "submit",
      (event) => this.applyExpansion(event)
    );
    this.requireElement<HTMLButtonElement>("[data-reset-map]").addEventListener(
      "click",
      () => this.resetCurrentMap()
    );
    this.requireElement<HTMLButtonElement>(
      "[data-export-bundle]"
    ).addEventListener("click", () => {
      void this.exportWorldBundle();
    });
    this.requireElement<HTMLButtonElement>(
      "[data-save-maps]"
    ).addEventListener("click", () => {
      void this.saveAllChanges();
    });
  }

  private async selectMap(entry: MapCatalogEntry) {
    if (this.saveInProgress || this.exportInProgress) {
      return;
    }

    const request = ++this.selectionRequest;
    this.switchWorkspace("map");
    this.selectionInProgress = true;
    this.updatePersistenceAvailability();
    this.selectedEntry = undefined;
    this.selectedDraft = undefined;
    this.cancelNPCPlacement();
    this.selectedMaterial = undefined;
    this.updateMaterialButtons();
    this.viewport?.setEditingMode(this.selectedTool, undefined);
    this.markSelected(entry.zoneId);
    this.setEditingControlsDisabled(true);
    this.clearExpansionError();
    this.showEditMessage("");
    this.showState(
      "loading",
      `Loading ${entry.displayName}`,
      "Preparing the session draft and terrain textures."
    );

    try {
      const existingDraft = this.draftSession.get(entry.zoneId);
      const [loadedMap, textures] = await Promise.all([
        existingDraft
          ? Promise.resolve(undefined)
          : this.dependencies.mapSource.load(entry.zoneId),
        this.loadTextures()
      ]);
      if (request !== this.selectionRequest) {
        return;
      }

      const draft =
        existingDraft ?? this.draftSession.addSnapshot(loadedMap!);
      this.selectedEntry = entry;
      this.selectedDraft = draft;
      this.currentTextures = textures;
      this.viewport?.setMap(serializeMapDraft(draft), textures);
      this.viewport?.setEditingMode(this.selectedTool, undefined);
      this.viewport?.setEditorMode(this.mapEditorMode);
      this.updateDraftInterface();
      this.syncExpansionInputs();
      this.setEditingControlsDisabled(false);
      this.showState("ready");
      this.showEditMessage(
        this.dependencies.authoring
          ? "Choose a terrain or Erase to begin painting."
          : "Read-only preview. Use the navigation controls to browse this map."
      );
      void this.ensureNPCPlacementDataLoaded();
    } catch (error) {
      if (request !== this.selectionRequest) {
        return;
      }

      this.viewport?.clear();
      this.clearMetadata();
      this.setEditingControlsDisabled(true);
      const message = error instanceof Error ? error.message : String(error);
      this.showState(
        "error",
        `Could not load ${entry.displayName}`,
        `${message} Select another map to continue.`
      );
    } finally {
      if (request === this.selectionRequest) {
        this.selectionInProgress = false;
        this.setEditingControlsDisabled(!this.selectedDraft);
        this.updatePersistenceAvailability();
      }
    }
  }

  private async selectRegistryCategory(category: RegistryCategory) {
    if (this.saveInProgress || this.exportInProgress) {
      return;
    }
    const request = ++this.selectionRequest;
    this.selectionInProgress = true;
    this.switchWorkspace("registry");
    this.markRegistryCategorySelected(category);
    this.registryView?.showLoading(category);
    this.updatePersistenceAvailability();

    try {
      await this.ensureRegistryDraftLoaded();
      if (request !== this.selectionRequest) {
        return;
      }
      this.registryView?.selectCategory(category);
      this.showRegistryMessage(
        this.dependencies.authoring
          ? `Loaded the saved ${categoryLabel(category)} registry. Select an entry to edit.`
          : `Loaded the ${categoryLabel(category)} snapshot in read-only preview.`
      );
    } catch (error) {
      if (request !== this.selectionRequest) {
        return;
      }
      const message = error instanceof Error ? error.message : String(error);
      this.registryView?.showError(category, message);
      this.showRegistryMessage(
        `Could not load ${categoryLabel(category)}: ${message}`,
        true
      );
    } finally {
      if (request === this.selectionRequest) {
        this.selectionInProgress = false;
        this.updatePersistenceAvailability();
      }
    }
  }

  private ensureRegistryDraftLoaded() {
    if (this.registryDraft) {
      return Promise.resolve(this.registryDraft);
    }
    if (!this.registryLoadPromise) {
      this.registryLoadPromise = this.dependencies.registrySource
        .loadRegistry()
        .then((registry) => {
          const draft = createRegistryDraft(registry);
          this.registryDraft = draft;
          this.registryView?.setDraft(draft);
          return draft;
        })
        .catch((error) => {
          this.registryLoadPromise = undefined;
          throw error;
        });
    }
    return this.registryLoadPromise;
  }

  private ensureNPCPlacementDataLoaded() {
    if (this.placementDraft) {
      this.refreshNPCPlacementInterface();
      return Promise.resolve(this.placementDraft);
    }
    if (!this.placementLoadPromise) {
      this.placementView?.showLoading();
      this.placementLoadPromise = Promise.all([
        this.ensureRegistryDraftLoaded(),
        this.dependencies.mapSource.loadAll(),
        this.dependencies.placementSource.loadNPCPlacements()
      ])
        .then(([registryDraft, maps, snapshot]) => {
          this.savedMaps = new Map(
            maps.map((map) => [map.zoneId, map])
          );
          const context = this.createNPCPlacementContext(
            registryDraft.working
          );
          const draft = createNPCPlacementDraft(snapshot, context);
          this.placementDraft = draft;
          this.refreshNPCPlacementInterface();
          this.updateDirtyMarkers();
          this.updateSavedSourceRelationship();
          return draft;
        })
        .catch((error) => {
          this.placementLoadPromise = undefined;
          const message = error instanceof Error ? error.message : String(error);
          this.placementView?.showError(
            `${message} Terrain editing remains available.`
          );
          this.viewport?.setNPCPlacementState(emptyNPCPlacementRenderState());
          throw error;
        });
      void this.placementLoadPromise.catch(() => undefined);
    }
    return this.placementLoadPromise;
  }

  private createNPCPlacementContext(
    registry: ContentRegistryV1 | undefined =
      this.registryDraft?.working
  ): NPCPlacementValidationContext {
    if (!registry) {
      throw new Error("The content registry must be loaded first.");
    }
    const maps = new Map(this.savedMaps);
    for (const entry of MAP_CATALOG) {
      const draft = this.draftSession.get(entry.zoneId);
      if (draft) {
        maps.set(entry.zoneId, serializeMapDraft(draft));
      }
    }
    if (maps.size !== MAP_CATALOG.length) {
      throw new Error("All saved maps must be loaded before editing NPC placements.");
    }
    return {
      maps: [...maps.values()],
      registry
    };
  }

  private applyEditRequest(request: ViewportEditRequest) {
    if (
      !this.dependencies.authoring ||
      this.saveInProgress ||
      this.exportInProgress ||
      this.mapEditorMode !== "terrain"
    ) {
      return;
    }
    const draft = this.selectedDraft;
    const material = this.selectedMaterial;
    if (!draft || !material) {
      this.showEditMessage("Choose a terrain or Erase before painting.");
      return;
    }

    try {
      const cells =
        request.kind === "brush"
          ? request.cells
          : inclusiveRectangleCells(request.start, request.end);
      const result = paintDraftCells(draft, cells, material);
      if (result.updates.length === 0) {
        this.showEditMessage("No tiles changed.");
        return;
      }

      this.viewport?.applyTileUpdates(result.updates);
      this.refreshNPCPlacementValidation();
      this.updateDraftInterface();
      this.updateSavedSourceRelationship();
      const action = material === ERASE_MATERIAL ? "Erased" : "Painted";
      this.showEditMessage(
        `${action} ${result.updates.length.toLocaleString()} ${pluralize(
          result.updates.length,
          "cell"
        )}.`
      );
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      this.showEditMessage(message, true);
    }
  }

  private applyExpansion(event: SubmitEvent) {
    event.preventDefault();
    if (
      !this.dependencies.authoring ||
      this.saveInProgress ||
      this.exportInProgress ||
      this.mapEditorMode !== "terrain"
    ) {
      return;
    }
    const draft = this.selectedDraft;
    if (!draft) {
      return;
    }

    const widthInput =
      this.requireElement<HTMLInputElement>("[data-expansion-width]");
    const heightInput =
      this.requireElement<HTMLInputElement>("[data-expansion-height]");
    try {
      expandMapDraft(draft, widthInput.valueAsNumber, heightInput.valueAsNumber);
      this.clearExpansionError();
      this.viewport?.expandMap(serializeMapDraft(draft));
      this.refreshNPCPlacementValidation();
      this.updateDraftInterface();
      this.updateSavedSourceRelationship();
      this.syncExpansionInputs();
      this.showEditMessage(
        `Expanded to ${draft.width.toLocaleString()} × ${draft.height.toLocaleString()}. New cells are void.`
      );
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      this.showExpansionError(message);
      this.showEditMessage(message, true);
    }
  }

  private resetCurrentMap() {
    if (
      !this.dependencies.authoring ||
      this.saveInProgress ||
      this.exportInProgress
    ) {
      return;
    }
    const draft = this.selectedDraft;
    const entry = this.selectedEntry;
    const textures = this.currentTextures;
    if (!draft || !entry || !textures || !isDraftDirty(draft)) {
      return;
    }
    if (
      !window.confirm(
        `Reset ${entry.displayName} to its last saved repository version? This discards this map's unsaved edits.`
      )
    ) {
      return;
    }

    resetMapDraft(draft);
    this.viewport?.setMap(serializeMapDraft(draft), textures);
    this.viewport?.setEditingMode(this.selectedTool, this.selectedMaterial);
    this.viewport?.setEditorMode(this.mapEditorMode);
    this.refreshNPCPlacementValidation();
    this.clearExpansionError();
    this.syncExpansionInputs();
    this.updateDraftInterface();
    this.updateSavedSourceRelationship();
    this.showEditMessage(
      `${entry.displayName} was reset to its last saved repository version.`
    );
  }

  private selectTool(tool: EditTool) {
    if (
      this.exportInProgress ||
      this.saveInProgress ||
      !this.dependencies.authoring ||
      !this.selectedDraft ||
      this.mapEditorMode !== "terrain" ||
      tool === this.selectedTool
    ) {
      return;
    }
    this.selectedTool = tool;
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-tool]"
    )) {
      const selected = button.dataset.tool === tool;
      button.classList.toggle("is-selected", selected);
      button.setAttribute("aria-pressed", String(selected));
    }
    this.viewport?.setEditingMode(tool, this.selectedMaterial);
    this.showEditMessage(
      tool === "brush"
        ? "Brush selected. Click or drag to paint."
        : "Area selected. Drag an inclusive rectangle and release to apply."
    );
  }

  private selectMaterial(material: PaintMaterial) {
    if (
      this.exportInProgress ||
      this.saveInProgress ||
      !this.dependencies.authoring ||
      !this.selectedDraft ||
      this.mapEditorMode !== "terrain"
    ) {
      return;
    }
    this.selectedMaterial = material;
    this.updateMaterialButtons();
    this.viewport?.setEditingMode(this.selectedTool, material);
    const label =
      material === ERASE_MATERIAL
        ? "Erase"
        : TERRAIN_DEFINITIONS.find(
            (definition) => definition.tileId === material
          )?.displayName ?? material;
    this.showEditMessage(`${label} selected.`);
  }

  private switchMapEditorMode(mode: MapEditorMode) {
    this.mapEditorMode = mode;
    this.cancelNPCPlacement();
    this.viewport?.setEditorMode(mode);
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-editor-mode]"
    )) {
      const selected = button.dataset.mapEditorMode === mode;
      button.classList.toggle("is-selected", selected);
      button.setAttribute("aria-expanded", String(selected));
    }
    this.requireElement<HTMLElement>("[data-map-tools-panel]").hidden =
      mode !== "terrain";
    this.requireElement<HTMLElement>("[data-npc-tools-panel]").hidden =
      mode !== "npc";
    if (mode === "npc" && this.selectedDraft && !this.placementDraft) {
      void this.ensureNPCPlacementDataLoaded();
    }
    this.setEditingControlsDisabled(!this.selectedDraft);
    this.refreshNPCPlacementInterface();
    if (this.selectedDraft) {
      this.showEditMessage(
        mode === "terrain"
          ? this.selectedMaterial
            ? "Map tools active. The previous paint selection was restored."
            : "Map tools active. Choose a terrain or Erase to begin painting."
          : this.placementDraft
            ? "NPC tools active. Choose a definition or drag an existing marker."
            : "NPC tools active. Loading saved placement content…"
      );
    }
  }

  private armNPC(npcId: string | undefined) {
    if (
      this.mapEditorMode !== "npc" ||
      !this.dependencies.authoring ||
      this.saveInProgress ||
      this.exportInProgress
    ) {
      return;
    }
    this.armedNpcId = npcId;
    this.selectedPlacementId = undefined;
    this.refreshNPCPlacementInterface();
  }

  private selectNPCPlacement(placementId: string | undefined) {
    this.selectedPlacementId = placementId;
    this.armedNpcId = undefined;
    this.refreshNPCPlacementInterface();
  }

  private cancelNPCPlacement() {
    this.armedNpcId = undefined;
    this.selectedPlacementId = undefined;
    this.refreshNPCPlacementInterface();
  }

  private placeNPC(npcId: string, cell: { x: number; y: number }) {
    const draft = this.placementDraft;
    if (
      !draft ||
      !this.selectedEntry ||
      !this.dependencies.authoring ||
      this.mapEditorMode !== "npc" ||
      this.saveInProgress ||
      this.exportInProgress
    ) {
      return;
    }
    try {
      const placement = addNPCPlacement(
        draft,
        npcId,
        this.selectedEntry.zoneId,
        cell,
        this.createNPCPlacementContext()
      );
      this.selectedPlacementId = placement.placementId;
      this.refreshNPCPlacementInterface();
      this.placementDraftChanged();
      this.showEditMessage(
        `Placed ${placement.npcId} as ${placement.placementId} at (${cell.x}, ${cell.y}).`
      );
    } catch (error) {
      this.showEditMessage(errorMessage(error), true);
    }
  }

  private moveNPC(placementId: string, cell: { x: number; y: number }) {
    const draft = this.placementDraft;
    if (
      !draft ||
      !this.dependencies.authoring ||
      this.mapEditorMode !== "npc" ||
      this.saveInProgress ||
      this.exportInProgress
    ) {
      return;
    }
    try {
      moveNPCPlacement(
        draft,
        placementId,
        cell,
        this.createNPCPlacementContext()
      );
      this.selectedPlacementId = placementId;
      this.refreshNPCPlacementInterface();
      this.placementDraftChanged();
      this.showEditMessage(
        `Moved ${placementId} to (${cell.x}, ${cell.y}).`
      );
    } catch (error) {
      this.showEditMessage(errorMessage(error), true);
      this.refreshNPCPlacementInterface();
    }
  }

  private renameNPCPlacement(
    placementId: string,
    nextPlacementId: string
  ) {
    const draft = this.placementDraft;
    if (!draft || !this.dependencies.authoring) {
      return;
    }
    try {
      renameUnsavedNPCPlacement(
        draft,
        placementId,
        nextPlacementId,
        this.createNPCPlacementContext()
      );
      this.selectedPlacementId = nextPlacementId;
      this.refreshNPCPlacementInterface();
      this.placementDraftChanged();
      this.showEditMessage(
        `Provisional placement ID changed to ${nextPlacementId}.`
      );
    } catch (error) {
      this.showEditMessage(errorMessage(error), true);
      this.refreshNPCPlacementInterface();
    }
  }

  private removeNPCPlacement(placementId: string) {
    const draft = this.placementDraft;
    if (!draft || !this.dependencies.authoring) {
      return;
    }
    if (
      draft.persistedIds.has(placementId) &&
      !window.confirm(
        `Remove saved NPC placement ${placementId}? This remains reversible until Save all changes.`
      )
    ) {
      return;
    }
    removeNPCPlacement(
      draft,
      placementId,
      this.createNPCPlacementContext()
    );
    this.selectedPlacementId = undefined;
    this.refreshNPCPlacementInterface();
    this.placementDraftChanged();
    this.showEditMessage(`Removed NPC placement ${placementId}.`);
  }

  private resetNPCPlacementsOnCurrentMap() {
    const draft = this.placementDraft;
    const entry = this.selectedEntry;
    if (
      !draft ||
      !entry ||
      !this.dependencies.authoring ||
      !isNPCPlacementZoneDirty(draft, entry.zoneId) ||
      !window.confirm(
        `Reset all NPC placements on ${entry.displayName} to their last saved repository version?`
      )
    ) {
      return;
    }
    resetNPCPlacementsForZone(
      draft,
      entry.zoneId,
      this.createNPCPlacementContext()
    );
    this.cancelNPCPlacement();
    this.refreshNPCPlacementInterface();
    this.placementDraftChanged();
    this.showEditMessage(
      `${entry.displayName}'s NPC placements were reset to their saved baseline.`
    );
  }

  private validateNPCTarget(
    request:
      | { kind: "place"; npcId: string; cell: { x: number; y: number } }
      | {
          kind: "move";
          placementId: string;
          cell: { x: number; y: number };
        }
  ) {
    const draft = this.placementDraft;
    const zoneId = this.selectedEntry?.zoneId;
    if (!draft || !zoneId) {
      return {
        valid: false,
        message: "NPC placements are still loading."
      };
    }
    const candidate = structuredClone(draft.working);
    let placementId: string;
    if (request.kind === "place") {
      placementId = suggestNPCPlacementId(draft, request.npcId);
      candidate.placements.push({
        placementId,
        npcId: request.npcId,
        zoneId,
        position: { ...request.cell }
      });
    } else {
      placementId = request.placementId;
      const placement = candidate.placements.find(
        (entry) => entry.placementId === placementId
      );
      if (!placement) {
        return { valid: false, message: "That NPC placement no longer exists." };
      }
      placement.position = { ...request.cell };
    }
    const issue = validateNPCPlacementSnapshot(
      candidate,
      this.createNPCPlacementContext()
    ).find((entry) => entry.placementId === placementId);
    return issue
      ? { valid: false, message: issue.message }
      : { valid: true };
  }

  private refreshNPCPlacementValidation() {
    if (!this.placementDraft) {
      return;
    }
    try {
      refreshNPCPlacementDraft(
        this.placementDraft,
        this.createNPCPlacementContext()
      );
    } catch {
      // Loading errors are surfaced by the placement workspace.
    }
    this.refreshNPCPlacementInterface();
    this.placementDraftChanged();
  }

  private refreshNPCPlacementInterface() {
    const draft = this.placementDraft;
    const registry = this.registryDraft?.working;
    const zoneId = this.selectedEntry?.zoneId;
    this.placementView?.setState({
      draft,
      registry,
      zoneId,
      selectedPlacementId: this.selectedPlacementId,
      armedNpcId: this.armedNpcId
    });
    if (!draft || !registry || !zoneId) {
      this.viewport?.setNPCPlacementState(emptyNPCPlacementRenderState());
      return;
    }
    const invalidPlacementIds = new Set(
      draft.issues.flatMap((issue) =>
        issue.placementId ? [issue.placementId] : []
      )
    );
    const dirtyPlacementIds = new Set(
      draft.working.placements
        .filter((placement) =>
          isNPCPlacementDirty(draft, placement.placementId)
        )
        .map(({ placementId }) => placementId)
    );
    this.viewport?.setNPCPlacementState({
      placements: draft.working.placements,
      definitions: registry.npcs,
      dirtyPlacementIds,
      invalidPlacementIds,
      selectedPlacementId: this.selectedPlacementId,
      armedNpcId: this.armedNpcId,
      editable:
        this.dependencies.authoring &&
        !this.saveInProgress &&
        !this.exportInProgress
    });
  }

  private placementDraftChanged() {
    this.updateDirtyMarkers();
    this.updateSavedSourceRelationship();
  }

  private loadTextures() {
    if (!this.texturePromise) {
      this.texturePromise = loadTerrainTextures().catch((error) => {
        this.texturePromise = undefined;
        throw error;
      });
    }
    return this.texturePromise;
  }

  private async saveAllChanges() {
    const repository = this.dependencies.contentRepository;
    if (
      !repository ||
      this.saveInProgress ||
      this.exportInProgress ||
      this.selectionInProgress
    ) {
      return;
    }

    const dirtyMaps = this.draftSession.captureDirtyMaps();
    const dirtyRegistry = isRegistryDraftDirty(this.registryDraft);
    const dirtyPlacements = isNPCPlacementDraftDirty(this.placementDraft);
    if (
      dirtyMaps.length === 0 &&
      !dirtyRegistry &&
      !dirtyPlacements
    ) {
      return;
    }
    if (dirtyRegistry && this.registryDraft!.issues.length > 0) {
      this.showSaveError(
        `Registry draft contains ${this.registryDraft!.issues.length} validation ${
          this.registryDraft!.issues.length === 1 ? "issue" : "issues"
        }.`
      );
      return;
    }
    if (this.placementDraft && this.placementDraft.issues.length > 0) {
      this.showSaveError(
        `NPC placements contain ${this.placementDraft.issues.length} validation ${
          this.placementDraft.issues.length === 1 ? "issue" : "issues"
        }.`
      );
      return;
    }

    this.saveInProgress = true;
    this.viewport?.setEditingMode(this.selectedTool, this.selectedMaterial);
    this.viewport?.setEditorMode(this.mapEditorMode);
    this.setOperationLock(true);
    this.showSaveProgress(
      dirtyMaps.length,
      dirtyRegistry,
      dirtyPlacements
    );

    try {
      const placementContext = this.placementDraft
        ? this.createNPCPlacementContext()
        : undefined;
      const saved = await repository.saveAllChanges({
        maps: dirtyMaps,
        ...(dirtyRegistry
          ? { registry: serializeRegistryDraft(this.registryDraft!) }
          : {}),
        ...(dirtyPlacements
          ? {
              npcPlacements: serializeNPCPlacementDraft(
                this.placementDraft!,
                placementContext!
              )
            }
          : {})
      });
      this.draftSession.assertSavedMapsMatchDrafts(saved.maps);
      if (dirtyRegistry) {
        if (!saved.registry) {
          throw new Error("Content save response omitted the saved registry.");
        }
        assertSavedRegistryMatchesDraft(this.registryDraft!, saved.registry);
      }
      if (dirtyPlacements) {
        if (!saved.npcPlacements) {
          throw new Error(
            "Content save response omitted the saved NPC placements."
          );
        }
        assertSavedNPCPlacementsMatchDraft(
          this.placementDraft!,
          saved.npcPlacements,
          placementContext!
        );
      }
      this.draftSession.commitSavedMaps(saved.maps);
      for (const map of saved.maps) {
        this.savedMaps.set(map.zoneId, map);
      }
      if (dirtyRegistry) {
        commitSavedRegistry(this.registryDraft!, saved.registry);
      }
      if (dirtyPlacements) {
        commitSavedNPCPlacements(
          this.placementDraft!,
          saved.npcPlacements,
          this.createNPCPlacementContext()
        );
      }
      if (saved.maps.length > 0) {
        this.savedSourceChangedSinceExport = true;
      }
      this.updateDraftInterface();
      this.updateDirtyMarkers();
      this.registryView?.refresh();
      this.refreshNPCPlacementInterface();
      this.showSaveSuccess(
        saved.maps.length,
        dirtyRegistry,
        dirtyPlacements
      );
      this.updateSavedSourceRelationship();
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      this.showSaveError(message);
      this.updateSavedSourceRelationship();
    } finally {
      this.saveInProgress = false;
      this.setOperationLock(false);
    }
  }

  private async exportWorldBundle() {
    if (
      this.saveInProgress ||
      this.exportInProgress ||
      this.selectionInProgress ||
      this.draftSession.hasDirtyDrafts()
    ) {
      if (this.draftSession.hasDirtyDrafts()) {
        this.updateSavedSourceRelationship();
      }
      return;
    }

    this.exportInProgress = true;
    this.viewport?.setEditingMode(this.selectedTool, this.selectedMaterial);
    this.viewport?.setEditorMode(this.mapEditorMode);
    this.setOperationLock(true);
    this.showExportProgress();

    try {
      const artifact = await runWorldBundleExport(
        this.dependencies.mapSource,
        this.dependencies
      );
      this.latestExport = artifact;
      this.savedSourceChangedSinceExport = false;
      this.showExportSuccess(artifact);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      this.showExportError(message);
    } finally {
      this.exportInProgress = false;
      this.setOperationLock(false);
    }
  }

  private markSelected(zoneId: string) {
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-id]"
    )) {
      const selected = button.dataset.mapId === zoneId;
      button.classList.toggle("is-selected", selected);
      button.setAttribute("aria-pressed", String(selected));
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-registry-category]"
    )) {
      button.classList.remove("is-selected");
      button.setAttribute("aria-pressed", "false");
    }
  }

  private markRegistryCategorySelected(category: RegistryCategory) {
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-id]"
    )) {
      button.classList.remove("is-selected");
      button.setAttribute("aria-pressed", "false");
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-registry-category]"
    )) {
      const selected = button.dataset.registryCategory === category;
      button.classList.toggle("is-selected", selected);
      button.setAttribute("aria-pressed", String(selected));
    }
  }

  private updateDraftInterface() {
    const entry = this.selectedEntry;
    const draft = this.selectedDraft;
    if (!entry || !draft) {
      return;
    }
    this.setText("[data-meta-name]", entry.displayName);
    this.setText("[data-meta-zone]", draft.zoneId);
    this.setText("[data-meta-size]", `${draft.width} × ${draft.height}`);
    this.setText("[data-meta-origin]", `(${draft.originX}, ${draft.originY})`);
    this.setText("[data-meta-tiles]", draft.tiles.size.toLocaleString());
    this.requireElement<HTMLElement>("[data-meta-empty]").hidden = true;
    this.requireElement<HTMLElement>("[data-meta-details]").hidden = false;

    const dirty = isDraftDirty(draft);
    const status = this.requireElement<HTMLElement>("[data-draft-status]");
    status.textContent = this.dependencies.authoring
      ? dirty
        ? "Unsaved repository changes"
        : "Matches saved repository"
      : "Read-only build snapshot";
    status.classList.toggle("is-dirty", dirty);
    this.requireElement<HTMLButtonElement>("[data-reset-map]").disabled =
      !this.dependencies.authoring ||
      this.saveInProgress ||
      this.exportInProgress ||
      !dirty;
    this.updateDirtyMarkers();
    this.updatePersistenceAvailability();
  }

  private updateDirtyMarkers() {
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-id]"
    )) {
      const zoneId = button.dataset.mapId ?? "";
      const dirty =
        isDraftDirtyIfPresent(this.draftSession.get(zoneId)) ||
        isNPCPlacementZoneDirty(this.placementDraft, zoneId);
      button.classList.toggle("is-dirty", dirty);
      const marker = button.querySelector<HTMLElement>("[data-map-dirty]");
      if (marker) {
        marker.hidden = !dirty;
      }
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-registry-category]"
    )) {
      const category = button.dataset.registryCategory as
        | RegistryCategory
        | undefined;
      if (!category || !this.registryDraft) {
        continue;
      }
      const dirty = registryCategoryDirty(this.registryDraft, category);
      const invalid = registryCategoryInvalid(this.registryDraft, category);
      button.classList.toggle("is-dirty", dirty);
      button.classList.toggle("is-invalid", invalid);
      const marker = button.querySelector<HTMLElement>(
        "[data-registry-dirty]"
      );
      if (marker) {
        marker.hidden = !dirty;
      }
      const error = button.querySelector<HTMLElement>(
        "[data-registry-invalid]"
      );
      if (error) {
        error.hidden = !invalid;
      }
    }
  }

  private updateSavedSourceRelationship() {
    const dirtyMaps = this.draftSession.hasDirtyDrafts();
    const dirtyRegistry = isRegistryDraftDirty(this.registryDraft);
    const dirtyPlacements = isNPCPlacementDraftDirty(this.placementDraft);
    const dirty = dirtyMaps || dirtyRegistry || dirtyPlacements;
    const saveStatus = this.requireElement<HTMLElement>("[data-save-status]");
    if (this.dependencies.authoring && !this.saveInProgress) {
      if (dirty && saveStatus.dataset.state !== "error") {
        const dirtyCount = this.draftSession.captureDirtyMaps().length;
        saveStatus.dataset.state = "unsaved";
        saveStatus.removeAttribute("aria-busy");
        this.setText(
          "[data-save-summary]",
          [
            dirtyCount > 0
              ? `${dirtyCount.toLocaleString()} dirty ${pluralize(
                  dirtyCount,
                  "map"
                )}`
              : "",
            dirtyRegistry ? "registry changes" : ""
            ,
            dirtyPlacements ? "NPC placement changes" : ""
          ]
            .filter(Boolean)
            .join(" and ") + " must be saved to the repository."
        );
      } else if (!dirty && saveStatus.dataset.state !== "success") {
        saveStatus.dataset.state = "idle";
        saveStatus.removeAttribute("aria-busy");
        this.setText(
          "[data-save-summary]",
          "No unsaved repository changes."
        );
      }
    }
    const status = this.requireElement<HTMLElement>("[data-export-status]");
    if (dirtyMaps) {
      status.dataset.state = "unsaved";
      status.removeAttribute("aria-busy");
      this.setText(
        "[data-export-summary]",
        "Save all changes before exporting. Bundles use repository maps only."
      );
      this.requireElement<HTMLElement>("[data-export-details]").hidden =
        !this.latestExport;
    } else if (this.savedSourceChangedSinceExport) {
      status.dataset.state = "stale";
      status.removeAttribute("aria-busy");
      this.setText(
        "[data-export-summary]",
        "Repository maps are saved and ready for a new World Bundle export."
      );
      this.requireElement<HTMLElement>("[data-export-details]").hidden =
        !this.latestExport;
    } else if (this.latestExport && !dirtyRegistry && !dirtyPlacements) {
      this.showExportSuccess(this.latestExport);
    } else {
      status.dataset.state =
        dirtyRegistry || dirtyPlacements ? "stale" : "idle";
      status.removeAttribute("aria-busy");
      this.setText(
        "[data-export-summary]",
        dirtyRegistry || dirtyPlacements
          ? `Map-only v1 remains exportable. Unsaved ${
              [
                dirtyRegistry ? "registry" : "",
                dirtyPlacements ? "NPC placement" : ""
              ]
                .filter(Boolean)
                .join(" and ")
            } changes are not included.`
          : this.dependencies.authoring
            ? "Exports all three saved repository maps. Registry and NPC placement content are not included in v1."
            : "Exports all three embedded maps. Registry and NPC placement content are not included in v1."
      );
      this.requireElement<HTMLElement>("[data-export-details]").hidden =
        !this.latestExport;
    }
    this.updatePersistenceAvailability();
  }

  private updateMaterialButtons() {
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-material]"
    )) {
      const selected = button.dataset.material === this.selectedMaterial;
      button.classList.toggle("is-selected", selected);
      button.setAttribute("aria-pressed", String(selected));
    }
  }

  private syncExpansionInputs() {
    const draft = this.selectedDraft;
    if (!draft) {
      return;
    }
    this.requireElement<HTMLInputElement>("[data-expansion-width]").value =
      String(draft.width);
    this.requireElement<HTMLInputElement>("[data-expansion-height]").value =
      String(draft.height);
  }

  private clearMetadata() {
    this.requireElement<HTMLElement>("[data-meta-empty]").hidden = false;
    this.requireElement<HTMLElement>("[data-meta-details]").hidden = true;
    this.updateZoom(undefined);
  }

  private updateZoom(zoom: number | undefined) {
    const value =
      zoom === undefined
        ? "—"
        : `${Math.max(0.01, zoom * 100).toLocaleString(undefined, {
            maximumFractionDigits: zoom < 0.1 ? 2 : 0
          })}%`;
    this.setText("[data-zoom-value]", value);
    this.setText("[data-meta-zoom]", value);
  }

  private setViewControlsDisabled(disabled: boolean) {
    for (const control of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-view-control]"
    )) {
      control.disabled = disabled;
    }
  }

  private setEditingControlsDisabled(disabled: boolean) {
    this.setViewControlsDisabled(disabled);
    for (const control of this.root.querySelectorAll<
      HTMLButtonElement | HTMLInputElement
    >("[data-edit-control]")) {
      control.disabled =
        disabled ||
        !this.dependencies.authoring ||
        this.mapEditorMode !== "terrain";
    }
    const reset = this.requireElement<HTMLButtonElement>("[data-reset-map]");
    reset.disabled =
      disabled ||
      !this.dependencies.authoring ||
      !this.selectedDraft ||
      !isDraftDirty(this.selectedDraft);
  }

  private setOperationLock(locked: boolean) {
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-id]"
    )) {
      button.disabled = locked;
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-registry-category]"
    )) {
      button.disabled = locked;
    }
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-editor-mode]"
    )) {
      button.disabled = locked;
    }
    this.registryView?.setLocked(locked);
    this.placementView?.setLocked(locked);
    this.setEditingControlsDisabled(locked || !this.selectedDraft);
    this.refreshNPCPlacementInterface();
    this.updatePersistenceAvailability();
  }

  private updatePersistenceAvailability() {
    const exportButton =
      this.root.querySelector<HTMLButtonElement>("[data-export-bundle]");
    const saveButton =
      this.root.querySelector<HTMLButtonElement>("[data-save-maps]");
    if (!exportButton || !saveButton) {
      return;
    }
    const dirtyMaps = this.draftSession.hasDirtyDrafts();
    const dirtyRegistry = isRegistryDraftDirty(this.registryDraft);
    const dirtyPlacements = isNPCPlacementDraftDirty(this.placementDraft);
    const dirty = dirtyMaps || dirtyRegistry || dirtyPlacements;
    const invalidRegistry =
      dirtyRegistry && (this.registryDraft?.issues.length ?? 0) > 0;
    const invalidPlacements =
      (this.placementDraft?.issues.length ?? 0) > 0;
    const busy =
      this.saveInProgress ||
      this.exportInProgress ||
      this.selectionInProgress;
    exportButton.disabled = busy || dirtyMaps;
    exportButton.textContent = this.exportInProgress
      ? "Exporting…"
      : "Export world bundle";
    saveButton.disabled =
      !this.dependencies.authoring ||
      busy ||
      !dirty ||
      invalidRegistry ||
      invalidPlacements;
    saveButton.title = invalidRegistry
      ? "Fix registry validation issues before saving."
      : invalidPlacements
        ? "Fix NPC placement validation issues before saving."
      : "";
    saveButton.textContent = this.saveInProgress
      ? "Saving…"
      : this.dependencies.authoring
        ? "Save all changes"
        : "Save unavailable";
  }

  private showSaveProgress(
    mapCount: number,
    registryIncluded: boolean,
    placementsIncluded: boolean
  ) {
    const status = this.requireElement<HTMLElement>("[data-save-status]");
    status.dataset.state = "progress";
    status.setAttribute("aria-busy", "true");
    this.setText(
      "[data-save-summary]",
      `Writing ${
        [
          mapCount > 0
            ? `${mapCount.toLocaleString()} dirty ${pluralize(mapCount, "map")}`
            : "",
          registryIncluded ? "the content registry" : "",
          placementsIncluded ? "NPC placements" : ""
        ]
          .filter(Boolean)
          .join(" and ")
      } to the repository…`
    );
  }

  private showSaveSuccess(
    mapCount: number,
    registryIncluded: boolean,
    placementsIncluded: boolean
  ) {
    const status = this.requireElement<HTMLElement>("[data-save-status]");
    status.dataset.state = "success";
    status.removeAttribute("aria-busy");
    this.setText(
      "[data-save-summary]",
      `Saved ${
        [
          mapCount > 0
            ? `${mapCount.toLocaleString()} ${pluralize(mapCount, "map")}`
            : "",
          registryIncluded ? "the content registry" : "",
          placementsIncluded ? "NPC placements" : ""
        ]
          .filter(Boolean)
          .join(" and ")
      }. Reset controls now restore this repository version.`
    );
    this.requireElement<HTMLElement>("[data-live-status]").textContent =
      "Repository changes saved.";
  }

  private showSaveError(message: string) {
    const status = this.requireElement<HTMLElement>("[data-save-status]");
    status.dataset.state = "error";
    status.removeAttribute("aria-busy");
    this.setText(
      "[data-save-summary]",
      `Save failed: ${message} Unsaved drafts were kept.`
    );
    this.requireElement<HTMLElement>("[data-live-status]").textContent =
      `Content repository save failed: ${message}`;
  }

  private showExportProgress() {
    const status = this.requireElement<HTMLElement>("[data-export-status]");
    status.dataset.state = "progress";
    status.setAttribute("aria-busy", "true");
    this.setText(
      "[data-export-summary]",
      this.dependencies.authoring
        ? "Reading all three saved repository maps and calculating their checksum…"
        : "Reading all three embedded maps and calculating their checksum…"
    );
    this.requireElement<HTMLElement>("[data-export-details]").hidden = true;
  }

  private showExportSuccess(artifact: WorldBundleArtifact) {
    const status = this.requireElement<HTMLElement>("[data-export-status]");
    status.dataset.state = "success";
    status.removeAttribute("aria-busy");
    this.setText(
      "[data-export-summary]",
      `Downloaded ${artifact.filename}. The bundle matches ${
        this.dependencies.authoring
          ? "the saved repository maps"
          : "the maps embedded by this build"
      }. Registry and NPC placement content are not included in World Bundle v1.`
    );
    this.setText("[data-export-revision]", artifact.bundle.revision);
    this.setText("[data-export-checksum]", artifact.bundle.checksum);
    this.setText("[data-export-filename]", artifact.filename);
    this.setText(
      "[data-export-map-count]",
      artifact.bundle.maps.length.toLocaleString()
    );
    this.setText(
      "[data-export-tile-count]",
      artifact.totalTileCount.toLocaleString()
    );
    this.requireElement<HTMLElement>("[data-export-details]").hidden = false;
    this.requireElement<HTMLElement>("[data-live-status]").textContent =
      `World Bundle ${artifact.bundle.revision} downloaded.`;
  }

  private showExportError(message: string) {
    const status = this.requireElement<HTMLElement>("[data-export-status]");
    status.dataset.state = "error";
    status.removeAttribute("aria-busy");
    this.setText(
      "[data-export-summary]",
      `Export failed: ${message} Fix the problem and try again.`
    );
    this.requireElement<HTMLElement>("[data-export-details]").hidden = true;
    this.requireElement<HTMLElement>("[data-live-status]").textContent =
      `World Bundle export failed: ${message}`;
  }

  private showState(
    state: "empty" | "loading" | "error" | "ready",
    title?: string,
    detail?: string
  ) {
    for (const overlay of this.root.querySelectorAll<HTMLElement>(
      "[data-overlay]"
    )) {
      overlay.hidden = overlay.dataset.overlay !== state;
    }

    if (state === "loading") {
      this.setText("[data-loading-title]", title ?? "Loading map");
      this.setText("[data-loading-detail]", detail ?? "");
    }
    if (state === "error") {
      this.setText("[data-error-title]", title ?? "Map load failed");
      this.setText("[data-error-detail]", detail ?? "");
    }

    const status = this.requireElement<HTMLElement>("[data-live-status]");
    status.textContent =
      state === "ready" ? "Map ready." : [title, detail].filter(Boolean).join(". ");
  }

  private showEditMessage(message: string, isError = false) {
    const element = this.requireElement<HTMLElement>("[data-edit-message]");
    element.hidden = message === "";
    element.textContent = message;
    element.classList.toggle("is-error", isError);
    if (message) {
      this.requireElement<HTMLElement>("[data-live-status]").textContent =
        message;
    }
  }

  private showExpansionError(message: string) {
    const element = this.requireElement<HTMLElement>("[data-expansion-error]");
    element.hidden = false;
    element.textContent = message;
  }

  private clearExpansionError() {
    const element = this.requireElement<HTMLElement>("[data-expansion-error]");
    element.hidden = true;
    element.textContent = "";
  }

  private switchWorkspace(mode: "map" | "registry") {
    if (mode !== "map") {
      this.cancelNPCPlacement();
    }
    this.workspaceMode = mode;
    this.requireElement<HTMLElement>("[data-workspace]").dataset.workspaceMode =
      mode;
    this.requireElement<HTMLElement>("[data-map-workspace]").hidden =
      mode !== "map";
    this.requireElement<HTMLElement>("[data-map-inspector]").hidden =
      mode !== "map";
    this.requireElement<HTMLElement>("[data-registry-workspace]").hidden =
      mode !== "registry";
    this.requireElement<HTMLElement>("[data-registry-inspector]").hidden =
      mode !== "registry";
  }

  private registryDraftChanged() {
    this.refreshNPCPlacementValidation();
    this.updateDirtyMarkers();
    this.updateSavedSourceRelationship();
  }

  private showRegistryMessage(message: string, isError = false) {
    const element = this.requireElement<HTMLElement>(
      "[data-registry-message]"
    );
    element.hidden = message === "";
    element.textContent = message;
    element.classList.toggle("is-error", isError);
    if (message) {
      this.requireElement<HTMLElement>("[data-live-status]").textContent =
        message;
    }
  }

  private readonly handleBeforeUnload = (event: BeforeUnloadEvent) => {
    if (
      !this.draftSession.hasDirtyDrafts() &&
      !isRegistryDraftDirty(this.registryDraft) &&
      !isNPCPlacementDraftDirty(this.placementDraft)
    ) {
      return;
    }
    event.preventDefault();
    event.returnValue = "";
  };

  private setText(selector: string, value: string) {
    this.requireElement<HTMLElement>(selector).textContent = value;
  }

  private requireElement<T extends Element>(selector: string): T {
    const element = this.root.querySelector<T>(selector);
    if (!element) {
      throw new Error(`World Builder UI is missing ${selector}.`);
    }
    return element;
  }
}

function applicationMarkup(authoring: boolean) {
  const mapButtons = MAP_CATALOG.map(
    (entry, index) => `
      <button
        class="map-option"
        type="button"
        data-map-id="${entry.zoneId}"
        aria-pressed="false"
      >
        <span class="map-option-index">${String(index + 1).padStart(2, "0")}</span>
        <span class="map-option-copy">
          <strong>${entry.displayName}</strong>
          <span>${entry.zoneId}</span>
        </span>
        <span class="map-option-state">
          <span class="map-dirty-marker" data-map-dirty hidden aria-label="Unsaved changes"></span>
          <span class="map-option-arrow" aria-hidden="true">→</span>
        </span>
      </button>
    `
  ).join("");
  const registryNavigation = (
    [
      ["npcs", "NPCs", "Definitions & interactions"],
      ["items", "Items", "Equipment & inventory"],
      ["monsters", "Monsters", "Combat stats & loot"]
    ] as const
  )
    .map(
      ([category, label, detail]) => `
        <button
          class="map-option registry-option"
          type="button"
          data-registry-category="${category}"
          aria-pressed="false"
        >
          <span class="registry-option-icon" aria-hidden="true">${label.slice(0, 1)}</span>
          <span class="map-option-copy">
            <strong>${label}</strong>
            <span>${detail}</span>
          </span>
          <span class="map-option-state">
            <span class="registry-invalid-marker" data-registry-invalid hidden aria-label="Invalid draft">!</span>
            <span class="map-dirty-marker" data-registry-dirty hidden aria-label="Unsaved changes"></span>
            <span class="map-option-arrow" aria-hidden="true">→</span>
          </span>
        </button>
      `
    )
    .join("");

  const materials = TERRAIN_DEFINITIONS.map(
    (definition) => `
      <button
        class="material-option"
        type="button"
        data-edit-control
        data-material="${definition.tileId}"
        aria-pressed="false"
        disabled
      >
        <span
          class="material-swatch"
          style="background-image: url('${definition.texturePath}')"
          aria-hidden="true"
        ></span>
        <span>${definition.displayName}</span>
      </button>
    `
  ).join("");

  return `
    <div class="desktop-notice">
      <p class="eyebrow">Desktop workspace</p>
      <h1>Give the World Builder a little more room.</h1>
      <p>This editor requires a viewport of at least 1024 × 640.</p>
    </div>

    <div class="world-builder${authoring ? "" : " is-preview"}">
      <header class="app-header">
        <div class="brand-lockup">
          <div class="brand-mark" aria-hidden="true">N</div>
          <div>
            <p class="eyebrow">Nahuin tools</p>
            <h1>World Builder</h1>
          </div>
        </div>
        <div class="mode-badge">
          <span class="mode-dot" aria-hidden="true"></span>
          ${authoring ? "Repository editor · Development" : "Read-only preview"}
        </div>
      </header>

      <main class="workspace" data-workspace data-workspace-mode="map">
        <aside class="panel map-panel" aria-labelledby="maps-title">
          <div class="panel-heading">
            <p class="eyebrow">World catalog</p>
            <h2 id="maps-title">Current maps</h2>
            <p>${
              authoring
                ? "Select a saved repository map to create or resume its draft."
                : "Browse the maps embedded by the latest production build."
            }</p>
          </div>
          <div class="map-list">${mapButtons}</div>
          <div class="catalog-section-heading">
            <p class="eyebrow">Registry</p>
            <span>Saved content</span>
          </div>
          <div class="map-list registry-navigation">${registryNavigation}</div>
          <section
            class="repository-save"
            data-save-status
            data-state="${authoring ? "idle" : "preview"}"
            aria-labelledby="repository-save-title"
          >
            <div class="bundle-export-heading">
              <div>
                <p class="eyebrow">Authoring source</p>
                <h3 id="repository-save-title">Content repository</h3>
              </div>
              <span>${authoring ? "Writable" : "Read only"}</span>
            </div>
            <button type="button" data-save-maps disabled>
              ${authoring ? "Save all changes" : "Save unavailable"}
            </button>
            <p data-save-summary>
              ${
                authoring
                  ? "No unsaved repository changes."
                  : "Run pnpm dev to edit and save repository content."
              }
            </p>
          </section>
          <section
            class="bundle-export"
            data-export-status
            data-state="idle"
            aria-labelledby="bundle-export-title"
          >
            <div class="bundle-export-heading">
              <div>
                <p class="eyebrow">Map-only artifact</p>
                <h3 id="bundle-export-title">World Bundle</h3>
              </div>
              <span>JSON · v1</span>
            </div>
            <button type="button" data-export-bundle>
              Export world bundle
            </button>
            <p data-export-summary>
              ${
                authoring
                  ? "Exports saved maps only. Registry and NPC placement content are not included in v1."
                  : "Exports embedded maps only. Registry and NPC placement content are not included in v1."
              }
            </p>
            <dl class="bundle-export-details" data-export-details hidden>
              <div>
                <dt>Revision</dt>
                <dd data-export-revision></dd>
              </div>
              <div class="bundle-export-wide">
                <dt>Checksum</dt>
                <dd data-export-checksum></dd>
              </div>
              <div class="bundle-export-wide">
                <dt>Filename</dt>
                <dd data-export-filename></dd>
              </div>
              <div>
                <dt>Maps</dt>
                <dd data-export-map-count></dd>
              </div>
              <div>
                <dt>Tiles</dt>
                <dd data-export-tile-count></dd>
              </div>
            </dl>
          </section>
          <div class="panel-footnote">
            <span>3 maps · 25 records</span>
            <span>${authoring ? "Repository source" : "Read-only build"}</span>
          </div>
        </aside>

        <section class="map-workspace" data-map-workspace aria-label="Map workspace">
          <div class="map-toolbar">
            <div class="toolbar-copy">
              <p class="toolbar-title">${authoring ? "Map editor" : "Map preview"}</p>
              <p class="toolbar-hint">Wheel zoom · Middle-drag or Space + drag pan</p>
            </div>
            <div class="tool-controls" aria-label="Painting tool">
              <button
                type="button"
                data-edit-control
                data-tool="brush"
                aria-pressed="true"
                class="is-selected"
                disabled
              >Brush</button>
              <button
                type="button"
                data-edit-control
                data-tool="area"
                aria-pressed="false"
                disabled
              >Area</button>
            </div>
            <div class="view-controls" aria-label="Map view controls">
              <button
                type="button"
                data-view-control
                data-zoom-out
                aria-label="Zoom out"
                disabled
              >−</button>
              <output data-zoom-value aria-label="Current zoom">—</output>
              <button
                type="button"
                data-view-control
                data-zoom-in
                aria-label="Zoom in"
                disabled
              >+</button>
              <button
                class="fit-button"
                type="button"
                data-view-control
                data-fit
                disabled
              >Fit</button>
            </div>
          </div>

          <div class="viewport-frame" data-viewport>
            <p class="viewport-message" data-edit-message role="status" hidden></p>
            <div class="viewport-overlay empty-state" data-overlay="empty">
              <div class="empty-glyph" aria-hidden="true">
                <span></span><span></span><span></span><span></span>
              </div>
              <p class="eyebrow">No map selected</p>
              <h2>Choose a map to begin ${authoring ? "editing" : "browsing"}.</h2>
              <p>${
                authoring
                  ? "Each selected map receives an independent unsaved draft."
                  : "Preview mode loads the map snapshot embedded by this build."
              }</p>
            </div>
            <div class="viewport-overlay loading-state" data-overlay="loading" hidden>
              <div class="loading-ring" aria-hidden="true"></div>
              <p class="eyebrow">Loading ${authoring ? "repository map" : "embedded map"}</p>
              <h2 data-loading-title>Loading map</h2>
              <p data-loading-detail></p>
            </div>
            <div class="viewport-overlay error-state" data-overlay="error" hidden>
              <div class="error-mark" aria-hidden="true">!</div>
              <p class="eyebrow">Map unavailable</p>
              <h2 data-error-title>Map load failed</h2>
              <p data-error-detail></p>
            </div>
            <div data-overlay="ready" hidden></div>
          </div>
          <p class="sr-only" data-live-status aria-live="polite">
            No map selected.
          </p>
        </section>

        <section
          class="registry-workspace"
          data-registry-workspace
          aria-label="Content registry workspace"
          hidden
        >
          <p
            class="viewport-message registry-message"
            data-registry-message
            role="status"
            hidden
          ></p>
          <div class="registry-list-host" data-registry-list-host></div>
        </section>

        <aside class="panel inspector-panel map-inspector-panel" data-map-inspector aria-label="Map authoring tools">
          <button
            class="inspector-accordion-trigger is-selected"
            type="button"
            data-map-editor-mode="terrain"
            aria-expanded="true"
            aria-controls="map-tools-panel"
          >
            <span><small>${authoring ? "Authoring" : "Preview"}</small>Map tools</span>
            <span aria-hidden="true">⌄</span>
          </button>
          <div id="map-tools-panel" class="inspector-accordion-panel" data-map-tools-panel>
            <div class="panel-heading compact-panel-heading">
              <p class="eyebrow">${authoring ? "Terrain editing" : "Map details"}</p>
              <h2 id="inspector-title">${authoring ? "Paint & expand" : "Saved map"}</h2>
            </div>
            <div class="inspector-empty" data-meta-empty>
            <div class="inspector-line"></div>
            <div class="inspector-line short"></div>
            <p>${
              authoring
                ? "Paint materials and map controls appear here after selection."
                : "Map metadata appears here after selection. Editing is disabled."
	            }</p>
	          </div>
	            <div class="inspector-details" data-meta-details hidden>
            <div class="map-identity">
              <span>Selected map</span>
              <strong data-meta-name></strong>
              <small data-draft-status>${
                authoring ? "Matches saved repository" : "Read-only build snapshot"
              }</small>
            </div>

            <section class="inspector-section" aria-labelledby="materials-title">
              <div class="section-heading">
                <h3 id="materials-title">Paint material</h3>
                <span>Choose one</span>
              </div>
              <div class="material-grid">
                ${materials}
                <button
                  class="material-option erase-option"
                  type="button"
                  data-edit-control
                  data-material="erase"
                  aria-pressed="false"
                  disabled
                >
                  <span class="material-swatch erase-swatch" aria-hidden="true">×</span>
                  <span>Erase</span>
                </button>
              </div>
              <p class="section-help">Terrain always applies its default walkability.</p>
            </section>

            <section class="inspector-section">
              <div class="section-heading">
                <h3>Map details</h3>
              </div>
              <dl>
                <div>
                  <dt>Zone ID</dt>
                  <dd data-meta-zone></dd>
                </div>
                <div>
                  <dt>Dimensions</dt>
                  <dd data-meta-size></dd>
                </div>
                <div>
                  <dt>Origin</dt>
                  <dd data-meta-origin></dd>
                </div>
                <div>
                  <dt>Serialized tiles</dt>
                  <dd data-meta-tiles></dd>
                </div>
                <div>
                  <dt>Current zoom</dt>
                  <dd data-meta-zoom>—</dd>
                </div>
              </dl>
            </section>

            <section class="inspector-section">
              <div class="section-heading">
                <h3>Expand map</h3>
                <span>Grow only</span>
              </div>
              <form class="expansion-form" data-expansion-form novalidate>
                <label>
                  <span>Width · east</span>
                  <input
                    type="number"
                    min="1"
                    step="1"
                    inputmode="numeric"
                    data-edit-control
                    data-expansion-width
                    disabled
                  >
                </label>
                <label>
                  <span>Height · north</span>
                  <input
                    type="number"
                    min="1"
                    step="1"
                    inputmode="numeric"
                    data-edit-control
                    data-expansion-height
                    disabled
                  >
                </label>
                <button
                  type="submit"
                  data-edit-control
                  disabled
                >Apply expansion</button>
              </form>
              <p class="form-error" data-expansion-error hidden></p>
              <p class="section-help">New cells remain void. Origin stays at (0,0).</p>
            </section>

            <button class="reset-button" type="button" data-reset-map disabled>
              Reset current map
            </button>
            <div class="session-note">
              <span aria-hidden="true">◇</span>
              <p>${
                authoring
                  ? "<strong>Repository backed.</strong> Save all changes before export. Reloading discards only unsaved drafts."
                  : "<strong>Read-only preview.</strong> Run pnpm dev to edit repository maps. Export uses this build's embedded maps."
              }</p>
            </div>
            </div>
          </div>
          <button
            class="inspector-accordion-trigger"
            type="button"
            data-map-editor-mode="npc"
            aria-expanded="false"
            aria-controls="npc-tools-panel"
          >
            <span><small>World content</small>NPCs</span>
            <span aria-hidden="true">⌄</span>
          </button>
          <div
            id="npc-tools-panel"
            class="inspector-accordion-panel npc-tools-panel"
            data-npc-tools-panel
            hidden
          >
            <div data-npc-placement-host></div>
          </div>
        </aside>
        <aside
          class="panel inspector-panel registry-inspector-panel"
          data-registry-inspector
          data-registry-inspector-host
          aria-label="Registry details"
          hidden
        ></aside>
      </main>
    </div>
  `;
}

function isPaintMaterial(value: string | undefined): value is PaintMaterial {
  return (
    value === ERASE_MATERIAL ||
    TERRAIN_DEFINITIONS.some((definition) => definition.tileId === value)
  );
}

function isDraftDirtyIfPresent(draft: EditableMapDraft | undefined) {
  return draft ? isDraftDirty(draft) : false;
}

function pluralize(count: number, singular: string) {
  return count === 1 ? singular : `${singular}s`;
}

function emptyNPCPlacementRenderState() {
  return {
    placements: [],
    definitions: [],
    dirtyPlacementIds: new Set<string>(),
    invalidPlacementIds: new Set<string>(),
    editable: false
  };
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : String(error);
}

function categoryLabel(category: RegistryCategory) {
  return category === "npcs"
    ? "NPC"
    : category === "items"
      ? "item"
      : "monster";
}

function registryCategoryDirty(
  draft: RegistryDraft,
  category: RegistryCategory
) {
  const ids =
    category === "npcs"
      ? draft.working.npcs.map((entry) => entry.npcId)
      : category === "items"
        ? draft.working.items.map((entry) => entry.itemId)
        : draft.working.monsters.map((entry) => entry.monsterId);
  return ids.some((id) =>
    isRegistrySelectionDirty(draft, { category, id } as never)
  );
}

function registryCategoryInvalid(
  draft: RegistryDraft,
  category: RegistryCategory
) {
  const ids =
    category === "npcs"
      ? draft.working.npcs.map((entry) => entry.npcId)
      : category === "items"
        ? draft.working.items.map((entry) => entry.itemId)
        : draft.working.monsters.map((entry) => entry.monsterId);
  return ids.some(
    (id) =>
      selectionValidationIssues(draft, { category, id } as never).length > 0
  );
}
