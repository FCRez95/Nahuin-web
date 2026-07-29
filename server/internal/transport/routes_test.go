package transport

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
)

func TestClientRouteBootstrapAdmitsSnapshotBeforeBufferedFrames(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())

	generation, ok := server.beginClientRouteBootstrap(client, "zone_1")
	if !ok {
		t.Fatal("failed to begin route bootstrap")
	}
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "loot_container_spawned"})
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "player_joined"})

	if stats := client.outbox.Stats(); stats.entries != 0 {
		t.Fatalf("bootstrapping outbox entries = %d, want 0", stats.entries)
	}
	if stats := client.bootstrapOutbox.Stats(); stats.entries != 2 {
		t.Fatalf("bootstrap entries = %d, want 2", stats.entries)
	}

	if err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("zone_1"),
	); err != nil {
		t.Fatal(err)
	}

	types := queuedMessageTypes(t, client)
	if len(types) != 3 ||
		types[0] != "world_snapshot" ||
		types[1] != "loot_container_spawned" ||
		types[2] != "player_joined" {
		t.Fatalf("admitted message order = %v", types)
	}
	server.clientsMu.RLock()
	state := client.routeState
	bootstrapOutbox := client.bootstrapOutbox
	server.clientsMu.RUnlock()
	if state != clientRouteActive || bootstrapOutbox != nil {
		t.Fatalf(
			"route state=%v bootstrap=%p",
			state,
			bootstrapOutbox,
		)
	}
}

func TestSnapshotCutBlocksPublisherThenBuffersItsPostCutFrame(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())
	published := make(chan struct{})

	server.routePublicationMu.Lock()
	go func() {
		server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "after_cut"})
		close(published)
	}()
	select {
	case <-published:
		t.Fatal("publisher crossed an exclusive snapshot cut")
	case <-time.After(20 * time.Millisecond):
	}
	generation, ok := server.beginClientRouteBootstrap(client, "zone_1")
	server.routePublicationMu.Unlock()
	if !ok {
		t.Fatal("failed to publish bootstrapping route at the cut")
	}
	select {
	case <-published:
	case <-time.After(time.Second):
		t.Fatal("publisher did not resume after snapshot cut")
	}

	if err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("zone_1"),
	); err != nil {
		t.Fatal(err)
	}
	if got := queuedMessageTypes(t, client); len(got) != 2 ||
		got[0] != "world_snapshot" || got[1] != "after_cut" {
		t.Fatalf("snapshot cut order = %v", got)
	}
}

func TestInactiveBoundClientReceivesDirectButNoGameplayTraffic(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())

	if err := server.EnqueueJSON(client, protocol.Message{Type: "welcome"}); err != nil {
		t.Fatal(err)
	}
	server.BroadcastJSON(protocol.Message{Type: "monster_state"})
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "player_joined"})
	server.EnqueueJSONToPlayer("player", protocol.Message{Type: "character_level_up"})

	if got := queuedMessageTypes(t, client); len(got) != 1 || got[0] != "welcome" {
		t.Fatalf("inactive route messages = %v, want direct welcome only", got)
	}
	if client.bootstrapOutbox != nil {
		t.Fatal("inactive route retained a bootstrap outbox")
	}
}

func TestClientRouteAggregateBudgetCoversDirectAndBootstrapFrames(t *testing.T) {
	limits := OutboxLimits{
		MaxEntries:    3,
		MaxBytes:      1024,
		MaxFrameBytes: 512,
		MaxAge:        time.Minute,
	}
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", limits)
	other := registerQueuedRouteClient(t, server, "other", limits)
	if _, ok := server.beginClientRouteBootstrap(client, "zone_1"); !ok {
		t.Fatal("failed to begin bootstrap")
	}
	if err := server.EnqueueJSON(client, protocol.Message{Type: "welcome"}); err != nil {
		t.Fatal(err)
	}
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "one"})
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "two"})
	if entries, _ := client.pendingBudgetSnapshot(); entries != 3 {
		t.Fatalf("aggregate entries = %d, want 3", entries)
	}

	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "overflow"})
	if stats := client.outbox.Stats(); stats.state != outboxAborted {
		t.Fatalf("overflow outbox state = %v, want aborted", stats.state)
	}
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 || bytes != 0 {
		t.Fatalf("released aggregate budget = (%d,%d), want zero", entries, bytes)
	}
	server.clientsMu.RLock()
	state := client.routeState
	server.clientsMu.RUnlock()
	if state != clientRouteInactive {
		t.Fatalf("overflow route state = %v, want inactive", state)
	}

	if err := server.EnqueueJSON(other, protocol.Message{Type: "independent"}); err != nil {
		t.Fatalf("other connection lost independent allowance: %v", err)
	}
}

func TestBootstrapTransferPreservesReservationAndOriginalAdmissionTime(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())
	generation, ok := server.beginClientRouteBootstrap(client, "zone_1")
	if !ok {
		t.Fatal("failed to begin bootstrap")
	}
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "after_cut"})

	server.clientsMu.RLock()
	bootstrapOutbox := client.bootstrapOutbox
	server.clientsMu.RUnlock()
	bootstrapOutbox.mu.Lock()
	original := bootstrapOutbox.slots[bootstrapOutbox.head]
	bootstrapOutbox.mu.Unlock()
	if entries, _ := client.pendingBudgetSnapshot(); entries != 1 {
		t.Fatalf("pre-transfer entries = %d, want 1", entries)
	}
	if err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("zone_1"),
	); err != nil {
		t.Fatal(err)
	}
	if entries, _ := client.pendingBudgetSnapshot(); entries != 2 {
		t.Fatalf("post-transfer entries = %d, want snapshot + buffered frame", entries)
	}
	client.outbox.mu.Lock()
	transferred := client.outbox.slots[(client.outbox.head+1)%len(client.outbox.slots)]
	client.outbox.mu.Unlock()
	if transferred.reservation != original.reservation ||
		!transferred.admittedAt.Equal(original.admittedAt) {
		t.Fatal("bootstrap transfer changed reservation ownership or admission time")
	}
}

func TestExpiredBootstrapTransferNeverActivatesAndReleasesBudget(t *testing.T) {
	limits := routeTestOutboxLimits()
	limits.MaxAge = time.Second
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", limits)
	generation, ok := server.beginClientRouteBootstrap(client, "zone_1")
	if !ok {
		t.Fatal("failed to begin bootstrap")
	}
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "expired"})
	server.clientsMu.Lock()
	bootstrapOutbox := client.bootstrapOutbox
	server.clientsMu.Unlock()
	bootstrapOutbox.mu.Lock()
	bootstrapOutbox.slots[bootstrapOutbox.head].admittedAt = time.Now().Add(
		-2 * limits.MaxAge,
	)
	bootstrapOutbox.slots[bootstrapOutbox.head].enqueuedAt =
		bootstrapOutbox.slots[bootstrapOutbox.head].admittedAt
	bootstrapOutbox.mu.Unlock()

	err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("zone_1"),
	)
	if !errors.Is(err, ErrOutboxTooOld) {
		t.Fatalf("expired transfer error = %v, want ErrOutboxTooOld", err)
	}
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 || bytes != 0 {
		t.Fatalf("expired transfer budget = (%d,%d), want zero", entries, bytes)
	}
	server.clientsMu.RLock()
	state := client.routeState
	server.clientsMu.RUnlock()
	if state != clientRouteInactive {
		t.Fatalf("expired transfer route state = %v, want inactive", state)
	}
}

func TestRejectedTransitionRestoreKeepsAdvancedGeneration(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = "zone_1"
	client.routeGeneration = 7
	server.clientsMu.Unlock()

	route, ok := server.suspendClientRoute(client)
	if !ok || route.suspensionGeneration != 8 {
		t.Fatalf("suspension = %+v ok=%t", route, ok)
	}
	if !server.restoreClientRoute(client, route) {
		t.Fatal("failed to restore rejected transition")
	}
	server.clientsMu.RLock()
	state, zone, generation := client.routeState, client.routeZoneID, client.routeGeneration
	server.clientsMu.RUnlock()
	if state != clientRouteActive || zone != "zone_1" || generation != 8 {
		t.Fatalf("restored route=(%v,%q,%d)", state, zone, generation)
	}
	if server.restoreClientRoute(client, route) {
		t.Fatal("stale restoration token matched an active route")
	}
}

func TestSuccessfulTransitionExcludesOldZoneAndBuffersNewZoneBehindSnapshot(
	t *testing.T,
) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = "old-zone"
	client.routeGeneration = 3
	server.clientsMu.Unlock()

	server.routePublicationMu.Lock()
	route, ok := server.suspendClientRoute(client)
	if !ok {
		t.Fatal("failed to suspend old route")
	}
	server.broadcastJSONToZoneAlreadyHeld(
		"old-zone",
		protocol.Message{Type: "old_zone_frame"},
	)
	generation, ok := server.beginClientRouteBootstrap(client, "new-zone")
	if !ok {
		t.Fatal("failed to begin new-zone bootstrap")
	}
	server.broadcastJSONToZoneAlreadyHeld(
		"new-zone",
		protocol.Message{Type: "new_zone_frame"},
	)
	server.routePublicationMu.Unlock()

	if generation <= route.suspensionGeneration {
		t.Fatalf(
			"bootstrap generation=%d did not advance past suspension=%d",
			generation,
			route.suspensionGeneration,
		)
	}
	if err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("new-zone"),
	); err != nil {
		t.Fatal(err)
	}
	if got := queuedMessageTypes(t, client); len(got) != 2 ||
		got[0] != "world_snapshot" || got[1] != "new_zone_frame" {
		t.Fatalf("transition frame order = %v", got)
	}
}

func TestSemanticBootstrapCoalescesAndTransfersBehindSnapshot(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(
		t,
		server,
		"player",
		DefaultDeliveryConfig().Outbox,
	)
	generation, ok := server.beginClientRouteBootstrap(client, "zone_1")
	if !ok {
		t.Fatal("failed to begin semantic bootstrap")
	}

	server.BroadcastJSONToZone(
		"zone_1",
		testMonsterStateMessage(testMonsterState("monster", "zone_1", 101)),
	)
	bootstrap := client.bootstrapOutbox
	monsterKey := deliveryKey{
		Scope: deliveryScope{
			RouteGeneration: generation,
			ZoneID:          "zone_1",
		},
		Kind: deliveryMonster,
		ID:   "monster",
	}
	bootstrap.mu.Lock()
	first := *bootstrap.latest[monsterKey]
	bootstrap.mu.Unlock()

	server.BroadcastJSONToZone(
		"zone_1",
		testMonsterStateMessage(testMonsterState("monster", "zone_1", 102)),
	)
	server.EnqueueJSONToPlayer(
		"player",
		protocol.BuildCharacterRefreshRequiredMessage(),
	)

	bootstrap.mu.Lock()
	replaced := *bootstrap.latest[monsterKey]
	bootstrapEntries := bootstrap.totalEntriesLocked()
	bootstrap.mu.Unlock()
	if bootstrapEntries != 2 {
		t.Fatalf(
			"bootstrap entries = %d, want one monster and one refresh",
			bootstrapEntries,
		)
	}
	if replaced.Revision != 102 ||
		replaced.Reservation != first.Reservation ||
		!replaced.FirstPendingAt.Equal(first.FirstPendingAt) {
		t.Fatalf(
			"bootstrap replacement = revision %d reservation %p age %v; first reservation %p age %v",
			replaced.Revision,
			replaced.Reservation,
			replaced.FirstPendingAt,
			first.Reservation,
			first.FirstPendingAt,
		)
	}

	if err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("zone_1"),
	); err != nil {
		t.Fatal(err)
	}
	client.outbox.mu.Lock()
	transferred := *client.outbox.latest[monsterKey]
	client.outbox.schedulerCursor = 2
	client.outbox.mu.Unlock()
	if transferred.Revision != 102 ||
		transferred.Reservation != first.Reservation ||
		!transferred.FirstPendingAt.Equal(first.FirstPendingAt) {
		t.Fatal("semantic bootstrap transfer changed retained monster ownership")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	snapshotSelection, err := client.outbox.DequeueSelection(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedMessageType(t, snapshotSelection); got != "world_snapshot" {
		t.Fatalf(
			"state-biased scheduler selected %q before snapshot",
			got,
		)
	}
	snapshotSelection.complete()

	seen := make(map[string][]byte)
	for range 2 {
		selection, err := client.outbox.DequeueSelection(ctx)
		if err != nil {
			t.Fatal(err)
		}
		payload := selectedPayload(t, selection)
		seen[selectedMessageType(t, selection)] = payload
		selection.complete()
	}
	if _, ok := seen["character_refresh_required"]; !ok {
		t.Fatal("initial-bootstrap character refresh did not survive snapshot")
	}
	monsterPayload, ok := seen["monster_state"]
	if !ok {
		t.Fatal("transferred monster state was not selected after snapshot")
	}
	var monsterMessage protocol.MonsterStateMessage
	if err := json.Unmarshal(monsterPayload, &monsterMessage); err != nil {
		t.Fatal(err)
	}
	if len(monsterMessage.Payload.Monsters) != 1 ||
		monsterMessage.Payload.Monsters[0].Revision != 102 {
		t.Fatalf(
			"transferred monster payload = %#v, want only revision 102",
			monsterMessage.Payload.Monsters,
		)
	}
}

func TestTransitionPurgesOldReplaceableButPreservesPrivateRefreshAndOrdered(
	t *testing.T,
) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(
		t,
		server,
		"player",
		DefaultDeliveryConfig().Outbox,
	)
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = "old-zone"
	client.routeGeneration = 3
	server.clientsMu.Unlock()

	server.BroadcastJSONToZone(
		"old-zone",
		testMonsterStateMessage(testMonsterState("old", "old-zone", 10)),
	)
	server.BroadcastJSONToZone(
		"old-zone",
		protocol.AttackResultMessage{Type: "attack_result"},
	)
	server.EnqueueJSONToPlayer(
		"player",
		protocol.BuildCharacterRefreshRequiredMessage(),
	)
	server.BroadcastJSONToZone(
		"old-zone",
		protocol.Message{Type: "old_ordered"},
	)

	route, ok := server.suspendClientRoute(client)
	if !ok {
		t.Fatal("failed to suspend old route")
	}
	generation, ok := server.beginClientRouteBootstrap(client, "new-zone")
	if !ok {
		t.Fatal("failed to begin replacement route")
	}
	if generation <= route.suspensionGeneration {
		t.Fatalf(
			"replacement generation %d did not follow %d",
			generation,
			route.suspensionGeneration,
		)
	}
	server.BroadcastJSONToZone(
		"new-zone",
		testMonsterStateMessage(testMonsterState("new", "new-zone", 20)),
	)

	if err := server.admitSnapshotDrainBootstrapAndActivate(
		client,
		generation,
		emptyWorldSnapshot("new-zone"),
	); err != nil {
		t.Fatal(err)
	}

	client.outbox.mu.Lock()
	latestKinds := make(map[deliveryEntityKind][]string)
	for key := range client.outbox.latest {
		latestKinds[key.Kind] = append(latestKinds[key.Kind], key.ID)
	}
	ephemeralCount := len(client.outbox.ephemeral)
	client.outbox.mu.Unlock()
	if !reflect.DeepEqual(
		latestKinds,
		map[deliveryEntityKind][]string{
			deliveryCharacterSummary: {"player"},
			deliveryMonster:          {"new"},
		},
	) {
		t.Fatalf("post-transition latest keys = %#v", latestKinds)
	}
	if ephemeralCount != 0 {
		t.Fatalf(
			"post-transition ephemeral entries = %d, want old cue purged",
			ephemeralCount,
		)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	sawOldOrdered := false
	sawSnapshot := false
	for !sawSnapshot {
		selection, err := client.outbox.DequeueSelection(ctx)
		if err != nil {
			t.Fatal(err)
		}
		got := selectedMessageType(t, selection)
		switch got {
		case "old_ordered":
			sawOldOrdered = true
		case "character_refresh_required":
		case "world_snapshot":
			sawSnapshot = true
		case "monster_state":
			t.Fatal("new-route monster state crossed the snapshot barrier")
		default:
			t.Fatalf("unexpected transition selection %q", got)
		}
		selection.complete()
	}
	if !sawOldOrdered {
		t.Fatal("old ordered work did not remain before the snapshot")
	}

	selection, err := client.outbox.DequeueSelection(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedMessageType(t, selection); got != "monster_state" {
		t.Fatalf("first post-snapshot transition selection = %q", got)
	}
	selection.complete()
}

func TestUnregisterReleasesBootstrapReservations(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(t, server, "player", routeTestOutboxLimits())
	if _, ok := server.beginClientRouteBootstrap(client, "zone_1"); !ok {
		t.Fatal("failed to begin bootstrap")
	}
	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "buffered"})
	if entries, _ := client.pendingBudgetSnapshot(); entries != 1 {
		t.Fatalf("precondition entries = %d", entries)
	}

	server.UnregisterClient(client)
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 || bytes != 0 {
		t.Fatalf("unregister budget = (%d,%d), want zero", entries, bytes)
	}
}

func TestStopClientReaderCancelsOnlyReaderContext(t *testing.T) {
	server := newTestServer(t)
	client := &Client{}
	sessionCtx, cancelSession := context.WithCancel(context.Background())
	defer cancelSession()
	readerCtx, cancelReader := context.WithCancel(sessionCtx)
	server.setClientReaderCancel(client, cancelReader)

	server.stopClientReader(client)
	select {
	case <-readerCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("reader context was not cancelled")
	}
	select {
	case <-sessionCtx.Done():
		t.Fatal("reader stop cancelled the independent session context")
	default:
	}
}

func registerQueuedRouteClient(
	t *testing.T,
	server *Server,
	playerID string,
	limits OutboxLimits,
) *Client {
	t.Helper()
	outbox, err := newOutbox(limits)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{
		PlayerID: playerID,
		outbox:   outbox,
		pendingBudget: clientPendingBudget{
			limits: limits,
		},
	}
	outbox.owner = client
	server.clientsMu.Lock()
	server.clients[client] = struct{}{}
	server.playerClients[playerID] = client
	server.clientsMu.Unlock()
	t.Cleanup(func() {
		server.UnregisterClient(client)
		outbox.Abort(nil)
	})
	return client
}

func routeTestOutboxLimits() OutboxLimits {
	return OutboxLimits{
		MaxEntries:    8,
		MaxBytes:      8 * 1024,
		MaxFrameBytes: 4 * 1024,
		MaxAge:        time.Minute,
	}
}

func emptyWorldSnapshot(zoneID string) protocol.WorldSnapshotMessage {
	return protocol.WorldSnapshotMessage{
		Type: "world_snapshot",
		Payload: protocol.WorldSnapshotPayload{
			ZoneID: zoneID,
			Player: protocol.SelfPlayerSnapshot{
				PlayerID:           "player",
				Name:               "Player",
				ZoneID:             zoneID,
				Level:              1,
				MaxHP:              1,
				MaxMana:            1,
				MovementSpeedBasis: 1,
				ActiveEffects:      []protocol.SelfPlayerEffect{},
			},
			Players:        []protocol.PublicPlayerState{},
			Monsters:       []protocol.AuthoritativeMonsterState{},
			NPCs:           []protocol.NPCSnapshot{},
			LootContainers: []protocol.LootContainerSnapshot{},
			Quests: protocol.QuestJournalSummary{
				ActiveQuests: []protocol.QuestSummary{},
				QuestHistory: []protocol.QuestSummary{},
			},
		},
	}
}

func queuedMessageTypes(t *testing.T, client *Client) []string {
	t.Helper()
	payloads := queuedPayloads(t, client)
	types := make([]string, 0, len(payloads))
	for _, payload := range payloads {
		var message protocol.Message
		if err := json.Unmarshal(payload, &message); err != nil {
			t.Fatal(err)
		}
		types = append(types, message.Type)
	}
	return types
}

func selectedPayload(
	t *testing.T,
	selection *outboundSelection,
) []byte {
	t.Helper()
	if len(selection.fragments) == 0 {
		return selection.payload
	}
	payload, err := assembleMonsterState(
		selection.fragments,
		64,
		routeTestOutboxLimits().MaxFrameBytes,
	)
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

func selectedMessageType(
	t *testing.T,
	selection *outboundSelection,
) string {
	t.Helper()
	payload := selectedPayload(t, selection)
	var message protocol.Message
	if err := json.Unmarshal(payload, &message); err != nil {
		t.Fatal(err)
	}
	return message.Type
}
