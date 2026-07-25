package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"nahuin/server/internal/world"
)

type testCharacterAuthorizer struct {
	characterID string
	token       string
}

func (authorizer testCharacterAuthorizer) AuthorizeCharacter(_ context.Context, characterID, token string) error {
	if characterID != authorizer.characterID || token != authorizer.token {
		return errors.New("unauthorized")
	}
	return nil
}

func TestCharacterSummaryRequiresBearerOwnershipBeforeLiveLookup(t *testing.T) {
	server := newTestServer(t)
	server.State.AddOrUpdatePlayer(testRuntimePlayer("owned", world.Position{X: 1, Y: 1}))
	server.CharacterAuthorizer = testCharacterAuthorizer{characterID: "owned", token: "current-token"}

	request := httptest.NewRequest(http.MethodGet, "/dev/player/character-summary?playerId=owned", nil)
	request.Header.Set("Authorization", "Bearer current-token")
	recorder := httptest.NewRecorder()
	server.CharacterSummaryHandler(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("owned summary failed: %d %s", recorder.Code, recorder.Body.String())
	}
	var summary map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if coins, ok := summary["coins"].(float64); !ok || coins != 0 {
		t.Fatalf("owner summary coins = %#v", summary["coins"])
	}

	for _, test := range []struct {
		name   string
		player string
		header string
	}{
		{name: "missing token", player: "owned"},
		{name: "malformed token", player: "owned", header: "Basic nope"},
		{name: "other owner", player: "owned", header: "Bearer other-token"},
		{name: "missing live player", player: "missing", header: "Bearer current-token"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/dev/player/character-summary?playerId="+test.player, nil)
			request.Header.Set("Authorization", test.header)
			recorder := httptest.NewRecorder()
			server.CharacterSummaryHandler(recorder, request)
			if recorder.Code != http.StatusUnauthorized || recorder.Body.String() != "unauthorized\n" {
				t.Fatalf("rejection leaked state: %d %q", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestCharacterSummaryReportsUnavailableAuthorizer(t *testing.T) {
	server := newTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/dev/player/character-summary?playerId=owned", nil)
	recorder := httptest.NewRecorder()
	server.CharacterSummaryHandler(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected missing-authorizer response: %d", recorder.Code)
	}
}
