import type { ServerMessage } from "../../shared/types";
import type { EquipmentSlot, NPCActionId, SpellPath, Vec2 } from "../../shared/types";
import { ServerMessageApplicationGate } from "./ServerMessageApplicationGate";

export type ConnectionStatus = "connecting" | "online";

export type ConnectionTerminationKind =
  | "socket_closed"
  | "session_ended"
  | "socket_error"
  | "protocol_failed"
  | "application_failed";

export type ConnectionTermination = {
  kind: ConnectionTerminationKind;
  closeCode?: number;
  error?: Error;
};

export type AccessTokenSubscription = (
  onChange: (accessToken: string | undefined) => void
) => () => void;

const sessionEndedCloseCode = 4001;

export type GameConnectionOptions = {
  characterId: string;
  accessToken: string;
  subscribeToAccessToken?: AccessTokenSubscription;
  worldRevision: string;
  onStatus: (status: Extract<ConnectionStatus, "connecting" | "online">) => void;
  onMessage: (message: ServerMessage) => void | Promise<void>;
  onTermination: (termination: ConnectionTermination) => void;
  createWebSocket?: () => WebSocket;
};

export class GameConnection {
  private state: "new" | "active" | "disposed" = "new";
  private socket?: WebSocket;
  private applicationGate?: ServerMessageApplicationGate;
  private accessToken: string;
  private entrySent = false;
  private unsubscribeAccessToken?: () => void;

  constructor(private readonly options: GameConnectionOptions) {
    this.accessToken = options.accessToken;
  }

  connect() {
    if (this.state !== "new") {
      throw new Error("GameConnection.connect may only be called once");
    }

    this.state = "active";
    this.options.onStatus("connecting");

    const socket = this.options.createWebSocket?.() ?? createBrowserWebSocket();
    const applicationGate = new ServerMessageApplicationGate({
      apply: (message) => this.options.onMessage(message),
      onTerminal: (error) => {
        this.terminate(socket, applicationGate, {
          kind: "application_failed",
          error
        });
      }
    });

    this.socket = socket;
    this.applicationGate = applicationGate;

    socket.addEventListener("open", () => {
      if (this.socket !== socket) {
        return;
      }
      this.options.onStatus("online");
      this.entrySent = this.send({
        type: "enter_world",
        payload: {
          characterId: this.options.characterId,
          accessToken: this.accessToken,
          worldRevision: this.options.worldRevision
        }
      });
    });

    socket.addEventListener("message", (event) => {
      if (this.socket !== socket) {
        return;
      }

      const raw = String(event.data);
      const message = parseServerMessage(raw);
      if (!message) {
        this.terminate(socket, applicationGate, {
          kind: "protocol_failed",
          error: new Error("Server sent malformed JSON")
        });
        return;
      }
      applicationGate.submit(message, utf8ByteLength(raw));
    });

    socket.addEventListener("close", (event) => {
      applicationGate.dispose();
      if (!this.isCurrentActiveSocket(socket)) {
        return;
      }

      const closeCode = eventCloseCode(event);
      this.terminate(socket, applicationGate, {
        kind: closeCode === sessionEndedCloseCode ? "session_ended" : "socket_closed",
        closeCode
      });
    });

    socket.addEventListener("error", () => {
      this.terminate(socket, applicationGate, {
        kind: "socket_error",
        error: new Error("WebSocket connection failed")
      });
    });

    const unsubscribe = this.options.subscribeToAccessToken?.((accessToken) => {
      if (!this.isCurrentActiveSocket(socket)) {
        return;
      }
      if (!accessToken) {
        this.terminate(socket, applicationGate, { kind: "session_ended" });
        return;
      }
      if (accessToken === this.accessToken) {
        return;
      }
      this.accessToken = accessToken;
      if (this.entrySent) {
        this.send({ type: "refresh_session", payload: { accessToken } });
      }
    });
    if (this.isCurrentActiveSocket(socket)) {
      this.unsubscribeAccessToken = unsubscribe;
    } else {
      unsubscribe?.();
    }
  }

  close() {
    if (this.state === "disposed") {
      return;
    }

    this.state = "disposed";
    const socket = this.socket;
    this.socket = undefined;
    this.applicationGate?.dispose();
    this.applicationGate = undefined;
    this.clearAccessTokenSubscription();
    socket?.close();
  }

  isOpen() {
    return this.socket?.readyState === 1;
  }

  sendSaveAndLeaveWorld() {
    return this.send({
      type: "save_and_leave_world"
    });
  }

  sendPlayerPosition(playerId: string, position: Vec2) {
    this.send({
      type: "player_position",
      payload: {
        playerId,
        x: position.x,
        y: position.y
      }
    });
  }

  sendSelectTarget(playerId: string, targetId: string) {
    this.send({
      type: "select_target",
      payload: {
        playerId,
        targetId
      }
    });
  }

  sendClearTarget(playerId: string) {
    this.send({
      type: "clear_target",
      payload: {
        playerId
      }
    });
  }

  sendAdvanceRookGuardStage() {
    return this.send({
      type: "advance_rookguard_stage"
    });
  }

  sendAcceptQuest(questId: string, placementId: string, requestId: string) {
    return this.send({ type: "accept_quest", payload: { requestId, questId, placementId } });
  }

  sendCompleteQuest(questId: string, placementId: string, requestId: string) {
    return this.send({ type: "complete_quest", payload: { requestId, questId, placementId } });
  }

  sendInteractNPC(placementId: string, requestId: string) {
    return this.send({ type: "interact_npc", payload: { requestId, placementId } });
  }

  sendPerformNPCAction(placementId: string, actionId: NPCActionId, requestId: string) {
    return this.send({
      type: "perform_npc_action",
      payload: { requestId, placementId, actionId }
    });
  }

  sendBuyFromMerchant(placementId: string, itemId: string, quantity: number, requestId: string) {
    return this.send({
      type: "buy_from_merchant",
      payload: { requestId, placementId, itemId, quantity }
    });
  }

  sendSellToMerchant(
    placementId: string,
    inventoryItemId: string,
    quantity: number,
    requestId: string
  ) {
    return this.send({
      type: "sell_to_merchant",
      payload: { requestId, placementId, inventoryItemId, quantity }
    });
  }

  sendPickupLoot(
    playerId: string,
    containerId: string,
    pickupAll: boolean,
    itemInstanceId?: string
  ) {
    this.send({
      type: "pickup_loot",
      payload: {
        playerId,
        containerId,
        ...(itemInstanceId ? { itemInstanceId } : {}),
        pickupAll
      }
    });
  }

  sendPerformItemAction(
    requestId: string,
    request:
      | { action: "equip"; inventoryItemId: string; equipmentSlot: EquipmentSlot }
      | { action: "unequip"; equipmentSlot: EquipmentSlot }
      | { action: "use"; inventoryItemId: string }
  ) {
    return this.send({
      type: "perform_item_action",
      payload: { requestId, ...request }
    });
  }

  sendSpendMagicSpecializationPoint(
    elementMarkId: string,
    specializationMarkId: string
  ) {
    this.send({
      type: "spend_magic_specialization_point",
      payload: {
        elementMarkId,
        specializationMarkId
      }
    });
  }

  sendCreateSpell(_playerId: string, path: SpellPath, manaCharged: number) {
    this.send({
      type: "create_spell",
      payload: {
        path,
        manaCharged
      }
    });
  }

  sendCastSpell(playerId: string) {
    this.send({
      type: "spell_cast",
      payload: {
        playerId
      }
    });
  }

  private send(message: unknown) {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      return false;
    }

    this.socket.send(JSON.stringify(message));
    return true;
  }

  private isCurrentActiveSocket(socket: WebSocket) {
    return this.state === "active" && this.socket === socket;
  }

  private clearAccessTokenSubscription() {
    this.unsubscribeAccessToken?.();
    this.unsubscribeAccessToken = undefined;
    this.accessToken = "";
  }

  private terminate(
    socket: WebSocket,
    applicationGate: ServerMessageApplicationGate,
    termination: ConnectionTermination
  ) {
    if (!this.isCurrentActiveSocket(socket)) {
      return;
    }

    this.state = "disposed";
    this.socket = undefined;
    if (this.applicationGate === applicationGate) {
      this.applicationGate = undefined;
    }
    applicationGate.dispose();
    this.clearAccessTokenSubscription();
    this.options.onTermination(termination);
    socket.close();
  }
}

function parseServerMessage(raw: string): ServerMessage | undefined {
  try {
    return JSON.parse(raw) as ServerMessage;
  } catch {
    return undefined;
  }
}

function createBrowserWebSocket() {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  return new WebSocket(`${protocol}//${window.location.host}/ws`);
}

function eventCloseCode(event: unknown) {
  return typeof event === "object" &&
    event !== null &&
    "code" in event &&
    typeof (event as { code?: unknown }).code === "number"
    ? (event as { code: number }).code
    : undefined;
}

function utf8ByteLength(raw: string) {
  return new TextEncoder().encode(raw).byteLength;
}
