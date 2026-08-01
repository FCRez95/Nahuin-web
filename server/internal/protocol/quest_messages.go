package protocol

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

type QuestRequirementSummary struct {
	RequirementID string                       `json:"requirementId"`
	Type          content.QuestRequirementType `json:"type"`
	TargetID      string                       `json:"targetId"`
	RequiredCount int                          `json:"requiredCount"`
	CurrentCount  int                          `json:"currentCount"`
	Text          string                       `json:"text"`
}
type QuestRewardItemSummary struct {
	ItemID   string `json:"itemId"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}
type QuestRewardSummary struct {
	Experience int                      `json:"experience"`
	Items      []QuestRewardItemSummary `json:"items"`
}
type QuestSummary struct {
	QuestID         string                    `json:"questId"`
	Title           string                    `json:"title"`
	Description     string                    `json:"description"`
	QuestGiverID    string                    `json:"questGiverId"`
	Status          character.QuestStatus     `json:"status"`
	Requirements    []QuestRequirementSummary `json:"requirements"`
	Rewards         QuestRewardSummary        `json:"rewards"`
	AcceptedAtUnix  int64                     `json:"acceptedAtUnix"`
	CompletedAtUnix int64                     `json:"completedAtUnix,omitempty"`
}
type QuestJournalSummary struct {
	ActiveQuests []QuestSummary `json:"activeQuests"`
	QuestHistory []QuestSummary `json:"questHistory"`
}

func BuildQuestSummary(registry *content.Registry, progress character.QuestProgress) (QuestSummary, bool) {
	if registry == nil || registry.Quests() == nil || registry.Items() == nil {
		return QuestSummary{}, false
	}
	definition, ok := registry.Quests().Get(progress.QuestID)
	if !ok {
		return QuestSummary{}, false
	}
	counts := map[string]int{}
	for _, requirement := range progress.Requirements {
		counts[requirement.RequirementID] = requirement.CurrentCount
	}
	requirements := make([]QuestRequirementSummary, 0, len(definition.Requirements))
	for _, requirement := range definition.Requirements {
		requirements = append(requirements, QuestRequirementSummary{requirement.RequirementID, requirement.Type, requirement.TargetID, requirement.RequiredCount, counts[requirement.RequirementID], requirement.Text})
	}
	rewardItems := make([]QuestRewardItemSummary, 0, len(definition.RewardItems))
	for _, reward := range definition.RewardItems {
		item, ok := registry.Items().Get(reward.ItemID)
		if !ok {
			return QuestSummary{}, false
		}
		rewardItems = append(rewardItems, QuestRewardItemSummary{
			ItemID: item.ItemID, Name: item.Name, Quantity: reward.Quantity,
		})
	}
	return QuestSummary{
		definition.QuestID,
		definition.Title,
		definition.Description,
		definition.QuestGiverID,
		progress.Status,
		requirements,
		QuestRewardSummary{Experience: definition.RewardExperience, Items: rewardItems},
		progress.AcceptedAtUnix,
		progress.CompletedAtUnix,
	}, true
}
func BuildQuestJournalSummary(registry *content.Registry, progress []character.QuestProgress) QuestJournalSummary {
	journal := QuestJournalSummary{ActiveQuests: []QuestSummary{}, QuestHistory: []QuestSummary{}}
	for _, item := range progress {
		summary, ok := BuildQuestSummary(registry, item)
		if !ok {
			continue
		}
		if item.Status == character.QuestStatusCompleted {
			journal.QuestHistory = append(journal.QuestHistory, summary)
		} else {
			journal.ActiveQuests = append(journal.ActiveQuests, summary)
		}
	}
	return journal
}

type AcceptQuestPayload struct {
	RequestID   string `json:"requestId"`
	QuestID     string `json:"questId"`
	PlacementID string `json:"placementId"`
}
type QuestAcceptedPayload struct {
	RequestID     string                 `json:"requestId"`
	Quest         QuestSummary           `json:"quest"`
	GrantedItems  []InventoryItemSummary `json:"grantedItems"`
	NewlyAccepted bool                   `json:"newlyAccepted"`
}
type QuestAcceptedMessage struct {
	Type    string               `json:"type"`
	Payload QuestAcceptedPayload `json:"payload"`
}
type QuestAcceptFailedPayload struct {
	RequestID string `json:"requestId"`
	QuestID   string `json:"questId"`
	Reason    string `json:"reason"`
}
type QuestAcceptFailedMessage struct {
	Type    string                   `json:"type"`
	Payload QuestAcceptFailedPayload `json:"payload"`
}

type CompleteQuestPayload struct {
	RequestID   string `json:"requestId"`
	QuestID     string `json:"questId"`
	PlacementID string `json:"placementId"`
}

type QuestCompletedPayload struct {
	RequestID        string                   `json:"requestId"`
	Quest            QuestSummary             `json:"quest"`
	RewardExperience int                      `json:"rewardExperience"`
	GrantedItems     []QuestRewardItemSummary `json:"grantedItems"`
	NewlyCompleted   bool                     `json:"newlyCompleted"`
	LearnedSkill     *LearnedSkillSummary     `json:"learnedSkill,omitempty"`
}

type LearnedSkillSummary struct {
	SkillID      content.SkillID    `json:"skillId"`
	Progress     character.Progress `json:"progress"`
	NewlyLearned bool               `json:"newlyLearned"`
}

type QuestCompletedMessage struct {
	Type    string                `json:"type"`
	Payload QuestCompletedPayload `json:"payload"`
}

type QuestCompleteFailedPayload struct {
	RequestID string `json:"requestId"`
	QuestID   string `json:"questId"`
	Reason    string `json:"reason"`
}

type QuestCompleteFailedMessage struct {
	Type    string                     `json:"type"`
	Payload QuestCompleteFailedPayload `json:"payload"`
}

func BuildQuestAcceptedMessage(
	requestID string,
	quest QuestSummary,
	grantedItems []InventoryItemSummary,
	newlyAccepted bool,
) QuestAcceptedMessage {
	return QuestAcceptedMessage{
		Type: "quest_accepted",
		Payload: QuestAcceptedPayload{
			RequestID: requestID, Quest: quest,
			GrantedItems:  append([]InventoryItemSummary{}, grantedItems...),
			NewlyAccepted: newlyAccepted,
		},
	}
}
func BuildQuestAcceptFailedMessage(requestID, questID, reason string) QuestAcceptFailedMessage {
	return QuestAcceptFailedMessage{"quest_accept_failed", QuestAcceptFailedPayload{requestID, questID, reason}}
}

func BuildQuestCompletedMessage(
	requestID string,
	quest QuestSummary,
	rewardExperience int,
	grantedItems []QuestRewardItemSummary,
	newlyCompleted bool,
	learnedSkill *LearnedSkillSummary,
) QuestCompletedMessage {
	return QuestCompletedMessage{
		Type: "quest_completed",
		Payload: QuestCompletedPayload{
			RequestID: requestID, Quest: quest, RewardExperience: rewardExperience,
			GrantedItems:   append([]QuestRewardItemSummary{}, grantedItems...),
			NewlyCompleted: newlyCompleted, LearnedSkill: learnedSkill,
		},
	}
}

func BuildQuestCompleteFailedMessage(requestID, questID, reason string) QuestCompleteFailedMessage {
	return QuestCompleteFailedMessage{"quest_complete_failed", QuestCompleteFailedPayload{requestID, questID, reason}}
}
