package world

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"sort"
	"time"
)

type PlayerStatusEffectType string

const (
	PlayerStatusEffectBuff PlayerStatusEffectType = "buff"
)

type PlayerStatusEffect struct {
	EffectType           PlayerStatusEffectType `json:"effectType"`
	ElementMarkID        string                 `json:"elementMarkId,omitempty"`
	ExpiresAtUnix        int64                  `json:"expiresAtUnix"`
	AttackSpeedPercent   float64                `json:"attackSpeedPercent,omitempty"`
	MovementSpeedPercent float64                `json:"movementSpeedPercent,omitempty"`
	DefensePercent       float64                `json:"defensePercent,omitempty"`
	DodgeChancePercent   float64                `json:"dodgeChancePercent,omitempty"`
	BlockChancePercent   float64                `json:"blockChancePercent,omitempty"`
}

func ApplyOrRefreshPlayerStatusEffect(player *RuntimePlayer, effect PlayerStatusEffect) {
	if player == nil || effect.EffectType == "" {
		return
	}

	for index := range player.ActiveEffects {
		if player.ActiveEffects[index].EffectType != effect.EffectType {
			continue
		}
		if player.ActiveEffects[index].ElementMarkID != effect.ElementMarkID {
			continue
		}

		player.ActiveEffects[index] = effect
		return
	}

	player.ActiveEffects = append(player.ActiveEffects, effect)
}

func ActivePlayerStatusEffects(player *RuntimePlayer, now int64) []PlayerStatusEffect {
	if player == nil || len(player.ActiveEffects) == 0 {
		return []PlayerStatusEffect{}
	}

	activeEffects := make([]PlayerStatusEffect, 0, len(player.ActiveEffects))
	for _, effect := range player.ActiveEffects {
		if isExpiredPlayerStatusEffect(effect, now) {
			continue
		}
		activeEffects = append(activeEffects, effect)
	}
	return activeEffects
}

func PlayerBuffModifiers(player *RuntimePlayer, now int64) character.StatBuffModifiers {
	modifiers := character.StatBuffModifiers{}

	for _, effect := range ActivePlayerStatusEffects(player, now) {
		if effect.EffectType != PlayerStatusEffectBuff {
			continue
		}

		modifiers.AttackSpeedPercent += effect.AttackSpeedPercent
		modifiers.MovementSpeedPercent += effect.MovementSpeedPercent
		modifiers.DefensePercent += effect.DefensePercent
		modifiers.DodgeChancePercent += effect.DodgeChancePercent
		modifiers.BlockChancePercent += effect.BlockChancePercent
	}

	return modifiers
}

func PlayerFinalBattleStats(
	player *RuntimePlayer,
	items *content.ItemRegistry,
	now int64,
) character.FinalBattleStats {
	if player == nil {
		return character.FinalBattleStats{}
	}

	finalStats := character.CalculatePlayerFinalBattleStats(
		player.Stats,
		player.CharacterLevel,
		player.Equipment,
		items,
	)
	return character.ApplyStatBuffModifiers(finalStats, PlayerBuffModifiers(player, now))
}

func isExpiredPlayerStatusEffect(effect PlayerStatusEffect, now int64) bool {
	return effect.ExpiresAtUnix > 0 && now >= effect.ExpiresAtUnix
}

type PlayerEffectExpirationGroup struct {
	Version       EntityVersion
	Facts         PlayerRealtimeFacts
	PublishPublic bool
}

func (s *State) UpdatePlayerStatusEffects(
	now time.Time,
	items *content.ItemRegistry,
) []PlayerEffectExpirationGroup {
	s.mu.Lock()
	defer s.mu.Unlock()

	playerIDs := make([]string, 0, len(s.Players))
	for playerID := range s.Players {
		playerIDs = append(playerIDs, playerID)
	}
	sort.Strings(playerIDs)

	groups := make([]PlayerEffectExpirationGroup, 0)
	nowUnix := now.UnixMilli()
	for _, playerID := range playerIDs {
		player := s.Players[playerID]
		if player == nil || len(player.ActiveEffects) == 0 {
			continue
		}
		active := ActivePlayerStatusEffects(player, nowUnix)
		if len(active) == len(player.ActiveEffects) {
			continue
		}
		before := copyRuntimePlayer(player)
		s.EnsureEntityRevisionAvailableLocked()
		player.ActiveEffects = active
		version := s.CommitEntityMutationLocked(now, EntityMutationSet{
			Players: []*RuntimePlayer{player},
		})
		detached := copyRuntimePlayer(player)
		groups = append(groups, PlayerEffectExpirationGroup{
			Version: version,
			Facts: PlayerRealtimeFactsAt(
				detached,
				items,
				version.ChangedAtUnix,
			),
			PublishPublic: PlayerPublicProjectionChanged(before, detached),
		})
	}
	return groups
}
