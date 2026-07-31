package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
)

func TestBroadcastJSONMarshalsOnceAndSharesImmutableFIFOFrames(t *testing.T) {
	server := newTestServer(t)
	firstClient := newQueuedDeliveryTestClient(t)
	secondClient := newQueuedDeliveryTestClient(t)

	server.clientsMu.Lock()
	server.clients[firstClient] = struct{}{}
	server.clients[secondClient] = struct{}{}
	firstClient.PlayerID = "first"
	firstClient.routeState = clientRouteActive
	firstClient.routeZoneID = "zone_1"
	secondClient.PlayerID = "second"
	secondClient.routeState = clientRouteActive
	secondClient.routeZoneID = "zone_1"
	server.clientsMu.Unlock()

	var firstMarshalCalls atomic.Int32
	var secondMarshalCalls atomic.Int32
	server.BroadcastJSON(countingOutboundMessage{
		Sequence: 1,
		calls:    &firstMarshalCalls,
	})
	server.BroadcastJSON(countingOutboundMessage{
		Sequence: 2,
		calls:    &secondMarshalCalls,
	})

	if got := firstMarshalCalls.Load(); got != 1 {
		t.Fatalf("first broadcast MarshalJSON calls = %d, want 1", got)
	}
	if got := secondMarshalCalls.Load(); got != 1 {
		t.Fatalf("second broadcast MarshalJSON calls = %d, want 1", got)
	}

	firstFrames := queuedPayloads(t, firstClient)
	secondFrames := queuedPayloads(t, secondClient)
	if len(firstFrames) != 2 || len(secondFrames) != 2 {
		t.Fatalf(
			"queued frame counts = (%d, %d), want (2, 2)",
			len(firstFrames),
			len(secondFrames),
		)
	}

	for i, want := range []string{
		`{"sequence":1}`,
		`{"sequence":2}`,
	} {
		if string(firstFrames[i]) != want {
			t.Fatalf(
				"first client frame %d = %q, want %q",
				i,
				firstFrames[i],
				want,
			)
		}
		if string(secondFrames[i]) != want {
			t.Fatalf(
				"second client frame %d = %q, want %q",
				i,
				secondFrames[i],
				want,
			)
		}
		if &firstFrames[i][0] != &secondFrames[i][0] {
			t.Fatalf(
				"frame %d does not share the broadcast's immutable encoded bytes",
				i,
			)
		}
	}
}

func TestBroadcastJSONToZoneDoesNotWaitForSlowWriter(t *testing.T) {
	config := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    3,
			MaxBytes:      4096,
			MaxFrameBytes: 512,
			MaxAge:        time.Minute,
		},
		Writer: WriterConfig{
			WriteTimeout: time.Second,
		},
	}
	state := newTestWorldState(t)
	state.AddOrUpdatePlayer(
		testRuntimePlayer("slow-player", world.Position{X: 1, Y: 1}),
	)
	state.AddOrUpdatePlayer(
		testRuntimePlayer("healthy-player", world.Position{X: 2, Y: 1}),
	)
	server, err := NewServerWithDeliveryConfig(
		state,
		config,
		installedTestRegistry(t),
	)
	if err != nil {
		t.Fatalf("NewServerWithDeliveryConfig() returned error: %v", err)
	}

	slowWriteStarted := make(chan struct{})
	releaseSlowWrite := make(chan struct{})
	var releaseSlowWriteOnce sync.Once
	releaseSlow := func() {
		releaseSlowWriteOnce.Do(func() {
			close(releaseSlowWrite)
		})
	}
	t.Cleanup(releaseSlow)

	slowSocket := &fakeClientSocketWriter{
		write: func(context.Context, websocket.MessageType, []byte) error {
			select {
			case <-slowWriteStarted:
			default:
				close(slowWriteStarted)
			}
			<-releaseSlowWrite
			return nil
		},
	}
	healthyWrites := make(chan []byte, 8)
	healthySocket := &fakeClientSocketWriter{
		write: func(
			_ context.Context,
			_ websocket.MessageType,
			payload []byte,
		) error {
			healthyWrites <- append([]byte(nil), payload...)
			return nil
		},
	}

	slowClient := server.registerClientWithSocket(
		context.Background(),
		nil,
		slowSocket,
	)
	healthyClient := server.registerClientWithSocket(
		context.Background(),
		nil,
		healthySocket,
	)
	cleanupRegisteredClient(t, server, slowClient)
	cleanupRegisteredClient(t, server, healthyClient)

	if !server.TrySetClientPlayerID(slowClient, "slow-player") {
		t.Fatal("failed to bind slow client")
	}
	if !server.TrySetClientPlayerID(healthyClient, "healthy-player") {
		t.Fatal("failed to bind healthy client")
	}
	server.clientsMu.Lock()
	slowClient.routeState = clientRouteActive
	slowClient.routeZoneID = "zone_1"
	healthyClient.routeState = clientRouteActive
	healthyClient.routeZoneID = "zone_1"
	server.clientsMu.Unlock()

	server.BroadcastJSONToZone("zone_1", deliverySequence{Sequence: 0})
	waitForWriterSignal(t, slowWriteStarted, "slow writer to block")

	assertHealthySequence := func(wantSequence int) {
		t.Helper()

		select {
		case payload := <-healthyWrites:
			var got deliverySequence
			if err := json.Unmarshal(payload, &got); err != nil {
				t.Fatalf(
					"healthy frame %d is invalid JSON: %v",
					wantSequence,
					err,
				)
			}
			if got.Sequence != wantSequence {
				t.Fatalf(
					"healthy frame sequence = %d, want %d",
					got.Sequence,
					wantSequence,
				)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf(
				"timed out waiting for healthy sequence %d",
				wantSequence,
			)
		}
	}
	assertHealthySequence(0)

	for sequence := 1; sequence <= 5; sequence++ {
		broadcastReturned := make(chan struct{})
		go func(sequence int) {
			server.BroadcastJSONToZone(
				"zone_1",
				deliverySequence{Sequence: sequence},
			)
			close(broadcastReturned)
		}(sequence)

		select {
		case <-broadcastReturned:
		case <-time.After(time.Second):
			t.Fatalf(
				"zone broadcast %d waited for the blocked slow writer",
				sequence,
			)
		}
		assertHealthySequence(sequence)
	}

	slowStats := slowClient.outbox.Stats()
	if slowStats.state != outboxAborted ||
		slowStats.entries != 0 ||
		slowStats.queuedBytes != 0 {
		t.Fatalf(
			"slow outbox stats = %#v, want aborted and empty",
			slowStats,
		)
	}
	slowClient.outbox.mu.Lock()
	slowTerminalErr := slowClient.outbox.terminalErr
	slowClient.outbox.mu.Unlock()
	if !errors.Is(slowTerminalErr, ErrOutboxEntryLimit) {
		t.Fatalf(
			"slow outbox terminal error = %v, want ErrOutboxEntryLimit",
			slowTerminalErr,
		)
	}

	releaseSlow()
	slowWaitCtx, cancelSlowWait := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancelSlowWait()
	if err := slowClient.WaitWriter(slowWaitCtx); !errors.Is(
		err,
		ErrOutboxEntryLimit,
	) {
		t.Fatalf(
			"slow WaitWriter() error = %v, want ErrOutboxEntryLimit",
			err,
		)
	}
	server.UnregisterClient(slowClient)

	server.UnregisterClient(healthyClient)
	waitForRegisteredClientWriter(t, healthyClient)

	slowWrites, slowCloses, slowCloseNowCalls := slowSocket.snapshot()
	if len(slowWrites) != 1 {
		t.Fatalf("slow socket writes = %d, want only the in-flight frame", len(slowWrites))
	}
	wantSlowClose := writerCloseRequest{
		code:   websocket.StatusPolicyViolation,
		reason: clientTooSlowCloseReason,
	}
	if len(slowCloses) != 1 || slowCloses[0] != wantSlowClose {
		t.Fatalf(
			"slow graceful closes = %#v, want [%#v]",
			slowCloses,
			wantSlowClose,
		)
	}
	if slowCloseNowCalls != 0 {
		t.Fatalf("slow CloseNow calls = %d, want 0", slowCloseNowCalls)
	}

	healthySocketWrites, healthyCloses, healthyCloseNowCalls :=
		healthySocket.snapshot()
	if len(healthySocketWrites) != 6 {
		t.Fatalf(
			"healthy socket writes = %d, want 6",
			len(healthySocketWrites),
		)
	}
	if len(healthyCloses) != 1 ||
		healthyCloses[0] != (writerCloseRequest{
			code: websocket.StatusNormalClosure,
		}) {
		t.Fatalf(
			"healthy graceful closes = %#v, want one normal close",
			healthyCloses,
		)
	}
	if healthyCloseNowCalls != 0 {
		t.Fatalf(
			"healthy CloseNow calls = %d, want 0",
			healthyCloseNowCalls,
		)
	}
}

func TestSemanticMonsterBroadcastCoalescesBeforeBlockedWriterBandwidth(
	t *testing.T,
) {
	config := DefaultDeliveryConfig()
	config.Writer.WriteTimeout = 5 * time.Second
	server, err := NewServerWithDeliveryConfig(
		newTestWorldState(t),
		config,
		installedTestRegistry(t),
	)
	if err != nil {
		t.Fatalf("NewServerWithDeliveryConfig() returned error: %v", err)
	}

	slowWriteStarted := make(chan struct{})
	releaseSlowWrite := make(chan struct{})
	slowPayloads := make(chan []byte, 4)
	var releaseSlowWriteOnce sync.Once
	releaseSlow := func() {
		releaseSlowWriteOnce.Do(func() {
			close(releaseSlowWrite)
		})
	}
	t.Cleanup(releaseSlow)

	var slowWriteCalls atomic.Int32
	slowSocket := &fakeClientSocketWriter{
		write: func(
			_ context.Context,
			_ websocket.MessageType,
			payload []byte,
		) error {
			slowPayloads <- append([]byte(nil), payload...)
			if slowWriteCalls.Add(1) == 1 {
				close(slowWriteStarted)
				<-releaseSlowWrite
			}
			return nil
		},
	}
	healthyPayloads := make(chan []byte, 8)
	healthySocket := &fakeClientSocketWriter{
		write: func(
			_ context.Context,
			_ websocket.MessageType,
			payload []byte,
		) error {
			healthyPayloads <- append([]byte(nil), payload...)
			return nil
		},
	}

	slowClient := server.registerClientWithSocket(
		context.Background(),
		nil,
		slowSocket,
	)
	healthyClient := server.registerClientWithSocket(
		context.Background(),
		nil,
		healthySocket,
	)
	cleanupRegisteredClient(t, server, slowClient)
	cleanupRegisteredClient(t, server, healthyClient)
	activateDeliveryTestRoute(t, server, slowClient, "slow", "zone_1")
	activateDeliveryTestRoute(t, server, healthyClient, "healthy", "zone_1")

	server.BroadcastJSONToZone("zone_1", protocol.Message{Type: "hold_writer"})
	waitForWriterSignal(t, slowWriteStarted, "slow writer to block")
	waitForPayloadType(t, healthyPayloads, "hold_writer")

	server.BroadcastJSONToZone(
		"zone_1",
		testMonsterStateMessage(
			testMonsterState("a", "zone_1", 101),
			testMonsterState("b", "zone_1", 201),
		),
	)
	server.BroadcastJSONToZone(
		"zone_1",
		testMonsterStateMessage(
			testMonsterState("a", "zone_1", 102),
			testMonsterState("b", "zone_1", 202),
		),
	)

	slowClient.outbox.mu.Lock()
	pendingRevisions := make(map[string]world.EntityRevision)
	for key, candidate := range slowClient.outbox.latest {
		pendingRevisions[key.ID] = candidate.Revision
	}
	slowClient.outbox.mu.Unlock()
	if !reflect.DeepEqual(
		pendingRevisions,
		map[string]world.EntityRevision{"a": 102, "b": 202},
	) {
		t.Fatalf(
			"blocked writer pending monster revisions = %#v",
			pendingRevisions,
		)
	}

	waitForMonsterRevision(t, healthyPayloads, "a", 102)
	releaseSlow()
	waitForPayloadType(t, slowPayloads, "hold_writer")
	slowAggregate := waitForPayloadType(t, slowPayloads, "monster_state")

	var message protocol.MonsterStateMessage
	if err := json.Unmarshal(slowAggregate, &message); err != nil {
		t.Fatalf("decode slow monster aggregate: %v", err)
	}
	gotRevisions := make(map[string]world.EntityRevision)
	for _, monster := range message.Payload.Monsters {
		gotRevisions[monster.MonsterID] = monster.Revision
	}
	if !reflect.DeepEqual(
		gotRevisions,
		map[string]world.EntityRevision{"a": 102, "b": 202},
	) {
		t.Fatalf("slow aggregate revisions = %#v", gotRevisions)
	}
	metrics := server.deliveryMetrics.countersSnapshot().Semantic
	if metrics.MonsterAggregateFrames == 0 ||
		metrics.MonsterAggregateEntries < 2 ||
		metrics.MonsterEnvelopeBytesSaved == 0 {
		t.Fatalf("monster aggregation metrics = %#v", metrics)
	}
}

func TestSemanticRefreshExpiryAndCorrelatedOrdering(t *testing.T) {
	server := newTestServer(t)
	client := registerQueuedRouteClient(
		t,
		server,
		"player",
		DefaultDeliveryConfig().Outbox,
	)
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = "zone_1"
	client.routeGeneration = 1
	server.clientsMu.Unlock()

	refresh := protocol.BuildCharacterRefreshRequiredMessage()
	server.EnqueueJSONToPlayer("player", refresh)
	server.EnqueueJSONToPlayer("player", refresh)
	server.BroadcastJSONToZone(
		"zone_1",
		protocol.AttackResultMessage{Type: "attack_result"},
	)
	server.EnqueueJSONToPlayer(
		"player",
		protocol.Message{Type: "correlated_result_one"},
	)
	server.EnqueueJSONToPlayer(
		"player",
		protocol.Message{Type: "correlated_result_two"},
	)

	client.outbox.mu.Lock()
	latestCount := len(client.outbox.latest)
	ephemeralCount := len(client.outbox.ephemeral)
	orderedCount := client.outbox.count
	client.outbox.schedulerCursor = 1
	client.outbox.mu.Unlock()
	if latestCount != 1 || ephemeralCount != 1 || orderedCount != 2 {
		t.Fatalf(
			"semantic lane counts = latest %d ephemeral %d ordered %d",
			latestCount,
			ephemeralCount,
			orderedCount,
		)
	}

	reclaimed := client.outbox.ReclaimEphemeral(
		time.Now().Add(2*time.Second),
		false,
	)
	if reclaimed.Entries != 1 {
		t.Fatalf("expired presentation reclaimed = %#v, want one entry", reclaimed)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	selection, err := client.outbox.DequeueSelection(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := selectedMessageType(t, selection); got !=
		"character_refresh_required" {
		t.Fatalf("state selection type = %q, want character refresh", got)
	}
	selection.complete()

	server.EnqueueJSONToPlayer("player", refresh)
	client.outbox.mu.Lock()
	postSelectionRefreshes := len(client.outbox.latest)
	client.outbox.mu.Unlock()
	if postSelectionRefreshes != 1 {
		t.Fatalf(
			"post-selection refresh entries = %d, want a new obligation",
			postSelectionRefreshes,
		)
	}
	client.outbox.mu.Lock()
	client.outbox.schedulerCursor = 0
	client.outbox.mu.Unlock()

	wantCorrelated := []string{
		"correlated_result_one",
		"correlated_result_two",
	}
	correlatedIndex := 0
	for correlatedIndex < len(wantCorrelated) {
		selection, err := client.outbox.DequeueSelection(ctx)
		if err != nil {
			t.Fatal(err)
		}
		got := selectedMessageType(t, selection)
		selection.complete()
		if got == "character_refresh_required" {
			continue
		}
		if got != wantCorrelated[correlatedIndex] {
			t.Fatalf(
				"correlated selection = %q, want %q",
				got,
				wantCorrelated[correlatedIndex],
			)
		}
		correlatedIndex++
	}
}

type countingOutboundMessage struct {
	Sequence int
	calls    *atomic.Int32
}

func (m countingOutboundMessage) MarshalJSON() ([]byte, error) {
	m.calls.Add(1)
	return []byte(fmt.Sprintf(`{"sequence":%d}`, m.Sequence)), nil
}

type deliverySequence struct {
	Sequence int `json:"sequence"`
}

func newQueuedDeliveryTestClient(t *testing.T) *Client {
	t.Helper()

	outbox, err := newOutbox(OutboxLimits{
		MaxEntries:    4,
		MaxBytes:      1024,
		MaxFrameBytes: 256,
		MaxAge:        time.Minute,
	})
	if err != nil {
		t.Fatalf("newOutbox() returned error: %v", err)
	}
	t.Cleanup(func() {
		outbox.Abort(nil)
	})
	client := &Client{
		outbox: outbox,
		pendingBudget: clientPendingBudget{
			limits: outbox.limits,
		},
	}
	outbox.owner = client
	return client
}

func queuedPayloads(t *testing.T, client *Client) [][]byte {
	t.Helper()

	client.outbox.mu.Lock()
	defer client.outbox.mu.Unlock()

	payloads := make(
		[][]byte,
		0,
		client.outbox.totalEntriesLocked(),
	)
	for i := 0; i < client.outbox.count; i++ {
		slot := (client.outbox.head + i) % len(client.outbox.slots)
		frame := client.outbox.slots[slot]
		payloads = append(payloads, frame.payload)
	}
	for _, key := range client.outbox.latestOrder {
		candidate := client.outbox.latest[key]
		if candidate == nil {
			continue
		}
		payload := candidate.Projection.Payload
		if candidate.Projection.Kind == projectionMonsterFragment {
			var err error
			payload, err = assembleMonsterState(
				[][]byte{payload},
				client.outbox.semantic.StateBatchMaxEntries,
				client.outbox.limits.MaxFrameBytes,
			)
			if err != nil {
				t.Fatal(err)
			}
		}
		payloads = append(payloads, payload)
	}
	for index := range client.outbox.ephemeral {
		candidate := client.outbox.ephemeral[index]
		payloads = append(payloads, candidate.Projection.Payload)
	}
	return payloads
}

func activateDeliveryTestRoute(
	t *testing.T,
	server *Server,
	client *Client,
	playerID string,
	zoneID string,
) {
	t.Helper()
	if !server.TrySetClientPlayerID(client, playerID) {
		t.Fatalf("failed to bind delivery test client %q", playerID)
	}
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = zoneID
	client.routeGeneration = 1
	server.clientsMu.Unlock()
}

func testMonsterState(
	monsterID string,
	zoneID string,
	revision world.EntityRevision,
) protocol.AuthoritativeMonsterState {
	return protocol.AuthoritativeMonsterState{
		Revision:      revision,
		MonsterID:     monsterID,
		MonsterType:   "slime",
		ZoneID:        zoneID,
		Position:      world.Position{X: 1, Y: 1},
		CurrentHP:     10,
		MaxHP:         10,
		State:         "idle",
		ActiveEffects: []protocol.VisibleMonsterEffect{},
	}
}

func testMonsterStateMessage(
	monsters ...protocol.AuthoritativeMonsterState,
) protocol.MonsterStateMessage {
	return protocol.MonsterStateMessage{
		Type: "monster_state",
		Payload: protocol.MonsterStatePayload{
			Monsters: monsters,
		},
	}
}

func waitForPayloadType(
	t *testing.T,
	payloads <-chan []byte,
	wantType string,
) []byte {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case payload := <-payloads:
			var envelope protocol.Message
			if err := json.Unmarshal(payload, &envelope); err != nil {
				t.Fatalf("decode outbound payload: %v", err)
			}
			if envelope.Type == wantType {
				return payload
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for outbound type %q", wantType)
		}
	}
}

func waitForMonsterRevision(
	t *testing.T,
	payloads <-chan []byte,
	monsterID string,
	wantRevision world.EntityRevision,
) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case payload := <-payloads:
			var envelope protocol.Message
			if err := json.Unmarshal(payload, &envelope); err != nil {
				t.Fatalf("decode healthy outbound payload: %v", err)
			}
			if envelope.Type != "monster_state" {
				continue
			}
			var message protocol.MonsterStateMessage
			if err := json.Unmarshal(payload, &message); err != nil {
				t.Fatalf("decode healthy monster state: %v", err)
			}
			for _, monster := range message.Payload.Monsters {
				if monster.MonsterID == monsterID &&
					monster.Revision == wantRevision {
					return
				}
			}
		case <-timer.C:
			t.Fatalf(
				"timed out waiting for monster %q revision %d",
				monsterID,
				wantRevision,
			)
		}
	}
}
