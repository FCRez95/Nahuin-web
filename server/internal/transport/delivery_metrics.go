package transport

import (
	"errors"
	"sync/atomic"
	"time"
)

type deliveryMetrics struct {
	activeWriters atomic.Int64

	enqueueAttempts atomic.Uint64
	acceptedFrames  atomic.Uint64
	rejectedClosed  atomic.Uint64
	rejectedFrame   atomic.Uint64
	rejectedTooOld  atomic.Uint64
	rejectedEntries atomic.Uint64
	rejectedBytes   atomic.Uint64
	rejectedAborted atomic.Uint64

	writeAttempts      atomic.Uint64
	successfulWrites   atomic.Uint64
	writeTimeouts      atomic.Uint64
	otherWriteFailures atomic.Uint64
}

type deliveryMetricsSnapshot struct {
	ActiveWriters             int64                     `json:"activeWriters"`
	CurrentQueuedFrames       int                       `json:"currentQueuedFrames"`
	CurrentQueuedBytes        int                       `json:"currentQueuedBytes"`
	MaxCurrentOldestAgeMillis int64                     `json:"maxCurrentOldestAgeMilliseconds"`
	EnqueueAttempts           uint64                    `json:"enqueueAttempts"`
	AcceptedFrames            uint64                    `json:"acceptedFrames"`
	Rejections                deliveryRejectionSnapshot `json:"rejections"`
	WriteAttempts             uint64                    `json:"writeAttempts"`
	SuccessfulWrites          uint64                    `json:"successfulWrites"`
	WriteTimeouts             uint64                    `json:"writeTimeouts"`
	OtherWriteFailures        uint64                    `json:"otherWriteFailures"`
}

type deliveryRejectionSnapshot struct {
	Closed        uint64 `json:"closed"`
	FrameTooLarge uint64 `json:"frame_too_large"`
	TooOld        uint64 `json:"too_old"`
	EntryLimit    uint64 `json:"entry_limit"`
	ByteLimit     uint64 `json:"byte_limit"`
	Aborted       uint64 `json:"aborted"`
}

func (m *deliveryMetrics) recordEnqueueAttempt() {
	m.enqueueAttempts.Add(1)
}

func (m *deliveryMetrics) recordEnqueueResult(err error) {
	if err == nil {
		m.acceptedFrames.Add(1)
		return
	}

	switch {
	case errors.Is(err, ErrOutboxClosed),
		errors.Is(err, ErrClientDeliveryNotInitialized):
		m.rejectedClosed.Add(1)
	case errors.Is(err, ErrFrameTooLarge):
		m.rejectedFrame.Add(1)
	case errors.Is(err, ErrOutboxTooOld):
		m.rejectedTooOld.Add(1)
	case errors.Is(err, ErrOutboxEntryLimit):
		m.rejectedEntries.Add(1)
	case errors.Is(err, ErrOutboxByteLimit):
		m.rejectedBytes.Add(1)
	default:
		m.rejectedAborted.Add(1)
	}
}

func (m *deliveryMetrics) writerStarted() {
	m.activeWriters.Add(1)
}

func (m *deliveryMetrics) writerFinished() {
	m.activeWriters.Add(-1)
}

func (m *deliveryMetrics) measureSocket(
	socket clientSocketWriter,
) clientSocketWriter {
	return &deliveryMetricsSocket{
		clientSocketWriter: socket,
		metrics:            m,
	}
}

func (m *deliveryMetrics) countersSnapshot() deliveryMetricsSnapshot {
	return deliveryMetricsSnapshot{
		ActiveWriters:   m.activeWriters.Load(),
		EnqueueAttempts: m.enqueueAttempts.Load(),
		AcceptedFrames:  m.acceptedFrames.Load(),
		Rejections: deliveryRejectionSnapshot{
			Closed:        m.rejectedClosed.Load(),
			FrameTooLarge: m.rejectedFrame.Load(),
			TooOld:        m.rejectedTooOld.Load(),
			EntryLimit:    m.rejectedEntries.Load(),
			ByteLimit:     m.rejectedBytes.Load(),
			Aborted:       m.rejectedAborted.Load(),
		},
		WriteAttempts:      m.writeAttempts.Load(),
		SuccessfulWrites:   m.successfulWrites.Load(),
		WriteTimeouts:      m.writeTimeouts.Load(),
		OtherWriteFailures: m.otherWriteFailures.Load(),
	}
}

func (s *Server) deliveryMetricsSnapshot() deliveryMetricsSnapshot {
	snapshot := s.deliveryMetrics.countersSnapshot()
	clients := s.registeredClientsSnapshot()

	var maxOldestAge time.Duration
	for _, client := range clients {
		client.deliveryMu.Lock()
		outbox := client.outbox
		client.deliveryMu.Unlock()
		if outbox == nil {
			continue
		}

		stats := outbox.Stats()
		snapshot.CurrentQueuedFrames += stats.entries
		snapshot.CurrentQueuedBytes += stats.queuedBytes
		if stats.oldestAge > maxOldestAge {
			maxOldestAge = stats.oldestAge
		}
	}
	snapshot.MaxCurrentOldestAgeMillis = maxOldestAge.Milliseconds()
	return snapshot
}
