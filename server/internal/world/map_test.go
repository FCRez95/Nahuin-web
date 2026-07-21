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

func TestRookGuardStageTwoMapHasSquareMainChamber(t *testing.T) {
	gameMap, err := LoadGameplayMap(filepath.Join("..", "..", "data", "maps", "rookguard_zone2.json"))
	if err != nil {
		t.Fatal(err)
	}
	if gameMap.ZoneID != ZoneRookGuard2 || gameMap.Width != 19 || gameMap.Height != 13 || gameMap.OriginX != 0 || gameMap.OriginY != 0 {
		t.Fatalf("unexpected map declaration: %+v", gameMap)
	}

	counts := map[string]int{}
	tiles := map[Cell]MapTile{}
	for _, tile := range gameMap.Tiles {
		if tile.X < 3 || tile.X > 15 || tile.Y < 0 || tile.Y > 12 {
			t.Fatalf("tile outside square footprint: %+v", tile)
		}
		cell := Cell{X: tile.X, Y: tile.Y}
		if _, exists := tiles[cell]; exists {
			t.Fatalf("duplicate tile at %+v", cell)
		}
		tiles[cell] = tile
		counts[tile.TileID]++
	}
	if len(tiles) != 169 || counts["stone"] != 48 || counts["dirt"] != 109 || counts["grass"] != 6 || counts["sand"] != 6 || counts["water"] != 0 {
		t.Fatalf("unexpected footprint/counts: cells=%d counts=%v", len(tiles), counts)
	}
	for y := 0; y <= 12; y++ {
		for x := 3; x <= 15; x++ {
			tile, exists := tiles[Cell{X: x, Y: y}]
			if !exists {
				t.Fatalf("missing tile at (%d,%d)", x, y)
			}
			if x == 3 || x == 15 || y == 0 || y == 12 {
				if tile.TileID != "stone" || tile.Walkable {
					t.Fatalf("perimeter tile must be blocked stone: %+v", tile)
				}
			}
		}
	}
	center := tiles[Cell{X: 9, Y: 6}]
	if center.TileID != "dirt" || !center.Walkable || !gameMap.IsWalkableCell(9, 6) || !gameMap.IsWalkablePosition(Position{X: 9, Y: 6}, 0.35) {
		t.Fatalf("center terrain must be walkable dirt: %+v", center)
	}
	if !gameMap.IsWalkablePosition(Position{X: 9, Y: 4}, 0.35) || !gameMap.IsWalkableCell(9, 5) {
		t.Fatal("spawn and Crystal approach must remain walkable")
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
	}
}
