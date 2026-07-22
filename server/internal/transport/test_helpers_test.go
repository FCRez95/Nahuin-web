package transport

import (
	"path/filepath"
	"runtime"
	"testing"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func newTestWorldState(t *testing.T) *world.State {
	t.Helper()
	return prepareTestWorldState(t, world.NewState())
}

func prepareTestWorldState(t *testing.T, state *world.State) *world.State {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate transport test helper")
	}
	mapRoot := filepath.Join(filepath.Dir(filename), "..", "..", "data", "maps")
	maps := make(map[string]*world.GameplayMap, 3)
	for _, name := range []string{"zone_1.json", "rookguard_zone1.json", "rookguard_zone2.json"} {
		gameplayMap, err := world.LoadGameplayMap(filepath.Join(mapRoot, name))
		if err != nil {
			t.Fatalf("load test gameplay map %s: %v", name, err)
		}
		maps[gameplayMap.ZoneID] = gameplayMap
	}
	state.SetGameplayMaps(maps)
	return state
}

func newTestServer(t *testing.T, registries ...*content.Registry) *Server {
	t.Helper()
	return NewServer(newTestWorldState(t), registries...)
}

func newTestServerWithState(t *testing.T, state *world.State, registries ...*content.Registry) *Server {
	t.Helper()
	return NewServer(prepareTestWorldState(t, state), registries...)
}
