import { describe, expect, it, vi } from "vitest";
import type { ServerMessage } from "../../shared/types";
import {
  GameConnection,
  type ConnectionTermination,
  type GameConnectionOptions
} from "./GameConnection";

describe("GameConnection", () => {
  it("creates one socket and rejects a second connect attempt", () => {
    const socket = new FakeWebSocket();
    const { connection, statuses } = createConnection(socket);

    connection.connect();

    expect(statuses).toEqual(["connecting"]);
    expect(() => connection.connect()).toThrow(
      "GameConnection.connect may only be called once"
    );
  });

  it("sends entry on open and suppresses termination after expected close", () => {
    const socket = new FakeWebSocket();
    const { connection, statuses, terminations } = createConnection(socket);
    connection.connect();
    socket.emit("open", {});

    expect(statuses).toEqual(["connecting", "online"]);
    expect(socket.sent).toEqual([
      JSON.stringify({
        type: "enter_world",
        payload: {
          characterId: "character-1",
          accessToken: "token-1",
          worldRevision: "world-123456789abc"
        }
      })
    ]);

    connection.close();
    socket.emit("close", { code: 1000 });
    expect(socket.closeCalls).toBe(1);
    expect(terminations).toEqual([]);
  });

  it("uses placement identity for every NPC-targeting command", () => {
    const socket = new FakeWebSocket();
    const { connection } = createConnection(socket);
    connection.connect();
    socket.emit("open", {});
    socket.sent.length = 0;

    connection.sendInteractNPC("npc_placement", "interact");
    connection.sendAcceptQuest("quest", "npc_placement", "accept");
    connection.sendCompleteQuest("quest", "npc_placement", "complete");
    connection.sendPerformNPCAction("npc_placement", "heal", "action");
    connection.sendBuyFromMerchant("npc_placement", "item", 2, "buy");
    connection.sendSellToMerchant("npc_placement", "inventory_item", 3, "sell");

    expect(socket.sent.map((payload) => JSON.parse(payload))).toEqual([
      {
        type: "interact_npc",
        payload: { requestId: "interact", placementId: "npc_placement" }
      },
      {
        type: "accept_quest",
        payload: {
          requestId: "accept",
          questId: "quest",
          placementId: "npc_placement"
        }
      },
      {
        type: "complete_quest",
        payload: {
          requestId: "complete",
          questId: "quest",
          placementId: "npc_placement"
        }
      },
      {
        type: "perform_npc_action",
        payload: {
          requestId: "action",
          placementId: "npc_placement",
          actionId: "heal"
        }
      },
      {
        type: "buy_from_merchant",
        payload: {
          requestId: "buy",
          placementId: "npc_placement",
          itemId: "item",
          quantity: 2
        }
      },
      {
        type: "sell_to_merchant",
        payload: {
          requestId: "sell",
          placementId: "npc_placement",
          inventoryItemId: "inventory_item",
          quantity: 3
        }
      }
    ]);
  });

  it("uses the latest token at entry and forwards only token changes after entry", () => {
    const socket = new FakeWebSocket();
    const unsubscribe = vi.fn();
    let authChanged!: (token: string | undefined) => void;
    const { connection } = createConnection(socket, {
      subscribeToAccessToken: (onChange) => {
        authChanged = onChange;
        return unsubscribe;
      }
    });
    connection.connect();
    authChanged("before-entry");
    socket.emit("open", {});
    authChanged("during-play");
    authChanged("during-play");
    connection.close();
    authChanged("after-close");

    expect(socket.sent.map((payload) => JSON.parse(payload))).toEqual([
      {
        type: "enter_world",
        payload: { characterId: "character-1", accessToken: "before-entry", worldRevision: "world-123456789abc" }
      },
      { type: "refresh_session", payload: { accessToken: "during-play" } }
    ]);
    expect(unsubscribe).toHaveBeenCalledOnce();
  });

  it("closes the game connection and unsubscribes on sign-out", () => {
    const socket = new FakeWebSocket();
    const unsubscribe = vi.fn();
    let authChanged!: (token: string | undefined) => void;
    const { connection, terminations } = createConnection(socket, {
      subscribeToAccessToken: (onChange) => {
        authChanged = onChange;
        return unsubscribe;
      }
    });
    connection.connect();
    socket.emit("open", {});
    authChanged(undefined);
    authChanged(undefined);
    socket.emit("close", { code: 1000 });

    expect(terminations).toEqual([{ kind: "session_ended" }]);
    expect(unsubscribe).toHaveBeenCalledOnce();
    expect(socket.closeCalls).toBe(1);
  });

  it("reports a server authorization close as a session ending", () => {
    const socket = new FakeWebSocket();
    const { connection, terminations } = createConnection(socket);
    connection.connect();
    socket.emit("close", { code: 4001 });

    expect(terminations).toEqual([{ kind: "session_ended", closeCode: 4001 }]);
  });

  it("reports an unexpected close once with its close code", () => {
    const socket = new FakeWebSocket();
    const { connection, terminations } = createConnection(socket);
    connection.connect();

    socket.emit("close", { code: 1006 });
    socket.emit("error", {});

    expect(terminations).toEqual([{ kind: "socket_closed", closeCode: 1006 }]);
  });

  it("reports socket error once even when close follows", () => {
    const socket = new FakeWebSocket();
    const { connection, terminations } = createConnection(socket);
    connection.connect();

    socket.emit("error", {});
    socket.emit("close", { code: 1006 });

    expect(terminations).toHaveLength(1);
    expect(terminations[0]?.kind).toBe("socket_error");
    expect(socket.closeCalls).toBe(1);
  });

  it("treats malformed JSON as terminal and ignores stale messages", () => {
    const socket = new FakeWebSocket();
    const onMessage = vi.fn();
    const { connection, terminations } = createConnection(socket, { onMessage });
    connection.connect();

    socket.emit("message", { data: "{" });
    socket.emit("message", { data: JSON.stringify(message("welcome")) });

    expect(terminations).toHaveLength(1);
    expect(terminations[0]?.kind).toBe("protocol_failed");
    expect(onMessage).not.toHaveBeenCalled();
  });

  it("propagates application failure once and disposes pending gate work", async () => {
    const socket = new FakeWebSocket();
    const application = deferred();
    const onMessage = vi.fn((incoming: ServerMessage) => {
      if (incoming.type === "world_snapshot") {
        return application.promise;
      }
    });
    const { connection, terminations } = createConnection(socket, { onMessage });
    connection.connect();

    socket.emit("message", { data: JSON.stringify(message("world_snapshot")) });
    socket.emit("message", { data: JSON.stringify(message("monster_state")) });
    application.reject(new Error("snapshot failed"));
    await settle();
    socket.emit("close", { code: 1006 });

    expect(terminations).toHaveLength(1);
    expect(terminations[0]?.kind).toBe("application_failed");
    expect(terminations[0]?.error?.message).toBe("snapshot failed");
    expect(onMessage).toHaveBeenCalledTimes(1);
  });
});

function createConnection(
  socket: FakeWebSocket,
  overrides: Partial<GameConnectionOptions> = {}
) {
  const statuses: string[] = [];
  const terminations: ConnectionTermination[] = [];
  const connection = new GameConnection({
    characterId: "character-1",
    accessToken: "token-1",
    worldRevision: "world-123456789abc",
    onStatus: (status) => statuses.push(status),
    onMessage: vi.fn(),
    onTermination: (termination) => terminations.push(termination),
    createWebSocket: () => socket as unknown as WebSocket,
    ...overrides
  });
  return { connection, statuses, terminations };
}

class FakeWebSocket {
  readyState = 0;
  sent: string[] = [];
  closeCalls = 0;
  private readonly listeners = new Map<string, Array<(event: unknown) => void>>();

  addEventListener(type: string, listener: (event: unknown) => void) {
    const listeners = this.listeners.get(type) ?? [];
    listeners.push(listener);
    this.listeners.set(type, listeners);
  }

  send(payload: string) {
    this.sent.push(payload);
  }

  close() {
    this.closeCalls += 1;
    this.readyState = 3;
  }

  emit(type: string, event: unknown) {
    if (type === "open") {
      this.readyState = 1;
    }
    for (const listener of this.listeners.get(type) ?? []) {
      listener(event);
    }
  }
}

function message(type: ServerMessage["type"]) {
  return { type, payload: {} } as ServerMessage;
}

function deferred() {
  let reject!: (error: Error) => void;
  const promise = new Promise<void>((_resolve, rejectPromise) => {
    reject = rejectPromise;
  });
  return { promise, reject };
}

async function settle() {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}
