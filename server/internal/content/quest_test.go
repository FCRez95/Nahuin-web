package content

import "testing"

func TestRookGuardFirstStepsBeyondStoneDefinition(t *testing.T) {
	definition, ok := GetQuestDefinition(QuestIDRookGuardFirstStepsBeyondStone)
	if !ok {
		t.Fatal("quest definition missing")
	}
	if definition.Title != "First Steps Beyond Stone" || definition.QuestGiverID != QuestGiverIDRookGuardStageTwoGatewayCrystal || definition.Rewards.Experience != 25 {
		t.Fatalf("unexpected definition: %+v", definition)
	}
	if len(definition.Requirements) != 2 || definition.Requirements[0].RequirementID != QuestRequirementIDSpeakWithCrys || definition.Requirements[1].RequirementID != QuestRequirementIDReturnToGatewayCrystal {
		t.Fatalf("unexpected requirements: %+v", definition.Requirements)
	}
	definition.Requirements[0].Text = "mutated"
	again, _ := GetQuestDefinition(QuestIDRookGuardFirstStepsBeyondStone)
	if again.Requirements[0].Text == "mutated" {
		t.Fatal("registry requirements were not defensively copied")
	}
	if _, ok := GetQuestDefinition("missing"); ok {
		t.Fatal("unknown quest should be rejected")
	}
}
