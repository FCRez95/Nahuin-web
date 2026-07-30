package world

import (
	"math"
	"math/rand"
	"sort"
	"time"
)

const (
	MonsterStateIdle      = "idle"
	MonsterStateChasing   = "chasing"
	MonsterStateReturning = "returning"
	MonsterStateDead      = "dead"
)

const spawnReturnStopDistance = 0.05

const (
	wanderRadius       = 3.0
	wanderIntervalMs   = 3000
	wanderStopDistance = 0.1
)

type MonsterMovementPublicationGroup struct {
	Version          EntityVersion
	MutationTimeUnix int64
	ZoneID           string
	Monsters         []RuntimeMonster
}

func (s *State) UpdateMonsterMovement(deltaSeconds float64) []MonsterMovementPublicationGroup {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	nowUnix := now.UnixMilli()
	monsterIDsByZone := map[string][]string{}
	for _, monsterID := range sortedRuntimeMonsterIDs(s.Monsters) {
		monster := s.Monsters[monsterID]
		if monster == nil ||
			monster.CurrentHP <= 0 ||
			monster.State == MonsterStateDead {
			continue
		}
		monsterIDsByZone[monster.ZoneID] = append(
			monsterIDsByZone[monster.ZoneID],
			monsterID,
		)
	}
	zoneIDs := make([]string, 0, len(monsterIDsByZone))
	for zoneID := range monsterIDsByZone {
		zoneIDs = append(zoneIDs, zoneID)
	}
	sort.Strings(zoneIDs)

	groups := make([]MonsterMovementPublicationGroup, 0, len(zoneIDs))
	for _, zoneID := range zoneIDs {
		s.EnsureEntityRevisionAvailableLocked()
		changedMonsters := make([]*RuntimeMonster, 0)
		for _, monsterID := range monsterIDsByZone[zoneID] {
			monster := s.Monsters[monsterID]
			gameplayMap := s.gameplayMapForZoneLocked(monster.ZoneID)
			previousPosition := monster.Position
			if updateSingleMonsterMovement(
				s,
				monster,
				gameplayMap,
				deltaSeconds,
				nowUnix,
			) {
				changedMonsters = append(changedMonsters, monster)
			}
			if monster.Position != previousPosition {
				s.upsertSpatialEntityLocked(
					SpatialEntityKey{
						Kind: SpatialEntityMonster,
						ID:   monster.MonsterID,
					},
					monster.ZoneID,
					monster.Position,
					monster.BodyRadius,
				)
			}
		}
		if len(changedMonsters) == 0 {
			continue
		}
		version := s.CommitEntityMutationLocked(now, EntityMutationSet{
			Monsters: changedMonsters,
		})
		detached := make([]RuntimeMonster, 0, len(changedMonsters))
		for _, monster := range changedMonsters {
			detached = append(detached, DetachRuntimeMonster(monster))
		}
		groups = append(groups, MonsterMovementPublicationGroup{
			Version:          version,
			MutationTimeUnix: nowUnix,
			ZoneID:           zoneID,
			Monsters:         detached,
		})
	}
	return groups
}

func sortedRuntimeMonsterIDs(monsters map[string]*RuntimeMonster) []string {
	monsterIDs := make([]string, 0, len(monsters))
	for monsterID := range monsters {
		monsterIDs = append(monsterIDs, monsterID)
	}
	sort.Strings(monsterIDs)
	return monsterIDs
}

func updateSingleMonsterMovement(
	state *State,
	monster *RuntimeMonster,
	gameplayMap *GameplayMap,
	deltaSeconds float64,
	now int64,
) bool {
	var nearestPlayer *RuntimePlayer
	var distanceToPlayer float64
	var foundPlayer bool
	switch monster.State {
	case MonsterStateIdle:
		nearestPlayer, distanceToPlayer, foundPlayer = findNearestLivingPlayer(
			monster.ZoneID,
			monster.Position,
			state.spatialPlayersLocked(
				monster.ZoneID,
				monster.Position,
				monster.Stats.AggroRange,
			),
			monster.Stats.AggroRange,
		)
	case MonsterStateChasing:
		nearestPlayer, distanceToPlayer, foundPlayer = findNearestLivingPlayer(
			monster.ZoneID,
			monster.Position,
			state.spatialPlayersLocked(
				monster.ZoneID,
				monster.Position,
				monster.Stats.ChaseRange,
			),
			monster.Stats.ChaseRange,
		)
	}

	previousPosition := monster.Position
	previousState := monster.State
	movementSpeed := monster.Stats.MovementSpeed * MonsterMovementSpeedMultiplier(monster, now)

	switch monster.State {
	case MonsterStateIdle:
		if foundPlayer && distanceToPlayer <= monster.Stats.AggroRange {
			monster.WanderTarget = nil
			monster.State = MonsterStateChasing
			break
		}

		updateIdleWander(
			state,
			monster,
			gameplayMap,
			movementSpeed,
			deltaSeconds,
			now,
		)
	case MonsterStateChasing:
		if !foundPlayer || distanceToPlayer > monster.Stats.ChaseRange {
			monster.WanderTarget = nil
			monster.State = MonsterStateReturning
			break
		}

		stepDistance := movementSpeed * deltaSeconds
		nextPosition := MoveToward(monster.Position, nearestPlayer.Position, stepDistance)

		if state.canMonsterMoveToLocked(monster, nextPosition, gameplayMap) {
			monster.Position = nextPosition
		}
	case MonsterStateReturning:
		distanceToSpawn := DistanceBetween(monster.Position, monster.SpawnPosition)

		if distanceToSpawn <= spawnReturnStopDistance {
			if !state.canMonsterMoveToLocked(
				monster,
				monster.SpawnPosition,
				gameplayMap,
			) {
				break
			}
			monster.Position = monster.SpawnPosition
			monster.WanderTarget = nil
			monster.NextWanderUnix = now + wanderIntervalMs
			monster.State = MonsterStateIdle
			break
		}

		stepDistance := movementSpeed * deltaSeconds
		nextPosition := MoveToward(monster.Position, monster.SpawnPosition, stepDistance)

		if state.canMonsterMoveToLocked(monster, nextPosition, gameplayMap) {
			monster.Position = nextPosition
		}
	default:
		monster.State = MonsterStateIdle
	}

	return previousPosition != monster.Position || previousState != monster.State
}

func updateIdleWander(
	state *State,
	monster *RuntimeMonster,
	gameplayMap *GameplayMap,
	movementSpeed float64,
	deltaSeconds float64,
	now int64,
) {
	if monster.WanderTarget == nil {
		if now < monster.NextWanderUnix {
			return
		}

		target, ok := chooseWanderTarget(monster, gameplayMap)
		if !ok {
			monster.NextWanderUnix = now + wanderIntervalMs
			return
		}

		monster.WanderTarget = &target
	}

	distanceToTarget := DistanceBetween(monster.Position, *monster.WanderTarget)
	if distanceToTarget <= wanderStopDistance {
		monster.WanderTarget = nil
		monster.NextWanderUnix = now + wanderIntervalMs
		return
	}

	stepDistance := movementSpeed * deltaSeconds
	nextPosition := MoveToward(monster.Position, *monster.WanderTarget, stepDistance)

	if !state.canMonsterMoveToLocked(monster, nextPosition, gameplayMap) {
		monster.WanderTarget = nil
		monster.NextWanderUnix = now + wanderIntervalMs
		return
	}

	monster.Position = nextPosition
}

func chooseWanderTarget(monster *RuntimeMonster, gameplayMap *GameplayMap) (Position, bool) {
	const maxAttempts = 8

	for attempt := 0; attempt < maxAttempts; attempt++ {
		angle := rand.Float64() * 2 * math.Pi
		distance := rand.Float64() * wanderRadius

		target := Position{
			X: monster.SpawnPosition.X + math.Cos(angle)*distance,
			Y: monster.SpawnPosition.Y + math.Sin(angle)*distance,
		}

		if gameplayMap == nil ||
			!gameplayMap.IsWalkablePosition(target, monster.BodyRadius) {
			continue
		}

		return target, true
	}

	return Position{}, false
}

func findNearestLivingPlayer(
	zoneID string,
	position Position,
	players map[string]*RuntimePlayer,
	maxDistance float64,
) (*RuntimePlayer, float64, bool) {
	var nearestPlayer *RuntimePlayer
	nearestDistance := maxDistance

	for _, player := range players {
		if player.CurrentHP <= 0 {
			continue
		}

		if player.ZoneID != zoneID {
			continue
		}

		distance := DistanceBetween(position, player.Position)
		if distance < nearestDistance ||
			(distance == nearestDistance &&
				(nearestPlayer == nil || player.PlayerID < nearestPlayer.PlayerID)) {
			nearestPlayer = player
			nearestDistance = distance
		}
	}

	if nearestPlayer == nil {
		return nil, 0, false
	}

	return nearestPlayer, nearestDistance, true
}

func canMonsterMoveTo(
	monster *RuntimeMonster,
	nextPosition Position,
	players map[string]*RuntimePlayer,
	monsters map[string]*RuntimeMonster,
	npcs map[string]*RuntimeNPC,
	gameplayMap *GameplayMap,
) bool {
	if gameplayMap == nil ||
		!gameplayMap.IsWalkablePosition(nextPosition, monster.BodyRadius) {
		return false
	}

	if isMonsterMovementBlockedByPlayer(monster.ZoneID, monster.Position, nextPosition, monster.BodyRadius, players) {
		return false
	}

	if isMonsterMovementBlockedByMonster(monster.ZoneID, monster.MonsterID, monster.Position, nextPosition, monster.BodyRadius, monsters) {
		return false
	}

	if isMovementBlockedByNPC(monster.ZoneID, monster.Position, nextPosition, monster.BodyRadius, npcs) {
		return false
	}

	return true
}

func (s *State) canMonsterMoveToLocked(
	monster *RuntimeMonster,
	nextPosition Position,
	gameplayMap *GameplayMap,
) bool {
	players, monsters, npcs := s.spatialCollisionCandidatesLocked(
		monster.ZoneID,
		nextPosition,
		monster.BodyRadius,
	)
	return canMonsterMoveTo(
		monster,
		nextPosition,
		players,
		monsters,
		npcs,
		gameplayMap,
	)
}

const playerBodyRadius = 0.35

func isMonsterMovementBlockedByPlayer(
	zoneID string,
	currentPosition Position,
	nextPosition Position,
	monsterRadius float64,
	players map[string]*RuntimePlayer,
) bool {
	for _, player := range players {
		if player.CurrentHP <= 0 {
			continue
		}

		if player.ZoneID != zoneID {
			continue
		}

		minDistance := monsterRadius + playerBodyRadius
		nextDistance := DistanceBetween(nextPosition, player.Position)
		if nextDistance >= minDistance {
			continue
		}

		currentDistance := DistanceBetween(currentPosition, player.Position)
		if currentDistance < minDistance && nextDistance+playerCollisionSeparationEpsilon >= currentDistance {
			continue
		}

		return true
	}

	return false
}

func isMonsterMovementBlockedByMonster(
	zoneID string,
	movingMonsterID string,
	currentPosition Position,
	nextPosition Position,
	movingMonsterRadius float64,
	monsters map[string]*RuntimeMonster,
) bool {
	for _, otherMonster := range monsters {
		if otherMonster.MonsterID == movingMonsterID {
			continue
		}

		if otherMonster.CurrentHP <= 0 || otherMonster.State == MonsterStateDead {
			continue
		}

		if otherMonster.ZoneID != zoneID {
			continue
		}

		minDistance := movingMonsterRadius + otherMonster.BodyRadius
		nextDistance := DistanceBetween(nextPosition, otherMonster.Position)
		if nextDistance >= minDistance {
			continue
		}

		currentDistance := DistanceBetween(currentPosition, otherMonster.Position)
		if currentDistance < minDistance && nextDistance+playerCollisionSeparationEpsilon >= currentDistance {
			continue
		}

		return true
	}

	return false
}
