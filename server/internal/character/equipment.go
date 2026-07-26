package character

import "nahuin/server/internal/content"

func EquipItem(
	items *content.ItemRegistry,
	inventory *[]InventoryItem,
	equipment *content.PlayerEquipment,
	characterLevel Progress,
	inventoryItemID string,
	slot content.EquipmentSlot,
) bool {
	if inventory == nil || equipment == nil {
		return false
	}

	inventoryItem, ok := TakeInventoryItem(inventory, inventoryItemID)
	if !ok {
		return false
	}

	definition, ok := items.Get(inventoryItem.ItemID)
	if !ok {
		return false
	}

	if !definition.CanEquipIn(slot) {
		AddItemDefinitionToInventory(inventory, definition, 1)
		return false
	}

	if characterLevel.Level < definition.Equipment.RequiredLevel {
		AddItemDefinitionToInventory(inventory, definition, 1)
		return false
	}

	oldItemID := equipment.ItemIDForSlot(slot)

	if !equipment.SetItemIDForSlot(slot, definition.ItemID) {
		AddItemDefinitionToInventory(inventory, definition, 1)
		return false
	}

	if oldItemID != "" {
		oldDefinition, oldExists := items.Get(oldItemID)
		if oldExists {
			AddItemDefinitionToInventory(inventory, oldDefinition, 1)
		}
	}

	return true
}

func UnequipItem(
	items *content.ItemRegistry,
	inventory *[]InventoryItem,
	equipment *content.PlayerEquipment,
	slot content.EquipmentSlot,
) bool {
	if inventory == nil || equipment == nil {
		return false
	}

	itemID := equipment.ItemIDForSlot(slot)
	if itemID == "" {
		return false
	}

	definition, ok := items.Get(itemID)
	if !ok {
		return false
	}

	if !equipment.SetItemIDForSlot(slot, "") {
		return false
	}

	AddItemDefinitionToInventory(inventory, definition, 1)

	return true
}
