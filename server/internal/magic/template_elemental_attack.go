package magic

import (
	"fmt"
	"math"
	"time"
)

const (
	elementalAttackTemplateDamageMin = 1
	elementalAttackTemplateDamageMax = 3

	elementalAttackCrystalDamageMin = 1
	elementalAttackCrystalDamageMax = 3

	elementalAttackMagicDamagePerLevel = 0.05

	elementalAttackRange           = 4
	elementalAttackCooldownSeconds = 2.5
)

func BuildElementalAttackSpell(request SpellBuildRequest, crystalMark MarkID) (PreparedSpell, error) {
	displayName, err := elementalAttackDisplayName(crystalMark)
	if err != nil {
		return PreparedSpell{}, err
	}

	damageMin, damageMax := calculateElementalAttackDamageRange(
		request.ManaCharged,
		request.MagicLevel,
	)

	effects, err := elementalAttackEffects(crystalMark)
	if err != nil {
		return PreparedSpell{}, err
	}

	return PreparedSpell{
		SpellID:         fmt.Sprintf("%s_attack", crystalMark),
		DisplayName:     displayName,
		TemplateID:      SpellTemplateElementalBurst,
		CrystalMarkID:   crystalMark,
		AimType:         AimTypeSelectedTarget,
		ManaCost:        request.ManaCharged,
		Range:           elementalAttackRange,
		CooldownSeconds: elementalAttackCooldownSeconds,
		DamageMin:       damageMin,
		DamageMax:       damageMax,
		Effects:         effects,
		CreatedAtUnix:   time.Now().UnixMilli(),
	}, nil
}

func elementalAttackDisplayName(crystalMark MarkID) (string, error) {
	switch crystalMark {
	case MarkFire:
		return "Fire Attack", nil
	case MarkWater:
		return "Water Attack", nil
	case MarkAir:
		return "Air Attack", nil
	case MarkEarth:
		return "Earth Attack", nil
	default:
		return "", fmt.Errorf("unsupported crystal mark for elemental burst: %s", crystalMark)
	}
}

func calculateElementalAttackDamageRange(manaCharged int, magicLevel int) (int, int) {
	manaMultiplier := 1 + float64(manaCharged)/10
	magicMultiplier := 1 + float64(magicLevel)*elementalAttackMagicDamagePerLevel

	minDamage := (elementalAttackTemplateDamageMin + elementalAttackCrystalDamageMin*manaMultiplier) * magicMultiplier
	maxDamage := (elementalAttackTemplateDamageMax + elementalAttackCrystalDamageMax*manaMultiplier) * magicMultiplier

	return int(math.Round(minDamage)), int(math.Round(maxDamage))
}

func elementalAttackEffects(crystalMark MarkID) ([]PreparedSpellEffect, error) {
	switch crystalMark {
	case MarkFire:
		return []PreparedSpellEffect{
			{
				EffectType: SpellEffectBurn,
				Chance:     0.20,
				Power:      3,
				Duration:   3,
			},
		}, nil
	case MarkWater:
		return []PreparedSpellEffect{
			{
				EffectType: SpellEffectSlow,
				Chance:     0.20,
				Power:      0.20,
				Duration:   3,
			},
		}, nil
	case MarkAir:
		return []PreparedSpellEffect{
			{
				EffectType: SpellEffectPush,
				Chance:     0.20,
				Power:      1,
				Duration:   0,
			},
		}, nil
	case MarkEarth:
		return []PreparedSpellEffect{
			{
				EffectType: SpellEffectRoot,
				Chance:     0.20,
				Power:      1,
				Duration:   1,
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported crystal mark for elemental attack effects: %s", crystalMark)
	}
}
