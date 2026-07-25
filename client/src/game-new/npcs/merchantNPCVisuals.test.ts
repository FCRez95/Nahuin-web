import { describe, expect, it } from "vitest";
import { merchantNPCVisual } from "./merchantNPCVisuals";

describe("merchantNPCVisual", () => {
  it("provides the Shop Keeper labeled-circle style", () => {
    expect(merchantNPCVisual("rookguard_shop_keeper")).toEqual({
      fill: 0xa16207,
      outline: 0x422006,
      text: "#fef3c7",
      label: "Shop Keeper"
    });
    expect(merchantNPCVisual("unknown")).toBeUndefined();
  });
});
