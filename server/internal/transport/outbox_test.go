package transport

import (
	"context"
	"errors"
	"io"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestNewOutboxValidatesLimits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		limits  OutboxLimits
		wantErr error
	}{
		{
			name: "valid limits",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      64,
				MaxFrameBytes: 32,
				MaxAge:        time.Second,
			},
		},
		{
			name: "max entries must be positive",
			limits: OutboxLimits{
				MaxEntries:    0,
				MaxBytes:      64,
				MaxFrameBytes: 32,
				MaxAge:        time.Second,
			},
			wantErr: ErrMaxEntriesTooSmall,
		},
		{
			name: "max bytes must be positive",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      0,
				MaxFrameBytes: 32,
				MaxAge:        time.Second,
			},
			wantErr: ErrMaxBytesTooSmall,
		},
		{
			name: "max frame bytes must be positive",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      64,
				MaxFrameBytes: 0,
				MaxAge:        time.Second,
			},
			wantErr: ErrMaxFrameBytesTooSmall,
		},
		{
			name: "max frame bytes cannot exceed max bytes",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      32,
				MaxFrameBytes: 33,
				MaxAge:        time.Second,
			},
			wantErr: ErrMaxFrameBytesTooBig,
		},
		{
			name: "max age must be positive",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      64,
				MaxFrameBytes: 32,
				MaxAge:        0,
			},
			wantErr: ErrMaxAgeTooSmall,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := newOutbox(test.limits)
			if test.wantErr == nil {
				if err != nil {
					t.Fatalf("newOutbox() returned unexpected error: %v", err)
				}
				if got == nil {
					t.Fatal("newOutbox() returned a nil outbox for valid limits")
				}
				return
			}

			if got != nil {
				t.Fatalf("newOutbox() = %#v, want nil after validation failure", got)
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("newOutbox() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestNewOutboxInitializesBoundedOpenQueue(t *testing.T) {
	t.Parallel()

	limits := testOutboxLimits()
	got := mustNewOutbox(t, limits)

	if got.limits != limits {
		t.Fatalf("limits = %#v, want %#v", got.limits, limits)
	}
	if len(got.slots) != limits.MaxEntries {
		t.Fatalf("len(slots) = %d, want %d", len(got.slots), limits.MaxEntries)
	}
	if cap(got.slots) != limits.MaxEntries {
		t.Fatalf("cap(slots) = %d, want %d", cap(got.slots), limits.MaxEntries)
	}
	if got.head != 0 || got.count != 0 || got.queuedBytes != 0 {
		t.Fatalf(
			"initial accounting = head:%d count:%d bytes:%d, want all zero",
			got.head,
			got.count,
			got.queuedBytes,
		)
	}
	if got.state != outboxOpen {
		t.Fatalf("state = %v, want outboxOpen", got.state)
	}
	if got.terminalErr != nil {
		t.Fatalf("terminalErr = %v, want nil", got.terminalErr)
	}
	if got.wake == nil {
		t.Fatal("wake channel is nil")
	}
	if cap(got.wake) != 1 {
		t.Fatalf("cap(wake) = %d, want 1", cap(got.wake))
	}
	if got.now == nil {
		t.Fatal("clock function is nil")
	}
}

func TestTryEnqueueStoresFramesAccountsAndSignalsEmptyTransition(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	enqueuedAt := time.Date(2026, time.July, 26, 12, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time {
		return enqueuedAt
	}

	first := []byte("first")
	if err := outbox.TryEnqueue(first); err != nil {
		t.Fatalf("TryEnqueue(first) returned error: %v", err)
	}

	if outbox.count != 1 {
		t.Fatalf("count after first enqueue = %d, want 1", outbox.count)
	}
	if outbox.queuedBytes != len(first) {
		t.Fatalf("queuedBytes after first enqueue = %d, want %d", outbox.queuedBytes, len(first))
	}
	if string(outbox.slots[0].payload) != string(first) {
		t.Fatalf("first stored payload = %q, want %q", outbox.slots[0].payload, first)
	}
	if !outbox.slots[0].enqueuedAt.Equal(enqueuedAt) {
		t.Fatalf("first enqueuedAt = %v, want %v", outbox.slots[0].enqueuedAt, enqueuedAt)
	}

	select {
	case <-outbox.wake:
	default:
		t.Fatal("first enqueue did not signal the empty-to-non-empty transition")
	}

	second := []byte("second")
	if err := outbox.TryEnqueue(second); err != nil {
		t.Fatalf("TryEnqueue(second) returned error: %v", err)
	}

	if outbox.count != 2 {
		t.Fatalf("count after second enqueue = %d, want 2", outbox.count)
	}
	wantBytes := len(first) + len(second)
	if outbox.queuedBytes != wantBytes {
		t.Fatalf("queuedBytes after second enqueue = %d, want %d", outbox.queuedBytes, wantBytes)
	}
	if string(outbox.slots[1].payload) != string(second) {
		t.Fatalf("second stored payload = %q, want %q", outbox.slots[1].payload, second)
	}

	select {
	case <-outbox.wake:
		t.Fatal("enqueue into an already non-empty outbox produced an extra wake signal")
	default:
	}
}

func TestTryEnqueueSharesImmutablePayloadStorage(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	payload := []byte("already encoded")

	if err := outbox.TryEnqueue(payload); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	stored := outbox.slots[0].payload
	if len(stored) == 0 {
		t.Fatal("stored payload is unexpectedly empty")
	}
	if &stored[0] != &payload[0] {
		t.Fatal("TryEnqueue() copied the payload; want shared immutable encoded bytes")
	}
}

func TestTryEnqueueAcceptsOldestFrameAtMaximumAge(t *testing.T) {
	t.Parallel()

	limits := testOutboxLimits()
	outbox := mustNewOutbox(t, limits)
	firstEnqueue := time.Date(2026, time.July, 26, 12, 0, 0, 0, time.UTC)
	now := firstEnqueue
	outbox.now = func() time.Time {
		return now
	}

	if err := outbox.TryEnqueue([]byte("first")); err != nil {
		t.Fatalf("TryEnqueue(first) returned error: %v", err)
	}

	now = firstEnqueue.Add(limits.MaxAge)
	if err := outbox.TryEnqueue([]byte("at-boundary")); err != nil {
		t.Fatalf("TryEnqueue() at the exact maximum age returned error: %v", err)
	}

	if outbox.state != outboxOpen {
		t.Fatalf("state = %v, want outboxOpen", outbox.state)
	}
	if outbox.count != 2 {
		t.Fatalf("count = %d, want 2", outbox.count)
	}
}

func TestTryEnqueueLimitFailureAbortsAndClears(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		limits  OutboxLimits
		trigger func(t *testing.T, outbox *outbox) error
		cause   error
	}{
		{
			name: "frame too large",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      16,
				MaxFrameBytes: 4,
				MaxAge:        time.Second,
			},
			trigger: func(t *testing.T, outbox *outbox) error {
				t.Helper()
				if err := outbox.TryEnqueue([]byte("kept")); err != nil {
					t.Fatalf("precondition enqueue returned error: %v", err)
				}
				return outbox.TryEnqueue([]byte("large"))
			},
			cause: ErrFrameTooLarge,
		},
		{
			name: "entry limit",
			limits: OutboxLimits{
				MaxEntries:    1,
				MaxBytes:      16,
				MaxFrameBytes: 8,
				MaxAge:        time.Second,
			},
			trigger: func(t *testing.T, outbox *outbox) error {
				t.Helper()
				if err := outbox.TryEnqueue([]byte("first")); err != nil {
					t.Fatalf("precondition enqueue returned error: %v", err)
				}
				return outbox.TryEnqueue([]byte("second"))
			},
			cause: ErrOutboxEntryLimit,
		},
		{
			name: "byte limit",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      5,
				MaxFrameBytes: 5,
				MaxAge:        time.Second,
			},
			trigger: func(t *testing.T, outbox *outbox) error {
				t.Helper()
				if err := outbox.TryEnqueue([]byte("abc")); err != nil {
					t.Fatalf("precondition enqueue returned error: %v", err)
				}
				return outbox.TryEnqueue([]byte("def"))
			},
			cause: ErrOutboxByteLimit,
		},
		{
			name: "oldest frame too old",
			limits: OutboxLimits{
				MaxEntries:    4,
				MaxBytes:      16,
				MaxFrameBytes: 8,
				MaxAge:        time.Second,
			},
			trigger: func(t *testing.T, outbox *outbox) error {
				t.Helper()
				firstEnqueue := time.Date(2026, time.July, 26, 12, 0, 0, 0, time.UTC)
				now := firstEnqueue
				outbox.now = func() time.Time {
					return now
				}
				if err := outbox.TryEnqueue([]byte("first")); err != nil {
					t.Fatalf("precondition enqueue returned error: %v", err)
				}
				now = firstEnqueue.Add(outbox.limits.MaxAge + time.Nanosecond)
				return outbox.TryEnqueue([]byte("second"))
			},
			cause: ErrOutboxTooOld,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			outbox := mustNewOutbox(t, test.limits)
			err := test.trigger(t, outbox)

			if !errors.Is(err, ErrOutboxAborted) {
				t.Fatalf("TryEnqueue() error = %v, want ErrOutboxAborted", err)
			}
			if !errors.Is(err, test.cause) {
				t.Fatalf("TryEnqueue() error = %v, want cause %v", err, test.cause)
			}
			if outbox.state != outboxAborted {
				t.Fatalf("state = %v, want outboxAborted", outbox.state)
			}
			if outbox.terminalErr != err {
				t.Fatalf("terminalErr = %v, want returned terminal error %v", outbox.terminalErr, err)
			}
			assertOutboxCleared(t, outbox)

			again := outbox.TryEnqueue([]byte("after-abort"))
			if again != err {
				t.Fatalf("TryEnqueue() after abort returned %v, want original terminal error %v", again, err)
			}
			assertOutboxCleared(t, outbox)
		})
	}
}

func TestTryEnqueueRejectsSealedOutboxWithoutMutation(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	outbox.state = outboxSealed

	err := outbox.TryEnqueue([]byte("rejected"))
	if !errors.Is(err, ErrOutboxClosed) {
		t.Fatalf("TryEnqueue() error = %v, want ErrOutboxClosed", err)
	}
	if outbox.state != outboxSealed {
		t.Fatalf("state = %v, want outboxSealed", outbox.state)
	}
	assertOutboxCleared(t, outbox)

	select {
	case <-outbox.wake:
		t.Fatal("rejected enqueue unexpectedly signaled the writer")
	default:
	}
}

func TestAbortLockedWithoutCauseIsIdempotentAndSignalsOnce(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())

	outbox.mu.Lock()
	first := outbox.abortLocked(nil)
	second := outbox.abortLocked(ErrFrameTooLarge)
	outbox.mu.Unlock()

	if !errors.Is(first, ErrOutboxAborted) {
		t.Fatalf("first abort error = %v, want ErrOutboxAborted", first)
	}
	if second != first {
		t.Fatalf("second abort error = %v, want original terminal error %v", second, first)
	}
	if errors.Is(second, ErrFrameTooLarge) {
		t.Fatalf("second abort changed the terminal cause: %v", second)
	}
	if outbox.state != outboxAborted {
		t.Fatalf("state = %v, want outboxAborted", outbox.state)
	}
	assertOutboxCleared(t, outbox)

	select {
	case <-outbox.wake:
	default:
		t.Fatal("abort did not signal the writer")
	}
	select {
	case <-outbox.wake:
		t.Fatal("idempotent abort produced an extra wake signal")
	default:
	}
}

func TestTryEnqueueConcurrentProducersAccountExactly(t *testing.T) {
	const producerCount = 64

	limits := OutboxLimits{
		MaxEntries:    producerCount,
		MaxBytes:      producerCount * 64,
		MaxFrameBytes: 64,
		MaxAge:        time.Hour,
	}
	outbox := mustNewOutbox(t, limits)
	enqueuedAt := time.Date(2026, time.July, 26, 12, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time {
		return enqueuedAt
	}

	payloads := make([][]byte, producerCount)
	wantBytes := 0
	for i := range payloads {
		payloads[i] = []byte("frame-" + strconv.Itoa(i))
		wantBytes += len(payloads[i])
	}

	var producers sync.WaitGroup
	errs := make(chan error, producerCount)
	for i := range payloads {
		producers.Add(1)
		go func(payload []byte) {
			defer producers.Done()
			errs <- outbox.TryEnqueue(payload)
		}(payloads[i])
	}
	producers.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent TryEnqueue() returned error: %v", err)
		}
	}

	if outbox.count != producerCount {
		t.Fatalf("count = %d, want %d", outbox.count, producerCount)
	}
	if outbox.queuedBytes != wantBytes {
		t.Fatalf("queuedBytes = %d, want %d", outbox.queuedBytes, wantBytes)
	}
	if outbox.state != outboxOpen {
		t.Fatalf("state = %v, want outboxOpen", outbox.state)
	}

	gotPayloads := make(map[string]int, producerCount)
	for i := 0; i < outbox.count; i++ {
		gotPayloads[string(outbox.slots[i].payload)]++
	}
	for _, payload := range payloads {
		if gotPayloads[string(payload)] != 1 {
			t.Fatalf("stored occurrences of %q = %d, want 1", payload, gotPayloads[string(payload)])
		}
	}

	select {
	case <-outbox.wake:
	default:
		t.Fatal("concurrent producers did not leave a wake signal")
	}
	select {
	case <-outbox.wake:
		t.Fatal("concurrent producers produced more than one coalesced wake signal")
	default:
	}
}

func TestDequeueReturnsFramesFIFOAndUpdatesAccounting(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	enqueuedAt := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time {
		return enqueuedAt
	}

	payloads := [][]byte{
		[]byte("a"),
		[]byte("bb"),
		[]byte("ccc"),
	}
	remainingBytes := 0
	for _, payload := range payloads {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("TryEnqueue(%q) returned error: %v", payload, err)
		}
		remainingBytes += len(payload)
	}

	for i, wantPayload := range payloads {
		releasedSlot := outbox.head
		frame := mustDequeue(t, outbox)
		remainingBytes -= len(wantPayload)

		if string(frame.payload) != string(wantPayload) {
			t.Fatalf("dequeue %d payload = %q, want %q", i, frame.payload, wantPayload)
		}
		if !frame.enqueuedAt.Equal(enqueuedAt) {
			t.Fatalf("dequeue %d enqueuedAt = %v, want %v", i, frame.enqueuedAt, enqueuedAt)
		}

		wantHead := (releasedSlot + 1) % len(outbox.slots)
		if outbox.head != wantHead {
			t.Fatalf("head after dequeue %d = %d, want %d", i, outbox.head, wantHead)
		}
		wantCount := len(payloads) - i - 1
		if outbox.count != wantCount {
			t.Fatalf("count after dequeue %d = %d, want %d", i, outbox.count, wantCount)
		}
		if outbox.queuedBytes != remainingBytes {
			t.Fatalf(
				"queuedBytes after dequeue %d = %d, want %d",
				i,
				outbox.queuedBytes,
				remainingBytes,
			)
		}

		released := outbox.slots[releasedSlot]
		if released.payload != nil {
			t.Fatalf("released slot %d payload = %q, want nil", releasedSlot, released.payload)
		}
		if !released.enqueuedAt.IsZero() {
			t.Fatalf(
				"released slot %d enqueuedAt = %v, want zero",
				releasedSlot,
				released.enqueuedAt,
			)
		}
	}
}

func TestDequeuePreservesFIFOAcrossRingWraparound(t *testing.T) {
	t.Parallel()

	limits := OutboxLimits{
		MaxEntries:    3,
		MaxBytes:      32,
		MaxFrameBytes: 16,
		MaxAge:        time.Minute,
	}
	outbox := mustNewOutbox(t, limits)
	enqueuedAt := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time {
		return enqueuedAt
	}

	for _, payload := range [][]byte{[]byte("A"), []byte("B"), []byte("C")} {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("initial TryEnqueue(%q) returned error: %v", payload, err)
		}
	}

	for _, want := range []string{"A", "B"} {
		frame := mustDequeue(t, outbox)
		if string(frame.payload) != want {
			t.Fatalf("initial Dequeue() payload = %q, want %q", frame.payload, want)
		}
	}

	for _, payload := range [][]byte{[]byte("D"), []byte("E")} {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("wrapped TryEnqueue(%q) returned error: %v", payload, err)
		}
	}

	if string(outbox.slots[2].payload) != "C" ||
		string(outbox.slots[0].payload) != "D" ||
		string(outbox.slots[1].payload) != "E" {
		t.Fatalf(
			"wrapped slots = [%q %q %q], want [D E C]",
			outbox.slots[0].payload,
			outbox.slots[1].payload,
			outbox.slots[2].payload,
		)
	}

	for _, want := range []string{"C", "D", "E"} {
		frame := mustDequeue(t, outbox)
		if string(frame.payload) != want {
			t.Fatalf("wrapped Dequeue() payload = %q, want %q", frame.payload, want)
		}
	}

	if outbox.count != 0 || outbox.queuedBytes != 0 {
		t.Fatalf(
			"final accounting = count:%d bytes:%d, want both zero",
			outbox.count,
			outbox.queuedBytes,
		)
	}
}

func TestDequeueOpenEmptyReturnsContextCancellation(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	frame, err := outbox.Dequeue(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Dequeue() error = %v, want context.Canceled", err)
	}
	assertZeroOutboundFrame(t, frame)

	if outbox.state != outboxOpen {
		t.Fatalf("state = %v, want outboxOpen", outbox.state)
	}
	if outbox.count != 0 || outbox.queuedBytes != 0 {
		t.Fatalf(
			"accounting after cancellation = count:%d bytes:%d, want both zero",
			outbox.count,
			outbox.queuedBytes,
		)
	}
}

func TestDequeueWakesWhenFrameIsEnqueued(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	enqueuedAt := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time {
		return enqueuedAt
	}

	baseCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ctx := &doneObservedContext{
		Context:  baseCtx,
		observed: make(chan struct{}),
	}
	result := make(chan dequeueResult, 1)

	go func() {
		frame, err := outbox.Dequeue(ctx)
		result <- dequeueResult{frame: frame, err: err}
	}()

	select {
	case <-ctx.observed:
	case <-time.After(time.Second):
		t.Fatal("Dequeue() did not begin waiting for a wake signal")
	}

	payload := []byte("wake me")
	if err := outbox.TryEnqueue(payload); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	select {
	case got := <-result:
		if got.err != nil {
			t.Fatalf("woken Dequeue() returned error: %v", got.err)
		}
		if string(got.frame.payload) != string(payload) {
			t.Fatalf("woken Dequeue() payload = %q, want %q", got.frame.payload, payload)
		}
		if !got.frame.enqueuedAt.Equal(enqueuedAt) {
			t.Fatalf("woken Dequeue() enqueuedAt = %v, want %v", got.frame.enqueuedAt, enqueuedAt)
		}
	case <-time.After(time.Second):
		t.Fatal("Dequeue() did not return after TryEnqueue() signaled it")
	}
}

func TestDequeueStaleHeadAbortsAndClears(t *testing.T) {
	t.Parallel()

	limits := testOutboxLimits()
	outbox := mustNewOutbox(t, limits)
	firstEnqueue := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	now := firstEnqueue
	outbox.now = func() time.Time {
		return now
	}

	for _, payload := range [][]byte{[]byte("first"), []byte("second")} {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("TryEnqueue(%q) returned error: %v", payload, err)
		}
	}

	now = firstEnqueue.Add(limits.MaxAge + time.Nanosecond)
	frame, err := outbox.Dequeue(context.Background())
	if !errors.Is(err, ErrOutboxAborted) {
		t.Fatalf("Dequeue() error = %v, want ErrOutboxAborted", err)
	}
	if !errors.Is(err, ErrOutboxTooOld) {
		t.Fatalf("Dequeue() error = %v, want ErrOutboxTooOld", err)
	}
	assertZeroOutboundFrame(t, frame)

	if outbox.state != outboxAborted {
		t.Fatalf("state = %v, want outboxAborted", outbox.state)
	}
	if outbox.terminalErr != err {
		t.Fatalf("terminalErr = %v, want returned terminal error %v", outbox.terminalErr, err)
	}
	assertOutboxCleared(t, outbox)

	againFrame, againErr := outbox.Dequeue(context.Background())
	if againErr != err {
		t.Fatalf("Dequeue() after abort returned %v, want original terminal error %v", againErr, err)
	}
	assertZeroOutboundFrame(t, againFrame)
	assertOutboxCleared(t, outbox)
}

func TestSealPreservesFramesRejectsEnqueueAndDrainsToEOF(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	enqueuedAt := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time {
		return enqueuedAt
	}

	payloads := [][]byte{[]byte("first"), []byte("second")}
	wantBytes := 0
	for _, payload := range payloads {
		if err := outbox.TryEnqueue(payload); err != nil {
			t.Fatalf("TryEnqueue(%q) returned error: %v", payload, err)
		}
		wantBytes += len(payload)
	}

	outbox.Seal()
	outbox.Seal()

	stats := outbox.Stats()
	if stats.state != outboxSealed {
		t.Fatalf("state after Seal() = %v, want outboxSealed", stats.state)
	}
	if stats.entries != len(payloads) {
		t.Fatalf("entries after Seal() = %d, want %d", stats.entries, len(payloads))
	}
	if stats.queuedBytes != wantBytes {
		t.Fatalf("queuedBytes after Seal() = %d, want %d", stats.queuedBytes, wantBytes)
	}
	if outbox.terminalErr != nil {
		t.Fatalf("terminalErr after Seal() = %v, want nil", outbox.terminalErr)
	}

	if err := outbox.TryEnqueue([]byte("rejected")); !errors.Is(err, ErrOutboxClosed) {
		t.Fatalf("TryEnqueue() after Seal() error = %v, want ErrOutboxClosed", err)
	}

	for _, wantPayload := range payloads {
		frame := mustDequeue(t, outbox)
		if string(frame.payload) != string(wantPayload) {
			t.Fatalf("Dequeue() payload = %q, want %q", frame.payload, wantPayload)
		}
	}

	frame, err := outbox.Dequeue(context.Background())
	if !errors.Is(err, io.EOF) {
		t.Fatalf("Dequeue() after sealed drain error = %v, want io.EOF", err)
	}
	assertZeroOutboundFrame(t, frame)

	stats = outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 ||
		stats.oldestAge != 0 {
		t.Fatalf("stats after sealed drain = %#v, want sealed with zero queue values", stats)
	}
}

func TestSealWakesBlockedEmptyDequeue(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	baseCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ctx := &doneObservedContext{
		Context:  baseCtx,
		observed: make(chan struct{}),
	}
	result := make(chan dequeueResult, 1)

	go func() {
		frame, err := outbox.Dequeue(ctx)
		result <- dequeueResult{frame: frame, err: err}
	}()

	select {
	case <-ctx.observed:
	case <-time.After(time.Second):
		t.Fatal("Dequeue() did not begin waiting before Seal()")
	}

	outbox.Seal()

	select {
	case got := <-result:
		if !errors.Is(got.err, io.EOF) {
			t.Fatalf("Dequeue() awakened by Seal() error = %v, want io.EOF", got.err)
		}
		assertZeroOutboundFrame(t, got.frame)
	case <-time.After(time.Second):
		t.Fatal("Seal() did not wake the blocked Dequeue()")
	}
}

func TestAbortFromSealedClearsAndPreservesFirstCause(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	if err := outbox.TryEnqueue([]byte("discarded")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}
	outbox.Seal()

	firstCause := errors.New("first abort cause")
	laterCause := errors.New("later abort cause")
	outbox.Abort(firstCause)
	terminalErr := outbox.terminalErr

	outbox.Abort(laterCause)
	outbox.Seal()

	if outbox.state != outboxAborted {
		t.Fatalf("state = %v, want outboxAborted", outbox.state)
	}
	if terminalErr == nil {
		t.Fatal("terminalErr is nil after Abort()")
	}
	if outbox.terminalErr != terminalErr {
		t.Fatalf("terminalErr changed from %v to %v", terminalErr, outbox.terminalErr)
	}
	if !errors.Is(terminalErr, ErrOutboxAborted) {
		t.Fatalf("terminalErr = %v, want ErrOutboxAborted", terminalErr)
	}
	if !errors.Is(terminalErr, firstCause) {
		t.Fatalf("terminalErr = %v, want first cause %v", terminalErr, firstCause)
	}
	if errors.Is(terminalErr, laterCause) {
		t.Fatalf("terminalErr = %v, unexpectedly contains later cause %v", terminalErr, laterCause)
	}
	assertOutboxCleared(t, outbox)

	if err := outbox.TryEnqueue([]byte("after-abort")); err != terminalErr {
		t.Fatalf("TryEnqueue() after Abort() error = %v, want terminal error %v", err, terminalErr)
	}

	frame, err := outbox.Dequeue(context.Background())
	if err != terminalErr {
		t.Fatalf("Dequeue() after Abort() error = %v, want terminal error %v", err, terminalErr)
	}
	assertZeroOutboundFrame(t, frame)

	stats := outbox.Stats()
	if stats.state != outboxAborted ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 ||
		stats.oldestAge != 0 {
		t.Fatalf("stats after Abort() = %#v, want aborted with zero queue values", stats)
	}
}

func TestAbortOpenWithoutCauseIsIdempotent(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())

	outbox.Abort(nil)
	outbox.Abort(errors.New("ignored later cause"))

	if outbox.state != outboxAborted {
		t.Fatalf("state = %v, want outboxAborted", outbox.state)
	}
	if outbox.terminalErr != ErrOutboxAborted {
		t.Fatalf("terminalErr = %v, want ErrOutboxAborted", outbox.terminalErr)
	}
	assertOutboxCleared(t, outbox)
}

func TestAbortWakesBlockedEmptyDequeue(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	baseCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ctx := &doneObservedContext{
		Context:  baseCtx,
		observed: make(chan struct{}),
	}
	result := make(chan dequeueResult, 1)

	go func() {
		frame, err := outbox.Dequeue(ctx)
		result <- dequeueResult{frame: frame, err: err}
	}()

	select {
	case <-ctx.observed:
	case <-time.After(time.Second):
		t.Fatal("Dequeue() did not begin waiting before Abort()")
	}

	cause := errors.New("delivery stopped")
	outbox.Abort(cause)

	select {
	case got := <-result:
		if !errors.Is(got.err, ErrOutboxAborted) {
			t.Fatalf("Dequeue() awakened by Abort() error = %v, want ErrOutboxAborted", got.err)
		}
		if !errors.Is(got.err, cause) {
			t.Fatalf("Dequeue() awakened by Abort() error = %v, want cause %v", got.err, cause)
		}
		assertZeroOutboundFrame(t, got.frame)
	case <-time.After(time.Second):
		t.Fatal("Abort() did not wake the blocked Dequeue()")
	}
}

func TestStatsSnapshotsQueueAndLifecycleState(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	firstEnqueue := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	now := firstEnqueue
	outbox.now = func() time.Time {
		return now
	}

	stats := outbox.Stats()
	if stats.state != outboxOpen ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 ||
		stats.oldestAge != 0 {
		t.Fatalf("initial stats = %#v, want open with zero queue values", stats)
	}

	first := []byte("abc")
	if err := outbox.TryEnqueue(first); err != nil {
		t.Fatalf("TryEnqueue(first) returned error: %v", err)
	}

	now = firstEnqueue.Add(250 * time.Millisecond)
	second := []byte("de")
	if err := outbox.TryEnqueue(second); err != nil {
		t.Fatalf("TryEnqueue(second) returned error: %v", err)
	}

	stats = outbox.Stats()
	if stats.state != outboxOpen ||
		stats.entries != 2 ||
		stats.queuedBytes != len(first)+len(second) ||
		stats.oldestAge != 250*time.Millisecond {
		t.Fatalf("queued stats = %#v, want open entries:2 bytes:5 oldestAge:250ms", stats)
	}

	frame := mustDequeue(t, outbox)
	if string(frame.payload) != string(first) {
		t.Fatalf("Dequeue() payload = %q, want %q", frame.payload, first)
	}

	stats = outbox.Stats()
	if stats.state != outboxOpen ||
		stats.entries != 1 ||
		stats.queuedBytes != len(second) ||
		stats.oldestAge != 0 {
		t.Fatalf("stats after first dequeue = %#v, want open entries:1 bytes:2 oldestAge:0", stats)
	}

	now = firstEnqueue.Add(500 * time.Millisecond)
	outbox.Seal()
	stats = outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 1 ||
		stats.queuedBytes != len(second) ||
		stats.oldestAge != 250*time.Millisecond {
		t.Fatalf("sealed stats = %#v, want sealed entries:1 bytes:2 oldestAge:250ms", stats)
	}

	mustDequeue(t, outbox)
	stats = outbox.Stats()
	if stats.state != outboxSealed ||
		stats.entries != 0 ||
		stats.queuedBytes != 0 ||
		stats.oldestAge != 0 {
		t.Fatalf("drained sealed stats = %#v, want sealed with zero queue values", stats)
	}
}

func TestStatsClampsBackwardClockToZero(t *testing.T) {
	t.Parallel()

	outbox := mustNewOutbox(t, testOutboxLimits())
	enqueuedAt := time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
	now := enqueuedAt
	outbox.now = func() time.Time {
		return now
	}

	if err := outbox.TryEnqueue([]byte("frame")); err != nil {
		t.Fatalf("TryEnqueue() returned error: %v", err)
	}

	now = enqueuedAt.Add(-time.Second)
	stats := outbox.Stats()
	if stats.oldestAge != 0 {
		t.Fatalf("oldestAge with backward clock = %v, want zero", stats.oldestAge)
	}
}

func TestOutboxConcurrentEnqueueSealAbortAndStats(t *testing.T) {
	const (
		iterations    = 20
		producerCount = 32
	)

	for iteration := 0; iteration < iterations; iteration++ {
		limits := OutboxLimits{
			MaxEntries:    producerCount,
			MaxBytes:      producerCount * 64,
			MaxFrameBytes: 64,
			MaxAge:        time.Hour,
		}
		outbox := mustNewOutbox(t, limits)
		abortCause := errors.New("concurrent abort")
		start := make(chan struct{})
		enqueueResults := make(chan error, producerCount)

		var operations sync.WaitGroup
		for producer := 0; producer < producerCount; producer++ {
			payload := []byte("frame-" + strconv.Itoa(producer))
			operations.Add(1)
			go func() {
				defer operations.Done()
				<-start
				enqueueResults <- outbox.TryEnqueue(payload)
			}()
		}

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			for i := 0; i < 5; i++ {
				outbox.Seal()
			}
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			for i := 0; i < 5; i++ {
				outbox.Abort(abortCause)
			}
		}()

		operations.Add(1)
		go func() {
			defer operations.Done()
			<-start
			for i := 0; i < producerCount; i++ {
				outbox.Stats()
			}
		}()

		close(start)
		operations.Wait()
		close(enqueueResults)

		for err := range enqueueResults {
			if err == nil {
				continue
			}
			if errors.Is(err, ErrOutboxClosed) || errors.Is(err, ErrOutboxAborted) {
				continue
			}
			t.Fatalf("iteration %d concurrent TryEnqueue() error = %v", iteration, err)
		}

		if outbox.state != outboxAborted {
			t.Fatalf("iteration %d state = %v, want outboxAborted", iteration, outbox.state)
		}
		if !errors.Is(outbox.terminalErr, ErrOutboxAborted) {
			t.Fatalf(
				"iteration %d terminalErr = %v, want ErrOutboxAborted",
				iteration,
				outbox.terminalErr,
			)
		}
		if !errors.Is(outbox.terminalErr, abortCause) {
			t.Fatalf(
				"iteration %d terminalErr = %v, want abort cause %v",
				iteration,
				outbox.terminalErr,
				abortCause,
			)
		}
		assertOutboxCleared(t, outbox)

		stats := outbox.Stats()
		if stats.state != outboxAborted ||
			stats.entries != 0 ||
			stats.queuedBytes != 0 ||
			stats.oldestAge != 0 {
			t.Fatalf(
				"iteration %d final stats = %#v, want aborted with zero queue values",
				iteration,
				stats,
			)
		}
	}
}

func testOutboxLimits() OutboxLimits {
	return OutboxLimits{
		MaxEntries:    4,
		MaxBytes:      64,
		MaxFrameBytes: 32,
		MaxAge:        time.Second,
	}
}

func mustNewOutbox(t *testing.T, limits OutboxLimits) *outbox {
	t.Helper()

	outbox, err := newOutbox(limits)
	if err != nil {
		t.Fatalf("newOutbox() returned error: %v", err)
	}
	return outbox
}

func mustDequeue(t *testing.T, outbox *outbox) outboundFrame {
	t.Helper()

	frame, err := outbox.Dequeue(context.Background())
	if err != nil {
		t.Fatalf("Dequeue() returned error: %v", err)
	}
	return frame
}

func assertZeroOutboundFrame(t *testing.T, frame outboundFrame) {
	t.Helper()

	if frame.payload != nil {
		t.Fatalf("frame payload = %q, want nil", frame.payload)
	}
	if !frame.enqueuedAt.IsZero() {
		t.Fatalf("frame enqueuedAt = %v, want zero", frame.enqueuedAt)
	}
}

func assertOutboxCleared(t *testing.T, outbox *outbox) {
	t.Helper()

	if outbox.head != 0 || outbox.count != 0 || outbox.queuedBytes != 0 {
		t.Fatalf(
			"cleared accounting = head:%d count:%d bytes:%d, want all zero",
			outbox.head,
			outbox.count,
			outbox.queuedBytes,
		)
	}
	for i, frame := range outbox.slots {
		if frame.payload != nil {
			t.Fatalf("slot %d payload = %q, want nil", i, frame.payload)
		}
		if !frame.enqueuedAt.IsZero() {
			t.Fatalf("slot %d enqueuedAt = %v, want zero", i, frame.enqueuedAt)
		}
	}
}

type dequeueResult struct {
	frame outboundFrame
	err   error
}

type doneObservedContext struct {
	context.Context
	once     sync.Once
	observed chan struct{}
}

func (c *doneObservedContext) Done() <-chan struct{} {
	c.once.Do(func() {
		close(c.observed)
	})
	return c.Context.Done()
}
