package transport

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestWebsocketDeliveryWelcomeSnapshotSubsequentMessageAndWriterClose(
	t *testing.T,
) {
	state := newTestWorldState(t)
	state.AddOrUpdatePlayer(
		testRuntimePlayer("player-1", world.Position{X: 4, Y: 4}),
	)
	server := NewServer(state, installedTestRegistry(t))
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()

	conn, _, err := websocket.Dial(
		context.Background(),
		"ws"+strings.TrimPrefix(httpServer.URL, "http")+"/ws",
		nil,
	)
	if err != nil {
		t.Fatalf("websocket.Dial() returned error: %v", err)
	}
	defer conn.CloseNow()

	var welcome protocol.Message
	readJSON(t, conn, &welcome)
	if welcome.Type != "welcome" {
		t.Fatalf("welcome type = %q, want welcome", welcome.Type)
	}

	if err := wsjson.Write(
		context.Background(),
		conn,
		protocol.Message{
			Type:    "enter_world",
			Payload: mustRaw(t, "player-1"),
		},
	); err != nil {
		t.Fatalf("write enter_world: %v", err)
	}

	var snapshot protocol.WorldSnapshotMessage
	readJSON(t, conn, &snapshot)
	if snapshot.Type != "world_snapshot" {
		t.Fatalf(
			"enter_world response type = %q, want world_snapshot",
			snapshot.Type,
		)
	}

	if err := wsjson.Write(
		context.Background(),
		conn,
		protocol.Message{Type: "ping"},
	); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	var pong protocol.Message
	readJSON(t, conn, &pong)
	if pong.Type != "pong" {
		t.Fatalf("subsequent response type = %q, want pong", pong.Type)
	}

	server.clientsMu.RLock()
	if len(server.clients) != 1 {
		server.clientsMu.RUnlock()
		t.Fatalf(
			"registered clients = %d, want 1",
			len(server.clients),
		)
	}
	var registeredClient *Client
	for client := range server.clients {
		registeredClient = client
	}
	server.clientsMu.RUnlock()

	const closeReason = "integration complete"
	registeredClient.RequestGracefulClose(
		websocket.StatusGoingAway,
		closeReason,
	)

	readCtx, cancelRead := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancelRead()
	err = wsjson.Read(readCtx, conn, &protocol.Message{})
	if status := websocket.CloseStatus(err); status != websocket.StatusGoingAway {
		t.Fatalf(
			"writer-owned close status = %v (error %v), want StatusGoingAway",
			status,
			err,
		)
	}
	if !strings.Contains(err.Error(), closeReason) {
		t.Fatalf(
			"writer-owned close error = %v, want reason %q",
			err,
			closeReason,
		)
	}

	waitForRegisteredClientWriter(t, registeredClient)
}
