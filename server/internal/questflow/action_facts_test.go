package questflow

import (
	"math"
	"reflect"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestApplyActionFactsSupportsEveryClosedBundle(t *testing.T) {
	registry := actionTestRegistry(t)

	t.Run("atomic weapon hit and kill", func(t *testing.T) {
		journal := []character.QuestProgress{
			actionTestProgress(t, registry, "axe_lesson"),
			actionTestProgress(t, registry, "other_axe_lesson"),
		}
		original := copyJournal(journal)
		updated, applications, err := ApplyActionFacts(registry, journal, []ActionFact{
			{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDAxeFighting},
			{Type: ActionFactMonsterKill, WeaponSkillID: content.SkillIDAxeFighting},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(journal, original) {
			t.Fatal("input journal was mutated")
		}
		if len(applications) != 2 {
			t.Fatalf("expected both different-giver quests to progress, got %+v", applications)
		}
		for index := range updated {
			if updated[index].Requirements[0].CurrentCount != 1 || updated[index].Requirements[1].CurrentCount != 1 {
				t.Fatalf("hit and kill were not applied atomically: %+v", updated[index])
			}
			if !reflect.DeepEqual(applications[index].ChangedRequirementIDs, []string{"hits", "kills"}) {
				t.Fatalf("unexpected changed IDs: %v", applications[index].ChangedRequirementIDs)
			}
		}

		updated[0].Requirements[0].CurrentCount = 19
		applications[0].Quest.Requirements[0].CurrentCount = 18
		applications[0].ChangedRequirementIDs[0] = "mutated"
		if journal[0].Requirements[0].CurrentCount != 0 ||
			applications[1].Quest.Requirements[0].CurrentCount != 1 ||
			applications[1].ChangedRequirementIDs[0] != "hits" {
			t.Fatal("returned journal or applications share nested backing data")
		}
	})

	t.Run("wrong weapon is a detached no-op", func(t *testing.T) {
		journal := []character.QuestProgress{actionTestProgress(t, registry, "axe_lesson")}
		updated, applications, err := ApplyActionFacts(registry, journal, []ActionFact{{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDSwordFighting}})
		if err != nil {
			t.Fatal(err)
		}
		if len(applications) != 0 || !reflect.DeepEqual(updated, journal) {
			t.Fatalf("wrong weapon changed progress: updated=%+v applications=%+v", updated, applications)
		}
		updated[0].Requirements[0].CurrentCount = 10
		if journal[0].Requirements[0].CurrentCount != 0 {
			t.Fatal("successful no-op aliased input journal")
		}
	})

	t.Run("fractional distance and gated return", func(t *testing.T) {
		progress := actionTestProgress(t, registry, "running_lesson")
		updated, applications, err := ApplyActionFacts(registry, []character.QuestProgress{progress}, []ActionFact{{Type: ActionFactDistanceTraveled, Distance: 0.4}})
		if err != nil || len(applications) != 1 {
			t.Fatalf("first distance: applications=%+v err=%v", applications, err)
		}
		if got := updated[0].Requirements[0]; got.CurrentCount != 0 || math.Abs(got.PartialCount-0.4) > 1e-9 {
			t.Fatalf("unexpected first fraction: %+v", got)
		}
		updated, _, err = ApplyActionFacts(registry, updated, []ActionFact{{Type: ActionFactDistanceTraveled, Distance: 0.7}})
		if err != nil {
			t.Fatal(err)
		}
		if got := updated[0].Requirements[0]; got.CurrentCount != 1 || math.Abs(got.PartialCount-0.1) > 1e-9 {
			t.Fatalf("unexpected carried fraction: %+v", got)
		}
		beforeReturn := copyJournal(updated)
		updated, applications, err = ApplyActionFacts(registry, updated, []ActionFact{{Type: ActionFactNPCInteraction, NPCID: "running_giver"}})
		if err != nil || len(applications) != 0 || !reflect.DeepEqual(updated, beforeReturn) {
			t.Fatalf("early return changed progress: updated=%+v applications=%+v err=%v", updated, applications, err)
		}
		updated[0].Requirements[0].CurrentCount = updated[0].Requirements[0].RequiredCount
		updated[0].Requirements[0].PartialCount = 0
		updated, applications, err = ApplyActionFacts(registry, updated, []ActionFact{{Type: ActionFactNPCInteraction, NPCID: "running_giver"}})
		if err != nil || len(applications) != 1 || updated[0].Status != character.QuestStatusReadyToTurnIn || updated[0].Requirements[1].CurrentCount != 1 {
			t.Fatalf("eligible return failed: updated=%+v applications=%+v err=%v", updated, applications, err)
		}
	})

	for name, testCase := range map[string]struct {
		questID string
		fact    ActionFactType
	}{
		"incoming hit": {"shield_lesson", ActionFactIncomingHit},
		"block":        {"blocking_lesson", ActionFactSuccessfulBlock},
		"dodge":        {"dodging_lesson", ActionFactSuccessfulDodge},
	} {
		t.Run(name, func(t *testing.T) {
			progress := actionTestProgress(t, registry, testCase.questID)
			updated, applications, err := ApplyActionFacts(registry, []character.QuestProgress{progress}, []ActionFact{{Type: testCase.fact}})
			if err != nil || len(applications) != 1 || updated[0].Requirements[0].CurrentCount != 1 {
				t.Fatalf("defense fact failed: updated=%+v applications=%+v err=%v", updated, applications, err)
			}
		})
	}
}

func TestApplyActionFactsAdvancesTalkThenReturnAndCompletedIsNoOp(t *testing.T) {
	registry := actionTestRegistry(t)
	progress := actionTestProgress(t, registry, "talk_lesson")

	updated, applications, err := ApplyActionFacts(registry, []character.QuestProgress{progress}, []ActionFact{{Type: ActionFactNPCInteraction, NPCID: "guide"}})
	if err != nil || len(applications) != 1 || updated[0].Requirements[0].CurrentCount != 1 || updated[0].Requirements[1].CurrentCount != 0 {
		t.Fatalf("guide interaction failed: updated=%+v applications=%+v err=%v", updated, applications, err)
	}
	updated, applications, err = ApplyActionFacts(registry, updated, []ActionFact{{Type: ActionFactNPCInteraction, NPCID: "talk_giver"}})
	if err != nil || len(applications) != 1 || updated[0].Status != character.QuestStatusReadyToTurnIn || updated[0].Requirements[1].CurrentCount != 1 {
		t.Fatalf("return interaction failed: updated=%+v applications=%+v err=%v", updated, applications, err)
	}
	updated[0].Status = character.QuestStatusCompleted
	updated[0].CompletedAtUnix = 456
	replayed, applications, err := ApplyActionFacts(registry, updated, []ActionFact{{Type: ActionFactNPCInteraction, NPCID: "talk_giver"}})
	if err != nil || len(applications) != 0 || !reflect.DeepEqual(replayed, updated) {
		t.Fatalf("completed replay changed progress: replayed=%+v applications=%+v err=%v", replayed, applications, err)
	}
}

func TestApplyActionFactsRejectsInvalidBundlesWithoutMutation(t *testing.T) {
	registry := actionTestRegistry(t)
	tests := map[string][]ActionFact{
		"empty": nil,
		"unknown type": {
			{Type: "unknown"},
		},
		"duplicate type": {
			{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDAxeFighting},
			{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDAxeFighting},
		},
		"cross family": {
			{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDAxeFighting},
			{Type: ActionFactIncomingHit},
		},
		"kill only": {
			{Type: ActionFactMonsterKill, WeaponSkillID: content.SkillIDAxeFighting},
		},
		"mismatched hit and kill": {
			{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDAxeFighting},
			{Type: ActionFactMonsterKill, WeaponSkillID: content.SkillIDSwordFighting},
		},
		"unknown skill": {
			{Type: ActionFactWeaponHit, WeaponSkillID: "unknown"},
		},
		"non-weapon skill": {
			{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDRunning},
		},
		"zero distance": {
			{Type: ActionFactDistanceTraveled},
		},
		"negative distance": {
			{Type: ActionFactDistanceTraveled, Distance: -1},
		},
		"NaN distance": {
			{Type: ActionFactDistanceTraveled, Distance: math.NaN()},
		},
		"infinite distance": {
			{Type: ActionFactDistanceTraveled, Distance: math.Inf(1)},
		},
		"movement qualifier": {
			{Type: ActionFactDistanceTraveled, Distance: 1, WeaponSkillID: content.SkillIDRunning},
		},
		"defense qualifier": {
			{Type: ActionFactSuccessfulBlock, NPCID: "guide"},
		},
		"blank NPC": {
			{Type: ActionFactNPCInteraction},
		},
		"untrimmed NPC": {
			{Type: ActionFactNPCInteraction, NPCID: " guide "},
		},
		"unknown NPC": {
			{Type: ActionFactNPCInteraction, NPCID: "missing"},
		},
		"NPC qualifier": {
			{Type: ActionFactNPCInteraction, NPCID: "guide", Distance: 1},
		},
	}

	for name, facts := range tests {
		t.Run(name, func(t *testing.T) {
			journal := []character.QuestProgress{actionTestProgress(t, registry, "axe_lesson")}
			before := copyJournal(journal)
			updated, applications, err := ApplyActionFacts(registry, journal, facts)
			if err == nil {
				t.Fatalf("expected invalid facts to fail: updated=%+v applications=%+v", updated, applications)
			}
			if !reflect.DeepEqual(journal, before) {
				t.Fatalf("input journal changed after %s error", name)
			}
		})
	}
}

func TestApplyActionFactsRejectsInvalidJournalWithoutMutation(t *testing.T) {
	registry := actionTestRegistry(t)
	tests := map[string]func([]character.QuestProgress) []character.QuestProgress{
		"unknown quest": func(journal []character.QuestProgress) []character.QuestProgress {
			journal[0].QuestID = "missing"
			return journal
		},
		"duplicate quest": func(journal []character.QuestProgress) []character.QuestProgress {
			return append(journal, copyQuestProgress(journal[0]))
		},
		"early return": func(journal []character.QuestProgress) []character.QuestProgress {
			journal[0].Requirements[2].CurrentCount = 1
			return journal
		},
		"invalid partial": func(journal []character.QuestProgress) []character.QuestProgress {
			journal[0].Requirements[0].PartialCount = 0.5
			return journal
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			journal := mutate([]character.QuestProgress{actionTestProgress(t, registry, "axe_lesson")})
			before := copyJournal(journal)
			if _, _, err := ApplyActionFacts(registry, journal, []ActionFact{{Type: ActionFactWeaponHit, WeaponSkillID: content.SkillIDAxeFighting}}); err == nil {
				t.Fatal("expected invalid journal to fail")
			}
			if !reflect.DeepEqual(journal, before) {
				t.Fatal("invalid journal was mutated")
			}
		})
	}
}

func actionTestRegistry(t *testing.T) *content.Registry {
	t.Helper()
	quests := []content.QuestDefinition{
		actionWeaponQuest("axe_lesson", "axe_giver"),
		actionWeaponQuest("other_axe_lesson", "other_axe_giver"),
		actionSimpleQuest("running_lesson", "running_giver", content.QuestRequirementTypeDistanceTraveled, content.SkillIDRunning),
		actionSimpleQuest("shield_lesson", "shield_giver", content.QuestRequirementTypeIncomingHits, content.SkillIDShield),
		actionSimpleQuest("blocking_lesson", "blocking_giver", content.QuestRequirementTypeSuccessfulBlocks, content.SkillIDBlocking),
		actionSimpleQuest("dodging_lesson", "dodging_giver", content.QuestRequirementTypeSuccessfulDodges, content.SkillIDDodging),
		{
			QuestID: "talk_lesson", Title: "Talk", Description: "Talk and return.", QuestGiverID: "talk_giver",
			Requirements: []content.QuestRequirementDefinition{
				{RequirementID: "talk", Type: content.QuestRequirementTypeTalkToNPC, TargetID: "guide", RequiredCount: 1, Text: "Talk."},
				{RequirementID: "return", Type: content.QuestRequirementTypeReturnToQuestGiver, TargetID: "talk_giver", RequiredCount: 1, Text: "Return."},
			},
		},
	}
	npcIDs := []string{"axe_giver", "other_axe_giver", "running_giver", "shield_giver", "blocking_giver", "dodging_giver", "talk_giver", "guide"}
	npcs := make([]content.NPCDefinition, 0, len(npcIDs))
	for _, npcID := range npcIDs {
		npcs = append(npcs, content.NPCDefinition{
			NPCID: npcID, Name: npcID, BodyRadius: 0.35, InteractionDistance: 1, VisualID: npcID,
			InteractionType: content.NPCInteractionTypeInformationDialogue, InteractionContentID: "test_information",
		})
	}
	information := content.InformationDialogueDefinition{
		ID: "test_information", Title: "Test", Introduction: "Test information.",
		Topics: []content.InformationDialogueTopicDefinition{{TopicID: "test", Label: "Test", Text: "Test."}},
	}
	registry, err := content.NewRegistry(content.RegistryDefinitions{
		Quests:               quests,
		NPCs:                 npcs,
		InformationDialogues: []content.InformationDialogueDefinition{information},
	})
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func actionWeaponQuest(questID, giverID string) content.QuestDefinition {
	return content.QuestDefinition{
		QuestID: questID, Title: questID, Description: "Hit and kill.", QuestGiverID: giverID,
		Requirements: []content.QuestRequirementDefinition{
			{RequirementID: "hits", Type: content.QuestRequirementTypeWeaponHits, RequiredSkillID: content.SkillIDAxeFighting, RequiredCount: 20, Text: "Hit."},
			{RequirementID: "kills", Type: content.QuestRequirementTypeMonsterKills, RequiredSkillID: content.SkillIDAxeFighting, RequiredCount: 5, Text: "Kill."},
			{RequirementID: "return", Type: content.QuestRequirementTypeReturnToQuestGiver, TargetID: giverID, RequiredCount: 1, Text: "Return."},
		},
		RewardLearnedSkill: content.SkillIDAxeFighting,
	}
}

func actionSimpleQuest(questID, giverID string, requirementType content.QuestRequirementType, learnedSkill content.SkillID) content.QuestDefinition {
	return content.QuestDefinition{
		QuestID: questID, Title: questID, Description: "Act and return.", QuestGiverID: giverID,
		Requirements: []content.QuestRequirementDefinition{
			{RequirementID: "action", Type: requirementType, RequiredCount: 5, Text: "Act."},
			{RequirementID: "return", Type: content.QuestRequirementTypeReturnToQuestGiver, TargetID: giverID, RequiredCount: 1, Text: "Return."},
		},
		RewardLearnedSkill: learnedSkill,
	}
}

func actionTestProgress(t *testing.T, registry *content.Registry, questID string) character.QuestProgress {
	t.Helper()
	definition, ok := registry.Quests().Get(questID)
	if !ok {
		t.Fatalf("missing quest %q", questID)
	}
	progress := character.QuestProgress{
		QuestID: questID, Status: character.QuestStatusActive, AcceptedAtUnix: 123,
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
