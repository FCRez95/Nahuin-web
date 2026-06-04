package magic

import "fmt"

func BuildPreparedSpell(request SpellBuildRequest, playerOwnedMarks []MarkID) (SpellBuildResult, error) {
	if err := validateBuildRequest(request, playerOwnedMarks); err != nil {
		return SpellBuildResult{}, err
	}

	crystalMark := request.Marks[0]
	functionMark := request.Marks[1]

	switch {
	case IsCrystalMark(crystalMark) && functionMark == MarkAttack:
		preparedSpell, err := BuildElementalAttackSpell(request, crystalMark)
		if err != nil {
			return SpellBuildResult{}, err
		}

		return SpellBuildResult{
			PreparedSpell: preparedSpell,
		}, nil
	default:
		return SpellBuildResult{}, fmt.Errorf("unsupported mark combination")
	}
}

func validateBuildRequest(request SpellBuildRequest, playerOwnedMarks []MarkID) error {
	if request.PlayerID == "" {
		return fmt.Errorf("missing player id")
	}

	if len(request.Marks) != 2 {
		return fmt.Errorf("expected exactly 2 marks")
	}

	if request.ManaCharged <= 0 {
		return fmt.Errorf("mana charged must be greater than 0")
	}

	if request.MagicLevel <= 0 {
		return fmt.Errorf("magic level must be greater than 0")
	}

	for _, markID := range request.Marks {
		if _, ok := GetMarkDefinition(markID); !ok {
			return fmt.Errorf("unknown mark: %s", markID)
		}

		if !markExistsInList(markID, playerOwnedMarks) {
			return fmt.Errorf("player does not own mark: %s", markID)
		}
	}

	if err := ValidateSpellCreationPath(request.Marks); err != nil {
		return err
	}

	return nil
}

func markExistsInList(markID MarkID, marks []MarkID) bool {
	for _, ownedMark := range marks {
		if ownedMark == markID {
			return true
		}
	}

	return false
}
