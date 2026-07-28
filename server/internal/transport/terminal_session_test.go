package transport

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type controlledReentryStore struct {
	mu                sync.Mutex
	player            world.RuntimePlayer
	persistedRevision int64
	loadCalls         int
	saveCalls         int
	started           chan persistence.SaveRuntimeSnapshotRequest
	release           chan struct{}
}

func (store *controlledReentryStore) LoadRuntimePlayer(
	ctx context.Context,
	characterID string,
	accessToken string,
) (*world.RuntimePlayer, error) {
	loaded, err := store.LoadRuntimePlayerWithRevision(
		ctx,
		characterID,
		accessToken,
	)
	return loaded.Player, err
}

func (store *controlledReentryStore) LoadRuntimePlayerWithRevision(
	_ context.Context,
	characterID string,
	accessToken string,
) (persistence.LoadedRuntimePlayer, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if characterID != store.player.PlayerID || accessToken == "" {
		return persistence.LoadedRuntimePlayer{}, context.Canceled
	}
	store.loadCalls++
	player := copyTransportTestPlayer(&store.player)
	return persistence.LoadedRuntimePlayer{
		Player:              &player,
		PersistenceRevision: store.persistedRevision,
	}, nil
}

func (*controlledReentryStore) ValidateRuntimeSnapshot(
	world.PlayerPersistenceSnapshot,
) error {
	return nil
}

func (store *controlledReentryStore) SaveRuntimeSnapshot(
	ctx context.Context,
	request persistence.SaveRuntimeSnapshotRequest,
) (persistence.SaveRuntimePlayerResult, error) {
	store.mu.Lock()
	store.saveCalls++
	store.mu.Unlock()
	select {
	case store.started <- request:
	case <-ctx.Done():
		return persistence.SaveRuntimePlayerResult{}, ctx.Err()
	}
	select {
	case <-store.release:
	case <-ctx.Done():
		return persistence.SaveRuntimePlayerResult{}, ctx.Err()
	}
	store.mu.Lock()
	store.player = copyTransportTestPlayer(&request.Snapshot.Player)
	store.persistedRevision = request.Snapshot.Revision
	store.mu.Unlock()
	return persistence.SaveRuntimePlayerResult{
		PersistedRevision: request.Snapshot.Revision,
		Applied:           true,
		Covered:           true,
	}, nil
}

type capturedSessionIdentity struct {
	client          *Client
	outbox          *outbox
	writerDone      chan struct{}
	ticket          persistence.PersistenceTicket
	routeGeneration uint64
}

func TestPersistencePendingReentryUsesFreshDisposableSessions(t *testing.T) {
	server := newTestServer(t)
	server.ValidatePlayerMovementSpeed = false
	player := validTransportPlayer(
		"reentry-player",
		world.ZoneRookGuard2,
		world.RookGuardStageTwoStartPosition,
	)
	store := &controlledReentryStore{
		player:  copyTransportTestPlayer(player),
		started: make(chan persistence.SaveRuntimeSnapshotRequest, 2),
		release: make(chan struct{}),
	}
	server.CharacterLoader = store
	coordinator := configureTestPersistence(t, server, store)
	loot := world.NewLootContainer(
		"reentry-loot",
		world.ZoneRookGuard2,
		"reentry-monster",
		world.Position{X: 2, Y: 2},
		[]world.LootRollResult{{ItemID: "cloth_boots", Quantity: 1}},
		server.Content.Items(),
	)
	if loot == nil {
		t.Fatal("failed to construct re-entry loot")
	}
	server.State.AddLootContainer(loot)

	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	connectionA := dialAndEnter(t, httpServer.URL, player.PlayerID)
	identityA := capturePlayerSessionIdentity(t, server, player.PlayerID)
	mutatedPosition := world.Position{X: 9, Y: 5}
	if err := wsjson.Write(context.Background(), connectionA, protocol.Message{
		Type: "player_position",
		Payload: mustRaw(t, protocol.PlayerPositionPayload{
			X: mutatedPosition.X,
			Y: mutatedPosition.Y,
		}),
	}); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(
		context.Background(),
		connectionA,
		protocol.Message{Type: "ping"},
	); err != nil {
		t.Fatal(err)
	}
	var pong protocol.Message
	readJSON(t, connectionA, &pong)
	if pong.Type != "pong" {
		t.Fatalf("mutation fence response = %q, want pong", pong.Type)
	}
	connectionA.CloseNow()

	var finalRequest persistence.SaveRuntimeSnapshotRequest
	select {
	case finalRequest = <-store.started:
	case <-time.After(time.Second):
		t.Fatal("connection A did not transfer its final snapshot")
	}
	if finalRequest.Snapshot.Player.Position != mutatedPosition {
		t.Fatalf(
			"final position = %+v, want %+v",
			finalRequest.Snapshot.Player.Position,
			mutatedPosition,
		)
	}
	waitForClientUnregistered(t, server, identityA.client)
	waitForWriterCompletion(t, identityA.writerDone)
	server.clientsMu.RLock()
	routeA := identityA.client.routeState
	server.clientsMu.RUnlock()
	if routeA != clientRouteInactive {
		t.Fatalf("connection A route = %v, want inactive", routeA)
	}
	if _, found := server.State.PlayerCopy(player.PlayerID); found {
		t.Fatal("connection A left its player in the world")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	connectionB, _, err := websocket.Dial(
		ctx,
		"ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer connectionB.CloseNow()
	var welcome protocol.Message
	if err := wsjson.Read(ctx, connectionB, &welcome); err != nil {
		t.Fatal(err)
	}
	identityB := captureOnlyRegisteredSessionIdentity(t, server)
	if err := wsjson.Write(ctx, connectionB, protocol.Message{
		Type: "enter_world",
		Payload: mustRaw(t, protocol.EnterWorldPayload{
			CharacterID: player.PlayerID,
			AccessToken: "token",
		}),
	}); err != nil {
		t.Fatal(err)
	}
	var pending protocol.EnterWorldFailedMessage
	if err := wsjson.Read(ctx, connectionB, &pending); err != nil {
		t.Fatal(err)
	}
	if pending.Type != "enter_world_failed" ||
		pending.Payload.Code != protocol.EnterWorldFailurePersistencePending {
		t.Fatalf("connection B entry result = %+v", pending)
	}
	err = wsjson.Read(ctx, connectionB, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusTryAgainLater {
		t.Fatalf("connection B close status = %v (error %v)", status, err)
	}
	waitForClientUnregistered(t, server, identityB.client)
	waitForWriterCompletion(t, identityB.writerDone)
	if _, found := server.State.PlayerCopy(player.PlayerID); found {
		t.Fatal("connection B added a world player")
	}
	server.clientsMu.RLock()
	temporaryBinding := server.playerClients[player.PlayerID]
	server.clientsMu.RUnlock()
	if temporaryBinding != nil {
		t.Fatal("connection B retained its temporary character binding")
	}
	store.mu.Lock()
	saveCallsAfterB := store.saveCalls
	loadCallsAfterB := store.loadCalls
	store.mu.Unlock()
	if saveCallsAfterB != 1 || loadCallsAfterB != 1 {
		t.Fatalf(
			"connection B persistence calls = saves:%d loads:%d, want 1 and 1",
			saveCallsAfterB,
			loadCallsAfterB,
		)
	}

	close(store.release)
	waitForEntryBarrier(t, coordinator, player.PlayerID)
	connectionC, snapshotC := dialAuthenticatedAndReadSnapshot(
		t,
		httpServer.URL,
		player.PlayerID,
	)
	identityC := capturePlayerSessionIdentity(t, server, player.PlayerID)
	defer connectionC.CloseNow()
	if identityA.client == identityB.client ||
		identityA.client == identityC.client ||
		identityB.client == identityC.client ||
		identityA.outbox == identityB.outbox ||
		identityA.outbox == identityC.outbox ||
		identityB.outbox == identityC.outbox ||
		identityA.writerDone == identityB.writerDone ||
		identityA.writerDone == identityC.writerDone ||
		identityB.writerDone == identityC.writerDone {
		t.Fatal("manual re-entry reused server session ownership")
	}
	if identityA.ticket == (persistence.PersistenceTicket{}) ||
		identityC.ticket == (persistence.PersistenceTicket{}) ||
		identityA.ticket == identityC.ticket {
		t.Fatal("manual re-entry reused or omitted a persistence ticket")
	}
	if identityA.routeGeneration != identityC.routeGeneration {
		t.Fatalf(
			"fresh clients unexpectedly needed different first generations: A=%d C=%d",
			identityA.routeGeneration,
			identityC.routeGeneration,
		)
	}
	if snapshotC.Payload.Player == nil ||
		snapshotC.Payload.Player.Position != mutatedPosition ||
		len(snapshotC.Payload.LootContainers) != 1 ||
		snapshotC.Payload.LootContainers[0].ContainerID != loot.ContainerID {
		t.Fatalf("connection C snapshot was incomplete: %+v", snapshotC.Payload)
	}
	reloaded, found := server.State.PlayerCopy(player.PlayerID)
	if !found || reloaded.Position != mutatedPosition {
		t.Fatalf("connection C reloaded %+v found=%t", reloaded.Position, found)
	}
	if finalRequest.Snapshot.Player.Position != mutatedPosition {
		t.Fatal("the final immutable snapshot changed after re-entry")
	}
	store.mu.Lock()
	loadCallsAfterC := store.loadCalls
	store.mu.Unlock()
	if loadCallsAfterC != 2 {
		t.Fatalf("connection C total load calls = %d, want 2", loadCallsAfterC)
	}

	server.HandleOnlinePersistenceConflict(
		persistence.OnlinePersistenceConflictEvent{
			Ticket:   identityA.ticket,
			PlayerID: player.PlayerID,
			ZoneID:   world.ZoneRookGuard2,
		},
	)
	server.clientsMu.RLock()
	activeClient := server.playerClients[player.PlayerID]
	routeC := identityC.client.routeState
	server.clientsMu.RUnlock()
	if activeClient != identityC.client || routeC != clientRouteActive {
		t.Fatal("stale connection A callback affected connection C")
	}

	connectionC.CloseNow()
	waitForClientUnregistered(t, server, identityC.client)
	drainContext, cancelDrain := context.WithTimeout(context.Background(), time.Second)
	defer cancelDrain()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("re-entry coordinator drain = (%d, %v)", remaining, err)
	}
}

func TestRepeatedEnterWorldDrainsFailureAndStopsPipelinedMutation(t *testing.T) {
	server := newTestServer(t)
	observer := validTransportPlayer(
		"observer",
		world.ZoneRookGuard2,
		world.Position{X: 1, Y: 1},
	)
	subject := validTransportPlayer(
		"subject",
		world.ZoneRookGuard2,
		world.Position{X: 2, Y: 2},
	)
	server.State.AddOrUpdatePlayer(observer)
	server.State.AddOrUpdatePlayer(subject)

	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	observerConn := dialLegacyAndEnter(t, httpServer.URL, observer.PlayerID)
	defer observerConn.CloseNow()
	subjectConn := dialLegacyAndEnter(t, httpServer.URL, subject.PlayerID)
	defer subjectConn.CloseNow()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, subjectConn, protocol.Message{
		Type:    "enter_world",
		Payload: mustRaw(t, subject.PlayerID),
	}); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(ctx, subjectConn, protocol.Message{
		Type: "player_position",
		Payload: mustRaw(t, protocol.PlayerPositionPayload{
			X: 99,
			Y: 99,
		}),
	}); err != nil {
		t.Fatalf("pipelined mutation was not written before terminal close: %v", err)
	}

	var failed protocol.EnterWorldFailedMessage
	if err := wsjson.Read(ctx, subjectConn, &failed); err != nil {
		t.Fatal(err)
	}
	if failed.Type != "enter_world_failed" || failed.Payload.Code != "" {
		t.Fatalf("repeated entry failure = %+v", failed)
	}
	err := wsjson.Read(ctx, subjectConn, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusPolicyViolation {
		t.Fatalf("repeated entry close status = %v (error %v), want StatusPolicyViolation", status, err)
	}

	var left protocol.PlayerLeftMessage
	if err := wsjson.Read(ctx, observerConn, &left); err != nil {
		t.Fatal(err)
	}
	if left.Type != "player_left" || left.Payload.PlayerID != subject.PlayerID {
		t.Fatalf("observer received %+v, want subject player_left", left)
	}
	if _, found := server.State.PlayerCopy(subject.PlayerID); found {
		t.Fatal("terminal entry session left the subject mutable in the world")
	}
}

func TestTerminalEntryFailureAfterAuthoritativeAddStopsPipelinedMutation(
	t *testing.T,
) {
	server := newTestServer(t)
	observer := validTransportPlayer(
		"observer",
		world.ZoneRookGuard2,
		world.Position{X: 1, Y: 1},
	)
	subject := validTransportPlayer(
		"subject",
		world.ZoneRookGuard2,
		world.Position{X: 2, Y: 2},
	)
	server.State.AddOrUpdatePlayer(observer)
	server.CharacterLoader = questTestLoader{
		players: map[string]*world.RuntimePlayer{subject.PlayerID: subject},
	}

	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	observerConn := dialLegacyAndEnter(t, httpServer.URL, observer.PlayerID)
	defer observerConn.CloseNow()
	server.State.Lock()
	server.State.NPCs["snapshot-invalid-npc"] = &world.RuntimeNPC{
		NPCID:  "snapshot-invalid-npc",
		ZoneID: world.ZoneRookGuard2,
	}
	server.State.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	subjectConn, _, err := websocket.Dial(
		ctx,
		"ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer subjectConn.CloseNow()
	var welcome protocol.Message
	if err := wsjson.Read(ctx, subjectConn, &welcome); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(ctx, subjectConn, protocol.Message{
		Type: "enter_world",
		Payload: mustRaw(t, protocol.EnterWorldPayload{
			CharacterID: subject.PlayerID,
			AccessToken: "token",
		}),
	}); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(ctx, subjectConn, protocol.Message{
		Type: "player_position",
		Payload: mustRaw(t, protocol.PlayerPositionPayload{
			X: 99,
			Y: 99,
		}),
	}); err != nil {
		t.Fatalf("pipelined mutation was not written before terminal close: %v", err)
	}

	var failed protocol.EnterWorldFailedMessage
	if err := wsjson.Read(ctx, subjectConn, &failed); err != nil {
		t.Fatal(err)
	}
	if failed.Type != "enter_world_failed" || failed.Payload.Code != "" {
		t.Fatalf("post-add entry failure = %+v", failed)
	}
	err = wsjson.Read(ctx, subjectConn, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusInternalError {
		t.Fatalf("post-add close status = %v (error %v), want StatusInternalError", status, err)
	}

	var left protocol.PlayerLeftMessage
	if err := wsjson.Read(ctx, observerConn, &left); err != nil {
		t.Fatal(err)
	}
	if left.Type != "player_left" || left.Payload.PlayerID != subject.PlayerID {
		t.Fatalf("observer received %+v, want subject player_left", left)
	}
	if _, found := server.State.PlayerCopy(subject.PlayerID); found {
		t.Fatal("post-add terminal failure left the subject mutable")
	}
}

func capturePlayerSessionIdentity(
	t *testing.T,
	server *Server,
	playerID string,
) capturedSessionIdentity {
	t.Helper()
	server.clientsMu.RLock()
	defer server.clientsMu.RUnlock()
	client := server.playerClients[playerID]
	if client == nil {
		t.Fatalf("no registered client for %q", playerID)
	}
	return capturedSessionIdentity{
		client:          client,
		outbox:          client.outbox,
		writerDone:      client.writerDone,
		ticket:          client.PersistenceTicket,
		routeGeneration: client.routeGeneration,
	}
}

func dialAuthenticatedAndReadSnapshot(
	t *testing.T,
	baseURL string,
	playerID string,
) (*websocket.Conn, protocol.WorldSnapshotMessage) {
	t.Helper()
	conn, _, err := websocket.Dial(
		context.Background(),
		"ws"+strings.TrimPrefix(baseURL, "http")+"/ws",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if err := wsjson.Write(context.Background(), conn, protocol.Message{
		Type: "enter_world",
		Payload: mustRaw(t, protocol.EnterWorldPayload{
			CharacterID: playerID,
			AccessToken: "token",
		}),
	}); err != nil {
		conn.CloseNow()
		t.Fatal(err)
	}
	var snapshot protocol.WorldSnapshotMessage
	readJSON(t, conn, &snapshot)
	if snapshot.Type != "world_snapshot" {
		conn.CloseNow()
		t.Fatalf("unexpected enter response: %+v", snapshot)
	}
	return conn, snapshot
}

func captureOnlyRegisteredSessionIdentity(
	t *testing.T,
	server *Server,
) capturedSessionIdentity {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		server.clientsMu.RLock()
		if len(server.clients) == 1 {
			for client := range server.clients {
				identity := capturedSessionIdentity{
					client:          client,
					outbox:          client.outbox,
					writerDone:      client.writerDone,
					ticket:          client.PersistenceTicket,
					routeGeneration: client.routeGeneration,
				}
				server.clientsMu.RUnlock()
				return identity
			}
		}
		server.clientsMu.RUnlock()
		if time.Now().After(deadline) {
			t.Fatal("did not observe exactly one registered client")
		}
		time.Sleep(time.Millisecond)
	}
}

func waitForClientUnregistered(
	t *testing.T,
	server *Server,
	client *Client,
) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		server.clientsMu.RLock()
		_, registered := server.clients[client]
		server.clientsMu.RUnlock()
		if !registered {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("client remained registered")
		}
		time.Sleep(time.Millisecond)
	}
}

func waitForWriterCompletion(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("client writer did not complete")
	}
}

func waitForEntryBarrier(
	t *testing.T,
	coordinator *persistence.Coordinator,
	playerID string,
) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		if err := coordinator.ResolveBeforeEntry(playerID); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("persistence entry barrier did not clear")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestOnlinePersistenceConflictStopsReaderBeforeBlockedWriterDrains(
	t *testing.T,
) {
	server := newTestServer(t)
	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	var startedOnce sync.Once
	socket := &fakeClientSocketWriter{
		write: func(
			ctx context.Context,
			_ websocket.MessageType,
			_ []byte,
		) error {
			startedOnce.Do(func() { close(writeStarted) })
			select {
			case <-releaseWrite:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	client := server.registerClientWithSocket(
		context.Background(),
		nil,
		socket,
	)
	t.Cleanup(func() {
		server.UnregisterClient(client)
	})
	readerStopped := make(chan struct{})
	var readerStopOnce sync.Once
	server.setClientReaderCancel(client, func() {
		readerStopOnce.Do(func() { close(readerStopped) })
	})
	ticket := persistence.PersistenceTicket{}
	if !server.TrySetClientPlayerID(client, "conflicted") ||
		!server.authorizeClientPersistence(
			client,
			"conflicted",
			"token",
			ticket,
		) {
		t.Fatal("failed to prepare conflicted client")
	}
	server.clientsMu.Lock()
	client.routeState = clientRouteActive
	client.routeZoneID = world.ZoneRookGuard2
	server.clientsMu.Unlock()

	server.HandleOnlinePersistenceConflict(
		persistence.OnlinePersistenceConflictEvent{
			Ticket:   ticket,
			PlayerID: "conflicted",
			ZoneID:   world.ZoneRookGuard2,
		},
	)
	select {
	case <-readerStopped:
	case <-time.After(time.Second):
		t.Fatal("persistence conflict did not stop the reader")
	}
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		t.Fatal("persistence conflict response did not reach the writer")
	}
	select {
	case <-client.writerDone:
		t.Fatal("writer completed before the blocked response was released")
	default:
	}

	close(releaseWrite)
	waitContext, cancelWait := context.WithTimeout(context.Background(), time.Second)
	defer cancelWait()
	if err := client.WaitWriter(waitContext); err != nil {
		t.Fatalf("writer drain failed: %v", err)
	}
	writes, closes, closeNowCalls := socket.snapshot()
	if len(writes) != 1 {
		t.Fatalf("conflict writes = %d, want 1", len(writes))
	}
	var response protocol.Message
	if err := json.Unmarshal(writes[0].payload, &response); err != nil {
		t.Fatal(err)
	}
	if response.Type != "persistence_conflict" {
		t.Fatalf("conflict response type = %q", response.Type)
	}
	if len(closes) != 1 || closes[0].code != websocket.StatusInternalError {
		t.Fatalf("conflict closes = %+v, want one StatusInternalError", closes)
	}
	if closeNowCalls != 0 {
		t.Fatalf("conflict CloseNow calls = %d, want 0", closeNowCalls)
	}
}
