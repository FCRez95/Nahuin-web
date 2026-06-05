package world

import "testing"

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
