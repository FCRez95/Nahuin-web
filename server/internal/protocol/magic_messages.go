package protocol

import "nahuin/server/internal/world"

type CreateSpellPayload struct {
	Path        SpellPathPayload `json:"path"`
	ManaCharged int              `json:"manaCharged"`
}

type SpellPathPayload struct {
	Element        string `json:"element"`
	Specialization string `json:"specialization"`
	Aim            string `json:"aim,omitempty"`
	ExtraEffect    string `json:"extraEffect,omitempty"`
}

type SpellCastPayload struct {
	PlayerID string `json:"playerId"`
}

type SpellCreatedPayload struct {
	PlayerID          string                       `json:"playerId"`
	SpellID           string                       `json:"spellId"`
	DisplayName       string                       `json:"displayName"`
	TemplateID        string                       `json:"templateId"`
	Path              SpellPathPayload             `json:"path"`
	AimType           string                       `json:"aimType"`
	ManaCost          int                          `json:"manaCost"`
	Range             float64                      `json:"range"`
	Cooldown          float64                      `json:"cooldown"`
	DamageMin         int                          `json:"damageMin"`
	DamageMax         int                          `json:"damageMax"`
	HealingMin        int                          `json:"healingMin,omitempty"`
	HealingMax        int                          `json:"healingMax,omitempty"`
	NextSpellCastUnix int64                        `json:"nextSpellCastUnix"`
	ElementalEffect   *SpellElementalEffectPayload `json:"elementalEffect,omitempty"`
	BuffEffect        *SpellBuffEffectPayload      `json:"buffEffect,omitempty"`
}

type SpellElementalEffectPayload struct {
	EffectType        string  `json:"effectType"`
	Duration          float64 `json:"duration,omitempty"`
	DamagePerSecond   float64 `json:"damagePerSecond,omitempty"`
	SlowPercent       float64 `json:"slowPercent,omitempty"`
	PushDistanceTiles float64 `json:"pushDistanceTiles,omitempty"`
}

type SpellBuffEffectPayload struct {
	Duration             float64 `json:"duration,omitempty"`
	AttackSpeedPercent   float64 `json:"attackSpeedPercent,omitempty"`
	MovementSpeedPercent float64 `json:"movementSpeedPercent,omitempty"`
	DefensePercent       float64 `json:"defensePercent,omitempty"`
	DodgeChancePercent   float64 `json:"dodgeChancePercent,omitempty"`
	BlockChancePercent   float64 `json:"blockChancePercent,omitempty"`
}

type SpellCreatedMessage struct {
	Type    string              `json:"type"`
	Payload SpellCreatedPayload `json:"payload"`
}

type SpellCreationFailedPayload struct {
	PlayerID          string `json:"playerId"`
	Reason            string `json:"reason"`
	NextSpellCastUnix int64  `json:"nextSpellCastUnix,omitempty"`
}

type SpellCreationFailedMessage struct {
	Type    string                     `json:"type"`
	Payload SpellCreationFailedPayload `json:"payload"`
}

type SpellResultPayload struct {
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

	// These aliases remain server-only while combat tests migrate to the
	// discriminated presentation vocabulary.
	PlayerID            string                      `json:"-"`
	Damage              int                         `json:"-"`
	Healing             int                         `json:"-"`
	MonsterCurrentHP    int                         `json:"-"`
	MonsterMaxHP        int                         `json:"-"`
	PlayerCurrentHP     int                         `json:"-"`
	PlayerMaxHP         int                         `json:"-"`
	PlayerActiveEffects []PlayerStatusEffectPayload `json:"-"`
	BuffEffect          *SpellBuffEffectPayload     `json:"-"`
	NextSpellCastUnix   int64                       `json:"-"`
}

type SpellResultMessage struct {
	Type    string             `json:"type"`
	Payload SpellResultPayload `json:"payload"`
}
