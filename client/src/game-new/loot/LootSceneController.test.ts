import { Container, Texture } from "pixi.js";
import { describe, expect, it } from "vitest";
import type { GameplayMap, LootContainerPayload } from "../../shared/types";
import { LootSceneController } from "./LootSceneController";

describe("LootSceneController.replace", () => {
  it("creates, updates, removes, and clears a complete loot baseline", () => {
    const lootLayer = new Container();
    const controller = new LootSceneController({
      lootLayer,
      lootTexture: Texture.WHITE,
      map: testMap
    });

    controller.replace([loot("a", "item-a")]);
    const firstA = controller.container("a");
    expect(firstA?.payload.items[0]?.instanceId).toBe("item-a");
    expect(lootLayer.children).toHaveLength(1);

    controller.replace([loot("a", "item-a-2"), loot("b", "item-b")]);
    expect(controller.container("a")).toBe(firstA);
    expect(controller.container("a")?.payload.items[0]?.instanceId).toBe("item-a-2");
    expect(lootLayer.children).toHaveLength(2);

    controller.replace([loot("b", "item-b")]);
    expect(controller.container("a")).toBeUndefined();
    expect(firstA?.container.destroyed).toBe(true);
    expect(lootLayer.children).toHaveLength(1);

    controller.replace([]);
    expect(controller.container("b")).toBeUndefined();
    expect(lootLayer.children).toHaveLength(0);
  });

  it("rejects duplicate identifiers before mutating rendered state", () => {
    const lootLayer = new Container();
    const controller = new LootSceneController({
      lootLayer,
      lootTexture: Texture.WHITE,
      map: testMap
    });
    controller.replace([loot("stable", "item-stable")]);
    const stable = controller.container("stable");

    expect(() =>
      controller.replace([loot("duplicate", "first"), loot("duplicate", "second")])
    ).toThrow("duplicate loot container id: duplicate");
    expect(controller.container("stable")).toBe(stable);
    expect(controller.container("duplicate")).toBeUndefined();
    expect(lootLayer.children).toHaveLength(1);
  });
});

const testMap: GameplayMap = {
  zoneId: "zone_1",
  width: 4,
  height: 4,
  originX: 0,
  originY: 0,
  tiles: []
};

function loot(containerId: string, instanceId: string): LootContainerPayload {
  return {
    containerId,
    zoneId: "zone_1",
    sourceMonsterId: "monster",
    position: { x: 1, y: 1 },
    items: [{
      instanceId,
      itemId: "ingredient",
      quantity: 1,
      definition: {
        itemId: "ingredient",
        name: "Ingredient",
        description: "Test item",
        itemKind: "ingredient"
      }
    }]
  };
}
