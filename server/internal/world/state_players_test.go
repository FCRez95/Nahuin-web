package world

import (
	"testing"
	"time"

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

func TestUpdatePlayerPositionIgnoresOtherPlayersInRookGuardZone1(t *testing.T) {
	state := NewState()
	firstPlayer := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	firstPlayer.ZoneID = ZoneRookGuard1
	secondPlayer := testRuntimePlayer("player-2", Position{X: 2, Y: 1})
	secondPlayer.ZoneID = ZoneRookGuard1
	state.AddOrUpdatePlayer(firstPlayer)
	state.AddOrUpdatePlayer(secondPlayer)

	result := state.UpdatePlayerPosition(
		"player-1",
		Position{X: 1.4, Y: 1},
		PlayerPositionValidationOptions{},
	)

	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if !result.Accepted {
		t.Fatalf("expected RookGuard movement into another player to be accepted, got reason %q", result.Reason)
	}
	if result.CorrectedPosition != (Position{X: 1.4, Y: 1}) {
		t.Fatalf("expected accepted position, got %+v", result.CorrectedPosition)
	}
}

func TestUpdatePlayerPositionBlocksOtherPlayersInRookGuardZone2(t *testing.T) {
	state := NewState()
	firstPlayer := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	firstPlayer.ZoneID = ZoneRookGuard2
	secondPlayer := testRuntimePlayer("player-2", Position{X: 2, Y: 1})
	secondPlayer.ZoneID = ZoneRookGuard2
	state.AddOrUpdatePlayer(firstPlayer)
	state.AddOrUpdatePlayer(secondPlayer)

	result := state.UpdatePlayerPosition(
		"player-1",
		Position{X: 1.4, Y: 1},
		PlayerPositionValidationOptions{},
	)

	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if result.Accepted {
		t.Fatal("expected RookGuard stage 2 movement into another player to be rejected")
	}
	if result.Reason != PlayerPositionCorrectionPlayerCollision {
		t.Fatalf("expected player collision reason, got %q", result.Reason)
	}
}

func TestMovePlayerToZoneMovesRookGuardPlayerToStageTwo(t *testing.T) {
	state := NewState()
	state.SetGameplayMaps(map[string]*GameplayMap{
		ZoneRookGuard2: testGameplayMap(ZoneRookGuard2, []Cell{{X: 9, Y: 4}}),
	})
	player := testRuntimePlayer("player-1", Position{X: 9, Y: 4})
	player.ZoneID = ZoneRookGuard1
	player.SelectedTargetID = "rookguard_crystal_dummy"
	state.AddOrUpdatePlayer(player)

	result := state.MovePlayerToZone(
		"player-1",
		ZoneRookGuard1,
		ZoneRookGuard2,
		RookGuardStageTwoStartPosition,
	)

	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if !result.Accepted {
		t.Fatalf("expected transition to be accepted, got reason %q", result.Reason)
	}
	if result.PreviousZoneID != ZoneRookGuard1 {
		t.Fatalf("expected previous zone %q, got %q", ZoneRookGuard1, result.PreviousZoneID)
	}
	if result.Player.ZoneID != ZoneRookGuard2 {
		t.Fatalf("expected result player zone %q, got %q", ZoneRookGuard2, result.Player.ZoneID)
	}
	if result.Player.Position != RookGuardStageTwoStartPosition {
		t.Fatalf("expected stage two spawn %+v, got %+v", RookGuardStageTwoStartPosition, result.Player.Position)
	}
	if result.Player.SelectedTargetID != "" {
		t.Fatalf("expected selected target to be cleared, got %q", result.Player.SelectedTargetID)
	}

	playerCopy, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.ZoneID != ZoneRookGuard2 {
		t.Fatalf("expected stored player zone %q, got %q", ZoneRookGuard2, playerCopy.ZoneID)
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

func TestBeginPlayerSpellCreationRejectsCooldownWithoutSpendingMana(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	player.CurrentMana = 7
	player.NextSpellCastUnix = time.Now().UnixMilli() + 2000
	player.PreparedSpell = &magic.PreparedSpell{SpellID: "old_spell"}
	state.AddOrUpdatePlayer(player)

	result := state.BeginPlayerSpellCreation("player-1", 5)
	if !result.PlayerFound {
		t.Fatal("expected player to exist")
	}
	if !result.CooldownActive {
		t.Fatal("expected cooldown to reject spell creation")
	}
	if result.ManaSpent != 0 {
		t.Fatalf("expected no mana to be spent, got %d", result.ManaSpent)
	}
	if result.CurrentMana != 7 {
		t.Fatalf("expected current mana to remain 7, got %d", result.CurrentMana)
	}
	if result.NextSpellCastUnix != player.NextSpellCastUnix {
		t.Fatalf("expected next cast unix %d, got %d", player.NextSpellCastUnix, result.NextSpellCastUnix)
	}

	playerCopy, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.CurrentMana != 7 {
		t.Fatalf("expected stored current mana to remain 7, got %d", playerCopy.CurrentMana)
	}
	if playerCopy.PreparedSpell == nil || playerCopy.PreparedSpell.SpellID != "old_spell" {
		t.Fatalf("expected prepared spell to remain mounted, got %+v", playerCopy.PreparedSpell)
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

func testGameplayMap(zoneID string, walkableCells []Cell) *GameplayMap {
	gameplayMap := &GameplayMap{
		ZoneID:         zoneID,
		Width:          20,
		Height:         20,
		walkableByCell: map[Cell]bool{},
	}
	for _, cell := range walkableCells {
		gameplayMap.Tiles = append(gameplayMap.Tiles, MapTile{
			X:        cell.X,
			Y:        cell.Y,
			TileID:   "grass",
			Walkable: true,
		})
		gameplayMap.walkableByCell[cell] = true
	}
	return gameplayMap
}
