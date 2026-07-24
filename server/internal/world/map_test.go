package world

import (
	"bytes"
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

func TestRookGuardStageTwoMapConnectsMainChamberAndInstructorVillage(t *testing.T) {
	gameMap, err := LoadGameplayMap(filepath.Join("..", "..", "data", "maps", "rookguard_zone2.json"))
	if err != nil {
		t.Fatal(err)
	}
	if gameMap.ZoneID != ZoneRookGuard2 || gameMap.Width != 19 || gameMap.Height != 29 || gameMap.OriginX != 0 || gameMap.OriginY != 0 {
		t.Fatalf("unexpected map declaration: %+v", gameMap)
	}
	if len(gameMap.Tiles) != 445 {
		t.Fatalf("expected 445 serialized tiles, got %d", len(gameMap.Tiles))
	}

	counts := map[string]int{}
	tiles := map[Cell]MapTile{}
	for index, tile := range gameMap.Tiles {
		if index > 0 {
			previous := gameMap.Tiles[index-1]
			if tile.Y < previous.Y || (tile.Y == previous.Y && tile.X <= previous.X) {
				t.Fatalf("tiles are not sorted by ascending y then x at indexes %d and %d: %+v then %+v", index-1, index, previous, tile)
			}
		}
		inChamber := tile.X >= 3 && tile.X <= 15 && tile.Y >= 0 && tile.Y <= 12
		inVillage := tile.X >= 1 && tile.X <= 17 && tile.Y >= 12 && tile.Y <= 28
		if !inChamber && !inVillage {
			t.Fatalf("tile outside chamber and village footprints: %+v", tile)
		}
		cell := Cell{X: tile.X, Y: tile.Y}
		if _, exists := tiles[cell]; exists {
			t.Fatalf("duplicate tile at %+v", cell)
		}
		tiles[cell] = tile
		counts[tile.TileID]++
		switch tile.TileID {
		case "stone":
			if tile.Walkable {
				t.Fatalf("stone tile must be blocked: %+v", tile)
			}
		case "dirt", "grass":
			if !tile.Walkable {
				t.Fatalf("%s tile must be walkable: %+v", tile.TileID, tile)
			}
		default:
			t.Fatalf("illegal Stage 2 tile ID: %+v", tile)
		}
	}
	if len(tiles) != 445 || len(counts) != 3 || counts["stone"] != 156 || counts["dirt"] != 223 || counts["grass"] != 66 {
		t.Fatalf("unexpected footprint/counts: cells=%d counts=%v", len(tiles), counts)
	}

	requireTile := func(x, y int, tileID string, walkable bool) {
		t.Helper()
		tile, exists := tiles[Cell{X: x, Y: y}]
		if !exists {
			t.Fatalf("missing tile at (%d,%d)", x, y)
		}
		if tile.TileID != tileID || tile.Walkable != walkable {
			t.Fatalf("tile at (%d,%d) = %+v, want tileId=%q walkable=%t", x, y, tile, tileID, walkable)
		}
	}

	for y := 0; y <= 12; y++ {
		for x := 3; x <= 15; x++ {
			entrance := y == 12 && x >= 8 && x <= 10
			perimeter := x == 3 || x == 15 || y == 0 || y == 12
			if perimeter && !entrance {
				requireTile(x, y, "stone", false)
			} else {
				requireTile(x, y, "dirt", true)
			}
		}
	}

	for y := 12; y <= 28; y++ {
		for x := 1; x <= 17; x++ {
			entrance := y == 12 && x >= 8 && x <= 10
			boundary := x == 1 || x == 17 || y == 12 || y == 28
			if boundary && !entrance {
				requireTile(x, y, "stone", false)
			}
		}
	}

	for y := 12; y <= 27; y++ {
		for x := 8; x <= 10; x++ {
			requireTile(x, y, "dirt", true)
		}
	}
	for y := 19; y <= 23; y++ {
		for x := 7; x <= 11; x++ {
			requireTile(x, y, "dirt", true)
		}
	}
	for _, y := range []int{17, 24} {
		for x := 6; x <= 12; x++ {
			requireTile(x, y, "dirt", true)
		}
	}

	type hut struct {
		minX, maxX int
		minY, maxY int
		door       Cell
	}
	huts := []hut{
		{minX: 2, maxX: 6, minY: 15, maxY: 19, door: Cell{X: 6, Y: 17}},
		{minX: 12, maxX: 16, minY: 15, maxY: 19, door: Cell{X: 12, Y: 17}},
		{minX: 2, maxX: 6, minY: 22, maxY: 26, door: Cell{X: 6, Y: 24}},
		{minX: 12, maxX: 16, minY: 22, maxY: 26, door: Cell{X: 12, Y: 24}},
	}
	for _, hut := range huts {
		for y := hut.minY; y <= hut.maxY; y++ {
			for x := hut.minX; x <= hut.maxX; x++ {
				cell := Cell{X: x, Y: y}
				perimeter := x == hut.minX || x == hut.maxX || y == hut.minY || y == hut.maxY
				if perimeter && cell != hut.door {
					requireTile(x, y, "stone", false)
				} else {
					requireTile(x, y, "dirt", true)
				}
			}
		}
	}

	for _, position := range []Position{
		{X: 9, Y: 4},
		{X: 9, Y: 6},
		{X: 9, Y: 21},
		{X: 4, Y: 17},
		{X: 14, Y: 17},
		{X: 4, Y: 24},
		{X: 14, Y: 24},
	} {
		cell := PositionToCell(position)
		requireTile(cell.X, cell.Y, "dirt", true)
		if !gameMap.IsWalkablePosition(position, 0.35) {
			t.Fatalf("required gameplay position is not walkable for radius 0.35: %+v", position)
		}
	}
	for _, position := range []Position{
		{X: 1, Y: 14},
		{X: 3, Y: 12},
		{X: 2, Y: 15},
		{X: 16, Y: 26},
		{X: 9, Y: 28},
	} {
		if gameMap.IsWalkablePosition(position, 0.35) {
			t.Fatalf("representative wall position is walkable: %+v", position)
		}
	}

	reachable := map[Cell]bool{}
	queue := []Cell{{X: 9, Y: 4}}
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
	if len(reachable) != 289 {
		t.Fatalf("expected 289 reachable walkable tiles, got %d", len(reachable))
	}
}
