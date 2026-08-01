package transport

import (
	"context"
	"encoding/json"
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
	sendNPCInteraction(
		t,
		conn,
		"unbound",
		testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal),
	)
	var failed protocol.NPCInteractionFailedMessage
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "player_not_in_world" {
		t.Fatalf("unexpected failure: %+v", failed)
	}
}

func TestLegacyNPCIDTargetsFailAsInvalidPayload(t *testing.T) {
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player": validTransportPlayer(
			"player",
			world.ZoneRookGuard2,
			world.RookGuardGatewayCrystalPosition,
		),
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	tests := []struct {
		messageType string
		payload     map[string]any
		response    string
	}{
		{
			messageType: "interact_npc",
			payload: map[string]any{
				"requestId": "interact", "npcId": content.NPCIDRookGuardGatewayCrystal,
			},
			response: "npc_interaction_failed",
		},
		{
			messageType: "accept_quest",
			payload: map[string]any{
				"requestId": "accept", "questId": content.QuestIDRookGuardFirstStepsBeyondStone,
				"npcId": content.NPCIDRookGuardGatewayCrystal,
			},
			response: "quest_accept_failed",
		},
		{
			messageType: "complete_quest",
			payload: map[string]any{
				"requestId": "complete", "questId": content.QuestIDRookGuardFirstStepsBeyondStone,
				"npcId": content.NPCIDRookGuardGatewayCrystal,
			},
			response: "quest_complete_failed",
		},
		{
			messageType: "perform_npc_action",
			payload: map[string]any{
				"requestId": "action", "actionId": content.NPCActionIDHeal,
				"npcId": content.NPCIDRookGuardHealer,
			},
			response: "npc_action_failed",
		},
		{
			messageType: "buy_from_merchant",
			payload: map[string]any{
				"requestId": "buy", "itemId": "cloth_hood", "quantity": 1,
				"npcId": content.NPCIDRookGuardShopKeeper,
			},
			response: "merchant_trade_failed",
		},
		{
			messageType: "sell_to_merchant",
			payload: map[string]any{
				"requestId": "sell", "inventoryItemId": "item", "quantity": 1,
				"npcId": content.NPCIDRookGuardShopKeeper,
			},
			response: "merchant_trade_failed",
		},
	}

	for _, test := range tests {
		if err := wsjson.Write(context.Background(), conn, protocol.Message{
			Type: test.messageType, Payload: mustRaw(t, test.payload),
		}); err != nil {
			t.Fatal(err)
		}
		var message protocol.Message
		readJSON(t, conn, &message)
		if message.Type != test.response {
			t.Fatalf("%s response = %q, want %q", test.messageType, message.Type, test.response)
		}
		var payload struct {
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(message.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Reason != "invalid_payload" {
			t.Fatalf("%s legacy target reason = %q, want invalid_payload", test.messageType, payload.Reason)
		}
	}
}

func TestInteractNPCValidatesIdentityZoneAndRange(t *testing.T) {
	tests := []struct {
		name        string
		zone        string
		position    world.Position
		placementID string
		npcID       string
		wantReason  string
	}{
		{name: "unknown NPC", zone: world.ZoneRookGuard2, position: world.Position{X: 6, Y: 4}, placementID: "missing", wantReason: "npc_not_found"},
		{name: "wrong zone", zone: world.ZoneRookGuard1, position: world.Position{X: 6, Y: 6}, placementID: testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal), npcID: content.NPCIDRookGuardGatewayCrystal, wantReason: "wrong_zone"},
		{name: "out of range", zone: world.ZoneRookGuard2, position: world.Position{X: 6, Y: 12.01}, placementID: testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal), npcID: content.NPCIDRookGuardGatewayCrystal, wantReason: "out_of_range"},
		{name: "exactly six", zone: world.ZoneRookGuard2, position: world.Position{X: 6, Y: 12}, placementID: testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal), npcID: content.NPCIDRookGuardGatewayCrystal},
		{name: "Crys out of range", zone: world.ZoneRookGuard2, position: world.Position{X: 31.01, Y: 31}, placementID: testNPCPlacementID(content.NPCIDRookGuardCrys), npcID: content.NPCIDRookGuardCrys, wantReason: "out_of_range"},
		{name: "Crys exactly one", zone: world.ZoneRookGuard2, position: world.Position{X: 31, Y: 31}, placementID: testNPCPlacementID(content.NPCIDRookGuardCrys), npcID: content.NPCIDRookGuardCrys},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {PlayerID: "player", Name: "Player", ZoneID: test.zone, Position: test.position}}}
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()
			sendNPCInteraction(t, conn, "request", test.placementID)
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
			if started.Type != "npc_interaction_started" ||
				started.Payload.RequestID != "request" ||
				started.Payload.NPC.PlacementID != test.placementID ||
				started.Payload.NPC.NPCID != test.npcID {
				t.Fatalf("unexpected success: %+v", started)
			}
		})
	}
}

func TestCrysInformationBeforeQuestAcceptanceDoesNotMutateQuestState(t *testing.T) {
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": {
		PlayerID: "player", Name: "Player", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 30, Y: 30},
	}}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendNPCInteraction(
		t,
		conn,
		"information",
		testNPCPlacementID(content.NPCIDRookGuardCrys),
	)
	var started protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &started)
	if started.Payload.Interaction.Type != content.NPCInteractionTypeInformationDialogue || started.Payload.Interaction.Information == nil {
		t.Fatalf("unexpected Crys information response: %+v", started)
	}
	player, _ := server.State.PlayerCopy("player")
	if len(player.Quests) != 0 {
		t.Fatalf("read-only Crys interaction mutated quest state: %+v", player.Quests)
	}
}

func TestInteractNPCReturnsResolvedOfferOnlyToRequester(t *testing.T) {
	state := world.NewState()
	server := newTestServerWithState(t, state)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player-a": {PlayerID: "player-a", Name: "A", ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 6, Y: 4}},
		"player-b": {PlayerID: "player-b", Name: "B", ZoneID: world.ZoneRookGuard1, Position: world.Position{X: 6, Y: 4}},
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	a := dialAndEnter(t, httpServer.URL, "player-a")
	defer a.CloseNow()
	b := dialAndEnter(t, httpServer.URL, "player-b")
	defer b.CloseNow()

	sendNPCInteraction(
		t,
		a,
		"offer",
		testNPCPlacementID(content.NPCIDRookGuardGatewayCrystal),
	)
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

func sendNPCInteraction(
	t *testing.T,
	conn *websocket.Conn,
	requestID string,
	placementID string,
) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "interact_npc",
		Payload: mustRaw(t, map[string]string{
			"requestId":   requestID,
			"placementId": placementID,
		}),
	}); err != nil {
		t.Fatal(err)
	}
}
