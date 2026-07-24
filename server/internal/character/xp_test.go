package character

import (
	"testing"

	"nahuin/server/internal/content"
)

func TestOrdinarySkillAwardsNeverTeachMissingSkills(t *testing.T) {
	var skills Skills
	if AwardWeaponSkillXP(&skills, content.WeaponSkillAxeFighting) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillSwordFighting) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillClubFighting) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillDistanceFighting) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillMagic) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillUnarmedCombat) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillType("")) != nil ||
		AwardWeaponSkillXP(&skills, content.WeaponSkillType("unknown")) != nil ||
		AwardRunningXP(&skills) != nil ||
		AwardShieldXP(&skills) != nil ||
		AwardBlockingXP(&skills) != nil ||
		AwardDodgingXP(&skills) != nil {
		t.Fatal("an ordinary award reported a level change for an unlearned skill")
	}
	if skills != (Skills{}) {
		t.Fatalf("ordinary awards taught a missing skill: %+v", skills)
	}
}

func TestLearnAndAwardUnarmedHitXPIsIdempotentAndPreservesProgress(t *testing.T) {
	var skills Skills
	first, err := LearnAndAwardUnarmedHitXP(&skills)
	if err != nil {
		t.Fatal(err)
	}
	if !first.NewlyLearned || first.Progress.Level != 1 ||
		first.Progress.CurrentExperience != 5 || first.Progress.ExperienceToNext != 50 ||
		first.LevelChange != nil {
		t.Fatalf("unexpected first unarmed award: %+v", first)
	}
	second, err := LearnAndAwardUnarmedHitXP(&skills)
	if err != nil {
		t.Fatal(err)
	}
	if second.NewlyLearned || second.Progress.CurrentExperience != 10 {
		t.Fatalf("unexpected repeated unarmed award: %+v", second)
	}

	skills.UnarmedCombat = &Progress{
		Level: 4, CurrentExperience: 40, ExperienceToNext: ExperienceToNextSkillLevel(4),
	}
	higher, err := LearnAndAwardUnarmedHitXP(&skills)
	if err != nil {
		t.Fatal(err)
	}
	if higher.NewlyLearned || higher.Progress.Level != 4 || higher.Progress.CurrentExperience != 45 {
		t.Fatalf("existing higher progress was reset: %+v", higher)
	}
}

func TestSkillAwardReportsCanonicalIdentityAndFinalLevel(t *testing.T) {
	skills := Skills{Running: &Progress{
		Level: 1, CurrentExperience: 49, ExperienceToNext: ExperienceToNextSkillLevel(1),
	}}
	change := AwardRunningXP(&skills)
	if change == nil || change.SkillID != content.SkillIDRunning || change.Level != 2 {
		t.Fatalf("unexpected Running change: %+v", change)
	}
	if skills.Running.Level != 2 || skills.Running.CurrentExperience != 4 {
		t.Fatalf("unexpected Running progress: %+v", skills.Running)
	}
}
