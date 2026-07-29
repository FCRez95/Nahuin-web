package persistence

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"nahuin/server/internal/world"
)

type controlledSnapshotStore struct {
	mu        sync.Mutex
	active    int
	maxActive int
	attempts  int
	started   chan SaveRuntimeSnapshotRequest
	release   chan struct{}
	results   []SaveRuntimePlayerResult
	errors    []error
}

func (store *controlledSnapshotStore) ValidateRuntimeSnapshot(world.PlayerPersistenceSnapshot) error {
	return nil
}

func (store *controlledSnapshotStore) SaveRuntimeSnapshot(
	ctx context.Context,
	request SaveRuntimeSnapshotRequest,
) (SaveRuntimePlayerResult, error) {
	store.mu.Lock()
	index := store.attempts
	store.attempts++
	store.active++
	if store.active > store.maxActive {
		store.maxActive = store.active
	}
	store.mu.Unlock()
	defer func() {
		store.mu.Lock()
		store.active--
		store.mu.Unlock()
	}()

	if store.started != nil {
		store.started <- request
	}
	if store.release != nil {
		select {
		case <-store.release:
		case <-ctx.Done():
			return SaveRuntimePlayerResult{}, ctx.Err()
		}
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if index < len(store.errors) && store.errors[index] != nil {
		return SaveRuntimePlayerResult{}, store.errors[index]
	}
	if index < len(store.results) {
		return store.results[index], nil
	}
	return SaveRuntimePlayerResult{
		PersistedRevision: request.Snapshot.Revision,
		Applied:           true,
		Covered:           true,
	}, nil
}

type recordingConflictSink struct {
	events chan OnlinePersistenceConflictEvent
}

func (sink *recordingConflictSink) HandleOnlinePersistenceConflict(
	event OnlinePersistenceConflictEvent,
) {
	sink.events <- event
}

func TestCoordinatorBoundsGlobalAndPerPlayerConcurrency(t *testing.T) {
	state := world.NewState()
	store := &controlledSnapshotStore{
		started: make(chan SaveRuntimeSnapshotRequest, 8),
		release: make(chan struct{}, 8),
	}
	config := testCoordinatorConfig()
	config.MaxConcurrentSaves = 2
	config.MaxTrackedPlayers = 8
	coordinator := newTestCoordinator(t, config, store, state, nil)

	for index := 0; index < 5; index++ {
		playerID := string(rune('a' + index))
		ticket, snapshot := dirtyDetachedPlayer(t, state, coordinator, playerID)
		if err := coordinator.DetachOnline(ticket, snapshot); err != nil {
			t.Fatal(err)
		}
	}

	first := <-store.started
	second := <-store.started
	if first.Snapshot.Player.PlayerID == second.Snapshot.Player.PlayerID {
		t.Fatal("one player received two simultaneous saves")
	}
	select {
	case third := <-store.started:
		t.Fatalf("third save started while both slots were occupied: %s", third.Snapshot.Player.PlayerID)
	case <-time.After(30 * time.Millisecond):
	}

	for index := 0; index < 5; index++ {
		store.release <- struct{}{}
		if index >= 2 {
			select {
			case <-store.started:
			case <-time.After(time.Second):
				t.Fatal("queued save did not start after capacity was released")
			}
		}
	}
	drainContext, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("drain = (%d, %v)", remaining, err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.maxActive != 2 {
		t.Fatalf("max active saves = %d, want 2", store.maxActive)
	}
}

func TestCoordinatorRetriesWithoutHoldingCapacity(t *testing.T) {
	state := world.NewState()
	store := &controlledSnapshotStore{
		errors: []error{context.DeadlineExceeded, nil},
	}
	config := testCoordinatorConfig()
	config.InitialBackoff = time.Millisecond
	config.MaxBackoff = time.Millisecond
	config.MaxAttempts = 2
	coordinator := newTestCoordinator(t, config, store, state, nil)
	ticket, snapshot := dirtyDetachedPlayer(t, state, coordinator, "retry")
	if err := coordinator.DetachOnline(ticket, snapshot); err != nil {
		t.Fatal(err)
	}

	drainContext, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("drain = (%d, %v)", remaining, err)
	}
	metrics := coordinator.MetricsSnapshot()
	if metrics.SaveAttempts != 2 || metrics.Retries != 1 ||
		metrics.TransientFailures != 1 || metrics.SuccessfulSaves != 1 {
		t.Fatalf("unexpected retry metrics: %+v", metrics)
	}
}

func TestCoordinatorImmediatelyCoalescesMutationDuringOnlineSave(t *testing.T) {
	state := world.NewState()
	store := &controlledSnapshotStore{
		started: make(chan SaveRuntimeSnapshotRequest, 2),
		release: make(chan struct{}, 2),
	}
	config := testCoordinatorConfig()
	config.AutosaveInterval = time.Hour
	coordinator := newTestCoordinator(t, config, store, state, nil)

	player := world.BuildDevPlayer()
	player.PlayerID = "online-coalesce"
	if err := state.InitializePlayerPersistence(player, 0); err != nil {
		t.Fatal(err)
	}
	ticket, err := coordinator.ReserveEntry(player.PlayerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	state.AddOrUpdatePlayer(player)
	state.Lock()
	player.Coins++
	state.AdvancePlayerPersistenceRevisionLocked(player)
	state.Unlock()
	if err := coordinator.ActivateEntry(ticket); err != nil {
		t.Fatal(err)
	}

	coordinator.mu.Lock()
	record := coordinator.records[player.PlayerID]
	coordinator.enqueueLocked(record, time.Now())
	coordinator.mu.Unlock()
	first := <-store.started
	if first.Snapshot.Revision != 1 {
		t.Fatalf("first revision = %d, want 1", first.Snapshot.Revision)
	}

	state.Lock()
	player.Coins++
	state.AdvancePlayerPersistenceRevisionLocked(player)
	state.Unlock()
	store.release <- struct{}{}

	select {
	case second := <-store.started:
		if second.Snapshot.Revision != 2 {
			t.Fatalf("coalesced revision = %d, want 2", second.Snapshot.Revision)
		}
	case <-time.After(time.Second):
		t.Fatal("newer online revision waited for the next autosave interval")
	}
	store.release <- struct{}{}

	deadline := time.Now().Add(time.Second)
	for {
		status, _ := state.PlayerPersistenceStatus(player.PlayerID)
		if status.PersistedRevision == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("online persistence watermark = %+v", status)
		}
		time.Sleep(time.Millisecond)
	}
	snapshot, _ := state.RemovePlayerForPersistence(player.PlayerID)
	if err := coordinator.TransferToShutdown(ticket, snapshot); err != nil {
		t.Fatal(err)
	}
	drainContext, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("drain = (%d, %v)", remaining, err)
	}
	if metrics := coordinator.MetricsSnapshot(); metrics.CoalescedSnapshots == 0 {
		t.Fatalf("coalescing metric was not incremented: %+v", metrics)
	}
}

func TestCoordinatorLeaveUsesTypedCompletionAndRestoreResults(t *testing.T) {
	t.Run("clean completion", func(t *testing.T) {
		state := world.NewState()
		store := &controlledSnapshotStore{}
		coordinator := newTestCoordinator(t, testCoordinatorConfig(), store, state, nil)
		player := world.BuildDevPlayer()
		player.PlayerID = "clean"
		if err := state.InitializePlayerPersistence(player, 4); err != nil {
			t.Fatal(err)
		}
		ticket, err := coordinator.ReserveEntry(player.PlayerID, 4)
		if err != nil {
			t.Fatal(err)
		}
		state.AddOrUpdatePlayer(player)
		if err := coordinator.ActivateEntry(ticket); err != nil {
			t.Fatal(err)
		}
		snapshot, _ := state.RemovePlayerForPersistence(player.PlayerID)
		leaveTicket, err := coordinator.BeginLeave(ticket, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		result := coordinator.WaitLeave(context.Background(), leaveTicket)
		if result.Outcome != LeaveWaitPersisted {
			t.Fatalf("wait outcome = %+v", result)
		}
		resolution := coordinator.ResolveLeave(leaveTicket, LeaveFallbackDetach)
		if resolution.Outcome != LeaveAlreadyCompleted {
			t.Fatalf("resolution = %+v", resolution)
		}
		store.mu.Lock()
		defer store.mu.Unlock()
		if store.attempts != 0 {
			t.Fatalf("clean leave made %d store calls", store.attempts)
		}
	})

	t.Run("transient exhaustion restores", func(t *testing.T) {
		state := world.NewState()
		store := &controlledSnapshotStore{errors: []error{context.DeadlineExceeded}}
		config := testCoordinatorConfig()
		config.MaxAttempts = 1
		coordinator := newTestCoordinator(t, config, store, state, nil)
		ticket, snapshot := dirtyDetachedPlayer(t, state, coordinator, "restore")
		if _, err := state.RestorePlayerFromPersistence(snapshot); err != nil {
			t.Fatal(err)
		}
		snapshot, _ = state.RemovePlayerForPersistence("restore")
		leaveTicket, err := coordinator.BeginLeave(ticket, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		waitContext, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		result := coordinator.WaitLeave(waitContext, leaveTicket)
		if result.Outcome != LeaveWaitTerminalFailure {
			t.Fatalf("wait outcome = %+v", result)
		}
		resolution := coordinator.ResolveLeave(leaveTicket, LeaveFallbackRestore)
		if resolution.Outcome != LeaveRestored {
			t.Fatalf("resolution = %+v", resolution)
		}
		if !resolution.HasRestoredPlayer ||
			resolution.RestoredPlayer.PlayerID != "restore" {
			t.Fatalf("restore did not return detached lifecycle player: %+v", resolution)
		}
		resolution.RestoredPlayer.Name = "mutated result"
		live, _ := state.PlayerCopy("restore")
		if live.Name == "mutated result" {
			t.Fatal("leave resolution aliases restored resident player")
		}
	})

	t.Run("completion after waiter cancellation retains tombstone", func(t *testing.T) {
		state := world.NewState()
		store := &controlledSnapshotStore{
			started: make(chan SaveRuntimeSnapshotRequest, 1),
			release: make(chan struct{}, 1),
		}
		coordinator := newTestCoordinator(t, testCoordinatorConfig(), store, state, nil)
		ticket, snapshot := dirtyDetachedPlayer(t, state, coordinator, "completion-race")
		if _, err := state.RestorePlayerFromPersistence(snapshot); err != nil {
			t.Fatal(err)
		}
		snapshot, _ = state.RemovePlayerForPersistence("completion-race")
		leaveTicket, err := coordinator.BeginLeave(ticket, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-store.started:
		case <-time.After(time.Second):
			t.Fatal("leave save did not start")
		}
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		wait := coordinator.WaitLeave(cancelled, leaveTicket)
		if wait.Outcome != LeaveWaitCancelled {
			t.Fatalf("cancelled wait = %+v", wait)
		}
		store.release <- struct{}{}

		deadline := time.Now().Add(time.Second)
		for {
			coordinator.mu.Lock()
			record := coordinator.records["completion-race"]
			completed := record != nil && record.state == playerPersistenceCompleted
			coordinator.mu.Unlock()
			if completed {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("store completion did not create a leave tombstone")
			}
			time.Sleep(time.Millisecond)
		}
		resolution := coordinator.ResolveLeave(leaveTicket, LeaveFallbackRestore)
		if resolution.Outcome != LeaveAlreadyCompleted {
			t.Fatalf("completion-race resolution = %+v", resolution)
		}
	})
}

func TestCoordinatorGenerationIsNeverReusedAfterReclamation(t *testing.T) {
	state := world.NewState()
	store := &controlledSnapshotStore{}
	coordinator := newTestCoordinator(t, testCoordinatorConfig(), store, state, nil)

	first, err := coordinator.ReserveEntry("generation-player", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := coordinator.AbortEntry(first); err != nil {
		t.Fatal(err)
	}
	second, err := coordinator.ReserveEntry("generation-player", 0)
	if err != nil {
		t.Fatal(err)
	}
	if first.generation == second.generation {
		t.Fatalf("generation was reused: %d", first.generation)
	}
	if err := coordinator.ActivateEntry(first); !errors.Is(err, ErrStalePersistenceTicket) {
		t.Fatalf("stale activation error = %v", err)
	}

	player := world.BuildDevPlayer()
	player.PlayerID = "generation-player"
	if err := state.InitializePlayerPersistence(player, 0); err != nil {
		t.Fatal(err)
	}
	state.AddOrUpdatePlayer(player)
	if err := coordinator.ActivateEntry(second); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := state.RemovePlayerForPersistence(player.PlayerID)
	if err := coordinator.TransferToShutdown(second, snapshot); err != nil {
		t.Fatal(err)
	}
	drainContext, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("drain = (%d, %v)", remaining, err)
	}
}

func TestCoordinatorRestoreSerializesWithAttemptCompletion(t *testing.T) {
	state := world.NewState()
	store := &controlledSnapshotStore{
		started: make(chan SaveRuntimeSnapshotRequest, 1),
		release: make(chan struct{}, 1),
		results: []SaveRuntimePlayerResult{{
			PersistedRevision: 0,
			Covered:           false,
			ConflictReason:    "different_lineage_base_mismatch",
		}},
	}
	sink := &recordingConflictSink{events: make(chan OnlinePersistenceConflictEvent, 1)}
	coordinator := newTestCoordinator(t, testCoordinatorConfig(), store, state, sink)
	ticket, snapshot := dirtyDetachedPlayer(t, state, coordinator, "restore-race")
	leaveTicket, err := coordinator.BeginLeave(ticket, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-store.started:
	case <-time.After(time.Second):
		t.Fatal("leave save did not start")
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if wait := coordinator.WaitLeave(cancelled, leaveTicket); wait.Outcome != LeaveWaitCancelled {
		t.Fatalf("cancelled wait = %+v", wait)
	}
	resolution := coordinator.ResolveLeave(leaveTicket, LeaveFallbackRestore)
	if resolution.Outcome != LeaveRestored {
		t.Fatalf("restore resolution = %+v", resolution)
	}
	if !resolution.HasRestoredPlayer ||
		resolution.RestoredPlayer.PlayerID != "restore-race" {
		t.Fatalf("restore lifecycle player = %+v", resolution)
	}
	if _, found := state.PlayerCopy("restore-race"); !found {
		t.Fatal("restore outcome became visible before the player was reattached")
	}

	store.release <- struct{}{}
	select {
	case event := <-sink.events:
		if event.PlayerID != "restore-race" {
			t.Fatalf("conflict event = %+v", event)
		}
	case <-time.After(time.Second):
		t.Fatal("late persistence conflict did not quarantine restored player")
	}
	if _, found := state.PlayerCopy("restore-race"); found {
		t.Fatal("late conflict left a restored player online")
	}
}

func TestCoordinatorOnlineConflictQuarantinesPlayer(t *testing.T) {
	state := world.NewState()
	store := &controlledSnapshotStore{results: []SaveRuntimePlayerResult{{
		PersistedRevision: 0,
		Covered:           false,
		ConflictReason:    "different_lineage_base_mismatch",
	}}}
	sink := &recordingConflictSink{events: make(chan OnlinePersistenceConflictEvent, 1)}
	config := testCoordinatorConfig()
	config.AutosaveInterval = time.Millisecond
	config.MaxTrackedPlayers = 1
	config.MaxConcurrentSaves = 1
	coordinator := newTestCoordinator(t, config, store, state, sink)

	player := world.BuildDevPlayer()
	player.PlayerID = "conflict"
	if err := state.InitializePlayerPersistence(player, 0); err != nil {
		t.Fatal(err)
	}
	ticket, err := coordinator.ReserveEntry(player.PlayerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	state.AddOrUpdatePlayer(player)
	state.Lock()
	player.Coins++
	state.AdvancePlayerPersistenceRevisionLocked(player)
	state.Unlock()
	if err := coordinator.ActivateEntry(ticket); err != nil {
		t.Fatal(err)
	}

	select {
	case event := <-sink.events:
		if event.PlayerID != player.PlayerID ||
			event.ConflictReason != "different_lineage_base_mismatch" {
			t.Fatalf("unexpected conflict event: %+v", event)
		}
	case <-time.After(time.Second):
		t.Fatal("online conflict was not quarantined")
	}
	if _, found := state.PlayerCopy(player.PlayerID); found {
		t.Fatal("conflicted player remained world-visible")
	}
	if err := coordinator.ResolveBeforeEntry(player.PlayerID); !errors.Is(err, ErrPersistencePending) {
		t.Fatalf("terminal reservation did not block entry: %v", err)
	}
	metrics := coordinator.MetricsSnapshot()
	if metrics.SnapshotConflicts != 1 || metrics.OnlineConflictDisconnects != 1 ||
		metrics.TerminalReservations != 1 {
		t.Fatalf("unexpected conflict metrics: %+v", metrics)
	}
}

func testCoordinatorConfig() RuntimePersistenceConfig {
	config := DefaultRuntimePersistenceConfig()
	config.AutosaveInterval = time.Hour
	config.SaveTimeout = time.Second
	config.SaveAndLeaveTimeout = time.Second
	config.InitialBackoff = time.Millisecond
	config.MaxBackoff = time.Millisecond
	config.RecoveryCooldown = time.Millisecond
	config.MaxAttempts = 2
	config.MaxTrackedPlayers = 16
	return config
}

func newTestCoordinator(
	t *testing.T,
	config RuntimePersistenceConfig,
	store RuntimeSnapshotStore,
	state *world.State,
	sink RuntimePersistenceLifecycleSink,
) *Coordinator {
	t.Helper()
	coordinator, err := NewRuntimePersistenceCoordinator(config, store, state, sink)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		coordinator.stopScheduler()
		select {
		case <-coordinator.done:
		case <-time.After(time.Second):
			t.Error("persistence scheduler did not stop")
		}
	})
	return coordinator
}

func dirtyDetachedPlayer(
	t *testing.T,
	state *world.State,
	coordinator *Coordinator,
	playerID string,
) (PersistenceTicket, world.PlayerPersistenceSnapshot) {
	t.Helper()
	player := world.BuildDevPlayer()
	player.PlayerID = playerID
	if err := state.InitializePlayerPersistence(player, 0); err != nil {
		t.Fatal(err)
	}
	ticket, err := coordinator.ReserveEntry(playerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	state.AddOrUpdatePlayer(player)
	state.Lock()
	player.Coins++
	state.AdvancePlayerPersistenceRevisionLocked(player)
	state.Unlock()
	if err := coordinator.ActivateEntry(ticket); err != nil {
		t.Fatal(err)
	}
	snapshot, ok := state.RemovePlayerForPersistence(playerID)
	if !ok {
		t.Fatal("player was not removed")
	}
	return ticket, snapshot
}
