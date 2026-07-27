import type { ServerMessage } from "../../shared/types";
import type { EquipmentSlot, NPCActionId, SpellPath, Vec2 } from "../../shared/types";
import { ServerMessageApplicationGate } from "./ServerMessageApplicationGate";

export type ConnectionStatus = "connecting" | "online" | "offline" | "error";

export type GameConnectionOptions = {
  characterId: string;
  accessToken: string;
  onStatus: (status: ConnectionStatus) => void;
  onMessage: (message: ServerMessage) => void | Promise<void>;
};

export class GameConnection {
  private socket?: WebSocket;
  private applicationGate?: ServerMessageApplicationGate;

  constructor(private readonly options: GameConnectionOptions) {}

  connect() {
    this.close();
    this.options.onStatus("connecting");

    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const socket = new WebSocket(`${protocol}//${window.location.host}/ws`);
    let applicationFailed = false;
    const applicationGate = new ServerMessageApplicationGate({
      apply: (message) => this.options.onMessage(message),
      onTerminal: () => {
        if (this.socket !== socket) {
          return;
        }
        applicationFailed = true;
        this.options.onStatus("error");
        socket.close();
      }
    });

    this.socket = socket;
    this.applicationGate = applicationGate;

    socket.addEventListener("open", () => {
      if (this.socket !== socket) {
        return;
      }
      this.options.onStatus("online");
      this.send({
        type: "enter_world",
        payload: {
          characterId: this.options.characterId,
          accessToken: this.options.accessToken
        }
      });
    });

    socket.addEventListener("message", (event) => {
      if (this.socket !== socket) {
        return;
      }

      const raw = String(event.data);
      const message = parseServerMessage(raw);
      if (message) {
        applicationGate.submit(message, utf8ByteLength(raw));
      }
    });

    socket.addEventListener("close", () => {
      applicationGate.dispose();
      if (this.socket !== socket) {
        return;
      }

      this.socket = undefined;
      if (this.applicationGate === applicationGate) {
        this.applicationGate = undefined;
      }
      if (!applicationFailed) {
        this.options.onStatus("offline");
      }
    });

    socket.addEventListener("error", () => {
      if (this.socket === socket) {
        this.options.onStatus("error");
      }
    });
  }

  close() {
    const socket = this.socket;
    this.socket = undefined;
    this.applicationGate?.dispose();
    this.applicationGate = undefined;
    socket?.close();
  }

  isOpen() {
    return this.socket?.readyState === WebSocket.OPEN;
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

  sendAcceptQuest(questId: string, npcId: string, requestId: string) {
    return this.send({ type: "accept_quest", payload: { requestId, questId, npcId } });
  }

  sendCompleteQuest(questId: string, npcId: string, requestId: string) {
    return this.send({ type: "complete_quest", payload: { requestId, questId, npcId } });
  }

  sendInteractNPC(npcId: string, requestId: string) {
    return this.send({ type: "interact_npc", payload: { requestId, npcId } });
  }

  sendPerformNPCAction(npcId: string, actionId: NPCActionId, requestId: string) {
    return this.send({
      type: "perform_npc_action",
      payload: { requestId, npcId, actionId }
    });
  }

  sendBuyFromMerchant(npcId: string, itemId: string, quantity: number, requestId: string) {
    return this.send({
      type: "buy_from_merchant",
      payload: { requestId, npcId, itemId, quantity }
    });
  }

  sendSellToMerchant(
    npcId: string,
    inventoryItemId: string,
    quantity: number,
    requestId: string
  ) {
    return this.send({
      type: "sell_to_merchant",
      payload: { requestId, npcId, inventoryItemId, quantity }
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
}

function parseServerMessage(raw: string): ServerMessage | undefined {
  try {
    return JSON.parse(raw) as ServerMessage;
  } catch {
    return undefined;
  }
}

function utf8ByteLength(raw: string) {
  return new TextEncoder().encode(raw).byteLength;
}
