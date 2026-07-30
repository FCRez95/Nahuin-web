package combat

import (
	"strconv"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestDualWieldingResolvesBothDueHandsInOrderWithIndependentProgress(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, monster := combatState()
	monster.Stats.MaxHP = 1_000
	monster.CurrentHP = 1_000
	player.Equipment = content.PlayerEquipment{
		MainHand: "training_axe",
		OffHand:  "training_sword",
	}
	learnDualWielding(player, 1)
	player.Stats.Skills.AxeFighting = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)
	player.Stats.Skills.SwordFighting = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)

	outcomes := processPlayerAutoAttacksWithRolls(
		state,
		registry,
		&sequenceRolls{values: []float64{
			0.99, 0.99, 0.99,
			0.99, 0.99, 0.99,
		}},
	)

	if len(outcomes) != 2 {
		t.Fatalf("dual attack outcomes = %+v", outcomes)
	}
	if outcomes[0].AttackResult.AttackHand != content.EquipmentSlotMainHand ||
		outcomes[1].AttackResult.AttackHand != content.EquipmentSlotOffHand ||
		outcomes[0].AttackResult.Damage <= 0 ||
		outcomes[1].AttackResult.Damage <= 0 {
		t.Fatalf("dual attack order/results = %+v", outcomes)
	}
	if outcomes[0].Version.Revision+1 != outcomes[1].Version.Revision {
		t.Fatalf("dual monster revisions are not consecutive: %+v %+v", outcomes[0].Version, outcomes[1].Version)
	}
	if player.Stats.Skills.AxeFighting.CurrentExperience != 3 ||
		player.Stats.Skills.SwordFighting.CurrentExperience != 3 ||
		player.Stats.Skills.DualWielding.CurrentExperience != 10 {
		t.Fatalf("unexpected mixed progression: %+v", player.Stats.Skills)
	}
	if monster.CurrentHP != 1_000-outcomes[0].AttackResult.Damage-outcomes[1].AttackResult.Damage {
		t.Fatalf("monster HP did not include both hits: hp=%d outcomes=%+v", monster.CurrentHP, outcomes)
	}
}

func TestDualWieldingUsesIndependentDefensiveRollsCooldownsAndRanges(t *testing.T) {
	t.Run("defensive rolls", func(t *testing.T) {
		setSlimeDefensiveChances(t, 0.5, 0.5)
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_sword",
			OffHand:  "training_sword",
		}
		learnDualWielding(player, 1)

		outcomes := processPlayerAutoAttacksWithRolls(
			state,
			registry,
			&sequenceRolls{values: []float64{0, 0.99, 0}},
		)
		if len(outcomes) != 2 ||
			outcomes[0].AttackResult.Outcome != protocol.CombatResultDodged ||
			outcomes[1].AttackResult.Outcome != protocol.CombatResultBlocked {
			t.Fatalf("defensive rolls were not hand-local: %+v", outcomes)
		}
	})

	t.Run("main cooldown leaves off hand due", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_sword",
			OffHand:  "training_sword",
		}
		learnDualWielding(player, 1)
		player.LastAttackUnix = time.Now().UnixMilli()

		outcomes := processPlayerAutoAttacksWithRolls(
			state,
			registry,
			&sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
		)
		if len(outcomes) != 1 ||
			outcomes[0].AttackResult.AttackHand != content.EquipmentSlotOffHand {
			t.Fatalf("main cooldown suppressed or replaced off hand: %+v", outcomes)
		}
	})

	t.Run("off cooldown leaves main hand due", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_sword",
			OffHand:  "training_sword",
		}
		learnDualWielding(player, 1)
		player.LastOffHandAttackUnix = time.Now().UnixMilli()

		outcomes := processPlayerAutoAttacksWithRolls(
			state,
			registry,
			&sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
		)
		if len(outcomes) != 1 ||
			outcomes[0].AttackResult.AttackHand != content.EquipmentSlotMainHand {
			t.Fatalf("off cooldown suppressed or replaced main hand: %+v", outcomes)
		}
	})

	t.Run("main range does not grant off range", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		monster.Position = world.Position{X: 3, Y: 1}
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_spear",
			OffHand:  "training_sword",
		}
		learnDualWielding(player, 1)

		outcomes := processPlayerAutoAttacksWithRolls(
			state,
			registry,
			&sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
		)
		if len(outcomes) != 1 ||
			outcomes[0].AttackResult.AttackHand != content.EquipmentSlotMainHand {
			t.Fatalf("per-hand range was not enforced: %+v", outcomes)
		}
	})

	t.Run("main out of range does not suppress longer off hand", func(t *testing.T) {
		registry := combatRegistryWithTrainingSwordRange(t, 3)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		monster.Position = world.Position{X: 3, Y: 1}
		player.Equipment = content.PlayerEquipment{OffHand: "training_sword"}
		learnDualWielding(player, 1)

		outcomes := processPlayerAutoAttacksWithRolls(
			state,
			registry,
			&sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
		)
		if len(outcomes) != 1 ||
			outcomes[0].AttackResult.AttackHand != content.EquipmentSlotOffHand {
			t.Fatalf("out-of-range main suppressed longer off hand: %+v", outcomes)
		}
	})
}

func TestDualWieldingMainOutcomesDoNotIncorrectlySuppressOffHand(t *testing.T) {
	tests := []struct {
		name          string
		rolls         []float64
		configureMain func(*testing.T, *world.RuntimePlayer, *world.RuntimeMonster)
		wantMain      string
	}{
		{
			name:     "dodge",
			rolls:    []float64{0, 0.99, 0.99, 0.99},
			wantMain: protocol.CombatResultDodged,
		},
		{
			name:  "block",
			rolls: []float64{0.99, 0, 0.99, 0.99, 0.99},
			configureMain: func(t *testing.T, _ *world.RuntimePlayer, _ *world.RuntimeMonster) {
				setSlimeDefensiveChances(t, 0.01, 0.5)
			},
			wantMain: protocol.CombatResultBlocked,
		},
		{
			name:  "post-penalty zero",
			rolls: []float64{0.99, 0.99, 0, 0.99, 0.99, 0.99},
			configureMain: func(_ *testing.T, player *world.RuntimePlayer, _ *world.RuntimeMonster) {
				player.Equipment.MainHand = ""
				player.Stats.BaseAttackPower = 3
			},
			wantMain: protocol.CombatResultNoDamage,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := defaultCombatRegistry(t)
			state, player, monster := combatState()
			monster.Stats.MaxHP = 1_000
			monster.CurrentHP = 1_000
			player.Equipment = content.PlayerEquipment{
				MainHand: "training_sword",
				OffHand:  "training_sword",
			}
			learnDualWielding(player, 1)
			if test.configureMain != nil {
				test.configureMain(t, player, monster)
			}

			outcomes := processPlayerAutoAttacksWithRolls(
				state,
				registry,
				&sequenceRolls{values: test.rolls},
			)
			if len(outcomes) != 2 ||
				outcomes[0].AttackResult.Outcome != test.wantMain ||
				outcomes[1].AttackResult.AttackHand != content.EquipmentSlotOffHand ||
				outcomes[1].AttackResult.Damage <= 0 {
				t.Fatalf("main %s suppressed off hand: %+v", test.name, outcomes)
			}
			if test.name == "post-penalty zero" {
				if player.LastAttackUnix == 0 ||
					player.Stats.Skills.UnarmedCombat != nil ||
					player.Stats.Skills.DualWielding.CurrentExperience != 5 {
					t.Fatalf("zero-damage progression/cooldown changed: %+v", player)
				}
			}
		})
	}
}

func TestDualWieldingMainKillSuppressesOffHandRewards(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, monster := combatState()
	player.Equipment = content.PlayerEquipment{
		MainHand: "training_sword",
		OffHand:  "training_sword",
	}
	learnDualWielding(player, 1)
	player.Stats.Skills.SwordFighting = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)
	monster.CurrentHP = 1
	startingCharacterXP := player.CharacterLevel.CurrentExperience

	outcomes := processPlayerAutoAttacksWithRolls(
		state,
		registry,
		&sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
	)
	if len(outcomes) != 1 ||
		outcomes[0].AttackResult.AttackHand != content.EquipmentSlotMainHand ||
		outcomes[0].AttackResult.Outcome != protocol.CombatResultKilled {
		t.Fatalf("main kill did not suppress off hand: %+v", outcomes)
	}
	if player.LastOffHandAttackUnix != 0 ||
		player.Stats.Skills.SwordFighting.CurrentExperience != 3 ||
		player.Stats.Skills.DualWielding.CurrentExperience != 5 ||
		player.CharacterLevel.CurrentExperience <= startingCharacterXP ||
		len(outcomes[0].Loot) > 1 {
		t.Fatalf("main kill duplicated rewards: player=%+v outcome=%+v", player, outcomes[0])
	}
}

func TestDualWieldingDamageUsesSnapshottedMultiplierAndStats(t *testing.T) {
	for _, test := range []struct {
		level int
	}{
		{level: 1},
		{level: 100},
		{level: 140},
		{level: 200},
	} {
		t.Run(characterSkillLevelName(test.level), func(t *testing.T) {
			registry := defaultCombatRegistry(t)
			state, player, monster := combatState()
			monster.Stats.MaxHP = 1_000
			monster.CurrentHP = 1_000
			player.Equipment = content.PlayerEquipment{
				MainHand: "training_sword",
				OffHand:  "training_sword",
			}
			learnDualWielding(player, test.level)
			player.Stats.Skills.SwordFighting = &character.Progress{
				Level:             1,
				CurrentExperience: 49,
				ExperienceToNext:  character.ExperienceToNextSkillLevel(1),
			}
			stats := world.PlayerFinalBattleStats(
				player,
				registry.Items(),
				time.Now().UnixMilli(),
			)
			monsterStats := CalculateMonsterFinalBattleStats(monster.MonsterType)
			normalDamage := calculateRolledDamage(
				stats.AttackPower,
				monsterStats,
				&sequenceRolls{values: []float64{0.99}},
			)
			wantDamage := int(float64(normalDamage) * character.DualWieldDamageMultiplier(test.level))

			outcomes := processPlayerAutoAttacksWithRolls(
				state,
				registry,
				&sequenceRolls{values: []float64{
					0.99, 0.99, 0.99,
					0.99, 0.99, 0.99,
				}},
			)
			if len(outcomes) != 2 ||
				outcomes[0].AttackResult.Damage != wantDamage ||
				outcomes[1].AttackResult.Damage != wantDamage {
				t.Fatalf("level %d damage did not use one snapshot: want=%d outcomes=%+v", test.level, wantDamage, outcomes)
			}
			if len(outcomes[0].SkillLevelChanges) != 1 ||
				outcomes[0].SkillLevelChanges[0].SkillID != content.SkillIDSwordFighting ||
				outcomes[1].AttackResult.Damage != outcomes[0].AttackResult.Damage {
				t.Fatalf("main level-up changed paired off-hand snapshot: %+v", outcomes)
			}
		})
	}
}

func TestDualWieldingProgressionHandlesSameTypeUnlearnedAndEmptyMain(t *testing.T) {
	t.Run("same type", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_sword",
			OffHand:  "training_sword",
		}
		learnDualWielding(player, 1)
		player.Stats.Skills.SwordFighting = character.NewProgressPointer(
			1,
			character.ExperienceToNextSkillLevel(1),
		)

		outcomes := dualDamagingOutcomes(t, state, registry)
		if len(outcomes) != 2 ||
			player.Stats.Skills.SwordFighting.CurrentExperience != 6 ||
			player.Stats.Skills.DualWielding.CurrentExperience != 10 {
			t.Fatalf("same-type progression = player %+v outcomes %+v", player, outcomes)
		}
	})

	t.Run("unlearned native type", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_sword",
			OffHand:  "training_sword",
		}
		learnDualWielding(player, 1)

		outcomes := dualDamagingOutcomes(t, state, registry)
		if len(outcomes) != 2 ||
			player.Stats.Skills.SwordFighting != nil ||
			player.Stats.Skills.DualWielding.CurrentExperience != 10 {
			t.Fatalf("unlearned native type gained progress: player %+v outcomes %+v", player, outcomes)
		}
	})

	t.Run("empty main learns unarmed", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{OffHand: "training_sword"}
		learnDualWielding(player, 1)

		outcomes := dualDamagingOutcomes(t, state, registry)
		if len(outcomes) != 2 ||
			outcomes[0].AttackResult.AttackHand != content.EquipmentSlotMainHand ||
			player.Stats.Skills.UnarmedCombat == nil ||
			player.Stats.Skills.UnarmedCombat.CurrentExperience != 5 ||
			player.Stats.Skills.SwordFighting != nil ||
			player.Stats.Skills.DualWielding.CurrentExperience != 10 {
			t.Fatalf("empty-main progression = player %+v outcomes %+v", player, outcomes)
		}
	})

	t.Run("native then dual level changes", func(t *testing.T) {
		registry := defaultCombatRegistry(t)
		state, player, monster := combatState()
		monster.Stats.MaxHP = 1_000
		monster.CurrentHP = 1_000
		player.Equipment = content.PlayerEquipment{
			MainHand: "training_sword",
			OffHand:  "training_sword",
		}
		player.Stats.Skills.SwordFighting = &character.Progress{
			Level: 1, CurrentExperience: 48,
			ExperienceToNext: character.ExperienceToNextSkillLevel(1),
		}
		player.Stats.Skills.DualWielding = &character.Progress{
			Level: 1, CurrentExperience: 47,
			ExperienceToNext: character.ExperienceToNextSkillLevel(1),
		}

		outcomes := dualDamagingOutcomes(t, state, registry)
		if len(outcomes) != 2 ||
			len(outcomes[0].SkillLevelChanges) != 2 ||
			outcomes[0].SkillLevelChanges[0].SkillID != content.SkillIDSwordFighting ||
			outcomes[0].SkillLevelChanges[1].SkillID != content.SkillIDDualWielding {
			t.Fatalf("same-hit level changes are not native then dual: %+v", outcomes)
		}
	})
}

func TestDualWieldingAppliesOneNativeQuestFactPerDamagingHand(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, monster := combatState()
	player.Equipment = content.PlayerEquipment{
		MainHand: "training_sword",
		OffHand:  "training_sword",
	}
	learnDualWielding(player, 1)
	player.Quests = []character.QuestProgress{
		combatQuestProgress(t, registry, content.QuestIDRookGuardSwordFightingInitiation),
	}
	stats := world.PlayerFinalBattleStats(player, registry.Items(), time.Now().UnixMilli())
	normalDamage := calculateRolledDamage(
		stats.AttackPower,
		CalculateMonsterFinalBattleStats(monster.MonsterType),
		&sequenceRolls{values: []float64{0.99}},
	)
	handDamage := int(float64(normalDamage) * stats.DualWieldDamageMultiplier)
	if handDamage <= 0 {
		t.Fatalf("fixture did not produce positive hand damage: stats=%+v", stats)
	}
	monster.Stats.MaxHP = handDamage * 2
	monster.CurrentHP = handDamage * 2

	outcomes := dualDamagingOutcomes(t, state, registry)

	if len(outcomes) != 2 ||
		outcomes[0].AttackResult.Outcome != protocol.CombatResultHit ||
		outcomes[1].AttackResult.Outcome != protocol.CombatResultKilled ||
		len(outcomes[0].QuestApplications) != 1 ||
		len(outcomes[1].QuestApplications) != 1 {
		t.Fatalf("per-hand quest applications = %+v", outcomes)
	}
	if player.Quests[0].Requirements[0].CurrentCount != 2 ||
		player.Quests[0].Requirements[1].CurrentCount != 1 {
		t.Fatalf("per-hand hit/kill facts = %+v", player.Quests[0])
	}
	if len(outcomes[0].QuestApplications[0].ChangedRequirementIDs) != 1 ||
		len(outcomes[1].QuestApplications[0].ChangedRequirementIDs) != 2 {
		t.Fatalf("hit and kill facts were assigned to the wrong hand: %+v", outcomes)
	}
}

func dualDamagingOutcomes(
	t *testing.T,
	state *world.State,
	registry *content.Registry,
) []PlayerAttackOutcome {
	t.Helper()
	outcomes := processPlayerAutoAttacksWithRolls(
		state,
		registry,
		&sequenceRolls{values: []float64{
			0.99, 0.99, 0.99,
			0.99, 0.99, 0.99,
		}},
	)
	for _, outcome := range outcomes {
		if outcome.AttackResult.Damage <= 0 {
			t.Fatalf("expected positive dual damage: %+v", outcomes)
		}
	}
	return outcomes
}

func learnDualWielding(player *world.RuntimePlayer, level int) {
	player.Stats.Skills.DualWielding = character.NewProgressPointer(
		level,
		character.ExperienceToNextSkillLevel(level),
	)
}

func characterSkillLevelName(level int) string {
	return "level_" + strconv.Itoa(level)
}

func combatRegistryWithTrainingSwordRange(t *testing.T, attackRange float64) *content.Registry {
	t.Helper()
	defaults := defaultCombatRegistry(t)
	definitions := defaults.Items().All()
	for index := range definitions {
		if definitions[index].ItemID == "training_sword" {
			definitions[index].Equipment.AttackRange = attackRange
		}
	}
	registry, err := content.NewRegistry(
		definitions,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func setSlimeDefensiveChances(t *testing.T, dodgeChance, blockChance float64) {
	t.Helper()
	original := content.MonsterTypes["slime"]
	updated := original
	updated.DodgeChance = dodgeChance
	updated.BlockChance = blockChance
	content.MonsterTypes["slime"] = updated
	t.Cleanup(func() {
		content.MonsterTypes["slime"] = original
	})
}
