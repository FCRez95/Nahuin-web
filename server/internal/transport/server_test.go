package transport

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestNewServerUsesDefaultDeliveryConfigWithoutReadingEnvironment(t *testing.T) {
	t.Setenv(envOutboxMaxEntries, "not-a-number")
	t.Setenv(envWriteTimeout, "not-a-duration")

	server := NewServer(newTestWorldState(t), installedTestRegistry(t))

	want := DefaultDeliveryConfig()
	if server.deliveryConfig != want {
		t.Fatalf(
			"deliveryConfig = %#v, want defaults %#v",
			server.deliveryConfig,
			want,
		)
	}
}

func TestNewServerWithDeliveryConfigStoresExplicitConfigurationAndDependencies(t *testing.T) {
	state := newTestWorldState(t)
	registry, err := testRegistry()
	if err != nil {
		t.Fatalf("construct test content registry: %v", err)
	}
	config := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    17,
			MaxBytes:      4096,
			MaxFrameBytes: 1024,
			MaxAge:        3 * time.Second,
		},
		Writer: WriterConfig{
			WriteTimeout: 750 * time.Millisecond,
		},
	}
	config = normalizeDeliveryConfig(config)

	server, err := NewServerWithDeliveryConfig(state, config, registry)
	if err != nil {
		t.Fatalf("NewServerWithDeliveryConfig() returned error: %v", err)
	}

	if server.State != state {
		t.Fatal("Server.State does not reference the supplied world state")
	}
	if server.Content != registry {
		t.Fatal("Server.Content does not reference the supplied registry")
	}
	if server.deliveryConfig != config {
		t.Fatalf(
			"deliveryConfig = %#v, want explicit config %#v",
			server.deliveryConfig,
			config,
		)
	}
	if server.clients == nil {
		t.Fatal("clients map is nil")
	}
	if server.playerClients == nil {
		t.Fatal("playerClients map is nil")
	}
}

func TestNewServerWithDeliveryConfigRejectsNilRegistry(t *testing.T) {
	state := world.NewState()
	server, err := NewServerWithDeliveryConfig(
		state,
		DefaultDeliveryConfig(),
		nil,
	)
	if err == nil || server != nil {
		t.Fatalf("nil registry returned server=%#v error=%v", server, err)
	}
	if len(state.NPCCopies()) != 0 {
		t.Fatal("nil registry mutated the supplied world state")
	}
}

func TestNewServerWithDeliveryConfigRejectsUninitializedNPCPlacements(
	t *testing.T,
) {
	state := world.NewState()
	server, err := NewServerWithDeliveryConfig(
		state,
		DefaultDeliveryConfig(),
		installedTestRegistry(t),
	)
	if err == nil || server != nil {
		t.Fatalf(
			"uninitialized NPC state returned server=%#v error=%v",
			server,
			err,
		)
	}
	if state.NPCsInitialized() {
		t.Fatal("server construction initialized NPCs implicitly")
	}
}

func TestNewServerWithDeliveryConfigAcceptsExplicitEmptyNPCInstallation(
	t *testing.T,
) {
	state := world.NewState()
	registry := installedTestRegistry(t)
	if err := state.InitializeNPCs(nil, registry); err != nil {
		t.Fatal(err)
	}
	server, err := NewServerWithDeliveryConfig(
		state,
		DefaultDeliveryConfig(),
		registry,
	)
	if err != nil || server == nil {
		t.Fatalf("explicit empty NPC state returned server=%#v error=%v", server, err)
	}
}

func TestNewServerWithDeliveryConfigRejectsInvalidConfigurationBeforeStateMutation(
	t *testing.T,
) {
	tests := []struct {
		name    string
		change  func(*DeliveryConfig)
		wantErr error
	}{
		{
			name: "invalid outbox limits",
			change: func(config *DeliveryConfig) {
				config.Outbox.MaxEntries = 0
			},
			wantErr: ErrMaxEntriesTooSmall,
		},
		{
			name: "invalid writer timeout",
			change: func(config *DeliveryConfig) {
				config.Writer.WriteTimeout = 0
			},
			wantErr: ErrWriteTimeoutTooSmall,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			state := world.NewState()
			config := DefaultDeliveryConfig()
			test.change(&config)

			server, err := NewServerWithDeliveryConfig(
				state,
				config,
				installedTestRegistry(t),
			)
			if server != nil {
				t.Fatalf(
					"NewServerWithDeliveryConfig() = %#v, want nil after validation failure",
					server,
				)
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf(
					"NewServerWithDeliveryConfig() error = %v, want %v",
					err,
					test.wantErr,
				)
			}
			if len(state.NPCCopies()) != 0 {
				t.Fatal("invalid configuration mutated the supplied world state")
			}
		})
	}
}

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
