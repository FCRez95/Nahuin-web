import type {
  LootContainerPayload,
  LootItem
} from "../../shared/types";
import { appendMetadata, itemDetailRows, itemImageUrl } from "./itemDetails";

export type LootModalActions = {
  onPickAll: () => void;
  onPickSelected: () => void;
  onSelectItem: (itemInstanceId: string) => void;
  onClose: () => void;
};

export class LootModal {
  private backdropEl?: HTMLElement;
  private listEl?: HTMLElement;
  private detailsEl?: HTMLElement;
  private pickSelectedButton?: HTMLButtonElement;
  private pickAllButton?: HTMLButtonElement;
  private closeButton?: HTMLButtonElement;
  private removeActionHandlers?: () => void;

  constructor(private readonly root: HTMLElement) {}

  mount() {
    this.root.insertAdjacentHTML("beforeend", `
      <div class="game-client-loot-backdrop" data-game-ui data-loot-panel hidden>
        <section class="game-client-loot-modal" data-game-ui role="dialog" aria-modal="true" aria-label="Loot">
          <header class="game-client-loot-modal-header">
            <div class="game-client-loot-topbar">
              <h2>Loot</h2>
              <button type="button" class="game-client-loot-close" data-close-loot aria-label="Close">X</button>
            </div>
            <div class="game-client-loot-rule" aria-hidden="true">
              <span class="game-client-loot-rule-mark"></span>
            </div>
          </header>
          <div class="game-client-loot-modal-body">
            <section class="game-client-loot-items-column" aria-label="Loot items">
              <h3>Items:</h3>
              <div class="game-client-loot-slot-grid" data-loot-list></div>
            </section>
            <div class="game-client-loot-divider" aria-hidden="true"></div>
            <section class="game-client-loot-detail-column" data-loot-details aria-label="Item details"></section>
          </div>
          <footer class="game-client-loot-modal-actions">
            <button type="button" data-pick-selected disabled>Pickup Selected</button>
            <button type="button" data-pick-all disabled>Pickup All</button>
          </footer>
        </section>
      </div>
    `);

    this.backdropEl = this.root.querySelector<HTMLElement>("[data-loot-panel]") ?? undefined;
    this.listEl = this.root.querySelector<HTMLElement>("[data-loot-list]") ?? undefined;
    this.detailsEl = this.root.querySelector<HTMLElement>("[data-loot-details]") ?? undefined;
    this.pickSelectedButton = this.root.querySelector<HTMLButtonElement>("[data-pick-selected]") ?? undefined;
    this.pickAllButton = this.root.querySelector<HTMLButtonElement>("[data-pick-all]") ?? undefined;
    this.closeButton = this.root.querySelector<HTMLButtonElement>("[data-close-loot]") ?? undefined;
    this.renderDetails(undefined);
  }

  setContainer(payload: LootContainerPayload | undefined, selectedItemInstanceId?: string) {
    if (!this.backdropEl || !this.listEl) {
      return;
    }

    this.backdropEl.hidden = !payload;
    this.listEl.replaceChildren();

    if (!payload) {
      this.setActionState(false, false);
      this.renderDetails(undefined);
      return;
    }

    const items = payload.items ?? [];
    const selectedItem = selectedItemInstanceId
      ? items.find((item) => item.instanceId === selectedItemInstanceId)
      : undefined;

    this.setActionState(Boolean(selectedItem), items.length > 0);

    if (items.length === 0) {
      const empty = document.createElement("p");
      empty.className = "game-client-loot-empty";
      empty.textContent = "Empty";
      this.listEl.append(empty);
      this.renderDetails(undefined);
      return;
    }

    for (const item of items) {
      this.listEl.append(this.createSlot(item, item.instanceId === selectedItemInstanceId));
    }

    this.renderDetails(selectedItem);
  }

  bindActions(actions: LootModalActions) {
    this.removeActionHandlers?.();

    const onPickAll = () => {
      actions.onPickAll();
    };
    const onPickSelected = () => {
      actions.onPickSelected();
    };
    const onClose = () => {
      actions.onClose();
    };
    const onSelectItem = (event: Event) => {
      const target = event.target instanceof Element
        ? event.target.closest<HTMLElement>("[data-loot-instance-id]")
        : undefined;
      const itemInstanceId = target?.dataset.lootInstanceId;
      if (itemInstanceId) {
        actions.onSelectItem(itemInstanceId);
      }
    };

    this.pickAllButton?.addEventListener("click", onPickAll);
    this.pickSelectedButton?.addEventListener("click", onPickSelected);
    this.closeButton?.addEventListener("click", onClose);
    this.listEl?.addEventListener("click", onSelectItem);

    this.removeActionHandlers = () => {
      this.pickAllButton?.removeEventListener("click", onPickAll);
      this.pickSelectedButton?.removeEventListener("click", onPickSelected);
      this.closeButton?.removeEventListener("click", onClose);
      this.listEl?.removeEventListener("click", onSelectItem);
    };
  }

  destroy() {
    this.removeActionHandlers?.();
    this.removeActionHandlers = undefined;
    this.backdropEl?.remove();
    this.backdropEl = undefined;
    this.listEl = undefined;
    this.detailsEl = undefined;
    this.pickSelectedButton = undefined;
    this.pickAllButton = undefined;
    this.closeButton = undefined;
  }

  private createSlot(item: LootItem, selected: boolean) {
    const definition = item.definition;
    const button = document.createElement("button");
    button.type = "button";
    button.className = `game-client-loot-slot${selected ? " is-selected" : ""}`;
    button.dataset.lootInstanceId = item.instanceId;
    button.ariaLabel = definition.name;

    const image = document.createElement("img");
    image.src = itemImageUrl(definition.itemId);
    image.alt = "";
    image.draggable = false;

    const quantity = document.createElement("span");
    quantity.className = "game-client-loot-quantity";
    quantity.textContent = String(item.quantity);

    button.append(image, quantity);
    return button;
  }

  private renderDetails(item: LootItem | undefined) {
    if (!this.detailsEl) {
      return;
    }

    this.detailsEl.replaceChildren();

    if (!item) {
      const empty = document.createElement("div");
      empty.className = "game-client-loot-detail-empty";

      const title = document.createElement("h3");
      title.textContent = "Select an item";

      empty.append(title);
      this.detailsEl.append(empty);
      return;
    }

    const content = document.createElement("div");
    content.className = "game-client-loot-detail";

    const title = document.createElement("h3");
    title.textContent = item.definition.name;

    const metadata = document.createElement("dl");
    metadata.className = "game-client-loot-detail-meta";
    for (const row of itemDetailRows(item.definition, item.quantity)) {
      appendMetadata(metadata, row.label, row.value);
    }

    const statsViewport = document.createElement("div");
    statsViewport.className = "game-client-loot-detail-stats";
    statsViewport.append(metadata);

    content.append(title, statsViewport);
    this.detailsEl.append(content);
  }

  private setActionState(canPickSelected: boolean, canPickAll: boolean) {
    if (this.pickSelectedButton) {
      this.pickSelectedButton.disabled = !canPickSelected;
    }
    if (this.pickAllButton) {
      this.pickAllButton.disabled = !canPickAll;
    }
  }
}
