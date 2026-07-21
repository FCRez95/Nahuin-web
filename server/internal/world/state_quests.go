package world

import "nahuin/server/internal/character"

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
