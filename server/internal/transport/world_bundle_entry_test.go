package transport

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type revisionTestLoader struct {
	calls  atomic.Int32
	player *world.RuntimePlayer
}

func (loader *revisionTestLoader) LoadRuntimePlayer(
	context.Context,
	string,
	string,
) (*world.RuntimePlayer, error) {
	loader.calls.Add(1)
	if loader.player == nil {
		return nil, errors.New("missing player")
	}
	return loader.player, nil
}

type revisionTestAuthorizer struct {
	calls atomic.Int32
}

func (authorizer *revisionTestAuthorizer) AuthorizeGameSession(
	context.Context,
	string,
	string,
) (persistence.GameSessionAuthorization, error) {
	authorizer.calls.Add(1)
	return persistence.GameSessionAuthorization{}, errors.New("unexpected authorization call")
}

func TestEnterWorldRequiresMatchingActiveWorldRevisionBeforeDependencies(
	t *testing.T,
) {
	for _, test := range []struct {
		name     string
		revision string
	}{
		{name: "missing revision"},
		{name: "stale revision", revision: "world-000000000000"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			server.WorldRevision = "world-123456789abc"
			loader := &revisionTestLoader{}
			authorizer := &revisionTestAuthorizer{}
			server.CharacterLoader = loader
			server.GameSessionAuthorizer = authorizer

			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialWorldBundleTestClient(t, httpServer.URL)
			defer conn.CloseNow()

			if err := wsjson.Write(context.Background(), conn, protocol.Message{
				Type: "enter_world",
				Payload: mustRaw(t, protocol.EnterWorldPayload{
					CharacterID:   "player",
					AccessToken:   "token",
					WorldRevision: test.revision,
				}),
			}); err != nil {
				t.Fatal(err)
			}
			var failed protocol.EnterWorldFailedMessage
			readJSON(t, conn, &failed)
			if failed.Type != "enter_world_failed" ||
				failed.Payload.Code !=
					protocol.EnterWorldFailureWorldRevisionMismatch {
				t.Fatalf("unexpected revision failure: %+v", failed)
			}
			if loader.calls.Load() != 0 || authorizer.calls.Load() != 0 {
				t.Fatalf(
					"revision mismatch reached dependencies: loader=%d authorizer=%d",
					loader.calls.Load(),
					authorizer.calls.Load(),
				)
			}
			if _, found := server.State.PlayerCopy("player"); found {
				t.Fatal("revision mismatch mutated authoritative world state")
			}
		})
	}
}

func TestEnterWorldAcceptsMatchingRevisionAndLegacyStringEntry(t *testing.T) {
	t.Run("object form", func(t *testing.T) {
		server := newTestServer(t)
		server.WorldRevision = "world-123456789abc"
		player := validTransportPlayer(
			"player",
			world.ZoneRookGuard2,
			world.RookGuardStageTwoStartPosition,
		)
		loader := &revisionTestLoader{player: player}
		server.CharacterLoader = loader

		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialWorldBundleTestClient(t, httpServer.URL)
		defer conn.CloseNow()

		if err := wsjson.Write(context.Background(), conn, protocol.Message{
			Type: "enter_world",
			Payload: mustRaw(t, protocol.EnterWorldPayload{
				CharacterID:   "player",
				AccessToken:   "token",
				WorldRevision: server.WorldRevision,
			}),
		}); err != nil {
			t.Fatal(err)
		}
		var snapshot protocol.WorldSnapshotMessage
		readJSON(t, conn, &snapshot)
		if snapshot.Type != "world_snapshot" || loader.calls.Load() != 1 {
			t.Fatalf(
				"matching revision did not enter: snapshot=%+v calls=%d",
				snapshot,
				loader.calls.Load(),
			)
		}
	})

	t.Run("legacy string form", func(t *testing.T) {
		server := newTestServer(t)
		server.WorldRevision = "world-123456789abc"
		player := validTransportPlayer(
			"legacy",
			world.ZoneRookGuard2,
			world.RookGuardStageTwoStartPosition,
		)
		server.State.AddOrUpdatePlayer(player)

		httpServer := httptest.NewServer(serverHandler(server))
		defer httpServer.Close()
		conn := dialWorldBundleTestClient(t, httpServer.URL)
		defer conn.CloseNow()

		if err := wsjson.Write(context.Background(), conn, protocol.Message{
			Type:    "enter_world",
			Payload: mustRaw(t, "legacy"),
		}); err != nil {
			t.Fatal(err)
		}
		var snapshot protocol.WorldSnapshotMessage
		readJSON(t, conn, &snapshot)
		if snapshot.Type != "world_snapshot" {
			t.Fatalf("legacy entry failed with active revision: %+v", snapshot)
		}
	})
}

func TestEnterWorldRejectsPersistedWorldPlacementWithoutMutation(t *testing.T) {
	tests := []struct {
		name   string
		zoneID string
		pos    world.Position
	}{
		{
			name:   "unknown saved zone",
			zoneID: "removed_zone",
			pos:    world.Position{X: 1, Y: 1},
		},
		{
			name:   "blocked saved body position",
			zoneID: world.ZoneRookGuard2,
			pos:    world.Position{X: 0, Y: 0},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newTestServer(t)
			server.WorldRevision = "world-123456789abc"
			player := validTransportPlayer("player", test.zoneID, test.pos)
			loader := &revisionTestLoader{player: player}
			server.CharacterLoader = loader

			httpServer := httptest.NewServer(serverHandler(server))
			defer httpServer.Close()
			conn := dialWorldBundleTestClient(t, httpServer.URL)
			defer conn.CloseNow()

			if err := wsjson.Write(context.Background(), conn, protocol.Message{
				Type: "enter_world",
				Payload: mustRaw(t, protocol.EnterWorldPayload{
					CharacterID:   "player",
					AccessToken:   "token",
					WorldRevision: server.WorldRevision,
				}),
			}); err != nil {
				t.Fatal(err)
			}
			var failed protocol.EnterWorldFailedMessage
			readJSON(t, conn, &failed)
			if failed.Type != "enter_world_failed" ||
				failed.Payload.Reason !=
					"character world position is incompatible with the active world" {
				t.Fatalf("unexpected placement failure: %+v", failed)
			}
			if loader.calls.Load() != 1 {
				t.Fatalf("loader calls = %d, want 1", loader.calls.Load())
			}
			if _, found := server.State.PlayerCopy("player"); found {
				t.Fatal("incompatible persisted placement entered world state")
			}
		})
	}
}

func dialWorldBundleTestClient(
	t *testing.T,
	baseURL string,
) *websocket.Conn {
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
	if welcome.Type != "welcome" {
		conn.CloseNow()
		t.Fatalf("unexpected welcome: %+v", welcome)
	}
	return conn
}
