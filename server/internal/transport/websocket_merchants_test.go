package transport

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestMerchantHandlersUseBoundPlayerAndReturnRequesterOnlyAuthority(t *testing.T) {
	saver := &recordingCharacterSaver{}
	server := newTestServer(t)
	installTestMerchant(server.State)
	configureTestPersistence(t, server, saver)
	requesterPlayer := validTransportPlayer("requester", world.ZoneRookGuard2, world.Position{X: 10, Y: 9})
	requesterPlayer.Coins = 2
	requesterPlayer.Inventory = []character.InventoryItem{{
		InstanceID: "loot-stack", ItemID: "cloth_boots", Quantity: 2,
	}}
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"requester": requesterPlayer,
		"observer":  validTransportPlayer("observer", world.ZoneRookGuard2, world.Position{X: 11, Y: 10}),
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	requester := dialAndEnter(t, httpServer.URL, "requester")
	defer requester.CloseNow()
	observer := dialAndEnter(t, httpServer.URL, "observer")
	defer observer.CloseNow()
	var joined protocol.PlayerStateMessage
	readJSON(t, requester, &joined)

	sendMerchantCommand(t, requester, "buy_from_merchant", map[string]any{
		"requestId": "buy-one", "placementId": testNPCPlacementID(content.NPCIDRookGuardShopKeeper),
		"itemId": "cloth_hood", "quantity": 2, "playerId": "observer", "unitPrice": 0,
	})
	var refresh protocol.Message
	readJSON(t, requester, &refresh)
	if refresh.Type != "character_refresh_required" {
		t.Fatalf("buy did not invalidate private summary: %+v", refresh)
	}
	var bought protocol.MerchantTradeSucceededMessage
	readJSON(t, requester, &bought)
	if bought.Payload.RequestID != "buy-one" || bought.Payload.Coins != 0 ||
		bought.Payload.Direction != protocol.MerchantTradeDirectionBuy ||
		bought.Payload.InventoryItemID != "" || bought.Payload.TotalPrice != 2 {
		t.Fatalf("unexpected buy: %+v", bought)
	}
	sendMerchantCommand(t, requester, "sell_to_merchant", map[string]any{
		"requestId": "sell-one", "placementId": testNPCPlacementID(content.NPCIDRookGuardShopKeeper),
		"inventoryItemId": "loot-stack", "quantity": 2, "playerId": "observer", "unitPrice": 999,
	})
	readJSON(t, requester, &refresh)
	if refresh.Type != "character_refresh_required" {
		t.Fatalf("sale did not invalidate private summary: %+v", refresh)
	}
	var sold protocol.MerchantTradeSucceededMessage
	readJSON(t, requester, &sold)
	if sold.Payload.Coins != 2 || sold.Payload.Direction != protocol.MerchantTradeDirectionSell ||
		sold.Payload.InventoryItemID != "loot-stack" || sold.Payload.ItemID != "cloth_boots" ||
		sold.Payload.TotalPrice != 2 {
		t.Fatalf("unexpected sale: %+v", sold)
	}
	assertNoMerchantMessage(t, observer)
	player, _ := server.State.PlayerCopy("requester")
	if player.Coins != 2 || len(player.Inventory) != 1 || player.Inventory[0].ItemID != "cloth_hood" {
		t.Fatalf("unexpected authoritative player: %+v", player)
	}
	saver.mu.Lock()
	defer saver.mu.Unlock()
	if len(saver.snapshots) != 0 {
		t.Fatalf("trade invoked persistence: %+v", saver.snapshots)
	}
}

func TestMerchantHandlersReturnDirectionalInvalidPayloadAndRevalidateRange(t *testing.T) {
	server := newTestServer(t)
	installTestMerchant(server.State)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player": validTransportPlayer("player", world.ZoneRookGuard2, world.Position{X: 10, Y: 9}),
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, "player")
	defer conn.CloseNow()

	sendMerchantCommand(t, conn, "buy_from_merchant", "not-an-object")
	var failed protocol.MerchantTradeFailedMessage
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "invalid_payload" || failed.Payload.RequestID != "" ||
		failed.Payload.Direction != protocol.MerchantTradeDirectionBuy {
		t.Fatalf("unexpected malformed failure: %+v", failed)
	}

	server.State.Lock()
	server.State.Players["player"].Coins = 1
	server.State.Players["player"].Position = world.Position{X: 14, Y: 14}
	before := *server.State.Players["player"]
	server.State.Unlock()
	sendMerchantCommand(t, conn, "buy_from_merchant", map[string]any{
		"requestId": "far", "placementId": testNPCPlacementID(content.NPCIDRookGuardShopKeeper),
		"itemId": "cloth_hood", "quantity": 1,
	})
	readJSON(t, conn, &failed)
	if failed.Payload.Reason != "out_of_range" {
		t.Fatalf("unexpected range failure: %+v", failed)
	}
	after, _ := server.State.PlayerCopy("player")
	if after.Coins != before.Coins || len(after.Inventory) != len(before.Inventory) {
		t.Fatalf("failed trade mutated player: before=%+v after=%+v", before, after)
	}
}

func installTestMerchant(state *world.State) {
	state.Lock()
	defer state.Unlock()
	placementID := testNPCPlacementID(content.NPCIDRookGuardShopKeeper)
	state.NPCs[placementID] = &world.RuntimeNPC{
		PlacementID: placementID,
		NPCID:       content.NPCIDRookGuardShopKeeper, ZoneID: world.ZoneRookGuard2,
		Position: world.Position{X: 10, Y: 10}, BodyRadius: .35,
	}
}

func sendMerchantCommand(t *testing.T, conn *websocket.Conn, messageType string, payload any) {
	t.Helper()
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: messageType, Payload: mustRaw(t, payload),
	}); err != nil {
		t.Fatal(err)
	}
}

func assertNoMerchantMessage(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	defer cancel()
	var message protocol.Message
	if err := wsjson.Read(ctx, conn, &message); err == nil {
		t.Fatalf("merchant result leaked to observer: %+v", message)
	}
}
