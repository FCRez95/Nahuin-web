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

type PlayerSnapshot struct {
	PlayerID       string                      `json:"playerId"`
	Name           string                      `json:"name"`
	ZoneID         string                      `json:"zoneId"`
	Position       world.Position              `json:"position"`
	Stats          character.PlayerStats       `json:"stats"`
	CharacterLevel character.Progress          `json:"characterLevel"`
	CurrentHP      int                         `json:"currentHp"`
	CurrentMana    int                         `json:"currentMana"`
	Equipment      content.PlayerEquipment     `json:"equipment"`
	ActiveEffects  []PlayerStatusEffectPayload `json:"activeEffects"`
}

type PlayerStatusEffectPayload struct {
	EffectType           string  `json:"effectType"`
	ElementMarkID        string  `json:"elementMarkId,omitempty"`
	ExpiresAtUnix        int64   `json:"expiresAtUnix"`
	AttackSpeedPercent   float64 `json:"attackSpeedPercent,omitempty"`
	MovementSpeedPercent float64 `json:"movementSpeedPercent,omitempty"`
	DefensePercent       float64 `json:"defensePercent,omitempty"`
	DodgeChancePercent   float64 `json:"dodgeChancePercent,omitempty"`
	BlockChancePercent   float64 `json:"blockChancePercent,omitempty"`
}

type EnterWorldPayload struct {
	CharacterID string `json:"characterId"`
	AccessToken string `json:"accessToken"`
}

type EnterWorldFailedPayload struct {
	Reason string `json:"reason"`
}

type EnterWorldFailedMessage struct {
	Type    string                  `json:"type"`
	Payload EnterWorldFailedPayload `json:"payload"`
}

type SaveAndLeaveWorldFailedPayload struct {
	Reason string `json:"reason"`
}

type SaveAndLeaveWorldFailedMessage struct {
	Type    string                         `json:"type"`
	Payload SaveAndLeaveWorldFailedPayload `json:"payload"`
}

type SaveAndLeaveWorldSucceededMessage struct {
	Type string `json:"type"`
}

type RookGuardStageTransitionFailedPayload struct {
	Reason string `json:"reason"`
}

type RookGuardStageTransitionFailedMessage struct {
	Type    string                                `json:"type"`
	Payload RookGuardStageTransitionFailedPayload `json:"payload"`
}

type CharacterLevelUpMessage struct {
	Type    string         `json:"type"`
	Payload PlayerSnapshot `json:"payload"`
}

type SkillLevelUpPayload struct {
	SkillID content.SkillID `json:"skillId"`
	Level   int             `json:"level"`
}

type SkillLevelUpMessage struct {
	Type    string              `json:"type"`
	Payload SkillLevelUpPayload `json:"payload"`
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
