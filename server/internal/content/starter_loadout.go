package content

import "fmt"

func NewStarterEquipment() PlayerEquipment {
	return PlayerEquipment{
		Head:     "cloth_hood",
		Chest:    "cloth_tunic",
		Legs:     "cloth_pants",
		Feet:     "cloth_boots",
		MainHand: "training_axe",
		OffHand:  "wooden_shield",
	}
}

func ValidateStarterEquipment(items *ItemRegistry) error {
	if items == nil {
		return fmt.Errorf("item registry is required")
	}
	equipment := NewStarterEquipment()
	for _, slot := range []EquipmentSlot{
		EquipmentSlotHead,
		EquipmentSlotChest,
		EquipmentSlotLegs,
		EquipmentSlotFeet,
		EquipmentSlotMainHand,
		EquipmentSlotOffHand,
	} {
		itemID := equipment.ItemIDForSlot(slot)
		item, ok := items.Get(itemID)
		if !ok {
			return fmt.Errorf(
				"starter equipment slot %q references missing item %q",
				slot,
				itemID,
			)
		}
		if !item.CanEquipIn(slot) {
			return fmt.Errorf(
				"starter item %q cannot be equipped in slot %q",
				itemID,
				slot,
			)
		}
	}
	return nil
}
