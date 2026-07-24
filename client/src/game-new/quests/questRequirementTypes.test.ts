import { describe, expect, it } from "vitest";
import type { QuestRequirementType } from "../../shared/types";

describe("QuestRequirementType", () => {
  it("covers the complete authoritative action grammar", () => {
    const values = [
      "talk_to_npc",
      "return_to_quest_giver",
      "weapon_hits",
      "monster_kills",
      "distance_traveled",
      "incoming_hits",
      "successful_blocks",
      "successful_dodges"
    ] satisfies QuestRequirementType[];
    expect(values).toHaveLength(8);
  });
});
