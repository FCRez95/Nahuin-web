package persistence

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoadQuestProgressMapsCompleteOrderedRowsIncludingFractions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer player-token" {
			t.Errorf("wrong auth header: %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/v1/character_quests":
			_ = json.NewEncoder(w).Encode([]characterQuestRow{
				{QuestID: "quest-z", Status: "active", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 2},
				{QuestID: "quest-a", Status: "active", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 1},
			})
		case "/rest/v1/character_quest_requirements":
			_ = json.NewEncoder(w).Encode([]characterQuestRequirementRow{
				{QuestID: "quest-z", RequirementID: "return", CurrentCount: 0, RequiredCount: 1, SequenceIndex: 1},
				{QuestID: "quest-a", RequirementID: "one", CurrentCount: 2, RequiredCount: 3, SequenceIndex: 0},
				{QuestID: "quest-z", RequirementID: "distance", CurrentCount: 2, RequiredCount: 3, SequenceIndex: 0, PartialCount: 0.5},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	store := NewSupabaseCharacterStore(server.URL, "anon")
	progress, err := store.loadQuestProgress(context.Background(), "character-1", "player-token")
	if err != nil {
		t.Fatal(err)
	}
	if len(progress) != 2 || progress[0].QuestID != "quest-a" || progress[1].QuestID != "quest-z" {
		t.Fatalf("quest order is not deterministic: %+v", progress)
	}
	if got := progress[1].Requirements[0]; got.RequirementID != "distance" || got.CurrentCount != 2 || got.PartialCount != 0.5 {
		t.Fatalf("fractional requirement was not loaded: %+v", got)
	}
}

func TestLoadQuestProgressFailsClosedForMalformedOrPartialReads(t *testing.T) {
	tests := map[string]struct {
		quests       []characterQuestRow
		requirements []characterQuestRequirementRow
		failTable    string
	}{
		"related table failure": {
			failTable: "/rest/v1/character_quest_requirements",
		},
		"orphan requirement": {
			requirements: []characterQuestRequirementRow{{QuestID: "missing", RequirementID: "one", RequiredCount: 1}},
		},
		"NaN partial": {
			quests:       []characterQuestRow{{QuestID: "quest", Status: "active", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 1}},
			requirements: []characterQuestRequirementRow{{QuestID: "quest", RequirementID: "one", RequiredCount: 1, PartialCount: math.NaN()}},
		},
		"completed partial": {
			quests:       []characterQuestRow{{QuestID: "quest", Status: "ready_to_turn_in", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 1}},
			requirements: []characterQuestRequirementRow{{QuestID: "quest", RequirementID: "one", CurrentCount: 1, RequiredCount: 1, PartialCount: 0.5}},
		},
		"gapped sequence": {
			quests:       []characterQuestRow{{QuestID: "quest", Status: "active", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 1}},
			requirements: []characterQuestRequirementRow{{QuestID: "quest", RequirementID: "one", RequiredCount: 1, SequenceIndex: 1}},
		},
		"early final progress": {
			quests: []characterQuestRow{{QuestID: "quest", Status: "active", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 2}},
			requirements: []characterQuestRequirementRow{
				{QuestID: "quest", RequirementID: "one", RequiredCount: 1, SequenceIndex: 0},
				{QuestID: "quest", RequirementID: "return", CurrentCount: 1, RequiredCount: 1, SequenceIndex: 1},
			},
		},
	}
	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == testCase.failTable {
					http.Error(w, "failed", http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/rest/v1/character_quests":
					_ = json.NewEncoder(w).Encode(testCase.quests)
				case "/rest/v1/character_quest_requirements":
					_ = json.NewEncoder(w).Encode(testCase.requirements)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			if _, err := NewSupabaseCharacterStore(server.URL, "anon").loadQuestProgress(context.Background(), "character-1", "player-token"); err == nil {
				t.Fatal("expected malformed stored state to fail")
			}
		})
	}
}
