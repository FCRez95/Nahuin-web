package world

import (
	"math"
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
	placements := DefaultRookGuardNPCPlacements()
	placements[0].PlacementID = "detached_change"
	if DefaultRookGuardNPCPlacements()[0].PlacementID !=
		"rookguard_gateway_crystal_1" {
		t.Fatal("default placement definitions are not detached")
	}
	placements = DefaultRookGuardNPCPlacements()
	if err := state.InitializeNPCs(placements, registry); err != nil {
		t.Fatal(err)
	}
	if !state.NPCsInitialized() {
		t.Fatal("NPC initialization marker was not installed")
	}

	npcs := state.NPCCopies()
	if len(npcs) != 10 {
		t.Fatalf("expected ten runtime NPCs, got %+v", npcs)
	}
	for _, placement := range placements {
		npc, ok := state.NPCCopy(placement.PlacementID)
		if !ok || npc.PlacementID != placement.PlacementID ||
			npc.NPCID != placement.NPCID ||
			npc.ZoneID != ZoneRookGuard2 ||
			npc.Position != placement.Position ||
			npc.BodyRadius != 0.35 {
			t.Fatalf(
				"unexpected canonical runtime NPC %q: %+v",
				placement.PlacementID,
				npc,
			)
		}
	}
	if len(state.NPCCopiesInZone(ZoneRookGuard1)) != 0 || len(state.NPCCopiesInZone(ZoneRookGuard2)) != 10 {
		t.Fatal("runtime NPC zone filtering failed")
	}

	state.NPCs["aaa"] = &RuntimeNPC{
		PlacementID: "aaa",
		NPCID:       "shared_definition",
		ZoneID:      ZoneRookGuard2,
	}
	ordered := state.NPCCopiesInZone(ZoneRookGuard2)
	if len(ordered) != 11 ||
		ordered[0].PlacementID != "aaa" ||
		ordered[1].PlacementID != "rookguard_crys_1" ||
		ordered[2].PlacementID != "rookguard_dual_wielding_instructor_1" ||
		ordered[3].PlacementID != "rookguard_dual_wielding_instructor_brother_1" ||
		ordered[4].PlacementID != "rookguard_effective_combat_instructor_1" ||
		ordered[5].PlacementID != "rookguard_gateway_crystal_1" ||
		ordered[6].PlacementID != "rookguard_healer_1" ||
		ordered[7].PlacementID != "rookguard_melee_weapons_instructor_1" ||
		ordered[8].PlacementID != "rookguard_ranged_weapons_instructor_1" ||
		ordered[9].PlacementID != "rookguard_shop_keeper_1" ||
		ordered[10].PlacementID != "rookguard_support_skills_instructor_1" {
		t.Fatalf("runtime NPC copies are not deterministic: %+v", ordered)
	}
}

func TestInitializeNPCsRejectsMissingRegistryDefinition(t *testing.T) {
	state := NewState()
	if err := state.InitializeNPCs(
		DefaultRookGuardNPCPlacements(),
		nil,
	); err == nil {
		t.Fatal("nil registry must fail")
	}
	empty, err := content.NewRegistry(content.RegistryDefinitions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.InitializeNPCs(
		DefaultRookGuardNPCPlacements(),
		empty,
	); err == nil {
		t.Fatal("missing Crystal definition must fail")
	}
}

func TestInitializeNPCsAllowsSharedDefinitionsAndEmptyOneTimeInstallation(
	t *testing.T,
) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}

	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		ZoneRookGuard2: {
			{X: 1, Y: 1},
			{X: 3, Y: 1},
		},
	})
	placements := []NPCPlacementDefinition{
		{
			PlacementID: "crys_west",
			NPCID:       content.NPCIDRookGuardCrys,
			ZoneID:      ZoneRookGuard2,
			Position:    Position{X: 1, Y: 1},
		},
		{
			PlacementID: "crys_east",
			NPCID:       content.NPCIDRookGuardCrys,
			ZoneID:      ZoneRookGuard2,
			Position:    Position{X: 3, Y: 1},
		},
	}
	if err := state.InitializeNPCs(placements, registry); err != nil {
		t.Fatal(err)
	}
	for _, placementID := range []string{"crys_east", "crys_west"} {
		npc, ok := state.NPCCopy(placementID)
		if !ok || npc.NPCID != content.NPCIDRookGuardCrys {
			t.Fatalf("shared definition placement %q = %+v", placementID, npc)
		}
	}
	nearWest, err := state.SpatialEntitiesInRadius(
		ZoneRookGuard2,
		Position{X: 1, Y: 1},
		0.5,
		SpatialEntityNPC,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(nearWest) != 1 || nearWest[0].ID != "crys_west" ||
		nearWest[0].NPC == nil ||
		nearWest[0].NPC.PlacementID != "crys_west" {
		t.Fatalf("NPC spatial lookup is not placement-keyed: %+v", nearWest)
	}
	if err := state.InitializeNPCs(placements, registry); err == nil {
		t.Fatal("second NPC initialization must fail")
	}

	empty := NewState()
	if err := empty.InitializeNPCs(nil, registry); err != nil {
		t.Fatal(err)
	}
	if !empty.NPCsInitialized() || len(empty.NPCCopies()) != 0 {
		t.Fatal("empty NPC installation was not retained")
	}
	if err := empty.InitializeNPCs(nil, registry); err == nil {
		t.Fatal("empty NPC installation must still be one-time")
	}
}

func TestInitializeNPCsRejectsDuplicatePlacementAndPostLairInitialization(
	t *testing.T,
) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	installTestGameplayMaps(t, state, map[string][]Cell{
		ZoneRookGuard2: {
			{X: 1, Y: 1},
			{X: 3, Y: 1},
		},
	})
	duplicate := []NPCPlacementDefinition{
		{
			PlacementID: "duplicate",
			NPCID:       content.NPCIDRookGuardCrys,
			ZoneID:      ZoneRookGuard2,
			Position:    Position{X: 1, Y: 1},
		},
		{
			PlacementID: "duplicate",
			NPCID:       content.NPCIDRookGuardCrys,
			ZoneID:      ZoneRookGuard2,
			Position:    Position{X: 3, Y: 1},
		},
	}
	if err := state.InitializeNPCs(duplicate, registry); err == nil {
		t.Fatal("duplicate placement ID must fail")
	}
	if state.NPCsInitialized() || len(state.NPCCopies()) != 0 {
		t.Fatal("failed duplicate initialization mutated NPC state")
	}

	state.monsterLairsInitialized = true
	if err := state.InitializeNPCs(nil, registry); err == nil {
		t.Fatal("NPC initialization after lairs must fail")
	}
}

func TestInitializeNPCsRequiresRealWalkablePlacementMapAndSwapsAtomically(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	state.NPCs["existing"] = &RuntimeNPC{
		PlacementID: "existing",
		NPCID:       "existing_definition",
	}
	if err := state.InitializeNPCs(
		DefaultRookGuardNPCPlacements(),
		registry,
	); err == nil {
		t.Fatal("missing placement map must fail")
	}
	if _, ok := state.NPCCopy("existing"); !ok {
		t.Fatal("failed initialization replaced existing NPC state")
	}
	installRealRookGuardStageTwoMap(t, state)
	if err := state.InitializeNPCs(
		DefaultRookGuardNPCPlacements(),
		registry,
	); err != nil {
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
		"rookguard_melee_weapons_instructor_1":         {X: 24, Y: 27},
		"rookguard_ranged_weapons_instructor_1":        {X: 37, Y: 27},
		"rookguard_support_skills_instructor_1":        {X: 24, Y: 34},
		"rookguard_effective_combat_instructor_1":      {X: 37, Y: 34},
		"rookguard_dual_wielding_instructor_1":         {X: 32, Y: 31},
		"rookguard_dual_wielding_instructor_brother_1": {X: 15, Y: 46},
		"rookguard_healer_1":                           {X: 28, Y: 40},
		"rookguard_shop_keeper_1":                      {X: 35, Y: 40},
	}
	for placementID, approach := range npcApproaches {
		npc, ok := state.NPCCopy(placementID)
		if !ok {
			t.Fatalf("missing approachable NPC %q", placementID)
		}
		if !gameplayMap.IsWalkablePosition(approach, 0.35) {
			t.Fatalf("NPC %q has no walkable adjacent approach at %+v", placementID, approach)
		}
		if distance := DistanceBetween(npc.Position, approach); distance != 1 {
			t.Fatalf("NPC %q approach distance = %v, want 1", placementID, distance)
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

	brother, ok := state.NPCCopy(
		"rookguard_dual_wielding_instructor_brother_1",
	)
	if !ok || brother.Position != RookGuardDualWieldingInstructorBrotherPosition {
		t.Fatalf("isolated hut does not contain the instructor's brother: %+v", brother)
	}
}

func TestInitializeNPCsRejectsMalformedBlockedAndOverlappingPlacementsAtomically(
	t *testing.T,
) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		placements []NPCPlacementDefinition
	}{
		{
			name: "malformed placement ID",
			placements: []NPCPlacementDefinition{{
				PlacementID: "BadPlacement",
				NPCID:       content.NPCIDRookGuardCrys,
				ZoneID:      ZoneRookGuard2,
				Position:    Position{X: 1, Y: 1},
			}},
		},
		{
			name: "malformed NPC ID",
			placements: []NPCPlacementDefinition{{
				PlacementID: "valid_placement",
				NPCID:       "BadNPC",
				ZoneID:      ZoneRookGuard2,
				Position:    Position{X: 1, Y: 1},
			}},
		},
		{
			name: "non-finite position",
			placements: []NPCPlacementDefinition{{
				PlacementID: "valid_placement",
				NPCID:       content.NPCIDRookGuardCrys,
				ZoneID:      ZoneRookGuard2,
				Position:    Position{X: 1, Y: math.Inf(1)},
			}},
		},
		{
			name: "blocked position",
			placements: []NPCPlacementDefinition{{
				PlacementID: "valid_placement",
				NPCID:       content.NPCIDRookGuardCrys,
				ZoneID:      ZoneRookGuard2,
				Position:    Position{X: 3, Y: 3},
			}},
		},
		{
			name: "overlapping placements",
			placements: []NPCPlacementDefinition{
				{
					PlacementID: "crys_one",
					NPCID:       content.NPCIDRookGuardCrys,
					ZoneID:      ZoneRookGuard2,
					Position:    Position{X: 1, Y: 1},
				},
				{
					PlacementID: "crys_two",
					NPCID:       content.NPCIDRookGuardCrys,
					ZoneID:      ZoneRookGuard2,
					Position:    Position{X: 1.4, Y: 1},
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := NewState()
			installTestGameplayMaps(t, state, map[string][]Cell{
				ZoneRookGuard2: {{X: 1, Y: 1}},
			})
			if err := state.InitializeNPCs(test.placements, registry); err == nil {
				t.Fatal("invalid NPC placement initialization succeeded")
			}
			if state.NPCsInitialized() || len(state.NPCCopies()) != 0 {
				t.Fatalf("failed initialization mutated state: %+v", state.NPCCopies())
			}
		})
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
			state.NPCs["npc"] = &RuntimeNPC{
				PlacementID: "npc",
				NPCID:       "npc_definition",
				ZoneID:      test.npcZone,
				Position:    Position{X: 2, Y: 0},
				BodyRadius:  0.35,
			}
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
	state.NPCs["npc"] = &RuntimeNPC{
		PlacementID: "npc",
		NPCID:       "npc_definition",
		ZoneID:      ZoneRookGuard2,
		Position:    Position{X: 9, Y: 6},
		BodyRadius:  0.35,
	}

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
	state.NPCs["npc"] = &RuntimeNPC{
		PlacementID: "npc",
		NPCID:       "npc_definition",
		ZoneID:      ZoneRookGuard2,
		Position:    Position{X: 9, Y: 6},
		BodyRadius:  0.35,
	}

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
	npc := &RuntimeNPC{
		PlacementID: "npc",
		NPCID:       "npc_definition",
		ZoneID:      ZoneRookGuard2,
		Position:    monster.SpawnPosition,
		BodyRadius:  0.35,
	}
	state := NewState()
	state.Monsters[monster.MonsterID] = monster
	state.NPCs[npc.PlacementID] = npc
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
	npc := &RuntimeNPC{
		PlacementID: "npc",
		NPCID:       "npc_definition",
		ZoneID:      ZoneRookGuard2,
		Position:    Position{X: 2, Y: 0},
		BodyRadius:  0.35,
	}
	if canMonsterMoveTo(monster, Position{X: 1.4, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.PlacementID: npc}, gameplayMap) {
		t.Fatal("monster destination overlapping NPC should be blocked")
	}
	if !canMonsterMoveTo(monster, Position{X: 1.3, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.PlacementID: npc}, gameplayMap) {
		t.Fatal("monster destination exactly at boundary should be accepted")
	}
	npc.ZoneID = ZoneRookGuard1
	if !canMonsterMoveTo(monster, Position{X: 1.4, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.PlacementID: npc}, gameplayMap) {
		t.Fatal("monster should ignore NPCs in another zone")
	}
	npc.ZoneID = ZoneRookGuard2
	monster.Position = Position{X: 2, Y: 0}
	if !canMonsterMoveTo(monster, Position{X: 1.9, Y: 0}, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.PlacementID: npc}, gameplayMap) {
		t.Fatal("overlapping monster should be allowed to move apart")
	}
}

func TestPushMonsterAwayRejectsNPCCollision(t *testing.T) {
	monster := CreateMonsterInZone(ZoneRookGuard2, "monster", testMonster(t, "slime"), Position{X: 1, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	npc := &RuntimeNPC{
		PlacementID: "npc",
		NPCID:       "npc_definition",
		ZoneID:      ZoneRookGuard2,
		Position:    Position{X: 1.6, Y: 1},
		BodyRadius:  0.35,
	}
	if PushMonsterAway(monster, Position{X: 0, Y: 1}, 0.5, nil, map[string]*RuntimeMonster{monster.MonsterID: monster}, map[string]*RuntimeNPC{npc.PlacementID: npc}, nil) {
		t.Fatal("push destination overlapping NPC should be blocked")
	}
	if monster.Position != (Position{X: 1, Y: 1}) {
		t.Fatalf("blocked push moved monster to %+v", monster.Position)
	}
}
