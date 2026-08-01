package world

import (
	"fmt"
	"sort"
	"sync/atomic"

	"nahuin/server/internal/spatial"
)

const worldCellSizeTiles = 6.0

type spatialIndexMetrics struct {
	queries       atomic.Uint64
	cellsVisited  atomic.Uint64
	candidates    atomic.Uint64
	exactAccepted atomic.Uint64
}

type SpatialMetricsSnapshot struct {
	Queries       uint64 `json:"queries"`
	CellsVisited  uint64 `json:"cellsVisited"`
	Candidates    uint64 `json:"candidates"`
	ExactAccepted uint64 `json:"exactAccepted"`
}

func (s *State) SpatialMetricsSnapshot() SpatialMetricsSnapshot {
	return SpatialMetricsSnapshot{
		Queries:       s.spatialMetrics.queries.Load(),
		CellsVisited:  s.spatialMetrics.cellsVisited.Load(),
		Candidates:    s.spatialMetrics.candidates.Load(),
		ExactAccepted: s.spatialMetrics.exactAccepted.Load(),
	}
}

type SpatialEntityKind uint8

const (
	SpatialEntityPlayer SpatialEntityKind = iota + 1
	SpatialEntityMonster
	SpatialEntityNPC
	SpatialEntityLoot
)

func (kind SpatialEntityKind) Valid() bool {
	switch kind {
	case SpatialEntityPlayer, SpatialEntityMonster, SpatialEntityNPC, SpatialEntityLoot:
		return true
	default:
		return false
	}
}

type SpatialEntityKey struct {
	Kind SpatialEntityKind
	ID   string
}

type SpatialEntityCopy struct {
	Kind       SpatialEntityKind
	ID         string
	ZoneID     string
	Position   Position
	BodyRadius float64
	Revision   EntityRevision
	Player     *RuntimePlayer
	Monster    *RuntimeMonster
	NPC        *RuntimeNPC
	Loot       *LootContainer
}

type worldSpatialIndex struct {
	grids     map[string]*spatial.Grid[SpatialEntityKey]
	locations map[SpatialEntityKey]string
	bodyRadii map[SpatialEntityKey]float64
	maxBodies map[string]map[SpatialEntityKind]float64
}

func newWorldSpatialIndex() *worldSpatialIndex {
	return &worldSpatialIndex{
		grids:     make(map[string]*spatial.Grid[SpatialEntityKey]),
		locations: make(map[SpatialEntityKey]string),
		bodyRadii: make(map[SpatialEntityKey]float64),
		maxBodies: make(map[string]map[SpatialEntityKind]float64),
	}
}

func (s *State) RebuildSpatialIndex() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rebuildSpatialIndexLocked()
	return nil
}

func (s *State) rebuildSpatialIndexLocked() {
	next := newWorldSpatialIndex()
	upsert := func(
		key SpatialEntityKey,
		zoneID string,
		position Position,
		bodyRadius float64,
	) {
		if !key.Kind.Valid() || key.ID == "" || zoneID == "" {
			return
		}
		grid := next.grids[zoneID]
		if grid == nil {
			var err error
			grid, err = spatial.NewGrid[SpatialEntityKey](worldCellSizeTiles)
			if err != nil {
				panic(err)
			}
			next.grids[zoneID] = grid
		}
		if err := grid.Upsert(key, spatial.Point(position)); err != nil {
			panic(err)
		}
		next.locations[key] = zoneID
		next.bodyRadii[key] = bodyRadius
		next.recordMaximumBody(zoneID, key.Kind, bodyRadius)
	}
	for _, player := range s.Players {
		if player != nil {
			upsert(
				SpatialEntityKey{Kind: SpatialEntityPlayer, ID: player.PlayerID},
				player.ZoneID,
				player.Position,
				playerBodyRadius,
			)
		}
	}
	for _, monster := range s.Monsters {
		if monster != nil {
			upsert(
				SpatialEntityKey{Kind: SpatialEntityMonster, ID: monster.MonsterID},
				monster.ZoneID,
				monster.Position,
				monster.BodyRadius,
			)
		}
	}
	for _, npc := range s.NPCs {
		if npc != nil {
			upsert(
				SpatialEntityKey{Kind: SpatialEntityNPC, ID: npc.PlacementID},
				npc.ZoneID,
				npc.Position,
				npc.BodyRadius,
			)
		}
	}
	for _, container := range s.LootContainers {
		if container != nil && !container.IsEmpty() {
			upsert(
				SpatialEntityKey{Kind: SpatialEntityLoot, ID: container.ContainerID},
				container.ZoneID,
				container.Position,
				0,
			)
		}
	}
	s.spatialIndex = next
	s.spatialIndexReady = true
}

func (s *State) ensureSpatialIndexLocked() {
	if !s.spatialIndexReady || s.spatialIndex == nil {
		s.rebuildSpatialIndexLocked()
	}
}

func (s *State) upsertSpatialEntityLocked(
	key SpatialEntityKey,
	zoneID string,
	position Position,
	bodyRadius float64,
) {
	if !key.Kind.Valid() || key.ID == "" {
		panic(fmt.Errorf("invalid world spatial entity upsert: %+v", key))
	}
	s.ensureSpatialIndexLocked()
	if zoneID == "" {
		s.removeSpatialEntityLocked(key)
		return
	}
	previousZone := s.spatialIndex.locations[key]
	previousBody := s.spatialIndex.bodyRadii[key]
	if previousZone != "" && previousZone != zoneID {
		if previousGrid := s.spatialIndex.grids[previousZone]; previousGrid != nil {
			previousGrid.Remove(key)
		}
		s.spatialIndex.recomputeMaximumIfNeeded(
			previousZone,
			key.Kind,
			previousBody,
			key,
		)
	}
	grid := s.spatialIndex.grids[zoneID]
	if grid == nil {
		var err error
		grid, err = spatial.NewGrid[SpatialEntityKey](worldCellSizeTiles)
		if err != nil {
			panic(err)
		}
		s.spatialIndex.grids[zoneID] = grid
	}
	if err := grid.Upsert(key, spatial.Point(position)); err != nil {
		panic(err)
	}
	s.spatialIndex.locations[key] = zoneID
	s.spatialIndex.bodyRadii[key] = bodyRadius
	if previousZone == zoneID &&
		previousBody != bodyRadius {
		s.spatialIndex.recomputeMaximumIfNeeded(
			zoneID,
			key.Kind,
			previousBody,
			key,
		)
	}
	s.spatialIndex.recordMaximumBody(zoneID, key.Kind, bodyRadius)
}

func (s *State) removeSpatialEntityLocked(key SpatialEntityKey) {
	s.ensureSpatialIndexLocked()
	zoneID := s.spatialIndex.locations[key]
	if grid := s.spatialIndex.grids[zoneID]; grid != nil {
		grid.Remove(key)
	}
	bodyRadius := s.spatialIndex.bodyRadii[key]
	delete(s.spatialIndex.locations, key)
	delete(s.spatialIndex.bodyRadii, key)
	s.spatialIndex.recomputeMaximumIfNeeded(
		zoneID,
		key.Kind,
		bodyRadius,
		SpatialEntityKey{},
	)
}

func (index *worldSpatialIndex) recordMaximumBody(
	zoneID string,
	kind SpatialEntityKind,
	bodyRadius float64,
) {
	if bodyRadius < 0 {
		return
	}
	if index.maxBodies[zoneID] == nil {
		index.maxBodies[zoneID] = make(map[SpatialEntityKind]float64)
	}
	if bodyRadius > index.maxBodies[zoneID][kind] {
		index.maxBodies[zoneID][kind] = bodyRadius
	}
}

func (index *worldSpatialIndex) recomputeMaximumIfNeeded(
	zoneID string,
	kind SpatialEntityKind,
	previousMaximumCandidate float64,
	excluded SpatialEntityKey,
) {
	if zoneID == "" ||
		index.maxBodies[zoneID] == nil ||
		previousMaximumCandidate < index.maxBodies[zoneID][kind] {
		return
	}
	maximum := 0.0
	for key, keyZoneID := range index.locations {
		if key == excluded || key.Kind != kind || keyZoneID != zoneID {
			continue
		}
		if index.bodyRadii[key] > maximum {
			maximum = index.bodyRadii[key]
		}
	}
	index.maxBodies[zoneID][kind] = maximum
}

func (s *State) spatialCandidateKeysLocked(
	zoneID string,
	center Position,
	radius float64,
	kinds ...SpatialEntityKind,
) ([]SpatialEntityKey, error) {
	s.ensureSpatialIndexLocked()
	grid := s.spatialIndex.grids[zoneID]
	if grid == nil {
		return nil, nil
	}
	entries, stats, err := grid.CandidatesWithStats(
		spatial.Point(center),
		radius,
	)
	if err != nil {
		return nil, err
	}
	s.spatialMetrics.queries.Add(1)
	s.spatialMetrics.cellsVisited.Add(uint64(stats.CellsVisited))
	s.spatialMetrics.candidates.Add(uint64(stats.Candidates))
	allowed := make(map[SpatialEntityKind]struct{}, len(kinds))
	for _, kind := range kinds {
		if !kind.Valid() {
			return nil, fmt.Errorf("invalid spatial entity kind %d", kind)
		}
		allowed[kind] = struct{}{}
	}
	keys := make([]SpatialEntityKey, 0, len(entries))
	for _, entry := range entries {
		if len(allowed) > 0 {
			if _, ok := allowed[entry.Key.Kind]; !ok {
				continue
			}
		}
		keys = append(keys, entry.Key)
	}
	sortSpatialEntityKeys(keys)
	return keys, nil
}

func (s *State) maximumBodyRadiusLocked(
	zoneID string,
	kinds ...SpatialEntityKind,
) float64 {
	s.ensureSpatialIndexLocked()
	maximum := 0.0
	for _, kind := range kinds {
		if s.spatialIndex.maxBodies[zoneID][kind] > maximum {
			maximum = s.spatialIndex.maxBodies[zoneID][kind]
		}
	}
	return maximum
}

func (s *State) spatialPlayersLocked(
	zoneID string,
	center Position,
	radius float64,
) map[string]*RuntimePlayer {
	keys, err := s.spatialCandidateKeysLocked(
		zoneID,
		center,
		radius,
		SpatialEntityPlayer,
	)
	if err != nil {
		panic(err)
	}
	result := make(map[string]*RuntimePlayer, len(keys))
	for _, key := range keys {
		if player := s.Players[key.ID]; player != nil {
			result[key.ID] = player
		}
	}
	return result
}

func (s *State) spatialCollisionCandidatesLocked(
	zoneID string,
	center Position,
	movingBodyRadius float64,
) (
	map[string]*RuntimePlayer,
	map[string]*RuntimeMonster,
	map[string]*RuntimeNPC,
) {
	padding := movingBodyRadius + s.maximumBodyRadiusLocked(
		zoneID,
		SpatialEntityPlayer,
		SpatialEntityMonster,
		SpatialEntityNPC,
	)
	keys, err := s.spatialCandidateKeysLocked(
		zoneID,
		center,
		padding,
		SpatialEntityPlayer,
		SpatialEntityMonster,
		SpatialEntityNPC,
	)
	if err != nil {
		panic(err)
	}
	players := make(map[string]*RuntimePlayer)
	monsters := make(map[string]*RuntimeMonster)
	npcs := make(map[string]*RuntimeNPC)
	for _, key := range keys {
		switch key.Kind {
		case SpatialEntityPlayer:
			if value := s.Players[key.ID]; value != nil {
				players[key.ID] = value
			}
		case SpatialEntityMonster:
			if value := s.Monsters[key.ID]; value != nil {
				monsters[key.ID] = value
			}
		case SpatialEntityNPC:
			if value := s.NPCs[key.ID]; value != nil {
				npcs[key.ID] = value
			}
		}
	}
	return players, monsters, npcs
}

// PlayerCandidatesLocked returns the broad-phase player candidates for combat
// code that already holds the State write lock.
func (s *State) PlayerCandidatesLocked(
	zoneID string,
	center Position,
	radius float64,
) map[string]*RuntimePlayer {
	return s.spatialPlayersLocked(zoneID, center, radius)
}

func (s *State) SpatialEntitiesInRadius(
	zoneID string,
	center Position,
	radius float64,
	kinds ...SpatialEntityKind,
) ([]SpatialEntityCopy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys, err := s.spatialCandidateKeysLocked(zoneID, center, radius, kinds...)
	if err != nil {
		return nil, err
	}
	result := make([]SpatialEntityCopy, 0, len(keys))
	for _, key := range keys {
		copy, ok := s.currentSpatialEntityLocked(zoneID, key.Kind, key.ID)
		if !ok || !spatial.WithinRadius(
			spatial.Point(center),
			spatial.Point(copy.Position),
			radius,
		) {
			continue
		}
		result = append(result, copy)
	}
	s.spatialMetrics.exactAccepted.Add(uint64(len(result)))
	return result, nil
}

func (s *State) CurrentSpatialEntity(
	zoneID string,
	kind SpatialEntityKind,
	entityID string,
) (SpatialEntityCopy, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentSpatialEntityLocked(zoneID, kind, entityID)
}

func (s *State) currentSpatialEntityLocked(
	zoneID string,
	kind SpatialEntityKind,
	entityID string,
) (SpatialEntityCopy, bool) {
	switch kind {
	case SpatialEntityPlayer:
		player := s.Players[entityID]
		if player == nil || player.ZoneID != zoneID {
			return SpatialEntityCopy{}, false
		}
		detached := copyRuntimePlayer(player)
		return SpatialEntityCopy{
			Kind:       kind,
			ID:         entityID,
			ZoneID:     zoneID,
			Position:   detached.Position,
			BodyRadius: playerBodyRadius,
			Revision:   detached.ReplicationVersion.Revision,
			Player:     &detached,
		}, true
	case SpatialEntityMonster:
		monster := s.Monsters[entityID]
		if monster == nil || monster.ZoneID != zoneID {
			return SpatialEntityCopy{}, false
		}
		detached := DetachRuntimeMonster(monster)
		return SpatialEntityCopy{
			Kind:       kind,
			ID:         entityID,
			ZoneID:     zoneID,
			Position:   detached.Position,
			BodyRadius: detached.BodyRadius,
			Revision:   detached.ReplicationVersion.Revision,
			Monster:    &detached,
		}, true
	case SpatialEntityNPC:
		npc := s.NPCs[entityID]
		if npc == nil || npc.ZoneID != zoneID {
			return SpatialEntityCopy{}, false
		}
		detached := *npc
		return SpatialEntityCopy{
			Kind:       kind,
			ID:         entityID,
			ZoneID:     zoneID,
			Position:   detached.Position,
			BodyRadius: detached.BodyRadius,
			NPC:        &detached,
		}, true
	case SpatialEntityLoot:
		container := s.LootContainers[entityID]
		if container == nil || container.ZoneID != zoneID || container.IsEmpty() {
			return SpatialEntityCopy{}, false
		}
		detached := copyLootContainer(container)
		return SpatialEntityCopy{
			Kind:     kind,
			ID:       entityID,
			ZoneID:   zoneID,
			Position: detached.Position,
			Revision: detached.ReplicationVersion.Revision,
			Loot:     &detached,
		}, true
	default:
		return SpatialEntityCopy{}, false
	}
}

func sortSpatialEntityKeys(keys []SpatialEntityKey) {
	sort.Slice(keys, func(left, right int) bool {
		if keys[left].Kind != keys[right].Kind {
			return keys[left].Kind < keys[right].Kind
		}
		return keys[left].ID < keys[right].ID
	})
}

func withinPositionRadius(a Position, b Position, radius float64) bool {
	return spatial.WithinRadius(spatial.Point(a), spatial.Point(b), radius)
}
