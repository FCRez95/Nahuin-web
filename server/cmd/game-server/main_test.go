package main

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"

	"nahuin/server/internal/world"
	"nahuin/server/internal/worldbundle"
)

func TestStartupWorldBundleInstallationRejectsMissingAndInvalidArtifacts(
	t *testing.T,
) {
	missingPath := filepath.Join(t.TempDir(), "missing.json")
	if _, err := worldbundle.LoadFile(missingPath); err == nil {
		t.Fatal("missing World Bundle should fail before installation")
	}

	invalidPath := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(invalidPath, []byte(`{"schemaVersion":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worldbundle.LoadFile(invalidPath); err == nil {
		t.Fatal("invalid World Bundle should fail before installation")
	}

	if _, err := installWorldBundle(nil); err == nil {
		t.Fatal("nil World Bundle should fail installation")
	}
}

func TestStartupWorldBundleInstallationProvidesAllThreeMaps(t *testing.T) {
	activeWorld, err := worldbundle.LoadFile(filepath.Join(
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	state, err := installWorldBundle(activeWorld)
	if err != nil {
		t.Fatal(err)
	}

	for _, zoneID := range []string{
		world.ZoneRookGuard1,
		world.ZoneRookGuard2,
		"zone_1",
	} {
		if state.GameplayMapForZone(zoneID) == nil {
			t.Fatalf("installed registry is missing %q", zoneID)
		}
	}
	if state.GameplayMapForZone("unknown_zone") != nil {
		t.Fatal("unknown zone resolved through a fallback map")
	}
}

func TestStartupWorldBundleInitializesAllAuthoredMonsterLairs(t *testing.T) {
	activeWorld, err := worldbundle.LoadFile(filepath.Join(
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	state, err := installWorldBundle(activeWorld)
	if err != nil {
		t.Fatal(err)
	}
	registry := activeWorld.ContentRegistry()
	if err := state.InitializeNPCs(
		world.DefaultRookGuardNPCPlacements(),
		registry,
	); err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1_000)
	if err := state.InitializeMonsterLairs(activeWorld.MonsterLairDefinitions(), registry.Monsters(), now); err != nil {
		t.Fatal(err)
	}
	if len(state.MonsterLairCopies()) != 7 || len(state.MonsterCopies()) != 151 {
		t.Fatalf("startup installed lairs=%d monsters=%d", len(state.MonsterLairCopies()), len(state.MonsterCopies()))
	}

	typeCounts := map[string]int{}
	monsterIDs := make([]string, 0, 151)
	for _, monster := range state.MonsterCopies() {
		monsterIDs = append(monsterIDs, monster.MonsterID)
		typeCounts[monster.MonsterType]++
		definition, ok := registry.Monsters().Get(monster.MonsterType)
		if !ok || !reflect.DeepEqual(monster.Stats, definition.Stats) {
			t.Fatalf("monster %q does not retain bundle stats: %+v", monster.MonsterID, monster)
		}
		if monster.MonsterID != monster.RespawnSlotID || monster.CurrentHP != monster.Stats.MaxHP {
			t.Fatalf("monster %q has invalid startup lifecycle state: %+v", monster.MonsterID, monster)
		}
		if monster.ZoneID != world.ZoneRookGuard2 {
			t.Fatalf("authored monster %q initialized in unexpected zone %q", monster.MonsterID, monster.ZoneID)
		}
	}
	wantTypeCounts := map[string]int{"slime": 36, "wolf": 59, "rat": 21, "orc": 10, "troll": 25}
	if !reflect.DeepEqual(typeCounts, wantTypeCounts) {
		t.Fatalf("startup monster totals=%v want=%v", typeCounts, wantTypeCounts)
	}

	restarted, err := installWorldBundle(activeWorld)
	if err != nil {
		t.Fatal(err)
	}
	if err := restarted.InitializeNPCs(
		world.DefaultRookGuardNPCPlacements(),
		registry,
	); err != nil {
		t.Fatal(err)
	}
	if err := restarted.InitializeMonsterLairs(activeWorld.MonsterLairDefinitions(), registry.Monsters(), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	restartedIDs := make([]string, 0, 151)
	for _, monster := range restarted.MonsterCopies() {
		restartedIDs = append(restartedIDs, monster.MonsterID)
		if monster.CurrentHP != monster.Stats.MaxHP {
			t.Fatalf("restart did not reconstruct full-health monster: %+v", monster)
		}
	}
	sort.Strings(monsterIDs)
	sort.Strings(restartedIDs)
	if !reflect.DeepEqual(monsterIDs, restartedIDs) {
		t.Fatalf("restart changed authored monster identities")
	}
}
