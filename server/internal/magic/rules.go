package magic

import "fmt"

type SpellCreationRule struct {
	RequiredPrefix []MarkID
	AllowedNext    []MarkID
}

var SpellCreationRules = []SpellCreationRule{
	{
		RequiredPrefix: []MarkID{},
		AllowedNext: []MarkID{
			MarkFire,
			MarkWater,
			MarkAir,
			MarkEarth,
		},
	},
	{
		RequiredPrefix: []MarkID{MarkFire},
		AllowedNext: []MarkID{
			MarkAttack,
		},
	},
	{
		RequiredPrefix: []MarkID{MarkWater},
		AllowedNext: []MarkID{
			MarkAttack,
		},
	},
	{
		RequiredPrefix: []MarkID{MarkAir},
		AllowedNext: []MarkID{
			MarkAttack,
		},
	},
	{
		RequiredPrefix: []MarkID{MarkEarth},
		AllowedNext: []MarkID{
			MarkAttack,
		},
	},
}

func AllowedNextMarks(selectedMarks []MarkID, ownedMarks []MarkID) []MarkID {
	rule, ok := findSpellCreationRule(selectedMarks)
	if !ok {
		return nil
	}

	allowedOwnedMarks := []MarkID{}

	for _, allowedMark := range rule.AllowedNext {
		if markExistsInList(allowedMark, ownedMarks) {
			allowedOwnedMarks = append(allowedOwnedMarks, allowedMark)
		}
	}

	return allowedOwnedMarks
}

func ValidateSpellCreationPath(marks []MarkID) error {
	if len(marks) == 0 {
		return fmt.Errorf("spell must contain at least one mark")
	}

	for index := range marks {
		prefix := marks[:index]
		nextMark := marks[index]

		rule, ok := findSpellCreationRule(prefix)
		if !ok {
			return fmt.Errorf("no spell creation rule for prefix: %v", prefix)
		}

		if !markExistsInList(nextMark, rule.AllowedNext) {
			return fmt.Errorf("mark %s is not allowed after prefix %v", nextMark, prefix)
		}
	}

	return nil
}

func findSpellCreationRule(prefix []MarkID) (SpellCreationRule, bool) {
	for _, rule := range SpellCreationRules {
		if markSlicesEqual(rule.RequiredPrefix, prefix) {
			return rule, true
		}
	}

	return SpellCreationRule{}, false
}

func markSlicesEqual(a []MarkID, b []MarkID) bool {
	if len(a) != len(b) {
		return false
	}

	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}

	return true
}
