import type {
  NPCActionFailedMessage,
  NPCActionId,
  NPCActionSucceededMessage
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";
import type { GameShell } from "../ui/GameShell";

type NPCActionClock = {
  setTimeout(callback: () => void, delayMs: number): unknown;
  clearTimeout(handle: unknown): void;
};

type PendingNPCAction = {
  requestId: string;
  playerId: string;
  npcId: string;
  actionId: NPCActionId;
  generation: number;
  timer: unknown;
  resolve: (succeeded: boolean) => void;
};

export type NPCActionControllerOptions = {
  connection: Pick<GameConnection, "sendPerformNPCAction">;
  scene: Pick<
    GameScene,
    "playerSnapshot" | "updatePlayerVitals" | "updateRemotePlayerVitals" | "showFloatingText"
  >;
  shell: Pick<GameShell, "setPlayer">;
  clock?: NPCActionClock;
};

export type NPCActionDisposition =
  | "correlated_success"
  | "correlated_failure"
  | "broadcast_or_late"
  | "ignored";

export const NPC_ACTION_TIMEOUT_MS = 10_000;
const NPC_HEALING_COLOR = 0x22c55e;

export class NPCActionController {
  private requestSequence = 0;
  private generation = 0;
  private destroyed = false;
  private pending?: PendingNPCAction;
  private readonly clock: NPCActionClock;

  constructor(private readonly options: NPCActionControllerOptions) {
    this.clock = options.clock ?? {
      setTimeout: (callback, delayMs) => window.setTimeout(callback, delayMs),
      clearTimeout: (handle) => window.clearTimeout(handle as number)
    };
  }

  perform(npcId: string, actionId: NPCActionId) {
    if (this.destroyed || this.pending) {
      return Promise.resolve(false);
    }
    const playerId = this.options.scene.playerSnapshot()?.playerId;
    if (!playerId) {
      return Promise.resolve(false);
    }

    const requestId = `npc-action-${++this.requestSequence}`;
    const generation = this.generation;
    return new Promise<boolean>((resolve) => {
      const timer = this.clock.setTimeout(() => {
        const pending = this.pending;
        if (
          !pending ||
          pending.requestId !== requestId ||
          pending.generation !== generation
        ) {
          return;
        }
        this.pending = undefined;
        pending.resolve(false);
      }, NPC_ACTION_TIMEOUT_MS);
      this.pending = {
        requestId,
        playerId,
        npcId,
        actionId,
        generation,
        timer,
        resolve
      };
      if (!this.options.connection.sendPerformNPCAction(npcId, actionId, requestId)) {
        this.settlePending(false);
      }
    });
  }

  applySucceeded(message: NPCActionSucceededMessage): NPCActionDisposition {
    if (this.destroyed) {
      return "ignored";
    }
    this.applyHealing(message);
    const pending = this.pending;
    if (
      !pending ||
      pending.generation !== this.generation ||
      pending.requestId !== message.payload.requestId ||
      pending.playerId !== message.payload.playerId ||
      pending.npcId !== message.payload.npcId ||
      pending.actionId !== message.payload.actionId
    ) {
      return "broadcast_or_late";
    }
    this.settlePending(true);
    return "correlated_success";
  }

  applyFailed(message: NPCActionFailedMessage): NPCActionDisposition {
    if (this.destroyed) {
      return "ignored";
    }
    const pending = this.pending;
    if (
      !pending ||
      pending.generation !== this.generation ||
      pending.requestId !== message.payload.requestId ||
      pending.npcId !== message.payload.npcId ||
      pending.actionId !== message.payload.actionId
    ) {
      return "ignored";
    }
    this.settlePending(false);
    return "correlated_failure";
  }

  invalidateGeneration() {
    if (this.destroyed) {
      return;
    }
    this.generation++;
    this.settlePending(false);
  }

  destroy() {
    if (this.destroyed) {
      return;
    }
    this.destroyed = true;
    this.generation++;
    this.settlePending(false);
  }

  private applyHealing(message: NPCActionSucceededMessage) {
    const { playerId, healing } = message.payload;
    const localPlayer = this.options.scene.playerSnapshot();
    if (localPlayer?.playerId === playerId) {
      const updated = this.options.scene.updatePlayerVitals(
        healing.currentHp,
        healing.maxHp
      );
      if (!updated) {
        return;
      }
      this.options.shell.setPlayer(updated);
      if (healing.amount > 0) {
        this.options.scene.showFloatingText(
          updated.position,
          `+${healing.amount}`,
          NPC_HEALING_COLOR
        );
      }
      return;
    }

    const updated = this.options.scene.updateRemotePlayerVitals(
      playerId,
      healing.currentHp,
      healing.maxHp
    );
    if (updated && healing.amount > 0) {
      this.options.scene.showFloatingText(
        updated.position,
        `+${healing.amount}`,
        NPC_HEALING_COLOR
      );
    }
  }

  private settlePending(succeeded: boolean) {
    const pending = this.pending;
    if (!pending) {
      return;
    }
    this.pending = undefined;
    this.clock.clearTimeout(pending.timer);
    pending.resolve(succeeded);
  }
}
