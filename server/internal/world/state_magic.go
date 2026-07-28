package world

import "nahuin/server/internal/magic"

const (
	MagicSpecializationSpendReasonPlayerNotFound             = "player not found"
	MagicSpecializationSpendReasonNoPoints                   = "no specialization points"
	MagicSpecializationSpendReasonUnknownElement             = "unknown elemental crystal mark"
	MagicSpecializationSpendReasonUnknownSpecialization      = "unknown specialization mark"
	MagicSpecializationSpendReasonElementNotOwned            = "elemental crystal mark not owned"
	MagicSpecializationSpendReasonIncompatibleSpecialization = "specialization is not compatible with elemental crystal mark"
	MagicSpecializationSpendReasonMaxDepth                   = "specialization is already fully deepened"
)

type MagicSpecializationSpendResult struct {
	PlayerFound          bool
	Spent                bool
	Unlocked             bool
	Deepened             bool
	Reason               string
	SpecializationPoints int
	Path                 magic.CharacterMagicPath
}

func (s *State) SpendMagicSpecializationPoint(
	playerID string,
	elementMarkID magic.MarkID,
	specializationMarkID magic.MarkID,
) MagicSpecializationSpendResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player == nil || player.CurrentHP <= 0 {
		return MagicSpecializationSpendResult{
			Reason: MagicSpecializationSpendReasonPlayerNotFound,
		}
	}

	result := MagicSpecializationSpendResult{
		PlayerFound:          true,
		SpecializationPoints: player.MagicSpecializationPoints,
	}

	if player.MagicSpecializationPoints <= 0 {
		result.Reason = MagicSpecializationSpendReasonNoPoints
		return result
	}

	if !magic.IsElementalCrystalMark(elementMarkID) {
		result.Reason = MagicSpecializationSpendReasonUnknownElement
		return result
	}

	if !magic.IsSpecializationMark(specializationMarkID) {
		result.Reason = MagicSpecializationSpendReasonUnknownSpecialization
		return result
	}

	if !player.Magic.OwnsElement(elementMarkID) {
		result.Reason = MagicSpecializationSpendReasonElementNotOwned
		return result
	}

	if !magic.DefaultCompatibilityGraph.AllowsElementSpecialization(
		elementMarkID,
		specializationMarkID,
	) {
		result.Reason = MagicSpecializationSpendReasonIncompatibleSpecialization
		return result
	}

	for index := range player.Magic.Paths {
		path := &player.Magic.Paths[index]
		if path.ElementMarkID != elementMarkID || path.SpecializationMarkID != specializationMarkID {
			continue
		}

		if path.Depth >= magic.TierExtraEffect {
			result.Reason = MagicSpecializationSpendReasonMaxDepth
			result.Path = *path
			return result
		}

		s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		path.Depth++
		player.MagicSpecializationPoints--
		s.AdvancePlayerPersistenceRevisionLocked(player)
		result.Spent = true
		result.Deepened = true
		result.SpecializationPoints = player.MagicSpecializationPoints
		result.Path = *path
		return result
	}

	path := magic.CharacterMagicPath{
		ElementMarkID:        elementMarkID,
		SpecializationMarkID: specializationMarkID,
		Depth:                magic.TierSpecialization,
	}
	s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
	player.Magic.Paths = append(player.Magic.Paths, path)
	player.MagicSpecializationPoints--
	s.AdvancePlayerPersistenceRevisionLocked(player)
	result.Spent = true
	result.Unlocked = true
	result.SpecializationPoints = player.MagicSpecializationPoints
	result.Path = path
	return result
}
