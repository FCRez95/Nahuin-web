package character

import (
	"reflect"
	"testing"

	"nahuin/server/internal/content"
)

func TestEquipItemTransfersSelectedAndDisplacedItemsAtomically(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	inventory := []InventoryItem{
		{InstanceID: "axe-stack", ItemID: "training_axe", Quantity: 2},
		{InstanceID: "boots-stack", ItemID: "cloth_boots", Quantity: 1},
	}
	equipment := content.PlayerEquipment{MainHand: "training_sword"}

	if !EquipItem(
		registry.Items(),
		&inventory,
		&equipment,
		Progress{Level: 1},
		nil,
		"axe-stack",
		content.EquipmentSlotMainHand,
	) {
		t.Fatal("equip failed")
	}

	wantInventory := []InventoryItem{
		{InstanceID: "axe-stack", ItemID: "training_axe", Quantity: 1},
		{InstanceID: "boots-stack", ItemID: "cloth_boots", Quantity: 1},
		{InstanceID: "training_sword", ItemID: "training_sword", Quantity: 1},
	}
	if !reflect.DeepEqual(inventory, wantInventory) || equipment.MainHand != "training_axe" {
		t.Fatalf("unexpected equip result: inventory=%+v equipment=%+v", inventory, equipment)
	}
}

func TestEquipItemFailuresDoNotMutateInventoryOrEquipment(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		inventory []InventoryItem
		equipment content.PlayerEquipment
		level     Progress
		stackID   string
		slot      content.EquipmentSlot
	}{
		{
			name:      "invalid slot",
			inventory: []InventoryItem{{InstanceID: "axe", ItemID: "training_axe", Quantity: 1}},
			level:     Progress{Level: 1},
			stackID:   "axe",
			slot:      content.EquipmentSlotHead,
		},
		{
			name:      "level too low",
			inventory: []InventoryItem{{InstanceID: "axe", ItemID: "training_axe", Quantity: 1}},
			level:     Progress{},
			stackID:   "axe",
			slot:      content.EquipmentSlotMainHand,
		},
		{
			name: "displaced stack at limit",
			inventory: []InventoryItem{
				{InstanceID: "axe", ItemID: "training_axe", Quantity: 1},
				{InstanceID: "sword", ItemID: "training_sword", Quantity: MaxInventoryItemQuantity},
			},
			equipment: content.PlayerEquipment{MainHand: "training_sword"},
			level:     Progress{Level: 1},
			stackID:   "axe",
			slot:      content.EquipmentSlotMainHand,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			inventory := append([]InventoryItem(nil), test.inventory...)
			equipment := test.equipment
			beforeInventory := append([]InventoryItem(nil), inventory...)
			beforeEquipment := equipment

			if EquipItem(registry.Items(), &inventory, &equipment, test.level, nil, test.stackID, test.slot) {
				t.Fatal("invalid equip succeeded")
			}
			if !reflect.DeepEqual(inventory, beforeInventory) || equipment != beforeEquipment {
				t.Fatalf("failure mutated state: inventory=%+v equipment=%+v", inventory, equipment)
			}
		})
	}
}

func TestEquipItemRequiresDualWieldingForOffHandWeapon(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	inventory := []InventoryItem{{InstanceID: "swords", ItemID: "training_sword", Quantity: 2}}
	equipment := content.PlayerEquipment{OffHand: "wooden_shield"}
	beforeInventory := append([]InventoryItem(nil), inventory...)
	beforeEquipment := equipment

	if EquipItem(
		registry.Items(),
		&inventory,
		&equipment,
		Progress{Level: 1},
		nil,
		"swords",
		content.EquipmentSlotOffHand,
	) {
		t.Fatal("unlearned character equipped an off-hand weapon")
	}
	if !reflect.DeepEqual(inventory, beforeInventory) || equipment != beforeEquipment {
		t.Fatalf("skill failure mutated state: inventory=%+v equipment=%+v", inventory, equipment)
	}

	skills := Skills{DualWielding: NewProgressPointer(1, ExperienceToNextSkillLevel(1))}
	if !EquipItem(
		registry.Items(),
		&inventory,
		&equipment,
		Progress{Level: 1},
		&skills,
		"swords",
		content.EquipmentSlotOffHand,
	) {
		t.Fatal("learned character could not equip an off-hand weapon")
	}
	if equipment.OffHand != "training_sword" ||
		inventoryQuantityForEquipmentTest(inventory, "training_sword") != 1 ||
		inventoryQuantityForEquipmentTest(inventory, "wooden_shield") != 1 {
		t.Fatalf("unexpected learned equip result: inventory=%+v equipment=%+v", inventory, equipment)
	}
}

func inventoryQuantityForEquipmentTest(inventory []InventoryItem, itemID string) int {
	for _, item := range inventory {
		if item.ItemID == itemID {
			return item.Quantity
		}
	}
	return 0
}

func TestUnequipItemIsAtomicAtInventoryLimit(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	inventory := []InventoryItem{{
		InstanceID: "shield-stack", ItemID: "wooden_shield", Quantity: MaxInventoryItemQuantity,
	}}
	equipment := content.PlayerEquipment{OffHand: "wooden_shield"}
	before := append([]InventoryItem(nil), inventory...)

	if UnequipItem(registry.Items(), &inventory, &equipment, content.EquipmentSlotOffHand) {
		t.Fatal("unequip beyond inventory limit succeeded")
	}
	if !reflect.DeepEqual(inventory, before) || equipment.OffHand != "wooden_shield" {
		t.Fatalf("failed unequip mutated state: inventory=%+v equipment=%+v", inventory, equipment)
	}

	inventory[0].Quantity--
	if !UnequipItem(registry.Items(), &inventory, &equipment, content.EquipmentSlotOffHand) {
		t.Fatal("valid unequip failed")
	}
	if inventory[0].Quantity != MaxInventoryItemQuantity || equipment.OffHand != "" {
		t.Fatalf("unexpected unequip result: inventory=%+v equipment=%+v", inventory, equipment)
	}
}
