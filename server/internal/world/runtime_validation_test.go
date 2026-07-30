package world

import (
	"math"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestValidateRuntimePlayerSnapshotRequiresRegistryCompatibleDurableState(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	valid := &RuntimePlayer{
		PlayerID:       "player",
		ZoneID:         "zone_1",
		Position:       Position{X: 1, Y: 2},
		CurrentHP:      100,
		CurrentMana:    100,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	}
	if err := ValidateRuntimePlayerSnapshot(registry, valid); err != nil {
		t.Fatalf("valid fresh player failed: %v", err)
	}
	running := *valid
	running.Stats = valid.Stats
	running.Stats.Skills.Running = character.NewProgressPointer(1, 50)
	running.RunningDistanceRemainder = 25
	if err := ValidateRuntimePlayerSnapshot(registry, &running); err != nil {
		t.Fatalf("valid Running remainder failed: %v", err)
	}

	tests := map[string]func(*RuntimePlayer){
		"NaN position":   func(player *RuntimePlayer) { player.Position.X = math.NaN() },
		"negative HP":    func(player *RuntimePlayer) { player.CurrentHP = -1 },
		"negative coins": func(player *RuntimePlayer) { player.Coins = -1 },
		"coins above maximum": func(player *RuntimePlayer) {
			player.Coins = MaxCharacterCoins + 1
		},
		"bad level": func(player *RuntimePlayer) { player.CharacterLevel.ExperienceToNext = 99 },
		"unknown item": func(player *RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{ItemID: "missing", Quantity: 1}}
		},
		"duplicate item": func(player *RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{ItemID: "cloth_boots", Quantity: 1}, {ItemID: "cloth_boots", Quantity: 1}}
		},
		"inventory above technical maximum": func(player *RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{
				InstanceID: "boots-stack",
				ItemID:     "cloth_boots",
				Quantity:   character.MaxInventoryItemQuantity + 1,
			}}
		},
		"unknown quest": func(player *RuntimePlayer) {
			player.Quests = []character.QuestProgress{{QuestID: "missing"}}
		},
		"remainder at bound": func(player *RuntimePlayer) { player.RunningDistanceRemainder = 100 },
		"unlearned remainder": func(player *RuntimePlayer) {
			player.RunningDistanceRemainder = 1
		},
		"unlearned off-hand weapon": func(player *RuntimePlayer) {
			player.Equipment.OffHand = "training_sword"
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			copy := copyRuntimePlayer(valid)
			mutate(&copy)
			if err := ValidateRuntimePlayerSnapshot(registry, &copy); err == nil {
				t.Fatal("expected validation failure")
			}
		})
	}

	dual := copyRuntimePlayer(valid)
	dual.Stats.Skills.DualWielding = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)
	dual.Equipment = content.PlayerEquipment{
		MainHand: "training_axe",
		OffHand:  "training_sword",
	}
	if err := ValidateRuntimePlayerSnapshot(registry, &dual); err != nil {
		t.Fatalf("learned mixed dual equipment failed: %v", err)
	}
}

func TestValidateRuntimePlayerSnapshotUsesSuppliedItemRegistry(t *testing.T) {
	defaultRegistry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	customItem, _ := defaultRegistry.Items().Get("cloth_boots")
	customItem.ItemID = "custom_boots"
	customRegistry, err := content.NewRegistry(
		[]content.ItemDefinition{customItem},
		nil, nil, nil, nil, nil, nil, nil, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	player := &RuntimePlayer{
		PlayerID: "player", ZoneID: "zone_1", Position: Position{X: 1, Y: 2},
		CurrentHP: 100, CurrentMana: 100,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
		Inventory: []character.InventoryItem{{
			InstanceID: "custom-stack", ItemID: "custom_boots", Quantity: 1,
		}},
	}

	if err := ValidateRuntimePlayerSnapshot(customRegistry, player); err != nil {
		t.Fatalf("custom registry rejected its own item: %v", err)
	}
	if err := ValidateRuntimePlayerSnapshot(defaultRegistry, player); err == nil {
		t.Fatal("default registry accepted a custom-only item")
	}
}
