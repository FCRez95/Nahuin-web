package world

import (
	"fmt"

	"nahuin/server/internal/character"
)

func copyQuestProgress(progress character.QuestProgress) character.QuestProgress {
	progress.Requirements = append([]character.QuestRequirementProgress(nil), progress.Requirements...)
	return progress
}

func (s *State) PlayerQuestProgress(playerID, questID string) (character.QuestProgress, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.Players[playerID]
	if player == nil {
		return character.QuestProgress{}, false
	}
	for _, progress := range player.Quests {
		if progress.QuestID == questID {
			return copyQuestProgress(progress), true
		}
	}
	return character.QuestProgress{}, false
}

func (s *State) UpsertPlayerQuestProgress(playerID string, progress character.QuestProgress) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil {
		return false
	}
	progress = copyQuestProgress(progress)
	for index := range player.Quests {
		if player.Quests[index].QuestID == progress.QuestID {
			player.Quests[index] = progress
			return true
		}
	}
	player.Quests = append(player.Quests, progress)
	return true
}

func (s *State) ApplyPlayerQuestCompletion(playerID string, progress character.QuestProgress, experienceReward int) (RuntimePlayer, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil {
		return RuntimePlayer{}, 0, fmt.Errorf("player not found")
	}
	questIndex := -1
	for index := range player.Quests {
		if player.Quests[index].QuestID == progress.QuestID {
			questIndex = index
			break
		}
	}
	if questIndex < 0 || progress.Status != character.QuestStatusCompleted {
		return RuntimePlayer{}, 0, fmt.Errorf("quest completion transition is invalid")
	}
	existing := player.Quests[questIndex]
	appliedReward := 0
	switch existing.Status {
	case character.QuestStatusReadyToTurnIn:
		if experienceReward < 0 {
			return RuntimePlayer{}, 0, fmt.Errorf("quest reward is invalid")
		}
		character.AwardCharacterXP(&player.CharacterLevel, experienceReward)
		appliedReward = experienceReward
	case character.QuestStatusCompleted:
		// A serialized retry refreshes canonical progress but never reapplies XP.
	default:
		return RuntimePlayer{}, 0, fmt.Errorf("quest is not ready to complete")
	}
	player.Quests[questIndex] = copyQuestProgress(progress)
	return copyRuntimePlayer(player), appliedReward, nil
}
