export type ActionNPCVisual = {
  fill: number;
  outline: number;
  text: string;
  label: string;
};

export function actionNPCVisual(visualId: string): ActionNPCVisual | undefined {
  switch (visualId) {
    case "rookguard_healer":
      return { fill: 0x0f766e, outline: 0x134e4a, text: "#ccfbf1", label: "Healer" };
    default:
      return undefined;
  }
}
