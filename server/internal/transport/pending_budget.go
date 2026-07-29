package transport

import (
	"sync"
	"time"
)

type clientPendingBudget struct {
	mu sync.Mutex

	entries  int
	bytes    int
	classes  [3]budgetClassTotals
	inFlight budgetClassTotals

	limits   OutboxLimits
	semantic SemanticDeliveryConfig
	global   *globalDeliveryBudget
}

type budgetClassTotals struct {
	entries int
	bytes   int
}

type deliveryReservation struct {
	mu sync.Mutex

	budget         *clientPendingBudget
	class          deliveryClass
	entries        int
	logicalBytes   int
	firstPendingAt time.Time
	inFlight       bool
	released       bool
}

type frameReservation = deliveryReservation
type reservedFrame = outboundFrame

func (c *Client) reserveFreshFrame(
	payload []byte,
	admittedAt time.Time,
) (reservedFrame, error) {
	reservation, err := c.reserveDelivery(
		deliveryOrdered,
		1,
		len(payload),
		admittedAt,
	)
	if err != nil {
		return reservedFrame{}, err
	}
	return reservedFrame{
		payload:     payload,
		admittedAt:  admittedAt,
		enqueuedAt:  admittedAt,
		reservation: reservation,
	}, nil
}

func (c *Client) reserveDelivery(
	class deliveryClass,
	entries int,
	logicalBytes int,
	firstPendingAt time.Time,
) (*deliveryReservation, error) {
	if c == nil || entries <= 0 || logicalBytes < 0 {
		return nil, ErrClientDeliveryNotInitialized
	}

	budget := &c.pendingBudget
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.ensureLimitsLocked(c)

	if err := budget.canAddLocked(class, entries, logicalBytes); err != nil {
		return nil, err
	}
	if budget.global != nil {
		if err := budget.global.tryReserve(class, entries, logicalBytes); err != nil {
			return nil, err
		}
	}

	budget.entries += entries
	budget.bytes += logicalBytes
	budget.classes[class].entries += entries
	budget.classes[class].bytes += logicalBytes

	return &deliveryReservation{
		budget:         budget,
		class:          class,
		entries:        entries,
		logicalBytes:   logicalBytes,
		firstPendingAt: firstPendingAt,
	}, nil
}

func (b *clientPendingBudget) ensureLimitsLocked(client *Client) {
	if b.limits.MaxEntries != 0 {
		if b.semantic == (SemanticDeliveryConfig{}) {
			b.semantic = semanticDefaultsForOutbox(b.limits)
		}
		return
	}

	client.deliveryMu.Lock()
	if client.outbox != nil {
		b.limits = client.outbox.limits
		b.semantic = client.outbox.semantic
	}
	client.deliveryMu.Unlock()
}

func (b *clientPendingBudget) canAddLocked(
	class deliveryClass,
	entries int,
	logicalBytes int,
) error {
	if logicalBytes > b.limits.MaxFrameBytes && entries == 1 {
		return ErrFrameTooLarge
	}
	if entries > b.limits.MaxEntries-b.entries {
		return ErrOutboxEntryLimit
	}
	if logicalBytes > b.limits.MaxBytes-b.bytes {
		return ErrOutboxByteLimit
	}

	if class != deliveryOrdered {
		nonorderedEntries := b.entries -
			b.classes[deliveryOrdered].entries
		nonorderedBytes := b.bytes -
			b.classes[deliveryOrdered].bytes
		if entries >
			b.limits.MaxEntries-
				b.semantic.OrderedReserveEntries-
				nonorderedEntries {
			return ErrOutboxEntryLimit
		}
		if logicalBytes >
			b.limits.MaxBytes-
				b.semantic.OrderedReserveBytes-
				nonorderedBytes {
			return ErrOutboxByteLimit
		}
	}
	if class == deliveryEphemeral {
		current := b.classes[deliveryEphemeral]
		if entries > b.semantic.EphemeralMaxEntries-current.entries {
			return ErrOutboxEntryLimit
		}
		if logicalBytes > b.semantic.EphemeralMaxBytes-current.bytes {
			return ErrOutboxByteLimit
		}
	}
	return nil
}

func (r *deliveryReservation) Resize(logicalBytes int) error {
	if r == nil {
		return nil
	}
	if logicalBytes < 0 {
		return ErrOutboxByteLimit
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.released {
		return ErrOutboxAborted
	}

	delta := logicalBytes - r.logicalBytes
	if delta == 0 {
		return nil
	}

	budget := r.budget
	budget.mu.Lock()
	defer budget.mu.Unlock()
	if delta > 0 {
		if err := budget.canAddLocked(r.class, 0, delta); err != nil {
			return err
		}
		if budget.global != nil {
			if err := budget.global.tryResize(r.class, delta); err != nil {
				return err
			}
		}
	} else if budget.global != nil {
		budget.global.release(r.class, 0, -delta)
	}

	budget.bytes += delta
	budget.classes[r.class].bytes += delta
	if r.inFlight {
		budget.inFlight.bytes += delta
	}
	r.logicalBytes = logicalBytes
	return nil
}

func (r *deliveryReservation) markInFlight() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.released || r.inFlight {
		return
	}
	r.budget.mu.Lock()
	r.budget.inFlight.entries += r.entries
	r.budget.inFlight.bytes += r.logicalBytes
	r.budget.mu.Unlock()
	r.inFlight = true
}

func (r *deliveryReservation) Release() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.released {
		return
	}
	r.released = true

	budget := r.budget
	budget.mu.Lock()
	budget.entries -= r.entries
	budget.bytes -= r.logicalBytes
	budget.classes[r.class].entries -= r.entries
	budget.classes[r.class].bytes -= r.logicalBytes
	if r.inFlight {
		budget.inFlight.entries -= r.entries
		budget.inFlight.bytes -= r.logicalBytes
	}
	budget.mu.Unlock()

	if budget.global != nil {
		budget.global.release(r.class, r.entries, r.logicalBytes)
	}
}

func releaseReservedFrame(frame reservedFrame) {
	if frame.reservation != nil {
		frame.reservation.Release()
	}
}

func releaseReservations(reservations []*deliveryReservation) {
	for _, reservation := range reservations {
		reservation.Release()
	}
}

func (c *Client) pendingBudgetSnapshot() (entries int, bytes int) {
	c.pendingBudget.mu.Lock()
	defer c.pendingBudget.mu.Unlock()
	return c.pendingBudget.entries, c.pendingBudget.bytes
}
