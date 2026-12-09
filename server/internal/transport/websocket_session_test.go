package transport

import (
	"context"
	"errors"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type gameSessionAuthorizerFunc func(context.Context, string, string) (persistence.GameSessionAuthorization, error)

func (authorize gameSessionAuthorizerFunc) AuthorizeGameSession(ctx context.Context, characterID, token string) (persistence.GameSessionAuthorization, error) {
	return authorize(ctx, characterID, token)
}

func TestGameSocketSessionRenewsThenExpiresWhileIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		initial := sessionTestAuthorization(time.Now().Add(8 * time.Second))
		renewed := sessionTestAuthorization(time.Now().Add(20 * time.Second))
		server, client, done := startTestGameSocketSession(t, func(_ context.Context, characterID, token string) (persistence.GameSessionAuthorization, error) {
			if characterID != "player" {
				t.Error("authorization changed character")
			}
			if token == "renewed" {
				return renewed, nil
			}
			return initial, nil
		})

		time.Sleep(2 * time.Second)
		if err := server.handleRefreshGameSession(t.Context(), client, mustRaw(t, protocol.RefreshSessionPayload{AccessToken: "renewed"})); err != nil {
			t.Fatal(err)
		}
		time.Sleep(7 * time.Second)
		if !client.gameSession.permitsGameplay() {
			t.Fatal("valid renewal did not extend the gameplay deadline")
		}

		time.Sleep(11 * time.Second)
		<-done
		assertGameSocketSessionEnded(t, client)
	})
}

func TestGameSocketSessionRechecksRevocationBeforeTokenExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		revokeAt := time.Now().Add(gameSessionRecheckInterval / 2)
		authorization := sessionTestAuthorization(time.Now().Add(time.Hour))
		_, client, done := startTestGameSocketSession(t, func(context.Context, string, string) (persistence.GameSessionAuthorization, error) {
			if !time.Now().Before(revokeAt) {
				return persistence.GameSessionAuthorization{}, errors.New("session revoked")
			}
			return authorization, nil
		})

		time.Sleep(gameSessionRecheckInterval)
		<-done
		assertGameSocketSessionEnded(t, client)
	})
}

func TestGameSocketSessionRenewalCannotChangeTheSignIn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server, client, _ := startTestGameSocketSession(t, func(_ context.Context, _, token string) (persistence.GameSessionAuthorization, error) {
			authorization := sessionTestAuthorization(time.Now().Add(time.Hour))
			if token == "other-session" {
				authorization.SessionID = "other-session"
			}
			return authorization, nil
		})

		err := server.handleRefreshGameSession(t.Context(), client, mustRaw(t, protocol.RefreshSessionPayload{AccessToken: "other-session"}))
		if !errors.Is(err, errStopReadingAfterDrain) {
			t.Fatalf("renewal error = %v", err)
		}
		assertGameSocketSessionEnded(t, client)
	})
}

func TestGameSocketSessionIgnoresASupersededRecheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		initial := sessionTestAuthorization(time.Now().Add(time.Hour))
		renewed := sessionTestAuthorization(time.Now().Add(2 * time.Hour))
		recheckAt := time.Now().Add(gameSessionRecheckInterval)
		recheckStarted := make(chan struct{})
		finishRecheck := make(chan struct{})
		server, client, _ := startTestGameSocketSession(t, func(ctx context.Context, _, token string) (persistence.GameSessionAuthorization, error) {
			if token == "renewed" {
				return renewed, nil
			}
			if time.Now().Before(recheckAt) {
				return initial, nil
			}
			close(recheckStarted)
			select {
			case <-finishRecheck:
			case <-ctx.Done():
			}
			return persistence.GameSessionAuthorization{}, errors.New("previous check failed")
		})

		<-recheckStarted
		if err := server.handleRefreshGameSession(t.Context(), client, mustRaw(t, protocol.RefreshSessionPayload{AccessToken: "renewed"})); err != nil {
			t.Fatal(err)
		}
		close(finishRecheck)
		synctest.Wait()
		if grant := client.gameSession.currentGrant(); grant == nil || !grant.ExpiresAt.Equal(renewed.ExpiresAt) {
			t.Fatal("previous check cleared the renewed authorization")
		}
	})
}

func TestWebSocketSessionRefreshAndExpiryPreserveAcceptedProgress(t *testing.T) {
	saver := &recordingCharacterSaver{}
	server := newTestServer(t)
	player := validTransportPlayer("player", world.ZoneRookGuard2, world.RookGuardStageTwoStartPosition)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{player.PlayerID: player}}
	configureTestPersistence(t, server, saver)
	var renewals atomic.Int32
	server.GameSessionAuthorizer = gameSessionAuthorizerFunc(func(_ context.Context, _, token string) (persistence.GameSessionAuthorization, error) {
		if token == "renewed" {
			renewals.Add(1)
			return sessionTestAuthorization(time.Now().Add(3 * time.Second)), nil
		}
		return sessionTestAuthorization(time.Now().Add(2 * time.Second)), nil
	})
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()
	conn := dialAndEnter(t, httpServer.URL, player.PlayerID)
	defer conn.CloseNow()
	markTestPlayerDirty(server, player.PlayerID)

	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, conn, protocol.Message{
		Type:    "refresh_session",
		Payload: mustRaw(t, protocol.RefreshSessionPayload{AccessToken: "renewed"}),
	}); err != nil {
		t.Fatal(err)
	}
	if err := wsjson.Write(ctx, conn, protocol.Message{Type: "ping"}); err != nil {
		t.Fatal(err)
	}
	var pong protocol.Message
	readJSON(t, conn, &pong)
	if pong.Type != "pong" || renewals.Load() != 1 {
		t.Fatalf("refreshed socket returned %q after %d renewals", pong.Type, renewals.Load())
	}
	if _, _, err := conn.Read(ctx); websocket.CloseStatus(err) != gameSessionEndedCloseCode {
		t.Fatalf("socket did not close on session expiry: %v", err)
	}
	for ctx.Err() == nil {
		saver.mu.Lock()
		saved := len(saver.snapshots) == 1 && saver.snapshots[0].Coins == player.Coins+1
		saver.mu.Unlock()
		if saved {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("expiry did not persist accepted progress")
}

func sessionTestAuthorization(expiresAt time.Time) persistence.GameSessionAuthorization {
	return persistence.GameSessionAuthorization{AccountID: "account", SessionID: "session", ExpiresAt: expiresAt}
}

func startTestGameSocketSession(t *testing.T, authorize gameSessionAuthorizerFunc) (*Server, *Client, <-chan struct{}) {
	t.Helper()
	server := newTestServer(t)
	server.GameSessionAuthorizer = authorize
	grant := server.checkGameSession(t.Context(), "player", "initial")
	if grant == nil {
		t.Fatal("fixture did not authorize the session")
	}
	client := server.registerClientWithSocket(t.Context(), nil, &fakeClientSocketWriter{})
	session := &gameSocketSession{characterID: "player", grant: grant, updated: make(chan struct{}, 1)}
	client.gameSession = session
	ctx, cancel := context.WithCancel(t.Context())
	server.setClientReaderCancel(client, cancel)
	done := make(chan struct{})
	go func() {
		defer close(done)
		server.monitorGameSession(ctx, client, session)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		server.UnregisterClient(client)
		_ = client.WaitWriter(context.Background())
	})
	return server, client, done
}

func assertGameSocketSessionEnded(t *testing.T, client *Client) {
	t.Helper()
	if client.gameSession.permitsGameplay() || client.closeRequestSnapshot().code != gameSessionEndedCloseCode {
		t.Fatal("game session still permits gameplay or used the wrong close status")
	}
}
