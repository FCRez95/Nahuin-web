package combat

import (
	"log"
	"math/rand"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/questflow"
	"nahuin/server/internal/world"
)

const (
	minDamageMultiplier = 0.8
	maxDamageMultiplier = 1.2
	minimumDamage       = 0
)

type defensiveRollResult struct {
	Dodged  bool
	Blocked bool
}

type RollSource interface {
	Float64() float64
}

type randomRollSource struct{}

func (randomRollSource) Float64() float64 {
	return rand.Float64()
}

type PlayerAttackOutcome struct {
	Version               world.EntityVersion
	MutationTimeUnix      int64
	ZoneID                string
	AttackResult          protocol.AttackResultPayload
	Players               []PlayerPublication
	Monsters              []world.RuntimeMonster
	Loot                  []world.LootContainer
	PrivateRefresh        bool
	CharacterLeveledUp    bool
	SkillLevelChange      *character.SkillLevelChange
	QuestApplications     []questflow.EventApplication
	QuestProgressionError error
}

func rollDefensiveResult(targetStats character.FinalBattleStats, rolls RollSource) defensiveRollResult {
	if rolls.Float64() < targetStats.DodgeChance {
		return defensiveRollResult{
			Dodged: true,
		}
	}

	if rolls.Float64() < targetStats.BlockChance {
		return defensiveRollResult{
			Blocked: true,
		}
	}

	return defensiveRollResult{}
}

func calculateRolledDamage(
	attackerStats character.FinalBattleStats,
	targetStats character.FinalBattleStats,
	rolls RollSource,
) int {
	rawDamageRange := attackerStats.AttackPower * (maxDamageMultiplier - minDamageMultiplier)
	rawDamage := attackerStats.AttackPower*minDamageMultiplier + rolls.Float64()*rawDamageRange

	finalDamage := int(rawDamage - targetStats.Defense)
	if finalDamage < minimumDamage {
		return minimumDamage
	}

	return finalDamage
}

func processPlayerAttackLocked(
	state *world.State,
	player *world.RuntimePlayer,
	monster *world.RuntimeMonster,
	registry *content.Registry,
	rolls RollSource,
) (PlayerAttackOutcome, bool) {
	if player == nil || monster == nil {
		return PlayerAttackOutcome{}, false
	}

	if player.CurrentHP <= 0 {
		return PlayerAttackOutcome{}, false
	}

	if monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
		player.SelectedTargetID = ""
		return PlayerAttackOutcome{}, false
	}

	if monster.ZoneID != player.ZoneID {
		player.SelectedTargetID = ""
		return PlayerAttackOutcome{}, false
	}

	now := time.Now().UnixMilli()
	playerFinalStats := world.PlayerFinalBattleStats(player, registry.Items(), now)
	monsterFinalStats := CalculateMonsterFinalBattleStats(monster.MonsterType)

	attackIntervalMs := int64(playerFinalStats.AttackInterval * 1000)

	if player.LastAttackUnix > 0 && now-player.LastAttackUnix < attackIntervalMs {
		return PlayerAttackOutcome{}, false
	}

	distance := world.DistanceBetween(player.Position, monster.Position)
	if distance > playerFinalStats.AttackRange {
		return PlayerAttackOutcome{}, false
	}

	defensiveResult := rollDefensiveResult(monsterFinalStats, rolls)

	if defensiveResult.Dodged || defensiveResult.Blocked {
		player.LastAttackUnix = now

		attackResult := protocol.AttackResultPayload{
			AttackerID:       player.PlayerID,
			TargetID:         monster.MonsterID,
			AttackerPosition: player.Position,
			TargetPosition:   monster.Position,
			Outcome:          combatOutcome(defensiveResult.Dodged, defensiveResult.Blocked, false, 0),
			Damage:           0,
		}

		return PlayerAttackOutcome{
			MutationTimeUnix: now,
			ZoneID:           player.ZoneID,
			AttackResult:     attackResult,
		}, true
	}

	damage := calculateRolledDamage(playerFinalStats, monsterFinalStats, rolls)
	if damage > 0 {
		state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		state.EnsureEntityRevisionAvailableLocked()
	}
	monster.CurrentHP -= damage

	playerDurableChanged := false
	var skillLevelChange *character.SkillLevelChange
	weaponSkillID := content.SkillID("")
	weaponSkillMapped := false
	if damage > 0 {
		weaponSkillType := content.WeaponSkillUnarmedCombat
		mainHandWeapon, hasMainHandWeapon := registry.Items().GetMainHandWeapon(player.Equipment)
		if hasMainHandWeapon {
			weaponSkillType = mainHandWeapon.Equipment.WeaponSkillType
		}
		weaponSkillID, weaponSkillMapped = content.SkillIDForWeaponSkill(weaponSkillType)
		if !hasMainHandWeapon && weaponSkillMapped && weaponSkillID == content.SkillIDUnarmedCombat {
			award, err := character.LearnAndAwardUnarmedHitXP(&player.Stats.Skills)
			if err != nil {
				return PlayerAttackOutcome{}, false
			}
			skillLevelChange = award.LevelChange
			playerDurableChanged = true
		} else if hasMainHandWeapon && weaponSkillMapped {
			playerDurableChanged = character.HasLearnedSkill(&player.Stats.Skills, weaponSkillID)
			skillLevelChange = awardPlayerWeaponSkillXP(player, weaponSkillType)
		}
	}

	characterLeveledUp := false
	var createdLootContainer *world.LootContainer
	if monster.CurrentHP <= 0 {
		monster.CurrentHP = 0
		monster.State = "dead"
		player.SelectedTargetID = ""

		xpReward := monster.Stats.ExperienceReward
		characterLeveledUp = character.AwardCharacterXP(&player.CharacterLevel, xpReward)
		playerDurableChanged = playerDurableChanged || xpReward > 0

		createdLootContainer = createLootContainerForMonsterLocked(state, player, monster, registry.Items())
	}

	player.LastAttackUnix = now

	var questApplications []questflow.EventApplication
	var questProgressionError error
	if damage > 0 && weaponSkillMapped && len(player.Quests) > 0 {
		facts := []questflow.ActionFact{{
			Type: questflow.ActionFactWeaponHit, WeaponSkillID: weaponSkillID,
		}}
		if monster.State == world.MonsterStateDead {
			facts = append(facts, questflow.ActionFact{
				Type: questflow.ActionFactMonsterKill, WeaponSkillID: weaponSkillID,
			})
		}
		candidate, applications, err := questflow.ApplyActionFacts(registry, player.Quests, facts)
		if err != nil {
			questProgressionError = err
		} else {
			player.Quests = candidate
			questApplications = applications
			playerDurableChanged = playerDurableChanged || len(applications) > 0
		}
	}
	if playerDurableChanged {
		state.AdvancePlayerPersistenceRevisionLocked(player)
	}

	var version world.EntityVersion
	if damage > 0 {
		mutation := world.EntityMutationSet{
			Monsters: []*world.RuntimeMonster{monster},
		}
		if characterLeveledUp {
			mutation.Players = append(mutation.Players, player)
		}
		if createdLootContainer != nil {
			mutation.LootContainers = append(
				mutation.LootContainers,
				createdLootContainer,
			)
		}
		version = state.CommitEntityMutationLocked(time.UnixMilli(now), mutation)
	}

	killed := monster.State == world.MonsterStateDead
	attackResult := protocol.AttackResultPayload{
		AttackerID:       player.PlayerID,
		TargetID:         monster.MonsterID,
		AttackerPosition: player.Position,
		TargetPosition:   monster.Position,
		Outcome:          combatOutcome(false, false, killed, damage),
		Damage:           damage,
	}

	outcome := PlayerAttackOutcome{
		Version:               version,
		MutationTimeUnix:      now,
		ZoneID:                player.ZoneID,
		AttackResult:          attackResult,
		SkillLevelChange:      skillLevelChange,
		QuestApplications:     questApplications,
		QuestProgressionError: questProgressionError,
		PrivateRefresh:        playerDurableChanged,
		CharacterLeveledUp:    characterLeveledUp,
	}
	if damage > 0 {
		outcome.Monsters = append(outcome.Monsters, world.DetachRuntimeMonster(monster))
	}
	if characterLeveledUp {
		outcome.Players = append(outcome.Players, PlayerPublication{
			Facts: world.PlayerRealtimeFactsAt(
				*player,
				registry.Items(),
				player.ReplicationVersion.ChangedAtUnix,
			),
			PublishToSelf:   true,
			PublishToPublic: true,
		})
	}
	if createdLootContainer != nil {
		outcome.Loot = append(outcome.Loot, world.DetachLootContainer(createdLootContainer))
	}
	return outcome, true
}

func createLootContainerForMonsterLocked(
	state *world.State,
	player *world.RuntimePlayer,
	monster *world.RuntimeMonster,
	items *content.ItemRegistry,
) *world.LootContainer {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rolls := world.RollLoot(monster.MonsterType, rng)

	if len(rolls) == 0 {
		return nil
	}

	containerID := state.NextLootContainerID(monster.MonsterID)

	container := world.NewLootContainer(
		containerID,
		player.ZoneID,
		monster.MonsterID,
		monster.Position,
		rolls,
		items,
	)

	if container == nil || container.IsEmpty() {
		return nil
	}

	state.LootContainers[container.ContainerID] = container
	log.Printf(
		"created loot container %s from monster %s with %d item(s)",
		container.ContainerID,
		monster.MonsterID,
		len(container.Items),
	)
	return container
}

func ProcessPlayerAutoAttacks(state *world.State, registry *content.Registry) []PlayerAttackOutcome {
	return processPlayerAutoAttacksWithRolls(state, registry, randomRollSource{})
}

func processPlayerAutoAttacksWithRolls(
	state *world.State,
	registry *content.Registry,
	rolls RollSource,
) []PlayerAttackOutcome {
	state.Lock()
	defer state.Unlock()

	outcomes := []PlayerAttackOutcome{}

	for _, player := range state.Players {
		if player == nil {
			continue
		}

		if player.SelectedTargetID == "" {
			continue
		}

		monster, monsterExists := state.Monsters[player.SelectedTargetID]
		if !monsterExists {
			player.SelectedTargetID = ""
			continue
		}

		outcome, attacked := processPlayerAttackLocked(state, player, monster, registry, rolls)
		if !attacked {
			continue
		}

		outcomes = append(outcomes, outcome)
	}

	return outcomes
}
