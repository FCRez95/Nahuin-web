import type { ServerMessage } from "../../shared/types";
import type { EquipmentSlot, NPCActionId, SpellPath, Vec2 } from "../../shared/types";

export type ConnectionStatus = "connecting" | "online" | "offline" | "error";

export type GameConnectionOptions = {
  characterId: string;
  accessToken: string;
  onStatus: (status: ConnectionStatus) => void;
  onMessage: (message: ServerMessage) => void;
};

export class GameConnection {
  private socket?: WebSocket;

  constructor(private readonly options: GameConnectionOptions) {}

  connect() {
    this.options.onStatus("connecting");

    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const socket = new WebSocket(`${protocol}//${window.location.host}/ws`);
    this.socket = socket;

    socket.addEventListener("open", () => {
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
      const message = parseServerMessage(String(event.data));
      if (message) {
        this.options.onMessage(message);
      }
    });

    socket.addEventListener("close", () => {
      this.options.onStatus("offline");
    });

    socket.addEventListener("error", () => {
      this.options.onStatus("error");
    });
  }

  close() {
    this.socket?.close();
    this.socket = undefined;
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

  sendEquipItem(playerId: string, inventoryItemId: string, equipmentSlot: EquipmentSlot) {
    this.send({
      type: "equip_item",
      payload: {
        playerId,
        inventoryItemId,
        equipmentSlot
      }
    });
  }

  sendUnequipItem(playerId: string, equipmentSlot: EquipmentSlot) {
    this.send({
      type: "unequip_item",
      payload: {
        playerId,
        equipmentSlot
      }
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
