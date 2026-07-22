package transport

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type CharacterLoader interface {
	LoadRuntimePlayer(ctx context.Context, characterID string, accessToken string) (*world.RuntimePlayer, error)
}

type CharacterSaver interface {
	SaveRuntimePlayer(ctx context.Context, player *world.RuntimePlayer) error
}

type CharacterQuestStore interface {
	AcceptCharacterQuest(context.Context, string, content.QuestDefinition) (character.QuestProgress, error)
	AdvanceCharacterQuestRequirement(context.Context, string, string, string) (character.QuestProgress, error)
	CompleteCharacterQuest(context.Context, string, string) (character.QuestProgress, error)
}

type CharacterAuthorizer interface {
	AuthorizeCharacter(context.Context, string, string) error
}

type Client struct {
	Conn                    *websocket.Conn
	WriteMu                 sync.Mutex
	PlayerID                string
	AccessToken             string
	PersistenceAuthorized   bool
	pendingQuestPersistence map[string]struct{}
}

type Server struct {
	State                       *world.State
	Content                     *content.Registry
	CharacterLoader             CharacterLoader
	CharacterSaver              CharacterSaver
	CharacterAuthorizer         CharacterAuthorizer
	QuestStore                  CharacterQuestStore
	ValidatePlayerMovementSpeed bool
	clientsMu                   sync.RWMutex
	clients                     map[*Client]struct{}
	playerClients               map[string]*Client
}

func NewServer(state *world.State, registries ...*content.Registry) *Server {
	registry := func() *content.Registry {
		if len(registries) > 0 && registries[0] != nil {
			return registries[0]
		}
		defaultRegistry, err := content.NewDefaultRegistry()
		if err != nil {
			panic("construct default content registry: " + err.Error())
		}
		return defaultRegistry
	}()
	if state == nil {
		state = world.NewState()
	}
	if len(state.NPCCopies()) == 0 {
		if err := state.InitializeNPCs(registry); err != nil {
			panic("initialize runtime NPCs: " + err.Error())
		}
	}
	return &Server{
		State:                       state,
		Content:                     registry,
		ValidatePlayerMovementSpeed: envBool("NAHUIN_VALIDATE_PLAYER_SPEED", true),
		clients:                     map[*Client]struct{}{},
		playerClients:               map[string]*Client{},
	}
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
	client := &Client{
		Conn: conn,
	}

	s.clientsMu.Lock()
	s.clients[client] = struct{}{}
	s.clientsMu.Unlock()

	return client
}

func (s *Server) UnregisterClient(client *Client) (string, bool) {
	s.clientsMu.Lock()
	playerID := client.PlayerID
	delete(s.clients, client)
	if playerID != "" && s.playerClients[playerID] == client {
		delete(s.playerClients, playerID)
		clearClientPersistenceBinding(client)
		s.clientsMu.Unlock()
		return playerID, true
	}
	clearClientPersistenceBinding(client)
	s.clientsMu.Unlock()

	return "", false
}

func (s *Server) WriteJSON(ctx context.Context, client *Client, message any) error {
	client.WriteMu.Lock()
	defer client.WriteMu.Unlock()

	return wsjson.Write(ctx, client.Conn, message)
}

func (s *Server) BroadcastJSON(ctx context.Context, message any) {
	s.clientsMu.RLock()
	clients := make([]*Client, 0, len(s.clients))

	for client := range s.clients {
		clients = append(clients, client)
	}

	s.clientsMu.RUnlock()

	for _, client := range clients {
		if err := s.WriteJSON(ctx, client, message); err != nil {
			log.Printf("broadcast write error: %v", err)
		}
	}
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
	client.pendingQuestPersistence = nil
}

func (s *Server) authorizeClientPersistence(client *Client, playerID, accessToken string) bool {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil || client.PlayerID != playerID || strings.TrimSpace(accessToken) == "" {
		return false
	}
	client.AccessToken = accessToken
	client.PersistenceAuthorized = true
	client.pendingQuestPersistence = map[string]struct{}{}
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

func (s *Server) markQuestPersistencePending(client *Client, questID string) error {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client == nil || !client.PersistenceAuthorized || client.PlayerID == "" {
		return fmt.Errorf("persistence is not authorized")
	}
	if client.pendingQuestPersistence == nil {
		client.pendingQuestPersistence = map[string]struct{}{}
	}
	client.pendingQuestPersistence[questID] = struct{}{}
	return nil
}

func (s *Server) isQuestPersistencePending(client *Client, questID string) bool {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	if client == nil {
		return false
	}
	_, ok := client.pendingQuestPersistence[questID]
	return ok
}

func (s *Server) clearQuestPersistencePending(client *Client, questID string) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if client != nil {
		delete(client.pendingQuestPersistence, questID)
	}
}

func (s *Server) WriteJSONToPlayer(ctx context.Context, playerID string, message any) {
	s.clientsMu.RLock()

	clients := make([]*Client, 0)
	for client := range s.clients {
		if client.PlayerID == playerID {
			clients = append(clients, client)
		}
	}

	s.clientsMu.RUnlock()

	for _, client := range clients {
		if err := s.WriteJSON(ctx, client, message); err != nil {
			log.Printf("player write error: %v", err)
		}
	}
}

func (s *Server) BroadcastJSONToZone(ctx context.Context, zoneID string, message any) {
	s.BroadcastJSONToZoneExcept(ctx, zoneID, "", message)
}

func (s *Server) BroadcastJSONToZoneExcept(
	ctx context.Context,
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

	for _, client := range clients {
		if err := s.WriteJSON(ctx, client, message); err != nil {
			log.Printf("zone broadcast write error: %v", err)
		}
	}
}
