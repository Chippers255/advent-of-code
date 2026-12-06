package day04

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/parse"
)

func init() {
	solver.Register(2026, 4, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 4.
type Solver struct{}

const (
	colours  = "roygbv"
	wildcard = '?'
)

// validateBarcode checks that the barcode only contains colours and wildcards.
func validateBarcode(barcode string) error {
	for i, c := range barcode {
		if c != wildcard && !strings.ContainsRune(colours, c) {
			return fmt.Errorf("invalid character %q at position %d in barcode %q", c, i, barcode)
		}
	}
	return nil
}

// slotColours finds the colour each slot of the printer instructions must
// hold for the given period. A slot takes the first known colour found in its
// column of the barcode, and stays as a wildcard when the column has none.
func slotColours(barcode string, period int) []byte {
	slots := make([]byte, period)
	for i := range slots {
		slots[i] = wildcard
	}
	for i := 0; i < len(barcode); i++ {
		slot := i % period
		if slots[slot] == wildcard && barcode[i] != wildcard {
			slots[slot] = barcode[i]
		}
	}
	return slots
}

// periodPattern builds a regex describing every barcode that instructions of
// the given period could print in place of this barcode. A slot with a known
// colour accepts that colour or a wildcard, and an unknown slot accepts
// anything. The slots repeat until the pattern is as long as the barcode.
func periodPattern(barcode string, period int) string {
	slots := slotColours(barcode, period)

	var pattern strings.Builder
	pattern.WriteString("^")
	for i := 0; i < len(barcode); i++ {
		colour := slots[i%period]
		if colour == wildcard {
			pattern.WriteString(".")
			continue
		}
		pattern.WriteString("[")
		pattern.WriteByte(colour)
		pattern.WriteString("?]")
	}
	pattern.WriteString("$")
	return pattern.String()
}

// periodFits reports whether instructions of the given period can reproduce
// every known colour of the barcode.
func periodFits(barcode string, period int) (bool, error) {
	return regexp.MatchString(periodPattern(barcode, period), barcode)
}

// fewestInstructions returns the smallest period that fits the barcode.
func fewestInstructions(barcode string) (int, error) {
	if err := validateBarcode(barcode); err != nil {
		return 0, err
	}
	for period := 1; period <= len(barcode); period++ {
		fits, err := periodFits(barcode, period)
		if err != nil {
			return 0, err
		}
		if fits {
			return period, nil
		}
	}
	return 0, fmt.Errorf("no period fits barcode %q", barcode)
}

// Part1 totals the fewest instructions needed to reprint every barcode.
func (Solver) Part1(ctx solver.Context) (string, error) {
	total := 0
	for _, barcode := range parse.Lines(ctx.Input) {
		count, err := fewestInstructions(barcode)
		if err != nil {
			return "", err
		}
		total += count
	}
	return fmt.Sprintf("%d", total), nil
}

// Part2 joins every line into one long barcode and finds the fewest
// instructions needed to reprint it.
func (Solver) Part2(ctx solver.Context) (string, error) {
	barcode := strings.Join(parse.Lines(ctx.Input), "")
	count, err := fewestInstructions(barcode)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", count), nil
}
