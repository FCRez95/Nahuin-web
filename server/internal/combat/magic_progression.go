package combat

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func awardPlayerWeaponSkillXP(
	player *world.RuntimePlayer,
	weaponSkillType content.WeaponSkillType,
) bool {
	if player == nil {
		return false
	}

	if weaponSkillType == content.WeaponSkillMagic {
		return awardMagicSkillXP(player)
	}

	return character.AwardWeaponSkillXP(&player.Stats.Skills, weaponSkillType)
}

func awardMagicSkillXP(player *world.RuntimePlayer) bool {
	if player == nil {
		return false
	}

	startingLevel := magicSkillLevel(player)
	leveledUp := character.AwardWeaponSkillXP(&player.Stats.Skills, content.WeaponSkillMagic)
	endingLevel := magicSkillLevel(player)
	player.MagicSpecializationPoints += specializationPointsEarnedForMagicLevels(
		startingLevel,
		endingLevel,
	)
	return leveledUp
}

func magicSkillLevel(player *world.RuntimePlayer) int {
	if player == nil || player.Stats.Skills.Magic == nil {
		return 0
	}

	return player.Stats.Skills.Magic.Level
}

func specializationPointsEarnedForMagicLevels(startingLevel int, endingLevel int) int {
	if endingLevel <= startingLevel {
		return 0
	}

	startingMilestones := startingLevel / 10
	endingMilestones := endingLevel / 10
	if endingMilestones <= startingMilestones {
		return 0
	}

	return endingMilestones - startingMilestones
}
