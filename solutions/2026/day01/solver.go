package day01

import (
	"fmt"
	"sort"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/parse"
)

func init() {
	solver.Register(2026, 1, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 1.
type Solver struct{}

// CratePile tracks how many times an ID appears in the input.
type CratePile struct {
	ID    int
	Count int
}

// buildPiles adds each new ID to the list with a count of 1,
// and increments the count of an ID that is already in the list.
func buildPiles(ids []int) []CratePile {
	piles := []CratePile{}
	for _, id := range ids {
		found := false
		for i := range piles {
			if piles[i].ID == id {
				piles[i].Count++
				found = true
				break
			}
		}
		if !found {
			piles = append(piles, CratePile{ID: id, Count: 1})
		}
	}
	return piles
}

// multiplyTopThree sorts the piles by count (most common first, or least
// common first when leastCommon is true) and multiplies the first three IDs.
func multiplyTopThree(input []byte, leastCommon bool) (string, error) {
	ids, err := parse.Ints(input)
	if err != nil {
		return "", err
	}

	piles := buildPiles(ids)
	if len(piles) < 3 {
		return "", fmt.Errorf("need at least 3 distinct IDs, got %d", len(piles))
	}

	sort.SliceStable(piles, func(i, j int) bool {
		if leastCommon {
			return piles[i].Count < piles[j].Count
		}
		return piles[i].Count > piles[j].Count
	})

	answer := 1
	for _, p := range piles[:3] {
		answer *= p.ID
	}
	return fmt.Sprintf("%d", answer), nil
}

// Part1 multiplies the IDs of the three most common piles.
func (Solver) Part1(ctx solver.Context) (string, error) {
	return multiplyTopThree(ctx.Input, false)
}

// Part2 multiplies the IDs of the three least common piles.
func (Solver) Part2(ctx solver.Context) (string, error) {
	return multiplyTopThree(ctx.Input, true)
}
