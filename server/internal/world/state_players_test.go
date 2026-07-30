package world

import (
	"reflect"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
)

func TestUpdatePlayerPositionBlocksOtherPlayers(t *testing.T) {
	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		"zone_1": {
			{X: 1, Y: 1},
			{X: 2, Y: 1},
		},
	})
	state.AddOrUpdatePlayer(testRuntimePlayer("player-1", Position{X: 1, Y: 1}))
	state.AddOrUpdatePlayer(testRuntimePlayer("player-2", Position{X: 2, Y: 1}))

	result := state.UpdatePlayerPosition(
		"player-1",
		Position{X: 1.4, Y: 1},
		PlayerPositionValidationOptions{},
		nil,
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

func TestUpdatePlayerPositionFailsClosedWithoutAZoneMap(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player-1", Position{X: 1, Y: 1})
	state.AddOrUpdatePlayer(player)

	result := state.UpdatePlayerPosition(
		player.PlayerID,
		Position{X: 2, Y: 1},
		PlayerPositionValidationOptions{},
		nil,
	)
	if result.Accepted ||
		result.Reason != PlayerPositionCorrectionBlockedTerrain ||
		result.CorrectedPosition != player.Position {
		t.Fatalf("missing map did not fail closed: %+v", result)
	}
}

func TestUpdatePlayerPositionIgnoresOtherPlayersInRookGuardZone1(t *testing.T) {
	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		ZoneRookGuard1: {
			{X: 1, Y: 1},
			{X: 2, Y: 1},
		},
	})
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
		nil,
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
	installTestGameplayMaps(t, state, map[string][]Cell{
		ZoneRookGuard2: {
			{X: 1, Y: 1},
			{X: 2, Y: 1},
		},
	})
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
		nil,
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
		ZoneRookGuard2: testGameplayMap(ZoneRookGuard2, []Cell{{X: 6, Y: 4}}),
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
	if result.Player.LastPositionUnix <= 0 || result.Player.RunningDistanceRemainder != 0 {
		t.Fatalf("zone transition did not establish a zero-distance movement baseline: %+v", result.Player)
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
	installTestGameplayMaps(t, state, map[string][]Cell{
		"zone_1": {{X: 1, Y: 1}},
	})
	state.AddOrUpdatePlayer(testRuntimePlayer("player-1", Position{X: 1, Y: 1}))
	state.AddOrUpdatePlayer(testRuntimePlayer("player-2", Position{X: 1, Y: 1}))

	result := state.UpdatePlayerPosition(
		"player-1",
		Position{X: 0.9, Y: 1},
		PlayerPositionValidationOptions{},
		nil,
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
	if result.AppliedDamage != 12 {
		t.Fatalf("expected applied backlash damage 12, got %d", result.AppliedDamage)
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
	playerCopy, ok := state.PlayerCopy("player-1")
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.PreparedSpell == nil || playerCopy.PreparedSpell.SpellID != "fire_attack" {
		t.Fatalf("expected stored prepared spell, got %+v", playerCopy.PreparedSpell)
	}
}

func TestRunningRemainderAndDistanceQuestContinueFromSavedState(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		"zone_1": {
			{X: 74, Y: 0},
			{X: 75, Y: 0},
		},
	})
	player := testRuntimePlayer("player", Position{})
	player.Stats = character.NewBasePlayerStats()
	player.CharacterLevel = character.Progress{Level: 1, ExperienceToNext: character.ExperienceToNextCharacterLevel(1)}
	player.Stats.Skills.Running = character.NewProgressPointer(1, character.ExperienceToNextSkillLevel(1))
	player.RunningDistanceRemainder = 25
	player.Quests = []character.QuestProgress{{
		QuestID: content.QuestIDRookGuardRunningInitiation, Status: character.QuestStatusActive,
		AcceptedAtUnix: time.Now().Add(-time.Hour).UnixMilli(),
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: "travel_200_world_units", RequiredCount: 200, SequenceIndex: 0},
			{RequirementID: "return_to_support_skills_instructor", RequiredCount: 1, SequenceIndex: 1},
		},
	}}
	state.AddOrUpdatePlayer(player)

	first := state.UpdatePlayerPosition("player", Position{X: 74}, PlayerPositionValidationOptions{}, registry)
	afterFirst, _ := state.PlayerCopy("player")
	if !first.Accepted || !first.PrivateRefresh ||
		first.QuestProgressionError != nil || first.SkillLevelChange != nil ||
		len(first.QuestApplications) != 1 ||
		afterFirst.RunningDistanceRemainder != 99 ||
		afterFirst.Stats.Skills.Running.CurrentExperience != 0 ||
		afterFirst.Quests[0].Requirements[0].CurrentCount != 74 {
		t.Fatalf("unexpected 25 + 74 result: result=%+v player=%+v", first, afterFirst)
	}
	first.QuestApplications[0].Quest.Requirements[0].CurrentCount = 999
	detached, _ := state.PlayerCopy("player")
	if detached.Quests[0].Requirements[0].CurrentCount != 74 {
		t.Fatal("movement quest application aliased live state")
	}

	second := state.UpdatePlayerPosition("player", Position{X: 75}, PlayerPositionValidationOptions{}, registry)
	afterSecond, _ := state.PlayerCopy("player")
	if !second.Accepted || !second.PrivateRefresh || second.SkillLevelChange != nil ||
		afterSecond.RunningDistanceRemainder != 0 ||
		afterSecond.Stats.Skills.Running.CurrentExperience != 5 ||
		afterSecond.Quests[0].Requirements[0].CurrentCount != 75 {
		t.Fatalf("unexpected final +1 result: result=%+v player=%+v", second, afterSecond)
	}
}

func TestMovementDoesNotBankUnlearnedRunningAndReportsFinalLevel(t *testing.T) {
	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		"zone_1": {
			{X: 250, Y: 0},
			{X: 9901, Y: 0},
		},
	})
	player := testRuntimePlayer("player", Position{})
	player.Stats = character.NewBasePlayerStats()
	state.AddOrUpdatePlayer(player)
	result := state.UpdatePlayerPosition("player", Position{X: 250}, PlayerPositionValidationOptions{}, nil)
	unlearned, _ := state.PlayerCopy("player")
	if !result.Accepted || result.PrivateRefresh ||
		unlearned.RunningDistanceRemainder != 0 ||
		unlearned.Stats.Skills.Running != nil {
		t.Fatalf("unlearned Running banked movement: %+v", unlearned)
	}

	unlearned.Position = Position{}
	unlearned.Stats.Skills.Running = &character.Progress{
		Level: 1, CurrentExperience: 49, ExperienceToNext: character.ExperienceToNextSkillLevel(1),
	}
	unlearned.RunningDistanceRemainder = 99
	state.AddOrUpdatePlayer(&unlearned)
	result = state.UpdatePlayerPosition("player", Position{X: 9901}, PlayerPositionValidationOptions{}, nil)
	learned, _ := state.PlayerCopy("player")
	if !result.PrivateRefresh ||
		result.SkillLevelChange == nil ||
		result.SkillLevelChange.SkillID != content.SkillIDRunning ||
		result.SkillLevelChange.Level != learned.Stats.Skills.Running.Level ||
		result.SkillLevelChange.Level != 3 ||
		learned.RunningDistanceRemainder != 0 {
		t.Fatalf("Running level identity/final level was not retained: result=%+v player=%+v", result, learned)
	}
}

func TestMovementQuestFailureKeepsJournalButNotResolvedMovementOrRunning(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		"zone_1": {{X: 100, Y: 0}},
	})
	player := testRuntimePlayer("player", Position{})
	player.Stats = character.NewBasePlayerStats()
	player.Stats.Skills.Running = character.NewProgressPointer(1, character.ExperienceToNextSkillLevel(1))
	player.Quests = []character.QuestProgress{{
		QuestID: "unknown", Status: character.QuestStatusActive, AcceptedAtUnix: 1,
		Requirements: []character.QuestRequirementProgress{{RequirementID: "bad", RequiredCount: 1}},
	}}
	originalJournal := copyRuntimePlayer(player).Quests
	state.AddOrUpdatePlayer(player)
	result := state.UpdatePlayerPosition("player", Position{X: 100}, PlayerPositionValidationOptions{}, registry)
	after, _ := state.PlayerCopy("player")
	if !result.Accepted || result.QuestProgressionError == nil {
		t.Fatalf("resolved movement was relabeled after quest failure: %+v", result)
	}
	if !reflect.DeepEqual(after.Quests, originalJournal) {
		t.Fatalf("quest failure mutated journal: before=%+v after=%+v", originalJournal, after.Quests)
	}
	if after.Position.X != 100 || after.LastPositionUnix <= 0 ||
		after.Stats.Skills.Running.CurrentExperience != 5 ||
		after.RunningDistanceRemainder != 0 {
		t.Fatalf("quest failure rolled back resolved movement/Running: %+v", after)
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
	width := 20
	height := 20
	for _, cell := range walkableCells {
		if cell.X >= width {
			width = cell.X + 1
		}
		if cell.Y >= height {
			height = cell.Y + 1
		}
	}
	gameplayMap := &GameplayMap{
		ZoneID:         zoneID,
		Width:          width,
		Height:         height,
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

func installTestGameplayMaps(t *testing.T, state *State, cellsByZone map[string][]Cell) {
	t.Helper()

	gameplayMaps := make(map[string]*GameplayMap, len(cellsByZone))
	for zoneID, cells := range cellsByZone {
		gameplayMaps[zoneID] = testGameplayMap(zoneID, cells)
	}
	if err := state.SetGameplayMaps(gameplayMaps); err != nil {
		t.Fatalf("install test gameplay maps: %v", err)
	}
}
