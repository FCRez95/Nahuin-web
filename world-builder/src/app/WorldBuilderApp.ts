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
import type { RegistryCategory } from "../registry/types";

type WorldBuilderDependencies = {
  mapSource: MapSource;
  registrySource: RegistrySource;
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
  private registryDraft?: RegistryDraft;
  private workspaceMode: "map" | "registry" = "map";
  private texturePromise?: Promise<TerrainTextures>;
  private currentTextures?: TerrainTextures;
  private selectedEntry?: MapCatalogEntry;
  private selectedDraft?: EditableMapDraft;
  private selectedTool: EditTool = "brush";
  private selectedMaterial?: PaintMaterial;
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
    const viewportHost = this.requireElement<HTMLElement>("[data-viewport]");
    this.viewport = await MapViewport.create(viewportHost, {
      onZoomChange: (zoom) => this.updateZoom(zoom),
      onEditRequest: (request) => this.applyEditRequest(request),
      onEditMessage: (message) => this.showEditMessage(message)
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
      this.updateDraftInterface();
      this.syncExpansionInputs();
      this.setEditingControlsDisabled(false);
      this.showState("ready");
      this.showEditMessage(
        this.dependencies.authoring
          ? "Choose a terrain or Erase to begin painting."
          : "Read-only preview. Use the navigation controls to browse this map."
      );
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
      if (!this.registryDraft) {
        const registry = await this.dependencies.registrySource.loadRegistry();
        if (request !== this.selectionRequest) {
          return;
        }
        this.registryDraft = createRegistryDraft(registry);
        this.registryView?.setDraft(this.registryDraft);
      }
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

  private applyEditRequest(request: ViewportEditRequest) {
    if (
      !this.dependencies.authoring ||
      this.saveInProgress ||
      this.exportInProgress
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
      this.exportInProgress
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
      !this.selectedDraft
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
    if (
      dirtyMaps.length === 0 &&
      !dirtyRegistry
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

    this.saveInProgress = true;
    this.viewport?.setEditingMode(this.selectedTool, this.selectedMaterial);
    this.setOperationLock(true);
    this.showSaveProgress(dirtyMaps.length, dirtyRegistry);

    try {
      const saved = await repository.saveAllChanges({
        maps: dirtyMaps,
        ...(dirtyRegistry
          ? { registry: serializeRegistryDraft(this.registryDraft!) }
          : {})
      });
      this.draftSession.assertSavedMapsMatchDrafts(saved.maps);
      if (dirtyRegistry) {
        if (!saved.registry) {
          throw new Error("Content save response omitted the saved registry.");
        }
        assertSavedRegistryMatchesDraft(this.registryDraft!, saved.registry);
      }
      this.draftSession.commitSavedMaps(saved.maps);
      if (dirtyRegistry) {
        commitSavedRegistry(this.registryDraft!, saved.registry);
      }
      if (saved.maps.length > 0) {
        this.savedSourceChangedSinceExport = true;
      }
      this.updateDraftInterface();
      this.updateDirtyMarkers();
      this.registryView?.refresh();
      this.showSaveSuccess(saved.maps.length, dirtyRegistry);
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
      const dirty = isDraftDirtyIfPresent(this.draftSession.get(zoneId));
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
    const dirty = dirtyMaps || dirtyRegistry;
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
    } else if (this.latestExport && !dirtyRegistry) {
      this.showExportSuccess(this.latestExport);
    } else {
      status.dataset.state = dirtyRegistry ? "stale" : "idle";
      status.removeAttribute("aria-busy");
      this.setText(
        "[data-export-summary]",
        dirtyRegistry
          ? "Map-only v1 remains exportable. Unsaved registry changes are not included."
          : this.dependencies.authoring
            ? "Exports all three saved repository maps. Registry content is not included in v1."
            : "Exports all three embedded maps. Registry content is not included in v1."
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
      control.disabled = disabled || !this.dependencies.authoring;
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
    this.registryView?.setLocked(locked);
    this.setEditingControlsDisabled(locked || !this.selectedDraft);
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
    const dirty = dirtyMaps || dirtyRegistry;
    const invalidRegistry =
      dirtyRegistry && (this.registryDraft?.issues.length ?? 0) > 0;
    const busy =
      this.saveInProgress ||
      this.exportInProgress ||
      this.selectionInProgress;
    exportButton.disabled = busy || dirtyMaps;
    exportButton.textContent = this.exportInProgress
      ? "Exporting…"
      : "Export world bundle";
    saveButton.disabled =
      !this.dependencies.authoring || busy || !dirty || invalidRegistry;
    saveButton.title = invalidRegistry
      ? "Fix registry validation issues before saving."
      : "";
    saveButton.textContent = this.saveInProgress
      ? "Saving…"
      : this.dependencies.authoring
        ? "Save all changes"
        : "Save unavailable";
  }

  private showSaveProgress(mapCount: number, registryIncluded: boolean) {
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
          registryIncluded ? "the content registry" : ""
        ]
          .filter(Boolean)
          .join(" and ")
      } to the repository…`
    );
  }

  private showSaveSuccess(mapCount: number, registryIncluded: boolean) {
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
          registryIncluded ? "the content registry" : ""
        ]
          .filter(Boolean)
          .join(" and ")
      }. Reset now restores this repository version.`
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
      }. Registry content is not included in World Bundle v1.`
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
      !isRegistryDraftDirty(this.registryDraft)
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
                  ? "Exports saved maps only. Registry content is not included in v1."
                  : "Exports embedded maps only. Registry content is not included in v1."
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

        <aside class="panel inspector-panel" data-map-inspector aria-labelledby="inspector-title">
          <div class="panel-heading">
            <p class="eyebrow">${authoring ? "Authoring" : "Preview"}</p>
            <h2 id="inspector-title">${authoring ? "Map tools" : "Map details"}</h2>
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
