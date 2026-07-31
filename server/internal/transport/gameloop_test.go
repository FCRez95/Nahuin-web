package transport

import (
	"net/http/httptest"
	"testing"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func TestMonsterLairRosterRemovalAndRespawnRemainBroadcastable(t *testing.T) {
	state := newTestWorldState(t)
	server := NewServer(state, installedTestRegistry(t))
	t0 := time.Date(2026, 7, 24, 18, 0, 0, 0, time.UTC)
	if err := state.InitializeMonsterLairs(
		world.DefaultRookGuardMonsterLairs(),
		server.Content.Monsters(),
		t0,
	); err != nil {
		t.Fatal(err)
	}

	monsterID := "rookguard_wolf_lair/wolf_north/wolf/1"
	for existingID := range state.Monsters {
		if existingID != monsterID {
			delete(state.Monsters, existingID)
		}
	}
	state.Monsters[monsterID].CurrentHP = 0
	state.Monsters[monsterID].State = world.MonsterStateDead

	if !server.State.UpdateMonsterLairs(t0) {
		t.Fatal("lair corpse removal did not mark the roster changed")
	}
	if !containsString(server.State.MonsterZoneIDs(), world.ZoneRookGuard2) {
		t.Fatalf("empty lair zone is not broadcast-discoverable: %v", server.State.MonsterZoneIDs())
	}
	removedMessage := protocol.BuildMonsterStateMessage(
		server.State.MonsterCopiesInZone(world.ZoneRookGuard2),
	)
	if removedMessage.Type != "monster_state" || len(removedMessage.Payload.Monsters) != 0 {
		t.Fatalf("corpse removal did not build a complete empty roster: %+v", removedMessage)
	}

	if !server.State.UpdateMonsterLairs(t0.Add(10 * time.Second)) {
		t.Fatal("due lair respawn did not mark the roster changed")
	}
	respawnedMessage := protocol.BuildMonsterStateMessage(
		server.State.MonsterCopiesInZone(world.ZoneRookGuard2),
	)
	if len(respawnedMessage.Payload.Monsters) != 20 {
		t.Fatalf("expected all independently scheduled slots to return, got %d", len(respawnedMessage.Payload.Monsters))
	}
	foundStableID := false
	for _, snapshot := range respawnedMessage.Payload.Monsters {
		if snapshot.MonsterID == monsterID &&
			snapshot.CurrentHP == snapshot.MaxHP &&
			snapshot.State == world.MonsterStateIdle {
			foundStableID = true
		}
	}
	if !foundStableID {
		t.Fatalf("due roster omitted the live stable ID %q", monsterID)
	}
}

func TestEnterWorldDoesNotCreateLegacyZoneOneMonsters(t *testing.T) {
	server := newTestServer(t)
	server.CharacterLoader = questTestLoader{players: map[string]*world.RuntimePlayer{
		"player": validTransportPlayer("player", "zone_1", world.Position{X: 23, Y: 23}),
	}}
	httpServer := httptest.NewServer(serverHandler(server))
	defer httpServer.Close()

	connection := dialAndEnter(t, httpServer.URL, "player")
	defer connection.CloseNow()
	if monsters := server.State.MonsterCopiesInZone("zone_1"); len(monsters) != 0 {
		t.Fatalf("entering legacy Zone 1 created retired monsters: %+v", monsters)
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
