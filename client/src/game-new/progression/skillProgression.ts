import type {
  LearnedSkillSummary,
  PlayerSnapshot,
  Progress,
  SkillId
} from "../../shared/types";

export function mergeLearnedSkill(
  player: PlayerSnapshot,
  learned: LearnedSkillSummary | undefined
): PlayerSnapshot {
  if (learned?.skillId !== "running") return player;
  return mergeRunningProgress(player, learned.progress);
}

export function mergeSkillLevel(
  player: PlayerSnapshot,
  skillId: SkillId,
  level: number
): PlayerSnapshot {
  if (skillId !== "running") return player;
  const current = player.stats.skills?.running;
  if (!Number.isInteger(level) || level <= 0 || (current?.level ?? 0) >= level) {
    return player;
  }
  return mergeRunningProgress(player, {
    level,
    currentExperience: current?.currentExperience ?? 0,
    experienceToNext: current?.experienceToNext ?? 0
  });
}

function mergeRunningProgress(
  player: PlayerSnapshot,
  incoming: Progress
): PlayerSnapshot {
  const current = player.stats.skills?.running;
  if ((current?.level ?? 0) > incoming.level) return player;
  if (
    current?.level === incoming.level &&
    current.currentExperience === incoming.currentExperience &&
    current.experienceToNext === incoming.experienceToNext
  ) {
    return player;
  }
  return {
    ...player,
    stats: {
      ...player.stats,
      skills: {
        ...player.stats.skills,
        running: { ...incoming }
      }
    }
  };
}
