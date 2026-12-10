package transport

import (
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	characterSummaryMaxQueryBytes         = 1024
	characterSummaryMaxAuthorizationBytes = 8 * 1024
	characterSummaryLookupTimeout         = 5 * time.Second
	characterSummarySourceRate            = 4
	characterSummarySourceBurst           = 8
	characterSummaryGlobalRate            = 20
	characterSummaryGlobalBurst           = 20
	characterSummaryMaxLookups            = 8
	characterSummaryMaxSources            = 4096
	characterSummarySourceIdleTime        = time.Minute
)

var (
	characterSummaryUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	characterSummaryJWT  = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
)

func parseCharacterSummaryPlayerID(rawQuery string) string {
	if len(rawQuery) > characterSummaryMaxQueryBytes {
		return ""
	}
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return ""
	}
	ids := query["playerId"]
	if len(ids) != 1 || !characterSummaryUUID.MatchString(ids[0]) {
		return ""
	}
	return strings.ToLower(ids[0])
}

func parseCharacterSummaryBearer(headers http.Header) string {
	values := headers.Values("Authorization")
	if len(values) != 1 || len(values[0]) > characterSummaryMaxAuthorizationBytes {
		return ""
	}
	scheme, token, found := strings.Cut(strings.TrimSpace(values[0]), " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, "Bearer") || !characterSummaryJWT.MatchString(token) {
		return ""
	}
	return token
}

// ConfigureCharacterSummaryTrustedProxies sets the exact proxy IPs at startup.
func (s *Server) ConfigureCharacterSummaryTrustedProxies(raw string) error {
	proxies := make(map[netip.Addr]struct{})
	if strings.TrimSpace(raw) != "" {
		for value := range strings.SplitSeq(raw, ",") {
			addr, err := netip.ParseAddr(strings.TrimSpace(value))
			if err != nil || addr.Zone() != "" || addr.IsUnspecified() {
				return errors.New("expected a comma-separated list of proxy IP addresses")
			}
			proxies[addr.Unmap()] = struct{}{}
		}
	}
	s.characterSummaryTrustedProxies = proxies
	return nil
}

func (s *Server) characterSummarySource(r *http.Request) netip.Addr {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	addr := peer.Addr().WithZone("").Unmap()
	if _, trusted := s.characterSummaryTrustedProxies[addr]; !trusted {
		return addr
	}
	forwarded := r.Header.Values("X-Forwarded-For")
	if len(forwarded) == 1 && len(forwarded[0]) <= 64 {
		client, err := netip.ParseAddr(strings.TrimSpace(forwarded[0]))
		if err == nil && client.Zone() == "" {
			return client.Unmap()
		}
	}
	return addr
}

type characterSummaryBucket struct {
	updatedAt time.Time
	tokens    float64
}

func (bucket *characterSummaryBucket) take(now time.Time, rate, burst float64) bool {
	if bucket.updatedAt.IsZero() {
		bucket.tokens = burst
		bucket.updatedAt = now
	} else if now.After(bucket.updatedAt) {
		bucket.tokens = min(burst, bucket.tokens+now.Sub(bucket.updatedAt).Seconds()*rate)
		bucket.updatedAt = now
	}
	if bucket.tokens < 1 {
		return false
	}
	bucket.tokens--
	return true
}

type characterSummaryLimiter struct {
	mu        sync.Mutex
	global    characterSummaryBucket
	sources   map[netip.Addr]characterSummaryBucket
	nextPrune time.Time
	inFlight  int
}

func (limiter *characterSummaryLimiter) acquire(now time.Time, source netip.Addr) int {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	if limiter.inFlight >= characterSummaryMaxLookups {
		return http.StatusServiceUnavailable
	}
	global := limiter.global
	if !global.take(now, characterSummaryGlobalRate, characterSummaryGlobalBurst) {
		return http.StatusTooManyRequests
	}
	if !now.Before(limiter.nextPrune) {
		for addr, bucket := range limiter.sources {
			if now.Sub(bucket.updatedAt) >= characterSummarySourceIdleTime {
				delete(limiter.sources, addr)
			}
		}
		limiter.nextPrune = now.Add(characterSummarySourceIdleTime)
	}
	bucket, known := limiter.sources[source]
	if !known && len(limiter.sources) >= characterSummaryMaxSources {
		return http.StatusTooManyRequests
	}
	if !bucket.take(now, characterSummarySourceRate, characterSummarySourceBurst) {
		return http.StatusTooManyRequests
	}
	if limiter.sources == nil {
		limiter.sources = make(map[netip.Addr]characterSummaryBucket)
	}
	limiter.sources[source] = bucket
	limiter.global = global
	limiter.inFlight++
	return http.StatusOK
}

func (limiter *characterSummaryLimiter) release() {
	limiter.mu.Lock()
	limiter.inFlight--
	limiter.mu.Unlock()
}
