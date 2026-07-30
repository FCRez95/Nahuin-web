import {
  loadTerrainTextures,
  type TerrainTextures
} from "../assets/loadTerrainTextures";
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
  ERASE_MATERIAL,
  TERRAIN_DEFINITIONS,
  type EditTool,
  type PaintMaterial
} from "../maps/terrain";
import {
  MapViewport,
  type ViewportEditRequest
} from "../renderer/MapViewport";

export class WorldBuilderApp {
  private readonly draftSession = new MapDraftSession();
  private viewport?: MapViewport;
  private texturePromise?: Promise<TerrainTextures>;
  private currentTextures?: TerrainTextures;
  private selectedEntry?: MapCatalogEntry;
  private selectedDraft?: EditableMapDraft;
  private selectedTool: EditTool = "brush";
  private selectedMaterial?: PaintMaterial;
  private selectionRequest = 0;

  constructor(private readonly root: HTMLElement) {}

  async start() {
    this.root.innerHTML = applicationMarkup();
    const viewportHost = this.requireElement<HTMLElement>("[data-viewport]");
    this.viewport = await MapViewport.create(viewportHost, {
      onZoomChange: (zoom) => this.updateZoom(zoom),
      onEditRequest: (request) => this.applyEditRequest(request),
      onEditMessage: (message) => this.showEditMessage(message)
    });
    this.bindControls();
    this.setEditingControlsDisabled(true);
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
  }

  private async selectMap(entry: MapCatalogEntry) {
    const request = ++this.selectionRequest;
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
        existingDraft ? Promise.resolve(undefined) : entry.load(),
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
      this.showEditMessage("Choose a terrain or Erase to begin painting.");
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
    }
  }

  private applyEditRequest(request: ViewportEditRequest) {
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
    const draft = this.selectedDraft;
    const entry = this.selectedEntry;
    const textures = this.currentTextures;
    if (!draft || !entry || !textures || !isDraftDirty(draft)) {
      return;
    }
    if (
      !window.confirm(
        `Reset ${entry.displayName} to its owned snapshot? This discards this map's session edits.`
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
    this.showEditMessage(`${entry.displayName} was reset to its owned snapshot.`);
  }

  private selectTool(tool: EditTool) {
    if (!this.selectedDraft || tool === this.selectedTool) {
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
    if (!this.selectedDraft) {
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

  private markSelected(zoneId: string) {
    for (const button of this.root.querySelectorAll<HTMLButtonElement>(
      "[data-map-id]"
    )) {
      const selected = button.dataset.mapId === zoneId;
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
    status.textContent = dirty
      ? "Unsaved session changes"
      : "Matches owned snapshot";
    status.classList.toggle("is-dirty", dirty);
    this.requireElement<HTMLButtonElement>("[data-reset-map]").disabled = !dirty;
    this.updateDirtyMarkers();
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
      control.disabled = disabled;
    }
    const reset = this.requireElement<HTMLButtonElement>("[data-reset-map]");
    reset.disabled =
      disabled || !this.selectedDraft || !isDraftDirty(this.selectedDraft);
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

  private readonly handleBeforeUnload = (event: BeforeUnloadEvent) => {
    if (!this.draftSession.hasDirtyDrafts()) {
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

function applicationMarkup() {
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

    <div class="world-builder">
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
          Session-only editor · Unsaved
        </div>
      </header>

      <main class="workspace">
        <aside class="panel map-panel" aria-labelledby="maps-title">
          <div class="panel-heading">
            <p class="eyebrow">World catalog</p>
            <h2 id="maps-title">Current maps</h2>
            <p>Select an owned snapshot to create or resume its session draft.</p>
          </div>
          <div class="map-list">${mapButtons}</div>
          <div class="panel-footnote">
            <span>3 maps</span>
            <span>Session drafts</span>
          </div>
        </aside>

        <section class="map-workspace" aria-label="Map workspace">
          <div class="map-toolbar">
            <div class="toolbar-copy">
              <p class="toolbar-title">Map editor</p>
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
              <h2>Choose a map to begin editing.</h2>
              <p>Each selected map receives an independent session draft.</p>
            </div>
            <div class="viewport-overlay loading-state" data-overlay="loading" hidden>
              <div class="loading-ring" aria-hidden="true"></div>
              <p class="eyebrow">Loading owned snapshot</p>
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

        <aside class="panel inspector-panel" aria-labelledby="inspector-title">
          <div class="panel-heading">
            <p class="eyebrow">Authoring</p>
            <h2 id="inspector-title">Map tools</h2>
          </div>
          <div class="inspector-empty" data-meta-empty>
            <div class="inspector-line"></div>
            <div class="inspector-line short"></div>
            <p>Paint materials and map controls appear here after selection.</p>
          </div>
          <div class="inspector-details" data-meta-details hidden>
            <div class="map-identity">
              <span>Selected map</span>
              <strong data-meta-name></strong>
              <small data-draft-status>Matches owned snapshot</small>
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
              <p><strong>Session only.</strong> Reloading discards every draft. Saving and export arrive later.</p>
            </div>
          </div>
        </aside>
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
