import type { MagicMarkSummary } from "../../shared/types";

export const MAGIC_TIER_SPECIALIZATION = 1;
export const MAGIC_TIER_AIM = 2;
export const MAGIC_TIER_EXTRA_EFFECT = 3;

const markDefinitions: Record<string, MagicMarkSummary> = {
  fire: {
    markId: "fire",
    name: "Fire",
    category: "elemental_crystal"
  },
  water: {
    markId: "water",
    name: "Water",
    category: "elemental_crystal"
  },
  air: {
    markId: "air",
    name: "Air",
    category: "elemental_crystal"
  },
  earth: {
    markId: "earth",
    name: "Earth",
    category: "elemental_crystal"
  },
  attack: {
    markId: "attack",
    name: "Attack",
    category: "specialization"
  },
  buff: {
    markId: "buff",
    name: "Buff",
    category: "specialization"
  },
  mobility: {
    markId: "mobility",
    name: "Mobility",
    category: "specialization"
  },
  utility: {
    markId: "utility",
    name: "Utility",
    category: "specialization"
  },
  heal: {
    markId: "heal",
    name: "Heal",
    category: "specialization"
  },
  selected_target: {
    markId: "selected_target",
    name: "Selected Target",
    category: "aim"
  },
  self: {
    markId: "self",
    name: "Self",
    category: "aim"
  },
  projectile: {
    markId: "projectile",
    name: "Projectile",
    category: "aim"
  },
  line: {
    markId: "line",
    name: "Line",
    category: "aim"
  },
  cone: {
    markId: "cone",
    name: "Cone",
    category: "aim"
  },
  area: {
    markId: "area",
    name: "Area",
    category: "aim"
  },
  stripe: {
    markId: "stripe",
    name: "Stripe",
    category: "aim"
  },
  ground_point: {
    markId: "ground_point",
    name: "Ground Point",
    category: "aim"
  },
  burn: {
    markId: "burn",
    name: "Burn",
    category: "extra_effect"
  },
  slow: {
    markId: "slow",
    name: "Slow",
    category: "extra_effect"
  },
  push: {
    markId: "push",
    name: "Push",
    category: "extra_effect"
  },
  pull: {
    markId: "pull",
    name: "Pull",
    category: "extra_effect"
  },
  root: {
    markId: "root",
    name: "Root",
    category: "extra_effect"
  },
  regenerate: {
    markId: "regenerate",
    name: "Regenerate",
    category: "extra_effect"
  },
  pierce: {
    markId: "pierce",
    name: "Pierce",
    category: "extra_effect"
  },
  lingering: {
    markId: "lingering",
    name: "Lingering",
    category: "extra_effect"
  },
  chain: {
    markId: "chain",
    name: "Chain",
    category: "extra_effect"
  },
  duration: {
    markId: "duration",
    name: "Duration",
    category: "extra_effect"
  },
  enhance: {
    markId: "enhance",
    name: "Enhance",
    category: "extra_effect"
  }
};

const elementToSpecializations: Record<string, string[]> = {
  fire: ["attack", "buff", "mobility", "utility"],
  air: ["attack", "buff", "mobility", "utility"],
  earth: ["attack", "buff", "mobility", "utility"],
  water: ["attack", "buff", "heal", "utility"]
};

const elementToAims: Record<string, string[]> = {
  fire: ["selected_target", "projectile", "line", "cone", "area", "ground_point", "self", "stripe"],
  air: ["selected_target", "projectile", "line", "cone", "area", "ground_point", "self", "stripe"],
  earth: ["selected_target", "projectile", "line", "cone", "area", "ground_point", "self", "stripe"],
  water: ["selected_target", "projectile", "line", "cone", "area", "ground_point", "self", "stripe"]
};

const specializationToAims: Record<string, string[]> = {
  attack: ["selected_target", "projectile", "line", "cone", "area", "ground_point", "self", "stripe"],
  buff: ["area", "ground_point", "self"],
  mobility: ["line", "ground_point"],
  heal: ["self", "area", "ground_point"]
};

const elementToExtraEffects: Record<string, string[]> = {
  fire: ["burn", "push", "lingering", "chain", "duration", "enhance"],
  air: ["pull", "push", "pierce", "chain", "duration", "enhance"],
  earth: ["root", "push", "lingering", "slow", "duration", "enhance"],
  water: ["pull", "push", "pierce", "chain", "slow", "lingering", "regenerate", "duration", "enhance"]
};

const specializationToExtraEffects: Record<string, string[]> = {
  attack: ["burn", "push", "pull", "root", "slow", "pierce", "lingering", "chain"],
  buff: ["regenerate", "duration", "enhance"],
  mobility: ["push", "enhance"],
  heal: ["enhance", "regenerate", "chain"]
};

const aimToExtraEffects: Record<string, string[]> = {
  selected_target: ["burn", "push", "pull", "root", "slow", "pierce", "chain"],
  self: ["duration", "enhance", "regenerate"],
  projectile: ["burn", "push", "pull", "root", "slow", "pierce", "chain"],
  line: ["push", "pull", "root", "slow", "lingering"],
  cone: ["burn", "push", "pull", "root", "slow", "lingering"],
  area: ["push", "pull", "root", "slow", "lingering", "regenerate"],
  stripe: ["root", "slow", "lingering"],
  ground_point: ["burn", "root", "slow", "lingering", "enhance", "duration", "chain", "regenerate"]
};

export function magicMark(markId: string): MagicMarkSummary {
  return markDefinitions[markId] ?? {
    markId,
    name: titleFromMarkId(markId),
    category: "unknown"
  };
}

export function specializationsForElement(elementMarkId: string) {
  return marksFromIds(elementToSpecializations[elementMarkId] ?? []);
}

export function aimsForPath(elementMarkId: string, specializationMarkId: string) {
  return intersectMarks(
    elementToAims[elementMarkId] ?? [],
    specializationToAims[specializationMarkId] ?? []
  );
}

export function extraEffectsForPath(
  elementMarkId: string,
  specializationMarkId: string,
  aimMarkId: string
) {
  return intersectMarks(
    elementToExtraEffects[elementMarkId] ?? [],
    specializationToExtraEffects[specializationMarkId] ?? [],
    aimToExtraEffects[aimMarkId] ?? []
  );
}

function intersectMarks(...markLists: string[][]) {
  if (markLists.length === 0) {
    return [];
  }

  const remainingLists = markLists.slice(1).map((markList) => new Set(markList));
  return markLists[0]
    .filter((markId) => remainingLists.every((markSet) => markSet.has(markId)))
    .map(magicMark);
}

function marksFromIds(markIds: string[]) {
  return markIds.map(magicMark);
}

function titleFromMarkId(markId: string) {
  return markId
    .split("_")
    .filter(Boolean)
    .map((part) => `${part.slice(0, 1).toUpperCase()}${part.slice(1)}`)
    .join(" ") || "Unknown";
}
