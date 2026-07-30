import {
  loadTerrainTextures,
  type TerrainTextures
} from "../assets/loadTerrainTextures";
import { MAP_CATALOG, type MapCatalogEntry } from "../maps/catalog";
import type { GameplayMap } from "../maps/types";
import { MapViewport } from "../renderer/MapViewport";

export class WorldBuilderApp {
  private viewport?: MapViewport;
  private texturePromise?: Promise<TerrainTextures>;
  private selectionRequest = 0;

  constructor(private readonly root: HTMLElement) {}

  async start() {
    this.root.innerHTML = applicationMarkup();
    const viewportHost = this.requireElement<HTMLElement>("[data-viewport]");
    this.viewport = await MapViewport.create(viewportHost, (zoom) =>
      this.updateZoom(zoom)
    );
    this.bindControls();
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
  }

  private async selectMap(entry: MapCatalogEntry) {
    const request = ++this.selectionRequest;
    this.markSelected(entry.zoneId);
    this.showState(
      "loading",
      `Loading ${entry.displayName}`,
      "Preparing the owned map snapshot and terrain textures."
    );

    try {
      const [map, textures] = await Promise.all([
        entry.load(),
        this.loadTextures()
      ]);
      if (request !== this.selectionRequest) {
        return;
      }

      this.viewport?.setMap(map, textures);
      this.updateMetadata(entry, map);
      this.setViewControlsDisabled(false);
      this.showState("ready");
    } catch (error) {
      if (request !== this.selectionRequest) {
        return;
      }

      this.viewport?.clear();
      this.clearMetadata();
      this.setViewControlsDisabled(true);
      const message = error instanceof Error ? error.message : String(error);
      this.showState(
        "error",
        `Could not load ${entry.displayName}`,
        `${message} Select another map to continue.`
      );
    }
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

  private updateMetadata(entry: MapCatalogEntry, map: GameplayMap) {
    this.setText("[data-meta-name]", entry.displayName);
    this.setText("[data-meta-zone]", map.zoneId);
    this.setText("[data-meta-size]", `${map.width} × ${map.height}`);
    this.setText("[data-meta-origin]", `(${map.originX}, ${map.originY})`);
    this.setText("[data-meta-tiles]", map.tiles.length.toLocaleString());
    this.requireElement<HTMLElement>("[data-meta-empty]").hidden = true;
    this.requireElement<HTMLElement>("[data-meta-details]").hidden = false;
  }

  private clearMetadata() {
    this.requireElement<HTMLElement>("[data-meta-empty]").hidden = false;
    this.requireElement<HTMLElement>("[data-meta-details]").hidden = true;
    this.updateZoom(undefined);
  }

  private updateZoom(zoom: number | undefined) {
    const value = zoom === undefined ? "—" : `${Math.round(zoom * 100)}%`;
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
        <span class="map-option-arrow" aria-hidden="true">→</span>
      </button>
    `
  ).join("");

  return `
    <div class="desktop-notice">
      <p class="eyebrow">Desktop workspace</p>
      <h1>Give the World Builder a little more room.</h1>
      <p>This first editor slice requires a viewport of at least 1024 × 640.</p>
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
          Read-only map browser
        </div>
      </header>

      <main class="workspace">
        <aside class="panel map-panel" aria-labelledby="maps-title">
          <div class="panel-heading">
            <p class="eyebrow">World catalog</p>
            <h2 id="maps-title">Current maps</h2>
            <p>Select an owned snapshot to inspect its authored terrain.</p>
          </div>
          <div class="map-list">${mapButtons}</div>
          <div class="panel-footnote">
            <span>3 maps</span>
            <span>Local snapshots</span>
          </div>
        </aside>

        <section class="map-workspace" aria-label="Map workspace">
          <div class="map-toolbar">
            <div>
              <p class="toolbar-title">Map viewport</p>
              <p class="toolbar-hint">Wheel to zoom · Middle-drag or Space + drag to pan</p>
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
              >Fit map</button>
            </div>
          </div>

          <div class="viewport-frame" data-viewport>
            <div class="viewport-overlay empty-state" data-overlay="empty">
              <div class="empty-glyph" aria-hidden="true">
                <span></span><span></span><span></span><span></span>
              </div>
              <p class="eyebrow">No map selected</p>
              <h2>Choose a map to enter the world.</h2>
              <p>The first map will be fitted to this workspace automatically.</p>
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
            <p class="eyebrow">Selection</p>
            <h2 id="inspector-title">Map details</h2>
          </div>
          <div class="inspector-empty" data-meta-empty>
            <div class="inspector-line"></div>
            <div class="inspector-line short"></div>
            <p>Map metadata appears here after selection.</p>
          </div>
          <div class="inspector-details" data-meta-details hidden>
            <div class="map-identity">
              <span>Selected map</span>
              <strong data-meta-name></strong>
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
            <div class="read-only-note">
              <span aria-hidden="true">◇</span>
              <p><strong>Viewing only.</strong> Editing tools arrive in a later World Builder slice.</p>
            </div>
          </div>
        </aside>
      </main>
    </div>
  `;
}
