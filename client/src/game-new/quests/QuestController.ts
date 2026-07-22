import type {
  QuestAcceptedMessage,
  QuestAcceptFailedMessage,
  QuestCompletedMessage,
  QuestCompleteFailedMessage,
  QuestJournalSummary,
  QuestProgressedMessage,
  QuestSummary
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";
import {
  QUEST_ACCEPT_TIMEOUT_MS,
  QUEST_COMPLETE_TIMEOUT_MS,
  QuestOperationState
} from "./QuestOperationState";

export type QuestControllerOptions = {
  connection: GameConnection;
  onJournalChanged: () => void;
  onLateAuthoritativeChange?: () => void;
};

export class QuestController {
  private journal: QuestJournalSummary = { activeQuests: [], questHistory: [] };
  private requestSequence = 0;
  private destroyed = false;
  private readonly operations = new QuestOperationState({
    setTimeout: (callback, delayMs) => window.setTimeout(callback, delayMs),
    clearTimeout: (handle) => window.clearTimeout(handle as number)
  });

  constructor(private readonly options: QuestControllerOptions) {}

  replaceJournal(journal: QuestJournalSummary) {
    this.journal = {
      activeQuests: [...journal.activeQuests],
      questHistory: [...journal.questHistory]
    };
  }

  quest(questId: string) {
    return [...this.journal.activeQuests, ...this.journal.questHistory].find(
      (quest) => quest.questId === questId
    );
  }

  accept(questId: string, npcId: string) {
    if (this.destroyed) {
      return Promise.resolve(false);
    }
    if (this.quest(questId)) {
      return Promise.resolve(true);
    }
    const requestId = `quest-accept-${++this.requestSequence}`;
    return new Promise<boolean>((resolve) => {
      if (!this.operations.begin("accept", requestId, QUEST_ACCEPT_TIMEOUT_MS, resolve)) {
        resolve(false);
        return;
      }
      if (!this.options.connection.sendAcceptQuest(questId, npcId, requestId)) {
        this.operations.sendFailed(requestId);
      }
    });
  }

  complete(questId: string, npcId: string) {
    if (this.destroyed) {
      return Promise.resolve(false);
    }
    const requestId = `quest-complete-${++this.requestSequence}`;
    return new Promise<boolean>((resolve) => {
      if (!this.operations.begin("complete", requestId, QUEST_COMPLETE_TIMEOUT_MS, resolve)) {
        resolve(false);
        return;
      }
      if (!this.options.connection.sendCompleteQuest(questId, npcId, requestId)) {
        this.operations.sendFailed(requestId);
      }
    });
  }

  applyAccepted(message: QuestAcceptedMessage) {
    if (this.destroyed) {
      return;
    }
    this.upsertQuest(message.payload.quest);
    this.options.onJournalChanged();

    const disposition = this.operations.receive("accept", message.payload.requestId, true);
    if (disposition === "late_success") {
      this.options.onLateAuthoritativeChange?.();
    }
  }

  applyFailed(message: QuestAcceptFailedMessage) {
    this.operations.receive("accept", message.payload.requestId, false);
  }

  applyProgressed(message: QuestProgressedMessage) {
    if (this.destroyed) return;
    this.upsertQuest(message.payload.quest);
    this.options.onJournalChanged();
  }

  applyCompleted(message: QuestCompletedMessage) {
    if (this.destroyed) return "duplicate_or_unknown" as const;
    this.upsertQuest(message.payload.quest);
    this.options.onJournalChanged();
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

  private upsertQuest(quest: QuestSummary) {
    this.journal.activeQuests = this.journal.activeQuests.filter(
      (item) => item.questId !== quest.questId
    );
    this.journal.questHistory = this.journal.questHistory.filter(
      (item) => item.questId !== quest.questId
    );
    if (quest.status === "completed") {
      this.journal.questHistory.push(quest);
    } else {
      this.journal.activeQuests.push(quest);
    }
  }
}
