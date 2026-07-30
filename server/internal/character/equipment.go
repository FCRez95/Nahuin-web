package character

import "nahuin/server/internal/content"

func EquipItem(
	items *content.ItemRegistry,
	inventory *[]InventoryItem,
	equipment *content.PlayerEquipment,
	characterLevel Progress,
	skills *Skills,
	inventoryItemID string,
	slot content.EquipmentSlot,
) bool {
	if items == nil || inventory == nil || equipment == nil {
		return false
	}

	candidateInventory := append([]InventoryItem(nil), (*inventory)...)
	if err := AddInventoryQuantities(&candidateInventory, nil); err != nil {
		return false
	}
	candidateEquipment := *equipment

	inventoryItem, ok := TakeInventoryItem(&candidateInventory, inventoryItemID)
	if !ok {
		return false
	}

	definition, ok := items.Get(inventoryItem.ItemID)
	if !ok {
		return false
	}

	if !CanEquipItemInSlot(definition, slot, skills) {
		return false
	}

	if characterLevel.Level < definition.Equipment.RequiredLevel {
		return false
	}

	oldItemID := candidateEquipment.ItemIDForSlot(slot)

	if !candidateEquipment.SetItemIDForSlot(slot, definition.ItemID) {
		return false
	}

	if oldItemID != "" {
		oldDefinition, oldExists := items.Get(oldItemID)
		if !oldExists {
			return false
		}
		if err := AddItemDefinitionToInventory(&candidateInventory, oldDefinition, 1); err != nil {
			return false
		}
	}

	*inventory = candidateInventory
	*equipment = candidateEquipment
	return true
}

func CanEquipItemInSlot(
	definition content.ItemDefinition,
	slot content.EquipmentSlot,
	skills *Skills,
) bool {
	if !definition.CanEquipIn(slot) {
		return false
	}
	if slot == content.EquipmentSlotOffHand &&
		definition.IsWeapon() &&
		!HasLearnedSkill(skills, content.SkillIDDualWielding) {
		return false
	}
	return true
}

func UnequipItem(
	items *content.ItemRegistry,
	inventory *[]InventoryItem,
	equipment *content.PlayerEquipment,
	slot content.EquipmentSlot,
) bool {
	if items == nil || inventory == nil || equipment == nil {
		return false
	}

	candidateInventory := append([]InventoryItem(nil), (*inventory)...)
	if err := AddInventoryQuantities(&candidateInventory, nil); err != nil {
		return false
	}
	candidateEquipment := *equipment

	itemID := candidateEquipment.ItemIDForSlot(slot)
	if itemID == "" {
		return false
	}

	definition, ok := items.Get(itemID)
	if !ok {
		return false
	}

	if err := AddItemDefinitionToInventory(&candidateInventory, definition, 1); err != nil {
		return false
	}
	if !candidateEquipment.SetItemIDForSlot(slot, "") {
		return false
	}

	*inventory = candidateInventory
	*equipment = candidateEquipment
	return true
}
