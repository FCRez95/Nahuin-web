import { describe, expect, it } from "vitest";

import type { ItemDefinition, SkillBonuses } from "../../shared/types";
import { itemDetailRows } from "./itemDetails";

const skillBonuses: SkillBonuses = {
  running: 0,
  dodging: 0,
  blocking: 0,
  unarmedCombat: 0,
  axeFighting: 2,
  swordFighting: 0,
  clubFighting: 0,
  distanceFighting: 0,
  shield: 0,
  magic: 0
};

describe("itemDetailRows", () => {
  it("renders equipment description and nested equipment fields", () => {
    const definition: ItemDefinition = {
      itemId: "test_axe",
      name: "Test Axe",
      description: "An axe authored for a focused presentation test.",
      itemKind: "equipment",
      equipment: {
        equipmentType: "weapon",
        requiredLevel: 3,
        allowedSlots: ["main_hand"],
        attackPowerBonus: 6,
        defenseBonus: 0,
        attackInterval: 2.7,
        attackRange: 1,
        weaponSkillType: "axe_fighting",
        skillBonuses
      }
    };

    expect(itemDetailRows(definition, 2)).toEqual([
      { label: "Type", value: "Weapon" },
      { label: "Description", value: definition.description },
      { label: "Quantity", value: "2" },
      { label: "Required Level", value: "3" },
      { label: "Slot", value: "Main Hand" },
      { label: "Attack", value: "+6" },
      { label: "Attack Interval", value: "2.7s" },
      { label: "Attack Range", value: "1" },
      { label: "Weapon Skill", value: "Axe Fighting" },
      { label: "Axe Skill", value: "+2" },
      { label: "Item ID", value: "test_axe" }
    ]);
  });

  it("renders a consumable without reading equipment fields", () => {
    const definition: ItemDefinition = {
      itemId: "test_tonic",
      name: "Test Tonic",
      description: "A synthetic restorative used only by this test.",
      itemKind: "consumable",
      consumable: { healthRestoreAmount: 25 }
    };

    expect(itemDetailRows(definition, 4)).toEqual([
      { label: "Type", value: "Consumable" },
      { label: "Description", value: definition.description },
      { label: "Quantity", value: "4" },
      { label: "Health Restore", value: "25 HP" },
      { label: "Item ID", value: "test_tonic" }
    ]);
  });

  it("lists every explicitly compatible hand for a dual-slot weapon", () => {
    const definition: ItemDefinition = {
      itemId: "training_sword",
      name: "Training Sword",
      description: "A balanced practice sword.",
      itemKind: "equipment",
      equipment: {
        equipmentType: "weapon",
        requiredLevel: 1,
        allowedSlots: ["main_hand", "off_hand"],
        attackPowerBonus: 5,
        defenseBonus: 0,
        attackInterval: 2.5,
        attackRange: 1,
        weaponSkillType: "sword_fighting",
        skillBonuses
      }
    };

    expect(itemDetailRows(definition)).toContainEqual({
      label: "Slot",
      value: "Main Hand, Off Hand"
    });
  });

  it("renders an ingredient without inventing an effect", () => {
    const definition: ItemDefinition = {
      itemId: "test_herb",
      name: "Test Herb",
      description: "A synthetic ingredient used only by this test.",
      itemKind: "ingredient"
    };

    expect(itemDetailRows(definition, 7)).toEqual([
      { label: "Type", value: "Ingredient" },
      { label: "Description", value: definition.description },
      { label: "Quantity", value: "7" },
      { label: "Item ID", value: "test_herb" }
    ]);
  });
});
