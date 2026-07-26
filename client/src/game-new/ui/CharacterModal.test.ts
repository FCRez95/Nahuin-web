import { describe, expect, it } from "vitest";

import type { InventoryItemSummary, ItemDefinition, SkillBonuses } from "../../shared/types";
import { contextualItemAction, targetSlotForInventoryItem } from "./CharacterModal";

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

describe("contextualItemAction", () => {
  const potion: ItemDefinition = {
    itemId: "weak_health_potion",
    name: "Weak Health Potion",
    description: "A small vial of crimson tonic that restores a modest amount of life.",
    itemKind: "consumable",
    consumable: { healthRestoreAmount: 25 }
  };
  const ingredient: ItemDefinition = {
    itemId: "redvein_root",
    name: "Redvein Root",
    description: "A tough root threaded with crimson veins and valued for alchemical study.",
    itemKind: "ingredient"
  };
  const weapon: ItemDefinition = {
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

  it("offers equip and unequip according to item origin", () => {
    expect(contextualItemAction({
      definition: weapon,
      origin: "inventory",
      preferredSlot: "off_hand"
    })).toEqual({
      kind: "equip",
      slot: "off_hand",
      label: "Equip to Off Hand",
      disabled: false
    });
    expect(contextualItemAction({
      definition: weapon,
      origin: "equipped",
      equipmentSlot: "main_hand",
      pending: true
    })).toEqual({
      kind: "unequip",
      slot: "main_hand",
      label: "Unequip Main Hand",
      disabled: true
    });
  });

  it("offers use for a consumable and plain copy for an ingredient", () => {
    expect(contextualItemAction({
      definition: potion,
      origin: "inventory",
      pending: true
    })).toEqual({
      kind: "use",
      label: "Use Weak Health Potion",
      disabled: true
    });
    expect(contextualItemAction({
      definition: ingredient,
      origin: "inventory"
    })).toEqual({
      kind: "none",
      message: "No action is available for this ingredient."
    });
  });
});
