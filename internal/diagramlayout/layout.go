// Package diagramlayout places and sizes the shapes of a diagram described without positions.
//
// Shapes are set in columns following their connectors, from left to right. What is inside a group or lane is laid out
// first, and the group then placed as one shape.
package diagramlayout

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var tableMark = regexp.MustCompile(`^(PK|FK|UQ\d*|NN)$`)

const (
	grid = 10
	// the room between columns, where connectors turn, and between the shapes of a column
	columnGap = 120
	rowGap    = 40
	// the room between parts that nothing joins, and inside a group around what it holds and its title
	partGap      = 80
	padding      = 30
	titleRoom    = 30
	columnHeight = 1200

	// these match how the editor draws labels, see diagramRender.ts
	fontSize   = 14
	charWidth  = fontSize * 0.56
	lineHeight = 18
)

// the sizes the editor makes new shapes, those left out being 160 by 80
var sizes = map[string][2]float64{
	"diamond": {140, 100}, "card": {200, 100}, "table": {180, 100}, "swimlane": {240, 400}, "lane": {600, 160},
	"text": {140, 40}, "note": {140, 120}, "group": {360, 240}, "database": {120, 100}, "cache": {120, 100},
	"queue": {160, 80}, "storage": {120, 100}, "cloud": {180, 110}, "mobile": {80, 140}, "browser": {180, 120},
	"user": {80, 100}, "document": {120, 100}, "loadbalancer": {140, 100}, "gateway": {150, 90},
	"c4Person": {180, 170}, "c4System": {200, 120}, "c4Container": {200, 120}, "c4Component": {200, 120},
	"c4External": {200, 120}, "c4Database": {200, 140}, "c4Queue": {220, 110}, "c4Boundary": {440, 320},
}

type box struct{ x, y, w, h float64 }

// Build gives the drawing of a description, or says what is wrong with it
func Build(spec thunderdome.DiagramSpec) (thunderdome.DiagramData, error) {
	data := thunderdome.DiagramData{
		Nodes: make([]thunderdome.DiagramNode, 0, len(spec.Nodes)),
		Edges: make([]thunderdome.DiagramEdge, 0, len(spec.Edges)),
	}
	if err := spec.Validate(); err != nil {
		return data, err
	}

	parents := make(map[string]string, len(spec.Nodes))
	children := make(map[string][]int)
	for i, n := range spec.Nodes {
		parents[n.ID] = n.Parent
		children[n.Parent] = append(children[n.Parent], i)
	}
	// each shape's place within what holds it
	boxes := make([]box, len(spec.Nodes))

	// within gives the shape that is directly inside a group and is, or holds, the shape
	within := func(id string, group string) string {
		for id != "" && parents[id] != group {
			id = parents[id]
		}

		return id
	}

	var arrange func(group string) (float64, float64)
	arrange = func(group string) (float64, float64) {
		members := children[group]
		items := make([]box, len(members))
		index := make(map[string]int, len(members))
		for i, at := range members {
			n := spec.Nodes[at]
			index[n.ID] = i
			items[i].w, items[i].h = size(n)
			if len(children[n.ID]) > 0 {
				w, h := arrange(n.ID)
				title := snap(float64(utf8.RuneCountInString(n.Text))*charWidth + 2*padding)
				items[i].w, items[i].h = math.Max(w+2*padding, title), h+2*padding+headRoom(n.Type)
			}
		}
		var links [][2]int
		for _, e := range spec.Edges {
			from, hasFrom := index[within(e.From, group)]
			to, hasTo := index[within(e.To, group)]
			if hasFrom && hasTo && from != to {
				links = append(links, [2]int{from, to})
			}
		}

		w, h := place(items, links)
		for i, at := range members {
			boxes[at] = items[i]
		}

		return w, h
	}
	arrange("")

	// from places within groups to places on the canvas
	var settle func(group string, x float64, y float64)
	settle = func(group string, x float64, y float64) {
		for _, at := range children[group] {
			boxes[at].x += x
			boxes[at].y += y
			settle(spec.Nodes[at].ID, boxes[at].x+padding, boxes[at].y+padding+headRoom(spec.Nodes[at].Type))
		}
	}
	settle("", 0, 0)
	keep(spec.Nodes, boxes, children)

	// groups are drawn first so that they lie under what they hold
	depth := func(i int) int {
		d := 0
		for id := spec.Nodes[i].Parent; id != ""; id = parents[id] {
			d++
		}

		return d
	}
	order := make([]int, len(spec.Nodes))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		ac, bc := thunderdome.IsDiagramContainer(spec.Nodes[a].Type), thunderdome.IsDiagramContainer(spec.Nodes[b].Type)
		if ac != bc {
			if ac {
				return -1
			}

			return 1
		}
		if ac {
			return cmp.Compare(depth(a), depth(b))
		}

		return 0
	})
	for _, i := range order {
		n := spec.Nodes[i]
		data.Nodes = append(data.Nodes, thunderdome.DiagramNode{
			ID: n.ID, Type: n.Type, Text: n.Text, Caption: n.Caption, Tech: n.Tech, Color: cmp.Or(n.Color, "default"), StrokeColor: n.StrokeColor, Table: n.Table,
			X: boxes[i].x, Y: boxes[i].y, W: boxes[i].w, H: boxes[i].h,
		})
	}
	for i, e := range spec.Edges {
		data.Edges = append(data.Edges, thunderdome.DiagramEdge{
			ID: "_" + strconv.Itoa(i+1), From: e.From, To: e.To, Text: e.Text, Tech: e.Tech, Color: e.Color, Dashed: e.Dashed,
			Route: cmp.Or(e.Route, "elbow"), Arrows: cmp.Or(e.Arrows, "end"), StartHead: e.StartHead, EndHead: e.EndHead, Keys: e.Keys,
		})
	}

	return data, data.Validate()
}

// keep puts shapes where and as large as the description says, and grows the groups whose size it leaves unsaid to
// hold what is inside them
func keep(nodes []thunderdome.DiagramSpecNode, boxes []box, children map[string][]int) {
	given := false
	for i, n := range nodes {
		for _, value := range []struct {
			to   *float64
			from *float64
		}{{&boxes[i].x, n.X}, {&boxes[i].y, n.Y}, {&boxes[i].w, n.W}, {&boxes[i].h, n.H}} {
			if value.from != nil {
				*value.to, given = *value.from, true
			}
		}
	}
	if !given {
		return
	}

	at := make(map[string]int, len(nodes))
	for i, n := range nodes {
		at[n.ID] = i
	}
	var fit func(group string)
	fit = func(group string) {
		if len(children[group]) == 0 {
			return
		}
		left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, i := range children[group] {
			fit(nodes[i].ID)
			b := boxes[i]
			left, top = math.Min(left, b.x), math.Min(top, b.y)
			right, bottom = math.Max(right, b.x+b.w), math.Max(bottom, b.y+b.h)
		}
		if group == "" {
			return
		}
		i := at[group]
		n, b := nodes[i], &boxes[i]
		head := padding + headRoom(n.Type)
		if n.X == nil {
			b.x = left - padding
		}
		if n.Y == nil {
			b.y = top - head
		}
		if n.W == nil {
			b.w = math.Max(right+padding-b.x, padding)
		}
		if n.H == nil {
			b.h = math.Max(bottom+padding-b.y, padding)
		}
	}
	fit("")
}

func snap(value float64) float64 { return math.Ceil(value/grid) * grid }

// headRoom is what a group's title takes, a C4 boundary's having its type under its name
func headRoom(kind string) float64 {
	if kind == "c4Boundary" {
		return titleRoom + lineHeight
	}

	return titleRoom
}

// size is large enough for the shape to hold its label
func size(n thunderdome.DiagramSpecNode) (float64, float64) {
	w, h := 160.0, 80.0
	if s, ok := sizes[n.Type]; ok {
		w, h = s[0], s[1]
	}
	// the start and end of a state diagram are dots
	if n.Type == "ellipse" && (n.Text == thunderdome.DiagramStartMark || n.Text == thunderdome.DiagramEndMark) {
		return 60, 60
	}
	if n.Text == "" || thunderdome.IsDiagramContainer(n.Type) || n.Type == "user" {
		return w, h
	}
	lines := strings.Split(n.Text, "\n")
	// a C4 element has its type and description under its name
	if strings.HasPrefix(n.Type, "c4") {
		lines = append(lines, n.Tech)
		if n.Caption != "" {
			lines = append(lines, "", n.Caption)
		}
	}
	widest := 0
	for _, line := range lines {
		widest = max(widest, utf8.RuneCountInString(line))
	}
	if n.Type == "table" {
		return math.Max(w, snap(tableWidth(lines))), math.Max(h, snap(float64(len(lines))*lineHeight+20))
	}

	// wider up to a point, then taller
	w = math.Max(w, math.Min(280, snap(float64(widest)*charWidth+40)))
	fits := math.Max(1, math.Floor((w-40)/charWidth))
	wrapped := 0.0
	for _, line := range lines {
		wrapped += math.Max(1, math.Ceil(float64(utf8.RuneCountInString(line))/fits))
	}

	return w, math.Max(h, snap(wrapped*lineHeight+40))
}

// tableWidth is what a table's lines need as the editor draws them: in a fixed width font, with names, types and
// key marks each lined up
func tableWidth(lines []string) float64 {
	var name, kind, marks int
	for _, line := range lines[1:] {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		count := 0
		for len(parts) > 1 && tableMark.MatchString(parts[len(parts)-1]) {
			parts = parts[:len(parts)-1]
			count++
		}
		name = max(name, utf8.RuneCountInString(parts[0]))
		kind = max(kind, utf8.RuneCountInString(strings.Join(parts[1:], " ")))
		marks = max(marks, count)
	}
	// a fixed width character is a little wider than those of other labels
	const char, gap, mark = fontSize * 0.61, 10, 16
	row := float64(name) * char
	if kind > 0 {
		row += gap + float64(kind)*char
	}
	if marks > 0 {
		row += float64(gap + marks*mark)
	}

	return math.Max(float64(utf8.RuneCountInString(lines[0]))*char, row) + 20
}

// place sets shapes of one level at places from 0,0 and gives the room they take. Parts that no connector joins are
// laid out apart, then set side by side in rows.
func place(items []box, links [][2]int) (float64, float64) {
	root := make([]int, len(items))
	for i := range root {
		root[i] = i
	}
	find := func(i int) int {
		for root[i] != i {
			root[i] = root[root[i]]
			i = root[i]
		}

		return i
	}
	for _, l := range links {
		root[find(l[0])] = find(l[1])
	}
	var parts [][]int
	partOf := make(map[int]int)
	for i := range items {
		r := find(i)
		at, ok := partOf[r]
		if !ok {
			at = len(parts)
			partOf[r] = at
			parts = append(parts, nil)
		}
		parts[at] = append(parts[at], i)
	}

	type extent struct {
		members []int
		w, h    float64
	}
	extents := make([]extent, len(parts))
	area := 0.0
	for i, members := range parts {
		w, h := columns(items, members, links)
		extents[i] = extent{members, w, h}
		area += (w + partGap) * (h + partGap)
	}
	// the biggest first
	slices.SortStableFunc(extents, func(a, b extent) int { return cmp.Compare(b.w*b.h, a.w*a.h) })

	// rows about one and a half times as wide as all of them are tall
	widest := math.Sqrt(area * 1.5)
	var x, y, row, width float64
	for _, e := range extents {
		if x > 0 && x+e.w > widest {
			x, y, row = 0, y+row+partGap, 0
		}
		for _, i := range e.members {
			items[i].x += x
			items[i].y += y
		}
		width = math.Max(width, x+e.w)
		row = math.Max(row, e.h)
		x += e.w + partGap
	}

	return width, y + row
}

// columns lays out one joined part
func columns(items []box, members []int, links [][2]int) (float64, float64) {
	inPart := make(map[int]bool, len(members))
	for _, i := range members {
		inPart[i] = true
	}
	next := make(map[int][]int)
	for _, l := range links {
		if inPart[l[0]] {
			next[l[0]] = append(next[l[0]], l[1])
		}
	}

	// a walk turns round the connectors that would make a loop, and leaves the shapes in order
	forward := make(map[int][]int)
	back := make(map[int][]int)
	state := make(map[int]int)
	var order []int
	var walk func(i int)
	walk = func(i int) {
		state[i] = 1
		for _, to := range next[i] {
			from, into := i, to
			if state[to] == 1 {
				from, into = to, i
			}
			forward[from] = append(forward[from], into)
			back[into] = append(back[into], from)
			if state[to] == 0 {
				walk(to)
			}
		}
		state[i] = 2
		order = append(order, i)
	}
	for _, i := range members {
		if state[i] == 0 {
			walk(i)
		}
	}
	slices.Reverse(order)

	column := make(map[int]int, len(members))
	// each a column after the furthest that leads to it. Turned round connectors aren't in the walk's order, so this
	// is repeated until nothing moves.
	for moved, pass := true, 0; moved && pass < len(members); pass++ {
		moved = false
		for _, i := range order {
			for _, to := range forward[i] {
				if column[to] < column[i]+1 {
					column[to], moved = column[i]+1, true
				}
			}
		}
	}
	// what nothing leads to sits just before what it leads to
	for _, i := range order {
		if len(back[i]) == 0 && len(forward[i]) > 0 {
			nearest := column[forward[i][0]]
			for _, to := range forward[i] {
				nearest = min(nearest, column[to])
			}
			column[i] = max(0, nearest-1)
		}
	}

	var layers [][]int
	for _, i := range members {
		for len(layers) <= column[i] {
			layers = append(layers, nil)
		}
		layers[column[i]] = append(layers[column[i]], i)
	}

	// each column is sorted by where its neighbors are in the one beside it, to cross fewer connectors
	row := make(map[int]float64, len(members))
	number := func(layer []int) {
		for at, i := range layer {
			row[i] = float64(at) - float64(len(layer)-1)/2
		}
	}
	for _, layer := range layers {
		number(layer)
	}
	sortBy := func(layer []int, column int, neighbors map[int][]int, of map[int]int) {
		key := make(map[int]float64, len(layer))
		for _, i := range layer {
			sum, count := 0.0, 0
			for _, n := range neighbors[i] {
				if of[n] == column {
					sum, count = sum+row[n], count+1
				}
			}
			key[i] = row[i]
			if count > 0 {
				key[i] = sum / float64(count)
			}
		}
		slices.SortStableFunc(layer, func(a, b int) int { return cmp.Compare(key[a], key[b]) })
		number(layer)
	}
	for range 4 {
		for c := 1; c < len(layers); c++ {
			sortBy(layers[c], c-1, back, column)
		}
		for c := len(layers) - 2; c >= 0; c-- {
			sortBy(layers[c], c+1, forward, column)
		}
	}

	// a column too tall to read is split into several
	area := 0.0
	for _, i := range members {
		area += (items[i].w + columnGap) * (items[i].h + rowGap)
	}
	tallest := math.Max(columnHeight, math.Sqrt(area)*1.5)
	var split [][]int
	for _, layer := range layers {
		height, start := 0.0, 0
		for at, i := range layer {
			if at > start && height+items[i].h > tallest {
				split = append(split, layer[start:at])
				height, start = 0, at
			}
			height += items[i].h + rowGap
		}
		split = append(split, layer[start:])
	}

	heights := make([]float64, len(split))
	height := 0.0
	for c, layer := range split {
		for _, i := range layer {
			heights[c] += items[i].h + rowGap
		}
		heights[c] -= rowGap
		height = math.Max(height, heights[c])
	}
	x := 0.0
	for c, layer := range split {
		width := 0.0
		for _, i := range layer {
			width = math.Max(width, items[i].w)
		}
		y := math.Floor((height-heights[c])/2/grid) * grid
		for _, i := range layer {
			items[i].x = x + math.Floor((width-items[i].w)/2/grid)*grid
			items[i].y = y
			y += items[i].h + rowGap
		}
		x += width + columnGap
	}

	return x - columnGap, height
}
