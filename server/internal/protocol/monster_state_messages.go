package protocol

import "nahuin/server/internal/world"

type VisibleMonsterEffect struct {
	EffectType    string `json:"effectType"`
	ElementMarkID string `json:"elementMarkId,omitempty"`
	ExpiresAtUnix int64  `json:"expiresAtUnix"`
}

type AuthoritativeMonsterState struct {
	MonsterID     string                 `json:"monsterId"`
	MonsterType   string                 `json:"monsterType"`
	ZoneID        string                 `json:"zoneId"`
	Position      world.Position         `json:"position"`
	CurrentHP     int                    `json:"currentHp"`
	MaxHP         int                    `json:"maxHp"`
	State         string                 `json:"state"`
	ActiveEffects []VisibleMonsterEffect `json:"activeEffects"`
}

type AuthoritativeMonsterStatePayload struct {
	Monsters []AuthoritativeMonsterState `json:"monsters"`
}

type AuthoritativeMonsterStateMessage struct {
	Type    string                           `json:"type"`
	Payload AuthoritativeMonsterStatePayload `json:"payload"`
}

type MonsterRemovedPayload struct {
	MonsterID string `json:"monsterId"`
	ZoneID    string `json:"zoneId"`
}

type MonsterRemovedMessage struct {
	Type    string                `json:"type"`
	Payload MonsterRemovedPayload `json:"payload"`
}

func MonsterToAuthoritativeState(monster world.RuntimeMonster) AuthoritativeMonsterState {
	effects := make([]VisibleMonsterEffect, 0, len(monster.ActiveEffects))
	for _, effect := range monster.ActiveEffects {
		effects = append(effects, VisibleMonsterEffect{
			EffectType:    string(effect.EffectType),
			ElementMarkID: effect.ElementMarkID,
			ExpiresAtUnix: effect.ExpiresAtUnix,
		})
	}

	return AuthoritativeMonsterState{
		MonsterID:     monster.MonsterID,
		MonsterType:   monster.MonsterType,
		ZoneID:        monster.ZoneID,
		Position:      roundedPosition(monster.Position),
		CurrentHP:     monster.CurrentHP,
		MaxHP:         monster.Stats.MaxHP,
		State:         monster.State,
		ActiveEffects: effects,
	}
}

func BuildAuthoritativeMonsterStateMessage(
	monsters []world.RuntimeMonster,
) AuthoritativeMonsterStateMessage {
	states := make([]AuthoritativeMonsterState, 0, len(monsters))
	for _, monster := range monsters {
		states = append(states, MonsterToAuthoritativeState(monster))
	}
	return AuthoritativeMonsterStateMessage{
		Type: "monster_state",
		Payload: AuthoritativeMonsterStatePayload{
			Monsters: states,
		},
	}
}

func BuildMonsterRemovedMessage(monsterID string, zoneID string) MonsterRemovedMessage {
	return MonsterRemovedMessage{
		Type: "monster_removed",
		Payload: MonsterRemovedPayload{
			MonsterID: monsterID,
			ZoneID:    zoneID,
		},
	}
}
