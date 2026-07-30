export type InstructorVisual = {
  fill: number;
  outline: number;
  text: string;
  label: string;
};

export function instructorVisual(visualId: string): InstructorVisual | undefined {
  switch (visualId) {
    case "rookguard_melee_weapons_instructor":
      return { fill: 0xb45309, outline: 0x451a03, text: "#fecaca", label: "Melee" };
    case "rookguard_ranged_weapons_instructor":
      return { fill: 0x15803d, outline: 0x052e16, text: "#dcfce7", label: "Ranged" };
    case "rookguard_support_skills_instructor":
      return { fill: 0x2563eb, outline: 0x172554, text: "#dbeafe", label: "Essencial" };
    case "rookguard_effective_combat_instructor":
      return { fill: 0x7e22ce, outline: 0x3b0764, text: "#f3e8ff", label: "Effective" };
    case "rookguard_dual_wielding_instructor":
      return { fill: 0x4338ca, outline: 0x1e1b4b, text: "#e0e7ff", label: "Dual" };
    default:
      return undefined;
  }
}
