import { describe, expect, it } from "vitest";

import type { QuestCompletedMessage } from "../../shared/types";
import { formatQuestCompletedStatus } from "./questCompletionFormatting";

function payload(
  overrides: Partial<QuestCompletedMessage["payload"]> = {}
): QuestCompletedMessage["payload"] {
  return {
    requestId: "request",
    quest: {
      questId: "quest",
      title: "Quest",
      description: "Quest.",
      questGiverId: "giver",
      status: "completed",
      requirements: [],
      rewards: { experience: 25, items: [] },
      acceptedAtUnix: 1,
      completedAtUnix: 2
    },
    rewardExperience: 25,
    grantedItems: [],
    newlyCompleted: true,
    ...overrides
  };
}

describe("formatQuestCompletedStatus", () => {
  it("names item reward deltas without inventory stack identity", () => {
    expect(formatQuestCompletedStatus(payload({
      grantedItems: [{ itemId: "dual_coin", name: "Dual Coin", quantity: 1 }]
    }))).toBe("Quest complete: received 25 experience and Dual Coin");
  });

  it("formats plural reward quantities", () => {
    expect(formatQuestCompletedStatus(payload({
      rewardExperience: 0,
      grantedItems: [{ itemId: "dual_coin", name: "Dual Coin", quantity: 2 }]
    }))).toBe("Quest complete: received 2 Dual Coins");
  });

  it("preserves learned-skill lesson copy", () => {
    expect(formatQuestCompletedStatus(payload({
      learnedSkill: {
        skillId: "dual_wielding",
        progress: { level: 1, currentExperience: 0, experienceToNext: 100 },
        newlyLearned: true
      }
    }))).toBe(
      "Lesson complete: learned Dual Wielding and received 25 experience"
    );
  });
});
