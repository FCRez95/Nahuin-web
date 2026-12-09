package transport

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func WorldBundleHandler(
	projectionJSON []byte,
	revision string,
) http.HandlerFunc {
	projection := append([]byte(nil), projectionJSON...)
	etag := `"` + revision + `"`

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("ETag", etag)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(projection)
	}
}

func (s *Server) HealthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) DeliveryMetricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.deliveryMetricsSnapshot()); err != nil {
		log.Printf("failed to encode delivery metrics response: %v", err)
	}
}

func (s *Server) DevPlayerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !s.beginMutation() {
		http.Error(w, "server is shutting down", http.StatusServiceUnavailable)
		return
	}
	defer s.endMutation()

	player := world.BuildDevPlayer()
	s.State.AddOrUpdatePlayer(player)

	response := protocol.DevPlayerResponse{
		PlayerID:       player.PlayerID,
		Name:           player.Name,
		ZoneID:         player.ZoneID,
		Position:       player.Position,
		Stats:          player.Stats,
		CharacterLevel: player.CharacterLevel,
		Equipment:      player.Equipment,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("failed to encode dev player response: %v", err)
	}
}

func (s *Server) CharacterSummaryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	playerID := parseCharacterSummaryPlayerID(r.URL.RawQuery)
	if playerID == "" {
		http.Error(w, "invalid playerId", http.StatusBadRequest)
		return
	}
	if s.CharacterAuthorizer == nil {
		http.Error(w, "character authorization unavailable", http.StatusServiceUnavailable)
		return
	}
	token := parseCharacterSummaryBearer(r.Header)
	if token == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if status := s.characterSummaryLimits.acquire(time.Now(), s.characterSummarySource(r)); status != http.StatusOK {
		w.Header().Set("Retry-After", "1")
		http.Error(w, http.StatusText(status), status)
		return
	}
	if err := s.authorizeCharacterSummary(r.Context(), playerID, token); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	player, ok := s.State.PlayerCopy(playerID)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	response, err := protocol.BuildCharacterSummaryResponse(s.Content, &player)
	if err != nil {
		log.Printf("failed to build character summary response: %v", err)
		http.Error(w, "character summary unavailable", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode character summary response: %v", err)
	}
}

func (s *Server) authorizeCharacterSummary(ctx context.Context, playerID, token string) error {
	defer s.characterSummaryLimits.release()
	lookupCtx, cancel := context.WithTimeout(ctx, characterSummaryLookupTimeout)
	defer cancel()
	if err := s.CharacterAuthorizer.AuthorizeCharacter(lookupCtx, playerID, token); err != nil {
		return err
	}
	return lookupCtx.Err()
}
