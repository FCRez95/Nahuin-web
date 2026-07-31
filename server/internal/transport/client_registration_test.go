package transport

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestClientRegistrationInitializesConfiguredDeliveryAndStartsWriter(
	t *testing.T,
) {
	config := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    3,
			MaxBytes:      128,
			MaxFrameBytes: 64,
			MaxAge:        time.Minute,
		},
		Writer: WriterConfig{
			WriteTimeout: 375 * time.Millisecond,
		},
	}
	server, err := NewServerWithDeliveryConfig(
		newTestWorldState(t),
		config,
		installedTestRegistry(t),
	)
	if err != nil {
		t.Fatalf("NewServerWithDeliveryConfig() returned error: %v", err)
	}

	socket := &fakeClientSocketWriter{}
	client := server.registerClientWithSocket(
		context.Background(),
		nil,
		socket,
	)
	cleanupRegisteredClient(t, server, client)

	if client.Conn != nil {
		t.Fatal("client connection does not preserve the supplied nil connection")
	}
	if client.outbox == nil {
		t.Fatal("registered client outbox is nil")
	}
	if client.writerDone == nil {
		t.Fatal("registered client writerDone channel is nil")
	}

	client.deliveryMu.Lock()
	deliveryState := client.deliveryState
	client.deliveryMu.Unlock()
	if deliveryState != clientDeliveryOpen {
		t.Fatalf(
			"registered client delivery state = %v, want clientDeliveryOpen",
			deliveryState,
		)
	}

	client.outbox.mu.Lock()
	gotLimits := client.outbox.limits
	slotCount := len(client.outbox.slots)
	client.outbox.mu.Unlock()
	if gotLimits != config.Outbox {
		t.Fatalf(
			"registered client outbox limits = %#v, want %#v",
			gotLimits,
			config.Outbox,
		)
	}
	if slotCount != config.Outbox.MaxEntries {
		t.Fatalf(
			"registered client outbox slot count = %d, want %d",
			slotCount,
			config.Outbox.MaxEntries,
		)
	}

	select {
	case <-client.writerDone:
		t.Fatal("registered client writer completed before lifecycle closure")
	default:
	}

	server.clientsMu.RLock()
	_, registered := server.clients[client]
	server.clientsMu.RUnlock()
	if !registered {
		t.Fatal("client is not visible after registration returns")
	}

	payload := []byte("configured frame")
	startedAt := time.Now()
	if err := client.outbox.TryEnqueue(payload); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	playerID, wasActive := server.UnregisterClient(client)
	if playerID != "" || wasActive {
		t.Fatalf(
			"UnregisterClient() = (%q, %t), want (\"\", false) for unbound client",
			playerID,
			wasActive,
		)
	}

	server.clientsMu.RLock()
	_, registered = server.clients[client]
	server.clientsMu.RUnlock()
	if registered {
		t.Fatal("client remains visible after UnregisterClient() returns")
	}

	waitForRegisteredClientWriter(t, client)
	finishedAt := time.Now()

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 1 {
		t.Fatalf("socket write calls = %d, want 1", len(writes))
	}
	if writes[0].messageType != websocket.MessageText {
		t.Fatalf(
			"socket write message type = %v, want MessageText",
			writes[0].messageType,
		)
	}
	if string(writes[0].payload) != string(payload) {
		t.Fatalf(
			"socket write payload = %q, want %q",
			writes[0].payload,
			payload,
		)
	}
	if !writes[0].hasDeadline {
		t.Fatal("registered writer socket context has no deadline")
	}
	earliestDeadline := startedAt.Add(config.Writer.WriteTimeout)
	latestDeadline := finishedAt.Add(config.Writer.WriteTimeout)
	if writes[0].deadline.Before(earliestDeadline) ||
		writes[0].deadline.After(latestDeadline) {
		t.Fatalf(
			"registered writer deadline = %v, want between %v and %v",
			writes[0].deadline,
			earliestDeadline,
			latestDeadline,
		)
	}

	wantClose := writerCloseRequest{
		code: websocket.StatusNormalClosure,
	}
	if len(closes) != 1 || closes[0] != wantClose {
		t.Fatalf(
			"graceful close calls = %#v, want [%#v]",
			closes,
			wantClose,
		)
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}

	stats := client.outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 {
		t.Fatalf(
			"final registered outbox stats = %#v, want sealed and empty",
			stats,
		)
	}

	if playerID, wasActive := server.UnregisterClient(client); playerID != "" ||
		wasActive {
		t.Fatalf(
			"second UnregisterClient() = (%q, %t), want (\"\", false)",
			playerID,
			wasActive,
		)
	}
	waitForRegisteredClientWriter(t, client)

	_, closes, closeNowCalls = socket.snapshot()
	if len(closes) != 1 {
		t.Fatalf(
			"graceful close calls after repeated unregister = %d, want 1",
			len(closes),
		)
	}
	if closeNowCalls != 0 {
		t.Fatalf(
			"CloseNow calls after repeated unregister = %d, want 0",
			closeNowCalls,
		)
	}
}

func TestClientRegistrationRemovesVisibilityBeforeWriterClose(t *testing.T) {
	server := NewServer(newTestWorldState(t), installedTestRegistry(t))

	var client *Client
	removedBeforeClose := make(chan bool, 1)
	socket := &registrationCloseObserverSocket{
		fakeClientSocketWriter: &fakeClientSocketWriter{},
		onClose: func(websocket.StatusCode, string) {
			server.clientsMu.RLock()
			_, registered := server.clients[client]
			bound := server.playerClients["player-1"] == client
			server.clientsMu.RUnlock()

			removedBeforeClose <- !registered && !bound
		},
	}

	client = server.registerClientWithSocket(
		context.Background(),
		nil,
		socket,
	)
	cleanupRegisteredClient(t, server, client)

	if !server.TrySetClientPlayerID(client, "player-1") {
		t.Fatal("TrySetClientPlayerID() rejected the registered client")
	}

	playerID, wasActive := server.UnregisterClient(client)
	if playerID != "player-1" || !wasActive {
		t.Fatalf(
			"UnregisterClient() = (%q, %t), want (\"player-1\", true)",
			playerID,
			wasActive,
		)
	}
	waitForRegisteredClientWriter(t, client)

	select {
	case removed := <-removedBeforeClose:
		if !removed {
			t.Fatal("writer close observed client recipient visibility")
		}
	default:
		t.Fatal("writer did not report recipient visibility at close")
	}

	if client.PlayerID != "" ||
		client.AccessToken != "" ||
		client.PersistenceAuthorized {
		t.Fatalf(
			"client binding after unregister = (%q, %q, %t), want cleared",
			client.PlayerID,
			client.AccessToken,
			client.PersistenceAuthorized,
		)
	}
}

func TestClientRegistrationConcurrentLifecycleStartsExactlyOneWriterPerClient(
	t *testing.T,
) {
	const clientCount = 32

	config := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    4,
			MaxBytes:      1024,
			MaxFrameBytes: 256,
			MaxAge:        time.Minute,
		},
		Writer: WriterConfig{
			WriteTimeout: time.Second,
		},
	}
	server, err := NewServerWithDeliveryConfig(
		newTestWorldState(t),
		config,
		installedTestRegistry(t),
	)
	if err != nil {
		t.Fatalf("NewServerWithDeliveryConfig() returned error: %v", err)
	}

	clients := make([]*Client, clientCount)
	sockets := make([]*fakeClientSocketWriter, clientCount)
	payloads := make([]string, clientCount)

	var registrations sync.WaitGroup
	registrations.Add(clientCount)
	for i := 0; i < clientCount; i++ {
		i := i
		go func() {
			defer registrations.Done()

			sockets[i] = &fakeClientSocketWriter{}
			clients[i] = server.registerClientWithSocket(
				context.Background(),
				nil,
				sockets[i],
			)
		}()
	}
	registrations.Wait()

	t.Cleanup(func() {
		for _, client := range clients {
			if client != nil {
				server.UnregisterClient(client)
			}
		}
		for _, client := range clients {
			if client != nil {
				waitCtx, cancel := context.WithTimeout(
					context.Background(),
					2*time.Second,
				)
				_ = client.WaitWriter(waitCtx)
				cancel()
			}
		}
	})

	server.clientsMu.RLock()
	registeredCount := len(server.clients)
	server.clientsMu.RUnlock()
	if registeredCount != clientCount {
		t.Fatalf(
			"registered client count = %d, want %d",
			registeredCount,
			clientCount,
		)
	}

	for i, client := range clients {
		payloads[i] = fmt.Sprintf("frame-%d", i)
		if err := client.outbox.TryEnqueue([]byte(payloads[i])); err != nil {
			t.Fatalf("client %d TryEnqueue() returned error: %v", i, err)
		}
	}

	var unregisters sync.WaitGroup
	unregisters.Add(clientCount * 2)
	for _, client := range clients {
		client := client
		for attempt := 0; attempt < 2; attempt++ {
			go func() {
				defer unregisters.Done()
				server.UnregisterClient(client)
			}()
		}
	}
	unregisters.Wait()

	for i, client := range clients {
		waitForRegisteredClientWriter(t, client)

		writes, closes, closeNowCalls := sockets[i].snapshot()
		if len(writes) != 1 || string(writes[0].payload) != payloads[i] {
			t.Fatalf(
				"client %d socket writes = %#v, want one %q frame",
				i,
				writes,
				payloads[i],
			)
		}
		if len(closes) != 1 ||
			closes[0] != (writerCloseRequest{
				code: websocket.StatusNormalClosure,
			}) {
			t.Fatalf(
				"client %d graceful closes = %#v, want one normal close",
				i,
				closes,
			)
		}
		if closeNowCalls != 0 {
			t.Fatalf(
				"client %d CloseNow calls = %d, want 0",
				i,
				closeNowCalls,
			)
		}
	}

	server.clientsMu.RLock()
	registeredCount = len(server.clients)
	server.clientsMu.RUnlock()
	if registeredCount != 0 {
		t.Fatalf(
			"registered client count after concurrent unregister = %d, want 0",
			registeredCount,
		)
	}
}

type registrationCloseObserverSocket struct {
	*fakeClientSocketWriter
	onClose func(websocket.StatusCode, string)
}

func (s *registrationCloseObserverSocket) Close(
	code websocket.StatusCode,
	reason string,
) error {
	if s.onClose != nil {
		s.onClose(code, reason)
	}
	return s.fakeClientSocketWriter.Close(code, reason)
}

func cleanupRegisteredClient(
	t *testing.T,
	server *Server,
	client *Client,
) {
	t.Helper()

	t.Cleanup(func() {
		server.UnregisterClient(client)

		waitCtx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()
		_ = client.WaitWriter(waitCtx)
	})
}

func waitForRegisteredClientWriter(t *testing.T, client *Client) {
	t.Helper()

	waitCtx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	if err := client.WaitWriter(waitCtx); err != nil {
		t.Fatalf("WaitWriter() returned error: %v", err)
	}
}
