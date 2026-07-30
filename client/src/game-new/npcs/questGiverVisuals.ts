export type QuestGiverVisual = {
  fill: number;
  outline: number;
  text: string;
  label: string;
};

export function questGiverVisual(visualId: string): QuestGiverVisual | undefined {
  switch (visualId) {
    case "rookguard_dual_wielding_instructor_brother":
      return { fill: 0x475569, outline: 0x0f172a, text: "#f8fafc", label: "Brother" };
    default:
      return undefined;
  }
}
