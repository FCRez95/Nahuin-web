package world

import (
	"log"
	"nahuin/server/internal/content"
)

type MonsterStats = content.MonsterStats

type RuntimeMonster struct {
	MonsterID      string                `json:"monsterId"`
	MonsterType    string                `json:"monsterType"`
	Position       Position              `json:"position"`
	SpawnPosition  Position              `json:"spawnPosition"`
	CurrentHP      int                   `json:"currentHp"`
	State          string                `json:"state"`
	Stats          MonsterStats          `json:"stats"`
	BodyRadius     float64               `json:"bodyRadius"`
	ActiveEffects  []MonsterStatusEffect `json:"activeEffects,omitempty"`
	LastAttackUnix int64                 `json:"-"`
	WanderTarget   *Position             `json:"-"`
	NextWanderUnix int64                 `json:"-"`
}

func CreateMonster(monsterID string, monsterType string, position Position) *RuntimeMonster {
	stats, ok := content.GetMonsterStats(monsterType)
	if !ok {
		log.Printf("unknown monster type: %s", monsterType)
		return nil
	}

	return &RuntimeMonster{
		MonsterID:     monsterID,
		MonsterType:   monsterType,
		Position:      position,
		SpawnPosition: position,
		CurrentHP:     stats.MaxHP,
		State:         MonsterStateIdle,
		Stats:         stats,
		BodyRadius:    0.35,
	}
}

func (s *State) GetMonster(monsterID string) (*RuntimeMonster, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	monster, ok := s.Monsters[monsterID]
	return monster, ok
}

func (s *State) MonsterCopies() []RuntimeMonster {
	s.mu.RLock()
	defer s.mu.RUnlock()

	monsters := make([]RuntimeMonster, 0, len(s.Monsters))

	for _, monster := range s.Monsters {
		monsterCopy := *monster
		monsterCopy.ActiveEffects = append([]MonsterStatusEffect(nil), monster.ActiveEffects...)
		monsters = append(monsters, monsterCopy)
	}

	return monsters
}
