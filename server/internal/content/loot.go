package content

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

const MaxLootQuantity = 2_147_483_647

type LootTableEntry struct {
	ItemID      string
	DropChance  float64
	MinQuantity int
	MaxQuantity int
}

type MonsterLootTableDefinition struct {
	MonsterID string
	Entries   []LootTableEntry
}

type LootRollResult struct {
	ItemID   string
	Quantity int
}

type MonsterLootRegistry struct {
	tables     map[string]MonsterLootTableDefinition
	monsterIDs []string
}

func NewMonsterLootRegistry(
	definitions []MonsterLootTableDefinition,
	monsters *MonsterRegistry,
	items *ItemRegistry,
) (*MonsterLootRegistry, error) {
	if monsters == nil {
		return nil, fmt.Errorf("monster registry is unavailable")
	}
	if items == nil {
		return nil, fmt.Errorf("item registry is unavailable")
	}
	registry := &MonsterLootRegistry{
		tables:     make(map[string]MonsterLootTableDefinition, len(definitions)),
		monsterIDs: make([]string, 0, len(definitions)),
	}
	for _, definition := range definitions {
		if err := validateIdentifier(
			"monster loot table monster ID",
			definition.MonsterID,
		); err != nil {
			return nil, err
		}
		if _, ok := monsters.Get(definition.MonsterID); !ok {
			return nil, fmt.Errorf(
				"monster loot table references missing monster %q",
				definition.MonsterID,
			)
		}
		if _, duplicate := registry.tables[definition.MonsterID]; duplicate {
			return nil, fmt.Errorf(
				"duplicate monster loot table %q",
				definition.MonsterID,
			)
		}
		if err := validateLootEntries(
			definition.MonsterID,
			definition.Entries,
			items,
		); err != nil {
			return nil, err
		}
		copied := copyMonsterLootTableDefinition(definition)
		registry.tables[copied.MonsterID] = copied
		registry.monsterIDs = append(
			registry.monsterIDs,
			copied.MonsterID,
		)
	}
	for _, monster := range monsters.All() {
		if _, ok := registry.tables[monster.MonsterID]; !ok {
			return nil, fmt.Errorf(
				"monster %q has no loot table",
				monster.MonsterID,
			)
		}
	}
	sort.Strings(registry.monsterIDs)
	return registry, nil
}

func (registry *MonsterLootRegistry) Table(
	monsterID string,
) (MonsterLootTableDefinition, bool) {
	if registry == nil {
		return MonsterLootTableDefinition{}, false
	}
	definition, ok := registry.tables[monsterID]
	if !ok {
		return MonsterLootTableDefinition{}, false
	}
	return copyMonsterLootTableDefinition(definition), true
}

func (registry *MonsterLootRegistry) All() []MonsterLootTableDefinition {
	if registry == nil {
		return []MonsterLootTableDefinition{}
	}
	result := make(
		[]MonsterLootTableDefinition,
		0,
		len(registry.monsterIDs),
	)
	for _, monsterID := range registry.monsterIDs {
		definition, _ := registry.Table(monsterID)
		result = append(result, definition)
	}
	return result
}

func (registry *MonsterLootRegistry) Roll(
	monsterID string,
	rng *rand.Rand,
) []LootRollResult {
	if registry == nil || rng == nil {
		return nil
	}
	table, ok := registry.tables[monsterID]
	if !ok {
		return nil
	}
	results := make([]LootRollResult, 0, len(table.Entries))
	for _, entry := range table.Entries {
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
	if entry.MaxQuantity == entry.MinQuantity {
		return entry.MinQuantity
	}
	return rng.Intn(entry.MaxQuantity-entry.MinQuantity+1) +
		entry.MinQuantity
}

func validateLootEntries(
	monsterID string,
	entries []LootTableEntry,
	items *ItemRegistry,
) error {
	itemIDs := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if err := validateIdentifier("loot item ID", entry.ItemID); err != nil {
			return fmt.Errorf("monster %q: %w", monsterID, err)
		}
		if _, ok := items.Get(entry.ItemID); !ok {
			return fmt.Errorf(
				"monster %q references missing item %q",
				monsterID,
				entry.ItemID,
			)
		}
		if _, duplicate := itemIDs[entry.ItemID]; duplicate {
			return fmt.Errorf(
				"monster %q contains duplicate item %q",
				monsterID,
				entry.ItemID,
			)
		}
		itemIDs[entry.ItemID] = struct{}{}
		if math.IsNaN(entry.DropChance) ||
			math.IsInf(entry.DropChance, 0) ||
			entry.DropChance <= 0 ||
			entry.DropChance > 1 {
			return fmt.Errorf(
				"monster %q item %q has invalid drop chance",
				monsterID,
				entry.ItemID,
			)
		}
		if entry.MinQuantity <= 0 ||
			entry.MinQuantity > MaxLootQuantity {
			return fmt.Errorf(
				"monster %q item %q has invalid minimum quantity",
				monsterID,
				entry.ItemID,
			)
		}
		if entry.MaxQuantity < entry.MinQuantity ||
			entry.MaxQuantity > MaxLootQuantity {
			return fmt.Errorf(
				"monster %q item %q has invalid maximum quantity",
				monsterID,
				entry.ItemID,
			)
		}
	}
	return nil
}

func copyMonsterLootTableDefinition(
	definition MonsterLootTableDefinition,
) MonsterLootTableDefinition {
	copied := definition
	copied.Entries = append([]LootTableEntry(nil), definition.Entries...)
	return copied
}
