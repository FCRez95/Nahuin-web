package world

import (
	"log"
	"sort"

	"nahuin/server/internal/content"
)

type MonsterStats = content.MonsterStats

type RuntimeMonster struct {
	MonsterID          string                `json:"monsterId"`
	ZoneID             string                `json:"zoneId"`
	MonsterType        string                `json:"monsterType"`
	Position           Position              `json:"position"`
	SpawnPosition      Position              `json:"spawnPosition"`
	CurrentHP          int                   `json:"currentHp"`
	State              string                `json:"state"`
	Stats              MonsterStats          `json:"stats"`
	BodyRadius         float64               `json:"bodyRadius"`
	ActiveEffects      []MonsterStatusEffect `json:"activeEffects,omitempty"`
	LastAttackUnix     int64                 `json:"-"`
	WanderTarget       *Position             `json:"-"`
	NextWanderUnix     int64                 `json:"-"`
	LairID             string                `json:"-"`
	RespawnLocationID  string                `json:"-"`
	RespawnSlotID      string                `json:"-"`
	ReplicationVersion EntityVersion         `json:"-"`
}

func CreateMonster(monsterID string, monsterType string, position Position) *RuntimeMonster {
	return CreateMonsterInZone("zone_1", monsterID, monsterType, position)
}

func CreateMonsterInZone(zoneID string, monsterID string, monsterType string, position Position) *RuntimeMonster {
	stats, ok := content.GetMonsterStats(monsterType)
	if !ok {
		log.Printf("unknown monster type: %s", monsterType)
		return nil
	}

	return &RuntimeMonster{
		MonsterID:     monsterID,
		ZoneID:        zoneID,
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
		monsters = append(monsters, DetachRuntimeMonster(monster))
	}

	return monsters
}

func (s *State) MonsterCopiesInZone(zoneID string) []RuntimeMonster {
	s.mu.RLock()
	defer s.mu.RUnlock()

	monsters := make([]RuntimeMonster, 0)

	for _, monster := range s.Monsters {
		if monster == nil || monster.ZoneID != zoneID {
			continue
		}

		monsters = append(monsters, DetachRuntimeMonster(monster))
	}

	return monsters
}

// DetachRuntimeMonster copies every mutable nested value needed by realtime
// publication. Callers may safely retain the result after releasing the world
// lock.
func DetachRuntimeMonster(monster *RuntimeMonster) RuntimeMonster {
	if monster == nil {
		return RuntimeMonster{}
	}
	monsterCopy := *monster
	monsterCopy.ActiveEffects = append([]MonsterStatusEffect(nil), monster.ActiveEffects...)
	if monster.WanderTarget != nil {
		wanderTarget := *monster.WanderTarget
		monsterCopy.WanderTarget = &wanderTarget
	}
	return monsterCopy
}

func (s *State) MonsterZoneIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	zoneIDsByID := map[string]bool{}
	for _, monster := range s.Monsters {
		if monster == nil || monster.ZoneID == "" {
			continue
		}
		zoneIDsByID[monster.ZoneID] = true
	}
	for _, lair := range s.MonsterLairs {
		if lair == nil || lair.ZoneID == "" {
			continue
		}
		zoneIDsByID[lair.ZoneID] = true
	}

	zoneIDs := make([]string, 0, len(zoneIDsByID))
	for zoneID := range zoneIDsByID {
		zoneIDs = append(zoneIDs, zoneID)
	}
	sort.Strings(zoneIDs)

	return zoneIDs
}
