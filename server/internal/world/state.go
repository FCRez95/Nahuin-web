package world

import (
	"fmt"
	"sync"
)

type State struct {
	mu                      sync.RWMutex
	Players                 map[string]*RuntimePlayer
	Monsters                map[string]*RuntimeMonster
	MonsterLairs            map[string]*RuntimeMonsterLair
	NPCs                    map[string]*RuntimeNPC
	LootContainers          map[string]*LootContainer
	NextLootContainerNumber int
	GameplayMaps            map[string]*GameplayMap
	npcsInitialized         bool
	monsterLairsInitialized bool
	lastEntityRevision      EntityRevision
	spatialIndex            *worldSpatialIndex
	spatialIndexReady       bool
	spatialMetrics          spatialIndexMetrics
}

func NewState() *State {
	return &State{
		Players:        map[string]*RuntimePlayer{},
		Monsters:       map[string]*RuntimeMonster{},
		MonsterLairs:   map[string]*RuntimeMonsterLair{},
		NPCs:           map[string]*RuntimeNPC{},
		LootContainers: map[string]*LootContainer{},
		GameplayMaps:   map[string]*GameplayMap{},
	}
}

func (s *State) Lock() {
	s.mu.Lock()
}

func (s *State) Unlock() {
	s.mu.Unlock()
}

func (s *State) SetGameplayMaps(gameplayMaps map[string]*GameplayMap) error {
	next := make(map[string]*GameplayMap, len(gameplayMaps))
	for zoneID, gameplayMap := range gameplayMaps {
		if gameplayMap == nil {
			return fmt.Errorf("gameplay map %q is nil", zoneID)
		}
		if zoneID == "" {
			return fmt.Errorf("gameplay map key is empty")
		}
		if gameplayMap.ZoneID != zoneID {
			return fmt.Errorf(
				"gameplay map key %q does not match declared zone %q",
				zoneID,
				gameplayMap.ZoneID,
			)
		}
		next[zoneID] = gameplayMap
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.GameplayMaps = next
	return nil
}

func (s *State) GameplayMapForZone(zoneID string) *GameplayMap {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.gameplayMapForZoneLocked(zoneID)
}

func (s *State) gameplayMapForZoneLocked(zoneID string) *GameplayMap {
	return s.GameplayMaps[zoneID]
}
