import type { EnterWorldFailedMessage } from "../shared/types";
import type { TerminalSessionPresentation } from "./GameClientPageSession";

export function entryFailurePresentation(
  message: EnterWorldFailedMessage
): TerminalSessionPresentation {
  switch (message.payload.code) {
    case "persistence_pending":
      return { kind: "persistence_pending" };
    case "world_revision_mismatch":
      return { kind: "world_incompatible" };
    default:
      return { kind: "entry_failed" };
  }
}
