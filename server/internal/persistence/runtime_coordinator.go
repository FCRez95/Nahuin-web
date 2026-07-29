package persistence

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net"
	"sync"
	"time"

	"nahuin/server/internal/world"
)

var (
	ErrPersistencePending           = errors.New("character persistence is pending")
	ErrPersistenceReserved          = errors.New("character persistence is reserved")
	ErrPersistenceCapacity          = errors.New("persistence tracked-player capacity is exhausted")
	ErrPersistenceCoordinatorSealed = errors.New("persistence coordinator is sealed")
	ErrStalePersistenceTicket       = errors.New("stale persistence ticket")
	ErrIllegalPersistenceTransition = errors.New("illegal persistence lifecycle transition")
)

type PersistenceTicket struct {
	playerID   string
	generation uint64
}

type LeaveTicket struct {
	playerID   string
	generation uint64
}

type LeaveWaitOutcome string

const (
	LeaveWaitPersisted       LeaveWaitOutcome = "persisted"
	LeaveWaitTerminalFailure LeaveWaitOutcome = "terminal_failure"
	LeaveWaitCancelled       LeaveWaitOutcome = "cancelled"
	LeaveWaitDetached        LeaveWaitOutcome = "detached"
	LeaveWaitStaleTicket     LeaveWaitOutcome = "stale_ticket"
)

type LeaveWaitResult struct {
	Outcome LeaveWaitOutcome
	Err     error
}

type LeaveFallback string

const (
	LeaveFallbackRestore LeaveFallback = "restore"
	LeaveFallbackDetach  LeaveFallback = "detach"
)

type LeaveResolutionOutcome string

const (
	LeaveRestored         LeaveResolutionOutcome = "restored"
	LeaveAlreadyCompleted LeaveResolutionOutcome = "already_completed"
	LeaveAlreadyDetached  LeaveResolutionOutcome = "already_detached"
	LeaveTerminalReserved LeaveResolutionOutcome = "terminal_reserved"
	LeaveStaleTicket      LeaveResolutionOutcome = "stale_ticket"
)

type LeaveResolution struct {
	Outcome           LeaveResolutionOutcome
	OnlineTicket      PersistenceTicket
	RestoredPlayer    world.RuntimePlayer
	HasRestoredPlayer bool
	Err               error
}

type OnlinePersistenceConflictEvent struct {
	Ticket         PersistenceTicket
	PlayerID       string
	ZoneID         string
	Removal        world.EntityTombstone
	ConflictReason string
}

type RuntimePersistenceLifecycleSink interface {
	HandleOnlinePersistenceConflict(OnlinePersistenceConflictEvent)
}

type RuntimePersistenceWorld interface {
	PlayerPersistenceStatus(string) (world.PlayerPersistenceStatus, bool)
	PlayerPersistenceSnapshot(string) (world.PlayerPersistenceSnapshot, bool)
	RemovePlayerForPersistence(string) (world.PlayerPersistenceSnapshot, bool)
	RestorePlayerFromPersistence(world.PlayerPersistenceSnapshot) (world.RuntimePlayer, error)
	AcknowledgePlayerPersistence(string, int64) error
}

type RuntimePersistenceCoordinator interface {
	ReserveEntry(string, int64) (PersistenceTicket, error)
	ActivateEntry(PersistenceTicket) error
	AbortEntry(PersistenceTicket) error
	ResolveBeforeEntry(string) error
	BeginLeave(PersistenceTicket, world.PlayerPersistenceSnapshot) (LeaveTicket, error)
	WaitLeave(context.Context, LeaveTicket) LeaveWaitResult
	ResolveLeave(LeaveTicket, LeaveFallback) LeaveResolution
	DetachOnline(PersistenceTicket, world.PlayerPersistenceSnapshot) error
	TransferToShutdown(PersistenceTicket, world.PlayerPersistenceSnapshot) error
	MetricsSnapshot() RuntimePersistenceMetrics
	SealAndDrain(context.Context) (int, error)
}

type playerPersistenceState string

const (
	playerPersistenceEntryReserved    playerPersistenceState = "entry_reserved"
	playerPersistenceOnline           playerPersistenceState = "online"
	playerPersistenceOnlineConflicted playerPersistenceState = "online_conflicted"
	playerPersistenceLeaveFrozen      playerPersistenceState = "leave_frozen"
	playerPersistenceDetached         playerPersistenceState = "detached"
	playerPersistenceShutdownOwned    playerPersistenceState = "shutdown_owned"
	playerPersistenceTerminalReserved playerPersistenceState = "terminal_reserved"
	playerPersistenceCompleted        playerPersistenceState = "completed"
)

type persistenceRecord struct {
	playerID          string
	generation        uint64
	lineageID         string
	state             playerPersistenceState
	persistedRevision int64
	finalSnapshot     *world.PlayerPersistenceSnapshot
	activeSnapshot    *world.PlayerPersistenceSnapshot
	expectedRevision  int64
	attempts          int
	lastFailure       error
	retryExhaustedAt  time.Time
	dueAt             time.Time
	queueSequence     uint64
	heapIndex         int
	active            bool
	leaveResult       *LeaveWaitResult
	leaveResolved     bool
	leaveSignal       chan struct{}
	leaveSignalOnce   sync.Once
	terminalReason    string
	incidentLogged    bool
}

type persistenceQueue []*persistenceRecord

func (queue persistenceQueue) Len() int { return len(queue) }
func (queue persistenceQueue) Less(i, j int) bool {
	if queue[i].dueAt.Equal(queue[j].dueAt) {
		return queue[i].queueSequence < queue[j].queueSequence
	}
	return queue[i].dueAt.Before(queue[j].dueAt)
}
func (queue persistenceQueue) Swap(i, j int) {
	queue[i], queue[j] = queue[j], queue[i]
	queue[i].heapIndex = i
	queue[j].heapIndex = j
}
func (queue *persistenceQueue) Push(value any) {
	record := value.(*persistenceRecord)
	record.heapIndex = len(*queue)
	*queue = append(*queue, record)
}
func (queue *persistenceQueue) Pop() any {
	old := *queue
	last := len(old) - 1
	record := old[last]
	old[last] = nil
	record.heapIndex = -1
	*queue = old[:last]
	return record
}

type Coordinator struct {
	mu         sync.Mutex
	config     RuntimePersistenceConfig
	store      RuntimeSnapshotStore
	world      RuntimePersistenceWorld
	sink       RuntimePersistenceLifecycleSink
	records    map[string]*persistenceRecord
	queue      persistenceQueue
	generation uint64
	sequence   uint64
	active     int
	sealed     bool
	wake       chan struct{}
	stop       chan struct{}
	stopOnce   sync.Once
	done       chan struct{}
	metrics    RuntimePersistenceMetrics
	random     *rand.Rand
}

func NewRuntimePersistenceCoordinator(
	config RuntimePersistenceConfig,
	store RuntimeSnapshotStore,
	persistenceWorld RuntimePersistenceWorld,
	sink RuntimePersistenceLifecycleSink,
) (*Coordinator, error) {
	if err := validateRuntimePersistenceConfig(config); err != nil {
		return nil, err
	}
	if store == nil || persistenceWorld == nil {
		return nil, errors.New("persistence coordinator dependencies are unavailable")
	}
	coordinator := &Coordinator{
		config:  config,
		store:   store,
		world:   persistenceWorld,
		sink:    sink,
		records: map[string]*persistenceRecord{},
		queue:   persistenceQueue{},
		wake:    make(chan struct{}, 1),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		random:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	heap.Init(&coordinator.queue)
	go coordinator.schedule()
	return coordinator, nil
}

func (coordinator *Coordinator) ReserveEntry(
	playerID string,
	loadedRevision int64,
) (PersistenceTicket, error) {
	if playerID == "" || loadedRevision < 0 {
		return PersistenceTicket{}, errors.New("invalid persistence entry reservation")
	}
	lineageID, err := newPersistenceLineageID()
	if err != nil {
		return PersistenceTicket{}, err
	}

	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if coordinator.sealed {
		return PersistenceTicket{}, ErrPersistenceCoordinatorSealed
	}
	if existing := coordinator.records[playerID]; existing != nil {
		return PersistenceTicket{}, ErrPersistenceReserved
	}
	if len(coordinator.records) >= coordinator.config.MaxTrackedPlayers {
		coordinator.metrics.TrackedPlayerCapacityRejections++
		return PersistenceTicket{}, ErrPersistenceCapacity
	}
	if coordinator.generation == math.MaxUint64 {
		coordinator.metrics.LifecycleInvariantFailures++
		return PersistenceTicket{}, ErrPersistenceCapacity
	}
	coordinator.generation++
	record := &persistenceRecord{
		playerID:          playerID,
		generation:        coordinator.generation,
		lineageID:         lineageID,
		state:             playerPersistenceEntryReserved,
		persistedRevision: loadedRevision,
		heapIndex:         -1,
		leaveSignal:       make(chan struct{}),
	}
	coordinator.records[playerID] = record
	return ticketFor(record), nil
}

func (coordinator *Coordinator) ActivateEntry(ticket PersistenceTicket) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if coordinator.sealed {
		return ErrPersistenceCoordinatorSealed
	}
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		return err
	}
	if record.state != playerPersistenceEntryReserved {
		return coordinator.illegalTransitionLocked()
	}
	record.state = playerPersistenceOnline
	phaseSlots := max(1, min(coordinator.config.MaxTrackedPlayers, 1024))
	phase := time.Duration(record.generation%uint64(phaseSlots)) *
		coordinator.config.AutosaveInterval / time.Duration(phaseSlots)
	coordinator.enqueueLocked(record, time.Now().Add(phase))
	return nil
}

func (coordinator *Coordinator) AbortEntry(ticket PersistenceTicket) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		return err
	}
	if record.state != playerPersistenceEntryReserved {
		return coordinator.illegalTransitionLocked()
	}
	record.state = playerPersistenceCompleted
	delete(coordinator.records, record.playerID)
	return nil
}

func (coordinator *Coordinator) ResolveBeforeEntry(playerID string) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if coordinator.sealed {
		return ErrPersistenceCoordinatorSealed
	}
	record := coordinator.records[playerID]
	if record == nil {
		return nil
	}
	if record.state == playerPersistenceCompleted && !record.active {
		delete(coordinator.records, playerID)
		return nil
	}
	if record.state == playerPersistenceTerminalReserved &&
		record.terminalReason == "retry_exhausted" &&
		time.Since(record.retryExhaustedAt) >= coordinator.config.RecoveryCooldown {
		record.state = playerPersistenceDetached
		record.attempts = 0
		record.lastFailure = nil
		coordinator.enqueueLocked(record, time.Now())
	}
	return ErrPersistencePending
}

func (coordinator *Coordinator) BeginLeave(
	ticket PersistenceTicket,
	snapshot world.PlayerPersistenceSnapshot,
) (LeaveTicket, error) {
	if err := coordinator.store.ValidateRuntimeSnapshot(snapshot); err != nil {
		return LeaveTicket{}, err
	}
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		return LeaveTicket{}, err
	}
	if record.state != playerPersistenceOnline {
		return LeaveTicket{}, coordinator.illegalTransitionLocked()
	}
	record.state = playerPersistenceLeaveFrozen
	record.finalSnapshot = copySnapshot(snapshot)
	leaveTicket := leaveTicketFor(record)
	if snapshot.Revision <= record.persistedRevision {
		coordinator.completeRecordLocked(record, LeaveWaitPersisted, nil)
		return leaveTicket, nil
	}
	if record.active {
		coordinator.metrics.CoalescedSnapshots++
	} else {
		coordinator.enqueueLocked(record, time.Now())
	}
	return leaveTicket, nil
}

func (coordinator *Coordinator) WaitLeave(
	ctx context.Context,
	ticket LeaveTicket,
) LeaveWaitResult {
	coordinator.mu.Lock()
	record, err := coordinator.recordForLeaveTicketLocked(ticket)
	if err != nil {
		coordinator.metrics.LifecycleInvariantFailures++
		coordinator.mu.Unlock()
		return LeaveWaitResult{Outcome: LeaveWaitStaleTicket, Err: err}
	}
	if record.leaveResult != nil {
		result := *record.leaveResult
		coordinator.mu.Unlock()
		return result
	}
	signal := record.leaveSignal
	coordinator.mu.Unlock()

	select {
	case <-signal:
		coordinator.mu.Lock()
		defer coordinator.mu.Unlock()
		record, err = coordinator.recordForLeaveTicketLocked(ticket)
		if err != nil || record.leaveResult == nil {
			coordinator.metrics.LifecycleInvariantFailures++
			return LeaveWaitResult{Outcome: LeaveWaitStaleTicket, Err: ErrStalePersistenceTicket}
		}
		return *record.leaveResult
	case <-ctx.Done():
		coordinator.mu.Lock()
		defer coordinator.mu.Unlock()
		record, err = coordinator.recordForLeaveTicketLocked(ticket)
		if err == nil && record.leaveResult != nil {
			return *record.leaveResult
		}
		coordinator.metrics.SaveAndLeaveTimeouts++
		return LeaveWaitResult{Outcome: LeaveWaitCancelled, Err: ctx.Err()}
	}
}

func (coordinator *Coordinator) ResolveLeave(
	ticket LeaveTicket,
	fallback LeaveFallback,
) LeaveResolution {
	coordinator.mu.Lock()
	var terminalIncident *persistenceTerminalIncident
	defer func() {
		coordinator.mu.Unlock()
		logPersistenceTerminalIncident(terminalIncident)
	}()
	record, err := coordinator.recordForLeaveTicketLocked(ticket)
	if err != nil {
		coordinator.metrics.LifecycleInvariantFailures++
		return LeaveResolution{Outcome: LeaveStaleTicket, Err: err}
	}
	switch record.state {
	case playerPersistenceCompleted:
		record.leaveResolved = true
		delete(coordinator.records, record.playerID)
		return LeaveResolution{Outcome: LeaveAlreadyCompleted}
	case playerPersistenceDetached:
		return LeaveResolution{Outcome: LeaveAlreadyDetached}
	case playerPersistenceTerminalReserved:
		return LeaveResolution{
			Outcome: LeaveTerminalReserved,
			Err:     record.lastFailure,
		}
	case playerPersistenceLeaveFrozen:
		switch fallback {
		case LeaveFallbackRestore:
			if record.finalSnapshot == nil {
				missingErr := errors.New("missing leave snapshot during restore")
				terminalIncident = coordinator.toTerminalLocked(record, "missing_snapshot", missingErr)
				return LeaveResolution{
					Outcome: LeaveTerminalReserved,
					Err:     missingErr,
				}
			}
			restoredSnapshot := copySnapshot(*record.finalSnapshot)
			restoredPlayer, restoreErr := coordinator.world.RestorePlayerFromPersistence(
				*restoredSnapshot,
			)
			if restoreErr != nil {
				terminalIncident = coordinator.toTerminalLocked(record, "restore_failed", restoreErr)
				return LeaveResolution{
					Outcome: LeaveTerminalReserved,
					Err:     restoreErr,
				}
			}
			record.state = playerPersistenceOnline
			record.finalSnapshot = nil
			record.leaveResult = nil
			record.leaveSignal = make(chan struct{})
			record.leaveSignalOnce = sync.Once{}
			record.attempts = 0
			coordinator.enqueueLocked(record, time.Now().Add(coordinator.config.AutosaveInterval))
			return LeaveResolution{
				Outcome:           LeaveRestored,
				OnlineTicket:      ticketFor(record),
				RestoredPlayer:    restoredPlayer,
				HasRestoredPlayer: true,
			}
		case LeaveFallbackDetach:
			record.state = playerPersistenceDetached
			if !record.active {
				coordinator.enqueueLocked(record, time.Now())
			}
			return LeaveResolution{Outcome: LeaveAlreadyDetached}
		default:
			return LeaveResolution{
				Outcome: LeaveStaleTicket,
				Err:     coordinator.illegalTransitionLocked(),
			}
		}
	default:
		return LeaveResolution{
			Outcome: LeaveStaleTicket,
			Err:     coordinator.illegalTransitionLocked(),
		}
	}
}

func (coordinator *Coordinator) DetachOnline(
	ticket PersistenceTicket,
	snapshot world.PlayerPersistenceSnapshot,
) error {
	return coordinator.takeFinalOwnership(ticket, snapshot, playerPersistenceDetached)
}

func (coordinator *Coordinator) TransferToShutdown(
	ticket PersistenceTicket,
	snapshot world.PlayerPersistenceSnapshot,
) error {
	return coordinator.takeFinalOwnership(ticket, snapshot, playerPersistenceShutdownOwned)
}

func (coordinator *Coordinator) takeFinalOwnership(
	ticket PersistenceTicket,
	snapshot world.PlayerPersistenceSnapshot,
	next playerPersistenceState,
) error {
	validationErr := coordinator.store.ValidateRuntimeSnapshot(snapshot)
	coordinator.mu.Lock()
	var terminalIncident *persistenceTerminalIncident
	defer func() {
		coordinator.mu.Unlock()
		logPersistenceTerminalIncident(terminalIncident)
	}()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		coordinator.metrics.LifecycleInvariantFailures++
		return err
	}
	if coordinator.sealed {
		record.finalSnapshot = copySnapshot(snapshot)
		terminalIncident = coordinator.toTerminalLocked(
			record,
			"transition_after_seal",
			ErrPersistenceCoordinatorSealed,
		)
		return nil
	}
	if record.state != playerPersistenceOnline {
		record.finalSnapshot = copySnapshot(snapshot)
		transitionErr := coordinator.illegalTransitionLocked()
		terminalIncident = coordinator.toTerminalLocked(record, "illegal_final_ownership", transitionErr)
		return nil
	}
	record.finalSnapshot = copySnapshot(snapshot)
	if validationErr != nil {
		coordinator.metrics.PermanentFailures++
		terminalIncident = coordinator.toTerminalLocked(record, "validation_failure", validationErr)
		return nil
	}
	record.state = next
	if snapshot.Revision <= record.persistedRevision {
		coordinator.completeRecordLocked(record, LeaveWaitPersisted, nil)
		coordinator.reclaimCompletedLocked(record)
		return nil
	}
	if record.active {
		coordinator.metrics.CoalescedSnapshots++
	} else {
		coordinator.enqueueLocked(record, time.Now())
	}
	return nil
}

func (coordinator *Coordinator) MetricsSnapshot() RuntimePersistenceMetrics {
	now := time.Now()
	type onlineMetricView struct {
		generation     uint64
		active         bool
		activeRevision int64
	}
	coordinator.mu.Lock()
	onlineViews := make(map[string]onlineMetricView, len(coordinator.records))
	for playerID, record := range coordinator.records {
		if record.state != playerPersistenceOnline {
			continue
		}
		view := onlineMetricView{
			generation: record.generation,
			active:     record.active,
		}
		if record.activeSnapshot != nil {
			view.activeRevision = record.activeSnapshot.Revision
		}
		onlineViews[playerID] = view
	}
	coordinator.mu.Unlock()

	worldSummary := coordinator.worldStatusSummary(now)
	onlineStatuses := make(map[string]world.PlayerPersistenceStatus, len(onlineViews))
	for playerID := range onlineViews {
		if status, found := coordinator.world.PlayerPersistenceStatus(playerID); found {
			onlineStatuses[playerID] = status
		}
	}

	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	metrics := coordinator.metrics
	metrics.ActiveSaves = int64(coordinator.active)
	metrics.DirtyPlayers = int64(worldSummary.DirtyPlayers)
	metrics.PendingSnapshots = 0
	oldest := worldSummary.OldestDirtyAge
	terminal := int64(0)
	for _, record := range coordinator.records {
		if record.state == playerPersistenceOnline {
			view, viewFound := onlineViews[record.playerID]
			status, statusFound := onlineStatuses[record.playerID]
			if viewFound && view.generation == record.generation &&
				statusFound && status.Dirty &&
				(!view.active || view.activeRevision == 0 ||
					status.Revision > view.activeRevision) {
				metrics.PendingSnapshots++
			}
		}
		if record.finalSnapshot != nil &&
			record.finalSnapshot.Revision > record.persistedRevision {
			metrics.DirtyPlayers++
			if !record.active {
				metrics.PendingSnapshots++
			}
			if !record.finalSnapshot.DirtySince.IsZero() {
				age := now.Sub(record.finalSnapshot.DirtySince)
				if age > oldest {
					oldest = age
				}
			}
		}
		if record.state == playerPersistenceTerminalReserved {
			terminal++
		}
	}
	metrics.TerminalReservations = terminal
	if oldest > 0 {
		metrics.OldestDirtyAgeMilliseconds = oldest.Milliseconds()
	}
	return metrics
}

type persistenceWorldSummary interface {
	PersistenceStatusSummary(time.Time) world.PersistenceStatusSummary
}

func (coordinator *Coordinator) worldStatusSummary(now time.Time) world.PersistenceStatusSummary {
	if provider, ok := coordinator.world.(persistenceWorldSummary); ok {
		return provider.PersistenceStatusSummary(now)
	}
	return world.PersistenceStatusSummary{}
}

func (coordinator *Coordinator) SealAndDrain(ctx context.Context) (int, error) {
	coordinator.mu.Lock()
	coordinator.sealed = true
	for _, record := range coordinator.records {
		if !record.active &&
			(record.state == playerPersistenceDetached ||
				record.state == playerPersistenceShutdownOwned ||
				record.state == playerPersistenceLeaveFrozen) {
			coordinator.enqueueLocked(record, time.Now())
		}
	}
	coordinator.mu.Unlock()
	coordinator.signalWake()

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		coordinator.mu.Lock()
		remaining := coordinator.dirtyOwnedLocked()
		active := coordinator.active
		pending := coordinator.queue.Len()
		coordinator.metrics.ShutdownDirtyPlayersRemaining = int64(remaining)
		coordinator.mu.Unlock()
		if remaining == 0 && active == 0 && pending == 0 {
			coordinator.stopScheduler()
			return 0, nil
		}
		select {
		case <-ctx.Done():
			coordinator.stopScheduler()
			return remaining, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (coordinator *Coordinator) schedule() {
	timer := time.NewTimer(time.Hour)
	defer close(coordinator.done)
	defer timer.Stop()
	for {
		coordinator.mu.Lock()
		if coordinator.queue.Len() == 0 || coordinator.active >= coordinator.config.MaxConcurrentSaves {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			coordinator.mu.Unlock()
			select {
			case <-coordinator.wake:
			case <-coordinator.stop:
				return
			}
			continue
		}
		record := coordinator.queue[0]
		wait := time.Until(record.dueAt)
		if wait > 0 {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(wait)
			coordinator.mu.Unlock()
			select {
			case <-timer.C:
			case <-coordinator.wake:
			case <-coordinator.stop:
				return
			}
			continue
		}
		heap.Pop(&coordinator.queue)
		if record.active || record.state == playerPersistenceCompleted ||
			record.state == playerPersistenceTerminalReserved ||
			record.state == playerPersistenceEntryReserved ||
			record.state == playerPersistenceOnlineConflicted {
			coordinator.mu.Unlock()
			continue
		}
		record.active = true
		coordinator.active++
		coordinator.metrics.SaveAttempts++
		state := record.state
		ticket := ticketFor(record)
		coordinator.mu.Unlock()
		go coordinator.runAttempt(ticket, state)
	}
}

func (coordinator *Coordinator) stopScheduler() {
	coordinator.stopOnce.Do(func() {
		close(coordinator.stop)
	})
}

func (coordinator *Coordinator) runAttempt(
	ticket PersistenceTicket,
	state playerPersistenceState,
) {
	var snapshot world.PlayerPersistenceSnapshot
	var ok bool
	if state == playerPersistenceOnline {
		snapshot, ok = coordinator.world.PlayerPersistenceSnapshot(ticket.playerID)
		if !ok || snapshot.Revision == snapshot.PersistedRevision {
			coordinator.finishWithoutStore(ticket, snapshot, ok)
			return
		}
	} else {
		coordinator.mu.Lock()
		record, err := coordinator.recordForTicketLocked(ticket)
		if err == nil && record.finalSnapshot != nil {
			snapshot = *copySnapshot(*record.finalSnapshot)
			ok = true
		}
		coordinator.mu.Unlock()
		if !ok {
			coordinator.finishAttempt(ticket, snapshot, SaveRuntimePlayerResult{}, errors.New("missing final persistence snapshot"))
			return
		}
	}

	coordinator.mu.Lock()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		coordinator.releaseActiveLocked(nil)
		coordinator.mu.Unlock()
		return
	}
	record.activeSnapshot = copySnapshot(snapshot)
	record.expectedRevision = record.persistedRevision
	lineageID := record.lineageID
	expected := record.expectedRevision
	coordinator.mu.Unlock()

	attemptContext, cancel := context.WithTimeout(context.Background(), coordinator.config.SaveTimeout)
	result, saveErr := coordinator.store.SaveRuntimeSnapshot(attemptContext, SaveRuntimeSnapshotRequest{
		Snapshot:                  snapshot,
		ExpectedPersistedRevision: expected,
		LineageID:                 lineageID,
	})
	cancel()
	coordinator.finishAttempt(ticket, snapshot, result, saveErr)
}

func (coordinator *Coordinator) finishWithoutStore(
	ticket PersistenceTicket,
	snapshot world.PlayerPersistenceSnapshot,
	found bool,
) {
	coordinator.mu.Lock()
	var terminalIncident *persistenceTerminalIncident
	defer func() {
		coordinator.mu.Unlock()
		logPersistenceTerminalIncident(terminalIncident)
	}()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		coordinator.releaseActiveLocked(nil)
		return
	}
	coordinator.releaseActiveLocked(record)
	if record.state == playerPersistenceOnline {
		coordinator.enqueueLocked(record, time.Now().Add(coordinator.config.AutosaveInterval))
	} else if found && snapshot.Revision <= record.persistedRevision {
		coordinator.completeRecordLocked(record, LeaveWaitPersisted, nil)
		coordinator.reclaimCompletedLocked(record)
	} else {
		terminalIncident = coordinator.toTerminalLocked(
			record,
			"missing_snapshot",
			errors.New("persistence snapshot disappeared"),
		)
	}
}

func (coordinator *Coordinator) finishAttempt(
	ticket PersistenceTicket,
	snapshot world.PlayerPersistenceSnapshot,
	result SaveRuntimePlayerResult,
	saveErr error,
) {
	var conflictEvent *OnlinePersistenceConflictEvent
	coordinator.mu.Lock()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil {
		coordinator.releaseActiveLocked(nil)
		coordinator.mu.Unlock()
		return
	}
	coordinator.releaseActiveLocked(record)
	record.activeSnapshot = nil

	if saveErr == nil && result.Covered && result.PersistedRevision >= snapshot.Revision {
		record.attempts = 0
		record.persistedRevision = max(record.persistedRevision, result.PersistedRevision)
		coordinator.metrics.SuccessfulSaves++
		if result.PersistedRevision > snapshot.Revision {
			coordinator.metrics.StaleSnapshotsIgnored++
		}
		state := record.state
		playerID := record.playerID
		if state != playerPersistenceOnline && (record.finalSnapshot == nil ||
			record.finalSnapshot.Revision <= record.persistedRevision) {
			coordinator.completeRecordLocked(record, LeaveWaitPersisted, nil)
			coordinator.reclaimCompletedLocked(record)
		} else if state != playerPersistenceOnline {
			coordinator.enqueueLocked(record, time.Now())
		}
		coordinator.mu.Unlock()
		if state == playerPersistenceOnline {
			_ = coordinator.world.AcknowledgePlayerPersistence(playerID, result.PersistedRevision)
			coordinator.scheduleNextOnlinePoll(ticket)
		}
		coordinator.signalWake()
		return
	}

	if saveErr == nil && !result.Covered {
		coordinator.metrics.SnapshotConflicts++
		saveErr = fmt.Errorf("persistence snapshot conflict: %s", result.ConflictReason)
		if record.state == playerPersistenceOnline {
			record.state = playerPersistenceOnlineConflicted
			coordinator.mu.Unlock()
			conflictEvent = coordinator.quarantineOnlineConflict(ticket, result.ConflictReason, saveErr)
			if conflictEvent != nil && coordinator.sink != nil {
				coordinator.sink.HandleOnlinePersistenceConflict(*conflictEvent)
			}
			coordinator.signalWake()
			return
		}
		terminalIncident := coordinator.toTerminalLocked(record, result.ConflictReason, saveErr)
		coordinator.mu.Unlock()
		logPersistenceTerminalIncident(terminalIncident)
		coordinator.signalWake()
		return
	}

	if saveErr == nil {
		saveErr = errors.New("persistence RPC did not cover requested revision")
	}
	if retryablePersistenceError(saveErr) {
		coordinator.metrics.TransientFailures++
		if record.state != playerPersistenceOnline &&
			record.finalSnapshot != nil &&
			record.finalSnapshot.Revision > snapshot.Revision {
			record.attempts = 0
			coordinator.metrics.CoalescedSnapshots++
			coordinator.enqueueLocked(record, time.Now())
			coordinator.mu.Unlock()
			coordinator.signalWake()
			return
		}
		record.attempts++
		record.lastFailure = saveErr
		if record.attempts < coordinator.config.MaxAttempts {
			coordinator.metrics.Retries++
			coordinator.enqueueLocked(record, time.Now().Add(coordinator.retryDelayLocked(record.attempts)))
			coordinator.mu.Unlock()
			coordinator.signalWake()
			return
		}
		record.retryExhaustedAt = time.Now()
		if record.state == playerPersistenceOnline {
			record.attempts = 0
			coordinator.enqueueLocked(record, time.Now().Add(coordinator.config.AutosaveInterval))
		} else if record.state == playerPersistenceLeaveFrozen {
			record.lastFailure = saveErr
			if record.leaveResult == nil {
				result := LeaveWaitResult{
					Outcome: LeaveWaitTerminalFailure,
					Err:     saveErr,
				}
				record.leaveResult = &result
				record.leaveSignalOnce.Do(func() { close(record.leaveSignal) })
			}
		} else {
			terminalIncident := coordinator.toTerminalLocked(record, "retry_exhausted", saveErr)
			coordinator.mu.Unlock()
			logPersistenceTerminalIncident(terminalIncident)
			coordinator.signalWake()
			return
		}
		coordinator.mu.Unlock()
		coordinator.signalWake()
		return
	}

	coordinator.metrics.PermanentFailures++
	if record.state == playerPersistenceOnline {
		record.state = playerPersistenceOnlineConflicted
		coordinator.mu.Unlock()
		conflictEvent = coordinator.quarantineOnlineConflict(ticket, "validation_failure", saveErr)
		if conflictEvent != nil && coordinator.sink != nil {
			coordinator.sink.HandleOnlinePersistenceConflict(*conflictEvent)
		}
		coordinator.signalWake()
		return
	}
	terminalIncident := coordinator.toTerminalLocked(record, "validation_failure", saveErr)
	coordinator.mu.Unlock()
	logPersistenceTerminalIncident(terminalIncident)
	coordinator.signalWake()
}

func (coordinator *Coordinator) scheduleNextOnlinePoll(ticket PersistenceTicket) {
	status, found := coordinator.world.PlayerPersistenceStatus(ticket.playerID)
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil || record.state != playerPersistenceOnline || coordinator.sealed {
		return
	}
	dueAt := time.Now().Add(coordinator.config.AutosaveInterval)
	if found && status.Dirty {
		coordinator.metrics.CoalescedSnapshots++
		dueAt = time.Now()
	}
	coordinator.enqueueLocked(record, dueAt)
}

func (coordinator *Coordinator) quarantineOnlineConflict(
	ticket PersistenceTicket,
	reason string,
	failure error,
) *OnlinePersistenceConflictEvent {
	snapshot, found := coordinator.world.RemovePlayerForPersistence(ticket.playerID)
	coordinator.mu.Lock()
	var terminalIncident *persistenceTerminalIncident
	defer func() {
		coordinator.mu.Unlock()
		logPersistenceTerminalIncident(terminalIncident)
	}()
	record, err := coordinator.recordForTicketLocked(ticket)
	if err != nil || record.state != playerPersistenceOnlineConflicted {
		coordinator.metrics.LifecycleInvariantFailures++
		return nil
	}
	if !found {
		terminalIncident = coordinator.toTerminalLocked(record, reason, failure)
		return nil
	}
	record.finalSnapshot = copySnapshot(snapshot)
	terminalIncident = coordinator.toTerminalLocked(record, reason, failure)
	coordinator.metrics.OnlineConflictDisconnects++
	return &OnlinePersistenceConflictEvent{
		Ticket:         ticket,
		PlayerID:       record.playerID,
		ZoneID:         snapshot.Player.ZoneID,
		Removal:        snapshot.Removal,
		ConflictReason: reason,
	}
}

func (coordinator *Coordinator) toTerminalLocked(
	record *persistenceRecord,
	reason string,
	failure error,
) *persistenceTerminalIncident {
	previous := record.state
	coordinator.removeQueuedLocked(record)
	record.state = playerPersistenceTerminalReserved
	record.terminalReason = reason
	record.lastFailure = failure
	if record.leaveResult == nil && previous == playerPersistenceLeaveFrozen {
		result := LeaveWaitResult{Outcome: LeaveWaitTerminalFailure, Err: failure}
		record.leaveResult = &result
		record.leaveSignalOnce.Do(func() { close(record.leaveSignal) })
	}
	if !record.incidentLogged {
		record.incidentLogged = true
		currentRevision := int64(0)
		if record.finalSnapshot != nil {
			currentRevision = record.finalSnapshot.Revision
		}
		return &persistenceTerminalIncident{
			characterID:      record.playerID,
			generation:       record.generation,
			previousState:    previous,
			currentRevision:  currentRevision,
			expectedRevision: record.expectedRevision,
			storedRevision:   record.persistedRevision,
			reason:           reason,
		}
	}
	return nil
}

type persistenceTerminalIncident struct {
	characterID      string
	generation       uint64
	previousState    playerPersistenceState
	currentRevision  int64
	expectedRevision int64
	storedRevision   int64
	reason           string
}

func logPersistenceTerminalIncident(incident *persistenceTerminalIncident) {
	if incident == nil {
		return
	}
	incidentID, _ := newPersistenceLineageID()
	log.Printf(
		"persistence_terminal_reservation incident_id=%s character_id=%s generation=%d previous_state=%s current_revision=%d expected_revision=%d stored_revision=%d reason=%s",
		incidentID,
		incident.characterID,
		incident.generation,
		incident.previousState,
		incident.currentRevision,
		incident.expectedRevision,
		incident.storedRevision,
		incident.reason,
	)
}

func (coordinator *Coordinator) completeRecordLocked(
	record *persistenceRecord,
	outcome LeaveWaitOutcome,
	err error,
) {
	wasLeave := record.state == playerPersistenceLeaveFrozen
	coordinator.removeQueuedLocked(record)
	record.state = playerPersistenceCompleted
	if wasLeave && record.leaveResult == nil {
		result := LeaveWaitResult{Outcome: outcome, Err: err}
		record.leaveResult = &result
		record.leaveSignalOnce.Do(func() { close(record.leaveSignal) })
	}
}

func (coordinator *Coordinator) reclaimCompletedLocked(record *persistenceRecord) {
	if record.state == playerPersistenceCompleted && record.leaveResult == nil && !record.active {
		delete(coordinator.records, record.playerID)
	}
}

func (coordinator *Coordinator) releaseActiveLocked(record *persistenceRecord) {
	if record != nil {
		record.active = false
	}
	if coordinator.active > 0 {
		coordinator.active--
	}
}

func (coordinator *Coordinator) enqueueLocked(record *persistenceRecord, dueAt time.Time) {
	if record.heapIndex >= 0 {
		if dueAt.Before(record.dueAt) {
			record.dueAt = dueAt
			heap.Fix(&coordinator.queue, record.heapIndex)
		}
		coordinator.signalWake()
		return
	}
	coordinator.sequence++
	record.dueAt = dueAt
	record.queueSequence = coordinator.sequence
	heap.Push(&coordinator.queue, record)
	coordinator.signalWake()
}

func (coordinator *Coordinator) removeQueuedLocked(record *persistenceRecord) {
	if record != nil && record.heapIndex >= 0 {
		heap.Remove(&coordinator.queue, record.heapIndex)
	}
}

func (coordinator *Coordinator) signalWake() {
	select {
	case coordinator.wake <- struct{}{}:
	default:
	}
}

func (coordinator *Coordinator) retryDelayLocked(attempt int) time.Duration {
	delay := coordinator.config.InitialBackoff
	for index := 1; index < attempt && delay < coordinator.config.MaxBackoff; index++ {
		if delay > coordinator.config.MaxBackoff/2 {
			delay = coordinator.config.MaxBackoff
			break
		}
		delay *= 2
	}
	if delay > coordinator.config.MaxBackoff {
		delay = coordinator.config.MaxBackoff
	}
	jitter := 0.8 + coordinator.random.Float64()*0.4
	return time.Duration(float64(delay) * jitter)
}

func retryablePersistenceError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) {
		return true
	}
	var networkError net.Error
	if errors.As(err, &networkError) {
		return true
	}
	var httpError *SupabaseHTTPError
	if errors.As(err, &httpError) {
		return httpError.StatusCode == 408 ||
			httpError.StatusCode == 425 ||
			httpError.StatusCode == 429 ||
			httpError.StatusCode >= 500
	}
	return false
}

func (coordinator *Coordinator) recordForTicketLocked(
	ticket PersistenceTicket,
) (*persistenceRecord, error) {
	record := coordinator.records[ticket.playerID]
	if ticket.playerID == "" || ticket.generation == 0 ||
		record == nil || record.generation != ticket.generation {
		return nil, ErrStalePersistenceTicket
	}
	return record, nil
}

func (coordinator *Coordinator) recordForLeaveTicketLocked(
	ticket LeaveTicket,
) (*persistenceRecord, error) {
	return coordinator.recordForTicketLocked(PersistenceTicket{
		playerID:   ticket.playerID,
		generation: ticket.generation,
	})
}

func (coordinator *Coordinator) illegalTransitionLocked() error {
	coordinator.metrics.LifecycleInvariantFailures++
	return ErrIllegalPersistenceTransition
}

func (coordinator *Coordinator) dirtyOwnedLocked() int {
	count := 0
	for _, record := range coordinator.records {
		if record.finalSnapshot != nil &&
			record.finalSnapshot.Revision > record.persistedRevision {
			count++
		}
	}
	return count
}

func ticketFor(record *persistenceRecord) PersistenceTicket {
	return PersistenceTicket{
		playerID:   record.playerID,
		generation: record.generation,
	}
}

func leaveTicketFor(record *persistenceRecord) LeaveTicket {
	return LeaveTicket{
		playerID:   record.playerID,
		generation: record.generation,
	}
}

func copySnapshot(snapshot world.PlayerPersistenceSnapshot) *world.PlayerPersistenceSnapshot {
	copied := world.ClonePlayerPersistenceSnapshot(snapshot)
	return &copied
}
