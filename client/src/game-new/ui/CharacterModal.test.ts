import { describe, expect, it } from "vitest";

import type { InventoryItemSummary, ItemDefinition, SkillBonuses } from "../../shared/types";
import { targetSlotForInventoryItem } from "./CharacterModal";

const skillBonuses: SkillBonuses = {
  running: 0,
  dodging: 0,
  blocking: 0,
  unarmedCombat: 0,
  axeFighting: 0,
  swordFighting: 0,
  clubFighting: 0,
  distanceFighting: 0,
  shield: 0,
  magic: 0
};

function inventoryItem(definition: ItemDefinition): InventoryItemSummary {
  return { instanceId: "test-stack", quantity: 1, definition };
}

describe("targetSlotForInventoryItem", () => {
  it("preserves an allowed preferred slot and otherwise selects the first equipment slot", () => {
    const definition: ItemDefinition = {
      itemId: "test_weapon",
      name: "Test Weapon",
      description: "Synthetic equipment used only by this test.",
      itemKind: "equipment",
      equipment: {
        equipmentType: "weapon",
        requiredLevel: 1,
        allowedSlots: ["main_hand", "off_hand"],
        attackPowerBonus: 1,
        defenseBonus: 0,
        attackInterval: 2,
        attackRange: 1,
        weaponSkillType: "sword_fighting",
        skillBonuses
      }
    };
    const item = inventoryItem(definition);

    expect(targetSlotForInventoryItem(item, "off_hand")).toBe("off_hand");
    expect(targetSlotForInventoryItem(item, "head")).toBe("main_hand");
  });

  it.each([
    {
      itemId: "test_tonic",
      name: "Test Tonic",
      description: "Synthetic consumable used only by this test.",
      itemKind: "consumable" as const,
      consumable: { healthRestoreAmount: 1 }
    },
    {
      itemId: "test_herb",
      name: "Test Herb",
      description: "Synthetic ingredient used only by this test.",
      itemKind: "ingredient" as const
    }
  ])("returns no equip target for $itemKind definitions", (definition) => {
    expect(targetSlotForInventoryItem(inventoryItem(definition), "main_hand")).toBeUndefined();
  });
});
