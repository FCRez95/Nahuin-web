import type {
  MagicMarkSummary,
  SpellCreatedMessage
} from "../../shared/types";
import { formatNumber } from "./itemDetails";

const ELEMENT_ROW_OFFSET_Y = 44;
const ELEMENT_ROW_SPACING = 52;
const SPECIALIZATION_OFFSET_Y = -76;
const SPECIALIZATION_SPACING = 68;

export type PreparedSpellState = SpellCreatedMessage["payload"];

type MarkPosition = {
  x: number;
  y: number;
};

export type MagicPanelState = {
  playerReady: boolean;
  loading?: boolean;
  pending?: boolean;
  error?: string;
  creationActive?: boolean;
  ownedElements: MagicMarkSummary[];
  availableSpecializations: MagicMarkSummary[];
  selectedElementMarkId?: string;
  selectedSpecializationMarkId?: string;
  manaCharged: number;
  maxMana: number;
  currentMana: number;
  preparedSpell?: PreparedSpellState;
};

export type MagicPanelActions = {
  onBeginCreation: (elementMarkId: string) => void;
  onPreviewSpecialization: (specializationMarkId?: string) => void;
  onCancelCreation: () => void;
  onCompleteCreation: (specializationMarkId: string) => void;
  onCastSpell: () => void;
};

export class MagicPanel {
  private panelEl?: HTMLElement;
  private removeActionHandlers?: () => void;
  private activePointerId?: number;
  private hoveredSpecializationMarkId?: string;
  private hoveringCancel = false;
  private state: MagicPanelState = {
    playerReady: false,
    ownedElements: [],
    availableSpecializations: [],
    manaCharged: 1,
    maxMana: 1,
    currentMana: 0
  };

  constructor(private readonly root: HTMLElement) {}

  mount() {
    this.root.insertAdjacentHTML("beforeend", `
      <section class="game-client-magic-panel" data-game-ui data-magic-panel hidden aria-label="Magic"></section>
    `);

    this.panelEl = this.root.querySelector<HTMLElement>("[data-magic-panel]") ?? undefined;
    this.render();
  }

  setState(state: MagicPanelState) {
    this.state = state;
    this.render();
  }

  bindActions(actions: MagicPanelActions) {
    this.removeActionHandlers?.();

    const onPointerDown = (event: PointerEvent) => {
      if (this.activePointerId !== undefined || this.state.pending || this.state.preparedSpell) {
        return;
      }

      if (event.pointerType === "mouse" && event.button !== 0) {
        return;
      }

      const target = event.target instanceof Element ? event.target : undefined;
      const elementButton = target?.closest<HTMLButtonElement>("[data-magic-element-id]");
      const elementMarkId = elementButton?.dataset.magicElementId;
      if (!elementMarkId || this.state.currentMana <= 0) {
        return;
      }

      this.activePointerId = event.pointerId;
      this.hoveredSpecializationMarkId = undefined;
      this.hoveringCancel = false;
      actions.onBeginCreation(elementMarkId);

      try {
        this.panelEl?.setPointerCapture(event.pointerId);
      } catch {
        // The pointer may already have been released on some touch devices.
      }

      event.preventDefault();
    };

    const onPointerMove = (event: PointerEvent) => {
      if (this.activePointerId !== event.pointerId) {
        return;
      }

      this.updatePointerHover(event.clientX, event.clientY, actions);
      event.preventDefault();
    };

    const onPointerUp = (event: PointerEvent) => {
      if (this.activePointerId !== event.pointerId) {
        return;
      }

      const target = this.targetAt(event.clientX, event.clientY);
      const specializationMarkId = target.specializationMarkId;
      const cancel = target.cancel;

      this.releasePointer(event.pointerId);

      if (cancel) {
        actions.onCancelCreation();
        return;
      }

      if (specializationMarkId) {
        actions.onCompleteCreation(specializationMarkId);
        return;
      }

      actions.onCancelCreation();
    };

    const onPointerCancel = (event: PointerEvent) => {
      if (this.activePointerId !== event.pointerId) {
        return;
      }

      this.releasePointer(event.pointerId);
      actions.onCancelCreation();
    };

    const onClick = (event: Event) => {
      const target = event.target instanceof Element ? event.target : undefined;
      if (target?.closest("[data-magic-cast]")) {
        actions.onCastSpell();
      }
    };

    this.panelEl?.addEventListener("pointerdown", onPointerDown);
    window.addEventListener("pointermove", onPointerMove, { passive: false });
    window.addEventListener("pointerup", onPointerUp);
    window.addEventListener("pointercancel", onPointerCancel);
    this.panelEl?.addEventListener("click", onClick);

    this.removeActionHandlers = () => {
      this.panelEl?.removeEventListener("pointerdown", onPointerDown);
      window.removeEventListener("pointermove", onPointerMove);
      window.removeEventListener("pointerup", onPointerUp);
      window.removeEventListener("pointercancel", onPointerCancel);
      this.panelEl?.removeEventListener("click", onClick);
    };
  }

  destroy() {
    this.removeActionHandlers?.();
    this.removeActionHandlers = undefined;
    this.panelEl?.remove();
    this.panelEl = undefined;
  }

  private render() {
    if (!this.panelEl) {
      return;
    }

    this.panelEl.hidden = !this.state.playerReady;
    this.panelEl.className = this.panelClassName();
    this.panelEl.replaceChildren();

    if (!this.state.playerReady) {
      return;
    }

    if (this.state.preparedSpell) {
      this.panelEl.append(this.renderPreparedSpell());
      return;
    }

    if (this.state.creationActive || this.state.pending) {
      this.panelEl.append(this.renderCreationCanvas());
      return;
    }

    this.panelEl.append(this.renderIdleCanvas());
  }

  private renderIdleCanvas() {
    const canvas = document.createElement("div");
    canvas.className = "game-client-magic-canvas";

    const ring = document.createElement("div");
    ring.className = "game-client-magic-crystal-ring";
    this.state.ownedElements.forEach((mark, index) => {
      ring.append(this.renderElementButton(mark, index, this.state.ownedElements.length));
    });

    if (this.state.loading || this.state.error || this.state.ownedElements.length === 0) {
      const status = this.renderStatus();
      status.classList.add("game-client-magic-canvas-status");
      canvas.append(status);
    }

    canvas.append(ring);
    return canvas;
  }

  private renderCreationCanvas() {
    const canvas = document.createElement("div");
    canvas.className = "game-client-magic-canvas";

    const cancelButton = document.createElement("button");
    cancelButton.type = "button";
    cancelButton.className = `game-client-magic-cancel${this.hoveringCancel ? " is-hovered" : ""}`;
    cancelButton.dataset.magicCancel = "true";
    cancelButton.ariaLabel = "Cancel spell";
    cancelButton.textContent = "X";

    const selectedIndex = Math.max(
      0,
      this.state.ownedElements.findIndex((mark) => mark.markId === this.state.selectedElementMarkId)
    );
    const selectedElement = this.state.ownedElements[selectedIndex];
    const selectedPosition = this.elementPosition(
      selectedIndex,
      Math.max(1, this.state.ownedElements.length)
    );

    const elements = document.createElement("div");
    elements.className = "game-client-magic-crystal-ring";
    if (selectedElement) {
      elements.append(this.renderSelectedElementButton(
        selectedElement,
        selectedIndex,
        this.state.ownedElements.length
      ));
    }

    const specializations = document.createElement("div");
    specializations.className = "game-client-magic-spell-type-ring";
    this.state.availableSpecializations.forEach((mark, index) => {
      specializations.append(this.renderSpecializationButton(
        mark,
        index,
        this.state.availableSpecializations.length,
        selectedPosition
      ));
    });

    canvas.append(cancelButton, specializations, elements);

    if (this.state.pending || this.state.error) {
      const status = this.renderStatus();
      status.classList.add("game-client-magic-canvas-status");
      canvas.append(status);
    }

    return canvas;
  }

  private renderPreparedSpell() {
    const spell = this.state.preparedSpell;
    const panel = document.createElement("div");
    panel.className = "game-client-magic-prepared";

    const header = document.createElement("header");
    header.className = "game-client-magic-prepared-header";
    header.append(
      elementWithText("h2", spell?.displayName ?? "Spell"),
      this.renderStatus()
    );

    const stats = document.createElement("dl");
    stats.className = "game-client-magic-spell";
    if (spell) {
      stats.append(
        detailTerm("Cost"),
        detailValue(String(spell.manaCost)),
        detailTerm("Damage"),
        detailValue(`${spell.damageMin}-${spell.damageMax}`),
        detailTerm("Range"),
        detailValue(formatNumber(spell.range))
      );
      if (spell.elementalEffect) {
        stats.append(
          detailTerm("Effect"),
          detailValue(formatElementalEffect(spell.elementalEffect))
        );
      }
    }

    const castButton = document.createElement("button");
    castButton.type = "button";
    castButton.className = "game-client-magic-action-button game-client-magic-action-button-primary";
    castButton.dataset.magicCast = "true";
    castButton.disabled = !spell || Boolean(this.state.pending);
    castButton.textContent = "Cast";

    panel.append(header, stats, castButton);
    return panel;
  }

  private renderStatus() {
    const status = document.createElement("span");
    status.className = "game-client-magic-status";

    if (this.state.error) {
      status.dataset.tone = "error";
      status.textContent = this.state.error;
      return status;
    }

    if (this.state.pending) {
      status.textContent = "Shaping";
      return status;
    }

    if (this.state.creationActive) {
      status.textContent = `${this.clampedManaCharged()} Mana`;
      return status;
    }

    if (this.state.preparedSpell) {
      status.textContent = this.state.preparedSpell.aimType === "selected_target"
        ? "Target"
        : this.state.preparedSpell.aimType;
      return status;
    }

    status.textContent = this.state.loading ? "Loading" : "Magic";
    return status;
  }

  private renderElementButton(
    mark: MagicMarkSummary,
    index: number,
    count: number,
    selected = false
  ) {
    const button = this.renderMarkButton(mark, selected);
    button.classList.add("game-client-magic-crystal");
    button.dataset.magicElementId = mark.markId;

    this.positionMark(button, this.elementPosition(index, count));
    button.disabled = !selected && (this.state.currentMana <= 0 || Boolean(this.state.pending));
    return button;
  }

  private renderSelectedElementButton(
    mark: MagicMarkSummary,
    index: number,
    count: number
  ) {
    const button = this.renderElementButton(mark, index, count, true);
    button.classList.add("is-charging");
    button.disabled = false;

    const mana = document.createElement("span");
    mana.className = "game-client-magic-mark-mana";
    mana.textContent = String(this.clampedManaCharged());

    button.append(mana, this.renderManaTrack());
    return button;
  }

  private renderSpecializationButton(
    mark: MagicMarkSummary,
    index: number,
    count: number,
    anchor: MarkPosition
  ) {
    const selected = this.hoveredSpecializationMarkId === mark.markId ||
      this.state.selectedSpecializationMarkId === mark.markId;
    const button = this.renderMarkButton(mark, selected);
    button.classList.add("game-client-magic-spell-type");
    button.dataset.magicSpecializationId = mark.markId;

    const offset = this.rowOffset(index, count, SPECIALIZATION_SPACING);
    this.positionMark(button, {
      x: anchor.x + offset,
      y: anchor.y + SPECIALIZATION_OFFSET_Y
    });
    if (this.state.pending) {
      button.ariaDisabled = "true";
    }
    return button;
  }

  private renderMarkButton(mark: MagicMarkSummary, selected: boolean) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `game-client-magic-mark${selected ? " is-selected" : ""}`;
    button.ariaLabel = mark.name;

    const image = document.createElement("img");
    image.className = "game-client-magic-mark-image";
    image.src = `/assets/runes/${mark.markId}.png`;
    image.alt = "";
    image.draggable = false;

    button.append(image);
    return button;
  }

  private renderManaTrack() {
    const track = document.createElement("span");
    track.className = "game-client-magic-mana-track";

    const fill = document.createElement("span");
    fill.style.width = `${Math.round(this.manaRatio() * 100)}%`;

    track.append(fill);
    return track;
  }

  private updatePointerHover(
    x: number,
    y: number,
    actions: MagicPanelActions
  ) {
    const target = this.targetAt(x, y);
    const nextSpecializationMarkId = target.specializationMarkId;
    const nextHoveringCancel = target.cancel;

    if (
      nextSpecializationMarkId === this.hoveredSpecializationMarkId &&
      nextHoveringCancel === this.hoveringCancel
    ) {
      return;
    }

    this.hoveredSpecializationMarkId = nextSpecializationMarkId;
    this.hoveringCancel = nextHoveringCancel;
    actions.onPreviewSpecialization(nextSpecializationMarkId);
    this.render();
  }

  private targetAt(x: number, y: number) {
    const element = document.elementFromPoint(x, y);
    const target = element instanceof Element ? element : undefined;
    return {
      cancel: Boolean(target?.closest("[data-magic-cancel]")),
      specializationMarkId: target
        ?.closest<HTMLElement>("[data-magic-specialization-id]")
        ?.dataset.magicSpecializationId
    };
  }

  private releasePointer(pointerId: number) {
    try {
      this.panelEl?.releasePointerCapture(pointerId);
    } catch {
      // The browser may release capture automatically before pointerup.
    }

    this.activePointerId = undefined;
    this.hoveredSpecializationMarkId = undefined;
    this.hoveringCancel = false;
  }

  private panelClassName() {
    const classes = ["game-client-magic-panel"];
    if (this.state.preparedSpell) {
      classes.push("is-prepared");
    } else if (this.state.creationActive || this.state.pending) {
      classes.push("is-creating");
    } else {
      classes.push("is-idle");
    }
    return classes.join(" ");
  }

  private clampedManaCharged() {
    const maxMana = Math.max(1, Math.floor(this.state.maxMana));
    return Math.max(1, Math.min(Math.floor(this.state.manaCharged), maxMana));
  }

  private manaRatio() {
    return this.state.maxMana > 0
      ? Math.max(0, Math.min(this.clampedManaCharged() / this.state.maxMana, 1))
      : 0;
  }

  private elementPosition(index: number, count: number): MarkPosition {
    return {
      x: this.rowOffset(index, count, ELEMENT_ROW_SPACING),
      y: ELEMENT_ROW_OFFSET_Y
    };
  }

  private rowOffset(index: number, count: number, spacing: number) {
    if (count <= 1) {
      return 0;
    }

    return Math.round((index - (count - 1) / 2) * spacing);
  }

  private positionMark(element: HTMLElement, position: MarkPosition) {
    element.style.left = `calc(50% + ${Math.round(position.x)}px)`;
    element.style.top = `calc(50% + ${Math.round(position.y)}px)`;
  }
}

function elementWithText<K extends keyof HTMLElementTagNameMap>(
  tagName: K,
  text: string
) {
  const element = document.createElement(tagName);
  element.textContent = text;
  return element;
}

function detailTerm(text: string) {
  const term = document.createElement("dt");
  term.textContent = text;
  return term;
}

function detailValue(text: string) {
  const value = document.createElement("dd");
  value.textContent = text;
  return value;
}

function formatElementalEffect(effect: PreparedSpellState["elementalEffect"]) {
  if (!effect) {
    return "";
  }

  switch (effect.effectType) {
    case "weak_burn":
      return `Weak Burn ${formatNumber(effect.damagePerSecond ?? 0)}/s`;
    case "weak_slow":
      return `Weak Slow ${formatNumber(effect.slowPercent ?? 0)}%`;
    case "weak_root":
      return `Weak Root ${formatNumber(effect.duration ?? 0)}s`;
    case "weak_push":
      return `Weak Push ${formatNumber(effect.pushDistanceTiles ?? 0)}`;
    default:
      return effect.effectType;
  }
}
