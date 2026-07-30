import { describe, expect, it } from "vitest";
import { questGiverVisual } from "./questGiverVisuals";

describe("questGiverVisual", () => {
  it("provides the canonical instructor-brother style", () => {
    expect(questGiverVisual("rookguard_dual_wielding_instructor_brother")).toEqual({
      fill: 0x475569,
      outline: 0x0f172a,
      text: "#f8fafc",
      label: "Brother"
    });
    expect(questGiverVisual("unknown")).toBeUndefined();
  });
});
