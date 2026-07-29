package transport

import (
	"encoding/json"
	"log"
	"net/http"

	"nahuin/server/internal/persistence"
	"nahuin/server/internal/protocol"

	"github.com/coder/websocket"
)

func (s *Server) PersistenceMetricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	metrics := persistence.RuntimePersistenceMetrics{}
	if s.PersistenceCoordinator != nil {
		metrics = s.PersistenceCoordinator.MetricsSnapshot()
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		log.Printf("failed to encode persistence metrics response: %v", err)
	}
}

func (s *Server) HandleOnlinePersistenceConflict(
	event persistence.OnlinePersistenceConflictEvent,
) {
	s.routePublicationMu.RLock()
	s.clientsMu.Lock()
	client := s.playerClients[event.PlayerID]
	if client == nil || client.PersistenceTicket != event.Ticket {
		s.clientsMu.Unlock()
		s.routePublicationMu.RUnlock()
		return
	}
	delete(s.playerClients, event.PlayerID)
	bootstrapOutbox := invalidateClientRouteLocked(client)
	clearClientPersistenceBinding(client)
	s.clientsMu.Unlock()
	s.unregisterAllInterestRoutes(client)
	releaseBootstrapOutbox(bootstrapOutbox)
	s.broadcastJSONToZoneAlreadyHeld(
		event.ZoneID,
		protocol.BuildPlayerLeftMessage(event.Removal),
	)
	s.routePublicationMu.RUnlock()

	_ = s.EnqueueJSON(client, protocol.Message{
		Type: "persistence_conflict",
		Payload: json.RawMessage(
			`{"reason":"character persistence is unavailable; retry later"}`,
		),
	})
	client.RequestGracefulClose(
		websocket.StatusInternalError,
		"character persistence conflict",
	)
	s.stopClientReader(client)
}
