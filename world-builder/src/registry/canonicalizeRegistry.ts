import type {
  ActionDialogueChoiceDefinition,
  ActionDialogueDefinition,
  ActionDialoguePageDefinition,
  ContentRegistryV1,
  DialogueChoiceDefinition,
  DialogueDefinition,
  DialoguePageDefinition,
  EquipmentDefinition,
  InformationDialogueDefinition,
  ItemDefinition,
  MerchantDefinition,
  MonsterDefinition,
  MonsterLootTableDefinition,
  NPCDefinition,
  QuestDefinition,
  QuestDialogueGroupDefinition,
  DialogueSetDefinition
} from "./types";

export function cloneContentRegistry(
  registry: ContentRegistryV1
): ContentRegistryV1 {
  return canonicalizeContentRegistry(structuredClone(registry));
}

export function canonicalizeContentRegistry(
  registry: ContentRegistryV1
): ContentRegistryV1 {
  return {
    schemaVersion: 1,
    npcs: registry.npcs.map(canonicalNpc).sort(by("npcId")),
    items: registry.items.map(canonicalItem).sort(by("itemId")),
    monsters: registry.monsters.map(canonicalMonster).sort(by("monsterId")),
    monsterLootTables: registry.monsterLootTables
      .map(canonicalLootTable)
      .sort(by("monsterId")),
    quests: registry.quests.map(canonicalQuest).sort(by("questId")),
    dialogues: registry.dialogues.map(canonicalDialogue).sort(by("id")),
    dialogueSets: registry.dialogueSets
      .map(canonicalDialogueSet)
      .sort(by("id")),
    questDialogueGroups: registry.questDialogueGroups
      .map(canonicalDialogueGroup)
      .sort(by("id")),
    informationDialogues: registry.informationDialogues
      .map(canonicalInformationDialogue)
      .sort(by("id")),
    actionDialogues: registry.actionDialogues
      .map(canonicalActionDialogue)
      .sort(by("id")),
    merchants: registry.merchants.map(canonicalMerchant).sort(by("id"))
  };
}

export function serializeContentRegistry(registry: ContentRegistryV1) {
  return `${JSON.stringify(canonicalizeContentRegistry(registry), null, 4)}\n`;
}

export function normalizeRegistryCollections(input: unknown): unknown {
  const value = structuredClone(input) as Record<string, unknown>;
  if (!isRecord(value)) {
    return value;
  }
  normalizeLegacyKeys(value);
  for (const key of [
    "npcs",
    "items",
    "monsters",
    "monsterLootTables",
    "quests",
    "dialogues",
    "dialogueSets",
    "questDialogueGroups",
    "informationDialogues",
    "actionDialogues",
    "merchants"
  ]) {
    if (value[key] === null) {
      value[key] = [];
    }
  }
  normalizeObjectArrays(value.quests, [
    "requirements",
    "revealItemRequirements",
    "acceptanceItemIds",
    "rewardItems"
  ]);
  normalizeObjectArrays(value.monsters, [
    "elementalResistances",
    "elementalWeaknesses"
  ]);
  normalizeObjectArrays(value.monsterLootTables, ["entries"]);
  normalizeObjectArrays(value.dialogues, ["pages"]);
  normalizeObjectArrays(value.informationDialogues, ["topics"]);
  normalizeObjectArrays(value.actionDialogues, ["pages"]);
  normalizeObjectArrays(value.merchants, ["items"]);
  normalizeObjectArrays(value.questDialogueGroups, ["lessonSetIds"]);
  normalizeObjectArrays(value.items, []);

  for (const item of arrayRecords(value.items)) {
    if (isRecord(item.equipment) && item.equipment.allowedSlots === null) {
      item.equipment.allowedSlots = [];
    }
  }
  for (const dialogue of arrayRecords(value.dialogues)) {
    normalizeObjectArrays(dialogue.pages, ["choices"]);
  }
  for (const dialogue of arrayRecords(value.actionDialogues)) {
    normalizeObjectArrays(dialogue.pages, ["choices"]);
  }
  return value;
}

function normalizeLegacyKeys(input: unknown) {
  if (Array.isArray(input)) {
    input.forEach(normalizeLegacyKeys);
    return;
  }
  if (!isRecord(input)) {
    return;
  }
  if ("targetID" in input && !("targetId" in input)) {
    input.targetId = input.targetID;
    delete input.targetID;
  }
  Object.values(input).forEach(normalizeLegacyKeys);
}

function canonicalNpc(npc: NPCDefinition): NPCDefinition {
  return {
    npcId: npc.npcId,
    name: npc.name,
    bodyRadius: npc.bodyRadius,
    interactionDistance: npc.interactionDistance,
    visualId: npc.visualId,
    interactionType: npc.interactionType,
    interactionContentId: npc.interactionContentId
  };
}

function canonicalItem(item: ItemDefinition): ItemDefinition {
  const canonical: ItemDefinition = {
    itemId: item.itemId,
    name: item.name,
    description: item.description,
    itemKind: item.itemKind
  };
  if (item.equipment) {
    canonical.equipment = canonicalEquipment(item.equipment);
  }
  if (item.consumable) {
    canonical.consumable = {
      healthRestoreAmount: item.consumable.healthRestoreAmount
    };
  }
  return canonical;
}

function canonicalEquipment(
  equipment: EquipmentDefinition
): EquipmentDefinition {
  return {
    equipmentType: equipment.equipmentType,
    requiredLevel: equipment.requiredLevel,
    allowedSlots: [...equipment.allowedSlots],
    attackPowerBonus: equipment.attackPowerBonus,
    defenseBonus: equipment.defenseBonus,
    attackInterval: equipment.attackInterval,
    attackRange: equipment.attackRange,
    weaponSkillType: equipment.weaponSkillType,
    skillBonuses: {
      running: equipment.skillBonuses.running,
      dodging: equipment.skillBonuses.dodging,
      blocking: equipment.skillBonuses.blocking,
      unarmedCombat: equipment.skillBonuses.unarmedCombat,
      axeFighting: equipment.skillBonuses.axeFighting,
      swordFighting: equipment.skillBonuses.swordFighting,
      clubFighting: equipment.skillBonuses.clubFighting,
      distanceFighting: equipment.skillBonuses.distanceFighting,
      shield: equipment.skillBonuses.shield,
      magic: equipment.skillBonuses.magic
    }
  };
}

function canonicalMonster(monster: MonsterDefinition): MonsterDefinition {
  return {
    monsterId: monster.monsterId,
    maxHp: monster.maxHp,
    experienceReward: monster.experienceReward,
    attackPower: monster.attackPower,
    attackInterval: monster.attackInterval,
    attackRange: monster.attackRange,
    movementSpeed: monster.movementSpeed,
    aggroRange: monster.aggroRange,
    chaseRange: monster.chaseRange,
    dodgeChance: monster.dodgeChance,
    blockChance: monster.blockChance,
    defense: monster.defense,
    hpRegen: monster.hpRegen,
    manaRegen: monster.manaRegen,
    elementalResistances: [...monster.elementalResistances],
    elementalWeaknesses: [...monster.elementalWeaknesses]
  };
}

function canonicalLootTable(
  table: MonsterLootTableDefinition
): MonsterLootTableDefinition {
  return {
    monsterId: table.monsterId,
    entries: table.entries.map((entry) => ({
      itemId: entry.itemId,
      dropChance: entry.dropChance,
      minQuantity: entry.minQuantity,
      maxQuantity: entry.maxQuantity
    }))
  };
}

function canonicalQuest(quest: QuestDefinition): QuestDefinition {
  return {
    questId: quest.questId,
    title: quest.title,
    description: quest.description,
    questGiverId: quest.questGiverId,
    requirements: quest.requirements.map((requirement) => ({
      requirementId: requirement.requirementId,
      type: requirement.type,
      targetId: requirement.targetId,
      requiredSkillId: requirement.requiredSkillId,
      requiredCount: requirement.requiredCount,
      text: requirement.text
    })),
    revealItemRequirements: quest.revealItemRequirements.map((requirement) => ({
      itemId: requirement.itemId,
      requiredQuantity: requirement.requiredQuantity,
      consumeOnAcceptance: requirement.consumeOnAcceptance
    })),
    acceptanceItemIds: [...quest.acceptanceItemIds],
    rewardExperience: quest.rewardExperience,
    rewardItems: quest.rewardItems.map((reward) => ({
      itemId: reward.itemId,
      quantity: reward.quantity
    })),
    rewardLearnedSkill: quest.rewardLearnedSkill
  };
}

function canonicalDialogue(dialogue: DialogueDefinition): DialogueDefinition {
  return {
    id: dialogue.id,
    speakerName: dialogue.speakerName,
    pages: dialogue.pages.map(canonicalDialoguePage)
  };
}

function canonicalDialoguePage(
  page: DialoguePageDefinition
): DialoguePageDefinition {
  return {
    text: page.text,
    allowBack: page.allowBack,
    taskStatus: page.taskStatus
      ? {
          title: page.taskStatus.title,
          description: page.taskStatus.description
        }
      : null,
    choices: page.choices.map(canonicalDialogueChoice)
  };
}

function canonicalDialogueChoice(
  choice: DialogueChoiceDefinition
): DialogueChoiceDefinition {
  return {
    choiceId: choice.choiceId,
    label: choice.label,
    action: choice.action
      ? {
          type: choice.action.type,
          questId: choice.action.questId,
          successPageIndex: choice.action.successPageIndex
        }
      : null,
    navigation: choice.navigation
      ? {
          questId: choice.navigation.questId,
          nextPageIndex: choice.navigation.nextPageIndex
        }
      : null
  };
}

function canonicalDialogueSet(
  set: DialogueSetDefinition
): DialogueSetDefinition {
  return {
    id: set.id,
    questId: set.questId,
    offerDialogueId: set.offerDialogueId,
    activeDialogueId: set.activeDialogueId,
    readyDialogueId: set.readyDialogueId,
    completedDialogueId: set.completedDialogueId
  };
}

function canonicalDialogueGroup(
  group: QuestDialogueGroupDefinition
): QuestDialogueGroupDefinition {
  return {
    id: group.id,
    questGiverId: group.questGiverId,
    lessonSetIds: [...group.lessonSetIds],
    offerDialogueId: group.offerDialogueId,
    allCompletedDialogueId: group.allCompletedDialogueId,
    unavailableDialogueId: group.unavailableDialogueId
  };
}

function canonicalInformationDialogue(
  dialogue: InformationDialogueDefinition
): InformationDialogueDefinition {
  return {
    id: dialogue.id,
    title: dialogue.title,
    introduction: dialogue.introduction,
    topics: dialogue.topics.map((topic) => ({
      topicId: topic.topicId,
      parentTopicId: topic.parentTopicId,
      label: topic.label,
      text: topic.text
    }))
  };
}

function canonicalActionDialogue(
  dialogue: ActionDialogueDefinition
): ActionDialogueDefinition {
  return {
    id: dialogue.id,
    speakerName: dialogue.speakerName,
    pages: dialogue.pages.map(canonicalActionPage)
  };
}

function canonicalActionPage(
  page: ActionDialoguePageDefinition
): ActionDialoguePageDefinition {
  return {
    text: page.text,
    allowBack: page.allowBack,
    choices: page.choices.map(canonicalActionChoice)
  };
}

function canonicalActionChoice(
  choice: ActionDialogueChoiceDefinition
): ActionDialogueChoiceDefinition {
  return {
    choiceId: choice.choiceId,
    label: choice.label,
    action: choice.action
      ? {
          actionId: choice.action.actionId,
          successPageIndex: choice.action.successPageIndex
        }
      : null,
    navigation: choice.navigation
      ? { nextPageIndex: choice.navigation.nextPageIndex }
      : null,
    closesConversation: choice.closesConversation
  };
}

function canonicalMerchant(merchant: MerchantDefinition): MerchantDefinition {
  return {
    id: merchant.id,
    greeting: merchant.greeting,
    items: merchant.items.map((item) => ({
      itemId: item.itemId,
      playerBuyPrice: item.playerBuyPrice,
      playerSellPrice: item.playerSellPrice
    }))
  };
}

function by<Key extends string>(key: Key) {
  return (
    left: Record<Key, string>,
    right: Record<Key, string>
  ) => left[key].localeCompare(right[key]);
}

function normalizeObjectArrays(input: unknown, keys: readonly string[]) {
  for (const entry of arrayRecords(input)) {
    for (const key of keys) {
      if (entry[key] === null) {
        entry[key] = [];
      }
    }
  }
}

function arrayRecords(input: unknown): Record<string, unknown>[] {
  return Array.isArray(input) ? input.filter(isRecord) : [];
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
