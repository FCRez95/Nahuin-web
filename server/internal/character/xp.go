package character

import "nahuin/server/internal/content"

const (
	weaponSkillXPPerDamageAction = 5
	magicSkillXPPerAction        = 1500
	shieldSkillXPPerDamageAction = 5
	dodgingXPPerSuccessfulDodge  = 15
	blockingXPPerSuccessfulBlock = 15
)

func AwardCharacterXP(characterLevel *Progress, amount int) bool {
	return awardProgressXP(characterLevel, amount, ExperienceToNextCharacterLevel)
}

func AwardUnarmedCombatXP(skills *Skills) bool {
	return awardProgressXP(ensureProgress(&skills.UnarmedCombat), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
}

func AwardWeaponSkillXP(skills *Skills, weaponSkillType content.WeaponSkillType) bool {
	switch weaponSkillType {
	case content.WeaponSkillAxeFighting:
		return awardProgressXP(ensureProgress(&skills.AxeFighting), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillSwordFighting:
		return awardProgressXP(ensureProgress(&skills.SwordFighting), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillClubFighting:
		return awardProgressXP(ensureProgress(&skills.ClubFighting), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillDistanceFighting:
		return awardProgressXP(ensureProgress(&skills.DistanceFighting), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	case content.WeaponSkillMagic:
		return AwardMagicSkillXP(skills)
	case content.WeaponSkillUnarmedCombat:
		return awardProgressXP(ensureProgress(&skills.UnarmedCombat), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	default:
		return awardProgressXP(ensureProgress(&skills.UnarmedCombat), weaponSkillXPPerDamageAction, ExperienceToNextSkillLevel)
	}
}

func AwardMagicSkillXP(skills *Skills) bool {
	return awardProgressXP(ensureProgress(&skills.Magic), magicSkillXPPerAction, ExperienceToNextSkillLevel)
}

func AwardShieldXP(skills *Skills) bool {
	return awardProgressXP(ensureProgress(&skills.Shield), shieldSkillXPPerDamageAction, ExperienceToNextSkillLevel)
}

func AwardDodgingXP(skills *Skills) bool {
	return awardProgressXP(ensureProgress(&skills.Dodging), dodgingXPPerSuccessfulDodge, ExperienceToNextSkillLevel)
}

func AwardBlockingXP(skills *Skills) bool {
	return awardProgressXP(ensureProgress(&skills.Blocking), blockingXPPerSuccessfulBlock, ExperienceToNextSkillLevel)
}

func ensureProgress(progress **Progress) *Progress {
	if *progress == nil {
		*progress = NewProgressPointer(1, ExperienceToNextSkillLevel(1))
	}

	return *progress
}

func awardProgressXP(progress *Progress, amount int, experienceToNextFunc func(int) int) bool {
	if progress == nil || amount <= 0 {
		return false
	}

	if progress.Level <= 0 {
		progress.Level = 1
		progress.ExperienceToNext = experienceToNextFunc(progress.Level)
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
