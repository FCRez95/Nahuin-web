package magic

type MarkID string

type MarkCategory string

const (
	MarkCategoryElementalCrystal MarkCategory = "elemental_crystal"
	MarkCategorySpecialization   MarkCategory = "specialization"
	MarkCategoryAim              MarkCategory = "aim"
	MarkCategoryExtraEffect      MarkCategory = "extra_effect"
)

const (
	MarkFire  MarkID = "fire"
	MarkWater MarkID = "water"
	MarkAir   MarkID = "air"
	MarkEarth MarkID = "earth"

	MarkAttack   MarkID = "attack"
	MarkBuff     MarkID = "buff"
	MarkMobility MarkID = "mobility"
	MarkUtility  MarkID = "utility"
	MarkHeal     MarkID = "heal"

	MarkSelectedTarget MarkID = "selected_target"
	MarkSelf           MarkID = "self"
	MarkProjectile     MarkID = "projectile"
	MarkLine           MarkID = "line"
	MarkCone           MarkID = "cone"
	MarkArea           MarkID = "area"
	MarkStripe         MarkID = "stripe"
	MarkGroundPoint    MarkID = "ground_point"

	MarkBurn       MarkID = "burn"
	MarkSlow       MarkID = "slow"
	MarkPush       MarkID = "push"
	MarkPull       MarkID = "pull"
	MarkRoot       MarkID = "root"
	MarkRegenerate MarkID = "regenerate"
	MarkPierce     MarkID = "pierce"
	MarkLingering  MarkID = "lingering"
	MarkChain      MarkID = "chain"
	MarkDuration   MarkID = "duration"
	MarkEnhance    MarkID = "enhance"
)

type MarkDefinition struct {
	MarkID   MarkID
	Name     string
	Category MarkCategory
}

var MarkDefinitions = map[MarkID]MarkDefinition{
	MarkFire: {
		MarkID:   MarkFire,
		Name:     "Fire",
		Category: MarkCategoryElementalCrystal,
	},
	MarkWater: {
		MarkID:   MarkWater,
		Name:     "Water",
		Category: MarkCategoryElementalCrystal,
	},
	MarkAir: {
		MarkID:   MarkAir,
		Name:     "Air",
		Category: MarkCategoryElementalCrystal,
	},
	MarkEarth: {
		MarkID:   MarkEarth,
		Name:     "Earth",
		Category: MarkCategoryElementalCrystal,
	},
	MarkAttack: {
		MarkID:   MarkAttack,
		Name:     "Attack",
		Category: MarkCategorySpecialization,
	},
	MarkBuff: {
		MarkID:   MarkBuff,
		Name:     "Buff",
		Category: MarkCategorySpecialization,
	},
	MarkMobility: {
		MarkID:   MarkMobility,
		Name:     "Mobility",
		Category: MarkCategorySpecialization,
	},
	MarkUtility: {
		MarkID:   MarkUtility,
		Name:     "Utility",
		Category: MarkCategorySpecialization,
	},
	MarkHeal: {
		MarkID:   MarkHeal,
		Name:     "Heal",
		Category: MarkCategorySpecialization,
	},
	MarkSelectedTarget: {
		MarkID:   MarkSelectedTarget,
		Name:     "Selected Target",
		Category: MarkCategoryAim,
	},
	MarkSelf: {
		MarkID:   MarkSelf,
		Name:     "Self",
		Category: MarkCategoryAim,
	},
	MarkProjectile: {
		MarkID:   MarkProjectile,
		Name:     "Projectile",
		Category: MarkCategoryAim,
	},
	MarkLine: {
		MarkID:   MarkLine,
		Name:     "Line",
		Category: MarkCategoryAim,
	},
	MarkCone: {
		MarkID:   MarkCone,
		Name:     "Cone",
		Category: MarkCategoryAim,
	},
	MarkArea: {
		MarkID:   MarkArea,
		Name:     "Area",
		Category: MarkCategoryAim,
	},
	MarkStripe: {
		MarkID:   MarkStripe,
		Name:     "Stripe",
		Category: MarkCategoryAim,
	},
	MarkGroundPoint: {
		MarkID:   MarkGroundPoint,
		Name:     "Ground Point",
		Category: MarkCategoryAim,
	},
	MarkBurn: {
		MarkID:   MarkBurn,
		Name:     "Burn",
		Category: MarkCategoryExtraEffect,
	},
	MarkSlow: {
		MarkID:   MarkSlow,
		Name:     "Slow",
		Category: MarkCategoryExtraEffect,
	},
	MarkPush: {
		MarkID:   MarkPush,
		Name:     "Push",
		Category: MarkCategoryExtraEffect,
	},
	MarkPull: {
		MarkID:   MarkPull,
		Name:     "Pull",
		Category: MarkCategoryExtraEffect,
	},
	MarkRoot: {
		MarkID:   MarkRoot,
		Name:     "Root",
		Category: MarkCategoryExtraEffect,
	},
	MarkRegenerate: {
		MarkID:   MarkRegenerate,
		Name:     "Regenerate",
		Category: MarkCategoryExtraEffect,
	},
	MarkPierce: {
		MarkID:   MarkPierce,
		Name:     "Pierce",
		Category: MarkCategoryExtraEffect,
	},
	MarkLingering: {
		MarkID:   MarkLingering,
		Name:     "Lingering",
		Category: MarkCategoryExtraEffect,
	},
	MarkChain: {
		MarkID:   MarkChain,
		Name:     "Chain",
		Category: MarkCategoryExtraEffect,
	},
	MarkDuration: {
		MarkID:   MarkDuration,
		Name:     "Duration",
		Category: MarkCategoryExtraEffect,
	},
	MarkEnhance: {
		MarkID:   MarkEnhance,
		Name:     "Enhance",
		Category: MarkCategoryExtraEffect,
	},
}

func GetMarkDefinition(markID MarkID) (MarkDefinition, bool) {
	definition, ok := MarkDefinitions[markID]
	return definition, ok
}

func IsElementalCrystalMark(markID MarkID) bool {
	definition, ok := GetMarkDefinition(markID)
	return ok && definition.Category == MarkCategoryElementalCrystal
}

func IsSpecializationMark(markID MarkID) bool {
	definition, ok := GetMarkDefinition(markID)
	return ok && definition.Category == MarkCategorySpecialization
}

func IsAimMark(markID MarkID) bool {
	definition, ok := GetMarkDefinition(markID)
	return ok && definition.Category == MarkCategoryAim
}

func IsExtraEffectMark(markID MarkID) bool {
	definition, ok := GetMarkDefinition(markID)
	return ok && definition.Category == MarkCategoryExtraEffect
}

func AllElementalCrystalMarks() []MarkID {
	return []MarkID{MarkFire, MarkAir, MarkEarth, MarkWater}
}

func AllSpecializationMarks() []MarkID {
	return []MarkID{MarkAttack, MarkBuff, MarkMobility, MarkUtility, MarkHeal}
}
