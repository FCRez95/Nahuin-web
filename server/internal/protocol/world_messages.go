package protocol

import "nahuin/server/internal/world"

type MonsterSnapshot struct {
	MonsterID     string                       `json:"monsterId"`
	MonsterType   string                       `json:"monsterType"`
	Position      world.Position               `json:"position"`
	CurrentHP     int                          `json:"currentHp"`
	MaxHP         int                          `json:"maxHp"`
	State         string                       `json:"state"`
	ActiveEffects []MonsterStatusEffectPayload `json:"activeEffects"`
}

type MonsterStatusEffectPayload struct {
	EffectType      string  `json:"effectType"`
	ExpiresAtUnix   int64   `json:"expiresAtUnix"`
	DamagePerSecond float64 `json:"damagePerSecond,omitempty"`
	SlowPercent     float64 `json:"slowPercent,omitempty"`
}

type WorldSnapshotPayload struct {
	ZoneID         string                      `json:"zoneId"`
	Player         SelfPlayerSnapshot          `json:"player"`
	Players        []PublicPlayerState         `json:"players"`
	Monsters       []AuthoritativeMonsterState `json:"monsters"`
	NPCs           []NPCSnapshot               `json:"npcs"`
	LootContainers []LootContainerSnapshot     `json:"lootContainers"`
	Quests         QuestJournalSummary         `json:"quests"`
}

type WorldSnapshotMessage struct {
	Type    string               `json:"type"`
	Payload WorldSnapshotPayload `json:"payload"`
}

type MonsterStatePayload struct {
	Monsters []AuthoritativeMonsterState `json:"monsters"`
}

type MonsterStateMessage struct {
	Type    string              `json:"type"`
	Payload MonsterStatePayload `json:"payload"`
}

type PlayerStateMessage struct {
	Type    string            `json:"type"`
	Payload PublicPlayerState `json:"payload"`
}

type PlayerLeftPayload struct {
	PlayerID string `json:"playerId"`
	ZoneID   string `json:"zoneId"`
}

type PlayerLeftMessage struct {
	Type    string            `json:"type"`
	Payload PlayerLeftPayload `json:"payload"`
}
