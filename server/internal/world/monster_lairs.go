package world

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"time"

	"nahuin/server/internal/content"
)

const monsterSpawnBodyRadius = 0.35

var authoredIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:_[a-z0-9]+)*$`)

type MonsterLairDefinition struct {
	LairID    string
	ZoneID    string
	Position  Position
	Locations []MonsterRespawnLocationDefinition
}

type MonsterRespawnLocationDefinition struct {
	LocationID  string
	Position    Position
	Populations []MonsterPopulationDefinition
}

type MonsterPopulationDefinition struct {
	PopulationID string
	MonsterID    string
	RespawnDelay time.Duration
	SpawnPoints  []MonsterSpawnPointDefinition
}

type MonsterSpawnPointDefinition struct {
	SpawnPointID string
	Position     Position
}

type RuntimeMonsterLair struct {
	LairID    string
	ZoneID    string
	Position  Position
	Locations []RuntimeMonsterRespawnLocation
}

type RuntimeMonsterRespawnLocation struct {
	LocationID string
	Position   Position
	Slots      []RuntimeMonsterSpawnSlot
}

type RuntimeMonsterSpawnSlot struct {
	SlotID             string
	MonsterID          string
	MonsterType        string
	PopulationID       string
	SpawnPointID       string
	MonsterStats       MonsterStats
	SpawnPosition      Position
	RespawnDelay       time.Duration
	RespawnAtUnixMilli int64
}

func (s *State) InitializeMonsterLairs(
	definitions []MonsterLairDefinition,
	monsterRegistry *content.MonsterRegistry,
	now time.Time,
) error {
	if monsterRegistry == nil {
		return fmt.Errorf("monster registry is required to initialize monster lairs")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.monsterLairsInitialized {
		return fmt.Errorf("monster lairs are already initialized")
	}

	candidateLairs := make(map[string]*RuntimeMonsterLair, len(definitions))
	candidateMonsters := make(map[string]*RuntimeMonster)
	authoredSlots := make([]authoredMonsterSpawn, 0)

	for _, definition := range definitions {
		if err := validateAuthoredID("lair ID", definition.LairID); err != nil {
			return err
		}
		if _, exists := candidateLairs[definition.LairID]; exists {
			return fmt.Errorf("duplicate monster lair ID %q", definition.LairID)
		}
		if err := validateAuthoredID("zone ID", definition.ZoneID); err != nil {
			return fmt.Errorf("monster lair %q: %w", definition.LairID, err)
		}
		gameplayMap := s.GameplayMaps[definition.ZoneID]
		if gameplayMap == nil {
			return fmt.Errorf("monster lair %q references missing zone map %q", definition.LairID, definition.ZoneID)
		}
		if !isAuthoredPositionInBounds(gameplayMap, definition.Position) {
			return fmt.Errorf(
				"monster lair %q anchor %+v is outside zone map %q",
				definition.LairID,
				definition.Position,
				definition.ZoneID,
			)
		}
		if len(definition.Locations) == 0 {
			return fmt.Errorf("monster lair %q must contain at least one respawn location", definition.LairID)
		}

		runtimeLair := &RuntimeMonsterLair{
			LairID:    definition.LairID,
			ZoneID:    definition.ZoneID,
			Position:  definition.Position,
			Locations: make([]RuntimeMonsterRespawnLocation, 0, len(definition.Locations)),
		}
		locationIDs := make(map[string]bool, len(definition.Locations))
		for _, location := range definition.Locations {
			if err := validateAuthoredID("respawn location ID", location.LocationID); err != nil {
				return fmt.Errorf("monster lair %q: %w", definition.LairID, err)
			}
			if locationIDs[location.LocationID] {
				return fmt.Errorf("monster lair %q has duplicate respawn location ID %q", definition.LairID, location.LocationID)
			}
			locationIDs[location.LocationID] = true
			if !isAuthoredPositionInBounds(gameplayMap, location.Position) {
				return fmt.Errorf(
					"monster lair %q location %q anchor %+v is outside zone map %q",
					definition.LairID,
					location.LocationID,
					location.Position,
					definition.ZoneID,
				)
			}
			if len(location.Populations) == 0 {
				return fmt.Errorf("monster lair %q location %q must contain at least one population", definition.LairID, location.LocationID)
			}

			runtimeLocation := RuntimeMonsterRespawnLocation{
				LocationID: location.LocationID,
				Position:   location.Position,
			}
			populationIDs := make(map[string]bool, len(location.Populations))
			monsterIDs := make(map[string]bool, len(location.Populations))
			for _, population := range location.Populations {
				if err := validateAuthoredID("population ID", population.PopulationID); err != nil {
					return fmt.Errorf("monster lair %q location %q: %w", definition.LairID, location.LocationID, err)
				}
				if populationIDs[population.PopulationID] {
					return fmt.Errorf(
						"monster lair %q location %q has duplicate population ID %q",
						definition.LairID,
						location.LocationID,
						population.PopulationID,
					)
				}
				populationIDs[population.PopulationID] = true
				if err := validateAuthoredID("monster ID", population.MonsterID); err != nil {
					return fmt.Errorf("monster lair %q location %q: %w", definition.LairID, location.LocationID, err)
				}
				if monsterIDs[population.MonsterID] {
					return fmt.Errorf(
						"monster lair %q location %q has duplicate monster ID %q",
						definition.LairID,
						location.LocationID,
						population.MonsterID,
					)
				}
				monsterIDs[population.MonsterID] = true
				monsterDefinition, ok := monsterRegistry.Get(population.MonsterID)
				if !ok {
					return fmt.Errorf(
						"monster lair %q location %q references unknown monster type %q",
						definition.LairID,
						location.LocationID,
						population.MonsterID,
					)
				}
				if len(population.SpawnPoints) == 0 {
					return fmt.Errorf(
						"monster lair %q location %q population %q must contain at least one spawn point",
						definition.LairID,
						location.LocationID,
						population.PopulationID,
					)
				}
				if population.RespawnDelay <= 0 {
					return fmt.Errorf(
						"monster lair %q location %q population %q has nonpositive respawn delay",
						definition.LairID,
						location.LocationID,
						population.PopulationID,
					)
				}

				spawnPointIDs := make(map[string]bool, len(population.SpawnPoints))
				for _, spawnPoint := range population.SpawnPoints {
					if err := validateAuthoredID("spawn point ID", spawnPoint.SpawnPointID); err != nil {
						return fmt.Errorf(
							"monster lair %q location %q population %q: %w",
							definition.LairID,
							location.LocationID,
							population.PopulationID,
							err,
						)
					}
					if spawnPointIDs[spawnPoint.SpawnPointID] {
						return fmt.Errorf(
							"monster lair %q location %q population %q has duplicate spawn point ID %q",
							definition.LairID,
							location.LocationID,
							population.PopulationID,
							spawnPoint.SpawnPointID,
						)
					}
					spawnPointIDs[spawnPoint.SpawnPointID] = true
					position := spawnPoint.Position
					if !isFinitePosition(position) {
						return fmt.Errorf(
							"monster lair %q location %q population %q has non-finite spawn position",
							definition.LairID,
							location.LocationID,
							population.PopulationID,
						)
					}
					if !isAuthoredPositionInBounds(gameplayMap, position) {
						return fmt.Errorf(
							"monster lair %q location %q population %q spawn point %q is outside zone map %q",
							definition.LairID,
							location.LocationID,
							population.PopulationID,
							spawnPoint.SpawnPointID,
							definition.ZoneID,
						)
					}
					if !gameplayMap.IsWalkablePosition(position, monsterSpawnBodyRadius) {
						return fmt.Errorf(
							"monster lair %q location %q population %q spawn position %+v is not walkable",
							definition.LairID,
							location.LocationID,
							population.PopulationID,
							position,
						)
					}

					slotID := fmt.Sprintf(
						"%s/%s/%s/%s",
						definition.LairID,
						location.LocationID,
						population.PopulationID,
						spawnPoint.SpawnPointID,
					)
					if _, exists := candidateMonsters[slotID]; exists {
						return fmt.Errorf("generated monster ID collision %q", slotID)
					}
					if _, exists := s.Monsters[slotID]; exists {
						return fmt.Errorf("generated monster ID %q conflicts with an existing monster", slotID)
					}
					for _, existingSlot := range authoredSlots {
						if existingSlot.zoneID == definition.ZoneID &&
							DistanceBetween(existingSlot.position, position) < 2*monsterSpawnBodyRadius {
							return fmt.Errorf(
								"monster spawn positions %q and %q overlap",
								existingSlot.slotID,
								slotID,
							)
						}
					}
					if overlapsLivingPlayer(definition.ZoneID, position, s.Players) {
						return fmt.Errorf("monster spawn %q overlaps a living player", slotID)
					}
					if overlapsLivingMonster(definition.ZoneID, position, s.Monsters) {
						return fmt.Errorf("monster spawn %q overlaps a living existing monster", slotID)
					}
					if isPositionOverlappingNPC(definition.ZoneID, position, monsterSpawnBodyRadius, s.NPCs) {
						return fmt.Errorf("monster spawn %q overlaps an NPC", slotID)
					}

					monster := CreateMonsterInZone(
						definition.ZoneID,
						slotID,
						monsterDefinition,
						position,
					)
					if monster == nil {
						return fmt.Errorf("create initial monster %q", slotID)
					}
					monster.LairID = definition.LairID
					monster.RespawnLocationID = location.LocationID
					monster.RespawnSlotID = slotID
					monster.NextWanderUnix = now.UnixMilli() + wanderIntervalMs

					runtimeLocation.Slots = append(runtimeLocation.Slots, RuntimeMonsterSpawnSlot{
						SlotID:        slotID,
						MonsterID:     slotID,
						MonsterType:   population.MonsterID,
						PopulationID:  population.PopulationID,
						SpawnPointID:  spawnPoint.SpawnPointID,
						MonsterStats:  copyMonsterStats(monsterDefinition.Stats),
						SpawnPosition: position,
						RespawnDelay:  population.RespawnDelay,
					})
					candidateMonsters[slotID] = monster
					authoredSlots = append(authoredSlots, authoredMonsterSpawn{
						slotID:   slotID,
						zoneID:   definition.ZoneID,
						position: position,
					})
				}
			}
			runtimeLair.Locations = append(runtimeLair.Locations, runtimeLocation)
		}
		candidateLairs[definition.LairID] = runtimeLair
	}

	monsters := make(map[string]*RuntimeMonster, len(s.Monsters)+len(candidateMonsters))
	for monsterID, monster := range s.Monsters {
		monsters[monsterID] = monster
	}
	for monsterID, monster := range candidateMonsters {
		monsters[monsterID] = monster
	}
	if len(candidateMonsters) > 0 {
		s.EnsureEntityRevisionAvailableLocked()
		initialMonsters := make([]*RuntimeMonster, 0, len(candidateMonsters))
		for _, monsterID := range sortedRuntimeMonsterIDs(candidateMonsters) {
			initialMonsters = append(initialMonsters, candidateMonsters[monsterID])
		}
		s.CommitEntityMutationLocked(now, EntityMutationSet{
			Monsters: initialMonsters,
		})
	}
	s.MonsterLairs = candidateLairs
	s.Monsters = monsters
	s.monsterLairsInitialized = true
	return nil
}

type authoredMonsterSpawn struct {
	slotID   string
	zoneID   string
	position Position
}

func validateAuthoredID(label string, id string) error {
	if !authoredIDPattern.MatchString(id) || len(id) > 128 {
		return fmt.Errorf("invalid %s %q", label, id)
	}
	return nil
}

func isAuthoredPositionInBounds(gameplayMap *GameplayMap, position Position) bool {
	return gameplayMap != nil &&
		isFinitePosition(position) &&
		position.X == math.Trunc(position.X) &&
		position.Y == math.Trunc(position.Y) &&
		position.X >= 0 &&
		position.Y >= 0 &&
		position.X < float64(gameplayMap.Width) &&
		position.Y < float64(gameplayMap.Height)
}

func isFinitePosition(position Position) bool {
	return !math.IsNaN(position.X) &&
		!math.IsNaN(position.Y) &&
		!math.IsInf(position.X, 0) &&
		!math.IsInf(position.Y, 0)
}

func overlapsLivingPlayer(zoneID string, position Position, players map[string]*RuntimePlayer) bool {
	for _, player := range players {
		if player == nil || player.ZoneID != zoneID || player.CurrentHP <= 0 {
			continue
		}
		if DistanceBetween(position, player.Position) < monsterSpawnBodyRadius+playerBodyRadius {
			return true
		}
	}
	return false
}

func overlapsLivingMonster(zoneID string, position Position, monsters map[string]*RuntimeMonster) bool {
	for _, monster := range monsters {
		if monster == nil ||
			monster.ZoneID != zoneID ||
			monster.CurrentHP <= 0 ||
			monster.State == MonsterStateDead {
			continue
		}
		if DistanceBetween(position, monster.Position) < monsterSpawnBodyRadius+monster.BodyRadius {
			return true
		}
	}
	return false
}

type MonsterLairPublicationGroup struct {
	Version  EntityVersion
	ZoneID   string
	Upserts  []RuntimeMonster
	Removals []EntityTombstone
}

type MonsterLairUpdateResult struct {
	Groups []MonsterLairPublicationGroup
}

func (s *State) UpdateMonsterLairs(now time.Time) bool {
	return len(s.UpdateMonsterLairsWithChanges(now).Groups) > 0
}

func (s *State) UpdateMonsterLairsWithChanges(now time.Time) MonsterLairUpdateResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := MonsterLairUpdateResult{
		Groups: []MonsterLairPublicationGroup{},
	}
	for _, lairID := range sortedMonsterLairIDs(s.MonsterLairs) {
		lair := s.MonsterLairs[lairID]
		if lair == nil {
			continue
		}
		for locationIndex := range lair.Locations {
			location := &lair.Locations[locationIndex]
			for slotIndex := range location.Slots {
				slot := &location.Slots[slotIndex]
				monster, exists := s.Monsters[slot.MonsterID]
				if exists && monster != nil && monster.CurrentHP > 0 && monster.State != MonsterStateDead {
					slot.RespawnAtUnixMilli = 0
					continue
				}
				if exists && monster != nil {
					s.EnsureEntityRevisionAvailableLocked()
					commit := s.CommitEntityRemovalLocked(now, []EntityRemovalIntent{{
						Kind:     SpatialEntityMonster,
						EntityID: slot.MonsterID,
						ZoneID:   lair.ZoneID,
					}})
					delete(s.Monsters, slot.MonsterID)
					result.Groups = append(result.Groups, MonsterLairPublicationGroup{
						Version:  commit.Version,
						ZoneID:   lair.ZoneID,
						Upserts:  []RuntimeMonster{},
						Removals: commit.Tombstones,
					})
					for _, player := range s.Players {
						if player != nil && player.SelectedTargetID == slot.MonsterID {
							player.SelectedTargetID = ""
						}
					}
					slot.RespawnAtUnixMilli = now.Add(slot.RespawnDelay).UnixMilli()
					continue
				}
				if exists {
					s.EnsureEntityRevisionAvailableLocked()
					commit := s.CommitEntityRemovalLocked(now, []EntityRemovalIntent{{
						Kind:     SpatialEntityMonster,
						EntityID: slot.MonsterID,
						ZoneID:   lair.ZoneID,
					}})
					delete(s.Monsters, slot.MonsterID)
					result.Groups = append(result.Groups, MonsterLairPublicationGroup{
						Version:  commit.Version,
						ZoneID:   lair.ZoneID,
						Upserts:  []RuntimeMonster{},
						Removals: commit.Tombstones,
					})
				}
				if slot.RespawnAtUnixMilli == 0 {
					slot.RespawnAtUnixMilli = now.Add(slot.RespawnDelay).UnixMilli()
					continue
				}
				if slot.RespawnAtUnixMilli > now.UnixMilli() {
					continue
				}

				respawned := CreateMonsterInZone(
					lair.ZoneID,
					slot.MonsterID,
					content.MonsterDefinition{
						MonsterID: slot.MonsterType,
						Stats:     copyMonsterStats(slot.MonsterStats),
					},
					slot.SpawnPosition,
				)
				if respawned == nil {
					continue
				}
				respawned.LairID = lair.LairID
				respawned.RespawnLocationID = location.LocationID
				respawned.RespawnSlotID = slot.SlotID
				respawned.NextWanderUnix = now.UnixMilli() + wanderIntervalMs
				s.EnsureEntityRevisionAvailableLocked()
				version := s.CommitEntityMutationLocked(now, EntityMutationSet{
					Monsters: []*RuntimeMonster{respawned},
				})
				s.Monsters[slot.MonsterID] = respawned
				result.Groups = append(result.Groups, MonsterLairPublicationGroup{
					Version:  version,
					ZoneID:   lair.ZoneID,
					Upserts:  []RuntimeMonster{DetachRuntimeMonster(respawned)},
					Removals: []EntityTombstone{},
				})
				slot.RespawnAtUnixMilli = 0
			}
		}
	}
	return result
}

func (s *State) MonsterLairCopies() []RuntimeMonsterLair {
	s.mu.RLock()
	defer s.mu.RUnlock()

	lairs := make([]RuntimeMonsterLair, 0, len(s.MonsterLairs))
	for _, lairID := range sortedMonsterLairIDs(s.MonsterLairs) {
		lair := s.MonsterLairs[lairID]
		if lair == nil {
			continue
		}
		lairCopy := RuntimeMonsterLair{
			LairID:    lair.LairID,
			ZoneID:    lair.ZoneID,
			Position:  lair.Position,
			Locations: make([]RuntimeMonsterRespawnLocation, len(lair.Locations)),
		}
		for locationIndex, location := range lair.Locations {
			lairCopy.Locations[locationIndex] = RuntimeMonsterRespawnLocation{
				LocationID: location.LocationID,
				Position:   location.Position,
				Slots:      copyRuntimeMonsterSpawnSlots(location.Slots),
			}
		}
		lairs = append(lairs, lairCopy)
	}
	return lairs
}

func copyRuntimeMonsterSpawnSlots(
	slots []RuntimeMonsterSpawnSlot,
) []RuntimeMonsterSpawnSlot {
	copied := append([]RuntimeMonsterSpawnSlot(nil), slots...)
	for index := range copied {
		copied[index].MonsterStats = copyMonsterStats(
			copied[index].MonsterStats,
		)
	}
	return copied
}

func sortedMonsterLairIDs(lairs map[string]*RuntimeMonsterLair) []string {
	lairIDs := make([]string, 0, len(lairs))
	for lairID := range lairs {
		lairIDs = append(lairIDs, lairID)
	}
	sort.Strings(lairIDs)
	return lairIDs
}
