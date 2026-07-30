export const CONTENT_REGISTRY_SCHEMA_VERSION = 1 as const;

export const NPC_INTERACTION_TYPES = [
  "quest_dialogue",
  "information_dialogue",
  "action_dialogue",
  "merchant"
] as const;
export type NPCInteractionType = (typeof NPC_INTERACTION_TYPES)[number];

export const ITEM_KINDS = ["equipment", "consumable", "ingredient"] as const;
export type ItemKind = (typeof ITEM_KINDS)[number];

export const EQUIPMENT_TYPES = [
  "helmet",
  "chest",
  "legs",
  "boots",
  "weapon",
  "shield"
] as const;
export type EquipmentType = (typeof EQUIPMENT_TYPES)[number];

export const EQUIPMENT_SLOTS = [
  "head",
  "chest",
  "legs",
  "feet",
  "main_hand",
  "off_hand"
] as const;
export type EquipmentSlot = (typeof EQUIPMENT_SLOTS)[number];

export const WEAPON_SKILL_TYPES = [
  "none",
  "unarmed_combat",
  "axe_fighting",
  "sword_fighting",
  "club_fighting",
  "distance_fighting",
  "magic"
] as const;
export type WeaponSkillType = (typeof WEAPON_SKILL_TYPES)[number];

export const SKILL_IDS = [
  "running",
  "dodging",
  "blocking",
  "unarmed_combat",
  "axe_fighting",
  "sword_fighting",
  "club_fighting",
  "distance_fighting",
  "shield",
  "magic",
  "dual_wielding"
] as const;
export type SkillId = (typeof SKILL_IDS)[number];

export const TRAINABLE_WEAPON_SKILL_IDS = [
  "axe_fighting",
  "sword_fighting",
  "club_fighting",
  "distance_fighting"
] as const satisfies readonly SkillId[];

export const ELEMENT_IDS = ["fire", "air", "water", "earth"] as const;
export type ElementId = (typeof ELEMENT_IDS)[number];

export const QUEST_REQUIREMENT_TYPES = [
  "talk_to_npc",
  "return_to_quest_giver",
  "weapon_hits",
  "monster_kills",
  "distance_traveled",
  "incoming_hits",
  "successful_blocks",
  "successful_dodges"
] as const;
export type QuestRequirementType =
  (typeof QUEST_REQUIREMENT_TYPES)[number];

export const DIALOGUE_ACTION_TYPES = [
  "accept_quest",
  "complete_quest"
] as const;
export type DialogueActionType = (typeof DIALOGUE_ACTION_TYPES)[number];

export const NPC_ACTION_IDS = ["heal"] as const;
export type NPCActionId = (typeof NPC_ACTION_IDS)[number];

export type NPCDefinition = {
  npcId: string;
  name: string;
  bodyRadius: number;
  interactionDistance: number;
  visualId: string;
  interactionType: NPCInteractionType;
  interactionContentId: string;
};

export type SkillBonuses = {
  running: number;
  dodging: number;
  blocking: number;
  unarmedCombat: number;
  axeFighting: number;
  swordFighting: number;
  clubFighting: number;
  distanceFighting: number;
  shield: number;
  magic: number;
};

export type EquipmentDefinition = {
  equipmentType: EquipmentType;
  requiredLevel: number;
  allowedSlots: EquipmentSlot[];
  attackPowerBonus: number;
  defenseBonus: number;
  attackInterval: number;
  attackRange: number;
  weaponSkillType: WeaponSkillType | "";
  skillBonuses: SkillBonuses;
};

export type ConsumableDefinition = {
  healthRestoreAmount: number;
};

export type ItemDefinition = {
  itemId: string;
  name: string;
  description: string;
  itemKind: ItemKind;
  equipment?: EquipmentDefinition;
  consumable?: ConsumableDefinition;
};

export type MonsterDefinition = {
  monsterId: string;
  maxHp: number;
  experienceReward: number;
  attackPower: number;
  attackInterval: number;
  attackRange: number;
  movementSpeed: number;
  aggroRange: number;
  chaseRange: number;
  dodgeChance: number;
  blockChance: number;
  defense: number;
  hpRegen: number;
  manaRegen: number;
  elementalResistances: ElementId[];
  elementalWeaknesses: ElementId[];
};

export type MonsterLootEntryDefinition = {
  itemId: string;
  dropChance: number;
  minQuantity: number;
  maxQuantity: number;
};

export type MonsterLootTableDefinition = {
  monsterId: string;
  entries: MonsterLootEntryDefinition[];
};

export type QuestRequirementDefinition = {
  requirementId: string;
  type: QuestRequirementType;
  targetId: string;
  requiredSkillId: SkillId | "";
  requiredCount: number;
  text: string;
};

export type QuestRevealItemRequirementDefinition = {
  itemId: string;
  requiredQuantity: number;
  consumeOnAcceptance: boolean;
};

export type QuestItemRewardDefinition = {
  itemId: string;
  quantity: number;
};

export type QuestDefinition = {
  questId: string;
  title: string;
  description: string;
  questGiverId: string;
  requirements: QuestRequirementDefinition[];
  revealItemRequirements: QuestRevealItemRequirementDefinition[];
  acceptanceItemIds: string[];
  rewardExperience: number;
  rewardItems: QuestItemRewardDefinition[];
  rewardLearnedSkill: SkillId | "";
};

export type DialogueActionDefinition = {
  type: DialogueActionType;
  questId: string;
  successPageIndex: number | null;
};

export type DialogueNavigationDefinition = {
  questId: string;
  nextPageIndex: number;
};

export type DialogueChoiceDefinition = {
  choiceId: string;
  label: string;
  action: DialogueActionDefinition | null;
  navigation: DialogueNavigationDefinition | null;
};

export type DialogueTaskStatusDefinition = {
  title: string;
  description: string;
};

export type DialoguePageDefinition = {
  text: string;
  allowBack: boolean | null;
  taskStatus: DialogueTaskStatusDefinition | null;
  choices: DialogueChoiceDefinition[];
};

export type DialogueDefinition = {
  id: string;
  speakerName: string;
  pages: DialoguePageDefinition[];
};

export type DialogueSetDefinition = {
  id: string;
  questId: string;
  offerDialogueId: string;
  activeDialogueId: string;
  readyDialogueId: string;
  completedDialogueId: string;
};

export type QuestDialogueGroupDefinition = {
  id: string;
  questGiverId: string;
  lessonSetIds: string[];
  offerDialogueId: string;
  allCompletedDialogueId: string;
  unavailableDialogueId: string;
};

export type InformationDialogueTopicDefinition = {
  topicId: string;
  parentTopicId: string;
  label: string;
  text: string;
};

export type InformationDialogueDefinition = {
  id: string;
  title: string;
  introduction: string;
  topics: InformationDialogueTopicDefinition[];
};

export type ActionDialogueActionDefinition = {
  actionId: NPCActionId;
  successPageIndex: number | null;
};

export type ActionDialogueNavigationDefinition = {
  nextPageIndex: number;
};

export type ActionDialogueChoiceDefinition = {
  choiceId: string;
  label: string;
  action: ActionDialogueActionDefinition | null;
  navigation: ActionDialogueNavigationDefinition | null;
  closesConversation: boolean;
};

export type ActionDialoguePageDefinition = {
  text: string;
  allowBack: boolean | null;
  choices: ActionDialogueChoiceDefinition[];
};

export type ActionDialogueDefinition = {
  id: string;
  speakerName: string;
  pages: ActionDialoguePageDefinition[];
};

export type MerchantItemDefinition = {
  itemId: string;
  playerBuyPrice: number | null;
  playerSellPrice: number | null;
};

export type MerchantDefinition = {
  id: string;
  greeting: string;
  items: MerchantItemDefinition[];
};

export type ContentRegistryV1 = {
  schemaVersion: 1;
  npcs: NPCDefinition[];
  items: ItemDefinition[];
  monsters: MonsterDefinition[];
  monsterLootTables: MonsterLootTableDefinition[];
  quests: QuestDefinition[];
  dialogues: DialogueDefinition[];
  dialogueSets: DialogueSetDefinition[];
  questDialogueGroups: QuestDialogueGroupDefinition[];
  informationDialogues: InformationDialogueDefinition[];
  actionDialogues: ActionDialogueDefinition[];
  merchants: MerchantDefinition[];
};

export type RegistryCategory = "npcs" | "items" | "monsters";

export type RegistrySelection =
  | { category: "npcs"; id: string }
  | { category: "items"; id: string }
  | { category: "monsters"; id: string };

export type RegistryValidationIssue = {
  path: string;
  message: string;
  owner?: string;
};
