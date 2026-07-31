import type { ContentRegistryV1, NPCDefinition } from "../registry/types";
import {
  isNPCPlacementDirty,
  isNPCPlacementZoneDirty,
  placementIssues,
  type NPCPlacementDraft
} from "./npcPlacementDraft";

export type NPCPlacementEditorCallbacks = {
  onArmNPC: (npcId: string | undefined) => void;
  onSelectPlacement: (placementId: string | undefined) => void;
  onRenamePlacement: (placementId: string, nextPlacementId: string) => void;
  onRemovePlacement: (placementId: string) => void;
  onResetZone: () => void;
};

export class NPCPlacementEditorView {
  private draft?: NPCPlacementDraft;
  private registry?: ContentRegistryV1;
  private zoneId?: string;
  private selectedPlacementId?: string;
  private armedNpcId?: string;
  private locked = false;
  private loadMessage = "Select a map to load NPC placements.";
  private loadError = false;

  constructor(
    private readonly host: HTMLElement,
    private readonly authoring: boolean,
    private readonly callbacks: NPCPlacementEditorCallbacks
  ) {
    this.render();
  }

  setState(input: {
    draft?: NPCPlacementDraft;
    registry?: ContentRegistryV1;
    zoneId?: string;
    selectedPlacementId?: string;
    armedNpcId?: string;
  }) {
    this.draft = input.draft;
    this.registry = input.registry;
    this.zoneId = input.zoneId;
    this.selectedPlacementId = input.selectedPlacementId;
    this.armedNpcId = input.armedNpcId;
    this.loadError = false;
    this.render();
  }

  showLoading(message = "Loading saved NPC placements…") {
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
    this.locked = locked;
    this.updateDisabledState();
  }

  refresh() {
    this.render();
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

    const groups = groupNPCs(this.registry.npcs);
    const selected = this.selectedPlacementId
      ? this.draft.working.placements.find(
          ({ placementId }) =>
            placementId === this.selectedPlacementId
        )
      : undefined;
    const selectedDefinition = selected
      ? this.registry.npcs.find(({ npcId }) => npcId === selected.npcId)
      : undefined;
    const selectedIssues = selected
      ? placementIssues(this.draft, selected.placementId)
      : [];
    const zoneDirty = isNPCPlacementZoneDirty(this.draft, this.zoneId);

    this.host.innerHTML = `
      <div class="npc-placement-toolbar">
        <div>
          <p class="eyebrow">${this.authoring ? "Placement palette" : "Placed content"}</p>
          <h3>NPCs</h3>
        </div>
        <span>${this.draft.working.placements.filter((placement) => placement.zoneId === this.zoneId).length} on map</span>
      </div>
      <p class="section-help npc-placement-help">
        ${
          this.authoring
            ? this.armedNpcId
              ? `Click a valid map cell to place ${escapeHtml(
                  npcName(this.registry, this.armedNpcId)
                )}. Escape cancels.`
              : "Choose a definition to place, or select and drag an existing marker."
            : "Browse the NPC placements embedded by this build."
        }
      </p>
      <div class="npc-definition-groups">
        ${groups
          .map(
            ({ label, entries }) => `
              <section class="npc-definition-group">
                <div class="npc-definition-group-heading">
                  <h4>${escapeHtml(label)}</h4>
                  <span>${entries.length}</span>
                </div>
                ${entries
                  .map((npc) =>
                    this.renderNPCDefinition(npc)
                  )
                  .join("")}
              </section>
            `
          )
          .join("")}
      </div>
      <section class="npc-placement-details">
        <div class="section-heading">
          <h3>Selected placement</h3>
          <span>${selected ? "Instance" : "None"}</span>
        </div>
        ${
          selected && selectedDefinition
            ? `
              <div class="npc-placement-selected-summary">
                <strong>${escapeHtml(selectedDefinition.name)}</strong>
                <small>${escapeHtml(selected.npcId)}</small>
              </div>
              <label class="registry-field">
                <span>Placement ID</span>
                <input
                  type="text"
                  value="${escapeAttribute(selected.placementId)}"
                  data-placement-id-input
                  ${
                    !this.authoring ||
                    this.draft.persistedIds.has(selected.placementId)
                      ? "disabled"
                      : ""
                  }
                >
              </label>
              <dl class="npc-placement-metadata">
                <div><dt>Map</dt><dd>${escapeHtml(selected.zoneId)}</dd></div>
                <div><dt>Position</dt><dd>(${selected.position.x}, ${selected.position.y})</dd></div>
                <div><dt>Status</dt><dd class="${selectedIssues.length > 0 ? "is-invalid" : ""}">
                  ${
                    selectedIssues.length > 0
                      ? `${selectedIssues.length} validation ${selectedIssues.length === 1 ? "issue" : "issues"}`
                      : isNPCPlacementDirty(this.draft, selected.placementId)
                        ? "Unsaved changes"
                        : "Saved"
                  }
                </dd></div>
              </dl>
              ${
                selectedIssues.length > 0
                  ? `<ul class="registry-issue-list">${selectedIssues
                      .map(
                        ({ message }) =>
                          `<li>${escapeHtml(message)}</li>`
                      )
                      .join("")}</ul>`
                  : ""
              }
              <button class="npc-remove-placement" type="button" data-remove-placement>
                Remove placement
              </button>
            `
            : `<p class="npc-placement-no-selection">Click a marker or one of this map's placement IDs to inspect it.</p>`
        }
      </section>
      <button
        class="reset-button npc-reset-zone"
        type="button"
        data-reset-npc-zone
        ${!zoneDirty ? "disabled" : ""}
      >
        Reset NPC placements on this map
      </button>
      <div class="session-note">
        <span aria-hidden="true">◇</span>
        <p>${
          this.authoring
            ? "<strong>Repository backed.</strong> Placements are saved with other authoring content but are not included in World Bundle v1."
            : "<strong>Read-only preview.</strong> Run pnpm dev to place or move NPCs."
        }</p>
      </div>
    `;
    this.bindEvents(selected?.placementId);
    this.updateDisabledState();
  }

  private renderNPCDefinition(npc: NPCDefinition) {
    const placements = this.draft!.working.placements.filter(
      ({ npcId }) => npcId === npc.npcId
    );
    const here = placements.filter(
      ({ zoneId }) => zoneId === this.zoneId
    );
    const invalidCount = placements.filter(
      ({ placementId }) =>
        placementIssues(this.draft!, placementId).length > 0
    ).length;
    const armed = this.armedNpcId === npc.npcId;
    return `
      <article class="npc-definition-card${armed ? " is-armed" : ""}${invalidCount > 0 ? " is-invalid" : ""}">
        <button
          type="button"
          class="npc-definition-option"
          data-arm-npc="${escapeAttribute(npc.npcId)}"
          aria-pressed="${armed}"
        >
          <span class="npc-definition-marker" aria-hidden="true">${escapeHtml(initials(npc.name))}</span>
          <span>
            <strong>${escapeHtml(npc.name)}</strong>
            <small>${escapeHtml(npc.npcId)}</small>
          </span>
          <span class="npc-definition-count">
            ${
              placements.length === 0
                ? "Unplaced"
                : `${here.length} here · ${placements.length} total${
                    invalidCount > 0
                      ? ` · ${invalidCount} invalid`
                      : " · valid"
                  }`
            }
          </span>
        </button>
        ${
          here.length > 0
            ? `<div class="npc-placement-chips">${here
                .sort((left, right) =>
                  left.placementId.localeCompare(right.placementId)
                )
                .map(
                  (placement) => `
                    <button
                      type="button"
                      data-select-placement="${escapeAttribute(placement.placementId)}"
                      class="${this.selectedPlacementId === placement.placementId ? "is-selected" : ""}${placementIssues(this.draft!, placement.placementId).length > 0 ? " is-invalid" : ""}"
                    >${escapeHtml(placement.placementId)}</button>
                  `
                )
                .join("")}</div>`
            : ""
        }
      </article>
    `;
  }

  private bindEvents(selectedPlacementId?: string) {
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-arm-npc]"
    )) {
      button.addEventListener("click", () => {
        const npcId = button.dataset.armNpc;
        this.callbacks.onArmNPC(
          npcId === this.armedNpcId ? undefined : npcId
        );
      });
    }
    for (const button of this.host.querySelectorAll<HTMLButtonElement>(
      "[data-select-placement]"
    )) {
      button.addEventListener("click", () => {
        this.callbacks.onSelectPlacement(button.dataset.selectPlacement);
      });
    }
    const idInput = this.host.querySelector<HTMLInputElement>(
      "[data-placement-id-input]"
    );
    if (idInput && selectedPlacementId) {
      const commitPlacementId = () => {
        this.callbacks.onRenamePlacement(
          selectedPlacementId,
          idInput.value.trim()
        );
      };
      idInput.addEventListener("change", commitPlacementId);
      idInput.addEventListener("keydown", (event) => {
        if (event.key === "Enter") {
          event.preventDefault();
          commitPlacementId();
        }
      });
    }
    this.host
      .querySelector<HTMLButtonElement>("[data-remove-placement]")
      ?.addEventListener("click", () => {
        if (selectedPlacementId) {
          this.callbacks.onRemovePlacement(selectedPlacementId);
        }
      });
    this.host
      .querySelector<HTMLButtonElement>("[data-reset-npc-zone]")
      ?.addEventListener("click", () => this.callbacks.onResetZone());
  }

  private updateDisabledState() {
    const disabled = this.locked || !this.authoring;
    for (const control of this.host.querySelectorAll<
      HTMLButtonElement | HTMLInputElement
    >("button, input")) {
      if (control.hasAttribute("data-select-placement")) {
        control.disabled = this.locked;
        continue;
      }
      if (control.hasAttribute("data-placement-id-input") && control.disabled) {
        continue;
      }
      if (
        control.hasAttribute("data-reset-npc-zone") &&
        !isNPCPlacementZoneDirty(this.draft, this.zoneId ?? "")
      ) {
        control.disabled = true;
        continue;
      }
      control.disabled = disabled;
    }
  }
}

function groupNPCs(npcs: readonly NPCDefinition[]) {
  const labels = [
    ["quest_dialogue", "Quest Givers"],
    ["information_dialogue", "Information"],
    ["action_dialogue", "Actions"],
    ["merchant", "Merchants"]
  ] as const;
  return labels.map(([type, label]) => ({
    label,
    entries: npcs
      .filter(({ interactionType }) => interactionType === type)
      .sort((left, right) => left.name.localeCompare(right.name))
  }));
}

function npcName(registry: ContentRegistryV1, npcId: string) {
  return (
    registry.npcs.find((npc) => npc.npcId === npcId)?.name ?? npcId
  );
}

function initials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("");
}

function escapeHtml(value: string) {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function escapeAttribute(value: string) {
  return escapeHtml(value).replaceAll("'", "&#39;");
}
