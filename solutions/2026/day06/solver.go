package day06

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chippers255/advent-of-code/pkg/solver"
	"github.com/chippers255/advent-of-code/pkg/util/grid"
	"github.com/chippers255/advent-of-code/pkg/util/mathx"
	"github.com/chippers255/advent-of-code/pkg/util/parse"
)

func init() {
	solver.Register(2026, 6, func() solver.Solver {
		return &Solver{}
	})
}

// Solver contains the logic for Advent of Code 2026 Day 6.
type Solver struct{}

type lightGraph struct {
	firstID   string
	adj       map[string]map[string]struct{}
	neighbors map[string][]string
	size      int
}

func addEdge(adj map[string]map[string]struct{}, u, v string) {
	if adj[u] == nil {
		adj[u] = map[string]struct{}{}
	}
	if adj[v] == nil {
		adj[v] = map[string]struct{}{}
	}
	adj[u][v] = struct{}{}
	adj[v][u] = struct{}{}
}

func intSqrt(n int) (int, bool) {
	if n < 0 {
		return 0, false
	}
	r := 0
	for (r+1)*(r+1) <= n {
		r++
	}
	return r, r*r == n
}

func parseLightGraph(input []byte) (lightGraph, error) {
	lines := parse.Lines(input)
	if len(lines) == 0 {
		return lightGraph{}, fmt.Errorf("empty input")
	}

	adj := map[string]map[string]struct{}{}
	var firstID string

	for _, line := range lines {
		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return lightGraph{}, fmt.Errorf("invalid line %q: expected id-neighbors", line)
		}
		u := strings.TrimSpace(left)
		if u == "" {
			return lightGraph{}, fmt.Errorf("empty light ID in line %q", line)
		}
		if firstID == "" {
			firstID = u
		}

		for _, raw := range strings.Split(right, ",") {
			v := strings.TrimSpace(raw)
			if v == "" {
				return lightGraph{}, fmt.Errorf("empty neighbor ID in line %q", line)
			}
			if u == v {
				return lightGraph{}, fmt.Errorf("self-loop on light %q", u)
			}
			addEdge(adj, u, v)
		}
	}

	size, ok := intSqrt(len(adj))
	if !ok || size == 0 {
		return lightGraph{}, fmt.Errorf("expected square number of lights, got %d", len(adj))
	}

	neighbors := make(map[string][]string, len(adj))
	for id, set := range adj {
		list := make([]string, 0, len(set))
		for nb := range set {
			list = append(list, nb)
		}
		sort.Strings(list)
		neighbors[id] = list
	}

	return lightGraph{
		firstID:   firstID,
		adj:       adj,
		neighbors: neighbors,
		size:      size,
	}, nil
}

func (g lightGraph) commonNeighbors(a, b string) int {
	count := 0
	for _, nb := range g.neighbors[a] {
		if _, ok := g.adj[b][nb]; ok {
			count++
		}
	}
	return count
}

type gridState struct {
	graph    lightGraph
	cells    map[grid.Point]string
	pos      map[string]grid.Point
	frontier map[string]struct{}
	minX     int
	maxX     int
	minY     int
	maxY     int
}

func newGridState(g lightGraph) *gridState {
	st := &gridState{
		graph:    g,
		cells:    make(map[grid.Point]string, len(g.adj)),
		pos:      make(map[string]grid.Point, len(g.adj)),
		frontier: make(map[string]struct{}),
	}
	start := grid.Point{X: 0, Y: 0}
	st.cells[start] = g.firstID
	st.pos[g.firstID] = start
	for _, nb := range g.neighbors[g.firstID] {
		st.frontier[nb] = struct{}{}
	}
	return st
}

func (st *gridState) validSpots(id string) []grid.Point {
	var placedAnchor string
	for _, nb := range st.graph.neighbors[id] {
		if _, ok := st.pos[nb]; ok {
			placedAnchor = nb
			break
		}
	}
	if placedAnchor == "" {
		return nil
	}

	anchorPos := st.pos[placedAnchor]
	candidates := make([]grid.Point, 0, 4)

	for _, dir := range grid.Neighbors4() {
		p := anchorPos.Add(dir)
		if st.isValidSpot(id, p) {
			candidates = append(candidates, p)
		}
	}
	return candidates
}

func (st *gridState) isValidSpot(id string, p grid.Point) bool {
	if _, occupied := st.cells[p]; occupied {
		return false
	}

	newMinX := mathx.MinInt(st.minX, p.X)
	newMaxX := mathx.MaxInt(st.maxX, p.X)
	newMinY := mathx.MinInt(st.minY, p.Y)
	newMaxY := mathx.MaxInt(st.maxY, p.Y)
	if newMaxX-newMinX >= st.graph.size || newMaxY-newMinY >= st.graph.size {
		return false
	}

	// Every already-placed neighbor of id must be orthogonally adjacent to p.
	for _, nb := range st.graph.neighbors[id] {
		if np, ok := st.pos[nb]; ok {
			if mathx.AbsDiff(np.X, p.X)+mathx.AbsDiff(np.Y, p.Y) != 1 {
				return false
			}
		}
	}

	// Any already-occupied adjacent square must belong to a neighbor of id.
	possibleDegree := 0
	for _, dir := range grid.Neighbors4() {
		q := p.Add(dir)
		if w, occupied := st.cells[q]; occupied {
			if _, ok := st.graph.adj[id][w]; !ok {
				return false
			}
			possibleDegree++
			continue
		}
		qMinX := mathx.MinInt(newMinX, q.X)
		qMaxX := mathx.MaxInt(newMaxX, q.X)
		qMinY := mathx.MinInt(newMinY, q.Y)
		qMaxY := mathx.MaxInt(newMaxY, q.Y)
		if qMaxX-qMinX < st.graph.size && qMaxY-qMinY < st.graph.size {
			possibleDegree++
		}
	}

	deg := len(st.graph.neighbors[id])
	if possibleDegree < deg {
		return false
	}
	if newMaxX-newMinX == st.graph.size-1 && newMaxY-newMinY == st.graph.size-1 && possibleDegree != deg {
		return false
	}

	// Use 2-hop common-neighbor counts from the lookup table to determine
	// whether id sits opposite (1 common neighbor) or perpendicular (2 common
	// neighbors) to each already-placed sibling around a shared neighbor u.
	for _, u := range st.graph.neighbors[id] {
		up, ok := st.pos[u]
		if !ok {
			continue
		}
		dx := p.X - up.X
		dy := p.Y - up.Y
		for _, dir := range grid.Neighbors4() {
			q := up.Add(dir)
			if q == p {
				continue
			}
			w, occupied := st.cells[q]
			if !occupied {
				continue
			}
			wantCommon := 2
			if q.X-up.X == -dx && q.Y-up.Y == -dy {
				wantCommon = 1
			}
			if st.graph.commonNeighbors(id, w) != wantCommon {
				return false
			}
		}
	}

	return true
}

func (st *gridState) nextTarget() (string, []grid.Point) {
	bestID := ""
	var bestSpots []grid.Point

	for id := range st.frontier {
		spots := st.validSpots(id)
		if len(spots) == 0 {
			return id, nil
		}
		if len(spots) == 1 {
			return id, spots
		}
		if bestID == "" || len(spots) < len(bestSpots) || (len(spots) == len(bestSpots) && id < bestID) {
			bestID = id
			bestSpots = spots
		}
	}

	return bestID, bestSpots
}

func (st *gridState) backtrack() bool {
	if len(st.pos) == len(st.graph.adj) {
		return true
	}

	target, spots := st.nextTarget()
	if target == "" || len(spots) == 0 {
		return false
	}

	prevMinX, prevMaxX := st.minX, st.maxX
	prevMinY, prevMaxY := st.minY, st.maxY
	delete(st.frontier, target)

	for _, p := range spots {
		st.cells[p] = target
		st.pos[target] = p
		st.minX = mathx.MinInt(prevMinX, p.X)
		st.maxX = mathx.MaxInt(prevMaxX, p.X)
		st.minY = mathx.MinInt(prevMinY, p.Y)
		st.maxY = mathx.MaxInt(prevMaxY, p.Y)

		var added []string
		for _, nb := range st.graph.neighbors[target] {
			if _, placed := st.pos[nb]; placed {
				continue
			}
			if _, inFrontier := st.frontier[nb]; !inFrontier {
				st.frontier[nb] = struct{}{}
				added = append(added, nb)
			}
		}

		if st.backtrack() {
			return true
		}

		for _, nb := range added {
			delete(st.frontier, nb)
		}
		delete(st.pos, target)
		delete(st.cells, p)
		st.minX, st.maxX = prevMinX, prevMaxX
		st.minY, st.maxY = prevMinY, prevMaxY
	}

	st.frontier[target] = struct{}{}
	return false
}

func reconstructGrid(input []byte) (*gridState, error) {
	g, err := parseLightGraph(input)
	if err != nil {
		return nil, err
	}

	st := newGridState(g)
	if !st.backtrack() {
		return nil, fmt.Errorf("failed to reconstruct %dx%d grid", g.size, g.size)
	}
	return st, nil
}

func reconstructMiddle(input []byte) (string, error) {
	st, err := reconstructGrid(input)
	if err != nil {
		return "", err
	}
	if st.graph.size%2 == 0 {
		return "", fmt.Errorf("grid size %d has no unique middle", st.graph.size)
	}

	mid := grid.Point{
		X: st.minX + st.graph.size/2,
		Y: st.minY + st.graph.size/2,
	}
	id, ok := st.cells[mid]
	if !ok {
		return "", fmt.Errorf("middle coordinate %+v not populated", mid)
	}
	return id, nil
}

type anchor struct {
	id  string
	pos grid.Point
}

var gridOrientations = []func(grid.Point) grid.Point{
	func(p grid.Point) grid.Point { return grid.Point{X: p.X, Y: p.Y} },
	func(p grid.Point) grid.Point { return grid.Point{X: -p.Y, Y: p.X} },
	func(p grid.Point) grid.Point { return grid.Point{X: -p.X, Y: -p.Y} },
	func(p grid.Point) grid.Point { return grid.Point{X: p.Y, Y: -p.X} },
	func(p grid.Point) grid.Point { return grid.Point{X: -p.X, Y: p.Y} },
	func(p grid.Point) grid.Point { return grid.Point{X: p.Y, Y: p.X} },
	func(p grid.Point) grid.Point { return grid.Point{X: p.X, Y: -p.Y} },
	func(p grid.Point) grid.Point { return grid.Point{X: -p.Y, Y: -p.X} },
}

func locateTarget(input []byte, anchors [3]anchor, targetID string) (grid.Point, error) {
	st, err := reconstructGrid(input)
	if err != nil {
		return grid.Point{}, err
	}

	var placed [3]grid.Point
	for i, a := range anchors {
		p, ok := st.pos[a.id]
		if !ok {
			return grid.Point{}, fmt.Errorf("anchor light %q not found in grid", a.id)
		}
		placed[i] = p
	}
	targetPos, ok := st.pos[targetID]
	if !ok {
		return grid.Point{}, fmt.Errorf("target light %q not found in grid", targetID)
	}

	for _, orient := range gridOrientations {
		o0 := orient(placed[0])
		shift := grid.Point{
			X: anchors[0].pos.X - o0.X,
			Y: anchors[0].pos.Y - o0.Y,
		}
		o1 := orient(placed[1]).Add(shift)
		o2 := orient(placed[2]).Add(shift)
		if o1 == anchors[1].pos && o2 == anchors[2].pos {
			return orient(targetPos).Add(shift), nil
		}
	}

	return grid.Point{}, fmt.Errorf("no grid orientation matched anchors %v", anchors)
}

// Part1 finds the ID of the light in the center of the reconstructed grid.
func (Solver) Part1(ctx solver.Context) (string, error) {
	return reconstructMiddle(ctx.Input)
}

// Part2 orients the reconstructed grid to match the three anchor lights and
// returns the coordinates of the target light.
func (Solver) Part2(ctx solver.Context) (string, error) {
	anchors := [3]anchor{
		{id: "1", pos: grid.Point{X: 47, Y: 30}},
		{id: "2", pos: grid.Point{X: 29, Y: 59}},
		{id: "3", pos: grid.Point{X: 56, Y: 35}},
	}
	targetID := "2026"
	if ctx.Sample {
		anchors = [3]anchor{
			{id: "1", pos: grid.Point{X: 11, Y: 20}},
			{id: "2", pos: grid.Point{X: 10, Y: 22}},
			{id: "3", pos: grid.Point{X: 12, Y: 20}},
		}
		targetID = "7"
	}

	pos, err := locateTarget(ctx.Input, anchors, targetID)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d,%d", pos.X, pos.Y), nil
}
