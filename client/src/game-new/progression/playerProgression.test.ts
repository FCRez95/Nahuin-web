import { describe, expect, it } from "vitest";
import type { PlayerSnapshot } from "../../shared/types";
import { mergePlayerProgression } from "./playerProgression";

function player(): PlayerSnapshot {
  return {
    playerId: "player",
    name: "Player",
    zoneId: "zone",
    position: { x: 4, y: 5 },
    currentHp: 73,
    currentMana: 41,
    characterLevel: { level: 1, currentExperience: 50, experienceToNext: 100 },
    stats: {
      maxHp: 100,
      maxMana: 100,
      baseAttackPower: 1,
      baseAttackInterval: 3,
      baseAttackRange: 1,
      baseMovementSpeed: 1,
      baseDodgeChance: 0,
      baseBlockChance: 0,
      baseDefense: 1,
      hpRegen: 0.5,
      manaRegen: 0.5
    },
    equipment: { mainHand: "axe" },
    activeEffects: [{ effectType: "buff", expiresAtUnix: 999 }]
  };
}

describe("mergePlayerProgression", () => {
  it("applies non-level XP and preserves unrelated state", () => {
    const current = player();
    const result = mergePlayerProgression(current, {
      characterLevel: { level: 1, currentExperience: 75, experienceToNext: 100 },
      maxHp: 105,
      maxMana: 106
    });
    expect(result.applied).toBe(true);
    expect(result.leveledUp).toBe(false);
    expect(result.player.position).toEqual(current.position);
    expect(result.player.currentHp).toBe(73);
    expect(result.player.equipment).toEqual(current.equipment);
    expect(result.player.activeEffects).toEqual(current.activeEffects);
    expect(result.player.stats.maxHp).toBe(105);
  });

  it("presents a level only once across duplicate message orders", () => {
    const incoming = {
      characterLevel: { level: 2, currentExperience: 0, experienceToNext: 400 },
      maxHp: 110,
      maxMana: 110
    };
    const first = mergePlayerProgression(player(), incoming);
    const duplicate = mergePlayerProgression(first.player, incoming);
    expect(first.leveledUp).toBe(true);
    expect(duplicate.applied).toBe(false);
    expect(duplicate.leveledUp).toBe(false);

    const xpFirst = mergePlayerProgression(player(), {
      characterLevel: { level: 1, currentExperience: 75, experienceToNext: 100 },
      maxHp: 105,
      maxMana: 105
    });
    const levelSecond = mergePlayerProgression(xpFirst.player, incoming);
    const olderAfterLevel = mergePlayerProgression(levelSecond.player, {
      characterLevel: { level: 1, currentExperience: 75, experienceToNext: 100 },
      maxHp: 105,
      maxMana: 105
    });
    expect(levelSecond.leveledUp).toBe(true);
    expect(olderAfterLevel.applied).toBe(false);
  });

  it("rejects equal and older projections", () => {
    const current = player();
    expect(mergePlayerProgression(current, {
      characterLevel: { ...current.characterLevel }, maxHp: 999, maxMana: 999
    }).player).toBe(current);
    expect(mergePlayerProgression(current, {
      characterLevel: { level: 1, currentExperience: 49, experienceToNext: 100 }, maxHp: 999, maxMana: 999
    }).player).toBe(current);
  });
});
