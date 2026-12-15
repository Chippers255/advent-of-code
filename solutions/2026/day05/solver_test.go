package day05

import (
	"testing"
	"time"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

var sampleInput = []byte("[9] [*9] [/2] [1->9] [oct] [bksp]\n")

func TestButtons(t *testing.T) {
	cases := []struct {
		token string
		in    int
		want  int
	}{
		{"[3]", 0, 3},
		{"[3]", 3, 33},
		{"[*11]", 0, 0},
		{"[*11]", 123, 1353},
		{"[/7]", 118, 16},
		{"[/7]", 16, 2},
		{"[1->8]", 101, 808},
		{"[0->8]", 0, 8},
		{"[1->0]", 12, 2},
		{"[oct]", 123, 173},
		{"[oct]", 173, 255},
		{"[bksp]", 26, 2},
		{"[bksp]", 2, 0},
		{"[bksp]", 0, 0},
	}

	for _, tc := range cases {
		btn, err := parseButton(tc.token)
		if err != nil {
			t.Fatalf("parseButton(%q) error: %v", tc.token, err)
		}
		got, err := btn.Apply(tc.in)
		if err != nil {
			t.Fatalf("%s.Apply(%d) error: %v", tc.token, tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("%s.Apply(%d) = %d, want %d", tc.token, tc.in, got, tc.want)
		}
	}
}

func TestPart1(t *testing.T) {
	s := Solver{}
	start := time.Now()
	got, err := s.Part1(solver.Context{Year: 2026, Day: 5, Input: sampleInput, Sample: true})
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("Part1 error: %v", err)
	}
	if got != "4268" {
		t.Fatalf("Part1 = %s, want %s (%s)", got, "4268", duration)
	}
	t.Logf("Part1 = %s (%s)", got, duration)
}

func TestPart2(t *testing.T) {
	s := Solver{}
	start := time.Now()
	got, err := s.Part2(solver.Context{Year: 2026, Day: 5, Input: sampleInput, Sample: true})
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("Part2 error: %v", err)
	}
	if got != "35332647" {
		t.Fatalf("Part2 = %s, want %s (%s)", got, "35332647", duration)
	}
	t.Logf("Part2 = %s (%s)", got, duration)
}
