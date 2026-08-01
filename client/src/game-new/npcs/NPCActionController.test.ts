import { describe, expect, it, vi } from "vitest";
import type {
  NPCActionFailedMessage,
  NPCActionSucceededMessage,
  LocalPlayerState,
  PublicPlayerState
} from "../../shared/types";
import {
  NPC_ACTION_TIMEOUT_MS,
  NPCActionController,
  type NPCActionControllerOptions
} from "./NPCActionController";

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

function player(playerId: string, currentHp = 25): LocalPlayerState {
  return {
    revision: 1,
    playerId,
    name: playerId,
    zoneId: "rookguard_zone2",
    position: { x: 10, y: 10 },
    currentHp,
    level: 1,
    maxHp: 100,
    currentMana: 20,
    maxMana: 20,
    movementSpeedBasis: 1,
    activeEffects: []
  };
}

function remotePlayer(playerId: string): PublicPlayerState {
  return {
    revision: 1,
    playerId,
    name: playerId,
    zoneId: "rookguard_zone2",
    position: { x: 10, y: 10 },
    level: 1,
    alive: true
  };
}

function success(
  requestId: string,
  playerId = "local",
  amount = 75
): NPCActionSucceededMessage {
  return {
    type: "npc_action_succeeded",
    payload: {
      requestId,
      playerId,
      placementId: "rookguard_healer_1",
      actionId: "heal",
      healing: { amount }
    }
  };
}

function failure(requestId: string): NPCActionFailedMessage {
  return {
    type: "npc_action_failed",
    payload: {
      requestId,
      placementId: "rookguard_healer_1",
      actionId: "heal",
      reason: "out_of_range"
    }
  };
}

function harness(sendResult = true) {
  const clock = fakeClock();
  const local = player("local");
  const sendPerformNPCAction = vi.fn(() => sendResult);
  const options: NPCActionControllerOptions = {
    connection: { sendPerformNPCAction },
    scene: {
      playerSnapshot: () => local
    },
    clock: clock.clock
  };
  return {
    controller: new NPCActionController(options),
    clock,
    sendPerformNPCAction,
    local: () => local
  };
}

describe("NPCActionController", () => {
  it("correlates private success by request, local player, NPC, and action", async () => {
    const test = harness();
    const pending = test.controller.perform("rookguard_healer_1", "heal");
    expect(test.sendPerformNPCAction).toHaveBeenCalledWith(
      "rookguard_healer_1",
      "heal",
      "npc-action-1"
    );
    expect(test.controller.applySucceeded(success("npc-action-1"))).toBe(
      "correlated_success"
    );
    await expect(pending).resolves.toBe(true);
    expect(test.local().currentHp).toBe(25);
  });

  it("does not resolve another player's colliding request sequence", async () => {
    const test = harness();
    const pending = test.controller.perform("rookguard_healer_1", "heal");
    expect(
      test.controller.applySucceeded(success("npc-action-1", "remote", 20))
    ).toBe("broadcast_or_late");

    let settled = false;
    void pending.then(() => {
      settled = true;
    });
    await Promise.resolve();
    expect(settled).toBe(false);

    expect(test.controller.applyFailed(failure("npc-action-1"))).toBe(
      "correlated_failure"
    );
    await expect(pending).resolves.toBe(false);
  });

  it("handles timeout, late authority, send failure, invalidation, and destruction", async () => {
    const timed = harness();
    const timedPending = timed.controller.perform("rookguard_healer_1", "heal");
    timed.clock.advance(NPC_ACTION_TIMEOUT_MS);
    await expect(timedPending).resolves.toBe(false);
    expect(timed.controller.applySucceeded(success("npc-action-1", "local", 10))).toBe(
      "broadcast_or_late"
    );

    const unsent = harness(false);
    await expect(unsent.controller.perform("rookguard_healer_1", "heal")).resolves.toBe(false);

    const invalidated = harness();
    const invalidatedPending = invalidated.controller.perform("rookguard_healer_1", "heal");
    invalidated.controller.invalidateGeneration();
    await expect(invalidatedPending).resolves.toBe(false);

    const destroyed = harness();
    const destroyedPending = destroyed.controller.perform("rookguard_healer_1", "heal");
    destroyed.controller.destroy();
    await expect(destroyedPending).resolves.toBe(false);
    expect(destroyed.controller.applySucceeded(success("npc-action-1"))).toBe("ignored");
  });

  it("ignores an uncorrelated zero-healing private result", () => {
    const test = harness();
    expect(test.controller.applySucceeded(success("other-session", "remote", 0))).toBe(
      "broadcast_or_late"
    );
  });
});
