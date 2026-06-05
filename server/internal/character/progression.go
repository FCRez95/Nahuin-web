package character

type Progress struct {
	Level             int `json:"level"`
	CurrentExperience int `json:"currentExperience"`
	ExperienceToNext  int `json:"experienceToNext"`
}

func NewProgress(level int, experienceToNext int) Progress {
	return Progress{
		Level:             level,
		CurrentExperience: 0,
		ExperienceToNext:  experienceToNext,
	}
}

func NewProgressPointer(level int, experienceToNext int) *Progress {
	progress := NewProgress(level, experienceToNext)
	return &progress
}

func ExperienceToNextCharacterLevel(level int) int {
	return 100 * level * level
}

func ExperienceToNextSkillLevel(level int) int {
	return 50 * level * level
}
