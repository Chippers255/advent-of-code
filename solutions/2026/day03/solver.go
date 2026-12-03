package day03

import (
	"fmt"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/parse"
)

func init() {
	solver.Register(2026, 3, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 3.
type Solver struct{}

// Part1 solves the first part of the puzzle.
func (Solver) Part1(ctx solver.Context) (string, error) {
	lines := parse.Lines(ctx.Input)
	return fmt.Sprintf("%d", len(lines)), nil
}

// Part2 solves the second part of the puzzle.
func (Solver) Part2(ctx solver.Context) (string, error) {
	lines := parse.Lines(ctx.Input)
	return fmt.Sprintf("%d", len(lines)), nil
}
