package world

import (
	"errors"
	"reflect"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

const testShopKeeperPlacementID = "rookguard_shop_keeper_1"

func TestTradeWithMerchantBuysAndSellsAtomically(t *testing.T) {
	state, registry, player := merchantTestState(t)

	bought, err := state.TradeWithMerchant(MerchantTradeRequest{
		PlayerID: player.PlayerID, PlacementID: testShopKeeperPlacementID,
		Direction: MerchantTradeDirectionBuy, ItemID: "cloth_hood", Quantity: 2,
	}, registry)
	if err != nil {
		t.Fatal(err)
	}
	if bought.Coins != 0 || bought.TotalPrice != 2 || bought.InventoryItemID != "" ||
		inventoryQuantity(bought.Inventory, "cloth_hood") != 2 {
		t.Fatalf("unexpected buy result: %+v", bought)
	}

	state.Players[player.PlayerID].Coins = 0
	sold, err := state.TradeWithMerchant(MerchantTradeRequest{
		PlayerID: player.PlayerID, PlacementID: testShopKeeperPlacementID,
		Direction: MerchantTradeDirectionSell, InventoryItemID: "loot-stack", Quantity: 2,
	}, registry)
	if err != nil {
		t.Fatal(err)
	}
	if sold.Coins != 2 || sold.ItemID != "cloth_boots" || sold.InventoryItemID != "loot-stack" ||
		inventoryQuantity(sold.Inventory, "cloth_boots") != 1 {
		t.Fatalf("unexpected partial sale: %+v", sold)
	}
	sold, err = state.TradeWithMerchant(MerchantTradeRequest{
		PlayerID: player.PlayerID, PlacementID: testShopKeeperPlacementID,
		Direction: MerchantTradeDirectionSell, InventoryItemID: "loot-stack", Quantity: 1,
	}, registry)
	if err != nil || inventoryQuantity(sold.Inventory, "cloth_boots") != 0 ||
		sold.InventoryItemID != "loot-stack" {
		t.Fatalf("unexpected exact sale: result=%+v err=%v", sold, err)
	}
}

func TestTradeWithMerchantFailuresLeavePlayerUnchanged(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*State, *RuntimePlayer, *MerchantTradeRequest)
		err    error
	}{
		{name: "insufficient coins", mutate: func(_ *State, player *RuntimePlayer, request *MerchantTradeRequest) {
			player.Coins = 0
			request.Direction, request.ItemID = MerchantTradeDirectionBuy, "cloth_hood"
		}, err: ErrMerchantInsufficientCoins},
		{name: "insufficient quantity", mutate: func(_ *State, _ *RuntimePlayer, request *MerchantTradeRequest) {
			request.Direction, request.InventoryItemID, request.Quantity = MerchantTradeDirectionSell, "loot-stack", 4
		}, err: ErrMerchantInsufficientQuantity},
		{name: "out of range", mutate: func(_ *State, player *RuntimePlayer, request *MerchantTradeRequest) {
			player.Position = Position{X: 3, Y: 3}
			request.Direction, request.ItemID = MerchantTradeDirectionBuy, "cloth_hood"
		}, err: ErrMerchantOutOfRange},
		{name: "dead", mutate: func(_ *State, player *RuntimePlayer, request *MerchantTradeRequest) {
			player.CurrentHP = 0
			request.Direction, request.ItemID = MerchantTradeDirectionBuy, "cloth_hood"
		}, err: ErrMerchantPlayerDead},
		{name: "equipped only", mutate: func(_ *State, player *RuntimePlayer, request *MerchantTradeRequest) {
			player.Inventory = nil
			player.Equipment.Feet = "cloth_boots"
			request.Direction, request.InventoryItemID = MerchantTradeDirectionSell, "cloth_boots"
		}, err: ErrMerchantItemUnavailable},
		{name: "coin limit", mutate: func(_ *State, player *RuntimePlayer, request *MerchantTradeRequest) {
			player.Coins = MaxCharacterCoins
			request.Direction, request.InventoryItemID = MerchantTradeDirectionSell, "loot-stack"
		}, err: ErrMerchantCoinLimit},
		{name: "inventory limit", mutate: func(_ *State, player *RuntimePlayer, request *MerchantTradeRequest) {
			player.Coins = 1
			player.Inventory = []character.InventoryItem{{
				InstanceID: "hood-stack",
				ItemID:     "cloth_hood",
				Quantity:   character.MaxInventoryItemQuantity,
			}}
			request.Direction, request.ItemID = MerchantTradeDirectionBuy, "cloth_hood"
		}, err: ErrMerchantInventoryLimit},
		{name: "invalid fields", mutate: func(_ *State, _ *RuntimePlayer, request *MerchantTradeRequest) {
			request.Direction, request.ItemID, request.InventoryItemID = MerchantTradeDirectionBuy, "cloth_hood", "loot-stack"
		}, err: ErrMerchantInvalidRequest},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state, registry, player := merchantTestState(t)
			request := MerchantTradeRequest{
				PlayerID: player.PlayerID, PlacementID: testShopKeeperPlacementID, Quantity: 1,
			}
			test.mutate(state, player, &request)
			before := copyRuntimePlayer(player)
			if _, err := state.TradeWithMerchant(request, registry); !errors.Is(err, test.err) {
				t.Fatalf("error = %v, want %v", err, test.err)
			}
			after, _ := state.PlayerCopy(player.PlayerID)
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("failure mutated player:\nbefore=%+v\nafter=%+v", before, after)
			}
		})
	}
}

func TestTradeWithMerchantUsesSuppliedRegistryForCustomItem(t *testing.T) {
	defaultRegistry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	customItem, _ := defaultRegistry.Items().Get("cloth_hood")
	customItem.ItemID = "custom_hood"
	customItem.Name = "Custom Hood"
	price := 1
	registry, err := content.NewRegistry(content.RegistryDefinitions{
		Items: []content.ItemDefinition{customItem},
		NPCs: []content.NPCDefinition{{
			NPCID: "custom_shopkeeper", Name: "Custom Shopkeeper",
			BodyRadius: .35, InteractionDistance: 1, VisualID: "custom_shopkeeper",
			InteractionType: content.NPCInteractionTypeMerchant, InteractionContentID: "custom_merchant",
		}},
		Merchants: []content.MerchantDefinition{{
			ID: "custom_merchant", Greeting: "Welcome.",
			Items: []content.MerchantItemDefinition{{
				ItemID: "custom_hood", PlayerBuyPrice: &price, PlayerSellPrice: &price,
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	state := NewState()
	state.NPCs["custom_shopkeeper_1"] = &RuntimeNPC{
		PlacementID: "custom_shopkeeper_1",
		NPCID:       "custom_shopkeeper", ZoneID: ZoneRookGuard2,
		Position: Position{X: 0, Y: 0}, BodyRadius: .35,
	}
	player := &RuntimePlayer{
		PlayerID: "player", ZoneID: ZoneRookGuard2,
		Position: Position{X: 0, Y: 1}, CurrentHP: 100, Coins: 1,
	}
	state.Players[player.PlayerID] = player

	result, err := state.TradeWithMerchant(MerchantTradeRequest{
		PlayerID: player.PlayerID, PlacementID: "custom_shopkeeper_1",
		Direction: MerchantTradeDirectionBuy, ItemID: "custom_hood", Quantity: 1,
	}, registry)
	if err != nil {
		t.Fatal(err)
	}
	if result.ItemID != "custom_hood" || len(result.Inventory) != 1 ||
		result.Inventory[0].ItemID != "custom_hood" {
		t.Fatalf("custom registry trade failed: %+v", result)
	}
}

func merchantTestState(t *testing.T) (*State, *content.Registry, *RuntimePlayer) {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	state.NPCs[testShopKeeperPlacementID] = &RuntimeNPC{
		PlacementID: testShopKeeperPlacementID,
		NPCID:       content.NPCIDRookGuardShopKeeper, ZoneID: ZoneRookGuard2,
		Position: Position{X: 0, Y: 0}, BodyRadius: .35,
	}
	player := &RuntimePlayer{
		PlayerID: "player", ZoneID: ZoneRookGuard2, Position: Position{X: 0, Y: 1},
		CurrentHP: 100, Coins: 2,
		Inventory: []character.InventoryItem{{
			InstanceID: "loot-stack", ItemID: "cloth_boots", Quantity: 3,
		}},
	}
	state.Players[player.PlayerID] = player
	return state, registry, player
}

func inventoryQuantity(inventory []character.InventoryItem, itemID string) int {
	for _, item := range inventory {
		if item.ItemID == itemID {
			return item.Quantity
		}
	}
	return 0
}
