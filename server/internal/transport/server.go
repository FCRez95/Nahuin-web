package transport

import (
	"context"
	"encoding/json"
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

	deliveryMu      sync.Mutex
	outbox          *outbox
	deliveryState   clientDeliveryState
	closeRequest    writerCloseRequest
	writerDone      chan struct{}
	writerDoneOnce  sync.Once
	writerErr       error
	deliveryMetrics *deliveryMetrics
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

	clientsMu     sync.RWMutex
	clients       map[*Client]struct{}
	playerClients map[string]*Client
	shuttingDown  atomic.Bool
	sessionMu     sync.Mutex
	sessionOpen   bool
	sessionWG     sync.WaitGroup
	mutationMu    sync.Mutex
	mutationOpen  bool
	mutationWG    sync.WaitGroup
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
	outbox, err := newOutbox(s.deliveryConfig.Outbox)
	if err != nil {
		panic(
			"construct client outbox from validated delivery configuration: " +
				err.Error(),
		)
	}

	client := &Client{
		Conn:            conn,
		outbox:          outbox,
		writerDone:      make(chan struct{}),
		deliveryMetrics: &s.deliveryMetrics,
	}

	go client.runWriter(
		writerCtx,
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

	wasActive := false
	if playerID != "" && s.playerClients[playerID] == client {
		delete(s.playerClients, playerID)
		wasActive = true
	}

	clearClientPersistenceBinding(client)
	s.clientsMu.Unlock()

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
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode outbound message: %w", err)
	}

	return s.enqueueEncoded(client, payload)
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

	err := outbox.TryEnqueue(payload)
	s.deliveryMetrics.recordEnqueueResult(err)
	return err
}

func (s *Server) enqueueJSONToClients(
	clients []*Client,
	message any,
	logDescription string,
) {
	payload, err := json.Marshal(message)
	if err != nil {
		log.Printf("%s encode error: %v", logDescription, err)
		return
	}

	for _, client := range clients {
		if err := s.enqueueEncoded(client, payload); err != nil {
			log.Printf("%s enqueue rejected: %v", logDescription, err)
		}
	}
}

func (s *Server) BroadcastJSON(message any) {
	clients := s.registeredClientsSnapshot()
	s.enqueueJSONToClients(clients, message, "broadcast")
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
	defer s.clientsMu.Unlock()

	if client.PlayerID != "" && s.playerClients[client.PlayerID] == client {
		delete(s.playerClients, client.PlayerID)
	}
	clearClientPersistenceBinding(client)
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
				if restoreErr := s.State.RestorePlayerFromPersistence(snapshot); restoreErr != nil {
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
	s.clientsMu.RLock()

	clients := make([]*Client, 0)
	for client := range s.clients {
		if client.PlayerID == playerID {
			clients = append(clients, client)
		}
	}

	s.clientsMu.RUnlock()

	s.enqueueJSONToClients(clients, message, "player delivery")
}

func (s *Server) BroadcastJSONToZone(zoneID string, message any) {
	s.BroadcastJSONToZoneExcept(zoneID, "", message)
}

func (s *Server) BroadcastJSONToZoneExcept(
	zoneID string,
	excludedPlayerID string,
	message any,
) {
	playerIDs := s.State.PlayerIDsInZone(zoneID)
	if excludedPlayerID != "" {
		delete(playerIDs, excludedPlayerID)
	}

	s.clientsMu.RLock()

	clients := make([]*Client, 0, len(playerIDs))
	for client := range s.clients {
		if playerIDs[client.PlayerID] {
			clients = append(clients, client)
		}
	}

	s.clientsMu.RUnlock()

	s.enqueueJSONToClients(clients, message, "zone broadcast")
}
