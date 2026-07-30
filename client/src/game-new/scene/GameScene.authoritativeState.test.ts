import { describe, expect, it, vi } from "vitest";
import type {
  AuthoritativeMonsterState,
  GameplayMap,
  PublicPlayerState,
  SelfPlayerSnapshot,
  WorldSnapshotMessage
} from "../../shared/types";
import { WorldBundleRegistry } from "../map/WorldBundleRepository";
import { GameScene } from "./GameScene";

const self: SelfPlayerSnapshot = {
  revision: 1,
  playerId: "self",
  name: "Self",
  zoneId: "zone",
  position: { x: 1, y: 2 },
  level: 1,
  currentHp: 10,
  maxHp: 10,
  currentMana: 10,
  maxMana: 10,
  movementSpeedBasis: 1,
  activeEffects: []
};

const other: PublicPlayerState = {
  revision: 1,
  playerId: "other",
  name: "Other",
  zoneId: "zone",
  position: { x: 3, y: 4 },
  level: 2,
  alive: true
};

const monster: AuthoritativeMonsterState = {
  revision: 1,
  monsterId: "monster",
  monsterType: "slime",
  zoneId: "zone",
  position: { x: 5, y: 6 },
  currentHp: 10,
  maxHp: 10,
  state: "idle",
  activeEffects: []
};

describe("GameScene authoritative application seams", () => {
  it("replaces complete self state while preserving predicted position", () => {
    const scene = new GameScene();
    scene.establishAuthoritativeBaseline(self, [other], [monster]);
    const updated = scene.applySelfPlayerState({
      ...self,
      currentHp: 4,
      activeEffects: [{
        effectType: "buff",
        expiresAtUnix: 100,
        movementSpeedPercent: 5
      }]
    });
    expect(updated.position).toEqual({ x: 1, y: 2 });
    expect(updated.currentHp).toBe(4);
    expect(updated.activeEffects).toHaveLength(1);
  });

  it("replaces public state and keeps alive as the collision fact", () => {
    const scene = new GameScene();
    scene.establishAuthoritativeBaseline(self, [other], []);
    scene.applyPublicPlayerState({
      ...other,
      position: { x: 8, y: 9 },
      alive: false
    });
    expect(scene.publicPlayerState("other")).toMatchObject({
      position: { x: 8, y: 9 },
      alive: false
    });
  });

  it("upserts by inclusion, retains dead state, and deletes only explicitly", () => {
    const scene = new GameScene();
    scene.establishAuthoritativeBaseline(self, [], [monster]);
    scene.applyMonsterUpserts([]);
    expect(scene.authoritativeMonsterState("monster")).toBeDefined();

    scene.applyMonsterUpserts([{ ...monster, currentHp: 0, state: "dead" }]);
    expect(scene.authoritativeMonsterState("monster")?.state).toBe("dead");

    scene.removeAuthoritativeMonster("monster", "zone");
    expect(scene.authoritativeMonsterState("monster")).toBeUndefined();

    scene.applyMonsterUpserts([monster]);
    expect(scene.authoritativeMonsterState("monster")?.state).toBe("idle");
  });

  it("checks an entire batch before mutating any monster", () => {
    const scene = new GameScene();
    scene.establishAuthoritativeBaseline(self, [], [monster]);
    expect(() => scene.applyMonsterUpserts([
      { ...monster, currentHp: 9 },
      { ...monster, monsterId: "wrong-zone", zoneId: "other" }
    ])).toThrow();
    expect(scene.authoritativeMonsterState("monster")?.currentHp).toBe(10);
  });

  it("throws before a baseline or on scope mismatch", () => {
    const scene = new GameScene();
    expect(() => scene.applySelfPlayerState(self)).toThrow();
    scene.establishAuthoritativeBaseline(self, [], []);
    expect(() => scene.applyPublicPlayerState({ ...other, zoneId: "other" })).toThrow();
    expect(() => scene.removeAuthoritativeMonster("monster", "other")).toThrow();
  });

  it("applies only the explicit local position correction", () => {
    const scene = new GameScene();
    scene.establishAuthoritativeBaseline(self, [], []);
    scene.applyPlayerCorrection({
      type: "player_position_correction",
      payload: {
        playerId: "self",
        x: 9,
        y: 8,
        reason: "movement_too_fast"
      }
    });
    expect(scene.authoritativePlayerState()).toEqual({
      ...self,
      position: { x: 9, y: 8 }
    });
  });

  it("resolves every snapshot transition from the installed registry", async () => {
    const maps = [
      fixtureMap("rookguard_zone1"),
      fixtureMap("rookguard_zone2"),
      fixtureMap("zone_1")
    ];
    const registry = new WorldBundleRegistry(
      "world-123456789abc",
      `sha256:${"a".repeat(64)}`,
      maps
    );
    const lookup = vi.spyOn(registry, "mapForZone");
    const scene = new GameScene();
    scene.installWorldBundle(registry);

    await scene.applyWorldSnapshot(snapshotPayload("rookguard_zone1"));
    await scene.applyWorldSnapshot(snapshotPayload("rookguard_zone2"));

    expect(lookup.mock.calls).toEqual([
      ["rookguard_zone1"],
      ["rookguard_zone2"]
    ]);
  });

  it("rejects an unknown snapshot zone as an application error", async () => {
    const scene = new GameScene();
    scene.installWorldBundle(new WorldBundleRegistry(
      "world-123456789abc",
      `sha256:${"a".repeat(64)}`,
      [
        fixtureMap("rookguard_zone1"),
        fixtureMap("rookguard_zone2"),
        fixtureMap("zone_1")
      ]
    ));

    await expect(
      scene.applyWorldSnapshot(snapshotPayload("unknown_zone"))
    ).rejects.toThrow('does not contain snapshot zone "unknown_zone"');
  });
});

function fixtureMap(zoneId: string): GameplayMap {
  return {
    zoneId,
    width: 2,
    height: 2,
    originX: 0,
    originY: 0,
    tiles: []
  };
}

function snapshotPayload(
  zoneId: string
): WorldSnapshotMessage["payload"] {
  return {
    zoneId,
    player: {
      ...self,
      zoneId
    },
    players: [],
    monsters: [],
    npcs: [],
    lootContainers: [],
    quests: {
      activeQuests: [],
      questHistory: []
    }
  };
}
