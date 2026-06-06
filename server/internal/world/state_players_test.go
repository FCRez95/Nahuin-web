package world

import (
	"testing"

	"nahuin/server/internal/magic"
)

func TestUpdatePlayerPositionBlocksOtherPlayers(t *testing.T) {
	state := NewState()
	state.AddOrUpdatePlayer(testRuntimePlayer("player-1", Position{X: 1, Y: 1}))
	state.AddOrUpdatePlayer(testRuntimePlayer("player-2", Position{X: 2, Y: 1}))

	result := state.UpdatePlayerPosition(
		"player-1",
		Position{X: 1.4, Y: 1},
		PlayerPositionValidationOptions{},
	)

	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if result.Accepted {
		t.Fatal("expected movement into another player to be rejected")
	}
	if result.Reason != PlayerPositionCorrectionPlayerCollision {
		t.Fatalf("expected player collision reason, got %q", result.Reason)
	}
	if result.CorrectedPosition != (Position{X: 1, Y: 1}) {
		t.Fatalf("expected correction to original position, got %+v", result.CorrectedPosition)
	}
}

func TestUpdatePlayerPositionAllowsOverlappingPlayersToMoveApart(t *testing.T) {
	state := NewState()
	state.AddOrUpdatePlayer(testRuntimePlayer("player-1", Position{X: 1, Y: 1}))
	state.AddOrUpdatePlayer(testRuntimePlayer("player-2", Position{X: 1, Y: 1}))

	result := state.UpdatePlayerPosition(
		"player-1",
		Position{X: 0.9, Y: 1},
		PlayerPositionValidationOptions{},
	)

	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if !result.Accepted {
		t.Fatalf("expected overlapping player to move apart, got reason %q", result.Reason)
	}
}

func TestBeginPlayerSpellCreationSpendsAllRemainingManaWhenRequestIsTooHigh(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.CurrentMana = 7
	player.PreparedSpell = &magic.PreparedSpell{SpellID: "old_spell"}
	state.AddOrUpdatePlayer(player)

	result := state.BeginPlayerSpellCreation("player-1", 20)
	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if result.ManaSpent != 7 {
		t.Fatalf("expected to spend all remaining mana, got %d", result.ManaSpent)
	}
	if result.CurrentMana != 0 {
		t.Fatalf("expected current mana 0, got %d", result.CurrentMana)
	}

	playerCopy, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.CurrentMana != 0 {
		t.Fatalf("expected stored current mana 0, got %d", playerCopy.CurrentMana)
	}
	if playerCopy.PreparedSpell != nil {
		t.Fatalf("expected previous prepared spell to be cleared, got %+v", playerCopy.PreparedSpell)
	}
}

func TestFailPlayerSpellCreationAppliesBacklashDamage(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.CurrentHP = 12
	player.CurrentMana = 0
	state.AddOrUpdatePlayer(player)

	result := state.FailPlayerSpellCreation("player-1", 20)
	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if result.BacklashDamage != 20 {
		t.Fatalf("expected backlash damage 20, got %d", result.BacklashDamage)
	}
	if result.CurrentHP != 0 {
		t.Fatalf("expected hp to clamp to 0, got %d", result.CurrentHP)
	}
	if !result.PlayerKilled {
		t.Fatal("expected player to be killed by backlash")
	}
}

func TestCompletePlayerSpellCreationStoresPreparedSpellWithoutChangingMana(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.CurrentMana = 14
	state.AddOrUpdatePlayer(player)

	result := state.CompletePlayerSpellCreation(
		"player-1",
		magic.PreparedSpell{SpellID: "fire_attack"},
	)
	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if result.CurrentMana != 14 {
		t.Fatalf("expected mana to remain 14, got %d", result.CurrentMana)
	}

	playerCopy, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.PreparedSpell == nil || playerCopy.PreparedSpell.SpellID != "fire_attack" {
		t.Fatalf("expected stored prepared spell, got %+v", playerCopy.PreparedSpell)
	}
}

func testRuntimePlayer(playerID string, position Position) *RuntimePlayer {
	return &RuntimePlayer{
		PlayerID:  playerID,
		Name:      playerID,
		ZoneID:    "zone_1",
		Position:  position,
		CurrentHP: 100,
	}
}
