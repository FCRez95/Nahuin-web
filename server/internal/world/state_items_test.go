package world

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestPerformItemActionUsesCanonicalPotionAmountAndCapsHealing(t *testing.T) {
	defaultRegistry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definitions := defaultRegistry.Items().All()
	for index := range definitions {
		if definitions[index].ItemID == "weak_health_potion" {
			definitions[index].Consumable.HealthRestoreAmount = 17
		}
	}
	items, err := content.NewItemRegistry(definitions)
	if err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1_700_000_000_000)

	tests := []struct {
		name         string
		currentHP    int
		quantity     int
		wantRestored int
		wantQuantity int
	}{
		{name: "canonical partial heal", currentHP: 50, quantity: 2, wantRestored: 17, wantQuantity: 1},
		{name: "capped final heal", currentHP: 90, quantity: 1, wantRestored: 10, wantQuantity: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := NewState()
			player := itemActionTestPlayer()
			player.CurrentHP = test.currentHP
			player.Inventory = []character.InventoryItem{{
				InstanceID: "potion-stack", ItemID: "weak_health_potion", Quantity: test.quantity,
			}}
			state.Players[player.PlayerID] = player

			result, err := state.PerformItemAction(ItemActionRequest{
				PlayerID: player.PlayerID, Action: ItemActionUse, InventoryItemID: "potion-stack",
			}, items, now)
			if err != nil {
				t.Fatal(err)
			}
			if result.Action != ItemActionUse || result.ItemID != "weak_health_potion" ||
				result.HealthRestored != test.wantRestored ||
				result.Player.CurrentHP != test.currentHP+test.wantRestored ||
				!result.PublishSelf || result.PublishPublic ||
				result.RealtimeFacts.Player.CurrentHP != result.Player.CurrentHP ||
				result.MutationTimeUnix != now.UnixMilli() {
				t.Fatalf("unexpected use result: %+v", result)
			}
			live, _ := state.PlayerCopy(player.PlayerID)
			if live.CurrentHP != test.currentHP+test.wantRestored ||
				inventoryQuantity(live.Inventory, "weak_health_potion") != test.wantQuantity {
				t.Fatalf("unexpected live state: %+v", live)
			}

			result.Player.CurrentHP = 1
			if len(result.Player.Inventory) > 0 {
				result.Player.Inventory[0].Quantity = 99
			}
			detached, _ := state.PlayerCopy(player.PlayerID)
			if detached.CurrentHP == 1 ||
				(test.wantQuantity > 0 && detached.Inventory[0].Quantity == 99) {
				t.Fatal("item action result aliases live player state")
			}
		})
	}
}

func TestPerformItemActionUseFailuresDoNotMutatePlayer(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1_700_000_000_000)
	tests := []struct {
		name   string
		mutate func(*RuntimePlayer)
		items  *content.ItemRegistry
		stack  string
		want   error
	}{
		{name: "full life", mutate: func(player *RuntimePlayer) { player.CurrentHP = 100 }, stack: "potion-stack", want: ErrItemActionHealthFull},
		{name: "life above maximum", mutate: func(player *RuntimePlayer) { player.CurrentHP = 101 }, stack: "potion-stack", want: ErrItemActionHealthFull},
		{name: "dead player", mutate: func(player *RuntimePlayer) { player.CurrentHP = 0 }, stack: "potion-stack", want: ErrItemActionPlayerDead},
		{name: "missing stack", stack: "missing", want: ErrItemActionItemUnavailable},
		{name: "unknown definition", mutate: func(player *RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{InstanceID: "unknown", ItemID: "unknown", Quantity: 1}}
		}, stack: "unknown", want: ErrItemActionStateUnavailable},
		{name: "equipment cannot be used", stack: "axe-stack", want: ErrItemActionUnavailable},
		{name: "ingredient cannot be used", stack: "root-stack", want: ErrItemActionUnavailable},
		{name: "nil registry", items: nil, stack: "potion-stack", want: ErrItemActionStateUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := NewState()
			player := itemActionTestPlayer()
			if test.mutate != nil {
				test.mutate(player)
			}
			state.Players[player.PlayerID] = player
			before := copyRuntimePlayer(player)
			items := test.items
			if test.name != "nil registry" {
				items = registry.Items()
			}

			_, err := state.PerformItemAction(ItemActionRequest{
				PlayerID: player.PlayerID, Action: ItemActionUse, InventoryItemID: test.stack,
			}, items, now)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			after, _ := state.PlayerCopy(player.PlayerID)
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("failure mutated player:\nbefore=%+v\nafter=%+v", before, after)
			}
		})
	}

	var nilState *State
	if _, err := nilState.PerformItemAction(ItemActionRequest{}, registry.Items(), now); !errors.Is(err, ErrItemActionStateUnavailable) {
		t.Fatalf("nil state error = %v", err)
	}
	state := NewState()
	if _, err := state.PerformItemAction(ItemActionRequest{
		PlayerID: "missing", Action: ItemActionUse, InventoryItemID: "potion-stack",
	}, registry.Items(), now); !errors.Is(err, ErrItemActionPlayerNotFound) {
		t.Fatalf("missing player error = %v", err)
	}
}

func TestPerformItemActionEquipsUnequipsAndDisplacesAtomically(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	player := itemActionTestPlayer()
	player.Equipment.MainHand = "training_sword"
	state.Players[player.PlayerID] = player
	now := time.UnixMilli(1_700_000_000_000)

	equipped, err := state.PerformItemAction(ItemActionRequest{
		PlayerID: player.PlayerID, Action: ItemActionEquip,
		InventoryItemID: "axe-stack", EquipmentSlot: content.EquipmentSlotMainHand,
	}, registry.Items(), now)
	if err != nil {
		t.Fatal(err)
	}
	if equipped.ItemID != "training_axe" || equipped.EquipmentSlot != content.EquipmentSlotMainHand ||
		equipped.Player.Equipment.MainHand != "training_axe" ||
		inventoryQuantity(equipped.Player.Inventory, "training_axe") != 0 ||
		inventoryQuantity(equipped.Player.Inventory, "training_sword") != 1 {
		t.Fatalf("unexpected equip result: %+v", equipped)
	}

	unequipped, err := state.PerformItemAction(ItemActionRequest{
		PlayerID: player.PlayerID, Action: ItemActionUnequip,
		EquipmentSlot: content.EquipmentSlotMainHand,
	}, registry.Items(), now)
	if err != nil {
		t.Fatal(err)
	}
	if unequipped.ItemID != "training_axe" ||
		unequipped.Player.Equipment.MainHand != "" ||
		inventoryQuantity(unequipped.Player.Inventory, "training_axe") != 1 ||
		inventoryQuantity(unequipped.Player.Inventory, "training_sword") != 1 {
		t.Fatalf("unexpected unequip result: %+v", unequipped)
	}
}

func TestPerformItemActionEquipmentFailuresRollBack(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1_700_000_000_000)
	tests := []struct {
		name    string
		request ItemActionRequest
		mutate  func(*RuntimePlayer)
		want    error
	}{
		{
			name: "invalid slot",
			request: ItemActionRequest{
				Action: ItemActionEquip, InventoryItemID: "axe-stack", EquipmentSlot: content.EquipmentSlotHead,
			},
			want: ErrItemActionInvalidSlot,
		},
		{
			name: "unrecognized slot",
			request: ItemActionRequest{
				Action: ItemActionEquip, InventoryItemID: "axe-stack", EquipmentSlot: "unknown",
			},
			want: ErrItemActionInvalidSlot,
		},
		{
			name: "level requirement",
			request: ItemActionRequest{
				Action: ItemActionEquip, InventoryItemID: "axe-stack", EquipmentSlot: content.EquipmentSlotMainHand,
			},
			mutate: func(player *RuntimePlayer) { player.CharacterLevel.Level = 0 },
			want:   ErrItemActionLevelRequirement,
		},
		{
			name: "off-hand weapon skill requirement",
			request: ItemActionRequest{
				Action: ItemActionEquip, InventoryItemID: "sword-stack", EquipmentSlot: content.EquipmentSlotOffHand,
			},
			mutate: func(player *RuntimePlayer) {
				player.Equipment.OffHand = "wooden_shield"
				player.Inventory = append(player.Inventory, character.InventoryItem{
					InstanceID: "sword-stack",
					ItemID:     "training_sword",
					Quantity:   2,
				})
			},
			want: ErrItemActionSkillRequirement,
		},
		{
			name: "ingredient cannot equip",
			request: ItemActionRequest{
				Action: ItemActionEquip, InventoryItemID: "root-stack", EquipmentSlot: content.EquipmentSlotMainHand,
			},
			want: ErrItemActionUnavailable,
		},
		{
			name: "empty unequip slot",
			request: ItemActionRequest{
				Action: ItemActionUnequip, EquipmentSlot: content.EquipmentSlotOffHand,
			},
			want: ErrItemActionItemUnavailable,
		},
		{
			name: "displacement exceeds inventory limit",
			request: ItemActionRequest{
				Action: ItemActionEquip, InventoryItemID: "axe-stack", EquipmentSlot: content.EquipmentSlotMainHand,
			},
			mutate: func(player *RuntimePlayer) {
				player.Equipment.MainHand = "training_sword"
				player.Inventory = append(player.Inventory, character.InventoryItem{
					InstanceID: "sword-stack",
					ItemID:     "training_sword",
					Quantity:   character.MaxInventoryItemQuantity,
				})
			},
			want: ErrItemActionInventoryLimit,
		},
		{
			name: "unequip exceeds inventory limit",
			request: ItemActionRequest{
				Action: ItemActionUnequip, EquipmentSlot: content.EquipmentSlotOffHand,
			},
			mutate: func(player *RuntimePlayer) {
				player.Equipment.OffHand = "wooden_shield"
				player.Inventory = append(player.Inventory, character.InventoryItem{
					InstanceID: "shield-stack",
					ItemID:     "wooden_shield",
					Quantity:   character.MaxInventoryItemQuantity,
				})
			},
			want: ErrItemActionInventoryLimit,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := NewState()
			player := itemActionTestPlayer()
			if test.mutate != nil {
				test.mutate(player)
			}
			state.Players[player.PlayerID] = player
			before := copyRuntimePlayer(player)
			request := test.request
			request.PlayerID = player.PlayerID

			_, err := state.PerformItemAction(request, registry.Items(), now)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			after, _ := state.PlayerCopy(player.PlayerID)
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("failure mutated player:\nbefore=%+v\nafter=%+v", before, after)
			}
		})
	}
}

func TestPerformItemActionEquipsTwoTrainingSwordsWhenDualWieldingIsLearned(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	player := itemActionTestPlayer()
	player.Equipment.MainHand = "training_sword"
	player.Equipment.OffHand = "wooden_shield"
	player.Stats.Skills.DualWielding = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)
	player.Inventory = append(player.Inventory, character.InventoryItem{
		InstanceID: "sword-stack",
		ItemID:     "training_sword",
		Quantity:   1,
	})
	state.Players[player.PlayerID] = player

	result, err := state.PerformItemAction(ItemActionRequest{
		PlayerID:        player.PlayerID,
		Action:          ItemActionEquip,
		InventoryItemID: "sword-stack",
		EquipmentSlot:   content.EquipmentSlotOffHand,
	}, registry.Items(), time.UnixMilli(1_700_000_000_000))
	if err != nil {
		t.Fatal(err)
	}
	if result.Player.Equipment.MainHand != "training_sword" ||
		result.Player.Equipment.OffHand != "training_sword" ||
		inventoryQuantity(result.Player.Inventory, "training_sword") != 0 ||
		inventoryQuantity(result.Player.Inventory, "wooden_shield") != 1 {
		t.Fatalf("unexpected dual equip result: %+v", result.Player)
	}
}

func itemActionTestPlayer() *RuntimePlayer {
	return &RuntimePlayer{
		PlayerID:       "player",
		Name:           "Player",
		ZoneID:         ZoneRookGuard2,
		CurrentHP:      50,
		CurrentMana:    100,
		Stats:          character.NewBasePlayerStats(),
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Inventory: []character.InventoryItem{
			{InstanceID: "potion-stack", ItemID: "weak_health_potion", Quantity: 2},
			{InstanceID: "axe-stack", ItemID: "training_axe", Quantity: 1},
			{InstanceID: "root-stack", ItemID: "redvein_root", Quantity: 1},
		},
	}
}
