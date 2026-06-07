package magic

import "time"

type CharacterMagicState struct {
	OwnedElements []CharacterElementalMark `json:"ownedElements"`
	Paths         []CharacterMagicPath     `json:"paths"`
	LearnedMarks  []CharacterLearnedMark   `json:"learnedMarks"`
}

type CharacterElementalMark struct {
	ElementMarkID  MarkID `json:"elementMarkId"`
	AcquiredAtUnix int64  `json:"acquiredAtUnix,omitempty"`
}

type CharacterMagicPath struct {
	ElementMarkID        MarkID `json:"elementMarkId"`
	SpecializationMarkID MarkID `json:"specializationMarkId"`
	Depth                int    `json:"depth"`
}

type CharacterLearnedMark struct {
	MarkCategory    MarkCategory `json:"markCategory"`
	MarkID          MarkID       `json:"markId"`
	Unlocked        bool         `json:"unlocked"`
	Level           int          `json:"level"`
	CurrentProgress int          `json:"currentProgress"`
	ProgressToNext  int          `json:"progressToNext"`
}

func NewBootstrapCharacterMagic() CharacterMagicState {
	return CharacterMagicState{
		OwnedElements: []CharacterElementalMark{
			{
				ElementMarkID:  MarkFire,
				AcquiredAtUnix: time.Now().UnixMilli(),
			},
			{
				ElementMarkID:  MarkWater,
				AcquiredAtUnix: time.Now().UnixMilli(),
			},
			{
				ElementMarkID:  MarkAir,
				AcquiredAtUnix: time.Now().UnixMilli(),
			},
			{
				ElementMarkID:  MarkEarth,
				AcquiredAtUnix: time.Now().UnixMilli(),
			},
		},
		Paths: []CharacterMagicPath{
			{
				ElementMarkID:        MarkFire,
				SpecializationMarkID: MarkAttack,
				Depth:                TierSpecialization,
			},
			{
				ElementMarkID:        MarkWater,
				SpecializationMarkID: MarkHeal,
				Depth:                TierSpecialization,
			},
			{
				ElementMarkID:        MarkFire,
				SpecializationMarkID: MarkBuff,
				Depth:                TierSpecialization,
			},
			{
				ElementMarkID:        MarkWater,
				SpecializationMarkID: MarkBuff,
				Depth:                TierSpecialization,
			},
			{
				ElementMarkID:        MarkAir,
				SpecializationMarkID: MarkBuff,
				Depth:                TierSpecialization,
			},
			{
				ElementMarkID:        MarkEarth,
				SpecializationMarkID: MarkBuff,
				Depth:                TierSpecialization,
			},
		},
	}
}

func CopyCharacterMagicState(state CharacterMagicState) CharacterMagicState {
	copyState := CharacterMagicState{
		OwnedElements: append([]CharacterElementalMark(nil), state.OwnedElements...),
		Paths:         make([]CharacterMagicPath, 0, len(state.Paths)),
		LearnedMarks:  append([]CharacterLearnedMark(nil), state.LearnedMarks...),
	}
	for _, path := range state.Paths {
		copyState.Paths = append(copyState.Paths, path)
	}
	return copyState
}

func (state CharacterMagicState) OwnsElement(element MarkID) bool {
	for _, ownedElement := range state.OwnedElements {
		if ownedElement.ElementMarkID == element {
			return true
		}
	}
	return false
}

func (state CharacterMagicState) PathFor(element MarkID, specialization MarkID) (CharacterMagicPath, bool) {
	for _, path := range state.Paths {
		if path.ElementMarkID == element && path.SpecializationMarkID == specialization {
			return path, true
		}
	}
	return CharacterMagicPath{}, false
}

func (state CharacterMagicState) KnowsMark(
	category MarkCategory,
	markID MarkID,
) bool {
	for _, learnedMark := range state.LearnedMarks {
		if learnedMark.MarkCategory == category && learnedMark.MarkID == markID && learnedMark.Unlocked {
			return true
		}
	}
	return false
}
