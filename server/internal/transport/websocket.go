package transport

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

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

	ctx := context.Background()
	defer func() {
		playerID, wasActive := s.UnregisterClient(client)
		if !wasActive {
			return
		}

		player, removed := s.State.RemovePlayer(playerID)
		if !removed {
			return
		}

		if world.IsOnlinePlayerZone(player.ZoneID) {
			s.BroadcastJSONToZone(
				ctx,
				player.ZoneID,
				protocol.BuildPlayerLeftMessage(player.PlayerID, player.ZoneID),
			)
		}
	}()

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
		case "save_and_leave_world":
			err = s.handleSaveAndLeaveWorld(ctx, client)
		case "advance_rookguard_stage":
			err = s.handleAdvanceRookGuardStage(ctx, client)
		case "accept_quest":
			err = s.handleAcceptQuest(ctx, client, msg.Payload)
		case "interact_npc":
			err = s.handleInteractNPC(ctx, client, msg.Payload)
		case "perform_npc_action":
			err = s.handlePerformNPCAction(ctx, client, msg.Payload)
		case "buy_from_merchant":
			err = s.handleBuyFromMerchant(ctx, client, msg.Payload)
		case "sell_to_merchant":
			err = s.handleSellToMerchant(ctx, client, msg.Payload)
		case "complete_quest":
			err = s.handleCompleteQuest(ctx, client, msg.Payload)
		case "player_position":
			s.handlePlayerPosition(ctx, client, msg.Payload)
		case "select_target":
			s.handleSelectTarget(client, msg.Payload)
		case "clear_target":
			s.handleClearTarget(client, msg.Payload)
		case "pickup_loot":
			s.handlePickupLoot(ctx, client, msg.Payload)
		case "equip_item":
			s.handleEquipItem(ctx, client, msg.Payload)
		case "unequip_item":
			s.handleUnequipItem(ctx, client, msg.Payload)
		case "spend_magic_specialization_point":
			s.handleSpendMagicSpecializationPoint(ctx, client, msg.Payload)
		case "create_spell":
			err = s.handleCreateSpell(ctx, client, msg.Payload)
		case "spell_cast":
			s.handleCastSpell(ctx, client, msg.Payload)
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
