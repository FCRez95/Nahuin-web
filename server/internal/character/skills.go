package character

import (
	"fmt"

	"nahuin/server/internal/content"
)

type Skills struct {
	Running          *Progress `json:"running,omitempty"`
	Dodging          *Progress `json:"dodging,omitempty"`
	Blocking         *Progress `json:"blocking,omitempty"`
	UnarmedCombat    *Progress `json:"unarmedCombat,omitempty"`
	AxeFighting      *Progress `json:"axeFighting,omitempty"`
	SwordFighting    *Progress `json:"swordFighting,omitempty"`
	ClubFighting     *Progress `json:"clubFighting,omitempty"`
	DistanceFighting *Progress `json:"distanceFighting,omitempty"`
	Shield           *Progress `json:"shield,omitempty"`
	Magic            *Progress `json:"magic,omitempty"`
}

func NewDefaultSkills() Skills {
	return Skills{
		Running:          NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		Dodging:          NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		Blocking:         NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		UnarmedCombat:    NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		AxeFighting:      NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		SwordFighting:    NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		ClubFighting:     NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		DistanceFighting: NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		Shield:           NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
		Magic:            NewProgressPointer(1, ExperienceToNextSkillLevel(1)),
	}
}

func SkillProgress(skills *Skills, skillID content.SkillID) *Progress {
	if skills == nil {
		return nil
	}
	switch skillID {
	case content.SkillIDRunning:
		return skills.Running
	case content.SkillIDDodging:
		return skills.Dodging
	case content.SkillIDBlocking:
		return skills.Blocking
	case content.SkillIDUnarmedCombat:
		return skills.UnarmedCombat
	case content.SkillIDAxeFighting:
		return skills.AxeFighting
	case content.SkillIDSwordFighting:
		return skills.SwordFighting
	case content.SkillIDClubFighting:
		return skills.ClubFighting
	case content.SkillIDDistanceFighting:
		return skills.DistanceFighting
	case content.SkillIDShield:
		return skills.Shield
	case content.SkillIDMagic:
		return skills.Magic
	default:
		return nil
	}
}

func HasLearnedSkill(skills *Skills, skillID content.SkillID) bool {
	return skillID.Valid() && SkillProgress(skills, skillID) != nil
}

func LearnSkill(skills *Skills, skillID content.SkillID) (bool, error) {
	if skills == nil {
		return false, fmt.Errorf("skills are unavailable")
	}
	if !skillID.Valid() {
		return false, fmt.Errorf("invalid skill ID %q", skillID)
	}
	if HasLearnedSkill(skills, skillID) {
		return false, nil
	}

	progress := NewProgressPointer(1, ExperienceToNextSkillLevel(1))
	switch skillID {
	case content.SkillIDRunning:
		skills.Running = progress
	case content.SkillIDDodging:
		skills.Dodging = progress
	case content.SkillIDBlocking:
		skills.Blocking = progress
	case content.SkillIDUnarmedCombat:
		skills.UnarmedCombat = progress
	case content.SkillIDAxeFighting:
		skills.AxeFighting = progress
	case content.SkillIDSwordFighting:
		skills.SwordFighting = progress
	case content.SkillIDClubFighting:
		skills.ClubFighting = progress
	case content.SkillIDDistanceFighting:
		skills.DistanceFighting = progress
	case content.SkillIDShield:
		skills.Shield = progress
	case content.SkillIDMagic:
		skills.Magic = progress
	}
	return true, nil
}
