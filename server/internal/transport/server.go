package transport

import (
	"context"
	"log"
	"os"
	"strings"
	"sync"

	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type CharacterLoader interface {
	LoadRuntimePlayer(ctx context.Context, characterID string, accessToken string) (*world.RuntimePlayer, error)
}

type Client struct {
	Conn     *websocket.Conn
	WriteMu  sync.Mutex
	PlayerID string
}

type Server struct {
	State                       *world.State
	CharacterLoader             CharacterLoader
	ValidatePlayerMovementSpeed bool
	clientsMu                   sync.RWMutex
	clients                     map[*Client]struct{}
}

func NewServer(state *world.State) *Server {
	return &Server{
		State:                       state,
		ValidatePlayerMovementSpeed: envBool("NAHUIN_VALIDATE_PLAYER_SPEED", true),
		clients:                     map[*Client]struct{}{},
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

func (s *Server) UnregisterClient(client *Client) {
	s.clientsMu.Lock()
	delete(s.clients, client)
	s.clientsMu.Unlock()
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

func (s *Server) SetClientPlayerID(client *Client, playerID string) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()

	client.PlayerID = playerID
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
