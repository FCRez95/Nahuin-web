package world

import (
	"encoding/json"
	"math"
	"os"
)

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

func LoadGameplayMap(path string) (*GameplayMap, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var gameplayMap GameplayMap
	if err := json.Unmarshal(bytes, &gameplayMap); err != nil {
		return nil, err
	}

	gameplayMap.walkableByCell = map[Cell]bool{}

	for _, tile := range gameplayMap.Tiles {
		gameplayMap.walkableByCell[Cell{X: tile.X, Y: tile.Y}] = tile.Walkable
	}

	return &gameplayMap, nil
}

func (m *GameplayMap) IsWalkableCell(x int, y int) bool {
	if m == nil {
		return true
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
		return true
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
