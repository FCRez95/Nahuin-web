package character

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
