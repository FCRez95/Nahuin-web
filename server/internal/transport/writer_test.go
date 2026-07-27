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

var _ clientSocketWriter = (*websocket.Conn)(nil)

func TestClientWriterWritesFIFOWithFreshDeadlinesAndGracefulDrain(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	payloads := [][]byte{
		[]byte("first"),
		[]byte("second"),
		[]byte("third"),
	}
	for _, payload := range payloads {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("TryEnqueue(%q) returned error: %v", payload, err)
		}
	}
	outbox.Seal()

	var previousWriteContext context.Context
	socket := &fakeClientSocketWriter{}
	socket.write = func(ctx context.Context, _ websocket.MessageType, _ []byte) error {
		if err := ctx.Err(); err != nil {
			return errors.New("writer supplied a context that was already done")
		}
		if previousWriteContext != nil &&
			!errors.Is(previousWriteContext.Err(), context.Canceled) {
			return errors.New("previous write context was not canceled before the next write")
		}
		previousWriteContext = ctx
		return nil
	}

	config := WriterConfig{WriteTimeout: 250 * time.Millisecond}
	request := writerCloseRequest{
		code:   websocket.StatusNormalClosure,
		reason: "test complete",
	}

	startedAt := time.Now()
	err := runClientWriter(
		context.Background(),
		socket,
		outbox,
		config,
		fixedWriterCloseRequest(request),
	)
	finishedAt := time.Now()
	if err != nil {
		t.Fatalf("runClientWriter() returned error: %v", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != len(payloads) {
		t.Fatalf("write calls = %d, want %d", len(writes), len(payloads))
	}
	for i, write := range writes {
		if write.messageType != websocket.MessageText {
			t.Errorf(
				"write %d message type = %v, want MessageText",
				i,
				write.messageType,
			)
		}
		if string(write.payload) != string(payloads[i]) {
			t.Errorf(
				"write %d payload = %q, want %q",
				i,
				write.payload,
				payloads[i],
			)
		}
		if !write.hasDeadline {
			t.Errorf("write %d context has no deadline", i)
			continue
		}

		earliestDeadline := startedAt.Add(config.WriteTimeout)
		latestDeadline := finishedAt.Add(config.WriteTimeout)
		if write.deadline.Before(earliestDeadline) ||
			write.deadline.After(latestDeadline) {
			t.Errorf(
				"write %d deadline = %v, want between %v and %v",
				i,
				write.deadline,
				earliestDeadline,
				latestDeadline,
			)
		}
		if !errors.Is(write.ctx.Err(), context.Canceled) {
			t.Errorf(
				"write %d context error after completion = %v, want context.Canceled",
				i,
				write.ctx.Err(),
			)
		}
	}

	if len(closes) != 1 {
		t.Fatalf("graceful close calls = %d, want 1", len(closes))
	}
	if closes[0] != request {
		t.Fatalf("graceful close request = %#v, want %#v", closes[0], request)
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}

	stats := outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 {
		t.Fatalf("final outbox stats = %#v, want sealed and empty", stats)
	}
}

func TestClientWriterBlockedWriteLeavesLaterFrameQueuedUntilRelease(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	if err := outbox.TryEnqueue([]byte("in flight")); err != nil {
		t.Fatalf("TryEnqueue(first) returned error: %v", err)
	}

	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() {
			close(releaseWrite)
		})
	}
	t.Cleanup(release)

	writeCalls := 0
	socket := &fakeClientSocketWriter{
		write: func(context.Context, websocket.MessageType, []byte) error {
			writeCalls++
			if writeCalls == 1 {
				close(writeStarted)
				<-releaseWrite
			}
			return nil
		},
	}
	request := writerCloseRequest{
		code:   websocket.StatusNormalClosure,
		reason: "test complete",
	}
	result := make(chan error, 1)

	go func() {
		result <- runClientWriter(
			context.Background(),
			socket,
			outbox,
			WriterConfig{WriteTimeout: time.Second},
			fixedWriterCloseRequest(request),
		)
	}()

	waitForWriterSignal(t, writeStarted, "first socket write to block")

	if err := outbox.TryEnqueue([]byte("still queued")); err != nil {
		t.Fatalf("TryEnqueue(second) while writer was blocked returned error: %v", err)
	}
	outbox.Seal()

	stats := outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 1 ||
		stats.queuedBytes != len("still queued") {
		t.Fatalf(
			"stats while first write is blocked = %#v, want one sealed queued frame",
			stats,
		)
	}

	release()
	if err := waitForWriterResult(t, result); err != nil {
		t.Fatalf("runClientWriter() returned error: %v", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 2 {
		t.Fatalf("write calls = %d, want 2", len(writes))
	}
	if string(writes[0].payload) != "in flight" ||
		string(writes[1].payload) != "still queued" {
		t.Fatalf(
			"write payloads = [%q, %q], want [in flight, still queued]",
			writes[0].payload,
			writes[1].payload,
		)
	}
	if len(closes) != 1 || closes[0] != request {
		t.Fatalf("graceful close calls = %#v, want [%#v]", closes, request)
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}
}

func TestClientWriterWriteFailureAbortsWithoutRetryAndClosesNow(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	for _, payload := range [][]byte{
		[]byte("attempted"),
		[]byte("discarded-one"),
		[]byte("discarded-two"),
	} {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("TryEnqueue(%q) returned error: %v", payload, err)
		}
	}

	writeFailure := errors.New("unknown partial socket write")
	socket := &fakeClientSocketWriter{
		write: func(context.Context, websocket.MessageType, []byte) error {
			return writeFailure
		},
	}

	err := runClientWriter(
		context.Background(),
		socket,
		outbox,
		WriterConfig{WriteTimeout: time.Second},
		fixedWriterCloseRequest(writerCloseRequest{
			code:   websocket.StatusNormalClosure,
			reason: "must not be used",
		}),
	)
	if !errors.Is(err, ErrClientWriteFailed) {
		t.Fatalf("runClientWriter() error = %v, want ErrClientWriteFailed", err)
	}
	if !errors.Is(err, writeFailure) {
		t.Fatalf("runClientWriter() error = %v, want write failure %v", err, writeFailure)
	}
	if errors.Is(err, ErrClientWriteTimeout) {
		t.Fatalf("runClientWriter() error = %v, do not want ErrClientWriteTimeout", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 1 {
		t.Fatalf("write calls = %d, want exactly 1 with no retry", len(writes))
	}
	if string(writes[0].payload) != "attempted" {
		t.Fatalf("attempted payload = %q, want %q", writes[0].payload, "attempted")
	}
	if len(closes) != 0 {
		t.Fatalf("graceful close calls = %d, want 0", len(closes))
	}
	if closeNowCalls != 1 {
		t.Fatalf("CloseNow calls = %d, want 1", closeNowCalls)
	}

	stats := outbox.Stats()
	if stats.state != outboxAborted ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 {
		t.Fatalf("final outbox stats = %#v, want aborted and empty", stats)
	}

	outbox.mu.Lock()
	terminalErr := outbox.terminalErr
	outbox.mu.Unlock()
	if !errors.Is(terminalErr, ErrOutboxAborted) ||
		!errors.Is(terminalErr, ErrClientWriteFailed) ||
		!errors.Is(terminalErr, writeFailure) {
		t.Fatalf(
			"outbox terminal error = %v, want abort, write classification, and original cause",
			terminalErr,
		)
	}

	enqueueErr := outbox.TryEnqueue([]byte("after failure"))
	if enqueueErr != terminalErr {
		t.Fatalf(
			"TryEnqueue() after failure error = %v, want preserved terminal error %v",
			enqueueErr,
			terminalErr,
		)
	}
}

func TestClientWriterClassifiesWriteTimeout(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	if err := outbox.TryEnqueue([]byte("times out")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	socket := &fakeClientSocketWriter{
		write: func(context.Context, websocket.MessageType, []byte) error {
			return context.DeadlineExceeded
		},
	}

	err := runClientWriter(
		context.Background(),
		socket,
		outbox,
		WriterConfig{WriteTimeout: time.Second},
		fixedWriterCloseRequest(writerCloseRequest{
			code: websocket.StatusNormalClosure,
		}),
	)
	if !errors.Is(err, ErrClientWriteFailed) {
		t.Fatalf("runClientWriter() error = %v, want ErrClientWriteFailed", err)
	}
	if !errors.Is(err, ErrClientWriteTimeout) {
		t.Fatalf("runClientWriter() error = %v, want ErrClientWriteTimeout", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("runClientWriter() error = %v, want context.DeadlineExceeded", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 1 {
		t.Fatalf("write calls = %d, want 1", len(writes))
	}
	if len(closes) != 0 {
		t.Fatalf("graceful close calls = %d, want 0", len(closes))
	}
	if closeNowCalls != 1 {
		t.Fatalf("CloseNow calls = %d, want 1", closeNowCalls)
	}
}

func TestClientWriterPreservesImmediateCloseFailure(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	if err := outbox.TryEnqueue([]byte("frame")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	writeFailure := errors.New("write failed")
	closeFailure := errors.New("immediate close failed")
	socket := &fakeClientSocketWriter{
		write: func(context.Context, websocket.MessageType, []byte) error {
			return writeFailure
		},
		closeNowErr: closeFailure,
	}

	err := runClientWriter(
		context.Background(),
		socket,
		outbox,
		WriterConfig{WriteTimeout: time.Second},
		fixedWriterCloseRequest(writerCloseRequest{
			code: websocket.StatusNormalClosure,
		}),
	)
	if !errors.Is(err, ErrClientWriteFailed) ||
		!errors.Is(err, writeFailure) ||
		!errors.Is(err, closeFailure) {
		t.Fatalf(
			"runClientWriter() error = %v, want write classification, write cause, and close cause",
			err,
		)
	}

	_, closes, closeNowCalls := socket.snapshot()
	if len(closes) != 0 {
		t.Fatalf("graceful close calls = %d, want 0", len(closes))
	}
	if closeNowCalls != 1 {
		t.Fatalf("CloseNow calls = %d, want 1", closeNowCalls)
	}
}

func TestClientWriterMapsTerminalOutboxFailuresToGracefulClose(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		cause       error
		wantRequest writerCloseRequest
	}{
		{
			name:  "entry limit means client too slow",
			cause: ErrOutboxEntryLimit,
			wantRequest: writerCloseRequest{
				code:   websocket.StatusPolicyViolation,
				reason: clientTooSlowCloseReason,
			},
		},
		{
			name:  "byte limit means client too slow",
			cause: ErrOutboxByteLimit,
			wantRequest: writerCloseRequest{
				code:   websocket.StatusPolicyViolation,
				reason: clientTooSlowCloseReason,
			},
		},
		{
			name:  "age limit means client too slow",
			cause: ErrOutboxTooOld,
			wantRequest: writerCloseRequest{
				code:   websocket.StatusPolicyViolation,
				reason: clientTooSlowCloseReason,
			},
		},
		{
			name:  "oversized frame means delivery failure",
			cause: ErrFrameTooLarge,
			wantRequest: writerCloseRequest{
				code:   websocket.StatusInternalError,
				reason: deliveryFailedCloseReason,
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			outbox := newWriterTestOutbox(t)
			outbox.Abort(test.cause)

			socket := &fakeClientSocketWriter{}
			err := runClientWriter(
				context.Background(),
				socket,
				outbox,
				WriterConfig{WriteTimeout: time.Second},
				fixedWriterCloseRequest(writerCloseRequest{
					code:   websocket.StatusNormalClosure,
					reason: "must be overridden",
				}),
			)
			if !errors.Is(err, ErrOutboxAborted) {
				t.Fatalf("runClientWriter() error = %v, want ErrOutboxAborted", err)
			}
			if !errors.Is(err, test.cause) {
				t.Fatalf("runClientWriter() error = %v, want cause %v", err, test.cause)
			}

			writes, closes, closeNowCalls := socket.snapshot()
			if len(writes) != 0 {
				t.Fatalf("write calls = %d, want 0", len(writes))
			}
			if len(closes) != 1 {
				t.Fatalf("graceful close calls = %d, want 1", len(closes))
			}
			if closes[0] != test.wantRequest {
				t.Fatalf(
					"graceful close request = %#v, want %#v",
					closes[0],
					test.wantRequest,
				)
			}
			if closeNowCalls != 0 {
				t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
			}
		})
	}
}

func TestClientWriterUsesRequestedCloseForNonLimitAbort(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	abortCause := errors.New("server delivery stopped")
	outbox.Abort(abortCause)

	request := writerCloseRequest{
		code:   websocket.StatusGoingAway,
		reason: "server shutting down",
	}
	socket := &fakeClientSocketWriter{}

	err := runClientWriter(
		context.Background(),
		socket,
		outbox,
		WriterConfig{WriteTimeout: time.Second},
		fixedWriterCloseRequest(request),
	)
	if !errors.Is(err, ErrOutboxAborted) ||
		!errors.Is(err, abortCause) {
		t.Fatalf(
			"runClientWriter() error = %v, want ErrOutboxAborted and cause %v",
			err,
			abortCause,
		)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 0 {
		t.Fatalf("write calls = %d, want 0", len(writes))
	}
	if len(closes) != 1 || closes[0] != request {
		t.Fatalf("graceful close calls = %#v, want [%#v]", closes, request)
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}
}

func TestClientWriterPreservesGracefulCloseFailureAfterDrain(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	outbox.Seal()

	closeFailure := errors.New("graceful close failed")
	socket := &fakeClientSocketWriter{
		closeErr: closeFailure,
	}

	err := runClientWriter(
		context.Background(),
		socket,
		outbox,
		WriterConfig{WriteTimeout: time.Second},
		fixedWriterCloseRequest(writerCloseRequest{
			code:   websocket.StatusNormalClosure,
			reason: "complete",
		}),
	)
	if !errors.Is(err, closeFailure) {
		t.Fatalf("runClientWriter() error = %v, want close failure %v", err, closeFailure)
	}
	if errors.Is(err, io.EOF) {
		t.Fatalf("runClientWriter() error = %v, do not want successful drain io.EOF", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 0 {
		t.Fatalf("write calls = %d, want 0", len(writes))
	}
	if len(closes) != 1 {
		t.Fatalf("graceful close calls = %d, want 1", len(closes))
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}
}

func TestClientWriterCancellationCompletesWithoutLeak(t *testing.T) {
	t.Parallel()

	outbox := newWriterTestOutbox(t)
	baseCtx, cancel := context.WithCancel(context.Background())
	ctx := &writerObservedContext{
		Context:  baseCtx,
		observed: make(chan struct{}),
	}
	request := writerCloseRequest{
		code:   websocket.StatusGoingAway,
		reason: "connection stopped",
	}
	socket := &fakeClientSocketWriter{}
	result := make(chan error, 1)

	go func() {
		result <- runClientWriter(
			ctx,
			socket,
			outbox,
			WriterConfig{WriteTimeout: time.Second},
			fixedWriterCloseRequest(request),
		)
	}()

	waitForWriterSignal(t, ctx.observed, "writer to begin waiting on the empty outbox")
	cancel()

	err := waitForWriterResult(t, result)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("runClientWriter() error = %v, want context.Canceled", err)
	}

	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 0 {
		t.Fatalf("write calls = %d, want 0", len(writes))
	}
	if len(closes) != 1 || closes[0] != request {
		t.Fatalf("graceful close calls = %#v, want [%#v]", closes, request)
	}
	if closeNowCalls != 0 {
		t.Fatalf("CloseNow calls = %d, want 0", closeNowCalls)
	}
}

type fakeClientSocketWrite struct {
	ctx         context.Context
	messageType websocket.MessageType
	payload     []byte
	deadline    time.Time
	hasDeadline bool
}

type fakeClientSocketWriter struct {
	mu sync.Mutex

	writes        []fakeClientSocketWrite
	closes        []writerCloseRequest
	closeNowCalls int

	write       func(context.Context, websocket.MessageType, []byte) error
	closeErr    error
	closeNowErr error
}

func (f *fakeClientSocketWriter) Write(
	ctx context.Context,
	messageType websocket.MessageType,
	payload []byte,
) error {
	deadline, hasDeadline := ctx.Deadline()

	f.mu.Lock()
	f.writes = append(f.writes, fakeClientSocketWrite{
		ctx:         ctx,
		messageType: messageType,
		payload:     append([]byte(nil), payload...),
		deadline:    deadline,
		hasDeadline: hasDeadline,
	})
	write := f.write
	f.mu.Unlock()

	if write == nil {
		return nil
	}
	return write(ctx, messageType, payload)
}

func (f *fakeClientSocketWriter) Close(
	code websocket.StatusCode,
	reason string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.closes = append(f.closes, writerCloseRequest{
		code:   code,
		reason: reason,
	})
	return f.closeErr
}

func (f *fakeClientSocketWriter) CloseNow() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.closeNowCalls++
	return f.closeNowErr
}

func (f *fakeClientSocketWriter) snapshot() (
	[]fakeClientSocketWrite,
	[]writerCloseRequest,
	int,
) {
	f.mu.Lock()
	defer f.mu.Unlock()

	writes := append([]fakeClientSocketWrite(nil), f.writes...)
	closes := append([]writerCloseRequest(nil), f.closes...)
	return writes, closes, f.closeNowCalls
}

type writerObservedContext struct {
	context.Context
	once     sync.Once
	observed chan struct{}
}

func (c *writerObservedContext) Done() <-chan struct{} {
	c.once.Do(func() {
		close(c.observed)
	})
	return c.Context.Done()
}

func newWriterTestOutbox(t *testing.T) *outbox {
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
	return outbox
}

func fixedWriterCloseRequest(
	request writerCloseRequest,
) func() writerCloseRequest {
	return func() writerCloseRequest {
		return request
	}
}

func waitForWriterSignal(t *testing.T, signal <-chan struct{}, description string) {
	t.Helper()

	select {
	case <-signal:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", description)
	}
}

func waitForWriterResult(t *testing.T, result <-chan error) error {
	t.Helper()

	select {
	case err := <-result:
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for writer completion")
		return nil
	}
}
