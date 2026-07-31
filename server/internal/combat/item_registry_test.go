package combat

import (
	"testing"

	"nahuin/server/internal/content"
)

func combatTestItems(t *testing.T) *content.ItemRegistry {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry.Items()
}

func combatTestRegistry(t *testing.T) *content.Registry {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry
}
