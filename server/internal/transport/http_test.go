package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestCharacterSummaryRequiresBearerOwnershipBeforeLiveLookup(t *testing.T) {
	const missingID = "d951afde-65d2-4fd2-97b1-ff4528ec6aeb"
	server := newTestServer(t)
	server.State.AddOrUpdatePlayer(testRuntimePlayer(summaryTestPlayerID, world.Position{X: 1, Y: 1}))
	server.CharacterAuthorizer = summaryTestAuthorizer(func(_ context.Context, characterID, token string) error {
		if token != summaryTestToken || (characterID != summaryTestPlayerID && characterID != missingID) {
			return errors.New("unauthorized")
		}
		return nil
	})

	request := httptest.NewRequest(http.MethodGet, summaryTestPath+"?playerId="+strings.ToUpper(summaryTestPlayerID), nil)
	request.Header.Set("Authorization", "bEaReR "+summaryTestToken)
	recorder := httptest.NewRecorder()
	server.CharacterSummaryHandler(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("owned summary failed: %d %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("character summary is cacheable")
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
		{name: "missing token", player: summaryTestPlayerID},
		{name: "malformed token", player: summaryTestPlayerID, header: "Basic nope"},
		{name: "other owner", player: summaryTestPlayerID, header: "Bearer aGVhZGVy.b3RoZXI.c2ln"},
		{name: "missing live player", player: missingID, header: "Bearer " + summaryTestToken},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, summaryTestPath+"?playerId="+test.player, nil)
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
	request := newSummaryTestRequest("192.0.2.1:54321")
	recorder := httptest.NewRecorder()
	server.CharacterSummaryHandler(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected missing-authorizer response: %d", recorder.Code)
	}
}
