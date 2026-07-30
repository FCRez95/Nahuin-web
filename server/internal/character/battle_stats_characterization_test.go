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

func TestCalculatePlayerFinalBattleStatsKeepsDualHandsIndependent(t *testing.T) {
	items := mustDefaultItemRegistry(t)
	level := Progress{Level: 1, ExperienceToNext: ExperienceToNextCharacterLevel(1)}

	tests := []struct {
		name             string
		equipment        content.PlayerEquipment
		configureSkills  func(*Skills)
		wantMain         FinalAttackStats
		wantOff          FinalAttackStats
		wantMultiplier   float64
		wantOffHandStats bool
	}{
		{
			name:      "two unmodified swords",
			equipment: content.PlayerEquipment{MainHand: "training_sword", OffHand: "training_sword"},
			configureSkills: func(skills *Skills) {
				skills.DualWielding = NewProgressPointer(1, ExperienceToNextSkillLevel(1))
			},
			wantMain:         FinalAttackStats{AttackPower: 6, AttackInterval: 2.5, AttackRange: 1},
			wantOff:          FinalAttackStats{AttackPower: 6, AttackInterval: 2.5, AttackRange: 1},
			wantMultiplier:   0.305,
			wantOffHandStats: true,
		},
		{
			name:      "learned Sword applies to both sword hands",
			equipment: content.PlayerEquipment{MainHand: "training_sword", OffHand: "training_sword"},
			configureSkills: func(skills *Skills) {
				skills.DualWielding = NewProgressPointer(1, ExperienceToNextSkillLevel(1))
				skills.SwordFighting = NewProgressPointer(5, ExperienceToNextSkillLevel(5))
			},
			wantMain:         FinalAttackStats{AttackPower: 7.2, AttackInterval: 2.4375, AttackRange: 1},
			wantOff:          FinalAttackStats{AttackPower: 7.2, AttackInterval: 2.4375, AttackRange: 1},
			wantMultiplier:   0.305,
			wantOffHandStats: true,
		},
		{
			name:      "mixed skills remain hand specific",
			equipment: content.PlayerEquipment{MainHand: "training_axe", OffHand: "training_sword"},
			configureSkills: func(skills *Skills) {
				skills.DualWielding = NewProgressPointer(100, ExperienceToNextSkillLevel(100))
				skills.AxeFighting = NewProgressPointer(2, ExperienceToNextSkillLevel(2))
				skills.SwordFighting = NewProgressPointer(4, ExperienceToNextSkillLevel(4))
			},
			wantMain:         FinalAttackStats{AttackPower: 7.56, AttackInterval: 2.673, AttackRange: 1},
			wantOff:          FinalAttackStats{AttackPower: 6.96, AttackInterval: 2.45, AttackRange: 1},
			wantMultiplier:   0.8,
			wantOffHandStats: true,
		},
		{
			name:      "empty main remains unarmed",
			equipment: content.PlayerEquipment{OffHand: "training_sword"},
			configureSkills: func(skills *Skills) {
				skills.DualWielding = NewProgressPointer(140, ExperienceToNextSkillLevel(140))
			},
			wantMain:         FinalAttackStats{AttackPower: 1, AttackInterval: 3, AttackRange: 1},
			wantOff:          FinalAttackStats{AttackPower: 6, AttackInterval: 2.5, AttackRange: 1},
			wantMultiplier:   1,
			wantOffHandStats: true,
		},
		{
			name:      "unlearned dual wielding fails closed",
			equipment: content.PlayerEquipment{MainHand: "training_axe", OffHand: "training_sword"},
			wantMain: FinalAttackStats{
				AttackPower: 7, AttackInterval: 2.7, AttackRange: 1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stats := NewBasePlayerStats()
			if test.configureSkills != nil {
				test.configureSkills(&stats.Skills)
			}
			got := CalculatePlayerFinalBattleStats(stats, level, test.equipment, items)
			assertAttackStatsEqual(t, FinalAttackStats{
				AttackPower: got.AttackPower, AttackInterval: got.AttackInterval, AttackRange: got.AttackRange,
			}, test.wantMain)
			if !test.wantOffHandStats {
				if got.OffHandAttack != nil || got.DualWieldDamageMultiplier != 0 {
					t.Fatalf("inactive dual stats leaked into result: %+v", got)
				}
				return
			}
			if got.OffHandAttack == nil {
				t.Fatalf("missing off-hand stats: %+v", got)
			}
			assertAttackStatsEqual(t, *got.OffHandAttack, test.wantOff)
			if math.Abs(got.DualWieldDamageMultiplier-test.wantMultiplier) > 1e-9 {
				t.Fatalf("dual multiplier = %v, want %v", got.DualWieldDamageMultiplier, test.wantMultiplier)
			}
		})
	}
}

func TestCalculatePlayerFinalBattleStatsAppliesBaseAndLevelAttackToBothHands(t *testing.T) {
	items := mustDefaultItemRegistry(t)
	stats := NewBasePlayerStats()
	stats.BaseAttackPower = 10
	stats.Skills.DualWielding = NewProgressPointer(1, ExperienceToNextSkillLevel(1))
	level := Progress{Level: 4, ExperienceToNext: ExperienceToNextCharacterLevel(4)}

	got := CalculatePlayerFinalBattleStats(
		stats,
		level,
		content.PlayerEquipment{MainHand: "training_axe", OffHand: "training_sword"},
		items,
	)
	if got.OffHandAttack == nil || got.AttackPower != 19 || got.OffHandAttack.AttackPower != 18 {
		t.Fatalf("base/level or weapon bonuses crossed hands: %+v", got)
	}
}

func TestDualWieldDamageMultiplierBounds(t *testing.T) {
	for _, test := range []struct {
		level int
		want  float64
	}{
		{level: 0, want: 0},
		{level: -1, want: 0},
		{level: 1, want: 0.305},
		{level: 100, want: 0.8},
		{level: 140, want: 1},
		{level: 200, want: 1},
	} {
		if got := DualWieldDamageMultiplier(test.level); math.Abs(got-test.want) > 1e-9 {
			t.Fatalf("level %d multiplier = %v, want %v", test.level, got, test.want)
		}
	}
}

func TestApplyStatBuffModifiersCopiesAndSpeedsBothHands(t *testing.T) {
	offHand := &FinalAttackStats{AttackPower: 9, AttackInterval: 2.5, AttackRange: 3}
	input := FinalBattleStats{
		AttackInterval: 3,
		OffHandAttack:  offHand,
	}

	got := ApplyStatBuffModifiers(input, StatBuffModifiers{AttackSpeedPercent: 25})

	if got.AttackInterval != 2.4 || got.OffHandAttack == nil || got.OffHandAttack.AttackInterval != 2 {
		t.Fatalf("attack-speed buff did not affect both hands: %+v", got)
	}
	if got.OffHandAttack == offHand {
		t.Fatal("attack-speed buff retained the caller's off-hand pointer")
	}
	if offHand.AttackInterval != 2.5 || input.OffHandAttack.AttackInterval != 2.5 {
		t.Fatalf("attack-speed buff mutated its input: off=%+v input=%+v", offHand, input)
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
	if got.OffHandAttack != nil || want.OffHandAttack != nil {
		if got.OffHandAttack == nil || want.OffHandAttack == nil {
			t.Fatalf("off-hand stats mismatch: got %+v, want %+v", got, want)
		}
		assertAttackStatsEqual(t, *got.OffHandAttack, *want.OffHandAttack)
	}
	if math.Abs(got.DualWieldDamageMultiplier-want.DualWieldDamageMultiplier) > 1e-9 {
		t.Fatalf("dual multiplier mismatch: got %+v, want %+v", got, want)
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

func assertAttackStatsEqual(t *testing.T, got, want FinalAttackStats) {
	t.Helper()
	const tolerance = 1e-9
	for _, field := range []struct {
		name string
		got  float64
		want float64
	}{
		{name: "AttackPower", got: got.AttackPower, want: want.AttackPower},
		{name: "AttackInterval", got: got.AttackInterval, want: want.AttackInterval},
		{name: "AttackRange", got: got.AttackRange, want: want.AttackRange},
	} {
		if math.Abs(field.got-field.want) > tolerance {
			t.Fatalf("%s mismatch: got %v, want %v", field.name, field.got, field.want)
		}
	}
}
