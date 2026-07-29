package transport

import (
	"errors"
	"time"

	"github.com/coder/websocket"
)

var ErrGlobalDeliveryPressure = errors.New(
	"global delivery pressure terminalized oldest connection",
)

type globalPressureCandidate struct {
	client   *Client
	snapshot clientObligationSnapshot
}

func (s *Server) relieveGlobalDeliveryPressure() bool {
	if s == nil {
		return false
	}
	s.deliveryMetrics.globalPressureEvents.Add(1)

	candidate, ok := s.oldestGlobalPressureCandidate()
	if !ok {
		return false
	}
	client := candidate.client

	s.clientsMu.RLock()
	_, registered := s.clients[client]
	bootstrap := client.bootstrapOutbox
	s.clientsMu.RUnlock()
	if !registered {
		return true
	}
	client.deliveryMu.Lock()
	active := client.outbox
	client.deliveryMu.Unlock()

	now := time.Now()
	reclaimed := reclaimResult{}
	if active != nil {
		result := active.ReclaimEphemeral(now, true)
		reclaimed.Entries += result.Entries
		reclaimed.Bytes += result.Bytes
		reclaimed.ReclaimedEntries += result.ReclaimedEntries
	}
	if bootstrap != nil && bootstrap != active {
		result := bootstrap.ReclaimEphemeral(now, true)
		reclaimed.Entries += result.Entries
		reclaimed.Bytes += result.Bytes
		reclaimed.ReclaimedEntries += result.ReclaimedEntries
	}
	if reclaimed.Entries > 0 {
		s.deliveryMetrics.ephemeralGloballyReclaimed.Add(
			uint64(reclaimed.ReclaimedEntries),
		)
		return true
	}

	s.clientsMu.RLock()
	_, registered = s.clients[client]
	s.clientsMu.RUnlock()
	if !registered || client.obligationSnapshot().entries == 0 {
		return true
	}

	terminalized := client.AbortDelivery(
		errors.Join(
			ErrOutboxAborted,
			ErrGlobalDeliveryPressure,
		),
		websocket.StatusPolicyViolation,
		clientTooSlowCloseReason,
	)
	s.stopClientReader(client)
	s.invalidateClientRoute(client)
	if terminalized {
		s.deliveryMetrics.globalPressureTerminalized.Add(1)
	}
	return true
}

func (s *Server) oldestGlobalPressureCandidate() (
	globalPressureCandidate,
	bool,
) {
	clients := s.registeredClientsSnapshot()
	var selected globalPressureCandidate
	var selectedOldest time.Time
	for _, client := range clients {
		snapshot := client.obligationSnapshot()
		oldest := snapshot.oldest()
		if snapshot.entries <= 0 || oldest.IsZero() {
			continue
		}
		if selected.client == nil ||
			oldest.Before(selectedOldest) ||
			(oldest.Equal(selectedOldest) &&
				snapshot.registration <
					selected.snapshot.registration) {
			selected = globalPressureCandidate{
				client:   client,
				snapshot: snapshot,
			}
			selectedOldest = oldest
		}
	}
	return selected, selected.client != nil
}
