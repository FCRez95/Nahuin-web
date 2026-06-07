package protocol

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/world"
	"testing"
)

func TestBuildInventorySummaryIncludesBattleAxe(t *testing.T) {
	summary := BuildInventorySummary([]character.InventoryItem{{
		InstanceID: "inventory-item-1",
		ItemID:     "battle_axe",
		Quantity:   1,
	}})

	if len(summary) != 1 {
		t.Fatalf("expected 1 inventory summary item, got %d", len(summary))
	}

	item := summary[0]
	if item.InstanceID != "inventory-item-1" {
		t.Fatalf("expected inventory-item-1 instance id, got %q", item.InstanceID)
	}
	if item.Definition.ItemID != "battle_axe" {
		t.Fatalf("expected battle_axe definition, got %q", item.Definition.ItemID)
	}
	if item.Definition.Name != "Battle Axe" {
		t.Fatalf("expected Battle Axe definition name, got %q", item.Definition.Name)
	}
}

func TestPlayerToSnapshotUsesLevelAdjustedMaxVitals(t *testing.T) {
	stats := character.NewBasePlayerStats()
	snapshot := PlayerToSnapshot(world.RuntimePlayer{
		PlayerID:       "player-1",
		Name:           "Noahk",
		CharacterLevel: character.Progress{Level: 3},
		CurrentHP:      100,
		CurrentMana:    100,
		Stats:          stats,
	})

	if snapshot.Stats.MaxHP != 116 {
		t.Fatalf("expected level-adjusted max HP 116, got %d", snapshot.Stats.MaxHP)
	}
	if snapshot.Stats.MaxMana != 110 {
		t.Fatalf("expected level-adjusted max mana 110, got %d", snapshot.Stats.MaxMana)
	}
}
