package spatial

import (
	"fmt"
	"math"
)

// Point is a finite position measured in world units.
type Point struct {
	X float64
	Y float64
}

// Cell identifies one square bucket in a Grid.
type Cell struct {
	X int
	Y int
}

// Entry is a candidate returned from one or more intersecting cells.
type Entry[K comparable] struct {
	Key   K
	Point Point
}

type QueryStats struct {
	CellsVisited int
	Candidates   int
}

// Grid is a caller-synchronized broad-phase spatial index.
type Grid[K comparable] struct {
	cellSize float64
	entries  map[K]Point
	cells    map[Cell]map[K]struct{}
}

func NewGrid[K comparable](cellSize float64) (*Grid[K], error) {
	if !finite(cellSize) || cellSize <= 0 {
		return nil, fmt.Errorf("spatial grid cell size must be finite and positive")
	}
	return &Grid[K]{
		cellSize: cellSize,
		entries:  make(map[K]Point),
		cells:    make(map[Cell]map[K]struct{}),
	}, nil
}

func (g *Grid[K]) Upsert(key K, point Point) error {
	if g == nil {
		return fmt.Errorf("spatial grid is nil")
	}
	if !validPoint(point) {
		return fmt.Errorf("spatial grid point must be finite")
	}

	nextCell := g.cellFor(point)
	if previous, exists := g.entries[key]; exists {
		previousCell := g.cellFor(previous)
		if previousCell != nextCell {
			g.removeFromCell(key, previousCell)
		}
	}
	if g.cells[nextCell] == nil {
		g.cells[nextCell] = make(map[K]struct{})
	}
	g.cells[nextCell][key] = struct{}{}
	g.entries[key] = point
	return nil
}

func (g *Grid[K]) Remove(key K) bool {
	if g == nil {
		return false
	}
	point, exists := g.entries[key]
	if !exists {
		return false
	}
	delete(g.entries, key)
	g.removeFromCell(key, g.cellFor(point))
	return true
}

func (g *Grid[K]) Get(key K) (Point, bool) {
	if g == nil {
		return Point{}, false
	}
	point, exists := g.entries[key]
	return point, exists
}

// Candidates returns every entry in a cell touched by the circle's bounding
// square. Callers must apply their exact geometry predicate afterward.
func (g *Grid[K]) Candidates(center Point, radius float64) ([]Entry[K], error) {
	entries, _, err := g.CandidatesWithStats(center, radius)
	return entries, err
}

func (g *Grid[K]) CandidatesWithStats(
	center Point,
	radius float64,
) ([]Entry[K], QueryStats, error) {
	if g == nil {
		return nil, QueryStats{}, fmt.Errorf("spatial grid is nil")
	}
	if !validPoint(center) {
		return nil, QueryStats{}, fmt.Errorf("spatial query center must be finite")
	}
	if !finite(radius) || radius < 0 {
		return nil, QueryStats{}, fmt.Errorf("spatial query radius must be finite and nonnegative")
	}

	minCell := g.cellFor(Point{X: center.X - radius, Y: center.Y - radius})
	maxCell := g.cellFor(Point{X: center.X + radius, Y: center.Y + radius})
	result := make([]Entry[K], 0)
	stats := QueryStats{}
	for cellY := minCell.Y; cellY <= maxCell.Y; cellY++ {
		for cellX := minCell.X; cellX <= maxCell.X; cellX++ {
			stats.CellsVisited++
			for key := range g.cells[Cell{X: cellX, Y: cellY}] {
				result = append(result, Entry[K]{
					Key:   key,
					Point: g.entries[key],
				})
			}
		}
	}
	stats.Candidates = len(result)
	return result, stats, nil
}

func DistanceSquared(a, b Point) float64 {
	deltaX := a.X - b.X
	deltaY := a.Y - b.Y
	return deltaX*deltaX + deltaY*deltaY
}

func WithinRadius(a, b Point, radius float64) bool {
	return validPoint(a) &&
		validPoint(b) &&
		finite(radius) &&
		radius >= 0 &&
		DistanceSquared(a, b) <= radius*radius
}

func (g *Grid[K]) cellFor(point Point) Cell {
	return Cell{
		X: int(math.Floor(point.X / g.cellSize)),
		Y: int(math.Floor(point.Y / g.cellSize)),
	}
}

func (g *Grid[K]) removeFromCell(key K, cell Cell) {
	members := g.cells[cell]
	delete(members, key)
	if len(members) == 0 {
		delete(g.cells, cell)
	}
}

func validPoint(point Point) bool {
	return finite(point.X) && finite(point.Y)
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
