package character

import (
	"reflect"
	"testing"
)

func TestTakeInventoryItemQuantityIsAllOrNothing(t *testing.T) {
	inventory := []InventoryItem{{InstanceID: "stack", ItemID: "cloth_boots", Quantity: 3}}
	before := append([]InventoryItem(nil), inventory...)
	if _, ok := TakeInventoryItemQuantity(&inventory, "stack", 4); ok || !reflect.DeepEqual(inventory, before) {
		t.Fatalf("insufficient removal mutated inventory: %+v", inventory)
	}
	removed, ok := TakeInventoryItemQuantity(&inventory, "stack", 2)
	if !ok || removed.Quantity != 2 || inventory[0].Quantity != 1 {
		t.Fatalf("partial removal failed: removed=%+v inventory=%+v", removed, inventory)
	}
	removed, ok = TakeInventoryItem(&inventory, "stack")
	if !ok || removed.Quantity != 1 || len(inventory) != 0 {
		t.Fatalf("exact delegated removal failed: removed=%+v inventory=%+v", removed, inventory)
	}
}
