package transport

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestClientCloseSnapshotDefaultsToNormalClosure(t *testing.T) {
	t.Parallel()

	client := &Client{}

	got := client.closeRequestSnapshot()
	want := writerCloseRequest{
		code: websocket.StatusNormalClosure,
	}
	if got != want {
		t.Fatalf("closeRequestSnapshot() = %#v, want %#v", got, want)
	}

	if err := client.WaitWriter(context.Background()); !errors.Is(
		err,
		ErrClientWriterNotStarted,
	) {
		t.Fatalf("WaitWriter() error = %v, want ErrClientWriterNotStarted", err)
	}
}

func TestClientCloseGracefulRequestPreservesFirstRequestAndSeals(t *testing.T) {
	t.Parallel()

	client, outbox := newClientDeliveryTestClient(t)
	if err := outbox.TryEnqueue([]byte("drain me")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	first := writerCloseRequest{
		code:   websocket.StatusPolicyViolation,
		reason: "first graceful reason",
	}
	client.RequestGracefulClose(first.code, first.reason)
	client.RequestGracefulClose(
		websocket.StatusGoingAway,
		"must not replace first graceful reason",
	)

	if got := client.closeRequestSnapshot(); got != first {
		t.Fatalf("close request = %#v, want first request %#v", got, first)
	}

	stats := outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 1 ||
		stats.queuedBytes != len("drain me") {
		t.Fatalf(
			"outbox stats after graceful request = %#v, want sealed with queued frame",
			stats,
		)
	}

	if err := outbox.TryEnqueue([]byte("rejected")); !errors.Is(
		err,
		ErrOutboxClosed,
	) {
		t.Fatalf("TryEnqueue() after graceful request error = %v, want ErrOutboxClosed", err)
	}

	frame, err := outbox.Dequeue(context.Background())
	if err != nil {
		t.Fatalf("Dequeue() accepted frame returned error: %v", err)
	}
	if string(frame.payload) != "drain me" {
		t.Fatalf("dequeued payload = %q, want %q", frame.payload, "drain me")
	}

	_, err = outbox.Dequeue(context.Background())
	if !errors.Is(err, io.EOF) {
		t.Fatalf("Dequeue() after sealed drain error = %v, want io.EOF", err)
	}
}

func TestClientCloseAbortFromOpenUsesRequestedCloseAndClears(t *testing.T) {
	t.Parallel()

	client, outbox := newClientDeliveryTestClient(t)
	if err := outbox.TryEnqueue([]byte("discarded")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	cause := errors.New("delivery stopped")
	request := writerCloseRequest{
		code:   websocket.StatusGoingAway,
		reason: "connection stopped",
	}
	client.AbortDelivery(cause, request.code, request.reason)

	if got := client.closeRequestSnapshot(); got != request {
		t.Fatalf("close request = %#v, want abort request %#v", got, request)
	}
	assertClientDeliveryAborted(t, client, outbox, cause)
}

func TestClientCloseAbortEscalatesGracefulAndPreservesFirstAbort(t *testing.T) {
	t.Parallel()

	client, outbox := newClientDeliveryTestClient(t)
	if err := outbox.TryEnqueue([]byte("discarded")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	client.RequestGracefulClose(
		websocket.StatusNormalClosure,
		"initial graceful request",
	)

	firstCause := errors.New("first abort")
	firstAbort := writerCloseRequest{
		code:   websocket.StatusInternalError,
		reason: deliveryFailedCloseReason,
	}
	client.AbortDelivery(firstCause, firstAbort.code, firstAbort.reason)

	laterCause := errors.New("later abort")
	client.AbortDelivery(
		laterCause,
		websocket.StatusPolicyViolation,
		clientTooSlowCloseReason,
	)
	client.RequestGracefulClose(
		websocket.StatusGoingAway,
		"must not replace abort",
	)

	if got := client.closeRequestSnapshot(); got != firstAbort {
		t.Fatalf("close request = %#v, want first abort request %#v", got, firstAbort)
	}
	assertClientDeliveryAborted(t, client, outbox, firstCause)

	outbox.mu.Lock()
	terminalErr := outbox.terminalErr
	outbox.mu.Unlock()
	if errors.Is(terminalErr, laterCause) {
		t.Fatalf("terminal error = %v, do not want later abort cause %v", terminalErr, laterCause)
	}
}

func TestClientCloseRunWriterPublishesCompletion(t *testing.T) {
	t.Parallel()

	client, outbox := newClientDeliveryTestClient(t)
	if err := outbox.TryEnqueue([]byte("frame")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	request := writerCloseRequest{
		code:   websocket.StatusGoingAway,
		reason: "test complete",
	}
	client.RequestGracefulClose(request.code, request.reason)

	socket := &fakeClientSocketWriter{}
	go client.runWriter(
		context.Background(),
		socket,
		WriterConfig{WriteTimeout: time.Second},
	)

	waitCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.WaitWriter(waitCtx); err != nil {
		t.Fatalf("WaitWriter() returned error: %v", err)
	}
	if err := client.WaitWriter(context.Background()); err != nil {
		t.Fatalf("second WaitWriter() returned error: %v", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 1 || string(writes[0].payload) != "frame" {
		t.Fatalf("socket writes = %#v, want one frame payload", writes)
	}
	if len(closes) != 1 || closes[0] != request {
		t.Fatalf("graceful close calls = %#v, want [%#v]", closes, request)
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}
}

func TestClientCloseCompletionPreservesFirstWriterResult(t *testing.T) {
	t.Parallel()

	client, _ := newClientDeliveryTestClient(t)
	firstResult := errors.New("first writer result")
	laterResult := errors.New("later writer result")

	client.completeWriter(firstResult)
	client.completeWriter(laterResult)

	err := client.WaitWriter(context.Background())
	if !errors.Is(err, firstResult) {
		t.Fatalf("WaitWriter() error = %v, want first result %v", err, firstResult)
	}
	if errors.Is(err, laterResult) {
		t.Fatalf("WaitWriter() error = %v, do not want later result %v", err, laterResult)
	}

	select {
	case <-client.writerDone:
	default:
		t.Fatal("writerDone is open after completion")
	}
}

func TestClientCloseWaitWriterReturnsContextCancellation(t *testing.T) {
	t.Parallel()

	client, _ := newClientDeliveryTestClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := client.WaitWriter(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("WaitWriter() error = %v, want context.Canceled", err)
	}

	client.completeWriter(nil)
}

func TestClientCloseConcurrentLifecycleAndCompletion(t *testing.T) {
	t.Parallel()

	const iterations = 100

	for iteration := 0; iteration < iterations; iteration++ {
		client, outbox := newClientDeliveryTestClient(t)
		if err := outbox.TryEnqueue([]byte("frame")); err != nil {
			t.Fatalf("iteration %d TryEnqueue() returned error: %v", iteration, err)
		}

		abortOneCause := errors.New("abort one")
		abortOneRequest := writerCloseRequest{
			code:   websocket.StatusInternalError,
			reason: "abort one",
		}
		abortTwoCause := errors.New("abort two")
		abortTwoRequest := writerCloseRequest{
			code:   websocket.StatusPolicyViolation,
			reason: "abort two",
		}
		writerResultOne := errors.New("writer result one")
		writerResultTwo := errors.New("writer result two")

		start := make(chan struct{})
		waitResult := make(chan error, 1)
		var operations sync.WaitGroup

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			client.RequestGracefulClose(
				websocket.StatusNormalClosure,
				"graceful one",
			)
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			client.RequestGracefulClose(
				websocket.StatusGoingAway,
				"graceful two",
			)
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			client.AbortDelivery(
				abortOneCause,
				abortOneRequest.code,
				abortOneRequest.reason,
			)
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			client.AbortDelivery(
				abortTwoCause,
				abortTwoRequest.code,
				abortTwoRequest.reason,
			)
		}()

		for i := 0; i < 4; i++ {
			operations.Add(1)
			go func() {
				defer operations.Done()
				<-start
				client.closeRequestSnapshot()
			}()
		}

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			client.completeWriter(writerResultOne)
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			client.completeWriter(writerResultTwo)
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			waitResult <- client.WaitWriter(context.Background())
		}()

		close(start)
		operations.Wait()

		request := client.closeRequestSnapshot()
		switch request {
		case abortOneRequest:
			assertClientDeliveryAborted(t, client, outbox, abortOneCause)
		case abortTwoRequest:
			assertClientDeliveryAborted(t, client, outbox, abortTwoCause)
		default:
			t.Fatalf(
				"iteration %d close request = %#v, want one of the abort requests",
				iteration,
				request,
			)
		}

		writerErr := <-waitResult
		if !errors.Is(writerErr, writerResultOne) &&
			!errors.Is(writerErr, writerResultTwo) {
			t.Fatalf(
				"iteration %d writer result = %v, want one of the completion results",
				iteration,
				writerErr,
			)
		}
	}
}

func newClientDeliveryTestClient(t *testing.T) (*Client, *outbox) {
	t.Helper()

	outbox, err := newOutbox(OutboxLimits{
		MaxEntries:    8,
		MaxBytes:      8 * 1024,
		MaxFrameBytes: 1024,
		MaxAge:        time.Minute,
	})
	if err != nil {
		t.Fatalf("newOutbox() returned error: %v", err)
	}

	client := &Client{
		outbox:     outbox,
		writerDone: make(chan struct{}),
	}
	return client, outbox
}

func assertClientDeliveryAborted(
	t *testing.T,
	client *Client,
	outbox *outbox,
	wantCause error,
) {
	t.Helper()

	client.deliveryMu.Lock()
	state := client.deliveryState
	client.deliveryMu.Unlock()
	if state != clientDeliveryAborted {
		t.Fatalf("client delivery state = %v, want clientDeliveryAborted", state)
	}

	stats := outbox.Stats()
	if stats.state != outboxAborted ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 {
		t.Fatalf("outbox stats = %#v, want aborted and empty", stats)
	}

	outbox.mu.Lock()
	terminalErr := outbox.terminalErr
	outbox.mu.Unlock()
	if !errors.Is(terminalErr, ErrOutboxAborted) ||
		!errors.Is(terminalErr, wantCause) {
		t.Fatalf(
			"outbox terminal error = %v, want ErrOutboxAborted and cause %v",
			terminalErr,
			wantCause,
		)
	}
}
