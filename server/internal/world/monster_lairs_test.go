package world

import (
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestInitializeMonsterLairsCreatesStableOwnedMonstersAndDetachedCopies(t *testing.T) {
	state := newMonsterLairTestState()
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	definition := testMonsterLairDefinition()

	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), now); err != nil {
		t.Fatal(err)
	}
	if len(state.Monsters) != 2 {
		t.Fatalf("expected two initial monsters, got %d", len(state.Monsters))
	}

	expectedIDs := []string{
		"test_lair/test_location/test_population/spawn_1",
		"test_lair/test_location/test_population/spawn_2",
	}
	for index, monsterID := range expectedIDs {
		monster := state.Monsters[monsterID]
		if monster == nil {
			t.Fatalf("missing initial monster %q", monsterID)
		}
		if monster.MonsterID != monsterID ||
			monster.ZoneID != "test_zone" ||
			monster.MonsterType != "slime" ||
			monster.Position != definition.Locations[0].Populations[0].SpawnPoints[index].Position ||
			monster.SpawnPosition != definition.Locations[0].Populations[0].SpawnPoints[index].Position ||
			monster.CurrentHP != monster.Stats.MaxHP ||
			monster.State != MonsterStateIdle ||
			monster.BodyRadius != monsterSpawnBodyRadius ||
			monster.LairID != "test_lair" ||
			monster.RespawnLocationID != "test_location" ||
			monster.RespawnSlotID != monsterID ||
			monster.NextWanderUnix != now.UnixMilli()+wanderIntervalMs {
			t.Fatalf("unexpected initial monster %q: %+v", monsterID, monster)
		}
	}

	copies := state.MonsterLairCopies()
	if len(copies) != 1 ||
		copies[0].LairID != "test_lair" ||
		copies[0].Position != definition.Position ||
		len(copies[0].Locations) != 1 ||
		copies[0].Locations[0].Position != definition.Locations[0].Position ||
		len(copies[0].Locations[0].Slots) != 2 {
		t.Fatalf("unexpected lair copies: %+v", copies)
	}
	for index, slot := range copies[0].Locations[0].Slots {
		if slot.SlotID != expectedIDs[index] ||
			slot.MonsterID != expectedIDs[index] ||
			slot.MonsterType != "slime" ||
			slot.PopulationID != "test_population" ||
			slot.SpawnPointID != definition.Locations[0].Populations[0].SpawnPoints[index].SpawnPointID ||
			slot.SpawnPosition != definition.Locations[0].Populations[0].SpawnPoints[index].Position ||
			slot.RespawnDelay != 10*time.Second ||
			slot.RespawnAtUnixMilli != 0 {
			t.Fatalf("unexpected slot %d: %+v", index, slot)
		}
	}

	copies[0].LairID = "mutated"
	copies[0].Locations[0].LocationID = "mutated"
	copies[0].Locations[0].Slots[0].MonsterID = "mutated"
	freshCopies := state.MonsterLairCopies()
	if freshCopies[0].LairID != "test_lair" ||
		freshCopies[0].Locations[0].LocationID != "test_location" ||
		freshCopies[0].Locations[0].Slots[0].MonsterID != expectedIDs[0] {
		t.Fatalf("copy accessor exposed authoritative slices: %+v", freshCopies)
	}

	state.MonsterLairs["aaa"] = &RuntimeMonsterLair{LairID: "aaa", ZoneID: "test_zone"}
	sortedCopies := state.MonsterLairCopies()
	if len(sortedCopies) != 2 || sortedCopies[0].LairID != "aaa" || sortedCopies[1].LairID != "test_lair" {
		t.Fatalf("lair copies are not sorted: %+v", sortedCopies)
	}
}

func TestInitializeMonsterLairsRejectsInvalidDefinitionsAtomically(t *testing.T) {
	valid := testMonsterLairDefinition()
	tests := []struct {
		name        string
		mutate      func(*State, *MonsterLairDefinition)
		definitions func(MonsterLairDefinition) []MonsterLairDefinition
	}{
		{
			name:   "empty lair ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.LairID = "" },
		},
		{
			name:   "untrimmed lair ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.LairID = " test_lair" },
		},
		{
			name:   "slash in lair ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.LairID = "test/lair" },
		},
		{
			name: "duplicate lair ID",
			definitions: func(definition MonsterLairDefinition) []MonsterLairDefinition {
				return []MonsterLairDefinition{definition, definition}
			},
		},
		{
			name:   "empty zone ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.ZoneID = "" },
		},
		{
			name:   "untrimmed zone ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.ZoneID = " test_zone" },
		},
		{
			name:   "missing zone map",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.ZoneID = "missing" },
		},
		{
			name:   "invalid lair anchor",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.Position.X = math.NaN() },
		},
		{
			name:   "empty locations",
			mutate: func(_ *State, definition *MonsterLairDefinition) { definition.Locations = nil },
		},
		{
			name: "invalid location ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].LocationID = "bad/location"
			},
		},
		{
			name: "duplicate location ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations = append(definition.Locations, definition.Locations[0])
			},
		},
		{
			name: "invalid location anchor",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Position = Position{X: 99, Y: 99}
			},
		},
		{
			name: "empty populations",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations = nil
			},
		},
		{
			name: "invalid population ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].PopulationID = "bad/type"
			},
		},
		{
			name: "duplicate population ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations = append(
					definition.Locations[0].Populations,
					definition.Locations[0].Populations[0],
				)
			},
		},
		{
			name: "invalid monster ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].MonsterID = "bad/type"
			},
		},
		{
			name: "duplicate monster in location",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				duplicate := definition.Locations[0].Populations[0]
				duplicate.PopulationID = "second_population"
				duplicate.SpawnPoints = []MonsterSpawnPointDefinition{{
					SpawnPointID: "spawn_3",
					Position:     Position{X: 5, Y: 1},
				}}
				definition.Locations[0].Populations = append(definition.Locations[0].Populations, duplicate)
			},
		},
		{
			name: "unknown monster",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].MonsterID = "dragon"
			},
		},
		{
			name: "nonpositive delay",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].RespawnDelay = 0
			},
		},
		{
			name: "empty spawn points",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints = nil
			},
		},
		{
			name: "invalid spawn point ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints[0].SpawnPointID = "bad/id"
			},
		},
		{
			name: "duplicate spawn point ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints[1].SpawnPointID = "spawn_1"
			},
		},
		{
			name: "NaN coordinate",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints[0].Position.X = math.NaN()
			},
		},
		{
			name: "infinite coordinate",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints[0].Position.Y = math.Inf(1)
			},
		},
		{
			name: "blocked position",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints[0].Position = Position{X: 99, Y: 99}
			},
		},
		{
			name: "duplicate authored position",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPoints[1].Position =
					definition.Locations[0].Populations[0].SpawnPoints[0].Position
			},
		},
		{
			name: "living player overlap",
			mutate: func(state *State, definition *MonsterLairDefinition) {
				state.Players["player"] = &RuntimePlayer{
					PlayerID:  "player",
					ZoneID:    "test_zone",
					Position:  definition.Locations[0].Populations[0].SpawnPoints[0].Position,
					CurrentHP: 1,
				}
			},
		},
		{
			name: "living existing monster overlap",
			mutate: func(state *State, definition *MonsterLairDefinition) {
				monster := CreateMonsterInZone(
					"test_zone",
					"existing",
					testMonster(t, "wolf"),
					definition.Locations[0].Populations[0].SpawnPoints[0].Position,
				)
				state.Monsters[monster.MonsterID] = monster
			},
		},
		{
			name: "NPC overlap",
			mutate: func(state *State, definition *MonsterLairDefinition) {
				state.NPCs["npc"] = &RuntimeNPC{
					PlacementID: "npc",
					NPCID:       "npc",
					ZoneID:      "test_zone",
					Position:    definition.Locations[0].Populations[0].SpawnPoints[0].Position,
					BodyRadius:  0.35,
				}
			},
		},
		{
			name: "generated monster ID collision",
			mutate: func(state *State, _ *MonsterLairDefinition) {
				state.Monsters["test_lair/test_location/test_population/spawn_1"] = CreateMonsterInZone(
					"test_zone",
					"test_lair/test_location/test_population/spawn_1",
					testMonster(t, "wolf"),
					Position{X: 7, Y: 7},
				)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := newMonsterLairTestState()
			definition := cloneMonsterLairDefinition(valid)
			if test.mutate != nil {
				test.mutate(state, &definition)
			}
			beforeLairs := cloneRuntimeLairMap(state.MonsterLairs)
			beforeMonsters := cloneRuntimeMonsterMap(state.Monsters)
			definitions := []MonsterLairDefinition{definition}
			if test.definitions != nil {
				definitions = test.definitions(definition)
			}

			err := state.InitializeMonsterLairs(definitions, testMonsterRegistry(t), time.UnixMilli(1))
			if err == nil {
				t.Fatal("expected invalid monster lair definition to fail")
			}
			if !reflect.DeepEqual(state.MonsterLairs, beforeLairs) {
				t.Fatalf("failed initialization changed lairs: before=%+v after=%+v", beforeLairs, state.MonsterLairs)
			}
			if !reflect.DeepEqual(state.Monsters, beforeMonsters) {
				t.Fatalf("failed initialization changed monsters: before=%+v after=%+v", beforeMonsters, state.Monsters)
			}
		})
	}
}

func TestInitializeMonsterLairsRejectsRepeatedInitialization(t *testing.T) {
	state := newMonsterLairTestState()
	definition := testMonsterLairDefinition()
	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), time.UnixMilli(1)); err != nil {
		t.Fatal(err)
	}
	beforeLairs := state.MonsterLairCopies()
	beforeMonsters := cloneRuntimeMonsterMap(state.Monsters)
	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), time.UnixMilli(2)); err == nil {
		t.Fatal("repeated initialization must fail")
	}
	if !reflect.DeepEqual(state.MonsterLairCopies(), beforeLairs) ||
		!reflect.DeepEqual(state.Monsters, beforeMonsters) {
		t.Fatal("repeated initialization changed runtime state")
	}
}

func TestInitializeMonsterLairsRejectsNilRegistryWithoutMutation(t *testing.T) {
	state := newMonsterLairTestState()
	definition := testMonsterLairDefinition()
	if err := state.InitializeMonsterLairs(
		[]MonsterLairDefinition{definition},
		nil,
		time.UnixMilli(1),
	); err == nil {
		t.Fatal("nil monster registry must fail")
	}
	if len(state.MonsterLairs) != 0 || len(state.Monsters) != 0 {
		t.Fatalf("nil registry changed runtime state: lairs=%v monsters=%v", state.MonsterLairs, state.Monsters)
	}
	if err := state.InitializeMonsterLairs(
		[]MonsterLairDefinition{definition},
		testMonsterRegistry(t),
		time.UnixMilli(1),
	); err != nil {
		t.Fatalf("nil-registry failure marked lairs initialized: %v", err)
	}
}

func TestInitializeMonsterLairsAcceptsAnEmptyInstallationExactlyOnce(t *testing.T) {
	state := newMonsterLairTestState()
	if err := state.InitializeMonsterLairs(nil, testMonsterRegistry(t), time.UnixMilli(1)); err != nil {
		t.Fatal(err)
	}
	if len(state.MonsterLairs) != 0 || len(state.Monsters) != 0 {
		t.Fatalf("empty installation created runtime state: lairs=%v monsters=%v", state.MonsterLairs, state.Monsters)
	}
	if err := state.InitializeMonsterLairs(nil, testMonsterRegistry(t), time.UnixMilli(2)); err == nil {
		t.Fatal("empty installation must still be one-time")
	}
}

func TestInitializeMonsterLairIDsDoNotDependOnSpawnArrayOrder(t *testing.T) {
	firstState := newMonsterLairTestState()
	firstDefinition := testMonsterLairDefinition()
	if err := firstState.InitializeMonsterLairs(
		[]MonsterLairDefinition{firstDefinition},
		testMonsterRegistry(t),
		time.UnixMilli(1),
	); err != nil {
		t.Fatal(err)
	}

	secondState := newMonsterLairTestState()
	secondDefinition := cloneMonsterLairDefinition(firstDefinition)
	spawns := secondDefinition.Locations[0].Populations[0].SpawnPoints
	spawns[0], spawns[1] = spawns[1], spawns[0]
	if err := secondState.InitializeMonsterLairs(
		[]MonsterLairDefinition{secondDefinition},
		testMonsterRegistry(t),
		time.UnixMilli(1),
	); err != nil {
		t.Fatal(err)
	}

	firstIDs := make([]string, 0, len(firstState.Monsters))
	secondIDs := make([]string, 0, len(secondState.Monsters))
	for monsterID := range firstState.Monsters {
		firstIDs = append(firstIDs, monsterID)
	}
	for monsterID := range secondState.Monsters {
		secondIDs = append(secondIDs, monsterID)
	}
	sort.Strings(firstIDs)
	sort.Strings(secondIDs)
	if !reflect.DeepEqual(firstIDs, secondIDs) {
		t.Fatalf("spawn reordering changed IDs: first=%v second=%v", firstIDs, secondIDs)
	}
}

func TestUpdateMonsterLairsUsesIndependentDeadlinesAndStableSlots(t *testing.T) {
	state := newMonsterLairTestState()
	definition := testMonsterLairDefinition()
	t0 := time.Date(2026, 7, 24, 15, 0, 0, 0, time.UTC)
	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), t0); err != nil {
		t.Fatal(err)
	}

	firstID := "test_lair/test_location/test_population/spawn_1"
	secondID := "test_lair/test_location/test_population/spawn_2"
	state.Monsters[firstID].CurrentHP = 0
	state.Monsters[firstID].State = MonsterStateDead
	state.Players["selected"] = &RuntimePlayer{PlayerID: "selected", SelectedTargetID: firstID}
	state.Players["unrelated"] = &RuntimePlayer{PlayerID: "unrelated", SelectedTargetID: secondID}

	if !state.UpdateMonsterLairs(t0) {
		t.Fatal("dead monster removal must report a changed roster")
	}
	if _, exists := state.Monsters[firstID]; exists {
		t.Fatal("dead monster was not removed")
	}
	if state.Players["selected"].SelectedTargetID != "" ||
		state.Players["unrelated"].SelectedTargetID != secondID {
		t.Fatalf("target cleanup was not scoped: %+v", state.Players)
	}
	firstDeadline := state.MonsterLairCopies()[0].Locations[0].Slots[0].RespawnAtUnixMilli
	if firstDeadline != t0.Add(10*time.Second).UnixMilli() {
		t.Fatalf("first deadline=%d want=%d", firstDeadline, t0.Add(10*time.Second).UnixMilli())
	}

	secondObservation := t0.Add(3 * time.Second)
	state.Monsters[secondID].CurrentHP = 0
	state.Monsters[secondID].State = MonsterStateDead
	if !state.UpdateMonsterLairs(secondObservation) {
		t.Fatal("second dead monster removal must report a changed roster")
	}
	secondDeadline := state.MonsterLairCopies()[0].Locations[0].Slots[1].RespawnAtUnixMilli
	if secondDeadline != secondObservation.Add(10*time.Second).UnixMilli() {
		t.Fatalf("second deadline=%d want=%d", secondDeadline, secondObservation.Add(10*time.Second).UnixMilli())
	}

	if state.UpdateMonsterLairs(t0.Add(9999 * time.Millisecond)) {
		t.Fatal("tick before a deadline changed the roster")
	}
	if len(state.Monsters) != 0 {
		t.Fatalf("monsters respawned before their deadlines: %+v", state.Monsters)
	}

	firstDue := t0.Add(10 * time.Second)
	if !state.UpdateMonsterLairs(firstDue) {
		t.Fatal("due respawn must report a changed roster")
	}
	first := state.Monsters[firstID]
	if first == nil ||
		first.MonsterID != firstID ||
		first.Position != (Position{X: 1, Y: 1}) ||
		first.SpawnPosition != (Position{X: 1, Y: 1}) ||
		first.CurrentHP != first.Stats.MaxHP ||
		first.State != MonsterStateIdle ||
		len(first.ActiveEffects) != 0 ||
		first.LastAttackUnix != 0 ||
		first.WanderTarget != nil ||
		first.NextWanderUnix < firstDue.UnixMilli()+wanderIntervalMs ||
		first.LairID != "test_lair" ||
		first.RespawnLocationID != "test_location" ||
		first.RespawnSlotID != firstID {
		t.Fatalf("unexpected respawned monster: %+v", first)
	}
	if _, exists := state.Monsters[secondID]; exists {
		t.Fatal("second slot respawned at the first slot's deadline")
	}

	secondDue := secondObservation.Add(10 * time.Second)
	if !state.UpdateMonsterLairs(secondDue) {
		t.Fatal("second due respawn must report a changed roster")
	}
	if len(state.Monsters) != 2 {
		t.Fatalf("expected both slots restored, got %+v", state.Monsters)
	}
	if state.UpdateMonsterLairs(secondDue.Add(time.Second)) || len(state.Monsters) != 2 {
		t.Fatalf("repeated due tick created a duplicate or change: %+v", state.Monsters)
	}
	for _, slot := range state.MonsterLairCopies()[0].Locations[0].Slots {
		if slot.RespawnAtUnixMilli != 0 {
			t.Fatalf("restored slot retained deadline: %+v", slot)
		}
	}
}

func TestUpdateMonsterLairsRecoversUnexpectedRemovalAfterDelay(t *testing.T) {
	state := newMonsterLairTestState()
	definition := testMonsterLairDefinition()
	definition.Locations[0].Populations[0].SpawnPoints =
		definition.Locations[0].Populations[0].SpawnPoints[:1]
	now := time.UnixMilli(1000)
	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), now); err != nil {
		t.Fatal(err)
	}
	monsterID := "test_lair/test_location/test_population/spawn_1"
	delete(state.Monsters, monsterID)

	if state.UpdateMonsterLairs(now) {
		t.Fatal("scheduling an already-absent slot should not report a new roster mutation")
	}
	deadline := state.MonsterLairCopies()[0].Locations[0].Slots[0].RespawnAtUnixMilli
	if deadline != now.Add(10*time.Second).UnixMilli() {
		t.Fatalf("unexpected recovery deadline: %d", deadline)
	}
	if state.UpdateMonsterLairs(now.Add(9999 * time.Millisecond)) {
		t.Fatal("unexpected removal recovered before its deadline")
	}
	if !state.UpdateMonsterLairs(now.Add(10*time.Second)) || state.Monsters[monsterID] == nil {
		t.Fatal("unexpected removal did not recover at its deadline")
	}

	state.MonsterLairs["test_lair"].Locations[0].Slots[0].RespawnAtUnixMilli = now.Add(time.Hour).UnixMilli()
	if state.UpdateMonsterLairs(now.Add(11 * time.Second)) {
		t.Fatal("clearing a stale live-slot deadline must not report a roster change")
	}
	if state.MonsterLairCopies()[0].Locations[0].Slots[0].RespawnAtUnixMilli != 0 {
		t.Fatal("live slot retained a stale respawn deadline")
	}
}

func TestUpdateMonsterLairsRespawnsDespiteRuntimeOccupancy(t *testing.T) {
	tests := []struct {
		name     string
		occupy   func(*State, Position)
		canLeave func(*State, *RuntimeMonster) bool
	}{
		{
			name: "player",
			occupy: func(state *State, position Position) {
				state.Players["camper"] = &RuntimePlayer{
					PlayerID:  "camper",
					ZoneID:    "test_zone",
					Position:  position,
					CurrentHP: 1,
				}
			},
			canLeave: func(state *State, monster *RuntimeMonster) bool {
				return canMonsterMoveTo(
					monster,
					Position{X: monster.Position.X + 0.1, Y: monster.Position.Y},
					state.Players,
					state.Monsters,
					state.NPCs,
					state.GameplayMaps["test_zone"],
				)
			},
		},
		{
			name: "monster",
			occupy: func(state *State, position Position) {
				other := CreateMonsterInZone("test_zone", "other", testMonster(t, "wolf"), Position{X: 7, Y: 7})
				other.Position = position
				state.Monsters[other.MonsterID] = other
			},
			canLeave: func(state *State, monster *RuntimeMonster) bool {
				return canMonsterMoveTo(
					monster,
					Position{X: monster.Position.X + 0.1, Y: monster.Position.Y},
					state.Players,
					state.Monsters,
					state.NPCs,
					state.GameplayMaps["test_zone"],
				)
			},
		},
		{
			name: "NPC",
			occupy: func(state *State, position Position) {
				state.NPCs["npc"] = &RuntimeNPC{
					PlacementID: "npc",
					NPCID:       "npc",
					ZoneID:      "test_zone",
					Position:    position,
					BodyRadius:  0.35,
				}
			},
			canLeave: func(state *State, monster *RuntimeMonster) bool {
				return canMonsterMoveTo(
					monster,
					Position{X: monster.Position.X + 0.1, Y: monster.Position.Y},
					state.Players,
					state.Monsters,
					state.NPCs,
					state.GameplayMaps["test_zone"],
				)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := newMonsterLairTestState()
			definition := testMonsterLairDefinition()
			definition.Locations[0].Populations[0].SpawnPoints =
				definition.Locations[0].Populations[0].SpawnPoints[:1]
			t0 := time.UnixMilli(1000)
			if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), t0); err != nil {
				t.Fatal(err)
			}
			monsterID := "test_lair/test_location/test_population/spawn_1"
			state.Monsters[monsterID].CurrentHP = 0
			state.Monsters[monsterID].State = MonsterStateDead
			if !state.UpdateMonsterLairs(t0) {
				t.Fatal("dead monster was not removed")
			}

			spawn := Position{X: 1, Y: 1}
			test.occupy(state, spawn)
			due := t0.Add(10 * time.Second)
			if !state.UpdateMonsterLairs(due) {
				t.Fatal("occupied due slot did not respawn")
			}
			respawned := state.Monsters[monsterID]
			if respawned == nil || respawned.Position != spawn {
				t.Fatalf("occupied due slot moved or omitted its spawn: %+v", respawned)
			}
			if state.MonsterLairCopies()[0].Locations[0].Slots[0].RespawnAtUnixMilli != 0 {
				t.Fatal("occupied due slot retained a retry deadline")
			}
			if !test.canLeave(state, respawned) {
				t.Fatal("existing moving-apart collision behavior did not permit separation")
			}
		})
	}
}

func TestMonsterZoneIDsIncludesDeadMonstersAndEmptyLairZones(t *testing.T) {
	state := NewState()
	state.Monsters["living"] = CreateMonsterInZone("zone_b", "living", testMonster(t, "slime"), Position{})
	dead := CreateMonsterInZone("zone_a", "dead", testMonster(t, "wolf"), Position{})
	dead.CurrentHP = 0
	dead.State = MonsterStateDead
	state.Monsters["dead"] = dead
	state.Monsters["nil"] = nil
	state.Monsters["empty"] = &RuntimeMonster{}
	state.MonsterLairs["lair"] = &RuntimeMonsterLair{LairID: "lair", ZoneID: "zone_c"}
	state.MonsterLairs["nil"] = nil
	state.MonsterLairs["empty"] = &RuntimeMonsterLair{}

	got := state.MonsterZoneIDs()
	want := []string{"zone_a", "zone_b", "zone_c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MonsterZoneIDs()=%v want=%v", got, want)
	}
}

func TestMonsterRespawnRetainsInstalledSlotStats(t *testing.T) {
	state := newMonsterLairTestState()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1_000)
	definition := testMonsterLairDefinition()
	if err := state.InitializeMonsterLairs(
		[]MonsterLairDefinition{definition},
		registry.Monsters(),
		now,
	); err != nil {
		t.Fatal(err)
	}
	monsterID := "test_lair/test_location/test_population/spawn_1"
	installed, _ := registry.Monsters().Get("slime")
	live := state.Monsters[monsterID]
	live.Stats.MaxHP = 999
	live.CurrentHP = 0
	live.State = MonsterStateDead

	state.UpdateMonsterLairsWithChanges(now)
	state.UpdateMonsterLairsWithChanges(now.Add(10 * time.Second))
	respawned := state.Monsters[monsterID]
	if respawned == nil ||
		!reflect.DeepEqual(respawned.Stats, installed.Stats) ||
		respawned.CurrentHP != installed.Stats.MaxHP {
		t.Fatalf(
			"respawn did not retain installed slot stats: %+v",
			respawned,
		)
	}
}

func newMonsterLairTestState() *State {
	state := NewState()
	state.SetGameplayMaps(map[string]*GameplayMap{
		"test_zone": testGameplayMap("test_zone", []Cell{
			{X: 1, Y: 1},
			{X: 2, Y: 1},
			{X: 3, Y: 1},
			{X: 4, Y: 1},
			{X: 5, Y: 1},
			{X: 6, Y: 1},
			{X: 7, Y: 7},
		}),
	})
	return state
}

func testMonsterLairDefinition() MonsterLairDefinition {
	return MonsterLairDefinition{
		LairID:   "test_lair",
		ZoneID:   "test_zone",
		Position: Position{X: 2, Y: 1},
		Locations: []MonsterRespawnLocationDefinition{{
			LocationID: "test_location",
			Position:   Position{X: 2, Y: 1},
			Populations: []MonsterPopulationDefinition{{
				PopulationID: "test_population",
				MonsterID:    "slime",
				RespawnDelay: 10 * time.Second,
				SpawnPoints: []MonsterSpawnPointDefinition{
					{SpawnPointID: "spawn_1", Position: Position{X: 1, Y: 1}},
					{SpawnPointID: "spawn_2", Position: Position{X: 3, Y: 1}},
				},
			}},
		}},
	}
}

func cloneMonsterLairDefinition(definition MonsterLairDefinition) MonsterLairDefinition {
	clone := definition
	clone.Locations = make([]MonsterRespawnLocationDefinition, len(definition.Locations))
	for locationIndex, location := range definition.Locations {
		clone.Locations[locationIndex] = location
		clone.Locations[locationIndex].Populations =
			make([]MonsterPopulationDefinition, len(location.Populations))
		for populationIndex, population := range location.Populations {
			clone.Locations[locationIndex].Populations[populationIndex] = population
			clone.Locations[locationIndex].Populations[populationIndex].SpawnPoints =
				append([]MonsterSpawnPointDefinition(nil), population.SpawnPoints...)
		}
	}
	return clone
}

func cloneRuntimeLairMap(source map[string]*RuntimeMonsterLair) map[string]*RuntimeMonsterLair {
	clone := make(map[string]*RuntimeMonsterLair, len(source))
	for lairID, lair := range source {
		if lair == nil {
			clone[lairID] = nil
			continue
		}
		lairCopy := *lair
		lairCopy.Locations = make([]RuntimeMonsterRespawnLocation, len(lair.Locations))
		for locationIndex, location := range lair.Locations {
			lairCopy.Locations[locationIndex] = location
			lairCopy.Locations[locationIndex].Slots =
				append([]RuntimeMonsterSpawnSlot(nil), location.Slots...)
		}
		clone[lairID] = &lairCopy
	}
	return clone
}

func cloneRuntimeMonsterMap(source map[string]*RuntimeMonster) map[string]*RuntimeMonster {
	clone := make(map[string]*RuntimeMonster, len(source))
	for monsterID, monster := range source {
		if monster == nil {
			clone[monsterID] = nil
			continue
		}
		monsterCopy := *monster
		monsterCopy.ActiveEffects = append([]MonsterStatusEffect(nil), monster.ActiveEffects...)
		clone[monsterID] = &monsterCopy
	}
	return clone
}

func TestMonsterLairValidationErrorsNameTheirContext(t *testing.T) {
	state := newMonsterLairTestState()
	definition := testMonsterLairDefinition()
	definition.Locations[0].Populations[0].RespawnDelay = 0
	err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), time.Time{})
	if err == nil ||
		!strings.Contains(err.Error(), "test_lair") ||
		!strings.Contains(err.Error(), "test_location") ||
		!strings.Contains(err.Error(), "test_population") {
		t.Fatalf("validation error lacks authored context: %v", err)
	}
}
