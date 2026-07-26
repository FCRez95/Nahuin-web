import { describe, expect, it } from "vitest";

import type { MerchantInteraction } from "../../shared/types";
import {
  clampMerchantQuantity,
  merchantBuyItems,
  merchantMaximumQuantity,
  merchantSellItems,
  merchantTradeMessage,
  merchantTradeTotal
} from "./merchantViewModel";

const definition = (itemId: string, name: string) => ({
  itemId,
  name,
  description: `${name} description`,
  itemKind: "equipment" as const,
  equipment: {
    equipmentType: "boots" as const, requiredLevel: 1, allowedSlots: ["feet" as const],
    attackPowerBonus: 0, defenseBonus: 0, attackInterval: 0, attackRange: 0,
    weaponSkillType: "none",
    skillBonuses: {
      running: 0, dodging: 0, blocking: 0, unarmedCombat: 0, axeFighting: 0,
      swordFighting: 0, clubFighting: 0, distanceFighting: 0, shield: 0, magic: 0
    }
  }
});
const potion = {
  itemId: "weak_health_potion",
  name: "Weak Health Potion",
  description: "A small vial of crimson tonic that restores a modest amount of life.",
  itemKind: "consumable" as const,
  consumable: { healthRestoreAmount: 25 }
};

describe("merchant view model", () => {
  const merchant: MerchantInteraction = {
    merchantId: "merchant",
    greeting: "Hello",
    coins: 3,
    items: [
      { definition: definition("one", "One"), playerBuyPrice: 1 },
      { definition: definition("two", "Two"), playerBuyPrice: 2, playerSellPrice: 1 },
      { definition: potion, playerBuyPrice: 1, playerSellPrice: 1 }
    ],
    inventory: [
      { instanceId: "stack-two", quantity: 4, definition: definition("two", "Two") },
      { instanceId: "potion-stack", quantity: 2, definition: potion },
      { instanceId: "unsupported", quantity: 1, definition: definition("other", "Other") }
    ]
  };

  it("preserves mixed-category catalog order and filters sell rows by authored availability", () => {
    expect(merchantBuyItems(merchant).map((item) => item.definition.itemId)).toEqual([
      "one",
      "two",
      "weak_health_potion"
    ]);
    expect(merchantSellItems(merchant).map((row) => row.inventoryItem.instanceId)).toEqual([
      "stack-two",
      "potion-stack"
    ]);
  });

  it("calculates boundaries, totals, and messages", () => {
    expect(merchantMaximumQuantity("buy", 3, 2)).toBe(1);
    expect(merchantMaximumQuantity("sell", 0, 1, 4)).toBe(4);
    expect(clampMerchantQuantity(9, 4)).toBe(4);
    expect(clampMerchantQuantity(0, 4)).toBe(1);
    expect(merchantTradeTotal(2, 3)).toBe(6);
    expect(merchantTradeMessage("buy", "Boots", 1, 1)).toBe("Bought Boots x1 for 1 coin.");
    expect(merchantTradeMessage("sell", "Boots", 2, 2)).toBe("Sold Boots x2 for 2 coins.");
  });
});
