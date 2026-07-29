import { describe, expect, it, vi } from "vitest";
import type { ServerMessage } from "../../shared/types";
import {
  DEFAULT_MAX_PENDING_SERVER_MESSAGE_BYTES,
  DEFAULT_MAX_PENDING_SERVER_MESSAGES,
  ServerMessageApplicationGate
} from "./ServerMessageApplicationGate";

describe("ServerMessageApplicationGate", () => {
  it("applies ordinary messages immediately without an asynchronous delay", () => {
    const applied: string[] = [];
    const gate = new ServerMessageApplicationGate({
      apply: (message) => {
        applied.push(message.type);
      },
      onTerminal: vi.fn()
    });

    expect(gate.submit(message("monster_state"), 24)).toBe(true);
    expect(applied).toEqual(["monster_state"]);
  });

  it("does not apply monster_state before world_snapshot finishes", async () => {
    const snapshotFinished = deferred();
    const applied: string[] = [];
    const gate = new ServerMessageApplicationGate({
      apply: (incoming) => {
        applied.push(incoming.type);
        if (incoming.type === "world_snapshot") {
          return snapshotFinished.promise;
        }
      },
      onTerminal: vi.fn()
    });

    gate.submit(message("world_snapshot"), 100);
    gate.submit(message("monster_state"), 40);
    expect(applied).toEqual(["world_snapshot"]);

    snapshotFinished.resolve();
    await settleGate();
    expect(applied).toEqual(["world_snapshot", "monster_state"]);
  });

  it("retains FIFO order and treats a second snapshot as another barrier", async () => {
    const firstSnapshotFinished = deferred();
    const secondSnapshotFinished = deferred();
    const applied: string[] = [];
    let snapshotCount = 0;
    const gate = new ServerMessageApplicationGate({
      apply: (incoming) => {
        applied.push(incoming.type);
        if (incoming.type !== "world_snapshot") {
          return;
        }
        snapshotCount += 1;
        return snapshotCount === 1
          ? firstSnapshotFinished.promise
          : secondSnapshotFinished.promise;
      },
      onTerminal: vi.fn()
    });

    gate.submit(message("world_snapshot"), 100);
    gate.submit(message("player_joined"), 10);
    gate.submit(message("player_state"), 10);
    gate.submit(message("world_snapshot"), 100);
    gate.submit(message("monster_state"), 10);

    firstSnapshotFinished.resolve();
    await settleGate();
    expect(applied).toEqual([
      "world_snapshot",
      "player_joined",
      "player_state",
      "world_snapshot"
    ]);

    secondSnapshotFinished.resolve();
    await settleGate();
    expect(applied).toEqual([
      "world_snapshot",
      "player_joined",
      "player_state",
      "world_snapshot",
      "monster_state"
    ]);
  });

  it("becomes terminal and clears pending messages when application rejects", async () => {
    const snapshotFinished = deferred();
    const terminal = vi.fn();
    const applied: string[] = [];
    const gate = new ServerMessageApplicationGate({
      apply: (incoming) => {
        applied.push(incoming.type);
        if (incoming.type === "world_snapshot") {
          return snapshotFinished.promise;
        }
      },
      onTerminal: terminal
    });

    gate.submit(message("world_snapshot"), 100);
    gate.submit(message("monster_state"), 10);
    snapshotFinished.reject(new Error("map load failed"));
    await settleGate();

    expect(terminal).toHaveBeenCalledTimes(1);
    expect(terminal.mock.calls[0]?.[0]).toEqual(new Error("map load failed"));
    expect(applied).toEqual(["world_snapshot"]);
    expect(gate.submit(message("player_state"), 10)).toBe(false);
  });

  it("terminates and clears on the pending entry limit", async () => {
    const snapshotFinished = deferred();
    const terminal = vi.fn();
    const applied: string[] = [];
    const gate = new ServerMessageApplicationGate({
      apply: (incoming) => {
        applied.push(incoming.type);
        if (incoming.type === "world_snapshot") {
          return snapshotFinished.promise;
        }
      },
      onTerminal: terminal,
      maxPendingMessages: 2,
      maxPendingBytes: 100
    });

    gate.submit(message("world_snapshot"), 10);
    expect(gate.submit(message("player_joined"), 10)).toBe(true);
    expect(gate.submit(message("player_state"), 10)).toBe(true);
    expect(gate.submit(message("monster_state"), 10)).toBe(false);

    expect(terminal).toHaveBeenCalledTimes(1);
    expect(terminal.mock.calls[0]?.[0].message).toBe(
      "pending server message entry limit exceeded"
    );
    snapshotFinished.resolve();
    await settleGate();
    expect(applied).toEqual(["world_snapshot"]);
  });

  it("accepts the exact pending byte limit and terminates above it", async () => {
    const snapshotFinished = deferred();
    const terminal = vi.fn();
    const applied: string[] = [];
    const gate = new ServerMessageApplicationGate({
      apply: (incoming) => {
        applied.push(incoming.type);
        if (incoming.type === "world_snapshot") {
          return snapshotFinished.promise;
        }
      },
      onTerminal: terminal,
      maxPendingMessages: 10,
      maxPendingBytes: 5
    });

    gate.submit(message("world_snapshot"), 10);
    expect(gate.submit(message("player_joined"), 3)).toBe(true);
    expect(gate.submit(message("player_state"), 2)).toBe(true);
    expect(gate.submit(message("monster_state"), 1)).toBe(false);

    expect(terminal).toHaveBeenCalledTimes(1);
    expect(terminal.mock.calls[0]?.[0].message).toBe(
      "pending server message byte limit exceeded"
    );
    snapshotFinished.resolve();
    await settleGate();
    expect(applied).toEqual(["world_snapshot"]);
  });

  it("dispose clears pending work and prevents late snapshot completion", async () => {
    const snapshotFinished = deferred();
    const terminal = vi.fn();
    const applied: string[] = [];
    const gate = new ServerMessageApplicationGate({
      apply: (incoming) => {
        applied.push(incoming.type);
        if (incoming.type === "world_snapshot") {
          return snapshotFinished.promise;
        }
      },
      onTerminal: terminal
    });

    gate.submit(message("world_snapshot"), 100);
    gate.submit(message("monster_state"), 10);
    gate.dispose();
    snapshotFinished.resolve();
    await settleGate();

    expect(applied).toEqual(["world_snapshot"]);
    expect(terminal).not.toHaveBeenCalled();
    expect(gate.submit(message("player_state"), 10)).toBe(false);
  });

  it("uses the exact Stage 1 production defaults", () => {
    expect(DEFAULT_MAX_PENDING_SERVER_MESSAGES).toBe(256);
    expect(DEFAULT_MAX_PENDING_SERVER_MESSAGE_BYTES).toBe(2_097_152);
  });
});

function message(type: ServerMessage["type"]) {
  return { type, payload: {} } as ServerMessage;
}

function deferred() {
  let resolve!: () => void;
  let reject!: (error: Error) => void;
  const promise = new Promise<void>((resolvePromise, rejectPromise) => {
    resolve = resolvePromise;
    reject = rejectPromise;
  });
  return { promise, resolve, reject };
}

async function settleGate() {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}
