import { describe, expect, it, vi } from "vitest";
import type {
  AuthoritativeMonsterState,
  LocalPlayerState,
  LootContainerPayload,
  PublicPlayerState,
  ServerMessage,
  WorldSnapshotMessage
} from "../shared/types";
import { GameClient } from "./GameClient";
import { ServerMessageApplicationGate } from "./network/ServerMessageApplicationGate";

type TestableGameClient = {
  handleServerMessage(message: ServerMessage): void | Promise<void>;
};

describe("GameClient entity revision convergence", () => {
  it("refuses stale authority while presentation and correction stay independent", async () => {
    const harness = createHarness();
    await harness.apply(snapshot(90));

    await harness.apply(monsterState(102, 4));
    await harness.apply(monsterState(101, 8));
    expect(harness.monsters.get("monster")?.currentHp).toBe(4);

    await harness.apply({
      type: "monster_removed",
      payload: { monsterId: "monster", zoneId: "zone", revision: 103 }
    });
    await harness.apply(monsterState(102, 9));
    expect(harness.monsters.has("monster")).toBe(false);

    await harness.apply(monsterState(104, 10));
    await harness.apply({
      type: "monster_removed",
      payload: { monsterId: "monster", zoneId: "zone", revision: 103 }
    });
    expect(harness.monsters.get("monster")?.revision).toBe(104);

    await harness.apply(selfState(110, 3));
    await harness.apply(selfState(109, 7));
    expect(harness.self.currentHp).toBe(3);

    await harness.apply(publicState(112, { x: 8, y: 8 }));
    await harness.apply(publicState(111, { x: 3, y: 3 }));
    expect(harness.players.get("other")?.position).toEqual({ x: 8, y: 8 });

    await harness.apply(lootState(115, "new"));
    await harness.apply(lootState(114, "old"));
    await harness.apply({
      type: "loot_container_removed",
      payload: { containerId: "loot", zoneId: "zone", revision: 114 }
    });
    expect(harness.loot.get("loot")?.items[0]?.instanceId).toBe("new");
    expect(harness.removeLoot).not.toHaveBeenCalled();

    await harness.apply(monsterState(104, 1));
    expect(harness.applyMonsterUpserts).toHaveBeenCalledTimes(2);

    await harness.apply({
      type: "attack_result",
      payload: {
        attackerId: "self",
        targetId: "monster",
        attackerPosition: { x: 1, y: 1 },
        targetPosition: { x: 3, y: 3 },
        outcome: "hit",
        damage: 1,
        attackHand: "main_hand"
      }
    });
    expect(harness.applyAttackResult).toHaveBeenCalledTimes(1);

    await harness.apply({
      type: "player_position_correction",
      payload: {
        playerId: "self",
        x: 9,
        y: 9,
        reason: "movement_too_fast"
      }
    });
    expect(harness.applyCorrection).toHaveBeenCalledTimes(1);
    expect(harness.self.revision).toBe(110);
  });

  it("applies mixed monster revisions independently within one batch", async () => {
    const harness = createHarness();
    const baseline = snapshot(90);
    await harness.apply(baseline);
    const monster = baseline.payload.monsters[0];

    await harness.apply({
      type: "monster_state",
      payload: {
        monsters: [
          { ...monster, revision: 102, currentHp: 4 },
          {
            ...monster,
            monsterId: "other-monster",
            revision: 205,
            currentHp: 8
          }
        ]
      }
    });
    await harness.apply({
      type: "monster_state",
      payload: {
        monsters: [
          { ...monster, revision: 101, currentHp: 9 },
          {
            ...monster,
            monsterId: "other-monster",
            revision: 206,
            currentHp: 3
          }
        ]
      }
    });

    expect(harness.monsters.get("monster")).toMatchObject({
      revision: 102,
      currentHp: 4
    });
    expect(harness.monsters.get("other-monster")).toMatchObject({
      revision: 206,
      currentHp: 3
    });
    expect(harness.applyMonsterUpserts.mock.calls.at(-1)?.[0]).toEqual([
      expect.objectContaining({
        monsterId: "other-monster",
        revision: 206
      })
    ]);
  });

  it("replaces old-zone ledgers with a complete transition snapshot", async () => {
    const harness = createHarness();
    await harness.apply(snapshot(100));
    await harness.apply({
      type: "monster_removed",
      payload: { monsterId: "old", zoneId: "zone", revision: 500 }
    });

    const next = snapshot(10, "next-zone");
    next.payload.monsters = [{
      ...next.payload.monsters[0],
      monsterId: "old",
      zoneId: "next-zone",
      revision: 11
    }];
    await harness.apply(next);
    await harness.apply({
      type: "monster_state",
      payload: {
        monsters: [{
          ...next.payload.monsters[0],
          currentHp: 7,
          revision: 12
        }]
      }
    });
    expect(harness.monsters.get("old")).toMatchObject({
      zoneId: "next-zone",
      revision: 12,
      currentHp: 7
    });
  });

  it("throws on malformed revisions before applying state", async () => {
    const harness = createHarness();
    await harness.apply(snapshot(100));
    const before = harness.monsters.get("monster");

    expect(() => harness.applySync({
      type: "monster_state",
      payload: {
        monsters: [{
          ...before!,
          revision: 1.5
        }]
      }
    })).toThrow(/Invalid authoritative message/);
    expect(harness.monsters.get("monster")).toEqual(before);
  });

  it("validates a complete snapshot baseline before scene or loot replacement", async () => {
    const harness = createHarness();
    await harness.apply(snapshot(100));
    const beforeSelf = harness.self;
    const beforeMonster = harness.monsters.get("monster");
    const invalid = snapshot(200, "next-zone");
    invalid.payload.player.revision = 0;

    await expect(harness.apply(invalid)).rejects.toThrow(
      /Invalid authoritative message/
    );
    expect(harness.applyWorldSnapshot).toHaveBeenCalledTimes(1);
    expect(harness.applyLootSnapshot).toHaveBeenCalledTimes(1);
    expect(harness.self).toEqual(beforeSelf);
    expect(harness.monsters.get("monster")).toEqual(beforeMonster);
  });

  it("turns an invalid authoritative revision into application-gate termination", () => {
    const harness = createHarness();
    const terminal = vi.fn();
    const gate = new ServerMessageApplicationGate({
      apply: (message) => harness.applySync(message),
      onTerminal: terminal
    });
    const invalid = monsterState(1.5, 5);

    expect(gate.submit(invalid, 100)).toBe(false);
    expect(terminal).toHaveBeenCalledTimes(1);
    expect(terminal.mock.calls[0]?.[0].message).toMatch(
      /Invalid authoritative message/
    );
    expect(gate.submit(monsterState(2, 4), 100)).toBe(false);
    expect(harness.applyMonsterUpserts).not.toHaveBeenCalled();
  });
});

function createHarness() {
  let self = toLocalPlayer(snapshot(100).payload.player);
  const players = new Map<string, PublicPlayerState>();
  const monsters = new Map<string, AuthoritativeMonsterState>();
  const loot = new Map<string, LootContainerPayload>();
  const applyMonsterUpserts = vi.fn((states: AuthoritativeMonsterState[]) => {
    for (const state of states) monsters.set(state.monsterId, state);
  });
  const removeLoot = vi.fn((message: { payload: { containerId: string } }) => {
    loot.delete(message.payload.containerId);
  });
  const applyAttackResult = vi.fn();
  const applyCorrection = vi.fn();

  const applyWorldSnapshot = vi.fn(
    async (payload: WorldSnapshotMessage["payload"]) => {
      self = toLocalPlayer(payload.player);
      players.clear();
      monsters.clear();
      for (const player of payload.players) players.set(player.playerId, player);
      for (const monster of payload.monsters) {
        monsters.set(monster.monsterId, monster);
      }
    }
  );
  const scene = {
    applyWorldSnapshot,
    authoritativePlayerState: () => self,
    playerSnapshot: () => self,
    applySelfPlayerState(state: Omit<LocalPlayerState, "position">) {
      self = { ...state, position: self.position };
      return self;
    },
    applyPublicPlayerState(state: PublicPlayerState) {
      players.set(state.playerId, state);
    },
    applyPlayerLeft(message: { payload: { playerId: string } }) {
      players.delete(message.payload.playerId);
    },
    applyMonsterUpserts,
    removeAuthoritativeMonster(monsterId: string) {
      monsters.delete(monsterId);
    }
  };
  const applyLootSnapshot = vi.fn((containers: LootContainerPayload[]) => {
    loot.clear();
    for (const container of containers) {
      loot.set(container.containerId, container);
    }
  });
  const lootController = {
    applySnapshot: applyLootSnapshot,
    applyContainer(message: { payload: LootContainerPayload }) {
      loot.set(message.payload.containerId, message.payload);
    },
    removeContainer: removeLoot
  };

  const client = new GameClient({
    root: {} as HTMLDivElement,
    characterId: "self",
    accessToken: "token",
    loadCharacterSummary: async () => {
      throw new Error("not used");
    },
    isFirstLogin: false,
    onBackToCharacters: () => {},
    onTerminal: () => {}
  });
  Object.assign(client as object, {
    scene,
    lootController,
    targetController: {
      syncWithScene: vi.fn(),
      handleMonsterRemoved: vi.fn()
    },
    battleController: {
      applyAttackResult,
      applyMonsterAttackResult: vi.fn(),
      applySpellResult: vi.fn()
    },
    playerController: {
      applyCorrection,
      resetLastSentPosition: vi.fn()
    }
  });
  const testable = client as unknown as TestableGameClient;

  return {
    get self() {
      return self;
    },
    players,
    monsters,
    loot,
    applyMonsterUpserts,
    removeLoot,
    applyAttackResult,
    applyCorrection,
    applyWorldSnapshot,
    applyLootSnapshot,
    apply(message: ServerMessage) {
      return Promise.resolve(testable.handleServerMessage(message));
    },
    applySync(message: ServerMessage) {
      return testable.handleServerMessage(message);
    }
  };
}

function snapshot(revision: number, zoneId = "zone"): WorldSnapshotMessage {
  return {
    type: "world_snapshot",
    payload: {
      zoneId,
      player: {
        revision,
        playerId: "self",
        name: "Self",
        zoneId,
        position: { x: 1, y: 1 },
        level: 1,
        currentHp: 10,
        maxHp: 10,
        currentMana: 10,
        maxMana: 10,
        movementSpeedBasis: 1,
        activeEffects: []
      },
      players: [{
        revision: revision + 1,
        playerId: "other",
        name: "Other",
        zoneId,
        position: { x: 2, y: 2 },
        level: 1,
        alive: true
      }],
      monsters: [{
        revision: revision + 2,
        monsterId: "monster",
        monsterType: "slime",
        zoneId,
        position: { x: 3, y: 3 },
        currentHp: 10,
        maxHp: 10,
        state: "idle",
        activeEffects: []
      }],
      npcs: [],
      lootContainers: [{
        revision: revision + 3,
        containerId: "loot",
        zoneId,
        position: { x: 4, y: 4 },
        items: []
      }],
      quests: { activeQuests: [], questHistory: [] }
    }
  };
}

function monsterState(revision: number, currentHp: number): ServerMessage {
  return {
    type: "monster_state",
    payload: {
      monsters: [{
        revision,
        monsterId: "monster",
        monsterType: "slime",
        zoneId: "zone",
        position: { x: 3, y: 3 },
        currentHp,
        maxHp: 10,
        state: currentHp === 0 ? "dead" : "idle",
        activeEffects: []
      }]
    }
  };
}

function selfState(revision: number, currentHp: number): ServerMessage {
  const { position: _position, ...state } = snapshot(revision).payload.player;
  return {
    type: "self_player_state",
    payload: { ...state, revision, currentHp }
  };
}

function publicState(revision: number, position: { x: number; y: number }): ServerMessage {
  return {
    type: "player_state",
    payload: {
      ...snapshot(revision).payload.players[0],
      revision,
      position
    }
  };
}

function lootState(revision: number, instanceId: string): ServerMessage {
  return {
    type: "loot_container_updated",
    payload: {
      revision,
      containerId: "loot",
      zoneId: "zone",
      position: { x: 4, y: 4 },
      items: [{
        instanceId,
        itemId: "herb",
        quantity: 1,
        definition: {
          itemId: "herb",
          name: "Herb",
          description: "Herb",
          itemKind: "ingredient"
        }
      }]
    }
  };
}

function toLocalPlayer(
  player: WorldSnapshotMessage["payload"]["player"]
): LocalPlayerState {
  return {
    ...player,
    position: { ...player.position }
  };
}
