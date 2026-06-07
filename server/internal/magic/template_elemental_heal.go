package magic

import (
	"fmt"
	"math"
	"time"
)

const (
	elementalHealMagicHealingPerLevel = 0.05

	elementalHealCooldownSeconds = 2.5
)

type HealProfile struct {
	ElementMarkID MarkID
	DisplayName   string
	HealingMin    int
	HealingMax    int
}

var HealProfiles = map[MarkID]HealProfile{
	MarkWater: {
		ElementMarkID: MarkWater,
		DisplayName:   "Water",
		HealingMin:    4,
		HealingMax:    6,
	},
}

func BuildElementalHealSpell(request SpellBuildRequest) (PreparedSpell, error) {
	profile, err := healProfile(request.Path.Element)
	if err != nil {
		return PreparedSpell{}, err
	}

	healingMin, healingMax := calculateElementalHealRange(
		profile,
		request.ManaCharged,
		request.MagicLevel,
	)

	return PreparedSpell{
		SpellID:              request.Path.SpellID(),
		DisplayName:          fmt.Sprintf("%s Heal", profile.DisplayName),
		TemplateID:           SpellTemplateHeal,
		Path:                 request.Path,
		ElementMarkID:        request.Path.Element,
		SpecializationMarkID: request.Path.Specialization,
		AimType:              AimTypeSelf,
		ManaCost:             request.ManaCharged,
		CooldownSeconds:      elementalHealCooldownSeconds,
		HealingMin:           healingMin,
		HealingMax:           healingMax,
		CreatedAtUnix:        time.Now().UnixMilli(),
	}, nil
}

func healProfile(elementMarkID MarkID) (HealProfile, error) {
	profile, ok := HealProfiles[elementMarkID]
	if !ok {
		return HealProfile{}, fmt.Errorf("unsupported elemental crystal mark for heal template: %s", elementMarkID)
	}
	return profile, nil
}

func calculateElementalHealRange(profile HealProfile, manaCharged int, magicLevel int) (int, int) {
	manaMultiplier := 1 + float64(manaCharged)/10
	magicMultiplier := 1 + float64(magicLevel)*elementalHealMagicHealingPerLevel

	minHealing := float64(profile.HealingMin) * manaMultiplier * magicMultiplier
	maxHealing := float64(profile.HealingMax) * manaMultiplier * magicMultiplier

	return int(math.Round(minHealing)), int(math.Round(maxHealing))
}
