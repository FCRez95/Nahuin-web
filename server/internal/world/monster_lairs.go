package world

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"nahuin/server/internal/content"
)

const monsterSpawnBodyRadius = 0.35

type MonsterLairDefinition struct {
	LairID    string
	ZoneID    string
	Locations []MonsterRespawnLocationDefinition
}

type MonsterRespawnLocationDefinition struct {
	LocationID  string
	Populations []MonsterPopulationDefinition
}

type MonsterPopulationDefinition struct {
	MonsterType    string
	Maximum        int
	RespawnDelay   time.Duration
	SpawnPositions []Position
}

type RuntimeMonsterLair struct {
	LairID    string
	ZoneID    string
	Locations []RuntimeMonsterRespawnLocation
}

type RuntimeMonsterRespawnLocation struct {
	LocationID string
	Slots      []RuntimeMonsterSpawnSlot
}

type RuntimeMonsterSpawnSlot struct {
	SlotID             string
	MonsterID          string
	MonsterType        string
	MonsterStats       MonsterStats
	SpawnPosition      Position
	RespawnDelay       time.Duration
	RespawnAtUnixMilli int64
}

func DefaultRookGuardMonsterLairs() []MonsterLairDefinition {
	return []MonsterLairDefinition{
		monsterLairDefinition(
			"rookguard_slime_lair",
			"slime",
			[]monsterLairLocationCenter{
				{locationID: "slime_west", position: Position{X: 3, Y: 34}},
				{locationID: "slime_east", position: Position{X: 10, Y: 34}},
				{locationID: "slime_north", position: Position{X: 6, Y: 38}},
			},
		),
		monsterLairDefinition(
			"rookguard_wolf_lair",
			"wolf",
			[]monsterLairLocationCenter{
				{locationID: "wolf_north", position: Position{X: 45, Y: 7}},
			},
		),
	}
}

type monsterLairLocationCenter struct {
	locationID string
	position   Position
}

func monsterLairDefinition(
	lairID string,
	monsterType string,
	centers []monsterLairLocationCenter,
) MonsterLairDefinition {
	locations := make([]MonsterRespawnLocationDefinition, 0, len(centers))
	for _, center := range centers {
		locations = append(locations, MonsterRespawnLocationDefinition{
			LocationID: center.locationID,
			Populations: []MonsterPopulationDefinition{{
				MonsterType:  monsterType,
				Maximum:      5,
				RespawnDelay: 10 * time.Second,
				SpawnPositions: []Position{
					center.position,
					{X: center.position.X - 1, Y: center.position.Y},
					{X: center.position.X + 1, Y: center.position.Y},
					{X: center.position.X, Y: center.position.Y - 1},
					{X: center.position.X, Y: center.position.Y + 1},
				},
			}},
		})
	}
	return MonsterLairDefinition{
		LairID:    lairID,
		ZoneID:    ZoneRookGuard2,
		Locations: locations,
	}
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

	if len(s.MonsterLairs) != 0 {
		return fmt.Errorf("monster lairs are already initialized")
	}
	if len(definitions) == 0 {
		return fmt.Errorf("at least one monster lair definition is required")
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
		if strings.TrimSpace(definition.ZoneID) == "" || strings.TrimSpace(definition.ZoneID) != definition.ZoneID {
			return fmt.Errorf("monster lair %q has invalid zone ID %q", definition.LairID, definition.ZoneID)
		}
		gameplayMap := s.GameplayMaps[definition.ZoneID]
		if gameplayMap == nil {
			return fmt.Errorf("monster lair %q references missing zone map %q", definition.LairID, definition.ZoneID)
		}
		if len(definition.Locations) == 0 {
			return fmt.Errorf("monster lair %q must contain at least one respawn location", definition.LairID)
		}

		runtimeLair := &RuntimeMonsterLair{
			LairID:    definition.LairID,
			ZoneID:    definition.ZoneID,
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
			if len(location.Populations) == 0 {
				return fmt.Errorf("monster lair %q location %q must contain at least one population", definition.LairID, location.LocationID)
			}

			runtimeLocation := RuntimeMonsterRespawnLocation{
				LocationID: location.LocationID,
			}
			monsterTypes := make(map[string]bool, len(location.Populations))
			for _, population := range location.Populations {
				if err := validateAuthoredID("monster type", population.MonsterType); err != nil {
					return fmt.Errorf("monster lair %q location %q: %w", definition.LairID, location.LocationID, err)
				}
				if monsterTypes[population.MonsterType] {
					return fmt.Errorf(
						"monster lair %q location %q has duplicate monster type %q",
						definition.LairID,
						location.LocationID,
						population.MonsterType,
					)
				}
				monsterTypes[population.MonsterType] = true
				monsterDefinition, ok := monsterRegistry.Get(population.MonsterType)
				if !ok {
					return fmt.Errorf(
						"monster lair %q location %q references unknown monster type %q",
						definition.LairID,
						location.LocationID,
						population.MonsterType,
					)
				}
				if population.Maximum <= 0 {
					return fmt.Errorf(
						"monster lair %q location %q population %q has nonpositive maximum",
						definition.LairID,
						location.LocationID,
						population.MonsterType,
					)
				}
				if population.RespawnDelay <= 0 {
					return fmt.Errorf(
						"monster lair %q location %q population %q has nonpositive respawn delay",
						definition.LairID,
						location.LocationID,
						population.MonsterType,
					)
				}
				if population.Maximum != len(population.SpawnPositions) {
					return fmt.Errorf(
						"monster lair %q location %q population %q maximum %d does not match %d spawn positions",
						definition.LairID,
						location.LocationID,
						population.MonsterType,
						population.Maximum,
						len(population.SpawnPositions),
					)
				}

				for positionIndex, position := range population.SpawnPositions {
					if !isFinitePosition(position) {
						return fmt.Errorf(
							"monster lair %q location %q population %q has non-finite spawn position",
							definition.LairID,
							location.LocationID,
							population.MonsterType,
						)
					}
					if !gameplayMap.IsWalkablePosition(position, monsterSpawnBodyRadius) {
						return fmt.Errorf(
							"monster lair %q location %q population %q spawn position %+v is not walkable",
							definition.LairID,
							location.LocationID,
							population.MonsterType,
							position,
						)
					}

					slotNumber := positionIndex + 1
					slotID := fmt.Sprintf(
						"%s/%s/%s/%d",
						definition.LairID,
						location.LocationID,
						population.MonsterType,
						slotNumber,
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
						MonsterType:   population.MonsterType,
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
	return nil
}

type authoredMonsterSpawn struct {
	slotID   string
	zoneID   string
	position Position
}

func validateAuthoredID(label string, id string) error {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(id) != id || strings.Contains(id, "/") {
		return fmt.Errorf("invalid %s %q", label, id)
	}
	return nil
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
			Locations: make([]RuntimeMonsterRespawnLocation, len(lair.Locations)),
		}
		for locationIndex, location := range lair.Locations {
			lairCopy.Locations[locationIndex] = RuntimeMonsterRespawnLocation{
				LocationID: location.LocationID,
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
