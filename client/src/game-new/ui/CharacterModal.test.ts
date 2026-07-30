import { describe, expect, it } from "vitest";

import type {
  FinalBattleStats,
  InventoryItemSummary,
  ItemDefinition,
  SkillBonuses
} from "../../shared/types";
import {
  battleStatRows,
  contextualItemActions,
  formatQuestReward,
  targetSlotForInventoryItem
} from "./CharacterModal";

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

    expect(targetSlotForInventoryItem(item, "main_hand")).toBe("main_hand");
    expect(targetSlotForInventoryItem(item, "off_hand")).toBe("off_hand");
    expect(targetSlotForInventoryItem(item, undefined)).toBe("main_hand");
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

describe("contextualItemActions", () => {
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

  it("offers every allowed equipment slot and preserves their declared order", () => {
    expect(contextualItemActions({
      definition: weapon,
      origin: "inventory"
    })).toEqual([
      {
        kind: "equip",
        slot: "main_hand",
        label: "Equip to Main Hand",
        disabled: false
      },
      {
        kind: "equip",
        slot: "off_hand",
        label: "Equip to Off Hand",
        disabled: false
      }
    ]);
  });

  it("offers one unequip action for equipped items", () => {
    expect(contextualItemActions({
      definition: weapon,
      origin: "equipped",
      equipmentSlot: "main_hand",
      pending: true
    })).toEqual([
      {
        kind: "unequip",
        slot: "main_hand",
        label: "Unequip Main Hand",
        disabled: true
      }
    ]);
  });

  it("offers use for a consumable and plain copy for an ingredient", () => {
    expect(contextualItemActions({
      definition: potion,
      origin: "inventory",
      pending: true
    })).toEqual([
      {
        kind: "use",
        label: "Use Weak Health Potion",
        disabled: true
      }
    ]);
    expect(contextualItemActions({
      definition: ingredient,
      origin: "inventory"
    })).toEqual([
      {
        kind: "none",
        message: "No action is available for this ingredient."
      }
    ]);
  });
});

describe("battleStatRows", () => {
  const normal: FinalBattleStats = {
    maxHp: 100,
    maxMana: 80,
    attackPower: 7,
    defense: 4,
    dodgeChance: 0.02,
    blockChance: 0.01,
    attackInterval: 2.7,
    attackRange: 1,
    movementSpeed: 1
  };

  it("preserves normal combat labels when no off-hand attack is active", () => {
    expect(battleStatRows(normal).map(([label]) => label)).toEqual([
      "Max Life",
      "Max Mana",
      "Attack",
      "Defense",
      "Dodge",
      "Block",
      "Attack Speed",
      "Range",
      "Move Speed"
    ]);
  });

  it("shows independent hand values and the per-hand damage percentage", () => {
    const rows = battleStatRows({
      ...normal,
      offHandAttack: {
        attackPower: 6,
        attackInterval: 2.5,
        attackRange: 3
      },
      dualWieldDamageMultiplier: 0.305
    });

    expect(rows).toContainEqual(["Main Attack", "7"]);
    expect(rows).toContainEqual(["Off-hand Attack", "6"]);
    expect(rows).toContainEqual(["Main Attack Speed", "2.7s"]);
    expect(rows).toContainEqual(["Off-hand Attack Speed", "2.5s"]);
    expect(rows).toContainEqual(["Main Range", "1"]);
    expect(rows).toContainEqual(["Off-hand Range", "3"]);
    expect(rows).toContainEqual(["Per-hand Damage", "30.5%"]);
    expect(rows.some(([label]) => label === "Attack")).toBe(false);
  });
});

describe("formatQuestReward", () => {
  it("includes authored item rewards and preserves XP-only quests", () => {
    expect(formatQuestReward({ experience: 25, items: [] })).toBe("Reward: 25 XP");
    expect(formatQuestReward({
      experience: 25,
      items: [{ itemId: "dual_coin", name: "Dual Coin", quantity: 1 }]
    })).toBe("Reward: 25 XP, 1 Dual Coin");
    expect(formatQuestReward({
      experience: 25,
      items: [{ itemId: "dual_coin", name: "Dual Coin", quantity: 2 }]
    })).toBe("Reward: 25 XP, 2 Dual Coins");
  });
});
