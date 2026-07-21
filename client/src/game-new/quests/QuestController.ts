import type {
  QuestAcceptedMessage,
  QuestAcceptFailedMessage,
  QuestJournalSummary,
  QuestSummary
} from "../../shared/types";
import type { GameConnection } from "../network/GameConnection";

type PendingAcceptance = {
  requestId: string;
  generation: number;
  timeoutId: number;
  resolve: (accepted: boolean) => void;
};

export type QuestControllerOptions = {
  connection: GameConnection;
  onJournalChanged: () => void;
};

export class QuestController {
  private journal: QuestJournalSummary = { activeQuests: [], questHistory: [] };
  private requestSequence = 0;
  private generation = 0;
  private destroyed = false;
  private pending?: PendingAcceptance;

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
    if (this.pending) {
      return Promise.resolve(false);
    }

    const requestId = `quest-accept-${++this.requestSequence}`;
    const generation = this.generation;
    return new Promise<boolean>((resolve) => {
      const timeoutId = window.setTimeout(() => {
        if (this.pending?.requestId === requestId) {
          this.finishPending(false);
        }
      }, 10000);
      this.pending = { requestId, generation, timeoutId, resolve };
      if (!this.options.connection.sendAcceptQuest(questId, npcId, requestId)) {
        this.finishPending(false);
      }
    });
  }

  applyAccepted(message: QuestAcceptedMessage) {
    if (this.destroyed) {
      return;
    }
    this.upsertQuest(message.payload.quest);
    this.options.onJournalChanged();

    const pending = this.pending;
    if (!pending || pending.requestId !== message.payload.requestId) {
      return;
    }
    if (pending.generation !== this.generation) {
      this.finishPending(false);
      return;
    }
    this.finishPending(true);
  }

  applyFailed(message: QuestAcceptFailedMessage) {
    const pending = this.pending;
    if (!pending || pending.requestId !== message.payload.requestId) {
      return;
    }
    this.finishPending(false);
  }

  destroy() {
    if (this.destroyed) {
      return;
    }
    this.destroyed = true;
    this.generation++;
    this.finishPending(false);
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

  private finishPending(accepted: boolean) {
    const pending = this.pending;
    if (!pending) {
      return;
    }
    this.pending = undefined;
    window.clearTimeout(pending.timeoutId);
    pending.resolve(accepted);
  }
}
