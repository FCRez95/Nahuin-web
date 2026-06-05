package world

import (
	"fmt"
	"math/rand"
	"nahuin/server/internal/content"
)

type LootItemInstance struct {
	InstanceID string                 `json:"instanceId"`
	ItemID     string                 `json:"itemId"`
	Name       string                 `json:"name"`
	ItemType   content.ItemType       `json:"itemType"`
	Quantity   int                    `json:"quantity"`
	Definition content.ItemDefinition `json:"definition"`
}

type LootContainer struct {
	ContainerID     string             `json:"containerId"`
	ZoneID          string             `json:"zoneId"`
	SourceMonsterID string             `json:"sourceMonsterId"`
	Position        Position           `json:"position"`
	Items           []LootItemInstance `json:"items"`
}

type LootPickupResult struct {
	PickedUp           bool
	UpdatedContainer   *LootContainer
	RemovedContainerID string
}

type LootTableEntry = content.LootTableEntry
type LootRollResult = content.LootRollResult

func RollLoot(monsterType string, rng *rand.Rand) []LootRollResult {
	return content.RollLoot(monsterType, rng)
}

func NewLootContainer(
	containerID string,
	zoneID string,
	sourceMonsterID string,
	position Position,
	rolls []LootRollResult,
) *LootContainer {
	items := make([]LootItemInstance, 0, len(rolls))

	for index, roll := range rolls {
		item, ok := content.GetItemDefinition(roll.ItemID)
		if !ok {
			continue
		}

		items = append(items, LootItemInstance{
			InstanceID: fmt.Sprintf("%s_item_%d", containerID, index+1),
			ItemID:     item.ItemID,
			Name:       item.Name,
			ItemType:   item.ItemType,
			Quantity:   roll.Quantity,
			Definition: item,
		})
	}

	return &LootContainer{
		ContainerID:     containerID,
		ZoneID:          zoneID,
		SourceMonsterID: sourceMonsterID,
		Position:        position,
		Items:           items,
	}
}

func (container *LootContainer) IsEmpty() bool {
	return container == nil || len(container.Items) == 0
}

func (container *LootContainer) TakeItem(instanceID string) (LootItemInstance, bool) {
	if container == nil || instanceID == "" {
		return LootItemInstance{}, false
	}

	for index, item := range container.Items {
		if item.InstanceID != instanceID {
			continue
		}

		container.Items = append(container.Items[:index], container.Items[index+1:]...)
		return item, true
	}

	return LootItemInstance{}, false
}

func (container *LootContainer) TakeAllItems() []LootItemInstance {
	if container == nil || len(container.Items) == 0 {
		return nil
	}

	items := container.Items
	container.Items = nil

	return items
}
