package world

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var (
	ErrInvalidPersistenceRevision   = errors.New("persistence revision is invalid")
	ErrPersistenceRevisionExhausted = errors.New("persistence revision is exhausted")
	ErrPersistencePlayerNotFound    = errors.New("persistence player not found")
	ErrPersistencePlayerExists      = errors.New("persistence player already exists")
)

type PlayerPersistenceSnapshot struct {
	Player            RuntimePlayer
	Revision          int64
	PersistedRevision int64
	DirtySince        time.Time
	Removal           EntityTombstone `json:"-"`
}

type PlayerPersistenceStatus struct {
	PlayerID          string
	Revision          int64
	PersistedRevision int64
	Dirty             bool
	DirtySince        time.Time
}

type PersistenceStatusSummary struct {
	Players        int
	DirtyPlayers   int
	OldestDirtyAge time.Duration
}

func (s *State) InitializePlayerPersistence(player *RuntimePlayer, persistedRevision int64) error {
	if player == nil {
		return ErrPersistencePlayerNotFound
	}
	if persistedRevision < 0 {
		return ErrInvalidPersistenceRevision
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	player.persistenceRevision = persistedRevision
	player.persistedRevision = persistedRevision
	player.persistenceDirtySince = time.Time{}
	return nil
}

func (s *State) PlayerPersistenceSnapshot(playerID string) (PlayerPersistenceSnapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	player := s.Players[playerID]
	if player == nil {
		return PlayerPersistenceSnapshot{}, false
	}
	return playerPersistenceSnapshotLocked(player), true
}

// PersistenceSnapshotFromPlayerCopy exposes persistence metadata already
// embedded in an immutable RuntimePlayer copy. It does not make another copy.
func PersistenceSnapshotFromPlayerCopy(player RuntimePlayer) PlayerPersistenceSnapshot {
	return PlayerPersistenceSnapshot{
		Player:            player,
		Revision:          player.persistenceRevision,
		PersistedRevision: player.persistedRevision,
		DirtySince:        player.persistenceDirtySince,
	}
}

func ClonePlayerPersistenceSnapshot(snapshot PlayerPersistenceSnapshot) PlayerPersistenceSnapshot {
	return PlayerPersistenceSnapshot{
		Player:            copyRuntimePlayer(&snapshot.Player),
		Revision:          snapshot.Revision,
		PersistedRevision: snapshot.PersistedRevision,
		DirtySince:        snapshot.DirtySince,
		Removal:           snapshot.Removal,
	}
}

func (s *State) RemovePlayerForPersistence(playerID string) (PlayerPersistenceSnapshot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	player := s.Players[playerID]
	if player == nil {
		return PlayerPersistenceSnapshot{}, false
	}
	snapshot := playerPersistenceSnapshotLocked(player)
	s.EnsureEntityRevisionAvailableLocked()
	commit := s.CommitEntityRemovalLocked(time.Now(), []EntityRemovalIntent{{
		Kind:     SpatialEntityPlayer,
		EntityID: player.PlayerID,
		ZoneID:   player.ZoneID,
	}})
	snapshot.Removal = commit.Tombstones[0]
	delete(s.Players, playerID)
	return snapshot, true
}

func (s *State) RestorePlayerFromPersistence(snapshot PlayerPersistenceSnapshot) (RuntimePlayer, error) {
	if err := validatePlayerPersistenceSnapshot(snapshot); err != nil {
		return RuntimePlayer{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	playerID := snapshot.Player.PlayerID
	if s.Players[playerID] != nil {
		return RuntimePlayer{}, ErrPersistencePlayerExists
	}
	player := copyRuntimePlayer(&snapshot.Player)
	player.persistenceRevision = snapshot.Revision
	player.persistedRevision = snapshot.PersistedRevision
	player.persistenceDirtySince = snapshot.DirtySince
	s.EnsureEntityRevisionAvailableLocked()
	s.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
		Players: []*RuntimePlayer{&player},
	})
	s.Players[playerID] = &player
	return copyRuntimePlayer(&player), nil
}

func (s *State) AcknowledgePlayerPersistence(playerID string, persistedRevision int64) error {
	if persistedRevision < 0 {
		return ErrInvalidPersistenceRevision
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	player := s.Players[playerID]
	if player == nil {
		return ErrPersistencePlayerNotFound
	}
	if persistedRevision > player.persistenceRevision {
		return fmt.Errorf(
			"%w: acknowledged %d exceeds current %d",
			ErrInvalidPersistenceRevision,
			persistedRevision,
			player.persistenceRevision,
		)
	}
	if persistedRevision <= player.persistedRevision {
		return nil
	}
	player.persistedRevision = persistedRevision
	if player.persistedRevision == player.persistenceRevision {
		player.persistenceDirtySince = time.Time{}
	}
	return nil
}

func (s *State) PlayerPersistenceStatus(playerID string) (PlayerPersistenceStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	player := s.Players[playerID]
	if player == nil {
		return PlayerPersistenceStatus{}, false
	}
	return playerPersistenceStatusLocked(player), true
}

func (s *State) PersistenceStatusSummary(now time.Time) PersistenceStatusSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := PersistenceStatusSummary{Players: len(s.Players)}
	for _, player := range s.Players {
		if player == nil || player.persistenceRevision <= player.persistedRevision {
			continue
		}
		summary.DirtyPlayers++
		if player.persistenceDirtySince.IsZero() {
			continue
		}
		age := now.Sub(player.persistenceDirtySince)
		if age < 0 {
			age = 0
		}
		if age > summary.OldestDirtyAge {
			summary.OldestDirtyAge = age
		}
	}
	return summary
}

// EnsurePlayerPersistenceRevisionAvailableLocked must be called before a
// durable mutation begins. The caller must hold the State write lock.
func (s *State) EnsurePlayerPersistenceRevisionAvailableLocked(player *RuntimePlayer) {
	if player == nil {
		panic(ErrPersistencePlayerNotFound)
	}
	if player.persistenceRevision == math.MaxInt64 {
		panic(ErrPersistenceRevisionExhausted)
	}
}

// AdvancePlayerPersistenceRevisionLocked records one successful atomic durable
// mutation. The caller must hold the State write lock and must have called
// EnsurePlayerPersistenceRevisionAvailableLocked before changing durable data.
func (s *State) AdvancePlayerPersistenceRevisionLocked(player *RuntimePlayer) {
	s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
	wasClean := player.persistenceRevision == player.persistedRevision
	player.persistenceRevision++
	if wasClean {
		player.persistenceDirtySince = time.Now().UTC()
	}
}

func playerPersistenceSnapshotLocked(player *RuntimePlayer) PlayerPersistenceSnapshot {
	return PlayerPersistenceSnapshot{
		Player:            copyRuntimePlayer(player),
		Revision:          player.persistenceRevision,
		PersistedRevision: player.persistedRevision,
		DirtySince:        player.persistenceDirtySince,
	}
}

func playerPersistenceStatusLocked(player *RuntimePlayer) PlayerPersistenceStatus {
	return PlayerPersistenceStatus{
		PlayerID:          player.PlayerID,
		Revision:          player.persistenceRevision,
		PersistedRevision: player.persistedRevision,
		Dirty:             player.persistenceRevision > player.persistedRevision,
		DirtySince:        player.persistenceDirtySince,
	}
}

func validatePlayerPersistenceSnapshot(snapshot PlayerPersistenceSnapshot) error {
	if snapshot.Player.PlayerID == "" {
		return ErrPersistencePlayerNotFound
	}
	if snapshot.Revision < 0 || snapshot.PersistedRevision < 0 ||
		snapshot.PersistedRevision > snapshot.Revision {
		return ErrInvalidPersistenceRevision
	}
	return nil
}
