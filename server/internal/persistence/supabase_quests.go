package persistence

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

type characterQuestRow struct {
	QuestID          string                `json:"quest_id"`
	Status           character.QuestStatus `json:"status"`
	AcceptedAt       string                `json:"accepted_at"`
	CompletedAt      *string               `json:"completed_at"`
	RequirementCount int                   `json:"requirement_count"`
}
type characterQuestRequirementRow struct {
	QuestID       string `json:"quest_id"`
	RequirementID string `json:"requirement_id"`
	CurrentCount  int    `json:"current_count"`
	RequiredCount int    `json:"required_count"`
	SequenceIndex int    `json:"sequence_index"`
}

func (store *SupabaseCharacterStore) loadQuestProgress(ctx context.Context, characterID, accessToken string) ([]character.QuestProgress, error) {
	var quests []characterQuestRow
	if err := store.get(ctx, "character_quests", url.Values{"character_id": {"eq." + characterID}, "select": {"quest_id,status,accepted_at,completed_at,requirement_count"}}, accessToken, &quests); err != nil {
		return nil, err
	}
	var requirements []characterQuestRequirementRow
	if err := store.get(ctx, "character_quest_requirements", url.Values{"character_id": {"eq." + characterID}, "select": {"quest_id,requirement_id,current_count,required_count,sequence_index"}}, accessToken, &requirements); err != nil {
		return nil, err
	}
	byQuest := map[string][]character.QuestRequirementProgress{}
	for _, row := range requirements {
		if row.CurrentCount < 0 || row.RequiredCount <= 0 || row.CurrentCount > row.RequiredCount || row.SequenceIndex < 0 || strings.TrimSpace(row.RequirementID) == "" {
			return nil, errors.New("invalid quest requirement")
		}
		byQuest[row.QuestID] = append(byQuest[row.QuestID], character.QuestRequirementProgress{RequirementID: row.RequirementID, CurrentCount: row.CurrentCount, RequiredCount: row.RequiredCount, SequenceIndex: row.SequenceIndex})
	}
	result := make([]character.QuestProgress, 0, len(quests))
	for _, row := range quests {
		accepted := parseTimestampMillis(row.AcceptedAt)
		if !row.Status.Valid() || accepted == 0 || row.RequirementCount <= 0 {
			return nil, errors.New("invalid quest progress")
		}
		completed := int64(0)
		if row.CompletedAt != nil {
			completed = parseTimestampMillis(*row.CompletedAt)
			if completed == 0 {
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
		for index, requirement := range questRequirements {
			if requirement.SequenceIndex != index {
				return nil, errors.New("invalid quest requirement sequence")
			}
			if _, duplicate := seenIDs[requirement.RequirementID]; duplicate {
				return nil, errors.New("duplicate quest requirement")
			}
			seenIDs[requirement.RequirementID] = struct{}{}
		}
		delete(byQuest, row.QuestID)
		result = append(result, character.QuestProgress{QuestID: row.QuestID, Status: row.Status, Requirements: questRequirements, AcceptedAtUnix: accepted, CompletedAtUnix: completed})
	}
	if len(byQuest) != 0 {
		return nil, errors.New("orphan quest requirements")
	}
	return result, nil
}

type SupabaseQuestStore struct {
	baseURL, serviceRoleKey string
	httpClient              *http.Client
}

func NewSupabaseQuestStore(baseURL, serviceRoleKey string) *SupabaseQuestStore {
	return &SupabaseQuestStore{strings.TrimRight(baseURL, "/"), serviceRoleKey, &http.Client{Timeout: 5 * time.Second}}
}
func NewSupabaseQuestStoreFromEnv() (*SupabaseQuestStore, bool) {
	baseURL := firstNonEmptyEnv("SUPABASE_URL", "VITE_SUPABASE_URL")
	key := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if baseURL == "" || key == "" {
		return nil, false
	}
	return NewSupabaseQuestStore(baseURL, key), true
}

type questRPCResult struct {
	QuestID          string                `json:"quest_id"`
	Status           character.QuestStatus `json:"status"`
	AcceptedAt       string                `json:"accepted_at"`
	CompletedAt      *string               `json:"completed_at"`
	RequirementCount int                   `json:"requirement_count"`
	Requirements     []struct {
		RequirementID string `json:"requirement_id"`
		CurrentCount  int    `json:"current_count"`
		RequiredCount int    `json:"required_count"`
		SequenceIndex int    `json:"sequence_index"`
	} `json:"requirements"`
}

func (store *SupabaseQuestStore) AcceptCharacterQuest(ctx context.Context, characterID string, definition content.QuestDefinition) (character.QuestProgress, error) {
	characterID = strings.TrimSpace(characterID)
	questID := strings.TrimSpace(definition.QuestID)
	if characterID == "" || questID == "" {
		return character.QuestProgress{}, errors.New("missing quest acceptance input")
	}
	requirements := make([]map[string]any, 0, len(definition.Requirements))
	for index, requirement := range definition.Requirements {
		requirements = append(requirements, map[string]any{
			"requirement_id": requirement.RequirementID,
			"required_count": requirement.RequiredCount,
			"sequence_index": index,
		})
	}
	return store.callQuestRPC(ctx, "accept_character_quest", map[string]any{
		"p_character_id": characterID,
		"p_quest_id":     questID,
		"p_requirements": requirements,
	}, questID)
}

func (store *SupabaseQuestStore) AdvanceCharacterQuestRequirement(ctx context.Context, characterID, questID, requirementID string) (character.QuestProgress, error) {
	characterID = strings.TrimSpace(characterID)
	questID = strings.TrimSpace(questID)
	requirementID = strings.TrimSpace(requirementID)
	if characterID == "" || questID == "" || requirementID == "" {
		return character.QuestProgress{}, errors.New("missing quest advancement input")
	}
	return store.callQuestRPC(ctx, "advance_character_quest_requirement", map[string]any{
		"p_character_id":   characterID,
		"p_quest_id":       questID,
		"p_requirement_id": requirementID,
	}, questID)
}

func (store *SupabaseQuestStore) CompleteCharacterQuest(ctx context.Context, characterID, questID string) (character.QuestProgress, error) {
	characterID = strings.TrimSpace(characterID)
	questID = strings.TrimSpace(questID)
	if characterID == "" || questID == "" {
		return character.QuestProgress{}, errors.New("missing quest completion input")
	}
	return store.callQuestRPC(ctx, "complete_character_quest", map[string]any{
		"p_character_id": characterID,
		"p_quest_id":     questID,
	}, questID)
}

func (store *SupabaseQuestStore) callQuestRPC(ctx context.Context, functionName string, payload any, questID string) (character.QuestProgress, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return character.QuestProgress{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, store.baseURL+"/rest/v1/rpc/"+functionName, bytes.NewReader(body))
	if err != nil {
		return character.QuestProgress{}, err
	}
	req.Header.Set("apikey", store.serviceRoleKey)
	req.Header.Set("Authorization", "Bearer "+store.serviceRoleKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := store.httpClient.Do(req)
	if err != nil {
		return character.QuestProgress{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return character.QuestProgress{}, fmt.Errorf("quest %s rpc status %d", functionName, res.StatusCode)
	}
	var rpc questRPCResult
	if err = json.NewDecoder(res.Body).Decode(&rpc); err != nil {
		return character.QuestProgress{}, err
	}
	return decodeQuestRPCResult(rpc, questID)
}

func decodeQuestRPCResult(rpc questRPCResult, questID string) (character.QuestProgress, error) {
	accepted := parseTimestampMillis(rpc.AcceptedAt)
	if rpc.QuestID != questID || !rpc.Status.Valid() || accepted == 0 || rpc.RequirementCount <= 0 || rpc.RequirementCount != len(rpc.Requirements) {
		return character.QuestProgress{}, errors.New("invalid quest rpc result")
	}
	progress := character.QuestProgress{QuestID: rpc.QuestID, Status: rpc.Status, AcceptedAtUnix: accepted}
	if rpc.CompletedAt != nil {
		progress.CompletedAtUnix = parseTimestampMillis(*rpc.CompletedAt)
		if progress.CompletedAtUnix == 0 {
			return character.QuestProgress{}, errors.New("invalid quest completion timestamp")
		}
	}
	if (progress.Status == character.QuestStatusCompleted) != (progress.CompletedAtUnix > 0) {
		return character.QuestProgress{}, errors.New("invalid quest completion timestamp")
	}
	sort.Slice(rpc.Requirements, func(i, j int) bool { return rpc.Requirements[i].SequenceIndex < rpc.Requirements[j].SequenceIndex })
	seenIDs := make(map[string]struct{}, len(rpc.Requirements))
	for _, item := range rpc.Requirements {
		if strings.TrimSpace(item.RequirementID) == "" || item.CurrentCount < 0 || item.RequiredCount <= 0 || item.CurrentCount > item.RequiredCount || item.SequenceIndex != len(progress.Requirements) {
			return character.QuestProgress{}, errors.New("invalid quest requirement rpc result")
		}
		if _, duplicate := seenIDs[item.RequirementID]; duplicate {
			return character.QuestProgress{}, errors.New("duplicate quest requirement rpc result")
		}
		seenIDs[item.RequirementID] = struct{}{}
		progress.Requirements = append(progress.Requirements, character.QuestRequirementProgress{RequirementID: item.RequirementID, CurrentCount: item.CurrentCount, RequiredCount: item.RequiredCount, SequenceIndex: item.SequenceIndex})
	}
	return progress, nil
}
