package character

import "nahuin/server/internal/content"

type InventoryItem struct {
	InstanceID string           `json:"instanceId"`
	ItemID     string           `json:"itemId"`
	Name       string           `json:"name"`
	ItemType   content.ItemType `json:"itemType"`
	Quantity   int              `json:"quantity"`
}

func AddInventoryItem(inventory *[]InventoryItem, item InventoryItem) {
	if inventory == nil || item.Quantity <= 0 {
		return
	}

	for index := range *inventory {
		if (*inventory)[index].ItemID == item.ItemID {
			(*inventory)[index].Quantity += item.Quantity
			return
		}
	}

	*inventory = append(*inventory, item)
}

func TakeInventoryItem(inventory *[]InventoryItem, inventoryItemID string) (InventoryItem, bool) {
	if inventory == nil || inventoryItemID == "" {
		return InventoryItem{}, false
	}

	for index := range *inventory {
		if (*inventory)[index].InstanceID != inventoryItemID {
			continue
		}

		item := (*inventory)[index]
		item.Quantity = 1

		(*inventory)[index].Quantity--

		if (*inventory)[index].Quantity <= 0 {
			*inventory = append((*inventory)[:index], (*inventory)[index+1:]...)
		}

		return item, true
	}

	return InventoryItem{}, false
}

func AddItemDefinitionToInventory(inventory *[]InventoryItem, definition content.ItemDefinition, quantity int) {
	if inventory == nil || quantity <= 0 {
		return
	}

	AddInventoryItem(inventory, InventoryItem{
		InstanceID: definition.ItemID,
		ItemID:     definition.ItemID,
		Name:       definition.Name,
		ItemType:   definition.ItemType,
		Quantity:   quantity,
	})
}
