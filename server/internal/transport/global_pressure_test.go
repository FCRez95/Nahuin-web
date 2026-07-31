package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestGlobalPendingBudgetMultipliesSharedProjectionPerRecipient(
	t *testing.T,
) {
	server := newGlobalPressureTestServer(t, 8, 8)
	clients := []*Client{
		registerGlobalQueuedClient(t, server, 1, "one"),
		registerGlobalQueuedClient(t, server, 2, "two"),
		registerGlobalQueuedClient(t, server, 3, "three"),
	}
	message := protocol.Message{Type: "shared_projection"}
	prepared, err := prepareDelivery(
		message,
		deliveryIntentDefault,
		server.deliveryConfig,
	)
	if err != nil {
		t.Fatal(err)
	}

	server.BroadcastJSONToZone("zone_1", message)

	logicalBytes := prepared.Projections[0].LogicalBytes
	global := server.globalDelivery.snapshot()
	if global.Entries != len(clients) ||
		global.Bytes != len(clients)*logicalBytes {
		t.Fatalf(
			"global shared projection = (%d entries, %d bytes), want (%d, %d)",
			global.Entries,
			global.Bytes,
			len(clients),
			len(clients)*logicalBytes,
		)
	}
	var firstPayload []byte
	for index, client := range clients {
		client.outbox.mu.Lock()
		frame := client.outbox.slots[client.outbox.head]
		client.outbox.mu.Unlock()
		if index == 0 {
			firstPayload = frame.payload
			continue
		}
		if &frame.payload[0] != &firstPayload[0] {
			t.Fatalf(
				"recipient %d did not share the immutable projection bytes",
				index,
			)
		}
	}
}

func TestGlobalPendingConcurrentReservationsStayBoundedAndReleaseExactly(
	t *testing.T,
) {
	const limit = 64
	budget := newGlobalDeliveryBudget(SemanticDeliveryConfig{
		GlobalMaxEntries: limit,
		GlobalMaxBytes:   limit * 10,
	})
	release := make(chan struct{})
	var attempted sync.WaitGroup
	var finished sync.WaitGroup
	var accepted atomic.Int64
	for range limit * 4 {
		attempted.Add(1)
		finished.Add(1)
		go func() {
			defer finished.Done()
			if err := budget.tryReserve(
				deliveryLatestState,
				1,
				10,
			); err != nil {
				attempted.Done()
				return
			}
			accepted.Add(1)
			attempted.Done()
			<-release
			budget.release(deliveryLatestState, 1, 10)
		}()
	}
	attempted.Wait()
	beforeRelease := budget.snapshot()
	if beforeRelease.Entries > limit ||
		beforeRelease.Bytes > limit*10 ||
		beforeRelease.PeakEntries > limit ||
		beforeRelease.PeakBytes > limit*10 {
		t.Fatalf("concurrent global budget exceeded bounds: %#v", beforeRelease)
	}
	close(release)
	finished.Wait()
	afterRelease := budget.snapshot()
	if afterRelease.Entries != 0 ||
		afterRelease.Bytes != 0 ||
		afterRelease.Classes[deliveryLatestState] !=
			(budgetClassTotals{}) {
		t.Fatalf(
			"concurrent global budget did not release exactly: %#v",
			afterRelease,
		)
	}
}

func TestGlobalPressureBoundsSharedBroadcastFanout(t *testing.T) {
	server := newGlobalPressureTestServer(t, 2, 2)
	clients := []*Client{
		registerGlobalQueuedClient(t, server, 1, "one"),
		registerGlobalQueuedClient(t, server, 2, "two"),
		registerGlobalQueuedClient(t, server, 3, "three"),
	}

	server.BroadcastJSONToZone(
		"zone_1",
		protocol.Message{Type: "bounded_shared_projection"},
	)

	global := server.globalDelivery.snapshot()
	if global.Entries != 2 || global.PeakEntries != 2 {
		t.Fatalf(
			"bounded fanout global entries = current %d peak %d, want 2 and 2",
			global.Entries,
			global.PeakEntries,
		)
	}
	active := make([]*Client, 0, 2)
	aborted := 0
	for _, client := range clients {
		client.deliveryMu.Lock()
		state := client.deliveryState
		client.deliveryMu.Unlock()
		if state == clientDeliveryAborted {
			aborted++
			continue
		}
		active = append(active, client)
	}
	if aborted != 1 || len(active) != 2 {
		t.Fatalf(
			"bounded fanout states = %d aborted, %d active",
			aborted,
			len(active),
		)
	}
	active[0].outbox.mu.Lock()
	first := active[0].outbox.slots[active[0].outbox.head].payload
	active[0].outbox.mu.Unlock()
	active[1].outbox.mu.Lock()
	second := active[1].outbox.slots[active[1].outbox.head].payload
	active[1].outbox.mu.Unlock()
	if &first[0] != &second[0] {
		t.Fatal("bounded fanout lost shared immutable projection storage")
	}
	if got := server.deliveryMetrics.globalPressureTerminalized.Load(); got != 1 {
		t.Fatalf("bounded fanout terminalizations = %d, want 1", got)
	}
}

func TestGlobalPressureReclaimsThenTerminalizesExactOldestConnection(
	t *testing.T,
) {
	server := newGlobalPressureTestServer(t, 4, 4)
	oldest := registerGlobalQueuedClient(t, server, 1, "oldest")
	newer := registerGlobalQueuedClient(t, server, 2, "newer")
	requester := registerGlobalQueuedClient(t, server, 3, "requester")

	base := time.Now().Add(-100 * time.Millisecond)
	admitGlobalTestMessage(
		t,
		server,
		oldest,
		protocol.Message{Type: "oldest_protected"},
		base,
	)
	admitGlobalTestMessage(
		t,
		server,
		oldest,
		protocol.AttackResultMessage{Type: "attack_result"},
		base.Add(10*time.Millisecond),
	)
	admitGlobalTestMessage(
		t,
		server,
		newer,
		protocol.Message{Type: "newer_protected"},
		base.Add(20*time.Millisecond),
	)
	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_one"},
		base.Add(30*time.Millisecond),
	)

	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_two"},
		base.Add(40*time.Millisecond),
	)
	oldest.deliveryMu.Lock()
	oldestStateAfterReclaim := oldest.deliveryState
	oldest.deliveryMu.Unlock()
	oldest.outbox.mu.Lock()
	oldestEphemeralAfterReclaim := len(oldest.outbox.ephemeral)
	oldest.outbox.mu.Unlock()
	if oldestStateAfterReclaim != clientDeliveryOpen ||
		oldestEphemeralAfterReclaim != 0 {
		t.Fatalf(
			"oldest after reclaim = state %v ephemeral %d",
			oldestStateAfterReclaim,
			oldestEphemeralAfterReclaim,
		)
	}
	if got := server.deliveryMetrics.ephemeralGloballyReclaimed.Load(); got != 1 {
		t.Fatalf("globally reclaimed ephemeral = %d, want 1", got)
	}

	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_three"},
		base.Add(50*time.Millisecond),
	)
	oldest.deliveryMu.Lock()
	oldestState := oldest.deliveryState
	oldest.deliveryMu.Unlock()
	newer.deliveryMu.Lock()
	newerState := newer.deliveryState
	newer.deliveryMu.Unlock()
	requester.deliveryMu.Lock()
	requesterState := requester.deliveryState
	requester.deliveryMu.Unlock()
	if oldestState != clientDeliveryAborted ||
		newerState != clientDeliveryOpen ||
		requesterState != clientDeliveryOpen {
		t.Fatalf(
			"pressure states = oldest %v newer %v requester %v",
			oldestState,
			newerState,
			requesterState,
		)
	}
	if got := server.deliveryMetrics.globalPressureTerminalized.Load(); got != 1 {
		t.Fatalf("global pressure terminalizations = %d, want 1", got)
	}
	if entries, bytes := oldest.pendingBudgetSnapshot(); entries != 0 ||
		bytes != 0 {
		t.Fatalf(
			"terminalized oldest budget = (%d,%d), want zero",
			entries,
			bytes,
		)
	}
	if global := server.globalDelivery.snapshot(); global.Entries != 4 {
		t.Fatalf("global entries after recovery = %d, want 4", global.Entries)
	}
}

func TestGlobalPressureBreaksEqualAgeByRegistrationOrder(t *testing.T) {
	server := newGlobalPressureTestServer(t, 3, 3)
	first := registerGlobalQueuedClient(t, server, 1, "first")
	second := registerGlobalQueuedClient(t, server, 2, "second")
	requester := registerGlobalQueuedClient(t, server, 3, "requester")
	admittedAt := time.Now().Add(-100 * time.Millisecond)
	admitGlobalTestMessage(
		t,
		server,
		first,
		protocol.Message{Type: "first"},
		admittedAt,
	)
	admitGlobalTestMessage(
		t,
		server,
		second,
		protocol.Message{Type: "second"},
		admittedAt,
	)
	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_one"},
		admittedAt.Add(time.Millisecond),
	)
	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_two"},
		admittedAt.Add(2*time.Millisecond),
	)

	first.deliveryMu.Lock()
	firstState := first.deliveryState
	first.deliveryMu.Unlock()
	second.deliveryMu.Lock()
	secondState := second.deliveryState
	second.deliveryMu.Unlock()
	if firstState != clientDeliveryAborted ||
		secondState != clientDeliveryOpen {
		t.Fatalf(
			"equal-age pressure states = first %v second %v",
			firstState,
			secondState,
		)
	}
}

func TestGlobalPressureSelectsAndCancelsOldestInFlightObligation(
	t *testing.T,
) {
	server := newGlobalPressureTestServer(t, 2, 2)
	oldest := registerGlobalQueuedClient(t, server, 1, "oldest")
	requester := registerGlobalQueuedClient(t, server, 2, "requester")
	base := time.Now().Add(-100 * time.Millisecond)
	admitGlobalTestMessage(
		t,
		server,
		oldest,
		protocol.Message{Type: "blocked_write"},
		base,
	)

	selection, err := oldest.outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !oldest.claimWriterSelection(selection) {
		t.Fatal("failed to claim selected obligation")
	}
	writeCtx, cancelWrite := context.WithCancel(context.Background())
	if !oldest.setActiveWriteStop(selection, cancelWrite) {
		t.Fatal("failed to register active write cancellation")
	}
	if stats := oldest.outbox.Stats(); stats.entries != 0 {
		t.Fatalf("oldest stored entries = %d, want zero", stats.entries)
	}
	if global := server.globalDelivery.snapshot(); global.InFlight.entries != 1 {
		t.Fatalf(
			"global in-flight entries = %d, want 1",
			global.InFlight.entries,
		)
	}
	candidate, ok := server.oldestGlobalPressureCandidate()
	if !ok || candidate.client != oldest {
		t.Fatal("oldest in-flight-only connection was not pressure eligible")
	}

	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_one"},
		base.Add(10*time.Millisecond),
	)
	admitGlobalTestMessage(
		t,
		server,
		requester,
		protocol.Message{Type: "requester_two"},
		base.Add(20*time.Millisecond),
	)

	select {
	case <-writeCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("global pressure did not cancel the oldest active write")
	}
	selection.complete()
	if entries, bytes := oldest.pendingBudgetSnapshot(); entries != 0 ||
		bytes != 0 {
		t.Fatalf(
			"canceled in-flight budget = (%d,%d), want zero",
			entries,
			bytes,
		)
	}
	global := server.globalDelivery.snapshot()
	if global.Entries != 2 || global.InFlight.entries != 0 {
		t.Fatalf(
			"global post-cancel snapshot = %#v, want two stored and no in-flight",
			global,
		)
	}
	if got := server.deliveryMetrics.activeWriteCancellations.Load(); got != 1 {
		t.Fatalf("active write cancellations = %d, want 1", got)
	}
}

func TestSemanticLoadCoalescesTenThousandMonsterUpdates(t *testing.T) {
	const (
		keyCount    = 32
		updateCount = 10_000
	)
	server := newGlobalPressureTestServer(t, 64, 64)
	client := registerGlobalQueuedClient(t, server, 1, "load")
	firstPending := make(map[deliveryKey]time.Time, keyCount)
	finalRevisions := make(
		map[string]world.EntityRevision,
		keyCount,
	)
	base := time.Now()

	for update := 0; update < updateCount; update++ {
		keyIndex := update % keyCount
		key := deliveryKey{
			Scope: deliveryScope{
				RouteGeneration: 1,
				ZoneID:          "zone_1",
			},
			Kind: deliveryMonster,
			ID:   fmt.Sprintf("monster-%02d", keyIndex),
		}
		revision := world.EntityRevision(update/keyCount + 1)
		fragment := []byte(fmt.Sprintf(
			`{"monsterId":%q,"revision":%d}`,
			key.ID,
			revision,
		))
		candidate := testMonsterFragmentCandidate(key, revision)
		candidate.Projection.Payload = fragment
		candidate.Projection.LogicalBytes =
			len(monsterStatePrefix) +
				len(fragment) +
				len(monsterStateSuffix)
		candidate.FirstPendingAt = base.Add(
			time.Duration(update) * time.Nanosecond,
		)
		if _, err := client.outbox.TryAdmit(candidate); err != nil {
			t.Fatalf("update %d admission: %v", update, err)
		}
		if update < keyCount {
			firstPending[key] = candidate.FirstPendingAt
		}
		finalRevisions[key.ID] = revision
		if stats := client.outbox.Stats(); stats.entries > keyCount {
			t.Fatalf(
				"update %d pending entries = %d, exceed %d keys",
				update,
				stats.entries,
				keyCount,
			)
		}
	}

	client.outbox.mu.Lock()
	expectedBytes := 0
	for key, candidate := range client.outbox.latest {
		expectedBytes += candidate.Projection.LogicalBytes
		if !candidate.FirstPendingAt.Equal(firstPending[key]) {
			client.outbox.mu.Unlock()
			t.Fatalf("key %v reset its first-pending age", key)
		}
	}
	client.outbox.mu.Unlock()
	if entries, bytes := client.pendingBudgetSnapshot(); entries != keyCount ||
		bytes != expectedBytes {
		t.Fatalf(
			"load client budget = (%d,%d), want (%d,%d)",
			entries,
			bytes,
			keyCount,
			expectedBytes,
		)
	}
	if global := server.globalDelivery.snapshot(); global.Entries != keyCount ||
		global.Bytes != expectedBytes {
		t.Fatalf(
			"load global budget = (%d,%d), want (%d,%d)",
			global.Entries,
			global.Bytes,
			keyCount,
			expectedBytes,
		)
	}

	selection, err := client.outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	payload, err := assembleMonsterState(
		selection.fragments,
		client.outbox.semantic.StateBatchMaxEntries,
		client.outbox.limits.MaxFrameBytes,
	)
	if err != nil {
		t.Fatal(err)
	}
	var aggregate struct {
		Payload struct {
			Monsters []struct {
				MonsterID string               `json:"monsterId"`
				Revision  world.EntityRevision `json:"revision"`
			} `json:"monsters"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(payload, &aggregate); err != nil {
		t.Fatal(err)
	}
	gotRevisions := make(map[string]world.EntityRevision, keyCount)
	for _, monster := range aggregate.Payload.Monsters {
		gotRevisions[monster.MonsterID] = monster.Revision
	}
	if !reflect.DeepEqual(gotRevisions, finalRevisions) {
		t.Fatalf(
			"final aggregate revisions = %#v, want %#v",
			gotRevisions,
			finalRevisions,
		)
	}
	selection.complete()
	if global := server.globalDelivery.snapshot(); global.Entries != 0 ||
		global.Bytes != 0 {
		t.Fatalf("released load global budget = %#v", global)
	}
}

func newGlobalPressureTestServer(
	t *testing.T,
	outboxEntries int,
	globalEntries int,
) *Server {
	t.Helper()
	config := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    outboxEntries,
			MaxBytes:      256 * 1024,
			MaxFrameBytes: 64 * 1024,
			MaxAge:        2 * time.Second,
		},
		Writer: WriterConfig{
			WriteTimeout: time.Second,
		},
	}
	config.Semantic = semanticDefaultsForOutbox(config.Outbox)
	config.Semantic.GlobalMaxEntries = globalEntries
	config.Semantic.GlobalMaxBytes = config.Outbox.MaxBytes
	server, err := NewServerWithDeliveryConfig(
		newTestWorldState(t),
		config,
		installedTestRegistry(t),
	)
	if err != nil {
		t.Fatalf("NewServerWithDeliveryConfig() returned error: %v", err)
	}
	return server
}

func registerGlobalQueuedClient(
	t *testing.T,
	server *Server,
	registration uint64,
	playerID string,
) *Client {
	t.Helper()
	outbox, err := newSemanticOutbox(
		server.deliveryConfig.Outbox,
		server.deliveryConfig.Semantic,
	)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{
		PlayerID:             playerID,
		routeState:           clientRouteActive,
		routeZoneID:          "zone_1",
		routeGeneration:      1,
		outbox:               outbox,
		deliveryMetrics:      &server.deliveryMetrics,
		deliveryRegistration: registration,
		pendingBudget: clientPendingBudget{
			limits:   server.deliveryConfig.Outbox,
			semantic: server.deliveryConfig.Semantic,
			global:   server.globalDelivery,
		},
	}
	outbox.owner = client
	server.clientsMu.Lock()
	server.clients[client] = struct{}{}
	server.playerClients[playerID] = client
	server.clientsMu.Unlock()
	t.Cleanup(func() {
		server.UnregisterClient(client)
		client.AbortDelivery(nil, 0, "")
	})
	return client
}

func admitGlobalTestMessage(
	t *testing.T,
	server *Server,
	client *Client,
	message any,
	admittedAt time.Time,
) {
	t.Helper()
	prepared, err := prepareDelivery(
		message,
		deliveryIntentDefault,
		server.deliveryConfig,
	)
	if err != nil {
		t.Fatal(err)
	}
	route := deliveryRouteContext{
		state:      clientRouteActive,
		generation: client.routeGeneration,
		zoneID:     client.routeZoneID,
		playerID:   client.PlayerID,
	}
	if err := server.admitPreparedToOutbox(
		client,
		client.outbox,
		prepared,
		route,
		admittedAt,
	); err != nil {
		t.Fatalf("admit %T: %v", message, err)
	}
}
