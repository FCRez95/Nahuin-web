package main

import (
	"os"
	"path/filepath"
	"testing"

	"nahuin/server/internal/world"
	"nahuin/server/internal/worldbundle"
)

func TestStartupWorldBundleInstallationRejectsMissingAndInvalidArtifacts(
	t *testing.T,
) {
	missingPath := filepath.Join(t.TempDir(), "missing.json")
	if _, err := worldbundle.LoadFile(missingPath); err == nil {
		t.Fatal("missing World Bundle should fail before installation")
	}

	invalidPath := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(invalidPath, []byte(`{"schemaVersion":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := worldbundle.LoadFile(invalidPath); err == nil {
		t.Fatal("invalid World Bundle should fail before installation")
	}

	if _, err := installWorldBundle(nil); err == nil {
		t.Fatal("nil World Bundle should fail installation")
	}
}

func TestStartupWorldBundleInstallationProvidesAllThreeMaps(t *testing.T) {
	activeWorld, err := worldbundle.LoadFile(filepath.Join(
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	state, err := installWorldBundle(activeWorld)
	if err != nil {
		t.Fatal(err)
	}

	for _, zoneID := range []string{
		world.ZoneRookGuard1,
		world.ZoneRookGuard2,
		"zone_1",
	} {
		if state.GameplayMapForZone(zoneID) == nil {
			t.Fatalf("installed registry is missing %q", zoneID)
		}
	}
	if state.GameplayMapForZone("unknown_zone") != nil {
		t.Fatal("unknown zone resolved through a fallback map")
	}
}
