package magic

type PreparedSpell struct {
	SpellID              string
	DisplayName          string
	TemplateID           SpellTemplateID
	Path                 SpellPath
	ElementMarkID        MarkID
	SpecializationMarkID MarkID

	AimType AimType

	ManaCost        int
	Range           float64
	CooldownSeconds float64

	DamageMin int
	DamageMax int

	HealingMin int
	HealingMax int

	ElementalEffect *PreparedSpellElementalEffect
	BuffEffect      *PreparedSpellBuffEffect

	CreatedAtUnix int64
}

type PreparedSpellElementalEffect struct {
	EffectType        ElementalRiderEffectType
	DurationSeconds   float64
	DamagePerSecond   float64
	SlowPercent       float64
	PushDistanceTiles float64
}

type PreparedSpellBuffEffect struct {
	DurationSeconds      float64
	AttackSpeedPercent   float64
	MovementSpeedPercent float64
	DefensePercent       float64
	DodgeChancePercent   float64
	BlockChancePercent   float64
}
