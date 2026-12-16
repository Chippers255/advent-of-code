package day06

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

var sampleInput = []byte(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`)

func TestPart1(t *testing.T) {
	s := Solver{}
	start := time.Now()
	got, err := s.Part1(solver.Context{Year: 2026, Day: 6, Input: sampleInput, Sample: true})
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("Part1 error: %v", err)
	}
	if got != "6" {
		t.Fatalf("Part1 = %s, want %s (%s)", got, "6", duration)
	}
	t.Logf("Part1 = %s (%s)", got, duration)
}

func TestPart2(t *testing.T) {
	s := Solver{}
	start := time.Now()
	got, err := s.Part2(solver.Context{Year: 2026, Day: 6, Input: sampleInput, Sample: true})
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("Part2 error: %v", err)
	}
	if got != "12,22" {
		t.Fatalf("Part2 = %s, want %s (%s)", got, "12,22", duration)
	}
	t.Logf("Part2 = %s (%s)", got, duration)
}

// buildSyntheticGrid builds a partial adjacency input starting from an interior
// node to verify backtracking when the first line is not a corner.
func buildSyntheticGrid(n int) ([]byte, string) {
	idAt := func(x, y int) string {
		return fmt.Sprintf("L%d", y*n+x+1)
	}

	var b strings.Builder
	center := idAt(n/2, n/2)
	// Emit the center node first so reconstruction starts in the interior.
	fmt.Fprintf(&b, "%s-%s,%s,%s,%s\n",
		center,
		idAt(n/2+1, n/2),
		idAt(n/2-1, n/2),
		idAt(n/2, n/2+1),
		idAt(n/2, n/2-1),
	)

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var rightDown []string
			if x+1 < n {
				rightDown = append(rightDown, idAt(x+1, y))
			}
			if y+1 < n {
				rightDown = append(rightDown, idAt(x, y+1))
			}
			if len(rightDown) > 0 {
				fmt.Fprintf(&b, "%s-%s\n", idAt(x, y), strings.Join(rightDown, ","))
			}
		}
	}

	return []byte(b.String()), center
}

func TestPart1LargerGrids(t *testing.T) {
	for _, n := range []int{5, 15, 51} {
		input, want := buildSyntheticGrid(n)
		s := Solver{}
		start := time.Now()
		got, err := s.Part1(solver.Context{Year: 2026, Day: 6, Input: input, Sample: true})
		duration := time.Since(start)
		if err != nil {
			t.Fatalf("%dx%d Part1 error: %v", n, n, err)
		}
		if got != want {
			t.Fatalf("%dx%d Part1 = %s, want %s (%s)", n, n, got, want, duration)
		}
		t.Logf("%dx%d Part1 = %s (%s)", n, n, got, duration)
	}
}
