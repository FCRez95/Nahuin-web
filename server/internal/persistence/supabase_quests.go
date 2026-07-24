package persistence

import (
	"context"
	"errors"
	"math"
	"net/url"
	"sort"
	"strings"

	"nahuin/server/internal/character"
)

type characterQuestRow struct {
	QuestID          string                `json:"quest_id"`
	Status           character.QuestStatus `json:"status"`
	AcceptedAt       string                `json:"accepted_at"`
	CompletedAt      *string               `json:"completed_at"`
	RequirementCount int                   `json:"requirement_count"`
}

type characterQuestRequirementRow struct {
	QuestID       string  `json:"quest_id"`
	RequirementID string  `json:"requirement_id"`
	CurrentCount  int     `json:"current_count"`
	RequiredCount int     `json:"required_count"`
	SequenceIndex int     `json:"sequence_index"`
	PartialCount  float64 `json:"partial_count"`
}

func (store *SupabaseCharacterStore) loadQuestProgress(ctx context.Context, characterID, accessToken string) ([]character.QuestProgress, error) {
	var quests []characterQuestRow
	if err := store.get(ctx, "character_quests", url.Values{"character_id": {"eq." + characterID}, "select": {"quest_id,status,accepted_at,completed_at,requirement_count"}}, accessToken, &quests); err != nil {
		return nil, err
	}
	var requirements []characterQuestRequirementRow
	if err := store.get(ctx, "character_quest_requirements", url.Values{"character_id": {"eq." + characterID}, "select": {"quest_id,requirement_id,current_count,required_count,sequence_index,partial_count"}}, accessToken, &requirements); err != nil {
		return nil, err
	}
	byQuest := map[string][]character.QuestRequirementProgress{}
	for _, row := range requirements {
		if row.CurrentCount < 0 ||
			row.RequiredCount <= 0 ||
			row.CurrentCount > row.RequiredCount ||
			row.SequenceIndex < 0 ||
			strings.TrimSpace(row.QuestID) == "" ||
			row.QuestID != strings.TrimSpace(row.QuestID) ||
			strings.TrimSpace(row.RequirementID) == "" ||
			row.RequirementID != strings.TrimSpace(row.RequirementID) ||
			math.IsNaN(row.PartialCount) ||
			math.IsInf(row.PartialCount, 0) ||
			row.PartialCount < 0 ||
			row.PartialCount >= 1 ||
			(row.CurrentCount == row.RequiredCount && row.PartialCount != 0) {
			return nil, errors.New("invalid quest requirement")
		}
		byQuest[row.QuestID] = append(byQuest[row.QuestID], character.QuestRequirementProgress{
			RequirementID: row.RequirementID,
			CurrentCount:  row.CurrentCount,
			RequiredCount: row.RequiredCount,
			SequenceIndex: row.SequenceIndex,
			PartialCount:  row.PartialCount,
		})
	}
	result := make([]character.QuestProgress, 0, len(quests))
	seenQuests := make(map[string]struct{}, len(quests))
	for _, row := range quests {
		accepted := parseTimestampMillis(row.AcceptedAt)
		if strings.TrimSpace(row.QuestID) == "" ||
			row.QuestID != strings.TrimSpace(row.QuestID) ||
			!row.Status.Valid() ||
			accepted == 0 ||
			row.RequirementCount <= 0 {
			return nil, errors.New("invalid quest progress")
		}
		if _, duplicate := seenQuests[row.QuestID]; duplicate {
			return nil, errors.New("duplicate quest progress")
		}
		seenQuests[row.QuestID] = struct{}{}
		completed := int64(0)
		if row.CompletedAt != nil {
			completed = parseTimestampMillis(*row.CompletedAt)
			if completed == 0 || completed < accepted {
				return nil, errors.New("invalid quest completion timestamp")
			}
		}
		if (row.Status == character.QuestStatusCompleted) != (completed > 0) {
			return nil, errors.New("invalid quest completion state")
		}
		questRequirements := byQuest[row.QuestID]
		sort.Slice(questRequirements, func(i, j int) bool { return questRequirements[i].SequenceIndex < questRequirements[j].SequenceIndex })
		if len(questRequirements) != row.RequirementCount {
			return nil, errors.New("invalid quest requirement count")
		}
		seenIDs := make(map[string]struct{}, len(questRequirements))
		allComplete := true
		for index, requirement := range questRequirements {
			if requirement.SequenceIndex != index {
				return nil, errors.New("invalid quest requirement sequence")
			}
			if _, duplicate := seenIDs[requirement.RequirementID]; duplicate {
				return nil, errors.New("duplicate quest requirement")
			}
			seenIDs[requirement.RequirementID] = struct{}{}
			if requirement.CurrentCount != requirement.RequiredCount {
				allComplete = false
			}
		}
		last := questRequirements[len(questRequirements)-1]
		if last.CurrentCount > 0 {
			for _, earlier := range questRequirements[:len(questRequirements)-1] {
				if earlier.CurrentCount != earlier.RequiredCount {
					return nil, errors.New("invalid early quest return")
				}
			}
		}
		if (row.Status == character.QuestStatusActive && allComplete) ||
			(row.Status != character.QuestStatusActive && !allComplete) {
			return nil, errors.New("invalid quest status counts")
		}
		delete(byQuest, row.QuestID)
		result = append(result, character.QuestProgress{
			QuestID:         row.QuestID,
			Status:          row.Status,
			Requirements:    questRequirements,
			AcceptedAtUnix:  accepted,
			CompletedAtUnix: completed,
		})
	}
	if len(byQuest) != 0 {
		return nil, errors.New("orphan quest requirements")
	}
	sort.Slice(result, func(i, j int) bool { return result[i].QuestID < result[j].QuestID })
	return result, nil
}
