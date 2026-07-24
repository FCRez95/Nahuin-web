import { describe, expect, it } from "vitest";
import type { PlayerSnapshot } from "../../shared/types";
import { mergeLearnedSkill, mergeSkillLevel } from "./skillProgression";

function player(runningLevel?: number): PlayerSnapshot {
  return {
    playerId: "player",
    name: "Player",
    zoneId: "rookguard_zone2",
    position: { x: 0, y: 0 },
    currentHp: 100,
    currentMana: 100,
    characterLevel: { level: 1, currentExperience: 0, experienceToNext: 100 },
    stats: {
      maxHp: 100,
      maxMana: 100,
      baseAttackPower: 5,
      baseAttackInterval: 1,
      baseAttackRange: 1,
      baseMovementSpeed: 1,
      baseDodgeChance: 0,
      baseBlockChance: 0,
      baseDefense: 0,
      hpRegen: 0,
      manaRegen: 0,
      skills:
        runningLevel === undefined
          ? {}
          : {
              running: {
                level: runningLevel,
                currentExperience: 7,
                experienceToNext: 50
              }
            }
    }
  };
}

describe("skill progression snapshot reconciliation", () => {
  it("applies Running learned progress even when completion is a replay", () => {
    const updated = mergeLearnedSkill(player(), {
      skillId: "running",
      newlyLearned: false,
      progress: { level: 1, currentExperience: 0, experienceToNext: 50 }
    });
    expect(updated.stats.skills?.running).toEqual({
      level: 1,
      currentExperience: 0,
      experienceToNext: 50
    });
  });

  it("never regresses a newer local Running level", () => {
    const original = player(3);
    expect(
      mergeLearnedSkill(original, {
        skillId: "running",
        newlyLearned: false,
        progress: { level: 2, currentExperience: 20, experienceToNext: 150 }
      })
    ).toBe(original);
  });

  it("applies the identified skill level immediately", () => {
    const updated = mergeSkillLevel(player(1), "running", 2);
    expect(updated.stats.skills?.running?.level).toBe(2);
    expect(updated.stats.skills?.running?.currentExperience).toBe(7);
  });

  it("leaves other skills to the authoritative menu refresh", () => {
    const original = player(1);
    expect(mergeSkillLevel(original, "axe_fighting", 2)).toBe(original);
    expect(
      mergeLearnedSkill(original, {
        skillId: "shield",
        newlyLearned: true,
        progress: { level: 1, currentExperience: 0, experienceToNext: 50 }
      })
    ).toBe(original);
  });
});
