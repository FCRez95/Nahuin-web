package world

import (
	"reflect"
	"testing"

	"nahuin/server/internal/content"
)

func TestLootContainerCopiesInZoneFiltersSortsAndDetaches(t *testing.T) {
	state := NewState()
	allowedSlots := []content.EquipmentSlot{content.EquipmentSlotMainHand}
	equipment := &content.EquipmentDefinition{
		EquipmentType: content.EquipmentTypeWeapon,
		AllowedSlots:  allowedSlots,
	}
	consumable := &content.ConsumableDefinition{HealthRestoreAmount: 10}
	containerB := &LootContainer{
		ContainerID: "b",
		ZoneID:      ZoneRookGuard2,
		Items: []LootItemInstance{{
			InstanceID: "equipment",
			ItemID:     "weapon",
			Quantity:   1,
			Definition: content.ItemDefinition{
				ItemID:    "weapon",
				ItemKind:  content.ItemKindEquipment,
				Equipment: equipment,
			},
		}},
	}
	containerA := &LootContainer{
		ContainerID: "a",
		ZoneID:      ZoneRookGuard2,
		Items: []LootItemInstance{{
			InstanceID: "consumable",
			ItemID:     "potion",
			Quantity:   2,
			Definition: content.ItemDefinition{
				ItemID:     "potion",
				ItemKind:   content.ItemKindConsumable,
				Consumable: consumable,
			},
		}},
	}
	state.LootContainers = map[string]*LootContainer{
		"b":         containerB,
		"a":         containerA,
		"empty":     {ContainerID: "empty", ZoneID: ZoneRookGuard2},
		"other":     {ContainerID: "other", ZoneID: ZoneRookGuard1, Items: []LootItemInstance{{InstanceID: "other"}}},
		"nil-entry": nil,
	}

	copies := state.LootContainerCopiesInZone(ZoneRookGuard2)
	if len(copies) != 2 || copies[0].ContainerID != "a" || copies[1].ContainerID != "b" {
		t.Fatalf("unexpected deterministic zone copies: %+v", copies)
	}

	containerA.Items[0].InstanceID = "mutated"
	containerA.Items[0].Definition.Consumable.HealthRestoreAmount = 99
	containerB.Items[0].Definition.Equipment.AllowedSlots[0] = content.EquipmentSlotOffHand
	containerB.Items[0].Definition.Equipment.AttackPowerBonus = 50
	delete(state.LootContainers, "a")

	if copies[0].Items[0].InstanceID != "consumable" ||
		copies[0].Items[0].Definition.Consumable.HealthRestoreAmount != 10 {
		t.Fatalf("consumable copy mutated with resident state: %+v", copies[0])
	}
	if got := copies[1].Items[0].Definition.Equipment; got == nil ||
		!reflect.DeepEqual(got.AllowedSlots, []content.EquipmentSlot{
			content.EquipmentSlotMainHand,
		}) ||
		got.AttackPowerBonus != 0 {
		t.Fatalf("equipment copy mutated with resident state: %+v", got)
	}
}

func TestLootContainerCopiesInZoneReturnsEmptySlice(t *testing.T) {
	copies := NewState().LootContainerCopiesInZone(ZoneRookGuard2)
	if copies == nil || len(copies) != 0 {
		t.Fatalf("empty copies = %#v, want non-nil empty slice", copies)
	}
}
