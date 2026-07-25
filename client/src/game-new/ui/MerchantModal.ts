import type {
  MerchantInteraction,
  MerchantCatalogItem,
  MerchantTradeDirection,
  NPCSnapshot
} from "../../shared/types";
import {
  clampMerchantQuantity,
  merchantBuyItems,
  merchantMaximumQuantity,
  merchantSellItems,
  merchantTradeTotal,
  merchantUnitPrice
} from "../merchants/merchantViewModel";
import { formatCoinAmount } from "./coinFormatting";
import { appendMetadata, itemDetailRows, itemImageUrl } from "./itemDetails";

export type MerchantModalState = {
  open: boolean;
  npc?: NPCSnapshot;
  merchant?: MerchantInteraction;
  direction: MerchantTradeDirection;
  selectedId?: string;
  quantity: number;
  pending: boolean;
  status?: string;
  statusTone?: "default" | "error";
};

export type MerchantModalActions = {
  onSelectDirection: (direction: MerchantTradeDirection) => void;
  onSelectItem: (id: string) => void;
  onChangeQuantity: (delta: number) => void;
  onTrade: () => void;
  onClose: () => void;
};

export class MerchantModal {
  private state: MerchantModalState = {
    open: false, direction: "buy", quantity: 1, pending: false
  };
  private backdropEl?: HTMLElement;
  private bodyEl?: HTMLElement;
  private closeButton?: HTMLButtonElement;
  private removeActionHandlers?: () => void;

  constructor(private readonly root: HTMLElement) {}

  mount() {
    this.root.insertAdjacentHTML("beforeend", `
      <div class="game-client-merchant-backdrop" data-game-ui data-merchant-panel hidden>
        <section class="game-client-merchant-modal" data-game-ui role="dialog" aria-modal="true" aria-label="Shop Keeper">
          <header class="game-client-merchant-header">
            <h2>Shop Keeper</h2>
            <button type="button" class="game-client-merchant-close" data-close-merchant aria-label="Close">X</button>
          </header>
          <div class="game-client-merchant-body" data-merchant-body></div>
        </section>
      </div>
    `);
    this.backdropEl = this.root.querySelector<HTMLElement>("[data-merchant-panel]") ?? undefined;
    this.bodyEl = this.root.querySelector<HTMLElement>("[data-merchant-body]") ?? undefined;
    this.closeButton = this.root.querySelector<HTMLButtonElement>("[data-close-merchant]") ?? undefined;
    this.render();
  }

  setState(state: MerchantModalState) {
    this.state = state;
    this.render();
  }

  bindActions(actions: MerchantModalActions) {
    this.removeActionHandlers?.();
    const onClose = () => actions.onClose();
    const onClick = (event: Event) => {
      const target = event.target instanceof Element ? event.target : undefined;
      const direction = target?.closest<HTMLElement>("[data-merchant-direction]")?.dataset
        .merchantDirection;
      const itemId = target?.closest<HTMLElement>("[data-merchant-item]")?.dataset.merchantItem;
      const quantityDelta = target?.closest<HTMLElement>("[data-merchant-quantity-delta]")?.dataset
        .merchantQuantityDelta;
      if (direction === "buy" || direction === "sell") {
        actions.onSelectDirection(direction);
      } else if (itemId) {
        actions.onSelectItem(itemId);
      } else if (quantityDelta) {
        actions.onChangeQuantity(Number(quantityDelta));
      } else if (target?.closest("[data-merchant-trade]")) {
        actions.onTrade();
      }
    };
    this.closeButton?.addEventListener("click", onClose);
    this.bodyEl?.addEventListener("click", onClick);
    this.removeActionHandlers = () => {
      this.closeButton?.removeEventListener("click", onClose);
      this.bodyEl?.removeEventListener("click", onClick);
    };
  }

  isOpen() {
    return this.state.open;
  }

  close() {
    this.setState({ open: false, direction: "buy", quantity: 1, pending: false });
  }

  destroy() {
    this.removeActionHandlers?.();
    this.backdropEl?.remove();
    this.backdropEl = undefined;
    this.bodyEl = undefined;
    this.closeButton = undefined;
  }

  private render() {
    if (!this.backdropEl || !this.bodyEl) return;
    this.backdropEl.hidden = !this.state.open;
    this.bodyEl.replaceChildren();
    if (!this.state.open || !this.state.merchant) return;

    const merchant = this.state.merchant;
    const intro = document.createElement("div");
    intro.className = "game-client-merchant-intro";
    const greeting = document.createElement("p");
    greeting.textContent = merchant.greeting;
    const coins = document.createElement("strong");
    coins.className = "game-client-merchant-coins";
    const formattedCoins = formatCoinAmount(merchant.coins);
    coins.textContent = `Coins: ${formattedCoins}`;
    coins.setAttribute("aria-label", `Total coins: ${formattedCoins}`);
    intro.append(greeting, coins);

    const tabs = document.createElement("div");
    tabs.className = "game-client-merchant-tabs";
    tabs.setAttribute("role", "tablist");
    for (const direction of ["buy", "sell"] as const) {
      const button = document.createElement("button");
      button.type = "button";
      button.dataset.merchantDirection = direction;
      button.textContent = direction === "buy" ? "Buy" : "Sell";
      button.className = direction === this.state.direction ? "is-active" : "";
      button.disabled = this.state.pending;
      tabs.append(button);
    }

    const content = document.createElement("div");
    content.className = "game-client-merchant-content";
    const list = document.createElement("div");
    list.className = "game-client-merchant-list";
    const details = document.createElement("section");
    details.className = "game-client-merchant-details";
    const selection = this.renderRows(list);
    this.renderDetails(details, selection);
    content.append(list, details);

    const status = document.createElement("p");
    status.className = "game-client-merchant-status";
    status.dataset.tone = this.state.statusTone ?? "default";
    status.setAttribute("role", "status");
    status.textContent = this.state.status ?? "";

    this.bodyEl.append(intro, tabs, content, status);
  }

  private renderRows(list: HTMLElement) {
    const merchant = this.state.merchant!;
    if (this.state.direction === "buy") {
      const rows = merchantBuyItems(merchant);
      for (const item of rows) {
        list.append(this.itemButton(item.definition.itemId, item.definition.name, item.definition.itemId));
      }
      return rows.find((item) => item.definition.itemId === this.state.selectedId);
    }
    const rows = merchantSellItems(merchant);
    for (const row of rows) {
      list.append(this.itemButton(
        row.inventoryItem.instanceId,
        row.inventoryItem.definition.name,
        row.inventoryItem.definition.itemId,
        row.inventoryItem.quantity
      ));
    }
    return rows.find((row) => row.inventoryItem.instanceId === this.state.selectedId);
  }

  private itemButton(id: string, name: string, itemId: string, quantity?: number) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `game-client-merchant-item${id === this.state.selectedId ? " is-selected" : ""}`;
    button.dataset.merchantItem = id;
    button.disabled = this.state.pending;
    button.ariaLabel = name;
    const image = document.createElement("img");
    image.src = itemImageUrl(itemId);
    image.alt = "";
    const label = document.createElement("span");
    label.textContent = quantity === undefined ? name : `${name} x${quantity}`;
    button.append(image, label);
    return button;
  }

  private renderDetails(
    details: HTMLElement,
    selection: ReturnType<typeof merchantBuyItems>[number] | ReturnType<typeof merchantSellItems>[number] | undefined
  ) {
    if (!selection) {
      const empty = document.createElement("p");
      empty.textContent = "Select an item";
      details.append(empty);
      return;
    }
    const sellRow = "catalogItem" in selection ? selection : undefined;
    const catalogItem: MerchantCatalogItem = sellRow
      ? sellRow.catalogItem
      : selection as MerchantCatalogItem;
    const inventoryItem = sellRow?.inventoryItem;
    const definition = catalogItem.definition;
    const unitPrice = merchantUnitPrice(catalogItem, this.state.direction)!;
    const maximum = merchantMaximumQuantity(
      this.state.direction,
      this.state.merchant!.coins,
      unitPrice,
      inventoryItem?.quantity
    );
    const quantity = clampMerchantQuantity(this.state.quantity, maximum);
    const total = merchantTradeTotal(unitPrice, quantity);

    const title = document.createElement("h3");
    title.textContent = definition.name;
    const metadata = document.createElement("dl");
    for (const row of itemDetailRows({
      itemId: definition.itemId, name: definition.name, itemType: definition.itemType,
      quantity: inventoryItem?.quantity, definition
    })) {
      appendMetadata(metadata, row.label, row.value);
    }
    appendMetadata(metadata, "Unit Price", `${unitPrice} ${unitPrice === 1 ? "coin" : "coins"}`);
    if (inventoryItem) appendMetadata(metadata, "Owned", String(inventoryItem.quantity));

    const quantityControls = document.createElement("div");
    quantityControls.className = "game-client-merchant-quantity";
    quantityControls.innerHTML = `
      <button type="button" data-merchant-quantity-delta="-1" aria-label="Decrease quantity">-</button>
      <span>Quantity: ${quantity}</span>
      <button type="button" data-merchant-quantity-delta="1" aria-label="Increase quantity">+</button>
    `;
    for (const button of quantityControls.querySelectorAll("button")) {
      button.disabled = this.state.pending ||
        (button.dataset.merchantQuantityDelta === "-1" ? quantity <= 1 : quantity >= maximum);
    }

    const action = document.createElement("button");
    action.type = "button";
    action.className = "game-client-merchant-action";
    action.dataset.merchantTrade = "";
    const verb = this.state.direction === "buy" ? "Buy" : "Sell";
    action.textContent = `${verb} for ${total} ${total === 1 ? "coin" : "coins"}`;
    action.disabled = this.state.pending ||
      (this.state.direction === "buy" && this.state.merchant!.coins < total);

    details.append(title, metadata, quantityControls, action);
  }
}
