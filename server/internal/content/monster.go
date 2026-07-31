package content

import (
	"fmt"
	"math"
	"sort"
)

type MonsterStats struct {
	MaxHP                int      `json:"maxHp"`
	ExperienceReward     int      `json:"experienceReward"`
	AttackPower          int      `json:"attackPower"`
	AttackInterval       float64  `json:"attackInterval"`
	AttackRange          float64  `json:"attackRange"`
	MovementSpeed        float64  `json:"movementSpeed"`
	AggroRange           float64  `json:"aggroRange"`
	ChaseRange           float64  `json:"chaseRange"`
	DodgeChance          float64  `json:"dodgeChance"`
	BlockChance          float64  `json:"blockChance"`
	Defense              int      `json:"defense"`
	HPRegen              float64  `json:"hpRegen"`
	ManaRegen            float64  `json:"manaRegen"`
	ElementalResistances []string `json:"elementalResistances,omitempty"`
	ElementalWeaknesses  []string `json:"elementalWeaknesses,omitempty"`
}

type MonsterDefinition struct {
	MonsterID string
	Stats     MonsterStats
}

type MonsterRegistry struct {
	definitions map[string]MonsterDefinition
	monsterIDs  []string
}

func NewMonsterRegistry(
	definitions []MonsterDefinition,
) (*MonsterRegistry, error) {
	registry := &MonsterRegistry{
		definitions: make(map[string]MonsterDefinition, len(definitions)),
		monsterIDs:  make([]string, 0, len(definitions)),
	}
	for _, definition := range definitions {
		if err := ValidateMonsterDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.definitions[definition.MonsterID]; exists {
			return nil, fmt.Errorf(
				"duplicate monster ID %q",
				definition.MonsterID,
			)
		}
		copied := copyMonsterDefinition(definition)
		registry.definitions[copied.MonsterID] = copied
		registry.monsterIDs = append(registry.monsterIDs, copied.MonsterID)
	}
	sort.Strings(registry.monsterIDs)
	return registry, nil
}

func (registry *MonsterRegistry) Get(
	monsterID string,
) (MonsterDefinition, bool) {
	if registry == nil {
		return MonsterDefinition{}, false
	}
	definition, ok := registry.definitions[monsterID]
	if !ok {
		return MonsterDefinition{}, false
	}
	return copyMonsterDefinition(definition), true
}

func (registry *MonsterRegistry) All() []MonsterDefinition {
	if registry == nil {
		return []MonsterDefinition{}
	}
	result := make([]MonsterDefinition, 0, len(registry.monsterIDs))
	for _, monsterID := range registry.monsterIDs {
		definition, _ := registry.Get(monsterID)
		result = append(result, definition)
	}
	return result
}

func ValidateMonsterDefinition(definition MonsterDefinition) error {
	if err := validateIdentifier("monster ID", definition.MonsterID); err != nil {
		return err
	}
	stats := definition.Stats
	if stats.MaxHP <= 0 {
		return fmt.Errorf(
			"monster %q has non-positive maximum HP",
			definition.MonsterID,
		)
	}
	if stats.ExperienceReward < 0 ||
		stats.AttackPower < 0 ||
		stats.Defense < 0 {
		return fmt.Errorf(
			"monster %q has negative integer statistics",
			definition.MonsterID,
		)
	}
	for label, value := range map[string]float64{
		"attack interval": stats.AttackInterval,
		"attack range":    stats.AttackRange,
		"movement speed":  stats.MovementSpeed,
		"aggro range":     stats.AggroRange,
		"chase range":     stats.ChaseRange,
	} {
		if !positiveFinite(value) {
			return fmt.Errorf(
				"monster %q has invalid %s",
				definition.MonsterID,
				label,
			)
		}
	}
	if stats.AttackInterval > float64(math.MaxInt64)/1000 {
		return fmt.Errorf(
			"monster %q attack interval overflows milliseconds",
			definition.MonsterID,
		)
	}
	if stats.ChaseRange < stats.AggroRange {
		return fmt.Errorf(
			"monster %q chase range is smaller than aggro range",
			definition.MonsterID,
		)
	}
	for label, value := range map[string]float64{
		"dodge chance": stats.DodgeChance,
		"block chance": stats.BlockChance,
	} {
		if !finiteNonNegative(value) || value > 1 {
			return fmt.Errorf(
				"monster %q has invalid %s",
				definition.MonsterID,
				label,
			)
		}
	}
	for label, value := range map[string]float64{
		"HP regeneration":   stats.HPRegen,
		"mana regeneration": stats.ManaRegen,
	} {
		if !finiteNonNegative(value) {
			return fmt.Errorf(
				"monster %q has invalid %s",
				definition.MonsterID,
				label,
			)
		}
	}
	resistances, err := validateMonsterElements(
		definition.MonsterID,
		"resistance",
		stats.ElementalResistances,
	)
	if err != nil {
		return err
	}
	weaknesses, err := validateMonsterElements(
		definition.MonsterID,
		"weakness",
		stats.ElementalWeaknesses,
	)
	if err != nil {
		return err
	}
	for element := range weaknesses {
		if _, overlap := resistances[element]; overlap {
			return fmt.Errorf(
				"monster %q element %q is both a resistance and weakness",
				definition.MonsterID,
				element,
			)
		}
	}
	return nil
}

func validateMonsterElements(
	monsterID string,
	label string,
	elements []string,
) (map[string]struct{}, error) {
	result := make(map[string]struct{}, len(elements))
	for _, element := range elements {
		switch element {
		case "fire", "air", "water", "earth":
		default:
			return nil, fmt.Errorf(
				"monster %q has unsupported elemental %s %q",
				monsterID,
				label,
				element,
			)
		}
		if _, duplicate := result[element]; duplicate {
			return nil, fmt.Errorf(
				"monster %q has duplicate elemental %s %q",
				monsterID,
				label,
				element,
			)
		}
		result[element] = struct{}{}
	}
	return result, nil
}

func copyMonsterDefinition(definition MonsterDefinition) MonsterDefinition {
	copied := definition
	copied.Stats.ElementalResistances = append(
		[]string(nil),
		definition.Stats.ElementalResistances...,
	)
	copied.Stats.ElementalWeaknesses = append(
		[]string(nil),
		definition.Stats.ElementalWeaknesses...,
	)
	return copied
}
