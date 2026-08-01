package transport

import (
	"testing"
	"time"

	"nahuin/server/internal/combat"
	"nahuin/server/internal/world"
)

func BenchmarkInstalledWorldMonsterGameLoopCycle(b *testing.B) {
	bundle := installedTestWorld(b)
	state := world.NewState()
	if err := state.SetGameplayMaps(bundle.GameplayMaps()); err != nil {
		b.Fatal(err)
	}
	registry := bundle.ContentRegistry()
	if err := state.InitializeNPCs(
		world.DefaultRookGuardNPCPlacements(),
		registry,
	); err != nil {
		b.Fatal(err)
	}
	if err := state.InitializeMonsterLairs(
		bundle.MonsterLairDefinitions(),
		registry.Monsters(),
		time.UnixMilli(1_000),
	); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		now := time.UnixMilli(int64(1_001 + iteration*150))
		combat.ProcessMonsterStatusEffects(state, registry)
		state.UpdateMonsterLairs(now)
		state.UpdateMonsterMovement(0.150)
		combat.ProcessMonsterAttacks(state, registry)
	}
}
