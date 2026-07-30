package transport

import (
	"path/filepath"
	"runtime"
	"testing"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
	"nahuin/server/internal/worldbundle"
)

const testWorldRevision = "world-91ab50b39a3b"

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
	server := NewServer(newTestWorldState(t), registries...)
	server.WorldRevision = testWorldRevision
	return server
}

func newTestServerWithState(t *testing.T, state *world.State, registries ...*content.Registry) *Server {
	t.Helper()
	server := NewServer(prepareTestWorldState(t, state), registries...)
	server.WorldRevision = testWorldRevision
	return server
}
