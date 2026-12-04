package day03

import (
	"fmt"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/grid"
	"github.com/chippers255/advent-of-code/pkg/util/mathx"
	"github.com/chippers255/advent-of-code/pkg/util/parse"
)

func init() {
	solver.Register(2026, 3, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 3.
type Solver struct{}

const tree = '#'

// Forest is the map of trees, where X is the column and Y is the row.
type Forest struct {
	Cells  [][]rune
	Width  int
	Height int
}

// Mask is a sparse kernel: the offsets from an anchor point that must all
// contain a tree for the mask to match. Every other position is ignored.
type Mask struct {
	Offsets []grid.Point
}

// parseForest reads the puzzle input into a Forest.
func parseForest(input []byte) (Forest, error) {
	cells, err := parse.RuneGrid(input)
	if err != nil {
		return Forest{}, err
	}

	width := 0
	for _, row := range cells {
		width = mathx.MaxInt(width, len(row))
	}
	return Forest{Cells: cells, Width: width, Height: len(cells)}, nil
}

// IsTree reports whether there is a tree at p. Points outside the map are
// never trees.
func (f Forest) IsTree(p grid.Point) bool {
	if p.Y < 0 || p.Y >= len(f.Cells) {
		return false
	}
	row := f.Cells[p.Y]
	if p.X < 0 || p.X >= len(row) {
		return false
	}
	return row[p.X] == tree
}

// Matches reports whether every offset of the mask lands on a tree when the
// mask is placed at anchor.
func (f Forest) Matches(anchor grid.Point, mask Mask) bool {
	for _, offset := range mask.Offsets {
		if !f.IsTree(anchor.Add(offset)) {
			return false
		}
	}
	return true
}

// CountMatches slides every mask over every position of the map and counts
// how many times a mask matches.
func (f Forest) CountMatches(masks []Mask) int {
	count := 0
	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			anchor := grid.Point{X: x, Y: y}
			if !f.IsTree(anchor) {
				continue
			}
			for _, mask := range masks {
				if f.Matches(anchor, mask) {
					count++
				}
			}
		}
	}
	return count
}

// squareMasks builds one mask for every square shape that can fit on the map.
// A shape is defined by the edge vector (a, b) that leads from the anchor to
// the next corner, with each following corner found by turning 90 degrees.
// Keeping a >= 1 and b >= 0 picks exactly one of the four edges of a square,
// so no square is counted more than once. Grid-aligned squares are the shapes
// where b is 0, and rotated squares are only included when rotated is true.
func squareMasks(f Forest, rotated bool) []Mask {
	maxSpan := mathx.MinInt(f.Width, f.Height) - 1
	masks := []Mask{}
	for a := 1; a <= maxSpan; a++ {
		maxB := 0
		if rotated {
			maxB = maxSpan - a
		}
		for b := 0; b <= maxB; b++ {
			masks = append(masks, Mask{Offsets: []grid.Point{
				{X: 0, Y: 0},
				{X: a, Y: b},
				{X: a - b, Y: a + b},
				{X: -b, Y: a},
			}})
		}
	}
	return masks
}

// countSquares counts the squares on the map that have a tree at all four
// corners, optionally including squares at any rotation.
func countSquares(input []byte, rotated bool) (string, error) {
	forest, err := parseForest(input)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", forest.CountMatches(squareMasks(forest, rotated))), nil
}

// Part1 counts the grid-aligned squares that have a tree at all four corners.
func (Solver) Part1(ctx solver.Context) (string, error) {
	return countSquares(ctx.Input, false)
}

// Part2 counts the squares at any rotation that have a tree at all four corners.
func (Solver) Part2(ctx solver.Context) (string, error) {
	return countSquares(ctx.Input, true)
}
