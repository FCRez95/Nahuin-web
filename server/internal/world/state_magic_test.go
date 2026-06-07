package world

import (
	"testing"

	"nahuin/server/internal/magic"
)

func TestSpendMagicSpecializationPointUnlocksCompatibleSpecialization(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.MagicSpecializationPoints = 1
	player.Magic = magic.CharacterMagicState{
		OwnedElements: []magic.CharacterElementalMark{{
			ElementMarkID: magic.MarkFire,
		}},
		Paths: []magic.CharacterMagicPath{{
			ElementMarkID:        magic.MarkFire,
			SpecializationMarkID: magic.MarkAttack,
			Depth:                magic.TierSpecialization,
		}},
	}
	state.AddOrUpdatePlayer(player)

	result := state.SpendMagicSpecializationPoint(
		"player-1",
		magic.MarkFire,
		magic.MarkBuff,
	)

	if !result.Spent || !result.Unlocked {
		t.Fatalf("expected specialization to unlock, got %+v", result)
	}
	if result.SpecializationPoints != 0 {
		t.Fatalf("expected points to be spent, got %d", result.SpecializationPoints)
	}

	playerCopy, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player copy")
	}

	if _, ok := playerCopy.Magic.PathFor(magic.MarkFire, magic.MarkBuff); !ok {
		t.Fatal("expected fire buff path to be unlocked")
	}
}

func TestSpendMagicSpecializationPointDeepensExistingSpecialization(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.MagicSpecializationPoints = 1
	player.Magic = magic.CharacterMagicState{
		OwnedElements: []magic.CharacterElementalMark{{
			ElementMarkID: magic.MarkFire,
		}},
		Paths: []magic.CharacterMagicPath{{
			ElementMarkID:        magic.MarkFire,
			SpecializationMarkID: magic.MarkAttack,
			Depth:                magic.TierSpecialization,
		}},
	}
	state.AddOrUpdatePlayer(player)

	result := state.SpendMagicSpecializationPoint(
		"player-1",
		magic.MarkFire,
		magic.MarkAttack,
	)

	if !result.Spent || !result.Deepened {
		t.Fatalf("expected specialization to deepen, got %+v", result)
	}
	if result.Path.Depth != magic.TierAim {
		t.Fatalf("expected depth %d, got %d", magic.TierAim, result.Path.Depth)
	}
	if result.SpecializationPoints != 0 {
		t.Fatalf("expected points to be spent, got %d", result.SpecializationPoints)
	}
}

func TestSpendMagicSpecializationPointRejectsMaxDepth(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.MagicSpecializationPoints = 1
	player.Magic = magic.CharacterMagicState{
		OwnedElements: []magic.CharacterElementalMark{{
			ElementMarkID: magic.MarkFire,
		}},
		Paths: []magic.CharacterMagicPath{{
			ElementMarkID:        magic.MarkFire,
			SpecializationMarkID: magic.MarkAttack,
			Depth:                magic.TierExtraEffect,
		}},
	}
	state.AddOrUpdatePlayer(player)

	result := state.SpendMagicSpecializationPoint(
		"player-1",
		magic.MarkFire,
		magic.MarkAttack,
	)

	if result.Spent {
		t.Fatalf("expected max-depth path to reject spending, got %+v", result)
	}
	if result.Reason != MagicSpecializationSpendReasonMaxDepth {
		t.Fatalf("expected max-depth reason, got %q", result.Reason)
	}
	if result.SpecializationPoints != 1 {
		t.Fatalf("expected point balance to remain 1, got %d", result.SpecializationPoints)
	}
}
