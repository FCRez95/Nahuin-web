package combat

import (
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

func TestProcessPreparedSpellCastConsumesPreparedSpellWithoutSpendingMana(t *testing.T) {
	state := world.NewState()
	stats := character.NewBasePlayerStats()
	stats.Skills.Magic = &character.Progress{
		Level: 1, CurrentExperience: 40,
		ExperienceToNext: character.ExperienceToNextSkillLevel(1),
	}
	player := &world.RuntimePlayer{
		PlayerID:         "player-1",
		Name:             "player-1",
		ZoneID:           "zone_1",
		Position:         world.Position{X: 1, Y: 1},
		CurrentHP:        100,
		CurrentMana:      3,
		Stats:            stats,
		SelectedTargetID: "monster-1",
		PreparedSpell: &magic.PreparedSpell{
			SpellID:         "fire_attack",
			DisplayName:     "Fire Attack",
			ManaCost:        10,
			Range:           10,
			CooldownSeconds: 2.5,
			DamageMin:       1,
			DamageMax:       1,
		},
	}
	state.AddOrUpdatePlayer(player)

	monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 1, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	state.Monsters[monster.MonsterID] = monster

	beforeCastUnix := time.Now().UnixMilli()
	outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
	if !casted {
		t.Fatal("expected spell to cast")
	}
	if len(outcome.Presentations) != 1 || outcome.Presentations[0].Amount != 1 {
		t.Fatalf("expected deterministic spell damage 1, got %+v", outcome.Presentations)
	}
	if !outcome.PrivateRefresh {
		t.Fatal("magic XP did not invalidate the private character summary")
	}
	if outcome.SkillLevelChange == nil ||
		outcome.SkillLevelChange.SkillID != content.SkillIDMagic ||
		outcome.SkillLevelChange.Level != 2 {
		t.Fatalf("expected identified Magic level change, got %+v", outcome.SkillLevelChange)
	}

	playerCopy, ok := state.PlayerCopy(player.PlayerID)
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.CurrentMana != 3 {
		t.Fatalf("expected mana to remain paid value 3, got %d", playerCopy.CurrentMana)
	}
	if playerCopy.PreparedSpell != nil {
		t.Fatalf("expected prepared spell to be cleared after cast, got %+v", playerCopy.PreparedSpell)
	}
	if playerCopy.NextSpellCastUnix <= beforeCastUnix {
		t.Fatalf("expected player spell cooldown to be set, got %d", playerCopy.NextSpellCastUnix)
	}
	if outcome.NextSpellCastUnix != playerCopy.NextSpellCastUnix {
		t.Fatalf("expected private outcome to report next cast time %d, got %d",
			playerCopy.NextSpellCastUnix,
			outcome.NextSpellCastUnix,
		)
	}
}

func TestProcessPreparedSpellCastRejectsPlayerSpellCooldownWithoutConsumingSpell(t *testing.T) {
	state := world.NewState()
	player := &world.RuntimePlayer{
		PlayerID:          "player-1",
		Name:              "player-1",
		ZoneID:            "zone_1",
		Position:          world.Position{X: 1, Y: 1},
		CurrentHP:         100,
		SelectedTargetID:  "monster-1",
		NextSpellCastUnix: time.Now().UnixMilli() + 2000,
		PreparedSpell: &magic.PreparedSpell{
			SpellID:         "water_attack",
			DisplayName:     "Water Attack",
			Range:           10,
			CooldownSeconds: 2.5,
			DamageMin:       1,
			DamageMax:       1,
		},
	}
	state.AddOrUpdatePlayer(player)

	monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 1, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	state.Monsters[monster.MonsterID] = monster

	_, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
	if casted {
		t.Fatal("expected cast to be rejected during player spell cooldown")
	}

	playerCopy, ok := state.PlayerCopy(player.PlayerID)
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.PreparedSpell == nil {
		t.Fatal("expected prepared spell to remain mounted after cooldown rejection")
	}
	if monster.CurrentHP != monster.Stats.MaxHP {
		t.Fatalf("expected monster to remain undamaged, got hp=%d", monster.CurrentHP)
	}
}

func TestProcessPreparedSpellCastAppliesSelfHealWithoutSelectedTarget(t *testing.T) {
	state := world.NewState()
	stats := character.NewDefaultPlayerStats()
	player := &world.RuntimePlayer{
		PlayerID:       "player-1",
		Name:           "player-1",
		ZoneID:         "zone_1",
		Position:       world.Position{X: 1, Y: 1},
		CharacterLevel: character.NewProgress(1, character.ExperienceToNextCharacterLevel(1)),
		Stats:          stats,
		CurrentHP:      80,
		PreparedSpell: &magic.PreparedSpell{
			SpellID:         "water_heal",
			DisplayName:     "Water Heal",
			TemplateID:      magic.SpellTemplateHeal,
			Path:            magic.SpellPath{Element: magic.MarkWater, Specialization: magic.MarkHeal},
			ElementMarkID:   magic.MarkWater,
			AimType:         magic.AimTypeSelf,
			CooldownSeconds: 2.5,
			HealingMin:      10,
			HealingMax:      10,
		},
	}
	state.AddOrUpdatePlayer(player)

	beforeCastUnix := time.Now().UnixMilli()
	outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
	if !casted {
		t.Fatal("expected heal spell to cast")
	}
	if len(outcome.Presentations) != 1 || outcome.Presentations[0].Amount != 10 {
		t.Fatalf("expected heal amount 10, got %+v", outcome.Presentations)
	}
	if len(outcome.Players) != 1 ||
		outcome.Players[0].Facts.Player.CurrentHP != 90 ||
		outcome.Players[0].Facts.MaxHP != stats.MaxHP {
		t.Fatalf("expected exact healed self state, got %+v", outcome.Players)
	}
	if outcome.Presentations[0].ElementMarkID != string(magic.MarkWater) {
		t.Fatalf("expected water result element, got %q", outcome.Presentations[0].ElementMarkID)
	}

	playerCopy, ok := state.PlayerCopy(player.PlayerID)
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.CurrentHP != 90 {
		t.Fatalf("expected player hp 90, got %d", playerCopy.CurrentHP)
	}
	if playerCopy.PreparedSpell != nil {
		t.Fatalf("expected prepared spell to be cleared after heal, got %+v", playerCopy.PreparedSpell)
	}
	if playerCopy.NextSpellCastUnix <= beforeCastUnix {
		t.Fatalf("expected player spell cooldown to be set, got %d", playerCopy.NextSpellCastUnix)
	}
	if status, _ := state.PlayerPersistenceStatus(player.PlayerID); status.Revision != 1 {
		t.Fatalf("heal persistence revision = %d, want 1", status.Revision)
	}
}

func TestFullHealthHealChangesOnlyTransientSpellState(t *testing.T) {
	state := world.NewState()
	stats := character.NewDefaultPlayerStats()
	stats.Skills.Magic = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)
	player := &world.RuntimePlayer{
		PlayerID:       "full-health-healer",
		Name:           "full-health-healer",
		ZoneID:         "zone_1",
		CharacterLevel: character.NewProgress(1, character.ExperienceToNextCharacterLevel(1)),
		Stats:          stats,
		CurrentHP:      stats.MaxHP,
		PreparedSpell: &magic.PreparedSpell{
			SpellID:       "water_heal",
			DisplayName:   "Water Heal",
			TemplateID:    magic.SpellTemplateHeal,
			Path:          magic.SpellPath{Element: magic.MarkWater, Specialization: magic.MarkHeal},
			ElementMarkID: magic.MarkWater,
			AimType:       magic.AimTypeSelf,
			HealingMin:    10,
			HealingMax:    10,
		},
	}
	state.AddOrUpdatePlayer(player)

	outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
	if !casted || len(outcome.Presentations) != 1 ||
		outcome.Presentations[0].Amount != 0 {
		t.Fatalf("full-health cast = (%t, %+v)", casted, outcome.Presentations)
	}
	status, _ := state.PlayerPersistenceStatus(player.PlayerID)
	if status.Revision != 0 || status.Dirty {
		t.Fatalf("transient-only heal dirtied persistence: %+v", status)
	}
}

func TestProcessPreparedSpellCastAppliesSelfBuffWithoutSelectedTarget(t *testing.T) {
	state := world.NewState()
	stats := character.NewDefaultPlayerStats()
	player := &world.RuntimePlayer{
		PlayerID:       "player-1",
		Name:           "player-1",
		ZoneID:         "zone_1",
		Position:       world.Position{X: 1, Y: 1},
		CharacterLevel: character.NewProgress(1, character.ExperienceToNextCharacterLevel(1)),
		Stats:          stats,
		CurrentHP:      100,
		PreparedSpell: &magic.PreparedSpell{
			SpellID:         "fire_buff",
			DisplayName:     "Fire Buff",
			TemplateID:      magic.SpellTemplateBuff,
			Path:            magic.SpellPath{Element: magic.MarkFire, Specialization: magic.MarkBuff},
			ElementMarkID:   magic.MarkFire,
			AimType:         magic.AimTypeSelf,
			CooldownSeconds: 2.5,
			BuffEffect: &magic.PreparedSpellBuffEffect{
				DurationSeconds:      90,
				AttackSpeedPercent:   11.5,
				MovementSpeedPercent: 5.75,
			},
		},
	}
	state.AddOrUpdatePlayer(player)

	beforeCastUnix := time.Now().UnixMilli()
	outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
	if !casted {
		t.Fatal("expected buff spell to cast")
	}
	if len(outcome.Presentations) != 1 ||
		outcome.Presentations[0].EventKind != "buff_applied" ||
		outcome.Presentations[0].ExpiresAtUnix <= beforeCastUnix {
		t.Fatalf("expected state-free buff presentation, got %+v", outcome.Presentations)
	}
	if len(outcome.Players) != 1 ||
		len(outcome.Players[0].Facts.Player.ActiveEffects) != 1 {
		t.Fatalf("expected one active player effect, got %+v", outcome.Players)
	}
	if outcome.Players[0].Facts.Player.ActiveEffects[0].ElementMarkID != string(magic.MarkFire) {
		t.Fatalf("expected fire active effect, got %+v", outcome.Players[0].Facts.Player.ActiveEffects[0])
	}

	playerCopy, ok := state.PlayerCopy(player.PlayerID)
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.PreparedSpell != nil {
		t.Fatalf("expected prepared spell to be cleared after buff, got %+v", playerCopy.PreparedSpell)
	}
	if playerCopy.NextSpellCastUnix <= beforeCastUnix {
		t.Fatalf("expected player spell cooldown to be set, got %d", playerCopy.NextSpellCastUnix)
	}

	finalStats := world.PlayerFinalBattleStats(&playerCopy, combatTestItems(t), time.Now().UnixMilli())
	if finalStats.MovementSpeed <= stats.BaseMovementSpeed {
		t.Fatalf("expected movement speed buff, got %v", finalStats.MovementSpeed)
	}
	if finalStats.AttackInterval >= stats.BaseAttackInterval {
		t.Fatalf("expected attack interval reduction, got %v", finalStats.AttackInterval)
	}
}

func TestProcessPreparedSpellCastAppliesElementalDamageModifiers(t *testing.T) {
	tests := []struct {
		name                 string
		element              magic.MarkID
		elementalResistances []string
		elementalWeaknesses  []string
		expectedDamage       int
	}{
		{
			name:                 "resistance reduces matching element damage",
			element:              magic.MarkFire,
			elementalResistances: []string{"fire"},
			expectedDamage:       7,
		},
		{
			name:                "weakness increases matching element damage",
			element:             magic.MarkFire,
			elementalWeaknesses: []string{"fire"},
			expectedDamage:      13,
		},
		{
			name:                 "different element resistance does not modify damage",
			element:              magic.MarkFire,
			elementalResistances: []string{"water"},
			expectedDamage:       10,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := world.NewState()
			player := &world.RuntimePlayer{
				PlayerID:         "player-1",
				Name:             "player-1",
				ZoneID:           "zone_1",
				Position:         world.Position{X: 1, Y: 1},
				CurrentHP:        100,
				SelectedTargetID: "monster-1",
				PreparedSpell: &magic.PreparedSpell{
					SpellID:         "elemental_attack",
					DisplayName:     "Elemental Attack",
					Path:            magic.SpellPath{Element: test.element, Specialization: magic.MarkAttack},
					ElementMarkID:   test.element,
					Range:           10,
					CooldownSeconds: 2.5,
					DamageMin:       10,
					DamageMax:       10,
				},
			}
			state.AddOrUpdatePlayer(player)

			monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 1, Y: 1})
			if monster == nil {
				t.Fatal("expected monster")
			}
			monster.Stats.MaxHP = 100
			monster.CurrentHP = monster.Stats.MaxHP
			monster.Stats.ElementalResistances = test.elementalResistances
			monster.Stats.ElementalWeaknesses = test.elementalWeaknesses
			state.Monsters[monster.MonsterID] = monster

			outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
			if !casted {
				t.Fatal("expected spell to cast")
			}

			if len(outcome.Presentations) == 0 ||
				outcome.Presentations[0].Amount != test.expectedDamage {
				t.Fatalf("expected damage %d, got %+v", test.expectedDamage, outcome.Presentations)
			}
			if outcome.Presentations[0].ElementMarkID != string(test.element) {
				t.Fatalf("expected result element %q, got %q", test.element, outcome.Presentations[0].ElementMarkID)
			}
			if monster.CurrentHP != monster.Stats.MaxHP-test.expectedDamage {
				t.Fatalf("expected monster hp %d, got %d",
					monster.Stats.MaxHP-test.expectedDamage,
					monster.CurrentHP,
				)
			}
		})
	}
}

func TestProcessPreparedSpellCastAppliesElementalStatusEffects(t *testing.T) {
	tests := []struct {
		name               string
		spellID            string
		element            magic.MarkID
		effect             magic.PreparedSpellElementalEffect
		expectedStatusType world.MonsterStatusEffectType
	}{
		{
			name:    "fire applies weak burn",
			spellID: "fire_attack",
			element: magic.MarkFire,
			effect: magic.PreparedSpellElementalEffect{
				EffectType:      magic.ElementalRiderEffectWeakBurn,
				DurationSeconds: 5,
				DamagePerSecond: 1.5,
			},
			expectedStatusType: world.MonsterStatusEffectBurn,
		},
		{
			name:    "water applies weak slow",
			spellID: "water_attack",
			element: magic.MarkWater,
			effect: magic.PreparedSpellElementalEffect{
				EffectType:      magic.ElementalRiderEffectWeakSlow,
				DurationSeconds: 5,
				SlowPercent:     12.5,
			},
			expectedStatusType: world.MonsterStatusEffectSlow,
		},
		{
			name:    "earth applies weak root",
			spellID: "earth_attack",
			element: magic.MarkEarth,
			effect: magic.PreparedSpellElementalEffect{
				EffectType:      magic.ElementalRiderEffectWeakRoot,
				DurationSeconds: 1.25,
			},
			expectedStatusType: world.MonsterStatusEffectRoot,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			effect := test.effect
			state := world.NewState()
			player := &world.RuntimePlayer{
				PlayerID:         "player-1",
				Name:             "player-1",
				ZoneID:           "zone_1",
				Position:         world.Position{X: 1, Y: 1},
				CurrentHP:        100,
				SelectedTargetID: "monster-1",
				PreparedSpell: &magic.PreparedSpell{
					SpellID:         test.spellID,
					DisplayName:     test.spellID,
					Path:            magic.SpellPath{Element: test.element, Specialization: magic.MarkAttack},
					ElementMarkID:   test.element,
					Range:           10,
					CooldownSeconds: 2.5,
					DamageMin:       1,
					DamageMax:       1,
					ElementalEffect: &effect,
				},
			}
			state.AddOrUpdatePlayer(player)

			monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 2, Y: 1})
			if monster == nil {
				t.Fatal("expected monster")
			}
			state.Monsters[monster.MonsterID] = monster

			outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
			if !casted {
				t.Fatal("expected spell to cast")
			}
			if len(outcome.Monsters) != 1 || len(outcome.Presentations) != 2 {
				t.Fatalf("expected monster state and effect presentation, got %+v", outcome)
			}
			if len(monster.ActiveEffects) != 1 {
				t.Fatalf("expected one active effect, got %+v", monster.ActiveEffects)
			}
			if monster.ActiveEffects[0].EffectType != test.expectedStatusType {
				t.Fatalf("expected status %q, got %q", test.expectedStatusType, monster.ActiveEffects[0].EffectType)
			}
			if monster.ActiveEffects[0].ElementMarkID != string(test.element) {
				t.Fatalf("expected status element %q, got %q", test.element, monster.ActiveEffects[0].ElementMarkID)
			}
		})
	}
}

func TestProcessPreparedSpellCastAppliesAirPushImmediately(t *testing.T) {
	state := world.NewState()
	gameplayMap, err := world.NewGameplayMap(world.GameplayMap{
		ZoneID: "zone_1",
		Width:  10,
		Height: 10,
		Tiles: []world.MapTile{
			{X: 3, Y: 1, TileID: "grass", Walkable: true},
			{X: 4, Y: 1, TileID: "grass", Walkable: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetGameplayMaps(map[string]*world.GameplayMap{
		gameplayMap.ZoneID: gameplayMap,
	}); err != nil {
		t.Fatal(err)
	}
	player := &world.RuntimePlayer{
		PlayerID:         "player-1",
		Name:             "player-1",
		ZoneID:           "zone_1",
		Position:         world.Position{X: 1, Y: 1},
		CurrentHP:        100,
		SelectedTargetID: "monster-1",
		PreparedSpell: &magic.PreparedSpell{
			SpellID:         "air_attack",
			DisplayName:     "Air Attack",
			Range:           10,
			CooldownSeconds: 2.5,
			DamageMin:       1,
			DamageMax:       1,
			ElementalEffect: &magic.PreparedSpellElementalEffect{
				EffectType:        magic.ElementalRiderEffectWeakPush,
				PushDistanceTiles: 1.25,
			},
		},
	}
	state.AddOrUpdatePlayer(player)

	monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 2, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	state.Monsters[monster.MonsterID] = monster

	outcome, casted := ProcessPreparedSpellCast(state, combatTestRegistry(t), player.PlayerID)
	if !casted {
		t.Fatal("expected spell to cast")
	}
	if len(outcome.Monsters) != 1 {
		t.Fatalf("expected changed monster projection, got %+v", outcome.Monsters)
	}
	if monster.Position.X <= 2 {
		t.Fatalf("expected monster to be pushed away on x axis, got %+v", monster.Position)
	}
	if len(monster.ActiveEffects) != 0 {
		t.Fatalf("expected push to be immediate without status, got %+v", monster.ActiveEffects)
	}
}

func TestProcessMonsterStatusEffectsAppliesBurnDamageOverTime(t *testing.T) {
	state := world.NewState()
	stats := character.NewBasePlayerStats()
	stats.Skills.Magic = &character.Progress{
		Level: 1, CurrentExperience: 40,
		ExperienceToNext: character.ExperienceToNextSkillLevel(1),
	}
	player := &world.RuntimePlayer{
		PlayerID:  "player-1",
		Name:      "player-1",
		ZoneID:    "zone_1",
		CurrentHP: 100,
		Stats:     stats,
	}
	state.AddOrUpdatePlayer(player)

	now := time.Now().UnixMilli()
	monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 2, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	monster.ActiveEffects = []world.MonsterStatusEffect{{
		EffectType:      world.MonsterStatusEffectBurn,
		SourcePlayerID:  player.PlayerID,
		ExpiresAtUnix:   now,
		LastTickUnix:    now - 5000,
		DamagePerSecond: 1.5,
	}}
	state.Monsters[monster.MonsterID] = monster

	result := ProcessMonsterStatusEffects(state, combatTestRegistry(t))
	if len(result.Groups) != 1 {
		t.Fatalf("expected one changed-monster group, got %+v", result.Groups)
	}
	group := result.Groups[0]
	if len(group.Outcomes) != 1 || !group.Outcomes[0].PrivateRefresh ||
		group.Outcomes[0].SkillLevelChange == nil ||
		group.Outcomes[0].SkillLevelChange.SkillID != content.SkillIDMagic ||
		group.Outcomes[0].SkillLevelChange.Level != 2 {
		t.Fatalf("expected identified Magic level change, got %+v", group.Outcomes)
	}
	if monster.CurrentHP != monster.Stats.MaxHP-8 {
		t.Fatalf("expected burn to deal 8 damage, got hp=%d", monster.CurrentHP)
	}
	if len(group.Presentations) != 1 {
		t.Fatalf("expected one burn damage result, got %+v", group.Presentations)
	}
	if group.Presentations[0].SpellID != "weak_burn" {
		t.Fatalf("expected weak burn spell result, got %+v", group.Presentations[0])
	}
	if group.Presentations[0].Amount != 8 {
		t.Fatalf("expected burn result damage 8, got %+v", group.Presentations[0])
	}
	if len(monster.ActiveEffects) != 0 {
		t.Fatalf("expected expired burn to be removed, got %+v", monster.ActiveEffects)
	}
}

func TestProcessMonsterStatusEffectsAppliesElementalDamageModifiersToBurn(t *testing.T) {
	state := world.NewState()
	player := &world.RuntimePlayer{
		PlayerID:  "player-1",
		Name:      "player-1",
		ZoneID:    "zone_1",
		CurrentHP: 100,
	}
	state.AddOrUpdatePlayer(player)

	now := time.Now().UnixMilli()
	monster := world.CreateMonster("monster-1", testMonster(t, "slime"), world.Position{X: 2, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	monster.Stats.MaxHP = 100
	monster.CurrentHP = monster.Stats.MaxHP
	monster.Stats.ElementalWeaknesses = []string{"fire"}
	monster.ActiveEffects = []world.MonsterStatusEffect{{
		EffectType:      world.MonsterStatusEffectBurn,
		ElementMarkID:   string(magic.MarkFire),
		SourcePlayerID:  player.PlayerID,
		ExpiresAtUnix:   now,
		LastTickUnix:    now - 5000,
		DamagePerSecond: 1.5,
	}}
	state.Monsters[monster.MonsterID] = monster

	result := ProcessMonsterStatusEffects(state, combatTestRegistry(t))
	if len(result.Groups) != 1 {
		t.Fatalf("expected one changed-monster group, got %+v", result.Groups)
	}
	if monster.CurrentHP != 90 {
		t.Fatalf("expected fire weakness burn to deal 10 damage, got hp=%d", monster.CurrentHP)
	}
	group := result.Groups[0]
	if len(group.Presentations) != 1 {
		t.Fatalf("expected one burn damage result, got %+v", group.Presentations)
	}
	if group.Presentations[0].Amount != 10 {
		t.Fatalf("expected burn result damage 10, got %+v", group.Presentations[0])
	}
	if group.Presentations[0].ElementMarkID != string(magic.MarkFire) {
		t.Fatalf("expected burn result element %q, got %+v", magic.MarkFire, group.Presentations[0])
	}
}
