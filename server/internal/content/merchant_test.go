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
	buyOnly := validMerchant("merchant_z")
	buyOnly.Items[0].PlayerSellPrice = nil
	sellOnly := validMerchant("merchant_a")
	sellOnly.Items[0].ItemID = "cloth_tunic"
	sellOnly.Items[0].PlayerBuyPrice = nil
	registry, err := NewMerchantRegistry([]MerchantDefinition{buyOnly, sellOnly})
	if err != nil {
		t.Fatal(err)
	}
	all := registry.All()
	if got := []string{all[0].ID, all[1].ID}; !reflect.DeepEqual(got, []string{"merchant_a", "merchant_z"}) {
		t.Fatalf("merchant order = %v", got)
	}
	*buyOnly.Items[0].PlayerBuyPrice = 99
	buyOnly.Items[0].ItemID = "mutated"
	got, ok := registry.Get("merchant_z")
	if !ok || got.Items[0].ItemID != "cloth_hood" || *got.Items[0].PlayerBuyPrice != 2 {
		t.Fatalf("registry retained caller state: %+v", got)
	}
	*got.Items[0].PlayerBuyPrice = 88
	got.Items[0].ItemID = "mutated_again"
	again, _ := registry.Get("merchant_z")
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

func TestRegistryRequiresMerchantCrossReference(t *testing.T) {
	item := validEquipmentItem(
		"cloth_hood",
		EquipmentTypeHelmet,
		EquipmentSlotHead,
	)
	npc := NPCDefinition{
		NPCID:                "shopkeeper",
		Name:                 "Shopkeeper",
		BodyRadius:           .35,
		InteractionDistance:  1,
		VisualID:             "shopkeeper",
		InteractionType:      NPCInteractionTypeMerchant,
		InteractionContentID: "merchant",
	}
	merchant := validMerchant("merchant")
	if _, err := NewRegistry(RegistryDefinitions{
		Items:     []ItemDefinition{item},
		NPCs:      []NPCDefinition{npc},
		Merchants: []MerchantDefinition{merchant},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRegistry(RegistryDefinitions{
		Items: []ItemDefinition{item},
		NPCs:  []NPCDefinition{npc},
	}); err == nil ||
		!strings.Contains(err.Error(), "references missing merchant") {
		t.Fatalf("missing merchant error = %v", err)
	}
	npc.InteractionContentID = "missing"
	if _, err := NewRegistry(RegistryDefinitions{
		Items:     []ItemDefinition{item},
		NPCs:      []NPCDefinition{npc},
		Merchants: []MerchantDefinition{merchant},
	}); err == nil ||
		!strings.Contains(err.Error(), "references missing merchant") {
		t.Fatalf("wrong merchant error = %v", err)
	}
}
