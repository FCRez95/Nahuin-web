import type {
  AuthoritativeMonsterState,
  LootContainerPayload,
  NPCSnapshot,
  PublicPlayerState,
  QuestJournalSummary,
  SelfPlayerEffect,
  SelfPlayerSnapshot,
  SelfPlayerState,
  Vec2
} from "../../shared/types";

export type ActiveWorldContext = {
  playerId: string;
  zoneId: string;
};

export type NormalizedWorldSnapshotPayload = {
  zoneId: string;
  player: SelfPlayerSnapshot;
  players: PublicPlayerState[];
  monsters: AuthoritativeMonsterState[];
  npcs: NPCSnapshot[];
  lootContainers: LootContainerPayload[];
  quests: QuestJournalSummary;
};

export type MonsterRemoval = {
  monsterId: string;
  zoneId: string;
  revision: number;
};

export type PlayerRemoval = {
  playerId: string;
  zoneId: string;
  revision: number;
};

export type LootRemoval = {
  containerId: string;
  zoneId: string;
  revision: number;
};

export type PlayerCorrection = {
  playerId: string;
  x: number;
  y: number;
  reason: string;
};

export type EntityVisibilityExit = {
  entityKind: "player" | "monster" | "loot";
  entityId: string;
  zoneId: string;
};

export function validateEntityVisibilityExit(
  payload: unknown,
  context: ActiveWorldContext
): EntityVisibilityExit {
  const value = record(payload, "entity visibility exit");
  const entityKind = text(
    value.entityKind,
    "entity visibility exit entityKind"
  );
  if (
    entityKind !== "player" &&
    entityKind !== "monster" &&
    entityKind !== "loot"
  ) {
    fail("entity visibility exit has unsupported entityKind");
  }
  const entityId = identifier(
    value.entityId,
    "entity visibility exit entityId"
  );
  if (entityKind === "player" && entityId === context.playerId) {
    fail("entity visibility exit cannot remove the local player");
  }
  return {
    entityKind,
    entityId,
    zoneId: exactZone(
      value.zoneId,
      context.zoneId,
      "entity visibility exit"
    )
  };
}

export function validateWorldSnapshot(payload: unknown): NormalizedWorldSnapshotPayload {
  const value = record(payload, "world snapshot");
  const zoneId = identifier(value.zoneId, "world snapshot zoneId");
  const player = validateSelfPlayerSnapshotValue(value.player, zoneId);
  const context = { playerId: player.playerId, zoneId };

  const players = array(value.players, "world snapshot players").map((entry) =>
    validatePublicPlayerState(entry, context)
  );
  assertUnique(players.map((entry) => entry.playerId), "world snapshot player");

  const monsters = validateMonsterStates(
    { monsters: value.monsters },
    context
  );
  const npcs = validateNPCs(value.npcs, zoneId);
  const lootContainers = array(
    value.lootContainers,
    "world snapshot lootContainers"
  ).map((entry) => validateLootState(entry, context));
  assertUnique(
    lootContainers.map((entry) => entry.containerId),
    "world snapshot loot container"
  );
  validateQuestJournal(value.quests);

  return {
    zoneId,
    player,
    players,
    monsters,
    npcs,
    lootContainers,
    quests: value.quests
  };
}

export function validateSelfPlayerState(
  payload: unknown,
  context: ActiveWorldContext
): SelfPlayerState {
  const value = validateSelfPlayerValue(payload, context.zoneId);
  if (value.playerId !== context.playerId) {
    fail("self player identity does not match the active player");
  }
  return value;
}

export function validatePublicPlayerState(
  payload: unknown,
  context: ActiveWorldContext
): PublicPlayerState {
  const value = record(payload, "public player state");
  const playerId = identifier(value.playerId, "public player playerId");
  if (playerId === context.playerId) {
    fail("public player state cannot use the local player ID");
  }
  const zoneId = exactZone(value.zoneId, context.zoneId, "public player");
  return {
    revision: positiveSafeInteger(value.revision, "public player revision"),
    playerId,
    name: text(value.name, "public player name"),
    zoneId,
    position: position(value.position, "public player position"),
    level: positiveSafeInteger(value.level, "public player level"),
    alive: boolean(value.alive, "public player alive")
  };
}

export function validateMonsterStates(
  payload: unknown,
  context: ActiveWorldContext
): AuthoritativeMonsterState[] {
  const value = record(payload, "monster state payload");
  const states = array(value.monsters, "monster state monsters").map((entry) =>
    validateMonsterState(entry, context.zoneId)
  );
  assertUnique(states.map((entry) => entry.monsterId), "monster state");
  return states;
}

export function validateMonsterRemoval(
  payload: unknown,
  context: ActiveWorldContext
): MonsterRemoval {
  const value = record(payload, "monster removal");
  return {
    monsterId: identifier(value.monsterId, "monster removal monsterId"),
    zoneId: exactZone(value.zoneId, context.zoneId, "monster removal"),
    revision: positiveSafeInteger(value.revision, "monster removal revision")
  };
}

export function validatePlayerRemoval(
  payload: unknown,
  context: ActiveWorldContext
): PlayerRemoval {
  const value = record(payload, "player removal");
  const playerId = identifier(value.playerId, "player removal playerId");
  if (playerId === context.playerId) {
    fail("player removal cannot remove the local player");
  }
  return {
    playerId,
    zoneId: exactZone(value.zoneId, context.zoneId, "player removal"),
    revision: positiveSafeInteger(value.revision, "player removal revision")
  };
}

export function validateLootState(
  payload: unknown,
  context: ActiveWorldContext
): LootContainerPayload {
  const value = record(payload, "loot state");
  const items = array(value.items, "loot items").map((entry) => {
    const item = record(entry, "loot item");
    const definition = record(item.definition, "loot item definition");
    identifier(definition.itemId, "loot definition itemId");
    text(definition.name, "loot definition name");
    text(definition.description, "loot definition description");
    identifier(definition.itemKind, "loot definition itemKind");
    return {
      instanceId: identifier(item.instanceId, "loot item instanceId"),
      itemId: identifier(item.itemId, "loot item itemId"),
      quantity: positiveSafeInteger(item.quantity, "loot item quantity"),
      definition: item.definition
    };
  });
  assertUnique(items.map((entry) => entry.instanceId), "loot item");

  return {
    revision: positiveSafeInteger(value.revision, "loot revision"),
    containerId: identifier(value.containerId, "loot containerId"),
    zoneId: exactZone(value.zoneId, context.zoneId, "loot"),
    position: position(value.position, "loot position"),
    items
  } as LootContainerPayload;
}

export function validateLootRemoval(
  payload: unknown,
  context: ActiveWorldContext
): LootRemoval {
  const value = record(payload, "loot removal");
  return {
    containerId: identifier(value.containerId, "loot removal containerId"),
    zoneId: exactZone(value.zoneId, context.zoneId, "loot removal"),
    revision: positiveSafeInteger(value.revision, "loot removal revision")
  };
}

export function validatePlayerCorrection(
  payload: unknown,
  context: ActiveWorldContext
): PlayerCorrection {
  const value = record(payload, "player correction");
  const playerId = identifier(value.playerId, "player correction playerId");
  if (playerId !== context.playerId) {
    fail("player correction identity does not match the active player");
  }
  return {
    playerId,
    x: finite(value.x, "player correction x"),
    y: finite(value.y, "player correction y"),
    reason: identifier(value.reason, "player correction reason")
  };
}

function validateSelfPlayerSnapshotValue(
  payload: unknown,
  expectedZoneId: string
): SelfPlayerSnapshot {
  const value = record(payload, "self player snapshot");
  return {
    ...validateSelfPlayerValue(value, expectedZoneId),
    position: position(value.position, "self player position")
  };
}

function validateSelfPlayerValue(
  payload: unknown,
  expectedZoneId: string
): SelfPlayerState {
  const value = record(payload, "self player state");
  const maxHp = positiveSafeInteger(value.maxHp, "self player maxHp");
  const maxMana = positiveSafeInteger(value.maxMana, "self player maxMana");
  const currentHp = resource(value.currentHp, maxHp, "self player currentHp");
  const currentMana = resource(value.currentMana, maxMana, "self player currentMana");
  return {
    revision: positiveSafeInteger(value.revision, "self player revision"),
    playerId: identifier(value.playerId, "self player playerId"),
    name: text(value.name, "self player name"),
    zoneId: exactZone(value.zoneId, expectedZoneId, "self player"),
    level: positiveSafeInteger(value.level, "self player level"),
    currentHp,
    maxHp,
    currentMana,
    maxMana,
    movementSpeedBasis: positiveFinite(
      value.movementSpeedBasis,
      "self player movementSpeedBasis"
    ),
    activeEffects: array(value.activeEffects, "self player activeEffects").map(
      validateSelfEffect
    )
  };
}

function validateSelfEffect(payload: unknown): SelfPlayerEffect {
  const value = record(payload, "self player effect");
  const effectType = identifier(value.effectType, "self player effectType");
  if (effectType !== "buff") {
    fail(`unknown self player effect type ${JSON.stringify(effectType)}`);
  }
  const movementSpeedPercent = optionalNonNegativeFinite(
    value.movementSpeedPercent,
    "self player movementSpeedPercent"
  );
  const elementMarkId = optionalIdentifier(
    value.elementMarkId,
    "self player elementMarkId"
  );
  return {
    effectType,
    ...(elementMarkId === undefined ? {} : { elementMarkId }),
    expiresAtUnix: nonNegativeSafeInteger(
      value.expiresAtUnix,
      "self player expiresAtUnix"
    ),
    ...(movementSpeedPercent === undefined ? {} : { movementSpeedPercent })
  };
}

function validateMonsterState(
  payload: unknown,
  expectedZoneId: string
): AuthoritativeMonsterState {
  const value = record(payload, "monster state");
  const maxHp = positiveSafeInteger(value.maxHp, "monster maxHp");
  const currentHp = resource(value.currentHp, maxHp, "monster currentHp");
  const state = identifier(value.state, "monster lifecycle state");
  if (!["idle", "chasing", "returning", "dead"].includes(state)) {
    fail(`unknown monster lifecycle state ${JSON.stringify(state)}`);
  }
  if ((state === "dead") !== (currentHp === 0)) {
    fail("monster dead lifecycle and health disagree");
  }
  const activeEffects = array(value.activeEffects, "monster activeEffects").map(
    (entry) => {
      const effect = record(entry, "monster effect");
      const effectType = identifier(effect.effectType, "monster effectType");
      if (!["burn", "slow", "root"].includes(effectType)) {
        fail(`unknown monster effect type ${JSON.stringify(effectType)}`);
      }
      const elementMarkId = optionalIdentifier(
        effect.elementMarkId,
        "monster elementMarkId"
      );
      return {
        effectType,
        ...(elementMarkId === undefined ? {} : { elementMarkId }),
        expiresAtUnix: nonNegativeSafeInteger(
          effect.expiresAtUnix,
          "monster expiresAtUnix"
        )
      };
    }
  );

  return {
    revision: positiveSafeInteger(value.revision, "monster revision"),
    monsterId: identifier(value.monsterId, "monsterId"),
    monsterType: identifier(value.monsterType, "monsterType"),
    zoneId: exactZone(value.zoneId, expectedZoneId, "monster"),
    position: position(value.position, "monster position"),
    currentHp,
    maxHp,
    state: state as AuthoritativeMonsterState["state"],
    activeEffects
  };
}

function validateNPCs(payload: unknown, expectedZoneId: string): NPCSnapshot[] {
  const npcs = array(payload, "world snapshot NPCs");
  const placementIds: string[] = [];
  for (const entry of npcs) {
    const npc = record(entry, "world snapshot NPC");
    placementIds.push(identifier(npc.placementId, "NPC placementId"));
    identifier(npc.npcId, "NPC npcId");
    text(npc.name, "NPC name");
    exactZone(npc.zoneId, expectedZoneId, "NPC");
    position(npc.position, "NPC position");
    positiveFinite(npc.bodyRadius, "NPC bodyRadius");
    positiveFinite(npc.interactionDistance, "NPC interactionDistance");
    identifier(npc.visualId, "NPC visualId");
  }
  assertUnique(placementIds, "world snapshot NPC placement");
  return npcs as NPCSnapshot[];
}

function validateQuestJournal(payload: unknown): asserts payload is QuestJournalSummary {
  const journal = record(payload, "quest journal");
  array(journal.activeQuests, "active quests");
  array(journal.questHistory, "quest history");
}

function position(payload: unknown, label: string): Vec2 {
  const value = record(payload, label);
  return {
    x: finite(value.x, `${label} x`),
    y: finite(value.y, `${label} y`)
  };
}

function exactZone(value: unknown, expected: string, label: string) {
  const zoneId = identifier(value, `${label} zoneId`);
  if (zoneId !== expected) {
    fail(`${label} belongs to zone ${JSON.stringify(zoneId)}, expected ${JSON.stringify(expected)}`);
  }
  return zoneId;
}

function record(value: unknown, label: string): Record<string, unknown> {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    fail(`${label} must be an object`);
  }
  return value as Record<string, unknown>;
}

function array(value: unknown, label: string): unknown[] {
  if (!Array.isArray(value)) {
    fail(`${label} must be an array`);
  }
  return value;
}

function identifier(value: unknown, label: string) {
  if (typeof value !== "string" || value.length === 0 || value.trim() !== value) {
    fail(`${label} must be a non-empty trimmed string`);
  }
  return value;
}

function optionalIdentifier(value: unknown, label: string) {
  if (value === undefined) return undefined;
  return identifier(value, label);
}

function text(value: unknown, label: string) {
  return identifier(value, label);
}

function finite(value: unknown, label: string) {
  if (typeof value !== "number" || !Number.isFinite(value)) {
    fail(`${label} must be finite`);
  }
  return value;
}

function positiveFinite(value: unknown, label: string) {
  const result = finite(value, label);
  if (result <= 0) fail(`${label} must be positive`);
  return result;
}

function optionalNonNegativeFinite(value: unknown, label: string) {
  if (value === undefined) return undefined;
  const result = finite(value, label);
  if (result < 0) fail(`${label} must not be negative`);
  return result;
}

function positiveSafeInteger(value: unknown, label: string) {
  if (!Number.isSafeInteger(value) || (value as number) <= 0) {
    fail(`${label} must be a positive safe integer`);
  }
  return value as number;
}

function nonNegativeSafeInteger(value: unknown, label: string) {
  if (!Number.isSafeInteger(value) || (value as number) < 0) {
    fail(`${label} must be a non-negative safe integer`);
  }
  return value as number;
}

function resource(value: unknown, max: number, label: string) {
  const result = nonNegativeSafeInteger(value, label);
  if (result > max) fail(`${label} cannot exceed its maximum`);
  return result;
}

function boolean(value: unknown, label: string) {
  if (typeof value !== "boolean") fail(`${label} must be boolean`);
  return value;
}

function assertUnique(values: string[], label: string) {
  const seen = new Set<string>();
  for (const value of values) {
    if (seen.has(value)) fail(`${label} ID ${JSON.stringify(value)} is duplicated`);
    seen.add(value);
  }
}

function fail(message: string): never {
  throw new Error(`Invalid authoritative message: ${message}`);
}
