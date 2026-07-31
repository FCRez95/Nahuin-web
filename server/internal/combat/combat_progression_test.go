package combat

import (
	"reflect"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/questflow"
	"nahuin/server/internal/world"
)

type sequenceRolls struct {
	values []float64
	index  int
}

func (rolls *sequenceRolls) Float64() float64 {
	if rolls.index >= len(rolls.values) {
		return 0.99
	}
	value := rolls.values[rolls.index]
	rolls.index++
	return value
}

func TestPlayerAttackAppliesAtomicWeaponFactsAndIdentifiedLevelChange(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, monster := combatState()
	player.Equipment.MainHand = "training_axe"
	player.Stats.Skills.AxeFighting = &character.Progress{
		Level: 1, CurrentExperience: 49, ExperienceToNext: character.ExperienceToNextSkillLevel(1),
	}
	player.Quests = []character.QuestProgress{
		combatQuestProgress(t, registry, content.QuestIDRookGuardAxeFightingInitiation),
	}
	monster.CurrentHP = 1

	outcomes := processPlayerAutoAttacksWithRolls(
		state, registry, &sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
	)
	if len(outcomes) != 1 {
		t.Fatalf("expected one attack, got %+v", outcomes)
	}
	outcome := outcomes[0]
	if outcome.AttackResult.Outcome != protocol.CombatResultKilled ||
		outcome.AttackResult.Damage <= 0 ||
		outcome.AttackResult.AttackHand != content.EquipmentSlotMainHand {
		t.Fatalf("expected a damaging kill: %+v", outcome.AttackResult)
	}
	if !outcome.PrivateRefresh {
		t.Fatal("damaging progression did not invalidate the private character summary")
	}
	if len(outcome.SkillLevelChanges) != 1 ||
		outcome.SkillLevelChanges[0].SkillID != content.SkillIDAxeFighting ||
		outcome.SkillLevelChanges[0].Level != 2 {
		t.Fatalf("unexpected level changes: %+v", outcome.SkillLevelChanges)
	}
	if outcome.QuestProgressionError != nil || len(outcome.QuestApplications) != 1 {
		t.Fatalf("unexpected quest result: applications=%+v err=%v", outcome.QuestApplications, outcome.QuestProgressionError)
	}
	if !reflect.DeepEqual(
		outcome.QuestApplications[0].ChangedRequirementIDs,
		[]string{"land_20_axe_hits", "defeat_5_monsters_with_axe"},
	) {
		t.Fatalf("hit and kill facts were not applied atomically: %+v", outcome.QuestApplications)
	}
	if player.Quests[0].Requirements[0].CurrentCount != 1 ||
		player.Quests[0].Requirements[1].CurrentCount != 1 {
		t.Fatalf("runtime journal was not advanced: %+v", player.Quests)
	}
}

func TestUnarmedCombatIsLearnedOnlyByPositiveUnarmedDamage(t *testing.T) {
	t.Run("first damaging hit learns and awards exactly five XP", func(t *testing.T) {
		state, player, _ := combatState()
		outcomes := processPlayerAutoAttacksWithRolls(
			state, nil, &sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
		)
		if len(outcomes) != 1 || outcomes[0].AttackResult.Damage <= 0 {
			t.Fatalf("expected damaging attack: %+v", outcomes)
		}
		progress := player.Stats.Skills.UnarmedCombat
		if progress == nil || progress.Level != 1 || progress.CurrentExperience != 5 {
			t.Fatalf("unexpected learned Unarmed Combat: %+v", progress)
		}
	})

	t.Run("dodge does not learn", func(t *testing.T) {
		state, player, _ := combatState()
		outcomes := processPlayerAutoAttacksWithRolls(
			state, nil, &sequenceRolls{values: []float64{0}},
		)
		if len(outcomes) != 1 ||
			outcomes[0].AttackResult.Outcome != protocol.CombatResultDodged {
			t.Fatalf("expected dodged attack: %+v", outcomes)
		}
		if player.Stats.Skills.UnarmedCombat != nil {
			t.Fatalf("dodge taught Unarmed Combat: %+v", player.Stats.Skills.UnarmedCombat)
		}
	})

	t.Run("zero damage does not learn", func(t *testing.T) {
		state, player, _ := combatState()
		player.Stats.BaseAttackPower = 1
		outcomes := processPlayerAutoAttacksWithRolls(
			state, nil, &sequenceRolls{values: []float64{0.99, 0.99, 0}},
		)
		if len(outcomes) != 1 || outcomes[0].AttackResult.Damage != 0 {
			t.Fatalf("expected zero-damage connection: %+v", outcomes)
		}
		if player.Stats.Skills.UnarmedCombat != nil {
			t.Fatalf("zero damage taught Unarmed Combat: %+v", player.Stats.Skills.UnarmedCombat)
		}
	})

	t.Run("armed hit does not teach its missing skill or Unarmed Combat", func(t *testing.T) {
		state, player, _ := combatState()
		player.Equipment.MainHand = "training_sword"
		registry := defaultCombatRegistry(t)
		outcomes := processPlayerAutoAttacksWithRolls(
			state, registry, &sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
		)
		if len(outcomes) != 1 || outcomes[0].AttackResult.Damage <= 0 {
			t.Fatalf("expected damaging armed attack: %+v", outcomes)
		}
		if player.Stats.Skills.SwordFighting != nil || player.Stats.Skills.UnarmedCombat != nil {
			t.Fatalf("armed attack taught a skill: %+v", player.Stats.Skills)
		}
	})
}

func TestPlayerQuestFailureDoesNotRollbackResolvedCombatOrSkillXP(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, monster := combatState()
	player.Equipment.MainHand = "training_axe"
	player.Stats.Skills.AxeFighting = character.NewProgressPointer(
		1, character.ExperienceToNextSkillLevel(1),
	)
	player.Quests = []character.QuestProgress{{
		QuestID: "missing", Status: character.QuestStatusActive, AcceptedAtUnix: 1,
	}}
	originalJournal := append([]character.QuestProgress(nil), player.Quests...)
	originalHP := monster.CurrentHP

	outcomes := processPlayerAutoAttacksWithRolls(
		state, registry, &sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
	)
	if len(outcomes) != 1 || outcomes[0].QuestProgressionError == nil {
		t.Fatalf("expected reported journal failure: %+v", outcomes)
	}
	if monster.CurrentHP >= originalHP || player.Stats.Skills.AxeFighting.CurrentExperience != 5 {
		t.Fatalf("journal failure rolled back combat or XP: hp=%d skill=%+v", monster.CurrentHP, player.Stats.Skills.AxeFighting)
	}
	if !reflect.DeepEqual(player.Quests, originalJournal) {
		t.Fatalf("failed quest application changed journal: before=%+v after=%+v", originalJournal, player.Quests)
	}
}

func TestMonsterAttackEmitsExclusiveDefenseFactAndIdentifiedLevelChange(t *testing.T) {
	tests := []struct {
		name       string
		questID    string
		skillID    content.SkillID
		setSkill   func(*character.Skills, *character.Progress)
		rolls      []float64
		assertKind func(*testing.T, MonsterAttackOutcome)
	}{
		{
			name: "dodge", questID: content.QuestIDRookGuardDodgingInitiation,
			skillID: content.SkillIDDodging,
			setSkill: func(skills *character.Skills, progress *character.Progress) {
				skills.Dodging = progress
			},
			rolls: []float64{0},
			assertKind: func(t *testing.T, outcome MonsterAttackOutcome) {
				if outcome.AttackResult.Outcome != protocol.CombatResultDodged {
					t.Fatalf("unexpected dodge result: %+v", outcome.AttackResult)
				}
			},
		},
		{
			name: "block", questID: content.QuestIDRookGuardBlockingInitiation,
			skillID: content.SkillIDBlocking,
			setSkill: func(skills *character.Skills, progress *character.Progress) {
				skills.Blocking = progress
			},
			rolls: []float64{0.99, 0},
			assertKind: func(t *testing.T, outcome MonsterAttackOutcome) {
				if outcome.AttackResult.Outcome != protocol.CombatResultBlocked {
					t.Fatalf("unexpected block result: %+v", outcome.AttackResult)
				}
			},
		},
		{
			name: "connected", questID: content.QuestIDRookGuardShieldInitiation,
			skillID: content.SkillIDShield,
			setSkill: func(skills *character.Skills, progress *character.Progress) {
				skills.Shield = progress
			},
			rolls: []float64{0.99, 0.99, 0.99},
			assertKind: func(t *testing.T, outcome MonsterAttackOutcome) {
				if outcome.AttackResult.Outcome != protocol.CombatResultHit ||
					outcome.AttackResult.Damage <= 0 {
					t.Fatalf("unexpected connected result: %+v", outcome.AttackResult)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := defaultCombatRegistry(t)
			state, player, _ := combatState()
			player.SelectedTargetID = ""
			progress := &character.Progress{
				Level: 1, CurrentExperience: 49,
				ExperienceToNext: character.ExperienceToNextSkillLevel(1),
			}
			test.setSkill(&player.Stats.Skills, progress)
			player.Quests = []character.QuestProgress{
				combatQuestProgress(t, registry, test.questID),
			}

			outcomes := processMonsterAttacksWithRolls(
				state, registry, &sequenceRolls{values: test.rolls},
			)
			if len(outcomes) != 1 {
				t.Fatalf("expected one monster attack, got %+v", outcomes)
			}
			outcome := outcomes[0]
			test.assertKind(t, outcome)
			if !outcome.PrivateRefresh {
				t.Fatal("monster attack progression did not invalidate the private character summary")
			}
			if outcome.SkillLevelChange == nil ||
				outcome.SkillLevelChange.SkillID != test.skillID ||
				outcome.SkillLevelChange.Level != 2 {
				t.Fatalf("unexpected level change: %+v", outcome.SkillLevelChange)
			}
			if outcome.QuestProgressionError != nil ||
				len(outcome.QuestApplications) != 1 ||
				len(outcome.QuestApplications[0].ChangedRequirementIDs) != 1 {
				t.Fatalf("unexpected quest application: %+v err=%v", outcome.QuestApplications, outcome.QuestProgressionError)
			}
			if player.Quests[0].Requirements[0].CurrentCount != 1 {
				t.Fatalf("runtime quest did not advance: %+v", player.Quests)
			}
		})
	}
}

func TestConnectedZeroDamageAttackStillAdvancesShieldLesson(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, _ := combatState()
	player.SelectedTargetID = ""
	player.Stats.BaseDefense = 100
	player.Stats.Skills.Shield = character.NewProgressPointer(
		1, character.ExperienceToNextSkillLevel(1),
	)
	player.Quests = []character.QuestProgress{
		combatQuestProgress(t, registry, content.QuestIDRookGuardShieldInitiation),
	}

	outcomes := processMonsterAttacksWithRolls(
		state, registry, &sequenceRolls{values: []float64{0.99, 0.99, 0}},
	)
	if len(outcomes) != 1 || outcomes[0].AttackResult.Damage != 0 ||
		outcomes[0].AttackResult.Outcome != protocol.CombatResultNoDamage {
		t.Fatalf("expected connected zero-damage attack: %+v", outcomes)
	}
	if len(outcomes[0].QuestApplications) != 1 ||
		player.Quests[0].Requirements[0].CurrentCount != 1 {
		t.Fatalf("connected attack did not advance Shield lesson: %+v", outcomes)
	}
	if !outcomes[0].PrivateRefresh {
		t.Fatal("zero-damage quest progress did not invalidate the private character summary")
	}
}

func TestMonsterQuestFailureDoesNotRollbackResolvedAttackOrSkillXP(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, _ := combatState()
	player.SelectedTargetID = ""
	player.Stats.Skills.Shield = character.NewProgressPointer(
		1, character.ExperienceToNextSkillLevel(1),
	)
	player.Quests = []character.QuestProgress{{
		QuestID: "missing", Status: character.QuestStatusActive, AcceptedAtUnix: 1,
	}}
	originalJournal := append([]character.QuestProgress(nil), player.Quests...)
	originalHP := player.CurrentHP

	outcomes := processMonsterAttacksWithRolls(
		state, registry, &sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
	)
	if len(outcomes) != 1 || outcomes[0].QuestProgressionError == nil {
		t.Fatalf("expected reported journal failure: %+v", outcomes)
	}
	if player.CurrentHP >= originalHP || player.Stats.Skills.Shield.CurrentExperience != 5 {
		t.Fatalf("journal failure rolled back attack or XP: hp=%d skill=%+v", player.CurrentHP, player.Stats.Skills.Shield)
	}
	if !reflect.DeepEqual(player.Quests, originalJournal) {
		t.Fatalf("failed quest application changed journal: before=%+v after=%+v", originalJournal, player.Quests)
	}
}

func TestEveryWeaponLessonCanReachCompletionThroughCombatFacts(t *testing.T) {
	tests := []struct {
		questID string
		itemID  string
		skillID content.SkillID
	}{
		{content.QuestIDRookGuardAxeFightingInitiation, "training_axe", content.SkillIDAxeFighting},
		{content.QuestIDRookGuardSwordFightingInitiation, "training_sword", content.SkillIDSwordFighting},
		{content.QuestIDRookGuardClubFightingInitiation, "training_club", content.SkillIDClubFighting},
		{content.QuestIDRookGuardDistanceFightingInitiation, "training_spear", content.SkillIDDistanceFighting},
	}
	for _, test := range tests {
		t.Run(test.questID, func(t *testing.T) {
			registry := defaultCombatRegistry(t)
			state, player, monster := combatState()
			player.Equipment.MainHand = test.itemID
			player.Quests = []character.QuestProgress{
				combatQuestProgress(t, registry, test.questID),
			}

			for action := 0; action < 20; action++ {
				if action <= 5 {
					monster = world.CreateMonster("monster", testMonster(t, "slime"), world.Position{X: 1, Y: 1})
					state.Monsters[monster.MonsterID] = monster
				}
				if action < 5 {
					monster.CurrentHP = 1
				} else if action == 5 {
					monster.Stats.MaxHP = 1000
					monster.CurrentHP = 1000
				}
				player.SelectedTargetID = monster.MonsterID
				player.LastAttackUnix = 0
				outcomes := processPlayerAutoAttacksWithRolls(
					state, registry, &sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
				)
				if len(outcomes) != 1 || outcomes[0].AttackResult.Damage <= 0 {
					t.Fatalf("action %d did not resolve as a damaging hit: %+v", action, outcomes)
				}
			}
			if player.Quests[0].Requirements[0].CurrentCount != 20 ||
				player.Quests[0].Requirements[1].CurrentCount != 5 {
				t.Fatalf("combat objectives did not complete: %+v", player.Quests[0])
			}
			definition, _ := registry.Quests().Get(test.questID)
			if _, err := state.ApplyPlayerQuestActionFacts(
				player.PlayerID, registry,
				[]questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: definition.QuestGiverID}},
			); err != nil {
				t.Fatal(err)
			}
			completed, err := state.CompletePlayerQuest(
				player.PlayerID, registry, definition.QuestID, time.UnixMilli(1_800_000_000_000),
			)
			if err != nil || !completed.NewlyCompleted || !completed.NewlyLearned ||
				completed.LearnedSkill == nil || completed.LearnedSkill.Level != 1 ||
				!character.HasLearnedSkill(&completed.Player.Stats.Skills, test.skillID) {
				t.Fatalf("lesson did not complete and teach %q: result=%+v err=%v", test.skillID, completed, err)
			}
		})
	}
}

func TestEveryDefensiveLessonCanReachCompletionThroughCombatFacts(t *testing.T) {
	tests := []struct {
		questID string
		skillID content.SkillID
		count   int
		rolls   []float64
	}{
		{content.QuestIDRookGuardShieldInitiation, content.SkillIDShield, 30, []float64{0.99, 0.99, 0.99}},
		{content.QuestIDRookGuardBlockingInitiation, content.SkillIDBlocking, 5, []float64{0.99, 0}},
		{content.QuestIDRookGuardDodgingInitiation, content.SkillIDDodging, 5, []float64{0}},
	}
	for _, test := range tests {
		t.Run(test.questID, func(t *testing.T) {
			registry := defaultCombatRegistry(t)
			state, player, monster := combatState()
			player.SelectedTargetID = ""
			player.CurrentHP = 10_000
			player.Quests = []character.QuestProgress{
				combatQuestProgress(t, registry, test.questID),
			}

			for action := 0; action < test.count; action++ {
				monster.LastAttackUnix = 0
				outcomes := processMonsterAttacksWithRolls(
					state, registry, &sequenceRolls{values: test.rolls},
				)
				if len(outcomes) != 1 || len(outcomes[0].QuestApplications) != 1 {
					t.Fatalf("action %d did not progress lesson: %+v", action, outcomes)
				}
			}
			if player.Quests[0].Requirements[0].CurrentCount != test.count {
				t.Fatalf("defensive objective did not complete: %+v", player.Quests[0])
			}
			definition, _ := registry.Quests().Get(test.questID)
			if _, err := state.ApplyPlayerQuestActionFacts(
				player.PlayerID, registry,
				[]questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: definition.QuestGiverID}},
			); err != nil {
				t.Fatal(err)
			}
			completed, err := state.CompletePlayerQuest(
				player.PlayerID, registry, definition.QuestID, time.UnixMilli(1_800_000_000_000),
			)
			if err != nil || !completed.NewlyCompleted || !completed.NewlyLearned ||
				!character.HasLearnedSkill(&completed.Player.Stats.Skills, test.skillID) {
				t.Fatalf("lesson did not complete and teach %q: result=%+v err=%v", test.skillID, completed, err)
			}
		})
	}
}

func combatState() (*world.State, *world.RuntimePlayer, *world.RuntimeMonster) {
	state := world.NewState()
	stats := character.NewBasePlayerStats()
	stats.BaseAttackPower = 20
	player := &world.RuntimePlayer{
		PlayerID: "player", Name: "Player", ZoneID: "zone_1",
		Position: world.Position{X: 1, Y: 1}, CurrentHP: 100, CurrentMana: 100,
		CharacterLevel: character.NewProgress(1, character.ExperienceToNextCharacterLevel(1)),
		Stats:          stats, SelectedTargetID: "monster",
	}
	state.AddOrUpdatePlayer(player)
	monster := world.CreateMonster("monster", requiredTestMonster("slime"), world.Position{X: 1, Y: 1})
	state.Monsters[monster.MonsterID] = monster
	return state, player, monster
}

func defaultCombatRegistry(t *testing.T) *content.Registry {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func combatQuestProgress(
	t *testing.T,
	registry *content.Registry,
	questID string,
) character.QuestProgress {
	t.Helper()
	definition, ok := registry.Quests().Get(questID)
	if !ok {
		t.Fatalf("missing quest %q", questID)
	}
	progress := character.QuestProgress{
		QuestID: questID, Status: character.QuestStatusActive, AcceptedAtUnix: 1,
		Requirements: make([]character.QuestRequirementProgress, len(definition.Requirements)),
	}
	for index, requirement := range definition.Requirements {
		progress.Requirements[index] = character.QuestRequirementProgress{
			RequirementID: requirement.RequirementID,
			RequiredCount: requirement.RequiredCount,
			SequenceIndex: index,
		}
	}
	return progress
}
