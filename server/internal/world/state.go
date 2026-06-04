package world

import "sync"

type State struct {
	mu                      sync.RWMutex
	Players                 map[string]*RuntimePlayer
	Monsters                map[string]*RuntimeMonster
	LootContainers          map[string]*LootContainer
	NextLootContainerNumber int
	GameplayMap             *GameplayMap
}

func NewState() *State {
	return &State{
		Players:        map[string]*RuntimePlayer{},
		Monsters:       map[string]*RuntimeMonster{},
		LootContainers: map[string]*LootContainer{},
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
}
