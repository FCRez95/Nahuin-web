package transport

import (
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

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

type deliveryRouteContext struct {
	state      clientRouteState
	generation uint64
	zoneID     string
	playerID   string
}

type semanticDeliveryRecipient struct {
	client *Client
	target *outbox
	route  deliveryRouteContext
}

func (s *Server) beginClientRouteBootstrap(
	client *Client,
	zoneID string,
) (uint64, bool) {
	if client == nil {
		return 0, false
	}
	client.deliveryMu.Lock()
	activeOutbox := client.outbox
	client.deliveryMu.Unlock()
	if activeOutbox == nil {
		return 0, false
	}
	bootstrapOutbox, err := newSemanticOutbox(
		activeOutbox.limits,
		activeOutbox.semantic,
	)
	if err != nil {
		return 0, false
	}
	bootstrapOutbox.owner = client

	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if zoneID == "" {
		return 0, false
	}
	if _, registered := s.clients[client]; !registered ||
		client.PlayerID == "" ||
		client.routeState != clientRouteInactive ||
		client.bootstrapOutbox != nil ||
		!advanceClientRouteGenerationLocked(client) {
		return 0, false
	}
	client.routeState = clientRouteBootstrapping
	client.routeZoneID = zoneID
	client.bootstrapOutbox = bootstrapOutbox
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
	s.unregisterInterestRoute(viewerKey{
		Client:          client,
		RouteGeneration: route.suspensionGeneration - 1,
	})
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
		client.bootstrapOutbox != nil {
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
	prepared, err := prepareDelivery(
		snapshot,
		deliveryIntentDefault,
		s.deliveryConfig,
	)
	if err != nil {
		s.terminalizeClientRoute(
			client,
			fmt.Errorf("prepare world snapshot: %w", err),
		)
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
	route := deliveryRouteContext{
		state:      client.routeState,
		generation: client.routeGeneration,
		zoneID:     client.routeZoneID,
		playerID:   client.PlayerID,
	}
	bootstrapOutbox := client.bootstrapOutbox
	s.clientsMu.Unlock()

	client.deliveryMu.Lock()
	activeOutbox := client.outbox
	client.deliveryMu.Unlock()
	if activeOutbox == nil || bootstrapOutbox == nil {
		err := ErrClientDeliveryNotInitialized
		s.terminalizeClientRoute(client, err)
		return err
	}

	activeOutbox.PurgeReplaceableOutside(deliveryScope{
		RouteGeneration: generation,
		ZoneID:          route.zoneID,
	})
	if err := s.admitPreparedToOutbox(
		client,
		activeOutbox,
		prepared,
		route,
		time.Now(),
	); err != nil {
		s.terminalizeClientRoute(client, err)
		return err
	}

	s.clientsMu.Lock()
	valid := clientRouteMatchesLocked(
		s,
		client,
		generation,
		clientRouteBootstrapping,
	) && client.bootstrapOutbox == bootstrapOutbox
	if !valid {
		s.clientsMu.Unlock()
		s.terminalizeClientRoute(client, ErrClientRouteStale)
		return ErrClientRouteStale
	}
	client.bootstrapOutbox = nil
	s.clientsMu.Unlock()

	candidates, err := bootstrapOutbox.DrainForTransfer(generation)
	if err != nil {
		s.terminalizeClientRoute(client, err)
		return err
	}
	if _, err := activeOutbox.TryAdmitBatch(candidates); err != nil {
		s.terminalizeClientRoute(client, err)
		return err
	}

	s.clientsMu.Lock()
	valid = clientRouteMatchesLocked(
		s,
		client,
		generation,
		clientRouteBootstrapping,
	) && client.bootstrapOutbox == nil
	if valid {
		client.routeState = clientRouteActive
	}
	s.clientsMu.Unlock()
	if !valid {
		s.terminalizeClientRoute(client, ErrClientRouteStale)
		return ErrClientRouteStale
	}
	activeOutbox.FinalizeRouteBarrier(generation)
	return nil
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
	bootstrapOutbox := invalidateClientRouteLocked(client)
	s.clientsMu.Unlock()
	s.unregisterAllInterestRoutes(client)
	releaseBootstrapOutbox(bootstrapOutbox)
}

func invalidateClientRouteLocked(client *Client) *outbox {
	if client == nil {
		return nil
	}
	_ = advanceClientRouteGenerationLocked(client)
	client.routeState = clientRouteInactive
	client.routeZoneID = ""
	bootstrapOutbox := client.bootstrapOutbox
	client.bootstrapOutbox = nil
	return bootstrapOutbox
}

func advanceClientRouteGenerationLocked(client *Client) bool {
	if client.routeGeneration == math.MaxUint64 {
		return false
	}
	client.routeGeneration++
	return true
}

func releaseBootstrapOutbox(bootstrapOutbox *outbox) {
	if bootstrapOutbox != nil {
		bootstrapOutbox.Abort(ErrClientRouteUnavailable)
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
		deliveryIntentDefault,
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
	if world.IsOnlinePlayerZone(zoneID) &&
		s.interestCoverageComplete(zoneID) {
		if anchors, ok := presentationAnchors(message); ok {
			s.publishAnchoredPresentationAlreadyHeld(
				zoneID,
				message,
				anchors,
			)
			return
		}
	}
	if world.IsOnlinePlayerZone(zoneID) &&
		s.interestCoverageComplete(zoneID) &&
		s.publishDynamicInterestMessageAlreadyHeld(zoneID, message) {
		return
	}
	s.publishGameplayJSONAlreadyHeld(
		message,
		deliveryIntentDefault,
		"zone broadcast",
		func(client *Client) bool {
			return client.routeZoneID == zoneID &&
				(excludedPlayerID == "" || client.PlayerID != excludedPlayerID)
		},
	)
}

func (s *Server) publishDynamicInterestMessageAlreadyHeld(
	zoneID string,
	message any,
) bool {
	switch typed := message.(type) {
	case protocol.PublicPlayerStateMessage:
		s.reconcileCurrentEntityAlreadyHeld(
			zoneID,
			world.SpatialEntityPlayer,
			typed.Payload.PlayerID,
		)
	case protocol.PlayerStateMessage:
		s.reconcileCurrentEntityAlreadyHeld(
			zoneID,
			world.SpatialEntityPlayer,
			typed.Payload.PlayerID,
		)
	case protocol.PlayerLeftMessage:
		s.reconcileEntityRemovalAlreadyHeld(
			visibleEntityKey{
				ZoneID: zoneID,
				Kind:   deliveryPublicPlayer,
				ID:     typed.Payload.PlayerID,
			},
			typed.Payload.Revision,
			typed,
		)
	case protocol.MonsterRemovedMessage:
		s.reconcileEntityRemovalAlreadyHeld(
			visibleEntityKey{
				ZoneID: zoneID,
				Kind:   deliveryMonster,
				ID:     typed.Payload.MonsterID,
			},
			typed.Payload.Revision,
			typed,
		)
	case protocol.LootContainerSpawnedMessage:
		s.reconcileCurrentEntityAlreadyHeld(
			zoneID,
			world.SpatialEntityLoot,
			typed.Payload.ContainerID,
		)
	case protocol.LootContainerUpdatedMessage:
		s.reconcileCurrentEntityAlreadyHeld(
			zoneID,
			world.SpatialEntityLoot,
			typed.Payload.ContainerID,
		)
	case protocol.LootContainerRemovedMessage:
		s.reconcileEntityRemovalAlreadyHeld(
			visibleEntityKey{
				ZoneID: zoneID,
				Kind:   deliveryLoot,
				ID:     typed.Payload.ContainerID,
			},
			typed.Payload.Revision,
			typed,
		)
	default:
		return false
	}
	return true
}

func (s *Server) reconcileCurrentEntityAlreadyHeld(
	zoneID string,
	kind world.SpatialEntityKind,
	entityID string,
) {
	entity, ok := s.State.CurrentSpatialEntity(zoneID, kind, entityID)
	if ok {
		s.reconcileEntityUpsertAlreadyHeld(entity)
	}
}

func (s *Server) enqueueJSONToPlayerAlreadyHeld(playerID string, message any) {
	s.publishGameplayJSONAlreadyHeld(
		message,
		deliveryIntentDefault,
		"player delivery",
		func(client *Client) bool {
			return client.PlayerID == playerID
		},
	)
}

func (s *Server) publishGameplayJSONAlreadyHeld(
	message any,
	intent deliveryIntent,
	logDescription string,
	match func(*Client) bool,
) {
	prepared, err := prepareDelivery(
		message,
		intent,
		s.deliveryConfig,
	)
	if err != nil {
		log.Printf("%s preparation error: %v", logDescription, err)
		return
	}

	admittedAt := time.Now()
	recipients := make([]semanticDeliveryRecipient, 0)

	s.clientsMu.Lock()
	for client := range s.clients {
		if !match(client) {
			continue
		}
		switch client.routeState {
		case clientRouteActive:
			recipients = append(recipients, semanticDeliveryRecipient{
				client: client,
				target: client.outbox,
				route: deliveryRouteContext{
					state:      client.routeState,
					generation: client.routeGeneration,
					zoneID:     client.routeZoneID,
					playerID:   client.PlayerID,
				},
			})
		case clientRouteBootstrapping:
			recipients = append(recipients, semanticDeliveryRecipient{
				client: client,
				target: client.bootstrapOutbox,
				route: deliveryRouteContext{
					state:      client.routeState,
					generation: client.routeGeneration,
					zoneID:     client.routeZoneID,
					playerID:   client.PlayerID,
				},
			})
		}
	}
	s.clientsMu.Unlock()

	for _, recipient := range recipients {
		s.deliveryMetrics.recordEnqueueAttempt()
		err := s.admitPreparedToOutbox(
			recipient.client,
			recipient.target,
			prepared,
			recipient.route,
			admittedAt,
		)
		s.deliveryMetrics.recordEnqueueResult(err)
		if err != nil {
			log.Printf("%s enqueue rejected: %v", logDescription, err)
			s.terminalizeDeliveryAdmission(recipient.client, err)
		}
	}
}

func (s *Server) admitPreparedToOutbox(
	client *Client,
	target *outbox,
	prepared preparedDelivery,
	route deliveryRouteContext,
	admittedAt time.Time,
) error {
	if client == nil || target == nil {
		return ErrClientDeliveryNotInitialized
	}
	candidates, err := deliveryCandidatesForRoute(
		prepared,
		route,
		admittedAt,
	)
	if err != nil {
		return err
	}
	remaining := candidates
	maxPressureAttempts := len(s.registeredClientsSnapshot())*2 + 2
	for pressureAttempts := 0; ; {
		results, admitErr := target.TryAdmitBatch(remaining)
		remaining = remaining[len(results):]
		if !isGlobalDeliveryLimit(admitErr) {
			return admitErr
		}
		if prepared.Class == deliveryEphemeral {
			s.deliveryMetrics.ephemeralIncomingDropped.Add(
				uint64(len(remaining)),
			)
			return nil
		}
		if pressureAttempts >= maxPressureAttempts ||
			!s.relieveGlobalDeliveryPressure() {
			return admitErr
		}
		pressureAttempts++
	}
}

func deliveryCandidatesForRoute(
	prepared preparedDelivery,
	route deliveryRouteContext,
	admittedAt time.Time,
) ([]deliveryCandidate, error) {
	candidates := make(
		[]deliveryCandidate,
		0,
		len(prepared.Projections),
	)
	routeScope := deliveryScope{
		RouteGeneration: route.generation,
		ZoneID:          route.zoneID,
	}
	for index := range prepared.Projections {
		projection := prepared.Projections[index]
		candidate := deliveryCandidate{
			Class:          prepared.Class,
			Revision:       projection.Revision,
			Projection:     projection,
			FirstPendingAt: admittedAt,
			RouteBarrier:   route.generation,
			Lifecycle:      prepared.Lifecycle,
			Snapshot:       prepared.Snapshot,
		}
		if prepared.TTL > 0 {
			candidate.ExpiresAt = admittedAt.Add(prepared.TTL)
		}

		var key *deliveryKey
		switch projection.EntityKind {
		case deliveryCharacterSummary:
			if route.playerID == "" {
				return nil, preparationError(
					"character refresh has no bound player",
				)
			}
			privateKey := deliveryKey{
				Scope: deliveryScope{Private: true},
				Kind:  deliveryCharacterSummary,
				ID:    route.playerID,
			}
			key = &privateKey
		case "":
			if prepared.Class == deliveryEphemeral {
				ephemeralKey := deliveryKey{Scope: routeScope}
				key = &ephemeralKey
			}
		default:
			if projection.ZoneID != route.zoneID ||
				route.zoneID == "" ||
				route.generation == 0 {
				return nil, preparationError(
					"optimized delivery does not match recipient route",
				)
			}
			entityKey := deliveryKey{
				Scope: routeScope,
				Kind:  projection.EntityKind,
				ID:    projection.EntityID,
			}
			key = &entityKey
		}
		candidate.Key = key
		candidates = append(candidates, candidate)
	}
	return candidates, nil
}

func (s *Server) terminalizeDeliveryAdmission(
	client *Client,
	cause error,
) {
	if client == nil {
		return
	}
	code := websocket.StatusInternalError
	reason := deliveryFailedCloseReason
	if errors.Is(cause, ErrOutboxEntryLimit) ||
		errors.Is(cause, ErrOutboxByteLimit) ||
		errors.Is(cause, ErrOutboxTooOld) {
		code = websocket.StatusPolicyViolation
		reason = clientTooSlowCloseReason
	}
	client.AbortDelivery(
		errors.Join(ErrOutboxAborted, cause),
		code,
		reason,
	)
	s.stopClientReader(client)
	s.invalidateClientRoute(client)
}

func (s *Server) broadcastLatestMonsterStateAlreadyHeld(
	zoneID string,
	message protocol.MonsterStateMessage,
) {
	if world.IsOnlinePlayerZone(zoneID) &&
		s.interestCoverageComplete(zoneID) {
		for _, monster := range message.Payload.Monsters {
			s.reconcileCurrentEntityAlreadyHeld(
				zoneID,
				world.SpatialEntityMonster,
				monster.MonsterID,
			)
		}
		return
	}
	s.publishGameplayJSONAlreadyHeld(message, deliveryIntentDefault,
		"latest monster state", func(client *Client) bool {
			return client.routeZoneID == zoneID
		})
}

func (s *Server) broadcastMonsterLifecycleAlreadyHeld(
	zoneID string,
	message protocol.MonsterStateMessage,
) {
	if world.IsOnlinePlayerZone(zoneID) &&
		s.interestCoverageComplete(zoneID) {
		for _, monster := range message.Payload.Monsters {
			s.reconcileCurrentEntityAlreadyHeld(
				zoneID,
				world.SpatialEntityMonster,
				monster.MonsterID,
			)
		}
		return
	}
	s.publishGameplayJSONAlreadyHeld(message, deliveryIntentMonsterLifecycle,
		"monster lifecycle", func(client *Client) bool {
			return client.routeZoneID == zoneID
		})
}
