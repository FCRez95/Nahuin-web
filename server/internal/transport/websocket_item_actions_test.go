package transport

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestItemActionHandlerRejectsMalformedAndUnboundRequests(t *testing.T) {
	server := newTestServer(t)
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn, _, err := websocket.Dial(
		context.Background(),
		"ws"+httpServer.URL[len("http"):]+"/ws",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	readJSON(t, conn, &welcome)

	sendItemAction(t, conn, "not-an-object")
	var failed protocol.ItemActionFailedMessage
	readJSON(t, conn, &failed)
	if failed.Type != "item_action_failed" || failed.Payload.Reason != "invalid_payload" ||
		failed.Payload.RequestID != "" || failed.Payload.Action != "" {
		t.Fatalf("unexpected malformed failure: %+v", failed)
	}

	sendItemAction(t, conn, map[string]any{
		"requestId": "invalid-use", "action": "use",
		"inventoryItemId": "stack", "equipmentSlot": "head",
	})
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "invalid_payload" ||
		failed.Payload.RequestID != "invalid-use" ||
		failed.Payload.Action != world.ItemActionUse {
		t.Fatalf("unexpected conditional-field failure: %+v", failed)
	}

	sendItemAction(t, conn, map[string]any{
		"requestId": "unbound", "action": "use", "inventoryItemId": "stack",
	})
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "player_not_in_world" ||
		failed.Payload.RequestID != "unbound" ||
		failed.Payload.Action != world.ItemActionUse {
		t.Fatalf("unexpected unbound failure: %+v", failed)
	}
}

func TestItemActionFailureReasonMapsDualWieldingRequirement(t *testing.T) {
	if got := itemActionFailureReason(world.ErrItemActionSkillRequirement); got != "skill_requirement" {
		t.Fatalf("skill requirement reason = %q", got)
	}
}

func TestItemActionUseReturnsPrivateAuthorityAndMinimalZoneEffect(t *testing.T) {
	saver := &recordingCharacterSaver{}
	server := newTestServer(t)
	configureTestPersistence(t, server, saver)
	requesterPlayer := validTransportPlayer(
		"requester",
		world.ZoneRookGuard2,
		world.Position{X: 10, Y: 10},
	)
	requesterPlayer.CurrentHP = 50
	requesterPlayer.Inventory = []character.InventoryItem{{
		InstanceID: "potion-stack", ItemID: "weak_health_potion", Quantity: 2,
	}}
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"requester": requesterPlayer,
		"observer": validTransportPlayer(
			"observer",
			world.ZoneRookGuard2,
			world.Position{X: 11, Y: 10},
		),
		"other": validTransportPlayer(
			"other",
			world.ZoneRookGuard1,
			world.Position{X: 6, Y: 4},
		),
	}}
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
	observerBefore, _ := server.State.PlayerCopy("observer")
	otherBefore, _ := server.State.PlayerCopy("other")

	sendItemAction(t, requester, map[string]any{
		"requestId":           "use-one",
		"action":              "use",
		"inventoryItemId":     "potion-stack",
		"playerId":            "observer",
		"itemId":              "redvein_root",
		"healthRestoreAmount": 9_999,
		"quantity":            999,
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
	if selfState.Type != "self_player_state" ||
		selfState.Payload.PlayerID != "requester" ||
		selfState.Payload.CurrentHP != 75 {
		t.Fatalf("unexpected self state: %+v", selfState)
	}
	var requesterHealing protocol.HealingAppliedMessage
	requesterHealing.Type = "healing_applied"
	if err := json.Unmarshal(
		requesterMessages["healing_applied"],
		&requesterHealing.Payload,
	); err != nil {
		t.Fatal(err)
	}
	refresh := protocol.Message{Type: "character_refresh_required"}
	if _, exists := requesterMessages[refresh.Type]; !exists {
		t.Fatal("requester did not receive character refresh")
	}
	var success protocol.ItemActionSucceededMessage
	success.Type = "item_action_succeeded"
	if err := json.Unmarshal(
		requesterMessages["item_action_succeeded"],
		&success.Payload,
	); err != nil {
		t.Fatal(err)
	}
	if success.Type != "item_action_succeeded" ||
		success.Payload.RequestID != "use-one" ||
		success.Payload.Action != world.ItemActionUse ||
		success.Payload.ItemID != "weak_health_potion" ||
		success.Payload.HealthRestored != 25 ||
		success.Payload.Summary.PlayerID != "requester" ||
		success.Payload.Summary.CurrentHP != 75 ||
		len(success.Payload.Summary.Inventory) != 1 ||
		success.Payload.Summary.Inventory[0].Quantity != 1 {
		t.Fatalf("unexpected private success: %+v", success)
	}

	var observerHealing protocol.HealingAppliedMessage
	readJSON(t, observer, &observerHealing)
	if !reflect.DeepEqual(requesterHealing, observerHealing) ||
		observerHealing.Type != "healing_applied" ||
		observerHealing.Payload.SourceKind != "item" ||
		observerHealing.Payload.SourceID != "weak_health_potion" ||
		observerHealing.Payload.PlayerID != "requester" ||
		observerHealing.Payload.Amount != 25 {
		t.Fatalf("unexpected public healing: %+v", observerHealing)
	}
	if refresh.Type != "character_refresh_required" {
		t.Fatalf("missing private refresh: %+v", refresh)
	}

	live, _ := server.State.PlayerCopy("requester")
	if live.CurrentHP != 75 || len(live.Inventory) != 1 || live.Inventory[0].Quantity != 1 {
		t.Fatalf("unexpected authoritative player: %+v", live)
	}
	observerAfter, _ := server.State.PlayerCopy("observer")
	otherAfter, _ := server.State.PlayerCopy("other")
	if !reflect.DeepEqual(observerAfter, observerBefore) || !reflect.DeepEqual(otherAfter, otherBefore) {
		t.Fatalf(
			"item use changed another player:\nobserver before=%+v\nafter=%+v\nother before=%+v\nafter=%+v",
			observerBefore,
			observerAfter,
			otherBefore,
			otherAfter,
		)
	}
	saver.mu.Lock()
	if len(saver.snapshots) != 0 {
		saver.mu.Unlock()
		t.Fatalf("item use invoked persistence: %+v", saver.snapshots)
	}
	saver.mu.Unlock()
	assertNoItemActionMessage(t, requester)
	assertNoItemActionMessage(t, other)
}

func TestItemActionFailuresDoNotConsumeOrHeal(t *testing.T) {
	tests := []struct {
		name       string
		currentHP  int
		wantReason string
	}{
		{name: "dead", currentHP: 0, wantReason: "player_dead"},
		{name: "full life", currentHP: 100, wantReason: "health_full"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			player := validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 10, Y: 10})
			player.CurrentHP = test.currentHP
			player.Inventory = []character.InventoryItem{{
				InstanceID: "potion-stack", ItemID: "weak_health_potion", Quantity: 1,
			}}
			server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialAndEnter(t, httpServer.URL, "player")
			defer conn.CloseNow()
			before, _ := server.State.PlayerCopy("player")

			sendItemAction(t, conn, map[string]any{
				"requestId": "use", "action": "use", "inventoryItemId": "potion-stack",
			})
			var failed protocol.ItemActionFailedMessage
			readJSON(t, conn, &failed)
			if failed.Payload.Reason != test.wantReason {
				t.Fatalf("unexpected failure: %+v", failed)
			}
			after, _ := server.State.PlayerCopy("player")
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("failed use mutated player:\nbefore=%+v\nafter=%+v", before, after)
			}
		})
	}
}

func TestEquipmentItemActionsReturnDirectAuthorityWithSeparateRefresh(t *testing.T) {
	server := newTestServer(t)
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 10, Y: 10})
	player.Inventory = []character.InventoryItem{{
		InstanceID: "axe-stack", ItemID: "training_axe", Quantity: 1,
	}}
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{"player": player}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendItemAction(t, conn, map[string]any{
		"requestId":       "equip",
		"action":          "equip",
		"inventoryItemId": "axe-stack",
		"equipmentSlot":   "main_hand",
	})
	readCharacterRefresh(t, conn)
	var equipped protocol.ItemActionSucceededMessage
	readJSON(t, conn, &equipped)
	if equipped.Payload.Action != world.ItemActionEquip ||
		equipped.Payload.EquipmentSlot != content.EquipmentSlotMainHand ||
		equipped.Payload.Summary.Equipment.MainHand != "training_axe" ||
		len(equipped.Payload.Summary.Inventory) != 0 {
		t.Fatalf("unexpected equip success: %+v", equipped)
	}

	sendItemAction(t, conn, map[string]any{
		"requestId":     "unequip",
		"action":        "unequip",
		"equipmentSlot": "main_hand",
	})
	readCharacterRefresh(t, conn)
	var unequipped protocol.ItemActionSucceededMessage
	readJSON(t, conn, &unequipped)
	if unequipped.Payload.Action != world.ItemActionUnequip ||
		unequipped.Payload.Summary.Equipment.MainHand != "" ||
		len(unequipped.Payload.Summary.Inventory) != 1 ||
		unequipped.Payload.Summary.Inventory[0].Definition.ItemID != "training_axe" {
		t.Fatalf("unexpected unequip success: %+v", unequipped)
	}
	assertNoItemActionMessage(t, conn)
}

func sendItemAction(t *testing.T, conn *websocket.Conn, payload any) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "perform_item_action", Payload: mustRaw(t, payload),
	}); err != nil {
		t.Fatal(err)
	}
}

func assertNoItemActionMessage(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	defer cancel()
	var message protocol.Message
	if err := wsjson.Read(ctx, conn, &message); err == nil {
		t.Fatalf("unexpected item action message: %+v", message)
	}
}
