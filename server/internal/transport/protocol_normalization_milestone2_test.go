package transport

import (
	"context"
	"encoding/json"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestAcceptedMovementPublishesPublicStateOnlyToSameZoneObservers(t *testing.T) {
	state := world.NewState()
	mover := normalizedTestPlayer("mover", "zone_1", world.Position{X: 1, Y: 1})
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 8, Y: 8})
	outOfZone := normalizedTestPlayer("out", world.ZoneRookGuard2, world.Position{X: 8, Y: 8})
	state.AddOrUpdatePlayer(mover)
	state.AddOrUpdatePlayer(observer)
	state.AddOrUpdatePlayer(outOfZone)
	initialMoverRevision := mover.ReplicationVersion.Revision

	server := newTestServerWithState(t, state)
	moverClient := activeQueuedRouteClient(t, server, mover.PlayerID, mover.ZoneID)
	observerClient := activeQueuedRouteClient(t, server, observer.PlayerID, observer.ZoneID)
	outClient := activeQueuedRouteClient(t, server, outOfZone.PlayerID, outOfZone.ZoneID)

	payload, err := json.Marshal(protocol.PlayerPositionPayload{
		PlayerID: "spoofed",
		X:        2,
		Y:        2,
	})
	if err != nil {
		t.Fatal(err)
	}
	server.handlePlayerPosition(context.Background(), moverClient, payload)

	if got := queuedPayloads(t, moverClient); len(got) != 0 {
		t.Fatalf("mover received accepted-position echo: %s", got)
	}
	if got := queuedPayloads(t, outClient); len(got) != 0 {
		t.Fatalf("out-of-zone route received movement: %s", got)
	}
	got := queuedPayloads(t, observerClient)
	if len(got) != 1 {
		t.Fatalf("observer messages = %d, want 1", len(got))
	}
	var message protocol.PlayerStateMessage
	if err := json.Unmarshal(got[0], &message); err != nil {
		t.Fatal(err)
	}
	if message.Type != "player_state" ||
		message.Payload.PlayerID != mover.PlayerID ||
		message.Payload.Position != (world.Position{X: 2, Y: 2}) ||
		message.Payload.Revision <= initialMoverRevision {
		t.Fatalf("observer movement message = %+v", message)
	}
	encoded := string(got[0])
	for _, forbidden := range []string{
		"currentHp", "currentMana", "stats", "skills", "equipment", "activeEffects",
	} {
		if jsonContainsField(encoded, forbidden) {
			t.Fatalf("public movement exposed %q: %s", forbidden, encoded)
		}
	}
}

func TestRejectedMovementSendsOnlyNarrowDirectCorrection(t *testing.T) {
	state := world.NewState()
	player := normalizedTestPlayer("mover", "zone_1", world.Position{X: 1, Y: 1})
	state.AddOrUpdatePlayer(player)
	server := newTestServerWithState(t, state)
	client := activeQueuedRouteClient(t, server, player.PlayerID, player.ZoneID)

	payload, _ := json.Marshal(protocol.PlayerPositionPayload{
		PlayerID: player.PlayerID,
		X:        -100,
		Y:        -100,
	})
	server.handlePlayerPosition(context.Background(), client, payload)

	got := queuedPayloads(t, client)
	if len(got) != 1 {
		t.Fatalf("correction messages = %d, want 1", len(got))
	}
	var message protocol.PlayerPositionCorrectionMessage
	if err := json.Unmarshal(got[0], &message); err != nil {
		t.Fatal(err)
	}
	if message.Type != "player_position_correction" ||
		message.Payload.PlayerID != player.PlayerID ||
		message.Payload.X != 1 ||
		message.Payload.Y != 1 {
		t.Fatalf("correction = %+v", message)
	}
	var fields map[string]any
	if err := json.Unmarshal(got[0], &fields); err != nil {
		t.Fatal(err)
	}
	payloadFields := fields["payload"].(map[string]any)
	if len(payloadFields) != 4 {
		t.Fatalf("correction fields = %v", payloadFields)
	}
}

func TestZoneTransitionSharesOneSnapshotAndArrivalRevision(t *testing.T) {
	state := world.NewState()
	mover := normalizedTestPlayer(
		"mover",
		world.ZoneRookGuard1,
		world.Position{X: 6, Y: 4},
	)
	newObserver := normalizedTestPlayer(
		"new-observer",
		world.ZoneRookGuard2,
		world.Position{X: 2, Y: 2},
	)
	state.AddOrUpdatePlayer(mover)
	state.AddOrUpdatePlayer(newObserver)
	server := newTestServerWithState(t, state)
	moverClient := activeQueuedRouteClient(t, server, mover.PlayerID, mover.ZoneID)
	newObserverClient := activeQueuedRouteClient(
		t,
		server,
		newObserver.PlayerID,
		newObserver.ZoneID,
	)

	if err := server.handleAdvanceRookGuardStage(
		context.Background(),
		moverClient,
	); err != nil {
		t.Fatal(err)
	}

	moverFrames := queuedPayloads(t, moverClient)
	newFrames := queuedPayloads(t, newObserverClient)
	if len(moverFrames) != 1 || len(newFrames) != 1 {
		t.Fatalf(
			"transition frames mover=%d new=%d",
			len(moverFrames),
			len(newFrames),
		)
	}
	var snapshot protocol.WorldSnapshotMessage
	var arrival protocol.PlayerStateMessage
	if err := json.Unmarshal(moverFrames[0], &snapshot); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(newFrames[0], &arrival); err != nil {
		t.Fatal(err)
	}
	revision := snapshot.Payload.Player.Revision
	if revision <= 0 ||
		arrival.Payload.Revision != revision ||
		snapshot.Payload.Player.ZoneID != world.ZoneRookGuard2 ||
		arrival.Payload.ZoneID != world.ZoneRookGuard2 {
		t.Fatalf(
			"transition revisions diverged: snapshot=%+v arrival=%+v",
			snapshot,
			arrival,
		)
	}
}

func TestLootRemovalStaysInExactContainerZone(t *testing.T) {
	state := world.NewState()
	player := normalizedTestPlayer("picker", "zone_1", world.Position{X: 1, Y: 1})
	observer := normalizedTestPlayer("observer", "zone_1", world.Position{X: 8, Y: 8})
	outOfZone := normalizedTestPlayer("out", world.ZoneRookGuard2, world.Position{X: 8, Y: 8})
	state.AddOrUpdatePlayer(player)
	state.AddOrUpdatePlayer(observer)
	state.AddOrUpdatePlayer(outOfZone)
	server := newTestServerWithState(t, state)
	item := server.Content.Items().All()[0]
	state.LootContainers["loot"] = &world.LootContainer{
		ContainerID: "loot",
		ZoneID:      "zone_1",
		Position:    world.Position{X: 1, Y: 1},
		Items: []world.LootItemInstance{{
			InstanceID: "loot-item",
			ItemID:     item.ItemID,
			Quantity:   1,
			Definition: item,
		}},
	}
	pickerClient := activeQueuedRouteClient(t, server, player.PlayerID, player.ZoneID)
	observerClient := activeQueuedRouteClient(t, server, observer.PlayerID, observer.ZoneID)
	outClient := activeQueuedRouteClient(t, server, outOfZone.PlayerID, outOfZone.ZoneID)

	payload, _ := json.Marshal(protocol.PickupLootPayload{
		PlayerID:    "spoofed",
		ContainerID: "loot",
		PickupAll:   true,
	})
	server.handlePickupLoot(context.Background(), pickerClient, payload)

	pickerMessages := queuedPayloads(t, pickerClient)
	observerMessages := queuedPayloads(t, observerClient)
	if len(pickerMessages) != 2 || len(observerMessages) != 1 {
		t.Fatalf(
			"loot delivery picker=%d observer=%d, want picker removal+refresh and observer removal",
			len(pickerMessages),
			len(observerMessages),
		)
	}
	for _, encoded := range [][]byte{pickerMessages[0], observerMessages[0]} {
		var message protocol.LootContainerRemovedMessage
		if err := json.Unmarshal(encoded, &message); err != nil {
			t.Fatal(err)
		}
		if message.Payload.ContainerID != "loot" ||
			message.Payload.ZoneID != "zone_1" ||
			message.Payload.Revision <= 0 {
			t.Fatalf("loot removal = %+v", message)
		}
	}
	var refresh protocol.Message
	if err := json.Unmarshal(pickerMessages[1], &refresh); err != nil {
		t.Fatal(err)
	}
	if refresh.Type != "character_refresh_required" {
		t.Fatalf("picker private refresh = %+v", refresh)
	}
	if got := queuedPayloads(t, outClient); len(got) != 0 {
		t.Fatalf("out-of-zone route received loot removal: %s", got)
	}
}

func TestOutOfMutationOrderEnqueueRetainsWorldAssignedRevisions(t *testing.T) {
	state := world.NewState()
	player := normalizedTestPlayer("player", "zone_1", world.Position{X: 1, Y: 1})
	state.AddOrUpdatePlayer(player)
	server := newTestServerWithState(t, state)
	client := activeQueuedRouteClient(t, server, player.PlayerID, player.ZoneID)

	earlier := state.UpdatePlayerPosition(
		player.PlayerID,
		world.Position{X: 2, Y: 1},
		world.PlayerPositionValidationOptions{},
		server.Content,
	)
	later := state.UpdatePlayerPosition(
		player.PlayerID,
		world.Position{X: 3, Y: 1},
		world.PlayerPositionValidationOptions{},
		server.Content,
	)
	if !earlier.Accepted || !later.Accepted ||
		earlier.RealtimeFacts.Player.ReplicationVersion.Revision >=
			later.RealtimeFacts.Player.ReplicationVersion.Revision {
		t.Fatalf("mutation versions are not ordered: earlier=%+v later=%+v", earlier, later)
	}

	server.enqueueJSONToPlayerAlreadyHeld(
		player.PlayerID,
		protocol.BuildSelfPlayerStateMessage(later.RealtimeFacts),
	)
	server.enqueueJSONToPlayerAlreadyHeld(
		player.PlayerID,
		protocol.BuildSelfPlayerStateMessage(earlier.RealtimeFacts),
	)

	frames := queuedPayloads(t, client)
	if len(frames) != 2 {
		t.Fatalf("queued frames = %d, want 2", len(frames))
	}
	var first, second protocol.SelfPlayerStateMessage
	if err := json.Unmarshal(frames[0], &first); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(frames[1], &second); err != nil {
		t.Fatal(err)
	}
	if first.Payload.Revision != later.RealtimeFacts.Player.ReplicationVersion.Revision ||
		second.Payload.Revision != earlier.RealtimeFacts.Player.ReplicationVersion.Revision ||
		first.Payload.Revision <= second.Payload.Revision {
		t.Fatalf("reverse enqueue lost mutation identity: first=%+v second=%+v", first, second)
	}
}

func activeQueuedRouteClient(
	t *testing.T,
	server *Server,
	playerID string,
	zoneID string,
) *Client {
	client := registerQueuedRouteClient(t, server, playerID, routeTestOutboxLimits())
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = zoneID
	client.routeGeneration = 1
	server.clientsMu.Unlock()
	return client
}

func normalizedTestPlayer(
	playerID string,
	zoneID string,
	position world.Position,
) *world.RuntimePlayer {
	stats := character.NewBasePlayerStats()
	return &world.RuntimePlayer{
		PlayerID:       playerID,
		Name:           playerID,
		ZoneID:         zoneID,
		Position:       position,
		CharacterLevel: character.NewProgress(1, 100),
		Stats:          stats,
		CurrentHP:      stats.MaxHP,
		CurrentMana:    stats.MaxMana,
	}
}

func jsonContainsField(encoded string, field string) bool {
	return len(encoded) > 0 && containsJSONField(encoded, `"`+field+`"`)
}

func containsJSONField(encoded string, field string) bool {
	for index := 0; index+len(field) <= len(encoded); index++ {
		if encoded[index:index+len(field)] == field {
			return true
		}
	}
	return false
}
