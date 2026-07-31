import type { ContentRegistryV1 } from "../registry/types";
import {
  derivedPopulationMaximum,
  isMonsterLairDirty,
  isMonsterLairZoneDirty,
  isPersistedMonsterLairSelection,
  monsterLairIssues,
  type MonsterLairDraft
} from "./monsterLairDraft";
import type {
  MapPosition,
  MonsterLair,
  MonsterLairMapAction,
  MonsterLairSelection,
  MonsterPopulation,
  MonsterRespawnLocation
} from "./types";

export type MonsterLairEditorCallbacks = {
  onSelect: (selection: MonsterLairSelection | undefined) => void;
  onArmAction: (action: MonsterLairMapAction | undefined) => void;
  onCreateLair: (lair: MonsterLair) => void;
  onRenameLair: (lairId: string, nextLairId: string) => void;
  onRenameLocation: (
    lairId: string,
    locationId: string,
    nextLocationId: string
  ) => void;
  onAddPopulation: (lairId: string, locationId: string) => void;
  onUpdatePopulation: (
    selection: MonsterLairSelection,
    change: Partial<
      Pick<
        MonsterPopulation,
        "populationId" | "monsterId" | "respawnDelayMs"
      >
    >
  ) => void;
  onRenameSpawnPoint: (
    selection: MonsterLairSelection,
    nextSpawnPointId: string
  ) => void;
  onRemove: (selection: MonsterLairSelection) => void;
  onReorder: (
    selection: MonsterLairSelection,
    direction: -1 | 1
  ) => void;
  onResetLair: (lairId: string) => void;
  onResetZone: () => void;
  onComposerChange: () => void;
  validateComposer: (lair: MonsterLair | undefined) => string[];
};

type NewLairComposer = {
  lairId: string;
  zoneId: string;
  position?: MapPosition;
  locations: MonsterRespawnLocation[];
};

export class MonsterLairEditorView {
  private draft?: MonsterLairDraft;
  private registry?: ContentRegistryV1;
  private zoneId?: string;
  private selected?: MonsterLairSelection;
  private armedAction?: MonsterLairMapAction;
  private locked = false;
  private loadMessage = "Select a map to load monster lairs.";
  private loadError = false;
  private readonly composers = new Map<string, NewLairComposer>();

  constructor(
    private readonly host: HTMLElement,
    private readonly authoring: boolean,
    private readonly callbacks: MonsterLairEditorCallbacks
  ) {
    this.render();
  }

  setState(input: {
    draft?: MonsterLairDraft;
    registry?: ContentRegistryV1;
    zoneId?: string;
    selected?: MonsterLairSelection;
    armedAction?: MonsterLairMapAction;
  }) {
    this.draft = input.draft;
    this.registry = input.registry;
    this.zoneId = input.zoneId;
    this.selected = input.selected;
    this.armedAction = input.armedAction;
    this.loadError = false;
    this.render();
  }

  showLoading(message = "Loading saved monster lairs…") {
    this.loadMessage = message;
    this.loadError = false;
    this.draft = undefined;
    this.render();
  }

  showError(message: string) {
    this.loadMessage = message;
    this.loadError = true;
    this.draft = undefined;
    this.render();
  }

  setLocked(locked: boolean) {
    if (this.locked === locked) return;
    this.locked = locked;
    this.render();
  }

  refresh() {
    this.render();
  }

  getRenderableComposer(zoneId = this.zoneId) {
    if (!zoneId) return undefined;
    const composer = this.composer(zoneId);
    if (!composer.position) return undefined;
    return composerAsLair(composer);
  }

  clearComposer(zoneId = this.zoneId) {
    if (!zoneId) return;
    this.composers.set(zoneId, {
      lairId: "",
      zoneId,
      locations: []
    });
  }

  applyComposerMapPoint(
    action: MonsterLairMapAction,
    position: MapPosition
  ) {
    if (action.target !== "composer" || !this.zoneId) return;
    const composer = this.composer(this.zoneId);
    applyComposerPoint(composer, action, position);
    this.callbacks.onComposerChange();
    this.render();
  }

  previewComposerMapPoint(
    action: MonsterLairMapAction,
    position: MapPosition
  ) {
    if (action.target !== "composer" || !this.zoneId) return undefined;
    const composer = structuredClone(this.composer(this.zoneId));
    applyComposerPoint(composer, action, position);
    return composer.position ? composerAsLair(composer) : undefined;
  }

  private render() {
    if (!this.draft || !this.registry || !this.zoneId) {
      this.host.innerHTML = `
        <div class="npc-placement-empty${this.loadError ? " is-error" : ""}">
          <span aria-hidden="true">${this.loadError ? "!" : "◇"}</span>
          <p>${escapeHtml(this.loadMessage)}</p>
        </div>
      `;
      return;
    }
    const lairs = this.draft.working.lairs.filter(
      ({ zoneId }) => zoneId === this.zoneId
    );
    const selectedLair = this.selected
      ? lairs.find(({ lairId }) => lairId === this.selected!.lairId)
      : undefined;
    this.host.innerHTML = `
      <div class="monster-lair-toolbar">
        <div>
          <p class="eyebrow">${this.authoring ? "Spawn authoring" : "Placed content"}</p>
          <h3>Monster Lairs</h3>
        </div>
        <span>${lairs.length} on map</span>
      </div>
      <p class="section-help monster-lair-help">
        ${
          this.authoring
            ? this.armedAction
              ? `${actionLabel(this.armedAction)} is active. Click a map cell or press Escape to cancel.`
              : "Create a lair or select its anchors and spawn points on the map."
            : "Browse the monster lairs embedded by this build."
        }
      </p>
      <section class="monster-lair-editor">
        <div class="section-heading">
          <h3>Lair creation / edit tool</h3>
          <button type="button" class="compact-action" data-new-lair ${
            !this.authoring ? "disabled" : ""
          }>New lair</button>
        </div>
        ${
          selectedLair
            ? this.renderExistingLair(selectedLair)
            : this.authoring
              ? this.renderComposer(this.composer(this.zoneId))
              : `<p class="npc-placement-no-selection">Select a lair from the list or map to inspect it.</p>`
        }
      </section>
      <section class="monster-lair-list">
        <div class="section-heading">
          <h3>Lairs list</h3>
          <span>${lairs.length}</span>
        </div>
        ${
          lairs.length === 0
            ? `<p class="npc-placement-no-selection">No monster lairs are saved on this map.</p>`
            : lairs.map((lair) => this.renderLairCard(lair)).join("")
        }
      </section>
      <button
        class="reset-button monster-lair-reset-zone"
        type="button"
        data-reset-lair-zone
        ${
          !this.authoring ||
          !isMonsterLairZoneDirty(this.draft, this.zoneId)
            ? "disabled"
            : ""
        }
      >Reset Monster Lairs on this map</button>
      <div class="session-note">
        <span aria-hidden="true">◇</span>
        <p>${
          this.authoring
            ? "<strong>Repository backed.</strong> Lairs save with authoring content but are not included in World Bundle v1."
            : "<strong>Read-only preview.</strong> Run pnpm dev to author monster lairs."
        }</p>
      </div>
    `;
    this.bindEvents(selectedLair);
    this.updateDisabledState();
  }

  private renderComposer(composer: NewLairComposer) {
    const candidate = composer.position
      ? composerAsLair(composer)
      : undefined;
    const issues = this.callbacks.validateComposer(candidate);
    return `
      <div class="monster-lair-composer">
        <label class="registry-field">
          <span>Lair ID</span>
          <input type="text" value="${escapeAttribute(composer.lairId)}" data-composer-lair-id>
        </label>
        <div class="monster-lair-position-row">
          <span>Anchor</span>
          <strong>${formatPosition(composer.position)}</strong>
          <button type="button" data-composer-pick-lair>Pick on map</button>
        </div>
        <button type="button" class="compact-action" data-composer-add-location>
          Add respawn location on map
        </button>
        <div class="monster-lair-hierarchy">
          ${composer.locations
            .map((location, locationIndex) =>
              this.renderComposerLocation(composer, location, locationIndex)
            )
            .join("")}
        </div>
        ${
          issues.length > 0
            ? `<ul class="registry-issue-list">${issues
                .map((message) => `<li>${escapeHtml(message)}</li>`)
                .join("")}</ul>`
            : ""
        }
        <button type="button" class="primary-lair-action" data-create-lair ${
          !candidate || issues.length > 0 ? "disabled" : ""
        }>Create lair draft</button>
      </div>
    `;
  }

  private renderComposerLocation(
    composer: NewLairComposer,
    location: MonsterRespawnLocation,
    locationIndex: number
  ) {
    return `
      <article class="monster-location-card">
        <div class="monster-entry-heading">
          <strong>Respawn location ${locationIndex + 1}</strong>
          <button type="button" data-composer-remove-location="${locationIndex}">Remove</button>
        </div>
        <label class="registry-field">
          <span>Location ID</span>
          <input type="text" value="${escapeAttribute(location.locationId)}" data-composer-location-id="${locationIndex}">
        </label>
        <div class="monster-lair-position-row">
          <span>Anchor</span><strong>${formatPosition(location.position)}</strong>
          <button type="button" data-composer-pick-location="${locationIndex}">Move</button>
        </div>
        <button type="button" data-composer-add-population="${locationIndex}">Add population</button>
        ${location.populations
          .map((population, populationIndex) =>
            this.renderComposerPopulation(
              composer,
              location,
              locationIndex,
              population,
              populationIndex
            )
          )
          .join("")}
      </article>
    `;
  }

  private renderComposerPopulation(
    _composer: NewLairComposer,
    location: MonsterRespawnLocation,
    locationIndex: number,
    population: MonsterPopulation,
    populationIndex: number
  ) {
    return `
      <div class="monster-population-card">
        <div class="monster-entry-heading">
          <strong>Population ${populationIndex + 1}</strong>
          <button type="button" data-composer-remove-population="${locationIndex}:${populationIndex}">Remove</button>
        </div>
        <label class="registry-field">
          <span>Population ID</span>
          <input type="text" value="${escapeAttribute(population.populationId)}" data-composer-population-id="${locationIndex}:${populationIndex}">
        </label>
        ${monsterSelect(
          this.registry!,
          population.monsterId,
          `data-composer-monster="${locationIndex}:${populationIndex}"`
        )}
        <label class="registry-field">
          <span>Respawn delay · ms</span>
          <input type="number" min="1" step="1" value="${population.respawnDelayMs}" data-composer-delay="${locationIndex}:${populationIndex}">
        </label>
        <div class="monster-entry-heading">
          <span>${population.spawnPoints.length} spawn points</span>
          <button type="button" data-composer-add-spawn="${locationIndex}:${populationIndex}">Add on map</button>
        </div>
        ${population.spawnPoints
          .map(
            (spawn, spawnIndex) => `
              <div class="monster-spawn-row">
                <input type="text" value="${escapeAttribute(spawn.spawnPointId)}" aria-label="Spawn point ID" data-composer-spawn-id="${locationIndex}:${populationIndex}:${spawnIndex}">
                <span>${formatPosition(spawn.position)}</span>
                <button type="button" data-composer-move-spawn="${locationIndex}:${populationIndex}:${spawnIndex}">Move</button>
                <button type="button" data-composer-remove-spawn="${locationIndex}:${populationIndex}:${spawnIndex}">×</button>
              </div>
            `
          )
          .join("")}
      </div>
    `;
  }

  private renderExistingLair(lair: MonsterLair) {
    const issues = monsterLairIssues(this.draft!, lair.lairId);
    const persisted = this.draft!.persistedLairIds.has(lair.lairId);
    return `
      <div class="monster-lair-existing">
        <label class="registry-field">
          <span>Lair ID</span>
          <input type="text" value="${escapeAttribute(lair.lairId)}" data-existing-lair-id ${persisted || !this.authoring ? "disabled" : ""}>
        </label>
        <div class="monster-lair-position-row">
          <span>Anchor</span><strong>${formatPosition(lair.position)}</strong>
          <button type="button" data-move-lair-anchor ${
            !this.authoring ? "disabled" : ""
          }>Move on map</button>
        </div>
        <button type="button" data-add-location ${
          !this.authoring ? "disabled" : ""
        }>Add respawn location on map</button>
        <div class="monster-lair-hierarchy">
          ${lair.locations
            .map((location, index) =>
              this.renderExistingLocation(lair, location, index)
            )
            .join("")}
        </div>
        ${
          issues.length > 0
            ? `<ul class="registry-issue-list">${issues
                .map(({ message }) => `<li>${escapeHtml(message)}</li>`)
                .join("")}</ul>`
            : ""
        }
        <div class="monster-lair-actions">
          <button type="button" class="reset-button" data-reset-lair ${
            !isMonsterLairDirty(this.draft!, lair.lairId)
              ? "disabled"
              : ""
          }>Reset selected lair</button>
          <button type="button" class="npc-remove-placement" data-remove-entry>Delete lair</button>
        </div>
      </div>
    `;
  }

  private renderExistingLocation(
    lair: MonsterLair,
    location: MonsterRespawnLocation,
    locationIndex: number
  ) {
    const selection: MonsterLairSelection = {
      lairId: lair.lairId,
      locationId: location.locationId
    };
    const persisted = isPersistedMonsterLairSelection(
      this.draft!,
      selection
    );
    return `
      <article class="monster-location-card${
        selectionsEqual(this.selected, selection) ? " is-selected" : ""
      }">
        <div class="monster-entry-heading">
          <button type="button" class="entry-select" data-select-entry="${escapeAttribute(selectionKey(selection))}">
            Respawn location ${locationIndex + 1}
          </button>
          ${reorderButtons(selection, locationIndex, lair.locations.length)}
          <button type="button" data-remove="${escapeAttribute(selectionKey(selection))}">Remove</button>
        </div>
        <label class="registry-field">
          <span>Location ID</span>
          <input type="text" value="${escapeAttribute(location.locationId)}" data-location-id="${escapeAttribute(selectionKey(selection))}" ${persisted || !this.authoring ? "disabled" : ""}>
        </label>
        <div class="monster-lair-position-row">
          <span>Anchor</span><strong>${formatPosition(location.position)}</strong>
          <button type="button" data-move-location="${escapeAttribute(selectionKey(selection))}">Move</button>
        </div>
        <button type="button" data-add-population="${escapeAttribute(selectionKey(selection))}">Add population</button>
        ${location.populations
          .map((population, index) =>
            this.renderExistingPopulation(
              selection,
              population,
              index,
              location.populations.length
            )
          )
          .join("")}
      </article>
    `;
  }

  private renderExistingPopulation(
    locationSelection: MonsterLairSelection,
    population: MonsterPopulation,
    populationIndex: number,
    populationCount: number
  ) {
    const selection: MonsterLairSelection = {
      ...locationSelection,
      populationId: population.populationId
    };
    const persisted = isPersistedMonsterLairSelection(
      this.draft!,
      selection
    );
    return `
      <div class="monster-population-card${
        selectionsEqual(this.selected, selection) ? " is-selected" : ""
      }">
        <div class="monster-entry-heading">
          <button type="button" class="entry-select" data-select-entry="${escapeAttribute(selectionKey(selection))}">Population ${populationIndex + 1}</button>
          ${reorderButtons(selection, populationIndex, populationCount)}
          <button type="button" data-remove="${escapeAttribute(selectionKey(selection))}">Remove</button>
        </div>
        <label class="registry-field">
          <span>Population ID</span>
          <input type="text" value="${escapeAttribute(population.populationId)}" data-population-id="${escapeAttribute(selectionKey(selection))}" ${persisted || !this.authoring ? "disabled" : ""}>
        </label>
        ${monsterSelect(
          this.registry!,
          population.monsterId,
          `data-population-monster="${escapeAttribute(selectionKey(selection))}"`
        )}
        <label class="registry-field">
          <span>Respawn delay · ms</span>
          <input type="number" min="1" step="1" value="${population.respawnDelayMs}" data-population-delay="${escapeAttribute(selectionKey(selection))}">
        </label>
        <div class="monster-entry-heading">
          <span>Maximum ${derivedPopulationMaximum(population)}</span>
          <button type="button" data-add-spawn="${escapeAttribute(selectionKey(selection))}">Add spawn point</button>
        </div>
        ${population.spawnPoints
          .map((spawn, spawnIndex) => {
            const spawnSelection: MonsterLairSelection = {
              ...selection,
              spawnPointId: spawn.spawnPointId
            };
            const spawnPersisted = isPersistedMonsterLairSelection(
              this.draft!,
              spawnSelection
            );
            return `
              <div class="monster-spawn-row${
                selectionsEqual(this.selected, spawnSelection)
                  ? " is-selected"
                  : ""
              }">
                <button type="button" class="entry-select" data-select-entry="${escapeAttribute(selectionKey(spawnSelection))}">●</button>
                <input type="text" value="${escapeAttribute(spawn.spawnPointId)}" aria-label="Spawn point ID" data-spawn-id="${escapeAttribute(selectionKey(spawnSelection))}" ${spawnPersisted || !this.authoring ? "disabled" : ""}>
                <span>${formatPosition(spawn.position)}</span>
                ${reorderButtons(spawnSelection, spawnIndex, population.spawnPoints.length)}
                <button type="button" data-move-spawn="${escapeAttribute(selectionKey(spawnSelection))}">Move</button>
                <button type="button" data-remove="${escapeAttribute(selectionKey(spawnSelection))}">×</button>
              </div>
            `;
          })
          .join("")}
      </div>
    `;
  }

  private renderLairCard(lair: MonsterLair) {
    const populations = lair.locations.flatMap(
      ({ populations }) => populations
    );
    const spawnCount = populations.reduce(
      (total, population) => total + population.spawnPoints.length,
      0
    );
    const issues = monsterLairIssues(this.draft!, lair.lairId);
    return `
      <button type="button" class="monster-lair-list-card${
        this.selected?.lairId === lair.lairId ? " is-selected" : ""
      }${issues.length > 0 ? " is-invalid" : ""}" data-select-lair="${escapeAttribute(lair.lairId)}">
        <span>
          <strong>${escapeHtml(lair.lairId)}</strong>
          <small>${formatPosition(lair.position)}</small>
        </span>
        <span>
          ${lair.locations.length} locations · ${populations.length} populations · ${spawnCount} spawns
          ${
            isMonsterLairDirty(this.draft!, lair.lairId)
              ? "<em>Unsaved</em>"
              : issues.length > 0
                ? `<em>${issues.length} issues</em>`
                : "<em>Saved</em>"
          }
        </span>
      </button>
    `;
  }

  private bindEvents(selectedLair?: MonsterLair) {
    this.host.querySelector<HTMLButtonElement>("[data-new-lair]")
      ?.addEventListener("click", () => this.callbacks.onSelect(undefined));
    this.host.querySelector<HTMLButtonElement>("[data-reset-lair-zone]")
      ?.addEventListener("click", () => this.callbacks.onResetZone());
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-select-lair]"
    )) {
      button.addEventListener("click", () =>
        this.callbacks.onSelect({ lairId: button.dataset.selectLair! })
      );
    }
    if (selectedLair) {
      this.bindExistingEvents(selectedLair);
    } else if (this.authoring && this.zoneId) {
      this.bindComposerEvents(this.composer(this.zoneId));
    }
  }

  private bindComposerEvents(composer: NewLairComposer) {
    const lairIdInput = this.host.querySelector<HTMLInputElement>(
      "[data-composer-lair-id]"
    );
    lairIdInput?.addEventListener("input", () => {
      composer.lairId = lairIdInput.value;
    });
    lairIdInput?.addEventListener("change", () => {
        composer.lairId = lairIdInput.value;
        this.callbacks.onComposerChange();
        this.render();
    });
    this.host.querySelector<HTMLButtonElement>("[data-composer-pick-lair]")
      ?.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "set-lair-anchor",
          target: "composer"
        })
      );
    this.host.querySelector<HTMLButtonElement>("[data-composer-add-location]")
      ?.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "add-location",
          target: "composer"
        })
      );
    this.host.querySelector<HTMLButtonElement>("[data-create-lair]")
      ?.addEventListener("click", () => {
        const lair = this.getRenderableComposer();
        if (lair) this.callbacks.onCreateLair(lair);
      });
    for (const input of this.host.querySelectorAll<HTMLInputElement>(
      "[data-composer-location-id]"
    )) {
      const updateLocationId = () => {
        const index = Number(input.dataset.composerLocationId);
        const location = composer.locations[index];
        if (location) location.locationId = input.value;
      };
      input.addEventListener("input", updateLocationId);
      input.addEventListener("change", () => {
        updateLocationId();
        this.callbacks.onComposerChange();
        this.render();
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-pick-location]"
    )) {
      button.addEventListener("click", () => {
        const location =
          composer.locations[Number(button.dataset.composerPickLocation)];
        if (!location) return;
        this.callbacks.onArmAction({
          kind: "set-location-anchor",
          target: "composer",
          selection: {
            lairId: composer.lairId || "new_lair",
            locationId: location.locationId
          }
        });
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-remove-location]"
    )) {
      button.addEventListener("click", () => {
        composer.locations.splice(
          Number(button.dataset.composerRemoveLocation),
          1
        );
        this.callbacks.onComposerChange();
        this.render();
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-add-population]"
    )) {
      button.addEventListener("click", () => {
        const location =
          composer.locations[Number(button.dataset.composerAddPopulation)];
        if (!location) return;
        location.populations.push({
          populationId: suggestId(
            location.populations.map(({ populationId }) => populationId),
            "population"
          ),
          monsterId: "",
          respawnDelayMs: 10_000,
          spawnPoints: []
        });
        this.callbacks.onComposerChange();
        this.render();
      });
    }
    this.bindComposerPopulationEvents(composer);
  }

  private bindComposerPopulationEvents(composer: NewLairComposer) {
    for (const input of this.host.querySelectorAll<
      HTMLInputElement | HTMLSelectElement
    >(
      "[data-composer-population-id],[data-composer-monster],[data-composer-delay]"
    )) {
      const updatePopulation = () => {
        const key =
          input.dataset.composerPopulationId ??
          input.dataset.composerMonster ??
          input.dataset.composerDelay;
        const [locationIndex, populationIndex] = key!.split(":").map(Number);
        const population =
          composer.locations[locationIndex!]?.populations[populationIndex!];
        if (!population) return;
        if (input.dataset.composerPopulationId !== undefined) {
          population.populationId = input.value;
        } else if (input.dataset.composerMonster !== undefined) {
          population.monsterId = input.value;
        } else {
          population.respawnDelayMs = Number(input.value);
        }
      };
      if (input instanceof HTMLInputElement) {
        input.addEventListener("input", updatePopulation);
      }
      input.addEventListener("change", () => {
        updatePopulation();
        this.callbacks.onComposerChange();
        this.render();
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-remove-population]"
    )) {
      button.addEventListener("click", () => {
        const [locationIndex, populationIndex] =
          button.dataset.composerRemovePopulation!.split(":").map(Number);
        composer.locations[locationIndex!]?.populations.splice(
          populationIndex!,
          1
        );
        this.callbacks.onComposerChange();
        this.render();
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-add-spawn]"
    )) {
      button.addEventListener("click", () => {
        const selection = composerSelection(
          composer,
          button.dataset.composerAddSpawn!
        );
        if (selection) {
          this.callbacks.onArmAction({
            kind: "add-spawn",
            target: "composer",
            selection
          });
        }
      });
    }
    for (const input of this.host.querySelectorAll<HTMLInputElement>(
      "[data-composer-spawn-id]"
    )) {
      const updateSpawnId = () => {
        const spawn = composerSpawn(
          composer,
          input.dataset.composerSpawnId!
        );
        if (spawn) spawn.spawnPointId = input.value;
      };
      input.addEventListener("input", updateSpawnId);
      input.addEventListener("change", () => {
        updateSpawnId();
        this.callbacks.onComposerChange();
        this.render();
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-move-spawn]"
    )) {
      button.addEventListener("click", () => {
        const selection = composerSpawnSelection(
          composer,
          button.dataset.composerMoveSpawn!
        );
        if (selection) {
          this.callbacks.onArmAction({
            kind: "set-spawn-position",
            target: "composer",
            selection
          });
        }
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-composer-remove-spawn]"
    )) {
      button.addEventListener("click", () => {
        const indexes = button.dataset.composerRemoveSpawn!
          .split(":")
          .map(Number);
        composer.locations[indexes[0]!]!
          .populations[indexes[1]!]!
          .spawnPoints.splice(indexes[2]!, 1);
        this.callbacks.onComposerChange();
        this.render();
      });
    }
  }

  private bindExistingEvents(lair: MonsterLair) {
    this.host.querySelector<HTMLInputElement>("[data-existing-lair-id]")
      ?.addEventListener("change", (event) =>
        this.callbacks.onRenameLair(
          lair.lairId,
          (event.currentTarget as HTMLInputElement).value
        )
      );
    this.host.querySelector<HTMLButtonElement>("[data-move-lair-anchor]")
      ?.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "set-lair-anchor",
          target: "draft",
          selection: { lairId: lair.lairId }
        })
      );
    this.host.querySelector<HTMLButtonElement>("[data-add-location]")
      ?.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "add-location",
          target: "draft",
          selection: { lairId: lair.lairId }
        })
      );
    this.host.querySelector<HTMLButtonElement>("[data-reset-lair]")
      ?.addEventListener("click", () =>
        this.callbacks.onResetLair(lair.lairId)
      );
    this.host.querySelector<HTMLButtonElement>("[data-remove-entry]")
      ?.addEventListener("click", () =>
        this.callbacks.onRemove({ lairId: lair.lairId })
      );
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-select-entry]"
    )) {
      button.addEventListener("click", () =>
        this.callbacks.onSelect(parseSelection(button.dataset.selectEntry!))
      );
    }
    for (const input of this.host.querySelectorAll<HTMLInputElement>(
      "[data-location-id]"
    )) {
      input.addEventListener("change", () => {
        const selection = parseSelection(input.dataset.locationId!);
        this.callbacks.onRenameLocation(
          selection.lairId,
          selection.locationId!,
          input.value
        );
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-move-location]"
    )) {
      button.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "set-location-anchor",
          target: "draft",
          selection: parseSelection(button.dataset.moveLocation!)
        })
      );
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-add-population]"
    )) {
      button.addEventListener("click", () => {
        const selection = parseSelection(button.dataset.addPopulation!);
        this.callbacks.onAddPopulation(
          selection.lairId,
          selection.locationId!
        );
      });
    }
    for (const input of this.host.querySelectorAll<
      HTMLInputElement | HTMLSelectElement
    >("[data-population-id],[data-population-monster],[data-population-delay]")) {
      input.addEventListener("change", () => {
        const key =
          input.dataset.populationId ??
          input.dataset.populationMonster ??
          input.dataset.populationDelay;
        const selection = parseSelection(key!);
        this.callbacks.onUpdatePopulation(
          selection,
          input.dataset.populationId !== undefined
            ? { populationId: input.value }
            : input.dataset.populationMonster !== undefined
              ? { monsterId: input.value }
              : { respawnDelayMs: Number(input.value) }
        );
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-add-spawn]"
    )) {
      button.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "add-spawn",
          target: "draft",
          selection: parseSelection(button.dataset.addSpawn!)
        })
      );
    }
    for (const input of this.host.querySelectorAll<HTMLInputElement>(
      "[data-spawn-id]"
    )) {
      input.addEventListener("change", () =>
        this.callbacks.onRenameSpawnPoint(
          parseSelection(input.dataset.spawnId!),
          input.value
        )
      );
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-move-spawn]"
    )) {
      button.addEventListener("click", () =>
        this.callbacks.onArmAction({
          kind: "set-spawn-position",
          target: "draft",
          selection: parseSelection(button.dataset.moveSpawn!)
        })
      );
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-remove]"
    )) {
      button.addEventListener("click", () =>
        this.callbacks.onRemove(parseSelection(button.dataset.remove!))
      );
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-reorder]"
    )) {
      button.addEventListener("click", () => {
        const [key, rawDirection] = button.dataset.reorder!.split("|");
        this.callbacks.onReorder(
          parseSelection(key!),
          Number(rawDirection) as -1 | 1
        );
      });
    }
  }

  private updateDisabledState() {
    for (const control of this.host.querySelectorAll<
      HTMLButtonElement | HTMLInputElement | HTMLSelectElement
    >("button,input,select")) {
      if (
        this.locked ||
        (!this.authoring &&
          !control.matches("[data-select-lair],[data-select-entry]"))
      ) {
        control.disabled = true;
      }
    }
  }

  private composer(zoneId: string) {
    let composer = this.composers.get(zoneId);
    if (!composer) {
      composer = { lairId: "", zoneId, locations: [] };
      this.composers.set(zoneId, composer);
    }
    return composer;
  }
}

function composerAsLair(composer: NewLairComposer): MonsterLair {
  return {
    lairId: composer.lairId,
    zoneId: composer.zoneId,
    position: { ...composer.position! },
    locations: structuredClone(composer.locations)
  };
}

function findComposerPopulation(
  composer: NewLairComposer,
  selection: MonsterLairSelection
) {
  return composer.locations
    .find(({ locationId }) => locationId === selection.locationId)
    ?.populations.find(
      ({ populationId }) => populationId === selection.populationId
    );
}

function applyComposerPoint(
  composer: NewLairComposer,
  action: MonsterLairMapAction,
  position: MapPosition
) {
  if (action.kind === "set-lair-anchor") {
    composer.position = { ...position };
  } else if (action.kind === "add-location") {
    composer.locations.push({
      locationId: suggestId(
        composer.locations.map(({ locationId }) => locationId),
        "location"
      ),
      position: { ...position },
      populations: []
    });
  } else if (
    action.kind === "set-location-anchor" &&
    action.selection.locationId
  ) {
    const location = composer.locations.find(
      ({ locationId }) =>
        locationId === action.selection.locationId
    );
    if (location) location.position = { ...position };
  } else if (
    (action.kind === "add-spawn" ||
      action.kind === "set-spawn-position") &&
    action.selection.locationId &&
    action.selection.populationId
  ) {
    const population = findComposerPopulation(
      composer,
      action.selection
    );
    if (!population) return;
    if (
      action.kind === "set-spawn-position" &&
      action.selection.spawnPointId
    ) {
      const spawn = population.spawnPoints.find(
        ({ spawnPointId }) =>
          spawnPointId === action.selection.spawnPointId
      );
      if (spawn) spawn.position = { ...position };
    } else {
      population.spawnPoints.push({
        spawnPointId: suggestId(
          population.spawnPoints.map(
            ({ spawnPointId }) => spawnPointId
          ),
          "spawn"
        ),
        position: { ...position }
      });
    }
  }
}

function composerSelection(
  composer: NewLairComposer,
  key: string
) {
  const [locationIndex, populationIndex] = key.split(":").map(Number);
  const location = composer.locations[locationIndex!];
  const population = location?.populations[populationIndex!];
  if (!location || !population) return undefined;
  return {
    lairId: composer.lairId || "new_lair",
    locationId: location.locationId,
    populationId: population.populationId
  };
}

function composerSpawnSelection(
  composer: NewLairComposer,
  key: string
) {
  const [locationIndex, populationIndex, spawnIndex] =
    key.split(":").map(Number);
  const selection = composerSelection(
    composer,
    `${locationIndex}:${populationIndex}`
  );
  const spawn = composer.locations[locationIndex!]
    ?.populations[populationIndex!]
    ?.spawnPoints[spawnIndex!];
  return selection && spawn
    ? { ...selection, spawnPointId: spawn.spawnPointId }
    : undefined;
}

function composerSpawn(composer: NewLairComposer, key: string) {
  const indexes = key.split(":").map(Number);
  return composer.locations[indexes[0]!]
    ?.populations[indexes[1]!]
    ?.spawnPoints[indexes[2]!];
}

function monsterSelect(
  registry: ContentRegistryV1,
  value: string,
  attribute: string
) {
  return `
    <label class="registry-field">
      <span>Monster definition</span>
      <select ${attribute}>
        <option value="">Choose a monster</option>
        ${registry.monsters
          .map(
            ({ monsterId }) =>
              `<option value="${escapeAttribute(monsterId)}"${
                value === monsterId ? " selected" : ""
              }>${escapeHtml(displayIdentifier(monsterId))} · ${escapeHtml(monsterId)}</option>`
          )
          .join("")}
      </select>
    </label>
  `;
}

function reorderButtons(
  selection: MonsterLairSelection,
  index: number,
  count: number
) {
  const key = selectionKey(selection);
  return `
    <button type="button" aria-label="Move up" data-reorder="${escapeAttribute(`${key}|-1`)}" ${
      index === 0 ? "disabled" : ""
    }>↑</button>
    <button type="button" aria-label="Move down" data-reorder="${escapeAttribute(`${key}|1`)}" ${
      index === count - 1 ? "disabled" : ""
    }>↓</button>
  `;
}

function selectionKey(selection: MonsterLairSelection) {
  return [
    selection.lairId,
    selection.locationId ?? "",
    selection.populationId ?? "",
    selection.spawnPointId ?? ""
  ].join("/");
}

function parseSelection(key: string): MonsterLairSelection {
  const [lairId, locationId, populationId, spawnPointId] = key.split("/");
  return {
    lairId: lairId!,
    ...(locationId ? { locationId } : {}),
    ...(populationId ? { populationId } : {}),
    ...(spawnPointId ? { spawnPointId } : {})
  };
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

function formatPosition(position: MapPosition | undefined) {
  return position ? `(${position.x}, ${position.y})` : "Not selected";
}

function suggestId(ids: readonly string[], prefix: string) {
  const used = new Set(ids);
  let suffix = 1;
  while (used.has(`${prefix}_${suffix}`)) suffix++;
  return `${prefix}_${suffix}`;
}

function actionLabel(action: MonsterLairMapAction) {
  switch (action.kind) {
    case "set-lair-anchor":
      return "Lair anchor selection";
    case "add-location":
      return "Respawn location creation";
    case "set-location-anchor":
      return "Respawn location movement";
    case "add-spawn":
      return "Spawn point creation";
    case "set-spawn-position":
      return "Spawn point movement";
  }
}

function displayIdentifier(value: string) {
  return value
    .split("_")
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function escapeHtml(value: string) {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}

function escapeAttribute(value: string) {
  return escapeHtml(value).replaceAll('"', "&quot;");
}
