package day01

import (
	"testing"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

var sampleInput = []byte(`57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`)

func TestPart1(t *testing.T) {
	s := Solver{}
	got, err := s.Part1(solver.Context{Year: 2026, Day: 1, Input: sampleInput, Sample: true})
	if err != nil {
		t.Fatalf("Part1 error: %v", err)
	}
	if got != "186276" {
		t.Fatalf("Part1 = %s, want %s", got, "186276")
	}
}

func TestPart2(t *testing.T) {
	s := Solver{}
	got, err := s.Part2(solver.Context{Year: 2026, Day: 1, Input: sampleInput, Sample: true})
	if err != nil {
		t.Fatalf("Part2 error: %v", err)
	}
	if got != "193050" {
		t.Fatalf("Part2 = %s, want %s", got, "193050")
	}
}
