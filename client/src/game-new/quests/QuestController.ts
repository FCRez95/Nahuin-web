import type {
  QuestAcceptedMessage,
  QuestAcceptFailedMessage,
  QuestCompletedMessage,
  QuestCompleteFailedMessage
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import {
  QUEST_ACCEPT_TIMEOUT_MS,
  QUEST_COMPLETE_TIMEOUT_MS,
  QuestOperationState
} from "./QuestOperationState";

export type QuestControllerOptions = {
  connection: GameConnection;
  onLateAuthoritativeChange?: () => void;
};

export class QuestController {
  private requestSequence = 0;
  private destroyed = false;
  private readonly operations = new QuestOperationState({
    setTimeout: (callback, delayMs) => window.setTimeout(callback, delayMs),
    clearTimeout: (handle) => window.clearTimeout(handle as number)
  });

  constructor(private readonly options: QuestControllerOptions) {}

  accept(questId: string, placementId: string) {
    if (this.destroyed) {
      return Promise.resolve(false);
    }
    const requestId = `quest-accept-${++this.requestSequence}`;
    return new Promise<boolean>((resolve) => {
      if (!this.operations.begin("accept", requestId, QUEST_ACCEPT_TIMEOUT_MS, resolve)) {
        resolve(false);
        return;
      }
      if (!this.options.connection.sendAcceptQuest(questId, placementId, requestId)) {
        this.operations.sendFailed(requestId);
      }
    });
  }

  complete(questId: string, placementId: string) {
    if (this.destroyed) {
      return Promise.resolve(false);
    }
    const requestId = `quest-complete-${++this.requestSequence}`;
    return new Promise<boolean>((resolve) => {
      if (!this.operations.begin("complete", requestId, QUEST_COMPLETE_TIMEOUT_MS, resolve)) {
        resolve(false);
        return;
      }
      if (!this.options.connection.sendCompleteQuest(questId, placementId, requestId)) {
        this.operations.sendFailed(requestId);
      }
    });
  }

  applyAccepted(message: QuestAcceptedMessage) {
    if (this.destroyed) {
      return;
    }
    const disposition = this.operations.receive("accept", message.payload.requestId, true);
    if (disposition === "late_success") {
      this.options.onLateAuthoritativeChange?.();
    }
    return disposition;
  }

  applyFailed(message: QuestAcceptFailedMessage) {
    this.operations.receive("accept", message.payload.requestId, false);
  }

  applyCompleted(message: QuestCompletedMessage) {
    if (this.destroyed) return "duplicate_or_unknown" as const;
    const disposition = this.operations.receive("complete", message.payload.requestId, true);
    if (disposition === "late_success") {
      this.options.onLateAuthoritativeChange?.();
    }
    return disposition;
  }

  applyCompleteFailed(message: QuestCompleteFailedMessage) {
    return this.operations.receive("complete", message.payload.requestId, false);
  }

  invalidateGeneration() {
    this.operations.invalidateGeneration();
  }

  destroy() {
    if (this.destroyed) {
      return;
    }
    this.destroyed = true;
    this.operations.destroy();
  }
}
