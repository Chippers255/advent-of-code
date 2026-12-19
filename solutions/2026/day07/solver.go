package day07

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/parse"
)

func init() {
	solver.Register(2026, 7, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 7.
type Solver struct{}

const target = "SHOVEL"

type point struct {
	x, y int
}

type ruleKind int

const (
	ruleAt ruleKind = iota
	ruleFrom
	ruleBetween
)

// rule describes how a single location is defined. For ruleAt, p is the
// absolute position. For ruleFrom, p is the offset from parents[0]. For
// ruleBetween, the location is the midpoint of parents[0] and parents[1].
type rule struct {
	kind    ruleKind
	p       point
	parents [2]string
}

func isName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

// parsePair parses "x,y" where each value may carry an explicit sign.
func parsePair(s string) (point, error) {
	xs, ys, ok := strings.Cut(s, ",")
	if !ok {
		return point{}, fmt.Errorf("expected x,y but got %q", s)
	}
	x, err := strconv.Atoi(xs)
	if err != nil {
		return point{}, fmt.Errorf("invalid x in %q: %w", s, err)
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		return point{}, fmt.Errorf("invalid y in %q: %w", s, err)
	}
	return point{x, y}, nil
}

// parseRule parses one instruction line into the location name and its rule.
func parseRule(line string) (string, rule, error) {
	f := strings.Fields(line)
	bad := func() (string, rule, error) {
		return "", rule{}, fmt.Errorf("unrecognised instruction %q", line)
	}
	if len(f) < 4 || f[1] != "is" || !isName(f[0]) {
		return bad()
	}
	name := f[0]

	switch {
	case len(f) == 4 && f[2] == "at":
		p, err := parsePair(f[3])
		if err != nil {
			return "", rule{}, fmt.Errorf("instruction %q: %w", line, err)
		}
		return name, rule{kind: ruleAt, p: p}, nil

	case len(f) == 5 && f[3] == "from" && isName(f[4]):
		p, err := parsePair(f[2])
		if err != nil {
			return "", rule{}, fmt.Errorf("instruction %q: %w", line, err)
		}
		return name, rule{kind: ruleFrom, p: p, parents: [2]string{f[4]}}, nil

	case len(f) == 6 && f[2] == "between" && f[4] == "and" && isName(f[3]) && isName(f[5]):
		return name, rule{kind: ruleBetween, parents: [2]string{f[3], f[5]}}, nil
	}
	return bad()
}

// definition pairs a location name with one of the rules that describe it.
// A location may have several definitions; they are alternatives, and some
// of them may never become usable.
type definition struct {
	name string
	rule rule
}

// parseRules reads every instruction, keeping them in input order.
func parseRules(input []byte) ([]definition, error) {
	lines := parse.Lines(input)
	defs := make([]definition, 0, len(lines))
	for _, line := range lines {
		name, r, err := parseRule(line)
		if err != nil {
			return nil, err
		}
		defs = append(defs, definition{name: name, rule: r})
	}
	return defs, nil
}

// apply computes the location a rule describes, reporting false when a
// parent is still unknown or a midpoint does not land on whole coordinates.
func (r rule) apply(known map[string]point) (point, bool) {
	switch r.kind {
	case ruleAt:
		return r.p, true

	case ruleFrom:
		base, ok := known[r.parents[0]]
		if !ok {
			return point{}, false
		}
		return point{base.x + r.p.x, base.y + r.p.y}, true

	case ruleBetween:
		a, ok := known[r.parents[0]]
		if !ok {
			return point{}, false
		}
		b, ok := known[r.parents[1]]
		if !ok {
			return point{}, false
		}
		sx, sy := a.x+b.x, a.y+b.y
		if sx%2 != 0 || sy%2 != 0 {
			return point{}, false
		}
		return point{sx / 2, sy / 2}, true
	}
	return point{}, false
}

// resolveAll works out every location that can be reached from the absolute
// positions, sweeping the definitions until a pass learns nothing new. It
// fails if two definitions of the same location disagree.
func resolveAll(defs []definition) (map[string]point, error) {
	known := make(map[string]point)
	used := make([]bool, len(defs))
	for progress := true; progress; {
		progress = false
		for i, d := range defs {
			if used[i] {
				continue
			}
			p, ok := d.rule.apply(known)
			if !ok {
				continue
			}
			used[i] = true
			progress = true
			if prev, seen := known[d.name]; seen {
				if prev != p {
					return nil, fmt.Errorf("location %s has conflicting positions %d,%d and %d,%d",
						d.name, prev.x, prev.y, p.x, p.y)
				}
				continue
			}
			known[d.name] = p
		}
	}
	return known, nil
}

// Part1 solves the first part of the puzzle.
func (Solver) Part1(ctx solver.Context) (string, error) {
	rules, err := parseRules(ctx.Input)
	if err != nil {
		return "", err
	}
	known, err := resolveAll(rules)
	if err != nil {
		return "", err
	}
	p, ok := known[target]
	if !ok {
		return "", fmt.Errorf("could not determine the location of %s", target)
	}
	return fmt.Sprintf("%d,%d", p.x, p.y), nil
}

// Part2 solves the second part of the puzzle.
func (Solver) Part2(ctx solver.Context) (string, error) {
	return "", errors.New("part 2 not implemented yet")
}
