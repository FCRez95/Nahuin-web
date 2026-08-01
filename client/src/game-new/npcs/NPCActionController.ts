import type {
  NPCActionFailedMessage,
  NPCActionId,
  NPCActionSucceededMessage
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import type { GameScene } from "../scene/GameScene";

type NPCActionClock = {
  setTimeout(callback: () => void, delayMs: number): unknown;
  clearTimeout(handle: unknown): void;
};

type PendingNPCAction = {
  requestId: string;
  playerId: string;
  placementId: string;
  actionId: NPCActionId;
  generation: number;
  timer: unknown;
  resolve: (succeeded: boolean) => void;
};

export type NPCActionControllerOptions = {
  connection: Pick<GameConnection, "sendPerformNPCAction">;
  scene: Pick<GameScene, "playerSnapshot">;
  clock?: NPCActionClock;
};

export type NPCActionDisposition =
  | "correlated_success"
  | "correlated_failure"
  | "broadcast_or_late"
  | "ignored";

export const NPC_ACTION_TIMEOUT_MS = 10_000;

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

  perform(placementId: string, actionId: NPCActionId) {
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
        placementId,
        actionId,
        generation,
        timer,
        resolve
      };
      if (!this.options.connection.sendPerformNPCAction(placementId, actionId, requestId)) {
        this.settlePending(false);
      }
    });
  }

  applySucceeded(message: NPCActionSucceededMessage): NPCActionDisposition {
    if (this.destroyed) {
      return "ignored";
    }
    const pending = this.pending;
    if (
      !pending ||
      pending.generation !== this.generation ||
      pending.requestId !== message.payload.requestId ||
      pending.playerId !== message.payload.playerId ||
      pending.placementId !== message.payload.placementId ||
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
      pending.placementId !== message.payload.placementId ||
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
