import { describe, expect, it } from "vitest";
import type { EnterWorldFailedMessage } from "../shared/types";
import { entryFailurePresentation } from "./entryFailure";

describe("entryFailurePresentation", () => {
  it("presents only the exact persistence-pending code as retryable", () => {
    expect(
      entryFailurePresentation(failure("persistence_pending"))
    ).toEqual({ kind: "persistence_pending" });
  });

  it.each([undefined, "coordinator_sealed", "internal_failure"])(
    "keeps %s generic",
    (code) => {
      expect(entryFailurePresentation(failure(code))).toEqual({
        kind: "entry_failed"
      });
    }
  );
});

function failure(code?: string): EnterWorldFailedMessage {
  return {
    type: "enter_world_failed",
    payload: {
      code,
      reason: "entry failed"
    }
  };
}
