package day03

import (
	"testing"
	"time"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

var part1Samples = []struct {
	name  string
	input string
	want  string
}{
	{
		name: "one large square",
		input: `#...#
.....
.....
.....
#...#
`,
		want: "1",
	},
	{
		name: "one offset square",
		input: `.#..#
.....
.....
.#..#
.....
`,
		want: "1",
	},
	{
		name: "one small square",
		input: `.....
.....
.##..
.##..
.....
`,
		want: "1",
	},
	{
		name: "one square in noise",
		input: `#.###
.##.#
##.##
.#.#.
.##.#
`,
		want: "1",
	},
	{
		name: "two nested squares",
		input: `#..#
.##.
.##.
#..#
`,
		want: "2",
	},
	{
		name: "two squares sharing a corner",
		input: `#...#
.....
..#.#
.....
#.#.#
`,
		want: "2",
	},
	{
		name: "two overlapping squares",
		input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`,
		want: "2",
	},
	{
		name: "two squares in noise",
		input: `.##..
.##.#
.....
#.##.
..##.
`,
		want: "2",
	},
	{
		name: "four small and one large",
		input: `#.#.#
.....
#.#.#
.....
#.#.#
`,
		want: "5",
	},
	{
		name: "full grid",
		input: `#####
#####
#####
#####
#####
`,
		want: "30",
	},
}

func TestPart1(t *testing.T) {
	s := Solver{}
	for _, tc := range part1Samples {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			got, err := s.Part1(solver.Context{Year: 2026, Day: 3, Input: []byte(tc.input), Sample: true})
			duration := time.Since(start)
			if err != nil {
				t.Fatalf("Part1 error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("Part1 = %s, want %s (%s)", got, tc.want, duration)
			}
			t.Logf("Part1 = %s (%s)", got, duration)
		})
	}
}

var part2Samples = []struct {
	name  string
	input string
	want  string
}{
	{
		name: "one grid-aligned square",
		input: `#...#
.....
.....
.....
#...#
`,
		want: "1",
	},
	{
		name: "one tilted square",
		input: `.#...
....#
.....
#....
...#.
`,
		want: "1",
	},
	{
		name: "one diamond",
		input: `..#..
.....
#...#
.....
..#..
`,
		want: "1",
	},
	{
		name: "one large tilted square",
		input: `....#..
.......
#......
.......
......#
.......
..#....
`,
		want: "1",
	},
	{
		name: "six grid-aligned squares",
		input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`,
		want: "6",
	},
	{
		name: "six tilted squares",
		input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`,
		want: "6",
	},
	{
		name: "five squares in noise",
		input: `#.###
.##.#
##.##
.#.#.
.##.#
`,
		want: "5",
	},
	{
		name: "full grid",
		input: `#######
#######
#######
#######
#######
#######
#######
`,
		want: "196",
	},
}

func TestPart2(t *testing.T) {
	s := Solver{}
	for _, tc := range part2Samples {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			got, err := s.Part2(solver.Context{Year: 2026, Day: 3, Input: []byte(tc.input), Sample: true})
			duration := time.Since(start)
			if err != nil {
				t.Fatalf("Part2 error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("Part2 = %s, want %s (%s)", got, tc.want, duration)
			}
			t.Logf("Part2 = %s (%s)", got, duration)
		})
	}
}
