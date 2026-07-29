package transport

import (
	"sync"
	"time"
)

type clientPendingBudget struct {
	mu      sync.Mutex
	entries int
	bytes   int
	limits  OutboxLimits
}

type frameReservation struct {
	budget  *clientPendingBudget
	entries int
	bytes   int
	once    sync.Once
}

type deliveryReservation = frameReservation

type reservedFrame = outboundFrame

func (c *Client) reserveFreshFrame(
	payload []byte,
	admittedAt time.Time,
) (reservedFrame, error) {
	c.pendingBudget.mu.Lock()
	defer c.pendingBudget.mu.Unlock()

	limits := c.pendingBudget.limits
	if limits.MaxEntries == 0 {
		c.deliveryMu.Lock()
		if c.outbox != nil {
			limits = c.outbox.limits
			c.pendingBudget.limits = limits
		}
		c.deliveryMu.Unlock()
	}
	if len(payload) > limits.MaxFrameBytes {
		return reservedFrame{}, ErrFrameTooLarge
	}
	if c.pendingBudget.entries >= limits.MaxEntries {
		return reservedFrame{}, ErrOutboxEntryLimit
	}
	if len(payload) > limits.MaxBytes-c.pendingBudget.bytes {
		return reservedFrame{}, ErrOutboxByteLimit
	}

	reservation := &frameReservation{
		budget:  &c.pendingBudget,
		entries: 1,
		bytes:   len(payload),
	}
	c.pendingBudget.entries++
	c.pendingBudget.bytes += len(payload)
	return reservedFrame{
		payload:     payload,
		admittedAt:  admittedAt,
		enqueuedAt:  admittedAt,
		reservation: reservation,
	}, nil
}

func releaseReservedFrame(frame reservedFrame) {
	if frame.reservation == nil {
		return
	}
	frame.reservation.once.Do(func() {
		budget := frame.reservation.budget
		budget.mu.Lock()
		budget.entries -= frame.reservation.entries
		budget.bytes -= frame.reservation.bytes
		budget.mu.Unlock()
	})
}

func (c *Client) pendingBudgetSnapshot() (entries int, bytes int) {
	c.pendingBudget.mu.Lock()
	defer c.pendingBudget.mu.Unlock()
	return c.pendingBudget.entries, c.pendingBudget.bytes
}
