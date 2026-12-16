package day07

import (
	"strings"
	"testing"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

var sampleInput = []byte(`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`)

func part1(input string) (string, error) {
	return Solver{}.Part1(solver.Context{Year: 2026, Day: 7, Input: []byte(input), Sample: true})
}

func TestPart1(t *testing.T) {
	got, err := part1(string(sampleInput))
	if err != nil {
		t.Fatalf("Part1 error: %v", err)
	}
	if want := "10185,13797"; got != want {
		t.Fatalf("Part1 = %s, want %s", got, want)
	}
}

func TestSampleIntermediates(t *testing.T) {
	rules, err := parseRules(sampleInput)
	if err != nil {
		t.Fatalf("parseRules error: %v", err)
	}
	known, err := resolveAll(rules)
	if err != nil {
		t.Fatalf("resolveAll error: %v", err)
	}
	cases := map[string]point{
		"B": {10623, 13546},
		"D": {10501, 13717},
		"C": {10410, 13777},
	}
	for name, want := range cases {
		got, ok := known[name]
		if !ok {
			t.Fatalf("%s was not resolved", name)
		}
		if got != want {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
	}
	if _, ok := known["G"]; ok {
		t.Fatalf("G should stay unknown because H is never defined")
	}
}

func TestPart1Cases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"at", "SHOVEL is at -3,7", "-3,7"},
		{"from", "X is at 123,456\nSHOVEL is -2,+8 from X", "121,464"},
		{"between", "X is at 123,456\nY is -2,+8 from X\nSHOVEL is between X and Y", "122,460"},
		{"negative midpoint", "X is at -5,-9\nY is at -1,3\nSHOVEL is between X and Y", "-3,-3"},
		{"shared dependency", "X is at 2,2\nY is +2,+2 from X\nZ is -2,-2 from X\nSHOVEL is between Y and Z", "2,2"},
		{"unrelated cycle ignored", "P is +1,+1 from Q\nQ is +1,+1 from P\nSHOVEL is at 1,2", "1,2"},
		{"unrelated odd midpoint ignored", "X is at 0,0\nY is at 1,2\nZ is between X and Y\nSHOVEL is at 1,2", "1,2"},
		{"second definition usable", "SHOVEL is +1,+1 from MISSING\nX is at 4,4\nSHOVEL is -1,-1 from X", "3,3"},
		{"first definition usable", "X is at 4,4\nSHOVEL is -1,-1 from X\nSHOVEL is between MISSING and X", "3,3"},
		{"agreeing definitions", "X is at 4,4\nSHOVEL is at 3,3\nSHOVEL is -1,-1 from X", "3,3"},
		{"definition via other alternative", "A is +2,+2 from SHOVEL\nA is at 5,5\nB is at 1,1\nSHOVEL is between A and B", "3,3"},
	}
	for _, tc := range cases {
		got, err := part1(tc.input)
		if err != nil {
			t.Fatalf("%s: Part1 error: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: Part1 = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestPart1Errors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"no shovel", "X is at 1,2", "could not determine the location of SHOVEL"},
		{"missing dependency", "SHOVEL is +1,+1 from X", "could not determine the location of SHOVEL"},
		{"cycle", "SHOVEL is +1,+1 from X\nX is between SHOVEL and Y\nY is at 0,0", "could not determine the location of SHOVEL"},
		{"odd midpoint", "X is at 0,0\nY is at 1,2\nSHOVEL is between X and Y", "could not determine the location of SHOVEL"},
		{"conflict", "X is at 0,0\nX is at 1,1\nSHOVEL is at 2,2", "conflicting positions"},
		{"garbage", "SHOVEL is near X", "unrecognised instruction"},
		{"bad number", "SHOVEL is at 1,two", "invalid y"},
	}
	for _, tc := range cases {
		_, err := part1(tc.input)
		if err == nil {
			t.Fatalf("%s: expected an error", tc.name)
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Fatalf("%s: error = %q, want it to contain %q", tc.name, err, tc.wantErr)
		}
	}
}
