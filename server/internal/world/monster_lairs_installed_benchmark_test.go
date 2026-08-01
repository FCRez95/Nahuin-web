package world_test

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"nahuin/server/internal/world"
	"nahuin/server/internal/worldbundle"
)

func BenchmarkInstalledWorldMonsterLairInitialization(b *testing.B) {
	bundle := loadInstalledBenchmarkWorld(b)
	definitions := bundle.MonsterLairDefinitions()
	registry := bundle.ContentRegistry()
	maps := bundle.GameplayMaps()

	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		state := world.NewState()
		if err := state.SetGameplayMaps(maps); err != nil {
			b.Fatal(err)
		}
		if err := state.InitializeNPCs(
			world.DefaultRookGuardNPCPlacements(),
			registry,
		); err != nil {
			b.Fatal(err)
		}
		if err := state.InitializeMonsterLairs(
			definitions,
			registry.Monsters(),
			time.UnixMilli(1_000),
		); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInstalledWorldMonsterLairReconciliation(b *testing.B) {
	bundle := loadInstalledBenchmarkWorld(b)
	state := world.NewState()
	if err := state.SetGameplayMaps(bundle.GameplayMaps()); err != nil {
		b.Fatal(err)
	}
	if err := state.InitializeNPCs(
		world.DefaultRookGuardNPCPlacements(),
		bundle.ContentRegistry(),
	); err != nil {
		b.Fatal(err)
	}
	if err := state.InitializeMonsterLairs(
		bundle.MonsterLairDefinitions(),
		bundle.ContentRegistry().Monsters(),
		time.UnixMilli(1_000),
	); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		state.UpdateMonsterLairs(time.UnixMilli(int64(1_001 + iteration)))
	}
}

func loadInstalledBenchmarkWorld(b *testing.B) *worldbundle.LoadedBundle {
	b.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		b.Fatal("locate installed world benchmark")
	}
	bundle, err := worldbundle.LoadFile(filepath.Join(
		filepath.Dir(filename),
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	))
	if err != nil {
		b.Fatal(err)
	}
	return bundle
}
