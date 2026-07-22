package transport

import (
	"context"
	"encoding/json"
	"testing"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestTrySetClientPlayerIDRejectsDuplicateActiveSession(t *testing.T) {
	server := newTestServer(t)
	firstClient := &Client{}
	secondClient := &Client{}

	if !server.TrySetClientPlayerID(firstClient, "player-1") {
		t.Fatal("expected first session to be reserved")
	}
	if server.TrySetClientPlayerID(secondClient, "player-1") {
		t.Fatal("expected duplicate session to be rejected")
	}
	if secondClient.PlayerID != "" {
		t.Fatalf("expected rejected client to remain unbound, got %q", secondClient.PlayerID)
	}

	playerID, wasActive := server.UnregisterClient(firstClient)
	if !wasActive {
		t.Fatal("expected first session to unregister as active")
	}
	if playerID != "player-1" {
		t.Fatalf("expected unregistered player-1, got %q", playerID)
	}
	if !server.TrySetClientPlayerID(secondClient, "player-1") {
		t.Fatal("expected player id to be available after unregister")
	}
}

func TestHandlePlayerPositionUsesBoundClientPlayerID(t *testing.T) {
	state := world.NewState()
	state.AddOrUpdatePlayer(testRuntimePlayer("player-1", world.Position{X: 1, Y: 1}))
	state.AddOrUpdatePlayer(testRuntimePlayer("player-2", world.Position{X: 5, Y: 5}))

	server := newTestServerWithState(t, state)
	client := &Client{PlayerID: "player-1"}
	payload, err := json.Marshal(protocol.PlayerPositionPayload{
		PlayerID: "player-2",
		X:        2,
		Y:        2,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	server.handlePlayerPosition(context.Background(), client, payload)

	firstPlayer, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player-1 to exist")
	}
	if firstPlayer.Position != (world.Position{X: 2, Y: 2}) {
		t.Fatalf("expected bound player to move, got %+v", firstPlayer.Position)
	}

	secondPlayer, ok := state.PlayerCopy("player-2")
	if !ok {
		t.Fatal("expected player-2 to exist")
	}
	if secondPlayer.Position != (world.Position{X: 5, Y: 5}) {
		t.Fatalf("expected spoofed player to remain still, got %+v", secondPlayer.Position)
	}
}

func TestVisiblePlayerCopiesInZoneHidesRookGuardZone1Players(t *testing.T) {
	state := world.NewState()
	firstPlayer := testRuntimePlayer("player-1", world.Position{X: 1, Y: 1})
	firstPlayer.ZoneID = world.ZoneRookGuard1
	secondPlayer := testRuntimePlayer("player-2", world.Position{X: 2, Y: 1})
	secondPlayer.ZoneID = world.ZoneRookGuard1
	state.AddOrUpdatePlayer(firstPlayer)
	state.AddOrUpdatePlayer(secondPlayer)

	server := newTestServerWithState(t, state)
	players := server.visiblePlayerCopiesInZone(world.ZoneRookGuard1, "player-1")
	if len(players) != 0 {
		t.Fatalf("expected no visible RookGuard players, got %d", len(players))
	}
}

func TestVisiblePlayerCopiesInZoneShowsOtherPlayersInOnlineZones(t *testing.T) {
	state := world.NewState()
	state.AddOrUpdatePlayer(testRuntimePlayer("player-1", world.Position{X: 1, Y: 1}))
	state.AddOrUpdatePlayer(testRuntimePlayer("player-2", world.Position{X: 2, Y: 1}))

	server := newTestServerWithState(t, state)
	players := server.visiblePlayerCopiesInZone("zone_1", "player-1")
	if len(players) != 1 {
		t.Fatalf("expected one visible online-zone player, got %d", len(players))
	}
	if players[0].PlayerID != "player-2" {
		t.Fatalf("expected player-2 to be visible, got %q", players[0].PlayerID)
	}
}

func TestVisiblePlayerCopiesInZoneShowsOtherPlayersInRookGuardZone2(t *testing.T) {
	state := world.NewState()
	firstPlayer := testRuntimePlayer("player-1", world.Position{X: 1, Y: 1})
	firstPlayer.ZoneID = world.ZoneRookGuard2
	secondPlayer := testRuntimePlayer("player-2", world.Position{X: 2, Y: 1})
	secondPlayer.ZoneID = world.ZoneRookGuard2
	state.AddOrUpdatePlayer(firstPlayer)
	state.AddOrUpdatePlayer(secondPlayer)

	server := newTestServerWithState(t, state)
	players := server.visiblePlayerCopiesInZone(world.ZoneRookGuard2, "player-1")
	if len(players) != 1 {
		t.Fatalf("expected one visible RookGuard stage 2 player, got %d", len(players))
	}
	if players[0].PlayerID != "player-2" {
		t.Fatalf("expected player-2 to be visible, got %q", players[0].PlayerID)
	}
}

func testRuntimePlayer(playerID string, position world.Position) *world.RuntimePlayer {
	return &world.RuntimePlayer{
		PlayerID:  playerID,
		Name:      playerID,
		ZoneID:    "zone_1",
		Position:  position,
		CurrentHP: 100,
	}
}
