package world

import (
	"testing"

	"nahuin/server/internal/content"
)

func TestInitializeNPCsCreatesCanonicalRookGuardNPCs(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	installRealRookGuardStageTwoMap(t, state)
	if state.NPCs == nil {
		t.Fatal("new state must initialize its NPC map")
	}
	if err := state.InitializeNPCs(registry); err != nil {
		t.Fatal(err)
	}

	npcs := state.NPCCopies()
	if len(npcs) != 10 {
		t.Fatalf("expected ten runtime NPCs, got %+v", npcs)
	}
	expectedPositions := map[string]Position{
		content.NPCIDRookGuardGatewayCrystal:                {X: 6, Y: 6},
		content.NPCIDRookGuardCrys:                          {X: 30, Y: 31},
		content.NPCIDRookGuardMeleeWeaponsInstructor:        {X: 25, Y: 27},
		content.NPCIDRookGuardRangedWeaponsInstructor:       {X: 38, Y: 27},
		content.NPCIDRookGuardSupportSkillsInstructor:       {X: 25, Y: 34},
		content.NPCIDRookGuardEffectiveCombatInstructor:     {X: 38, Y: 34},
		content.NPCIDRookGuardDualWieldingInstructor:        {X: 31, Y: 31},
		content.NPCIDRookGuardDualWieldingInstructorBrother: {X: 15, Y: 47},
		content.NPCIDRookGuardHealer:                        {X: 28, Y: 41},
		content.NPCIDRookGuardShopKeeper:                    {X: 35, Y: 41},
	}
	for npcID, expectedPosition := range expectedPositions {
		npc, ok := state.NPCCopy(npcID)
		if !ok || npc.ZoneID != ZoneRookGuard2 || npc.Position != expectedPosition || npc.BodyRadius != 0.35 {
			t.Fatalf("unexpected canonical runtime NPC %q: %+v", npcID, npc)
		}
	}
	if len(state.NPCCopiesInZone(ZoneRookGuard1)) != 0 || len(state.NPCCopiesInZone(ZoneRookGuard2)) != 10 {
		t.Fatal("runtime NPC zone filtering failed")
	}

	state.NPCs["aaa"] = &RuntimeNPC{NPCID: "aaa", ZoneID: ZoneRookGuard2}
	ordered := state.NPCCopiesInZone(ZoneRookGuard2)
	if len(ordered) != 11 || ordered[0].NPCID != "aaa" ||
		ordered[1].NPCID != content.NPCIDRookGuardCrys ||
		ordered[2].NPCID != content.NPCIDRookGuardDualWieldingInstructor ||
		ordered[3].NPCID != content.NPCIDRookGuardDualWieldingInstructorBrother ||
		ordered[4].NPCID != content.NPCIDRookGuardEffectiveCombatInstructor ||
		ordered[5].NPCID != content.NPCIDRookGuardGatewayCrystal ||
		ordered[6].NPCID != content.NPCIDRookGuardHealer ||
		ordered[7].NPCID != content.NPCIDRookGuardMeleeWeaponsInstructor ||
		ordered[8].NPCID != content.NPCIDRookGuardRangedWeaponsInstructor ||
		ordered[9].NPCID != content.NPCIDRookGuardShopKeeper ||
		ordered[10].NPCID != content.NPCIDRookGuardSupportSkillsInstructor {
		t.Fatalf("runtime NPC copies are not deterministic: %+v", ordered)
	}
}

func TestInitializeNPCsRejectsMissingRegistryDefinition(t *testing.T) {
	state := NewState()
	if err := state.InitializeNPCs(nil); err == nil {
		t.Fatal("nil registry must fail")
	}
	empty, err := content.NewRegistry(content.RegistryDefinitions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.InitializeNPCs(empty); err == nil {
		t.Fatal("missing Crystal definition must fail")
	}
}

func TestInitializeNPCsRequiresRealWalkablePlacementMapAndSwapsAtomically(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	state.NPCs["existing"] = &RuntimeNPC{NPCID: "existing"}
	if err := state.InitializeNPCs(registry); err == nil {
		t.Fatal("missing placement map must fail")
	}
	if _, ok := state.NPCCopy("existing"); !ok {
		t.Fatal("failed initialization replaced existing NPC state")
	}
	installRealRookGuardStageTwoMap(t, state)
	if err := state.InitializeNPCs(registry); err != nil {
		t.Fatal(err)
	}
	gameplayMap := state.GameplayMapForZone(ZoneRookGuard2)
	npcs := state.NPCCopiesInZone(ZoneRookGuard2)
	for index, npc := range npcs {
		if !gameplayMap.IsWalkablePosition(npc.Position, npc.BodyRadius) {
			t.Fatalf("canonical NPC placement is not walkable: %+v", npc)
		}
		for _, other := range npcs[index+1:] {
			if DistanceBetween(npc.Position, other.Position) < npc.BodyRadius+other.BodyRadius {
				t.Fatalf("canonical NPC placements overlap: %+v and %+v", npc, other)
			}
		}
	}

	npcApproaches := map[string]Position{
		content.NPCIDRookGuardMeleeWeaponsInstructor:        {X: 24, Y: 27},
		content.NPCIDRookGuardRangedWeaponsInstructor:       {X: 37, Y: 27},
		content.NPCIDRookGuardSupportSkillsInstructor:       {X: 24, Y: 34},
		content.NPCIDRookGuardEffectiveCombatInstructor:     {X: 37, Y: 34},
		content.NPCIDRookGuardDualWieldingInstructor:        {X: 32, Y: 31},
		content.NPCIDRookGuardDualWieldingInstructorBrother: {X: 15, Y: 46},
		content.NPCIDRookGuardHealer:                        {X: 28, Y: 40},
		content.NPCIDRookGuardShopKeeper:                    {X: 35, Y: 40},
	}
	for npcID, approach := range npcApproaches {
		npc, ok := state.NPCCopy(npcID)
		if !ok {
			t.Fatalf("missing approachable NPC %q", npcID)
		}
		if !gameplayMap.IsWalkablePosition(approach, 0.35) {
			t.Fatalf("NPC %q has no walkable adjacent approach at %+v", npcID, approach)
		}
		if distance := DistanceBetween(npc.Position, approach); distance != 1 {
			t.Fatalf("NPC %q approach distance = %v, want 1", npcID, distance)
		}
	}

	for _, side := range []Position{{X: 29, Y: 31}} {
		if !gameplayMap.IsWalkablePosition(side, 0.35) {
			t.Fatalf("Crys side road column is not walkable: %+v", side)
		}
		if isPositionOverlappingNPC(ZoneRookGuard2, side, 0.35, state.NPCs) {
			t.Fatalf("Crys blocks side road column at %+v", side)
		}
	}

	brother, ok := state.NPCCopy(content.NPCIDRookGuardDualWieldingInstructorBrother)
	if !ok || brother.Position != RookGuardDualWieldingInstructorBrotherPosition {
		t.Fatalf("isolated hut does not contain the instructor's brother: %+v", brother)
	}
}

func installRealRookGuardStageTwoMap(t *testing.T, state *State) {
	t.Helper()
	gameplayMap := loadInstalledGameplayMap(t, ZoneRookGuard2)
	if err := state.SetGameplayMaps(map[string]*GameplayMap{
		gameplayMap.ZoneID: gameplayMap,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPlayerMovementUsesEndpointNPCCollisionSemantics(t *testing.T) {
	tests := []struct {
		name        string
		playerZone  string
		current     Position
		next        Position
		npcZone     string
		wantBlocked bool
	}{
		{name: "overlap destination", playerZone: ZoneRookGuard2, current: Position{X: 0, Y: 0}, next: Position{X: 1.4, Y: 0}, npcZone: ZoneRookGuard2, wantBlocked: true},
		{name: "different zone", playerZone: ZoneRookGuard1, current: Position{X: 0, Y: 0}, next: Position{X: 1.4, Y: 0}, npcZone: ZoneRookGuard2},
		{name: "exact boundary", playerZone: ZoneRookGuard2, current: Position{X: 0, Y: 0}, next: Position{X: 1.3, Y: 0}, npcZone: ZoneRookGuard2},
		{name: "move apart while overlapping", playerZone: ZoneRookGuard2, current: Position{X: 2, Y: 0}, next: Position{X: 1.9, Y: 0}, npcZone: ZoneRookGuard2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := NewState()
			installTestGameplayMaps(t, state, map[string][]Cell{
				test.playerZone: {
					{X: 1, Y: 0},
					{X: 2, Y: 0},
				},
			})
			player := testRuntimePlayer("player", test.current)
			player.ZoneID = test.playerZone
			state.AddOrUpdatePlayer(player)
			state.NPCs["npc"] = &RuntimeNPC{NPCID: "npc", ZoneID: test.npcZone, Position: Position{X: 2, Y: 0}, BodyRadius: 0.35}
			if err := state.RebuildSpatialIndex(); err != nil {
				t.Fatal(err)
			}
			result := state.UpdatePlayerPosition("player", test.next, PlayerPositionValidationOptions{}, nil)
			if result.Accepted == test.wantBlocked {
				t.Fatalf("accepted=%t wantBlocked=%t result=%+v", result.Accepted, test.wantBlocked, result)
			}
			if test.wantBlocked && result.Reason != PlayerPositionCorrectionNPCCollision {
				t.Fatalf("expected NPC collision reason, got %+v", result)
			}
		})
	}
}

func TestMovePlayerToZoneRejectsNPCCollisionAtDestination(t *testing.T) {
	state := NewState()
	state.SetGameplayMaps(map[string]*GameplayMap{
		ZoneRookGuard2: testGameplayMap(ZoneRookGuard2, []Cell{{X: 9, Y: 6}}),
	})
	player := testRuntimePlayer("player", Position{X: 1, Y: 1})
	player.ZoneID = ZoneRookGuard1
	state.AddOrUpdatePlayer(player)
	state.NPCs["npc"] = &RuntimeNPC{NPCID: "npc", ZoneID: ZoneRookGuard2, Position: Position{X: 9, Y: 6}, BodyRadius: 0.35}

	result := state.MovePlayerToZone("player", ZoneRookGuard1, ZoneRookGuard2, Position{X: 9, Y: 6})
	if result.Accepted || result.Reason != PlayerPositionCorrectionNPCCollision {
		t.Fatalf("expected NPC collision to reject zone entry, got %+v", result)
	}
}

func TestMovePlayerToZoneDoesNotApplyMovingApartRecoveryAcrossZones(t *testing.T) {
	state := NewState()
	state.SetGameplayMaps(map[string]*GameplayMap{
		ZoneRookGuard2: testGameplayMap(ZoneRookGuard2, []Cell{{X: 9, Y: 6}}),
	})
	player := testRuntimePlayer("player", Position{X: 9, Y: 6})
	player.ZoneID = ZoneRookGuard1
	state.AddOrUpdatePlayer(player)
	state.NPCs["npc"] = &RuntimeNPC{NPCID: "npc", ZoneID: ZoneRookGuard2, Position: Position{X: 9, Y: 6}, BodyRadius: 0.35}

	result := state.MovePlayerToZone("player", ZoneRookGuard1, ZoneRookGuard2, Position{X: 9.1, Y: 6})
	if result.Accepted || result.Reason != PlayerPositionCorrectionNPCCollision {
		t.Fatalf("cross-zone coordinates must not trigger moving-apart recovery: %+v", result)
	}
}

func TestReturningMonsterDoesNotSnapIntoNPC(t *testing.T) {
	monster := CreateMonsterInZone(ZoneRookGuard2, "monster", testMonster(t, "slime"), Position{X: 2, Y: 2})
	if monster == nil {
		t.Fatal("expected monster")
	}
	monster.Position = Position{X: 2.04, Y: 2}
	monster.State = MonsterStateReturning
	npc := &RuntimeNPC{NPCID: "npc", ZoneID: ZoneRookGuard2, Position: monster.SpawnPosition, BodyRadius: 0.35}
	state := NewState()
	state.Monsters[monster.MonsterID] = monster
	state.NPCs[npc.NPCID] = npc
	if err := state.RebuildSpatialIndex(); err != nil {
		t.Fatal(err)
	}

	state.Lock()
	changed := updateSingleMonsterMovement(
		state,
		monster,
		nil,
		0.1,
		1,
	)
	state.Unlock()
	if changed || monster.Position != (Position{X: 2.04, Y: 2}) || monster.State != MonsterStateReturning {
		t.Fatalf("return snap overlapped NPC: changed=%t monster=%+v", changed, monster)
	}
}

func TestMonsterMovementUsesEndpointNPCCollisionSemantics(t *testing.T) {
	monster := CreateMonsterInZone(ZoneRookGuard2, "monster", testMonster(t, "slime"), Position{X: 0, Y: 0})
	if monster == nil {
		t.Fatal("expected monster")
	}
	gameplayMap := testGameplayMap(ZoneRookGuard2, []Cell{
		{X: 1, Y: 0},
		{X: 2, Y: 0},
	})
	npc := &RuntimeNPC{NPCID: "npc", ZoneID: ZoneRookGuard2, Position: Position{X: 2, Y: 0}, BodyRadius: 0.35}
	if canMonsterMoveTo(monster, Position{X: 1.4, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.NPCID: npc}, gameplayMap) {
		t.Fatal("monster destination overlapping NPC should be blocked")
	}
	if !canMonsterMoveTo(monster, Position{X: 1.3, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.NPCID: npc}, gameplayMap) {
		t.Fatal("monster destination exactly at boundary should be accepted")
	}
	npc.ZoneID = ZoneRookGuard1
	if !canMonsterMoveTo(monster, Position{X: 1.4, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.NPCID: npc}, gameplayMap) {
		t.Fatal("monster should ignore NPCs in another zone")
	}
	npc.ZoneID = ZoneRookGuard2
	monster.Position = Position{X: 2, Y: 0}
	if !canMonsterMoveTo(monster, Position{X: 1.9, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.NPCID: npc}, gameplayMap) {
		t.Fatal("overlapping monster should be allowed to move apart")
	}
}

func TestPushMonsterAwayRejectsNPCCollision(t *testing.T) {
	monster := CreateMonsterInZone(ZoneRookGuard2, "monster", testMonster(t, "slime"), Position{X: 1, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	npc := &RuntimeNPC{NPCID: "npc", ZoneID: ZoneRookGuard2, Position: Position{X: 1.6, Y: 1}, BodyRadius: 0.35}
	if PushMonsterAway(monster, Position{X: 0, Y: 1}, 0.5, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.NPCID: npc}, nil) {
		t.Fatal("push destination overlapping NPC should be blocked")
	}
	if monster.Position != (Position{X: 1, Y: 1}) {
		t.Fatalf("blocked push moved monster to %+v", monster.Position)
	}
}
