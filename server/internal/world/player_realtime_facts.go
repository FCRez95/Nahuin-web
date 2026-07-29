package world

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

// PlayerRealtimeFacts is a detached, time-stamped source for the player's
// realtime wire projections. MovementSpeedBasis deliberately excludes
// transient active-effect modifiers; clients apply the detached active effects
// using the same ProjectedAtUnix cut.
type PlayerRealtimeFacts struct {
	Player             RuntimePlayer
	ProjectedAtUnix    int64
	MaxHP              int
	MaxMana            int
	MovementSpeedBasis float64
}

// PlayerRealtimeFactsAt computes the realtime facts from one detached player
// value and an explicit mutation time. It never reads resident world state or
// the wall clock.
func PlayerRealtimeFactsAt(
	player RuntimePlayer,
	items *content.ItemRegistry,
	atUnix int64,
) PlayerRealtimeFacts {
	detached := copyRuntimePlayer(&player)
	basis := character.CalculatePlayerFinalBattleStats(
		detached.Stats,
		detached.CharacterLevel,
		detached.Equipment,
		items,
	)

	return PlayerRealtimeFacts{
		Player:             detached,
		ProjectedAtUnix:    atUnix,
		MaxHP:              basis.MaxHP,
		MaxMana:            basis.MaxMana,
		MovementSpeedBasis: basis.MovementSpeed,
	}
}
