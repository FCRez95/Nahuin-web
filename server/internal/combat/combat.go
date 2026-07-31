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
	SkillLevelChanges     []character.SkillLevelChange
	QuestApplications     []questflow.EventApplication
	QuestProgressionError error
}

type playerHandAttackSpec struct {
	Hand                content.EquipmentSlot
	Stats               character.FinalAttackStats
	WeaponSkillType     content.WeaponSkillType
	HasWeapon           bool
	DamageMultiplier    float64
	WeaponSkillXP       int
	AwardDualWieldingXP bool
	LastAttackUnix      *int64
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
	attackPower float64,
	targetStats character.FinalBattleStats,
	rolls RollSource,
) int {
	rawDamageRange := attackPower * (maxDamageMultiplier - minDamageMultiplier)
	rawDamage := attackPower*minDamageMultiplier + rolls.Float64()*rawDamageRange

	finalDamage := int(rawDamage - targetStats.Defense)
	if finalDamage < minimumDamage {
		return minimumDamage
	}

	return finalDamage
}

func processPlayerAttacksLocked(
	state *world.State,
	player *world.RuntimePlayer,
	monster *world.RuntimeMonster,
	registry *content.Registry,
	rolls RollSource,
) []PlayerAttackOutcome {
	if player == nil || monster == nil {
		return nil
	}

	if player.CurrentHP <= 0 {
		return nil
	}

	if monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
		player.SelectedTargetID = ""
		return nil
	}

	if monster.ZoneID != player.ZoneID {
		player.SelectedTargetID = ""
		return nil
	}

	now := time.Now().UnixMilli()
	playerFinalStats := world.PlayerFinalBattleStats(player, registry.Items(), now)
	monsterFinalStats := CalculateMonsterFinalBattleStats(monster.Stats)
	mainHandWeapon, hasMainHandWeapon := registry.Items().GetMainHandWeapon(player.Equipment)
	mainWeaponSkillType := content.WeaponSkillUnarmedCombat
	if hasMainHandWeapon {
		mainWeaponSkillType = mainHandWeapon.Equipment.WeaponSkillType
	}

	mainSpec := playerHandAttackSpec{
		Hand: content.EquipmentSlotMainHand,
		Stats: character.FinalAttackStats{
			AttackPower:    playerFinalStats.AttackPower,
			AttackInterval: playerFinalStats.AttackInterval,
			AttackRange:    playerFinalStats.AttackRange,
		},
		WeaponSkillType:  mainWeaponSkillType,
		HasWeapon:        hasMainHandWeapon,
		DamageMultiplier: 1,
		WeaponSkillXP:    5,
		LastAttackUnix:   &player.LastAttackUnix,
	}

	if playerFinalStats.OffHandAttack == nil ||
		playerFinalStats.DualWieldDamageMultiplier <= 0 {
		outcome, attacked := resolvePlayerHandAttackLocked(
			state,
			player,
			monster,
			registry,
			monsterFinalStats,
			mainSpec,
			now,
			rolls,
		)
		if !attacked {
			return nil
		}
		return []PlayerAttackOutcome{outcome}
	}

	mainSpec.DamageMultiplier = playerFinalStats.DualWieldDamageMultiplier
	mainSpec.WeaponSkillXP = 3
	mainSpec.AwardDualWieldingXP = true

	outcomes := make([]PlayerAttackOutcome, 0, 2)
	if outcome, attacked := resolvePlayerHandAttackLocked(
		state,
		player,
		monster,
		registry,
		monsterFinalStats,
		mainSpec,
		now,
		rolls,
	); attacked {
		outcomes = append(outcomes, outcome)
	}
	if monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
		return outcomes
	}

	offHandWeapon, hasOffHandWeapon := registry.Items().GetOffHandWeapon(player.Equipment)
	if !hasOffHandWeapon {
		return outcomes
	}
	offHandSpec := playerHandAttackSpec{
		Hand:                content.EquipmentSlotOffHand,
		Stats:               *playerFinalStats.OffHandAttack,
		WeaponSkillType:     offHandWeapon.Equipment.WeaponSkillType,
		HasWeapon:           true,
		DamageMultiplier:    playerFinalStats.DualWieldDamageMultiplier,
		WeaponSkillXP:       3,
		AwardDualWieldingXP: true,
		LastAttackUnix:      &player.LastOffHandAttackUnix,
	}
	if outcome, attacked := resolvePlayerHandAttackLocked(
		state,
		player,
		monster,
		registry,
		monsterFinalStats,
		offHandSpec,
		now,
		rolls,
	); attacked {
		outcomes = append(outcomes, outcome)
	}
	return outcomes
}

func resolvePlayerHandAttackLocked(
	state *world.State,
	player *world.RuntimePlayer,
	monster *world.RuntimeMonster,
	registry *content.Registry,
	monsterFinalStats character.FinalBattleStats,
	spec playerHandAttackSpec,
	now int64,
	rolls RollSource,
) (PlayerAttackOutcome, bool) {
	if spec.LastAttackUnix == nil {
		return PlayerAttackOutcome{}, false
	}
	attackIntervalMs := int64(spec.Stats.AttackInterval * 1000)
	if *spec.LastAttackUnix > 0 && now-*spec.LastAttackUnix < attackIntervalMs {
		return PlayerAttackOutcome{}, false
	}
	if world.DistanceBetween(player.Position, monster.Position) > spec.Stats.AttackRange {
		return PlayerAttackOutcome{}, false
	}

	*spec.LastAttackUnix = now
	defensiveResult := rollDefensiveResult(monsterFinalStats, rolls)
	if defensiveResult.Dodged || defensiveResult.Blocked {
		attackResult := protocol.AttackResultPayload{
			AttackerID:       player.PlayerID,
			TargetID:         monster.MonsterID,
			AttackerPosition: player.Position,
			TargetPosition:   monster.Position,
			Outcome:          combatOutcome(defensiveResult.Dodged, defensiveResult.Blocked, false, 0),
			Damage:           0,
			AttackHand:       spec.Hand,
		}

		return PlayerAttackOutcome{
			MutationTimeUnix: now,
			ZoneID:           player.ZoneID,
			AttackResult:     attackResult,
		}, true
	}

	normalDamage := calculateRolledDamage(spec.Stats.AttackPower, monsterFinalStats, rolls)
	damage := int(float64(normalDamage) * spec.DamageMultiplier)
	if damage > 0 {
		state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		state.EnsureEntityRevisionAvailableLocked()
	}
	monster.CurrentHP -= damage

	playerDurableChanged := false
	skillLevelChanges := make([]character.SkillLevelChange, 0, 2)
	weaponSkillID := content.SkillID("")
	weaponSkillID, weaponSkillMapped := content.SkillIDForWeaponSkill(spec.WeaponSkillType)
	if damage > 0 {
		if !spec.HasWeapon && weaponSkillMapped && weaponSkillID == content.SkillIDUnarmedCombat {
			award, err := character.LearnAndAwardUnarmedHitXP(&player.Stats.Skills)
			if err != nil {
				return PlayerAttackOutcome{}, false
			}
			playerDurableChanged = true
			if award.LevelChange != nil {
				skillLevelChanges = append(skillLevelChanges, *award.LevelChange)
			}
		} else if spec.HasWeapon && weaponSkillMapped {
			playerDurableChanged = character.HasLearnedSkill(&player.Stats.Skills, weaponSkillID)
			if change := character.AwardWeaponSkillXPAmount(
				&player.Stats.Skills,
				spec.WeaponSkillType,
				spec.WeaponSkillXP,
			); change != nil {
				skillLevelChanges = append(skillLevelChanges, *change)
			}
		}
		if spec.AwardDualWieldingXP {
			playerDurableChanged = true
			if change := character.AwardDualWieldingXP(&player.Stats.Skills); change != nil {
				skillLevelChanges = append(skillLevelChanges, *change)
			}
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

		createdLootContainer = createLootContainerForMonsterLocked(
			state,
			player,
			monster,
			registry,
		)
	}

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
		AttackHand:       spec.Hand,
	}

	outcome := PlayerAttackOutcome{
		Version:               version,
		MutationTimeUnix:      now,
		ZoneID:                player.ZoneID,
		AttackResult:          attackResult,
		SkillLevelChanges:     skillLevelChanges,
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
	registry *content.Registry,
) *world.LootContainer {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rolls := registry.MonsterLoot().Roll(monster.MonsterType, rng)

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
		registry.Items(),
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

		outcomes = append(
			outcomes,
			processPlayerAttacksLocked(state, player, monster, registry, rolls)...,
		)
	}

	return outcomes
}
