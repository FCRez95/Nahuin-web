package questflow

import (
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestPlanNPCInteractionEnforcesQuestOneOrder(t *testing.T) {
	service, definition := testService(t)
	progress := testProgress(definition, 0, 0, character.QuestStatusActive)
	mutation, err := service.PlanNPCInteraction([]character.QuestProgress{progress}, content.NPCIDRookGuardGatewayCrystal)
	if err != nil || mutation != nil {
		t.Fatalf("Crystal must not advance before Crys: mutation=%+v err=%v", mutation, err)
	}
	mutation, err = service.PlanNPCInteraction([]character.QuestProgress{progress}, content.NPCIDRookGuardCrys)
	if err != nil || mutation == nil || mutation.RequirementID != content.QuestRequirementIDSpeakWithCrys || mutation.NextCount != 1 || mutation.NextStatus != character.QuestStatusActive {
		t.Fatalf("unexpected Crys plan: %+v err=%v", mutation, err)
	}
	progress.Requirements[0].CurrentCount = 1
	mutation, err = service.PlanNPCInteraction([]character.QuestProgress{progress}, content.NPCIDRookGuardGatewayCrystal)
	if err != nil || mutation == nil || mutation.RequirementID != content.QuestRequirementIDReturnToGatewayCrystal || mutation.NextStatus != character.QuestStatusReadyToTurnIn {
		t.Fatalf("unexpected return plan: %+v err=%v", mutation, err)
	}
	if _, err := service.PlanNPCInteraction([]character.QuestProgress{progress, progress}, content.NPCIDRookGuardGatewayCrystal); err == nil {
		t.Fatal("multiple matching active quests must fail")
	}
}

func TestProgressSnapshotAndExactTransitions(t *testing.T) {
	_, definition := testService(t)
	outOfOrder := testProgress(definition, 0, 1, character.QuestStatusActive)
	if err := ValidateProgressSnapshot(definition, outOfOrder); err == nil {
		t.Fatal("later progress while an earlier objective is incomplete must fail")
	}
	before := testProgress(definition, 0, 0, character.QuestStatusActive)
	after := testProgress(definition, 1, 0, character.QuestStatusActive)
	if err := ValidateAdvancementTransition(definition, before, after, content.QuestRequirementIDSpeakWithCrys); err != nil {
		t.Fatal(err)
	}
	replayBefore := after
	replayAfter := after
	if err := ValidateAdvancementTransition(definition, replayBefore, replayAfter, content.QuestRequirementIDSpeakWithCrys); err != nil {
		t.Fatalf("complete-earlier replay failed: %v", err)
	}
	changedOther := after
	changedOther.Requirements = append([]character.QuestRequirementProgress(nil), after.Requirements...)
	changedOther.Requirements[1].CurrentCount = 1
	changedOther.Status = character.QuestStatusReadyToTurnIn
	if err := ValidateAdvancementTransition(definition, before, changedOther, content.QuestRequirementIDSpeakWithCrys); err == nil {
		t.Fatal("advancement changing another row must fail")
	}
	ready := testProgress(definition, 1, 1, character.QuestStatusReadyToTurnIn)
	completed := ready
	completed.Status = character.QuestStatusCompleted
	completed.CompletedAtUnix = 456
	if err := ValidateCompletionTransition(definition, ready, completed); err != nil {
		t.Fatal(err)
	}
	changedTimestamp := completed
	changedTimestamp.CompletedAtUnix++
	if err := ValidateCompletionTransition(definition, completed, changedTimestamp); err == nil {
		t.Fatal("completed replay changing timestamp must fail")
	}
}

func testService(t *testing.T) (Service, content.QuestDefinition) {
	t.Helper()
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Quests().Get(content.QuestIDRookGuardFirstStepsBeyondStone)
	return Service{Registry: registry}, definition
}

func testProgress(definition content.QuestDefinition, first, second int, status character.QuestStatus) character.QuestProgress {
	return character.QuestProgress{
		QuestID: definition.QuestID, Status: status, AcceptedAtUnix: 123,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: definition.Requirements[0].RequirementID, CurrentCount: first, RequiredCount: definition.Requirements[0].RequiredCount, SequenceIndex: 0},
			{RequirementID: definition.Requirements[1].RequirementID, CurrentCount: second, RequiredCount: definition.Requirements[1].RequiredCount, SequenceIndex: 1},
		},
	}
}
