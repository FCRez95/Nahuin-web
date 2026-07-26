package content

import (
	"fmt"
	"math"
	"math/rand"
)

type LootTableEntry struct {
	ItemID      string
	DropChance  float64
	MinQuantity int
	MaxQuantity int
}

type LootRollResult struct {
	ItemID   string
	Quantity int
}

var MonsterLootTables = map[string][]LootTableEntry{
	"slime": {
		{
			ItemID:      "cloth_boots",
			DropChance:  0.99,
			MinQuantity: 1,
			MaxQuantity: 1,
		},
		{
			ItemID:      "cloth_pants",
			DropChance:  0.99,
			MinQuantity: 1,
			MaxQuantity: 1,
		},
	},
	"wolf": {
		{
			ItemID:      "training_axe",
			DropChance:  0.20,
			MinQuantity: 1,
			MaxQuantity: 1,
		},
		{
			ItemID:      "wooden_shield",
			DropChance:  0.12,
			MinQuantity: 1,
			MaxQuantity: 1,
		},
		{
			ItemID:      "redvein_root",
			DropChance:  0.25,
			MinQuantity: 1,
			MaxQuantity: 1,
		},
	},
}

func RollLoot(monsterType string, rng *rand.Rand) []LootRollResult {
	table, ok := MonsterLootTables[monsterType]
	if !ok {
		return nil
	}

	results := []LootRollResult{}

	for _, entry := range table {
		if rng.Float64() > entry.DropChance {
			continue
		}

		quantity := rollQuantity(entry, rng)
		if quantity <= 0 {
			continue
		}

		results = append(results, LootRollResult{
			ItemID:   entry.ItemID,
			Quantity: quantity,
		})
	}

	return results
}

func rollQuantity(entry LootTableEntry, rng *rand.Rand) int {
	minQuantity := entry.MinQuantity
	maxQuantity := entry.MaxQuantity

	if minQuantity <= 0 {
		minQuantity = 1
	}

	if maxQuantity < minQuantity {
		maxQuantity = minQuantity
	}

	if maxQuantity == minQuantity {
		return minQuantity
	}

	return rng.Intn(maxQuantity-minQuantity+1) + minQuantity
}

func validateMonsterLootTables(tables map[string][]LootTableEntry, items *ItemRegistry) error {
	for monsterType, table := range tables {
		if _, ok := MonsterTypes[monsterType]; !ok {
			return fmt.Errorf("monster %q does not exist", monsterType)
		}

		itemIDs := make(map[string]struct{}, len(table))
		for _, entry := range table {
			if _, ok := items.Get(entry.ItemID); !ok {
				return fmt.Errorf("monster %q references missing item %q", monsterType, entry.ItemID)
			}
			if _, exists := itemIDs[entry.ItemID]; exists {
				return fmt.Errorf("monster %q contains duplicate item %q", monsterType, entry.ItemID)
			}
			itemIDs[entry.ItemID] = struct{}{}
			if math.IsNaN(entry.DropChance) || math.IsInf(entry.DropChance, 0) ||
				entry.DropChance <= 0 || entry.DropChance > 1 {
				return fmt.Errorf("monster %q item %q has invalid drop chance", monsterType, entry.ItemID)
			}
			if entry.MinQuantity <= 0 {
				return fmt.Errorf("monster %q item %q has invalid minimum quantity", monsterType, entry.ItemID)
			}
			if entry.MaxQuantity < entry.MinQuantity {
				return fmt.Errorf("monster %q item %q has invalid maximum quantity", monsterType, entry.ItemID)
			}
		}
	}
	return nil
}
