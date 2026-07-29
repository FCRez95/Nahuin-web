package transport

import (
	"errors"
	"sync/atomic"
	"time"

	"nahuin/server/internal/world"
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

	viewerReconciliations     atomic.Uint64
	entityReconciliations     atomic.Uint64
	visibilityEntries         atomic.Uint64
	visibilityRetained        atomic.Uint64
	visibilityExits           atomic.Uint64
	staleRouteRejections      atomic.Uint64
	staleEntityRejections     atomic.Uint64
	staleCameraRejections     atomic.Uint64
	visibilityTicketsCreated  atomic.Uint64
	visibilityTicketsWaited   atomic.Uint64
	visibilityTicketsAdmitted atomic.Uint64
	visibilityTicketsCovered  atomic.Uint64
	visibilityTicketsCanceled atomic.Uint64
	visibilityCurrentWaiters  atomic.Int64
	visibilityPeakWaiters     atomic.Int64
	visibilityPurgedEntries   atomic.Uint64
	visibilityPurgedBytes     atomic.Uint64
	nonvisibleStateSkipped    atomic.Uint64
	nonvisibleActionsRejected atomic.Uint64
	presentationCandidates    atomic.Uint64
	presentationRecipients    atomic.Uint64
	initialDynamicEntities    atomic.Uint64
	zoneWideRecipients        atomic.Uint64
	interestRecipients        atomic.Uint64
	zoneWideLogicalBytes      atomic.Uint64
	interestLogicalBytes      atomic.Uint64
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
	Interest                           interestMetricsSnapshot         `json:"interest"`
}

type interestMetricsSnapshot struct {
	WorldCells             world.SpatialMetricsSnapshot `json:"worldCells"`
	ViewerReconciliations  uint64                       `json:"viewerReconciliations"`
	EntityReconciliations  uint64                       `json:"entityReconciliations"`
	Entries                uint64                       `json:"entries"`
	Retained               uint64                       `json:"retained"`
	Exits                  uint64                       `json:"exits"`
	StaleRouteRejections   uint64                       `json:"staleRouteRejections"`
	StaleEntityRejections  uint64                       `json:"staleEntityRejections"`
	StaleCameraRejections  uint64                       `json:"staleCameraRejections"`
	TicketsCreated         uint64                       `json:"ticketsCreated"`
	TicketsWaited          uint64                       `json:"ticketsWaited"`
	TicketsAdmitted        uint64                       `json:"ticketsAdmitted"`
	TicketsCovered         uint64                       `json:"ticketsCovered"`
	TicketsCanceled        uint64                       `json:"ticketsCanceled"`
	CurrentWaiters         int64                        `json:"currentWaiters"`
	PeakWaiters            int64                        `json:"peakWaiters"`
	LatestPurgedEntries    uint64                       `json:"latestPurgedEntries"`
	LatestPurgedBytes      uint64                       `json:"latestPurgedBytes"`
	NonvisibleStateSkipped uint64                       `json:"nonvisibleStateSkipped"`
	NonvisibleActions      uint64                       `json:"nonvisibleActionsRejected"`
	PresentationCandidates uint64                       `json:"presentationCandidates"`
	PresentationRecipients uint64                       `json:"presentationRecipients"`
	InitialDynamicEntities uint64                       `json:"initialDynamicEntities"`
	ZoneWideRecipients     uint64                       `json:"estimatedZoneWideRecipients"`
	InterestRecipients     uint64                       `json:"estimatedInterestRecipients"`
	RecipientsAvoided      uint64                       `json:"estimatedRecipientsAvoided"`
	ZoneWideLogicalBytes   uint64                       `json:"estimatedZoneWideLogicalBytes"`
	InterestLogicalBytes   uint64                       `json:"estimatedInterestLogicalBytes"`
	LogicalBytesAvoided    uint64                       `json:"estimatedLogicalBytesAvoided"`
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
	zoneWideRecipients := s.deliveryMetrics.zoneWideRecipients.Load()
	interestRecipients := s.deliveryMetrics.interestRecipients.Load()
	zoneWideLogicalBytes := s.deliveryMetrics.zoneWideLogicalBytes.Load()
	interestLogicalBytes := s.deliveryMetrics.interestLogicalBytes.Load()
	snapshot.Interest = interestMetricsSnapshot{
		WorldCells:             s.State.SpatialMetricsSnapshot(),
		ViewerReconciliations:  s.deliveryMetrics.viewerReconciliations.Load(),
		EntityReconciliations:  s.deliveryMetrics.entityReconciliations.Load(),
		Entries:                s.deliveryMetrics.visibilityEntries.Load(),
		Retained:               s.deliveryMetrics.visibilityRetained.Load(),
		Exits:                  s.deliveryMetrics.visibilityExits.Load(),
		StaleRouteRejections:   s.deliveryMetrics.staleRouteRejections.Load(),
		StaleEntityRejections:  s.deliveryMetrics.staleEntityRejections.Load(),
		StaleCameraRejections:  s.deliveryMetrics.staleCameraRejections.Load(),
		TicketsCreated:         s.deliveryMetrics.visibilityTicketsCreated.Load(),
		TicketsWaited:          s.deliveryMetrics.visibilityTicketsWaited.Load(),
		TicketsAdmitted:        s.deliveryMetrics.visibilityTicketsAdmitted.Load(),
		TicketsCovered:         s.deliveryMetrics.visibilityTicketsCovered.Load(),
		TicketsCanceled:        s.deliveryMetrics.visibilityTicketsCanceled.Load(),
		CurrentWaiters:         s.deliveryMetrics.visibilityCurrentWaiters.Load(),
		PeakWaiters:            s.deliveryMetrics.visibilityPeakWaiters.Load(),
		LatestPurgedEntries:    s.deliveryMetrics.visibilityPurgedEntries.Load(),
		LatestPurgedBytes:      s.deliveryMetrics.visibilityPurgedBytes.Load(),
		NonvisibleStateSkipped: s.deliveryMetrics.nonvisibleStateSkipped.Load(),
		NonvisibleActions:      s.deliveryMetrics.nonvisibleActionsRejected.Load(),
		PresentationCandidates: s.deliveryMetrics.presentationCandidates.Load(),
		PresentationRecipients: s.deliveryMetrics.presentationRecipients.Load(),
		InitialDynamicEntities: s.deliveryMetrics.initialDynamicEntities.Load(),
		ZoneWideRecipients:     zoneWideRecipients,
		InterestRecipients:     interestRecipients,
		RecipientsAvoided:      positiveUint64Difference(zoneWideRecipients, interestRecipients),
		ZoneWideLogicalBytes:   zoneWideLogicalBytes,
		InterestLogicalBytes:   interestLogicalBytes,
		LogicalBytesAvoided:    positiveUint64Difference(zoneWideLogicalBytes, interestLogicalBytes),
	}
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

func positiveUint64Difference(left, right uint64) uint64 {
	if right >= left {
		return 0
	}
	return left - right
}

func (m *deliveryMetrics) visibilityWaitStarted() {
	m.visibilityTicketsWaited.Add(1)
	current := m.visibilityCurrentWaiters.Add(1)
	updateAtomicPeak(&m.visibilityPeakWaiters, current)
}

func (m *deliveryMetrics) visibilityWaitFinished() {
	m.visibilityCurrentWaiters.Add(-1)
}

func (m *deliveryMetrics) recordZoneWideEstimate(
	recipients int,
	logicalBytesPerRecipient int,
) {
	if recipients <= 0 || logicalBytesPerRecipient < 0 {
		return
	}
	m.zoneWideRecipients.Add(uint64(recipients))
	m.zoneWideLogicalBytes.Add(
		uint64(recipients) * uint64(logicalBytesPerRecipient),
	)
}

func (m *deliveryMetrics) recordInterestEstimate(logicalBytes int) {
	if logicalBytes < 0 {
		return
	}
	m.interestRecipients.Add(1)
	m.interestLogicalBytes.Add(uint64(logicalBytes))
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
