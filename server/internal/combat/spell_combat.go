package combat

import (
	"math/rand"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

type SpellCastOutcome struct {
	SpellResult          protocol.SpellResultPayload
	CharacterLeveledUp   bool
	SkillLeveledUp       bool
	CreatedLootContainer *world.LootContainer
	MonsterStateChanged  bool
}

func ProcessPreparedSpellCast(state *world.State, playerID string) (SpellCastOutcome, bool) {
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

	now := time.Now().UnixMilli()
	if player.NextSpellCastUnix > 0 && now < player.NextSpellCastUnix {
		return SpellCastOutcome{}, false
	}

	distance := world.DistanceBetween(player.Position, monster.Position)
	if distance > spell.Range {
		return SpellCastOutcome{}, false
	}

	damage := rollSpellDamage(spell.DamageMin, spell.DamageMax)
	damage = applyPreparedSpellElementalDamageModifier(damage, spell, monster)
	nextSpellCastUnix := now + int64(spell.CooldownSeconds*1000)

	player.NextSpellCastUnix = nextSpellCastUnix
	player.PreparedSpell = nil

	monster.CurrentHP -= damage
	monsterStateChanged := false

	if monster.CurrentHP > 0 {
		monsterStateChanged = applyPreparedSpellElementalEffect(state, player, monster, spell, now)
	}

	skillLeveledUp := false
	if damage > 0 {
		skillLeveledUp = character.AwardWeaponSkillXP(&player.Stats.Skills, content.WeaponSkillMagic)
	}

	characterLeveledUp := false
	var createdLootContainer *world.LootContainer

	if monster.CurrentHP <= 0 {
		monster.CurrentHP = 0
		monster.State = world.MonsterStateDead
		player.SelectedTargetID = ""

		xpReward := monster.Stats.ExperienceReward
		characterLeveledUp = character.AwardCharacterXP(&player.CharacterLevel, xpReward)

		createdLootContainer = createLootContainerForMonsterLocked(state, player, monster)
	}

	return SpellCastOutcome{
		SpellResult: protocol.SpellResultPayload{
			PlayerID:          player.PlayerID,
			SpellID:           spell.SpellID,
			DisplayName:       spell.DisplayName,
			TargetID:          monster.MonsterID,
			ElementMarkID:     preparedSpellElementID(spell),
			Damage:            damage,
			MonsterCurrentHP:  monster.CurrentHP,
			MonsterMaxHP:      monster.Stats.MaxHP,
			Killed:            monster.State == world.MonsterStateDead,
			NextSpellCastUnix: nextSpellCastUnix,
		},
		CharacterLeveledUp:   characterLeveledUp,
		SkillLeveledUp:       skillLeveledUp,
		CreatedLootContainer: createdLootContainer,
		MonsterStateChanged:  monsterStateChanged,
	}, true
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
