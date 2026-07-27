import type { ServerMessage } from "../../shared/types";

export const DEFAULT_MAX_PENDING_SERVER_MESSAGES = 256;
export const DEFAULT_MAX_PENDING_SERVER_MESSAGE_BYTES = 2 * 1024 * 1024;

type PendingServerMessage = {
  message: ServerMessage;
  rawByteLength: number;
};

export type ServerMessageApplicationGateOptions = {
  apply: (message: ServerMessage) => void | Promise<void>;
  onTerminal: (error: Error) => void;
  maxPendingMessages?: number;
  maxPendingBytes?: number;
};

type GateState = "active" | "terminal" | "disposed";

export class ServerMessageApplicationGate {
  private readonly maxPendingMessages: number;
  private readonly maxPendingBytes: number;
  private readonly pending: PendingServerMessage[] = [];
  private pendingBytes = 0;
  private processingAsyncApplication = false;
  private state: GateState = "active";

  constructor(private readonly options: ServerMessageApplicationGateOptions) {
    this.maxPendingMessages =
      options.maxPendingMessages ?? DEFAULT_MAX_PENDING_SERVER_MESSAGES;
    this.maxPendingBytes =
      options.maxPendingBytes ?? DEFAULT_MAX_PENDING_SERVER_MESSAGE_BYTES;

    if (!Number.isSafeInteger(this.maxPendingMessages) || this.maxPendingMessages <= 0) {
      throw new Error("maxPendingMessages must be a positive safe integer");
    }
    if (!Number.isSafeInteger(this.maxPendingBytes) || this.maxPendingBytes <= 0) {
      throw new Error("maxPendingBytes must be a positive safe integer");
    }
  }

  submit(message: ServerMessage, rawByteLength: number) {
    if (this.state !== "active") {
      return false;
    }
    if (!Number.isSafeInteger(rawByteLength) || rawByteLength < 0) {
      this.terminate(new Error("server message byte length must be a non-negative safe integer"));
      return false;
    }

    if (this.processingAsyncApplication) {
      return this.enqueuePending(message, rawByteLength);
    }

    return this.applyImmediately(message);
  }

  dispose() {
    if (this.state === "disposed") {
      return;
    }

    this.state = "disposed";
    this.processingAsyncApplication = false;
    this.clearPending();
  }

  private enqueuePending(message: ServerMessage, rawByteLength: number) {
    if (this.pending.length >= this.maxPendingMessages) {
      this.terminate(new Error("pending server message entry limit exceeded"));
      return false;
    }
    if (rawByteLength > this.maxPendingBytes - this.pendingBytes) {
      this.terminate(new Error("pending server message byte limit exceeded"));
      return false;
    }

    this.pending.push({ message, rawByteLength });
    this.pendingBytes += rawByteLength;
    return true;
  }

  private applyImmediately(message: ServerMessage) {
    let result: void | Promise<void>;
    try {
      result = this.options.apply(message);
    } catch (error) {
      this.terminate(applicationError(error));
      return false;
    }

    if (!isPromiseLike(result)) {
      return true;
    }

    this.processingAsyncApplication = true;
    void this.finishAsyncApplication(result);
    return true;
  }

  private async finishAsyncApplication(initial: PromiseLike<void>) {
    try {
      await initial;

      while (this.state === "active" && this.pending.length > 0) {
        const next = this.pending.shift();
        if (!next) {
          break;
        }
        this.pendingBytes -= next.rawByteLength;

        const result = this.options.apply(next.message);
        if (isPromiseLike(result)) {
          await result;
        }
      }

      if (this.state === "active") {
        this.processingAsyncApplication = false;
      }
    } catch (error) {
      this.terminate(applicationError(error));
    }
  }

  private terminate(error: Error) {
    if (this.state !== "active") {
      return;
    }

    this.state = "terminal";
    this.processingAsyncApplication = false;
    this.clearPending();
    this.options.onTerminal(error);
  }

  private clearPending() {
    this.pending.length = 0;
    this.pendingBytes = 0;
  }
}

function isPromiseLike(value: void | Promise<void>): value is Promise<void> {
  return typeof value === "object" && value !== null && typeof value.then === "function";
}

function applicationError(error: unknown) {
  return error instanceof Error
    ? error
    : new Error(`server message application failed: ${String(error)}`);
}
