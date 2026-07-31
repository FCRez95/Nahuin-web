package world

import (
	"math"
	"reflect"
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

	expectedIDs := []string{"test_lair/test_location/slime/1", "test_lair/test_location/slime/2"}
	for index, monsterID := range expectedIDs {
		monster := state.Monsters[monsterID]
		if monster == nil {
			t.Fatalf("missing initial monster %q", monsterID)
		}
		if monster.MonsterID != monsterID ||
			monster.ZoneID != "test_zone" ||
			monster.MonsterType != "slime" ||
			monster.Position != definition.Locations[0].Populations[0].SpawnPositions[index] ||
			monster.SpawnPosition != definition.Locations[0].Populations[0].SpawnPositions[index] ||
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
		len(copies[0].Locations) != 1 ||
		len(copies[0].Locations[0].Slots) != 2 {
		t.Fatalf("unexpected lair copies: %+v", copies)
	}
	for index, slot := range copies[0].Locations[0].Slots {
		if slot.SlotID != expectedIDs[index] ||
			slot.MonsterID != expectedIDs[index] ||
			slot.MonsterType != "slime" ||
			slot.SpawnPosition != definition.Locations[0].Populations[0].SpawnPositions[index] ||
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
			name:        "empty definitions",
			definitions: func(MonsterLairDefinition) []MonsterLairDefinition { return nil },
		},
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
			name: "empty populations",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations = nil
			},
		},
		{
			name: "invalid monster type ID",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].MonsterType = "bad/type"
			},
		},
		{
			name: "duplicate monster type in location",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations = append(
					definition.Locations[0].Populations,
					definition.Locations[0].Populations[0],
				)
			},
		},
		{
			name: "unknown monster type",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].MonsterType = "dragon"
			},
		},
		{
			name: "nonpositive maximum",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].Maximum = 0
			},
		},
		{
			name: "nonpositive delay",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].RespawnDelay = 0
			},
		},
		{
			name: "maximum position mismatch",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].Maximum = 1
			},
		},
		{
			name: "NaN coordinate",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPositions[0].X = math.NaN()
			},
		},
		{
			name: "infinite coordinate",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPositions[0].Y = math.Inf(1)
			},
		},
		{
			name: "blocked position",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPositions[0] = Position{X: 99, Y: 99}
			},
		},
		{
			name: "duplicate authored position",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPositions[1] =
					definition.Locations[0].Populations[0].SpawnPositions[0]
			},
		},
		{
			name: "overlapping authored positions",
			mutate: func(_ *State, definition *MonsterLairDefinition) {
				definition.Locations[0].Populations[0].SpawnPositions[1] = Position{X: 1.5, Y: 1}
			},
		},
		{
			name: "living player overlap",
			mutate: func(state *State, definition *MonsterLairDefinition) {
				state.Players["player"] = &RuntimePlayer{
					PlayerID:  "player",
					ZoneID:    "test_zone",
					Position:  definition.Locations[0].Populations[0].SpawnPositions[0],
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
					definition.Locations[0].Populations[0].SpawnPositions[0],
				)
				state.Monsters[monster.MonsterID] = monster
			},
		},
		{
			name: "NPC overlap",
			mutate: func(state *State, definition *MonsterLairDefinition) {
				state.NPCs["npc"] = &RuntimeNPC{
					NPCID:      "npc",
					ZoneID:     "test_zone",
					Position:   definition.Locations[0].Populations[0].SpawnPositions[0],
					BodyRadius: 0.35,
				}
			},
		},
		{
			name: "generated monster ID collision",
			mutate: func(state *State, _ *MonsterLairDefinition) {
				state.Monsters["test_lair/test_location/slime/1"] = CreateMonsterInZone(
					"test_zone",
					"test_lair/test_location/slime/1",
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

func TestUpdateMonsterLairsUsesIndependentDeadlinesAndStableSlots(t *testing.T) {
	state := newMonsterLairTestState()
	definition := testMonsterLairDefinition()
	t0 := time.Date(2026, 7, 24, 15, 0, 0, 0, time.UTC)
	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), t0); err != nil {
		t.Fatal(err)
	}

	firstID := "test_lair/test_location/slime/1"
	secondID := "test_lair/test_location/slime/2"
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
	definition.Locations[0].Populations[0].Maximum = 1
	definition.Locations[0].Populations[0].SpawnPositions =
		definition.Locations[0].Populations[0].SpawnPositions[:1]
	now := time.UnixMilli(1000)
	if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), now); err != nil {
		t.Fatal(err)
	}
	monsterID := "test_lair/test_location/slime/1"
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
					NPCID:      "npc",
					ZoneID:     "test_zone",
					Position:   position,
					BodyRadius: 0.35,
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
			definition.Locations[0].Populations[0].Maximum = 1
			definition.Locations[0].Populations[0].SpawnPositions =
				definition.Locations[0].Populations[0].SpawnPositions[:1]
			t0 := time.UnixMilli(1000)
			if err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), t0); err != nil {
				t.Fatal(err)
			}
			monsterID := "test_lair/test_location/slime/1"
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

func TestDefaultRookGuardMonsterLairsReturnsExactFreshDefinitions(t *testing.T) {
	definitions := DefaultRookGuardMonsterLairs()
	if len(definitions) != 2 {
		t.Fatalf("expected two default lairs, got %+v", definitions)
	}
	expected := []struct {
		lairID      string
		monsterType string
		locations   []monsterLairLocationCenter
	}{
		{
			lairID:      "rookguard_slime_lair",
			monsterType: "slime",
			locations: []monsterLairLocationCenter{
				{locationID: "slime_west", position: Position{X: 3, Y: 34}},
				{locationID: "slime_east", position: Position{X: 10, Y: 34}},
				{locationID: "slime_north", position: Position{X: 6, Y: 38}},
			},
		},
		{
			lairID:      "rookguard_wolf_lair",
			monsterType: "wolf",
			locations: []monsterLairLocationCenter{
				{locationID: "wolf_north", position: Position{X: 45, Y: 7}},
			},
		},
	}
	for lairIndex, expectedLair := range expected {
		definition := definitions[lairIndex]
		if definition.LairID != expectedLair.lairID ||
			definition.ZoneID != ZoneRookGuard2 ||
			len(definition.Locations) != len(expectedLair.locations) {
			t.Fatalf("unexpected default lair %d: %+v", lairIndex, definition)
		}
		for locationIndex, center := range expectedLair.locations {
			location := definition.Locations[locationIndex]
			if location.LocationID != center.locationID || len(location.Populations) != 1 {
				t.Fatalf("unexpected location %d/%d: %+v", lairIndex, locationIndex, location)
			}
			population := location.Populations[0]
			wantPositions := []Position{
				center.position,
				{X: center.position.X - 1, Y: center.position.Y},
				{X: center.position.X + 1, Y: center.position.Y},
				{X: center.position.X, Y: center.position.Y - 1},
				{X: center.position.X, Y: center.position.Y + 1},
			}
			if population.MonsterType != expectedLair.monsterType ||
				population.Maximum != 5 ||
				population.RespawnDelay != 10*time.Second ||
				!reflect.DeepEqual(population.SpawnPositions, wantPositions) {
				t.Fatalf("unexpected default population %d/%d: %+v", lairIndex, locationIndex, population)
			}
		}
	}

	definitions[0].Locations[0].Populations[0].SpawnPositions[0] = Position{X: 999, Y: 999}
	fresh := DefaultRookGuardMonsterLairs()
	if fresh[0].Locations[0].Populations[0].SpawnPositions[0] != (Position{X: 3, Y: 34}) {
		t.Fatal("default lair definitions share nested slices between calls")
	}
}

func TestCanonicalRookGuardMonsterLairsInitializeAgainstRealMapAndNPCs(t *testing.T) {
	state := NewState()
	installRealRookGuardStageTwoMap(t, state)
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if err := state.InitializeNPCs(registry); err != nil {
		t.Fatal(err)
	}
	if err := state.InitializeMonsterLairs(DefaultRookGuardMonsterLairs(), registry.Monsters(), time.UnixMilli(1000)); err != nil {
		t.Fatal(err)
	}

	lairs := state.MonsterLairCopies()
	if len(lairs) != 2 || len(state.Monsters) != 20 {
		t.Fatalf("expected two lairs and twenty monsters, got lairs=%+v monsters=%d", lairs, len(state.Monsters))
	}
	typeCounts := map[string]int{}
	locationCounts := map[string]int{}
	monsters := state.MonsterCopiesInZone(ZoneRookGuard2)
	gameplayMap := state.GameplayMapForZone(ZoneRookGuard2)
	npcs := state.NPCCopiesInZone(ZoneRookGuard2)
	for index, monster := range monsters {
		typeCounts[monster.MonsterType]++
		locationCounts[monster.RespawnLocationID]++
		definition, ok := registry.Monsters().Get(monster.MonsterType)
		if !ok || !reflect.DeepEqual(monster.Stats, definition.Stats) {
			t.Fatalf(
				"runtime monster %q does not use authored stats: got=%+v want=%+v",
				monster.MonsterID,
				monster.Stats,
				definition.Stats,
			)
		}
		if monster.LairID == "" ||
			monster.RespawnLocationID == "" ||
			monster.RespawnSlotID != monster.MonsterID ||
			monster.CurrentHP != monster.Stats.MaxHP ||
			monster.State != MonsterStateIdle ||
			monster.Position != monster.SpawnPosition ||
			!gameplayMap.IsWalkablePosition(monster.Position, monster.BodyRadius) {
			t.Fatalf("invalid canonical lair monster: %+v", monster)
		}
		for _, other := range monsters[index+1:] {
			if DistanceBetween(monster.Position, other.Position) < monster.BodyRadius+other.BodyRadius {
				t.Fatalf("canonical lair monsters overlap: %+v and %+v", monster, other)
			}
		}
		for _, npc := range npcs {
			if DistanceBetween(monster.Position, npc.Position) < monster.BodyRadius+npc.BodyRadius {
				t.Fatalf("canonical lair monster overlaps NPC: %+v and %+v", monster, npc)
			}
		}
	}
	if typeCounts["slime"] != 15 || typeCounts["wolf"] != 5 || len(typeCounts) != 2 {
		t.Fatalf("unexpected canonical monster type counts: %v", typeCounts)
	}
	if len(locationCounts) != 4 {
		t.Fatalf("expected four populated locations, got %v", locationCounts)
	}
	for locationID, count := range locationCounts {
		if count != 5 {
			t.Fatalf("location %q has %d monsters, want 5", locationID, count)
		}
	}
	for _, lair := range lairs {
		wantLocations := 3
		wantSlots := 15
		if lair.LairID == "rookguard_wolf_lair" {
			wantLocations = 1
			wantSlots = 5
		}
		if lair.ZoneID != ZoneRookGuard2 ||
			len(lair.Locations) != wantLocations {
			t.Fatalf("unexpected canonical runtime lair: %+v", lair)
		}
		slotCount := 0
		for _, location := range lair.Locations {
			if len(location.Slots) != 5 {
				t.Fatalf("canonical location does not contain five slots: %+v", location)
			}
			slotCount += len(location.Slots)
		}
		if slotCount != wantSlots {
			t.Fatalf(
				"canonical lair %q has %d slots, want %d",
				lair.LairID,
				slotCount,
				wantSlots,
			)
		}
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
	monsterID := "test_lair/test_location/slime/1"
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
		LairID: "test_lair",
		ZoneID: "test_zone",
		Locations: []MonsterRespawnLocationDefinition{{
			LocationID: "test_location",
			Populations: []MonsterPopulationDefinition{{
				MonsterType:    "slime",
				Maximum:        2,
				RespawnDelay:   10 * time.Second,
				SpawnPositions: []Position{{X: 1, Y: 1}, {X: 3, Y: 1}},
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
			clone.Locations[locationIndex].Populations[populationIndex].SpawnPositions =
				append([]Position(nil), population.SpawnPositions...)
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
	definition.Locations[0].Populations[0].Maximum = 0
	err := state.InitializeMonsterLairs([]MonsterLairDefinition{definition}, testMonsterRegistry(t), time.Time{})
	if err == nil ||
		!strings.Contains(err.Error(), "test_lair") ||
		!strings.Contains(err.Error(), "test_location") ||
		!strings.Contains(err.Error(), "slime") {
		t.Fatalf("validation error lacks authored context: %v", err)
	}
}
