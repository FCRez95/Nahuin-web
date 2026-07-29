package combat

import (
	"testing"

	"nahuin/server/internal/world"
)

func TestPlayerAttackOutcomeDetachesRouteStateAndRenderAnchors(t *testing.T) {
	registry := defaultCombatRegistry(t)
	state, player, monster := combatState()
	player.Position = world.Position{X: 4, Y: 5}
	monster.Position = world.Position{X: 5, Y: 5}

	outcomes := processPlayerAutoAttacksWithRolls(
		state,
		registry,
		&sequenceRolls{values: []float64{0.99, 0.99, 0.99}},
	)
	if len(outcomes) != 1 || outcomes[0].AttackResult.Damage <= 0 {
		t.Fatalf("expected one damaging publication group: %+v", outcomes)
	}
	outcome := outcomes[0]
	if outcome.ZoneID != player.ZoneID || outcome.MutationTimeUnix <= 0 {
		t.Fatalf("publication scope = zone %q time %d", outcome.ZoneID, outcome.MutationTimeUnix)
	}
	if outcome.AttackResult.AttackerPosition != (world.Position{X: 4, Y: 5}) ||
		outcome.AttackResult.TargetPosition != (world.Position{X: 5, Y: 5}) {
		t.Fatalf("render anchors = %+v", outcome.AttackResult)
	}
	if len(outcome.Monsters) != 1 {
		t.Fatalf("changed monster projections = %+v", outcome.Monsters)
	}
	if !outcome.Version.Valid() ||
		outcome.Monsters[0].ReplicationVersion != outcome.Version {
		t.Fatalf("attack authority version = %+v monster=%+v", outcome.Version, outcome.Monsters[0])
	}
	for _, loot := range outcome.Loot {
		if loot.ReplicationVersion != outcome.Version {
			t.Fatalf("attack loot version = %+v, want %+v", loot.ReplicationVersion, outcome.Version)
		}
	}

	capturedHP := outcome.Monsters[0].CurrentHP
	capturedPosition := outcome.Monsters[0].Position
	monster.CurrentHP = 999
	monster.Position = world.Position{X: 99, Y: 99}
	monster.ActiveEffects = append(monster.ActiveEffects, world.MonsterStatusEffect{
		EffectType: world.MonsterStatusEffectBurn,
	})
	player.ZoneID = world.ZoneRookGuard2

	if outcome.ZoneID == player.ZoneID ||
		outcome.Monsters[0].CurrentHP != capturedHP ||
		outcome.Monsters[0].Position != capturedPosition ||
		len(outcome.Monsters[0].ActiveEffects) != 0 {
		t.Fatalf("publication group changed with resident state: %+v", outcome)
	}
}
