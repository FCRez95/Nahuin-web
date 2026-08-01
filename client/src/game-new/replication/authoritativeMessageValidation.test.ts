import { describe, expect, it } from "vitest";
import {
  validateLootRemoval,
  validateLootState,
  validateMonsterRemoval,
  validateMonsterStates,
  validatePlayerCorrection,
  validatePlayerRemoval,
  validatePublicPlayerState,
  validateSelfPlayerState,
  validateWorldSnapshot
} from "./authoritativeMessageValidation";

const context = { playerId: "self", zoneId: "zone" };

function selfState() {
  return {
    revision: 10,
    playerId: "self",
    name: "Self",
    zoneId: "zone",
    level: 2,
    currentHp: 8,
    maxHp: 10,
    currentMana: 4,
    maxMana: 10,
    movementSpeedBasis: 1.2,
    activeEffects: [{
      effectType: "buff",
      elementMarkId: "air",
      expiresAtUnix: 100,
      movementSpeedPercent: 10
    }]
  };
}

function publicPlayer() {
  return {
    revision: 11,
    playerId: "other",
    name: "Other",
    zoneId: "zone",
    position: { x: 1, y: 2 },
    level: 3,
    alive: true
  };
}

function monster() {
  return {
    revision: 12,
    monsterId: "monster",
    monsterType: "slime",
    zoneId: "zone",
    position: { x: 3, y: 4 },
    currentHp: 5,
    maxHp: 10,
    state: "idle",
    activeEffects: [{
      effectType: "slow",
      elementMarkId: "water",
      expiresAtUnix: 100
    }]
  };
}

function loot() {
  return {
    revision: 13,
    containerId: "loot",
    zoneId: "zone",
    position: { x: 5, y: 6 },
    items: [{
      instanceId: "loot-item",
      itemId: "herb",
      quantity: 1,
      definition: {
        itemId: "herb",
        name: "Herb",
        description: "A herb.",
        itemKind: "ingredient"
      }
    }]
  };
}

describe("authoritative message validation", () => {
  it("validates every incremental authoritative payload", () => {
    expect(validateSelfPlayerState(selfState(), context).currentHp).toBe(8);
    expect(validatePublicPlayerState(publicPlayer(), context).playerId).toBe("other");
    expect(validateMonsterStates({ monsters: [monster()] }, context)).toHaveLength(1);
    expect(validateMonsterRemoval(
      { monsterId: "monster", zoneId: "zone", revision: 14 },
      context
    )).toEqual({ monsterId: "monster", zoneId: "zone", revision: 14 });
    expect(validateLootState(loot(), context).containerId).toBe("loot");
    expect(validateLootRemoval(
      { containerId: "loot", zoneId: "zone", revision: 15 },
      context
    )).toEqual({ containerId: "loot", zoneId: "zone", revision: 15 });
    expect(validatePlayerCorrection(
      { playerId: "self", x: 1, y: 2, reason: "blocked" },
      context
    )).toEqual({ playerId: "self", x: 1, y: 2, reason: "blocked" });
    expect(validatePlayerRemoval(
      { playerId: "other", zoneId: "zone", revision: 16 },
      context
    )).toEqual({ playerId: "other", zoneId: "zone", revision: 16 });
  });

  it("validates a complete baseline before returning it", () => {
    const payload = {
      zoneId: "zone",
      player: { ...selfState(), position: { x: 0, y: 0 } },
      players: [publicPlayer()],
      monsters: [monster()],
      npcs: [{
        placementId: "npc_1",
        npcId: "npc",
        name: "NPC",
        zoneId: "zone",
        position: { x: 2, y: 3 },
        bodyRadius: 0.3,
        interactionDistance: 2,
        visualId: "guide"
      }],
      lootContainers: [loot()],
      quests: { activeQuests: [], questHistory: [] }
    };
    expect(validateWorldSnapshot(payload)).toMatchObject({
      zoneId: "zone",
      player: { playerId: "self" }
    });
  });

  it("allows repeated NPC definitions but rejects repeated placement identities", () => {
    const npc = {
      placementId: "npc_1",
      npcId: "shared_npc",
      name: "Shared NPC",
      zoneId: "zone",
      position: { x: 2, y: 3 },
      bodyRadius: 0.3,
      interactionDistance: 2,
      visualId: "guide"
    };
    const payload = {
      zoneId: "zone",
      player: { ...selfState(), position: { x: 0, y: 0 } },
      players: [],
      monsters: [],
      npcs: [
        npc,
        { ...npc, placementId: "npc_2", position: { x: 4, y: 5 } }
      ],
      lootContainers: [],
      quests: { activeQuests: [], questHistory: [] }
    };

    expect(validateWorldSnapshot(payload).npcs.map((entry) => entry.placementId))
      .toEqual(["npc_1", "npc_2"]);
    expect(() => validateWorldSnapshot({
      ...payload,
      npcs: [npc, { ...npc, position: { x: 4, y: 5 } }]
    })).toThrow(/placement.*duplicated/);
  });

  it("accepts every installed monster type through the generic presentation contract", () => {
    const monsterTypes = ["orc", "rat", "slime", "troll", "wolf"];
    const validated = validateMonsterStates({
      monsters: monsterTypes.map((monsterType, index) => ({
        ...monster(),
        revision: 20 + index,
        monsterId: `installed-${monsterType}`,
        monsterType
      }))
    }, context);

    expect(validated.map((entry) => entry.monsterType)).toEqual(monsterTypes);
  });

  it.each([
    ["wrong self identity", () => validateSelfPlayerState(
      { ...selfState(), playerId: "wrong" },
      context
    )],
    ["wrong public zone", () => validatePublicPlayerState(
      { ...publicPlayer(), zoneId: "other-zone" },
      context
    )],
    ["public local collision", () => validatePublicPlayerState(
      { ...publicPlayer(), playerId: "self" },
      context
    )],
    ["non-finite monster position", () => validateMonsterStates({
      monsters: [{ ...monster(), position: { x: Number.NaN, y: 0 } }]
    }, context)],
    ["duplicate monster", () => validateMonsterStates({
      monsters: [monster(), monster()]
    }, context)],
    ["impossible health", () => validateMonsterStates({
      monsters: [{ ...monster(), currentHp: 11 }]
    }, context)],
    ["unknown lifecycle", () => validateMonsterStates({
      monsters: [{ ...monster(), state: "sleeping" }]
    }, context)],
    ["invalid effect", () => validateSelfPlayerState({
      ...selfState(),
      activeEffects: [{
        effectType: "buff",
        expiresAtUnix: -1,
        movementSpeedPercent: -1
      }]
    }, context)],
    ["wrong removal scope", () => validateMonsterRemoval(
      { monsterId: "monster", zoneId: "other-zone", revision: 14 },
      context
    )],
    ["missing revision", () => validateMonsterStates({
      monsters: [{ ...monster(), revision: undefined }]
    }, context)],
    ["unsafe revision", () => validateLootState({
      ...loot(),
      revision: Number.MAX_SAFE_INTEGER + 1
    }, context)],
    ["wrong correction identity", () => validatePlayerCorrection(
      { playerId: "other", x: 1, y: 2, reason: "blocked" },
      context
    )]
  ])("throws for %s", (_name, apply) => {
    expect(apply).toThrow(/Invalid authoritative message/);
  });

  it("rejects the complete baseline atomically when a later member is invalid", () => {
    const payload = {
      zoneId: "zone",
      player: { ...selfState(), position: { x: 0, y: 0 } },
      players: [publicPlayer(), { ...publicPlayer() }],
      monsters: [monster()],
      npcs: [],
      lootContainers: [],
      quests: { activeQuests: [], questHistory: [] }
    };
    expect(() => validateWorldSnapshot(payload)).toThrow(/duplicated/);
  });
});
