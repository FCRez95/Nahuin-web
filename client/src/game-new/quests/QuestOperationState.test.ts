import { describe, expect, it, vi } from "vitest";
import {
  QUEST_ACCEPT_TIMEOUT_MS,
  QUEST_COMPLETE_TIMEOUT_MS,
  QuestOperationState,
  type QuestOperationClock
} from "./QuestOperationState";

function fakeClock() {
  let next = 0;
  let now = 0;
  const callbacks = new Map<number, { callback: () => void; due: number }>();
  const clock: QuestOperationClock = {
    setTimeout(callback, delayMs) {
      const id = ++next;
      callbacks.set(id, { callback, due: now + delayMs });
      return id;
    },
    clearTimeout(handle) {
      callbacks.delete(handle as number);
    }
  };
  return {
    clock,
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

describe("QuestOperationState", () => {
  it("settles a correlated operation exactly once", () => {
    const fake = fakeClock();
    const settle = vi.fn();
    const state = new QuestOperationState(fake.clock);
    expect(state.begin("accept", "one", 10000, settle)).toBe(true);
    expect(state.begin("complete", "two", 20000, settle)).toBe(false);
    expect(state.receive("accept", "one", true)).toBe("correlated_success");
    expect(state.receive("accept", "one", true)).toBe("duplicate_or_unknown");
    fake.advance(QUEST_COMPLETE_TIMEOUT_MS);
    expect(settle).toHaveBeenCalledTimes(1);
    expect(settle).toHaveBeenCalledWith(true);
  });

  it("classifies timeout and generation results as late", () => {
    const fake = fakeClock();
    const first = vi.fn();
    const second = vi.fn();
    const state = new QuestOperationState(fake.clock);
    state.begin("complete", "timed", QUEST_COMPLETE_TIMEOUT_MS, first);
    fake.advance(QUEST_COMPLETE_TIMEOUT_MS);
    expect(first).toHaveBeenCalledWith(false);
    expect(state.receive("complete", "timed", true)).toBe("late_success");
    state.begin("accept", "replaced", 10000, second);
    state.invalidateGeneration();
    expect(second).toHaveBeenCalledWith(false);
    expect(state.receive("accept", "replaced", false)).toBe("late_failure");
  });

  it("keeps completion pending after the acceptance budget", () => {
    const fake = fakeClock();
    const settle = vi.fn();
    const state = new QuestOperationState(fake.clock);
    state.begin("complete", "slow-success", QUEST_COMPLETE_TIMEOUT_MS, settle);
    fake.advance(QUEST_ACCEPT_TIMEOUT_MS + 5_000);
    expect(settle).not.toHaveBeenCalled();
    expect(state.receive("complete", "slow-success", true)).toBe("correlated_success");
    expect(settle).toHaveBeenCalledWith(true);
  });

  it("settles send failure and teardown without duplicate callbacks", () => {
    const fake = fakeClock();
    const failed = vi.fn();
    const destroyed = vi.fn();
    const state = new QuestOperationState(fake.clock);
    state.begin("accept", "unsent", 10000, failed);
    state.sendFailed("unsent");
    state.sendFailed("unsent");
    expect(failed).toHaveBeenCalledTimes(1);
    state.begin("complete", "destroyed", 20000, destroyed);
    state.destroy();
    fake.advance(QUEST_COMPLETE_TIMEOUT_MS);
    expect(destroyed).toHaveBeenCalledTimes(1);
    expect(state.receive("complete", "destroyed", true)).toBe("duplicate_or_unknown");
  });
});
