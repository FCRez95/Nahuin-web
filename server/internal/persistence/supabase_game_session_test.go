package persistence

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthorizeGameSessionUsesTheUserToken(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		want GameSessionAuthorization
	}{
		{
			name: "authorized",
			body: `[{"account_id":"account","session_id":"session","expires_at":1800000000}]`,
			want: GameSessionAuthorization{AccountID: "account", SessionID: "session", ExpiresAt: time.Unix(1800000000, 0)},
		},
		{name: "no current authorization", body: `[]`},
		{name: "missing expiry", body: `[{"account_id":"account","session_id":"session"}]`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/rest/v1/rpc/authorize_game_session" ||
					r.URL.Query().Get("p_character_id") != "character" {
					t.Error("unexpected session authorization endpoint")
				}
				if r.Header.Get("Authorization") != "Bearer user-token" ||
					r.Header.Get("apikey") != "anon-key" || r.Header.Get("Cache-Control") != "no-cache" {
					t.Error("incorrect session authorization headers")
				}
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			store := NewSupabaseCharacterStore(server.URL, "anon-key")
			grant, err := store.AuthorizeGameSession(t.Context(), "character", "user-token")
			if grant != test.want || (err == nil) == test.want.ExpiresAt.IsZero() {
				t.Fatalf("authorization = (%+v, %v), want %+v", grant, err, test.want)
			}
		})
	}
}
