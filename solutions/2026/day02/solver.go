package day02

import (
	"fmt"
	"strings"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/strutil"
)

func init() {
	solver.Register(2026, 2, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 2.
type Solver struct{}

// path repeats forever, so we index into it with Position % len(path).
const path = "roygbv"

// Robot walks forward along the infinite path.
type Robot struct {
	Position int // steps from the start; the robot starts at 0 on 'r'
	Traveled int // total distance moved
}

// MoveTo steps forward until the robot reaches the next occurrence of letter.
// It always moves at least once, so a letter it is already on costs a full loop.
func (r *Robot) MoveTo(letter rune) {
	for {
		r.Position++
		r.Traveled++
		if rune(path[r.Position%len(path)]) == letter {
			return
		}
	}
}

// Program is the list of letters the robot follows in order.
type Program struct {
	Instructions string
}

// parseProgram reads the program and rejects letters that are not on the path,
// since the robot would never reach them.
func parseProgram(input []byte) (Program, error) {
	instructions := strings.TrimSpace(string(input))
	if instructions == "" {
		return Program{}, fmt.Errorf("empty program")
	}
	for _, c := range instructions {
		if !strings.ContainsRune(path, c) {
			return Program{}, fmt.Errorf("invalid instruction %q: not in path %q", c, path)
		}
	}
	return Program{Instructions: instructions}, nil
}

// Reorder returns a copy of the program sorted so the robot travels as far as
// possible: every instruction for the starting letter first, then the rest of
// the path in reverse (r, v, b, g, y, o). Each letter after the first is then
// reached by going almost all the way around the path, and repeats cost a full
// loop.
func (p Program) Reorder() Program {
	order := path[:1] + strutil.Reverse(path[1:])

	counts := map[rune]int{}
	for _, c := range p.Instructions {
		counts[c]++
	}

	var b strings.Builder
	for _, c := range order {
		b.WriteString(strings.Repeat(string(c), counts[c]))
	}
	return Program{Instructions: b.String()}
}

// Run executes every instruction in the program on the robot.
func (p Program) Run(r *Robot) {
	for _, c := range p.Instructions {
		r.MoveTo(c)
	}
}

// Part1 returns the total distance the robot travels running the program.
func (Solver) Part1(ctx solver.Context) (string, error) {
	program, err := parseProgram(ctx.Input)
	if err != nil {
		return "", err
	}

	robot := &Robot{}
	program.Run(robot)
	return fmt.Sprintf("%d", robot.Traveled), nil
}

// Part2 returns the total distance after reordering the program to travel
// as far as possible.
func (Solver) Part2(ctx solver.Context) (string, error) {
	program, err := parseProgram(ctx.Input)
	if err != nil {
		return "", err
	}

	robot := &Robot{}
	program.Reorder().Run(robot)
	return fmt.Sprintf("%d", robot.Traveled), nil
}
