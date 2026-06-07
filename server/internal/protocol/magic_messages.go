package protocol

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
	CurrentHP         int                          `json:"currentHp"`
	CurrentMana       int                          `json:"currentMana"`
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
	CurrentHP         int    `json:"currentHp"`
	CurrentMana       int    `json:"currentMana"`
	BacklashDamage    int    `json:"backlashDamage"`
	PlayerKilled      bool   `json:"playerKilled"`
	NextSpellCastUnix int64  `json:"nextSpellCastUnix,omitempty"`
}

type SpellCreationFailedMessage struct {
	Type    string                     `json:"type"`
	Payload SpellCreationFailedPayload `json:"payload"`
}

type SpellResultPayload struct {
	PlayerID            string                      `json:"playerId"`
	SpellID             string                      `json:"spellId"`
	DisplayName         string                      `json:"displayName"`
	TargetID            string                      `json:"targetId"`
	ElementMarkID       string                      `json:"elementMarkId,omitempty"`
	Damage              int                         `json:"damage"`
	Healing             int                         `json:"healing,omitempty"`
	MonsterCurrentHP    int                         `json:"monsterCurrentHp"`
	MonsterMaxHP        int                         `json:"monsterMaxHp"`
	PlayerCurrentHP     int                         `json:"playerCurrentHp,omitempty"`
	PlayerMaxHP         int                         `json:"playerMaxHp,omitempty"`
	PlayerActiveEffects []PlayerStatusEffectPayload `json:"playerActiveEffects,omitempty"`
	BuffEffect          *SpellBuffEffectPayload     `json:"buffEffect,omitempty"`
	Killed              bool                        `json:"killed"`
	NextSpellCastUnix   int64                       `json:"nextSpellCastUnix,omitempty"`
}

type SpellResultMessage struct {
	Type    string             `json:"type"`
	Payload SpellResultPayload `json:"payload"`
}
