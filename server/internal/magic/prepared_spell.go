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

	Effects []PreparedSpellEffect

	CreatedAtUnix int64
	LastCastUnix  int64
}

type PreparedSpellEffect struct {
	EffectType SpellEffectType
	Chance     float64
	Power      float64
	Duration   float64
}
