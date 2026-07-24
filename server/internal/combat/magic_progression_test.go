package combat

import (
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/world"
)

const magicProgressionTestRemainingXP = 1

func TestAwardMagicSkillXPAwardsSpecializationPointAtLevelTen(t *testing.T) {
	player := &world.RuntimePlayer{
		Stats: character.PlayerStats{
			Skills: character.Skills{
				Magic: &character.Progress{
					Level:             9,
					CurrentExperience: character.ExperienceToNextSkillLevel(9) - magicProgressionTestRemainingXP,
					ExperienceToNext:  character.ExperienceToNextSkillLevel(9),
				},
			},
		},
	}

	leveledUp := awardMagicSkillXP(player)

	if leveledUp == nil || leveledUp.SkillID != "magic" || leveledUp.Level != 10 {
		t.Fatalf("expected canonical Magic level change, got %+v", leveledUp)
	}
	if player.Stats.Skills.Magic.Level != 10 {
		t.Fatalf("expected magic level 10, got %d", player.Stats.Skills.Magic.Level)
	}
	if player.MagicSpecializationPoints != 1 {
		t.Fatalf("expected 1 specialization point, got %d", player.MagicSpecializationPoints)
	}
}

func TestAwardMagicSkillXPDoesNotAwardSpecializationPointBeforeMilestone(t *testing.T) {
	player := &world.RuntimePlayer{
		Stats: character.PlayerStats{
			Skills: character.Skills{
				Magic: &character.Progress{
					Level:             8,
					CurrentExperience: character.ExperienceToNextSkillLevel(8) - magicProgressionTestRemainingXP,
					ExperienceToNext:  character.ExperienceToNextSkillLevel(8),
				},
			},
		},
	}

	leveledUp := awardMagicSkillXP(player)

	if leveledUp == nil || leveledUp.SkillID != "magic" || leveledUp.Level != 9 {
		t.Fatalf("expected canonical Magic level change, got %+v", leveledUp)
	}
	if player.Stats.Skills.Magic.Level != 9 {
		t.Fatalf("expected magic level 9, got %d", player.Stats.Skills.Magic.Level)
	}
	if player.MagicSpecializationPoints != 0 {
		t.Fatalf("expected no specialization points, got %d", player.MagicSpecializationPoints)
	}
}
