package content

import (
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestMonsterRegistrySortsAndReturnsDeepCopies(t *testing.T) {
	first := MonsterDefinition{
		MonsterID: "wolf",
		Stats:     validMonsterStats(),
	}
	first.Stats.ElementalResistances = []string{"fire"}
	second := MonsterDefinition{
		MonsterID: "slime",
		Stats:     validMonsterStats(),
	}
	second.Stats.ElementalWeaknesses = []string{"air"}

	registry, err := NewMonsterRegistry([]MonsterDefinition{first, second})
	if err != nil {
		t.Fatal(err)
	}
	all := registry.All()
	if got := []string{all[0].MonsterID, all[1].MonsterID}; !reflect.DeepEqual(
		got,
		[]string{"slime", "wolf"},
	) {
		t.Fatalf("monster order = %v", got)
	}
	first.Stats.ElementalResistances[0] = "water"
	loaded, _ := registry.Get("wolf")
	loaded.Stats.ElementalResistances[0] = "earth"
	again, _ := registry.Get("wolf")
	if !reflect.DeepEqual(again.Stats.ElementalResistances, []string{"fire"}) {
		t.Fatalf("monster registry leaked nested state: %+v", again)
	}
}

func TestMonsterRegistryRejectsInvalidDefinitions(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*MonsterDefinition)
		want   string
	}{
		{
			name: "identifier",
			mutate: func(value *MonsterDefinition) {
				value.MonsterID = "Bad Monster"
			},
			want: "identifier format",
		},
		{
			name: "maximum HP",
			mutate: func(value *MonsterDefinition) {
				value.Stats.MaxHP = 0
			},
			want: "maximum HP",
		},
		{
			name: "negative attack",
			mutate: func(value *MonsterDefinition) {
				value.Stats.AttackPower = -1
			},
			want: "negative integer",
		},
		{
			name: "non-finite interval",
			mutate: func(value *MonsterDefinition) {
				value.Stats.AttackInterval = math.Inf(1)
			},
			want: "attack interval",
		},
		{
			name: "duration overflow",
			mutate: func(value *MonsterDefinition) {
				value.Stats.AttackInterval = 1e16
			},
			want: "overflows milliseconds",
		},
		{
			name: "chase smaller than aggro",
			mutate: func(value *MonsterDefinition) {
				value.Stats.ChaseRange = .5
			},
			want: "smaller than aggro",
		},
		{
			name: "probability",
			mutate: func(value *MonsterDefinition) {
				value.Stats.DodgeChance = 1.1
			},
			want: "dodge chance",
		},
		{
			name: "duplicate element",
			mutate: func(value *MonsterDefinition) {
				value.Stats.ElementalResistances =
					[]string{"fire", "fire"}
			},
			want: "duplicate elemental resistance",
		},
		{
			name: "overlapping element",
			mutate: func(value *MonsterDefinition) {
				value.Stats.ElementalResistances = []string{"fire"}
				value.Stats.ElementalWeaknesses = []string{"fire"}
			},
			want: "both a resistance and weakness",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := MonsterDefinition{
				MonsterID: "monster",
				Stats:     validMonsterStats(),
			}
			test.mutate(&definition)
			if _, err := NewMonsterRegistry(
				[]MonsterDefinition{definition},
			); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want substring %q", err, test.want)
			}
		})
	}
	definition := MonsterDefinition{
		MonsterID: "monster",
		Stats:     validMonsterStats(),
	}
	if _, err := NewMonsterRegistry(
		[]MonsterDefinition{definition, definition},
	); err == nil {
		t.Fatal("duplicate monster IDs must fail")
	}
}

func TestMonsterLootRegistryValidatesCopiesAndRolls(t *testing.T) {
	items, err := NewItemRegistry([]ItemDefinition{{
		ItemID:      "root",
		Name:        "Root",
		Description: "A root.",
		ItemKind:    ItemKindIngredient,
	}})
	if err != nil {
		t.Fatal(err)
	}
	monsters, err := NewMonsterRegistry([]MonsterDefinition{
		{MonsterID: "slime", Stats: validMonsterStats()},
		{MonsterID: "wolf", Stats: validMonsterStats()},
	})
	if err != nil {
		t.Fatal(err)
	}
	definitions := []MonsterLootTableDefinition{
		{
			MonsterID: "wolf",
			Entries: []LootTableEntry{{
				ItemID:      "root",
				DropChance:  1,
				MinQuantity: 2,
				MaxQuantity: 2,
			}},
		},
		{MonsterID: "slime", Entries: []LootTableEntry{}},
	}
	registry, err := NewMonsterLootRegistry(
		definitions,
		monsters,
		items,
	)
	if err != nil {
		t.Fatal(err)
	}
	if all := registry.All(); len(all) != 2 ||
		all[0].MonsterID != "slime" ||
		all[1].MonsterID != "wolf" {
		t.Fatalf("loot order = %+v", all)
	}
	definitions[0].Entries[0].ItemID = "mutated"
	table, _ := registry.Table("wolf")
	table.Entries[0].ItemID = "mutated_again"
	again, _ := registry.Table("wolf")
	if again.Entries[0].ItemID != "root" {
		t.Fatalf("loot registry leaked entry state: %+v", again)
	}
	rolls := registry.Roll("wolf", rand.New(rand.NewSource(1)))
	if !reflect.DeepEqual(rolls, []LootRollResult{{
		ItemID: "root", Quantity: 2,
	}}) {
		t.Fatalf("deterministic roll = %+v", rolls)
	}
	if rolls := registry.Roll("missing", rand.New(rand.NewSource(1))); rolls != nil {
		t.Fatalf("missing table roll = %+v", rolls)
	}
}

func TestMonsterLootRegistryRejectsOwnershipAndStorageErrors(t *testing.T) {
	items, err := NewItemRegistry([]ItemDefinition{{
		ItemID:      "root",
		Name:        "Root",
		Description: "A root.",
		ItemKind:    ItemKindIngredient,
	}})
	if err != nil {
		t.Fatal(err)
	}
	monsters, err := NewMonsterRegistry([]MonsterDefinition{{
		MonsterID: "slime",
		Stats:     validMonsterStats(),
	}})
	if err != nil {
		t.Fatal(err)
	}
	validEntry := LootTableEntry{
		ItemID:      "root",
		DropChance:  1,
		MinQuantity: 1,
		MaxQuantity: 1,
	}
	tests := []struct {
		name        string
		definitions []MonsterLootTableDefinition
		want        string
	}{
		{
			name: "missing table",
			want: "has no loot table",
		},
		{
			name: "unknown monster",
			definitions: []MonsterLootTableDefinition{{
				MonsterID: "other",
				Entries:   []LootTableEntry{},
			}},
			want: "missing monster",
		},
		{
			name: "unknown item",
			definitions: []MonsterLootTableDefinition{{
				MonsterID: "slime",
				Entries: []LootTableEntry{{
					ItemID:      "missing",
					DropChance:  1,
					MinQuantity: 1,
					MaxQuantity: 1,
				}},
			}},
			want: "missing item",
		},
		{
			name: "duplicate item",
			definitions: []MonsterLootTableDefinition{{
				MonsterID: "slime",
				Entries:   []LootTableEntry{validEntry, validEntry},
			}},
			want: "duplicate item",
		},
		{
			name: "quantity overflow",
			definitions: []MonsterLootTableDefinition{{
				MonsterID: "slime",
				Entries: []LootTableEntry{{
					ItemID:      "root",
					DropChance:  1,
					MinQuantity: 1,
					MaxQuantity: MaxLootQuantity + 1,
				}},
			}},
			want: "maximum quantity",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewMonsterLootRegistry(
				test.definitions,
				monsters,
				items,
			); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want substring %q", err, test.want)
			}
		})
	}
}
