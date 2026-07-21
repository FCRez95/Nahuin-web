package content

const (
	QuestIDRookGuardFirstStepsBeyondStone       = "rookguard_first_steps_beyond_stone"
	QuestGiverIDRookGuardStageTwoGatewayCrystal = "rookguard_stage2_gateway_crystal"
	QuestTargetIDRookGuardCrys                  = "rookguard_crys"
	QuestRequirementIDSpeakWithCrys             = "speak_with_crys"
	QuestRequirementIDReturnToGatewayCrystal    = "return_to_gateway_crystal"
)

type QuestRequirementType string

const (
	QuestRequirementTypeTalkToNPC          QuestRequirementType = "talk_to_npc"
	QuestRequirementTypeReturnToQuestGiver QuestRequirementType = "return_to_quest_giver"
)

type QuestRequirementDefinition struct {
	RequirementID string
	Type          QuestRequirementType
	TargetID      string
	RequiredCount int
	Text          string
}
type QuestRewardDefinition struct{ Experience int }
type QuestDefinition struct {
	QuestID      string
	Title        string
	Description  string
	QuestGiverID string
	Requirements []QuestRequirementDefinition
	Rewards      QuestRewardDefinition
}

var questDefinitions = map[string]QuestDefinition{
	QuestIDRookGuardFirstStepsBeyondStone: {
		QuestID: QuestIDRookGuardFirstStepsBeyondStone, Title: "First Steps Beyond Stone",
		Description:  "Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal.",
		QuestGiverID: QuestGiverIDRookGuardStageTwoGatewayCrystal,
		Requirements: []QuestRequirementDefinition{
			{QuestRequirementIDSpeakWithCrys, QuestRequirementTypeTalkToNPC, QuestTargetIDRookGuardCrys, 1, "Speak with Crys and learn more about this zone."},
			{QuestRequirementIDReturnToGatewayCrystal, QuestRequirementTypeReturnToQuestGiver, QuestGiverIDRookGuardStageTwoGatewayCrystal, 1, "Return to the RookGuard Gateway Crystal."},
		}, Rewards: QuestRewardDefinition{Experience: 25},
	},
}

func GetQuestDefinition(questID string) (QuestDefinition, bool) {
	definition, ok := questDefinitions[questID]
	if !ok {
		return QuestDefinition{}, false
	}
	definition.Requirements = append([]QuestRequirementDefinition(nil), definition.Requirements...)
	return definition, true
}
