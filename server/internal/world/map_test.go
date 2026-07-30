package world

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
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

func TestRookGuardStageTwoMapMatchesClientCopy(t *testing.T) {
	serverPath := filepath.Join("..", "..", "data", "maps", "rookguard_zone2.json")
	clientPath := filepath.Join("..", "..", "..", "client", "public", "maps", "rookguard_zone2.json")
	serverMap, err := os.ReadFile(serverPath)
	if err != nil {
		t.Fatal(err)
	}
	clientMap, err := os.ReadFile(clientPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(serverMap, clientMap) {
		t.Fatal("server and client Stage 2 maps differ")
	}
}

func TestRookGuardStageTwoMapIsCompleteOpenSquareWithLairsVillageHealerAndShopKeeper(t *testing.T) {
	gameMap, err := LoadGameplayMap(filepath.Join("..", "..", "data", "maps", "rookguard_zone2.json"))
	if err != nil {
		t.Fatal(err)
	}
	if gameMap.ZoneID != ZoneRookGuard2 || gameMap.Width != 50 || gameMap.Height != 50 || gameMap.OriginX != 0 || gameMap.OriginY != 0 {
		t.Fatalf("unexpected map declaration: %+v", gameMap)
	}
	if len(gameMap.Tiles) != 2500 {
		t.Fatalf("expected 2,500 serialized tiles, got %d", len(gameMap.Tiles))
	}

	counts := map[string]int{}
	tiles := map[Cell]MapTile{}
	for index, tile := range gameMap.Tiles {
		expectedCell := Cell{X: index % 50, Y: index / 50}
		if tile.X != expectedCell.X || tile.Y != expectedCell.Y {
			t.Fatalf("tile %d is %+v, want complete sorted cell %+v", index, tile, expectedCell)
		}
		expectedTileID := expectedRookGuardStageTwoTileID(tile.X, tile.Y)
		if tile.TileID != expectedTileID {
			t.Fatalf("tile at %+v has tileId=%q, want %q", expectedCell, tile.TileID, expectedTileID)
		}
		expectedWalkable := expectedTileID != "stone"
		if tile.Walkable != expectedWalkable {
			t.Fatalf("tile at %+v has walkable=%t, want %t", expectedCell, tile.Walkable, expectedWalkable)
		}
		tiles[expectedCell] = tile
		counts[tile.TileID]++
	}
	if len(tiles) != 2500 || len(counts) != 3 || counts["stone"] != 312 || counts["dirt"] != 414 || counts["grass"] != 1774 {
		t.Fatalf("unexpected square/counts: cells=%d counts=%v", len(tiles), counts)
	}

	reachable := map[Cell]bool{}
	queue := []Cell{{X: 6, Y: 4}}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		if reachable[cell] || !gameMap.IsWalkableCell(cell.X, cell.Y) {
			continue
		}
		reachable[cell] = true
		queue = append(queue, Cell{cell.X + 1, cell.Y}, Cell{cell.X - 1, cell.Y}, Cell{cell.X, cell.Y + 1}, Cell{cell.X, cell.Y - 1})
	}
	for cell, tile := range tiles {
		if tile.Walkable && !reachable[cell] {
			t.Fatalf("walkable tile is unreachable from spawn: %+v", cell)
		}
		if reachable[cell] && !gameMap.IsWalkablePosition(Position{X: float64(cell.X), Y: float64(cell.Y)}, 0.35) {
			t.Fatalf("reachable tile center rejects a radius 0.35 body: %+v", cell)
		}
	}
	if len(reachable) != 2188 {
		t.Fatalf("expected 2,188 reachable walkable tiles, got %d", len(reachable))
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
	}
	for _, lair := range DefaultRookGuardMonsterLairs() {
		for _, location := range lair.Locations {
			for _, population := range location.Populations {
				for slotIndex, position := range population.SpawnPositions {
					placements = append(placements, bodyPlacement{
						label:    fmt.Sprintf("%s/%s/%s/%d", lair.LairID, location.LocationID, population.MonsterType, slotIndex+1),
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
		if tiles[PositionToCell(placement.position)].TileID != "dirt" {
			t.Fatalf("%s is not on authored dirt at %+v", placement.label, placement.position)
		}
		for _, other := range placements[index+1:] {
			if DistanceBetween(placement.position, other.position) < placement.radius+other.radius {
				t.Fatalf("%s and %s overlap at %+v and %+v", placement.label, other.label, placement.position, other.position)
			}
		}
	}

	for _, wall := range []Position{
		{X: 0, Y: 20},
		{X: 12, Y: 6},
		{X: 3, Y: 12},
		{X: 23, Y: 25},
		{X: 40, Y: 36},
		{X: 26, Y: 43},
		{X: 37, Y: 43},
		{X: 4, Y: 47},
	} {
		if gameMap.IsWalkablePosition(wall, 0.35) {
			t.Fatalf("representative wall is walkable: %+v", wall)
		}
	}
	for _, openGrass := range []Position{
		{X: 1, Y: 34},
		{X: 13, Y: 34},
		{X: 5, Y: 31},
		{X: 40, Y: 20},
		{X: 20, Y: 40},
		{X: 48, Y: 7},
		{X: 22, Y: 31},
		{X: 41, Y: 31},
	} {
		cell := PositionToCell(openGrass)
		if tiles[cell].TileID != "grass" || !gameMap.IsWalkablePosition(openGrass, 0.35) {
			t.Fatalf("open lair/village boundary is not walkable grass: %+v tile=%+v", openGrass, tiles[cell])
		}
	}

	for _, row := range []struct {
		minY, maxY int
	}{
		{minY: 25, maxY: 29},
		{minY: 32, maxY: 36},
	} {
		for y := row.minY; y <= row.maxY; y++ {
			for x := 28; x <= 35; x++ {
				if !tiles[Cell{X: x, Y: y}].Walkable {
					t.Fatalf("instructor-row gap is blocked at (%d,%d)", x, y)
				}
			}
		}
	}
	for y := 39; y <= 43; y++ {
		for x := 31; x <= 32; x++ {
			if !tiles[Cell{X: x, Y: y}].Walkable {
				t.Fatalf("northern two-column gap is blocked at (%d,%d)", x, y)
			}
		}
	}
	for _, door := range []Cell{{X: 28, Y: 39}, {X: 35, Y: 39}, {X: 2, Y: 45}} {
		if tile := tiles[door]; tile.TileID != "dirt" || !tile.Walkable {
			t.Fatalf("target south-facing door is not walkable dirt: %+v tile=%+v", door, tile)
		}
	}
	for _, hutCenter := range []Cell{{X: 35, Y: 41}, {X: 2, Y: 47}} {
		if tile := tiles[hutCenter]; tile.TileID != "dirt" || !tile.Walkable {
			t.Fatalf("hut center is not walkable dirt: %+v tile=%+v", hutCenter, tile)
		}
	}
}

func expectedRookGuardStageTwoTileID(x, y int) string {
	tileID := "grass"
	if x == 0 || x == 49 || y == 0 || y == 49 {
		tileID = "stone"
	}

	if x >= 0 && x <= 12 && y >= 0 && y <= 12 {
		entrance := y == 12 && x >= 5 && x <= 7
		perimeter := x == 0 || x == 12 || y == 0 || y == 12
		if perimeter && !entrance {
			tileID = "stone"
		} else {
			tileID = "dirt"
		}
	}

	if inRectangle(x, y, 6, 7, 12, 14) ||
		inRectangle(x, y, 6, 30, 13, 14) ||
		inRectangle(x, y, 29, 30, 13, 43) ||
		inRectangle(x, y, 6, 6, 14, 38) ||
		inRectangle(x, y, 30, 45, 13, 13) ||
		inRectangle(x, y, 45, 45, 2, 13) ||
		inRectangle(x, y, 28, 32, 29, 33) ||
		inRectangle(x, y, 27, 36, 27, 28) ||
		inRectangle(x, y, 27, 36, 34, 35) ||
		inRectangle(x, y, 28, 35, 38, 39) {
		tileID = "dirt"
	}

	type hut struct {
		minX, maxX int
		minY, maxY int
		door       Cell
	}
	huts := []hut{
		{minX: 23, maxX: 27, minY: 25, maxY: 29, door: Cell{X: 27, Y: 27}},
		{minX: 36, maxX: 40, minY: 25, maxY: 29, door: Cell{X: 36, Y: 27}},
		{minX: 23, maxX: 27, minY: 32, maxY: 36, door: Cell{X: 27, Y: 34}},
		{minX: 36, maxX: 40, minY: 32, maxY: 36, door: Cell{X: 36, Y: 34}},
		{minX: 26, maxX: 30, minY: 39, maxY: 43, door: Cell{X: 28, Y: 39}},
		{minX: 33, maxX: 37, minY: 39, maxY: 43, door: Cell{X: 35, Y: 39}},
		{minX: 0, maxX: 4, minY: 45, maxY: 49, door: Cell{X: 2, Y: 45}},
	}
	for _, hut := range huts {
		if !inRectangle(x, y, hut.minX, hut.maxX, hut.minY, hut.maxY) {
			continue
		}
		door := x == hut.door.X && y == hut.door.Y
		perimeter := x == hut.minX || x == hut.maxX || y == hut.minY || y == hut.maxY
		if perimeter && !door {
			tileID = "stone"
		} else {
			tileID = "dirt"
		}
	}

	for _, lair := range DefaultRookGuardMonsterLairs() {
		for _, location := range lair.Locations {
			for _, population := range location.Populations {
				for _, position := range population.SpawnPositions {
					if position == (Position{X: float64(x), Y: float64(y)}) {
						return "dirt"
					}
				}
			}
		}
	}
	return tileID
}

func inRectangle(x, y, minX, maxX, minY, maxY int) bool {
	return x >= minX && x <= maxX && y >= minY && y <= maxY
}
