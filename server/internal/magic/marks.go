package magic

type MarkID string

type MarkCategory string

const (
	MarkCategoryCrystal  MarkCategory = "crystal"
	MarkCategoryFunction MarkCategory = "function"
)

const (
	MarkFire  MarkID = "fire"
	MarkWater MarkID = "water"
	MarkAir   MarkID = "air"
	MarkEarth MarkID = "earth"

	MarkAttack MarkID = "attack"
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
		Category: MarkCategoryCrystal,
	},
	MarkWater: {
		MarkID:   MarkWater,
		Name:     "Water",
		Category: MarkCategoryCrystal,
	},
	MarkAir: {
		MarkID:   MarkAir,
		Name:     "Air",
		Category: MarkCategoryCrystal,
	},
	MarkEarth: {
		MarkID:   MarkEarth,
		Name:     "Earth",
		Category: MarkCategoryCrystal,
	},
	MarkAttack: {
		MarkID:   MarkAttack,
		Name:     "Attack",
		Category: MarkCategoryFunction,
	},
}

func GetMarkDefinition(markID MarkID) (MarkDefinition, bool) {
	definition, ok := MarkDefinitions[markID]
	return definition, ok
}

func IsCrystalMark(markID MarkID) bool {
	definition, ok := GetMarkDefinition(markID)
	return ok && definition.Category == MarkCategoryCrystal
}

func IsSpellTypeMark(markID MarkID) bool {
	definition, ok := GetMarkDefinition(markID)
	return ok && definition.Category == MarkCategoryFunction
}
