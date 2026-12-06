package day04

import (
	"testing"
	"time"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

var sampleInput = []byte(`rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`)

var barcodeSamples = []struct {
	barcode string
	want    int
}{
	{barcode: "rgbrgbrgbr", want: 3},
	{barcode: "?rv", want: 2},
	{barcode: "o??v???y", want: 5},
	{barcode: "??bg?v??", want: 4},
	{barcode: "??b?????", want: 1},
	{barcode: "???", want: 1},
	{barcode: "?rg", want: 2},
	{barcode: "r?g", want: 3},
}

func TestFewestInstructions(t *testing.T) {
	for _, tc := range barcodeSamples {
		t.Run(tc.barcode, func(t *testing.T) {
			start := time.Now()
			got, err := fewestInstructions(tc.barcode)
			duration := time.Since(start)
			if err != nil {
				t.Fatalf("fewestInstructions error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("fewestInstructions = %d, want %d (%s)", got, tc.want, duration)
			}
			t.Logf("fewestInstructions = %d (%s)", got, duration)
		})
	}
}

func TestFewestInstructionsInvalid(t *testing.T) {
	if _, err := fewestInstructions("rgx"); err == nil {
		t.Fatalf("fewestInstructions accepted an invalid colour")
	}
}

func TestPart1(t *testing.T) {
	s := Solver{}
	start := time.Now()
	got, err := s.Part1(solver.Context{Year: 2026, Day: 4, Input: sampleInput, Sample: true})
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("Part1 error: %v", err)
	}
	if got != "16" {
		t.Fatalf("Part1 = %s, want %s (%s)", got, "16", duration)
	}
	t.Logf("Part1 = %s (%s)", got, duration)
}

var part2SampleInput = []byte(`rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`)

func TestPart2(t *testing.T) {
	s := Solver{}
	start := time.Now()
	got, err := s.Part2(solver.Context{Year: 2026, Day: 4, Input: part2SampleInput, Sample: true})
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("Part2 error: %v", err)
	}
	if got != "16" {
		t.Fatalf("Part2 = %s, want %s (%s)", got, "16", duration)
	}
	t.Logf("Part2 = %s (%s)", got, duration)
}
