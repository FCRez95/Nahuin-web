package world

func (s *State) SetPlayerTarget(playerID string, targetID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, playerExists := s.Players[playerID]
	if !playerExists {
		return false
	}

	monster, monsterExists := s.Monsters[targetID]
	if !monsterExists || monster.CurrentHP <= 0 {
		return false
	}

	if monster.ZoneID != player.ZoneID {
		return false
	}

	player.SelectedTargetID = targetID
	return true
}

func (s *State) ClearPlayerTarget(playerID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, playerExists := s.Players[playerID]
	if !playerExists {
		return false
	}

	player.SelectedTargetID = ""
	return true
}

func (s *State) ClearPlayerTargetIfMatches(
	playerID string,
	monsterID string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil || player.SelectedTargetID != monsterID {
		return false
	}
	player.SelectedTargetID = ""
	return true
}
