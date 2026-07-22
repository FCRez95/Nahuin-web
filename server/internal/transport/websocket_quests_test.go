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
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type questTestLoader struct {
	players map[string]*world.RuntimePlayer
}

func (loader questTestLoader) LoadRuntimePlayer(_ context.Context, id, token string) (*world.RuntimePlayer, error) {
	player := loader.players[id]
	if player == nil || token == "" {
		return nil, errors.New("not found")
	}
	copy := *player
	return &copy, nil
}

type questTestAccepter struct {
	mu          sync.Mutex
	calls       int
	characterID string
	err         error
	result      *character.QuestProgress
	started     chan struct{}
	release     chan struct{}
}

func (a *questTestAccepter) AcceptCharacterQuest(ctx context.Context, characterID string, definition content.QuestDefinition) (character.QuestProgress, error) {
	questID := definition.QuestID
	a.mu.Lock()
	a.calls++
	a.characterID = characterID
	a.mu.Unlock()
	if a.started != nil {
		select {
		case a.started <- struct{}{}:
		default:
		}
	}
	if a.release != nil {
		select {
		case <-a.release:
		case <-ctx.Done():
			return character.QuestProgress{}, ctx.Err()
		}
	}
	if a.err != nil {
		return character.QuestProgress{}, a.err
	}
	if a.result != nil {
		return *a.result, nil
	}
	return canonicalQuestProgress(questID), nil
}

func (a *questTestAccepter) AdvanceCharacterQuestRequirement(context.Context, string, string, string) (character.QuestProgress, error) {
	return character.QuestProgress{}, errors.New("advancement not configured")
}

func (a *questTestAccepter) CompleteCharacterQuest(context.Context, string, string) (character.QuestProgress, error) {
	return character.QuestProgress{}, errors.New("completion not configured")
}

func TestAcceptQuestPersistsBeforeAcknowledgementAndUsesBoundCharacter(t *testing.T) {
	accepter := &questTestAccepter{started: make(chan struct{}, 1), release: make(chan struct{})}
	server, app, conn := openQuestTestConnection(t, "player-a", world.ZoneRookGuard2, accepter)
	defer server.Close()
	defer conn.CloseNow()
	sendQuestRequest(t, conn, map[string]any{"requestId": "request-1", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal, "characterId": "player-b"})
	select {
	case <-accepter.started:
	case <-time.After(time.Second):
		t.Fatal("persistence did not start")
	}
	if _, ok := app.State.PlayerQuestProgress("player-a", content.QuestIDRookGuardFirstStepsBeyondStone); ok {
		t.Fatal("runtime state changed before persistence completed")
	}
	close(accepter.release)
	var accepted protocol.QuestAcceptedMessage
	readJSON(t, conn, &accepted)
	if accepted.Type != "quest_accepted" || accepted.Payload.RequestID != "request-1" {
		t.Fatalf("unexpected acknowledgement: %+v", accepted)
	}
	if accepter.characterID != "player-a" {
		t.Fatalf("spoofed character was trusted: %q", accepter.characterID)
	}
}

func TestAcceptQuestRejectsWrongZoneAndRollsBackPersistenceFailure(t *testing.T) {
	accepter := &questTestAccepter{}
	httpServer, _, conn := openQuestTestConnection(t, "player-a", world.ZoneRookGuard1, accepter)
	defer httpServer.Close()
	defer conn.CloseNow()
	sendQuestRequest(t, conn, map[string]any{"requestId": "wrong-zone", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
	var failed protocol.QuestAcceptFailedMessage
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "wrong_zone" || accepter.calls != 0 {
		t.Fatalf("wrong-zone acceptance reached persistence: %+v calls=%d", failed, accepter.calls)
	}

	failing := &questTestAccepter{err: errors.New("database unavailable")}
	httpServer2, _, conn2 := openQuestTestConnection(t, "player-b", world.ZoneRookGuard2, failing)
	defer httpServer2.Close()
	defer conn2.CloseNow()
	sendQuestRequest(t, conn2, map[string]any{"requestId": "failure", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
	readJSON(t, conn2, &failed)
	if failed.Payload.Reason != "persistence_failed" {
		t.Fatalf("unexpected failure: %+v", failed)
	}
	sendQuestRequest(t, conn2, map[string]any{"requestId": "retry", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
	readJSON(t, conn2, &failed)
	if failing.calls != 2 {
		t.Fatalf("failed acceptance leaked into runtime state; calls=%d", failing.calls)
	}
}

func TestAcceptQuestRejectsForgedNPCsBeforeAndAfterAcceptance(t *testing.T) {
	tests := []struct {
		name       string
		payload    map[string]any
		wantReason string
	}{
		{name: "missing NPC", payload: map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone}, wantReason: "invalid_payload"},
		{name: "unknown NPC", payload: map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": "missing"}, wantReason: "npc_not_found"},
		{name: "Crys is not the giver", payload: map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardCrys}, wantReason: "quest_giver_mismatch"},
		{name: "retired Crystal ID", payload: map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": "rookguard_stage2_gateway_crystal"}, wantReason: "npc_not_found"},
	}
	for _, alreadyAccepted := range []bool{false, true} {
		stateName := "before acceptance"
		if alreadyAccepted {
			stateName = "after acceptance"
		}
		t.Run(stateName, func(t *testing.T) {
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					accepter := &questTestAccepter{}
					player := &world.RuntimePlayer{PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}
					if alreadyAccepted {
						player.Quests = []character.QuestProgress{canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)}
					}
					server := newTestServer(t)
					server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
					server.QuestStore = accepter
					httpServer := httptest.NewServer(serverHandler(server))
					defer httpServer.Close()
					conn := dialAndEnter(t, httpServer.URL, "player")
					defer conn.CloseNow()

					sendQuestRequest(t, conn, test.payload)
					var failed protocol.QuestAcceptFailedMessage
					readJSON(t, conn, &failed)
					if failed.Payload.Reason != test.wantReason || accepter.calls != 0 {
						t.Fatalf("forged acceptance was not rejected before persistence: %+v calls=%d", failed, accepter.calls)
					}
				})
			}
		})
	}
}

func TestAcceptQuestRejectsRegisteredWrongGiverBeforeAndAfterAcceptance(t *testing.T) {
	registry := registryWithSecondQuestGiver(t)
	for _, alreadyAccepted := range []bool{false, true} {
		t.Run(map[bool]string{false: "before acceptance", true: "after acceptance"}[alreadyAccepted], func(t *testing.T) {
			accepter := &questTestAccepter{}
			player := &world.RuntimePlayer{PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}
			if alreadyAccepted {
				player.Quests = []character.QuestProgress{canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)}
			}
			server := newTestServer(t, registry)
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
			server.QuestStore = accepter
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()

			sendQuestRequest(t, conn, map[string]any{"requestId": "request", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": "other_npc"})
			var failed protocol.QuestAcceptFailedMessage
			readJSON(t, conn, &failed)
			if failed.Payload.Reason != "quest_giver_mismatch" || accepter.calls != 0 {
				t.Fatalf("wrong giver was not rejected before persistence: %+v calls=%d", failed, accepter.calls)
			}
		})
	}
}

func TestAcceptQuestValidatesFirstAcceptanceRangeAndPersistenceResult(t *testing.T) {
	t.Run("out of range never persists", func(t *testing.T) {
		accepter := &questTestAccepter{}
		server := newTestServer(t)
		server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 2.99, Y: 6}}}}
		server.QuestStore = accepter
		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialAndEnter(t, httpServer.URL, "player")
		defer conn.CloseNow()

		sendQuestRequest(t, conn, map[string]any{"requestId": "out-of-range", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
		var failed protocol.QuestAcceptFailedMessage
		readJSON(t, conn, &failed)
		if failed.Payload.Reason != "out_of_range" || accepter.calls != 0 {
			t.Fatalf("out-of-range acceptance reached persistence: %+v calls=%d", failed, accepter.calls)
		}
	})

	t.Run("exactly six units persists", func(t *testing.T) {
		accepter := &questTestAccepter{}
		server := newTestServer(t)
		server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 3, Y: 6}}}}
		server.QuestStore = accepter
		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialAndEnter(t, httpServer.URL, "player")
		defer conn.CloseNow()

		sendQuestRequest(t, conn, map[string]any{"requestId": "boundary", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
		var accepted protocol.QuestAcceptedMessage
		readJSON(t, conn, &accepted)
		if accepted.Payload.RequestID != "boundary" || accepter.calls != 1 {
			t.Fatalf("boundary acceptance failed: %+v calls=%d", accepted, accepter.calls)
		}
	})

	invalidResults := map[string]character.QuestProgress{
		"wrong quest": canonicalQuestProgress("other_quest"),
		"invalid status": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.Status = "invalid"
			return value
		}(),
		"missing accepted time": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.AcceptedAtUnix = 0
			return value
		}(),
		"missing requirement": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.Requirements = value.Requirements[:1]
			return value
		}(),
		"duplicate requirement": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.Requirements[1].RequirementID = value.Requirements[0].RequirementID
			return value
		}(),
		"negative count": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.Requirements[0].CurrentCount = -1
			return value
		}(),
		"count above requirement": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.Requirements[0].CurrentCount = 2
			return value
		}(),
		"completed without time": func() character.QuestProgress {
			value := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
			value.Status = character.QuestStatusCompleted
			return value
		}(),
	}
	for name, invalid := range invalidResults {
		t.Run(name, func(t *testing.T) {
			accepter := &questTestAccepter{result: &invalid}
			httpServer, app, conn := openQuestTestConnection(t, "player", world.ZoneRookGuard2, accepter)
			defer httpServer.Close()
			defer conn.CloseNow()
			sendQuestRequest(t, conn, map[string]any{"requestId": "invalid-result", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
			var failed protocol.QuestAcceptFailedMessage
			readJSON(t, conn, &failed)
			if failed.Payload.Reason != "invalid_persistence_result" || accepter.calls != 1 {
				t.Fatalf("invalid persistence result was accepted: %+v calls=%d", failed, accepter.calls)
			}
			if _, exists := app.State.PlayerQuestProgress("player", content.QuestIDRookGuardFirstStepsBeyondStone); exists {
				t.Fatal("invalid persistence result changed live state")
			}
		})
	}
}

func TestAcceptQuestRejectsInvalidAlreadyLoadedProgress(t *testing.T) {
	accepter := &questTestAccepter{}
	invalid := canonicalQuestProgress(content.QuestIDRookGuardFirstStepsBeyondStone)
	invalid.Requirements = invalid.Requirements[:1]
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}, Quests: []character.QuestProgress{invalid}}}}
	server.QuestStore = accepter
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "enter_world", Payload: mustRaw(t, map[string]any{"characterId": "player", "accessToken": "token"})}); err != nil {
		t.Fatal(err)
	}
	var failed protocol.Message
	readJSON(t, conn, &failed)
	if failed.Type != "enter_world_failed" || accepter.calls != 0 {
		t.Fatalf("invalid loaded progress was not rejected at world entry: %+v calls=%d", failed, accepter.calls)
	}
}

func TestAcceptQuestCommitSurvivesClientLeavingBeforeAcknowledgement(t *testing.T) {
	accepter := &questTestAccepter{started: make(chan struct{}, 1), release: make(chan struct{})}
	httpServer, app, conn := openQuestTestConnection(t, "player", world.ZoneRookGuard2, accepter)
	defer httpServer.Close()
	sendQuestRequest(t, conn, map[string]any{"requestId": "leaving", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
	select {
	case <-accepter.started:
	case <-time.After(time.Second):
		t.Fatal("persistence did not start")
	}
	conn.CloseNow()
	close(accepter.release)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, exists := app.State.PlayerCopy("player"); !exists {
			if accepter.calls != 1 {
				t.Fatalf("committed request was repeated: calls=%d", accepter.calls)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("disconnected player was not removed after committed acceptance")
}

func TestAcceptQuestDuplicateIsIdempotentAndSuccessIsUnicast(t *testing.T) {
	accepter := &questTestAccepter{}
	state := world.NewState()
	server := newTestServerWithState(t, state)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player-a": {PlayerID: "player-a", Name: "A", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}, "player-b": {PlayerID: "player-b", Name: "B", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}}}
	server.QuestStore = accepter
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	a := dialAndEnter(t, httpServer.URL, "player-a")
	defer a.CloseNow()
	b := dialAndEnter(t, httpServer.URL, "player-b")
	defer b.CloseNow()
	var joined protocol.PlayerStateMessage
	readJSON(t, a, &joined)
	sendQuestRequest(t, a, map[string]any{"requestId": "one", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
	var accepted protocol.QuestAcceptedMessage
	readJSON(t, a, &accepted)
	state.UpdatePlayerPosition("player-a", world.Position{X: 1, Y: 1}, world.PlayerPositionValidationOptions{})
	sendQuestRequest(t, a, map[string]any{"requestId": "two", "questId": content.QuestIDRookGuardFirstStepsBeyondStone, "npcId": content.NPCIDRookGuardGatewayCrystal})
	readJSON(t, a, &accepted)
	if accepted.Payload.RequestID != "two" || accepter.calls != 1 {
		t.Fatalf("duplicate was not idempotent: %+v calls=%d", accepted, accepter.calls)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	defer cancel()
	var leaked protocol.QuestAcceptedMessage
	if err := wsjson.Read(ctx, b, &leaked); err == nil {
		t.Fatalf("quest success leaked to other player: %+v", leaked)
	}
	player, _ := state.PlayerCopy("player-a")
	if len(player.Quests) != 1 {
		t.Fatalf("duplicate runtime quests: %+v", player.Quests)
	}
}

func openQuestTestConnection(t *testing.T, id, zone string, accepter *questTestAccepter) (*httptest.Server, *Server, *websocket.Conn) {
	t.Helper()
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{id: {PlayerID: id, Name: id, ZoneID: zone, Position: world.Position{X: 9, Y: 4}}}}
	server.QuestStore = accepter
	httpServer := httptest.NewServer(serverHandler(server))
	return httpServer, server, dialAndEnter(t, httpServer.URL, id)
}
func serverHandler(server *Server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", server.WebsocketHandler)
	return mux
}
func dialAndEnter(t *testing.T, baseURL, id string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(baseURL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "enter_world", Payload: mustRaw(t, map[string]any{"characterId": id, "accessToken": "token"})}); err != nil {
		t.Fatal(err)
	}
	var snapshot protocol.WorldSnapshotMessage
	readJSON(t, conn, &snapshot)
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
	bytes, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return bytes
}
func readJSON(t *testing.T, conn *websocket.Conn, target any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := wsjson.Read(ctx, conn, target); err != nil {
		t.Fatal(err)
	}
}

func canonicalQuestProgress(questID string) character.QuestProgress {
	return character.QuestProgress{
		QuestID:        questID,
		Status:         character.QuestStatusActive,
		AcceptedAtUnix: 123,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: content.QuestRequirementIDSpeakWithCrys, RequiredCount: 1, SequenceIndex: 0},
			{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, RequiredCount: 1, SequenceIndex: 1},
		},
	}
}

func registryWithSecondQuestGiver(t *testing.T) *content.Registry {
	t.Helper()
	defaults, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	quests := defaults.Quests().All()
	npcs := defaults.NPCs().All()
	dialogues := defaults.Dialogues().All()
	sets := defaults.Dialogues().Sets()

	const (
		questID = "other_quest"
		npcID   = "other_npc"
		setID   = "other_dialogues"
	)
	quests = append(quests, content.QuestDefinition{
		QuestID: questID, Title: "Other Quest", Description: "Return to the other giver.", QuestGiverID: npcID,
		Requirements: []content.QuestRequirementDefinition{{RequirementID: "return_to_other", Type: content.QuestRequirementTypeReturnToQuestGiver, TargetID: npcID, RequiredCount: 1, Text: "Return to the other giver."}},
	})
	npcs = append(npcs, content.NPCDefinition{NPCID: npcID, Name: "Other NPC", BodyRadius: 0.35, InteractionDistance: 6, VisualID: npcID, InteractionType: content.NPCInteractionTypeQuestDialogue, InteractionContentID: setID})
	action := &content.DialogueActionDefinition{Type: content.DialogueActionTypeAcceptQuest, QuestID: questID}
	completeAction := &content.DialogueActionDefinition{Type: content.DialogueActionTypeCompleteQuest, QuestID: questID}
	dialogues = append(dialogues,
		content.DialogueDefinition{ID: "other_offer", SpeakerName: "Other NPC", Pages: []content.DialoguePageDefinition{{Text: "An offer.", Choices: []content.DialogueChoiceDefinition{{ChoiceID: "accept_other", Label: "Accept", Action: action}}}, {Text: "Accepted."}}},
		content.DialogueDefinition{ID: "other_active", SpeakerName: "Other NPC", Pages: []content.DialoguePageDefinition{{Text: "Active: {{currentObjective}}"}}},
		content.DialogueDefinition{ID: "other_ready", SpeakerName: "Other NPC", Pages: []content.DialoguePageDefinition{{Text: "Ready.", Choices: []content.DialogueChoiceDefinition{{ChoiceID: "complete_other", Label: "Complete", Action: completeAction}}}, {Text: "Rewarded."}}},
		content.DialogueDefinition{ID: "other_completed", SpeakerName: "Other NPC", Pages: []content.DialoguePageDefinition{{Text: "Completed."}}},
	)
	sets = append(sets, content.DialogueSetDefinition{ID: setID, QuestID: questID, OfferDialogueID: "other_offer", ActiveDialogueID: "other_active", ReadyDialogueID: "other_ready", CompletedDialogueID: "other_completed"})
	registry, err := content.NewRegistry(quests, npcs, dialogues, sets, defaults.InformationDialogues().All())
	if err != nil {
		t.Fatal(err)
	}
	return registry
}
