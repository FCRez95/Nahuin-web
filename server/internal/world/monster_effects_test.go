package world

import (
	"testing"
	"time"
)

func TestMonsterMovementSpeedMultiplierAppliesSlowAndRoot(t *testing.T) {
	now := time.Now().UnixMilli()

	monster := &RuntimeMonster{
		ActiveEffects: []MonsterStatusEffect{{
			EffectType:    MonsterStatusEffectSlow,
			ExpiresAtUnix: now + 1000,
			SlowPercent:   12.5,
		}},
	}

	if got := MonsterMovementSpeedMultiplier(monster, now); got != 0.875 {
		t.Fatalf("expected slow multiplier 0.875, got %v", got)
	}

	monster.ActiveEffects = append(monster.ActiveEffects, MonsterStatusEffect{
		EffectType:    MonsterStatusEffectRoot,
		ExpiresAtUnix: now + 1000,
	})

	if got := MonsterMovementSpeedMultiplier(monster, now); got != 0 {
		t.Fatalf("expected active root to stop movement, got %v", got)
	}

	if got := MonsterMovementSpeedMultiplier(monster, now+1000); got != 1 {
		t.Fatalf("expected expired effects to be ignored, got %v", got)
	}
}

func TestPushMonsterAwayMovesAwayFromSource(t *testing.T) {
	monster := CreateMonster("monster-1", testMonster(t, "slime"), Position{X: 2, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	gameplayMap := testGameplayMap("zone_1", []Cell{
		{X: 3, Y: 1},
		{X: 4, Y: 1},
	})

	pushed := PushMonsterAway(
		monster,
		Position{X: 1, Y: 1},
		1.25,
		map[string]*RuntimePlayer{},
		map[string]*RuntimeMonster{monster.MonsterID: monster},
		map[string]*RuntimeNPC{},
		gameplayMap,
	)
	if !pushed {
		t.Fatal("expected push to succeed")
	}
	if monster.Position.X != 3.25 || monster.Position.Y != 1 {
		t.Fatalf("expected monster to move to x=3.25 y=1, got %+v", monster.Position)
	}
}

func TestPushMonsterAwayFailsClosedWithoutAMap(t *testing.T) {
	monster := CreateMonster("monster-1", testMonster(t, "slime"), Position{X: 2, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}

	if PushMonsterAway(
		monster,
		Position{X: 1, Y: 1},
		1.25,
		map[string]*RuntimePlayer{},
		map[string]*RuntimeMonster{monster.MonsterID: monster},
		map[string]*RuntimeNPC{},
		nil,
	) {
		t.Fatal("push without an installed zone map should fail")
	}
	if monster.Position != (Position{X: 2, Y: 1}) {
		t.Fatalf("failed push moved monster to %+v", monster.Position)
	}
}
