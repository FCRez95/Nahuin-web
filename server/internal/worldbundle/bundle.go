package worldbundle

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"nahuin/server/internal/world"
)

const (
	SchemaVersion = 1
	DefaultPath   = "data/world/nahuin-world.json"
	PathEnvName   = "NAHUIN_WORLD_BUNDLE_PATH"
)

var (
	checksumPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	revisionPattern = regexp.MustCompile(`^world-[0-9a-f]{12}$`)
	expectedZoneIDs = [...]string{
		world.ZoneRookGuard1,
		world.ZoneRookGuard2,
		"zone_1",
	}
)

type bundleDTO struct {
	SchemaVersion int                 `json:"schemaVersion"`
	Revision      string              `json:"revision"`
	Checksum      string              `json:"checksum"`
	Maps          []world.GameplayMap `json:"maps"`
}

type checksumPayload struct {
	SchemaVersion int                 `json:"schemaVersion"`
	Maps          []world.GameplayMap `json:"maps"`
}

type LoadedBundle struct {
	SchemaVersion int
	Revision      string
	Checksum      string

	artifactJSON []byte
	gameplayMaps map[string]*world.GameplayMap
}

func ConfiguredPath() string {
	if path := strings.TrimSpace(os.Getenv(PathEnvName)); path != "" {
		return path
	}
	return DefaultPath
}

func LoadFile(path string) (*LoadedBundle, error) {
	artifactJSON, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read World Bundle %q: %w", path, err)
	}
	loaded, err := Parse(artifactJSON)
	if err != nil {
		return nil, fmt.Errorf("validate World Bundle %q: %w", path, err)
	}
	return loaded, nil
}

func Parse(artifactJSON []byte) (*LoadedBundle, error) {
	var bundle bundleDTO
	decoder := json.NewDecoder(bytes.NewReader(artifactJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&bundle); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	if err := rejectTrailingJSON(decoder); err != nil {
		return nil, err
	}
	if err := validateExactV1Fields(artifactJSON); err != nil {
		return nil, err
	}

	if bundle.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf(
			"unsupported schemaVersion %d; expected %d",
			bundle.SchemaVersion,
			SchemaVersion,
		)
	}
	if !revisionPattern.MatchString(bundle.Revision) {
		return nil, fmt.Errorf("malformed revision %q", bundle.Revision)
	}
	if !checksumPattern.MatchString(bundle.Checksum) {
		return nil, fmt.Errorf("malformed checksum %q", bundle.Checksum)
	}
	if len(bundle.Maps) != len(expectedZoneIDs) {
		return nil, fmt.Errorf(
			"schema v1 must contain exactly %d maps; got %d",
			len(expectedZoneIDs),
			len(bundle.Maps),
		)
	}

	gameplayMaps := make(map[string]*world.GameplayMap, len(bundle.Maps))
	for index := range bundle.Maps {
		gameplayMap := bundle.Maps[index]
		expectedZoneID := expectedZoneIDs[index]
		if gameplayMap.ZoneID != expectedZoneID {
			return nil, fmt.Errorf(
				"map %d must be canonical zone %q; got %q",
				index,
				expectedZoneID,
				gameplayMap.ZoneID,
			)
		}
		if err := validateCanonicalTileOrder(gameplayMap); err != nil {
			return nil, err
		}
		indexedMap, err := world.NewGameplayMap(gameplayMap)
		if err != nil {
			return nil, err
		}
		gameplayMaps[indexedMap.ZoneID] = indexedMap
	}

	canonicalPayload, err := json.Marshal(checksumPayload{
		SchemaVersion: bundle.SchemaVersion,
		Maps:          bundle.Maps,
	})
	if err != nil {
		return nil, fmt.Errorf("encode checksum payload: %w", err)
	}
	digest := sha256.Sum256(canonicalPayload)
	digestHex := hex.EncodeToString(digest[:])
	expectedChecksum := "sha256:" + digestHex
	if bundle.Checksum != expectedChecksum {
		return nil, fmt.Errorf(
			"checksum mismatch: declared %q, computed %q",
			bundle.Checksum,
			expectedChecksum,
		)
	}
	expectedRevision := "world-" + digestHex[:12]
	if bundle.Revision != expectedRevision {
		return nil, fmt.Errorf(
			"revision mismatch: declared %q, computed %q",
			bundle.Revision,
			expectedRevision,
		)
	}

	return &LoadedBundle{
		SchemaVersion: bundle.SchemaVersion,
		Revision:      bundle.Revision,
		Checksum:      bundle.Checksum,
		artifactJSON:  append([]byte(nil), artifactJSON...),
		gameplayMaps:  gameplayMaps,
	}, nil
}

func validateExactV1Fields(artifactJSON []byte) error {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(artifactJSON, &root); err != nil {
		return fmt.Errorf("inspect schema fields: %w", err)
	}
	if err := requireFields(
		"World Bundle",
		root,
		"schemaVersion",
		"revision",
		"checksum",
		"maps",
	); err != nil {
		return err
	}
	if err := requireJSONNumber(
		`World Bundle field "schemaVersion"`,
		root["schemaVersion"],
	); err != nil {
		return err
	}

	var maps []map[string]json.RawMessage
	if err := requireJSONArray(`World Bundle field "maps"`, root["maps"]); err != nil {
		return err
	}
	if err := json.Unmarshal(root["maps"], &maps); err != nil {
		return fmt.Errorf("World Bundle field \"maps\" must be an array: %w", err)
	}
	for mapIndex, gameplayMap := range maps {
		label := fmt.Sprintf("World Bundle map %d", mapIndex)
		if err := requireFields(
			label,
			gameplayMap,
			"zoneId",
			"width",
			"height",
			"originX",
			"originY",
			"tiles",
		); err != nil {
			return err
		}
		for _, field := range []string{
			"width",
			"height",
			"originX",
			"originY",
		} {
			if err := requireJSONNumber(
				fmt.Sprintf("%s field %q", label, field),
				gameplayMap[field],
			); err != nil {
				return err
			}
		}

		var tiles []map[string]json.RawMessage
		if err := requireJSONArray(
			fmt.Sprintf("%s field \"tiles\"", label),
			gameplayMap["tiles"],
		); err != nil {
			return err
		}
		if err := json.Unmarshal(gameplayMap["tiles"], &tiles); err != nil {
			return fmt.Errorf("%s field \"tiles\" must be an array: %w", label, err)
		}
		for tileIndex, tile := range tiles {
			tileLabel := fmt.Sprintf("%s tile %d", label, tileIndex)
			if err := requireFields(
				tileLabel,
				tile,
				"x",
				"y",
				"tileId",
				"walkable",
			); err != nil {
				return err
			}
			for _, field := range []string{"x", "y"} {
				if err := requireJSONNumber(
					fmt.Sprintf("%s field %q", tileLabel, field),
					tile[field],
				); err != nil {
					return err
				}
			}
			walkable := strings.TrimSpace(string(tile["walkable"]))
			if walkable != "true" && walkable != "false" {
				return fmt.Errorf(
					"%s field \"walkable\" must be a boolean",
					tileLabel,
				)
			}
		}
	}
	return nil
}

func requireJSONNumber(label string, raw json.RawMessage) error {
	value := strings.TrimSpace(string(raw))
	if value == "" ||
		(value[0] != '-' && (value[0] < '0' || value[0] > '9')) {
		return fmt.Errorf("%s must be a number", label)
	}
	return nil
}

func requireJSONArray(label string, raw json.RawMessage) error {
	value := strings.TrimSpace(string(raw))
	if value == "" || value[0] != '[' {
		return fmt.Errorf("%s must be an array", label)
	}
	return nil
}

func requireFields(
	label string,
	fields map[string]json.RawMessage,
	required ...string,
) error {
	for _, field := range required {
		if _, ok := fields[field]; !ok {
			return fmt.Errorf("%s is missing required field %q", label, field)
		}
	}
	return nil
}

func (bundle *LoadedBundle) ArtifactJSON() []byte {
	if bundle == nil {
		return nil
	}
	return append([]byte(nil), bundle.artifactJSON...)
}

func (bundle *LoadedBundle) GameplayMaps() map[string]*world.GameplayMap {
	if bundle == nil {
		return nil
	}
	result := make(map[string]*world.GameplayMap, len(bundle.gameplayMaps))
	for zoneID, gameplayMap := range bundle.gameplayMaps {
		result[zoneID] = gameplayMap
	}
	return result
}

func (bundle *LoadedBundle) MapCount() int {
	if bundle == nil {
		return 0
	}
	return len(bundle.gameplayMaps)
}

func rejectTrailingJSON(decoder *json.Decoder) error {
	var trailing any
	err := decoder.Decode(&trailing)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return fmt.Errorf("World Bundle contains more than one JSON value")
	}
	return fmt.Errorf("decode trailing data: %w", err)
}

func validateCanonicalTileOrder(gameplayMap world.GameplayMap) error {
	for index := 1; index < len(gameplayMap.Tiles); index++ {
		previous := gameplayMap.Tiles[index-1]
		current := gameplayMap.Tiles[index]
		if current.Y < previous.Y ||
			(current.Y == previous.Y && current.X < previous.X) {
			return fmt.Errorf(
				"map %q tiles are not in canonical y/x order at index %d",
				gameplayMap.ZoneID,
				index,
			)
		}
	}
	return nil
}
