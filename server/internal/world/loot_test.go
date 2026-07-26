package world

import (
	"reflect"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestLootMaterializationUsesSuppliedRegistryAndRejectsUnknownItems(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	rolls := []LootRollResult{
		{ItemID: "cloth_boots", Quantity: 1},
		{ItemID: "cloth_pants", Quantity: 2},
		{ItemID: "training_axe", Quantity: 1},
		{ItemID: "wooden_shield", Quantity: 1},
		{ItemID: "redvein_root", Quantity: 1},
	}
	container := NewLootContainer(
		"container",
		ZoneRookGuard2,
		"monster",
		Position{X: 1, Y: 1},
		rolls,
		registry.Items(),
	)
	if container == nil || len(container.Items) != len(rolls) {
		t.Fatalf("default loot did not materialize: %+v", container)
	}
	gotIDs := make([]string, len(container.Items))
	for index, item := range container.Items {
		gotIDs[index] = item.ItemID
		if item.Definition.ItemID != item.ItemID || item.Quantity != rolls[index].Quantity {
			t.Fatalf("loot item %d lost canonical data: %+v", index, item)
		}
	}
	if want := []string{"cloth_boots", "cloth_pants", "training_axe", "wooden_shield", "redvein_root"}; !reflect.DeepEqual(gotIDs, want) {
		t.Fatalf("loot item IDs = %v, want %v", gotIDs, want)
	}
	root := container.Items[len(container.Items)-1]
	if root.Definition.ItemKind != content.ItemKindIngredient ||
		root.Definition.Name != "Redvein Root" ||
		root.Definition.Description != "A tough root threaded with crimson veins and valued for alchemical study." {
		t.Fatalf("ingredient loot lost its canonical definition: %+v", root)
	}

	if unknown := NewLootContainer(
		"invalid",
		ZoneRookGuard2,
		"monster",
		Position{},
		[]LootRollResult{{ItemID: "missing", Quantity: 1}},
		registry.Items(),
	); unknown != nil {
		t.Fatalf("unknown loot roll materialized: %+v", unknown)
	}

	customBoots, _ := registry.Items().Get("cloth_boots")
	customBoots.Name = "Registry-Specific Boots"
	customItems, err := content.NewItemRegistry([]content.ItemDefinition{customBoots})
	if err != nil {
		t.Fatal(err)
	}
	custom := NewLootContainer(
		"custom",
		ZoneRookGuard2,
		"monster",
		Position{},
		[]LootRollResult{{ItemID: "cloth_boots", Quantity: 1}},
		customItems,
	)
	if custom == nil || custom.Items[0].Definition.Name != "Registry-Specific Boots" {
		t.Fatalf("loot ignored supplied registry: %+v", custom)
	}
}

func TestLootPickupPreservesUnifiedStackAndInstanceSemantics(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	player := &RuntimePlayer{
		PlayerID: "player", ZoneID: ZoneRookGuard2, CurrentHP: 100,
		Position: Position{X: 1, Y: 1},
		Inventory: []character.InventoryItem{{
			InstanceID: "existing-stack", ItemID: "cloth_boots", Quantity: 3,
		}},
	}
	state.Players[player.PlayerID] = player
	container := NewLootContainer(
		"container",
		ZoneRookGuard2,
		"monster",
		Position{X: 1, Y: 1},
		[]LootRollResult{
			{ItemID: "cloth_boots", Quantity: 2},
			{ItemID: "cloth_pants", Quantity: 1},
		},
		registry.Items(),
	)
	state.AddLootContainer(container)

	result := state.PickupLoot(player.PlayerID, container.ContainerID, "", true)
	if !result.PickedUp || result.RemovedContainerID != container.ContainerID {
		t.Fatalf("pickup result = %+v", result)
	}
	if len(player.Inventory) != 2 ||
		player.Inventory[0].InstanceID != "existing-stack" ||
		player.Inventory[0].ItemID != "cloth_boots" ||
		player.Inventory[0].Quantity != 5 ||
		player.Inventory[1].InstanceID != "container_item_2" ||
		player.Inventory[1].ItemID != "cloth_pants" ||
		player.Inventory[1].Quantity != 1 {
		t.Fatalf("pickup changed stack or instance semantics: %+v", player.Inventory)
	}
}

func TestLootPickupRollsBackInventoryAndContainerWhenAnyStackWouldOverflow(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	player := &RuntimePlayer{
		PlayerID: "player", ZoneID: ZoneRookGuard2, CurrentHP: 100,
		Position: Position{X: 1, Y: 1},
		Inventory: []character.InventoryItem{{
			InstanceID: "boots-stack",
			ItemID:     "cloth_boots",
			Quantity:   character.MaxInventoryItemQuantity,
		}},
	}
	state.Players[player.PlayerID] = player
	container := NewLootContainer(
		"container",
		ZoneRookGuard2,
		"monster",
		Position{X: 1, Y: 1},
		[]LootRollResult{
			{ItemID: "cloth_pants", Quantity: 1},
			{ItemID: "cloth_boots", Quantity: 1},
		},
		registry.Items(),
	)
	state.AddLootContainer(container)
	beforePlayer := copyRuntimePlayer(player)
	beforeContainer := *container
	beforeContainer.Items = append([]LootItemInstance(nil), container.Items...)

	result := state.PickupLoot(player.PlayerID, container.ContainerID, "", true)
	if result.PickedUp {
		t.Fatalf("overflow pickup succeeded: %+v", result)
	}
	afterPlayer, _ := state.PlayerCopy(player.PlayerID)
	afterContainer, ok := state.GetLootContainer(container.ContainerID)
	if !ok || !reflect.DeepEqual(afterPlayer, beforePlayer) || !reflect.DeepEqual(*afterContainer, beforeContainer) {
		t.Fatalf(
			"overflow pickup mutated state:\nplayer before=%+v\nafter=%+v\ncontainer before=%+v\nafter=%+v",
			beforePlayer,
			afterPlayer,
			beforeContainer,
			afterContainer,
		)
	}
}
