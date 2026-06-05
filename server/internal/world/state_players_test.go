package world

import "testing"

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

func testRuntimePlayer(playerID string, position Position) *RuntimePlayer {
	return &RuntimePlayer{
		PlayerID:  playerID,
		Name:      playerID,
		ZoneID:    "zone_1",
		Position:  position,
		CurrentHP: 100,
	}
}
