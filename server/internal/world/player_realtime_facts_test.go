package world

import (
	"math"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestPlayerRealtimeFactsUseEquipmentAdjustedPreTransientMovementBasis(t *testing.T) {
	items, err := content.NewItemRegistry([]content.ItemDefinition{{
		ItemID:      "running_boots",
		Name:        "Running Boots",
		Description: "Boots used to prove realtime movement projection parity.",
		ItemKind:    content.ItemKindEquipment,
		Equipment: &content.EquipmentDefinition{
			EquipmentType:   content.EquipmentTypeBoots,
			RequiredLevel:   1,
			AllowedSlots:    []content.EquipmentSlot{content.EquipmentSlotFeet},
			WeaponSkillType: content.WeaponSkillNone,
			SkillBonuses: content.SkillBonuses{
				Running: 4,
			},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}

	player := RuntimePlayer{
		PlayerID:       "player",
		Name:           "Player",
		ZoneID:         "zone",
		CharacterLevel: character.NewProgress(3, 1),
		Stats:          character.NewBasePlayerStats(),
		CurrentHP:      100,
		CurrentMana:    100,
	}
	player.Stats.Skills.Running = character.NewProgressPointer(6, 1)
	player.ActiveEffects = []PlayerStatusEffect{{
		EffectType:           PlayerStatusEffectBuff,
		ExpiresAtUnix:        2_000,
		MovementSpeedPercent: 25,
	}}

	unequipped := PlayerRealtimeFactsAt(player, items, 1_000)
	player.Equipment.Feet = "running_boots"
	equipped := PlayerRealtimeFactsAt(player, items, 1_000)

	if player.Stats.Skills.Running.Level != 6 {
		t.Fatalf("raw Running changed to %d", player.Stats.Skills.Running.Level)
	}
	if equipped.MovementSpeedBasis <= unequipped.MovementSpeedBasis {
		t.Fatalf(
			"equipment did not increase movement basis: unequipped=%v equipped=%v",
			unequipped.MovementSpeedBasis,
			equipped.MovementSpeedBasis,
		)
	}

	wantBasis := character.CalculatePlayerFinalBattleStats(
		player.Stats,
		player.CharacterLevel,
		player.Equipment,
		items,
	).MovementSpeed
	if math.Abs(equipped.MovementSpeedBasis-wantBasis) > 1e-12 {
		t.Fatalf("movement basis = %v, want %v", equipped.MovementSpeedBasis, wantBasis)
	}

	withTransient := PlayerFinalBattleStats(&player, items, 1_000).MovementSpeed
	if math.Abs(withTransient-equipped.MovementSpeedBasis*1.25) > 1e-12 {
		t.Fatalf(
			"transient modifier parity = %v, want basis %v * 1.25",
			withTransient,
			equipped.MovementSpeedBasis,
		)
	}

	player.Equipment.Feet = ""
	again := PlayerRealtimeFactsAt(player, items, 1_000)
	if math.Abs(again.MovementSpeedBasis-unequipped.MovementSpeedBasis) > 1e-12 {
		t.Fatalf(
			"unequip movement basis = %v, want %v",
			again.MovementSpeedBasis,
			unequipped.MovementSpeedBasis,
		)
	}
}

func TestPlayerRealtimeFactsAreDetached(t *testing.T) {
	player := RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.NewProgress(1, 1),
		Stats:          character.NewBasePlayerStats(),
		ActiveEffects: []PlayerStatusEffect{{
			EffectType:    PlayerStatusEffectBuff,
			ExpiresAtUnix: 2_000,
		}},
	}
	facts := PlayerRealtimeFactsAt(player, nil, 1_000)

	player.ActiveEffects[0].ExpiresAtUnix = 9_000
	if facts.Player.ActiveEffects[0].ExpiresAtUnix != 2_000 {
		t.Fatalf("facts retained caller slice: %+v", facts.Player.ActiveEffects)
	}
}
