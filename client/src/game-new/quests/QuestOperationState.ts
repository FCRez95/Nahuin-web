export type QuestOperationKind = "accept" | "complete";
export type QuestOperationDisposition =
  | "correlated_success"
  | "correlated_failure"
  | "late_success"
  | "late_failure"
  | "duplicate_or_unknown";

export type QuestOperationClock = {
  setTimeout(callback: () => void, delayMs: number): unknown;
  clearTimeout(handle: unknown): void;
};

export type QuestOperationSettle = (succeeded: boolean) => void;

type PendingOperation = {
  kind: QuestOperationKind;
  requestId: string;
  generation: number;
  timer: unknown;
  settle: QuestOperationSettle;
};

type RecentOperation = {
  kind: QuestOperationKind;
  received: boolean;
};

const MAX_RECENT_OPERATIONS = 32;

export const QUEST_ACCEPT_TIMEOUT_MS = 10_000;
export const QUEST_COMPLETE_TIMEOUT_MS = 20_000;

export class QuestOperationState {
  private generation = 0;
  private pending?: PendingOperation;
  private readonly recent = new Map<string, RecentOperation>();

  constructor(private readonly clock: QuestOperationClock) {}

  begin(
    kind: QuestOperationKind,
    requestId: string,
    timeoutMs: number,
    settle: QuestOperationSettle
  ) {
    if (this.pending) {
      return false;
    }
    const generation = this.generation;
    const timer = this.clock.setTimeout(() => {
      const pending = this.pending;
      if (!pending || pending.requestId !== requestId || pending.generation !== generation) {
        return;
      }
      this.pending = undefined;
      this.remember(pending.kind, pending.requestId, false);
      pending.settle(false);
    }, timeoutMs);
    this.pending = { kind, requestId, generation, timer, settle };
    return true;
  }

  sendFailed(requestId: string) {
    const pending = this.pending;
    if (!pending || pending.requestId !== requestId) {
      return;
    }
    this.clock.clearTimeout(pending.timer);
    this.pending = undefined;
    this.remember(pending.kind, pending.requestId, false);
    pending.settle(false);
  }

  receive(
    kind: QuestOperationKind,
    requestId: string,
    succeeded: boolean
  ): QuestOperationDisposition {
    const pending = this.pending;
    if (pending && pending.kind === kind && pending.requestId === requestId) {
      this.clock.clearTimeout(pending.timer);
      this.pending = undefined;
      this.remember(kind, requestId, true);
      pending.settle(succeeded);
      return succeeded ? "correlated_success" : "correlated_failure";
    }
    const recent = this.recent.get(requestId);
    if (!recent || recent.kind !== kind || recent.received) {
      return "duplicate_or_unknown";
    }
    recent.received = true;
    return succeeded ? "late_success" : "late_failure";
  }

  invalidateGeneration() {
    this.generation++;
    this.settlePendingAsInvalidated();
  }

  destroy() {
    this.generation++;
    this.settlePendingAsInvalidated();
    this.recent.clear();
  }

  private settlePendingAsInvalidated() {
    const pending = this.pending;
    if (!pending) {
      return;
    }
    this.clock.clearTimeout(pending.timer);
    this.pending = undefined;
    this.remember(pending.kind, pending.requestId, false);
    pending.settle(false);
  }

  private remember(kind: QuestOperationKind, requestId: string, received: boolean) {
    this.recent.delete(requestId);
    this.recent.set(requestId, { kind, received });
    while (this.recent.size > MAX_RECENT_OPERATIONS) {
      const oldest = this.recent.keys().next().value as string | undefined;
      if (oldest === undefined) break;
      this.recent.delete(oldest);
    }
  }
}
