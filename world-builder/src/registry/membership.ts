import type {
  ContentRegistryV1,
  EquipmentDefinition,
  EquipmentType,
  ItemDefinition,
  MonsterDefinition,
  RegistrySelection,
  SkillBonuses
} from "./types";
import {
  TRAINABLE_WEAPON_SKILL_IDS
} from "./types";
import type {
  MonsterLairSelection,
  MonsterLairSnapshotV1
} from "../world/types";

const IDENTIFIER = /^[a-z0-9]+(?:_[a-z0-9]+)*$/;
type TrainableWeaponSkillId =
  (typeof TRAINABLE_WEAPON_SKILL_IDS)[number];

export type ItemCreationInput =
  | {
      itemId: string;
      itemKind: "ingredient";
    }
  | {
      itemId: string;
      itemKind: "consumable";
    }
  | {
      itemId: string;
      itemKind: "equipment";
      equipmentType: EquipmentType;
      weaponSkillType?: TrainableWeaponSkillId;
    };

export type ItemKindChangeInput =
  ItemCreationInput extends infer Input
    ? Input extends { itemId: string }
      ? Omit<Input, "itemId">
      : never
    : never;

export type RegistryReferenceKind =
  | "monster_loot"
  | "merchant_inventory"
  | "quest_acceptance"
  | "quest_reveal"
  | "quest_reward"
  | "monster_lair_population";

export type RegistryReferenceNavigation =
  | {
      kind: "registry";
      selection: RegistrySelection;
    }
  | {
      kind: "monster-lair";
      zoneId: string;
      selection: MonsterLairSelection;
    };

export type RegistryContentReference = {
  kind: RegistryReferenceKind;
  targetCategory: "items" | "monsters";
  targetId: string;
  ownerLabel: string;
  path: string;
  navigation?: RegistryReferenceNavigation;
};

export function assertRegistryIdentifier(id: string, label: string) {
  if (!IDENTIFIER.test(id)) {
    throw new Error(
      `${label} must use lowercase letters, numbers, and single underscores.`
    );
  }
}

export function suggestAvailableRegistryId(
  category: "item" | "monster",
  existingIds: readonly string[]
) {
  const base = `new_${category}`;
  const reserved = new Set(existingIds);
  if (!reserved.has(base)) return base;
  let suffix = 2;
  while (reserved.has(`${base}_${suffix}`)) {
    suffix++;
  }
  return `${base}_${suffix}`;
}

export function createDefaultItem(
  input: ItemCreationInput
): ItemDefinition {
  assertRegistryIdentifier(input.itemId, "Item ID");
  const common: ItemDefinition = {
    itemId: input.itemId,
    name: "",
    description: "",
    itemKind: input.itemKind
  };
  if (input.itemKind === "ingredient") {
    return common;
  }
  if (input.itemKind === "consumable") {
    return {
      ...common,
      consumable: { healthRestoreAmount: 1 }
    };
  }
  return {
    ...common,
    equipment: createDefaultEquipment(
      input.equipmentType,
      input.weaponSkillType
    )
  };
}

export function changeItemKindDefinition(
  item: ItemDefinition,
  input: ItemKindChangeInput
) {
  return {
    ...createDefaultItem({ ...input, itemId: item.itemId } as ItemCreationInput),
    name: item.name,
    description: item.description
  };
}

export function createDefaultMonster(monsterId: string): MonsterDefinition {
  assertRegistryIdentifier(monsterId, "Monster ID");
  return {
    monsterId,
    maxHp: 1,
    experienceReward: 0,
    attackPower: 0,
    attackInterval: 1,
    attackRange: 1,
    movementSpeed: 1,
    aggroRange: 1,
    chaseRange: 1,
    dodgeChance: 0,
    blockChance: 0,
    defense: 0,
    hpRegen: 0,
    manaRegen: 0,
    elementalResistances: [],
    elementalWeaknesses: []
  };
}

export function findItemReferences(
  registry: ContentRegistryV1,
  itemId: string
): RegistryContentReference[] {
  const references: RegistryContentReference[] = [];
  registry.monsterLootTables.forEach((table, tableIndex) => {
    table.entries.forEach((entry, entryIndex) => {
      if (entry.itemId !== itemId) return;
      references.push({
        kind: "monster_loot",
        targetCategory: "items",
        targetId: itemId,
        ownerLabel: `Monster ${table.monsterId} loot`,
        path: `monsterLootTables[${tableIndex}].entries[${entryIndex}].itemId`,
        navigation: {
          kind: "registry",
          selection: { category: "monsters", id: table.monsterId }
        }
      });
    });
  });
  registry.merchants.forEach((merchant, merchantIndex) => {
    merchant.items.forEach((entry, entryIndex) => {
      if (entry.itemId !== itemId) return;
      const owner = registry.npcs.find(
        (npc) =>
          npc.interactionType === "merchant" &&
          npc.interactionContentId === merchant.id
      );
      references.push({
        kind: "merchant_inventory",
        targetCategory: "items",
        targetId: itemId,
        ownerLabel: `Merchant ${merchant.id}`,
        path: `merchants[${merchantIndex}].items[${entryIndex}].itemId`,
        ...(owner
          ? {
              navigation: {
                kind: "registry" as const,
                selection: {
                  category: "npcs" as const,
                  id: owner.npcId
                }
              }
            }
          : {})
      });
    });
  });
  registry.quests.forEach((quest, questIndex) => {
    const navigation = {
      kind: "registry" as const,
      selection: {
        category: "npcs" as const,
        id: quest.questGiverId
      }
    };
    quest.acceptanceItemIds.forEach((candidate, itemIndex) => {
      if (candidate !== itemId) return;
      references.push({
        kind: "quest_acceptance",
        targetCategory: "items",
        targetId: itemId,
        ownerLabel: `Quest ${quest.questId} acceptance`,
        path: `quests[${questIndex}].acceptanceItemIds[${itemIndex}]`,
        navigation
      });
    });
    quest.revealItemRequirements.forEach((entry, itemIndex) => {
      if (entry.itemId !== itemId) return;
      references.push({
        kind: "quest_reveal",
        targetCategory: "items",
        targetId: itemId,
        ownerLabel: `Quest ${quest.questId} reveal requirement`,
        path: `quests[${questIndex}].revealItemRequirements[${itemIndex}].itemId`,
        navigation
      });
    });
    quest.rewardItems.forEach((entry, itemIndex) => {
      if (entry.itemId !== itemId) return;
      references.push({
        kind: "quest_reward",
        targetCategory: "items",
        targetId: itemId,
        ownerLabel: `Quest ${quest.questId} reward`,
        path: `quests[${questIndex}].rewardItems[${itemIndex}].itemId`,
        navigation
      });
    });
  });
  return references;
}

export function findMonsterReferences(
  monsterLairs: MonsterLairSnapshotV1 | undefined,
  monsterId: string
): RegistryContentReference[] {
  if (!monsterLairs) return [];
  const references: RegistryContentReference[] = [];
  monsterLairs.lairs.forEach((lair, lairIndex) => {
    lair.locations.forEach((location, locationIndex) => {
      location.populations.forEach((population, populationIndex) => {
        if (population.monsterId !== monsterId) return;
        const selection = {
          lairId: lair.lairId,
          locationId: location.locationId,
          populationId: population.populationId
        };
        references.push({
          kind: "monster_lair_population",
          targetCategory: "monsters",
          targetId: monsterId,
          ownerLabel:
            `${lair.lairId} / ${location.locationId} / ${population.populationId}`,
          path:
            `lairs[${lairIndex}].locations[${locationIndex}]` +
            `.populations[${populationIndex}].monsterId`,
          navigation: {
            kind: "monster-lair",
            zoneId: lair.zoneId,
            selection
          }
        });
      });
    });
  });
  return references;
}

export function rewriteItemReferences(
  registry: ContentRegistryV1,
  previousId: string,
  nextId: string
) {
  let count = 0;
  for (const table of registry.monsterLootTables) {
    for (const entry of table.entries) {
      if (entry.itemId !== previousId) continue;
      entry.itemId = nextId;
      count++;
    }
  }
  for (const merchant of registry.merchants) {
    for (const entry of merchant.items) {
      if (entry.itemId !== previousId) continue;
      entry.itemId = nextId;
      count++;
    }
  }
  for (const quest of registry.quests) {
    quest.acceptanceItemIds = quest.acceptanceItemIds.map((itemId) => {
      if (itemId !== previousId) return itemId;
      count++;
      return nextId;
    });
    for (const entry of quest.revealItemRequirements) {
      if (entry.itemId !== previousId) continue;
      entry.itemId = nextId;
      count++;
    }
    for (const entry of quest.rewardItems) {
      if (entry.itemId !== previousId) continue;
      entry.itemId = nextId;
      count++;
    }
  }
  return count;
}

export function rewriteMonsterLairReferences(
  monsterLairs: MonsterLairSnapshotV1 | undefined,
  previousId: string,
  nextId: string
) {
  let count = 0;
  if (!monsterLairs) return count;
  for (const lair of monsterLairs.lairs) {
    for (const location of lair.locations) {
      for (const population of location.populations) {
        if (population.monsterId !== previousId) continue;
        population.monsterId = nextId;
        count++;
      }
    }
  }
  return count;
}

function createDefaultEquipment(
  equipmentType: EquipmentType,
  weaponSkillType: TrainableWeaponSkillId | undefined
): EquipmentDefinition {
  const common = {
    equipmentType,
    requiredLevel: 1,
    attackPowerBonus: 0,
    defenseBonus: 0,
    skillBonuses: emptySkillBonuses()
  };
  if (equipmentType === "weapon") {
    if (
      !weaponSkillType ||
      !(TRAINABLE_WEAPON_SKILL_IDS as readonly TrainableWeaponSkillId[]).includes(
        weaponSkillType
      )
    ) {
      throw new Error("Weapons require a trainable weapon skill.");
    }
    return {
      ...common,
      allowedSlots: ["main_hand"],
      attackInterval: 1,
      attackRange: 1,
      weaponSkillType
    };
  }
  const slotByType = {
    helmet: "head",
    chest: "chest",
    legs: "legs",
    boots: "feet",
    shield: "off_hand"
  } as const;
  return {
    ...common,
    allowedSlots: [slotByType[equipmentType]],
    attackInterval: 0,
    attackRange: 0,
    weaponSkillType: ""
  };
}

function emptySkillBonuses(): SkillBonuses {
  return {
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
}
