package character

import (
	"errors"
	"strings"

	"nahuin/server/internal/content"
)

const MaxInventoryItemQuantity = content.MaxLootQuantity

var (
	ErrInvalidInventoryMutation = errors.New("inventory mutation is invalid")
	ErrInventoryQuantityLimit   = errors.New("inventory quantity limit exceeded")
)

type InventoryItem struct {
	InstanceID string `json:"instanceId"`
	ItemID     string `json:"itemId"`
	Quantity   int    `json:"quantity"`
}

func AddInventoryQuantity(inventory *[]InventoryItem, addition InventoryItem) error {
	return AddInventoryQuantities(inventory, []InventoryItem{addition})
}

func AddInventoryQuantities(inventory *[]InventoryItem, additions []InventoryItem) error {
	if inventory == nil {
		return ErrInvalidInventoryMutation
	}
	if err := validateInventoryRows(*inventory, false); err != nil {
		return err
	}
	if len(additions) == 0 {
		return nil
	}
	if err := validateInventoryRows(additions, true); err != nil {
		return err
	}

	candidate := append([]InventoryItem(nil), (*inventory)...)
	itemIndexes := make(map[string]int, len(candidate)+len(additions))
	for index, item := range candidate {
		itemIndexes[item.ItemID] = index
	}
	for _, addition := range additions {
		if index, exists := itemIndexes[addition.ItemID]; exists {
			quantity := int64(candidate[index].Quantity) + int64(addition.Quantity)
			if quantity > int64(MaxInventoryItemQuantity) {
				return ErrInventoryQuantityLimit
			}
			candidate[index].Quantity = int(quantity)
			continue
		}

		itemIndexes[addition.ItemID] = len(candidate)
		candidate = append(candidate, addition)
	}

	*inventory = candidate
	return nil
}

func validateInventoryRows(rows []InventoryItem, additions bool) error {
	seenItemIDs := make(map[string]struct{}, len(rows))
	for _, item := range rows {
		if strings.TrimSpace(item.InstanceID) == "" ||
			item.InstanceID != strings.TrimSpace(item.InstanceID) ||
			strings.TrimSpace(item.ItemID) == "" ||
			item.ItemID != strings.TrimSpace(item.ItemID) ||
			item.Quantity <= 0 {
			return ErrInvalidInventoryMutation
		}
		if item.Quantity > MaxInventoryItemQuantity {
			if additions {
				return ErrInventoryQuantityLimit
			}
			return ErrInvalidInventoryMutation
		}
		if _, duplicate := seenItemIDs[item.ItemID]; duplicate && !additions {
			return ErrInvalidInventoryMutation
		}
		seenItemIDs[item.ItemID] = struct{}{}
	}
	return nil
}

func TakeInventoryItem(inventory *[]InventoryItem, inventoryItemID string) (InventoryItem, bool) {
	return TakeInventoryItemQuantity(inventory, inventoryItemID, 1)
}

func TakeInventoryItemQuantity(inventory *[]InventoryItem, inventoryItemID string, quantity int) (InventoryItem, bool) {
	if inventory == nil || inventoryItemID == "" || quantity <= 0 {
		return InventoryItem{}, false
	}

	for index := range *inventory {
		if (*inventory)[index].InstanceID != inventoryItemID {
			continue
		}

		if (*inventory)[index].Quantity < quantity {
			return InventoryItem{}, false
		}
		item := (*inventory)[index]
		item.Quantity = quantity
		(*inventory)[index].Quantity -= quantity

		if (*inventory)[index].Quantity <= 0 {
			*inventory = append((*inventory)[:index], (*inventory)[index+1:]...)
		}

		return item, true
	}

	return InventoryItem{}, false
}

func TakeInventoryItemQuantityByItemID(inventory *[]InventoryItem, itemID string, quantity int) (InventoryItem, bool) {
	if inventory == nil || strings.TrimSpace(itemID) == "" || itemID != strings.TrimSpace(itemID) || quantity <= 0 {
		return InventoryItem{}, false
	}
	if err := validateInventoryRows(*inventory, false); err != nil {
		return InventoryItem{}, false
	}

	candidate := append([]InventoryItem(nil), (*inventory)...)
	for index := range candidate {
		if candidate[index].ItemID != itemID {
			continue
		}
		if candidate[index].Quantity < quantity {
			return InventoryItem{}, false
		}
		removed := candidate[index]
		removed.Quantity = quantity
		candidate[index].Quantity -= quantity
		if candidate[index].Quantity == 0 {
			candidate = append(candidate[:index], candidate[index+1:]...)
		}
		*inventory = candidate
		return removed, true
	}
	return InventoryItem{}, false
}

func AddItemDefinitionToInventory(inventory *[]InventoryItem, definition content.ItemDefinition, quantity int) error {
	return AddInventoryQuantity(inventory, InventoryItem{
		InstanceID: definition.ItemID,
		ItemID:     definition.ItemID,
		Quantity:   quantity,
	})
}
