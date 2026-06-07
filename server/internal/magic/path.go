package magic

import "fmt"

const (
	TierSpecialization = 1
	TierAim            = 2
	TierExtraEffect    = 3
)

type SpellPath struct {
	Element        MarkID `json:"element"`
	Specialization MarkID `json:"specialization"`
	Aim            MarkID `json:"aim,omitempty"`
	ExtraEffect    MarkID `json:"extraEffect,omitempty"`
}

func (path SpellPath) MarkIDs() []MarkID {
	marks := []MarkID{}
	if path.Element != "" {
		marks = append(marks, path.Element)
	}
	if path.Specialization != "" {
		marks = append(marks, path.Specialization)
	}
	if path.Aim != "" {
		marks = append(marks, path.Aim)
	}
	if path.ExtraEffect != "" {
		marks = append(marks, path.ExtraEffect)
	}
	return marks
}

func (path SpellPath) RequiredTier() int {
	switch {
	case path.ExtraEffect != "":
		return TierExtraEffect
	case path.Aim != "":
		return TierAim
	default:
		return TierSpecialization
	}
}

func (path SpellPath) DisplayName() string {
	element, _ := GetMarkDefinition(path.Element)
	specialization, _ := GetMarkDefinition(path.Specialization)
	if path.Aim == "" && path.ExtraEffect == "" {
		return fmt.Sprintf("%s %s", element.Name, specialization.Name)
	}

	displayName := fmt.Sprintf("%s %s", element.Name, specialization.Name)
	if path.Aim != "" {
		aim, _ := GetMarkDefinition(path.Aim)
		displayName = fmt.Sprintf("%s %s", displayName, aim.Name)
	}
	if path.ExtraEffect != "" {
		extraEffect, _ := GetMarkDefinition(path.ExtraEffect)
		displayName = fmt.Sprintf("%s %s", displayName, extraEffect.Name)
	}
	return displayName
}

func (path SpellPath) SpellID() string {
	spellID := fmt.Sprintf("%s_%s", path.Element, path.Specialization)
	if path.Aim != "" {
		spellID = fmt.Sprintf("%s_%s", spellID, path.Aim)
	}
	if path.ExtraEffect != "" {
		spellID = fmt.Sprintf("%s_%s", spellID, path.ExtraEffect)
	}
	return spellID
}
