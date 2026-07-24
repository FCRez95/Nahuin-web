import { describe, expect, it, vi } from "vitest";
import type {
  NPCActionFailedMessage,
  NPCActionSucceededMessage,
  PlayerSnapshot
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

function player(playerId: string, currentHp = 25): PlayerSnapshot {
  return {
    playerId,
    name: playerId,
    zoneId: "rookguard_zone2",
    position: { x: 10, y: 10 },
    currentHp,
    currentMana: 20,
    characterLevel: { level: 1, currentExperience: 0, experienceToNext: 100 },
    stats: {
      maxHp: 100,
      maxMana: 20,
      baseAttackPower: 1,
      baseAttackInterval: 1,
      baseAttackRange: 1,
      baseMovementSpeed: 1,
      baseDodgeChance: 0,
      baseBlockChance: 0,
      baseDefense: 0,
      hpRegen: 0,
      manaRegen: 0
    }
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
      npcId: "rookguard_healer",
      actionId: "heal",
      healing: { amount, currentHp: 100, maxHp: 100 }
    }
  };
}

function failure(requestId: string): NPCActionFailedMessage {
  return {
    type: "npc_action_failed",
    payload: {
      requestId,
      npcId: "rookguard_healer",
      actionId: "heal",
      reason: "out_of_range"
    }
  };
}

function harness(sendResult = true) {
  const clock = fakeClock();
  let local = player("local");
  const remotes = new Map([["remote", player("remote")]]);
  const sendPerformNPCAction = vi.fn(() => sendResult);
  const updatePlayerVitals = vi.fn((currentHp: number, maxHp: number) => {
    local.currentHp = currentHp;
    local.stats.maxHp = maxHp;
    return local;
  });
  const updateRemotePlayerVitals = vi.fn((playerId: string, currentHp: number, maxHp: number) => {
    const remote = remotes.get(playerId);
    if (!remote) return undefined;
    remote.currentHp = currentHp;
    remote.stats.maxHp = maxHp;
    return remote;
  });
  const showFloatingText = vi.fn();
  const setPlayer = vi.fn();
  const options: NPCActionControllerOptions = {
    connection: { sendPerformNPCAction },
    scene: {
      playerSnapshot: () => local,
      updatePlayerVitals,
      updateRemotePlayerVitals,
      showFloatingText
    },
    shell: { setPlayer },
    clock: clock.clock
  };
  return {
    controller: new NPCActionController(options),
    clock,
    sendPerformNPCAction,
    updatePlayerVitals,
    updateRemotePlayerVitals,
    showFloatingText,
    setPlayer,
    local: () => local
  };
}

describe("NPCActionController", () => {
  it("correlates success by request, local player, NPC, and action while applying local vitals", async () => {
    const test = harness();
    const pending = test.controller.perform("rookguard_healer", "heal");
    expect(test.sendPerformNPCAction).toHaveBeenCalledWith(
      "rookguard_healer",
      "heal",
      "npc-action-1"
    );
    expect(test.controller.applySucceeded(success("npc-action-1"))).toBe(
      "correlated_success"
    );
    await expect(pending).resolves.toBe(true);
    expect(test.local().currentHp).toBe(100);
    expect(test.setPlayer).toHaveBeenCalledWith(test.local());
    expect(test.showFloatingText).toHaveBeenCalledWith(
      test.local().position,
      "+75",
      0x22c55e
    );
  });

  it("does not resolve another player's colliding request sequence", async () => {
    const test = harness();
    const pending = test.controller.perform("rookguard_healer", "heal");
    expect(
      test.controller.applySucceeded(success("npc-action-1", "remote", 20))
    ).toBe("broadcast_or_late");
    expect(test.updateRemotePlayerVitals).toHaveBeenCalledWith("remote", 100, 100);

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
    const timedPending = timed.controller.perform("rookguard_healer", "heal");
    timed.clock.advance(NPC_ACTION_TIMEOUT_MS);
    await expect(timedPending).resolves.toBe(false);
    expect(timed.controller.applySucceeded(success("npc-action-1", "local", 10))).toBe(
      "broadcast_or_late"
    );
    expect(timed.updatePlayerVitals).toHaveBeenCalledWith(100, 100);

    const unsent = harness(false);
    await expect(unsent.controller.perform("rookguard_healer", "heal")).resolves.toBe(false);

    const invalidated = harness();
    const invalidatedPending = invalidated.controller.perform("rookguard_healer", "heal");
    invalidated.controller.invalidateGeneration();
    await expect(invalidatedPending).resolves.toBe(false);

    const destroyed = harness();
    const destroyedPending = destroyed.controller.perform("rookguard_healer", "heal");
    destroyed.controller.destroy();
    await expect(destroyedPending).resolves.toBe(false);
    expect(destroyed.controller.applySucceeded(success("npc-action-1"))).toBe("ignored");
  });

  it("updates remote zero-healing vitals without showing a misleading +0", () => {
    const test = harness();
    expect(test.controller.applySucceeded(success("other-session", "remote", 0))).toBe(
      "broadcast_or_late"
    );
    expect(test.updateRemotePlayerVitals).toHaveBeenCalledWith("remote", 100, 100);
    expect(test.showFloatingText).not.toHaveBeenCalled();
  });
});
