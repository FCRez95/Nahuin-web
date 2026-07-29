package transport

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/persistence"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
)

type CharacterLoader interface {
	LoadRuntimePlayer(ctx context.Context, characterID string, accessToken string) (*world.RuntimePlayer, error)
}

type VersionedCharacterLoader interface {
	LoadRuntimePlayerWithRevision(
		context.Context,
		string,
		string,
	) (persistence.LoadedRuntimePlayer, error)
}

type CharacterAuthorizer interface {
	AuthorizeCharacter(context.Context, string, string) error
}

type Client struct {
	Conn                   *websocket.Conn
	PlayerID               string
	AccessToken            string
	PersistenceAuthorized  bool
	PersistenceTicket      persistence.PersistenceTicket
	PersistenceTransferred bool
	sessionCancel          context.CancelFunc
	readerCancel           context.CancelFunc
	readerStopRequested    bool

	enterWorldAttempted bool
	routeState          clientRouteState
	routeZoneID         string
	routeGeneration     uint64
	bootstrapOutbox     *outbox

	deliveryMu      sync.Mutex
	outbox          *outbox
	deliveryState   clientDeliveryState
	closeRequest    writerCloseRequest
	writerDone      chan struct{}
	writerDoneOnce  sync.Once
	writerErr       error
	writerCancel    context.CancelFunc
	activeSelection *outboundSelection
	activeWriteStop context.CancelFunc
	deliveryMetrics *deliveryMetrics
	pendingBudget   clientPendingBudget

	deliveryAdmissionSequence atomic.Uint64
	deliveryRegistration      uint64
}

type Server struct {
	State                          *world.State
	Content                        *content.Registry
	CharacterLoader                CharacterLoader
	CharacterAuthorizer            CharacterAuthorizer
	PersistenceCoordinator         persistence.RuntimePersistenceCoordinator
	PersistenceSaveAndLeaveTimeout time.Duration
	ValidatePlayerMovementSpeed    bool

	deliveryConfig  DeliveryConfig
	deliveryMetrics deliveryMetrics
	globalDelivery  *globalDeliveryBudget

	nextDeliveryRegistration atomic.Uint64

	clientsMu          sync.RWMutex
	clients            map[*Client]struct{}
	playerClients      map[string]*Client
	routePublicationMu sync.RWMutex
	shuttingDown       atomic.Bool
	sessionMu          sync.Mutex
	sessionOpen        bool
	sessionWG          sync.WaitGroup
	mutationMu         sync.Mutex
	mutationOpen       bool
	mutationWG         sync.WaitGroup
}

// NewServer preserves the existing convenient constructor used throughout
// tests. It always uses the validated default delivery configuration.
func NewServer(
	state *world.State,
	registries ...*content.Registry,
) *Server {
	server, err := NewServerWithDeliveryConfig(
		state,
		DefaultDeliveryConfig(),
		registries...,
	)
	if err != nil {
		panic("construct server: " + err.Error())
	}

	return server
}

// NewServerWithDeliveryConfig constructs a Server with an explicit delivery
// configuration. It validates at this boundary because callers can construct
// DeliveryConfig values without using DeliveryConfigFromEnv.
func NewServerWithDeliveryConfig(
	state *world.State,
	deliveryConfig DeliveryConfig,
	registries ...*content.Registry,
) (*Server, error) {
	deliveryConfig = normalizeDeliveryConfig(deliveryConfig)
	if err := validateDeliveryConfig(deliveryConfig); err != nil {
		return nil, fmt.Errorf(
			"invalid delivery configuration: %w",
			err,
		)
	}

	registry, err := resolveServerRegistry(registries...)
	if err != nil {
		return nil, err
	}

	if state == nil {
		state = world.NewState()
	}

	if len(state.NPCCopies()) == 0 {
		if err := state.InitializeNPCs(registry); err != nil {
			return nil, fmt.Errorf(
				"initialize runtime NPCs: %w",
				err,
			)
		}
	}

	return &Server{
		State:                          state,
		Content:                        registry,
		ValidatePlayerMovementSpeed:    envBool("NAHUIN_VALIDATE_PLAYER_SPEED", true),
		PersistenceSaveAndLeaveTimeout: persistence.DefaultRuntimePersistenceConfig().SaveAndLeaveTimeout,
		deliveryConfig:                 deliveryConfig,
		globalDelivery:                 newGlobalDeliveryBudget(deliveryConfig.Semantic),
		clients:                        map[*Client]struct{}{},
		playerClients:                  map[string]*Client{},
		sessionOpen:                    true,
		mutationOpen:                   true,
	}, nil
}

func resolveServerRegistry(
	registries ...*content.Registry,
) (*content.Registry, error) {
	if len(registries) > 0 && registries[0] != nil {
		return registries[0], nil
	}

	registry, err := content.NewDefaultRegistry()
	if err != nil {
		return nil, fmt.Errorf(
			"construct default content registry: %w",
			err,
		)
	}

	return registry, nil
}

func envBool(name string, defaultValue bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	switch value {
	case "":
		return defaultValue
	case "1", "true", "yes", "on", "enabled":
		return true
	case "0", "false", "no", "off", "disabled":
		return false
	default:
		return defaultValue
	}
}

func (s *Server) RegisterClient(conn *websocket.Conn) *Client {
	return s.registerClientWithSocket(
		context.Background(),
		conn,
		conn,
	)
}

// registerClientWithSocket is the fakeable registration seam. It constructs
// every delivery dependency and launches the writer before the client becomes
// visible to recipient selection.
func (s *Server) registerClientWithSocket(
	writerCtx context.Context,
	conn *websocket.Conn,
	socket clientSocketWriter,
) *Client {
	outbox, err := newSemanticOutbox(
		s.deliveryConfig.Outbox,
		s.deliveryConfig.Semantic,
	)
	if err != nil {
		panic(
			"construct client outbox from validated delivery configuration: " +
				err.Error(),
		)
	}

	ownedWriterCtx, writerCancel := context.WithCancel(writerCtx)
	registration := s.nextDeliveryRegistration.Add(1)
	if registration == 0 {
		panic("delivery registration sequence exhausted")
	}
	client := &Client{
		Conn:            conn,
		outbox:          outbox,
		writerDone:      make(chan struct{}),
		writerCancel:    writerCancel,
		deliveryMetrics: &s.deliveryMetrics,
		pendingBudget: clientPendingBudget{
			limits:   s.deliveryConfig.Outbox,
			semantic: s.deliveryConfig.Semantic,
			global:   s.globalDelivery,
		},
		deliveryRegistration: registration,
	}
	outbox.owner = client

	go client.runWriter(
		ownedWriterCtx,
		socket,
		s.deliveryConfig.Writer,
	)

	s.clientsMu.Lock()
	s.clients[client] = struct{}{}
	s.clientsMu.Unlock()

	return client
}

func (s *Server) UnregisterClient(client *Client) (string, bool) {
	s.clientsMu.Lock()
	playerID := client.PlayerID
	delete(s.clients, client)
	bootstrapOutbox := invalidateClientRouteLocked(client)

	wasActive := false
	if playerID != "" && s.playerClients[playerID] == client {
		delete(s.playerClients, playerID)
		wasActive = true
	}

	clearClientPersistenceBinding(client)
	s.clientsMu.Unlock()
	releaseBootstrapOutbox(bootstrapOutbox)

	// Recipient visibility is removed before sealing, so no later producer can
	// discover this client through the server maps.
	client.deliveryMu.Lock()
	hasDelivery := client.outbox != nil
	client.deliveryMu.Unlock()
	if hasDelivery {
		client.RequestGracefulClose(websocket.StatusNormalClosure, "")
	}

	if wasActive {
		return playerID, true
	}
	return "", false
}

func (s *Server) EnqueueJSON(client *Client, message any) error {
	prepared, err := prepareDelivery(
		message,
		deliveryIntentDefault,
		s.deliveryConfig,
	)
	if err != nil {
		return err
	}
	if client == nil {
		return ErrClientDeliveryNotInitialized
	}
	s.clientsMu.RLock()
	route := deliveryRouteContext{
		state:      client.routeState,
		generation: client.routeGeneration,
		zoneID:     client.routeZoneID,
		playerID:   client.PlayerID,
	}
	s.clientsMu.RUnlock()
	client.deliveryMu.Lock()
	target := client.outbox
	client.deliveryMu.Unlock()

	s.deliveryMetrics.recordEnqueueAttempt()
	err = s.admitPreparedToOutbox(
		client,
		target,
		prepared,
		route,
		time.Now(),
	)
	s.deliveryMetrics.recordEnqueueResult(err)
	if err != nil {
		s.terminalizeDeliveryAdmission(client, err)
	}
	return err
}

func (s *Server) enqueueEncoded(client *Client, payload []byte) error {
	s.deliveryMetrics.recordEnqueueAttempt()

	if client == nil {
		err := ErrClientDeliveryNotInitialized
		s.deliveryMetrics.recordEnqueueResult(err)
		return err
	}

	client.deliveryMu.Lock()
	outbox := client.outbox
	client.deliveryMu.Unlock()
	if outbox == nil {
		err := ErrClientDeliveryNotInitialized
		s.deliveryMetrics.recordEnqueueResult(err)
		return err
	}

	frame, err := client.reserveFreshFrame(payload, time.Now())
	if err != nil {
		terminalErr := errors.Join(ErrOutboxAborted, err)
		client.AbortDelivery(
			terminalErr,
			websocket.StatusPolicyViolation,
			clientTooSlowCloseReason,
		)
		s.stopClientReader(client)
		s.invalidateClientRoute(client)
		s.deliveryMetrics.recordEnqueueResult(terminalErr)
		return terminalErr
	}

	err = outbox.TryEnqueueReserved(frame)
	if err != nil {
		releaseReservedFrame(frame)
		s.stopClientReader(client)
		s.invalidateClientRoute(client)
	}
	s.deliveryMetrics.recordEnqueueResult(err)
	return err
}

func (s *Server) BroadcastJSON(message any) {
	s.routePublicationMu.RLock()
	defer s.routePublicationMu.RUnlock()
	s.broadcastJSONAlreadyHeld(message)
}

func (s *Server) registeredClientsSnapshot() []*Client {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()

	clients := make([]*Client, 0, len(s.clients))
	for client := range s.clients {
		clients = append(clients, client)
	}
	return clients
}

func (s *Server) TrySetClientPlayerID(client *Client, playerID string) bool {
	playerID = strings.TrimSpace(playerID)
	if playerID == "" {
		return false
	}

	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()

	if client.PlayerID != "" && client.PlayerID != playerID {
		return false
	}

	if existingClient := s.playerClients[playerID]; existingClient != nil && existingClient != client {
		return false
	}

	client.PlayerID = playerID
	s.playerClients[playerID] = client
	return true
}

func (s *Server) ReleaseClientPlayerID(client *Client) {
	s.clientsMu.Lock()

	if client.PlayerID != "" && s.playerClients[client.PlayerID] == client {
		delete(s.playerClients, client.PlayerID)
	}
	bootstrapOutbox := invalidateClientRouteLocked(client)
	clearClientPersistenceBinding(client)
	s.clientsMu.Unlock()
	releaseBootstrapOutbox(bootstrapOutbox)
}

func clearClientPersistenceBinding(client *Client) {
	client.PlayerID = ""
	client.AccessToken = ""
	client.PersistenceAuthorized = false
	client.PersistenceTicket = persistence.PersistenceTicket{}
	client.PersistenceTransferred = false
}

func (s *Server) authorizeClientPersistence(
	client *Client,
	playerID string,
	accessToken string,
	ticket persistence.PersistenceTicket,
) bool {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil || client.PlayerID != playerID || strings.TrimSpace(accessToken) == "" {
		return false
	}
	client.AccessToken = accessToken
	client.PersistenceAuthorized = true
	client.PersistenceTicket = ticket
	return true
}

func (s *Server) requirePersistenceAuthorization(client *Client, targetPlayerID string) error {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	if client == nil || !client.PersistenceAuthorized || client.PlayerID == "" || client.PlayerID != targetPlayerID {
		return fmt.Errorf("persistence is not authorized")
	}
	return nil
}

func (s *Server) persistenceBinding(client *Client) (string, bool) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	if client == nil {
		return "", false
	}
	return client.PlayerID, client.PersistenceAuthorized
}

func (s *Server) persistenceBindingDetails(
	client *Client,
) (string, bool, persistence.PersistenceTicket, bool) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	if client == nil {
		return "", false, persistence.PersistenceTicket{}, false
	}
	return client.PlayerID, client.PersistenceAuthorized, client.PersistenceTicket, client.PersistenceTransferred
}

func (s *Server) beginSession() bool {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if !s.sessionOpen {
		return false
	}
	s.sessionWG.Add(1)
	return true
}

func (s *Server) endSession() {
	s.sessionWG.Done()
}

func (s *Server) beginMutation() bool {
	s.mutationMu.Lock()
	defer s.mutationMu.Unlock()
	if !s.mutationOpen {
		return false
	}
	s.mutationWG.Add(1)
	return true
}

func (s *Server) endMutation() {
	s.mutationWG.Done()
}

func (s *Server) closeMutationAdmissionAndWait() {
	s.mutationMu.Lock()
	s.mutationOpen = false
	s.mutationMu.Unlock()
	s.mutationWG.Wait()
}

func (s *Server) setClientSessionCancel(client *Client, cancel context.CancelFunc) {
	if client == nil {
		return
	}
	client.deliveryMu.Lock()
	client.sessionCancel = cancel
	done := client.writerDone
	client.deliveryMu.Unlock()
	select {
	case <-done:
		cancel()
	default:
	}
}

func (s *Server) setClientReaderCancel(client *Client, cancel context.CancelFunc) {
	if client == nil {
		return
	}
	client.deliveryMu.Lock()
	client.readerCancel = cancel
	client.deliveryMu.Unlock()
}

func (s *Server) stopClientReader(client *Client) {
	if client == nil {
		return
	}
	client.deliveryMu.Lock()
	client.readerStopRequested = true
	cancel := client.readerCancel
	client.deliveryMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *Server) cancelSessionLifecycles() {
	clients := s.registeredClientsSnapshot()
	cancels := make([]context.CancelFunc, 0, len(clients))
	for _, client := range clients {
		client.deliveryMu.Lock()
		if client.sessionCancel != nil {
			cancels = append(cancels, client.sessionCancel)
		}
		client.deliveryMu.Unlock()
	}
	for _, cancel := range cancels {
		cancel()
	}
}

func (s *Server) BeginPersistenceShutdown() int {
	s.shuttingDown.Store(true)
	s.sessionMu.Lock()
	s.sessionOpen = false
	s.sessionMu.Unlock()
	s.closeMutationAdmissionAndWait()

	transferred := 0
	clients := s.registeredClientsSnapshot()
	if s.PersistenceCoordinator != nil {
		for _, client := range clients {
			playerID, authorized, ticket, alreadyTransferred := s.persistenceBindingDetails(client)
			if playerID == "" || !authorized || alreadyTransferred {
				continue
			}
			snapshot, removed := s.State.RemovePlayerForPersistence(playerID)
			if !removed {
				continue
			}
			if err := s.PersistenceCoordinator.TransferToShutdown(ticket, snapshot); err != nil {
				log.Printf("transfer player persistence to shutdown failed: %v", err)
				if _, restoreErr := s.State.RestorePlayerFromPersistence(snapshot); restoreErr != nil {
					log.Printf("restore player after failed shutdown transfer failed: %v", restoreErr)
				}
				continue
			}
			s.clientsMu.Lock()
			if client.PlayerID == playerID && client.PersistenceTicket == ticket {
				client.PersistenceTransferred = true
				transferred++
			}
			s.clientsMu.Unlock()
		}
	}
	for _, client := range clients {
		client.deliveryMu.Lock()
		hasDelivery := client.outbox != nil
		client.deliveryMu.Unlock()
		if !hasDelivery {
			continue
		}
		client.RequestGracefulClose(
			websocket.StatusGoingAway,
			serverShutdownCloseReason,
		)
	}
	s.cancelSessionLifecycles()
	return transferred
}

func (s *Server) WaitSessions(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.sessionWG.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) EnqueueJSONToPlayer(playerID string, message any) {
	s.routePublicationMu.RLock()
	defer s.routePublicationMu.RUnlock()
	s.enqueueJSONToPlayerAlreadyHeld(playerID, message)
}

func (s *Server) BroadcastJSONToZone(zoneID string, message any) {
	s.routePublicationMu.RLock()
	defer s.routePublicationMu.RUnlock()
	s.broadcastJSONToZoneExceptAlreadyHeld(zoneID, "", message)
}

func (s *Server) BroadcastJSONToZoneExcept(
	zoneID string,
	excludedPlayerID string,
	message any,
) {
	s.routePublicationMu.RLock()
	defer s.routePublicationMu.RUnlock()
	s.broadcastJSONToZoneExceptAlreadyHeld(zoneID, excludedPlayerID, message)
}
