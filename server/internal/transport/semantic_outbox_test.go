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
