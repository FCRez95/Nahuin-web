package worldbundle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"nahuin/server/internal/world"
)

func TestLoadInstalledWorldBundle(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate bundle test")
	}
	path := filepath.Join(
		filepath.Dir(filename),
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	)
	artifactJSON, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if bundle.Revision != "world-91ab50b39a3b" ||
		bundle.Checksum != "sha256:91ab50b39a3b61fb65817f01bdf39b0c695a7127affe9c37cdd7e67a2499989a" ||
		bundle.MapCount() != 3 {
		t.Fatalf("unexpected installed bundle identity: %+v", bundle)
	}
	if string(bundle.ArtifactJSON()) != string(artifactJSON) {
		t.Fatal("loaded artifact bytes changed")
	}
	maps := bundle.GameplayMaps()
	stageTwo := maps[world.ZoneRookGuard2]
	if stageTwo == nil ||
		stageTwo.Width != 100 ||
		stageTwo.Height != 80 ||
		len(stageTwo.Tiles) != 8000 {
		t.Fatalf("unexpected installed Stage 2 map: %+v", stageTwo)
	}
	if !stageTwo.IsWalkablePosition(
		world.RookGuardStageTwoStartPosition,
		0.35,
	) {
		t.Fatal("installed Stage 2 start is not walkable")
	}

	delete(maps, world.ZoneRookGuard2)
	if bundle.MapCount() != 3 {
		t.Fatal("returned gameplay map registry aliases bundle membership")
	}
	artifactJSON[0] = 'x'
	if bundle.ArtifactJSON()[0] == 'x' {
		t.Fatal("returned artifact bytes alias caller data")
	}
}

func TestParseRejectsMalformedBundleData(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(bundleDTO) []byte
		want   string
	}{
		{
			name: "malformed JSON",
			mutate: func(bundleDTO) []byte {
				return []byte("{")
			},
			want: "decode schema",
		},
		{
			name: "trailing JSON",
			mutate: func(bundle bundleDTO) []byte {
				return append(validArtifact(t, bundle), []byte("{}")...)
			},
			want: "more than one JSON value",
		},
		{
			name: "unknown field",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`"schemaVersion":1`,
					`"schemaVersion":1,"createdAt":"never"`,
					1,
				))
			},
			want: "unknown field",
		},
		{
			name: "missing required map field",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`"originX":0,`,
					"",
					1,
				))
			},
			want: `missing required field "originX"`,
		},
		{
			name: "missing walkability",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`,"walkable":true`,
					"",
					1,
				))
			},
			want: `missing required field "walkable"`,
		},
		{
			name: "null walkability",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`"walkable":true`,
					`"walkable":null`,
					1,
				))
			},
			want: `"walkable" must be a boolean`,
		},
		{
			name: "null origin",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`"originX":0`,
					`"originX":null`,
					1,
				))
			},
			want: `"originX" must be a number`,
		},
		{
			name: "null coordinate",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`"x":0`,
					`"x":null`,
					1,
				))
			},
			want: `"x" must be a number`,
		},
		{
			name: "null tiles",
			mutate: func(bundle bundleDTO) []byte {
				valid := validArtifact(t, bundle)
				return []byte(strings.Replace(
					string(valid),
					`"tiles":[{"x":0,"y":0,"tileId":"grass","walkable":true}]`,
					`"tiles":null`,
					1,
				))
			},
			want: `"tiles" must be an array`,
		},
		{
			name: "unsupported schema",
			mutate: func(bundle bundleDTO) []byte {
				bundle.SchemaVersion = 2
				return rawArtifact(t, bundle)
			},
			want: "unsupported schemaVersion",
		},
		{
			name: "malformed revision",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Revision = "latest"
				return rawArtifact(t, bundle)
			},
			want: "malformed revision",
		},
		{
			name: "malformed checksum",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Checksum = "sha256:nope"
				return rawArtifact(t, bundle)
			},
			want: "malformed checksum",
		},
		{
			name: "missing map",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps = bundle.Maps[:2]
				return validArtifact(t, bundle)
			},
			want: "exactly 3 maps",
		},
		{
			name: "noncanonical map order",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0], bundle.Maps[1] =
					bundle.Maps[1], bundle.Maps[0]
				return validArtifact(t, bundle)
			},
			want: "must be canonical zone",
		},
		{
			name: "noncanonical tile order",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0].Tiles = []world.MapTile{
					{X: 1, Y: 0, TileID: "grass", Walkable: true},
					{X: 0, Y: 0, TileID: "grass", Walkable: true},
				}
				return validArtifact(t, bundle)
			},
			want: "not in canonical y/x order",
		},
		{
			name: "duplicate tile",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0].Tiles = append(
					bundle.Maps[0].Tiles,
					bundle.Maps[0].Tiles[0],
				)
				return validArtifact(t, bundle)
			},
			want: "duplicate tile coordinate",
		},
		{
			name: "out of bounds tile",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0].Tiles[0].X = bundle.Maps[0].Width
				return validArtifact(t, bundle)
			},
			want: "is outside",
		},
		{
			name: "unsafe dimension",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0].Width = maxSafeDimensionForTest + 1
				return validArtifact(t, bundle)
			},
			want: "invalid width",
		},
		{
			name: "nonzero origin",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0].OriginY = 1
				return validArtifact(t, bundle)
			},
			want: "unsupported origin",
		},
		{
			name: "unsupported terrain",
			mutate: func(bundle bundleDTO) []byte {
				bundle.Maps[0].Tiles[0].TileID = "lava"
				return validArtifact(t, bundle)
			},
			want: "unsupported terrain",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.mutate(fixtureBundle()))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Parse() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestParseRejectsChecksumAndRevisionMismatch(t *testing.T) {
	checksumMismatch := fixtureBundle()
	checksumMismatch.Maps[0].Tiles[0].TileID = "sand"
	if _, err := Parse(rawArtifact(t, checksumMismatch)); err == nil ||
		!strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("checksum mismatch error = %v", err)
	}

	revisionMismatch := fixtureBundle()
	revisionMismatch.Revision = "world-000000000000"
	if _, err := Parse(rawArtifact(t, revisionMismatch)); err == nil ||
		!strings.Contains(err.Error(), "revision mismatch") {
		t.Fatalf("revision mismatch error = %v", err)
	}
}

func TestConfiguredPathUsesTrimmedOverride(t *testing.T) {
	t.Setenv(PathEnvName, "")
	if got := ConfiguredPath(); got != DefaultPath {
		t.Fatalf("default path = %q", got)
	}
	t.Setenv(PathEnvName, "  /tmp/world.json  ")
	if got := ConfiguredPath(); got != "/tmp/world.json" {
		t.Fatalf("override path = %q", got)
	}
}

const maxSafeDimensionForTest = 9_007_199_254_740_991 / 64

func fixtureBundle() bundleDTO {
	bundle := bundleDTO{
		SchemaVersion: SchemaVersion,
		Maps: []world.GameplayMap{
			fixtureMap(world.ZoneRookGuard1),
			fixtureMap(world.ZoneRookGuard2),
			fixtureMap("zone_1"),
		},
	}
	payload, err := json.Marshal(checksumPayload{
		SchemaVersion: bundle.SchemaVersion,
		Maps:          bundle.Maps,
	})
	if err != nil {
		panic(err)
	}
	digest := sha256.Sum256(payload)
	digestHex := hex.EncodeToString(digest[:])
	bundle.Checksum = "sha256:" + digestHex
	bundle.Revision = "world-" + digestHex[:12]
	return bundle
}

func fixtureMap(zoneID string) world.GameplayMap {
	return world.GameplayMap{
		ZoneID:  zoneID,
		Width:   2,
		Height:  2,
		OriginX: 0,
		OriginY: 0,
		Tiles: []world.MapTile{{
			X:        0,
			Y:        0,
			TileID:   "grass",
			Walkable: true,
		}},
	}
}

func validArtifact(t *testing.T, bundle bundleDTO) []byte {
	t.Helper()
	payload, err := json.Marshal(checksumPayload{
		SchemaVersion: bundle.SchemaVersion,
		Maps:          bundle.Maps,
	})
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	digestHex := hex.EncodeToString(digest[:])
	bundle.Checksum = "sha256:" + digestHex
	bundle.Revision = "world-" + digestHex[:12]
	return rawArtifact(t, bundle)
}

func rawArtifact(t *testing.T, bundle bundleDTO) []byte {
	t.Helper()
	result, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
