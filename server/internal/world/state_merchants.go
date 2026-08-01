package world

import (
	"errors"
	"math"
	"strings"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

var (
	ErrMerchantRegistryUnavailable  = errors.New("merchant registry is unavailable")
	ErrMerchantPlayerNotFound       = errors.New("merchant player not found")
	ErrMerchantNPCNotFound          = errors.New("merchant NPC not found")
	ErrMerchantTradeUnavailable     = errors.New("merchant trade is unavailable")
	ErrMerchantItemUnavailable      = errors.New("merchant item is unavailable")
	ErrMerchantWrongZone            = errors.New("merchant NPC is in another zone")
	ErrMerchantOutOfRange           = errors.New("merchant NPC is out of range")
	ErrMerchantPlayerDead           = errors.New("dead player cannot trade")
	ErrMerchantInvalidRequest       = errors.New("merchant request is invalid")
	ErrMerchantInsufficientCoins    = errors.New("merchant purchase has insufficient coins")
	ErrMerchantInsufficientQuantity = errors.New("merchant sale has insufficient quantity")
	ErrMerchantCoinLimit            = errors.New("merchant sale exceeds the coin limit")
	ErrMerchantInventoryLimit       = errors.New("merchant purchase exceeds the inventory quantity limit")
)

type MerchantTradeDirection string

const (
	MerchantTradeDirectionBuy  MerchantTradeDirection = "buy"
	MerchantTradeDirectionSell MerchantTradeDirection = "sell"
)

type MerchantTradeRequest struct {
	PlayerID        string
	PlacementID     string
	Direction       MerchantTradeDirection
	ItemID          string
	InventoryItemID string
	Quantity        int
}

type MerchantTradeResult struct {
	PlayerID        string
	PlacementID     string
	MerchantID      string
	Direction       MerchantTradeDirection
	ItemID          string
	InventoryItemID string
	Quantity        int
	UnitPrice       int
	TotalPrice      int
	Coins           int
	Inventory       []character.InventoryItem
}

func (s *State) TradeWithMerchant(request MerchantTradeRequest, registry *content.Registry) (MerchantTradeResult, error) {
	if s == nil {
		return MerchantTradeResult{}, ErrMerchantRegistryUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if registry == nil || registry.Items() == nil || registry.NPCs() == nil || registry.Merchants() == nil {
		return MerchantTradeResult{}, ErrMerchantRegistryUnavailable
	}
	player := s.Players[request.PlayerID]
	if player == nil {
		return MerchantTradeResult{}, ErrMerchantPlayerNotFound
	}
	npc := s.NPCs[request.PlacementID]
	if npc == nil {
		return MerchantTradeResult{}, ErrMerchantNPCNotFound
	}
	npcDefinition, ok := registry.NPCs().Get(npc.NPCID)
	if !ok || npcDefinition.InteractionType != content.NPCInteractionTypeMerchant {
		return MerchantTradeResult{}, ErrMerchantTradeUnavailable
	}
	merchant, ok := registry.Merchants().Get(npcDefinition.InteractionContentID)
	if !ok {
		return MerchantTradeResult{}, ErrMerchantTradeUnavailable
	}
	if player.ZoneID == "" || player.ZoneID != npc.ZoneID {
		return MerchantTradeResult{}, ErrMerchantWrongZone
	}
	if DistanceBetween(player.Position, npc.Position) > npcDefinition.InteractionDistance {
		return MerchantTradeResult{}, ErrMerchantOutOfRange
	}
	if player.CurrentHP <= 0 {
		return MerchantTradeResult{}, ErrMerchantPlayerDead
	}
	if request.Quantity <= 0 || request.Quantity > MaxCharacterCoins {
		return MerchantTradeResult{}, ErrMerchantInvalidRequest
	}
	candidatePlayer := copyRuntimePlayer(player)

	var result MerchantTradeResult
	var err error
	switch request.Direction {
	case MerchantTradeDirectionBuy:
		if !validMerchantRequestID(request.ItemID) || request.InventoryItemID != "" {
			return MerchantTradeResult{}, ErrMerchantInvalidRequest
		}
		result, err = tradeBuyLocked(&candidatePlayer, npc, merchant, request, registry.Items())
	case MerchantTradeDirectionSell:
		if request.ItemID != "" || !validMerchantRequestID(request.InventoryItemID) {
			return MerchantTradeResult{}, ErrMerchantInvalidRequest
		}
		result, err = tradeSellLocked(&candidatePlayer, npc, merchant, request, registry.Items())
	default:
		return MerchantTradeResult{}, ErrMerchantTradeUnavailable
	}
	if err != nil {
		return MerchantTradeResult{}, err
	}
	s.EnsurePlayerPersistenceRevisionAvailableLocked(&candidatePlayer)
	s.AdvancePlayerPersistenceRevisionLocked(&candidatePlayer)
	*player = candidatePlayer
	return result, nil
}

func tradeBuyLocked(
	player *RuntimePlayer,
	npc *RuntimeNPC,
	merchant content.MerchantDefinition,
	request MerchantTradeRequest,
	items *content.ItemRegistry,
) (MerchantTradeResult, error) {
	item, ok := merchantItem(merchant, request.ItemID)
	if !ok || item.PlayerBuyPrice == nil {
		return MerchantTradeResult{}, ErrMerchantItemUnavailable
	}
	definition, ok := items.Get(item.ItemID)
	if !ok {
		return MerchantTradeResult{}, ErrMerchantItemUnavailable
	}
	total, ok := merchantTotal(*item.PlayerBuyPrice, request.Quantity)
	if !ok {
		return MerchantTradeResult{}, ErrMerchantInvalidRequest
	}
	if player.Coins < total {
		return MerchantTradeResult{}, ErrMerchantInsufficientCoins
	}
	candidateInventory := append([]character.InventoryItem(nil), player.Inventory...)
	if err := character.AddItemDefinitionToInventory(&candidateInventory, definition, request.Quantity); err != nil {
		if errors.Is(err, character.ErrInventoryQuantityLimit) {
			return MerchantTradeResult{}, ErrMerchantInventoryLimit
		}
		return MerchantTradeResult{}, ErrMerchantTradeUnavailable
	}

	player.Coins -= total
	player.Inventory = candidateInventory
	return merchantTradeResult(player, npc, merchant.ID, request.Direction, definition.ItemID, "", request.Quantity, *item.PlayerBuyPrice, total), nil
}

func tradeSellLocked(
	player *RuntimePlayer,
	npc *RuntimeNPC,
	merchant content.MerchantDefinition,
	request MerchantTradeRequest,
	items *content.ItemRegistry,
) (MerchantTradeResult, error) {
	var stack character.InventoryItem
	found := false
	for _, candidate := range player.Inventory {
		if candidate.InstanceID == request.InventoryItemID {
			stack, found = candidate, true
			break
		}
	}
	if !found {
		return MerchantTradeResult{}, ErrMerchantItemUnavailable
	}
	item, ok := merchantItem(merchant, stack.ItemID)
	if !ok || item.PlayerSellPrice == nil {
		return MerchantTradeResult{}, ErrMerchantItemUnavailable
	}
	if _, ok := items.Get(stack.ItemID); !ok {
		return MerchantTradeResult{}, ErrMerchantItemUnavailable
	}
	if stack.Quantity < request.Quantity {
		return MerchantTradeResult{}, ErrMerchantInsufficientQuantity
	}
	total, ok := merchantTotal(*item.PlayerSellPrice, request.Quantity)
	if !ok {
		return MerchantTradeResult{}, ErrMerchantInvalidRequest
	}
	if int64(player.Coins)+int64(total) > int64(MaxCharacterCoins) {
		return MerchantTradeResult{}, ErrMerchantCoinLimit
	}

	if _, ok := character.TakeInventoryItemQuantity(&player.Inventory, request.InventoryItemID, request.Quantity); !ok {
		return MerchantTradeResult{}, ErrMerchantInsufficientQuantity
	}
	player.Coins += total
	return merchantTradeResult(player, npc, merchant.ID, request.Direction, stack.ItemID, stack.InstanceID, request.Quantity, *item.PlayerSellPrice, total), nil
}

func merchantTradeResult(player *RuntimePlayer, npc *RuntimeNPC, merchantID string, direction MerchantTradeDirection, itemID, inventoryItemID string, quantity, unitPrice, total int) MerchantTradeResult {
	return MerchantTradeResult{
		PlayerID: player.PlayerID, PlacementID: npc.PlacementID, MerchantID: merchantID, Direction: direction,
		ItemID: itemID, InventoryItemID: inventoryItemID, Quantity: quantity, UnitPrice: unitPrice,
		TotalPrice: total, Coins: player.Coins,
		Inventory: append([]character.InventoryItem(nil), player.Inventory...),
	}
}

func merchantItem(merchant content.MerchantDefinition, itemID string) (content.MerchantItemDefinition, bool) {
	for _, item := range merchant.Items {
		if item.ItemID == itemID {
			return item, true
		}
	}
	return content.MerchantItemDefinition{}, false
}

func merchantTotal(unitPrice, quantity int) (int, bool) {
	if unitPrice <= 0 || quantity <= 0 {
		return 0, false
	}
	total := int64(unitPrice) * int64(quantity)
	if total <= 0 || total > int64(MaxCharacterCoins) || total > int64(math.MaxInt) {
		return 0, false
	}
	return int(total), true
}

func validMerchantRequestID(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && len(value) <= 128
}
