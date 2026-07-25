package content

import (
	"reflect"
	"strings"
	"testing"
)

func intPointer(value int) *int {
	return &value
}

func validMerchant(id string) MerchantDefinition {
	return MerchantDefinition{
		ID:       id,
		Greeting: "Welcome.",
		Items: []MerchantItemDefinition{{
			ItemID:          "cloth_hood",
			PlayerBuyPrice:  intPointer(2),
			PlayerSellPrice: intPointer(1),
		}},
	}
}

func TestMerchantRegistryValidatesAndCopiesDefinitions(t *testing.T) {
	buyOnly := validMerchant("merchant-z")
	buyOnly.Items[0].PlayerSellPrice = nil
	sellOnly := validMerchant("merchant-a")
	sellOnly.Items[0].ItemID = "cloth_tunic"
	sellOnly.Items[0].PlayerBuyPrice = nil
	registry, err := NewMerchantRegistry([]MerchantDefinition{buyOnly, sellOnly})
	if err != nil {
		t.Fatal(err)
	}
	all := registry.All()
	if got := []string{all[0].ID, all[1].ID}; !reflect.DeepEqual(got, []string{"merchant-a", "merchant-z"}) {
		t.Fatalf("merchant order = %v", got)
	}
	*buyOnly.Items[0].PlayerBuyPrice = 99
	buyOnly.Items[0].ItemID = "mutated"
	got, ok := registry.Get("merchant-z")
	if !ok || got.Items[0].ItemID != "cloth_hood" || *got.Items[0].PlayerBuyPrice != 2 {
		t.Fatalf("registry retained caller state: %+v", got)
	}
	*got.Items[0].PlayerBuyPrice = 88
	got.Items[0].ItemID = "mutated_again"
	again, _ := registry.Get("merchant-z")
	if again.Items[0].ItemID != "cloth_hood" || *again.Items[0].PlayerBuyPrice != 2 {
		t.Fatalf("lookup leaked registry state: %+v", again)
	}
}

func TestMerchantRegistryRejectsInvalidDefinitions(t *testing.T) {
	tests := map[string]func(*MerchantDefinition){
		"blank ID":       func(value *MerchantDefinition) { value.ID = "" },
		"spaced ID":      func(value *MerchantDefinition) { value.ID = " merchant " },
		"blank greeting": func(value *MerchantDefinition) { value.Greeting = "" },
		"empty items":    func(value *MerchantDefinition) { value.Items = nil },
		"unknown item":   func(value *MerchantDefinition) { value.Items[0].ItemID = "missing" },
		"duplicate item": func(value *MerchantDefinition) { value.Items = append(value.Items, value.Items[0]) },
		"no direction": func(value *MerchantDefinition) {
			value.Items[0].PlayerBuyPrice, value.Items[0].PlayerSellPrice = nil, nil
		},
		"zero buy price":  func(value *MerchantDefinition) { value.Items[0].PlayerBuyPrice = intPointer(0) },
		"negative buy":    func(value *MerchantDefinition) { value.Items[0].PlayerBuyPrice = intPointer(-1) },
		"zero sell price": func(value *MerchantDefinition) { value.Items[0].PlayerSellPrice = intPointer(0) },
		"negative sell":   func(value *MerchantDefinition) { value.Items[0].PlayerSellPrice = intPointer(-1) },
		"blank item ID":   func(value *MerchantDefinition) { value.Items[0].ItemID = "" },
		"spaced item ID":  func(value *MerchantDefinition) { value.Items[0].ItemID = " cloth_hood " },
		"oversized greeting": func(value *MerchantDefinition) {
			value.Greeting = strings.Repeat("x", maxDialogueTextBytes+1)
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			value := validMerchant("merchant")
			mutate(&value)
			if _, err := NewMerchantRegistry([]MerchantDefinition{value}); err == nil {
				t.Fatal("expected invalid definition to fail")
			}
		})
	}
	value := validMerchant("merchant")
	if _, err := NewMerchantRegistry([]MerchantDefinition{value, value}); err == nil {
		t.Fatal("duplicate merchant IDs must fail")
	}
}

func TestDefaultShopKeeperMerchantContentIsCanonical(t *testing.T) {
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	npc, ok := registry.NPCs().Get(NPCIDRookGuardShopKeeper)
	if !ok || npc.Name != "Shop Keeper" || npc.BodyRadius != .35 || npc.InteractionDistance != 1 ||
		npc.VisualID != NPCIDRookGuardShopKeeper || npc.InteractionType != NPCInteractionTypeMerchant ||
		npc.InteractionContentID != MerchantIDRookGuardShopKeeper {
		t.Fatalf("unexpected Shop Keeper: %+v", npc)
	}
	merchant, ok := registry.Merchants().Get(MerchantIDRookGuardShopKeeper)
	if !ok || merchant.Greeting != "Buy what you need, or sell what you no longer need." {
		t.Fatalf("unexpected merchant: %+v", merchant)
	}
	want := []string{
		"cloth_hood", "cloth_tunic", "cloth_pants", "cloth_boots", "training_sword",
		"training_axe", "battle_axe", "training_club", "training_spear", "wooden_shield",
	}
	if len(merchant.Items) != len(want) {
		t.Fatalf("catalog size = %d", len(merchant.Items))
	}
	for index, item := range merchant.Items {
		if item.ItemID != want[index] || item.PlayerBuyPrice == nil || *item.PlayerBuyPrice != 1 ||
			item.PlayerSellPrice == nil || *item.PlayerSellPrice != 1 {
			t.Fatalf("catalog item %d = %+v", index, item)
		}
		if item.PlayerBuyPrice == item.PlayerSellPrice {
			t.Fatalf("catalog item %d shares buy and sell pointers", index)
		}
	}
}

func TestRegistryRequiresMerchantCrossReference(t *testing.T) {
	definitions := merchantContent()
	if _, err := NewRegistry(nil, definitions.npcs, nil, nil, nil, nil, nil, definitions.merchants); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRegistry(nil, definitions.npcs, nil, nil, nil, nil, nil, nil); err == nil ||
		!strings.Contains(err.Error(), "references missing merchant") {
		t.Fatalf("missing merchant error = %v", err)
	}
	definitions.npcs[0].InteractionContentID = "missing"
	if _, err := NewRegistry(nil, definitions.npcs, nil, nil, nil, nil, nil, definitions.merchants); err == nil ||
		!strings.Contains(err.Error(), "references missing merchant") {
		t.Fatalf("wrong merchant error = %v", err)
	}
}
