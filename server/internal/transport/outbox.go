package transport

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

var (
	ErrOutboxClosed     = errors.New("outbox closed")
	ErrOutboxEntryLimit = errors.New("outbox entry limit exceeded")
	ErrOutboxByteLimit  = errors.New("outbox byte limit exceeded")
	ErrFrameTooLarge    = errors.New("outbound frame too large")
	ErrOutboxTooOld     = errors.New("oldest outbound frame exceeded maximum age")
	ErrOutboxAborted    = errors.New("outbox aborted")
)

var (
	ErrMaxEntriesTooSmall    = errors.New("max entries limit too small")
	ErrMaxBytesTooSmall      = errors.New("max bytes limit too small")
	ErrMaxFrameBytesTooSmall = errors.New("max frame bytes limit too small")
	ErrMaxFrameBytesTooBig   = errors.New("max frame bytes limit too big")
	ErrMaxAgeTooSmall        = errors.New("max age too small")
)

type OutboxLimits struct {
	MaxEntries    int
	MaxBytes      int
	MaxFrameBytes int
	MaxAge        time.Duration
}

type outboundFrame struct {
	payload     []byte
	admittedAt  time.Time
	enqueuedAt  time.Time
	reservation *frameReservation
}

type outboxState uint8

const (
	outboxOpen outboxState = iota
	outboxSealed
	outboxAborted
)

type outboxStats struct {
	state       outboxState
	entries     int
	queuedBytes int
	oldestAge   time.Duration
}

type outbox struct {
	mu sync.Mutex

	limits OutboxLimits
	slots  []outboundFrame

	head        int
	count       int
	queuedBytes int

	state       outboxState
	terminalErr error

	wake chan struct{}

	now func() time.Time
}

func validateLimits(limits OutboxLimits) error {
	switch {
	case limits.MaxEntries <= 0:
		return ErrMaxEntriesTooSmall
	case limits.MaxBytes <= 0:
		return ErrMaxBytesTooSmall
	case limits.MaxFrameBytes <= 0:
		return ErrMaxFrameBytesTooSmall
	case limits.MaxFrameBytes > limits.MaxBytes:
		return ErrMaxFrameBytesTooBig
	case limits.MaxAge <= 0:
		return ErrMaxAgeTooSmall
	default:
		return nil
	}
}

func newOutbox(limits OutboxLimits) (*outbox, error) {
	if err := validateLimits(limits); err != nil {
		return nil, err
	}
	return &outbox{
		limits: limits,
		slots:  make([]outboundFrame, limits.MaxEntries),
		wake:   make(chan struct{}, 1),
		now:    time.Now,
	}, nil
}

// signalLocked notifies a waiting consumer that the outbox state may have
// changed. The caller must hold o.mu.
func (o *outbox) signalLocked() {
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

// clearLocked removes all queued frame references and resets accounting.
// The caller must hold o.mu.
func (o *outbox) clearLocked() {
	for index := range o.slots {
		releaseReservedFrame(o.slots[index])
	}
	clear(o.slots)

	o.head = 0
	o.count = 0
	o.queuedBytes = 0
}

// abortLocked makes the outbox terminal, preserves the first failure cause,
// clears queued frames, and wakes a waiting consumer. The caller must hold o.mu.
func (o *outbox) abortLocked(cause error) error {
	if o.state == outboxAborted {
		if o.terminalErr != nil {
			return o.terminalErr
		}

		return ErrOutboxAborted
	}

	o.state = outboxAborted

	if cause == nil {
		o.terminalErr = ErrOutboxAborted
	} else {
		o.terminalErr = errors.Join(ErrOutboxAborted, cause)
	}

	o.clearLocked()
	o.signalLocked()

	return o.terminalErr
}

func (o *outbox) TryEnqueue(payload []byte) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	now := o.now()
	return o.tryEnqueueFrameLocked(outboundFrame{
		payload:    payload,
		admittedAt: now,
		enqueuedAt: now,
	})
}

func (o *outbox) TryEnqueueReserved(frame reservedFrame) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.tryEnqueueFrameLocked(frame)
}

func (o *outbox) tryEnqueueFrameLocked(frame outboundFrame) error {
	switch o.state {
	case outboxSealed:
		return ErrOutboxClosed
	case outboxAborted:
		if o.terminalErr != nil {
			return o.terminalErr
		}

		return ErrOutboxAborted
	}

	if len(frame.payload) > o.limits.MaxFrameBytes {
		return o.abortLocked(ErrFrameTooLarge)
	}

	now := o.now()
	if now.Sub(frame.admittedAt) > o.limits.MaxAge {
		return o.abortLocked(ErrOutboxTooOld)
	}
	if o.count > 0 {
		oldest := o.slots[o.head]
		if now.Sub(oldest.admittedAt) > o.limits.MaxAge {
			return o.abortLocked(ErrOutboxTooOld)
		}
	}

	if o.count >= o.limits.MaxEntries {
		return o.abortLocked(ErrOutboxEntryLimit)
	}

	if len(frame.payload) > o.limits.MaxBytes-o.queuedBytes {
		return o.abortLocked(ErrOutboxByteLimit)
	}

	wasEmpty := o.count == 0
	tail := (o.head + o.count) % len(o.slots)

	o.slots[tail] = frame
	o.count++
	o.queuedBytes += len(frame.payload)

	if wasEmpty {
		o.signalLocked()
	}
	return nil
}

func (o *outbox) Dequeue(ctx context.Context) (outboundFrame, error) {
	for {
		o.mu.Lock()

		if o.state == outboxAborted {
			err := o.terminalErr
			if err == nil {
				err = ErrOutboxAborted
			}

			o.mu.Unlock()
			return outboundFrame{}, err
		}

		if o.count > 0 {
			frame := o.slots[o.head]

			if o.now().Sub(frame.enqueuedAt) > o.limits.MaxAge {
				err := o.abortLocked(ErrOutboxTooOld)

				o.mu.Unlock()
				return outboundFrame{}, err
			}

			o.slots[o.head] = outboundFrame{}
			o.head = (o.head + 1) % len(o.slots)
			o.count--
			o.queuedBytes -= len(frame.payload)

			o.mu.Unlock()
			releaseReservedFrame(frame)
			return frame, nil
		}

		if o.state == outboxSealed {
			o.mu.Unlock()
			return outboundFrame{}, io.EOF
		}

		wake := o.wake
		o.mu.Unlock()

		select {
		case <-ctx.Done():
			return outboundFrame{}, ctx.Err()
		case <-wake:
		}
	}
}

func (o *outbox) Seal() {
	o.mu.Lock()
	defer o.mu.Unlock()

	// Sealing is idempotent. An aborted outbox cannot be returned to the
	// sealed state.
	if o.state != outboxOpen {
		return
	}

	o.state = outboxSealed
	o.signalLocked()
}

func (o *outbox) Abort(cause error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	// abortLocked preserves the first terminal error and is idempotent.
	o.abortLocked(cause)
}

func (o *outbox) Stats() outboxStats {
	o.mu.Lock()
	defer o.mu.Unlock()

	stats := outboxStats{
		state:       o.state,
		entries:     o.count,
		queuedBytes: o.queuedBytes,
	}

	if o.count == 0 {
		return stats
	}

	oldest := o.slots[o.head]
	age := o.now().Sub(oldest.admittedAt)

	// A test clock or wall-clock correction could move backwards. Queue age
	// is operational elapsed time and should never be reported as negative.
	if age > 0 {
		stats.oldestAge = age
	}

	return stats
}
