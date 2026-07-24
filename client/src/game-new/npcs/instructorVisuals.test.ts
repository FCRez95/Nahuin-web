import { describe, expect, it } from "vitest";
import { instructorVisual } from "./instructorVisuals";

describe("instructorVisual", () => {
  it("provides distinct labeled-circle styles for all four instructors", () => {
    const ids = [
      "rookguard_melee_weapons_instructor",
      "rookguard_ranged_weapons_instructor",
      "rookguard_support_skills_instructor",
      "rookguard_effective_combat_instructor"
    ];
    const visuals = ids.map((id) => instructorVisual(id));
    expect(visuals.map((visual) => visual?.label)).toEqual([
      "Melee",
      "Ranged",
      "Essencial",
      "Effective"
    ]);
    expect(new Set(visuals.map((visual) => visual?.fill)).size).toBe(4);
    expect(instructorVisual("unknown")).toBeUndefined();
  });
});
