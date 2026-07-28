import { describe, expect, it, vi } from "vitest";
import type { LootContainerPayload } from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";
import { LootController } from "./LootController";

describe("LootController.applySnapshot", () => {
  it("applies replacement baselines and keeps later incremental updates working", () => {
    const harness = createHarness();

    harness.controller.applySnapshot([loot("a", "item-a")]);
    expect([...harness.containers.keys()]).toEqual(["a"]);

    harness.controller.applySnapshot([
      loot("a", "item-a-updated"),
      loot("b", "item-b")
    ]);
    expect([...harness.containers.keys()]).toEqual(["a", "b"]);
    expect(harness.containers.get("a")?.items[0]?.instanceId).toBe("item-a-updated");

    harness.controller.applySnapshot([]);
    expect(harness.containers.size).toBe(0);

    harness.controller.applyContainer({
      type: "loot_container_spawned",
      payload: loot("late", "late-item")
    });
    expect(harness.containers.get("late")?.items[0]?.instanceId).toBe("late-item");
  });

  it("closes selection when replacement removes the selected container", () => {
    const harness = createHarness();
    const selected = loot("selected", "selected-item");
    harness.controller.applySnapshot([selected]);
    harness.visibleLoot = selected;

    expect(harness.controller.handleSceneTap({ x: 1, y: 1, pointerType: "mouse" })).toBe(
      true
    );
    harness.controller.selectItem("selected-item");
    harness.controller.applySnapshot([]);

    expect(harness.setLootContainer).toHaveBeenLastCalledWith(undefined, undefined);
  });

  it("refreshes a retained selection and clears only a missing selected item", () => {
    const harness = createHarness();
    const selected = loot("selected", "selected-item");
    harness.controller.applySnapshot([selected]);
    harness.visibleLoot = selected;
    harness.controller.handleSceneTap({ x: 1, y: 1, pointerType: "mouse" });
    harness.controller.selectItem("selected-item");

    const replacement = loot("selected", "replacement-item");
    harness.controller.applySnapshot([replacement]);

    expect(harness.setLootContainer).toHaveBeenLastCalledWith(replacement, undefined);
    harness.controller.pickAll();
    expect(harness.sendPickupLoot).toHaveBeenCalledWith(
      "player",
      "selected",
      true
    );
  });
});

function createHarness() {
  const containers = new Map<string, LootContainerPayload>();
  let visibleLoot: LootContainerPayload | undefined;
  const setLootContainer = vi.fn();
  const sendPickupLoot = vi.fn();
  const scene = {
    replaceLootContainers(incoming: LootContainerPayload[]) {
      containers.clear();
      for (const container of incoming) {
        containers.set(container.containerId, container);
      }
    },
    applyLootContainer(payload: LootContainerPayload) {
      containers.set(payload.containerId, payload);
      return { payload };
    },
    removeLootContainer(containerId: string) {
      return containers.delete(containerId);
    },
    lootById(containerId: string) {
      const payload = containers.get(containerId);
      return payload ? { payload } : undefined;
    },
    screenToWorld() {
      return { x: 1, y: 1 };
    },
    findLootAt() {
      return visibleLoot ? { payload: visibleLoot } : undefined;
    },
    playerSnapshot() {
      return { playerId: "player" };
    }
  };
  const controller = new LootController({
    scene: scene as unknown as GameScene,
    connection: { sendPickupLoot } as unknown as GameConnection,
    shell: { setLootContainer } as unknown as GameShell
  });

  return {
    controller,
    containers,
    setLootContainer,
    sendPickupLoot,
    get visibleLoot() {
      return visibleLoot;
    },
    set visibleLoot(payload: LootContainerPayload | undefined) {
      visibleLoot = payload;
    }
  };
}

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
