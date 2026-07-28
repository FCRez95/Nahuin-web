package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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
	server, err := NewServerWithDeliveryConfig(state, config)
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
	return &Client{outbox: outbox}
}

func queuedPayloads(t *testing.T, client *Client) [][]byte {
	t.Helper()

	client.outbox.mu.Lock()
	defer client.outbox.mu.Unlock()

	payloads := make([][]byte, client.outbox.count)
	for i := 0; i < client.outbox.count; i++ {
		slot := (client.outbox.head + i) % len(client.outbox.slots)
		payloads[i] = client.outbox.slots[slot].payload
	}
	return payloads
}
