package persistence

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nahuin/server/internal/content"
)

func TestLoadQuestProgressMapsRowsAndFailsClosed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer player-token" {
			t.Errorf("wrong auth header: %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/v1/character_quests":
			_ = json.NewEncoder(w).Encode([]characterQuestRow{{QuestID: "quest-1", Status: "active", AcceptedAt: "2026-07-21T05:00:00Z", RequirementCount: 1}})
		case "/rest/v1/character_quest_requirements":
			_ = json.NewEncoder(w).Encode([]characterQuestRequirementRow{{QuestID: "quest-1", RequirementID: "one", CurrentCount: 2, RequiredCount: 3, SequenceIndex: 0}})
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
	if len(progress) != 1 || progress[0].QuestID != "quest-1" || progress[0].Requirements[0].CurrentCount != 2 || progress[0].AcceptedAtUnix == 0 {
		t.Fatalf("unexpected progress: %+v", progress)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/v1/character_quest_requirements" {
			http.Error(w, "failed", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer failing.Close()
	if _, err := NewSupabaseCharacterStore(failing.URL, "anon").loadQuestProgress(context.Background(), "character-1", "player-token"); err == nil {
		t.Fatal("related-table failure must fail closed")
	}
}

func TestAcceptCharacterQuestUsesServiceRoleAndMapsCanonicalResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/rpc/accept_character_quest" || r.Header.Get("apikey") != "service-secret" || r.Header.Get("Authorization") != "Bearer service-secret" {
			t.Fatalf("unexpected trusted request: %s %#v", r.URL.Path, r.Header)
		}
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload["p_character_id"] != "character-1" || payload["p_quest_id"] != "rookguard_first_steps_beyond_stone" {
			t.Fatalf("wrong payload: %v", payload)
		}
		if requirements, ok := payload["p_requirements"].([]any); !ok || len(requirements) != 2 {
			t.Fatalf("missing requirement snapshot: %v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"quest_id":"rookguard_first_steps_beyond_stone","status":"active","accepted_at":"2026-07-21T05:00:00Z","completed_at":null,"requirement_count":2,"requirements":[{"requirement_id":"speak_with_crys","current_count":0,"required_count":1,"sequence_index":0},{"requirement_id":"return_to_gateway_crystal","current_count":0,"required_count":1,"sequence_index":1}]}`))
	}))
	defer server.Close()
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Quests().Get(content.QuestIDRookGuardFirstStepsBeyondStone)
	progress, err := NewSupabaseQuestStore(server.URL, "service-secret").AcceptCharacterQuest(context.Background(), "character-1", definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(progress.Requirements) != 2 || progress.AcceptedAtUnix == 0 {
		t.Fatalf("unexpected canonical result: %+v", progress)
	}
}

func TestAcceptCharacterQuestRejectsHTTPAndMalformedCanonicalResults(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
	}{
		{"http failure", 500, "failed"},
		{"malformed result", 200, `{"quest_id":"wrong","status":"active","accepted_at":"bad","requirement_count":1,"requirements":[]}`},
		{"malformed completion timestamp", 200, `{"quest_id":"rookguard_first_steps_beyond_stone","status":"active","accepted_at":"2026-07-21T05:00:00Z","completed_at":"bad","requirement_count":1,"requirements":[{"requirement_id":"requirement","current_count":0,"required_count":1,"sequence_index":0}]}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			definition := content.QuestDefinition{QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Requirements: []content.QuestRequirementDefinition{{RequirementID: "requirement", RequiredCount: 1}}}
			if _, err := NewSupabaseQuestStore(server.URL, "secret").AcceptCharacterQuest(context.Background(), "character-1", definition); err == nil {
				t.Fatal("invalid persistence response fabricated progress")
			}
		})
	}
}

func TestSupabaseQuestStoreRequiresServiceRoleKey(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("VITE_SUPABASE_URL", "")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "")
	if _, ok := NewSupabaseQuestStoreFromEnv(); ok {
		t.Fatal("writer configured without service role key")
	}
}
