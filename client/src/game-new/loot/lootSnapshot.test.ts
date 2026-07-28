import { describe, expect, it } from "vitest";
import type { LootContainerPayload } from "../../shared/types";
import { validateLootSnapshot } from "./lootSnapshot";

describe("validateLootSnapshot", () => {
  it("accepts an empty or uniquely identified baseline", () => {
    expect(() => validateLootSnapshot([])).not.toThrow();
    expect(() => validateLootSnapshot([loot("a"), loot("b")])).not.toThrow();
  });

  it("rejects duplicate container identifiers", () => {
    expect(() => validateLootSnapshot([loot("a"), loot("a")])).toThrow(
      "duplicate loot container id: a"
    );
  });
});

function loot(containerId: string): LootContainerPayload {
  return {
    containerId,
    zoneId: "zone_1",
    sourceMonsterId: "monster",
    position: { x: 1, y: 1 },
    items: []
  };
}
