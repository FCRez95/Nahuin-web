package magic

import "testing"

func TestBuildPreparedSpellAllowsOwnedBoundTierOneAttack(t *testing.T) {
	result, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkAttack},
		ManaCharged: 5,
		MagicLevel:  1,
	}, NewBootstrapCharacterMagic())
	if err != nil {
		t.Fatalf("BuildPreparedSpell returned error: %v", err)
	}

	if result.PreparedSpell.SpellID != "fire_attack" {
		t.Fatalf("expected fire_attack spell id, got %q", result.PreparedSpell.SpellID)
	}
	if result.PreparedSpell.AimType != AimTypeSelectedTarget {
		t.Fatalf("expected selected target aim, got %q", result.PreparedSpell.AimType)
	}
	if result.PreparedSpell.TemplateID != SpellTemplateAttack {
		t.Fatalf("expected attack template, got %q", result.PreparedSpell.TemplateID)
	}
}

func TestBuildPreparedSpellAllowsOwnedBoundTierOneWaterHeal(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkWater}},
		Paths: []CharacterMagicPath{{
			ElementMarkID:        MarkWater,
			SpecializationMarkID: MarkHeal,
			Depth:                TierSpecialization,
		}},
	}

	result, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkWater, Specialization: MarkHeal},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err != nil {
		t.Fatalf("BuildPreparedSpell returned error: %v", err)
	}

	if result.PreparedSpell.SpellID != "water_heal" {
		t.Fatalf("expected water_heal spell id, got %q", result.PreparedSpell.SpellID)
	}
	if result.PreparedSpell.AimType != AimTypeSelf {
		t.Fatalf("expected self aim, got %q", result.PreparedSpell.AimType)
	}
	if result.PreparedSpell.TemplateID != SpellTemplateHeal {
		t.Fatalf("expected heal template, got %q", result.PreparedSpell.TemplateID)
	}
	if result.PreparedSpell.HealingMin != 6 || result.PreparedSpell.HealingMax != 9 {
		t.Fatalf("expected healing range 6-9, got %d-%d",
			result.PreparedSpell.HealingMin,
			result.PreparedSpell.HealingMax,
		)
	}
}

func TestBuildPreparedSpellAddsElementalBuffEffects(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{
			{ElementMarkID: MarkFire},
			{ElementMarkID: MarkAir},
			{ElementMarkID: MarkWater},
			{ElementMarkID: MarkEarth},
		},
		Paths: []CharacterMagicPath{
			{ElementMarkID: MarkFire, SpecializationMarkID: MarkBuff, Depth: TierSpecialization},
			{ElementMarkID: MarkAir, SpecializationMarkID: MarkBuff, Depth: TierSpecialization},
			{ElementMarkID: MarkWater, SpecializationMarkID: MarkBuff, Depth: TierSpecialization},
			{ElementMarkID: MarkEarth, SpecializationMarkID: MarkBuff, Depth: TierSpecialization},
		},
	}

	tests := []struct {
		name                 string
		element              MarkID
		attackSpeedPercent   float64
		movementSpeedPercent float64
		defensePercent       float64
		dodgeChancePercent   float64
		blockChancePercent   float64
	}{
		{
			name:                 "fire attack and movement",
			element:              MarkFire,
			attackSpeedPercent:   11.5,
			movementSpeedPercent: 5.75,
		},
		{
			name:                 "air movement and dodge",
			element:              MarkAir,
			movementSpeedPercent: 11.5,
			dodgeChancePercent:   6,
		},
		{
			name:                 "water movement and defense",
			element:              MarkWater,
			movementSpeedPercent: 11.5,
			defensePercent:       5.75,
		},
		{
			name:               "earth defense and block",
			element:            MarkEarth,
			defensePercent:     11.5,
			blockChancePercent: 6,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := BuildPreparedSpell(SpellBuildRequest{
				PlayerID:    "player-1",
				Path:        SpellPath{Element: test.element, Specialization: MarkBuff},
				ManaCharged: 5,
				MagicLevel:  1,
			}, characterMagic)
			if err != nil {
				t.Fatalf("BuildPreparedSpell returned error: %v", err)
			}

			if result.PreparedSpell.TemplateID != SpellTemplateBuff {
				t.Fatalf("expected buff template, got %q", result.PreparedSpell.TemplateID)
			}
			if result.PreparedSpell.AimType != AimTypeSelf {
				t.Fatalf("expected self aim, got %q", result.PreparedSpell.AimType)
			}

			effect := result.PreparedSpell.BuffEffect
			if effect == nil {
				t.Fatal("expected buff effect")
			}
			if effect.DurationSeconds != 66 {
				t.Fatalf("expected duration 66, got %v", effect.DurationSeconds)
			}
			if effect.AttackSpeedPercent != test.attackSpeedPercent {
				t.Fatalf("expected attack speed %v, got %v", test.attackSpeedPercent, effect.AttackSpeedPercent)
			}
			if effect.MovementSpeedPercent != test.movementSpeedPercent {
				t.Fatalf("expected movement speed %v, got %v", test.movementSpeedPercent, effect.MovementSpeedPercent)
			}
			if effect.DefensePercent != test.defensePercent {
				t.Fatalf("expected defense %v, got %v", test.defensePercent, effect.DefensePercent)
			}
			if effect.DodgeChancePercent != test.dodgeChancePercent {
				t.Fatalf("expected dodge %v, got %v", test.dodgeChancePercent, effect.DodgeChancePercent)
			}
			if effect.BlockChancePercent != test.blockChancePercent {
				t.Fatalf("expected block %v, got %v", test.blockChancePercent, effect.BlockChancePercent)
			}
		})
	}
}

func TestBuildPreparedSpellRejectsUnownedElement(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkFire}},
		Paths: []CharacterMagicPath{{
			ElementMarkID:        MarkFire,
			SpecializationMarkID: MarkAttack,
			Depth:                TierSpecialization,
		}},
	}

	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkWater, Specialization: MarkAttack},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err == nil {
		t.Fatal("expected unowned element to fail")
	}
}

func TestBuildPreparedSpellRejectsUnboundSpecialization(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkFire}},
		Paths: []CharacterMagicPath{{
			ElementMarkID:        MarkFire,
			SpecializationMarkID: MarkAttack,
			Depth:                TierSpecialization,
		}},
	}

	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkBuff},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err == nil {
		t.Fatal("expected unbound specialization to fail")
	}
}

func TestBuildPreparedSpellRejectsInvalidGraphPair(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkFire}},
		Paths: []CharacterMagicPath{{
			ElementMarkID:        MarkFire,
			SpecializationMarkID: MarkHeal,
			Depth:                TierSpecialization,
		}},
	}

	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkHeal},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err == nil {
		t.Fatal("expected invalid graph pair to fail")
	}
}

func TestBuildPreparedSpellRejectsGraphValidUnsupportedSpecialization(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkFire}},
		Paths: []CharacterMagicPath{{
			ElementMarkID:        MarkFire,
			SpecializationMarkID: MarkMobility,
			Depth:                TierSpecialization,
		}},
	}

	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkMobility},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err == nil {
		t.Fatal("expected unsupported specialization behavior to fail")
	}
}

func TestValidateSpellPathReusesLearnedAimAcrossCompatibleDeepenedPaths(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{
			{ElementMarkID: MarkFire},
			{ElementMarkID: MarkWater},
		},
		Paths: []CharacterMagicPath{
			{ElementMarkID: MarkFire, SpecializationMarkID: MarkAttack, Depth: TierAim},
			{ElementMarkID: MarkWater, SpecializationMarkID: MarkAttack, Depth: TierAim},
		},
		LearnedMarks: []CharacterLearnedMark{{
			MarkCategory: MarkCategoryAim,
			MarkID:       MarkSelectedTarget,
			Unlocked:     true,
			Level:        1,
		}},
	}

	if err := ValidateSpellPath(
		SpellPath{Element: MarkFire, Specialization: MarkAttack, Aim: MarkSelectedTarget},
		characterMagic,
		DefaultCompatibilityGraph,
	); err != nil {
		t.Fatalf("expected learned selected_target to work for Fire > Attack, got %v", err)
	}

	if err := ValidateSpellPath(
		SpellPath{Element: MarkWater, Specialization: MarkAttack, Aim: MarkSelectedTarget},
		characterMagic,
		DefaultCompatibilityGraph,
	); err != nil {
		t.Fatalf("expected same learned selected_target to work for Water > Attack, got %v", err)
	}
}

func TestBuildPreparedSpellRejectsDeeperPathBehaviorUntilImplemented(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkFire}},
		Paths: []CharacterMagicPath{{
			ElementMarkID:        MarkFire,
			SpecializationMarkID: MarkAttack,
			Depth:                TierAim,
		}},
		LearnedMarks: []CharacterLearnedMark{{
			MarkCategory: MarkCategoryAim,
			MarkID:       MarkSelectedTarget,
			Unlocked:     true,
			Level:        1,
		}},
	}

	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkAttack, Aim: MarkSelectedTarget},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err == nil {
		t.Fatal("expected deeper path compilation to remain unimplemented in slice 1")
	}
}

func TestBuildPreparedSpellAppliesElementProfiles(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{{ElementMarkID: MarkFire}, {ElementMarkID: MarkAir}},
		Paths: []CharacterMagicPath{
			{ElementMarkID: MarkFire, SpecializationMarkID: MarkAttack, Depth: TierSpecialization},
			{ElementMarkID: MarkAir, SpecializationMarkID: MarkAttack, Depth: TierSpecialization},
		},
	}

	fire, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkAttack},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err != nil {
		t.Fatalf("BuildPreparedSpell fire returned error: %v", err)
	}

	air, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkAir, Specialization: MarkAttack},
		ManaCharged: 5,
		MagicLevel:  1,
	}, characterMagic)
	if err != nil {
		t.Fatalf("BuildPreparedSpell air returned error: %v", err)
	}

	if fire.PreparedSpell.DamageMin <= air.PreparedSpell.DamageMin {
		t.Fatalf("expected fire profile to have stronger minimum damage than air, got fire=%d air=%d",
			fire.PreparedSpell.DamageMin,
			air.PreparedSpell.DamageMin,
		)
	}
}

func TestBuildPreparedSpellAddsWeakElementalAttackEffects(t *testing.T) {
	characterMagic := CharacterMagicState{
		OwnedElements: []CharacterElementalMark{
			{ElementMarkID: MarkFire},
			{ElementMarkID: MarkWater},
			{ElementMarkID: MarkEarth},
			{ElementMarkID: MarkAir},
		},
		Paths: []CharacterMagicPath{
			{ElementMarkID: MarkFire, SpecializationMarkID: MarkAttack, Depth: TierSpecialization},
			{ElementMarkID: MarkWater, SpecializationMarkID: MarkAttack, Depth: TierSpecialization},
			{ElementMarkID: MarkEarth, SpecializationMarkID: MarkAttack, Depth: TierSpecialization},
			{ElementMarkID: MarkAir, SpecializationMarkID: MarkAttack, Depth: TierSpecialization},
		},
	}

	tests := []struct {
		name              string
		element           MarkID
		effectType        ElementalRiderEffectType
		durationSeconds   float64
		damagePerSecond   float64
		slowPercent       float64
		pushDistanceTiles float64
	}{
		{
			name:            "fire burn",
			element:         MarkFire,
			effectType:      ElementalRiderEffectWeakBurn,
			durationSeconds: 5,
			damagePerSecond: 1.175,
		},
		{
			name:            "water slow",
			element:         MarkWater,
			effectType:      ElementalRiderEffectWeakSlow,
			durationSeconds: 5,
			slowPercent:     12.5,
		},
		{
			name:            "earth root",
			element:         MarkEarth,
			effectType:      ElementalRiderEffectWeakRoot,
			durationSeconds: 1.175,
		},
		{
			name:              "air push",
			element:           MarkAir,
			effectType:        ElementalRiderEffectWeakPush,
			pushDistanceTiles: 0.5625,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := BuildPreparedSpell(SpellBuildRequest{
				PlayerID:    "player-1",
				Path:        SpellPath{Element: test.element, Specialization: MarkAttack},
				ManaCharged: 5,
				MagicLevel:  1,
			}, characterMagic)
			if err != nil {
				t.Fatalf("BuildPreparedSpell returned error: %v", err)
			}

			effect := result.PreparedSpell.ElementalEffect
			if effect == nil {
				t.Fatal("expected elemental effect")
			}
			if effect.EffectType != test.effectType {
				t.Fatalf("expected effect type %q, got %q", test.effectType, effect.EffectType)
			}
			if effect.DurationSeconds != test.durationSeconds {
				t.Fatalf("expected duration %v, got %v", test.durationSeconds, effect.DurationSeconds)
			}
			if effect.DamagePerSecond != test.damagePerSecond {
				t.Fatalf("expected damage per second %v, got %v", test.damagePerSecond, effect.DamagePerSecond)
			}
			if effect.SlowPercent != test.slowPercent {
				t.Fatalf("expected slow percent %v, got %v", test.slowPercent, effect.SlowPercent)
			}
			if effect.PushDistanceTiles != test.pushDistanceTiles {
				t.Fatalf("expected push distance %v, got %v", test.pushDistanceTiles, effect.PushDistanceTiles)
			}
		})
	}
}
