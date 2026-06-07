package magic

import (
	"fmt"
	"math"
	"time"
)

const (
	elementalAttackMagicDamagePerLevel = 0.05

	elementalAttackRange           = 4
	elementalAttackCooldownSeconds = 2.5

	elementalAttackWeakBurnDurationSeconds = 5
	elementalAttackWeakSlowDurationSeconds = 5
)

type ElementProfile struct {
	ElementMarkID MarkID
	DisplayName   string
	DamageMin     int
	DamageMax     int
}

var ElementProfiles = map[MarkID]ElementProfile{
	MarkFire: {
		ElementMarkID: MarkFire,
		DisplayName:   "Fire",
		DamageMin:     3,
		DamageMax:     5,
	},
	MarkAir: {
		ElementMarkID: MarkAir,
		DisplayName:   "Air",
		DamageMin:     2,
		DamageMax:     4,
	},
	MarkEarth: {
		ElementMarkID: MarkEarth,
		DisplayName:   "Earth",
		DamageMin:     2,
		DamageMax:     6,
	},
	MarkWater: {
		ElementMarkID: MarkWater,
		DisplayName:   "Water",
		DamageMin:     2,
		DamageMax:     4,
	},
}

func BuildElementalAttackSpell(request SpellBuildRequest) (PreparedSpell, error) {
	profile, err := elementProfile(request.Path.Element)
	if err != nil {
		return PreparedSpell{}, err
	}

	damageMin, damageMax := calculateElementalAttackDamageRange(
		profile,
		request.ManaCharged,
		request.MagicLevel,
	)

	return PreparedSpell{
		SpellID:              request.Path.SpellID(),
		DisplayName:          fmt.Sprintf("%s Attack", profile.DisplayName),
		TemplateID:           SpellTemplateAttack,
		Path:                 request.Path,
		ElementMarkID:        request.Path.Element,
		SpecializationMarkID: request.Path.Specialization,
		AimType:              AimTypeSelectedTarget,
		ManaCost:             request.ManaCharged,
		Range:                elementalAttackRange,
		CooldownSeconds:      elementalAttackCooldownSeconds,
		DamageMin:            damageMin,
		DamageMax:            damageMax,
		ElementalEffect:      buildElementalAttackEffect(request.Path.Element, request.ManaCharged),
		CreatedAtUnix:        time.Now().UnixMilli(),
	}, nil
}

func elementProfile(elementMarkID MarkID) (ElementProfile, error) {
	profile, ok := ElementProfiles[elementMarkID]
	if !ok {
		return ElementProfile{}, fmt.Errorf("unsupported elemental crystal mark for attack template: %s", elementMarkID)
	}
	return profile, nil
}

func calculateElementalAttackDamageRange(profile ElementProfile, manaCharged int, magicLevel int) (int, int) {
	manaMultiplier := 1 + float64(manaCharged)/10
	magicMultiplier := 1 + float64(magicLevel)*elementalAttackMagicDamagePerLevel

	minDamage := float64(profile.DamageMin) * manaMultiplier * magicMultiplier
	maxDamage := float64(profile.DamageMax) * manaMultiplier * magicMultiplier

	return int(math.Round(minDamage)), int(math.Round(maxDamage))
}

func buildElementalAttackEffect(elementMarkID MarkID, manaCharged int) *PreparedSpellElementalEffect {
	mana := float64(manaCharged)

	switch elementMarkID {
	case MarkFire:
		return &PreparedSpellElementalEffect{
			EffectType:      ElementalRiderEffectWeakBurn,
			DurationSeconds: elementalAttackWeakBurnDurationSeconds,
			DamagePerSecond: 1 * (1 + 0.035*mana),
		}
	case MarkWater:
		return &PreparedSpellElementalEffect{
			EffectType:      ElementalRiderEffectWeakSlow,
			DurationSeconds: elementalAttackWeakSlowDurationSeconds,
			SlowPercent:     10 + 0.5*mana,
		}
	case MarkEarth:
		return &PreparedSpellElementalEffect{
			EffectType:      ElementalRiderEffectWeakRoot,
			DurationSeconds: 1 * (1 + 0.035*mana),
		}
	case MarkAir:
		return &PreparedSpellElementalEffect{
			EffectType:        ElementalRiderEffectWeakPush,
			PushDistanceTiles: 0.5 * (1 + 0.025*mana),
		}
	default:
		return nil
	}
}
