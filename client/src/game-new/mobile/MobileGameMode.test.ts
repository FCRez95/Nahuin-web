import { describe, expect, it } from "vitest";
import { toGamePointerCoordinates } from "./MobileGameMode";

describe("toGamePointerCoordinates", () => {
  it("keeps shell and centered-stage coordinates separate", () => {
    const shell = {
      getBoundingClientRect: () => ({ left: 10, top: 20 })
    } as HTMLElement;
    const stage = {
      offsetLeft: 100,
      offsetTop: 40,
      clientWidth: 956,
      clientHeight: 440
    } as HTMLElement;

    expect(
      toGamePointerCoordinates(210, 160, shell, stage, false)
    ).toEqual({
      shellPoint: { x: 200, y: 140 },
      stagePoint: { x: 100, y: 100 },
      insideStage: true
    });
    expect(
      toGamePointerCoordinates(50, 160, shell, stage, false).insideStage
    ).toBe(false);
  });
});
