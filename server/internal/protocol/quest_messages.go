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
type QuestRewardSummary struct {
	Experience int `json:"experience"`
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
	if registry == nil || registry.Quests() == nil {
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
	return QuestSummary{definition.QuestID, definition.Title, definition.Description, definition.QuestGiverID, progress.Status, requirements, QuestRewardSummary{definition.Rewards.Experience}, progress.AcceptedAtUnix, progress.CompletedAtUnix}, true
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
	RequestID string `json:"requestId"`
	QuestID   string `json:"questId"`
	NPCID     string `json:"npcId"`
}
type QuestAcceptedPayload struct {
	RequestID string       `json:"requestId"`
	Quest     QuestSummary `json:"quest"`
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

type QuestProgressedPayload struct {
	RequestID     string       `json:"requestId"`
	RequirementID string       `json:"requirementId"`
	Quest         QuestSummary `json:"quest"`
}

type QuestProgressedMessage struct {
	Type    string                 `json:"type"`
	Payload QuestProgressedPayload `json:"payload"`
}

type CompleteQuestPayload struct {
	RequestID string `json:"requestId"`
	QuestID   string `json:"questId"`
	NPCID     string `json:"npcId"`
}

type QuestCompletedPayload struct {
	RequestID        string                    `json:"requestId"`
	Quest            QuestSummary              `json:"quest"`
	RewardExperience int                       `json:"rewardExperience"`
	Progression      PlayerProgressionSnapshot `json:"progression"`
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

func BuildQuestAcceptedMessage(requestID string, quest QuestSummary) QuestAcceptedMessage {
	return QuestAcceptedMessage{"quest_accepted", QuestAcceptedPayload{requestID, quest}}
}
func BuildQuestAcceptFailedMessage(requestID, questID, reason string) QuestAcceptFailedMessage {
	return QuestAcceptFailedMessage{"quest_accept_failed", QuestAcceptFailedPayload{requestID, questID, reason}}
}

func BuildQuestProgressedMessage(requestID, requirementID string, quest QuestSummary) QuestProgressedMessage {
	return QuestProgressedMessage{"quest_progressed", QuestProgressedPayload{requestID, requirementID, quest}}
}

func BuildQuestCompletedMessage(requestID string, quest QuestSummary, rewardExperience int, progression PlayerProgressionSnapshot) QuestCompletedMessage {
	return QuestCompletedMessage{"quest_completed", QuestCompletedPayload{requestID, quest, rewardExperience, progression}}
}

func BuildQuestCompleteFailedMessage(requestID, questID, reason string) QuestCompleteFailedMessage {
	return QuestCompleteFailedMessage{"quest_complete_failed", QuestCompleteFailedPayload{requestID, questID, reason}}
}
