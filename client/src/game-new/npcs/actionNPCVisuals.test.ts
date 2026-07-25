import { describe, expect, it } from "vitest";
import { actionNPCVisual } from "./actionNPCVisuals";

describe("actionNPCVisual", () => {
  it("provides the canonical procedural Healer style", () => {
    expect(actionNPCVisual("rookguard_healer")).toEqual({
      fill: 0x0f766e,
      outline: 0x134e4a,
      text: "#ccfbf1",
      label: "Healer"
    });
    expect(actionNPCVisual("unknown")).toBeUndefined();
  });
});
