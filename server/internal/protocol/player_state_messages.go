package protocol

import (
	"nahuin/server/internal/world"
)

type SelfPlayerEffect struct {
	EffectType           string  `json:"effectType"`
	ElementMarkID        string  `json:"elementMarkId,omitempty"`
	ExpiresAtUnix        int64   `json:"expiresAtUnix"`
	MovementSpeedPercent float64 `json:"movementSpeedPercent,omitempty"`
}

type SelfPlayerSnapshot struct {
	Revision           world.EntityRevision `json:"revision"`
	PlayerID           string               `json:"playerId"`
	Name               string               `json:"name"`
	ZoneID             string               `json:"zoneId"`
	Position           world.Position       `json:"position"`
	Level              int                  `json:"level"`
	CurrentHP          int                  `json:"currentHp"`
	MaxHP              int                  `json:"maxHp"`
	CurrentMana        int                  `json:"currentMana"`
	MaxMana            int                  `json:"maxMana"`
	MovementSpeedBasis float64              `json:"movementSpeedBasis"`
	ActiveEffects      []SelfPlayerEffect   `json:"activeEffects"`
}

type SelfPlayerState struct {
	Revision           world.EntityRevision `json:"revision"`
	PlayerID           string               `json:"playerId"`
	Name               string               `json:"name"`
	ZoneID             string               `json:"zoneId"`
	Level              int                  `json:"level"`
	CurrentHP          int                  `json:"currentHp"`
	MaxHP              int                  `json:"maxHp"`
	CurrentMana        int                  `json:"currentMana"`
	MaxMana            int                  `json:"maxMana"`
	MovementSpeedBasis float64              `json:"movementSpeedBasis"`
	ActiveEffects      []SelfPlayerEffect   `json:"activeEffects"`
}

type PublicPlayerState struct {
	Revision world.EntityRevision `json:"revision"`
	PlayerID string               `json:"playerId"`
	Name     string               `json:"name"`
	ZoneID   string               `json:"zoneId"`
	Position world.Position       `json:"position"`
	Level    int                  `json:"level"`
	Alive    bool                 `json:"alive"`
}

type SelfPlayerStateMessage struct {
	Type    string          `json:"type"`
	Payload SelfPlayerState `json:"payload"`
}

type PublicPlayerStateMessage struct {
	Type    string            `json:"type"`
	Payload PublicPlayerState `json:"payload"`
}

func SelfPlayerToSnapshot(facts world.PlayerRealtimeFacts) SelfPlayerSnapshot {
	player := facts.Player
	return SelfPlayerSnapshot{
		Revision:           player.ReplicationVersion.Revision,
		PlayerID:           player.PlayerID,
		Name:               player.Name,
		ZoneID:             player.ZoneID,
		Position:           roundedPosition(player.Position),
		Level:              player.CharacterLevel.Level,
		CurrentHP:          player.CurrentHP,
		MaxHP:              facts.MaxHP,
		CurrentMana:        player.CurrentMana,
		MaxMana:            facts.MaxMana,
		MovementSpeedBasis: facts.MovementSpeedBasis,
		ActiveEffects:      selfPlayerEffectsAt(player.ActiveEffects, facts.ProjectedAtUnix),
	}
}

func SelfPlayerToState(facts world.PlayerRealtimeFacts) SelfPlayerState {
	player := facts.Player
	return SelfPlayerState{
		Revision:           player.ReplicationVersion.Revision,
		PlayerID:           player.PlayerID,
		Name:               player.Name,
		ZoneID:             player.ZoneID,
		Level:              player.CharacterLevel.Level,
		CurrentHP:          player.CurrentHP,
		MaxHP:              facts.MaxHP,
		CurrentMana:        player.CurrentMana,
		MaxMana:            facts.MaxMana,
		MovementSpeedBasis: facts.MovementSpeedBasis,
		ActiveEffects:      selfPlayerEffectsAt(player.ActiveEffects, facts.ProjectedAtUnix),
	}
}

func PlayerToPublicState(player world.RuntimePlayer) PublicPlayerState {
	return PublicPlayerState{
		Revision: player.ReplicationVersion.Revision,
		PlayerID: player.PlayerID,
		Name:     player.Name,
		ZoneID:   player.ZoneID,
		Position: roundedPosition(player.Position),
		Level:    player.CharacterLevel.Level,
		Alive:    player.CurrentHP > 0,
	}
}

func BuildSelfPlayerStateMessage(facts world.PlayerRealtimeFacts) SelfPlayerStateMessage {
	return SelfPlayerStateMessage{
		Type:    "self_player_state",
		Payload: SelfPlayerToState(facts),
	}
}

func BuildPublicPlayerStateMessage(player world.RuntimePlayer) PublicPlayerStateMessage {
	return PublicPlayerStateMessage{
		Type:    "player_state",
		Payload: PlayerToPublicState(player),
	}
}

func selfPlayerEffectsAt(
	effects []world.PlayerStatusEffect,
	atUnix int64,
) []SelfPlayerEffect {
	summary := make([]SelfPlayerEffect, 0, len(effects))
	for _, effect := range effects {
		if effect.ExpiresAtUnix > 0 && atUnix >= effect.ExpiresAtUnix {
			continue
		}
		summary = append(summary, SelfPlayerEffect{
			EffectType:           string(effect.EffectType),
			ElementMarkID:        effect.ElementMarkID,
			ExpiresAtUnix:        effect.ExpiresAtUnix,
			MovementSpeedPercent: effect.MovementSpeedPercent,
		})
	}
	return summary
}

func roundedPosition(position world.Position) world.Position {
	return world.Position{
		X: roundPosition(position.X),
		Y: roundPosition(position.Y),
	}
}
