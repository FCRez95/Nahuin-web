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
	if len(result.PreparedSpell.Effects) != 0 {
		t.Fatalf("expected tier 1 attack to have no automatic extra effects, got %+v", result.PreparedSpell.Effects)
	}
}

func TestBuildPreparedSpellRejectsUnownedElement(t *testing.T) {
	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkWater, Specialization: MarkAttack},
		ManaCharged: 5,
		MagicLevel:  1,
	}, NewBootstrapCharacterMagic())
	if err == nil {
		t.Fatal("expected unowned element to fail")
	}
}

func TestBuildPreparedSpellRejectsUnboundSpecialization(t *testing.T) {
	_, err := BuildPreparedSpell(SpellBuildRequest{
		PlayerID:    "player-1",
		Path:        SpellPath{Element: MarkFire, Specialization: MarkBuff},
		ManaCharged: 5,
		MagicLevel:  1,
	}, NewBootstrapCharacterMagic())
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
			SpecializationMarkID: MarkBuff,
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
