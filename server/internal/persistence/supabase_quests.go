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
	"strings"
	"time"

	"nahuin/server/internal/character"
)

type characterQuestRow struct {
	QuestID     string                `json:"quest_id"`
	Status      character.QuestStatus `json:"status"`
	AcceptedAt  string                `json:"accepted_at"`
	CompletedAt *string               `json:"completed_at"`
}
type characterQuestRequirementRow struct {
	QuestID       string `json:"quest_id"`
	RequirementID string `json:"requirement_id"`
	CurrentCount  int    `json:"current_count"`
}

func (store *SupabaseCharacterStore) loadQuestProgress(ctx context.Context, characterID, accessToken string) ([]character.QuestProgress, error) {
	var quests []characterQuestRow
	if err := store.get(ctx, "character_quests", url.Values{"character_id": {"eq." + characterID}, "select": {"quest_id,status,accepted_at,completed_at"}}, accessToken, &quests); err != nil {
		return nil, err
	}
	var requirements []characterQuestRequirementRow
	if err := store.get(ctx, "character_quest_requirements", url.Values{"character_id": {"eq." + characterID}, "select": {"quest_id,requirement_id,current_count"}}, accessToken, &requirements); err != nil {
		return nil, err
	}
	byQuest := map[string][]character.QuestRequirementProgress{}
	for _, row := range requirements {
		if row.CurrentCount < 0 || strings.TrimSpace(row.RequirementID) == "" {
			return nil, errors.New("invalid quest requirement")
		}
		byQuest[row.QuestID] = append(byQuest[row.QuestID], character.QuestRequirementProgress{RequirementID: row.RequirementID, CurrentCount: row.CurrentCount})
	}
	result := make([]character.QuestProgress, 0, len(quests))
	for _, row := range quests {
		if !row.Status.Valid() || parseTimestampMillis(row.AcceptedAt) == 0 {
			return nil, errors.New("invalid quest progress")
		}
		completed := int64(0)
		if row.CompletedAt != nil {
			completed = parseTimestampMillis(*row.CompletedAt)
		}
		result = append(result, character.QuestProgress{QuestID: row.QuestID, Status: row.Status, Requirements: byQuest[row.QuestID], AcceptedAtUnix: parseTimestampMillis(row.AcceptedAt), CompletedAtUnix: completed})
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

type acceptQuestRPCResult struct {
	QuestID      string                `json:"quest_id"`
	Status       character.QuestStatus `json:"status"`
	AcceptedAt   string                `json:"accepted_at"`
	CompletedAt  *string               `json:"completed_at"`
	Requirements []struct {
		RequirementID string `json:"requirement_id"`
		CurrentCount  int    `json:"current_count"`
	} `json:"requirements"`
}

func (store *SupabaseQuestStore) AcceptCharacterQuest(ctx context.Context, characterID, questID string) (character.QuestProgress, error) {
	characterID = strings.TrimSpace(characterID)
	questID = strings.TrimSpace(questID)
	if characterID == "" || questID == "" {
		return character.QuestProgress{}, errors.New("missing quest acceptance input")
	}
	body, _ := json.Marshal(map[string]string{"p_character_id": characterID, "p_quest_id": questID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, store.baseURL+"/rest/v1/rpc/accept_character_quest", bytes.NewReader(body))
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
		return character.QuestProgress{}, fmt.Errorf("quest rpc status %d", res.StatusCode)
	}
	var rpc acceptQuestRPCResult
	if err = json.NewDecoder(res.Body).Decode(&rpc); err != nil {
		return character.QuestProgress{}, err
	}
	accepted := parseTimestampMillis(rpc.AcceptedAt)
	if rpc.QuestID != questID || !rpc.Status.Valid() || accepted == 0 {
		return character.QuestProgress{}, errors.New("invalid quest rpc result")
	}
	progress := character.QuestProgress{QuestID: rpc.QuestID, Status: rpc.Status, AcceptedAtUnix: accepted}
	if rpc.CompletedAt != nil {
		progress.CompletedAtUnix = parseTimestampMillis(*rpc.CompletedAt)
	}
	for _, item := range rpc.Requirements {
		progress.Requirements = append(progress.Requirements, character.QuestRequirementProgress{RequirementID: item.RequirementID, CurrentCount: item.CurrentCount})
	}
	return progress, nil
}
