package character

import (
	"errors"
	"reflect"
	"testing"
)

func TestAddInventoryQuantityMergesWithoutChangingStackIdentity(t *testing.T) {
	inventory := []InventoryItem{
		{InstanceID: "boots-stack", ItemID: "cloth_boots", Quantity: 2},
		{InstanceID: "pants-stack", ItemID: "cloth_pants", Quantity: 1},
	}

	if err := AddInventoryQuantity(&inventory, InventoryItem{
		InstanceID: "new-boots-stack", ItemID: "cloth_boots", Quantity: 3,
	}); err != nil {
		t.Fatal(err)
	}

	want := []InventoryItem{
		{InstanceID: "boots-stack", ItemID: "cloth_boots", Quantity: 5},
		{InstanceID: "pants-stack", ItemID: "cloth_pants", Quantity: 1},
	}
	if !reflect.DeepEqual(inventory, want) {
		t.Fatalf("inventory = %+v, want %+v", inventory, want)
	}
}

func TestAddInventoryQuantityAcceptsExactMaximumAndRejectsOverflowAtomically(t *testing.T) {
	inventory := []InventoryItem{{
		InstanceID: "stack", ItemID: "cloth_boots", Quantity: MaxInventoryItemQuantity - 1,
	}}
	if err := AddInventoryQuantity(&inventory, InventoryItem{
		InstanceID: "ignored", ItemID: "cloth_boots", Quantity: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if inventory[0].Quantity != MaxInventoryItemQuantity {
		t.Fatalf("quantity = %d, want %d", inventory[0].Quantity, MaxInventoryItemQuantity)
	}

	before := append([]InventoryItem(nil), inventory...)
	err := AddInventoryQuantity(&inventory, InventoryItem{
		InstanceID: "ignored", ItemID: "cloth_boots", Quantity: 1,
	})
	if !errors.Is(err, ErrInventoryQuantityLimit) {
		t.Fatalf("error = %v, want %v", err, ErrInventoryQuantityLimit)
	}
	if !reflect.DeepEqual(inventory, before) {
		t.Fatalf("overflow mutated inventory: %+v", inventory)
	}
}

func TestAddInventoryQuantitiesRejectsInvalidRowsWithoutMutation(t *testing.T) {
	valid := []InventoryItem{{InstanceID: "stack", ItemID: "cloth_boots", Quantity: 1}}
	tests := []struct {
		name      string
		inventory *[]InventoryItem
		additions []InventoryItem
		wantError error
	}{
		{name: "nil inventory", additions: valid, wantError: ErrInvalidInventoryMutation},
		{name: "blank instance", inventory: &valid, additions: []InventoryItem{{ItemID: "cloth_pants", Quantity: 1}}, wantError: ErrInvalidInventoryMutation},
		{name: "padded item", inventory: &valid, additions: []InventoryItem{{InstanceID: "stack-2", ItemID: " cloth_pants", Quantity: 1}}, wantError: ErrInvalidInventoryMutation},
		{name: "zero quantity", inventory: &valid, additions: []InventoryItem{{InstanceID: "stack-2", ItemID: "cloth_pants"}}, wantError: ErrInvalidInventoryMutation},
		{name: "addition over maximum", inventory: &valid, additions: []InventoryItem{{InstanceID: "stack-2", ItemID: "cloth_pants", Quantity: MaxInventoryItemQuantity + 1}}, wantError: ErrInventoryQuantityLimit},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var before []InventoryItem
			if test.inventory != nil {
				before = append([]InventoryItem(nil), (*test.inventory)...)
			}
			err := AddInventoryQuantities(test.inventory, test.additions)
			if !errors.Is(err, test.wantError) {
				t.Fatalf("error = %v, want %v", err, test.wantError)
			}
			if test.inventory != nil && !reflect.DeepEqual(*test.inventory, before) {
				t.Fatalf("invalid addition mutated inventory: %+v", *test.inventory)
			}
		})
	}
}

func TestAddInventoryQuantitiesRollsBackBatchAndMergesDuplicateAdditions(t *testing.T) {
	inventory := []InventoryItem{
		{InstanceID: "boots-stack", ItemID: "cloth_boots", Quantity: 2},
		{InstanceID: "pants-stack", ItemID: "cloth_pants", Quantity: 1},
	}
	before := append([]InventoryItem(nil), inventory...)
	err := AddInventoryQuantities(&inventory, []InventoryItem{
		{InstanceID: "hood-stack", ItemID: "cloth_hood", Quantity: 1},
		{InstanceID: "boots-overflow", ItemID: "cloth_boots", Quantity: MaxInventoryItemQuantity},
	})
	if !errors.Is(err, ErrInventoryQuantityLimit) {
		t.Fatalf("error = %v, want %v", err, ErrInventoryQuantityLimit)
	}
	if !reflect.DeepEqual(inventory, before) {
		t.Fatalf("failed batch mutated inventory: %+v", inventory)
	}

	if err := AddInventoryQuantities(&inventory, []InventoryItem{
		{InstanceID: "hood-first", ItemID: "cloth_hood", Quantity: 2},
		{InstanceID: "hood-second", ItemID: "cloth_hood", Quantity: 3},
		{InstanceID: "boots-new", ItemID: "cloth_boots", Quantity: 1},
	}); err != nil {
		t.Fatal(err)
	}
	want := []InventoryItem{
		{InstanceID: "boots-stack", ItemID: "cloth_boots", Quantity: 3},
		{InstanceID: "pants-stack", ItemID: "cloth_pants", Quantity: 1},
		{InstanceID: "hood-first", ItemID: "cloth_hood", Quantity: 5},
	}
	if !reflect.DeepEqual(inventory, want) {
		t.Fatalf("inventory = %+v, want %+v", inventory, want)
	}
}

func TestAddInventoryQuantitiesRejectsMalformedExistingInventory(t *testing.T) {
	inventory := []InventoryItem{
		{InstanceID: "first", ItemID: "cloth_boots", Quantity: 1},
		{InstanceID: "second", ItemID: "cloth_boots", Quantity: 1},
	}
	before := append([]InventoryItem(nil), inventory...)
	if err := AddInventoryQuantities(&inventory, nil); !errors.Is(err, ErrInvalidInventoryMutation) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidInventoryMutation)
	}
	if !reflect.DeepEqual(inventory, before) {
		t.Fatalf("validation mutated inventory: %+v", inventory)
	}
}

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

func TestTakeInventoryItemQuantityByItemIDPreservesRealStackIdentityAndIsAtomic(t *testing.T) {
	inventory := []InventoryItem{{
		InstanceID: "persisted-database-row",
		ItemID:     "dual_coin",
		Quantity:   3,
	}}
	before := append([]InventoryItem(nil), inventory...)
	if _, ok := TakeInventoryItemQuantityByItemID(&inventory, "dual_coin", 4); ok ||
		!reflect.DeepEqual(inventory, before) {
		t.Fatalf("insufficient item-ID removal mutated inventory: %+v", inventory)
	}
	removed, ok := TakeInventoryItemQuantityByItemID(&inventory, "dual_coin", 1)
	if !ok || removed.InstanceID != "persisted-database-row" ||
		removed.ItemID != "dual_coin" || removed.Quantity != 1 ||
		len(inventory) != 1 || inventory[0].InstanceID != "persisted-database-row" ||
		inventory[0].Quantity != 2 {
		t.Fatalf("unexpected item-ID removal: removed=%+v inventory=%+v", removed, inventory)
	}

	malformed := []InventoryItem{
		{InstanceID: "first", ItemID: "dual_coin", Quantity: 1},
		{InstanceID: "second", ItemID: "dual_coin", Quantity: 1},
	}
	malformedBefore := append([]InventoryItem(nil), malformed...)
	if _, ok := TakeInventoryItemQuantityByItemID(&malformed, "dual_coin", 1); ok ||
		!reflect.DeepEqual(malformed, malformedBefore) {
		t.Fatalf("malformed inventory removal was not atomic: %+v", malformed)
	}
}
