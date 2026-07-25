const coinFormatter = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 0
});

export function formatCoinAmount(value: number): string {
  if (!Number.isFinite(value) || !Number.isSafeInteger(value) || value < 0) {
    throw new RangeError("coin amount must be a finite, safe, non-negative integer");
  }
  return coinFormatter.format(value);
}
