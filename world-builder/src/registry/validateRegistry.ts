import {
  DIALOGUE_ACTION_TYPES,
  ELEMENT_IDS,
  EQUIPMENT_SLOTS,
  EQUIPMENT_TYPES,
  ITEM_KINDS,
  NPC_ACTION_IDS,
  NPC_INTERACTION_TYPES,
  QUEST_REQUIREMENT_TYPES,
  SKILL_IDS,
  TRAINABLE_WEAPON_SKILL_IDS,
  WEAPON_SKILL_TYPES,
  type ContentRegistryV1,
  type RegistryValidationIssue
} from "./types";
import {
  canonicalizeContentRegistry,
  normalizeRegistryCollections
} from "./canonicalizeRegistry";

const IDENTIFIER = /^[a-z0-9]+(?:_[a-z0-9]+)*$/;
const SHORT_TEXT_BYTES = 128;
const LONG_TEXT_BYTES = 2048;
const MAX_PAGES = 16;
const MAX_CHOICES = 8;
const MAX_INFORMATION_TOPICS = 16;

export function validateAndCanonicalizeContentRegistry(
  input: unknown,
  expectedMembership?: ContentRegistryV1
): ContentRegistryV1 {
  const normalized = normalizeRegistryCollections(input);
  const issues = validateContentRegistry(normalized);
  if (issues.length > 0) {
    throw new Error(formatRegistryValidationError(issues));
  }
  const registry = canonicalizeContentRegistry(normalized as ContentRegistryV1);
  if (expectedMembership) {
    assertRegistryMembership(registry, expectedMembership);
  }
  return registry;
}

export function validateContentRegistry(
  input: unknown
): RegistryValidationIssue[] {
  const issues: RegistryValidationIssue[] = [];
  if (!isRecord(input)) {
    return [{ path: "registry", message: "Registry must be a JSON object." }];
  }
  if (input.schemaVersion !== 1) {
    issue(issues, "schemaVersion", "Schema version must be 1.");
  }

  const collections = [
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
  ] as const;
  for (const key of collections) {
    if (!Array.isArray(input[key])) {
      issue(issues, key, `${key} must be an array.`);
    }
  }
  if (issues.length > 0) {
    return issues;
  }

  const registry = input as unknown as ContentRegistryV1;
  const npcIds = validateTopLevelIds(
    registry.npcs,
    "npcs",
    "npcId",
    issues
  );
  const itemIds = validateTopLevelIds(
    registry.items,
    "items",
    "itemId",
    issues
  );
  const monsterIds = validateTopLevelIds(
    registry.monsters,
    "monsters",
    "monsterId",
    issues
  );
  const lootMonsterIds = validateTopLevelIds(
    registry.monsterLootTables,
    "monsterLootTables",
    "monsterId",
    issues
  );
  const questIds = validateTopLevelIds(
    registry.quests,
    "quests",
    "questId",
    issues
  );
  const dialogueIds = validateTopLevelIds(
    registry.dialogues,
    "dialogues",
    "id",
    issues
  );
  const setIds = validateTopLevelIds(
    registry.dialogueSets,
    "dialogueSets",
    "id",
    issues
  );
  const groupIds = validateTopLevelIds(
    registry.questDialogueGroups,
    "questDialogueGroups",
    "id",
    issues
  );
  const informationIds = validateTopLevelIds(
    registry.informationDialogues,
    "informationDialogues",
    "id",
    issues
  );
  const actionIds = validateTopLevelIds(
    registry.actionDialogues,
    "actionDialogues",
    "id",
    issues
  );
  const merchantIds = validateTopLevelIds(
    registry.merchants,
    "merchants",
    "id",
    issues
  );
  if (
    collections.some((key) =>
      (registry[key] as readonly unknown[]).some((entry) => !isRecord(entry))
    )
  ) {
    return issues;
  }

  validateNpcs(registry, issues, groupIds, informationIds, actionIds, merchantIds);
  validateItems(registry, issues);
  validateMonsters(registry, issues);
  validateLoot(registry, issues, monsterIds, itemIds, lootMonsterIds);
  validateQuests(registry, issues, npcIds, itemIds);
  validateDialogues(registry, issues, questIds);
  validateDialogueGraph(registry, issues, npcIds, questIds, dialogueIds, setIds);
  validateInformationDialogues(registry, issues);
  validateActionDialogues(registry, issues);
  validateMerchants(registry, issues, itemIds);
  validateOwnership(registry, issues);
  return issues;
}

export function assertRegistryMembership(
  registry: ContentRegistryV1,
  baseline: ContentRegistryV1
) {
  const checks: Array<
    [
      string,
      readonly Record<string, unknown>[],
      readonly Record<string, unknown>[],
      string
    ]
  > = [
    ["NPC", registry.npcs, baseline.npcs, "npcId"],
    ["item", registry.items, baseline.items, "itemId"],
    ["monster", registry.monsters, baseline.monsters, "monsterId"],
    [
      "monster loot table",
      registry.monsterLootTables,
      baseline.monsterLootTables,
      "monsterId"
    ],
    ["quest", registry.quests, baseline.quests, "questId"],
    ["dialogue", registry.dialogues, baseline.dialogues, "id"],
    ["dialogue set", registry.dialogueSets, baseline.dialogueSets, "id"],
    [
      "dialogue group",
      registry.questDialogueGroups,
      baseline.questDialogueGroups,
      "id"
    ],
    [
      "information dialogue",
      registry.informationDialogues,
      baseline.informationDialogues,
      "id"
    ],
    ["action dialogue", registry.actionDialogues, baseline.actionDialogues, "id"],
    ["merchant", registry.merchants, baseline.merchants, "id"]
  ];
  for (const [label, next, original, idKey] of checks) {
    const nextIds = next.map((entry) => String(entry[idKey])).sort();
    const originalIds = original.map((entry) => String(entry[idKey])).sort();
    if (JSON.stringify(nextIds) !== JSON.stringify(originalIds)) {
      throw new Error(
        `Saved registry must preserve the existing ${label} membership.`
      );
    }
  }

  const originalNpcs = new Map(
    baseline.npcs.map((npc) => [npc.npcId, npc] as const)
  );
  for (const npc of registry.npcs) {
    const original = originalNpcs.get(npc.npcId)!;
    if (
      npc.interactionType !== original.interactionType ||
      npc.interactionContentId !== original.interactionContentId
    ) {
      throw new Error(
        `NPC "${npc.npcId}" cannot change its interaction binding.`
      );
    }
  }
  const originalItems = new Map(
    baseline.items.map((item) => [item.itemId, item] as const)
  );
  for (const item of registry.items) {
    if (item.itemKind !== originalItems.get(item.itemId)!.itemKind) {
      throw new Error(`Item "${item.itemId}" cannot change its item kind.`);
    }
  }
  const originalQuests = new Map(
    baseline.quests.map((quest) => [quest.questId, quest] as const)
  );
  for (const quest of registry.quests) {
    if (quest.questGiverId !== originalQuests.get(quest.questId)!.questGiverId) {
      throw new Error(`Quest "${quest.questId}" cannot change its giver.`);
    }
  }
}

export function formatRegistryValidationError(
  issues: readonly RegistryValidationIssue[]
) {
  const first = issues[0];
  const remaining = issues.length - 1;
  return `Registry validation failed at ${first.path}: ${first.message}${
    remaining > 0 ? ` (${remaining} more ${remaining === 1 ? "issue" : "issues"})` : ""
  }`;
}

function validateNpcs(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[],
  groupIds: Set<string>,
  informationIds: Set<string>,
  actionIds: Set<string>,
  merchantIds: Set<string>
) {
  registry.npcs.forEach((npc, index) => {
    const path = `npcs[${index}]`;
    const owner = `npcs:${readString(npc, "npcId")}`;
    requiredText(issues, `${path}.name`, npc.name, SHORT_TEXT_BYTES, owner);
    positiveNumber(issues, `${path}.bodyRadius`, npc.bodyRadius, owner);
    positiveNumber(
      issues,
      `${path}.interactionDistance`,
      npc.interactionDistance,
      owner
    );
    identifier(issues, `${path}.visualId`, npc.visualId, owner);
    enumValue(
      issues,
      `${path}.interactionType`,
      npc.interactionType,
      NPC_INTERACTION_TYPES,
      owner
    );
    identifier(
      issues,
      `${path}.interactionContentId`,
      npc.interactionContentId,
      owner
    );
    const targets: Record<string, Set<string>> = {
      quest_dialogue: groupIds,
      information_dialogue: informationIds,
      action_dialogue: actionIds,
      merchant: merchantIds
    };
    const target = targets[npc.interactionType];
    if (target && !target.has(npc.interactionContentId)) {
      issue(
        issues,
        `${path}.interactionContentId`,
        `References missing ${npc.interactionType} content "${npc.interactionContentId}".`,
        owner
      );
    }
  });
}

function validateItems(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[]
) {
  registry.items.forEach((item, index) => {
    const path = `items[${index}]`;
    const owner = `items:${readString(item, "itemId")}`;
    requiredText(issues, `${path}.name`, item.name, SHORT_TEXT_BYTES, owner);
    requiredText(
      issues,
      `${path}.description`,
      item.description,
      LONG_TEXT_BYTES,
      owner
    );
    enumValue(issues, `${path}.itemKind`, item.itemKind, ITEM_KINDS, owner);
    if (item.itemKind === "equipment") {
      if (!isRecord(item.equipment) || item.consumable !== undefined) {
        issue(
          issues,
          path,
          "Equipment items require only an equipment definition.",
          owner
        );
        return;
      }
      const equipment = item.equipment;
      enumValue(
        issues,
        `${path}.equipment.equipmentType`,
        equipment.equipmentType,
        EQUIPMENT_TYPES,
        owner
      );
      positiveInteger(
        issues,
        `${path}.equipment.requiredLevel`,
        equipment.requiredLevel,
        owner
      );
      if (!Array.isArray(equipment.allowedSlots)) {
        issue(
          issues,
          `${path}.equipment.allowedSlots`,
          "Allowed slots must be an array.",
          owner
        );
      } else {
        uniqueStrings(
          issues,
          `${path}.equipment.allowedSlots`,
          equipment.allowedSlots,
          owner
        );
        equipment.allowedSlots.forEach((slot, slotIndex) =>
          enumValue(
            issues,
            `${path}.equipment.allowedSlots[${slotIndex}]`,
            slot,
            EQUIPMENT_SLOTS,
            owner
          )
        );
      }
      nonNegativeInteger(
        issues,
        `${path}.equipment.attackPowerBonus`,
        equipment.attackPowerBonus,
        owner
      );
      nonNegativeInteger(
        issues,
        `${path}.equipment.defenseBonus`,
        equipment.defenseBonus,
        owner
      );
      nonNegativeNumber(
        issues,
        `${path}.equipment.attackInterval`,
        equipment.attackInterval,
        owner
      );
      nonNegativeNumber(
        issues,
        `${path}.equipment.attackRange`,
        equipment.attackRange,
        owner
      );
      if (
        equipment.weaponSkillType !== "" &&
        !(WEAPON_SKILL_TYPES as readonly unknown[]).includes(
          equipment.weaponSkillType
        )
      ) {
        issue(
          issues,
          `${path}.equipment.weaponSkillType`,
          "Weapon skill type is unsupported.",
          owner
        );
      }
      validateSkillBonuses(equipment.skillBonuses, `${path}.equipment`, issues, owner);
      validateEquipmentSemantics(equipment, path, issues, owner);
    } else if (item.itemKind === "consumable") {
      if (!isRecord(item.consumable) || item.equipment !== undefined) {
        issue(
          issues,
          path,
          "Consumable items require only a consumable definition.",
          owner
        );
      } else {
        positiveInteger(
          issues,
          `${path}.consumable.healthRestoreAmount`,
          item.consumable.healthRestoreAmount,
          owner
        );
      }
    } else if (
      item.itemKind === "ingredient" &&
      (item.equipment !== undefined || item.consumable !== undefined)
    ) {
      issue(
        issues,
        path,
        "Ingredient items cannot contain equipment or consumable data.",
        owner
      );
    }
  });
}

function validateMonsters(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[]
) {
  registry.monsters.forEach((monster, index) => {
    const path = `monsters[${index}]`;
    const owner = `monsters:${readString(monster, "monsterId")}`;
    positiveInteger(issues, `${path}.maxHp`, monster.maxHp, owner);
    nonNegativeInteger(
      issues,
      `${path}.experienceReward`,
      monster.experienceReward,
      owner
    );
    nonNegativeInteger(issues, `${path}.attackPower`, monster.attackPower, owner);
    positiveNumber(
      issues,
      `${path}.attackInterval`,
      monster.attackInterval,
      owner
    );
    positiveNumber(issues, `${path}.attackRange`, monster.attackRange, owner);
    positiveNumber(
      issues,
      `${path}.movementSpeed`,
      monster.movementSpeed,
      owner
    );
    positiveNumber(issues, `${path}.aggroRange`, monster.aggroRange, owner);
    positiveNumber(issues, `${path}.chaseRange`, monster.chaseRange, owner);
    probability(issues, `${path}.dodgeChance`, monster.dodgeChance, owner, true);
    probability(issues, `${path}.blockChance`, monster.blockChance, owner, true);
    nonNegativeInteger(issues, `${path}.defense`, monster.defense, owner);
    nonNegativeNumber(issues, `${path}.hpRegen`, monster.hpRegen, owner);
    nonNegativeNumber(issues, `${path}.manaRegen`, monster.manaRegen, owner);
    for (const key of [
      "elementalResistances",
      "elementalWeaknesses"
    ] as const) {
      const values = monster[key];
      if (!Array.isArray(values)) {
        issue(issues, `${path}.${key}`, `${key} must be an array.`, owner);
        continue;
      }
      uniqueStrings(issues, `${path}.${key}`, values, owner);
      values.forEach((value, valueIndex) =>
        enumValue(
          issues,
          `${path}.${key}[${valueIndex}]`,
          value,
          ELEMENT_IDS,
          owner
        )
      );
    }
    if (
      Array.isArray(monster.elementalResistances) &&
      Array.isArray(monster.elementalWeaknesses)
    ) {
      const resistance = new Set(monster.elementalResistances);
      const overlap = monster.elementalWeaknesses.find((value) =>
        resistance.has(value)
      );
      if (overlap) {
        issue(
          issues,
          path,
          `Element "${overlap}" cannot be both a resistance and weakness.`,
          owner
        );
      }
    }
    if (
      typeof monster.chaseRange === "number" &&
      typeof monster.aggroRange === "number" &&
      monster.chaseRange < monster.aggroRange
    ) {
      issue(
        issues,
        `${path}.chaseRange`,
        "Chase range cannot be smaller than aggro range.",
        owner
      );
    }
  });
}

function validateLoot(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[],
  monsterIds: Set<string>,
  itemIds: Set<string>,
  lootMonsterIds: Set<string>
) {
  for (const monsterId of monsterIds) {
    if (!lootMonsterIds.has(monsterId)) {
      issue(
        issues,
        "monsterLootTables",
        `Monster "${monsterId}" has no loot table.`,
        `monsters:${monsterId}`
      );
    }
  }
  registry.monsterLootTables.forEach((table, index) => {
    const path = `monsterLootTables[${index}]`;
    const owner = `monsters:${readString(table, "monsterId")}`;
    if (!monsterIds.has(table.monsterId)) {
      issue(issues, `${path}.monsterId`, "References a missing monster.", owner);
    }
    if (!Array.isArray(table.entries)) {
      issue(issues, `${path}.entries`, "Loot entries must be an array.", owner);
      return;
    }
    const seen = new Set<string>();
    table.entries.forEach((entry, entryIndex) => {
      const entryPath = `${path}.entries[${entryIndex}]`;
      if (!isRecord(entry)) {
        issue(issues, entryPath, "Loot entry must be an object.", owner);
        return;
      }
      identifier(issues, `${entryPath}.itemId`, entry.itemId, owner);
      if (!itemIds.has(entry.itemId)) {
        issue(issues, `${entryPath}.itemId`, "References a missing item.", owner);
      }
      if (seen.has(entry.itemId)) {
        issue(issues, `${entryPath}.itemId`, "Loot item is duplicated.", owner);
      }
      seen.add(entry.itemId);
      probability(
        issues,
        `${entryPath}.dropChance`,
        entry.dropChance,
        owner
      );
      positiveInteger(
        issues,
        `${entryPath}.minQuantity`,
        entry.minQuantity,
        owner
      );
      positiveInteger(
        issues,
        `${entryPath}.maxQuantity`,
        entry.maxQuantity,
        owner
      );
      if (entry.maxQuantity < entry.minQuantity) {
        issue(
          issues,
          `${entryPath}.maxQuantity`,
          "Maximum quantity cannot be smaller than minimum quantity.",
          owner
        );
      }
    });
  });
}

function validateQuests(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[],
  npcIds: Set<string>,
  itemIds: Set<string>
) {
  registry.quests.forEach((quest, index) => {
    const path = `quests[${index}]`;
    const owner = `npcs:${readString(quest, "questGiverId")}`;
    requiredText(issues, `${path}.title`, quest.title, SHORT_TEXT_BYTES, owner);
    requiredText(
      issues,
      `${path}.description`,
      quest.description,
      LONG_TEXT_BYTES,
      owner
    );
    identifier(issues, `${path}.questGiverId`, quest.questGiverId, owner);
    if (!npcIds.has(quest.questGiverId)) {
      issue(issues, `${path}.questGiverId`, "References a missing NPC.", owner);
    }
    nonNegativeInteger(
      issues,
      `${path}.rewardExperience`,
      quest.rewardExperience,
      owner
    );
    if (
      quest.rewardLearnedSkill !== "" &&
      !(SKILL_IDS as readonly unknown[]).includes(quest.rewardLearnedSkill)
    ) {
      issue(
        issues,
        `${path}.rewardLearnedSkill`,
        "Reward skill is unsupported.",
        owner
      );
    }
    if (!Array.isArray(quest.requirements) || quest.requirements.length === 0) {
      issue(issues, `${path}.requirements`, "Quest requires at least one requirement.", owner);
    } else {
      const ids = new Set<string>();
      let returnCount = 0;
      quest.requirements.forEach((requirement, requirementIndex) => {
        const requirementPath = `${path}.requirements[${requirementIndex}]`;
        if (!isRecord(requirement)) {
          issue(
            issues,
            requirementPath,
            "Quest requirement must be an object.",
            owner
          );
          return;
        }
        identifier(
          issues,
          `${requirementPath}.requirementId`,
          requirement.requirementId,
          owner
        );
        if (ids.has(requirement.requirementId)) {
          issue(
            issues,
            `${requirementPath}.requirementId`,
            "Requirement ID is duplicated.",
            owner
          );
        }
        ids.add(requirement.requirementId);
        enumValue(
          issues,
          `${requirementPath}.type`,
          requirement.type,
          QUEST_REQUIREMENT_TYPES,
          owner
        );
        positiveInteger(
          issues,
          `${requirementPath}.requiredCount`,
          requirement.requiredCount,
          owner
        );
        requiredText(
          issues,
          `${requirementPath}.text`,
          requirement.text,
          LONG_TEXT_BYTES,
          owner
        );
        if (
          requirement.type === "talk_to_npc" ||
          requirement.type === "return_to_quest_giver"
        ) {
          identifier(
            issues,
            `${requirementPath}.targetId`,
            requirement.targetId,
            owner
          );
          if (!npcIds.has(requirement.targetId)) {
            issue(
              issues,
              `${requirementPath}.targetId`,
              "References a missing NPC.",
              owner
            );
          }
          if (requirement.requiredSkillId !== "") {
            issue(
              issues,
              `${requirementPath}.requiredSkillId`,
              "NPC requirements cannot have a skill qualifier.",
              owner
            );
          }
          if (requirement.type === "return_to_quest_giver") {
            returnCount++;
            if (requirementIndex !== quest.requirements.length - 1) {
              issue(
                issues,
                requirementPath,
                "Return-to-giver requirement must be final.",
                owner
              );
            }
            if (requirement.targetId !== quest.questGiverId) {
              issue(
                issues,
                `${requirementPath}.targetId`,
                "Return requirement must target the quest giver.",
                owner
              );
            }
          }
        } else if (
          requirement.type === "weapon_hits" ||
          requirement.type === "monster_kills"
        ) {
          if (requirement.targetId !== "") {
            issue(
              issues,
              `${requirementPath}.targetId`,
              "Combat requirements cannot have an NPC target.",
              owner
            );
          }
          if (
            !(TRAINABLE_WEAPON_SKILL_IDS as readonly unknown[]).includes(
              requirement.requiredSkillId
            )
          ) {
            issue(
              issues,
              `${requirementPath}.requiredSkillId`,
              "Combat requirement needs a trainable weapon skill.",
              owner
            );
          }
        } else if (
          requirement.targetId !== "" ||
          requirement.requiredSkillId !== ""
        ) {
          issue(
            issues,
            requirementPath,
            "This requirement type cannot have target or skill qualifiers.",
            owner
          );
        }
      });
      if (returnCount > 1) {
        issue(
          issues,
          `${path}.requirements`,
          "Quest cannot contain multiple return requirements.",
          owner
        );
      }
    }
    validateQuestItemArrays(quest, path, owner, itemIds, issues);
  });
}

function validateDialogues(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[],
  questIds: Set<string>
) {
  registry.dialogues.forEach((dialogue, index) => {
    const path = `dialogues[${index}]`;
    requiredText(
      issues,
      `${path}.speakerName`,
      dialogue.speakerName,
      SHORT_TEXT_BYTES
    );
    validatePages(
      dialogue.pages,
      path,
      issues,
      questIds,
      false
    );
  });
}

function validateDialogueGraph(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[],
  npcIds: Set<string>,
  questIds: Set<string>,
  dialogueIds: Set<string>,
  setIds: Set<string>
) {
  const questById = new Map(
    registry.quests.map((quest) => [quest.questId, quest] as const)
  );
  const setById = new Map(
    registry.dialogueSets.map((set) => [set.id, set] as const)
  );
  registry.dialogueSets.forEach((set, index) => {
    const path = `dialogueSets[${index}]`;
    if (!questIds.has(set.questId)) {
      issue(issues, `${path}.questId`, "References a missing quest.");
    }
    for (const key of [
      "offerDialogueId",
      "activeDialogueId",
      "readyDialogueId",
      "completedDialogueId"
    ] as const) {
      identifier(issues, `${path}.${key}`, set[key]);
      if (!dialogueIds.has(set[key])) {
        issue(issues, `${path}.${key}`, "References a missing dialogue.");
      }
    }
  });

  const ownedSets = new Map<string, string>();
  registry.questDialogueGroups.forEach((group, index) => {
    const path = `questDialogueGroups[${index}]`;
    const owner = `npcs:${readString(group, "questGiverId")}`;
    if (!npcIds.has(group.questGiverId)) {
      issue(issues, `${path}.questGiverId`, "References a missing NPC.", owner);
    }
    if (!Array.isArray(group.lessonSetIds) || group.lessonSetIds.length === 0) {
      issue(issues, `${path}.lessonSetIds`, "Dialogue group needs at least one lesson.", owner);
    } else {
      uniqueStrings(issues, `${path}.lessonSetIds`, group.lessonSetIds, owner);
      group.lessonSetIds.forEach((setId, setIndex) => {
        if (!setIds.has(setId)) {
          issue(
            issues,
            `${path}.lessonSetIds[${setIndex}]`,
            "References a missing dialogue set.",
            owner
          );
          return;
        }
        const prior = ownedSets.get(setId);
        if (prior && prior !== group.id) {
          issue(
            issues,
            `${path}.lessonSetIds[${setIndex}]`,
            `Dialogue set is already owned by group "${prior}".`,
            owner
          );
        }
        ownedSets.set(setId, group.id);
        const set = setById.get(setId);
        const quest = set ? questById.get(set.questId) : undefined;
        if (quest && quest.questGiverId !== group.questGiverId) {
          issue(
            issues,
            `${path}.lessonSetIds[${setIndex}]`,
            "Lesson quest belongs to another giver.",
            owner
          );
        }
        if (set && set.offerDialogueId !== group.offerDialogueId) {
          issue(
            issues,
            `${path}.lessonSetIds[${setIndex}]`,
            "Lesson must share its group's offer dialogue.",
            owner
          );
        }
      });
    }
    for (const key of [
      "offerDialogueId",
      "allCompletedDialogueId"
    ] as const) {
      if (!dialogueIds.has(group[key])) {
        issue(issues, `${path}.${key}`, "References a missing dialogue.", owner);
      }
    }
    if (
      group.unavailableDialogueId !== "" &&
      !dialogueIds.has(group.unavailableDialogueId)
    ) {
      issue(
        issues,
        `${path}.unavailableDialogueId`,
        "References a missing dialogue.",
        owner
      );
    }
  });
  for (const set of registry.dialogueSets) {
    if (!ownedSets.has(set.id)) {
      issue(
        issues,
        "dialogueSets",
        `Dialogue set "${set.id}" is not owned by a quest-giver group.`
      );
    }
  }
}

function validateInformationDialogues(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[]
) {
  registry.informationDialogues.forEach((dialogue, index) => {
    const path = `informationDialogues[${index}]`;
    requiredText(issues, `${path}.title`, dialogue.title, SHORT_TEXT_BYTES);
    requiredText(
      issues,
      `${path}.introduction`,
      dialogue.introduction,
      LONG_TEXT_BYTES
    );
    if (
      !Array.isArray(dialogue.topics) ||
      dialogue.topics.length === 0 ||
      dialogue.topics.length > MAX_INFORMATION_TOPICS
    ) {
      issue(
        issues,
        `${path}.topics`,
        `Information dialogue requires 1–${MAX_INFORMATION_TOPICS} topics.`
      );
      return;
    }
    const seen = new Map<string, string>();
    dialogue.topics.forEach((topic, topicIndex) => {
      const topicPath = `${path}.topics[${topicIndex}]`;
      if (!isRecord(topic)) {
        issue(issues, topicPath, "Information topic must be an object.");
        return;
      }
      identifier(issues, `${topicPath}.topicId`, topic.topicId);
      if (seen.has(topic.topicId)) {
        issue(issues, `${topicPath}.topicId`, "Topic ID is duplicated.");
      }
      if (topic.parentTopicId !== "") {
        if (!seen.has(topic.parentTopicId)) {
          issue(
            issues,
            `${topicPath}.parentTopicId`,
            "Parent must be an earlier topic."
          );
        } else if (seen.get(topic.parentTopicId) !== "") {
          issue(
            issues,
            `${topicPath}.parentTopicId`,
            "Topic hierarchy is limited to one child level."
          );
        }
      }
      seen.set(topic.topicId, topic.parentTopicId);
      requiredText(issues, `${topicPath}.label`, topic.label, SHORT_TEXT_BYTES);
      requiredText(issues, `${topicPath}.text`, topic.text, LONG_TEXT_BYTES);
    });
  });
}

function validateActionDialogues(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[]
) {
  registry.actionDialogues.forEach((dialogue, index) => {
    const path = `actionDialogues[${index}]`;
    requiredText(
      issues,
      `${path}.speakerName`,
      dialogue.speakerName,
      SHORT_TEXT_BYTES
    );
    validatePages(dialogue.pages, path, issues, new Set(), true);
  });
}

function validateMerchants(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[],
  itemIds: Set<string>
) {
  registry.merchants.forEach((merchant, index) => {
    const path = `merchants[${index}]`;
    requiredText(
      issues,
      `${path}.greeting`,
      merchant.greeting,
      LONG_TEXT_BYTES
    );
    if (!Array.isArray(merchant.items) || merchant.items.length === 0) {
      issue(issues, `${path}.items`, "Merchant requires at least one item.");
      return;
    }
    const seen = new Set<string>();
    merchant.items.forEach((item, itemIndex) => {
      const itemPath = `${path}.items[${itemIndex}]`;
      if (!isRecord(item)) {
        issue(issues, itemPath, "Merchant item must be an object.");
        return;
      }
      if (!itemIds.has(item.itemId)) {
        issue(issues, `${itemPath}.itemId`, "References a missing item.");
      }
      if (seen.has(item.itemId)) {
        issue(issues, `${itemPath}.itemId`, "Merchant item is duplicated.");
      }
      seen.add(item.itemId);
      if (item.playerBuyPrice === null && item.playerSellPrice === null) {
        issue(
          issues,
          itemPath,
          "Merchant item requires a buy or sell price."
        );
      }
      nullablePositiveInteger(
        issues,
        `${itemPath}.playerBuyPrice`,
        item.playerBuyPrice
      );
      nullablePositiveInteger(
        issues,
        `${itemPath}.playerSellPrice`,
        item.playerSellPrice
      );
    });
  });
}

function validateOwnership(
  registry: ContentRegistryV1,
  issues: RegistryValidationIssue[]
) {
  const owners = new Map<string, string>();
  const claim = (kind: string, id: string, owner: string) => {
    const key = `${kind}:${id}`;
    const prior = owners.get(key);
    if (prior && prior !== owner) {
      issue(
        issues,
        kind,
        `${kind} "${id}" is owned by both "${prior}" and "${owner}".`,
        owner
      );
    } else {
      owners.set(key, owner);
    }
  };
  const setById = new Map(
    registry.dialogueSets.map((set) => [set.id, set] as const)
  );
  const groupById = new Map(
    registry.questDialogueGroups.map((group) => [group.id, group] as const)
  );
  for (const npc of registry.npcs) {
    const owner = `npcs:${npc.npcId}`;
    if (npc.interactionType === "quest_dialogue") {
      const group = groupById.get(npc.interactionContentId);
      if (!group) continue;
      claim("questDialogueGroups", group.id, owner);
      claim("dialogues", group.offerDialogueId, owner);
      claim("dialogues", group.allCompletedDialogueId, owner);
      if (group.unavailableDialogueId) {
        claim("dialogues", group.unavailableDialogueId, owner);
      }
      for (const setId of group.lessonSetIds) {
        const set = setById.get(setId);
        if (!set) continue;
        claim("dialogueSets", set.id, owner);
        claim("quests", set.questId, owner);
        claim("dialogues", set.offerDialogueId, owner);
        claim("dialogues", set.activeDialogueId, owner);
        claim("dialogues", set.readyDialogueId, owner);
        claim("dialogues", set.completedDialogueId, owner);
      }
    } else {
      const kind: Record<string, string> = {
        information_dialogue: "informationDialogues",
        action_dialogue: "actionDialogues",
        merchant: "merchants"
      };
      claim(kind[npc.interactionType], npc.interactionContentId, owner);
    }
  }
  const orphanChecks: Array<[string, readonly string[]]> = [
    ["quests", registry.quests.map((entry) => entry.questId)],
    ["dialogues", registry.dialogues.map((entry) => entry.id)],
    ["dialogueSets", registry.dialogueSets.map((entry) => entry.id)],
    [
      "questDialogueGroups",
      registry.questDialogueGroups.map((entry) => entry.id)
    ],
    [
      "informationDialogues",
      registry.informationDialogues.map((entry) => entry.id)
    ],
    ["actionDialogues", registry.actionDialogues.map((entry) => entry.id)],
    ["merchants", registry.merchants.map((entry) => entry.id)]
  ];
  for (const [kind, ids] of orphanChecks) {
    for (const id of ids) {
      if (!owners.has(`${kind}:${id}`)) {
        issue(issues, kind, `${kind} "${id}" has no owning NPC.`);
      }
    }
  }
}

function validatePages(
  pages: unknown,
  path: string,
  issues: RegistryValidationIssue[],
  questIds: Set<string>,
  actionDialogue: boolean
) {
  if (
    !Array.isArray(pages) ||
    pages.length === 0 ||
    pages.length > MAX_PAGES
  ) {
    issue(issues, `${path}.pages`, `Dialogue requires 1–${MAX_PAGES} pages.`);
    return;
  }
  const choiceIds = new Set<string>();
  pages.forEach((rawPage, pageIndex) => {
    const pagePath = `${path}.pages[${pageIndex}]`;
    if (!isRecord(rawPage)) {
      issue(issues, pagePath, "Dialogue page must be an object.");
      return;
    }
    requiredText(issues, `${pagePath}.text`, rawPage.text, LONG_TEXT_BYTES);
    if (
      rawPage.allowBack !== null &&
      typeof rawPage.allowBack !== "boolean"
    ) {
      issue(issues, `${pagePath}.allowBack`, "Allow Back must be boolean or null.");
    }
    if (
      !Array.isArray(rawPage.choices) ||
      rawPage.choices.length > MAX_CHOICES
    ) {
      issue(
        issues,
        `${pagePath}.choices`,
        `Page may contain at most ${MAX_CHOICES} choices.`
      );
      return;
    }
    if (!actionDialogue && rawPage.taskStatus !== null) {
      if (!isRecord(rawPage.taskStatus)) {
        issue(issues, `${pagePath}.taskStatus`, "Task status must be an object or null.");
      } else {
        requiredText(
          issues,
          `${pagePath}.taskStatus.title`,
          rawPage.taskStatus.title,
          SHORT_TEXT_BYTES
        );
        requiredText(
          issues,
          `${pagePath}.taskStatus.description`,
          rawPage.taskStatus.description,
          LONG_TEXT_BYTES
        );
      }
    }
    rawPage.choices.forEach((rawChoice, choiceIndex) => {
      const choicePath = `${pagePath}.choices[${choiceIndex}]`;
      if (!isRecord(rawChoice)) {
        issue(issues, choicePath, "Dialogue choice must be an object.");
        return;
      }
      identifier(issues, `${choicePath}.choiceId`, rawChoice.choiceId);
      if (typeof rawChoice.choiceId === "string") {
        if (choiceIds.has(rawChoice.choiceId)) {
          issue(issues, `${choicePath}.choiceId`, "Choice ID is duplicated.");
        }
        choiceIds.add(rawChoice.choiceId);
      }
      requiredText(
        issues,
        `${choicePath}.label`,
        rawChoice.label,
        SHORT_TEXT_BYTES
      );
      const hasAction = isRecord(rawChoice.action);
      const hasNavigation = isRecord(rawChoice.navigation);
      const closes =
        actionDialogue && rawChoice.closesConversation === true;
      if (
        Number(hasAction) + Number(hasNavigation) + Number(closes) !==
        1
      ) {
        issue(
          issues,
          choicePath,
          actionDialogue
            ? "Choice needs exactly one action, navigation, or close semantic."
            : "Choice needs exactly one action or navigation."
        );
      }
      if (hasAction) {
        if (actionDialogue) {
          enumValue(
            issues,
            `${choicePath}.action.actionId`,
            rawChoice.action.actionId,
            NPC_ACTION_IDS
          );
        } else {
          enumValue(
            issues,
            `${choicePath}.action.type`,
            rawChoice.action.type,
            DIALOGUE_ACTION_TYPES
          );
          if (
            typeof rawChoice.action.questId !== "string" ||
            !questIds.has(rawChoice.action.questId)
          ) {
            issue(
              issues,
              `${choicePath}.action.questId`,
              "References a missing quest."
            );
          }
        }
        nullablePageIndex(
          issues,
          `${choicePath}.action.successPageIndex`,
          rawChoice.action.successPageIndex,
          pages.length
        );
      }
      if (hasNavigation) {
        if (
          !actionDialogue &&
          (typeof rawChoice.navigation.questId !== "string" ||
            !questIds.has(rawChoice.navigation.questId))
        ) {
          issue(
            issues,
            `${choicePath}.navigation.questId`,
            "References a missing quest."
          );
        }
        pageIndexValue(
          issues,
          `${choicePath}.navigation.nextPageIndex`,
          rawChoice.navigation.nextPageIndex,
          pages.length
        );
      }
      if (
        actionDialogue &&
        typeof rawChoice.closesConversation !== "boolean"
      ) {
        issue(
          issues,
          `${choicePath}.closesConversation`,
          "Close semantic flag must be boolean."
        );
      }
    });
  });
}

function validateQuestItemArrays(
  quest: ContentRegistryV1["quests"][number],
  path: string,
  owner: string,
  itemIds: Set<string>,
  issues: RegistryValidationIssue[]
) {
  const acceptance = Array.isArray(quest.acceptanceItemIds)
    ? quest.acceptanceItemIds
    : [];
  uniqueStrings(issues, `${path}.acceptanceItemIds`, acceptance, owner);
  acceptance.forEach((itemId, index) => {
    if (!itemIds.has(itemId)) {
      issue(
        issues,
        `${path}.acceptanceItemIds[${index}]`,
        "References a missing item.",
        owner
      );
    }
  });
  const revealIds = new Set<string>();
  for (const [index, requirement] of (
    Array.isArray(quest.revealItemRequirements)
      ? quest.revealItemRequirements
      : []
  ).entries()) {
    const itemPath = `${path}.revealItemRequirements[${index}]`;
    if (!isRecord(requirement)) {
      issue(issues, itemPath, "Reveal item requirement must be an object.", owner);
      continue;
    }
    if (!itemIds.has(requirement.itemId)) {
      issue(issues, `${itemPath}.itemId`, "References a missing item.", owner);
    }
    if (revealIds.has(requirement.itemId)) {
      issue(issues, `${itemPath}.itemId`, "Reveal item is duplicated.", owner);
    }
    revealIds.add(requirement.itemId);
    positiveInteger(
      issues,
      `${itemPath}.requiredQuantity`,
      requirement.requiredQuantity,
      owner
    );
    if (typeof requirement.consumeOnAcceptance !== "boolean") {
      issue(
        issues,
        `${itemPath}.consumeOnAcceptance`,
        "Consume flag must be boolean.",
        owner
      );
    }
  }
  const rewardIds = new Set<string>();
  for (const [index, reward] of (
    Array.isArray(quest.rewardItems) ? quest.rewardItems : []
  ).entries()) {
    const itemPath = `${path}.rewardItems[${index}]`;
    if (!isRecord(reward)) {
      issue(issues, itemPath, "Quest reward item must be an object.", owner);
      continue;
    }
    if (!itemIds.has(reward.itemId)) {
      issue(issues, `${itemPath}.itemId`, "References a missing item.", owner);
    }
    if (rewardIds.has(reward.itemId)) {
      issue(issues, `${itemPath}.itemId`, "Reward item is duplicated.", owner);
    }
    rewardIds.add(reward.itemId);
    positiveInteger(
      issues,
      `${itemPath}.quantity`,
      reward.quantity,
      owner
    );
  }
}

function validateEquipmentSemantics(
  equipment: ContentRegistryV1["items"][number]["equipment"] & {},
  path: string,
  issues: RegistryValidationIssue[],
  owner: string
) {
  if (!equipment) return;
  if (!Array.isArray(equipment.allowedSlots)) return;
  if (equipment.equipmentType === "weapon") {
    if (
      equipment.allowedSlots.length === 0 ||
      equipment.allowedSlots.some(
        (slot) => slot !== "main_hand" && slot !== "off_hand"
      )
    ) {
      issue(
        issues,
        `${path}.equipment.allowedSlots`,
        "Weapons require one or both hand slots.",
        owner
      );
    }
    if (
      equipment.attackInterval <= 0 ||
      equipment.attackRange <= 0 ||
      !(TRAINABLE_WEAPON_SKILL_IDS as readonly unknown[]).includes(
        equipment.weaponSkillType
      )
    ) {
      issue(
        issues,
        `${path}.equipment`,
        "Weapons require positive interval/range and a trainable weapon skill.",
        owner
      );
    }
    return;
  }
  const expectedSlots: Record<string, string> = {
    helmet: "head",
    chest: "chest",
    legs: "legs",
    boots: "feet",
    shield: "off_hand"
  };
  const expected = expectedSlots[equipment.equipmentType];
  if (
    expected &&
    (equipment.allowedSlots.length !== 1 ||
      equipment.allowedSlots[0] !== expected)
  ) {
    issue(
      issues,
      `${path}.equipment.allowedSlots`,
      `${equipment.equipmentType} requires exactly the ${expected} slot.`,
      owner
    );
  }
  if (
    equipment.attackInterval !== 0 ||
    equipment.attackRange !== 0 ||
    (equipment.weaponSkillType !== "" &&
      equipment.weaponSkillType !== "none")
  ) {
    issue(
      issues,
      `${path}.equipment`,
      "Non-weapons require zero attack timing/range and no weapon skill.",
      owner
    );
  }
}

function validateSkillBonuses(
  input: unknown,
  path: string,
  issues: RegistryValidationIssue[],
  owner: string
) {
  if (!isRecord(input)) {
    issue(issues, `${path}.skillBonuses`, "Skill bonuses must be an object.", owner);
    return;
  }
  for (const key of [
    "running",
    "dodging",
    "blocking",
    "unarmedCombat",
    "axeFighting",
    "swordFighting",
    "clubFighting",
    "distanceFighting",
    "shield",
    "magic"
  ]) {
    nonNegativeInteger(
      issues,
      `${path}.skillBonuses.${key}`,
      input[key],
      owner
    );
  }
}

function validateTopLevelIds(
  input: readonly unknown[],
  path: string,
  idKey: string,
  issues: RegistryValidationIssue[]
) {
  const ids = new Set<string>();
  input.forEach((entry, index) => {
    if (!isRecord(entry)) {
      issue(issues, `${path}[${index}]`, "Definition must be an object.");
      return;
    }
    const id = entry[idKey];
    identifier(issues, `${path}[${index}].${idKey}`, id);
    if (typeof id !== "string") {
      return;
    }
    if (ids.has(id)) {
      issue(
        issues,
        `${path}[${index}].${idKey}`,
        `Duplicate identifier "${id}".`
      );
    }
    ids.add(id);
  });
  return ids;
}

function identifier(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  owner?: string
) {
  if (
    typeof value !== "string" ||
    !IDENTIFIER.test(value) ||
    new TextEncoder().encode(value).length > SHORT_TEXT_BYTES
  ) {
    issue(
      issues,
      path,
      "Must be a lowercase underscore-separated identifier.",
      owner
    );
  }
}

function requiredText(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  maxBytes: number,
  owner?: string
) {
  if (
    typeof value !== "string" ||
    value.trim() === "" ||
    value !== value.trim() ||
    new TextEncoder().encode(value).length > maxBytes
  ) {
    issue(
      issues,
      path,
      `Must be non-empty trimmed text of at most ${maxBytes} UTF-8 bytes.`,
      owner
    );
  }
}

function positiveNumber(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  owner?: string
) {
  if (typeof value !== "number" || !Number.isFinite(value) || value <= 0) {
    issue(issues, path, "Must be a positive finite number.", owner);
  }
}

function nonNegativeNumber(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  owner?: string
) {
  if (typeof value !== "number" || !Number.isFinite(value) || value < 0) {
    issue(issues, path, "Must be a non-negative finite number.", owner);
  }
}

function positiveInteger(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  owner?: string
) {
  if (!Number.isSafeInteger(value) || (value as number) <= 0) {
    issue(issues, path, "Must be a positive safe integer.", owner);
  }
}

function nonNegativeInteger(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  owner?: string
) {
  if (!Number.isSafeInteger(value) || (value as number) < 0) {
    issue(issues, path, "Must be a non-negative safe integer.", owner);
  }
}

function nullablePositiveInteger(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown
) {
  if (value !== null) {
    positiveInteger(issues, path, value);
  }
}

function probability(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  owner?: string,
  allowZero = false
) {
  if (
    typeof value !== "number" ||
    !Number.isFinite(value) ||
    value > 1 ||
    (allowZero ? value < 0 : value <= 0)
  ) {
    issue(
      issues,
      path,
      allowZero
        ? "Must be a probability between 0 and 1."
        : "Must be a probability greater than 0 and at most 1.",
      owner
    );
  }
}

function enumValue(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  allowed: readonly unknown[],
  owner?: string
) {
  if (!allowed.includes(value)) {
    issue(issues, path, "Contains an unsupported value.", owner);
  }
}

function uniqueStrings(
  issues: RegistryValidationIssue[],
  path: string,
  values: readonly unknown[],
  owner?: string
) {
  const seen = new Set<string>();
  values.forEach((value, index) => {
    if (typeof value !== "string") {
      issue(issues, `${path}[${index}]`, "Must be a string.", owner);
    } else if (seen.has(value)) {
      issue(issues, `${path}[${index}]`, "Value is duplicated.", owner);
    } else {
      seen.add(value);
    }
  });
}

function nullablePageIndex(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  pageCount: number
) {
  if (value !== null) {
    pageIndexValue(issues, path, value, pageCount);
  }
}

function pageIndexValue(
  issues: RegistryValidationIssue[],
  path: string,
  value: unknown,
  pageCount: number
) {
  if (
    !Number.isInteger(value) ||
    (value as number) < 0 ||
    (value as number) >= pageCount
  ) {
    issue(issues, path, "Page index is outside the dialogue.");
  }
}

function issue(
  issues: RegistryValidationIssue[],
  path: string,
  message: string,
  owner?: string
) {
  issues.push({ path, message, ...(owner ? { owner } : {}) });
}

function readString(input: unknown, key: string) {
  return isRecord(input) && typeof input[key] === "string"
    ? String(input[key])
    : "unknown";
}

function isRecord(input: unknown): input is Record<string, any> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
