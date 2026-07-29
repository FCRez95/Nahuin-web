package transport

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"nahuin/server/internal/world"
)

func TestSemanticOutboxReplacesLatestStateAndRetainsReservationThroughSelection(
	t *testing.T,
) {
	t.Parallel()

	outbox, client := newSemanticTestOutbox(t)
	firstPending := time.Date(2026, 7, 29, 15, 0, 0, 0, time.UTC)
	now := firstPending
	outbox.now = func() time.Time { return now }
	key := testDeliveryKey("monster-a")

	first := testLatestCandidate(key, 1, []byte(`{"revision":1}`))
	first.FirstPendingAt = firstPending
	if result, err := outbox.TryAdmit(first); err != nil ||
		result.Disposition != admissionInserted {
		t.Fatalf("first admission = (%+v, %v)", result, err)
	}
	now = now.Add(250 * time.Millisecond)
	second := testLatestCandidate(key, 2, []byte(`{"revision":2}`))
	if result, err := outbox.TryAdmit(second); err != nil ||
		result.Disposition != admissionReplaced {
		t.Fatalf("replacement = (%+v, %v)", result, err)
	}

	if stats := outbox.Stats(); stats.entries != 1 ||
		stats.oldestAge != 250*time.Millisecond {
		t.Fatalf("replacement stats = %+v", stats)
	}
	if entries, _ := client.pendingBudgetSnapshot(); entries != 1 {
		t.Fatalf("pending entries after replacement = %d, want 1", entries)
	}

	selection, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(selection.payload) != `{"revision":2}` {
		t.Fatalf("selected payload = %s", selection.payload)
	}
	if entries, _ := client.pendingBudgetSnapshot(); entries != 1 {
		t.Fatalf("selected reservation entries = %d, want 1", entries)
	}
	selection.complete()
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 || bytes != 0 {
		t.Fatalf("completed reservation = (%d,%d), want zero", entries, bytes)
	}
}

func TestSemanticOutboxEqualRevisionRules(t *testing.T) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	key := testDeliveryKey("monster-a")
	payload := []byte(`{"revision":7}`)
	if _, err := outbox.TryAdmit(testLatestCandidate(key, 7, payload)); err != nil {
		t.Fatal(err)
	}
	result, err := outbox.TryAdmit(testLatestCandidate(key, 7, payload))
	if err != nil || result.Disposition != admissionCovered {
		t.Fatalf("identical equal revision = (%+v, %v)", result, err)
	}
	_, err = outbox.TryAdmit(
		testLatestCandidate(key, 7, []byte(`{"revision":7,"changed":true}`)),
	)
	if !errors.Is(err, ErrConflictingEntityRevision) ||
		!errors.Is(err, ErrOutboxAborted) {
		t.Fatalf("conflicting equal revision error = %v", err)
	}
	if stats := outbox.Stats(); stats.state != outboxAborted ||
		stats.entries != 0 {
		t.Fatalf("outbox after revision conflict = %+v", stats)
	}
}

func TestSemanticOutboxBindsLifecycleBarrierInReverseAdmissionOrder(
	t *testing.T,
) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	a := testDeliveryKey("monster-a")
	b := testDeliveryKey("monster-b")
	outbox.schedulerCursor = 1 // latest-state slot

	if _, err := outbox.TryAdmit(
		testMonsterFragmentCandidate(a, 302),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := outbox.TryAdmit(
		testLifecycleCandidate(a, 301),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := outbox.TryAdmit(
		testMonsterFragmentCandidate(b, 401),
	); err != nil {
		t.Fatal(err)
	}

	first, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(first.fragments) != 1 ||
		string(first.fragments[0]) != `{"revision":401}` {
		t.Fatalf("first selection crossed barrier or omitted B: %+v", first)
	}
	first.complete()

	second, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(second.payload) != `{"type":"monster_state","lifecycle":301}` {
		t.Fatalf("second selection = %s, want A301 lifecycle", second.payload)
	}
	second.complete()

	third, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(third.fragments) != 1 ||
		string(third.fragments[0]) != `{"revision":302}` {
		t.Fatalf("third selection = %+v, want A302", third)
	}
	third.complete()
}

func TestSemanticOutboxLifecycleCoversOlderPendingState(t *testing.T) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	key := testDeliveryKey("monster-a")
	if _, err := outbox.TryAdmit(
		testLatestCandidate(key, 10, []byte(`{"revision":10}`)),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := outbox.TryAdmit(testLifecycleCandidate(key, 11)); err != nil {
		t.Fatal(err)
	}
	if stats := outbox.Stats(); stats.entries != 1 {
		t.Fatalf("lifecycle should purge covered state, stats = %+v", stats)
	}
	result, err := outbox.TryAdmit(
		testLatestCandidate(key, 11, []byte(`{"revision":11}`)),
	)
	if err != nil || result.Disposition != admissionCovered {
		t.Fatalf("state covered by pending lifecycle = (%+v, %v)", result, err)
	}
}

func TestSemanticOutboxExpiresEphemeralWithoutAborting(t *testing.T) {
	t.Parallel()

	outbox, client := newSemanticTestOutbox(t)
	now := time.Date(2026, 7, 29, 15, 0, 0, 0, time.UTC)
	outbox.now = func() time.Time { return now }
	candidate := testFullCandidate(deliveryEphemeral, []byte(`{"type":"attack_result"}`))
	candidate.FirstPendingAt = now
	candidate.ExpiresAt = now.Add(750 * time.Millisecond)
	if _, err := outbox.TryAdmit(candidate); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	outbox.mu.Lock()
	expired := outbox.expireEphemeralLocked(now)
	outbox.mu.Unlock()
	if expired != 1 {
		t.Fatalf("expired entries = %d, want 1", expired)
	}
	if stats := outbox.Stats(); stats.state != outboxOpen ||
		stats.entries != 0 {
		t.Fatalf("outbox after expiry = %+v", stats)
	}
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 || bytes != 0 {
		t.Fatalf("budget after expiry = (%d,%d)", entries, bytes)
	}
}

func TestSemanticOutboxMonsterSelectionLeavesCandidateSixtyFivePending(
	t *testing.T,
) {
	t.Parallel()

	config := DefaultDeliveryConfig()
	config.Outbox.MaxEntries = 128
	config.Semantic.OrderedReserveEntries = 16
	config.Semantic.StateBatchMaxEntries = 64
	outbox, _ := newSemanticTestOutboxWithConfig(t, config)
	for index := 0; index < 65; index++ {
		key := testDeliveryKey(fmt.Sprintf("monster-%02d", index))
		if _, err := outbox.TryAdmit(
			testMonsterFragmentCandidate(key, world.EntityRevision(index+1)),
		); err != nil {
			t.Fatalf("admit %d: %v", index, err)
		}
	}
	outbox.schedulerCursor = 1
	selection, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(selection.fragments) != 64 {
		t.Fatalf("selected fragments = %d, want 64", len(selection.fragments))
	}
	if stats := outbox.Stats(); stats.entries != 1 {
		t.Fatalf("pending after bounded selection = %+v, want one entry", stats)
	}
	selection.complete()
}

func TestDeliverySchedulerUsesConfiguredCycleAndSkipsEmptyLanes(t *testing.T) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	key := testDeliveryKey("monster-a")
	if _, err := outbox.TryAdmit(
		testFullCandidate(deliveryOrdered, []byte(`{"type":"ordered"}`)),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := outbox.TryAdmit(
		testLatestCandidate(key, 1, []byte(`{"type":"state"}`)),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := outbox.TryAdmit(
		testFullCandidate(deliveryEphemeral, []byte(`{"type":"ephemeral"}`)),
	); err != nil {
		t.Fatal(err)
	}

	classes := make([]deliveryClass, 0, 3)
	for range 3 {
		selection, err := outbox.DequeueSelection(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		classes = append(classes, selection.class)
		selection.complete()
	}
	want := []deliveryClass{
		deliveryOrdered,
		deliveryLatestState,
		deliveryEphemeral,
	}
	for index := range want {
		if classes[index] != want[index] {
			t.Fatalf("selected classes = %v, want %v", classes, want)
		}
	}
}

func TestSemanticOutboxSnapshotBarrierBlocksPostCutState(t *testing.T) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	const generation = 7
	snapshot := testFullCandidate(
		deliveryOrdered,
		[]byte(`{"type":"world_snapshot"}`),
	)
	snapshot.Snapshot = true
	snapshot.RouteBarrier = generation
	if _, err := outbox.TryAdmit(snapshot); err != nil {
		t.Fatal(err)
	}

	state := testLatestCandidate(
		testDeliveryKey("monster-a"),
		2,
		[]byte(`{"revision":2}`),
	)
	state.RouteBarrier = generation
	if _, err := outbox.TryAdmit(state); err != nil {
		t.Fatal(err)
	}
	outbox.schedulerCursor = 1 // latest-state slot

	first, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(first.payload) != `{"type":"world_snapshot"}` {
		t.Fatalf("first selection = %s, want snapshot", first.payload)
	}
	first.complete()

	second, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(second.payload) != `{"revision":2}` {
		t.Fatalf("second selection = %s, want post-cut state", second.payload)
	}
	second.complete()
}

func TestSemanticOutboxWaitsForEveryLifecyclePredecessor(t *testing.T) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	key := testDeliveryKey("monster-a")
	if _, err := outbox.TryAdmit(
		testMonsterFragmentCandidate(key, 304),
	); err != nil {
		t.Fatal(err)
	}
	for _, revision := range []world.EntityRevision{301, 303} {
		if _, err := outbox.TryAdmit(
			testLifecycleCandidate(key, revision),
		); err != nil {
			t.Fatal(err)
		}
	}
	outbox.schedulerCursor = 1 // latest-state slot

	for _, revision := range []world.EntityRevision{301, 303} {
		selection, err := outbox.DequeueSelection(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf(
			`{"type":"monster_state","lifecycle":%d}`,
			revision,
		)
		if string(selection.payload) != want {
			t.Fatalf(
				"lifecycle selection = %s, want %s",
				selection.payload,
				want,
			)
		}
		selection.complete()
	}

	selection, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(selection.fragments) != 1 ||
		string(selection.fragments[0]) != `{"revision":304}` {
		t.Fatalf("state selection = %+v, want revision 304", selection)
	}
	selection.complete()
}

func TestSemanticOutboxMonsterSelectionLeavesByteOverflowPending(
	t *testing.T,
) {
	t.Parallel()

	firstPayload := []byte(`{"revision":1,"padding":"aaaaaaaa"}`)
	maxFrameBytes := len(monsterStatePrefix) +
		len(firstPayload) +
		len(monsterStateSuffix)
	config := DefaultDeliveryConfig()
	config.Outbox.MaxFrameBytes = maxFrameBytes
	config.Semantic.OrderedReserveBytes = maxFrameBytes
	outbox, _ := newSemanticTestOutboxWithConfig(t, config)

	first := testLatestCandidate(
		testDeliveryKey("monster-a"),
		1,
		firstPayload,
	)
	first.Projection.Kind = projectionMonsterFragment
	first.Projection.WireType = "monster_state"
	first.Projection.LogicalBytes = maxFrameBytes
	second := testLatestCandidate(
		testDeliveryKey("monster-b"),
		2,
		[]byte(`{"revision":2,"padding":"bbbbbbbb"}`),
	)
	second.Projection.Kind = projectionMonsterFragment
	second.Projection.WireType = "monster_state"
	second.Projection.LogicalBytes = maxFrameBytes
	for _, candidate := range []deliveryCandidate{first, second} {
		if _, err := outbox.TryAdmit(candidate); err != nil {
			t.Fatal(err)
		}
	}
	outbox.schedulerCursor = 1

	selection, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(selection.fragments) != 1 {
		t.Fatalf("selected fragments = %d, want 1", len(selection.fragments))
	}
	if stats := outbox.Stats(); stats.entries != 1 {
		t.Fatalf("pending after byte-bounded selection = %+v", stats)
	}
	selection.complete()
}

func TestDeliverySchedulerSustainsConfiguredCycle(t *testing.T) {
	t.Parallel()

	outbox, _ := newSemanticTestOutbox(t)
	key := testDeliveryKey("monster-a")
	revision := world.EntityRevision(1)
	admitClass := func(class deliveryClass) {
		t.Helper()
		var candidate deliveryCandidate
		switch class {
		case deliveryOrdered:
			candidate = testFullCandidate(
				class,
				[]byte(`{"type":"ordered"}`),
			)
		case deliveryLatestState:
			candidate = testLatestCandidate(
				key,
				revision,
				[]byte(fmt.Sprintf(`{"revision":%d}`, revision)),
			)
			revision++
		case deliveryEphemeral:
			candidate = testFullCandidate(
				class,
				[]byte(`{"type":"ephemeral"}`),
			)
		}
		if _, err := outbox.TryAdmit(candidate); err != nil {
			t.Fatalf("admit %v: %v", class, err)
		}
	}
	for _, class := range []deliveryClass{
		deliveryOrdered,
		deliveryLatestState,
		deliveryEphemeral,
	} {
		admitClass(class)
	}

	want := []deliveryClass{
		deliveryOrdered,
		deliveryLatestState,
		deliveryOrdered,
		deliveryLatestState,
		deliveryEphemeral,
		deliveryOrdered,
		deliveryLatestState,
		deliveryOrdered,
		deliveryLatestState,
		deliveryEphemeral,
	}
	for index, expected := range want {
		selection, err := outbox.DequeueSelection(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if selection.class != expected {
			t.Fatalf(
				"selection %d class = %v, want %v",
				index,
				selection.class,
				expected,
			)
		}
		selection.complete()
		admitClass(expected)
	}
}

func TestSemanticOutboxReclaimsOldestEphemeralForProtectedAdmission(
	t *testing.T,
) {
	t.Parallel()

	config := DefaultDeliveryConfig()
	config.Outbox.MaxEntries = 4
	config.Semantic.OrderedReserveEntries = 1
	config.Semantic.EphemeralMaxEntries = 3
	outbox, _ := newSemanticTestOutboxWithConfig(t, config)
	for index := range 3 {
		candidate := testFullCandidate(
			deliveryEphemeral,
			[]byte(fmt.Sprintf(`{"cue":%d}`, index)),
		)
		if _, err := outbox.TryAdmit(candidate); err != nil {
			t.Fatal(err)
		}
	}

	state := testLatestCandidate(
		testDeliveryKey("monster-a"),
		1,
		[]byte(`{"revision":1}`),
	)
	if _, err := outbox.TryAdmit(state); err != nil {
		t.Fatalf("protected admission after reclaim: %v", err)
	}
	if stats := outbox.Stats(); stats.entries != 3 {
		t.Fatalf("entries after local reclaim = %d, want 3", stats.entries)
	}

	outbox.schedulerCursor = 1
	selection, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if selection.class != deliveryLatestState {
		t.Fatalf("selected class = %v, want latest state", selection.class)
	}
	selection.complete()

	outbox.schedulerCursor = 4
	selection, err = outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(selection.payload) != `{"cue":1}` {
		t.Fatalf(
			"oldest retained cue = %s, want cue 1 after cue 0 reclaim",
			selection.payload,
		)
	}
	selection.complete()
}

func TestDeliveryReservationAbortReleasesInFlightSelectionImmediately(
	t *testing.T,
) {
	t.Parallel()

	outbox, client := newSemanticTestOutbox(t)
	if _, err := outbox.TryAdmit(
		testLatestCandidate(
			testDeliveryKey("monster-a"),
			1,
			[]byte(`{"revision":1}`),
		),
	); err != nil {
		t.Fatal(err)
	}
	selection, err := outbox.DequeueSelection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !client.claimWriterSelection(selection) {
		t.Fatal("client rejected in-flight selection")
	}
	writeCanceled := false
	if !client.setActiveWriteStop(
		selection,
		func() { writeCanceled = true },
	) {
		t.Fatal("client rejected active write cancellation")
	}
	if entries, _ := client.pendingBudgetSnapshot(); entries != 1 {
		t.Fatalf("in-flight entries = %d, want 1", entries)
	}

	client.AbortDelivery(
		errors.New("test abort"),
		0,
		"test abort",
	)

	if !writeCanceled {
		t.Fatal("AbortDelivery() did not cancel active write")
	}
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 ||
		bytes != 0 {
		t.Fatalf(
			"budget after in-flight abort = (%d,%d), want zero",
			entries,
			bytes,
		)
	}
	selection.complete()
	if entries, bytes := client.pendingBudgetSnapshot(); entries != 0 ||
		bytes != 0 {
		t.Fatalf(
			"budget after writer cleanup = (%d,%d), want zero",
			entries,
			bytes,
		)
	}
}

func newSemanticTestOutbox(t *testing.T) (*outbox, *Client) {
	t.Helper()
	return newSemanticTestOutboxWithConfig(t, DefaultDeliveryConfig())
}

func newSemanticTestOutboxWithConfig(
	t *testing.T,
	config DeliveryConfig,
) (*outbox, *Client) {
	t.Helper()
	config = normalizeDeliveryConfig(config)
	outbox, err := newSemanticOutbox(config.Outbox, config.Semantic)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{
		outbox: outbox,
		pendingBudget: clientPendingBudget{
			limits:   config.Outbox,
			semantic: config.Semantic,
		},
	}
	outbox.owner = client
	return outbox, client
}

func testDeliveryKey(id string) deliveryKey {
	return deliveryKey{
		Scope: deliveryScope{
			RouteGeneration: 1,
			ZoneID:          "zone-1",
		},
		Kind: deliveryMonster,
		ID:   id,
	}
}

func testFullCandidate(
	class deliveryClass,
	payload []byte,
) deliveryCandidate {
	return deliveryCandidate{
		Class: class,
		Projection: preparedProjection{
			Kind:         projectionFullFrame,
			Payload:      payload,
			LogicalBytes: len(payload),
		},
	}
}

func testLatestCandidate(
	key deliveryKey,
	revision world.EntityRevision,
	payload []byte,
) deliveryCandidate {
	candidate := testFullCandidate(deliveryLatestState, payload)
	candidate.Key = &key
	candidate.Revision = revision
	candidate.Projection.Revision = revision
	candidate.Projection.EntityKind = key.Kind
	candidate.Projection.EntityID = key.ID
	candidate.Projection.ZoneID = key.Scope.ZoneID
	return candidate
}

func testMonsterFragmentCandidate(
	key deliveryKey,
	revision world.EntityRevision,
) deliveryCandidate {
	payload := []byte(fmt.Sprintf(`{"revision":%d}`, revision))
	candidate := testLatestCandidate(key, revision, payload)
	candidate.Projection.Kind = projectionMonsterFragment
	candidate.Projection.WireType = "monster_state"
	candidate.Projection.LogicalBytes = len(monsterStatePrefix) +
		len(payload) + len(monsterStateSuffix)
	return candidate
}

func testLifecycleCandidate(
	key deliveryKey,
	revision world.EntityRevision,
) deliveryCandidate {
	payload := []byte(fmt.Sprintf(
		`{"type":"monster_state","lifecycle":%d}`,
		revision,
	))
	candidate := testFullCandidate(deliveryOrdered, payload)
	candidate.Key = &key
	candidate.Revision = revision
	candidate.Lifecycle = true
	return candidate
}
