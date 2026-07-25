import { describe, expect, it } from "vitest";

import { formatCoinAmount } from "./coinFormatting";

describe("formatCoinAmount", () => {
  it("formats zero and thousands deterministically", () => {
    expect(formatCoinAmount(0)).toBe("0");
    expect(formatCoinAmount(1000)).toBe("1,000");
  });

  it.each([-1, 1.5, Number.NaN, Number.POSITIVE_INFINITY, Number.MAX_SAFE_INTEGER + 1])(
    "rejects invalid amount %s",
    (value) => {
      expect(() => formatCoinAmount(value)).toThrow(RangeError);
    }
  );
});
