package transport

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"

	"github.com/coder/websocket"
)

const (
	gameSessionRecheckInterval = time.Minute
	gameSessionCheckTimeout    = 5 * time.Second
	gameSessionRefreshSpacing  = time.Second
	gameSessionEndedCloseCode  = websocket.StatusCode(4001)
)

var errGameSessionEnded = errors.New("game session authorization ended")

type GameSessionAuthorizer interface {
	AuthorizeGameSession(context.Context, string, string) (persistence.GameSessionAuthorization, error)
}

type gameSessionGrant struct {
	persistence.GameSessionAuthorization
	accessToken string
	recheckAt   time.Time
	validUntil  time.Time
}

func (grant *gameSessionGrant) validAt(now time.Time) bool {
	return grant != nil && now.Before(grant.validUntil)
}

func (grant *gameSessionGrant) sameSession(other *gameSessionGrant) bool {
	return other != nil && grant.AccountID == other.AccountID && grant.SessionID == other.SessionID
}

type gameSocketSession struct {
	characterID string
	mu          sync.Mutex
	grant       *gameSessionGrant
	updated     chan struct{}
	closeOnce   sync.Once
	lastRefresh time.Time
}

func (session *gameSocketSession) currentGrant() *gameSessionGrant {
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.grant
}

func (session *gameSocketSession) permitsGameplay() bool {
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.grant.validAt(time.Now())
}

func (s *Server) checkGameSession(ctx context.Context, characterID, token string) *gameSessionGrant {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	checkedAt := time.Now()
	checkCtx, cancel := context.WithTimeout(ctx, gameSessionCheckTimeout)
	defer cancel()
	authorization, err := s.GameSessionAuthorizer.AuthorizeGameSession(checkCtx, characterID, token)
	if err != nil || checkCtx.Err() != nil ||
		authorization.AccountID == "" || authorization.SessionID == "" {
		return nil
	}
	grant := &gameSessionGrant{
		GameSessionAuthorization: authorization,
		accessToken:              token,
		recheckAt:                checkedAt.Add(gameSessionRecheckInterval),
		validUntil:               checkedAt.Add(gameSessionRecheckInterval + gameSessionCheckTimeout),
	}
	if authorization.ExpiresAt.Before(grant.validUntil) {
		grant.validUntil = authorization.ExpiresAt
	}
	if grant.validUntil.Before(grant.recheckAt) {
		grant.recheckAt = grant.validUntil
	}
	if !grant.validAt(time.Now()) {
		return nil
	}
	return grant
}

func (s *Server) handleRefreshGameSession(ctx context.Context, client *Client, payload json.RawMessage) error {
	session := client.gameSession
	if session == nil {
		return s.stopClientAfterDrain(client, websocket.StatusPolicyViolation, "authenticated session required")
	}
	var request protocol.RefreshSessionPayload
	if err := json.Unmarshal(payload, &request); err != nil {
		return s.endGameSocketSession(client)
	}
	current := session.currentGrant()
	now := time.Now()
	if !current.validAt(now) {
		return s.endGameSocketSession(client)
	}
	if request.AccessToken == current.accessToken {
		return nil
	}
	if now.Sub(session.lastRefresh) < gameSessionRefreshSpacing {
		return s.endGameSocketSession(client)
	}
	session.lastRefresh = now
	refreshCtx, cancel := context.WithDeadline(ctx, current.ExpiresAt)
	defer cancel()
	next := s.checkGameSession(refreshCtx, session.characterID, request.AccessToken)

	session.mu.Lock()
	current = session.grant
	now = time.Now()
	if !current.validAt(now) || !next.validAt(now) || !current.sameSession(next) {
		session.grant = nil
		session.mu.Unlock()
		return s.endGameSocketSession(client)
	}
	if next.ExpiresAt.Before(current.ExpiresAt) {
		session.mu.Unlock()
		return nil
	}
	session.grant = next
	session.mu.Unlock()
	select {
	case session.updated <- struct{}{}:
	default:
	}
	return nil
}

func (s *Server) monitorGameSession(ctx context.Context, client *Client, session *gameSocketSession) {
	for {
		current := session.currentGrant()
		if current == nil {
			return
		}
		timer := time.NewTimer(time.Until(current.recheckAt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-session.updated:
			timer.Stop()
			continue
		case <-timer.C:
		}

		var next *gameSessionGrant
		if current.validAt(time.Now()) {
			checkCtx, cancel := context.WithDeadline(ctx, current.validUntil)
			next = s.checkGameSession(checkCtx, session.characterID, current.accessToken)
			cancel()
		}
		if ctx.Err() != nil {
			return
		}

		session.mu.Lock()
		if session.grant != current {
			session.mu.Unlock()
			continue
		}
		now := time.Now()
		if !current.validAt(now) || !next.validAt(now) || !current.sameSession(next) {
			session.grant = nil
			session.mu.Unlock()
			_ = s.endGameSocketSession(client)
			return
		}
		session.grant = next
		session.mu.Unlock()
	}
}

func (s *Server) endGameSocketSession(client *Client) error {
	session := client.gameSession
	session.closeOnce.Do(func() {
		session.mu.Lock()
		session.grant = nil
		session.mu.Unlock()
		s.invalidateClientRoute(client)
		client.AbortDelivery(errGameSessionEnded, gameSessionEndedCloseCode, "session authorization ended")
	})
	return errStopReadingAfterDrain
}
