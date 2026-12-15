package day05

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/chippers255/advent-of-code/pkg/solver"
)

func init() {
	solver.Register(2026, 5, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 5.
type Solver struct{}

type opKind int

const (
	opAppend opKind = iota
	opMul
	opDiv
	opReplace
	opOct
	opBksp
)

// Button represents one operation on the fancy microwave display.
type Button struct {
	kind opKind
	arg  int
	from string
	to   string
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseNonNegInt(s string) (int, error) {
	if !isDigits(s) {
		return 0, fmt.Errorf("expected non-negative integer, got %q", s)
	}
	return strconv.Atoi(s)
}

// parseButton parses a single bracketed button label such as [9], [*9], [/2],
// [1->9], [oct], or [bksp].
func parseButton(token string) (Button, error) {
	if len(token) < 3 || token[0] != '[' || token[len(token)-1] != ']' {
		return Button{}, fmt.Errorf("invalid button token %q", token)
	}
	body := token[1 : len(token)-1]

	switch {
	case body == "oct":
		return Button{kind: opOct}, nil
	case body == "bksp":
		return Button{kind: opBksp}, nil
	case strings.HasPrefix(body, "*"):
		n, err := parseNonNegInt(body[1:])
		if err != nil {
			return Button{}, fmt.Errorf("invalid multiply button %q: %w", token, err)
		}
		return Button{kind: opMul, arg: n}, nil
	case strings.HasPrefix(body, "/"):
		n, err := parseNonNegInt(body[1:])
		if err != nil || n == 0 {
			return Button{}, fmt.Errorf("invalid divide button %q", token)
		}
		return Button{kind: opDiv, arg: n}, nil
	case strings.Contains(body, "->"):
		from, to, ok := strings.Cut(body, "->")
		if !ok || !isDigits(from) || !isDigits(to) {
			return Button{}, fmt.Errorf("invalid replace button %q", token)
		}
		return Button{kind: opReplace, from: from, to: to}, nil
	default:
		n, err := parseNonNegInt(body)
		if err != nil {
			return Button{}, fmt.Errorf("invalid append button %q: %w", token, err)
		}
		return Button{kind: opAppend, arg: n}, nil
	}
}

func parseButtons(input []byte) ([]Button, error) {
	fields := strings.Fields(string(input))
	if len(fields) == 0 {
		return nil, fmt.Errorf("no buttons found in input")
	}

	buttons := make([]Button, 0, len(fields))
	for _, field := range fields {
		btn, err := parseButton(field)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, btn)
	}
	return buttons, nil
}

// Apply returns the new display value after pressing the button on val.
func (b Button) Apply(val int) (int, error) {
	switch b.kind {
	case opAppend:
		if val == 0 {
			return b.arg, nil
		}
		return strconv.Atoi(strconv.Itoa(val) + strconv.Itoa(b.arg))
	case opMul:
		return val * b.arg, nil
	case opDiv:
		return val / b.arg, nil
	case opReplace:
		replaced := strings.ReplaceAll(strconv.Itoa(val), b.from, b.to)
		return strconv.Atoi(replaced)
	case opOct:
		return strconv.Atoi(strconv.FormatInt(int64(val), 8))
	case opBksp:
		return val / 10, nil
	default:
		return 0, fmt.Errorf("unknown button operation %d", b.kind)
	}
}

const maxFourDigitValue = 9999

// sumReachable sums all distinct values reachable from 0. Negative maxPresses
// allows unlimited presses; negative maxValue disables the display cap.
func sumReachable(input []byte, maxPresses, maxValue int) (int, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return 0, err
	}

	seen := map[int]struct{}{0: {}}
	frontier := []int{0}
	for step := 0; maxPresses < 0 || step < maxPresses; step++ {
		next := make([]int, 0)
		for _, val := range frontier {
			for _, btn := range buttons {
				out, err := btn.Apply(val)
				if err != nil {
					return 0, err
				}
				if maxValue >= 0 && out > maxValue {
					continue
				}
				if _, ok := seen[out]; !ok {
					seen[out] = struct{}{}
					next = append(next, out)
				}
			}
		}
		if len(next) == 0 {
			break
		}
		frontier = next
	}

	sum := 0
	for val := range seen {
		sum += val
	}
	return sum, nil
}

// Part1 returns the sum of all distinct numbers reachable in at most three presses.
func (Solver) Part1(ctx solver.Context) (string, error) {
	sum, err := sumReachable(ctx.Input, 3, -1)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", sum), nil
}

// Part2 returns the sum of all distinct numbers up to four digits reachable in
// any number of presses.
func (Solver) Part2(ctx solver.Context) (string, error) {
	sum, err := sumReachable(ctx.Input, -1, maxFourDigitValue)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", sum), nil
}
