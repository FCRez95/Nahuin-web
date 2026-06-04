package protocol

type CreateSpellPayload struct {
	PlayerID    string   `json:"playerId"`
	Marks       []string `json:"marks"`
	ManaCharged int      `json:"manaCharged"`
}

type SpellCastPayload struct {
	PlayerID string `json:"playerId"`
}

type SpellCreatedPayload struct {
	PlayerID    string  `json:"playerId"`
	SpellID     string  `json:"spellId"`
	DisplayName string  `json:"displayName"`
	AimType     string  `json:"aimType"`
	ManaCost    int     `json:"manaCost"`
	Range       float64 `json:"range"`
	Cooldown    float64 `json:"cooldown"`
	DamageMin   int     `json:"damageMin"`
	DamageMax   int     `json:"damageMax"`
}

type SpellCreatedMessage struct {
	Type    string              `json:"type"`
	Payload SpellCreatedPayload `json:"payload"`
}

type SpellCreationFailedPayload struct {
	PlayerID string `json:"playerId"`
	Reason   string `json:"reason"`
}

type SpellCreationFailedMessage struct {
	Type    string                     `json:"type"`
	Payload SpellCreationFailedPayload `json:"payload"`
}

type SpellResultPayload struct {
	PlayerID         string `json:"playerId"`
	SpellID          string `json:"spellId"`
	DisplayName      string `json:"displayName"`
	TargetID         string `json:"targetId"`
	Damage           int    `json:"damage"`
	MonsterCurrentHP int    `json:"monsterCurrentHp"`
	MonsterMaxHP     int    `json:"monsterMaxHp"`
	Killed           bool   `json:"killed"`
}

type SpellResultMessage struct {
	Type    string             `json:"type"`
	Payload SpellResultPayload `json:"payload"`
}
