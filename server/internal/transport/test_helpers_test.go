package transport

import (
	"path/filepath"
	"runtime"
	"testing"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
	"nahuin/server/internal/worldbundle"
)

const testWorldRevision = "world-bb8e724a8ed1"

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
	bundle, err := worldbundle.LoadFile(filepath.Join(
		filepath.Dir(filename),
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	))
	if err != nil {
		t.Fatalf("load installed test World Bundle: %v", err)
	}
	if err := state.SetGameplayMaps(bundle.GameplayMaps()); err != nil {
		t.Fatalf("install test World Bundle maps: %v", err)
	}
	return state
}

func newTestServer(t *testing.T, registries ...*content.Registry) *Server {
	t.Helper()
	registry := installedTestRegistry(t, registries...)
	server := NewServer(newTestWorldState(t), registry)
	server.WorldRevision = testWorldRevision
	return server
}

func newTestServerWithState(t *testing.T, state *world.State, registries ...*content.Registry) *Server {
	t.Helper()
	registry := installedTestRegistry(t, registries...)
	server := NewServer(prepareTestWorldState(t, state), registry)
	server.WorldRevision = testWorldRevision
	return server
}

func installedTestRegistry(
	t testing.TB,
	registries ...*content.Registry,
) *content.Registry {
	t.Helper()
	if len(registries) > 0 {
		return registries[0]
	}
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry
}
