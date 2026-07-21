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
	started     chan struct{}
	release     chan struct{}
}

func (a *questTestAccepter) AcceptCharacterQuest(ctx context.Context, characterID, questID string) (character.QuestProgress, error) {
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
	return character.QuestProgress{QuestID: questID, Status: character.QuestStatusActive, AcceptedAtUnix: 123, Requirements: []character.QuestRequirementProgress{{RequirementID: content.QuestRequirementIDSpeakWithCrys}, {RequirementID: content.QuestRequirementIDReturnToGatewayCrystal}}}, nil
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

func TestAcceptQuestDuplicateIsIdempotentAndSuccessIsUnicast(t *testing.T) {
	accepter := &questTestAccepter{}
	state := world.NewState()
	server := NewServer(state)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player-a": {PlayerID: "player-a", Name: "A", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}, "player-b": {PlayerID: "player-b", Name: "B", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}}}}
	server.QuestAccepter = accepter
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
	server := NewServer(world.NewState())
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{id: {PlayerID: id, Name: id, ZoneID: zone, Position: world.Position{X: 9, Y: 4}}}}
	server.QuestAccepter = accepter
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
