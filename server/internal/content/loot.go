package content

import "math/rand"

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
