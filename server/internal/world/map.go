package world

import (
	"fmt"
	"math"
	"regexp"
)

const maxSafeMapDimension = 9_007_199_254_740_991 / 64

var gameplayMapZoneIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var supportedTerrainTileIDs = map[string]struct{}{
	"dirt":  {},
	"grass": {},
	"sand":  {},
	"stone": {},
	"water": {},
}

type GameplayMap struct {
	ZoneID  string    `json:"zoneId"`
	Width   int       `json:"width"`
	Height  int       `json:"height"`
	OriginX int       `json:"originX"`
	OriginY int       `json:"originY"`
	Tiles   []MapTile `json:"tiles"`

	walkableByCell map[Cell]bool
}

type MapTile struct {
	X        int    `json:"x"`
	Y        int    `json:"y"`
	TileID   string `json:"tileId"`
	Walkable bool   `json:"walkable"`
}

type Cell struct {
	X int
	Y int
}

func NewGameplayMap(input GameplayMap) (*GameplayMap, error) {
	if !gameplayMapZoneIDPattern.MatchString(input.ZoneID) {
		return nil, fmt.Errorf("gameplay map has malformed zone ID %q", input.ZoneID)
	}
	if input.Width <= 0 || input.Width > maxSafeMapDimension {
		return nil, fmt.Errorf(
			"gameplay map %q has invalid width %d",
			input.ZoneID,
			input.Width,
		)
	}
	if input.Height <= 0 || input.Height > maxSafeMapDimension {
		return nil, fmt.Errorf(
			"gameplay map %q has invalid height %d",
			input.ZoneID,
			input.Height,
		)
	}
	if input.OriginX != 0 || input.OriginY != 0 {
		return nil, fmt.Errorf(
			"gameplay map %q has unsupported origin (%d, %d)",
			input.ZoneID,
			input.OriginX,
			input.OriginY,
		)
	}

	gameplayMap := input
	gameplayMap.Tiles = append([]MapTile(nil), input.Tiles...)
	gameplayMap.walkableByCell = make(map[Cell]bool, len(gameplayMap.Tiles))
	for index, tile := range gameplayMap.Tiles {
		if tile.X < 0 || tile.X >= gameplayMap.Width ||
			tile.Y < 0 || tile.Y >= gameplayMap.Height {
			return nil, fmt.Errorf(
				"gameplay map %q tile %d coordinate (%d, %d) is outside %dx%d",
				gameplayMap.ZoneID,
				index,
				tile.X,
				tile.Y,
				gameplayMap.Width,
				gameplayMap.Height,
			)
		}
		cell := Cell{X: tile.X, Y: tile.Y}
		if _, duplicate := gameplayMap.walkableByCell[cell]; duplicate {
			return nil, fmt.Errorf(
				"gameplay map %q contains duplicate tile coordinate (%d, %d)",
				gameplayMap.ZoneID,
				tile.X,
				tile.Y,
			)
		}
		if _, supported := supportedTerrainTileIDs[tile.TileID]; !supported {
			return nil, fmt.Errorf(
				"gameplay map %q tile (%d, %d) has unsupported terrain %q",
				gameplayMap.ZoneID,
				tile.X,
				tile.Y,
				tile.TileID,
			)
		}
		gameplayMap.walkableByCell[cell] = tile.Walkable
	}

	return &gameplayMap, nil
}

func (m *GameplayMap) IsWalkableCell(x int, y int) bool {
	if m == nil {
		return false
	}

	walkable, exists := m.walkableByCell[Cell{X: x, Y: y}]
	if !exists {
		return false
	}

	return walkable
}

func PositionToCell(position Position) Cell {
	return Cell{
		X: int(math.Floor(position.X + 0.5)),
		Y: int(math.Floor(position.Y + 0.5)),
	}
}

func (m *GameplayMap) IsWalkablePosition(position Position, radius float64) bool {
	if m == nil {
		return false
	}

	points := []Position{
		{X: position.X, Y: position.Y},
		{X: position.X + radius, Y: position.Y},
		{X: position.X - radius, Y: position.Y},
		{X: position.X, Y: position.Y + radius},
		{X: position.X, Y: position.Y - radius},
		{X: position.X + radius, Y: position.Y + radius},
		{X: position.X + radius, Y: position.Y - radius},
		{X: position.X - radius, Y: position.Y + radius},
		{X: position.X - radius, Y: position.Y - radius},
	}

	for _, point := range points {
		cell := PositionToCell(point)
		if !m.IsWalkableCell(cell.X, cell.Y) {
			return false
		}
	}

	return true
}
