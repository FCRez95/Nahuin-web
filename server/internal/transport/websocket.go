package transport

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const clientWriterCleanupTimeout = 12 * time.Second

func (s *Server) WebsocketHandler(w http.ResponseWriter, r *http.Request) {
	if !s.beginSession() {
		http.Error(w, "server is shutting down", http.StatusServiceUnavailable)
		return
	}
	defer s.endSession()

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		log.Printf("websocket accept error: %v", err)
		return
	}
	client := s.RegisterClient(conn)

	ctx, cancelSession := context.WithCancel(r.Context())
	s.setClientSessionCancel(client, cancelSession)
	if s.shuttingDown.Load() {
		cancelSession()
	}
	defer cancelSession()
	defer func() {
		playerID, authorized, ticket, transferred := s.persistenceBindingDetails(client)
		playerID, wasActive := s.UnregisterClient(client)
		if wasActive {
			snapshot, removed := s.State.RemovePlayerForPersistence(playerID)
			if removed && authorized && !transferred && s.PersistenceCoordinator != nil {
				if err := s.PersistenceCoordinator.DetachOnline(ticket, snapshot); err != nil {
					log.Printf("detach persistence ownership failed: %v", err)
				}
			}
			if removed && world.IsOnlinePlayerZone(snapshot.Player.ZoneID) {
				s.BroadcastJSONToZone(
					snapshot.Player.ZoneID,
					protocol.BuildPlayerLeftMessage(
						snapshot.Player.PlayerID,
						snapshot.Player.ZoneID,
					),
				)
			}
		}

		waitCtx, cancel := context.WithTimeout(
			context.Background(),
			clientWriterCleanupTimeout,
		)
		defer cancel()
		if err := client.WaitWriter(waitCtx); err != nil {
			log.Printf("client writer cleanup incomplete: %v", err)
		}
	}()

	err = s.EnqueueJSON(client, protocol.Message{
		Type:    "welcome",
		Payload: json.RawMessage(`"connected to Nahuin server"`),
	})
	if err != nil {
		log.Printf("welcome enqueue error: %v", err)
		return
	}

	for {
		var msg protocol.Message

		err := wsjson.Read(ctx, conn, &msg)
		if err != nil {
			log.Printf("read error: %v", err)
			return
		}
		if s.shuttingDown.Load() {
			return
		}

		mutationAdmitted := false
		if messageCanMutateDurableState(msg.Type) {
			if !s.beginMutation() {
				return
			}
			mutationAdmitted = true
		}
		switch msg.Type {
		case "ping":
			err = s.EnqueueJSON(client, protocol.Message{Type: "pong"})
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
		case "perform_item_action":
			err = s.handlePerformItemAction(ctx, client, msg.Payload)
		case "spend_magic_specialization_point":
			s.handleSpendMagicSpecializationPoint(ctx, client, msg.Payload)
		case "create_spell":
			err = s.handleCreateSpell(ctx, client, msg.Payload)
		case "spell_cast":
			s.handleCastSpell(ctx, client, msg.Payload)
		default:
			err = s.EnqueueJSON(client, protocol.Message{
				Type:    "echo",
				Payload: msg.Payload,
			})
		}
		if mutationAdmitted {
			s.endMutation()
		}

		if err != nil {
			log.Printf("message enqueue error: %v", err)
			return
		}
	}
}

func messageCanMutateDurableState(messageType string) bool {
	switch messageType {
	case "advance_rookguard_stage",
		"accept_quest",
		"perform_npc_action",
		"buy_from_merchant",
		"sell_to_merchant",
		"complete_quest",
		"player_position",
		"pickup_loot",
		"perform_item_action",
		"spend_magic_specialization_point",
		"create_spell",
		"spell_cast":
		return true
	default:
		return false
	}
}
