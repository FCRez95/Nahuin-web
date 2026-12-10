package transport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const (
	summaryTestPath     = "/dev/player/character-summary"
	summaryTestPlayerID = "5b12a27d-66d7-43fd-8863-b5af345032d5"
	summaryTestToken    = "aGVhZGVy.cGF5bG9hZA.c2ln"
)

type summaryTestAuthorizer func(context.Context, string, string) error

func (authorize summaryTestAuthorizer) AuthorizeCharacter(ctx context.Context, characterID, token string) error {
	return authorize(ctx, characterID, token)
}

func newSummaryTestRequest(remoteAddr string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, summaryTestPath+"?playerId="+summaryTestPlayerID, nil)
	request.RemoteAddr = remoteAddr
	request.Header.Set("Authorization", "Bearer "+summaryTestToken)
	return request
}

func TestCharacterSummaryRejectsInvalidInputBeforeAuthorization(t *testing.T) {
	const validQuery = "playerId=" + summaryTestPlayerID
	const validHeader = "Bearer " + summaryTestToken
	server := &Server{CharacterAuthorizer: summaryTestAuthorizer(func(context.Context, string, string) error {
		t.Error("invalid request reached authorization")
		return errors.New("unauthorized")
	})}
	for _, test := range []struct {
		name, query string
		headers     []string
		status      int
	}{
		{"missing ID", "", []string{validHeader}, http.StatusBadRequest},
		{"invalid UUID", "playerId=character", []string{validHeader}, http.StatusBadRequest},
		{"duplicate ID", validQuery + "&" + validQuery, []string{validHeader}, http.StatusBadRequest},
		{"invalid query encoding", validQuery + "&extra=%zz", []string{validHeader}, http.StatusBadRequest},
		{"oversized query", validQuery + "&extra=" + strings.Repeat("a", characterSummaryMaxQueryBytes), []string{validHeader}, http.StatusBadRequest},
		{"empty token", validQuery, []string{"Bearer "}, http.StatusUnauthorized},
		{"non-JWT bearer", validQuery, []string{"Bearer not-a-jwt"}, http.StatusUnauthorized},
		{"empty JWT segment", validQuery, []string{"Bearer abc..def"}, http.StatusUnauthorized},
		{"duplicate authorization", validQuery, []string{validHeader, validHeader}, http.StatusUnauthorized},
		{"oversized authorization", validQuery, []string{validHeader + strings.Repeat("a", characterSummaryMaxAuthorizationBytes)}, http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, summaryTestPath+"?"+test.query, nil)
			for _, header := range test.headers {
				request.Header.Add("Authorization", header)
			}
			recorder := httptest.NewRecorder()
			server.CharacterSummaryHandler(recorder, request)
			if recorder.Code != test.status {
				t.Fatalf("status = %d, want %d", recorder.Code, test.status)
			}
		})
	}
}

func TestCharacterSummaryAppliesSourceAndProcessRateLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		server := &Server{CharacterAuthorizer: summaryTestAuthorizer(func(context.Context, string, string) error {
			calls++
			return errors.New("unauthorized")
		})}
		send := func(remoteAddr string, want int) {
			t.Helper()
			response := httptest.NewRecorder()
			server.CharacterSummaryHandler(response, newSummaryTestRequest(remoteAddr))
			if response.Code != want {
				t.Fatalf("status = %d, want %d", response.Code, want)
			}
			if want == http.StatusTooManyRequests && response.Header().Get("Retry-After") != "1" {
				t.Fatal("rate-limited response is missing Retry-After")
			}
		}

		for i := range characterSummarySourceBurst {
			send(fmt.Sprintf("192.0.2.1:%d", 40000+i), http.StatusUnauthorized)
		}
		send("192.0.2.1:45000", http.StatusTooManyRequests)
		for i := range characterSummaryGlobalBurst - characterSummarySourceBurst {
			send(fmt.Sprintf("192.0.2.%d:45000", i+2), http.StatusUnauthorized)
		}
		send("192.0.2.200:45000", http.StatusTooManyRequests)
		if calls != characterSummaryGlobalBurst {
			t.Fatalf("authorization calls = %d, want %d", calls, characterSummaryGlobalBurst)
		}

		time.Sleep(time.Second / characterSummarySourceRate)
		send("192.0.2.1:45000", http.StatusUnauthorized)
		if calls != characterSummaryGlobalBurst+1 {
			t.Fatalf("authorization calls after refill = %d", calls)
		}
	})
}

func TestCharacterSummaryCapsConcurrentLookupsAndReleasesTheirSlots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		started := make(chan struct{}, characterSummaryMaxLookups)
		done := make(chan int, characterSummaryMaxLookups)
		server := &Server{CharacterAuthorizer: summaryTestAuthorizer(func(ctx context.Context, _, _ string) error {
			if calls.Add(1) <= characterSummaryMaxLookups {
				started <- struct{}{}
				<-ctx.Done()
				return ctx.Err()
			}
			return errors.New("unauthorized")
		})}

		cancellable, cancel := context.WithCancel(t.Context())
		defer cancel()
		for i := range characterSummaryMaxLookups {
			go func() {
				request := newSummaryTestRequest("192.0.2.1:45000")
				if i == 0 {
					request = request.WithContext(cancellable)
				}
				recorder := httptest.NewRecorder()
				server.CharacterSummaryHandler(recorder, request)
				done <- recorder.Code
			}()
		}
		for range characterSummaryMaxLookups {
			<-started
		}

		recorder := httptest.NewRecorder()
		server.CharacterSummaryHandler(recorder, newSummaryTestRequest("192.0.2.2:45000"))
		if recorder.Code != http.StatusServiceUnavailable || recorder.Header().Get("Retry-After") != "1" ||
			calls.Load() != characterSummaryMaxLookups {
			t.Fatalf("lookup saturation = status %d, %d calls", recorder.Code, calls.Load())
		}

		cancel()
		if got := <-done; got != http.StatusUnauthorized {
			t.Fatalf("canceled lookup returned %d", got)
		}
		recorder = httptest.NewRecorder()
		server.CharacterSummaryHandler(recorder, newSummaryTestRequest("192.0.2.2:45000"))
		if recorder.Code != http.StatusUnauthorized || calls.Load() != characterSummaryMaxLookups+1 {
			t.Fatalf("lookup after cancellation = status %d, %d calls", recorder.Code, calls.Load())
		}

		time.Sleep(characterSummaryLookupTimeout)
		for range characterSummaryMaxLookups - 1 {
			if got := <-done; got != http.StatusUnauthorized {
				t.Fatalf("timed-out lookup returned %d", got)
			}
		}
		if server.characterSummaryLimits.inFlight != 0 {
			t.Fatal("completed lookups did not release every concurrency slot")
		}
	})
}

func TestCharacterSummarySourceTrustsOnlyConfiguredProxyIPs(t *testing.T) {
	server := &Server{}
	if err := server.ConfigureCharacterSummaryTrustedProxies("127.0.0.1, ::1"); err != nil {
		t.Fatal(err)
	}
	if err := server.ConfigureCharacterSummaryTrustedProxies("127.0.0.1,invalid"); err == nil {
		t.Fatal("invalid proxy address was accepted")
	}
	for _, test := range []struct {
		name, peer string
		forwarded  []string
		want       string
	}{
		{"untrusted direct client", "192.0.2.1:45000", []string{"192.0.2.9"}, "192.0.2.1"},
		{"trusted proxy", "127.0.0.1:45000", []string{"192.0.2.9"}, "192.0.2.9"},
		{"trusted IPv6 proxy", "[::1]:45000", []string{"2001:db8::9"}, "2001:db8::9"},
		{"mapped client address", "127.0.0.1:45000", []string{"::ffff:192.0.2.9"}, "192.0.2.9"},
		{"multiple values", "127.0.0.1:45000", []string{"192.0.2.1", "192.0.2.9"}, "127.0.0.1"},
		{"forwarded chain", "127.0.0.1:45000", []string{"192.0.2.1, 192.0.2.9"}, "127.0.0.1"},
		{"missing forwarded address", "127.0.0.1:45000", nil, "127.0.0.1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := newSummaryTestRequest(test.peer)
			for _, value := range test.forwarded {
				request.Header.Add("X-Forwarded-For", value)
			}
			if source := server.characterSummarySource(request); source != netip.MustParseAddr(test.want) {
				t.Fatalf("source = %s, want %s", source, test.want)
			}
		})
	}
}

func TestCharacterSummaryBoundsAndExpiresSourceEntries(t *testing.T) {
	now := time.Now()
	limiter := characterSummaryLimiter{sources: make(map[netip.Addr]characterSummaryBucket)}
	for i := range characterSummaryMaxSources {
		limiter.sources[netip.AddrFrom4([4]byte{198, 18, byte(i >> 8), byte(i)})] = characterSummaryBucket{updatedAt: now}
	}
	source := netip.MustParseAddr("192.0.2.1")
	if status := limiter.acquire(now, source); status != http.StatusTooManyRequests || len(limiter.sources) != characterSummaryMaxSources {
		t.Fatalf("full source table returned %d with %d entries", status, len(limiter.sources))
	}
	if status := limiter.acquire(now.Add(characterSummarySourceIdleTime), source); status != http.StatusOK || len(limiter.sources) != 1 {
		t.Fatalf("idle source table returned %d with %d entries", status, len(limiter.sources))
	}
	limiter.release()
}
