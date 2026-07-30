import { describe, expect, it, vi } from "vitest";

import type {
  CharacterSummaryResponse,
  ItemActionFailedMessage,
  ItemActionSucceededMessage,
  ItemDefinition
} from "../../shared/types";
import type { GameShell } from "../ui/GameShell";
import type { CharacterModalState } from "../ui/CharacterModal";
import {
  CHARACTER_ITEM_ACTION_TIMEOUT_MS,
  CharacterController,
  type CharacterControllerOptions
} from "./CharacterController";

const potion: ItemDefinition = {
  itemId: "weak_health_potion",
  name: "Weak Health Potion",
  description: "A small vial of crimson tonic that restores a modest amount of life.",
  itemKind: "consumable",
  consumable: { healthRestoreAmount: 25 }
};

const trainingSword: ItemDefinition = {
  itemId: "training_sword",
  name: "Training Sword",
  description: "A practice sword.",
  itemKind: "equipment",
  equipment: {
    equipmentType: "weapon",
    requiredLevel: 1,
    allowedSlots: ["main_hand", "off_hand"],
    attackPowerBonus: 5,
    defenseBonus: 0,
    attackInterval: 2.5,
    attackRange: 1,
    weaponSkillType: "sword_fighting",
    skillBonuses: {
      running: 0,
      dodging: 0,
      blocking: 0,
      unarmedCombat: 0,
      axeFighting: 0,
      swordFighting: 0,
      clubFighting: 0,
      distanceFighting: 0,
      shield: 0,
      magic: 0
    }
  }
};

function summary(quantity = 2, currentHp = 50): CharacterSummaryResponse {
  return {
    playerId: "local",
    name: "Local",
    zoneId: "rookguard_zone2",
    characterLevel: { level: 1, currentExperience: 0, experienceToNext: 100 },
    currentHp,
    maxHp: 100,
    currentMana: 20,
    maxMana: 20,
    coins: 3,
    skills: {},
    finalBattleStats: {
      maxHp: 100,
      maxMana: 20,
      attackPower: 1,
      defense: 0,
      dodgeChance: 0,
      blockChance: 0,
      attackInterval: 1,
      attackRange: 1,
      movementSpeed: 1
    },
    equipment: {},
    equippedItems: [],
    inventory: quantity > 0
      ? [{ instanceId: "potion-stack", quantity, definition: potion }]
      : [],
    magic: {
      ownedElements: [],
      paths: [],
      learnedMarks: [],
      specializationPoints: 0
    },
    quests: { activeQuests: [], questHistory: [] }
  };
}

function player() {
  return { playerId: "local" };
}

function success(
  requestId: string,
  authoritativeSummary = summary(1, 75)
): ItemActionSucceededMessage {
  return {
    type: "item_action_succeeded",
    payload: {
      requestId,
      action: "use",
      itemId: "weak_health_potion",
      healthRestored: 25,
      summary: authoritativeSummary
    }
  };
}

function failure(
  requestId: string,
  reason: ItemActionFailedMessage["payload"]["reason"] = "health_full"
): ItemActionFailedMessage {
  return {
    type: "item_action_failed",
    payload: { requestId, action: "use", reason }
  };
}

function fakeClock() {
  let next = 0;
  let now = 0;
  const callbacks = new Map<number, { callback: () => void; due: number }>();
  return {
    clock: {
      setTimeout(callback: () => void, delayMs: number) {
        const id = ++next;
        callbacks.set(id, { callback, due: now + delayMs });
        return id;
      },
      clearTimeout(handle: unknown) {
        callbacks.delete(handle as number);
      }
    },
    advance(elapsedMs: number) {
      now += elapsedMs;
      for (const [id, scheduled] of [...callbacks]) {
        if (scheduled.due <= now) {
          callbacks.delete(id);
          scheduled.callback();
        }
      }
    }
  };
}

function harness(sendResult = true) {
  type CharacterActions = Parameters<GameShell["bindCharacterActions"]>[0];

  let actions: CharacterActions | undefined;
  let state: CharacterModalState | undefined;
  let loadedSummary = summary();
  const clock = fakeClock();
  const sendPerformItemAction = vi.fn(() => sendResult);
  const loadCharacterSummary = vi.fn(async () => loadedSummary);
  const options: CharacterControllerOptions = {
    shell: {
      bindCharacterActions(incoming) {
        actions = incoming;
      },
      setCharacterState(incoming) {
        state = incoming;
      }
    },
    connection: {
      sendPerformItemAction,
      sendSpendMagicSpecializationPoint: vi.fn()
    },
    getPlayer: () => player(),
    loadCharacterSummary,
    clock: clock.clock
  };
  const controller = new CharacterController(options);

  return {
    controller,
    actions: () => actions!,
    state: () => state!,
    clock,
    loadCharacterSummary,
    sendPerformItemAction,
    setLoadedSummary(next: CharacterSummaryResponse) {
      loadedSummary = next;
    }
  };
}

async function openAndSelectPotion(test: ReturnType<typeof harness>) {
  await test.controller.openModal();
  test.actions().onSelectInventoryItem("potion-stack");
}

describe("CharacterController item actions", () => {
  it.each(["main_hand", "off_hand"] as const)(
    "sends the explicit %s slot selected by an equip button",
    async (equipmentSlot) => {
      const test = harness();
      const loaded = summary(0);
      loaded.inventory = [{
        instanceId: "training-sword-stack",
        quantity: 2,
        definition: trainingSword
      }];
      test.setLoadedSummary(loaded);
      await test.controller.openModal();
      test.actions().onSelectInventoryItem("training-sword-stack");

      test.actions().onEquipSelected(equipmentSlot);

      expect(test.sendPerformItemAction).toHaveBeenCalledWith("item-action-1", {
        action: "equip",
        inventoryItemId: "training-sword-stack",
        equipmentSlot
      });
    }
  );

  it("does not send an equip action for a slot the item does not allow", async () => {
    const test = harness();
    const loaded = summary(0);
    loaded.inventory = [{
      instanceId: "training-sword-stack",
      quantity: 1,
      definition: trainingSword
    }];
    test.setLoadedSummary(loaded);
    await test.controller.openModal();
    test.actions().onSelectInventoryItem("training-sword-stack");

    test.actions().onEquipSelected("head");

    expect(test.sendPerformItemAction).not.toHaveBeenCalled();
  });

  it("sends one correlated use and keeps a remaining stack selected on success", async () => {
    const test = harness();
    await openAndSelectPotion(test);

    test.actions().onUseSelected();
    test.actions().onUseSelected();

    expect(test.sendPerformItemAction).toHaveBeenCalledTimes(1);
    expect(test.sendPerformItemAction).toHaveBeenCalledWith("item-action-1", {
      action: "use",
      inventoryItemId: "potion-stack"
    });
    expect(test.state().itemActionPending).toBe(true);

    test.controller.applyItemActionSucceeded(success("unmatched"));
    expect(test.state().itemActionPending).toBe(true);

    test.controller.applyItemActionSucceeded(success("item-action-1"));
    expect(test.state().itemActionPending).toBe(false);
    expect(test.state().summary?.inventory[0]?.quantity).toBe(1);
    expect(test.state().selectedInventoryItemId).toBe("potion-stack");
    expect(test.state().itemActionStatus).toBe("Restored 25 life.");
  });

  it("clears a selection when authoritative success removes the stack", async () => {
    const test = harness();
    await openAndSelectPotion(test);
    test.actions().onUseSelected();

    test.controller.applyItemActionSucceeded(success("item-action-1", summary(0, 75)));

    expect(test.state().selectedInventoryItemId).toBeUndefined();
    expect(test.state().summary?.inventory).toEqual([]);
    expect(test.state().itemActionStatus).toBe("Restored 25 life.");
  });

  it("retains authority and maps a correlated failure", async () => {
    const test = harness();
    await openAndSelectPotion(test);
    const original = test.state().summary;
    test.actions().onUseSelected();

    test.controller.applyItemActionFailed(failure("other", "player_dead"));
    expect(test.state().itemActionPending).toBe(true);
    test.controller.applyItemActionFailed(failure("item-action-1"));

    expect(test.state().itemActionPending).toBe(false);
    expect(test.state().summary).toBe(original);
    expect(test.state().itemActionStatus).toBe("Your life is already full.");
    expect(test.state().itemActionStatusTone).toBe("error");
  });

  it("explains the off-hand weapon skill requirement without changing local authority", async () => {
    const test = harness();
    await openAndSelectPotion(test);
    const original = test.state().summary;
    test.actions().onUseSelected();

    test.controller.applyItemActionFailed(failure("item-action-1", "skill_requirement"));

    expect(test.state().itemActionPending).toBe(false);
    expect(test.state().summary).toBe(original);
    expect(test.state().itemActionStatus).toBe(
      "Learn Dual Wielding before equipping an off-hand weapon."
    );
    expect(test.state().itemActionStatusTone).toBe("error");
  });

  it("times out without retrying, refreshes, and accepts late authority", async () => {
    const test = harness();
    await openAndSelectPotion(test);
    test.actions().onUseSelected();

    test.clock.advance(CHARACTER_ITEM_ACTION_TIMEOUT_MS);
    await vi.waitFor(() => expect(test.loadCharacterSummary).toHaveBeenCalledTimes(2));

    expect(test.sendPerformItemAction).toHaveBeenCalledTimes(1);
    expect(test.state().itemActionPending).toBe(false);
    expect(test.state().itemActionStatus).toBe(
      "Item action was not confirmed. Refreshing character data."
    );

    test.controller.applyItemActionSucceeded(success("item-action-1"));
    expect(test.state().summary?.currentHp).toBe(75);
    expect(test.state().summary?.inventory[0]?.quantity).toBe(1);
  });

  it("ignores an old late response while a newer action is pending", async () => {
    const test = harness();
    await openAndSelectPotion(test);
    test.actions().onUseSelected();
    test.clock.advance(CHARACTER_ITEM_ACTION_TIMEOUT_MS);
    await vi.waitFor(() => expect(test.loadCharacterSummary).toHaveBeenCalledTimes(2));

    test.actions().onUseSelected();
    expect(test.sendPerformItemAction).toHaveBeenLastCalledWith("item-action-2", {
      action: "use",
      inventoryItemId: "potion-stack"
    });
    test.controller.applyItemActionSucceeded(success("item-action-1"));

    expect(test.state().itemActionPending).toBe(true);
    expect(test.state().summary?.currentHp).toBe(50);

    test.controller.applyItemActionSucceeded(success("item-action-2"));
    expect(test.state().itemActionPending).toBe(false);
    expect(test.state().summary?.currentHp).toBe(75);
  });

  it("invalidates late modal results on close and reports a send failure immediately", async () => {
    const closed = harness();
    await openAndSelectPotion(closed);
    closed.actions().onUseSelected();
    closed.controller.closeModal();
    await closed.controller.openModal();
    closed.controller.applyItemActionSucceeded(success("item-action-1"));

    expect(closed.state().summary?.currentHp).toBe(50);
    expect(closed.state().summary?.inventory[0]?.quantity).toBe(2);
    expect(closed.state().itemActionStatus).toBeUndefined();

    const unsent = harness(false);
    await openAndSelectPotion(unsent);
    unsent.actions().onUseSelected();

    expect(unsent.state().itemActionPending).toBe(false);
    expect(unsent.state().itemActionStatus).toBe("Could not send the item action.");
    expect(unsent.state().itemActionStatusTone).toBe("error");
  });
});
