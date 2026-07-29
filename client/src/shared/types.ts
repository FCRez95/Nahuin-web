export type Vec2 = {
  x: number;
  y: number;
};

export type Progress = {
  level: number;
  currentExperience: number;
  experienceToNext: number;
};

export type SkillId =
  | "running"
  | "dodging"
  | "blocking"
  | "unarmed_combat"
  | "axe_fighting"
  | "sword_fighting"
  | "club_fighting"
  | "distance_fighting"
  | "shield"
  | "magic";

export type Skills = {
  running?: Progress;
  dodging?: Progress;
  blocking?: Progress;
  unarmedCombat?: Progress;
  axeFighting?: Progress;
  swordFighting?: Progress;
  clubFighting?: Progress;
  distanceFighting?: Progress;
  shield?: Progress;
  magic?: Progress;
};

export type PlayerStats = {
  maxHp: number;
  maxMana: number;
  baseAttackPower: number;
  baseAttackInterval: number;
  baseAttackRange: number;
  baseMovementSpeed: number;
  baseDodgeChance: number;
  baseBlockChance: number;
  baseDefense: number;
  hpRegen: number;
  manaRegen: number;
  skills?: Skills;
};

export type DevPlayerResponse = {
  playerId: string;
  name: string;
  zoneId: string;
  position: Vec2;
  stats: PlayerStats;
  characterLevel: Progress;
  equipment?: PlayerEquipment;
};

export type PlayerState = DevPlayerResponse & {
  currentHp: number;
  currentMana: number;
  selectedTargetId?: string;
  activeEffects?: PlayerStatusEffect[];
};

export type PlayerStatusEffect = {
  effectType: string;
  elementMarkId?: string;
  expiresAtUnix: number;
  attackSpeedPercent?: number;
  movementSpeedPercent?: number;
  defensePercent?: number;
  dodgeChancePercent?: number;
  blockChancePercent?: number;
};

export type PlayerEquipment = {
  head?: string;
  chest?: string;
  legs?: string;
  feet?: string;
  mainHand?: string;
  offHand?: string;
};

export type EquipmentSlot =
  | "head"
  | "chest"
  | "legs"
  | "feet"
  | "main_hand"
  | "off_hand";

export type FinalBattleStats = {
  maxHp: number;
  maxMana: number;
  attackPower: number;
  defense: number;
  dodgeChance: number;
  blockChance: number;
  attackInterval: number;
  attackRange: number;
  movementSpeed: number;
};

export type PlayerSnapshot = PlayerState;

export type SelfPlayerEffect = {
  effectType: string;
  elementMarkId?: string;
  expiresAtUnix: number;
  movementSpeedPercent?: number;
};

export type SelfPlayerSnapshot = {
  playerId: string;
  name: string;
  zoneId: string;
  position: Vec2;
  level: number;
  currentHp: number;
  maxHp: number;
  currentMana: number;
  maxMana: number;
  movementSpeedBasis: number;
  activeEffects: SelfPlayerEffect[];
};

export type SelfPlayerState = Omit<SelfPlayerSnapshot, "position">;

export type LocalPlayerState = SelfPlayerState & {
  position: Vec2;
};

export type PublicPlayerState = {
  playerId: string;
  name: string;
  zoneId: string;
  position: Vec2;
  level: number;
  alive: boolean;
};

export type VisibleMonsterEffect = {
  effectType: string;
  elementMarkId?: string;
  expiresAtUnix: number;
};

export type AuthoritativeMonsterState = {
  monsterId: string;
  monsterType: string;
  zoneId: string;
  position: Vec2;
  currentHp: number;
  maxHp: number;
  state: "idle" | "chasing" | "returning" | "dead";
  activeEffects: VisibleMonsterEffect[];
};

export type LocalMonsterRenderState = {
  monsterId: string;
  monsterType: string;
  position: Vec2;
  currentHp: number;
  maxHp: number;
  state: string;
  activeEffects: VisibleMonsterEffect[];
};

export type MonsterSnapshot = {
  monsterId: string;
  monsterType: string;
  position: Vec2;
  currentHp: number;
  maxHp: number;
  state: string;
  activeEffects: MonsterStatusEffect[];
};

export type NPCSnapshot = {
  npcId: string;
  name: string;
  zoneId: string;
  position: Vec2;
  bodyRadius: number;
  interactionDistance: number;
  visualId: string;
};

export type MonsterStatusEffect = {
  effectType: string;
  expiresAtUnix: number;
  damagePerSecond?: number;
  slowPercent?: number;
};

export type WorldSnapshotMessage = {
  type: "world_snapshot";
  payload: {
    zoneId: string;
    player: SelfPlayerSnapshot;
    players: PublicPlayerState[];
    monsters: AuthoritativeMonsterState[];
    npcs: NPCSnapshot[];
    lootContainers: LootContainerPayload[];
    quests: QuestJournalSummary;
  };
};

export type MonsterStateMessage = {
  type: "monster_state";
  payload: {
    monsters: AuthoritativeMonsterState[];
  };
};

export type MonsterRemovedMessage = {
  type: "monster_removed";
  payload: {
    monsterId: string;
    zoneId: string;
  };
};

export type SelfPlayerStateMessage = {
  type: "self_player_state";
  payload: SelfPlayerState;
};

export type PlayerJoinedMessage = {
  type: "player_joined";
  payload: PublicPlayerState;
};

export type PublicPlayerStateMessage = {
  type: "player_state";
  payload: PublicPlayerState;
};

export type PlayerLeftMessage = {
  type: "player_left";
  payload: {
    playerId: string;
    zoneId: string;
  };
};

export type AttackResultMessage = {
  type: "attack_result";
  payload: {
    attackerId: string;
    targetId: string;
    attackerPosition: Vec2;
    targetPosition: Vec2;
    outcome: "hit" | "dodged" | "blocked" | "no_damage" | "killed";
    damage: number;
  };
};

export type MonsterAttackResultMessage = {
  type: "monster_attack_result";
  payload: {
    monsterId: string;
    playerId: string;
    monsterPosition: Vec2;
    playerPosition: Vec2;
    outcome: "hit" | "dodged" | "blocked" | "no_damage" | "killed";
    damage: number;
  };
};

export type SpellCreatedMessage = {
  type: "spell_created";
  payload: {
    playerId: string;
    spellId: string;
    displayName: string;
    templateId: string;
    path: SpellPath;
    aimType: string;
    manaCost: number;
    range: number;
    cooldown: number;
    damageMin: number;
    damageMax: number;
    healingMin?: number;
    healingMax?: number;
    nextSpellCastUnix: number;
    elementalEffect?: SpellElementalEffect;
    buffEffect?: SpellBuffEffect;
  };
};

export type SpellElementalEffect = {
  effectType: string;
  duration?: number;
  damagePerSecond?: number;
  slowPercent?: number;
  pushDistanceTiles?: number;
};

export type SpellBuffEffect = {
  duration?: number;
  attackSpeedPercent?: number;
  movementSpeedPercent?: number;
  defensePercent?: number;
  dodgeChancePercent?: number;
  blockChancePercent?: number;
};

export type SpellCreationFailedMessage = {
  type: "spell_creation_failed";
  payload: {
    playerId: string;
    reason: string;
    nextSpellCastUnix?: number;
  };
};

export type SpellCastSucceededMessage = {
  type: "spell_cast_succeeded";
  payload: {
    playerId: string;
    spellId: string;
    nextSpellCastUnix: number;
  };
};

export type SpellResultMessage = {
  type: "spell_result";
  payload: {
    eventKind: "damage" | "healing" | "effect_applied" | "buff_applied" | "effect_tick" | "backlash";
    sourceId?: string;
    sourceKind?: string;
    targetId: string;
    targetKind: "player" | "monster";
    sourcePosition: Vec2;
    targetPosition: Vec2;
    spellId?: string;
    displayName?: string;
    elementMarkId?: string;
    effectType?: string;
    expiresAtUnix?: number;
    amount?: number;
    killed?: boolean;
  };
};

export type PlayerCorrectionMessage = {
  type: "player_position_correction";
  payload: {
    playerId: string;
    x: number;
    y: number;
    reason: string;
  };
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

export type ItemKind = "equipment" | "consumable" | "ingredient";

export type EquipmentType =
  | "helmet"
  | "chest"
  | "legs"
  | "boots"
  | "weapon"
  | "shield";

export type EquipmentDefinition = {
  equipmentType: EquipmentType;
  requiredLevel: number;
  allowedSlots: EquipmentSlot[];
  attackPowerBonus: number;
  defenseBonus: number;
  attackInterval: number;
  attackRange: number;
  weaponSkillType: string;
  skillBonuses: SkillBonuses;
};

export type ConsumableDefinition = {
  healthRestoreAmount: number;
};

type ItemDefinitionBase = {
  itemId: string;
  name: string;
  description: string;
};

export type ItemDefinition =
  | (ItemDefinitionBase & {
      itemKind: "equipment";
      equipment: EquipmentDefinition;
      consumable?: never;
    })
  | (ItemDefinitionBase & {
      itemKind: "consumable";
      equipment?: never;
      consumable: ConsumableDefinition;
    })
  | (ItemDefinitionBase & {
      itemKind: "ingredient";
      equipment?: never;
      consumable?: never;
    });

export type LootItem = {
  instanceId: string;
  itemId: string;
  quantity: number;
  definition: ItemDefinition;
};

export type InventoryItemSummary = {
  instanceId: string;
  quantity: number;
  definition: ItemDefinition;
};

export type MagicMarkSummary = {
  markId: string;
  name: string;
  category:
    | "elemental_crystal"
    | "specialization"
    | "aim"
    | "extra_effect"
    | string;
};

export type SpellPath = {
  element: string;
  specialization: string;
  aim?: string;
  extraEffect?: string;
};

export type MagicPathSummary = {
  element: MagicMarkSummary;
  specialization: MagicMarkSummary;
  depth: number;
};

export type MagicLearnedMarkSummary = {
  mark: MagicMarkSummary;
  unlocked: boolean;
  level: number;
  currentProgress: number;
  progressToNext: number;
};

export type CharacterMagicSummary = {
  ownedElements: MagicMarkSummary[];
  paths: MagicPathSummary[];
  learnedMarks: MagicLearnedMarkSummary[];
  specializationPoints: number;
};

export type CharacterSummaryResponse = {
  playerId: string;
  name: string;
  zoneId: string;
  characterLevel: Progress;
  currentHp: number;
  maxHp: number;
  currentMana: number;
  maxMana: number;
  coins: number;
  skills: Skills;
  finalBattleStats: FinalBattleStats;
  equipment: PlayerEquipment;
  equippedItems: ItemDefinition[];
  inventory: InventoryItemSummary[];
  magic: CharacterMagicSummary;
  quests: QuestJournalSummary;
};

export type ItemAction = "equip" | "unequip" | "use";

export type ItemActionFailureReason =
  | "invalid_payload"
  | "player_not_in_world"
  | "player_dead"
  | "item_unavailable"
  | "action_unavailable"
  | "invalid_slot"
  | "level_requirement"
  | "inventory_limit"
  | "health_full";

export type ItemActionSucceededMessage = {
  type: "item_action_succeeded";
  payload: {
    requestId: string;
    action: ItemAction;
    itemId: string;
    equipmentSlot?: EquipmentSlot;
    healthRestored?: number;
    player: PlayerSnapshot;
    summary: CharacterSummaryResponse;
  };
};

export type ItemActionFailedMessage = {
  type: "item_action_failed";
  payload: {
    requestId: string;
    action?: ItemAction;
    reason: ItemActionFailureReason;
  };
};

export type PlayerItemEffectAppliedMessage = {
  type: "player_item_effect_applied";
  payload: {
    playerId: string;
    itemId: string;
    healthRestored: number;
    currentHp: number;
    maxHp: number;
  };
};

export type QuestStatus = "active" | "ready_to_turn_in" | "completed";
export type QuestRequirementType =
  | "talk_to_npc"
  | "return_to_quest_giver"
  | "weapon_hits"
  | "monster_kills"
  | "distance_traveled"
  | "incoming_hits"
  | "successful_blocks"
  | "successful_dodges";
export type QuestRequirementSummary = { requirementId: string; type: QuestRequirementType; targetId: string; requiredCount: number; currentCount: number; text: string };
export type QuestRewardSummary = { experience: number };
export type QuestSummary = { questId: string; title: string; description: string; questGiverId: string; status: QuestStatus; requirements: QuestRequirementSummary[]; rewards: QuestRewardSummary; acceptedAtUnix: number; completedAtUnix?: number };
export type QuestJournalSummary = { activeQuests: QuestSummary[]; questHistory: QuestSummary[] };
export type QuestAcceptedMessage = { type: "quest_accepted"; payload: { requestId: string; quest: QuestSummary; grantedItems: InventoryItemSummary[]; newlyAccepted: boolean } };
export type QuestAcceptFailedMessage = { type: "quest_accept_failed"; payload: { requestId: string; questId: string; reason: string } };
export type PlayerProgressionSnapshot = { characterLevel: Progress; maxHp: number; maxMana: number };
export type LearnedSkillSummary = { skillId: SkillId; progress: Progress; newlyLearned: boolean };
export type QuestCompletedMessage = { type: "quest_completed"; payload: { requestId: string; quest: QuestSummary; rewardExperience: number; newlyCompleted: boolean; learnedSkill?: LearnedSkillSummary; progression: PlayerProgressionSnapshot } };
export type QuestCompleteFailedMessage = { type: "quest_complete_failed"; payload: { requestId: string; questId: string; reason: string } };

export type DialogueChoiceAction = {
  type: "accept_quest" | "complete_quest";
  questId: string;
};

type ResolvedDialogueChoiceBase = {
  choiceId: string;
  label: string;
};

export type ResolvedDialogueChoice =
  | (ResolvedDialogueChoiceBase & { action: DialogueChoiceAction; nextPageIndex?: number })
  | (ResolvedDialogueChoiceBase & { action?: never; nextPageIndex: number });

export type ResolvedDialogueTaskStatus = {
  title: string;
  description: string;
};

export type ResolvedDialoguePage = {
  text: string;
  allowBack?: boolean;
  taskStatus?: ResolvedDialogueTaskStatus;
  choices?: ResolvedDialogueChoice[];
};

export type ResolvedDialogue = {
  dialogueId: string;
  speakerName: string;
  pages: ResolvedDialoguePage[];
};

export type NPCActionId = "heal";

export type ActionDialogueChoiceAction = {
  actionId: NPCActionId;
};

type ResolvedActionDialogueChoiceBase = {
  choiceId: string;
  label: string;
};

export type ResolvedActionDialogueChoice =
  | (ResolvedActionDialogueChoiceBase & {
      action: ActionDialogueChoiceAction;
      nextPageIndex?: number;
      closesConversation?: never;
    })
  | (ResolvedActionDialogueChoiceBase & {
      action?: never;
      nextPageIndex: number;
      closesConversation?: never;
    })
  | (ResolvedActionDialogueChoiceBase & {
      action?: never;
      nextPageIndex?: never;
      closesConversation: true;
    });

export type ResolvedActionDialoguePage = {
  text: string;
  allowBack?: boolean;
  choices?: ResolvedActionDialogueChoice[];
};

export type ResolvedActionDialogue = {
  actionDialogueId: string;
  speakerName: string;
  pages: ResolvedActionDialoguePage[];
};

export type InformationDialogueTopic = {
  topicId: string;
  parentTopicId?: string;
  label: string;
  text: string;
};

export type InformationDialogue = {
  informationId: string;
  title: string;
  introduction: string;
  topics: InformationDialogueTopic[];
};

export type MerchantCatalogItem = {
  definition: ItemDefinition;
  playerBuyPrice?: number;
  playerSellPrice?: number;
};

export type MerchantInteraction = {
  merchantId: string;
  greeting: string;
  coins: number;
  items: MerchantCatalogItem[];
  inventory: InventoryItemSummary[];
};

export type NPCInteraction =
  | { type: "quest_dialogue"; dialogue: ResolvedDialogue }
  | { type: "action_dialogue"; actionDialogue: ResolvedActionDialogue }
  | { type: "information_dialogue"; information: InformationDialogue }
  | { type: "merchant"; merchant: MerchantInteraction };

export type NPCInteractionStartedMessage = {
  type: "npc_interaction_started";
  payload: {
    requestId: string;
    npc: NPCSnapshot;
    interaction: NPCInteraction;
  };
};

export type NPCInteractionFailedMessage = {
  type: "npc_interaction_failed";
  payload: {
    requestId: string;
    npcId: string;
    reason: string;
  };
};

export type MerchantTradeDirection = "buy" | "sell";
export type MerchantTradeFailureReason =
  | "invalid_payload"
  | "player_not_in_world"
  | "npc_not_found"
  | "trade_unavailable"
  | "item_unavailable"
  | "wrong_zone"
  | "out_of_range"
  | "player_dead"
  | "insufficient_coins"
  | "insufficient_quantity"
  | "coin_limit"
  | "inventory_limit";

export type MerchantTradeSucceededMessage = {
  type: "merchant_trade_succeeded";
  payload: {
    requestId: string;
    npcId: string;
    merchantId: string;
    direction: MerchantTradeDirection;
    itemId: string;
    inventoryItemId?: string;
    quantity: number;
    unitPrice: number;
    totalPrice: number;
    coins: number;
    inventory: InventoryItemSummary[];
  };
};

export type MerchantTradeFailedMessage = {
  type: "merchant_trade_failed";
  payload: {
    requestId: string;
    npcId: string;
    direction: MerchantTradeDirection;
    reason: MerchantTradeFailureReason;
  };
};

export type NPCHealingResult = {
  amount: number;
  currentHp: number;
  maxHp: number;
};

export type NPCActionSucceededMessage = {
  type: "npc_action_succeeded";
  payload: {
    requestId: string;
    playerId: string;
    npcId: string;
    actionId: NPCActionId;
    healing: NPCHealingResult;
  };
};

export type NPCActionFailedMessage = {
  type: "npc_action_failed";
  payload: {
    requestId: string;
    npcId: string;
    actionId: NPCActionId;
    reason: string;
  };
};

export type LootContainerPayload = {
  containerId: string;
  zoneId: string;
  position: Vec2;
  items: LootItem[];
};

export type LootContainerMessage = {
  type:
    | "loot_container_spawned"
    | "loot_container_updated";
  payload: LootContainerPayload;
};

export type LootContainerRemovedMessage = {
  type: "loot_container_removed";
  payload: {
    containerId: string;
    zoneId: string;
  };
};

export type CharacterLevelUpMessage = {
  type: "character_level_up";
  payload?: PlayerSnapshot;
};

export type SkillLevelUpMessage = {
  type: "skill_level_up";
  payload: {
    skillId: SkillId;
    level: number;
  };
};

export type CharacterRefreshRequiredMessage = {
  type: "character_refresh_required";
};

export type MagicSpecializationPointSpendFailedMessage = {
  type: "magic_specialization_point_spend_failed";
  payload: {
    reason: string;
  };
};

export type EnterWorldFailedMessage = {
  type: "enter_world_failed";
  payload: {
    code?: "persistence_pending" | (string & {});
    reason: string;
  };
};

export type SaveAndLeaveWorldSucceededMessage = {
  type: "save_and_leave_world_succeeded";
};

export type SaveAndLeaveWorldFailedMessage = {
  type: "save_and_leave_world_failed";
  payload: {
    reason: string;
  };
};

export type RookGuardStageTransitionFailedMessage = {
  type: "rookguard_stage_transition_failed";
  payload: {
    reason: string;
  };
};

export type ServerMessage =
  | WorldSnapshotMessage
  | MonsterStateMessage
  | MonsterRemovedMessage
  | SelfPlayerStateMessage
  | PlayerJoinedMessage
  | PublicPlayerStateMessage
  | PlayerLeftMessage
  | AttackResultMessage
  | MonsterAttackResultMessage
  | SpellCreatedMessage
  | SpellCreationFailedMessage
  | SpellCastSucceededMessage
  | SpellResultMessage
  | PlayerCorrectionMessage
  | LootContainerMessage
  | LootContainerRemovedMessage
  | CharacterLevelUpMessage
  | SkillLevelUpMessage
  | CharacterRefreshRequiredMessage
  | MagicSpecializationPointSpendFailedMessage
  | EnterWorldFailedMessage
  | SaveAndLeaveWorldSucceededMessage
  | SaveAndLeaveWorldFailedMessage
  | RookGuardStageTransitionFailedMessage
  | QuestAcceptedMessage
  | QuestAcceptFailedMessage
  | QuestCompletedMessage
  | QuestCompleteFailedMessage
  | NPCInteractionStartedMessage
  | NPCInteractionFailedMessage
  | NPCActionSucceededMessage
  | NPCActionFailedMessage
  | MerchantTradeSucceededMessage
  | MerchantTradeFailedMessage
  | ItemActionSucceededMessage
  | ItemActionFailedMessage
  | PlayerItemEffectAppliedMessage
  | { type: string; payload?: unknown };

export type MapTile = {
  x: number;
  y: number;
  tileId: string;
  walkable: boolean;
};

export type GameplayMap = {
  zoneId: string;
  width: number;
  height: number;
  originX: number;
  originY: number;
  tiles: MapTile[];
};
