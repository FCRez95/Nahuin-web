package protocol

import (
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

type LootItemSnapshot struct {
	InstanceID string                 `json:"instanceId"`
	ItemID     string                 `json:"itemId"`
	Quantity   int                    `json:"quantity"`
	Definition content.ItemDefinition `json:"definition"`
}

type LootContainerSnapshot struct {
	Revision    world.EntityRevision `json:"revision"`
	ContainerID string               `json:"containerId"`
	ZoneID      string               `json:"zoneId"`
	Position    world.Position       `json:"position"`
	Items       []LootItemSnapshot   `json:"items"`
}

func LootToSnapshot(container world.LootContainer) LootContainerSnapshot {
	items := make([]LootItemSnapshot, 0, len(container.Items))
	for _, item := range container.Items {
		definition := item.Definition
		if definition.Equipment != nil {
			equipment := *definition.Equipment
			equipment.AllowedSlots = append(
				[]content.EquipmentSlot(nil),
				definition.Equipment.AllowedSlots...,
			)
			definition.Equipment = &equipment
		}
		if definition.Consumable != nil {
			consumable := *definition.Consumable
			definition.Consumable = &consumable
		}
		items = append(items, LootItemSnapshot{
			InstanceID: item.InstanceID,
			ItemID:     item.ItemID,
			Quantity:   item.Quantity,
			Definition: definition,
		})
	}
	return LootContainerSnapshot{
		Revision:    container.ReplicationVersion.Revision,
		ContainerID: container.ContainerID,
		ZoneID:      container.ZoneID,
		Position:    roundedPosition(container.Position),
		Items:       items,
	}
}
