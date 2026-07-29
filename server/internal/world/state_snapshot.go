package world

import (
	"sort"
	"time"
)

type ZoneSnapshotCopies struct {
	ZoneID          string
	ProjectedAtUnix int64
	EntityRevision  EntityRevision
	Player          *RuntimePlayer
	Players         []RuntimePlayer
	Monsters        []RuntimeMonster
	NPCs            []RuntimeNPC
	LootContainers  []LootContainer
}

func (s *State) SnapshotCopiesInZone(
	zoneID string,
	playerID string,
	includeOtherPlayers bool,
) ZoneSnapshotCopies {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snapshot := ZoneSnapshotCopies{
		ZoneID:          zoneID,
		ProjectedAtUnix: time.Now().UnixMilli(),
		EntityRevision:  s.lastEntityRevision,
		Players:         make([]RuntimePlayer, 0),
		Monsters:        make([]RuntimeMonster, 0),
		NPCs:            copyNPCsSorted(s.NPCs, zoneID),
		LootContainers:  make([]LootContainer, 0),
	}

	for _, player := range s.Players {
		if player == nil || player.ZoneID != zoneID {
			continue
		}
		playerCopy := copyRuntimePlayer(player)
		if player.PlayerID == playerID {
			snapshot.Player = &playerCopy
			continue
		}
		if includeOtherPlayers {
			snapshot.Players = append(snapshot.Players, playerCopy)
		}
	}
	sort.Slice(snapshot.Players, func(i, j int) bool {
		return snapshot.Players[i].PlayerID < snapshot.Players[j].PlayerID
	})

	for _, monster := range s.Monsters {
		if monster == nil || monster.ZoneID != zoneID {
			continue
		}
		monsterCopy := *monster
		monsterCopy.ActiveEffects = append(
			[]MonsterStatusEffect(nil),
			monster.ActiveEffects...,
		)
		snapshot.Monsters = append(snapshot.Monsters, monsterCopy)
	}
	sort.Slice(snapshot.Monsters, func(i, j int) bool {
		return snapshot.Monsters[i].MonsterID < snapshot.Monsters[j].MonsterID
	})

	for _, container := range s.LootContainers {
		if container == nil || container.ZoneID != zoneID || container.IsEmpty() {
			continue
		}
		snapshot.LootContainers = append(
			snapshot.LootContainers,
			copyLootContainer(container),
		)
	}
	sort.Slice(snapshot.LootContainers, func(i, j int) bool {
		return snapshot.LootContainers[i].ContainerID <
			snapshot.LootContainers[j].ContainerID
	})

	return snapshot
}

func (s *State) InterestSnapshotCopiesInZone(
	zoneID string,
	playerID string,
	center Position,
	radius float64,
) (ZoneSnapshotCopies, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot := ZoneSnapshotCopies{
		ZoneID:          zoneID,
		ProjectedAtUnix: time.Now().UnixMilli(),
		EntityRevision:  s.lastEntityRevision,
		Players:         make([]RuntimePlayer, 0),
		Monsters:        make([]RuntimeMonster, 0),
		NPCs:            copyNPCsSorted(s.NPCs, zoneID),
		LootContainers:  make([]LootContainer, 0),
	}
	if owner := s.Players[playerID]; owner != nil && owner.ZoneID == zoneID {
		detached := copyRuntimePlayer(owner)
		snapshot.Player = &detached
	}

	keys, err := s.spatialCandidateKeysLocked(
		zoneID,
		center,
		radius,
		SpatialEntityPlayer,
		SpatialEntityMonster,
		SpatialEntityLoot,
	)
	if err != nil {
		return ZoneSnapshotCopies{}, err
	}
	for _, key := range keys {
		entity, ok := s.currentSpatialEntityLocked(zoneID, key.Kind, key.ID)
		if !ok || !withinPositionRadius(center, entity.Position, radius) {
			continue
		}
		switch key.Kind {
		case SpatialEntityPlayer:
			if key.ID != playerID {
				snapshot.Players = append(snapshot.Players, *entity.Player)
			}
		case SpatialEntityMonster:
			snapshot.Monsters = append(snapshot.Monsters, *entity.Monster)
		case SpatialEntityLoot:
			snapshot.LootContainers = append(snapshot.LootContainers, *entity.Loot)
		}
	}
	sort.Slice(snapshot.Players, func(i, j int) bool {
		return snapshot.Players[i].PlayerID < snapshot.Players[j].PlayerID
	})
	sort.Slice(snapshot.Monsters, func(i, j int) bool {
		return snapshot.Monsters[i].MonsterID < snapshot.Monsters[j].MonsterID
	})
	sort.Slice(snapshot.LootContainers, func(i, j int) bool {
		return snapshot.LootContainers[i].ContainerID <
			snapshot.LootContainers[j].ContainerID
	})
	s.spatialMetrics.exactAccepted.Add(
		uint64(
			len(snapshot.Players) +
				len(snapshot.Monsters) +
				len(snapshot.LootContainers),
		),
	)
	return snapshot, nil
}
