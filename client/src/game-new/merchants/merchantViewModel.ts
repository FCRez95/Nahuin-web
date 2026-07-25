import type {
  InventoryItemSummary,
  MerchantCatalogItem,
  MerchantInteraction,
  MerchantTradeDirection
} from "../../shared/types";

export type MerchantSellRow = {
  catalogItem: MerchantCatalogItem;
  inventoryItem: InventoryItemSummary;
};

export function merchantBuyItems(merchant: MerchantInteraction) {
  return merchant.items.filter((item) => item.playerBuyPrice !== undefined);
}

export function merchantSellItems(merchant: MerchantInteraction): MerchantSellRow[] {
  const sellable = new Map(
    merchant.items
      .filter((item) => item.playerSellPrice !== undefined)
      .map((item) => [item.definition.itemId, item])
  );
  return merchant.inventory.flatMap((inventoryItem) => {
    const catalogItem = sellable.get(inventoryItem.definition.itemId);
    return catalogItem ? [{ catalogItem, inventoryItem }] : [];
  });
}

export function merchantUnitPrice(
  item: MerchantCatalogItem,
  direction: MerchantTradeDirection
) {
  return direction === "buy" ? item.playerBuyPrice : item.playerSellPrice;
}

export function merchantMaximumQuantity(
  direction: MerchantTradeDirection,
  coins: number,
  unitPrice: number,
  stackQuantity?: number
) {
  if (!Number.isSafeInteger(unitPrice) || unitPrice <= 0) {
    return 1;
  }
  if (direction === "sell") {
    return Math.max(1, stackQuantity ?? 1);
  }
  return Math.max(1, Math.floor(coins / unitPrice));
}

export function clampMerchantQuantity(quantity: number, maximum: number) {
  if (!Number.isSafeInteger(quantity)) {
    return 1;
  }
  return Math.min(Math.max(1, quantity), Math.max(1, maximum));
}

export function merchantTradeTotal(unitPrice: number, quantity: number) {
  if (!Number.isSafeInteger(unitPrice) || unitPrice <= 0 ||
      !Number.isSafeInteger(quantity) || quantity <= 0) {
    throw new RangeError("merchant price and quantity must be positive safe integers");
  }
  const total = unitPrice * quantity;
  if (!Number.isSafeInteger(total)) {
    throw new RangeError("merchant total is outside the safe integer range");
  }
  return total;
}

export function merchantTradeMessage(
  direction: MerchantTradeDirection,
  itemName: string,
  quantity: number,
  total: number
) {
  const verb = direction === "buy" ? "Bought" : "Sold";
  return `${verb} ${itemName} x${quantity} for ${total} ${total === 1 ? "coin" : "coins"}.`;
}
