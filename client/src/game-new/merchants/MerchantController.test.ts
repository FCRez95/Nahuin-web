import { afterEach, describe, expect, it, vi } from "vitest";

import type {
  ItemDefinition,
  MerchantInteraction,
  MerchantTradeFailedMessage,
  MerchantTradeSucceededMessage,
  NPCSnapshot
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import type { GameShell } from "../ui/GameShell";
import type { MerchantModalActions, MerchantModalState } from "../ui/MerchantModal";
import { MerchantController } from "./MerchantController";

const bonuses = {
  running: 0, dodging: 0, blocking: 0, unarmedCombat: 0, axeFighting: 0,
  swordFighting: 0, clubFighting: 0, distanceFighting: 0, shield: 0, magic: 0
};
const boots: ItemDefinition = {
  itemId: "cloth_boots",
  name: "Cloth Boots",
  description: "Simple cloth boots that protect the feet without hindering movement.",
  itemKind: "equipment",
  equipment: {
    equipmentType: "boots", requiredLevel: 1, allowedSlots: ["feet"],
    attackPowerBonus: 0, defenseBonus: 1, attackInterval: 0,
    attackRange: 0, weaponSkillType: "none", skillBonuses: bonuses
  }
};
const potion: ItemDefinition = {
  itemId: "weak_health_potion",
  name: "Weak Health Potion",
  description: "A small vial of crimson tonic that restores a modest amount of life.",
  itemKind: "consumable",
  consumable: { healthRestoreAmount: 25 }
};
const npc: NPCSnapshot = {
  placementId: "rookguard_shop_keeper_1",
  npcId: "rookguard_shop_keeper", name: "Shop Keeper", zoneId: "rookguard_zone2",
  position: { x: 35, y: 41 }, bodyRadius: .35, interactionDistance: 1,
  visualId: "rookguard_shop_keeper"
};
const merchant = (): MerchantInteraction => ({
  merchantId: "rookguard_shop_keeper_merchant", greeting: "Welcome", coins: 1,
  items: [
    { definition: boots, playerBuyPrice: 1, playerSellPrice: 1 },
    { definition: potion, playerBuyPrice: 1, playerSellPrice: 1 }
  ],
  inventory: [
    { instanceId: "stack", quantity: 2, definition: boots },
    { instanceId: "potion-stack", quantity: 2, definition: potion }
  ]
});

function harness(send = true) {
  let actions: MerchantModalActions | undefined;
  let state: MerchantModalState | undefined;
  const setStatus = vi.fn();
  const closeMerchant = vi.fn();
  const sendBuyFromMerchant = vi.fn(() => send);
  const sendSellToMerchant = vi.fn(() => send);
  const controller = new MerchantController({
    shell: {
      bindMerchantActions: (incoming: MerchantModalActions) => { actions = incoming; },
      setMerchantState: (incoming: MerchantModalState) => { state = incoming; },
      closeMerchant,
      setStatus
    } as unknown as GameShell,
    connection: { sendBuyFromMerchant, sendSellToMerchant } as unknown as GameConnection
  });
  controller.open(npc, merchant());
  return {
    controller, actions: () => actions!, state: () => state!,
    setStatus, closeMerchant, sendBuyFromMerchant, sendSellToMerchant
  };
}

describe("MerchantController", () => {
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("sends authoritative identities and applies only a correlated success", () => {
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const test = harness();
    test.actions().onTrade();
    expect(test.sendBuyFromMerchant).toHaveBeenCalledWith(
      "rookguard_shop_keeper_1", "cloth_boots", 1, "merchant-trade-1"
    );
    expect(test.state().pending).toBe(true);

    const success: MerchantTradeSucceededMessage = {
      type: "merchant_trade_succeeded",
      payload: {
        requestId: "merchant-trade-1", placementId: "rookguard_shop_keeper_1",
        merchantId: "rookguard_shop_keeper_merchant", direction: "buy",
        itemId: "cloth_boots", quantity: 1, unitPrice: 1, totalPrice: 1, coins: 0,
        inventory: [{ instanceId: "stack", quantity: 3, definition: boots }]
      }
    };
    test.controller.applySucceeded({ ...success, payload: { ...success.payload, requestId: "late" } });
    expect(test.state().pending).toBe(true);
    test.controller.applySucceeded(success);
    expect(test.state().merchant?.coins).toBe(0);
    expect(test.state().merchant?.inventory[0]?.quantity).toBe(3);
    expect(test.state().status).toBe("Bought Cloth Boots x1 for 1 coin.");

    test.actions().onSelectDirection("sell");
    test.actions().onTrade();
    expect(test.sendSellToMerchant).toHaveBeenCalledWith(
      "rookguard_shop_keeper_1", "stack", 1, "merchant-trade-2"
    );
  });

  it("closes fatal failures and timeouts without retrying", () => {
    vi.useFakeTimers();
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const fatal = harness();
    fatal.actions().onTrade();
    const failure: MerchantTradeFailedMessage = {
      type: "merchant_trade_failed",
      payload: { requestId: "", placementId: "", direction: "buy", reason: "invalid_payload" }
    };
    fatal.controller.applyFailed(failure);
    expect(fatal.setStatus).toHaveBeenCalledWith(
      "Trade request was rejected. Speak with the Shop Keeper again before trading.",
      "error"
    );
    expect(fatal.closeMerchant).toHaveBeenCalled();

    const timed = harness();
    timed.actions().onTrade();
    vi.advanceTimersByTime(10_000);
    expect(timed.setStatus).toHaveBeenCalledWith(
      "Trade result was not confirmed. Speak with the Shop Keeper again before trading.",
      "error"
    );
    expect(timed.sendBuyFromMerchant).toHaveBeenCalledTimes(1);
  });

  it("keeps the merchant open when an inventory stack reaches its technical limit", () => {
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const test = harness();
    test.actions().onTrade();
    test.controller.applyFailed({
      type: "merchant_trade_failed",
      payload: {
        requestId: "merchant-trade-1",
        placementId: "rookguard_shop_keeper_1",
        direction: "buy",
        reason: "inventory_limit"
      }
    });

    expect(test.state().pending).toBe(false);
    expect(test.state().status).toBe("That inventory stack cannot accept another item.");
    expect(test.state().statusTone).toBe("error");
    expect(test.closeMerchant).not.toHaveBeenCalled();
  });

  it("buys and sells consumables through the category-neutral trade flow", () => {
    vi.stubGlobal("window", {
      setTimeout: globalThis.setTimeout,
      clearTimeout: globalThis.clearTimeout
    });
    const test = harness();
    test.actions().onSelectItem("weak_health_potion");
    test.actions().onTrade();
    expect(test.sendBuyFromMerchant).toHaveBeenCalledWith(
      "rookguard_shop_keeper_1",
      "weak_health_potion",
      1,
      "merchant-trade-1"
    );
    test.controller.applySucceeded({
      type: "merchant_trade_succeeded",
      payload: {
        requestId: "merchant-trade-1",
        placementId: "rookguard_shop_keeper_1",
        merchantId: "rookguard_shop_keeper_merchant",
        direction: "buy",
        itemId: "weak_health_potion",
        quantity: 1,
        unitPrice: 1,
        totalPrice: 1,
        coins: 0,
        inventory: [
          { instanceId: "stack", quantity: 2, definition: boots },
          { instanceId: "potion-stack", quantity: 3, definition: potion }
        ]
      }
    });

    test.actions().onSelectDirection("sell");
    test.actions().onSelectItem("potion-stack");
    test.actions().onTrade();
    expect(test.sendSellToMerchant).toHaveBeenCalledWith(
      "rookguard_shop_keeper_1",
      "potion-stack",
      1,
      "merchant-trade-2"
    );
  });
});
