package protocol

import (
	"fmt"
	"strings"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

type MerchantCatalogItemPayload struct {
	Definition      content.ItemDefinition `json:"definition"`
	PlayerBuyPrice  *int                   `json:"playerBuyPrice,omitempty"`
	PlayerSellPrice *int                   `json:"playerSellPrice,omitempty"`
}

type MerchantInteractionPayload struct {
	MerchantID string                       `json:"merchantId"`
	Greeting   string                       `json:"greeting"`
	Coins      int                          `json:"coins"`
	Items      []MerchantCatalogItemPayload `json:"items"`
	Inventory  []InventoryItemSummary       `json:"inventory"`
}

type BuyFromMerchantPayload struct {
	RequestID   string `json:"requestId"`
	PlacementID string `json:"placementId"`
	ItemID      string `json:"itemId"`
	Quantity    int    `json:"quantity"`
}

type SellToMerchantPayload struct {
	RequestID       string `json:"requestId"`
	PlacementID     string `json:"placementId"`
	InventoryItemID string `json:"inventoryItemId"`
	Quantity        int    `json:"quantity"`
}

type MerchantTradeDirection string

const (
	MerchantTradeDirectionBuy  MerchantTradeDirection = "buy"
	MerchantTradeDirectionSell MerchantTradeDirection = "sell"
)

type MerchantTradeSucceededPayload struct {
	RequestID       string                 `json:"requestId"`
	PlacementID     string                 `json:"placementId"`
	MerchantID      string                 `json:"merchantId"`
	Direction       MerchantTradeDirection `json:"direction"`
	ItemID          string                 `json:"itemId"`
	InventoryItemID string                 `json:"inventoryItemId,omitempty"`
	Quantity        int                    `json:"quantity"`
	UnitPrice       int                    `json:"unitPrice"`
	TotalPrice      int                    `json:"totalPrice"`
	Coins           int                    `json:"coins"`
	Inventory       []InventoryItemSummary `json:"inventory"`
}

type MerchantTradeSucceededMessage struct {
	Type    string                        `json:"type"`
	Payload MerchantTradeSucceededPayload `json:"payload"`
}

type MerchantTradeFailedPayload struct {
	RequestID   string                 `json:"requestId"`
	PlacementID string                 `json:"placementId"`
	Direction   MerchantTradeDirection `json:"direction"`
	Reason      string                 `json:"reason"`
}

type MerchantTradeFailedMessage struct {
	Type    string                     `json:"type"`
	Payload MerchantTradeFailedPayload `json:"payload"`
}

func BuildMerchantInteractionPayload(
	items *content.ItemRegistry,
	merchant content.MerchantDefinition,
	player world.RuntimePlayer,
) (MerchantInteractionPayload, error) {
	if !validProtocolID(merchant.ID) || strings.TrimSpace(merchant.Greeting) == "" ||
		player.Coins < 0 || player.Coins > world.MaxCharacterCoins {
		return MerchantInteractionPayload{}, fmt.Errorf("invalid merchant interaction")
	}
	payload := MerchantInteractionPayload{
		MerchantID: merchant.ID,
		Greeting:   merchant.Greeting,
		Coins:      player.Coins,
		Items:      make([]MerchantCatalogItemPayload, 0, len(merchant.Items)),
	}
	for _, item := range merchant.Items {
		definition, ok := items.Get(item.ItemID)
		if !ok || (item.PlayerBuyPrice == nil && item.PlayerSellPrice == nil) {
			return MerchantInteractionPayload{}, fmt.Errorf("merchant %q contains invalid item %q", merchant.ID, item.ItemID)
		}
		payload.Items = append(payload.Items, MerchantCatalogItemPayload{
			Definition:      definition,
			PlayerBuyPrice:  copyIntPointer(item.PlayerBuyPrice),
			PlayerSellPrice: copyIntPointer(item.PlayerSellPrice),
		})
	}
	inventory, err := validatedInventorySummary(items, player)
	if err != nil {
		return MerchantInteractionPayload{}, err
	}
	payload.Inventory = inventory
	return payload, nil
}

func BuildMerchantTradeSucceededMessage(payload MerchantTradeSucceededPayload) (MerchantTradeSucceededMessage, error) {
	if !validProtocolID(payload.RequestID) || !validProtocolID(payload.PlacementID) ||
		!validProtocolID(payload.MerchantID) || !validProtocolID(payload.ItemID) {
		return MerchantTradeSucceededMessage{}, fmt.Errorf("merchant trade IDs are invalid")
	}
	switch payload.Direction {
	case MerchantTradeDirectionBuy:
		if payload.InventoryItemID != "" {
			return MerchantTradeSucceededMessage{}, fmt.Errorf("buy result contains an inventory item ID")
		}
	case MerchantTradeDirectionSell:
		if !validProtocolID(payload.InventoryItemID) {
			return MerchantTradeSucceededMessage{}, fmt.Errorf("sell result lacks an inventory item ID")
		}
	default:
		return MerchantTradeSucceededMessage{}, fmt.Errorf("merchant trade direction is invalid")
	}
	if payload.Quantity <= 0 || payload.UnitPrice <= 0 || payload.TotalPrice <= 0 ||
		int64(payload.UnitPrice)*int64(payload.Quantity) != int64(payload.TotalPrice) ||
		payload.TotalPrice > world.MaxCharacterCoins ||
		payload.Coins < 0 || payload.Coins > world.MaxCharacterCoins {
		return MerchantTradeSucceededMessage{}, fmt.Errorf("merchant trade amounts are invalid")
	}
	if err := validateInventorySummary(payload.Inventory); err != nil {
		return MerchantTradeSucceededMessage{}, err
	}
	return MerchantTradeSucceededMessage{Type: "merchant_trade_succeeded", Payload: payload}, nil
}

func BuildMerchantTradeFailedMessage(requestID, placementID string, direction MerchantTradeDirection, reason string) (MerchantTradeFailedMessage, error) {
	if direction != MerchantTradeDirectionBuy && direction != MerchantTradeDirectionSell {
		return MerchantTradeFailedMessage{}, fmt.Errorf("merchant trade direction is invalid")
	}
	if reason != "invalid_payload" && (!validProtocolID(requestID) || !validProtocolID(placementID)) {
		return MerchantTradeFailedMessage{}, fmt.Errorf("merchant failure IDs are invalid")
	}
	if reason == "invalid_payload" {
		if requestID != "" && !validProtocolID(requestID) {
			requestID = ""
		}
		if placementID != "" && !validProtocolID(placementID) {
			placementID = ""
		}
	}
	if !validMerchantFailureReason(reason) {
		return MerchantTradeFailedMessage{}, fmt.Errorf("merchant failure reason is invalid")
	}
	return MerchantTradeFailedMessage{
		Type:    "merchant_trade_failed",
		Payload: MerchantTradeFailedPayload{RequestID: requestID, PlacementID: placementID, Direction: direction, Reason: reason},
	}, nil
}

func validatedInventorySummary(
	items *content.ItemRegistry,
	player world.RuntimePlayer,
) ([]InventoryItemSummary, error) {
	summary, err := BuildInventorySummary(items, player.Inventory)
	if err != nil {
		return nil, err
	}
	if err := validateInventorySummary(summary); err != nil {
		return nil, err
	}
	return summary, nil
}

func validateInventorySummary(summary []InventoryItemSummary) error {
	itemIDs := make(map[string]struct{}, len(summary))
	for _, item := range summary {
		if !validProtocolID(item.InstanceID) || item.Quantity <= 0 || item.Quantity > character.MaxInventoryItemQuantity ||
			!validProtocolID(item.Definition.ItemID) {
			return fmt.Errorf("inventory summary is invalid")
		}
		if _, duplicate := itemIDs[item.Definition.ItemID]; duplicate {
			return fmt.Errorf("inventory summary contains duplicate item")
		}
		itemIDs[item.Definition.ItemID] = struct{}{}
	}
	return nil
}

func validProtocolID(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && len(value) <= 128
}

func validMerchantFailureReason(reason string) bool {
	switch reason {
	case "invalid_payload", "player_not_in_world", "npc_not_found", "trade_unavailable",
		"item_unavailable", "wrong_zone", "out_of_range", "player_dead",
		"insufficient_coins", "insufficient_quantity", "coin_limit", "inventory_limit":
		return true
	default:
		return false
	}
}
