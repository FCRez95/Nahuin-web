import type { QuestCompletedMessage, QuestRewardItemSummary } from "../../shared/types";

export function formatQuestCompletedStatus(
  payload: QuestCompletedMessage["payload"]
): string {
  const learned = payload.learnedSkill;
  if (learned?.newlyLearned) {
    return `Lesson complete: learned ${formatSkillId(learned.skillId)} and received ${payload.rewardExperience} experience`;
  }

  const rewards: string[] = [];
  if (payload.rewardExperience > 0) {
    rewards.push(`${payload.rewardExperience} experience`);
  }
  rewards.push(...payload.grantedItems.map(formatGrantedItem));
  return rewards.length > 0
    ? `Quest complete: received ${rewards.join(" and ")}`
    : "Quest complete.";
}

function formatGrantedItem(item: QuestRewardItemSummary): string {
  if (item.quantity === 1) {
    return item.name;
  }
  const name = item.name.endsWith("s") ? item.name : `${item.name}s`;
  return `${item.quantity} ${name}`;
}

function formatSkillId(skillId: string): string {
  return skillId
    .split("_")
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(" ");
}
