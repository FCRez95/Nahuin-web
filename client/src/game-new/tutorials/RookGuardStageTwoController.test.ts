import { describe, expect, it } from "vitest";
import type { QuestStatus, QuestSummary } from "../../shared/types";
import {
  hasRookGuardFirstQuest,
  ROOKGUARD_FIRST_QUEST_ID
} from "./RookGuardStageTwoController";

function quest(status: QuestStatus): QuestSummary {
  return {
    questId: ROOKGUARD_FIRST_QUEST_ID,
    title: "First Steps Beyond Stone",
    description: "Speak with Crys.",
    questGiverId: "rookguard_gateway_crystal",
    status,
    requirements: [],
    rewards: { experience: 25, items: [] },
    acceptedAtUnix: 1
  };
}

describe("hasRookGuardFirstQuest", () => {
  it.each(["active", "ready_to_turn_in"] as const)(
    "finds %s in active quests",
    (status) => {
      expect(hasRookGuardFirstQuest({ activeQuests: [quest(status)], questHistory: [] })).toBe(true);
    }
  );

  it("finds completed history and rejects absence", () => {
    expect(hasRookGuardFirstQuest({ activeQuests: [], questHistory: [quest("completed")] })).toBe(true);
    expect(hasRookGuardFirstQuest({ activeQuests: [], questHistory: [] })).toBe(false);
  });
});
