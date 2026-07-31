package world

import (
	"nahuin/server/internal/content"
	"nahuin/server/internal/testcontent"
	"testing"
)

func testRegistry() (*content.Registry, error) {
	return testcontent.LoadRegistry()
}

func testMonster(t testing.TB, monsterID string) content.MonsterDefinition {
	t.Helper()
	definition, err := testcontent.Monster(monsterID)
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

func testMonsterRegistry(t testing.TB) *content.MonsterRegistry {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry.Monsters()
}
