package protocol

import "nahuin/server/internal/world"

type AttackPresentationPayload = AttackResultPayload
type MonsterAttackPresentationPayload = MonsterAttackResultPayload
type SpellPresentationPayload = SpellResultPayload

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
