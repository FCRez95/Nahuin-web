import type { PlayerProgressionSnapshot, PlayerSnapshot } from "../../shared/types";

export type PlayerProgressionMerge = {
  player: PlayerSnapshot;
  applied: boolean;
  leveledUp: boolean;
};

export function mergePlayerProgression(
  current: PlayerSnapshot,
  incoming: PlayerProgressionSnapshot
): PlayerProgressionMerge {
  const currentTuple = [current.characterLevel.level, current.characterLevel.currentExperience];
  const incomingTuple = [incoming.characterLevel.level, incoming.characterLevel.currentExperience];
  const newer = incomingTuple[0] > currentTuple[0] ||
    (incomingTuple[0] === currentTuple[0] && incomingTuple[1] > currentTuple[1]);
  if (!newer) {
    return { player: current, applied: false, leveledUp: false };
  }
  return {
    player: {
      ...current,
      characterLevel: { ...incoming.characterLevel },
      stats: {
        ...current.stats,
        maxHp: incoming.maxHp,
        maxMana: incoming.maxMana
      }
    },
    applied: true,
    leveledUp: incoming.characterLevel.level > current.characterLevel.level
  };
}
