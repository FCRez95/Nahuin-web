package protocol

import "nahuin/server/internal/world"

type LootContainerSpawnedMessage struct {
	Type    string                `json:"type"`
	Payload LootContainerSnapshot `json:"payload"`
}

type PickupLootPayload struct {
	PlayerID       string `json:"playerId"`
	ContainerID    string `json:"containerId"`
	ItemInstanceID string `json:"itemInstanceId,omitempty"`
	PickupAll      bool   `json:"pickupAll"`
}

type LootContainerUpdatedMessage struct {
	Type    string                `json:"type"`
	Payload LootContainerSnapshot `json:"payload"`
}

type LootContainerRemovedPayload struct {
	ContainerID string               `json:"containerId"`
	ZoneID      string               `json:"zoneId"`
	Revision    world.EntityRevision `json:"revision"`
}

type LootContainerRemovedMessage struct {
	Type    string                      `json:"type"`
	Payload LootContainerRemovedPayload `json:"payload"`
}
