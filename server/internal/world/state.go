package world

import "sync"

type State struct {
	mu                      sync.RWMutex
	Players                 map[string]*RuntimePlayer
	Monsters                map[string]*RuntimeMonster
	MonsterLairs            map[string]*RuntimeMonsterLair
	NPCs                    map[string]*RuntimeNPC
	LootContainers          map[string]*LootContainer
	NextLootContainerNumber int
	GameplayMap             *GameplayMap
	GameplayMaps            map[string]*GameplayMap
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

func (s *State) SetGameplayMap(gameplayMap *GameplayMap) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.GameplayMap = gameplayMap
	if gameplayMap != nil && gameplayMap.ZoneID != "" {
		if s.GameplayMaps == nil {
			s.GameplayMaps = map[string]*GameplayMap{}
		}
		s.GameplayMaps[gameplayMap.ZoneID] = gameplayMap
	}
}

func (s *State) SetGameplayMaps(gameplayMaps map[string]*GameplayMap) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.GameplayMaps = map[string]*GameplayMap{}
	for zoneID, gameplayMap := range gameplayMaps {
		if gameplayMap == nil {
			continue
		}

		if zoneID == "" {
			zoneID = gameplayMap.ZoneID
		}
		if zoneID == "" {
			continue
		}

		s.GameplayMaps[zoneID] = gameplayMap
	}

	if s.GameplayMap == nil {
		s.GameplayMap = s.GameplayMaps["zone_1"]
	}
}

func (s *State) GameplayMapForZone(zoneID string) *GameplayMap {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.gameplayMapForZoneLocked(zoneID)
}

func (s *State) gameplayMapForZoneLocked(zoneID string) *GameplayMap {
	if gameplayMap := s.GameplayMaps[zoneID]; gameplayMap != nil {
		return gameplayMap
	}

	return s.GameplayMap
}
