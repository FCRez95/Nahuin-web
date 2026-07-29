package combat

import (
	"math"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

type MonsterStatusEffectOutcome struct {
	PlayerID             string
	PrivateRefresh       bool
	CharacterLeveledUp   bool
	SkillLevelChange     *character.SkillLevelChange
	CreatedLootContainer *world.LootContainer
}

type MonsterStatusEffectGroup struct {
	MutationTimeUnix int64
	ZoneID           string
	Monster          world.RuntimeMonster
	Presentations    []protocol.SpellResultPayload
	Outcomes         []MonsterStatusEffectOutcome
	Players          []PlayerPublication
	Loot             []world.LootContainer
}

type MonsterStatusEffectsResult struct {
	StateChanged bool
	Outcomes     []MonsterStatusEffectOutcome
	SpellResults []protocol.SpellResultPayload
	Groups       []MonsterStatusEffectGroup
}

func ProcessMonsterStatusEffects(
	state *world.State,
	items *content.ItemRegistry,
) MonsterStatusEffectsResult {
	state.Lock()
	defer state.Unlock()

	now := time.Now().UnixMilli()
	result := MonsterStatusEffectsResult{}
	durablePlayers := map[string]*world.RuntimePlayer{}

	for _, monster := range state.Monsters {
		if monster == nil || monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
			continue
		}

		changed, outcomes, spellResults := processSingleMonsterStatusEffectsLocked(state, monster, now, items)
		if changed {
			result.StateChanged = true
			for index := range outcomes {
				if outcomes[index].CreatedLootContainer == nil {
					continue
				}
				detachedLoot := world.DetachLootContainer(outcomes[index].CreatedLootContainer)
				outcomes[index].CreatedLootContainer = &detachedLoot
			}
			group := MonsterStatusEffectGroup{
				MutationTimeUnix: now,
				ZoneID:           monster.ZoneID,
				Monster:          world.DetachRuntimeMonster(monster),
				Presentations:    append([]protocol.SpellResultPayload(nil), spellResults...),
				Outcomes:         outcomes,
			}
			for index := range group.Outcomes {
				if group.Outcomes[index].CharacterLeveledUp {
					if player := state.Players[group.Outcomes[index].PlayerID]; player != nil {
						group.Players = append(group.Players, PlayerPublication{
							Facts:           world.PlayerRealtimeFactsAt(*player, items, now),
							PublishToSelf:   true,
							PublishToPublic: true,
						})
					}
				}
				if group.Outcomes[index].CreatedLootContainer == nil {
					continue
				}
				detachedLoot := *group.Outcomes[index].CreatedLootContainer
				group.Loot = append(group.Loot, detachedLoot)
				group.Outcomes[index].CreatedLootContainer = &group.Loot[len(group.Loot)-1]
			}
			result.Groups = append(result.Groups, group)
		}
		result.Outcomes = append(result.Outcomes, outcomes...)
		result.SpellResults = append(result.SpellResults, spellResults...)
		damageByPlayer := statusEffectDamageByPlayer(monster, spellResults)
		for playerID, damage := range damageByPlayer {
			player := state.Players[playerID]
			if player != nil && damage > 0 &&
				character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic) {
				durablePlayers[playerID] = player
			}
		}
		if monster.State == world.MonsterStateDead && monster.Stats.ExperienceReward > 0 {
			if player := state.Players[playerIDWithMostDamage(damageByPlayer)]; player != nil {
				durablePlayers[player.PlayerID] = player
			}
		}
	}
	for _, player := range durablePlayers {
		state.AdvancePlayerPersistenceRevisionLocked(player)
	}

	return result
}

func statusEffectDamageByPlayer(
	monster *world.RuntimeMonster,
	results []protocol.SpellResultPayload,
) map[string]int {
	damageByPlayer := map[string]int{}
	for _, result := range results {
		if result.TargetID == monster.MonsterID && result.Damage > 0 {
			damageByPlayer[result.PlayerID] += result.Damage
		}
	}
	return damageByPlayer
}

func applyPreparedSpellElementalEffect(
	state *world.State,
	player *world.RuntimePlayer,
	monster *world.RuntimeMonster,
	spell *magic.PreparedSpell,
	now int64,
) bool {
	if state == nil || player == nil || monster == nil || spell == nil || spell.ElementalEffect == nil {
		return false
	}

	effect := spell.ElementalEffect
	elementMarkID := preparedSpellElementID(spell)

	switch effect.EffectType {
	case magic.ElementalRiderEffectWeakBurn:
		world.ApplyOrRefreshMonsterStatusEffect(monster, world.MonsterStatusEffect{
			EffectType:      world.MonsterStatusEffectBurn,
			ElementMarkID:   elementMarkID,
			SourcePlayerID:  player.PlayerID,
			ExpiresAtUnix:   now + durationToMilliseconds(effect.DurationSeconds),
			LastTickUnix:    now,
			DamagePerSecond: effect.DamagePerSecond,
		})
		return true
	case magic.ElementalRiderEffectWeakSlow:
		world.ApplyOrRefreshMonsterStatusEffect(monster, world.MonsterStatusEffect{
			EffectType:     world.MonsterStatusEffectSlow,
			ElementMarkID:  elementMarkID,
			SourcePlayerID: player.PlayerID,
			ExpiresAtUnix:  now + durationToMilliseconds(effect.DurationSeconds),
			LastTickUnix:   now,
			SlowPercent:    effect.SlowPercent,
		})
		return true
	case magic.ElementalRiderEffectWeakRoot:
		world.ApplyOrRefreshMonsterStatusEffect(monster, world.MonsterStatusEffect{
			EffectType:     world.MonsterStatusEffectRoot,
			ElementMarkID:  elementMarkID,
			SourcePlayerID: player.PlayerID,
			ExpiresAtUnix:  now + durationToMilliseconds(effect.DurationSeconds),
			LastTickUnix:   now,
		})
		return true
	case magic.ElementalRiderEffectWeakPush:
		gameplayMap := state.GameplayMaps[monster.ZoneID]
		if gameplayMap == nil {
			gameplayMap = state.GameplayMap
		}
		return world.PushMonsterAway(
			monster,
			player.Position,
			effect.PushDistanceTiles,
			state.Players,
			state.Monsters,
			state.NPCs,
			gameplayMap,
		)
	default:
		return false
	}
}

func processSingleMonsterStatusEffectsLocked(
	state *world.State,
	monster *world.RuntimeMonster,
	now int64,
	items *content.ItemRegistry,
) (bool, []MonsterStatusEffectOutcome, []protocol.SpellResultPayload) {
	if len(monster.ActiveEffects) == 0 {
		return false, nil, nil
	}

	activeEffects := make([]world.MonsterStatusEffect, 0, len(monster.ActiveEffects))
	damageByPlayer := map[string]int{}
	damageElementByPlayer := map[string]string{}
	totalDamage := 0
	changed := false

	for _, effect := range monster.ActiveEffects {
		updatedEffect := effect

		if updatedEffect.LastTickUnix <= 0 {
			updatedEffect.LastTickUnix = now
		}

		if updatedEffect.EffectType == world.MonsterStatusEffectBurn {
			damage := tickBurnDamage(&updatedEffect, now, monster)
			if damage > 0 {
				totalDamage += damage
				damageByPlayer[updatedEffect.SourcePlayerID] += damage
				damageElementByPlayer[updatedEffect.SourcePlayerID] = updatedEffect.ElementMarkID
			}
		}

		if updatedEffect.ExpiresAtUnix > 0 && now >= updatedEffect.ExpiresAtUnix {
			changed = true
			continue
		}

		activeEffects = append(activeEffects, updatedEffect)
	}

	if totalDamage > 0 {
		changed = true
		monster.CurrentHP -= totalDamage
	}

	outcomes := buildStatusEffectDamageOutcomesLocked(state, monster, damageByPlayer)
	spellResults := buildStatusEffectSpellResults(state, monster, damageByPlayer, damageElementByPlayer)

	if monster.CurrentHP <= 0 {
		changed = true
		monster.CurrentHP = 0
		monster.State = world.MonsterStateDead
		monster.ActiveEffects = nil

		killPlayerID := playerIDWithMostDamage(damageByPlayer)
		if killPlayerID != "" {
			if player, ok := state.Players[killPlayerID]; ok && player != nil {
				if monster.Stats.ExperienceReward > 0 {
					state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
				}
				characterLeveledUp := character.AwardCharacterXP(
					&player.CharacterLevel,
					monster.Stats.ExperienceReward,
				)
				createdLootContainer := createLootContainerForMonsterLocked(state, player, monster, items)
				outcome := outcomeForPlayer(&outcomes, killPlayerID)
				outcome.PrivateRefresh = outcome.PrivateRefresh ||
					monster.Stats.ExperienceReward > 0
				outcome.CharacterLeveledUp = outcome.CharacterLeveledUp || characterLeveledUp
				outcome.CreatedLootContainer = createdLootContainer
			}
		}

		clearSelectedTargetForMonsterLocked(state, monster.MonsterID)
		return changed, outcomes, spellResults
	}

	monster.ActiveEffects = activeEffects
	return changed, outcomes, spellResults
}

func tickBurnDamage(effect *world.MonsterStatusEffect, now int64, monster *world.RuntimeMonster) int {
	tickUntil := now
	if effect.ExpiresAtUnix > 0 && tickUntil > effect.ExpiresAtUnix {
		tickUntil = effect.ExpiresAtUnix
	}
	if tickUntil <= effect.LastTickUnix {
		return 0
	}

	elapsedSeconds := float64(tickUntil-effect.LastTickUnix) / 1000
	damagePerSecond := applyMonsterElementalDamageMultiplier(
		effect.DamagePerSecond,
		effect.ElementMarkID,
		monster,
	)
	effect.DamageRemainder += damagePerSecond * elapsedSeconds
	effect.LastTickUnix = tickUntil

	damage := int(effect.DamageRemainder)
	effect.DamageRemainder -= float64(damage)

	if effect.ExpiresAtUnix > 0 && tickUntil >= effect.ExpiresAtUnix && effect.DamageRemainder >= 0.5 {
		damage++
		effect.DamageRemainder = 0
	}

	return damage
}

func buildStatusEffectDamageOutcomesLocked(
	state *world.State,
	monster *world.RuntimeMonster,
	damageByPlayer map[string]int,
) []MonsterStatusEffectOutcome {
	outcomes := []MonsterStatusEffectOutcome{}

	for playerID, damage := range damageByPlayer {
		if playerID == "" || damage <= 0 {
			continue
		}

		player, ok := state.Players[playerID]
		if !ok || player == nil {
			continue
		}

		learnedMagic := character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic)
		if learnedMagic {
			state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		}
		skillLevelChange := awardMagicSkillXP(player)
		if learnedMagic {
			outcome := outcomeForPlayer(&outcomes, playerID)
			outcome.PrivateRefresh = true
		}
		if skillLevelChange != nil {
			outcome := outcomeForPlayer(&outcomes, playerID)
			outcome.SkillLevelChange = skillLevelChange
		}
	}

	return outcomes
}

func buildStatusEffectSpellResults(
	state *world.State,
	monster *world.RuntimeMonster,
	damageByPlayer map[string]int,
	damageElementByPlayer map[string]string,
) []protocol.SpellResultPayload {
	results := []protocol.SpellResultPayload{}

	for playerID, damage := range damageByPlayer {
		if playerID == "" || damage <= 0 {
			continue
		}

		sourcePosition := world.Position{}
		if player := state.Players[playerID]; player != nil {
			sourcePosition = player.Position
		}
		results = append(results, protocol.SpellResultPayload{
			EventKind:        "effect_tick",
			SourceID:         playerID,
			SourceKind:       "player",
			TargetID:         monster.MonsterID,
			TargetKind:       "monster",
			SourcePosition:   sourcePosition,
			TargetPosition:   monster.Position,
			SpellID:          "weak_burn",
			DisplayName:      "Weak Burn",
			ElementMarkID:    damageElementByPlayer[playerID],
			EffectType:       "burn",
			Amount:           damage,
			Killed:           monster.CurrentHP <= 0,
			PlayerID:         playerID,
			Damage:           damage,
			MonsterCurrentHP: nonNegativeHP(monster.CurrentHP),
			MonsterMaxHP:     monster.Stats.MaxHP,
		})
	}

	return results
}

func nonNegativeHP(currentHP int) int {
	if currentHP < 0 {
		return 0
	}

	return currentHP
}

func outcomeForPlayer(outcomes *[]MonsterStatusEffectOutcome, playerID string) *MonsterStatusEffectOutcome {
	for index := range *outcomes {
		if (*outcomes)[index].PlayerID == playerID {
			return &(*outcomes)[index]
		}
	}

	*outcomes = append(*outcomes, MonsterStatusEffectOutcome{
		PlayerID: playerID,
	})
	return &(*outcomes)[len(*outcomes)-1]
}

func playerIDWithMostDamage(damageByPlayer map[string]int) string {
	bestPlayerID := ""
	bestDamage := 0

	for playerID, damage := range damageByPlayer {
		if playerID == "" || damage <= bestDamage {
			continue
		}

		bestPlayerID = playerID
		bestDamage = damage
	}

	return bestPlayerID
}

func clearSelectedTargetForMonsterLocked(state *world.State, monsterID string) {
	for _, player := range state.Players {
		if player != nil && player.SelectedTargetID == monsterID {
			player.SelectedTargetID = ""
		}
	}
}

func durationToMilliseconds(durationSeconds float64) int64 {
	return int64(math.Round(durationSeconds * 1000))
}
