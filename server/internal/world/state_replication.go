package world

import (
	"errors"
	"fmt"
	"time"
)

type EntityRevision uint64

const MaxEntityRevision EntityRevision = (1 << 53) - 1

var (
	ErrEntityRevisionExhausted  = errors.New("entity revision is exhausted")
	ErrInvalidEntityPublication = errors.New("entity publication is invalid")
)

type EntityVersion struct {
	Revision      EntityRevision
	ChangedAtUnix int64
}

func (version EntityVersion) Valid() bool {
	return version.Revision > 0 &&
		version.Revision <= MaxEntityRevision &&
		version.ChangedAtUnix > 0
}

type EntityMutationSet struct {
	Players        []*RuntimePlayer
	Monsters       []*RuntimeMonster
	LootContainers []*LootContainer
}

type EntityTombstone struct {
	EntityID string
	ZoneID   string
	Revision EntityRevision
}

func (tombstone EntityTombstone) Valid() bool {
	return tombstone.EntityID != "" &&
		tombstone.ZoneID != "" &&
		tombstone.Revision > 0 &&
		tombstone.Revision <= MaxEntityRevision
}

type EntityRemovalIntent struct {
	Kind     SpatialEntityKind
	EntityID string
	ZoneID   string
}

type EntityPublicationMutation struct {
	Entities EntityMutationSet
	Removals []EntityRemovalIntent
}

type EntityPublicationCommit struct {
	Version    EntityVersion
	Tombstones []EntityTombstone
}

// EnsureEntityRevisionAvailableLocked fails closed before a caller begins a
// canonical entity mutation. The caller must hold the State write lock.
func (s *State) EnsureEntityRevisionAvailableLocked() {
	if s.lastEntityRevision >= MaxEntityRevision {
		panic(ErrEntityRevisionExhausted)
	}
}

// CommitEntityPublicationGroupLocked assigns one process-lifetime revision to
// every entity and removal produced by one logical authoritative mutation. The
// caller must hold the State write lock and must preflight capacity before
// changing canonical state.
func (s *State) CommitEntityPublicationGroupLocked(
	at time.Time,
	mutation EntityPublicationMutation,
) EntityPublicationCommit {
	players := uniquePlayers(mutation.Entities.Players)
	monsters := uniqueMonsters(mutation.Entities.Monsters)
	lootContainers := uniqueLootContainers(mutation.Entities.LootContainers)
	removals := uniqueRemovalIntents(mutation.Removals)
	if len(players) == 0 &&
		len(monsters) == 0 &&
		len(lootContainers) == 0 &&
		len(removals) == 0 {
		panic(fmt.Errorf("%w: empty mutation group", ErrInvalidEntityPublication))
	}
	changedAtUnix := at.UTC().UnixMilli()
	if changedAtUnix <= 0 {
		panic(fmt.Errorf("%w: nonpositive mutation time", ErrInvalidEntityPublication))
	}

	s.EnsureEntityRevisionAvailableLocked()
	s.lastEntityRevision++
	version := EntityVersion{
		Revision:      s.lastEntityRevision,
		ChangedAtUnix: changedAtUnix,
	}
	for _, player := range players {
		player.ReplicationVersion = version
	}
	for _, monster := range monsters {
		monster.ReplicationVersion = version
	}
	for _, container := range lootContainers {
		container.ReplicationVersion = version
	}

	s.ensureSpatialIndexLocked()
	for _, removal := range removals {
		s.removeSpatialEntityLocked(SpatialEntityKey{
			Kind: removal.Kind,
			ID:   removal.EntityID,
		})
	}
	for _, player := range players {
		s.upsertSpatialEntityLocked(
			SpatialEntityKey{Kind: SpatialEntityPlayer, ID: player.PlayerID},
			player.ZoneID,
			player.Position,
			playerBodyRadius,
		)
	}
	for _, monster := range monsters {
		s.upsertSpatialEntityLocked(
			SpatialEntityKey{Kind: SpatialEntityMonster, ID: monster.MonsterID},
			monster.ZoneID,
			monster.Position,
			monster.BodyRadius,
		)
	}
	for _, container := range lootContainers {
		key := SpatialEntityKey{
			Kind: SpatialEntityLoot,
			ID:   container.ContainerID,
		}
		if container.IsEmpty() {
			s.removeSpatialEntityLocked(key)
			continue
		}
		s.upsertSpatialEntityLocked(key, container.ZoneID, container.Position, 0)
	}

	tombstones := make([]EntityTombstone, 0, len(removals))
	for _, removal := range removals {
		tombstones = append(tombstones, EntityTombstone{
			EntityID: removal.EntityID,
			ZoneID:   removal.ZoneID,
			Revision: version.Revision,
		})
	}
	return EntityPublicationCommit{
		Version:    version,
		Tombstones: tombstones,
	}
}

func (s *State) CommitEntityMutationLocked(
	at time.Time,
	mutation EntityMutationSet,
) EntityVersion {
	return s.CommitEntityPublicationGroupLocked(at, EntityPublicationMutation{
		Entities: mutation,
	}).Version
}

func (s *State) CommitEntityRemovalLocked(
	at time.Time,
	removals []EntityRemovalIntent,
) EntityPublicationCommit {
	return s.CommitEntityPublicationGroupLocked(at, EntityPublicationMutation{
		Removals: removals,
	})
}

func uniquePlayers(values []*RuntimePlayer) []*RuntimePlayer {
	result := make([]*RuntimePlayer, 0, len(values))
	seen := make(map[*RuntimePlayer]struct{}, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueMonsters(values []*RuntimeMonster) []*RuntimeMonster {
	result := make([]*RuntimeMonster, 0, len(values))
	seen := make(map[*RuntimeMonster]struct{}, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueLootContainers(values []*LootContainer) []*LootContainer {
	result := make([]*LootContainer, 0, len(values))
	seen := make(map[*LootContainer]struct{}, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueRemovalIntents(values []EntityRemovalIntent) []EntityRemovalIntent {
	result := make([]EntityRemovalIntent, 0, len(values))
	seen := make(map[EntityRemovalIntent]struct{}, len(values))
	for _, value := range values {
		if !value.Kind.Valid() || value.EntityID == "" || value.ZoneID == "" {
			panic(fmt.Errorf("%w: removal identity is empty", ErrInvalidEntityPublication))
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
