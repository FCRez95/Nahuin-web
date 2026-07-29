package protocol

import "nahuin/server/internal/world"

type VisibleMonsterEffect struct {
	EffectType    string `json:"effectType"`
	ElementMarkID string `json:"elementMarkId,omitempty"`
	ExpiresAtUnix int64  `json:"expiresAtUnix"`
}

type AuthoritativeMonsterState struct {
	Revision      world.EntityRevision   `json:"revision"`
	MonsterID     string                 `json:"monsterId"`
	MonsterType   string                 `json:"monsterType"`
	ZoneID        string                 `json:"zoneId"`
	Position      world.Position         `json:"position"`
	CurrentHP     int                    `json:"currentHp"`
	MaxHP         int                    `json:"maxHp"`
	State         string                 `json:"state"`
	ActiveEffects []VisibleMonsterEffect `json:"activeEffects"`
}

type MonsterRemovedPayload struct {
	MonsterID string               `json:"monsterId"`
	ZoneID    string               `json:"zoneId"`
	Revision  world.EntityRevision `json:"revision"`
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
		Revision:      monster.ReplicationVersion.Revision,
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
) MonsterStateMessage {
	states := make([]AuthoritativeMonsterState, 0, len(monsters))
	for _, monster := range monsters {
		states = append(states, MonsterToAuthoritativeState(monster))
	}
	return MonsterStateMessage{
		Type: "monster_state",
		Payload: MonsterStatePayload{
			Monsters: states,
		},
	}
}

func BuildMonsterRemovedMessage(tombstone world.EntityTombstone) MonsterRemovedMessage {
	return MonsterRemovedMessage{
		Type: "monster_removed",
		Payload: MonsterRemovedPayload{
			MonsterID: tombstone.EntityID,
			ZoneID:    tombstone.ZoneID,
			Revision:  tombstone.Revision,
		},
	}
}
