package magic

type SpellTemplateID string

type AimType string

type ElementalRiderEffectType string

const (
	SpellTemplateAttack SpellTemplateID = "attack"
	SpellTemplateHeal   SpellTemplateID = "heal"
	SpellTemplateBuff   SpellTemplateID = "buff"
)

const (
	AimTypeSelectedTarget AimType = "selected_target"
	AimTypeSelf           AimType = "self"
)

const (
	ElementalRiderEffectWeakBurn ElementalRiderEffectType = "weak_burn"
	ElementalRiderEffectWeakSlow ElementalRiderEffectType = "weak_slow"
	ElementalRiderEffectWeakRoot ElementalRiderEffectType = "weak_root"
	ElementalRiderEffectWeakPush ElementalRiderEffectType = "weak_push"
)
