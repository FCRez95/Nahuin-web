package protocol

import (
	"nahuin/server/internal/character"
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
