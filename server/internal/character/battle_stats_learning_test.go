package character

import (
	"testing"

	"nahuin/server/internal/content"
)

func TestEquipmentSkillBonusesRequireLearnedSkills(t *testing.T) {
	if effectiveSkillLevel(nil, 99) != 0 {
		t.Fatal("equipment bonus activated an unlearned skill")
	}
	if got := effectiveSkillLevel(&Progress{Level: 3}, 2); got != 5 {
		t.Fatalf("learned skill did not include equipment bonus: %d", got)
	}

	stats := NewBasePlayerStats()
	level := Progress{Level: 1, ExperienceToNext: ExperienceToNextCharacterLevel(1)}
	equipment := content.PlayerEquipment{OffHand: "wooden_shield"}
	items := mustDefaultItemRegistry(t)
	unlearned := CalculatePlayerFinalBattleStats(stats, level, equipment, items)
	if unlearned.Defense != 4 {
		t.Fatalf("Wooden Shield flat defense changed: %+v", unlearned)
	}
	stats.Skills.Shield = NewProgressPointer(1, ExperienceToNextSkillLevel(1))
	learned := CalculatePlayerFinalBattleStats(stats, level, equipment, items)
	if learned.Defense <= unlearned.Defense {
		t.Fatalf("learned Shield bonus was not activated: before=%v after=%v", unlearned.Defense, learned.Defense)
	}
}

func TestFreshDefaultStatsContainNoLearnedSkills(t *testing.T) {
	stats := NewDefaultPlayerStats()
	if stats.Skills != (Skills{}) {
		t.Fatalf("fresh stats unexpectedly contain learned skills: %+v", stats.Skills)
	}
}
