package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"nahuin/server/internal/world"
)

func TestWorldBundleHandlerServesValidatedMapProjectionPublicly(t *testing.T) {
	projection := []byte(
		`{"schemaVersion":1,"worldRevision":"world-123456789abc","checksum":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","maps":[]}`,
	)
	handler := WorldBundleHandler(projection, "world-123456789abc")
	projection[0] = 'x'

	request := httptest.NewRequest(http.MethodGet, "/world-bundle", nil)
	recorder := httptest.NewRecorder()
	handler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !bytes.Equal(
		recorder.Body.Bytes(),
		[]byte(`{"schemaVersion":1,"worldRevision":"world-123456789abc","checksum":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","maps":[]}`),
	) {
		t.Fatalf("body bytes changed: %q", recorder.Body.Bytes())
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := recorder.Header().Get("ETag"); got != `"world-123456789abc"` {
		t.Fatalf("ETag = %q", got)
	}
}

func TestWorldBundleHandlerRejectsNonGETMethods(t *testing.T) {
	handler := WorldBundleHandler([]byte("{}"), "world-123456789abc")

	for _, method := range []string{
		http.MethodHead,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
	} {
		t.Run(method, func(t *testing.T) {
			request := httptest.NewRequest(method, "/world-bundle", nil)
			request.Header.Set("Authorization", "Bearer irrelevant")
			recorder := httptest.NewRecorder()
			handler(recorder, request)

			if recorder.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
			}
			if got := recorder.Header().Get("Allow"); got != http.MethodGet {
				t.Fatalf("Allow = %q", got)
			}
			if recorder.Body.Len() != 0 {
				t.Fatalf("unexpected body %q", recorder.Body.String())
			}
		})
	}
}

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
