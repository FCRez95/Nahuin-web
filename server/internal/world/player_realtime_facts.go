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

// PlayerSelfProjectionChanged reports whether the complete ordinary self
// projection differs between two detached fact sets.
func PlayerSelfProjectionChanged(before PlayerRealtimeFacts, after PlayerRealtimeFacts) bool {
	if before.Player.PlayerID != after.Player.PlayerID ||
		before.Player.Name != after.Player.Name ||
		before.Player.ZoneID != after.Player.ZoneID ||
		before.Player.CharacterLevel.Level != after.Player.CharacterLevel.Level ||
		before.Player.CurrentHP != after.Player.CurrentHP ||
		before.Player.CurrentMana != after.Player.CurrentMana ||
		before.MaxHP != after.MaxHP ||
		before.MaxMana != after.MaxMana ||
		before.MovementSpeedBasis != after.MovementSpeedBasis ||
		len(before.Player.ActiveEffects) != len(after.Player.ActiveEffects) {
		return true
	}
	for index := range before.Player.ActiveEffects {
		left := before.Player.ActiveEffects[index]
		right := after.Player.ActiveEffects[index]
		if left.EffectType != right.EffectType ||
			left.ElementMarkID != right.ElementMarkID ||
			left.ExpiresAtUnix != right.ExpiresAtUnix ||
			left.MovementSpeedPercent != right.MovementSpeedPercent {
			return true
		}
	}
	return false
}

// PlayerPublicProjectionChanged reports whether the observer-owned projection
// differs. Exact health and private mechanics are intentionally ignored.
func PlayerPublicProjectionChanged(before RuntimePlayer, after RuntimePlayer) bool {
	return before.PlayerID != after.PlayerID ||
		before.Name != after.Name ||
		before.ZoneID != after.ZoneID ||
		before.Position != after.Position ||
		before.CharacterLevel.Level != after.CharacterLevel.Level ||
		(before.CurrentHP > 0) != (after.CurrentHP > 0)
}
