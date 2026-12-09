package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const clientWriterCleanupTimeout = 12 * time.Second

var errClientWriterCleanupTimeout = errors.New("client writer cleanup timed out")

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
	readCtx, cancelReader := context.WithCancel(ctx)
	s.setClientReaderCancel(client, cancelReader)
	if s.shuttingDown.Load() {
		cancelSession()
	}
	defer cancelSession()
	var sessionMonitorDone <-chan struct{}
	defer func() {
		cancelReader()
		if sessionMonitorDone != nil {
			<-sessionMonitorDone
		}
		s.routePublicationMu.RLock()
		playerID, authorized, ticket, transferred := s.persistenceBindingDetails(client)
		playerID, wasActive := s.UnregisterClient(client)
		var persistenceSnapshot world.PlayerPersistenceSnapshot
		removed := false
		if wasActive {
			persistenceSnapshot, removed = s.State.RemovePlayerForPersistence(playerID)
			if removed && world.IsOnlinePlayerZone(persistenceSnapshot.Player.ZoneID) {
				s.broadcastJSONToZoneAlreadyHeld(
					persistenceSnapshot.Player.ZoneID,
					protocol.BuildPlayerLeftMessage(
						persistenceSnapshot.Removal,
					),
				)
			}
		}
		s.routePublicationMu.RUnlock()
		if removed && authorized && !transferred && s.PersistenceCoordinator != nil {
			if err := s.PersistenceCoordinator.DetachOnline(ticket, persistenceSnapshot); err != nil {
				log.Printf("detach persistence ownership failed: %v", err)
			}
		}

		waitCtx, cancel := context.WithTimeout(
			context.Background(),
			clientWriterCleanupTimeout,
		)
		defer cancel()
		if err := client.WaitWriter(waitCtx); err != nil && !errors.Is(err, errGameSessionEnded) {
			log.Printf("client writer cleanup incomplete: %v", err)
			if errors.Is(err, context.DeadlineExceeded) {
				client.AbortDelivery(
					errClientWriterCleanupTimeout,
					websocket.StatusInternalError,
					deliveryFailedCloseReason,
				)
			}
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

		err := wsjson.Read(readCtx, conn, &msg)
		if err != nil {
			if !s.clientReaderStopRequested(client) && (client.gameSession == nil || client.gameSession.permitsGameplay()) {
				log.Printf("read error: %v", err)
			}
			return
		}
		if s.shuttingDown.Load() {
			return
		}
		if client.gameSession != nil && !client.gameSession.permitsGameplay() {
			_ = s.endGameSocketSession(client)
			return
		}

		mutationAdmitted := false
		if messageCanMutateDurableState(msg.Type) {
			if !s.beginMutation() {
				return
			}
			mutationAdmitted = true
		}
		publicationAdmitted := mutationAdmitted &&
			msg.Type != "advance_rookguard_stage"
		if publicationAdmitted {
			s.routePublicationMu.RLock()
		}
		switch msg.Type {
		case "ping":
			err = s.EnqueueJSON(client, protocol.Message{Type: "pong"})
		case "enter_world":
			err = s.handleEnterWorld(ctx, client, msg.Payload)
			if err == nil && client.gameSession != nil {
				done := make(chan struct{})
				sessionMonitorDone = done
				go func(session *gameSocketSession) {
					defer close(done)
					s.monitorGameSession(readCtx, client, session)
				}(client.gameSession)
			}
		case "refresh_session":
			err = s.handleRefreshGameSession(ctx, client, msg.Payload)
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
		if publicationAdmitted {
			s.routePublicationMu.RUnlock()
		}

		if errors.Is(err, errStopReadingAfterDrain) {
			return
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
