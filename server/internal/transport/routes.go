package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	"nahuin/server/internal/protocol"

	"github.com/coder/websocket"
)

type clientRouteState uint8

const (
	clientRouteInactive clientRouteState = iota
	clientRouteBootstrapping
	clientRouteActive
)

var (
	ErrClientRouteUnavailable = errors.New("client route unavailable")
	ErrClientRouteStale       = errors.New("client route generation is stale")
	ErrClientRouteExhausted   = errors.New("client route generation exhausted")
)

type clientRouteSnapshot struct {
	state                clientRouteState
	zoneID               string
	playerID             string
	suspensionGeneration uint64
}

func (s *Server) beginClientRouteBootstrap(
	client *Client,
	zoneID string,
) (uint64, bool) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil || zoneID == "" {
		return 0, false
	}
	if _, registered := s.clients[client]; !registered ||
		client.PlayerID == "" ||
		client.routeState != clientRouteInactive ||
		len(client.bootstrapFrames) != 0 ||
		!advanceClientRouteGenerationLocked(client) {
		return 0, false
	}
	client.routeState = clientRouteBootstrapping
	client.routeZoneID = zoneID
	client.bootstrapBytes = 0
	return client.routeGeneration, true
}

func (s *Server) suspendClientRoute(
	client *Client,
) (clientRouteSnapshot, bool) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil {
		return clientRouteSnapshot{}, false
	}
	if _, registered := s.clients[client]; !registered ||
		client.PlayerID == "" ||
		client.routeState != clientRouteActive ||
		!advanceClientRouteGenerationLocked(client) {
		return clientRouteSnapshot{}, false
	}
	route := clientRouteSnapshot{
		state:                clientRouteActive,
		zoneID:               client.routeZoneID,
		playerID:             client.PlayerID,
		suspensionGeneration: client.routeGeneration,
	}
	client.routeState = clientRouteInactive
	client.routeZoneID = ""
	return route, true
}

func (s *Server) restoreClientRoute(
	client *Client,
	route clientRouteSnapshot,
) bool {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil {
		return false
	}
	if _, registered := s.clients[client]; !registered ||
		client.PlayerID != route.playerID ||
		client.routeState != clientRouteInactive ||
		client.routeGeneration != route.suspensionGeneration ||
		len(client.bootstrapFrames) != 0 {
		return false
	}
	client.routeState = route.state
	client.routeZoneID = route.zoneID
	return true
}

func (s *Server) admitSnapshotDrainBootstrapAndActivate(
	client *Client,
	generation uint64,
	snapshot protocol.WorldSnapshotMessage,
) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		s.terminalizeClientRoute(
			client,
			fmt.Errorf("encode world snapshot: %w", err),
		)
		return err
	}
	if err := s.enqueueEncoded(client, payload); err != nil {
		return err
	}

	s.routePublicationMu.Lock()
	defer s.routePublicationMu.Unlock()

	s.clientsMu.Lock()
	if !clientRouteMatchesLocked(
		s,
		client,
		generation,
		clientRouteBootstrapping,
	) {
		s.clientsMu.Unlock()
		err := ErrClientRouteStale
		s.terminalizeClientRoute(client, err)
		return err
	}
	frames := client.bootstrapFrames
	client.bootstrapFrames = nil
	client.bootstrapBytes = 0
	s.clientsMu.Unlock()

	for index, frame := range frames {
		client.deliveryMu.Lock()
		outbox := client.outbox
		client.deliveryMu.Unlock()
		if outbox == nil {
			releaseReservedFrames(frames[index:])
			err := ErrClientDeliveryNotInitialized
			s.terminalizeClientRoute(client, err)
			return err
		}
		if err := outbox.TryEnqueueReserved(frame); err != nil {
			releaseReservedFrames(frames[index:])
			client.AbortDelivery(
				err,
				websocket.StatusInternalError,
				deliveryFailedCloseReason,
			)
			s.stopClientReader(client)
			s.invalidateClientRoute(client)
			return err
		}
	}

	s.clientsMu.Lock()
	valid := clientRouteMatchesLocked(
		s,
		client,
		generation,
		clientRouteBootstrapping,
	) && len(client.bootstrapFrames) == 0
	if valid {
		client.routeState = clientRouteActive
		s.clientsMu.Unlock()
		return nil
	}
	s.clientsMu.Unlock()
	s.terminalizeClientRoute(client, ErrClientRouteStale)
	return ErrClientRouteStale
}

func clientRouteMatchesLocked(
	server *Server,
	client *Client,
	generation uint64,
	state clientRouteState,
) bool {
	if client == nil {
		return false
	}
	_, registered := server.clients[client]
	return registered &&
		client.PlayerID != "" &&
		client.routeState == state &&
		client.routeGeneration == generation &&
		client.routeZoneID != ""
}

func (s *Server) invalidateClientRoute(client *Client) {
	s.clientsMu.Lock()
	frames := invalidateClientRouteLocked(client)
	s.clientsMu.Unlock()
	releaseReservedFrames(frames)
}

func invalidateClientRouteLocked(client *Client) []reservedFrame {
	if client == nil {
		return nil
	}
	_ = advanceClientRouteGenerationLocked(client)
	client.routeState = clientRouteInactive
	client.routeZoneID = ""
	frames := client.bootstrapFrames
	client.bootstrapFrames = nil
	client.bootstrapBytes = 0
	return frames
}

func advanceClientRouteGenerationLocked(client *Client) bool {
	if client.routeGeneration == math.MaxUint64 {
		return false
	}
	client.routeGeneration++
	return true
}

func releaseReservedFrames(frames []reservedFrame) {
	for _, frame := range frames {
		releaseReservedFrame(frame)
	}
}

func (s *Server) terminalizeClientRoute(client *Client, cause error) {
	if client == nil {
		return
	}
	s.invalidateClientRoute(client)
	s.stopClientReader(client)
	client.AbortDelivery(
		cause,
		websocket.StatusInternalError,
		deliveryFailedCloseReason,
	)
}

func (s *Server) broadcastJSONAlreadyHeld(message any) {
	s.publishGameplayJSONAlreadyHeld(
		message,
		"broadcast",
		func(*Client) bool { return true },
	)
}

func (s *Server) broadcastJSONToZoneAlreadyHeld(zoneID string, message any) {
	s.broadcastJSONToZoneExceptAlreadyHeld(zoneID, "", message)
}

func (s *Server) broadcastJSONToZoneExceptAlreadyHeld(
	zoneID string,
	excludedPlayerID string,
	message any,
) {
	s.publishGameplayJSONAlreadyHeld(
		message,
		"zone broadcast",
		func(client *Client) bool {
			return client.routeZoneID == zoneID &&
				(excludedPlayerID == "" || client.PlayerID != excludedPlayerID)
		},
	)
}

func (s *Server) enqueueJSONToPlayerAlreadyHeld(playerID string, message any) {
	s.publishGameplayJSONAlreadyHeld(
		message,
		"player delivery",
		func(client *Client) bool {
			return client.PlayerID == playerID
		},
	)
}

func (s *Server) publishGameplayJSONAlreadyHeld(
	message any,
	logDescription string,
	match func(*Client) bool,
) {
	payload, err := json.Marshal(message)
	if err != nil {
		log.Printf("%s encode error: %v", logDescription, err)
		return
	}

	admittedAt := time.Now()
	activeClients := make([]*Client, 0)
	type failedBootstrap struct {
		client *Client
		err    error
	}
	failures := make([]failedBootstrap, 0)

	s.clientsMu.Lock()
	for client := range s.clients {
		if !match(client) {
			continue
		}
		switch client.routeState {
		case clientRouteActive:
			activeClients = append(activeClients, client)
		case clientRouteBootstrapping:
			s.deliveryMetrics.recordEnqueueAttempt()
			frame, reserveErr := client.reserveFreshFrame(payload, admittedAt)
			if reserveErr != nil {
				s.deliveryMetrics.recordEnqueueResult(reserveErr)
				failures = append(failures, failedBootstrap{
					client: client,
					err:    reserveErr,
				})
				continue
			}
			client.bootstrapFrames = append(client.bootstrapFrames, frame)
			client.bootstrapBytes += len(payload)
			s.deliveryMetrics.recordEnqueueResult(nil)
		}
	}
	s.clientsMu.Unlock()

	for _, client := range activeClients {
		if err := s.enqueueEncoded(client, payload); err != nil {
			log.Printf("%s enqueue rejected: %v", logDescription, err)
		}
	}
	for _, failure := range failures {
		err := errors.Join(ErrOutboxAborted, failure.err)
		failure.client.AbortDelivery(
			err,
			websocket.StatusPolicyViolation,
			clientTooSlowCloseReason,
		)
		s.stopClientReader(failure.client)
		s.invalidateClientRoute(failure.client)
		log.Printf("%s bootstrap admission rejected: %v", logDescription, err)
	}
}
