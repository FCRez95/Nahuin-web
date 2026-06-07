package combat

import (
	"math"

	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

const (
	elementalResistanceMultiplier = 0.7
	elementalWeaknessMultiplier   = 1.3
)

func applyPreparedSpellElementalDamageModifier(
	damage int,
	spell *magic.PreparedSpell,
	monster *world.RuntimeMonster,
) int {
	return int(math.Round(applyMonsterElementalDamageMultiplier(
		float64(damage),
		preparedSpellElementID(spell),
		monster,
	)))
}

func applyMonsterElementalDamageMultiplier(
	damage float64,
	elementID string,
	monster *world.RuntimeMonster,
) float64 {
	if damage <= 0 || elementID == "" || monster == nil {
		return damage
	}

	if hasElementalModifier(monster.Stats.ElementalResistances, elementID) {
		return damage * elementalResistanceMultiplier
	}

	if hasElementalModifier(monster.Stats.ElementalWeaknesses, elementID) {
		return damage * elementalWeaknessMultiplier
	}

	return damage
}

func preparedSpellElementID(spell *magic.PreparedSpell) string {
	if spell == nil {
		return ""
	}

	if spell.ElementMarkID != "" {
		return string(spell.ElementMarkID)
	}

	return string(spell.Path.Element)
}

func hasElementalModifier(elements []string, elementID string) bool {
	for _, element := range elements {
		if element == elementID {
			return true
		}
	}

	return false
}
