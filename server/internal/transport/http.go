package transport

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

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
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	playerID := r.URL.Query().Get("playerId")
	if playerID == "" {
		http.Error(w, "missing playerId", http.StatusBadRequest)
		return
	}
	if s.CharacterAuthorizer == nil {
		http.Error(w, "character authorization unavailable", http.StatusServiceUnavailable)
		return
	}
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	parts := strings.SplitN(authorization, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := s.CharacterAuthorizer.AuthorizeCharacter(r.Context(), playerID, strings.TrimSpace(parts[1])); err != nil {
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
