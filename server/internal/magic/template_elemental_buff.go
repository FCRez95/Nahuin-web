package magic

import (
	"fmt"
	"time"
)

const elementalBuffCooldownSeconds = 2.5

type BuffProfile struct {
	ElementMarkID MarkID
	DisplayName   string
}

var BuffProfiles = map[MarkID]BuffProfile{
	MarkFire: {
		ElementMarkID: MarkFire,
		DisplayName:   "Fire",
	},
	MarkAir: {
		ElementMarkID: MarkAir,
		DisplayName:   "Air",
	},
	MarkWater: {
		ElementMarkID: MarkWater,
		DisplayName:   "Water",
	},
	MarkEarth: {
		ElementMarkID: MarkEarth,
		DisplayName:   "Earth",
	},
}

func BuildElementalBuffSpell(request SpellBuildRequest) (PreparedSpell, error) {
	profile, err := buffProfile(request.Path.Element)
	if err != nil {
		return PreparedSpell{}, err
	}

	return PreparedSpell{
		SpellID:              request.Path.SpellID(),
		DisplayName:          fmt.Sprintf("%s Buff", profile.DisplayName),
		TemplateID:           SpellTemplateBuff,
		Path:                 request.Path,
		ElementMarkID:        request.Path.Element,
		SpecializationMarkID: request.Path.Specialization,
		AimType:              AimTypeSelf,
		ManaCost:             request.ManaCharged,
		CooldownSeconds:      elementalBuffCooldownSeconds,
		BuffEffect:           buildElementalBuffEffect(request.Path.Element, request.ManaCharged),
		CreatedAtUnix:        time.Now().UnixMilli(),
	}, nil
}

func buffProfile(elementMarkID MarkID) (BuffProfile, error) {
	profile, ok := BuffProfiles[elementMarkID]
	if !ok {
		return BuffProfile{}, fmt.Errorf("unsupported elemental crystal mark for buff template: %s", elementMarkID)
	}
	return profile, nil
}

func buildElementalBuffEffect(elementMarkID MarkID, manaCharged int) *PreparedSpellBuffEffect {
	mana := float64(manaCharged)
	effect := &PreparedSpellBuffEffect{
		DurationSeconds: 60 * (1 + 0.02*mana),
	}

	switch elementMarkID {
	case MarkFire:
		effect.AttackSpeedPercent = 10 + 0.3*mana
		effect.MovementSpeedPercent = 5 + 0.15*mana
	case MarkAir:
		effect.MovementSpeedPercent = 10 + 0.3*mana
		effect.DodgeChancePercent = 5 + 0.2*mana
	case MarkWater:
		effect.MovementSpeedPercent = 10 + 0.3*mana
		effect.DefensePercent = 5 + 0.15*mana
	case MarkEarth:
		effect.DefensePercent = 10 + 0.3*mana
		effect.BlockChancePercent = 5 + 0.2*mana
	default:
		return nil
	}

	return effect
}
