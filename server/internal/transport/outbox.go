package transport

import (
	"context"
	"errors"
	"io"
	"sort"
	"sync"
	"time"

	"nahuin/server/internal/world"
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
	reservation *deliveryReservation
	projection  preparedProjection

	class        deliveryClass
	key          *deliveryKey
	revision     world.EntityRevision
	lifecycle    bool
	snapshot     bool
	routeBarrier uint64
	admissionSeq uint64
}

type lifecycleBarrier struct {
	revision uint64
	sequence uint64
}

type routeBarrierState uint8

const (
	routeBarrierPending routeBarrierState = iota
	routeBarrierSatisfied
)

type outboundSelection struct {
	payload      []byte
	fragments    [][]byte
	reservations []*deliveryReservation
	class        deliveryClass
	firstPending time.Time
	once         sync.Once
}

func (s *outboundSelection) complete() {
	if s == nil {
		return
	}
	s.once.Do(func() {
		releaseReservations(s.reservations)
	})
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

	limits   OutboxLimits
	semantic SemanticDeliveryConfig
	owner    *Client
	slots    []outboundFrame

	head        int
	count       int
	queuedBytes int

	latest            map[deliveryKey]*deliveryCandidate
	latestOrder       []deliveryKey
	ephemeral         []deliveryCandidate
	semanticBytes     int
	admissionSequence uint64
	lifecycleBarriers map[deliveryKey][]lifecycleBarrier
	routeBarriers     map[uint64]routeBarrierState
	finalizedBarriers map[uint64]bool
	schedulerCycle    []deliveryClass
	schedulerCursor   int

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
	return newSemanticOutbox(limits, semanticDefaultsForOutbox(limits))
}

func newSemanticOutbox(
	limits OutboxLimits,
	semantic SemanticDeliveryConfig,
) (*outbox, error) {
	if err := validateLimits(limits); err != nil {
		return nil, err
	}
	cycle, err := buildSchedulerCycle(semantic)
	if err != nil {
		return nil, err
	}
	return &outbox{
		limits:            limits,
		semantic:          semantic,
		slots:             make([]outboundFrame, limits.MaxEntries),
		latest:            make(map[deliveryKey]*deliveryCandidate),
		latestOrder:       make([]deliveryKey, 0, limits.MaxEntries),
		ephemeral:         make([]deliveryCandidate, 0, semantic.EphemeralMaxEntries),
		lifecycleBarriers: make(map[deliveryKey][]lifecycleBarrier),
		routeBarriers:     make(map[uint64]routeBarrierState),
		finalizedBarriers: make(map[uint64]bool),
		schedulerCycle:    cycle,
		wake:              make(chan struct{}, 1),
		now:               time.Now,
	}, nil
}

func buildSchedulerCycle(
	semantic SemanticDeliveryConfig,
) ([]deliveryClass, error) {
	if semantic.OrderedWeight <= 0 ||
		semantic.StateWeight <= 0 ||
		semantic.EphemeralWeight <= 0 {
		return nil, ErrSchedulerWeightInvalid
	}
	total := semantic.OrderedWeight + semantic.StateWeight
	if total < semantic.OrderedWeight {
		return nil, ErrSchedulerCycleTooLarge
	}
	total += semantic.EphemeralWeight
	if total < semantic.EphemeralWeight ||
		total > maxSchedulerCycleLength {
		return nil, ErrSchedulerCycleTooLarge
	}

	cycle := make([]deliveryClass, 0, total)
	rounds := semantic.OrderedWeight
	if semantic.StateWeight > rounds {
		rounds = semantic.StateWeight
	}
	for index := 0; index < rounds; index++ {
		if index < semantic.OrderedWeight {
			cycle = append(cycle, deliveryOrdered)
		}
		if index < semantic.StateWeight {
			cycle = append(cycle, deliveryLatestState)
		}
	}
	for index := 0; index < semantic.EphemeralWeight; index++ {
		cycle = append(cycle, deliveryEphemeral)
	}
	return cycle, nil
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
		o.slots[index].reservation.Release()
	}
	clear(o.slots)
	for key, candidate := range o.latest {
		candidate.Reservation.Release()
		delete(o.latest, key)
	}
	for index := range o.ephemeral {
		o.ephemeral[index].Reservation.Release()
	}
	clear(o.latestOrder)
	clear(o.ephemeral)
	clear(o.lifecycleBarriers)
	clear(o.routeBarriers)
	clear(o.finalizedBarriers)

	o.head = 0
	o.count = 0
	o.queuedBytes = 0
	o.semanticBytes = 0
	o.schedulerCursor = 0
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
		class:      deliveryOrdered,
	})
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

func (o *outbox) TryAdmit(
	candidate deliveryCandidate,
) (admissionResult, error) {
	results, err := o.TryAdmitBatch([]deliveryCandidate{candidate})
	if len(results) == 0 {
		return admissionResult{}, err
	}
	return results[0], err
}

func (o *outbox) TryAdmitBatch(
	candidates []deliveryCandidate,
) ([]admissionResult, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	results := make([]admissionResult, 0, len(candidates))
	for index := range candidates {
		result, err := o.tryAdmitLocked(candidates[index])
		if err != nil {
			for remaining := index + 1; remaining < len(candidates); remaining++ {
				candidates[remaining].Reservation.Release()
			}
			return results, err
		}
		results = append(results, result)
	}
	return results, nil
}

func (o *outbox) TryAdmitVisibilityTransition(
	candidate deliveryCandidate,
	purgeKey *deliveryKey,
) (admissionResult, purgeResult, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var purged purgeResult
	if purgeKey != nil {
		if pending := o.latest[*purgeKey]; pending != nil {
			purged.Entries = 1
			purged.Bytes = pending.Projection.LogicalBytes
			o.removeLatestLocked(*purgeKey)
		}
	}
	result, err := o.tryAdmitLocked(candidate)
	return result, purged, err
}

func (o *outbox) tryAdmitLocked(
	candidate deliveryCandidate,
) (admissionResult, error) {
	switch o.state {
	case outboxSealed:
		candidate.Reservation.Release()
		return admissionResult{}, ErrOutboxClosed
	case outboxAborted:
		candidate.Reservation.Release()
		if o.terminalErr != nil {
			return admissionResult{}, o.terminalErr
		}
		return admissionResult{}, ErrOutboxAborted
	}

	now := o.now()
	if candidate.FirstPendingAt.IsZero() {
		candidate.FirstPendingAt = now
	}
	if now.Sub(candidate.FirstPendingAt) > o.limits.MaxAge &&
		candidate.Class != deliveryEphemeral {
		candidate.Reservation.Release()
		return admissionResult{}, o.abortLocked(ErrOutboxTooOld)
	}
	if candidate.AdmissionSequence == 0 {
		sequence, err := o.nextAdmissionSequenceLocked()
		if err != nil {
			candidate.Reservation.Release()
			return admissionResult{}, o.abortLocked(err)
		}
		candidate.AdmissionSequence = sequence
	}

	switch candidate.Class {
	case deliveryOrdered:
		return o.admitOrderedLocked(candidate)
	case deliveryLatestState:
		return o.admitLatestLocked(candidate)
	case deliveryEphemeral:
		return o.admitEphemeralLocked(candidate)
	default:
		candidate.Reservation.Release()
		return admissionResult{}, o.abortLocked(ErrDeliveryPreparation)
	}
}

func (o *outbox) admitOrderedLocked(
	candidate deliveryCandidate,
) (admissionResult, error) {
	transferred := candidate.Reservation != nil
	if candidate.Projection.Kind != projectionFullFrame {
		candidate.Reservation.Release()
		return admissionResult{}, o.abortLocked(ErrDeliveryPreparation)
	}
	if len(candidate.Projection.Payload) > o.limits.MaxFrameBytes {
		candidate.Reservation.Release()
		return admissionResult{}, o.abortLocked(ErrFrameTooLarge)
	}

	if candidate.Lifecycle && candidate.Key != nil {
		if current := o.latest[*candidate.Key]; current != nil &&
			current.Revision <= candidate.Revision {
			o.removeLatestLocked(*candidate.Key)
		}
	}

	if err := o.ensureCandidateReservationLocked(&candidate); err != nil {
		if isGlobalDeliveryLimit(err) {
			return admissionResult{}, err
		}
		return admissionResult{}, o.abortLocked(err)
	}
	if o.count >= len(o.slots) {
		candidate.Reservation.Release()
		return admissionResult{}, o.abortLocked(ErrOutboxEntryLimit)
	}

	tail := (o.head + o.count) % len(o.slots)
	frame := outboundFrame{
		payload:      candidate.Projection.Payload,
		admittedAt:   candidate.FirstPendingAt,
		enqueuedAt:   candidate.FirstPendingAt,
		reservation:  candidate.Reservation,
		projection:   candidate.Projection,
		class:        deliveryOrdered,
		key:          candidate.Key,
		revision:     candidate.Revision,
		lifecycle:    candidate.Lifecycle,
		snapshot:     candidate.Snapshot,
		routeBarrier: candidate.RouteBarrier,
		admissionSeq: candidate.AdmissionSequence,
	}
	o.slots[tail] = frame
	o.count++
	o.queuedBytes += candidate.Projection.LogicalBytes

	if candidate.Lifecycle && candidate.Key != nil {
		o.lifecycleBarriers[*candidate.Key] = append(
			o.lifecycleBarriers[*candidate.Key],
			lifecycleBarrier{
				revision: uint64(candidate.Revision),
				sequence: candidate.AdmissionSequence,
			},
		)
	}
	if candidate.Snapshot && candidate.RouteBarrier != 0 {
		o.routeBarriers[candidate.RouteBarrier] = routeBarrierPending
	}
	o.signalLocked()
	o.recordAcceptedCandidate(candidate.Class, transferred)
	return admissionResult{Disposition: admissionInserted}, nil
}

func (o *outbox) admitLatestLocked(
	candidate deliveryCandidate,
) (admissionResult, error) {
	transferred := candidate.Reservation != nil
	if candidate.Key == nil {
		candidate.Reservation.Release()
		return admissionResult{}, o.abortLocked(ErrDeliveryPreparation)
	}
	key := *candidate.Key

	for _, barrier := range o.lifecycleBarriers[key] {
		if barrier.revision >= uint64(candidate.Revision) &&
			candidate.Revision != 0 {
			candidate.Reservation.Release()
			o.recordStaleCovered()
			return admissionResult{Disposition: admissionCovered}, nil
		}
	}

	if current := o.latest[key]; current != nil {
		if candidate.Revision == 0 && current.Revision == 0 {
			candidate.Reservation.Release()
			return admissionResult{Disposition: admissionCovered}, nil
		}
		switch {
		case candidate.Revision < current.Revision:
			candidate.Reservation.Release()
			o.recordStaleCovered()
			return admissionResult{Disposition: admissionCovered}, nil
		case candidate.Revision == current.Revision:
			candidate.Reservation.Release()
			if normalizedProjectionEqual(
				candidate.Projection.Payload,
				current.Projection.Payload,
			) {
				o.recordIdenticalCovered()
				return admissionResult{Disposition: admissionCovered}, nil
			}
			o.recordConflictingRevision()
			return admissionResult{}, o.abortLocked(
				ErrConflictingEntityRevision,
			)
		}

		oldBytes := current.Projection.LogicalBytes
		if current.Reservation != nil {
			if err := o.resizeProtectedReservationLocked(
				current.Reservation,
				candidate.Projection.LogicalBytes,
			); err != nil {
				candidate.Reservation.Release()
				if isGlobalDeliveryLimit(err) {
					return admissionResult{}, err
				}
				return admissionResult{}, o.abortLocked(err)
			}
		} else if err := o.ensureCandidateReservationLocked(&candidate); err != nil {
			if isGlobalDeliveryLimit(err) {
				return admissionResult{}, err
			}
			return admissionResult{}, o.abortLocked(err)
		}
		candidate.Reservation.Release()
		current.Revision = candidate.Revision
		current.Projection = candidate.Projection
		o.semanticBytes += candidate.Projection.LogicalBytes - oldBytes
		o.recordReplacement(
			candidate.Class,
			oldBytes,
			transferred,
		)
		return admissionResult{
			Disposition:     admissionReplaced,
			SupersededBytes: oldBytes,
		}, nil
	}

	if err := o.ensureCandidateReservationLocked(&candidate); err != nil {
		if isGlobalDeliveryLimit(err) {
			return admissionResult{}, err
		}
		return admissionResult{}, o.abortLocked(err)
	}
	candidateCopy := candidate
	o.latest[key] = &candidateCopy
	o.latestOrder = append(o.latestOrder, key)
	o.semanticBytes += candidate.Projection.LogicalBytes
	o.signalLocked()
	o.recordAcceptedCandidate(candidate.Class, transferred)
	return admissionResult{Disposition: admissionInserted}, nil
}

func (o *outbox) admitEphemeralLocked(
	candidate deliveryCandidate,
) (admissionResult, error) {
	transferred := candidate.Reservation != nil
	expired := o.expireEphemeralLocked(o.now())
	if candidate.ExpiresAt.IsZero() {
		candidate.ExpiresAt = candidate.FirstPendingAt.Add(o.semantic.EphemeralTTL)
	}
	if !candidate.ExpiresAt.After(o.now()) {
		candidate.Reservation.Release()
		o.recordEphemeralIncomingDropped()
		o.recordEphemeralExpired(1)
		return admissionResult{
			Disposition:       admissionEphemeralDropped,
			ExpiredCandidates: expired + 1,
		}, nil
	}
	if len(o.ephemeral) >= o.semantic.EphemeralMaxEntries {
		candidate.Reservation.Release()
		o.recordEphemeralIncomingDropped()
		return admissionResult{
			Disposition:       admissionEphemeralDropped,
			ExpiredCandidates: expired,
		}, nil
	}
	if err := o.ensureCandidateReservationLocked(&candidate); err != nil {
		candidate.Reservation.Release()
		if isGlobalDeliveryLimit(err) {
			return admissionResult{
				Disposition:       admissionEphemeralDropped,
				ExpiredCandidates: expired,
			}, err
		}
		o.recordEphemeralIncomingDropped()
		return admissionResult{
			Disposition:       admissionEphemeralDropped,
			ExpiredCandidates: expired,
		}, nil
	}
	o.ephemeral = append(o.ephemeral, candidate)
	o.semanticBytes += candidate.Projection.LogicalBytes
	o.signalLocked()
	o.recordAcceptedCandidate(candidate.Class, transferred)
	return admissionResult{
		Disposition:       admissionInserted,
		ExpiredCandidates: expired,
	}, nil
}

func (o *outbox) ensureCandidateReservationLocked(
	candidate *deliveryCandidate,
) error {
	if candidate.Reservation != nil || o.owner == nil {
		return nil
	}
	reservation, err := o.reserveCandidateLocked(candidate)
	if err != nil && candidate.Class != deliveryEphemeral {
		o.expireEphemeralLocked(o.now())
		for err != nil && o.reclaimOldestEphemeralLocked() {
			reservation, err = o.reserveCandidateLocked(candidate)
		}
	}
	if err != nil {
		return err
	}
	candidate.Reservation = reservation
	return nil
}

func (o *outbox) reserveCandidateLocked(
	candidate *deliveryCandidate,
) (*deliveryReservation, error) {
	return o.owner.reserveDelivery(
		candidate.Class,
		1,
		candidate.Projection.LogicalBytes,
		candidate.FirstPendingAt,
	)
}

func (o *outbox) resizeProtectedReservationLocked(
	reservation *deliveryReservation,
	logicalBytes int,
) error {
	err := reservation.Resize(logicalBytes)
	if err == nil {
		return nil
	}
	o.expireEphemeralLocked(o.now())
	for err != nil && o.reclaimOldestEphemeralLocked() {
		err = reservation.Resize(logicalBytes)
	}
	return err
}

func (o *outbox) reclaimOldestEphemeralLocked() bool {
	if len(o.ephemeral) == 0 {
		return false
	}
	candidate := o.ephemeral[0]
	copy(o.ephemeral, o.ephemeral[1:])
	o.ephemeral[len(o.ephemeral)-1] = deliveryCandidate{}
	o.ephemeral = o.ephemeral[:len(o.ephemeral)-1]
	o.semanticBytes -= candidate.Projection.LogicalBytes
	candidate.Reservation.Release()
	if metrics := o.metrics(); metrics != nil {
		metrics.ephemeralLocallyReclaimed.Add(1)
	}
	return true
}

func (o *outbox) reclaimEphemeralLocked(
	now time.Time,
	reclaimUnexpired bool,
) reclaimResult {
	var result reclaimResult
	retained := o.ephemeral[:0]
	for index := range o.ephemeral {
		candidate := o.ephemeral[index]
		expired := !candidate.ExpiresAt.IsZero() &&
			!candidate.ExpiresAt.After(now)
		if expired || reclaimUnexpired {
			result.Entries++
			result.Bytes += candidate.Projection.LogicalBytes
			o.semanticBytes -= candidate.Projection.LogicalBytes
			candidate.Reservation.Release()
			if expired {
				result.ExpiredEntries++
			} else {
				result.ReclaimedEntries++
			}
			continue
		}
		retained = append(retained, candidate)
	}
	clear(o.ephemeral[len(retained):])
	o.ephemeral = retained
	o.recordEphemeralExpired(result.ExpiredEntries)
	return result
}

func (o *outbox) totalEntriesLocked() int {
	return o.count + len(o.latest) + len(o.ephemeral)
}

func (o *outbox) nextAdmissionSequenceLocked() (uint64, error) {
	if o.owner != nil {
		sequence := o.owner.deliveryAdmissionSequence.Add(1)
		if sequence == 0 {
			return 0, ErrDeliveryAdmissionSequenceExhausted
		}
		return sequence, nil
	}
	o.admissionSequence++
	if o.admissionSequence == 0 {
		return 0, ErrDeliveryAdmissionSequenceExhausted
	}
	return o.admissionSequence, nil
}

func (o *outbox) removeLatestLocked(key deliveryKey) {
	candidate := o.latest[key]
	if candidate == nil {
		return
	}
	delete(o.latest, key)
	o.semanticBytes -= candidate.Projection.LogicalBytes
	candidate.Reservation.Release()
	for index, orderedKey := range o.latestOrder {
		if orderedKey == key {
			o.latestOrder = append(
				o.latestOrder[:index],
				o.latestOrder[index+1:]...,
			)
			break
		}
	}
}

func (o *outbox) expireEphemeralLocked(now time.Time) int {
	if len(o.ephemeral) == 0 {
		return 0
	}
	retained := o.ephemeral[:0]
	expired := 0
	for index := range o.ephemeral {
		candidate := o.ephemeral[index]
		if !candidate.ExpiresAt.IsZero() &&
			!candidate.ExpiresAt.After(now) {
			o.semanticBytes -= candidate.Projection.LogicalBytes
			candidate.Reservation.Release()
			expired++
			continue
		}
		retained = append(retained, candidate)
	}
	clear(o.ephemeral[len(retained):])
	o.ephemeral = retained
	o.recordEphemeralExpired(expired)
	return expired
}

func (o *outbox) Dequeue(ctx context.Context) (outboundFrame, error) {
	selection, err := o.DequeueSelection(ctx)
	if err != nil {
		return outboundFrame{}, err
	}
	payload := selection.payload
	if len(selection.fragments) > 0 {
		payload, err = assembleMonsterState(
			selection.fragments,
			o.semantic.StateBatchMaxEntries,
			o.limits.MaxFrameBytes,
		)
		if err != nil {
			selection.complete()
			o.Abort(err)
			return outboundFrame{}, err
		}
	}
	var reservation *deliveryReservation
	if len(selection.reservations) == 1 {
		reservation = selection.reservations[0]
	}
	return outboundFrame{
		payload:     payload,
		admittedAt:  selection.firstPending,
		enqueuedAt:  selection.firstPending,
		reservation: reservation,
		class:       selection.class,
	}, nil
}

func (o *outbox) DequeueSelection(
	ctx context.Context,
) (*outboundSelection, error) {
	for {
		o.mu.Lock()

		if o.state == outboxAborted {
			err := o.terminalErr
			if err == nil {
				err = ErrOutboxAborted
			}

			o.mu.Unlock()
			return nil, err
		}

		now := o.now()
		o.expireEphemeralLocked(now)
		if o.protectedTooOldLocked(now) {
			err := o.abortLocked(ErrOutboxTooOld)
			o.mu.Unlock()
			return nil, err
		}

		if selection := o.selectNextLocked(); selection != nil {
			o.mu.Unlock()
			for _, reservation := range selection.reservations {
				reservation.markInFlight()
			}
			return selection, nil
		}

		if o.state == outboxSealed {
			o.mu.Unlock()
			return nil, io.EOF
		}

		wake := o.wake
		o.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-wake:
		}
	}
}

func (o *outbox) protectedTooOldLocked(now time.Time) bool {
	if o.count > 0 && now.Sub(o.slots[o.head].admittedAt) > o.limits.MaxAge {
		return true
	}
	for _, candidate := range o.latest {
		if now.Sub(candidate.FirstPendingAt) > o.limits.MaxAge {
			return true
		}
	}
	return false
}

func (o *outbox) selectNextLocked() *outboundSelection {
	if o.totalEntriesLocked() == 0 {
		return nil
	}
	for attempts := 0; attempts < len(o.schedulerCycle); attempts++ {
		class := o.schedulerCycle[o.schedulerCursor]
		o.schedulerCursor = (o.schedulerCursor + 1) % len(o.schedulerCycle)
		var selection *outboundSelection
		switch class {
		case deliveryOrdered:
			selection = o.selectOrderedLocked()
		case deliveryLatestState:
			selection = o.selectLatestLocked()
		case deliveryEphemeral:
			selection = o.selectEphemeralLocked()
		}
		if selection != nil {
			if metrics := o.metrics(); metrics != nil {
				metrics.schedulerSelections[class].Add(1)
			}
			return selection
		}
	}
	return nil
}

func (o *outbox) selectOrderedLocked() *outboundSelection {
	if o.count == 0 {
		return nil
	}
	frame := o.slots[o.head]
	o.slots[o.head] = outboundFrame{}
	o.head = (o.head + 1) % len(o.slots)
	o.count--
	o.queuedBytes -= len(frame.payload)

	if frame.lifecycle && frame.key != nil {
		barriers := o.lifecycleBarriers[*frame.key]
		for index, barrier := range barriers {
			if barrier.sequence == frame.admissionSeq {
				barriers = append(barriers[:index], barriers[index+1:]...)
				break
			}
		}
		if len(barriers) == 0 {
			delete(o.lifecycleBarriers, *frame.key)
		} else {
			o.lifecycleBarriers[*frame.key] = barriers
		}
	}
	if frame.snapshot && frame.routeBarrier != 0 {
		if o.finalizedBarriers[frame.routeBarrier] {
			delete(o.routeBarriers, frame.routeBarrier)
			delete(o.finalizedBarriers, frame.routeBarrier)
		} else {
			o.routeBarriers[frame.routeBarrier] = routeBarrierSatisfied
		}
	}
	return &outboundSelection{
		payload:      frame.payload,
		reservations: reservationSlice(frame.reservation),
		class:        deliveryOrdered,
		firstPending: frame.admittedAt,
	}
}

// DrainForTransfer detaches every writer-invisible bootstrap candidate without
// releasing its reservation. The active outbox re-admits these candidates
// behind the route snapshot barrier.
func (o *outbox) DrainForTransfer(
	routeBarrier uint64,
) ([]deliveryCandidate, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.state == outboxAborted {
		if o.terminalErr != nil {
			return nil, o.terminalErr
		}
		return nil, ErrOutboxAborted
	}

	candidates := make(
		[]deliveryCandidate,
		0,
		o.totalEntriesLocked(),
	)
	for o.count > 0 {
		frame := o.slots[o.head]
		o.slots[o.head] = outboundFrame{}
		o.head = (o.head + 1) % len(o.slots)
		o.count--
		o.queuedBytes -= len(frame.payload)
		projection := frame.projection
		if len(projection.Payload) == 0 {
			projection = preparedProjection{
				Kind:         projectionFullFrame,
				Payload:      frame.payload,
				LogicalBytes: len(frame.payload),
			}
		}
		candidates = append(candidates, deliveryCandidate{
			Class:             deliveryOrdered,
			Key:               frame.key,
			Revision:          frame.revision,
			Projection:        projection,
			FirstPendingAt:    frame.admittedAt,
			AdmissionSequence: frame.admissionSeq,
			RouteBarrier:      routeBarrier,
			Lifecycle:         frame.lifecycle,
			Snapshot:          frame.snapshot,
			Reservation:       frame.reservation,
		})
	}
	o.head = 0

	for _, key := range o.latestOrder {
		candidate := o.latest[key]
		if candidate == nil {
			continue
		}
		candidateCopy := *candidate
		candidateCopy.RouteBarrier = routeBarrier
		candidates = append(candidates, candidateCopy)
		delete(o.latest, key)
		o.semanticBytes -= candidate.Projection.LogicalBytes
	}
	clear(o.latestOrder)
	o.latestOrder = o.latestOrder[:0]

	for index := range o.ephemeral {
		candidate := o.ephemeral[index]
		candidate.RouteBarrier = routeBarrier
		candidates = append(candidates, candidate)
		o.semanticBytes -= candidate.Projection.LogicalBytes
	}
	clear(o.ephemeral)
	o.ephemeral = o.ephemeral[:0]
	clear(o.lifecycleBarriers)
	clear(o.routeBarriers)
	clear(o.finalizedBarriers)
	o.state = outboxSealed
	return candidates, nil
}

func (o *outbox) FinalizeRouteBarrier(generation uint64) {
	if generation == 0 {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.routeBarriers[generation] == routeBarrierSatisfied {
		delete(o.routeBarriers, generation)
		delete(o.finalizedBarriers, generation)
		return
	}
	if _, exists := o.routeBarriers[generation]; exists {
		o.finalizedBarriers[generation] = true
	}
}

func (o *outbox) Empty() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.totalEntriesLocked() == 0
}

func (o *outbox) selectLatestLocked() *outboundSelection {
	var firstKey *deliveryKey
	var first *deliveryCandidate
	for index := range o.latestOrder {
		key := o.latestOrder[index]
		candidate := o.latest[key]
		if candidate == nil || !o.candidateEligibleLocked(candidate) {
			continue
		}
		if first == nil ||
			candidate.FirstPendingAt.Before(first.FirstPendingAt) ||
			(candidate.FirstPendingAt.Equal(first.FirstPendingAt) &&
				candidate.AdmissionSequence < first.AdmissionSequence) {
			keyCopy := key
			firstKey = &keyCopy
			first = candidate
		}
	}
	if first == nil || firstKey == nil {
		return nil
	}
	if first.Projection.Kind == projectionMonsterFragment {
		return o.selectMonsterBatchLocked(*firstKey)
	}

	delete(o.latest, *firstKey)
	o.removeLatestOrderKeyLocked(*firstKey)
	o.semanticBytes -= first.Projection.LogicalBytes
	return &outboundSelection{
		payload:      first.Projection.Payload,
		reservations: reservationSlice(first.Reservation),
		class:        deliveryLatestState,
		firstPending: first.FirstPendingAt,
	}
}

func (o *outbox) selectMonsterBatchLocked(
	first deliveryKey,
) *outboundSelection {
	initial := o.latest[first]
	if initial == nil {
		return nil
	}
	type selectedCandidate struct {
		key       deliveryKey
		candidate *deliveryCandidate
	}
	eligible := make([]selectedCandidate, 0, len(o.latestOrder))
	for _, key := range o.latestOrder {
		candidate := o.latest[key]
		if candidate == nil ||
			candidate.Projection.Kind != projectionMonsterFragment ||
			candidate.Class != deliveryLatestState ||
			key.Scope != first.Scope ||
			!o.candidateEligibleLocked(candidate) {
			continue
		}
		eligible = append(eligible, selectedCandidate{
			key:       key,
			candidate: candidate,
		})
	}
	sort.SliceStable(eligible, func(left, right int) bool {
		a := eligible[left].candidate
		b := eligible[right].candidate
		if a.FirstPendingAt.Equal(b.FirstPendingAt) {
			return a.AdmissionSequence < b.AdmissionSequence
		}
		return a.FirstPendingAt.Before(b.FirstPendingAt)
	})

	fragments := make([][]byte, 0, o.semantic.StateBatchMaxEntries)
	reservations := make([]*deliveryReservation, 0, o.semantic.StateBatchMaxEntries)
	keys := make([]deliveryKey, 0, o.semantic.StateBatchMaxEntries)
	size := len(monsterStatePrefix) + len(monsterStateSuffix)
	var firstPending time.Time
	for _, current := range eligible {
		if len(fragments) >= o.semantic.StateBatchMaxEntries {
			break
		}
		added := len(current.candidate.Projection.Payload)
		if len(fragments) > 0 {
			added++
		}
		if size+added > o.limits.MaxFrameBytes {
			break
		}
		size += added
		fragments = append(
			fragments,
			current.candidate.Projection.Payload,
		)
		reservations = append(
			reservations,
			current.candidate.Reservation,
		)
		keys = append(keys, current.key)
		if firstPending.IsZero() ||
			current.candidate.FirstPendingAt.Before(firstPending) {
			firstPending = current.candidate.FirstPendingAt
		}
	}
	if len(fragments) == 0 {
		return nil
	}
	for _, key := range keys {
		candidate := o.latest[key]
		delete(o.latest, key)
		o.removeLatestOrderKeyLocked(key)
		o.semanticBytes -= candidate.Projection.LogicalBytes
	}
	return &outboundSelection{
		fragments:    fragments,
		reservations: reservations,
		class:        deliveryLatestState,
		firstPending: firstPending,
	}
}

func (o *outbox) selectEphemeralLocked() *outboundSelection {
	for index := range o.ephemeral {
		candidate := &o.ephemeral[index]
		if !o.candidateEligibleLocked(candidate) {
			continue
		}
		selected := *candidate
		copy(o.ephemeral[index:], o.ephemeral[index+1:])
		o.ephemeral[len(o.ephemeral)-1] = deliveryCandidate{}
		o.ephemeral = o.ephemeral[:len(o.ephemeral)-1]
		o.semanticBytes -= selected.Projection.LogicalBytes
		return &outboundSelection{
			payload:      selected.Projection.Payload,
			reservations: reservationSlice(selected.Reservation),
			class:        deliveryEphemeral,
			firstPending: selected.FirstPendingAt,
		}
	}
	return nil
}

func (o *outbox) candidateEligibleLocked(
	candidate *deliveryCandidate,
) bool {
	if candidate.RouteBarrier != 0 {
		state, exists := o.routeBarriers[candidate.RouteBarrier]
		if exists && state == routeBarrierPending {
			return false
		}
	}
	if candidate.Key == nil || candidate.Revision == 0 {
		return true
	}
	for _, barrier := range o.lifecycleBarriers[*candidate.Key] {
		if barrier.revision < uint64(candidate.Revision) {
			return false
		}
	}
	return true
}

func (o *outbox) removeLatestOrderKeyLocked(key deliveryKey) {
	for index, current := range o.latestOrder {
		if current == key {
			o.latestOrder = append(
				o.latestOrder[:index],
				o.latestOrder[index+1:]...,
			)
			return
		}
	}
}

func reservationSlice(
	reservation *deliveryReservation,
) []*deliveryReservation {
	if reservation == nil {
		return nil
	}
	return []*deliveryReservation{reservation}
}

type purgeResult struct {
	Entries int
	Bytes   int
}

func (o *outbox) PurgeReplaceableOutside(
	scope deliveryScope,
) purgeResult {
	o.mu.Lock()
	defer o.mu.Unlock()
	var result purgeResult
	for key, candidate := range o.latest {
		if key.Scope.Private || key.Scope == scope {
			continue
		}
		result.Entries++
		result.Bytes += candidate.Projection.LogicalBytes
		o.removeLatestLocked(key)
	}
	retained := o.ephemeral[:0]
	for index := range o.ephemeral {
		candidate := o.ephemeral[index]
		if candidate.Key != nil &&
			!candidate.Key.Scope.Private &&
			candidate.Key.Scope != scope {
			result.Entries++
			result.Bytes += candidate.Projection.LogicalBytes
			o.semanticBytes -= candidate.Projection.LogicalBytes
			candidate.Reservation.Release()
			continue
		}
		retained = append(retained, candidate)
	}
	clear(o.ephemeral[len(retained):])
	o.ephemeral = retained
	if metrics := o.metrics(); metrics != nil {
		metrics.oldScopePurgedEntries.Add(uint64(result.Entries))
		metrics.oldScopePurgedBytes.Add(uint64(result.Bytes))
	}
	return result
}

type reclaimResult struct {
	Entries          int
	Bytes            int
	ExpiredEntries   int
	ReclaimedEntries int
}

func (o *outbox) ReclaimEphemeral(
	now time.Time,
	reclaimUnexpired bool,
) reclaimResult {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.reclaimEphemeralLocked(now, reclaimUnexpired)
}

func (o *outbox) metrics() *deliveryMetrics {
	if o.owner == nil {
		return nil
	}
	return o.owner.deliveryMetrics
}

func (o *outbox) recordAcceptedCandidate(
	class deliveryClass,
	transferred bool,
) {
	if transferred {
		return
	}
	if metrics := o.metrics(); metrics != nil {
		metrics.acceptedCandidates[class].Add(1)
	}
}

func (o *outbox) recordReplacement(
	class deliveryClass,
	supersededBytes int,
	transferred bool,
) {
	if transferred {
		return
	}
	if metrics := o.metrics(); metrics != nil {
		metrics.acceptedCandidates[class].Add(1)
		metrics.replacements.Add(1)
		metrics.supersededLogicalBytes.Add(
			uint64(supersededBytes),
		)
	}
}

func (o *outbox) recordStaleCovered() {
	if metrics := o.metrics(); metrics != nil {
		metrics.staleCandidatesCovered.Add(1)
	}
}

func (o *outbox) recordIdenticalCovered() {
	if metrics := o.metrics(); metrics != nil {
		metrics.identicalRevisionCovered.Add(1)
	}
}

func (o *outbox) recordConflictingRevision() {
	if metrics := o.metrics(); metrics != nil {
		metrics.conflictingRevisionInvariants.Add(1)
	}
}

func (o *outbox) recordEphemeralExpired(entries int) {
	if entries <= 0 {
		return
	}
	if metrics := o.metrics(); metrics != nil {
		metrics.ephemeralExpired.Add(uint64(entries))
	}
}

func (o *outbox) recordEphemeralIncomingDropped() {
	if metrics := o.metrics(); metrics != nil {
		metrics.ephemeralIncomingDropped.Add(1)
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
		entries:     o.totalEntriesLocked(),
		queuedBytes: o.queuedBytes + o.semanticBytes,
	}

	if stats.entries == 0 {
		return stats
	}

	oldestAt := time.Time{}
	if o.count > 0 {
		oldestAt = o.slots[o.head].admittedAt
	}
	for _, candidate := range o.latest {
		if oldestAt.IsZero() ||
			candidate.FirstPendingAt.Before(oldestAt) {
			oldestAt = candidate.FirstPendingAt
		}
	}
	for index := range o.ephemeral {
		if oldestAt.IsZero() ||
			o.ephemeral[index].FirstPendingAt.Before(oldestAt) {
			oldestAt = o.ephemeral[index].FirstPendingAt
		}
	}
	age := o.now().Sub(oldestAt)

	// A test clock or wall-clock correction could move backwards. Queue age
	// is operational elapsed time and should never be reported as negative.
	if age > 0 {
		stats.oldestAge = age
	}

	return stats
}
