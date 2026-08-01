package transport

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestPerformNPCActionRequiresBoundPlayerAndValidCanonicalOffer(t *testing.T) {
	server := newTestServer(t)
	installTestHealer(server.State)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	readJSON(t, conn, &welcome)

	tests := []struct {
		payload    any
		wantReason string
	}{
		{payload: map[string]any{"requestId": "", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal"}, wantReason: "invalid_payload"},
		{payload: map[string]any{"requestId": strings.Repeat("r", 129), "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal"}, wantReason: "invalid_payload"},
		{payload: map[string]any{"requestId": "legacy", "npcId": content.NPCIDRookGuardHealer, "actionId": "heal"}, wantReason: "invalid_payload"},
		{payload: map[string]any{"requestId": "request", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "unknown"}, wantReason: "action_unavailable"},
		{payload: map[string]any{"requestId": "request", "placementId": testNPCPlacementID(content.NPCIDRookGuardCrys), "actionId": "heal"}, wantReason: "action_unavailable"},
		{payload: map[string]any{"requestId": "request", "placementId": "missing", "actionId": "heal"}, wantReason: "npc_not_found"},
		{payload: map[string]any{"requestId": "request", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal"}, wantReason: "player_not_in_world"},
	}
	for _, test := range tests {
		sendNPCAction(t, conn, test.payload)
		var failed protocol.NPCActionFailedMessage
		readJSON(t, conn, &failed)
		if failed.Type != "npc_action_failed" || failed.Payload.Reason != test.wantReason {
			t.Fatalf("payload %+v produced %+v, want %q", test.payload, failed, test.wantReason)
		}
	}
}

func TestPerformNPCActionRevalidatesDeadRangeAndZoneAfterDialogue(t *testing.T) {
	tests := []struct {
		name                 string
		mutate               func(*world.RuntimePlayer)
		mutateBeforeDialogue bool
		wantReason           string
	}{
		{name: "dead", mutate: func(player *world.RuntimePlayer) { player.CurrentHP = 0 }, mutateBeforeDialogue: true, wantReason: "player_dead"},
		{name: "moved away", mutate: func(player *world.RuntimePlayer) { player.Position = world.Position{X: 12, Y: 10} }, wantReason: "out_of_range"},
		{name: "changed zone", mutate: func(player *world.RuntimePlayer) { player.ZoneID = world.ZoneRookGuard1 }, wantReason: "wrong_zone"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			installTestHealer(server.State)
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
				"player": validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 10, Y: 9}),
			}}
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()

			if test.mutateBeforeDialogue {
				server.State.Lock()
				test.mutate(server.State.Players["player"])
				server.State.Unlock()
			}
			sendNPCInteraction(
				t,
				conn,
				"dialogue",
				testNPCPlacementID(content.NPCIDRookGuardHealer),
			)
			var started protocol.NPCInteractionStartedMessage
			readJSON(t, conn, &started)
			if started.Payload.Interaction.Type != content.NPCInteractionTypeActionDialogue ||
				started.Payload.Interaction.ActionDialogue == nil {
				t.Fatalf("unexpected action dialogue: %+v", started)
			}

			server.State.Lock()
			before := server.State.Players["player"]
			if !test.mutateBeforeDialogue {
				test.mutate(before)
			}
			expectedHP := before.CurrentHP
			server.State.Unlock()

			sendNPCAction(t, conn, map[string]any{
				"requestId": "perform", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal",
				"playerId": "spoofed",
			})
			var failed protocol.NPCActionFailedMessage
			readJSON(t, conn, &failed)
			if failed.Payload.Reason != test.wantReason {
				t.Fatalf("unexpected failure: %+v", failed)
			}
			player, _ := server.State.PlayerCopy("player")
			if player.CurrentHP != expectedHP {
				t.Fatalf("failed action mutated HP: %+v", player)
			}
		})
	}
}

func TestPerformNPCActionBroadcastsCappedHealingOnlyToCurrentZoneWithoutSaving(t *testing.T) {
	saver := &recordingCharacterSaver{}
	server := newTestServer(t)
	installTestHealer(server.State)
	configureTestPersistence(t, server, saver)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"requester": validTransportPlayer("requester", world.ZoneRookGuard2, world.Position{X: 10, Y: 9}),
		"observer":  validTransportPlayer("observer", world.ZoneRookGuard2, world.Position{X: 11, Y: 10}),
		"other":     validTransportPlayer("other", world.ZoneRookGuard1, world.Position{X: 6, Y: 4}),
	}}
	server.CharacterLoader.(questTestLoader).players["requester"].CurrentHP = 25
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()

	requester := dialAndEnter(t, httpServer.URL, "requester")
	defer requester.CloseNow()
	observer := dialAndEnter(t, httpServer.URL, "observer")
	defer observer.CloseNow()
	var observerJoined protocol.PlayerStateMessage
	readJSON(t, requester, &observerJoined)
	other := dialAndEnter(t, httpServer.URL, "other")
	defer other.CloseNow()

	sendNPCAction(t, requester, map[string]any{
		"requestId": "heal-one", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal",
		"playerId": "observer", "amount": 9999,
	})
	requesterMessages := make(map[string]json.RawMessage, 4)
	for range 4 {
		var message protocol.Message
		readJSON(t, requester, &message)
		requesterMessages[message.Type] = message.Payload
	}
	var selfState protocol.SelfPlayerStateMessage
	selfState.Type = "self_player_state"
	if err := json.Unmarshal(
		requesterMessages["self_player_state"],
		&selfState.Payload,
	); err != nil {
		t.Fatal(err)
	}
	var requesterHealing protocol.HealingAppliedMessage
	requesterHealing.Type = "healing_applied"
	if err := json.Unmarshal(
		requesterMessages["healing_applied"],
		&requesterHealing.Payload,
	); err != nil {
		t.Fatal(err)
	}
	var observerHealing protocol.HealingAppliedMessage
	readJSON(t, observer, &observerHealing)
	refresh := protocol.Message{Type: "character_refresh_required"}
	if _, exists := requesterMessages[refresh.Type]; !exists {
		t.Fatal("requester did not receive character refresh")
	}
	var requesterSuccess protocol.NPCActionSucceededMessage
	requesterSuccess.Type = "npc_action_succeeded"
	if err := json.Unmarshal(
		requesterMessages["npc_action_succeeded"],
		&requesterSuccess.Payload,
	); err != nil {
		t.Fatal(err)
	}
	if requesterSuccess.Payload.RequestID != "heal-one" ||
		requesterSuccess.Payload.PlayerID != "requester" || requesterSuccess.Payload.Healing == nil ||
		requesterSuccess.Payload.Healing.Amount <= 0 {
		t.Fatalf("unexpected private success: %+v", requesterSuccess)
	}
	if !reflect.DeepEqual(requesterHealing, observerHealing) ||
		requesterHealing.Type != "healing_applied" ||
		requesterHealing.Payload.SourceKind != "npc" ||
		requesterHealing.Payload.SourceID != testNPCPlacementID(content.NPCIDRookGuardHealer) ||
		requesterHealing.Payload.PlayerID != "requester" ||
		requesterHealing.Payload.Amount != requesterSuccess.Payload.Healing.Amount {
		t.Fatalf("unexpected zone healing: requester=%+v observer=%+v", requesterHealing, observerHealing)
	}
	if selfState.Payload.CurrentHP != selfState.Payload.MaxHP ||
		refresh.Type != "character_refresh_required" {
		t.Fatalf("unexpected state/refresh: state=%+v refresh=%+v", selfState, refresh)
	}
	player, _ := server.State.PlayerCopy("requester")
	if player.CurrentHP != selfState.Payload.MaxHP {
		t.Fatalf("authoritative player was not healed: %+v", player)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	var leaked protocol.NPCActionSucceededMessage
	if err := wsjson.Read(ctx, other, &leaked); err == nil {
		cancel()
		t.Fatalf("NPC action leaked to another zone: %+v", leaked)
	}
	cancel()

	sendNPCAction(t, requester, map[string]any{
		"requestId": "heal-two", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal",
	})
	readJSON(t, requester, &requesterSuccess)
	if requesterSuccess.Payload.Healing == nil || requesterSuccess.Payload.Healing.Amount != 0 {
		t.Fatalf("duplicate full-health action was not capped: %+v", requesterSuccess)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 75*time.Millisecond)
	if err := wsjson.Read(ctx, observer, &observerHealing); err == nil {
		cancel()
		t.Fatalf("zero healing was broadcast: %+v", observerHealing)
	}
	cancel()
	saver.mu.Lock()
	defer saver.mu.Unlock()
	if len(saver.snapshots) != 0 {
		t.Fatalf("NPC action invoked persistence: %+v", saver.snapshots)
	}
}

func TestHealerInteractionEmitsGenericTalkFactButHealingEmitsNoFurtherFact(t *testing.T) {
	defaultRegistry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	const questID = "test_talk_to_healer"
	const requirementID = "talk_to_healer"
	quests := append(defaultRegistry.Quests().All(), content.QuestDefinition{
		QuestID: questID, Title: "Talk to the Healer", Description: "Speak with the Healer.",
		QuestGiverID: content.NPCIDRookGuardGatewayCrystal,
		Requirements: []content.QuestRequirementDefinition{{
			RequirementID: requirementID, Type: content.QuestRequirementTypeTalkToNPC,
			TargetID: content.NPCIDRookGuardHealer, RequiredCount: 1, Text: "Speak with the Healer.",
		}},
	})
	registry, err := content.NewRegistry(content.RegistryDefinitions{
		Items:                defaultRegistry.Items().All(),
		Monsters:             defaultRegistry.Monsters().All(),
		MonsterLootTables:    defaultRegistry.MonsterLoot().All(),
		Quests:               quests,
		NPCs:                 defaultRegistry.NPCs().All(),
		Dialogues:            defaultRegistry.Dialogues().All(),
		DialogueSets:         defaultRegistry.Dialogues().Sets(),
		DialogueGroups:       defaultRegistry.Dialogues().Groups(),
		InformationDialogues: defaultRegistry.InformationDialogues().All(),
		ActionDialogues:      defaultRegistry.ActionDialogues().All(),
		Merchants:            defaultRegistry.Merchants().All(),
	})
	if err != nil {
		t.Fatal(err)
	}
	server := newTestServer(t, registry)
	installTestHealer(server.State)
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 10, Y: 9})
	player.CurrentHP = 25
	player.Quests = []character.QuestProgress{{
		QuestID: questID, Status: character.QuestStatusActive, AcceptedAtUnix: 1,
		Requirements: []character.QuestRequirementProgress{{
			RequirementID: requirementID, RequiredCount: 1,
		}},
	}}
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendNPCInteraction(
		t,
		conn,
		"talk",
		testNPCPlacementID(content.NPCIDRookGuardHealer),
	)
	var started protocol.NPCInteractionStartedMessage
	readJSON(t, conn, &started)
	afterTalk, _ := server.State.PlayerCopy("player")
	if len(afterTalk.Quests) != 1 || afterTalk.Quests[0].Status != character.QuestStatusReadyToTurnIn ||
		afterTalk.Quests[0].Requirements[0].CurrentCount != 1 {
		t.Fatalf("Healer interaction did not emit generic talk fact: %+v", afterTalk.Quests)
	}

	sendNPCAction(t, conn, map[string]any{
		"requestId": "heal", "placementId": testNPCPlacementID(content.NPCIDRookGuardHealer), "actionId": "heal",
	})
	var succeeded protocol.NPCActionSucceededMessage
	readJSON(t, conn, &succeeded)
	afterHeal, _ := server.State.PlayerCopy("player")
	if !reflect.DeepEqual(afterHeal.Quests, afterTalk.Quests) {
		t.Fatalf("healing emitted a quest fact:\nafter talk: %+v\nafter heal: %+v", afterTalk.Quests, afterHeal.Quests)
	}
}

func installTestHealer(state *world.State) {
	state.Lock()
	defer state.Unlock()
	placementID := testNPCPlacementID(content.NPCIDRookGuardHealer)
	state.NPCs[placementID] = &world.RuntimeNPC{
		PlacementID: placementID,
		NPCID:       content.NPCIDRookGuardHealer, ZoneID: world.ZoneRookGuard2,
		Position: world.Position{X: 10, Y: 10}, BodyRadius: 0.35,
	}
}

func sendNPCAction(t *testing.T, conn *websocket.Conn, payload any) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "perform_npc_action", Payload: mustRaw(t, payload),
	}); err != nil {
		t.Fatal(err)
	}
}
