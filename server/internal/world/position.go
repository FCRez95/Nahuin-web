package world

import "math"

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func DistanceBetween(a Position, b Position) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}

func MoveToward(current Position, target Position, maxDistanceDelta float64) Position {
	distance := DistanceBetween(current, target)
	if distance == 0 || distance <= maxDistanceDelta {
		return target
	}

	ratio := maxDistanceDelta / distance

	return Position{
		X: current.X + (target.X-current.X)*ratio,
		Y: current.Y + (target.Y-current.Y)*ratio,
	}
}
