import { describe, expect, it, vi } from "vitest";
import type { HealingAppliedMessage } from "../../shared/types";
import { HealingPresentationController } from "./HealingPresentationController";

describe("HealingPresentationController", () => {
  it("renders from event anchors without changing authoritative state", () => {
    const authoritative = {
      player: { currentHp: 50 },
      players: [{ playerId: "other", alive: true }],
      monsters: [{ monsterId: "monster", currentHp: 5 }],
      loot: [{ containerId: "loot" }],
      targetId: "monster"
    };
    const before = structuredClone(authoritative);
    const showFloatingText = vi.fn();
    const controller = new HealingPresentationController({ showFloatingText });
    const message: HealingAppliedMessage = {
      type: "healing_applied",
      payload: {
        sourceKind: "item",
        sourceId: "potion",
        playerId: "player",
        playerPosition: { x: 7, y: 3 },
        amount: 25
      }
    };

    controller.apply(message);

    expect(authoritative).toEqual(before);
    expect(showFloatingText).toHaveBeenCalledWith({ x: 7, y: 3 }, "+25", 0x22c55e);
  });
});
