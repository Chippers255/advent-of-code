package day02

import (
	"testing"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"oo", "7"},
		{"obbvb", "16"},
	}

	s := Solver{}
	for _, tt := range tests {
		got, err := s.Part1(solver.Context{Year: 2026, Day: 2, Input: []byte(tt.input), Sample: true})
		if err != nil {
			t.Fatalf("Part1(%q) error: %v", tt.input, err)
		}
		if got != tt.want {
			t.Fatalf("Part1(%q) = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestPart2(t *testing.T) {
	t.Skip("part 2 not implemented yet")
}
