package character

type Skills struct {
	Running          Progress `json:"running"`
	Dodging          Progress `json:"dodging"`
	Blocking         Progress `json:"blocking"`
	UnarmedCombat    Progress `json:"unarmedCombat"`
	AxeFighting      Progress `json:"axeFighting"`
	SwordFighting    Progress `json:"swordFighting"`
	ClubFighting     Progress `json:"clubFighting"`
	DistanceFighting Progress `json:"distanceFighting"`
	Shield           Progress `json:"shield"`
	Magic            Progress `json:"magic"`
}

func NewDefaultSkills() Skills {
	return Skills{
		Running:          NewProgress(1, ExperienceToNextSkillLevel(1)),
		Dodging:          NewProgress(1, ExperienceToNextSkillLevel(1)),
		Blocking:         NewProgress(1, ExperienceToNextSkillLevel(1)),
		UnarmedCombat:    NewProgress(1, ExperienceToNextSkillLevel(10)),
		AxeFighting:      NewProgress(15, ExperienceToNextSkillLevel(1)),
		SwordFighting:    NewProgress(1, ExperienceToNextSkillLevel(1)),
		ClubFighting:     NewProgress(1, ExperienceToNextSkillLevel(1)),
		DistanceFighting: NewProgress(1, ExperienceToNextSkillLevel(1)),
		Shield:           NewProgress(1, ExperienceToNextSkillLevel(1)),
		Magic:            NewProgress(1, ExperienceToNextSkillLevel(1)),
	}
}
