package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func TestMerchantInteractionAndTradePayloadsAreCanonical(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	merchant, _ := registry.Merchants().Get(content.MerchantIDRookGuardShopKeeper)
	player := world.RuntimePlayer{Coins: 1_000, Inventory: []character.InventoryItem{{
		InstanceID: "stack", ItemID: "cloth_boots", Quantity: 2,
	}}}
	interaction, err := BuildMerchantInteractionPayload(registry.Items(), merchant, player)
	if err != nil {
		t.Fatal(err)
	}
	if interaction.Coins != 1_000 || len(interaction.Items) != 11 ||
		interaction.Items[0].Definition.ItemID != "cloth_hood" ||
		len(interaction.Inventory) != 1 {
		t.Fatalf("unexpected interaction: %+v", interaction)
	}
	potion := interaction.Items[10]
	if potion.Definition.ItemID != "weak_health_potion" ||
		potion.Definition.ItemKind != content.ItemKindConsumable ||
		potion.Definition.Consumable == nil ||
		potion.Definition.Consumable.HealthRestoreAmount != 25 ||
		potion.PlayerBuyPrice == nil || *potion.PlayerBuyPrice != 1 ||
		potion.PlayerSellPrice == nil || *potion.PlayerSellPrice != 1 {
		t.Fatalf("unexpected potion projection: %+v", potion)
	}
	message, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{}, NPCInteractionPayload{
		Type: content.NPCInteractionTypeMerchant, Merchant: &interaction,
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(message)
	if !strings.Contains(string(encoded), `"type":"merchant"`) ||
		strings.Contains(string(encoded), `"dialogue"`) ||
		strings.Contains(string(encoded), `"information"`) {
		t.Fatalf("merchant discriminant leaked another branch: %s", encoded)
	}
}

func TestMerchantTradeBuildersEnforceDirectionAndClosedReasons(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Items().Get("cloth_boots")
	inventory := []InventoryItemSummary{{
		InstanceID: "stack", Quantity: 1, Definition: definition,
	}}
	buy := MerchantTradeSucceededPayload{
		RequestID: "request", NPCID: "npc", MerchantID: "merchant",
		Direction: MerchantTradeDirectionBuy, ItemID: "cloth_boots",
		Quantity: 1, UnitPrice: 1, TotalPrice: 1, Inventory: inventory,
	}
	if _, err := BuildMerchantTradeSucceededMessage(buy); err != nil {
		t.Fatal(err)
	}
	sell := buy
	sell.Direction = MerchantTradeDirectionSell
	sell.InventoryItemID = "stack"
	if _, err := BuildMerchantTradeSucceededMessage(sell); err != nil {
		t.Fatal(err)
	}
	sell.InventoryItemID = ""
	if _, err := BuildMerchantTradeSucceededMessage(sell); err == nil {
		t.Fatal("sell without stack identity must fail")
	}
	if _, err := BuildMerchantTradeFailedMessage("request", "npc", MerchantTradeDirectionBuy, "unknown"); err == nil {
		t.Fatal("unknown public reason must fail")
	}
	failure, err := BuildMerchantTradeFailedMessage(strings.Repeat("x", 129), "npc", MerchantTradeDirectionBuy, "invalid_payload")
	if err != nil || failure.Payload.RequestID != "" {
		t.Fatalf("invalid payload did not sanitize ID: %+v err=%v", failure, err)
	}
	if _, err := BuildMerchantTradeFailedMessage(
		"request",
		"npc",
		MerchantTradeDirectionBuy,
		"inventory_limit",
	); err != nil {
		t.Fatalf("inventory-limit failure was rejected: %v", err)
	}

	buy.Inventory[0].Quantity = character.MaxInventoryItemQuantity
	if _, err := BuildMerchantTradeSucceededMessage(buy); err != nil {
		t.Fatalf("exact maximum inventory quantity was rejected: %v", err)
	}
	buy.Inventory[0].Quantity++
	if _, err := BuildMerchantTradeSucceededMessage(buy); err == nil {
		t.Fatal("inventory quantity above technical maximum was accepted")
	}
}

func TestMerchantInteractionPropagatesInventoryProjectionFailure(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	merchant, _ := registry.Merchants().Get(content.MerchantIDRookGuardShopKeeper)
	player := world.RuntimePlayer{Inventory: []character.InventoryItem{{
		InstanceID: "unknown", ItemID: "missing", Quantity: 1,
	}}}
	if _, err := BuildMerchantInteractionPayload(registry.Items(), merchant, player); err == nil {
		t.Fatal("merchant interaction hid an unknown inventory item")
	}
}
