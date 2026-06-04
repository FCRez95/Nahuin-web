package combat

import (
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

type MonsterAttackOutcome struct {
	AttackResult   protocol.MonsterAttackResultPayload
	SkillLeveledUp bool
}

func ProcessMonsterAttacks(state *world.State) []MonsterAttackOutcome {
	state.Lock()
	defer state.Unlock()

	results := []MonsterAttackOutcome{}
	now := time.Now().UnixMilli()

	for _, monster := range state.Monsters {
		result, didAttack := processSingleMonsterAttack(monster, state.Players, now)
		if didAttack {
			results = append(results, result)
		}
	}

	return results
}

func processSingleMonsterAttack(
	monster *world.RuntimeMonster,
	players map[string]*world.RuntimePlayer,
	now int64,
) (MonsterAttackOutcome, bool) {
	if monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
		return MonsterAttackOutcome{}, false
	}
	monsterFinalStats := CalculateMonsterFinalBattleStats(monster.MonsterType)

	target, distance, found := findNearestAttackablePlayer(monster, players, monsterFinalStats.AttackRange)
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

	playerFinalStats := character.CalculatePlayerFinalBattleStats(
		target.Stats,
		target.CharacterLevel,
		target.Equipment,
		content.HasShieldEquipped(target.Equipment),
	)
	defensiveResult := rollDefensiveResult(playerFinalStats)

	skillLeveledUp := false
	if defensiveResult.Dodged {
		skillLeveledUp = character.AwardDodgingXP(&target.Stats.Skills)
		attackResult := protocol.MonsterAttackResultPayload{
			MonsterID:       monster.MonsterID,
			PlayerID:        target.PlayerID,
			Damage:          0,
			PlayerCurrentHP: target.CurrentHP,
			PlayerMaxHP:     target.Stats.MaxHP,
			Killed:          false,
			Dodged:          defensiveResult.Dodged,
			Blocked:         defensiveResult.Blocked,
		}
		return MonsterAttackOutcome{
			AttackResult:   attackResult,
			SkillLeveledUp: skillLeveledUp,
		}, true
	}
	if defensiveResult.Blocked {
		skillLeveledUp = character.AwardBlockingXP(&target.Stats.Skills)
		attackResult := protocol.MonsterAttackResultPayload{
			MonsterID:       monster.MonsterID,
			PlayerID:        target.PlayerID,
			Damage:          0,
			PlayerCurrentHP: target.CurrentHP,
			PlayerMaxHP:     target.Stats.MaxHP,
			Killed:          false,
			Dodged:          defensiveResult.Dodged,
			Blocked:         defensiveResult.Blocked,
		}
		return MonsterAttackOutcome{
			AttackResult:   attackResult,
			SkillLeveledUp: skillLeveledUp,
		}, true
	}

	damage := calculateRolledDamage(monsterFinalStats, playerFinalStats)
	target.CurrentHP -= damage

	if target.CurrentHP < 0 {
		target.CurrentHP = 0
	}
	skillLeveledUp = character.AwardShieldXP(&target.Stats.Skills)

	attackResult := protocol.MonsterAttackResultPayload{
		MonsterID:       monster.MonsterID,
		PlayerID:        target.PlayerID,
		Damage:          damage,
		PlayerCurrentHP: target.CurrentHP,
		PlayerMaxHP:     target.Stats.MaxHP,
		Killed:          target.CurrentHP <= 0,
		Dodged:          false,
		Blocked:         false,
	}

	return MonsterAttackOutcome{
		AttackResult:   attackResult,
		SkillLeveledUp: skillLeveledUp,
	}, true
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

		distance := world.DistanceBetween(monster.Position, player.Position)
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
