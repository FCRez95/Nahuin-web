package world

func (s *State) InitializeZone1Monsters() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.Monsters) > 0 {
		return
	}

	spawns := []*RuntimeMonster{
		CreateMonster("monster_1", "slime", Position{X: 2, Y: 2}),
		CreateMonster("monster_2", "slime", Position{X: 4, Y: 2}),
		CreateMonster("monster_3", "slime", Position{X: 6, Y: 2}),
		CreateMonster("monster_4", "slime", Position{X: 8, Y: 2}),
		CreateMonster("monster_5", "slime", Position{X: 10, Y: 2}),
		CreateMonster("monster_6", "slime", Position{X: 12, Y: 2}),
		CreateMonster("monster_7", "slime", Position{X: 14, Y: 2}),
		CreateMonster("monster_8", "slime", Position{X: 16, Y: 2}),
		CreateMonster("monster_9", "slime", Position{X: 18, Y: 2}),
		CreateMonster("monster_10", "slime", Position{X: 20, Y: 2}),
		CreateMonster("monster_11", "slime", Position{X: 22, Y: 2}),
	}

	for _, monster := range spawns {
		if monster == nil {
			continue
		}
		s.Monsters[monster.MonsterID] = monster
	}
}
