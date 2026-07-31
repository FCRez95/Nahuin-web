package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPositionToCellUsesIntegerTileCenters(t *testing.T) {
	tests := []struct {
		name     string
		position Position
		want     Cell
	}{
		{
			name:     "tile center",
			position: Position{X: 4, Y: 7},
			want:     Cell{X: 4, Y: 7},
		},
		{
			name:     "inside lower half of centered tile",
			position: Position{X: 3.51, Y: 6.51},
			want:     Cell{X: 4, Y: 7},
		},
		{
			name:     "inside upper half of centered tile",
			position: Position{X: 4.49, Y: 7.49},
			want:     Cell{X: 4, Y: 7},
		},
		{
			name:     "crossed into neighboring tile",
			position: Position{X: 4.5, Y: 7.5},
			want:     Cell{X: 5, Y: 8},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := PositionToCell(test.position)
			if got != test.want {
				t.Fatalf("PositionToCell(%+v) = %+v, want %+v", test.position, got, test.want)
			}
		})
	}
}

func TestNewGameplayMapValidatesAndIndexesSparseTerrain(t *testing.T) {
	gameplayMap, err := NewGameplayMap(GameplayMap{
		ZoneID:  "test_zone",
		Width:   3,
		Height:  2,
		OriginX: 0,
		OriginY: 0,
		Tiles: []MapTile{
			{X: 0, Y: 0, TileID: "grass", Walkable: true},
			{X: 2, Y: 1, TileID: "stone", Walkable: false},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !gameplayMap.IsWalkableCell(0, 0) ||
		gameplayMap.IsWalkableCell(1, 0) ||
		gameplayMap.IsWalkableCell(2, 1) {
		t.Fatal("sparse walkability index does not match authored tiles")
	}
	if (*GameplayMap)(nil).IsWalkableCell(0, 0) ||
		(*GameplayMap)(nil).IsWalkablePosition(Position{}, 0) {
		t.Fatal("missing gameplay map must fail closed")
	}

	input := GameplayMap{
		ZoneID: "test_zone", Width: 2, Height: 2,
		Tiles: []MapTile{{X: 0, Y: 0, TileID: "grass", Walkable: true}},
	}
	for _, test := range []struct {
		name   string
		mutate func(*GameplayMap)
		want   string
	}{
		{name: "zone", mutate: func(value *GameplayMap) { value.ZoneID = "Test Zone" }, want: "malformed zone"},
		{name: "width", mutate: func(value *GameplayMap) { value.Width = 0 }, want: "invalid width"},
		{name: "origin", mutate: func(value *GameplayMap) { value.OriginX = 1 }, want: "unsupported origin"},
		{name: "bounds", mutate: func(value *GameplayMap) { value.Tiles[0].X = 2 }, want: "is outside"},
		{name: "duplicate", mutate: func(value *GameplayMap) { value.Tiles = append(value.Tiles, value.Tiles[0]) }, want: "duplicate"},
		{name: "terrain", mutate: func(value *GameplayMap) { value.Tiles[0].TileID = "lava" }, want: "unsupported terrain"},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := input
			value.Tiles = append([]MapTile(nil), input.Tiles...)
			test.mutate(&value)
			_, err := NewGameplayMap(value)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("NewGameplayMap() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestGameplayMapRegistryInstallsAtomicallyWithoutFallback(t *testing.T) {
	state := NewState()
	original := testGameplayMap("zone_1", []Cell{{X: 1, Y: 1}})
	if err := state.SetGameplayMaps(map[string]*GameplayMap{
		original.ZoneID: original,
	}); err != nil {
		t.Fatal(err)
	}

	replacement := testGameplayMap(
		ZoneRookGuard1,
		[]Cell{{X: 2, Y: 2}},
	)
	if err := state.SetGameplayMaps(map[string]*GameplayMap{
		replacement.ZoneID: replacement,
		"invalid":          nil,
	}); err == nil {
		t.Fatal("invalid replacement registry should fail")
	}
	if state.GameplayMapForZone("zone_1") != original {
		t.Fatal("failed replacement changed the installed registry")
	}
	if state.GameplayMapForZone(ZoneRookGuard1) != nil ||
		state.GameplayMapForZone("unknown_zone") != nil {
		t.Fatal("missing zone resolved through a fallback map")
	}
}

func TestInstalledRookGuardStageTwoMapSupportsRuntimeContent(t *testing.T) {
	gameMap := loadInstalledGameplayMap(t, ZoneRookGuard2)
	if gameMap.Width != 180 ||
		gameMap.Height != 120 ||
		gameMap.OriginX != 0 ||
		gameMap.OriginY != 0 ||
		len(gameMap.Tiles) != 21_600 {
		t.Fatalf(
			"unexpected installed Stage 2 map: %dx%d origin=(%d,%d) tiles=%d",
			gameMap.Width,
			gameMap.Height,
			gameMap.OriginX,
			gameMap.OriginY,
			len(gameMap.Tiles),
		)
	}

	tiles := make(map[Cell]MapTile, len(gameMap.Tiles))
	for _, tile := range gameMap.Tiles {
		tiles[Cell{X: tile.X, Y: tile.Y}] = tile
		if (tile.X == 0 || tile.Y == 0 ||
			tile.X == gameMap.Width-1 ||
			tile.Y == gameMap.Height-1) &&
			tile.Walkable {
			t.Fatalf("installed map boundary is walkable at (%d,%d)", tile.X, tile.Y)
		}
	}
	if len(tiles) != gameMap.Width*gameMap.Height {
		t.Fatalf("installed Stage 2 map is not dense: %d cells", len(tiles))
	}

	reachable := map[Cell]bool{}
	queue := []Cell{PositionToCell(RookGuardStageTwoStartPosition)}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		if reachable[cell] || !gameMap.IsWalkableCell(cell.X, cell.Y) {
			continue
		}
		reachable[cell] = true
		queue = append(
			queue,
			Cell{X: cell.X + 1, Y: cell.Y},
			Cell{X: cell.X - 1, Y: cell.Y},
			Cell{X: cell.X, Y: cell.Y + 1},
			Cell{X: cell.X, Y: cell.Y - 1},
		)
	}
	for cell, tile := range tiles {
		if tile.Walkable && !reachable[cell] {
			t.Fatalf("walkable tile is unreachable from Stage 2 start: %+v", cell)
		}
	}

	type bodyPlacement struct {
		label    string
		position Position
		radius   float64
	}
	placements := []bodyPlacement{
		{label: "Stage 2 start", position: RookGuardStageTwoStartPosition, radius: playerBodyRadius},
		{label: "Gateway Crystal", position: RookGuardGatewayCrystalPosition, radius: 0.35},
		{label: "Crys", position: RookGuardCrysPosition, radius: 0.35},
		{label: "melee instructor", position: RookGuardMeleeInstructorPosition, radius: 0.35},
		{label: "ranged instructor", position: RookGuardRangedInstructorPosition, radius: 0.35},
		{label: "support instructor", position: RookGuardSupportInstructorPosition, radius: 0.35},
		{label: "effective instructor", position: RookGuardEffectiveInstructorPosition, radius: 0.35},
		{label: "dual wielding instructor", position: RookGuardDualWieldingInstructorPosition, radius: 0.35},
		{label: "dual wielding instructor brother", position: RookGuardDualWieldingInstructorBrotherPosition, radius: 0.35},
		{label: "Healer", position: RookGuardHealerPosition, radius: 0.35},
		{label: "Shop Keeper", position: RookGuardShopKeeperPosition, radius: 0.35},
	}
	for _, lair := range DefaultRookGuardMonsterLairs() {
		for _, location := range lair.Locations {
			for _, population := range location.Populations {
				for slotIndex, position := range population.SpawnPositions {
					placements = append(placements, bodyPlacement{
						label: fmt.Sprintf(
							"%s/%s/%s/%d",
							lair.LairID,
							location.LocationID,
							population.MonsterType,
							slotIndex+1,
						),
						position: position,
						radius:   monsterSpawnBodyRadius,
					})
				}
			}
		}
	}
	for index, placement := range placements {
		if !gameMap.IsWalkablePosition(placement.position, placement.radius) {
			t.Fatalf("%s is not walkable at %+v", placement.label, placement.position)
		}
		if tile := tiles[PositionToCell(placement.position)]; tile.TileID != "dirt" {
			t.Fatalf("%s is not on authored dirt at %+v: %+v", placement.label, placement.position, tile)
		}
		for _, other := range placements[index+1:] {
			if DistanceBetween(placement.position, other.position) <
				placement.radius+other.radius {
				t.Fatalf(
					"%s and %s overlap at %+v and %+v",
					placement.label,
					other.label,
					placement.position,
					other.position,
				)
			}
		}
	}
}

func loadInstalledGameplayMap(t *testing.T, zoneID string) *GameplayMap {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate world map test")
	}
	artifactJSON, err := os.ReadFile(filepath.Join(
		filepath.Dir(filename),
		"..",
		"..",
		"data",
		"world",
		"nahuin-world.json",
	))
	if err != nil {
		t.Fatal(err)
	}
	var artifact struct {
		Maps []GameplayMap `json:"maps"`
	}
	if err := json.Unmarshal(artifactJSON, &artifact); err != nil {
		t.Fatal(err)
	}
	for _, candidate := range artifact.Maps {
		if candidate.ZoneID != zoneID {
			continue
		}
		gameplayMap, err := NewGameplayMap(candidate)
		if err != nil {
			t.Fatal(err)
		}
		return gameplayMap
	}
	t.Fatalf("installed World Bundle does not contain zone %q", zoneID)
	return nil
}
