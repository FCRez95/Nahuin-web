package transport

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestShutdownClientsSealsAndCompletesEveryWriter(t *testing.T) {
	const clientCount = 16

	server := newTestServer(t)
	clients := make([]*Client, clientCount)
	sockets := make([]*fakeClientSocketWriter, clientCount)
	for i := 0; i < clientCount; i++ {
		sockets[i] = &fakeClientSocketWriter{}
		clients[i] = server.registerClientWithSocket(
			context.Background(),
			nil,
			sockets[i],
		)
		cleanupRegisteredClient(t, server, clients[i])
		if err := server.EnqueueJSON(
			clients[i],
			deliverySequence{Sequence: i},
		); err != nil {
			t.Fatalf("client %d EnqueueJSON() returned error: %v", i, err)
		}
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancelShutdown()
	if unfinished := server.ShutdownClients(shutdownCtx); unfinished != 0 {
		t.Fatalf("unfinished writers = %d, want 0", unfinished)
	}

	wantClose := writerCloseRequest{
		code:   websocket.StatusGoingAway,
		reason: serverShutdownCloseReason,
	}
	for i, client := range clients {
		if err := client.WaitWriter(context.Background()); err != nil {
			t.Fatalf("client %d WaitWriter() returned error: %v", i, err)
		}
		_, closes, closeNowCalls := sockets[i].snapshot()
		if len(closes) != 1 || closes[0] != wantClose {
			t.Fatalf(
				"client %d graceful closes = %#v, want [%#v]",
				i,
				closes,
				wantClose,
			)
		}
		if closeNowCalls != 0 {
			t.Fatalf("client %d CloseNow calls = %d, want 0", i, closeNowCalls)
		}

		stats := client.outbox.Stats()
		if stats.state != outboxSealed ||
			stats.entries != 0 ||
			stats.queuedBytes != 0 {
			t.Fatalf(
				"client %d final outbox stats = %#v, want sealed and empty",
				i,
				stats,
			)
		}
		assertOutboxWakeRemainsOpen(t, client.outbox)
	}

	if active := server.deliveryMetricsSnapshot().ActiveWriters; active != 0 {
		t.Fatalf("active writers after shutdown = %d, want 0", active)
	}
}

func TestShutdownClientsRacesBroadcastWithoutClosingWakeChannels(
	t *testing.T,
) {
	const (
		clientCount      = 12
		broadcasterCount = 4
		broadcastsEach   = 10
	)

	config := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    512,
			MaxBytes:      1024 * 1024,
			MaxFrameBytes: 1024,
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
	for i := 0; i < clientCount; i++ {
		sockets[i] = &fakeClientSocketWriter{}
		clients[i] = server.registerClientWithSocket(
			context.Background(),
			nil,
			sockets[i],
		)
		cleanupRegisteredClient(t, server, clients[i])
	}

	start := make(chan struct{})
	var broadcasts sync.WaitGroup
	broadcasts.Add(broadcasterCount)
	for broadcaster := 0; broadcaster < broadcasterCount; broadcaster++ {
		broadcaster := broadcaster
		go func() {
			defer broadcasts.Done()
			<-start
			for sequence := 0; sequence < broadcastsEach; sequence++ {
				server.BroadcastJSON(deliverySequence{
					Sequence: broadcaster*broadcastsEach + sequence,
				})
			}
		}()
	}

	shutdownResult := make(chan int, 1)
	go func() {
		<-start
		shutdownCtx, cancelShutdown := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancelShutdown()
		shutdownResult <- server.ShutdownClients(shutdownCtx)
	}()

	close(start)
	broadcasts.Wait()
	if unfinished := <-shutdownResult; unfinished != 0 {
		t.Fatalf("unfinished writers = %d, want 0", unfinished)
	}

	wantClose := writerCloseRequest{
		code:   websocket.StatusGoingAway,
		reason: serverShutdownCloseReason,
	}
	for i, client := range clients {
		if err := client.WaitWriter(context.Background()); err != nil {
			t.Fatalf("client %d WaitWriter() returned error: %v", i, err)
		}
		_, closes, closeNowCalls := sockets[i].snapshot()
		if len(closes) != 1 || closes[0] != wantClose {
			t.Fatalf(
				"client %d graceful closes = %#v, want [%#v]",
				i,
				closes,
				wantClose,
			)
		}
		if closeNowCalls != 0 {
			t.Fatalf("client %d CloseNow calls = %d, want 0", i, closeNowCalls)
		}
		assertOutboxWakeRemainsOpen(t, client.outbox)
	}
}

func TestShutdownClientsReportsWriterPastDeadline(t *testing.T) {
	server := newTestServer(t)
	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() {
			close(releaseWrite)
		})
	}
	t.Cleanup(release)

	socket := &fakeClientSocketWriter{
		write: func(context.Context, websocket.MessageType, []byte) error {
			close(writeStarted)
			<-releaseWrite
			return nil
		},
	}
	client := server.registerClientWithSocket(
		context.Background(),
		nil,
		socket,
	)
	cleanupRegisteredClient(t, server, client)
	if err := server.EnqueueJSON(
		client,
		deliverySequence{Sequence: 1},
	); err != nil {
		t.Fatalf("EnqueueJSON() returned error: %v", err)
	}
	waitForWriterSignal(t, writeStarted, "blocked writer")

	shutdownCtx, cancelShutdown := context.WithCancel(context.Background())
	cancelShutdown()
	if unfinished := server.ShutdownClients(shutdownCtx); unfinished != 1 {
		t.Fatalf("unfinished writers = %d, want 1", unfinished)
	}

	release()
	waitForRegisteredClientWriter(t, client)
}

func assertOutboxWakeRemainsOpen(t *testing.T, outbox *outbox) {
	t.Helper()

	for {
		select {
		case _, open := <-outbox.wake:
			if !open {
				t.Fatal("outbox wake channel was closed")
			}
		default:
			return
		}
	}
}
