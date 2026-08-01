package world

import (
	"sort"
	"testing"
	"time"
)

func TestSpatialIndexTracksZoneTransitionRemovalBeforeUpsert(t *testing.T) {
	state := NewState()
	state.GameplayMaps[ZoneRookGuard1] = spatialTestGameplayMap(ZoneRookGuard1, 40, 40)
	state.GameplayMaps[ZoneRookGuard2] = spatialTestGameplayMap(ZoneRookGuard2, 40, 40)
	player := testRuntimePlayer("shared", Position{X: 1, Y: 1})
	player.ZoneID = ZoneRookGuard1
	state.AddOrUpdatePlayer(player)
	monster := CreateMonsterInZone(
		ZoneRookGuard1,
		"shared",
		testMonster(t, "slime"),
		Position{X: 2, Y: 1},
	)
	state.Lock()
	state.EnsureEntityRevisionAvailableLocked()
	state.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
		Monsters: []*RuntimeMonster{monster},
	})
	state.Monsters[monster.MonsterID] = monster
	state.Unlock()

	transition := state.MovePlayerToZone(
		player.PlayerID,
		ZoneRookGuard1,
		ZoneRookGuard2,
		Position{X: 10, Y: 10},
	)
	if !transition.Accepted {
		t.Fatalf("transition rejected: %+v", transition)
	}
	oldZone, err := state.SpatialEntitiesInRadius(
		ZoneRookGuard1,
		Position{X: 1, Y: 1},
		5,
		SpatialEntityPlayer,
		SpatialEntityMonster,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := spatialCopyKeys(oldZone); !equalSpatialKeys(got, []string{"2:shared"}) {
		t.Fatalf("old-zone spatial keys = %v", got)
	}
	newZone, err := state.SpatialEntitiesInRadius(
		ZoneRookGuard2,
		Position{X: 10, Y: 10},
		1,
		SpatialEntityPlayer,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := spatialCopyKeys(newZone); !equalSpatialKeys(got, []string{"1:shared"}) {
		t.Fatalf("new-zone spatial keys = %v", got)
	}
}

func TestSpatialIndexRebuildTracksDirectFixturesAndNonemptyLoot(t *testing.T) {
	state := NewState()
	state.Players["player"] = testRuntimePlayer("player", Position{X: -6, Y: 0})
	state.Players["player"].ZoneID = "zone"
	state.NPCs["npc"] = &RuntimeNPC{
		PlacementID: "npc",
		NPCID:       "npc_definition",
		ZoneID:      "zone",
		Position:    Position{X: 0, Y: 0},
		BodyRadius:  .35,
	}
	state.LootContainers["empty"] = &LootContainer{
		ContainerID: "empty",
		ZoneID:      "zone",
	}
	state.LootContainers["loot"] = &LootContainer{
		ContainerID: "loot",
		ZoneID:      "zone",
		Position:    Position{X: 6, Y: 0},
		Items:       []LootItemInstance{{InstanceID: "item"}},
	}
	if err := state.RebuildSpatialIndex(); err != nil {
		t.Fatal(err)
	}
	entities, err := state.SpatialEntitiesInRadius(
		"zone",
		Position{},
		6,
		SpatialEntityPlayer,
		SpatialEntityNPC,
		SpatialEntityLoot,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := spatialCopyKeys(entities); !equalSpatialKeys(
		got,
		[]string{"1:player", "3:npc", "4:loot"},
	) {
		t.Fatalf("spatial keys = %v", got)
	}
}

func TestInterestSnapshotFiltersDynamicEntitiesButKeepsAllNPCs(t *testing.T) {
	state := NewState()
	for id, position := range map[string]Position{
		"self": {X: 0, Y: 0},
		"near": {X: 13, Y: 0},
		"far":  {X: 13.01, Y: 0},
	} {
		player := testRuntimePlayer(id, position)
		player.ZoneID = "zone"
		state.AddOrUpdatePlayer(player)
	}
	for id, position := range map[string]Position{
		"near-monster": {X: 0, Y: 13},
		"far-monster":  {X: 0, Y: 13.01},
	} {
		monster := CreateMonsterInZone("zone", id, testMonster(t, "slime"), position)
		state.Lock()
		state.EnsureEntityRevisionAvailableLocked()
		state.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
			Monsters: []*RuntimeMonster{monster},
		})
		state.Monsters[id] = monster
		state.Unlock()
	}
	state.NPCs["distant-npc"] = &RuntimeNPC{
		PlacementID: "distant-npc",
		NPCID:       "distant_npc_definition",
		ZoneID:      "zone",
		Position:    Position{X: 100, Y: 100},
		BodyRadius:  .35,
	}
	if err := state.RebuildSpatialIndex(); err != nil {
		t.Fatal(err)
	}

	snapshot, err := state.InterestSnapshotCopiesInZone(
		"zone",
		"self",
		Position{},
		13,
	)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Player == nil || snapshot.Player.PlayerID != "self" {
		t.Fatalf("snapshot owner = %+v", snapshot.Player)
	}
	if len(snapshot.Players) != 1 || snapshot.Players[0].PlayerID != "near" {
		t.Fatalf("snapshot players = %+v", snapshot.Players)
	}
	if len(snapshot.Monsters) != 1 ||
		snapshot.Monsters[0].MonsterID != "near-monster" {
		t.Fatalf("snapshot monsters = %+v", snapshot.Monsters)
	}
	if len(snapshot.NPCs) != 1 ||
		snapshot.NPCs[0].PlacementID != "distant-npc" {
		t.Fatalf("snapshot NPCs = %+v", snapshot.NPCs)
	}
}

func spatialCopyKeys(values []SpatialEntityCopy) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(rune('0'+value.Kind))+":"+value.ID)
	}
	sort.Strings(result)
	return result
}

func equalSpatialKeys(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func spatialTestGameplayMap(zoneID string, width, height int) *GameplayMap {
	gameplayMap := &GameplayMap{
		ZoneID:         zoneID,
		Width:          width,
		Height:         height,
		walkableByCell: make(map[Cell]bool, width*height),
	}
	for y := range height {
		for x := range width {
			gameplayMap.walkableByCell[Cell{X: x, Y: y}] = true
		}
	}
	return gameplayMap
}
