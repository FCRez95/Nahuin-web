export type MerchantNPCVisual = {
  fill: number;
  outline: number;
  text: string;
  label: string;
};

export function merchantNPCVisual(visualId: string): MerchantNPCVisual | undefined {
  switch (visualId) {
    case "rookguard_shop_keeper":
      return { fill: 0xa16207, outline: 0x422006, text: "#fef3c7", label: "Shop Keeper" };
    default:
      return undefined;
  }
}
