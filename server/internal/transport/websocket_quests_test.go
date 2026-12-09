package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type questTestLoader struct {
	players map[string]*world.RuntimePlayer
}

type allowTestGameSessions struct{}

func (allowTestGameSessions) AuthorizeGameSession(
	_ context.Context,
	characterID string,
	token string,
) (persistence.GameSessionAuthorization, error) {
	if strings.TrimSpace(token) == "" {
		return persistence.GameSessionAuthorization{}, errors.New("unauthorized")
	}
	return persistence.GameSessionAuthorization{
		AccountID: characterID,
		SessionID: characterID + "-session",
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil
}

func (loader questTestLoader) LoadRuntimePlayer(_ context.Context, id, token string) (*world.RuntimePlayer, error) {
	player := loader.players[id]
	if player == nil || token == "" {
		return nil, errors.New("not found")
	}
	copy := copyTransportTestPlayer(player)
	if copy.CharacterLevel.Level == 0 {
		copy.CharacterLevel = character.Progress{Level: 1, ExperienceToNext: 100}
	}
	return &copy, nil
}

type recordingCharacterSaver struct {
	mu        sync.Mutex
	snapshots []world.RuntimePlayer
	err       error
}

func (saver *recordingCharacterSaver) SaveRuntimePlayer(_ context.Context, player *world.RuntimePlayer) error {
	saver.mu.Lock()
	defer saver.mu.Unlock()
	if saver.err != nil {
		return saver.err
	}
	saver.snapshots = append(saver.snapshots, copyTransportTestPlayer(player))
	return nil
}

func (saver *recordingCharacterSaver) ValidateRuntimeSnapshot(world.PlayerPersistenceSnapshot) error {
	return nil
}

func (saver *recordingCharacterSaver) SaveRuntimeSnapshot(
	ctx context.Context,
	request persistence.SaveRuntimeSnapshotRequest,
) (persistence.SaveRuntimePlayerResult, error) {
	if err := saver.SaveRuntimePlayer(ctx, &request.Snapshot.Player); err != nil {
		return persistence.SaveRuntimePlayerResult{}, err
	}
	return persistence.SaveRuntimePlayerResult{
		PersistedRevision: request.Snapshot.Revision,
		Applied:           true,
		Covered:           true,
	}, nil
}

func configureTestPersistence(
	t *testing.T,
	server *Server,
	store persistence.RuntimeSnapshotStore,
) *persistence.Coordinator {
	t.Helper()
	config := persistence.DefaultRuntimePersistenceConfig()
	config.AutosaveInterval = time.Hour
	config.SaveTimeout = time.Second
	config.SaveAndLeaveTimeout = 2 * time.Second
	config.MaxAttempts = 1
	coordinator, err := persistence.NewRuntimePersistenceCoordinator(
		config,
		store,
		server.State,
		server,
	)
	if err != nil {
		t.Fatal(err)
	}
	server.PersistenceCoordinator = coordinator
	server.PersistenceSaveAndLeaveTimeout = config.SaveAndLeaveTimeout
	server.GameSessionAuthorizer = allowTestGameSessions{}
	return coordinator
}

func markTestPlayerDirty(server *Server, playerID string) {
	server.State.Lock()
	defer server.State.Unlock()
	player := server.State.Players[playerID]
	if player == nil {
		return
	}
	player.Coins++
	server.State.AdvancePlayerPersistenceRevisionLocked(player)
}

func TestAcceptQuestMutatesBoundPlayerInMemoryAndIsIdempotent(t *testing.T) {
	saver := &recordingCharacterSaver{}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player-a": validTransportPlayer("player-a", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition),
	}}
	configureTestPersistence(t, server, saver)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player-a")
	defer conn.CloseNow()

	sendQuestRequest(t, conn, map[string]any{
		"requestId":        "request-1",
		"questId":          content.QuestIDRookGuardFirstStepsBeyondStone,
		"placementId":      testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal),
		"characterId":      "spoofed-player",
		"currentCount":     99,
		"rewardExperience": 999,
	})
	readCharacterRefresh(t, conn)
	var accepted protocol.QuestAcceptedMessage
	readJSON(t, conn, &accepted)
	if accepted.Type != "quest_accepted" || accepted.Payload.RequestID != "request-1" {
		t.Fatalf("unexpected acknowledgement: %+v", accepted)
	}
	if !accepted.Payload.NewlyAccepted || accepted.Payload.GrantedItems == nil || len(accepted.Payload.GrantedItems) != 0 {
		t.Fatalf("new no-grant acceptance must contain an empty array: %+v", accepted.Payload)
	}
	player, ok := server.State.PlayerCopy("player-a")
	if !ok || len(player.Quests) != 1 || player.Quests[0].Requirements[0].CurrentCount != 0 {
		t.Fatalf("bound runtime player was not accepted canonically: %+v", player)
	}

	sendQuestRequest(t, conn, map[string]any{
		"requestId":   "request-2",
		"questId":     content.QuestIDRookGuardFirstStepsBeyondStone,
		"placementId": testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal),
	})
	readJSON(t, conn, &accepted)
	if accepted.Payload.NewlyAccepted || accepted.Payload.GrantedItems == nil || len(accepted.Payload.GrantedItems) != 0 {
		t.Fatalf("acceptance replay must contain an empty array and no new effect: %+v", accepted.Payload)
	}
	player, _ = server.State.PlayerCopy("player-a")
	if len(player.Quests) != 1 {
		t.Fatalf("acceptance replay duplicated quest: %+v", player.Quests)
	}
	saver.mu.Lock()
	defer saver.mu.Unlock()
	if len(saver.snapshots) != 0 {
		t.Fatal("acceptance invoked the full saver")
	}
}

func TestAcceptQuestValidatesShapeGiverZoneAndRangeBeforeMutation(t *testing.T) {
	tests := []struct {
		name       string
		zone       string
		position   world.Position
		payload    map[string]any
		wantReason string
	}{
		{
			name: "invalid payload", zone: world.ZoneRookGuard2, position: world.RookGuardStageTwoStartPosition,
			payload:    map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone},
			wantReason: "invalid_payload",
		},
		{
			name: "unknown NPC", zone: world.ZoneRookGuard2, position: world.RookGuardStageTwoStartPosition,
			payload:    map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "placementId": "missing"},
			wantReason: "npc_not_found",
		},
		{
			name: "wrong giver", zone: world.ZoneRookGuard2, position: world.RookGuardStageTwoStartPosition,
			payload:    map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "placementId": testNPCPlacementID(content.NPCIDRookGuardCrys)},
			wantReason: "quest_giver_mismatch",
		},
		{
			name: "wrong zone", zone: world.ZoneRookGuard1, position: world.RookGuardGatewayCrystalPosition,
			payload:    map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "placementId": testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal)},
			wantReason: "wrong_zone",
		},
		{
			name: "out of range", zone: world.ZoneRookGuard2, position: world.Position{X: 6, Y: 12.01},
			payload:    map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "placementId": testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal)},
			wantReason: "out_of_range",
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			server := newTestServer(t)
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
				"player": validTransportPlayer("player", testCase.zone, testCase.position),
			}}
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()

			sendQuestRequest(t, conn, testCase.payload)
			var failed protocol.QuestAcceptFailedMessage
			readJSON(t, conn, &failed)
			if failed.Payload.Reason != testCase.wantReason {
				t.Fatalf("unexpected failure: %+v", failed)
			}
			player, _ := server.State.PlayerCopy("player")
			if len(player.Quests) != 0 {
				t.Fatalf("rejected acceptance mutated journal: %+v", player.Quests)
			}
		})
	}
}

func TestEnterWorldRejectsRegistryIncompatibleDurableSnapshot(t *testing.T) {
	invalid := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition)
	invalid.Quests = []character.QuestProgress{{QuestID: "missing"}}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": invalid}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "enter_world",
		Payload: mustRaw(t, map[string]any{
			"characterId":   "player",
			"accessToken":   "token",
			"worldRevision": testWorldRevision,
		}),
	}); err != nil {
		t.Fatal(err)
	}
	var failed protocol.EnterWorldFailedMessage
	readJSON(t, conn, &failed)
	if failed.Type != "enter_world_failed" || failed.Payload.Reason != "character progress is incompatible with server content" {
		t.Fatalf("invalid durable state entered world: %+v", failed)
	}
	if _, found := server.State.PlayerCopy("player"); found {
		t.Fatal("invalid player was installed")
	}
}

func TestQuestAcceptanceStateDoesNotLeakAcrossPlayers(t *testing.T) {
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player-a": validTransportPlayer("player-a", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition),
		"player-b": validTransportPlayer("player-b", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition),
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	a := dialAndEnter(t, httpServer.URL, "player-a")
	defer a.CloseNow()
	b := dialAndEnter(t, httpServer.URL, "player-b")
	defer b.CloseNow()
	var joined protocol.Message
	readJSON(t, a, &joined)
	if joined.Type != "player_joined" {
		t.Fatalf("unexpected zone notification: %+v", joined)
	}

	sendQuestRequest(t, a, map[string]any{"requestId": "one", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "placementId": testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal)})
	readCharacterRefresh(t, a)
	var accepted protocol.QuestAcceptedMessage
	readJSON(t, a, &accepted)
	if accepted.Type != "quest_accepted" {
		t.Fatalf("unexpected acceptance response: %+v", accepted)
	}
	playerA, _ := server.State.PlayerCopy("player-a")
	playerB, _ := server.State.PlayerCopy("player-b")
	if len(playerA.Quests) != 1 || len(playerB.Quests) != 0 {
		t.Fatalf("quest state leaked: a=%+v b=%+v", playerA.Quests, playerB.Quests)
	}
}

func TestEveryInstructorLessonCanBeAcceptedWithCanonicalGrantProjection(t *testing.T) {
	tests := []struct {
		questID string
		npcID   string
		itemID  string
	}{
		{content.QuestIDRookGuardAxeFightingInitiation, content.NPCIDRookGuardMeleeWeaponsInstructor, "training_axe"},
		{content.QuestIDRookGuardSwordFightingInitiation, content.NPCIDRookGuardMeleeWeaponsInstructor, "training_sword"},
		{content.QuestIDRookGuardClubFightingInitiation, content.NPCIDRookGuardMeleeWeaponsInstructor, "training_club"},
		{content.QuestIDRookGuardDistanceFightingInitiation, content.NPCIDRookGuardRangedWeaponsInstructor, "training_spear"},
		{content.QuestIDRookGuardRunningInitiation, content.NPCIDRookGuardSupportSkillsInstructor, ""},
		{content.QuestIDRookGuardShieldInitiation, content.NPCIDRookGuardSupportSkillsInstructor, ""},
		{content.QuestIDRookGuardBlockingInitiation, content.NPCIDRookGuardEffectiveCombatInstructor, "wooden_shield"},
		{content.QuestIDRookGuardDodgingInitiation, content.NPCIDRookGuardEffectiveCombatInstructor, ""},
	}
	for _, test := range tests {
		t.Run(test.questID, func(t *testing.T) {
			server := newTestServer(t)
			placementID := testNPCPlacementID(test.npcID)
			server.State.NPCs[placementID] = &world.RuntimeNPC{
				PlacementID: placementID,
				NPCID:       test.npcID, ZoneID: world.ZoneRookGuard2,
				Position: world.Position{X: 1, Y: 1}, BodyRadius: .35,
			}
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
				"player": validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 1, Y: 1}),
			}}
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()

			sendQuestRequest(t, conn, map[string]any{
				"requestId": "accept", "questId": test.questID, "placementId": placementID,
			})
			readCharacterRefresh(t, conn)
			var accepted protocol.QuestAcceptedMessage
			readJSON(t, conn, &accepted)
			if accepted.Type != "quest_accepted" || !accepted.Payload.NewlyAccepted ||
				accepted.Payload.GrantedItems == nil {
				t.Fatalf("unexpected acceptance result: %+v", accepted)
			}
			if test.itemID == "" {
				if len(accepted.Payload.GrantedItems) != 0 {
					t.Fatalf("unexpected grant: %+v", accepted.Payload.GrantedItems)
				}
			} else if len(accepted.Payload.GrantedItems) != 1 ||
				accepted.Payload.GrantedItems[0].Definition.ItemID != test.itemID {
				t.Fatalf("missing canonical grant %q: %+v", test.itemID, accepted.Payload.GrantedItems)
			}
		})
	}
}

func TestProductionInstructorAcceptanceIsReplaySafeAndScopedPerGiver(t *testing.T) {
	server := newTestServer(t)
	for _, npcID := range []string{
		content.NPCIDRookGuardMeleeWeaponsInstructor,
		content.NPCIDRookGuardSupportSkillsInstructor,
	} {
		placementID := testNPCPlacementID(npcID)
		server.State.NPCs[placementID] = &world.RuntimeNPC{
			PlacementID: placementID,
			NPCID:       npcID, ZoneID: world.ZoneRookGuard2,
			Position: world.Position{X: 1, Y: 1}, BodyRadius: .35,
		}
	}
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player": validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 1, Y: 1}),
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendQuestRequest(t, conn, map[string]any{
		"requestId": "axe", "questId": content.QuestIDRookGuardAxeFightingInitiation,
		"placementId": testNPCPlacementID(content.NPCIDRookGuardMeleeWeaponsInstructor),
	})
	readCharacterRefresh(t, conn)
	var accepted protocol.QuestAcceptedMessage
	readJSON(t, conn, &accepted)
	if !accepted.Payload.NewlyAccepted || len(accepted.Payload.GrantedItems) != 1 {
		t.Fatalf("initial acceptance failed: %+v", accepted)
	}

	sendQuestRequest(t, conn, map[string]any{
		"requestId": "axe-replay", "questId": content.QuestIDRookGuardAxeFightingInitiation,
		"placementId": testNPCPlacementID(content.NPCIDRookGuardMeleeWeaponsInstructor),
	})
	readJSON(t, conn, &accepted)
	if accepted.Payload.NewlyAccepted || len(accepted.Payload.GrantedItems) != 0 {
		t.Fatalf("acceptance replay duplicated effects: %+v", accepted)
	}

	sendQuestRequest(t, conn, map[string]any{
		"requestId": "sword", "questId": content.QuestIDRookGuardSwordFightingInitiation,
		"placementId": testNPCPlacementID(content.NPCIDRookGuardMeleeWeaponsInstructor),
	})
	var failed protocol.QuestAcceptFailedMessage
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "quest_unavailable" {
		t.Fatalf("same-giver busy rule was not enforced: %+v", failed)
	}

	sendQuestRequest(t, conn, map[string]any{
		"requestId": "running", "questId": content.QuestIDRookGuardRunningInitiation,
		"placementId": testNPCPlacementID(content.NPCIDRookGuardSupportSkillsInstructor),
	})
	readCharacterRefresh(t, conn)
	readJSON(t, conn, &accepted)
	if !accepted.Payload.NewlyAccepted || accepted.Payload.GrantedItems == nil ||
		len(accepted.Payload.GrantedItems) != 0 {
		t.Fatalf("different-giver concurrency failed: %+v", accepted)
	}
	player, _ := server.State.PlayerCopy("player")
	if len(player.Quests) != 2 || len(player.Inventory) != 1 {
		t.Fatalf("unexpected runtime effects: quests=%+v inventory=%+v", player.Quests, player.Inventory)
	}
}

func TestHiddenDualWieldingAcceptanceRechecksCoinAndAllowsEligibleDirectRequest(t *testing.T) {
	t.Run("coin removed after offer", func(t *testing.T) {
		server := newTestServer(t)
		placementID := testNPCPlacementID(content.NPCIDRookGuardDualWieldingInstructor)
		server.State.NPCs[placementID] = &world.RuntimeNPC{
			PlacementID: placementID,
			NPCID:       content.NPCIDRookGuardDualWieldingInstructor,
			ZoneID:      world.ZoneRookGuard2,
			Position:    world.Position{X: 1, Y: 1},
			BodyRadius:  .35,
		}
		player := validTransportPlayer(
			"player",
			world.ZoneRookGuard2,
			world.Position{X: 1, Y: 1},
		)
		player.Inventory = []character.InventoryItem{{
			InstanceID: "persisted-coin-row",
			ItemID:     content.ItemIDDualCoin,
			Quantity:   1,
		}}
		server.CharacterLoader = questTestLoader{
			players: map[string]*world.RuntimePlayer{"player": player},
		}
		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialAndEnter(t, httpServer.URL, "player")
		defer conn.CloseNow()

		sendNPCInteraction(
			t,
			conn,
			"offer",
			placementID,
		)
		var interaction protocol.NPCInteractionStartedMessage
		readJSON(t, conn, &interaction)
		if dialogue := interaction.Payload.Interaction.Dialogue; dialogue == nil ||
			dialogue.DialogueID != content.DialogueIDRookGuardDualWieldingOffer {
			t.Fatalf("eligible talk did not reveal hidden offer: %+v", interaction)
		}
		server.State.Lock()
		server.State.Players["player"].Inventory = nil
		server.State.Unlock()

		sendQuestRequest(t, conn, map[string]any{
			"requestId":   "accept-after-removal",
			"questId":     content.QuestIDRookGuardDualWieldingInitiation,
			"placementId": placementID,
		})
		var failed protocol.QuestAcceptFailedMessage
		readJSON(t, conn, &failed)
		if failed.Payload.Reason != "quest_unavailable" {
			t.Fatalf("removed coin did not reject acceptance: %+v", failed)
		}
		after, _ := server.State.PlayerCopy("player")
		if len(after.Quests) != 0 || len(after.Inventory) != 0 {
			t.Fatalf("rejected hidden acceptance mutated state: %+v", after)
		}
	})

	t.Run("direct eligible request and replay", func(t *testing.T) {
		server := newTestServer(t)
		placementID := testNPCPlacementID(content.NPCIDRookGuardDualWieldingInstructor)
		server.State.NPCs[placementID] = &world.RuntimeNPC{
			PlacementID: placementID,
			NPCID:       content.NPCIDRookGuardDualWieldingInstructor,
			ZoneID:      world.ZoneRookGuard2,
			Position:    world.Position{X: 1, Y: 1},
			BodyRadius:  .35,
		}
		player := validTransportPlayer(
			"player",
			world.ZoneRookGuard2,
			world.Position{X: 1, Y: 1},
		)
		player.Inventory = []character.InventoryItem{{
			InstanceID: "persisted-coin-row",
			ItemID:     content.ItemIDDualCoin,
			Quantity:   1,
		}}
		server.CharacterLoader = questTestLoader{
			players: map[string]*world.RuntimePlayer{"player": player},
		}
		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialAndEnter(t, httpServer.URL, "player")
		defer conn.CloseNow()

		sendQuestRequest(t, conn, map[string]any{
			"requestId":   "direct-accept",
			"questId":     content.QuestIDRookGuardDualWieldingInitiation,
			"placementId": placementID,
		})
		readCharacterRefresh(t, conn)
		var accepted protocol.QuestAcceptedMessage
		readJSON(t, conn, &accepted)
		if !accepted.Payload.NewlyAccepted || accepted.Payload.GrantedItems == nil ||
			len(accepted.Payload.GrantedItems) != 0 {
			t.Fatalf("direct eligible acceptance failed: %+v", accepted)
		}
		after, _ := server.State.PlayerCopy("player")
		if len(after.Inventory) != 0 || len(after.Quests) != 1 ||
			after.Quests[0].QuestID != content.QuestIDRookGuardDualWieldingInitiation {
			t.Fatalf("direct acceptance effects are wrong: %+v", after)
		}

		sendQuestRequest(t, conn, map[string]any{
			"requestId":   "direct-replay",
			"questId":     content.QuestIDRookGuardDualWieldingInitiation,
			"placementId": placementID,
		})
		readJSON(t, conn, &accepted)
		if accepted.Payload.NewlyAccepted || accepted.Payload.GrantedItems == nil ||
			len(accepted.Payload.GrantedItems) != 0 {
			t.Fatalf("hidden acceptance replay duplicated effects: %+v", accepted)
		}
		afterReplay, _ := server.State.PlayerCopy("player")
		if len(afterReplay.Inventory) != 0 || len(afterReplay.Quests) != 1 {
			t.Fatalf("hidden acceptance replay changed state: %+v", afterReplay)
		}
	})
}

func serverHandler(server *Server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", server.WebsocketHandler)
	return mux
}

func readCharacterRefresh(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	var refresh protocol.Message
	readJSON(t, conn, &refresh)
	if refresh.Type != "character_refresh_required" {
		t.Fatalf("character refresh = %+v", refresh)
	}
}

func dialAndEnter(t *testing.T, baseURL, id string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(baseURL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "enter_world",
		Payload: mustRaw(t, map[string]any{
			"characterId":   id,
			"accessToken":   "token",
			"worldRevision": testWorldRevision,
		}),
	}); err != nil {
		t.Fatal(err)
	}
	var snapshot protocol.WorldSnapshotMessage
	readJSON(t, conn, &snapshot)
	if snapshot.Type != "world_snapshot" {
		t.Fatalf("unexpected enter response: %+v", snapshot)
	}
	return conn
}

func dialLegacyAndEnter(t *testing.T, baseURL, id string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(baseURL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "enter_world", Payload: mustRaw(t, id)}); err != nil {
		t.Fatal(err)
	}
	var snapshot protocol.WorldSnapshotMessage
	readJSON(t, conn, &snapshot)
	return conn
}

func sendQuestRequest(t *testing.T, conn *websocket.Conn, payload any) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "accept_quest", Payload: mustRaw(t, payload)}); err != nil {
		t.Fatal(err)
	}
}

func mustRaw(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func readJSON(t *testing.T, conn *websocket.Conn, target any) {
	t.Helper()
	if err := wsjson.Read(context.Background(), conn, target); err != nil {
		t.Fatal(err)
	}
}

func validTransportPlayer(id, zone string, position world.Position) *world.RuntimePlayer {
	return &world.RuntimePlayer{
		PlayerID:       id,
		Name:           id,
		ZoneID:         zone,
		Position:       position,
		CurrentHP:      100,
		CurrentMana:    100,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	}
}

func copyTransportTestPlayer(player *world.RuntimePlayer) world.RuntimePlayer {
	copy := *player
	copy.Inventory = append([]character.InventoryItem(nil), player.Inventory...)
	copy.Quests = make([]character.QuestProgress, len(player.Quests))
	for index, quest := range player.Quests {
		copy.Quests[index] = quest
		copy.Quests[index].Requirements = append([]character.QuestRequirementProgress(nil), quest.Requirements...)
	}
	copy.Stats.Skills = copyTestSkills(player.Stats.Skills)
	return copy
}

func copyTestSkills(skills character.Skills) character.Skills {
	copyProgress := func(progress *character.Progress) *character.Progress {
		if progress == nil {
			return nil
		}
		copy := *progress
		return &copy
	}
	return character.Skills{
		Running: copyProgress(skills.Running), Dodging: copyProgress(skills.Dodging), Blocking: copyProgress(skills.Blocking),
		UnarmedCombat: copyProgress(skills.UnarmedCombat), AxeFighting: copyProgress(skills.AxeFighting),
		SwordFighting: copyProgress(skills.SwordFighting), ClubFighting: copyProgress(skills.ClubFighting),
		DistanceFighting: copyProgress(skills.DistanceFighting), Shield: copyProgress(skills.Shield), Magic: copyProgress(skills.Magic),
	}
}
