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
	"strconv"
	"strings"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

const (
	SchemaVersion                 = 2
	ClientProjectionVersion       = 1
	DefaultPath                   = "data/world/nahuin-world.json"
	PathEnvName                   = "NAHUIN_WORLD_BUNDLE_PATH"
	maxSafeJSONInteger      int64 = 9_007_199_254_740_991
)

var (
	checksumPattern   = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	revisionPattern   = regexp.MustCompile(`^world-[0-9a-f]{12}$`)
	identifierPattern = regexp.MustCompile(`^[a-z0-9]+(?:_[a-z0-9]+)*$`)
	expectedZoneIDs   = [...]string{
		world.ZoneRookGuard1,
		world.ZoneRookGuard2,
		"zone_1",
	}
)

type clientProjectionPayloadDTO struct {
	SchemaVersion int              `json:"schemaVersion"`
	WorldRevision string           `json:"worldRevision"`
	Maps          []gameplayMapDTO `json:"maps"`
}

type clientProjectionDTO struct {
	SchemaVersion int              `json:"schemaVersion"`
	WorldRevision string           `json:"worldRevision"`
	Checksum      string           `json:"checksum"`
	Maps          []gameplayMapDTO `json:"maps"`
}

type LoadedBundle struct {
	SchemaVersion int
	Revision      string
	Checksum      string

	sourceArtifactJSON []byte
	source             bundleDTO
	projectionJSON     []byte
	projectionChecksum string
	gameplayMaps       map[string]*world.GameplayMap
	contentRegistry    *content.Registry
	monsterLairs       []world.MonsterLairDefinition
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
	decoder.UseNumber()
	if err := decoder.Decode(&bundle); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	if err := rejectTrailingJSON(decoder); err != nil {
		return nil, err
	}
	if err := validateWireShape(
		artifactJSON,
		bundleDTO{},
		"World Bundle",
	); err != nil {
		return nil, err
	}

	if bundle.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf(
			"unsupported schemaVersion %d; expected %d",
			bundle.SchemaVersion,
			SchemaVersion,
		)
	}
	if bundle.Registry.SchemaVersion != 1 {
		return nil, fmt.Errorf(
			"unsupported registry schemaVersion %d; expected 1",
			bundle.Registry.SchemaVersion,
		)
	}
	if bundle.NPCPlacements.SchemaVersion != 1 {
		return nil, fmt.Errorf(
			"unsupported NPC placement schemaVersion %d; expected 1",
			bundle.NPCPlacements.SchemaVersion,
		)
	}
	if bundle.MonsterLairs.SchemaVersion != 1 {
		return nil, fmt.Errorf(
			"unsupported monster lair schemaVersion %d; expected 1",
			bundle.MonsterLairs.SchemaVersion,
		)
	}
	if !revisionPattern.MatchString(bundle.Revision) {
		return nil, fmt.Errorf("malformed revision %q", bundle.Revision)
	}
	if !checksumPattern.MatchString(bundle.Checksum) {
		return nil, fmt.Errorf("malformed checksum %q", bundle.Checksum)
	}
	if err := validateCanonicalCollections(bundle); err != nil {
		return nil, err
	}

	gameplayMaps, err := buildGameplayMaps(bundle.Maps)
	if err != nil {
		return nil, err
	}

	canonicalPayload, err := json.Marshal(checksumPayloadDTO{
		SchemaVersion: bundle.SchemaVersion,
		Maps:          bundle.Maps,
		Registry:      bundle.Registry,
		NPCPlacements: bundle.NPCPlacements,
		MonsterLairs:  bundle.MonsterLairs,
	})
	if err != nil {
		return nil, fmt.Errorf("encode checksum payload: %w", err)
	}
	digestHex := sha256Hex(canonicalPayload)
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

	contentRegistry, err := buildContentRegistry(bundle.Registry)
	if err != nil {
		return nil, err
	}
	monsterLairs, err := buildMonsterLairDefinitions(
		bundle.MonsterLairs,
		bundle.NPCPlacements,
		gameplayMaps,
		contentRegistry,
	)
	if err != nil {
		return nil, fmt.Errorf("construct monster lairs: %w", err)
	}

	projectionJSON, projectionChecksum, err := buildClientProjection(
		bundle.Revision,
		bundle.Maps,
	)
	if err != nil {
		return nil, err
	}

	return &LoadedBundle{
		SchemaVersion:      bundle.SchemaVersion,
		Revision:           bundle.Revision,
		Checksum:           bundle.Checksum,
		sourceArtifactJSON: append([]byte(nil), artifactJSON...),
		source:             bundle,
		projectionJSON:     projectionJSON,
		projectionChecksum: projectionChecksum,
		gameplayMaps:       gameplayMaps,
		contentRegistry:    contentRegistry,
		monsterLairs:       monsterLairs,
	}, nil
}

func buildGameplayMaps(
	maps []gameplayMapDTO,
) (map[string]*world.GameplayMap, error) {
	if len(maps) != len(expectedZoneIDs) {
		return nil, fmt.Errorf(
			"schema v2 must contain exactly %d maps; got %d",
			len(expectedZoneIDs),
			len(maps),
		)
	}

	gameplayMaps := make(map[string]*world.GameplayMap, len(maps))
	for index, mapDTO := range maps {
		expectedZoneID := expectedZoneIDs[index]
		if mapDTO.ZoneID != expectedZoneID {
			return nil, fmt.Errorf(
				"map %d must be canonical zone %q; got %q",
				index,
				expectedZoneID,
				mapDTO.ZoneID,
			)
		}

		gameplayMap, err := mapDTO.gameplayMap()
		if err != nil {
			return nil, err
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
	return gameplayMaps, nil
}

func (input gameplayMapDTO) gameplayMap() (world.GameplayMap, error) {
	width, err := safeInt(input.Width, fmt.Sprintf("map %q width", input.ZoneID))
	if err != nil {
		return world.GameplayMap{}, err
	}
	height, err := safeInt(input.Height, fmt.Sprintf("map %q height", input.ZoneID))
	if err != nil {
		return world.GameplayMap{}, err
	}
	originX, err := safeInt(input.OriginX, fmt.Sprintf("map %q originX", input.ZoneID))
	if err != nil {
		return world.GameplayMap{}, err
	}
	originY, err := safeInt(input.OriginY, fmt.Sprintf("map %q originY", input.ZoneID))
	if err != nil {
		return world.GameplayMap{}, err
	}

	tiles := make([]world.MapTile, len(input.Tiles))
	for index, tile := range input.Tiles {
		x, err := safeInt(
			tile.X,
			fmt.Sprintf("map %q tile %d x", input.ZoneID, index),
		)
		if err != nil {
			return world.GameplayMap{}, err
		}
		y, err := safeInt(
			tile.Y,
			fmt.Sprintf("map %q tile %d y", input.ZoneID, index),
		)
		if err != nil {
			return world.GameplayMap{}, err
		}
		tiles[index] = world.MapTile{
			X:        x,
			Y:        y,
			TileID:   tile.TileID,
			Walkable: tile.Walkable,
		}
	}

	return world.GameplayMap{
		ZoneID:  input.ZoneID,
		Width:   width,
		Height:  height,
		OriginX: originX,
		OriginY: originY,
		Tiles:   tiles,
	}, nil
}

func safeInt(number json.Number, label string) (int, error) {
	value, err := strconv.ParseInt(string(number), 10, 64)
	if err != nil || value < -maxSafeJSONInteger || value > maxSafeJSONInteger {
		return 0, fmt.Errorf("%s must be a safe integer", label)
	}
	converted := int(value)
	if int64(converted) != value {
		return 0, fmt.Errorf("%s is outside the platform integer range", label)
	}
	return converted, nil
}

func validateCanonicalCollections(bundle bundleDTO) error {
	if err := validateCanonicalIDs(
		`registry "npcs"`,
		ids(len(bundle.Registry.NPCs), func(index int) string {
			return bundle.Registry.NPCs[index].NPCID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "items"`,
		ids(len(bundle.Registry.Items), func(index int) string {
			return bundle.Registry.Items[index].ItemID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "monsters"`,
		ids(len(bundle.Registry.Monsters), func(index int) string {
			return bundle.Registry.Monsters[index].MonsterID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "monsterLootTables"`,
		ids(len(bundle.Registry.MonsterLootTables), func(index int) string {
			return bundle.Registry.MonsterLootTables[index].MonsterID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "quests"`,
		ids(len(bundle.Registry.Quests), func(index int) string {
			return bundle.Registry.Quests[index].QuestID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "dialogues"`,
		ids(len(bundle.Registry.Dialogues), func(index int) string {
			return bundle.Registry.Dialogues[index].ID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "dialogueSets"`,
		ids(len(bundle.Registry.DialogueSets), func(index int) string {
			return bundle.Registry.DialogueSets[index].ID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "questDialogueGroups"`,
		ids(len(bundle.Registry.QuestDialogueGroups), func(index int) string {
			return bundle.Registry.QuestDialogueGroups[index].ID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "informationDialogues"`,
		ids(len(bundle.Registry.InformationDialogues), func(index int) string {
			return bundle.Registry.InformationDialogues[index].ID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "actionDialogues"`,
		ids(len(bundle.Registry.ActionDialogues), func(index int) string {
			return bundle.Registry.ActionDialogues[index].ID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		`registry "merchants"`,
		ids(len(bundle.Registry.Merchants), func(index int) string {
			return bundle.Registry.Merchants[index].ID
		}),
	); err != nil {
		return err
	}
	if err := validateCanonicalIDs(
		"NPC placements",
		ids(len(bundle.NPCPlacements.Placements), func(index int) string {
			return bundle.NPCPlacements.Placements[index].PlacementID
		}),
	); err != nil {
		return err
	}
	return validateCanonicalIDs(
		"monster lairs",
		ids(len(bundle.MonsterLairs.Lairs), func(index int) string {
			return bundle.MonsterLairs.Lairs[index].LairID
		}),
	)
}

func ids(count int, at func(int) string) []string {
	result := make([]string, count)
	for index := range result {
		result[index] = at(index)
	}
	return result
}

func validateCanonicalIDs(label string, values []string) error {
	for index, value := range values {
		if !identifierPattern.MatchString(value) {
			return fmt.Errorf(
				"%s entry %d has malformed identifier %q",
				label,
				index,
				value,
			)
		}
		if index > 0 && values[index-1] >= value {
			return fmt.Errorf(
				"%s are not in canonical identifier order at index %d",
				label,
				index,
			)
		}
	}
	return nil
}

func buildClientProjection(
	worldRevision string,
	maps []gameplayMapDTO,
) ([]byte, string, error) {
	payloadJSON, err := json.Marshal(clientProjectionPayloadDTO{
		SchemaVersion: ClientProjectionVersion,
		WorldRevision: worldRevision,
		Maps:          maps,
	})
	if err != nil {
		return nil, "", fmt.Errorf("encode client projection payload: %w", err)
	}
	checksum := "sha256:" + sha256Hex(payloadJSON)
	projectionJSON, err := json.Marshal(clientProjectionDTO{
		SchemaVersion: ClientProjectionVersion,
		WorldRevision: worldRevision,
		Checksum:      checksum,
		Maps:          maps,
	})
	if err != nil {
		return nil, "", fmt.Errorf("encode client projection: %w", err)
	}
	return projectionJSON, checksum, nil
}

func sha256Hex(value []byte) string {
	digest := sha256.Sum256(value)
	return hex.EncodeToString(digest[:])
}

func (bundle *LoadedBundle) PublicProjectionJSON() []byte {
	if bundle == nil {
		return nil
	}
	return append([]byte(nil), bundle.projectionJSON...)
}

func (bundle *LoadedBundle) ProjectionChecksum() string {
	if bundle == nil {
		return ""
	}
	return bundle.projectionChecksum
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

func (bundle *LoadedBundle) ContentRegistry() *content.Registry {
	if bundle == nil {
		return nil
	}
	return bundle.contentRegistry
}

func (bundle *LoadedBundle) MonsterLairDefinitions() []world.MonsterLairDefinition {
	if bundle == nil {
		return nil
	}
	return copyMonsterLairDefinitions(bundle.monsterLairs)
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
