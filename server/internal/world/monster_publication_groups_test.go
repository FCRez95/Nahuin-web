package world

import (
	"testing"
	"time"
)

func TestUpdateMonsterMovementReturnsDetachedGroupsPerChangedZone(t *testing.T) {
	state := NewState()
	zoneAMonsterOne := CreateMonsterInZone("zone_a", "a-1", testMonster(t, "slime"), Position{X: 1, Y: 1})
	zoneAMonsterTwo := CreateMonsterInZone("zone_a", "a-2", testMonster(t, "slime"), Position{X: 4, Y: 1})
	zoneBMonster := CreateMonsterInZone("zone_b", "b-1", testMonster(t, "slime"), Position{X: 1, Y: 1})
	state.Monsters[zoneAMonsterOne.MonsterID] = zoneAMonsterOne
	state.Monsters[zoneAMonsterTwo.MonsterID] = zoneAMonsterTwo
	state.Monsters[zoneBMonster.MonsterID] = zoneBMonster
	state.Players["player-a"] = &RuntimePlayer{
		PlayerID:  "player-a",
		ZoneID:    "zone_a",
		Position:  Position{X: 2, Y: 1},
		CurrentHP: 10,
	}
	state.Players["player-b"] = &RuntimePlayer{
		PlayerID:  "player-b",
		ZoneID:    "zone_b",
		Position:  Position{X: 2, Y: 1},
		CurrentHP: 10,
	}

	groups := state.UpdateMonsterMovement(0.1)
	if len(groups) != 2 ||
		groups[0].ZoneID != "zone_a" ||
		groups[1].ZoneID != "zone_b" {
		t.Fatalf("movement groups = %+v", groups)
	}
	if len(groups[0].Monsters) != 2 || len(groups[1].Monsters) != 1 {
		t.Fatalf("changed monsters were not grouped by zone: %+v", groups)
	}
	if groups[0].Version.Revision == groups[1].Version.Revision ||
		groups[0].Version.Revision >= groups[1].Version.Revision {
		t.Fatalf("zone revisions are not independently ordered: %+v", groups)
	}
	for _, monster := range groups[0].Monsters {
		if monster.ReplicationVersion != groups[0].Version {
			t.Fatalf("zone A monster version = %+v, want %+v", monster.ReplicationVersion, groups[0].Version)
		}
	}

	captured := groups[0].Monsters[0]
	state.Monsters[captured.MonsterID].Position = Position{X: 99, Y: 99}
	if groups[0].Monsters[0].Position == (Position{X: 99, Y: 99}) {
		t.Fatal("movement group retained resident monster state")
	}
}

func TestMonsterLairTransitionsRemainSeparateAndSameIDRespawnIsNewer(t *testing.T) {
	state := newMonsterLairTestState()
	now := time.Date(2026, 7, 29, 8, 0, 0, 0, time.UTC)
	if err := state.InitializeMonsterLairs(
		[]MonsterLairDefinition{testMonsterLairDefinition()},
		testMonsterRegistry(t),
		now,
	); err != nil {
		t.Fatal(err)
	}

	monsterIDs := []string{
		"test_lair/test_location/test_population/spawn_1",
		"test_lair/test_location/test_population/spawn_2",
	}
	for _, monsterID := range monsterIDs {
		state.Monsters[monsterID].CurrentHP = 0
		state.Monsters[monsterID].State = MonsterStateDead
	}
	removed := state.UpdateMonsterLairsWithChanges(now)
	if len(removed.Groups) != 2 {
		t.Fatalf("removal groups = %+v", removed.Groups)
	}
	for index, group := range removed.Groups {
		if len(group.Upserts) != 0 ||
			len(group.Removals) != 1 ||
			group.Removals[0].EntityID != monsterIDs[index] {
			t.Fatalf("removal group %d = %+v", index, group)
		}
		if index > 0 && removed.Groups[index-1].Version.Revision >= group.Version.Revision {
			t.Fatalf("removal revisions are not ordered: %+v", removed.Groups)
		}
	}

	respawned := state.UpdateMonsterLairsWithChanges(now.Add(10 * time.Second))
	if len(respawned.Groups) != 2 {
		t.Fatalf("respawn groups = %+v", respawned.Groups)
	}
	for index, group := range respawned.Groups {
		if len(group.Upserts) != 1 ||
			len(group.Removals) != 0 ||
			group.Upserts[0].MonsterID != monsterIDs[index] ||
			group.Version.Revision <= removed.Groups[index].Version.Revision ||
			group.Upserts[0].ReplicationVersion != group.Version {
			t.Fatalf("respawn group %d = %+v", index, group)
		}
	}
}

func TestRespawnCanMoveInASeparateLaterGroupDuringTheSameOuterTick(t *testing.T) {
	state := newMonsterLairTestState()
	now := time.Date(2026, 7, 29, 8, 0, 0, 0, time.UTC)
	if err := state.InitializeMonsterLairs(
		[]MonsterLairDefinition{testMonsterLairDefinition()},
		testMonsterRegistry(t),
		now,
	); err != nil {
		t.Fatal(err)
	}
	monsterID := "test_lair/test_location/test_population/spawn_1"
	monster := state.Monsters[monsterID]
	monster.CurrentHP = 0
	monster.State = MonsterStateDead
	removed := state.UpdateMonsterLairsWithChanges(now)
	if len(removed.Groups) != 1 {
		t.Fatalf("removal groups = %+v", removed.Groups)
	}

	respawned := state.UpdateMonsterLairsWithChanges(now.Add(10 * time.Second))
	if len(respawned.Groups) != 1 {
		t.Fatalf("respawn groups = %+v", respawned.Groups)
	}
	state.Players["player"] = &RuntimePlayer{
		PlayerID:  "player",
		ZoneID:    respawned.Groups[0].ZoneID,
		Position:  Position{X: monster.Position.X + 1, Y: monster.Position.Y},
		CurrentHP: 10,
	}
	if err := state.RebuildSpatialIndex(); err != nil {
		t.Fatal(err)
	}
	moved := state.UpdateMonsterMovement(0.1)
	if len(moved) != 1 ||
		len(moved[0].Monsters) == 0 ||
		moved[0].Version.Revision <= respawned.Groups[0].Version.Revision {
		t.Fatalf("later movement group = %+v, respawn=%+v", moved, respawned.Groups[0])
	}
	found := false
	for _, candidate := range moved[0].Monsters {
		if candidate.MonsterID == monsterID {
			found = true
			if candidate.ReplicationVersion != moved[0].Version {
				t.Fatalf("moved respawn version = %+v", candidate.ReplicationVersion)
			}
		}
	}
	if !found {
		t.Fatalf("movement group omitted respawned monster %q: %+v", monsterID, moved)
	}
}
