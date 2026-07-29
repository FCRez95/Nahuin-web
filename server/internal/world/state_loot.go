package world

import (
	"fmt"
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"sort"
	"time"
)

const lootPickupRange = 1

func (s *State) AddLootContainer(container *LootContainer) {
	if container == nil || container.IsEmpty() {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.EnsureEntityRevisionAvailableLocked()
	s.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
		LootContainers: []*LootContainer{container},
	})
	s.LootContainers[container.ContainerID] = container
}

func (s *State) GetLootContainer(containerID string) (*LootContainer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	container, ok := s.LootContainers[containerID]
	return container, ok
}

func (s *State) RemoveLootContainer(containerID string) (EntityTombstone, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	container := s.LootContainers[containerID]
	if container == nil {
		return EntityTombstone{}, false
	}
	s.EnsureEntityRevisionAvailableLocked()
	commit := s.CommitEntityRemovalLocked(time.Now(), []EntityRemovalIntent{{
		Kind:     SpatialEntityLoot,
		EntityID: container.ContainerID,
		ZoneID:   container.ZoneID,
	}})
	delete(s.LootContainers, containerID)
	return commit.Tombstones[0], true
}

func (s *State) LootContainerCopiesInZone(zoneID string) []LootContainer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	containers := make([]LootContainer, 0)
	for _, container := range s.LootContainers {
		if container == nil || container.ZoneID != zoneID || container.IsEmpty() {
			continue
		}

		containers = append(containers, copyLootContainer(container))
	}
	sort.Slice(containers, func(i, j int) bool {
		return containers[i].ContainerID < containers[j].ContainerID
	})
	return containers
}

func copyLootContainer(container *LootContainer) LootContainer {
	containerCopy := *container
	containerCopy.Items = make([]LootItemInstance, len(container.Items))
	for index := range container.Items {
		containerCopy.Items[index] = container.Items[index]
		containerCopy.Items[index].Definition = copyItemDefinition(
			container.Items[index].Definition,
		)
	}
	return containerCopy
}

// DetachLootContainer returns a publication-safe copy of a resident loot
// container.
func DetachLootContainer(container *LootContainer) LootContainer {
	if container == nil {
		return LootContainer{}
	}
	return copyLootContainer(container)
}

func copyItemDefinition(definition content.ItemDefinition) content.ItemDefinition {
	definitionCopy := definition
	if definition.Equipment != nil {
		equipmentCopy := *definition.Equipment
		equipmentCopy.AllowedSlots = append(
			[]content.EquipmentSlot(nil),
			definition.Equipment.AllowedSlots...,
		)
		definitionCopy.Equipment = &equipmentCopy
	}
	if definition.Consumable != nil {
		consumableCopy := *definition.Consumable
		definitionCopy.Consumable = &consumableCopy
	}
	return definitionCopy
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

	s.EnsureEntityRevisionAvailableLocked()
	s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
	player.Inventory = candidateInventory
	s.AdvancePlayerPersistenceRevisionLocked(player)
	if pickupAll {
		container.Items = nil
	} else {
		container.Items = append(container.Items[:pickedItemIndex], container.Items[pickedItemIndex+1:]...)
	}

	if container.IsEmpty() {
		commit := s.CommitEntityRemovalLocked(time.Now(), []EntityRemovalIntent{{
			Kind:     SpatialEntityLoot,
			EntityID: container.ContainerID,
			ZoneID:   container.ZoneID,
		}})
		delete(s.LootContainers, containerID)

		return LootPickupResult{
			PickedUp:           true,
			RemovedContainerID: containerID,
			ZoneID:             container.ZoneID,
			Removal:            commit.Tombstones[0],
		}
	}

	s.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
		LootContainers: []*LootContainer{container},
	})
	containerCopy := copyLootContainer(container)

	return LootPickupResult{
		PickedUp:         true,
		UpdatedContainer: &containerCopy,
		ZoneID:           container.ZoneID,
	}
}

func (s *State) NextLootContainerID(sourceMonsterID string) string {
	s.NextLootContainerNumber++
	return fmt.Sprintf("loot_%s_%d", sourceMonsterID, s.NextLootContainerNumber)
}
