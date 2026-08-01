package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
)

func (s *Server) handleBuyFromMerchant(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.BuyFromMerchantPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.writeMerchantFailure(ctx, client, "", "", protocol.MerchantTradeDirectionBuy, "invalid_payload")
	}
	payload.RequestID = validOrEmptyMerchantID(payload.RequestID)
	payload.PlacementID = validOrEmptyMerchantID(payload.PlacementID)
	payload.ItemID = strings.TrimSpace(payload.ItemID)
	if payload.RequestID == "" || payload.PlacementID == "" || !validMerchantTransportID(payload.ItemID) || payload.Quantity <= 0 {
		return s.writeMerchantFailure(ctx, client, payload.RequestID, payload.PlacementID, protocol.MerchantTradeDirectionBuy, "invalid_payload")
	}
	return s.performMerchantTrade(ctx, client, payload.RequestID, world.MerchantTradeRequest{
		PlacementID: payload.PlacementID, Direction: world.MerchantTradeDirectionBuy,
		ItemID: payload.ItemID, Quantity: payload.Quantity,
	})
}

func (s *Server) handleSellToMerchant(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.SellToMerchantPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.writeMerchantFailure(ctx, client, "", "", protocol.MerchantTradeDirectionSell, "invalid_payload")
	}
	payload.RequestID = validOrEmptyMerchantID(payload.RequestID)
	payload.PlacementID = validOrEmptyMerchantID(payload.PlacementID)
	payload.InventoryItemID = strings.TrimSpace(payload.InventoryItemID)
	if payload.RequestID == "" || payload.PlacementID == "" || !validMerchantTransportID(payload.InventoryItemID) || payload.Quantity <= 0 {
		return s.writeMerchantFailure(ctx, client, payload.RequestID, payload.PlacementID, protocol.MerchantTradeDirectionSell, "invalid_payload")
	}
	return s.performMerchantTrade(ctx, client, payload.RequestID, world.MerchantTradeRequest{
		PlacementID: payload.PlacementID, Direction: world.MerchantTradeDirectionSell,
		InventoryItemID: payload.InventoryItemID, Quantity: payload.Quantity,
	})
}

func (s *Server) performMerchantTrade(ctx context.Context, client *Client, requestID string, request world.MerchantTradeRequest) error {
	direction, ok := protocolMerchantDirection(request.Direction)
	if !ok {
		return s.writeMerchantFailure(ctx, client, requestID, request.PlacementID, protocol.MerchantTradeDirectionBuy, "trade_unavailable")
	}
	playerID, _ := s.persistenceBinding(client)
	if playerID == "" {
		return s.writeMerchantFailure(ctx, client, requestID, request.PlacementID, direction, "player_not_in_world")
	}
	request.PlayerID = playerID
	result, err := s.State.TradeWithMerchant(request, s.Content)
	if err != nil {
		return s.writeMerchantFailure(ctx, client, requestID, request.PlacementID, direction, merchantFailureReason(err))
	}
	resultDirection, ok := protocolMerchantDirection(result.Direction)
	if !ok {
		log.Printf("merchant_trade_committed_direction_invariant")
		return s.stopClientAfterDrain(
			client,
			websocket.StatusInternalError,
			"merchant trade result invariant",
		)
	}
	s.enqueueJSONToPlayerAlreadyHeld(
		playerID,
		protocol.BuildCharacterRefreshRequiredMessage(),
	)
	inventory, err := protocol.BuildInventorySummary(s.Content.Items(), result.Inventory)
	if err != nil {
		log.Printf("merchant_trade_committed_projection_invariant: %v", err)
		return s.stopClientAfterDrain(
			client,
			websocket.StatusInternalError,
			"merchant trade projection invariant",
		)
	}
	message, err := protocol.BuildMerchantTradeSucceededMessage(protocol.MerchantTradeSucceededPayload{
		RequestID: requestID, PlacementID: result.PlacementID, MerchantID: result.MerchantID,
		Direction: resultDirection, ItemID: result.ItemID, InventoryItemID: result.InventoryItemID,
		Quantity: result.Quantity, UnitPrice: result.UnitPrice, TotalPrice: result.TotalPrice,
		Coins: result.Coins, Inventory: inventory,
	})
	if err != nil {
		log.Printf("merchant_trade_committed_result_invariant: %v", err)
		return s.stopClientAfterDrain(
			client,
			websocket.StatusInternalError,
			"merchant trade result invariant",
		)
	}
	return s.EnqueueJSON(client, message)
}

func (s *Server) writeMerchantFailure(ctx context.Context, client *Client, requestID, placementID string, direction protocol.MerchantTradeDirection, reason string) error {
	message, err := protocol.BuildMerchantTradeFailedMessage(requestID, placementID, direction, reason)
	if err != nil {
		log.Printf("merchant failure payload invariant failed: %v", err)
		message, _ = protocol.BuildMerchantTradeFailedMessage("", "", direction, "invalid_payload")
	}
	return s.EnqueueJSON(client, message)
}

func protocolMerchantDirection(direction world.MerchantTradeDirection) (protocol.MerchantTradeDirection, bool) {
	switch direction {
	case world.MerchantTradeDirectionBuy:
		return protocol.MerchantTradeDirectionBuy, true
	case world.MerchantTradeDirectionSell:
		return protocol.MerchantTradeDirectionSell, true
	default:
		return "", false
	}
}

func merchantFailureReason(err error) string {
	switch {
	case errors.Is(err, world.ErrMerchantPlayerNotFound):
		return "player_not_in_world"
	case errors.Is(err, world.ErrMerchantNPCNotFound):
		return "npc_not_found"
	case errors.Is(err, world.ErrMerchantRegistryUnavailable), errors.Is(err, world.ErrMerchantTradeUnavailable):
		return "trade_unavailable"
	case errors.Is(err, world.ErrMerchantItemUnavailable):
		return "item_unavailable"
	case errors.Is(err, world.ErrMerchantWrongZone):
		return "wrong_zone"
	case errors.Is(err, world.ErrMerchantOutOfRange):
		return "out_of_range"
	case errors.Is(err, world.ErrMerchantPlayerDead):
		return "player_dead"
	case errors.Is(err, world.ErrMerchantInsufficientCoins):
		return "insufficient_coins"
	case errors.Is(err, world.ErrMerchantInsufficientQuantity):
		return "insufficient_quantity"
	case errors.Is(err, world.ErrMerchantCoinLimit):
		return "coin_limit"
	case errors.Is(err, world.ErrMerchantInventoryLimit):
		return "inventory_limit"
	default:
		return "invalid_payload"
	}
}

func validOrEmptyMerchantID(value string) string {
	value = strings.TrimSpace(value)
	if !validMerchantTransportID(value) {
		return ""
	}
	return value
}

func validMerchantTransportID(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && len(value) <= 128
}
