package character

import "nahuin/server/internal/content"

const (
	weaponSkillXPPerDamageAction = 50
	shieldSkillXPPerDamageAction = 1
	dodgingXPPerSuccessfulDodge  = 5
	blockingXPPerSuccessfulBlock = 5
)

func AwardCharacterXP(characterLevel *Progress, amount int) bool {
	return awardProgressXP(characterLevel, amount, ExperienceToNextCharacterLevel)
}

func AwardUnarmedCombatXP(skills *Skills) bool {
	return awardProgressXP(&skills.UnarmedCombat, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
}

func AwardWeaponSkillXP(skills *Skills, weaponSkillType content.WeaponSkillType) bool {
	switch weaponSkillType {
	case content.WeaponSkillAxeFighting:
		return awardProgressXP(&skills.AxeFighting, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillSwordFighting:
		return awardProgressXP(&skills.SwordFighting, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillClubFighting:
		return awardProgressXP(&skills.ClubFighting, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillDistanceFighting:
		return awardProgressXP(&skills.DistanceFighting, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillMagic:
		return awardProgressXP(&skills.Magic, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillUnarmedCombat:
		return awardProgressXP(&skills.UnarmedCombat, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	default:
		return awardProgressXP(&skills.UnarmedCombat, weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	}
}

func AwardShieldXP(skills *Skills) bool {
	return awardProgressXP(&skills.Shield, shieldSkillXPPerDamageAction, ExperienceToNextSkillLevel)
}

func AwardDodgingXP(skills *Skills) bool {
	return awardProgressXP(&skills.Dodging, dodgingXPPerSuccessfulDodge, ExperienceToNextSkillLevel)
}

func AwardBlockingXP(skills *Skills) bool {
	return awardProgressXP(&skills.Blocking, blockingXPPerSuccessfulBlock, ExperienceToNextSkillLevel)
}

func awardProgressXP(progress *Progress, amount int, experienceToNextFunc func(int) int) bool {
	if progress == nil || amount <= 0 {
		return false
	}

	startingLevel := progress.Level
	progress.CurrentExperience += amount

	for progress.CurrentExperience >= progress.ExperienceToNext {
		progress.CurrentExperience -= progress.ExperienceToNext
		progress.Level++
		progress.ExperienceToNext = experienceToNextFunc(progress.Level)
	}

	return progress.Level > startingLevel
}
