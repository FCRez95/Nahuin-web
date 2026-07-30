package combat

import (
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/questflow"
	"nahuin/server/internal/world"
)

type MonsterAttackOutcome struct {
	Version               world.EntityVersion
	MutationTimeUnix      int64
	ZoneID                string
	AttackResult          protocol.MonsterAttackResultPayload
	Players               []PlayerPublication
	PrivateRefresh        bool
	SkillLevelChange      *character.SkillLevelChange
	QuestApplications     []questflow.EventApplication
	QuestProgressionError error
}

func ProcessMonsterAttacks(state *world.State, registry *content.Registry) []MonsterAttackOutcome {
	return processMonsterAttacksWithRolls(state, registry, randomRollSource{})
}

func processMonsterAttacksWithRolls(
	state *world.State,
	registry *content.Registry,
	rolls RollSource,
) []MonsterAttackOutcome {
	state.Lock()
	defer state.Unlock()

	results := []MonsterAttackOutcome{}
	now := time.Now().UnixMilli()

	for _, monster := range state.Monsters {
		result, didAttack := processSingleMonsterAttack(state, monster, now, registry, rolls)
		if didAttack {
			results = append(results, result)
		}
	}

	return results
}

func processSingleMonsterAttack(
	state *world.State,
	monster *world.RuntimeMonster,
	now int64,
	registry *content.Registry,
	rolls RollSource,
) (MonsterAttackOutcome, bool) {
	if monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
		return MonsterAttackOutcome{}, false
	}
	monsterFinalStats := CalculateMonsterFinalBattleStats(monster.MonsterType)

	target, distance, found := findNearestAttackablePlayer(
		monster,
		state.PlayerCandidatesLocked(
			monster.ZoneID,
			monster.Position,
			monsterFinalStats.AttackRange,
		),
		monsterFinalStats.AttackRange,
	)
	if !found {
		return MonsterAttackOutcome{}, false
	}

	if distance > monsterFinalStats.AttackRange {
		return MonsterAttackOutcome{}, false
	}

	attackIntervalMs := int64(monsterFinalStats.AttackInterval * 1000)
	if monster.LastAttackUnix > 0 && now-monster.LastAttackUnix < attackIntervalMs {
		return MonsterAttackOutcome{}, false
	}

	monster.LastAttackUnix = now

	playerFinalStats := world.PlayerFinalBattleStats(target, registry.Items(), now)
	defensiveResult := rollDefensiveResult(playerFinalStats, rolls)

	var skillLevelChange *character.SkillLevelChange
	if defensiveResult.Dodged {
		durableChanged := character.HasLearnedSkill(&target.Stats.Skills, content.SkillIDDodging)
		if durableChanged || len(target.Quests) > 0 {
			state.EnsurePlayerPersistenceRevisionAvailableLocked(target)
		}
		skillLevelChange = character.AwardDodgingXP(&target.Stats.Skills)
		attackResult := protocol.MonsterAttackResultPayload{
			MonsterID:       monster.MonsterID,
			PlayerID:        target.PlayerID,
			MonsterPosition: monster.Position,
			PlayerPosition:  target.Position,
			Outcome:         combatOutcome(true, false, false, 0),
			Damage:          0,
		}
		outcome := withMonsterQuestFact(MonsterAttackOutcome{
			MutationTimeUnix: now,
			ZoneID:           monster.ZoneID,
			AttackResult:     attackResult,
			SkillLevelChange: skillLevelChange,
		}, target, registry, questflow.ActionFactSuccessfulDodge)
		if durableChanged || len(outcome.QuestApplications) > 0 {
			state.AdvancePlayerPersistenceRevisionLocked(target)
		}
		outcome.PrivateRefresh = durableChanged || len(outcome.QuestApplications) > 0
		return outcome, true
	}
	if defensiveResult.Blocked {
		durableChanged := character.HasLearnedSkill(&target.Stats.Skills, content.SkillIDBlocking)
		if durableChanged || len(target.Quests) > 0 {
			state.EnsurePlayerPersistenceRevisionAvailableLocked(target)
		}
		skillLevelChange = character.AwardBlockingXP(&target.Stats.Skills)
		attackResult := protocol.MonsterAttackResultPayload{
			MonsterID:       monster.MonsterID,
			PlayerID:        target.PlayerID,
			MonsterPosition: monster.Position,
			PlayerPosition:  target.Position,
			Outcome:         combatOutcome(false, true, false, 0),
			Damage:          0,
		}
		outcome := withMonsterQuestFact(MonsterAttackOutcome{
			MutationTimeUnix: now,
			ZoneID:           monster.ZoneID,
			AttackResult:     attackResult,
			SkillLevelChange: skillLevelChange,
		}, target, registry, questflow.ActionFactSuccessfulBlock)
		if durableChanged || len(outcome.QuestApplications) > 0 {
			state.AdvancePlayerPersistenceRevisionLocked(target)
		}
		outcome.PrivateRefresh = durableChanged || len(outcome.QuestApplications) > 0
		return outcome, true
	}

	damage := calculateRolledDamage(monsterFinalStats.AttackPower, playerFinalStats, rolls)
	if damage > 0 ||
		character.HasLearnedSkill(&target.Stats.Skills, content.SkillIDShield) ||
		len(target.Quests) > 0 {
		state.EnsurePlayerPersistenceRevisionAvailableLocked(target)
	}
	if damage > 0 {
		state.EnsureEntityRevisionAvailableLocked()
	}
	wasAlive := target.CurrentHP > 0
	target.CurrentHP -= damage

	if target.CurrentHP < 0 {
		target.CurrentHP = 0
	}
	skillLevelChange = character.AwardShieldXP(&target.Stats.Skills)

	killed := target.CurrentHP <= 0
	attackResult := protocol.MonsterAttackResultPayload{
		MonsterID:       monster.MonsterID,
		PlayerID:        target.PlayerID,
		MonsterPosition: monster.Position,
		PlayerPosition:  target.Position,
		Outcome:         combatOutcome(false, false, killed, damage),
		Damage:          damage,
	}

	outcome := withMonsterQuestFact(
		MonsterAttackOutcome{
			MutationTimeUnix: now,
			ZoneID:           monster.ZoneID,
			AttackResult:     attackResult,
			SkillLevelChange: skillLevelChange,
		},
		target,
		registry,
		questflow.ActionFactIncomingHit,
	)
	if damage > 0 ||
		character.HasLearnedSkill(&target.Stats.Skills, content.SkillIDShield) ||
		len(outcome.QuestApplications) > 0 {
		state.AdvancePlayerPersistenceRevisionLocked(target)
	}
	if damage > 0 {
		outcome.Version = state.CommitEntityMutationLocked(
			time.UnixMilli(now),
			world.EntityMutationSet{
				Players: []*world.RuntimePlayer{target},
			},
		)
		outcome.Players = append(outcome.Players, PlayerPublication{
			Facts: world.PlayerRealtimeFactsAt(
				*target,
				registry.Items(),
				target.ReplicationVersion.ChangedAtUnix,
			),
			PublishToSelf:   true,
			PublishToPublic: wasAlive != (target.CurrentHP > 0),
		})
	}
	outcome.PrivateRefresh = damage > 0 ||
		character.HasLearnedSkill(&target.Stats.Skills, content.SkillIDShield) ||
		len(outcome.QuestApplications) > 0
	return outcome, true
}

func withMonsterQuestFact(
	outcome MonsterAttackOutcome,
	target *world.RuntimePlayer,
	registry *content.Registry,
	factType questflow.ActionFactType,
) MonsterAttackOutcome {
	if len(target.Quests) == 0 {
		return outcome
	}
	candidate, applications, err := questflow.ApplyActionFacts(
		registry,
		target.Quests,
		[]questflow.ActionFact{{Type: factType}},
	)
	if err != nil {
		outcome.QuestProgressionError = err
		return outcome
	}
	target.Quests = candidate
	outcome.QuestApplications = applications
	return outcome
}

func findNearestAttackablePlayer(
	monster *world.RuntimeMonster,
	players map[string]*world.RuntimePlayer,
	attackRange float64,
) (*world.RuntimePlayer, float64, bool) {
	var nearestPlayer *world.RuntimePlayer
	nearestDistance := attackRange

	for _, player := range players {
		if player.CurrentHP <= 0 {
			continue
		}

		if player.ZoneID != monster.ZoneID {
			continue
		}

		distance := world.DistanceBetween(monster.Position, player.Position)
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

func CalculateMonsterFinalBattleStats(monsterType string) character.FinalBattleStats {
	monster, ok := content.GetMonsterStats(monsterType)
	if !ok {
		return character.FinalBattleStats{}
	}

	return character.FinalBattleStats{
		MaxHP:          monster.MaxHP,
		MaxMana:        0,
		AttackPower:    float64(monster.AttackPower),
		Defense:        float64(monster.Defense),
		DodgeChance:    monster.DodgeChance,
		BlockChance:    monster.BlockChance,
		AttackInterval: monster.AttackInterval,
		AttackRange:    monster.AttackRange,
		MovementSpeed:  monster.MovementSpeed,
	}
}
