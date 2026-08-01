import { describe, expect, it, vi } from "vitest";
import type { QuestStatus, QuestSummary } from "../../shared/types";
import type { NPCController } from "../npcs/NPCController";
import type { GameScene } from "../scene/GameScene";
import {
  hasRookGuardFirstQuest,
  ROOKGUARD_GATEWAY_CRYSTAL_NPC_ID,
  RookGuardStageTwoController,
  ROOKGUARD_STAGE_TWO_ZONE_ID,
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

describe("RookGuardStageTwoController", () => {
  it("finds the gateway by definition and interacts with its nearest placement", async () => {
    const nearestNPCByDefinition = vi.fn(() => ({
      snapshot: { placementId: "gateway_nearest" }
    }));
    const interact = vi.fn(async () => true);
    const controller = new RookGuardStageTwoController({
      scene: { nearestNPCByDefinition } as unknown as GameScene,
      npcs: { interact } as unknown as NPCController
    });

    controller.applyWorldSnapshot(ROOKGUARD_STAGE_TWO_ZONE_ID, false);

    await vi.waitFor(() => {
      expect(nearestNPCByDefinition).toHaveBeenCalledWith(
        ROOKGUARD_GATEWAY_CRYSTAL_NPC_ID
      );
      expect(interact).toHaveBeenCalledWith("gateway_nearest");
    });
    controller.destroy();
  });
});
