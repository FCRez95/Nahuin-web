package magic

type SpellTemplateID string

type AimType string

type ElementalRiderEffectType string

const (
	SpellTemplateAttack SpellTemplateID = "attack"
)

const (
	AimTypeSelectedTarget AimType = "selected_target"
)

const (
	ElementalRiderEffectWeakBurn ElementalRiderEffectType = "weak_burn"
	ElementalRiderEffectWeakSlow ElementalRiderEffectType = "weak_slow"
	ElementalRiderEffectWeakRoot ElementalRiderEffectType = "weak_root"
	ElementalRiderEffectWeakPush ElementalRiderEffectType = "weak_push"
)
