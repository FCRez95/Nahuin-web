package combat

import (
	"testing"

	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

func TestProcessPreparedSpellCastConsumesPreparedSpellWithoutSpendingMana(t *testing.T) {
	state := world.NewState()
	player := &world.RuntimePlayer{
		PlayerID:         "player-1",
		Name:             "player-1",
		ZoneID:           "zone_1",
		Position:         world.Position{X: 1, Y: 1},
		CurrentHP:        100,
		CurrentMana:      3,
		SelectedTargetID: "monster-1",
		PreparedSpell: &magic.PreparedSpell{
			SpellID:         "fire_attack",
			DisplayName:     "Fire Attack",
			ManaCost:        10,
			Range:           10,
			CooldownSeconds: 2.5,
			DamageMin:       1,
			DamageMax:       1,
		},
	}
	state.AddOrUpdatePlayer(player)

	monster := world.CreateMonster("monster-1", "slime", world.Position{X: 1, Y: 1})
	if monster == nil {
		t.Fatal("expected monster")
	}
	state.Monsters[monster.MonsterID] = monster

	outcome, casted := ProcessPreparedSpellCast(state, player.PlayerID)
	if !casted {
		t.Fatal("expected spell to cast")
	}
	if outcome.SpellResult.Damage != 1 {
		t.Fatalf("expected deterministic spell damage 1, got %d", outcome.SpellResult.Damage)
	}

	playerCopy, ok := state.PlayerCopy(player.PlayerID)
	if !ok {
		t.Fatal("expected player copy")
	}
	if playerCopy.CurrentMana != 3 {
		t.Fatalf("expected mana to remain paid value 3, got %d", playerCopy.CurrentMana)
	}
	if playerCopy.PreparedSpell != nil {
		t.Fatalf("expected prepared spell to be cleared after cast, got %+v", playerCopy.PreparedSpell)
	}
}
