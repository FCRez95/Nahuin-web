package transport

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"nahuin/server/internal/protocol"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func (s *Server) WebsocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		log.Printf("websocket accept error: %v", err)
		return
	}
	client := s.RegisterClient(conn)
	defer s.UnregisterClient(client)

	ctx := context.Background()

	err = s.WriteJSON(ctx, client, protocol.Message{
		Type:    "welcome",
		Payload: json.RawMessage(`"connected to Nahuin server"`),
	})
	if err != nil {
		log.Printf("welcome write error: %v", err)
		return
	}

	for {
		var msg protocol.Message

		err := wsjson.Read(ctx, conn, &msg)
		if err != nil {
			log.Printf("read error: %v", err)
			return
		}

		switch msg.Type {
		case "ping":
			err = s.WriteJSON(ctx, client, protocol.Message{Type: "pong"})
		case "enter_world":
			err = s.handleEnterWorld(ctx, client, msg.Payload)
		case "player_position":
			s.handlePlayerPosition(ctx, msg.Payload)
		case "select_target":
			s.handleSelectTarget(msg.Payload)
		case "clear_target":
			s.handleClearTarget(msg.Payload)
		case "pickup_loot":
			s.handlePickupLoot(ctx, msg.Payload)
		case "equip_item":
			s.handleEquipItem(ctx, msg.Payload)
		case "unequip_item":
			s.handleUnequipItem(ctx, msg.Payload)
		case "create_spell":
			err = s.handleCreateSpell(ctx, client, msg.Payload)
		case "spell_cast":
			s.handleCastSpell(ctx, msg.Payload)
		default:
			err = s.WriteJSON(ctx, client, protocol.Message{
				Type:    "echo",
				Payload: msg.Payload,
			})
		}

		if err != nil {
			log.Printf("write error: %v", err)
			return
		}
	}
}
