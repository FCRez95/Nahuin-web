package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestDeliveryMetricsHandlerReturnsZeroAggregateSnapshot(t *testing.T) {
	server := newTestServer(t)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/debug/delivery-metrics",
		nil,
	)

	server.DeliveryMetricsHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"DeliveryMetricsHandler() status = %d, want 200",
			recorder.Code,
		)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType !=
		"application/json" {
		t.Fatalf(
			"DeliveryMetricsHandler() Content-Type = %q, want application/json",
			contentType,
		)
	}

	var got deliveryMetricsSnapshot
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode delivery metrics: %v", err)
	}
	if got != (deliveryMetricsSnapshot{}) {
		t.Fatalf("zero delivery metrics = %#v, want all zero", got)
	}
}

func TestDeliveryMetricsHandlerReportsKnownCounters(t *testing.T) {
	server := newTestServer(t)
	results := []error{
		nil,
		ErrOutboxClosed,
		ErrFrameTooLarge,
		ErrOutboxTooOld,
		ErrOutboxEntryLimit,
		ErrOutboxByteLimit,
		ErrOutboxAborted,
	}
	for _, result := range results {
		server.deliveryMetrics.recordEnqueueAttempt()
		server.deliveryMetrics.recordEnqueueResult(result)
	}

	writeCall := 0
	socket := server.deliveryMetrics.measureSocket(&fakeClientSocketWriter{
		write: func(
			context.Context,
			websocket.MessageType,
			[]byte,
		) error {
			writeCall++
			switch writeCall {
			case 1:
				return nil
			case 2:
				return context.DeadlineExceeded
			default:
				return errors.New("socket failed")
			}
		},
	})
	for i := 0; i < 3; i++ {
		_ = socket.Write(
			context.Background(),
			websocket.MessageText,
			[]byte("frame"),
		)
	}

	recorder := httptest.NewRecorder()
	server.DeliveryMetricsHandler(
		recorder,
		httptest.NewRequest(
			http.MethodGet,
			"/debug/delivery-metrics",
			nil,
		),
	)

	var got deliveryMetricsSnapshot
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode delivery metrics: %v", err)
	}
	want := deliveryMetricsSnapshot{
		EnqueueAttempts: 7,
		AcceptedFrames:  1,
		Rejections: deliveryRejectionSnapshot{
			Closed:        1,
			FrameTooLarge: 1,
			TooOld:        1,
			EntryLimit:    1,
			ByteLimit:     1,
			Aborted:       1,
		},
		WriteAttempts:      3,
		SuccessfulWrites:   1,
		WriteTimeouts:      1,
		OtherWriteFailures: 1,
	}
	if got != want {
		t.Fatalf("known delivery metrics = %#v, want %#v", got, want)
	}
}

func TestDeliveryMetricsHandlerAggregatesLiveQueuesWithoutIdentifiers(
	t *testing.T,
) {
	server := newTestServer(t)
	firstClient := newQueuedDeliveryTestClient(t)
	secondClient := newQueuedDeliveryTestClient(t)
	firstClient.PlayerID = "private-player-one"
	secondClient.PlayerID = "private-player-two"

	firstNow := time.Date(2026, 7, 27, 19, 0, 0, 0, time.UTC)
	secondNow := firstNow
	firstClient.outbox.mu.Lock()
	firstClient.outbox.now = func() time.Time {
		return firstNow
	}
	firstClient.outbox.mu.Unlock()
	secondClient.outbox.mu.Lock()
	secondClient.outbox.now = func() time.Time {
		return secondNow
	}
	secondClient.outbox.mu.Unlock()

	if err := firstClient.outbox.TryEnqueue([]byte("one")); err != nil {
		t.Fatalf("first TryEnqueue() returned error: %v", err)
	}
	if err := secondClient.outbox.TryEnqueue([]byte("second")); err != nil {
		t.Fatalf("second TryEnqueue() returned error: %v", err)
	}
	firstNow = firstNow.Add(1500 * time.Millisecond)
	secondNow = secondNow.Add(800 * time.Millisecond)

	server.clientsMu.Lock()
	server.clients[firstClient] = struct{}{}
	server.clients[secondClient] = struct{}{}
	server.clientsMu.Unlock()

	recorder := httptest.NewRecorder()
	server.DeliveryMetricsHandler(
		recorder,
		httptest.NewRequest(
			http.MethodGet,
			"/debug/delivery-metrics",
			nil,
		),
	)

	var got deliveryMetricsSnapshot
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode delivery metrics: %v", err)
	}
	if got.CurrentQueuedFrames != 2 ||
		got.CurrentQueuedBytes != len("one")+len("second") ||
		got.MaxCurrentOldestAgeMillis != 1500 {
		t.Fatalf(
			"live queue metrics = %#v, want 2 frames, 9 bytes, and 1500ms",
			got,
		)
	}

	body := recorder.Body.String()
	for _, forbidden := range []string{
		"private-player-one",
		"private-player-two",
		"playerId",
		"connectionId",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf(
				"delivery metrics body contains forbidden identifier %q: %s",
				forbidden,
				body,
			)
		}
	}
}

func TestDeliveryMetricsHandlerRejectsNonGET(t *testing.T) {
	server := newTestServer(t)
	recorder := httptest.NewRecorder()
	server.DeliveryMetricsHandler(
		recorder,
		httptest.NewRequest(
			http.MethodPost,
			"/debug/delivery-metrics",
			nil,
		),
	)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"DeliveryMetricsHandler() POST status = %d, want 405",
			recorder.Code,
		)
	}
	if allow := recorder.Header().Get("Allow"); allow != http.MethodGet {
		t.Fatalf("DeliveryMetricsHandler() Allow = %q, want GET", allow)
	}
}

func TestDeliveryMetricsTrackRegisteredWriterLifecycleAndWrites(
	t *testing.T,
) {
	server := newTestServer(t)
	writeObserved := make(chan struct{}, 1)
	socket := &fakeClientSocketWriter{
		write: func(
			context.Context,
			websocket.MessageType,
			[]byte,
		) error {
			writeObserved <- struct{}{}
			return nil
		},
	}
	client := server.registerClientWithSocket(
		context.Background(),
		nil,
		socket,
	)
	cleanupRegisteredClient(t, server, client)

	if err := server.EnqueueJSON(client, deliverySequence{Sequence: 1}); err != nil {
		t.Fatalf("EnqueueJSON() returned error: %v", err)
	}
	waitForWriterSignal(t, writeObserved, "metrics-observed socket write")

	during := server.deliveryMetricsSnapshot()
	if during.ActiveWriters != 1 ||
		during.EnqueueAttempts != 1 ||
		during.AcceptedFrames != 1 ||
		during.WriteAttempts != 1 ||
		during.SuccessfulWrites != 1 {
		t.Fatalf(
			"delivery metrics during writer lifecycle = %#v, want one active accepted successful write",
			during,
		)
	}

	server.UnregisterClient(client)
	waitForRegisteredClientWriter(t, client)
	after := server.deliveryMetricsSnapshot()
	if after.ActiveWriters != 0 {
		t.Fatalf(
			"active writers after completion = %d, want 0",
			after.ActiveWriters,
		)
	}
}
