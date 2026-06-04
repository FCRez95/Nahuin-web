package magic

type SpellTemplateID string

type AimType string

type SpellEffectType string

const (
	SpellTemplateElementalBurst SpellTemplateID = "elemental_attack"
)

const (
	AimTypeSelectedTarget AimType = "selected_target"
)

const (
	SpellEffectBurn SpellEffectType = "burn"
	SpellEffectSlow SpellEffectType = "slow"
	SpellEffectPush SpellEffectType = "push"
	SpellEffectRoot SpellEffectType = "root"
)
