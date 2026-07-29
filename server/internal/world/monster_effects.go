package world

import "math"

type MonsterStatusEffectType string

const (
	MonsterStatusEffectBurn MonsterStatusEffectType = "burn"
	MonsterStatusEffectSlow MonsterStatusEffectType = "slow"
	MonsterStatusEffectRoot MonsterStatusEffectType = "root"
)

type MonsterStatusEffect struct {
	EffectType      MonsterStatusEffectType `json:"effectType"`
	ElementMarkID   string                  `json:"elementMarkId,omitempty"`
	SourcePlayerID  string                  `json:"sourcePlayerId,omitempty"`
	ExpiresAtUnix   int64                   `json:"expiresAtUnix"`
	LastTickUnix    int64                   `json:"-"`
	DamagePerSecond float64                 `json:"damagePerSecond,omitempty"`
	DamageRemainder float64                 `json:"-"`
	SlowPercent     float64                 `json:"slowPercent,omitempty"`
}

func ApplyOrRefreshMonsterStatusEffect(monster *RuntimeMonster, effect MonsterStatusEffect) {
	if monster == nil || effect.EffectType == "" {
		return
	}

	for index := range monster.ActiveEffects {
		if monster.ActiveEffects[index].EffectType != effect.EffectType {
			continue
		}

		monster.ActiveEffects[index] = effect
		return
	}

	monster.ActiveEffects = append(monster.ActiveEffects, effect)
}

func MonsterMovementSpeedMultiplier(monster *RuntimeMonster, now int64) float64 {
	if monster == nil {
		return 1
	}

	multiplier := 1.0

	for _, effect := range monster.ActiveEffects {
		if isExpiredMonsterStatusEffect(effect, now) {
			continue
		}

		switch effect.EffectType {
		case MonsterStatusEffectRoot:
			return 0
		case MonsterStatusEffectSlow:
			effectMultiplier := 1 - effect.SlowPercent/100
			if effectMultiplier < multiplier {
				multiplier = effectMultiplier
			}
		}
	}

	return math.Max(0, multiplier)
}

func PushMonsterAway(
	monster *RuntimeMonster,
	source Position,
	distance float64,
	players map[string]*RuntimePlayer,
	monsters map[string]*RuntimeMonster,
	npcs map[string]*RuntimeNPC,
	gameplayMap *GameplayMap,
) bool {
	if monster == nil || distance <= 0 {
		return false
	}

	directionX := monster.Position.X - source.X
	directionY := monster.Position.Y - source.Y
	directionLength := math.Hypot(directionX, directionY)
	if directionLength == 0 {
		return false
	}

	unitX := directionX / directionLength
	unitY := directionY / directionLength

	const attempts = 10
	for attempt := attempts; attempt >= 1; attempt-- {
		attemptDistance := distance * float64(attempt) / attempts
		nextPosition := Position{
			X: monster.Position.X + unitX*attemptDistance,
			Y: monster.Position.Y + unitY*attemptDistance,
		}

		if !canMonsterMoveTo(monster, nextPosition, players, monsters, npcs, gameplayMap) {
			continue
		}

		monster.Position = nextPosition
		monster.WanderTarget = nil
		return true
	}

	return false
}

// PushMonsterAwayLocked performs the same authoritative push while using the
// State spatial index for each proposed endpoint. The caller must hold the
// State write lock.
func (s *State) PushMonsterAwayLocked(
	monster *RuntimeMonster,
	source Position,
	distance float64,
	gameplayMap *GameplayMap,
) bool {
	if monster == nil || distance <= 0 {
		return false
	}

	directionX := monster.Position.X - source.X
	directionY := monster.Position.Y - source.Y
	directionLength := math.Hypot(directionX, directionY)
	if directionLength == 0 {
		return false
	}
	unitX := directionX / directionLength
	unitY := directionY / directionLength

	const attempts = 10
	for attempt := attempts; attempt >= 1; attempt-- {
		attemptDistance := distance * float64(attempt) / attempts
		nextPosition := Position{
			X: monster.Position.X + unitX*attemptDistance,
			Y: monster.Position.Y + unitY*attemptDistance,
		}
		if !s.canMonsterMoveToLocked(monster, nextPosition, gameplayMap) {
			continue
		}
		monster.Position = nextPosition
		monster.WanderTarget = nil
		s.upsertSpatialEntityLocked(
			SpatialEntityKey{
				Kind: SpatialEntityMonster,
				ID:   monster.MonsterID,
			},
			monster.ZoneID,
			monster.Position,
			monster.BodyRadius,
		)
		return true
	}
	return false
}

func isExpiredMonsterStatusEffect(effect MonsterStatusEffect, now int64) bool {
	return effect.ExpiresAtUnix > 0 && now >= effect.ExpiresAtUnix
}
