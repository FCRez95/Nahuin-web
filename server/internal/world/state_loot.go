package world

import (
	"fmt"
	"nahuin/server/internal/character"
)

const lootPickupRange = 1

func (s *State) AddLootContainer(container *LootContainer) {
	if container == nil || container.IsEmpty() {
		return
	}

	s.LootContainers[container.ContainerID] = container
}

func (s *State) GetLootContainer(containerID string) (*LootContainer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	container, ok := s.LootContainers[containerID]
	return container, ok
}

func (s *State) RemoveLootContainer(containerID string) {
	delete(s.LootContainers, containerID)
}

func (s *State) PickupLoot(playerID string, containerID string, itemInstanceID string, pickupAll bool) LootPickupResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, playerExists := s.Players[playerID]
	if !playerExists || player.CurrentHP <= 0 {
		return LootPickupResult{}
	}

	container, containerExists := s.LootContainers[containerID]
	if !containerExists || container == nil || container.IsEmpty() {
		return LootPickupResult{}
	}

	if player.ZoneID != container.ZoneID {
		return LootPickupResult{}
	}

	distance := DistanceBetween(player.Position, container.Position)
	if distance > lootPickupRange {
		return LootPickupResult{}
	}

	pickedItems := []LootItemInstance{}
	pickedItemIndex := -1

	if pickupAll {
		pickedItems = append(pickedItems, container.Items...)
	} else {
		for index, item := range container.Items {
			if item.InstanceID == itemInstanceID {
				pickedItemIndex = index
				pickedItems = append(pickedItems, item)
				break
			}
		}
		if pickedItemIndex < 0 {
			return LootPickupResult{}
		}
	}

	if len(pickedItems) == 0 {
		return LootPickupResult{}
	}

	additions := make([]character.InventoryItem, 0, len(pickedItems))
	for _, item := range pickedItems {
		additions = append(additions, character.InventoryItem{
			InstanceID: item.InstanceID,
			ItemID:     item.ItemID,
			Quantity:   item.Quantity,
		})
	}
	candidateInventory := append([]character.InventoryItem(nil), player.Inventory...)
	if err := character.AddInventoryQuantities(&candidateInventory, additions); err != nil {
		return LootPickupResult{}
	}

	s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
	player.Inventory = candidateInventory
	s.AdvancePlayerPersistenceRevisionLocked(player)
	if pickupAll {
		container.Items = nil
	} else {
		container.Items = append(container.Items[:pickedItemIndex], container.Items[pickedItemIndex+1:]...)
	}

	if container.IsEmpty() {
		delete(s.LootContainers, containerID)

		return LootPickupResult{
			PickedUp:           true,
			RemovedContainerID: containerID,
		}
	}

	containerCopy := *container
	containerCopy.Items = append([]LootItemInstance(nil), container.Items...)

	return LootPickupResult{
		PickedUp:         true,
		UpdatedContainer: &containerCopy,
	}
}

func (s *State) NextLootContainerID(sourceMonsterID string) string {
	s.NextLootContainerNumber++
	return fmt.Sprintf("loot_%s_%d", sourceMonsterID, s.NextLootContainerNumber)
}
