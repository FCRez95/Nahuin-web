package combat

import (
	"testing"

	"nahuin/server/internal/content"
)

func combatTestItems(t *testing.T) *content.ItemRegistry {
	t.Helper()
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry.Items()
}
