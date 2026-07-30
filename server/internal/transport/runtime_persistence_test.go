package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestPersistenceMetricsHandlerIsGetOnlyAndFixedCardinality(t *testing.T) {
	server := newTestServer(t)

	request := httptest.NewRequest(http.MethodPost, "/debug/persistence-metrics", nil)
	response := httptest.NewRecorder()
	server.PersistenceMetricsHandler(response, request)
	if response.Code != http.StatusMethodNotAllowed ||
		response.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("POST response = %d Allow=%q", response.Code, response.Header().Get("Allow"))
	}

	request = httptest.NewRequest(http.MethodGet, "/debug/persistence-metrics", nil)
	response = httptest.NewRecorder()
	server.PersistenceMetricsHandler(response, request)
	if response.Code != http.StatusOK ||
		response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("GET response = %d content-type=%q", response.Code, response.Header().Get("Content-Type"))
	}
	var metrics persistence.RuntimePersistenceMetrics
	if err := json.Unmarshal(response.Body.Bytes(), &metrics); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, forbidden := range []string{"playerId", "characterId", "lineageId", "snapshotDigest"} {
		if strings.Contains(strings.ToLower(body), strings.ToLower(forbidden)) {
			t.Fatalf("metrics expose forbidden identifier %q: %s", forbidden, body)
		}
	}
	for _, required := range []string{
		`"dirtyPlayers"`,
		`"pendingSnapshots"`,
		`"activeSaves"`,
		`"saveAttempts"`,
		`"onlineConflictDisconnects"`,
		`"shutdownDirtyPlayersRemaining"`,
	} {
		if !strings.Contains(body, required) {
			t.Fatalf("metrics omitted %s: %s", required, body)
		}
	}
}

func TestBeginPersistenceShutdownAtomicallyTransfersAuthorizedPlayers(t *testing.T) {
	server := newTestServer(t)
	store := &recordingCharacterSaver{}
	coordinator := configureTestPersistence(t, server, store)

	player := world.BuildDevPlayer()
	player.PlayerID = "shutdown-player"
	if err := server.State.InitializePlayerPersistence(player, 0); err != nil {
		t.Fatal(err)
	}
	ticket, err := coordinator.ReserveEntry(player.PlayerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	server.State.AddOrUpdatePlayer(player)
	if err := coordinator.ActivateEntry(ticket); err != nil {
		t.Fatal(err)
	}
	markTestPlayerDirty(server, player.PlayerID)

	client := &Client{}
	server.clientsMu.Lock()
	server.clients[client] = struct{}{}
	server.clientsMu.Unlock()
	if !server.TrySetClientPlayerID(client, player.PlayerID) ||
		!server.authorizeClientPersistence(client, player.PlayerID, "token", ticket) {
		t.Fatal("failed to bind persistence test client")
	}

	if transferred := server.BeginPersistenceShutdown(); transferred != 1 {
		t.Fatalf("transferred players = %d, want 1", transferred)
	}
	if _, found := server.State.PlayerCopy(player.PlayerID); found {
		t.Fatal("shutdown-owned player remained world-visible")
	}
	_, authorized, storedTicket, transferred := server.persistenceBindingDetails(client)
	if !authorized || storedTicket != ticket || !transferred {
		t.Fatal("client did not retain matching transferred ownership marker")
	}

	drainContext, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("drain = (%d, %v)", remaining, err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if len(store.snapshots) != 1 || store.snapshots[0].PlayerID != player.PlayerID {
		t.Fatalf("shutdown saved snapshots = %+v", store.snapshots)
	}
}

func TestBeginPersistenceShutdownClosesMutationAdmissionAndCancelsSessions(t *testing.T) {
	server := newTestServer(t)
	if !server.beginMutation() {
		t.Fatal("initial mutation was not admitted")
	}
	cancelled := make(chan struct{})
	client := &Client{}
	server.clientsMu.Lock()
	server.clients[client] = struct{}{}
	server.clientsMu.Unlock()
	client.deliveryMu.Lock()
	client.sessionCancel = func() { close(cancelled) }
	client.deliveryMu.Unlock()

	shutdownDone := make(chan struct{})
	go func() {
		server.BeginPersistenceShutdown()
		close(shutdownDone)
	}()
	select {
	case <-shutdownDone:
		t.Fatal("shutdown did not wait for an admitted mutation")
	case <-time.After(20 * time.Millisecond):
	}
	if server.beginMutation() {
		t.Fatal("mutation was admitted after shutdown closed the gate")
	}
	server.endMutation()

	select {
	case <-shutdownDone:
	case <-time.After(time.Second):
		t.Fatal("shutdown did not resume after admitted mutation completed")
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("shutdown did not cancel the session lifecycle")
	}
	if server.beginSession() {
		t.Fatal("session was admitted after shutdown")
	}
}

type failingShutdownCoordinator struct {
	persistence.RuntimePersistenceCoordinator
	err error
}

func (coordinator failingShutdownCoordinator) TransferToShutdown(
	persistence.PersistenceTicket,
	world.PlayerPersistenceSnapshot,
) error {
	return coordinator.err
}

func TestFailedShutdownTransferRestoresOnlySnapshot(t *testing.T) {
	server := newTestServer(t)
	server.PersistenceCoordinator = failingShutdownCoordinator{err: errors.New("transition failed")}
	player := world.BuildDevPlayer()
	player.PlayerID = "restore-after-transfer"
	server.State.AddOrUpdatePlayer(player)
	client := &Client{
		PlayerID:              player.PlayerID,
		PersistenceAuthorized: true,
	}
	server.clientsMu.Lock()
	server.clients[client] = struct{}{}
	server.playerClients[player.PlayerID] = client
	server.clientsMu.Unlock()

	if transferred := server.BeginPersistenceShutdown(); transferred != 0 {
		t.Fatalf("transferred players = %d, want 0", transferred)
	}
	restored, found := server.State.PlayerCopy(player.PlayerID)
	if !found || restored.PlayerID != player.PlayerID {
		t.Fatal("failed shutdown transition stranded the only player snapshot")
	}
}

type countingCharacterLoader struct {
	calls atomic.Int32
}

func (loader *countingCharacterLoader) LoadRuntimePlayer(
	context.Context,
	string,
	string,
) (*world.RuntimePlayer, error) {
	loader.calls.Add(1)
	return nil, errors.New("reserved character must not be loaded")
}

func TestEntryBarrierRunsBeforeRevisionFencedLoad(t *testing.T) {
	server := newTestServer(t)
	store := &blockingCharacterSaver{
		started: make(chan world.RuntimePlayer, 1),
		release: make(chan struct{}),
	}
	coordinator := configureTestPersistence(t, server, store)
	player := world.BuildDevPlayer()
	player.PlayerID = "reserved-before-load"
	if err := server.State.InitializePlayerPersistence(player, 0); err != nil {
		t.Fatal(err)
	}
	ticket, err := coordinator.ReserveEntry(player.PlayerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	server.State.AddOrUpdatePlayer(player)
	markTestPlayerDirty(server, player.PlayerID)
	if err := coordinator.ActivateEntry(ticket); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := server.State.RemovePlayerForPersistence(player.PlayerID)
	if err := coordinator.DetachOnline(ticket, snapshot); err != nil {
		t.Fatal(err)
	}
	select {
	case <-store.started:
	case <-time.After(time.Second):
		t.Fatal("detached reservation did not begin persistence")
	}

	loader := &countingCharacterLoader{}
	server.CharacterLoader = loader
	server.CharacterAuthorizer = testCharacterAuthorizer{
		characterID: player.PlayerID,
		token:       "token",
	}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(
		ctx,
		"ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	if err := wsjson.Read(ctx, conn, &welcome); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(ctx, conn, protocol.Message{
		Type: "enter_world",
		Payload: json.RawMessage(
			`{"characterId":"reserved-before-load","accessToken":"token","worldRevision":"world-91ab50b39a3b"}`,
		),
	}); err != nil {
		t.Fatal(err)
	}
	var failed protocol.EnterWorldFailedMessage
	if err := wsjson.Read(ctx, conn, &failed); err != nil {
		t.Fatal(err)
	}
	if failed.Type != "enter_world_failed" {
		t.Fatalf("entry result type = %q", failed.Type)
	}
	if failed.Payload.Code != protocol.EnterWorldFailurePersistencePending {
		t.Fatalf("entry failure code = %q, want persistence_pending", failed.Payload.Code)
	}
	if calls := loader.calls.Load(); calls != 0 {
		t.Fatalf("reserved character was loaded %d time(s)", calls)
	}
	err = wsjson.Read(ctx, conn, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusTryAgainLater {
		t.Fatalf("entry close status = %v (error %v), want StatusTryAgainLater", status, err)
	}

	close(store.release)
	drainContext, cancelDrain := context.WithTimeout(context.Background(), time.Second)
	defer cancelDrain()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("drain = (%d, %v)", remaining, err)
	}
}

func TestSealedEntryBarrierIsGenericAndTerminal(t *testing.T) {
	server := newTestServer(t)
	coordinator := configureTestPersistence(t, server, &recordingCharacterSaver{})
	drainContext, cancelDrain := context.WithTimeout(context.Background(), time.Second)
	defer cancelDrain()
	if remaining, err := coordinator.SealAndDrain(drainContext); err != nil || remaining != 0 {
		t.Fatalf("seal and drain = (%d, %v)", remaining, err)
	}

	loader := &countingCharacterLoader{}
	server.CharacterLoader = loader
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(
		ctx,
		"ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var welcome protocol.Message
	if err := wsjson.Read(ctx, conn, &welcome); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(ctx, conn, protocol.Message{
		Type: "enter_world",
		Payload: json.RawMessage(
			`{"characterId":"sealed-character","accessToken":"token","worldRevision":"world-91ab50b39a3b"}`,
		),
	}); err != nil {
		t.Fatal(err)
	}

	var failed protocol.EnterWorldFailedMessage
	if err := wsjson.Read(ctx, conn, &failed); err != nil {
		t.Fatal(err)
	}
	if failed.Type != "enter_world_failed" || failed.Payload.Code != "" {
		t.Fatalf("sealed entry exposed a typed failure: %+v", failed)
	}
	if calls := loader.calls.Load(); calls != 0 {
		t.Fatalf("sealed character was loaded %d time(s)", calls)
	}
	err = wsjson.Read(ctx, conn, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusInternalError {
		t.Fatalf("sealed entry close status = %v (error %v), want StatusInternalError", status, err)
	}
}
