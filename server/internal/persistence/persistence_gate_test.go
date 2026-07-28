package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

func TestCanonicalPersistenceDigestIncludesDurableTimestampsOnly(t *testing.T) {
	player := canonicalDigestTestPlayer()
	payload, err := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &player)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := persistenceSnapshotDigest(payload)
	if err != nil {
		t.Fatal(err)
	}

	reordered := canonicalDigestTestPlayer()
	reordered.Magic.OwnedElements[0], reordered.Magic.OwnedElements[1] =
		reordered.Magic.OwnedElements[1], reordered.Magic.OwnedElements[0]
	reorderedPayload, _ := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &reordered)
	reorderedDigest, _ := persistenceSnapshotDigest(reorderedPayload)
	if reorderedDigest != baseline {
		t.Fatalf("collection order changed digest: %s != %s", reorderedDigest, baseline)
	}

	transient := canonicalDigestTestPlayer()
	transient.LastAttackUnix = 123
	transient.NextSpellCastUnix = 456
	transient.LastPositionUnix = 789
	transientPayload, _ := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &transient)
	transientDigest, _ := persistenceSnapshotDigest(transientPayload)
	if transientDigest != baseline {
		t.Fatal("transient runtime timestamps changed persistence digest")
	}

	elementTime := canonicalDigestTestPlayer()
	elementTime.Magic.OwnedElements[0].AcquiredAtUnix++
	elementPayload, _ := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &elementTime)
	elementDigest, _ := persistenceSnapshotDigest(elementPayload)
	if elementDigest == baseline {
		t.Fatal("element acquisition time did not affect persistence digest")
	}

	questTime := canonicalDigestTestPlayer()
	questTime.Quests[0].AcceptedAtUnix++
	questPayload, _ := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &questTime)
	questDigest, _ := persistenceSnapshotDigest(questPayload)
	if questDigest == baseline {
		t.Fatal("quest acceptance time did not affect persistence digest")
	}

	completed := canonicalDigestTestPlayer()
	completed.Quests[0].Status = character.QuestStatusCompleted
	completed.Quests[0].Requirements[0].CurrentCount = 1
	completed.Quests[0].CompletedAtUnix = completed.Quests[0].AcceptedAtUnix + 100
	completedPayload, _ := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &completed)
	completedDigest, _ := persistenceSnapshotDigest(completedPayload)
	completed.Quests[0].CompletedAtUnix++
	changedPayload, _ := buildSaveRuntimeCharacterStatePayload(persistenceTestItems(t), &completed)
	changedDigest, _ := persistenceSnapshotDigest(changedPayload)
	if changedDigest == completedDigest {
		t.Fatal("quest completion time did not affect persistence digest")
	}
}

func TestVersionedRPCResultContract(t *testing.T) {
	tests := []struct {
		name     string
		response string
		wantErr  bool
	}{
		{
			name:     "covered",
			response: `[{"persisted_revision":1,"applied":true,"covered":true,"conflict_reason":null}]`,
		},
		{
			name:     "known conflict",
			response: `[{"persisted_revision":2,"applied":false,"covered":false,"conflict_reason":"different_lineage_base_mismatch"}]`,
		},
		{
			name:     "covered below request",
			response: `[{"persisted_revision":0,"applied":false,"covered":true,"conflict_reason":""}]`,
			wantErr:  true,
		},
		{
			name:     "unknown conflict",
			response: `[{"persisted_revision":2,"applied":false,"covered":false,"conflict_reason":"mystery"}]`,
			wantErr:  true,
		},
		{
			name:     "multiple rows",
			response: `[{"persisted_revision":1,"applied":true,"covered":true,"conflict_reason":""},{"persisted_revision":1,"applied":false,"covered":true,"conflict_reason":""}]`,
			wantErr:  true,
		},
		{
			name:     "missing field",
			response: `[{"persisted_revision":1,"covered":true,"conflict_reason":null}]`,
			wantErr:  true,
		},
		{
			name:     "extra field",
			response: `[{"persisted_revision":1,"applied":true,"covered":true,"conflict_reason":null,"extra":1}]`,
			wantErr:  true,
		},
		{
			name:     "null required scalar",
			response: `[{"persisted_revision":1,"applied":null,"covered":true,"conflict_reason":null}]`,
			wantErr:  true,
		},
		{
			name:     "oversized",
			response: strings.Repeat("x", 8193),
			wantErr:  true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Prefer") != "" {
					t.Fatalf("versioned RPC sent Prefer header: %q", r.Header.Get("Prefer"))
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(test.response))
			}))
			defer server.Close()
			store := NewSupabaseRuntimeCharacterSaver(
				server.URL,
				"service-role",
				persistenceTestItems(t),
			)
			_, err := store.SaveRuntimeSnapshot(
				context.Background(),
				canonicalSaveRequest(),
			)
			if (err != nil) != test.wantErr {
				t.Fatalf("SaveRuntimeSnapshot error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestLoadRuntimePlayerRetriesRevisionFence(t *testing.T) {
	var fullReads atomic.Int32
	var revisionReads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/rest/v1/characters" {
			if r.URL.Query().Get("select") == "persistence_revision" {
				read := revisionReads.Add(1)
				revision := int64(2)
				if read > 1 {
					revision = 2
				}
				_ = json.NewEncoder(w).Encode([]map[string]any{
					{"persistence_revision": revision},
				})
				return
			}
			read := fullReads.Add(1)
			revision := int64(1)
			if read > 1 {
				revision = 2
			}
			_ = json.NewEncoder(w).Encode([]characterRow{{
				ID:                  "character-1",
				Name:                "Fence",
				ZoneID:              "zone_1",
				Level:               1,
				CurrentHP:           100,
				CurrentMana:         100,
				PersistenceRevision: revision,
			}})
			return
		}
		switch r.URL.Path {
		case "/rest/v1/character_skills":
			_ = json.NewEncoder(w).Encode([]characterSkillRow{})
		case "/rest/v1/character_equipment":
			_ = json.NewEncoder(w).Encode([]characterEquipmentRow{})
		case "/rest/v1/character_inventory":
			_ = json.NewEncoder(w).Encode([]characterInventoryRow{})
		case "/rest/v1/character_elemental_marks":
			_ = json.NewEncoder(w).Encode([]characterElementalMarkRow{})
		case "/rest/v1/character_magic_paths":
			_ = json.NewEncoder(w).Encode([]characterMagicPathRow{})
		case "/rest/v1/character_learned_magic_marks":
			_ = json.NewEncoder(w).Encode([]characterLearnedMagicMarkRow{})
		case "/rest/v1/character_quests":
			_ = json.NewEncoder(w).Encode([]characterQuestRow{})
		case "/rest/v1/character_quest_requirements":
			_ = json.NewEncoder(w).Encode([]characterQuestRequirementRow{})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	store := NewSupabaseCharacterStore(server.URL, "anon")
	waitCalls := 0
	store.loadRetryWait = func(context.Context, int) error {
		waitCalls++
		return nil
	}
	result, err := store.LoadRuntimePlayerWithRevision(
		context.Background(),
		"character-1",
		"token",
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.PersistenceRevision != 2 || fullReads.Load() != 2 {
		t.Fatalf("load result revision=%d fullReads=%d", result.PersistenceRevision, fullReads.Load())
	}
	if waitCalls != 1 {
		t.Fatalf("load fence retry waits = %d, want 1", waitCalls)
	}
}

func TestRuntimeEnvironmentRequiresAllOrNoSupabaseCredentials(t *testing.T) {
	for _, name := range []string{
		"SUPABASE_URL",
		"VITE_SUPABASE_URL",
		"SUPABASE_ANON_KEY",
		"VITE_SUPABASE_ANON_KEY",
		"SUPABASE_SERVICE_ROLE_KEY",
	} {
		t.Setenv(name, "")
	}
	environment, err := RuntimeEnvironmentFromEnv(persistenceTestItems(t))
	if err != nil || environment.Mode != RuntimeEnvironmentDevelopment {
		t.Fatalf("empty environment = (%+v, %v)", environment, err)
	}
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	if _, err := RuntimeEnvironmentFromEnv(persistenceTestItems(t)); err == nil {
		t.Fatal("partial Supabase environment was accepted")
	}
	t.Setenv("SUPABASE_ANON_KEY", "anon")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "service")
	environment, err = RuntimeEnvironmentFromEnv(persistenceTestItems(t))
	if err != nil || environment.Mode != RuntimeEnvironmentPersistent ||
		environment.Loader == nil || environment.Store == nil {
		t.Fatalf("complete environment = (%+v, %v)", environment, err)
	}
}

func TestRetryablePersistenceErrorClassification(t *testing.T) {
	temporaryNetworkError := &net.DNSError{IsTemporary: true}
	for _, err := range []error{
		context.DeadlineExceeded,
		temporaryNetworkError,
		&SupabaseHTTPError{StatusCode: 408, Status: "408"},
		&SupabaseHTTPError{StatusCode: 425, Status: "425"},
		&SupabaseHTTPError{StatusCode: 429, Status: "429"},
		&SupabaseHTTPError{StatusCode: 503, Status: "503"},
	} {
		if !retryablePersistenceError(err) {
			t.Fatalf("error was not retryable: %v", err)
		}
	}
	for _, err := range []error{
		errors.New("validation"),
		&SupabaseHTTPError{StatusCode: 400, Status: "400"},
		&SupabaseHTTPError{StatusCode: 403, Status: "403"},
	} {
		if retryablePersistenceError(err) {
			t.Fatalf("error was unexpectedly retryable: %v", err)
		}
	}
}

func canonicalDigestTestPlayer() world.RuntimePlayer {
	stats := character.NewBasePlayerStats()
	return world.RuntimePlayer{
		PlayerID:       "character-1",
		Name:           "Digest",
		ZoneID:         "zone_1",
		Position:       world.Position{X: 1, Y: 2},
		CharacterLevel: character.NewProgress(1, character.ExperienceToNextCharacterLevel(1)),
		CurrentHP:      100,
		CurrentMana:    100,
		Stats:          stats,
		Magic: magic.CharacterMagicState{
			OwnedElements: []magic.CharacterElementalMark{
				{ElementMarkID: magic.MarkFire, AcquiredAtUnix: 1_700_000_000_000},
				{ElementMarkID: magic.MarkWater, AcquiredAtUnix: 1_700_000_000_100},
			},
		},
		Quests: []character.QuestProgress{{
			QuestID:        "digest_quest",
			Status:         character.QuestStatusActive,
			AcceptedAtUnix: 1_700_000_000_000,
			Requirements: []character.QuestRequirementProgress{{
				RequirementID: "one",
				RequiredCount: 1,
			}},
		}},
	}
}

func canonicalSaveRequest() SaveRuntimeSnapshotRequest {
	return SaveRuntimeSnapshotRequest{
		Snapshot: world.PlayerPersistenceSnapshot{
			Player:            canonicalDigestTestPlayer(),
			Revision:          1,
			PersistedRevision: 0,
		},
		ExpectedPersistedRevision: 0,
		LineageID:                 "11111111-2222-4333-8444-555555555555",
	}
}
