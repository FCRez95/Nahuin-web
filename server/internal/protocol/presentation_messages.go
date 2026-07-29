package protocol

import "nahuin/server/internal/world"

type AttackPresentationPayload struct {
	AttackerID       string         `json:"attackerId"`
	TargetID         string         `json:"targetId"`
	AttackerPosition world.Position `json:"attackerPosition"`
	TargetPosition   world.Position `json:"targetPosition"`
	Outcome          string         `json:"outcome"`
	Damage           int            `json:"damage"`
}

type MonsterAttackPresentationPayload struct {
	MonsterID       string         `json:"monsterId"`
	PlayerID        string         `json:"playerId"`
	MonsterPosition world.Position `json:"monsterPosition"`
	PlayerPosition  world.Position `json:"playerPosition"`
	Outcome         string         `json:"outcome"`
	Damage          int            `json:"damage"`
}

type SpellPresentationPayload struct {
	EventKind      string         `json:"eventKind"`
	SourceID       string         `json:"sourceId,omitempty"`
	SourceKind     string         `json:"sourceKind,omitempty"`
	TargetID       string         `json:"targetId"`
	TargetKind     string         `json:"targetKind"`
	SourcePosition world.Position `json:"sourcePosition"`
	TargetPosition world.Position `json:"targetPosition"`
	SpellID        string         `json:"spellId,omitempty"`
	DisplayName    string         `json:"displayName,omitempty"`
	ElementMarkID  string         `json:"elementMarkId,omitempty"`
	EffectType     string         `json:"effectType,omitempty"`
	ExpiresAtUnix  int64          `json:"expiresAtUnix,omitempty"`
	Amount         int            `json:"amount,omitempty"`
	Killed         bool           `json:"killed,omitempty"`
}

type HealingAppliedPayload struct {
	SourceKind     string         `json:"sourceKind"`
	SourceID       string         `json:"sourceId,omitempty"`
	PlayerID       string         `json:"playerId"`
	PlayerPosition world.Position `json:"playerPosition"`
	Amount         int            `json:"amount"`
}

type HealingAppliedMessage struct {
	Type    string                `json:"type"`
	Payload HealingAppliedPayload `json:"payload"`
}

type SpellCastSucceededPayload struct {
	PlayerID          string `json:"playerId"`
	SpellID           string `json:"spellId"`
	NextSpellCastUnix int64  `json:"nextSpellCastUnix"`
}

type SpellCastSucceededMessage struct {
	Type    string                    `json:"type"`
	Payload SpellCastSucceededPayload `json:"payload"`
}
