package transport

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestInteractNPCRequiresBoundAuthenticatedPlayer(t *testing.T) {
	server := newTestServer(t)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn, _, err := websocket.Dial(context.Background(), "ws"+httpServer.URL[len("http"):]+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	sendNPCInteraction(t, conn, "unbound", content.NPCIDRookGuardGatewayCrystal)
	var failed protocol.NPCInteractionFailedMessage
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "player_not_in_world" {
		t.Fatalf("unexpected failure: %+v", failed)
	}
}

func TestInteractNPCValidatesIdentityZoneAndRange(t *testing.T) {
	tests := []struct {
		name       string
		zone       string
		position   world.Position
		npcID      string
		wantReason string
	}{
		{name: "unknown NPC", zone: world.ZoneRookGuard2, position: world.Position{X: 9, Y: 4}, npcID: "missing", wantReason: "npc_not_found"},
		{name: "wrong zone", zone: world.ZoneRookGuard1, position: world.Position{X: 9, Y: 6}, npcID: content.NPCIDRookGuardGatewayCrystal, wantReason: "wrong_zone"},
		{name: "out of range", zone: world.ZoneRookGuard2, position: world.Position{X: 2.99, Y: 6}, npcID: content.NPCIDRookGuardGatewayCrystal, wantReason: "out_of_range"},
		{name: "exactly six", zone: world.ZoneRookGuard2, position: world.Position{X: 3, Y: 6}, npcID: content.NPCIDRookGuardGatewayCrystal},
		{name: "Crys out of range", zone: world.ZoneRookGuard2, position: world.Position{X: 5.01, Y: 11}, npcID: content.NPCIDRookGuardCrys, wantReason: "out_of_range"},
		{name: "Crys exactly one", zone: world.ZoneRookGuard2, position: world.Position{X: 5, Y: 11}, npcID: content.NPCIDRookGuardCrys},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {PlayerID: "player", Name: "Player", ZoneID: test.zone, Position: test.position}}}
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()
			sendNPCInteraction(t, conn, "request", test.npcID)
			if test.wantReason != "" {
				var failed protocol.NPCInteractionFailedMessage
				readJSON(t, conn, &failed)
				if failed.Type != "npc_interaction_failed" || failed.Payload.Reason != test.wantReason {
					t.Fatalf("unexpected failure: %+v", failed)
				}
				return
			}
			var started protocol.NPCInteractionStartedMessage
			readJSON(t, conn, &started)
			if started.Type != "npc_interaction_started" || started.Payload.RequestID != "request" || started.Payload.NPC.NPCID != test.npcID {
				t.Fatalf("unexpected success: %+v", started)
			}
		})
	}
}

func TestCrysInformationBeforeQuestAcceptanceDoesNotPersist(t *testing.T) {
	store := &questFlowTestStore{}
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {
		PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 4, Y: 10},
	}}}
	server.QuestStore = store
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendNPCInteraction(t, conn, "information", content.NPCIDRookGuardCrys)
	var started protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &started)
	if started.Payload.Interaction.Type != content.NPCInteractionTypeInformationDialogue || started.Payload.Interaction.Information == nil {
		t.Fatalf("unexpected Crys information response: %+v", started)
	}
	store.mu.Lock()
	acceptCalls, advanceCalls, completeCalls := store.acceptCalls, len(store.advanceCalls), store.completeCalls
	store.mu.Unlock()
	if acceptCalls != 0 || advanceCalls != 0 || completeCalls != 0 {
		t.Fatalf("read-only Crys interaction reached quest persistence: accept=%d advance=%d complete=%d", acceptCalls, advanceCalls, completeCalls)
	}
}

func TestInteractNPCReturnsResolvedOfferOnlyToRequester(t *testing.T) {
	state := world.NewState()
	server := newTestServerWithState(t, state)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player-a": {PlayerID: "player-a", Name: "A", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 9, Y: 4}},
		"player-b": {PlayerID: "player-b", Name: "B", ZoneID: world.ZoneRookGuard1, Position: world.Position{X: 9, Y: 4}},
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	a := dialAndEnter(t, httpServer.URL, "player-a")
	defer a.CloseNow()
	b := dialAndEnter(t, httpServer.URL, "player-b")
	defer b.CloseNow()

	sendNPCInteraction(t, a, "offer", content.NPCIDRookGuardGatewayCrystal)
	var started protocol.NPCInteractionStartedMessage
	readJSON(t, a, &started)
	dialogue := started.Payload.Interaction.Dialogue
	if started.Payload.Interaction.Type != content.NPCInteractionTypeQuestDialogue || dialogue == nil || dialogue.DialogueID != content.DialogueIDRookGuardGatewayOffer || len(dialogue.Pages) != 5 || len(dialogue.Pages[3].Choices) != 1 {
		t.Fatalf("unexpected resolved offer: %+v", started.Payload.Interaction)
	}
	choice := dialogue.Pages[3].Choices[0]
	if choice.Action.Type != content.DialogueActionTypeAcceptQuest || choice.Action.QuestID != content.QuestIDRookGuardFirstStepsBeyondStone {
		t.Fatalf("unexpected typed choice action: %+v", choice)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	defer cancel()
	var leaked protocol.NPCInteractionStartedMessage
	if err := wsjson.Read(ctx, b, &leaked); err == nil {
		t.Fatalf("NPC interaction leaked to another player: %+v", leaked)
	}
}

func sendNPCInteraction(t *testing.T, conn *websocket.Conn, requestID, npcID string) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{Type: "interact_npc", Payload: mustRaw(t, map[string]string{"requestId": requestID, "npcId": npcID})}); err != nil {
		t.Fatal(err)
	}
}
