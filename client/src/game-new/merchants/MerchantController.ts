import type {
  MerchantInteraction,
  MerchantTradeDirection,
  MerchantTradeFailedMessage,
  MerchantTradeSucceededMessage,
  NPCSnapshot
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import type { GameShell } from "../ui/GameShell";
import {
  clampMerchantQuantity,
  merchantBuyItems,
  merchantMaximumQuantity,
  merchantSellItems,
  merchantTradeMessage,
  merchantUnitPrice
} from "./merchantViewModel";

type ActiveMerchant = {
  npc: NPCSnapshot;
  merchant: MerchantInteraction;
  direction: MerchantTradeDirection;
  selectedId?: string;
  quantity: number;
  generation: number;
  status?: string;
  statusTone?: "default" | "error";
};

type PendingTrade = {
  requestId: string;
  generation: number;
  placementId: string;
  merchantId: string;
  direction: MerchantTradeDirection;
  itemId: string;
  inventoryItemId?: string;
  itemName: string;
  quantity: number;
  timeoutId: number;
};

export type MerchantControllerOptions = {
  shell: GameShell;
  connection: GameConnection;
};

export class MerchantController {
  private generation = 0;
  private requestSequence = 0;
  private active?: ActiveMerchant;
  private pending?: PendingTrade;
  private destroyed = false;

  constructor(private readonly options: MerchantControllerOptions) {
    options.shell.bindMerchantActions({
      onSelectDirection: (direction) => this.selectDirection(direction),
      onSelectItem: (id) => this.selectItem(id),
      onChangeQuantity: (delta) => this.changeQuantity(delta),
      onTrade: () => this.trade(),
      onClose: () => this.close()
    });
  }

  open(npc: NPCSnapshot, merchant: MerchantInteraction) {
    if (this.destroyed) return;
    this.invalidateGeneration();
    const generation = this.generation;
    const copied: MerchantInteraction = {
      ...merchant,
      items: merchant.items.map((item) => ({ ...item })),
      inventory: merchant.inventory.map((item) => ({ ...item }))
    };
    this.active = {
      npc, merchant: copied, direction: "buy",
      selectedId: merchantBuyItems(copied)[0]?.definition.itemId,
      quantity: 1, generation
    };
    this.render();
  }

  applySucceeded(message: MerchantTradeSucceededMessage) {
    const active = this.active;
    const pending = this.pending;
    const payload = message.payload;
    if (!active || !pending || !this.correlates(payload, active, pending)) return;
    if (pending.direction === "buy") {
      if (payload.itemId !== pending.itemId || payload.inventoryItemId !== undefined) return;
    } else if (payload.itemId !== pending.itemId ||
      payload.inventoryItemId !== pending.inventoryItemId) {
      return;
    }

    this.clearPending();
    active.merchant.coins = payload.coins;
    active.merchant.inventory = payload.inventory;
    active.status = merchantTradeMessage(
      pending.direction, pending.itemName, pending.quantity, payload.totalPrice
    );
    active.statusTone = "default";
    active.quantity = 1;
    if (active.direction === "sell") {
      const rows = merchantSellItems(active.merchant);
      if (!rows.some((row) => row.inventoryItem.instanceId === active.selectedId)) {
        active.selectedId = rows[0]?.inventoryItem.instanceId;
      }
    }
    this.render();
  }

  applyFailed(message: MerchantTradeFailedMessage) {
    const active = this.active;
    const pending = this.pending;
    if (!active || !pending || message.payload.direction !== pending.direction) return;
    const fatalUncorrelated = message.payload.reason === "invalid_payload" &&
      message.payload.requestId === "";
    if (!fatalUncorrelated &&
      (message.payload.requestId !== pending.requestId ||
        message.payload.placementId !== pending.placementId)) {
      return;
    }
    this.clearPending();
    if (message.payload.reason === "invalid_payload") {
      this.closeWithStatus(
        "Trade request was rejected. Speak with the Shop Keeper again before trading."
      );
      return;
    }
    switch (message.payload.reason) {
      case "insufficient_coins":
        active.status = "You do not have enough coins.";
        break;
      case "insufficient_quantity":
        active.status = "That inventory stack no longer has enough items.";
        break;
      case "item_unavailable":
        active.status = "That item is no longer available for this trade.";
        break;
      case "coin_limit":
        active.status = "This sale would exceed the maximum coin balance.";
        break;
      case "inventory_limit":
        active.status = "That inventory stack cannot accept another item.";
        break;
      default:
        this.closeWithStatus("Trading is no longer available. Speak with the Shop Keeper again.");
        return;
    }
    active.statusTone = "error";
    this.render();
  }

  invalidateGeneration() {
    this.generation++;
    this.clearPending();
    if (this.active) {
      this.active = undefined;
      this.options.shell.closeMerchant();
    }
  }

  close() {
    this.invalidateGeneration();
  }

  destroy() {
    if (this.destroyed) return;
    this.destroyed = true;
    this.invalidateGeneration();
  }

  private selectDirection(direction: MerchantTradeDirection) {
    const active = this.active;
    if (!active || this.pending || active.direction === direction) return;
    active.direction = direction;
    active.quantity = 1;
    active.status = undefined;
    active.selectedId = direction === "buy"
      ? merchantBuyItems(active.merchant)[0]?.definition.itemId
      : merchantSellItems(active.merchant)[0]?.inventoryItem.instanceId;
    this.render();
  }

  private selectItem(id: string) {
    const active = this.active;
    if (!active || this.pending) return;
    active.selectedId = id;
    active.quantity = 1;
    active.status = undefined;
    this.render();
  }

  private changeQuantity(delta: number) {
    const active = this.active;
    const selection = this.selection();
    if (!active || !selection || this.pending || !Number.isInteger(delta)) return;
    const maximum = merchantMaximumQuantity(
      active.direction, active.merchant.coins, selection.unitPrice, selection.stackQuantity
    );
    active.quantity = clampMerchantQuantity(active.quantity + delta, maximum);
    this.render();
  }

  private trade() {
    const active = this.active;
    const selection = this.selection();
    if (!active || !selection || this.pending) return;
    const maximum = merchantMaximumQuantity(
      active.direction, active.merchant.coins, selection.unitPrice, selection.stackQuantity
    );
    const quantity = clampMerchantQuantity(active.quantity, maximum);
    if (active.direction === "buy" && active.merchant.coins < selection.unitPrice * quantity) {
      active.status = "You do not have enough coins.";
      active.statusTone = "error";
      this.render();
      return;
    }
    const requestId = `merchant-trade-${++this.requestSequence}`;
    const timeoutId = window.setTimeout(() => {
      if (this.pending?.requestId !== requestId) return;
      this.clearPending();
      this.closeWithStatus(
        "Trade result was not confirmed. Speak with the Shop Keeper again before trading."
      );
    }, 10000);
    this.pending = {
      requestId, generation: active.generation, placementId: active.npc.placementId,
      merchantId: active.merchant.merchantId, direction: active.direction,
      itemId: selection.itemId, inventoryItemId: selection.inventoryItemId,
      itemName: selection.itemName, quantity, timeoutId
    };
    const sent = active.direction === "buy"
      ? this.options.connection.sendBuyFromMerchant(active.npc.placementId, selection.itemId, quantity, requestId)
      : this.options.connection.sendSellToMerchant(active.npc.placementId, selection.inventoryItemId!, quantity, requestId);
    if (!sent) {
      this.clearPending();
      active.status = "Could not send the trade request.";
      active.statusTone = "error";
    }
    this.render();
  }

  private selection() {
    const active = this.active;
    if (!active?.selectedId) return undefined;
    if (active.direction === "buy") {
      const item = merchantBuyItems(active.merchant)
        .find((candidate) => candidate.definition.itemId === active.selectedId);
      const unitPrice = item ? merchantUnitPrice(item, "buy") : undefined;
      return item && unitPrice ? {
        itemId: item.definition.itemId, itemName: item.definition.name, unitPrice
      } : undefined;
    }
    const row = merchantSellItems(active.merchant)
      .find((candidate) => candidate.inventoryItem.instanceId === active.selectedId);
    const unitPrice = row ? merchantUnitPrice(row.catalogItem, "sell") : undefined;
    return row && unitPrice ? {
      itemId: row.inventoryItem.definition.itemId,
      inventoryItemId: row.inventoryItem.instanceId,
      itemName: row.inventoryItem.definition.name,
      unitPrice,
      stackQuantity: row.inventoryItem.quantity
    } : undefined;
  }

  private correlates(
    payload: MerchantTradeSucceededMessage["payload"],
    active: ActiveMerchant,
    pending: PendingTrade
  ) {
    return payload.requestId === pending.requestId &&
      pending.generation === this.generation &&
      active.generation === pending.generation &&
      payload.placementId === pending.placementId &&
      payload.merchantId === pending.merchantId &&
      payload.direction === pending.direction &&
      payload.quantity === pending.quantity;
  }

  private clearPending() {
    if (!this.pending) return;
    window.clearTimeout(this.pending.timeoutId);
    this.pending = undefined;
  }

  private closeWithStatus(message: string) {
    this.invalidateGeneration();
    this.options.shell.setStatus(message, "error");
  }

  private render() {
    const active = this.active;
    this.options.shell.setMerchantState(active ? {
      open: true, npc: active.npc, merchant: active.merchant,
      direction: active.direction, selectedId: active.selectedId,
      quantity: active.quantity, pending: Boolean(this.pending),
      status: active.status, statusTone: active.statusTone
    } : {
      open: false, direction: "buy", quantity: 1, pending: false
    });
  }
}
