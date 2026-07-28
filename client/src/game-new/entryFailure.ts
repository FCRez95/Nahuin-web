import type { EnterWorldFailedMessage } from "../shared/types";
import type { TerminalSessionPresentation } from "./GameClientPageSession";

export function entryFailurePresentation(
  message: EnterWorldFailedMessage
): TerminalSessionPresentation {
  return message.payload.code === "persistence_pending"
    ? { kind: "persistence_pending" }
    : { kind: "entry_failed" };
}
