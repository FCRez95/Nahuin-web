package protocol

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

type DevPlayerResponse struct {
	PlayerID       string                  `json:"playerId"`
	Name           string                  `json:"name"`
	CharacterLevel character.Progress      `json:"characterLevel"`
	ZoneID         string                  `json:"zoneId"`
	Position       world.Position          `json:"position"`
	Stats          character.PlayerStats   `json:"stats"`
	Equipment      content.PlayerEquipment `json:"equipment"`
}

type PlayerPositionPayload struct {
	PlayerID string  `json:"playerId"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

type PlayerPositionCorrectionPayload struct {
	PlayerID string  `json:"playerId"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Reason   string  `json:"reason"`
}

type PlayerPositionCorrectionMessage struct {
	Type    string                          `json:"type"`
	Payload PlayerPositionCorrectionPayload `json:"payload"`
}

func BuildPlayerPositionCorrectionMessage(
	playerID string,
	position world.Position,
	reason string,
) PlayerPositionCorrectionMessage {
	return PlayerPositionCorrectionMessage{
		Type: "player_position_correction",
		Payload: PlayerPositionCorrectionPayload{
			PlayerID: playerID,
			X:        position.X,
			Y:        position.Y,
			Reason:   reason,
		},
	}
}

type SelectTargetPayload struct {
	PlayerID string `json:"playerId"`
	TargetID string `json:"targetId"`
}

type ClearTargetPayload struct {
	PlayerID string `json:"playerId"`
}

type EquipItemPayload struct {
	PlayerID        string `json:"playerId"`
	InventoryItemID string `json:"inventoryItemId"`
	EquipmentSlot   string `json:"equipmentSlot"`
}

type UnequipItemPayload struct {
	PlayerID      string `json:"playerId"`
	EquipmentSlot string `json:"equipmentSlot"`
}
