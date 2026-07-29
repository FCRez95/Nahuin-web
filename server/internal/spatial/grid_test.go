package spatial

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"testing"
)

func BenchmarkSpatialCandidates(b *testing.B) {
	points := make(map[int]Point, 10_000)
	for key := range 10_000 {
		points[key] = Point{
			X: float64((key*37)%1000) / 4,
			Y: float64((key*73)%1000) / 4,
		}
	}
	center := Point{X: 125, Y: 125}
	const radius = 9.0
	expected := 0
	for _, point := range points {
		if WithinRadius(center, point, radius) {
			expected++
		}
	}
	for _, cellSize := range []float64{4, 6, 8} {
		b.Run(fmt.Sprintf("cell_%g", cellSize), func(b *testing.B) {
			grid, err := NewGrid[int](cellSize)
			if err != nil {
				b.Fatal(err)
			}
			for key, point := range points {
				if err := grid.Upsert(key, point); err != nil {
					b.Fatal(err)
				}
			}
			candidateCount := 0
			b.ResetTimer()
			for range b.N {
				candidates, err := grid.Candidates(center, radius)
				if err != nil {
					b.Fatal(err)
				}
				candidateCount = len(candidates)
				accepted := 0
				for _, candidate := range candidates {
					if WithinRadius(center, candidate.Point, radius) {
						accepted++
					}
				}
				if accepted != expected {
					b.Fatalf("accepted=%d want=%d", accepted, expected)
				}
			}
			b.ReportMetric(float64(candidateCount), "candidates/query")
			b.ReportMetric(float64(expected), "exact/query")
		})
	}
}

func TestWorldCellGridTracksBoundariesMovementAndRemoval(t *testing.T) {
	grid, err := NewGrid[string](6)
	if err != nil {
		t.Fatal(err)
	}
	points := map[string]Point{
		"negative-edge": {X: -6, Y: 0},
		"negative-near": {X: math.Nextafter(0, -1), Y: 0},
		"zero":          {X: 0, Y: 0},
		"six":           {X: 6, Y: 0},
		"twelve":        {X: 12, Y: 0},
	}
	for key, point := range points {
		if err := grid.Upsert(key, point); err != nil {
			t.Fatalf("Upsert(%q): %v", key, err)
		}
	}

	if err := grid.Upsert("zero", Point{X: 5.9, Y: 5.9}); err != nil {
		t.Fatal(err)
	}
	if err := grid.Upsert("zero", Point{X: 6.1, Y: 6.1}); err != nil {
		t.Fatal(err)
	}
	if got, ok := grid.Get("zero"); !ok || got != (Point{X: 6.1, Y: 6.1}) {
		t.Fatalf("Get(zero) = %+v, %v", got, ok)
	}
	if !grid.Remove("zero") {
		t.Fatal("first removal returned false")
	}
	if grid.Remove("zero") {
		t.Fatal("idempotent removal returned true")
	}
}

func TestWorldCellGridCandidatesAreBroadAndNeverDuplicate(t *testing.T) {
	grid, err := NewGrid[string](6)
	if err != nil {
		t.Fatal(err)
	}
	for key, point := range map[string]Point{
		"inside":  {X: 3, Y: 4},
		"edge":    {X: 5, Y: 0},
		"outside": {X: 5.1, Y: 0},
	} {
		if err := grid.Upsert(key, point); err != nil {
			t.Fatal(err)
		}
	}
	candidates, err := grid.Candidates(Point{}, 5)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	exact := make([]string, 0)
	for _, candidate := range candidates {
		if seen[candidate.Key] {
			t.Fatalf("duplicate candidate %q", candidate.Key)
		}
		seen[candidate.Key] = true
		if WithinRadius(Point{}, candidate.Point, 5) {
			exact = append(exact, candidate.Key)
		}
	}
	sort.Strings(exact)
	if want := []string{"edge", "inside"}; !equalStrings(exact, want) {
		t.Fatalf("exact candidates = %v, want %v", exact, want)
	}
}

func TestWorldCellGridMatchesBruteForce(t *testing.T) {
	random := rand.New(rand.NewSource(1605))
	for _, cellSize := range []float64{4, 6, 8} {
		grid, err := NewGrid[int](cellSize)
		if err != nil {
			t.Fatal(err)
		}
		points := make(map[int]Point, 400)
		for key := range 400 {
			point := Point{
				X: random.Float64()*120 - 60,
				Y: random.Float64()*120 - 60,
			}
			points[key] = point
			if err := grid.Upsert(key, point); err != nil {
				t.Fatal(err)
			}
		}
		for query := range 200 {
			center := Point{
				X: random.Float64()*120 - 60,
				Y: random.Float64()*120 - 60,
			}
			radius := random.Float64() * 20
			candidates, err := grid.Candidates(center, radius)
			if err != nil {
				t.Fatal(err)
			}
			actual := make([]int, 0)
			for _, candidate := range candidates {
				if WithinRadius(center, candidate.Point, radius) {
					actual = append(actual, candidate.Key)
				}
			}
			expected := make([]int, 0)
			for key, point := range points {
				if WithinRadius(center, point, radius) {
					expected = append(expected, key)
				}
			}
			sort.Ints(actual)
			sort.Ints(expected)
			if !equalInts(actual, expected) {
				t.Fatalf(
					"cell size %.0f query %d mismatch: got %v, want %v",
					cellSize,
					query,
					actual,
					expected,
				)
			}
		}
	}
}

func TestWorldCellGridRejectsInvalidGeometry(t *testing.T) {
	for _, cellSize := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := NewGrid[string](cellSize); err == nil {
			t.Fatalf("NewGrid(%v) succeeded", cellSize)
		}
	}
	grid, err := NewGrid[string](6)
	if err != nil {
		t.Fatal(err)
	}
	if err := grid.Upsert("nan", Point{X: math.NaN()}); err == nil {
		t.Fatal("Upsert accepted NaN")
	}
	if _, err := grid.Candidates(Point{}, math.Inf(1)); err == nil {
		t.Fatal("Candidates accepted infinity")
	}
	if WithinRadius(Point{}, Point{}, -1) {
		t.Fatal("WithinRadius accepted negative radius")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}
