import { describe, expect, it } from "vitest";
import type { WorldSnapshotMessage } from "../../shared/types";
import { EntityRevisionLedger } from "./EntityRevisionLedger";

describe("EntityRevisionLedger", () => {
  it("accepts only strictly newer ordinary authority while allowing gaps", () => {
    const ledger = new EntityRevisionLedger();

    expect(ledger.acceptUpsert("monster", "entity", 10)).toBe(true);
    expect(ledger.acceptUpsert("monster", "entity", 10)).toBe(false);
    expect(ledger.acceptUpsert("monster", "entity", 9)).toBe(false);
    expect(ledger.acceptUpsert("monster", "entity", 100)).toBe(true);
    expect(ledger.revision("monster", "entity")).toBe(100);
  });

  it("lets tombstones dominate old state and newer same-ID state dominate tombstones", () => {
    const ledger = new EntityRevisionLedger();

    expect(ledger.acceptUpsert("monster", "entity", 10)).toBe(true);
    expect(ledger.acceptRemoval("monster", "entity", 12)).toBe(true);
    expect(ledger.acceptUpsert("monster", "entity", 11)).toBe(false);
    expect(ledger.acceptUpsert("monster", "entity", 13)).toBe(true);
    expect(ledger.acceptRemoval("monster", "entity", 12)).toBe(false);
    expect(ledger.revision("monster", "entity")).toBe(13);
  });

  it("keeps the same identifier independent across projection kinds", () => {
    const ledger = new EntityRevisionLedger();
    expect(ledger.acceptUpsert("self-player", "same", 2)).toBe(true);
    expect(ledger.acceptUpsert("public-player", "same", 1)).toBe(true);
    expect(ledger.acceptUpsert("monster", "same", 5)).toBe(true);
    expect(ledger.acceptUpsert("loot", "same", 3)).toBe(true);
    expect(ledger.revision("self-player", "same")).toBe(2);
    expect(ledger.revision("public-player", "same")).toBe(1);
    expect(ledger.revision("monster", "same")).toBe(5);
    expect(ledger.revision("loot", "same")).toBe(3);
  });

  it("forgets only one visibility projection and accepts same-revision reentry", () => {
    const ledger = new EntityRevisionLedger();
    ledger.acceptUpsert("public-player", "same", 8);
    ledger.acceptUpsert("monster", "same", 8);

    expect(ledger.forget("monster", "same")).toBe(true);
    expect(ledger.revision("public-player", "same")).toBe(8);
    expect(ledger.revision("monster", "same")).toBeUndefined();
    expect(ledger.acceptUpsert("monster", "same", 8)).toBe(true);
  });

  it.each([undefined, 0, -1, 1.5, Number.MAX_SAFE_INTEGER + 1])(
    "rejects invalid revision %s",
    (revision) => {
      const ledger = new EntityRevisionLedger();
      expect(() =>
        ledger.acceptUpsert("monster", "entity", revision as number)
      ).toThrow(/Invalid entity revision/);
      expect(ledger.revision("monster", "entity")).toBeUndefined();
    }
  );

  it("prepares snapshot replacement without mutating current maps", () => {
    const ledger = new EntityRevisionLedger();
    ledger.acceptRemoval("monster", "old", 50);
    ledger.acceptRemoval("loot", "old", 51);

    const baseline = ledger.prepareSnapshot(snapshot());
    expect(ledger.revision("monster", "old")).toBe(50);
    expect(ledger.revision("monster", "monster")).toBeUndefined();

    ledger.replaceSnapshot(baseline);
    expect(ledger.revision("monster", "old")).toBeUndefined();
    expect(ledger.revision("loot", "old")).toBeUndefined();
    expect(ledger.revision("self-player", "self")).toBe(10);
    expect(ledger.revision("public-player", "other")).toBe(11);
    expect(ledger.revision("monster", "monster")).toBe(12);
    expect(ledger.revision("loot", "loot")).toBe(13);
  });

  it("rejects malformed or duplicate snapshots atomically", () => {
    const ledger = new EntityRevisionLedger();
    ledger.acceptUpsert("monster", "existing", 7);
    const invalid = snapshot();
    invalid.monsters.push({ ...invalid.monsters[0] });

    expect(() => ledger.prepareSnapshot(invalid)).toThrow(/duplicate monster/);
    expect(ledger.revision("monster", "existing")).toBe(7);
  });
});

function snapshot(): WorldSnapshotMessage["payload"] {
  return {
    zoneId: "zone",
    player: {
      revision: 10,
      playerId: "self",
      name: "Self",
      zoneId: "zone",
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
      revision: 11,
      playerId: "other",
      name: "Other",
      zoneId: "zone",
      position: { x: 2, y: 2 },
      level: 1,
      alive: true
    }],
    monsters: [{
      revision: 12,
      monsterId: "monster",
      monsterType: "slime",
      zoneId: "zone",
      position: { x: 3, y: 3 },
      currentHp: 10,
      maxHp: 10,
      state: "idle",
      activeEffects: []
    }],
    npcs: [],
    lootContainers: [{
      revision: 13,
      containerId: "loot",
      zoneId: "zone",
      position: { x: 4, y: 4 },
      items: []
    }],
    quests: {
      activeQuests: [],
      questHistory: []
    }
  };
}
