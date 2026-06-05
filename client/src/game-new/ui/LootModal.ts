import type {
  ItemDefinition,
  LootContainerPayload,
  LootItem
} from "../../shared/types";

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
          <button type="button" class="game-client-loot-close" data-close-loot aria-label="Close">X</button>
          <header class="game-client-loot-modal-header">
            <h2>Loot</h2>
            <div class="game-client-loot-rule" aria-hidden="true"></div>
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
    const button = document.createElement("button");
    button.type = "button";
    button.className = `game-client-loot-slot${selected ? " is-selected" : ""}`;
    button.dataset.lootInstanceId = item.instanceId;
    button.ariaLabel = item.name;

    const image = document.createElement("img");
    image.src = itemImageUrl(item.itemId);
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
    title.textContent = item.name;

    const metadata = document.createElement("dl");
    metadata.className = "game-client-loot-detail-meta";
    for (const row of itemDetailRows(item)) {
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

function appendMetadata(parent: HTMLDListElement, label: string, value: string) {
  const term = document.createElement("dt");
  term.textContent = label;
  const detail = document.createElement("dd");
  detail.textContent = value;
  parent.append(term, detail);
}

function itemDetailRows(item: LootItem) {
  const definition = item.definition;
  const rows = [
    detailRow("Type", formatItemType(definition?.itemType ?? item.itemType)),
    detailRow("Quantity", String(item.quantity))
  ];

  if (!definition) {
    rows.push(detailRow("Item ID", item.itemId));
    return rows;
  }

  rows.push(
    detailRow("Required Level", String(definition.requiredLevel)),
    detailRow("Slot", formatList(definition.allowedSlots))
  );

  addPositiveNumber(rows, "Attack", definition.attackPowerBonus, true);
  addPositiveNumber(rows, "Defense", definition.defenseBonus, true);

  if (definition.attackInterval > 0) {
    rows.push(detailRow("Attack Interval", `${formatNumber(definition.attackInterval)}s`));
  }

  if (definition.attackRange > 0) {
    rows.push(detailRow("Attack Range", formatNumber(definition.attackRange)));
  }

  if (definition.weaponSkillType && definition.weaponSkillType !== "none") {
    rows.push(detailRow("Weapon Skill", formatItemType(definition.weaponSkillType)));
  }

  if (definition.twoHanded) {
    rows.push(detailRow("Hands", "Two-handed"));
  }

  for (const bonus of skillBonusRows(definition)) {
    rows.push(bonus);
  }

  rows.push(detailRow("Item ID", definition.itemId));
  return rows;
}

function skillBonusRows(definition: ItemDefinition) {
  const bonuses = definition.skillBonuses;
  if (!bonuses) {
    return [];
  }

  const rows = [
    detailRow("Running", bonuses.running),
    detailRow("Dodging", bonuses.dodging),
    detailRow("Blocking", bonuses.blocking),
    detailRow("Unarmed", bonuses.unarmedCombat),
    detailRow("Axe", bonuses.axeFighting),
    detailRow("Sword", bonuses.swordFighting),
    detailRow("Club", bonuses.clubFighting),
    detailRow("Distance", bonuses.distanceFighting),
    detailRow("Shield", bonuses.shield),
    detailRow("Magic", bonuses.magic)
  ];

  return rows
    .filter((row) => Number(row.value) !== 0)
    .map((row) => detailRow(`${row.label} Skill`, `+${row.value}`));
}

function addPositiveNumber(
  rows: ReturnType<typeof detailRow>[],
  label: string,
  value: number,
  showSign = false
) {
  if (value <= 0) {
    return;
  }

  rows.push(detailRow(label, `${showSign ? "+" : ""}${formatNumber(value)}`));
}

function detailRow(label: string, value: string | number) {
  return {
    label,
    value: String(value)
  };
}

function itemImageUrl(itemId: string) {
  return `/assets/items/${encodeURIComponent(itemId)}.png`;
}

function formatList(values: string[]) {
  if (values.length === 0) {
    return "-";
  }

  return values.map(formatItemType).join(", ");
}

function formatItemType(itemType: string) {
  return itemType
    .split(/[_\s-]+/)
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function formatNumber(value: number) {
  return Number.isInteger(value) ? String(value) : value.toFixed(2).replace(/\.?0+$/, "");
}
