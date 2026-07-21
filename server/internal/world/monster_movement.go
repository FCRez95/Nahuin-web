package world

import (
	"math"
	"math/rand"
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

func (s *State) UpdateMonsterMovement(deltaSeconds float64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	changed := false
	now := time.Now().UnixMilli()

	for _, monster := range s.Monsters {
		if monster.CurrentHP <= 0 || monster.State == MonsterStateDead {
			continue
		}

		gameplayMap := s.gameplayMapForZoneLocked(monster.ZoneID)
		if updateSingleMonsterMovement(monster, s.Players, s.Monsters, s.NPCs, gameplayMap, deltaSeconds, now) {
			changed = true
		}
	}

	return changed
}

func updateSingleMonsterMovement(
	monster *RuntimeMonster,
	players map[string]*RuntimePlayer,
	monsters map[string]*RuntimeMonster,
	npcs map[string]*RuntimeNPC,
	gameplayMap *GameplayMap,
	deltaSeconds float64,
	now int64,
) bool {
	nearestPlayer, distanceToPlayer, foundPlayer := findNearestLivingPlayer(
		monster.ZoneID,
		monster.Position,
		players,
		monster.Stats.ChaseRange,
	)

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

		updateIdleWander(monster, players, monsters, npcs, gameplayMap, movementSpeed, deltaSeconds, now)
	case MonsterStateChasing:
		if !foundPlayer || distanceToPlayer > monster.Stats.ChaseRange {
			monster.WanderTarget = nil
			monster.State = MonsterStateReturning
			break
		}

		stepDistance := movementSpeed * deltaSeconds
		nextPosition := MoveToward(monster.Position, nearestPlayer.Position, stepDistance)

		if canMonsterMoveTo(monster, nextPosition, players, monsters, npcs, gameplayMap) {
			monster.Position = nextPosition
		}
	case MonsterStateReturning:
		distanceToSpawn := DistanceBetween(monster.Position, monster.SpawnPosition)

		if distanceToSpawn <= spawnReturnStopDistance {
			if !canMonsterMoveTo(monster, monster.SpawnPosition, players, monsters, npcs, gameplayMap) {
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

		if canMonsterMoveTo(monster, nextPosition, players, monsters, npcs, gameplayMap) {
			monster.Position = nextPosition
		}
	default:
		monster.State = MonsterStateIdle
	}

	return previousPosition != monster.Position || previousState != monster.State
}

func updateIdleWander(
	monster *RuntimeMonster,
	players map[string]*RuntimePlayer,
	monsters map[string]*RuntimeMonster,
	npcs map[string]*RuntimeNPC,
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

	if !canMonsterMoveTo(monster, nextPosition, players, monsters, npcs, gameplayMap) {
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

		if gameplayMap != nil && !gameplayMap.IsWalkablePosition(target, monster.BodyRadius) {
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
		if distance <= nearestDistance {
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
	if gameplayMap != nil && !gameplayMap.IsWalkablePosition(nextPosition, monster.BodyRadius) {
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
