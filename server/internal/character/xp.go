package character

import "nahuin/server/internal/content"

const (
	weaponSkillXPPerDamageAction          = 5
	dualWieldingXPPerDamageAction         = 5
	dualWieldWeaponSkillXPPerDamageAction = 3
	magicSkillXPPerAction                 = 10
	shieldSkillXPPerDamageAction          = 5
	dodgingXPPerSuccessfulDodge           = 15
	blockingXPPerSuccessfulBlock          = 15
	runningXPPerDistanceAward             = 5
)

type SkillLevelChange struct {
	SkillID content.SkillID
	Level   int
}

type SkillAwardResult struct {
	Progress     Progress
	NewlyLearned bool
	LevelChange  *SkillLevelChange
}

func AwardCharacterXP(characterLevel *Progress, amount int) bool {
	return awardProgressXP(characterLevel, amount, ExperienceToNextCharacterLevel)
}

func AwardUnarmedCombatXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(SkillProgress(skills, content.SkillIDUnarmedCombat), content.SkillIDUnarmedCombat, weaponSkillXPPerDamageAction)
}

func AwardWeaponSkillXP(skills *Skills, weaponSkillType content.WeaponSkillType) *SkillLevelChange {
	skillID, ok := content.SkillIDForWeaponSkill(weaponSkillType)
	if !ok {
		return nil
	}
	switch skillID {
	case content.SkillIDAxeFighting,
		content.SkillIDSwordFighting,
		content.SkillIDClubFighting,
		content.SkillIDDistanceFighting,
		content.SkillIDUnarmedCombat:
		return AwardWeaponSkillXPAmount(skills, weaponSkillType, weaponSkillXPPerDamageAction)
	case content.SkillIDMagic:
		return AwardMagicSkillXP(skills)
	default:
		return nil
	}
}

func AwardDualWieldWeaponSkillXP(
	skills *Skills,
	weaponSkillType content.WeaponSkillType,
) *SkillLevelChange {
	return AwardWeaponSkillXPAmount(
		skills,
		weaponSkillType,
		dualWieldWeaponSkillXPPerDamageAction,
	)
}

func AwardWeaponSkillXPAmount(
	skills *Skills,
	weaponSkillType content.WeaponSkillType,
	amount int,
) *SkillLevelChange {
	skillID, ok := content.SkillIDForWeaponSkill(weaponSkillType)
	if !ok {
		return nil
	}
	switch skillID {
	case content.SkillIDAxeFighting,
		content.SkillIDSwordFighting,
		content.SkillIDClubFighting,
		content.SkillIDDistanceFighting,
		content.SkillIDUnarmedCombat:
		return awardSkillProgressXP(SkillProgress(skills, skillID), skillID, amount)
	default:
		return nil
	}
}

func AwardDualWieldingXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(
		SkillProgress(skills, content.SkillIDDualWielding),
		content.SkillIDDualWielding,
		dualWieldingXPPerDamageAction,
	)
}

func AwardMagicSkillXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(SkillProgress(skills, content.SkillIDMagic), content.SkillIDMagic, magicSkillXPPerAction)
}

func AwardShieldXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(SkillProgress(skills, content.SkillIDShield), content.SkillIDShield, shieldSkillXPPerDamageAction)
}

func AwardDodgingXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(SkillProgress(skills, content.SkillIDDodging), content.SkillIDDodging, dodgingXPPerSuccessfulDodge)
}

func AwardBlockingXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(SkillProgress(skills, content.SkillIDBlocking), content.SkillIDBlocking, blockingXPPerSuccessfulBlock)
}

func AwardRunningXP(skills *Skills) *SkillLevelChange {
	return awardSkillProgressXP(SkillProgress(skills, content.SkillIDRunning), content.SkillIDRunning, runningXPPerDistanceAward)
}

func LearnAndAwardUnarmedHitXP(skills *Skills) (SkillAwardResult, error) {
	newlyLearned, err := LearnSkill(skills, content.SkillIDUnarmedCombat)
	if err != nil {
		return SkillAwardResult{}, err
	}
	levelChange := AwardUnarmedCombatXP(skills)
	progress := SkillProgress(skills, content.SkillIDUnarmedCombat)
	if progress == nil {
		return SkillAwardResult{}, nil
	}
	return SkillAwardResult{
		Progress: *progress, NewlyLearned: newlyLearned, LevelChange: levelChange,
	}, nil
}

func awardSkillProgressXP(progress *Progress, skillID content.SkillID, amount int) *SkillLevelChange {
	if progress == nil {
		return nil
	}
	if !awardProgressXP(progress, amount, ExperienceToNextSkillLevel) {
		return nil
	}
	return &SkillLevelChange{SkillID: skillID, Level: progress.Level}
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
