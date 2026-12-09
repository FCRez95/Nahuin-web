package persistence

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
)

type GameSessionAuthorization struct {
	AccountID string
	SessionID string
	ExpiresAt time.Time
}

func (store *SupabaseCharacterStore) AuthorizeGameSession(
	ctx context.Context,
	characterID string,
	accessToken string,
) (GameSessionAuthorization, error) {
	characterID = strings.TrimSpace(characterID)
	accessToken = strings.TrimSpace(accessToken)
	if characterID == "" || accessToken == "" {
		return GameSessionAuthorization{}, errors.New("game session is unauthorized")
	}

	var rows []struct {
		AccountID string `json:"account_id"`
		SessionID string `json:"session_id"`
		ExpiresAt int64  `json:"expires_at"`
	}
	err := store.get(ctx, "rpc/authorize_game_session", url.Values{
		"p_character_id": {characterID},
	}, accessToken, &rows)
	if err != nil {
		return GameSessionAuthorization{}, err
	}
	if len(rows) != 1 || rows[0].AccountID == "" || rows[0].SessionID == "" || rows[0].ExpiresAt <= 0 {
		return GameSessionAuthorization{}, errors.New("game session is unauthorized")
	}
	return GameSessionAuthorization{
		AccountID: rows[0].AccountID,
		SessionID: rows[0].SessionID,
		ExpiresAt: time.Unix(rows[0].ExpiresAt, 0),
	}, nil
}
