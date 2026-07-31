package combat

import (
	"math/rand"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

type SpellCastOutcome struct {
	Version           world.EntityVersion
	MutationTimeUnix  int64
	ZoneID            string
	PlayerID          string
	SpellID           string
	NextSpellCastUnix int64
	Presentations     []protocol.SpellResultPayload
	Players           []PlayerPublication
	Monsters          []world.RuntimeMonster
	Loot              []world.LootContainer
	PrivateRefresh    bool

	CharacterLeveledUp bool
	SkillLevelChange   *character.SkillLevelChange
}

func ProcessPreparedSpellCast(
	state *world.State,
	registry *content.Registry,
	playerID string,
) (SpellCastOutcome, bool) {
	if registry == nil {
		return SpellCastOutcome{}, false
	}
	items := registry.Items()
	state.Lock()
	defer state.Unlock()

	player, ok := state.Players[playerID]
	if !ok || player == nil || player.CurrentHP <= 0 {
		return SpellCastOutcome{}, false
	}

	if player.PreparedSpell == nil {
		return SpellCastOutcome{}, false
	}

	spell := player.PreparedSpell

	now := time.Now().UnixMilli()
	if player.NextSpellCastUnix > 0 && now < player.NextSpellCastUnix {
		return SpellCastOutcome{}, false
	}

	if spell.TemplateID == magic.SpellTemplateHeal {
		if player.CurrentHP < playerMaxHP(player, items) {
			state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
			state.EnsureEntityRevisionAvailableLocked()
		}
		outcome := processPreparedHealSpellCastLocked(state, player, spell, now, items)
		if outcome.PrivateRefresh {
			state.AdvancePlayerPersistenceRevisionLocked(player)
		}
		return outcome, true
	}

	if spell.TemplateID == magic.SpellTemplateBuff {
		if spell.BuffEffect != nil &&
			character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic) {
			state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		}
		if spell.BuffEffect != nil {
			state.EnsureEntityRevisionAvailableLocked()
		}
		outcome := processPreparedBuffSpellCastLocked(state, player, spell, now, items)
		if spell.BuffEffect != nil &&
			character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic) {
			state.AdvancePlayerPersistenceRevisionLocked(player)
		}
		return outcome, true
	}

	if player.SelectedTargetID == "" {
		return SpellCastOutcome{}, false
	}

	monster, ok := state.Monsters[player.SelectedTargetID]
	if !ok || monster == nil {
		player.SelectedTargetID = ""
		return SpellCastOutcome{}, false
	}

	if monster.CurrentHP <= 0 || monster.State == world.MonsterStateDead {
		player.SelectedTargetID = ""
		return SpellCastOutcome{}, false
	}

	if monster.ZoneID != player.ZoneID {
		player.SelectedTargetID = ""
		return SpellCastOutcome{}, false
	}

	distance := world.DistanceBetween(player.Position, monster.Position)
	if distance > spell.Range {
		return SpellCastOutcome{}, false
	}

	damage := rollSpellDamage(spell.DamageMin, spell.DamageMax)
	damage = applyPreparedSpellElementalDamageModifier(damage, spell, monster)
	if damage > 0 || spell.ElementalEffect != nil {
		state.EnsureEntityRevisionAvailableLocked()
	}
	nextSpellCastUnix := now + int64(spell.CooldownSeconds*1000)
	if (damage > 0 && character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic)) ||
		(monster.CurrentHP-damage <= 0 && monster.Stats.ExperienceReward > 0) {
		state.EnsurePlayerPersistenceRevisionAvailableLocked(player)
	}

	player.NextSpellCastUnix = nextSpellCastUnix
	player.PreparedSpell = nil

	monster.CurrentHP -= damage
	monsterStateChanged := false

	if monster.CurrentHP > 0 {
		monsterStateChanged = applyPreparedSpellElementalEffect(state, player, monster, spell, now)
	}

	var skillLevelChange *character.SkillLevelChange
	if damage > 0 {
		skillLevelChange = awardMagicSkillXP(player)
	}

	characterLeveledUp := false
	var createdLootContainer *world.LootContainer

	if monster.CurrentHP <= 0 {
		monster.CurrentHP = 0
		monster.State = world.MonsterStateDead
		player.SelectedTargetID = ""

		xpReward := monster.Stats.ExperienceReward
		characterLeveledUp = character.AwardCharacterXP(&player.CharacterLevel, xpReward)

		createdLootContainer = createLootContainerForMonsterLocked(
			state,
			player,
			monster,
			registry,
		)
	}
	if (damage > 0 && character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic)) ||
		(monster.State == world.MonsterStateDead && monster.Stats.ExperienceReward > 0) {
		state.AdvancePlayerPersistenceRevisionLocked(player)
	}

	var version world.EntityVersion
	if damage > 0 || monsterStateChanged || monster.State == world.MonsterStateDead {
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
	presentation := protocol.SpellResultPayload{
		EventKind:      "damage",
		SourceID:       player.PlayerID,
		SourceKind:     "player",
		TargetID:       monster.MonsterID,
		TargetKind:     "monster",
		SourcePosition: player.Position,
		TargetPosition: monster.Position,
		SpellID:        spell.SpellID,
		DisplayName:    spell.DisplayName,
		ElementMarkID:  preparedSpellElementID(spell),
		Amount:         damage,
		Killed:         killed,
	}
	presentations := []protocol.SpellResultPayload{presentation}
	if monsterStateChanged && spell.ElementalEffect != nil {
		presentations = append(presentations, protocol.SpellResultPayload{
			EventKind:      "effect_applied",
			SourceID:       player.PlayerID,
			SourceKind:     "player",
			TargetID:       monster.MonsterID,
			TargetKind:     "monster",
			SourcePosition: player.Position,
			TargetPosition: monster.Position,
			SpellID:        spell.SpellID,
			DisplayName:    spell.DisplayName,
			ElementMarkID:  preparedSpellElementID(spell),
			EffectType:     string(spell.ElementalEffect.EffectType),
			ExpiresAtUnix:  now + durationToMilliseconds(spell.ElementalEffect.DurationSeconds),
		})
	}

	outcome := SpellCastOutcome{
		Version:            version,
		MutationTimeUnix:   now,
		ZoneID:             player.ZoneID,
		PlayerID:           player.PlayerID,
		SpellID:            spell.SpellID,
		NextSpellCastUnix:  nextSpellCastUnix,
		Presentations:      presentations,
		CharacterLeveledUp: characterLeveledUp,
		SkillLevelChange:   skillLevelChange,
		PrivateRefresh: (damage > 0 &&
			character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDMagic)) ||
			(killed && monster.Stats.ExperienceReward > 0),
	}
	if damage > 0 || monsterStateChanged || killed {
		outcome.Monsters = append(outcome.Monsters, world.DetachRuntimeMonster(monster))
	}
	if characterLeveledUp {
		outcome.Players = append(outcome.Players, PlayerPublication{
			Facts: world.PlayerRealtimeFactsAt(
				*player,
				items,
				player.ReplicationVersion.ChangedAtUnix,
			),
			PublishToSelf:   true,
			PublishToPublic: true,
		})
	}
	if createdLootContainer != nil {
		detachedLoot := world.DetachLootContainer(createdLootContainer)
		outcome.Loot = append(outcome.Loot, detachedLoot)
	}
	return outcome, true
}

func processPreparedHealSpellCastLocked(
	state *world.State,
	player *world.RuntimePlayer,
	spell *magic.PreparedSpell,
	now int64,
	items *content.ItemRegistry,
) SpellCastOutcome {
	healing := rollSpellDamage(spell.HealingMin, spell.HealingMax)
	playerMaxHP := playerMaxHP(player, items)
	missingHP := playerMaxHP - player.CurrentHP
	if healing > missingHP {
		healing = missingHP
	}
	if healing < 0 {
		healing = 0
	}

	nextSpellCastUnix := now + int64(spell.CooldownSeconds*1000)

	player.CurrentHP += healing
	player.NextSpellCastUnix = nextSpellCastUnix
	player.PreparedSpell = nil

	var skillLevelChange *character.SkillLevelChange
	if healing > 0 {
		skillLevelChange = awardMagicSkillXP(player)
	}

	outcome := SpellCastOutcome{
		MutationTimeUnix:  now,
		ZoneID:            player.ZoneID,
		PlayerID:          player.PlayerID,
		SpellID:           spell.SpellID,
		NextSpellCastUnix: nextSpellCastUnix,
		Presentations: []protocol.SpellResultPayload{{
			EventKind:      "healing",
			SourceID:       player.PlayerID,
			SourceKind:     "player",
			TargetID:       player.PlayerID,
			TargetKind:     "player",
			SourcePosition: player.Position,
			TargetPosition: player.Position,
			SpellID:        spell.SpellID,
			DisplayName:    spell.DisplayName,
			ElementMarkID:  preparedSpellElementID(spell),
			Amount:         healing,
		}},
		SkillLevelChange: skillLevelChange,
		PrivateRefresh:   healing > 0,
	}
	if healing > 0 {
		outcome.Version = state.CommitEntityMutationLocked(
			time.UnixMilli(now),
			world.EntityMutationSet{
				Players: []*world.RuntimePlayer{player},
			},
		)
		outcome.Players = append(outcome.Players, PlayerPublication{
			Facts: world.PlayerRealtimeFactsAt(
				*player,
				items,
				player.ReplicationVersion.ChangedAtUnix,
			),
			PublishToSelf: true,
		})
	}
	return outcome
}

func processPreparedBuffSpellCastLocked(
	state *world.State,
	player *world.RuntimePlayer,
	spell *magic.PreparedSpell,
	now int64,
	items *content.ItemRegistry,
) SpellCastOutcome {
	nextSpellCastUnix := now + int64(spell.CooldownSeconds*1000)
	appliedBuff := false

	if spell.BuffEffect != nil {
		world.ApplyOrRefreshPlayerStatusEffect(player, world.PlayerStatusEffect{
			EffectType:           world.PlayerStatusEffectBuff,
			ElementMarkID:        preparedSpellElementID(spell),
			ExpiresAtUnix:        now + durationToMilliseconds(spell.BuffEffect.DurationSeconds),
			AttackSpeedPercent:   spell.BuffEffect.AttackSpeedPercent,
			MovementSpeedPercent: spell.BuffEffect.MovementSpeedPercent,
			DefensePercent:       spell.BuffEffect.DefensePercent,
			DodgeChancePercent:   spell.BuffEffect.DodgeChancePercent,
			BlockChancePercent:   spell.BuffEffect.BlockChancePercent,
		})
		appliedBuff = true
	}

	player.NextSpellCastUnix = nextSpellCastUnix
	player.PreparedSpell = nil

	var skillLevelChange *character.SkillLevelChange
	if appliedBuff {
		skillLevelChange = awardMagicSkillXP(player)
	}

	presentation := protocol.SpellResultPayload{
		EventKind:      "buff_applied",
		SourceID:       player.PlayerID,
		SourceKind:     "player",
		TargetID:       player.PlayerID,
		TargetKind:     "player",
		SourcePosition: player.Position,
		TargetPosition: player.Position,
		SpellID:        spell.SpellID,
		DisplayName:    spell.DisplayName,
		ElementMarkID:  preparedSpellElementID(spell),
		EffectType:     "buff",
	}
	if spell.BuffEffect != nil {
		presentation.ExpiresAtUnix = now + durationToMilliseconds(spell.BuffEffect.DurationSeconds)
	}
	outcome := SpellCastOutcome{
		MutationTimeUnix:  now,
		ZoneID:            player.ZoneID,
		PlayerID:          player.PlayerID,
		SpellID:           spell.SpellID,
		NextSpellCastUnix: nextSpellCastUnix,
		SkillLevelChange:  skillLevelChange,
		PrivateRefresh:    appliedBuff,
	}
	if appliedBuff {
		outcome.Version = state.CommitEntityMutationLocked(
			time.UnixMilli(now),
			world.EntityMutationSet{
				Players: []*world.RuntimePlayer{player},
			},
		)
		outcome.Presentations = append(outcome.Presentations, presentation)
		outcome.Players = append(outcome.Players, PlayerPublication{
			Facts: world.PlayerRealtimeFactsAt(
				*player,
				items,
				player.ReplicationVersion.ChangedAtUnix,
			),
			PublishToSelf: true,
		})
	}
	return outcome
}

func playerMaxHP(player *world.RuntimePlayer, items *content.ItemRegistry) int {
	if player == nil {
		return 0
	}

	finalStats := character.CalculatePlayerFinalBattleStats(
		player.Stats,
		player.CharacterLevel,
		player.Equipment,
		items,
	)
	return finalStats.MaxHP
}

func rollSpellDamage(minDamage int, maxDamage int) int {
	if maxDamage < minDamage {
		maxDamage = minDamage
	}

	if minDamage < 0 {
		minDamage = 0
	}

	if maxDamage == minDamage {
		return minDamage
	}

	return rand.Intn(maxDamage-minDamage+1) + minDamage
}
