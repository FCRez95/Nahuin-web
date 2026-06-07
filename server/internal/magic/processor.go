package magic

import "fmt"

func BuildPreparedSpell(request SpellBuildRequest, characterMagic CharacterMagicState) (SpellBuildResult, error) {
	if err := validateBuildRequest(request, characterMagic); err != nil {
		return SpellBuildResult{}, err
	}

	switch request.Path.Specialization {
	case MarkAttack:
		preparedSpell, err := BuildElementalAttackSpell(request)
		if err != nil {
			return SpellBuildResult{}, err
		}

		return SpellBuildResult{
			PreparedSpell: preparedSpell,
		}, nil
	case MarkHeal:
		preparedSpell, err := BuildElementalHealSpell(request)
		if err != nil {
			return SpellBuildResult{}, err
		}

		return SpellBuildResult{
			PreparedSpell: preparedSpell,
		}, nil
	case MarkBuff:
		preparedSpell, err := BuildElementalBuffSpell(request)
		if err != nil {
			return SpellBuildResult{}, err
		}

		return SpellBuildResult{
			PreparedSpell: preparedSpell,
		}, nil
	default:
		return SpellBuildResult{}, fmt.Errorf("spell behavior is not implemented for specialization: %s", request.Path.Specialization)
	}
}

func validateBuildRequest(request SpellBuildRequest, characterMagic CharacterMagicState) error {
	if request.PlayerID == "" {
		return fmt.Errorf("missing player id")
	}

	if request.ManaCharged <= 0 {
		return fmt.Errorf("mana charged must be greater than 0")
	}

	if request.MagicLevel <= 0 {
		return fmt.Errorf("magic level must be greater than 0")
	}

	if err := ValidateSpellPath(request.Path, characterMagic, DefaultCompatibilityGraph); err != nil {
		return err
	}

	if request.Path.RequiredTier() > TierSpecialization {
		return fmt.Errorf("spell behavior is not implemented for deeper path tier: %d", request.Path.RequiredTier())
	}

	return nil
}
