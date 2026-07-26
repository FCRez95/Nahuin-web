package character

import (
	"math"
	"testing"

	"nahuin/server/internal/content"
)

func TestCalculatePlayerFinalBattleStatsCharacterization(t *testing.T) {
	t.Parallel()

	level := Progress{Level: 1, ExperienceToNext: ExperienceToNextCharacterLevel(1)}
	items := mustDefaultItemRegistry(t)

	tests := []struct {
		name      string
		equipment content.PlayerEquipment
		want      FinalBattleStats
	}{
		{
			name:      "no equipment",
			equipment: content.PlayerEquipment{},
			want: FinalBattleStats{
				MaxHP:          100,
				MaxMana:        100,
				AttackPower:    1,
				Defense:        1,
				DodgeChance:    0.02,
				BlockChance:    0.01,
				AttackInterval: 3,
				AttackRange:    1,
				MovementSpeed:  1,
			},
		},
		{
			name:      "starter loadout",
			equipment: content.NewStarterEquipment(),
			want: FinalBattleStats{
				MaxHP:          100,
				MaxMana:        100,
				AttackPower:    7,
				Defense:        9,
				DodgeChance:    0.01,
				BlockChance:    0.02,
				AttackInterval: 2.7,
				AttackRange:    1,
				MovementSpeed:  1,
			},
		},
		{
			name:      "wooden shield only",
			equipment: content.PlayerEquipment{OffHand: "wooden_shield"},
			want: FinalBattleStats{
				MaxHP:          100,
				MaxMana:        100,
				AttackPower:    1,
				Defense:        4,
				DodgeChance:    0.01,
				BlockChance:    0.02,
				AttackInterval: 3,
				AttackRange:    1,
				MovementSpeed:  1,
			},
		},
		{
			name:      "training axe only",
			equipment: content.PlayerEquipment{MainHand: "training_axe"},
			want: FinalBattleStats{
				MaxHP:          100,
				MaxMana:        100,
				AttackPower:    7,
				Defense:        1,
				DodgeChance:    0.02,
				BlockChance:    0.01,
				AttackInterval: 2.7,
				AttackRange:    1,
				MovementSpeed:  1,
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := CalculatePlayerFinalBattleStats(
				NewBasePlayerStats(),
				level,
				test.equipment,
				items,
			)
			assertFinalBattleStatsEqual(t, got, test.want)
		})
	}
}

func TestCalculatePlayerFinalBattleStatsUsesSuppliedItemRegistry(t *testing.T) {
	defaultItems := mustDefaultItemRegistry(t)
	axe, _ := defaultItems.Get("training_axe")
	axe.Equipment.AttackPowerBonus = 50
	customItems, err := content.NewItemRegistry([]content.ItemDefinition{axe})
	if err != nil {
		t.Fatal(err)
	}

	equipment := content.PlayerEquipment{MainHand: "training_axe"}
	level := Progress{Level: 1, ExperienceToNext: ExperienceToNextCharacterLevel(1)}
	defaultStats := CalculatePlayerFinalBattleStats(NewBasePlayerStats(), level, equipment, defaultItems)
	customStats := CalculatePlayerFinalBattleStats(NewBasePlayerStats(), level, equipment, customItems)
	if defaultStats.AttackPower != 7 || customStats.AttackPower != 51 {
		t.Fatalf("supplied registries did not isolate battle stats: default=%+v custom=%+v", defaultStats, customStats)
	}
}

func mustDefaultItemRegistry(t *testing.T) *content.ItemRegistry {
	t.Helper()

	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry.Items()
}

func assertFinalBattleStatsEqual(t *testing.T, got, want FinalBattleStats) {
	t.Helper()

	if got.MaxHP != want.MaxHP || got.MaxMana != want.MaxMana {
		t.Fatalf("resource stats mismatch: got %+v, want %+v", got, want)
	}

	fields := []struct {
		name string
		got  float64
		want float64
	}{
		{name: "AttackPower", got: got.AttackPower, want: want.AttackPower},
		{name: "Defense", got: got.Defense, want: want.Defense},
		{name: "DodgeChance", got: got.DodgeChance, want: want.DodgeChance},
		{name: "BlockChance", got: got.BlockChance, want: want.BlockChance},
		{name: "AttackInterval", got: got.AttackInterval, want: want.AttackInterval},
		{name: "AttackRange", got: got.AttackRange, want: want.AttackRange},
		{name: "MovementSpeed", got: got.MovementSpeed, want: want.MovementSpeed},
	}

	const tolerance = 1e-9
	for _, field := range fields {
		if math.Abs(field.got-field.want) > tolerance {
			t.Fatalf("%s mismatch: got %v, want %v (all stats: %+v)", field.name, field.got, field.want, got)
		}
	}
}
