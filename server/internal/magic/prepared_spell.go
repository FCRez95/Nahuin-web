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

	ElementalEffect *PreparedSpellElementalEffect

	CreatedAtUnix int64
	LastCastUnix  int64
}

type PreparedSpellElementalEffect struct {
	EffectType        ElementalRiderEffectType
	DurationSeconds   float64
	DamagePerSecond   float64
	SlowPercent       float64
	PushDistanceTiles float64
}
