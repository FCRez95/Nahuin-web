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

	acceptedCandidates  [3]atomic.Uint64
	schedulerSelections [3]atomic.Uint64

	replacements                  atomic.Uint64
	supersededLogicalBytes        atomic.Uint64
	staleCandidatesCovered        atomic.Uint64
	identicalRevisionCovered      atomic.Uint64
	conflictingRevisionInvariants atomic.Uint64

	monsterAggregateFrames     atomic.Uint64
	monsterAggregateEntries    atomic.Uint64
	monsterEnvelopeBytesSaved  atomic.Uint64
	ephemeralExpired           atomic.Uint64
	ephemeralLocallyReclaimed  atomic.Uint64
	ephemeralGloballyReclaimed atomic.Uint64
	ephemeralIncomingDropped   atomic.Uint64
	oldScopePurgedEntries      atomic.Uint64
	oldScopePurgedBytes        atomic.Uint64
	globalPressureEvents       atomic.Uint64
	activeWriteCancellations   atomic.Uint64
	globalPressureTerminalized atomic.Uint64
}

type deliveryMetricsSnapshot struct {
	ActiveWriters                      int64                           `json:"activeWriters"`
	CurrentQueuedFrames                int                             `json:"currentQueuedFrames"`
	CurrentQueuedBytes                 int                             `json:"currentQueuedBytes"`
	MaxCurrentOldestAgeMillis          int64                           `json:"maxCurrentOldestAgeMilliseconds"`
	EnqueueAttempts                    uint64                          `json:"enqueueAttempts"`
	AcceptedFrames                     uint64                          `json:"acceptedFrames"`
	Rejections                         deliveryRejectionSnapshot       `json:"rejections"`
	WriteAttempts                      uint64                          `json:"writeAttempts"`
	SuccessfulWrites                   uint64                          `json:"successfulWrites"`
	WriteTimeouts                      uint64                          `json:"writeTimeouts"`
	OtherWriteFailures                 uint64                          `json:"otherWriteFailures"`
	GlobalLogical                      deliveryLogicalSnapshot         `json:"globalLogical"`
	AcceptedCandidates                 deliveryClassCountSnapshot      `json:"acceptedCandidates"`
	SchedulerSelections                deliveryClassCountSnapshot      `json:"schedulerSelections"`
	Semantic                           deliverySemanticMetricsSnapshot `json:"semantic"`
	MaxCurrentOldestProtectedAgeMillis int64                           `json:"maxCurrentOldestProtectedAgeMilliseconds"`
}

type deliveryLogicalSnapshot struct {
	Current             deliveryLogicalTotalsSnapshot `json:"current"`
	Peak                deliveryLogicalTotalsSnapshot `json:"peak"`
	CurrentByClass      deliveryLogicalClassSnapshot  `json:"currentByClass"`
	PeakByClass         deliveryLogicalClassSnapshot  `json:"peakByClass"`
	InFlight            deliveryLogicalTotalsSnapshot `json:"inFlight"`
	PeakInFlight        deliveryLogicalTotalsSnapshot `json:"peakInFlight"`
	InFlightByClass     deliveryLogicalClassSnapshot  `json:"inFlightByClass"`
	PeakInFlightByClass deliveryLogicalClassSnapshot  `json:"peakInFlightByClass"`
}

type deliveryLogicalTotalsSnapshot struct {
	Entries int `json:"entries"`
	Bytes   int `json:"bytes"`
}

type deliveryLogicalClassSnapshot struct {
	Ordered     deliveryLogicalTotalsSnapshot `json:"ordered"`
	LatestState deliveryLogicalTotalsSnapshot `json:"latestState"`
	Ephemeral   deliveryLogicalTotalsSnapshot `json:"ephemeral"`
}

type deliveryClassCountSnapshot struct {
	Ordered     uint64 `json:"ordered"`
	LatestState uint64 `json:"latestState"`
	Ephemeral   uint64 `json:"ephemeral"`
}

type deliverySemanticMetricsSnapshot struct {
	Replacements                  uint64 `json:"replacements"`
	SupersededLogicalBytes        uint64 `json:"supersededLogicalBytes"`
	StaleCandidatesCovered        uint64 `json:"staleCandidatesCovered"`
	IdenticalRevisionCovered      uint64 `json:"identicalRevisionCovered"`
	ConflictingRevisionInvariants uint64 `json:"conflictingRevisionInvariants"`
	MonsterAggregateFrames        uint64 `json:"monsterAggregateFrames"`
	MonsterAggregateEntries       uint64 `json:"monsterAggregateEntries"`
	MonsterEnvelopeBytesSaved     uint64 `json:"monsterEnvelopeBytesSaved"`
	EphemeralExpired              uint64 `json:"ephemeralExpired"`
	EphemeralLocallyReclaimed     uint64 `json:"ephemeralLocallyReclaimed"`
	EphemeralGloballyReclaimed    uint64 `json:"ephemeralGloballyReclaimed"`
	EphemeralIncomingDropped      uint64 `json:"ephemeralIncomingDropped"`
	OldScopePurgedEntries         uint64 `json:"oldScopePurgedEntries"`
	OldScopePurgedBytes           uint64 `json:"oldScopePurgedBytes"`
	GlobalPressureEvents          uint64 `json:"globalPressureEvents"`
	ActiveWriteCancellations      uint64 `json:"activeWriteCancellations"`
	GlobalPressureTerminalized    uint64 `json:"globalPressureTerminalized"`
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
		AcceptedCandidates: snapshotAtomicClassCounts(
			&m.acceptedCandidates,
		),
		SchedulerSelections: snapshotAtomicClassCounts(
			&m.schedulerSelections,
		),
		Semantic: deliverySemanticMetricsSnapshot{
			Replacements:                  m.replacements.Load(),
			SupersededLogicalBytes:        m.supersededLogicalBytes.Load(),
			StaleCandidatesCovered:        m.staleCandidatesCovered.Load(),
			IdenticalRevisionCovered:      m.identicalRevisionCovered.Load(),
			ConflictingRevisionInvariants: m.conflictingRevisionInvariants.Load(),
			MonsterAggregateFrames:        m.monsterAggregateFrames.Load(),
			MonsterAggregateEntries:       m.monsterAggregateEntries.Load(),
			MonsterEnvelopeBytesSaved:     m.monsterEnvelopeBytesSaved.Load(),
			EphemeralExpired:              m.ephemeralExpired.Load(),
			EphemeralLocallyReclaimed:     m.ephemeralLocallyReclaimed.Load(),
			EphemeralGloballyReclaimed:    m.ephemeralGloballyReclaimed.Load(),
			EphemeralIncomingDropped:      m.ephemeralIncomingDropped.Load(),
			OldScopePurgedEntries:         m.oldScopePurgedEntries.Load(),
			OldScopePurgedBytes:           m.oldScopePurgedBytes.Load(),
			GlobalPressureEvents:          m.globalPressureEvents.Load(),
			ActiveWriteCancellations:      m.activeWriteCancellations.Load(),
			GlobalPressureTerminalized:    m.globalPressureTerminalized.Load(),
		},
	}
}

func (s *Server) deliveryMetricsSnapshot() deliveryMetricsSnapshot {
	snapshot := s.deliveryMetrics.countersSnapshot()
	snapshot.GlobalLogical = deliveryLogicalMetrics(
		s.globalDelivery.snapshot(),
	)
	clients := s.registeredClientsSnapshot()

	var maxOldestAge time.Duration
	var maxOldestProtectedAge time.Duration
	now := time.Now()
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
		obligations := client.obligationSnapshot()
		if !obligations.oldestProtected.IsZero() {
			age := now.Sub(obligations.oldestProtected)
			if age > maxOldestProtectedAge {
				maxOldestProtectedAge = age
			}
		}
	}
	snapshot.MaxCurrentOldestAgeMillis = maxOldestAge.Milliseconds()
	snapshot.MaxCurrentOldestProtectedAgeMillis =
		maxOldestProtectedAge.Milliseconds()
	return snapshot
}

func snapshotAtomicClassCounts(
	counts *[3]atomic.Uint64,
) deliveryClassCountSnapshot {
	return deliveryClassCountSnapshot{
		Ordered:     counts[deliveryOrdered].Load(),
		LatestState: counts[deliveryLatestState].Load(),
		Ephemeral:   counts[deliveryEphemeral].Load(),
	}
}

func deliveryLogicalMetrics(
	snapshot globalDeliveryBudgetSnapshot,
) deliveryLogicalSnapshot {
	return deliveryLogicalSnapshot{
		Current: deliveryLogicalTotalsSnapshot{
			Entries: snapshot.Entries,
			Bytes:   snapshot.Bytes,
		},
		Peak: deliveryLogicalTotalsSnapshot{
			Entries: snapshot.PeakEntries,
			Bytes:   snapshot.PeakBytes,
		},
		CurrentByClass: logicalClassSnapshot(snapshot.Classes),
		PeakByClass:    logicalClassSnapshot(snapshot.PeakClasses),
		InFlight: deliveryLogicalTotalsSnapshot{
			Entries: snapshot.InFlight.entries,
			Bytes:   snapshot.InFlight.bytes,
		},
		PeakInFlight: deliveryLogicalTotalsSnapshot{
			Entries: snapshot.PeakInFlight.entries,
			Bytes:   snapshot.PeakInFlight.bytes,
		},
		InFlightByClass: logicalClassSnapshot(
			snapshot.InFlightByClass,
		),
		PeakInFlightByClass: logicalClassSnapshot(
			snapshot.PeakInFlightByClass,
		),
	}
}

func logicalClassSnapshot(
	classes [3]budgetClassTotals,
) deliveryLogicalClassSnapshot {
	return deliveryLogicalClassSnapshot{
		Ordered: logicalTotals(classes[deliveryOrdered]),
		LatestState: logicalTotals(
			classes[deliveryLatestState],
		),
		Ephemeral: logicalTotals(classes[deliveryEphemeral]),
	}
}

func logicalTotals(
	totals budgetClassTotals,
) deliveryLogicalTotalsSnapshot {
	return deliveryLogicalTotalsSnapshot{
		Entries: totals.entries,
		Bytes:   totals.bytes,
	}
}
