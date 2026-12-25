package diagramlayout

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Arrange gives the changes that lay out shapes already drawn by how they are connected: those named, or all of them
// when none are. Shapes keep their size and style, and stay in the group or boundary around them, which only grows
// when what is inside no longer fits. Grouped shapes move as one. Locked shapes, and lanes with what is in them,
// stay put. Connectors of shapes that moved lose their bends and fixed sides, which were drawn for where those were.
func Arrange(data thunderdome.DiagramData, ids []string) []thunderdome.DiagramOp {
	a := &arranger{nodes: slices.Clone(data.Nodes), edges: data.Edges}
	a.chosen = make(map[string]bool, len(ids))
	for _, id := range ids {
		a.chosen[id] = true
	}
	a.all = len(ids) == 0
	a.parent = parentsOf(a.nodes)
	a.children = make(map[int][]int)
	for i, p := range a.parent {
		a.children[p] = append(a.children[p], i)
	}
	a.arrange(-1)

	return a.changes(data.Nodes)
}

type arranger struct {
	// nodes are changed as they are placed
	nodes    []thunderdome.DiagramNode
	edges    []thunderdome.DiagramEdge
	chosen   map[string]bool
	all      bool
	parent   []int
	children map[int][]int
}

func isLane(kind string) bool { return kind == "lane" || kind == "swimlane" }

// parentsOf gives each shape the smallest boundary it lies wholly within, or -1
func parentsOf(nodes []thunderdome.DiagramNode) []int {
	parents := make([]int, len(nodes))
	for i, n := range nodes {
		parents[i] = -1
		for at, c := range nodes {
			if !thunderdome.IsDiagramContainer(c.Type) || c.W*c.H <= n.W*n.H ||
				n.X < c.X || n.Y < c.Y || n.X+n.W > c.X+c.W || n.Y+n.H > c.Y+c.H {
				continue
			}
			if parents[i] < 0 || c.W*c.H < nodes[parents[i]].W*nodes[parents[i]].H {
				parents[i] = at
			}
		}
	}

	return parents
}

// unit is what moves as one: a shape, or those grouped together
type unit struct {
	members []int
	movable bool
	box
}

// arrange lays out what is directly inside a boundary, -1 being the canvas
func (a *arranger) arrange(container int) {
	var units []*unit
	groups := make(map[string]*unit)
	for _, i := range a.children[container] {
		n := a.nodes[i]
		u := groups[n.Group]
		if u == nil {
			u = &unit{movable: true}
			units = append(units, u)
			if n.Group != "" {
				groups[n.Group] = u
			}
		}
		u.members = append(u.members, i)
		if n.Locked || isLane(n.Type) || !a.all && !a.chosen[n.ID] {
			u.movable = false
		}
	}
	// what is inside first, as a boundary may have to grow. A grouped one keeps its arrangement.
	for _, u := range units {
		if first := a.nodes[u.members[0]]; len(u.members) == 1 && !isLane(first.Type) && len(a.children[u.members[0]]) > 0 {
			a.arrange(u.members[0])
		}
	}

	index := make(map[int]int, len(a.nodes))
	var moving []*unit
	var still []box
	for _, u := range units {
		left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, i := range u.members {
			n := a.nodes[i]
			left, top = math.Min(left, n.X), math.Min(top, n.Y)
			right, bottom = math.Max(right, n.X+n.W), math.Max(bottom, n.Y+n.H)
		}
		u.box = box{left, top, right - left, bottom - top}
		if !u.movable {
			still = append(still, u.box)
			continue
		}
		for _, i := range u.members {
			index[i] = len(moving)
		}
		moving = append(moving, u)
	}
	// one shape alone has nothing to be arranged with
	if len(moving) < 2 {
		return
	}

	at := make(map[string]int, len(a.nodes))
	for i, n := range a.nodes {
		at[n.ID] = i
	}
	// the unit at this level that is, or holds, a shape
	within := func(id string) (int, bool) {
		i, ok := at[id]
		for ok && i >= 0 {
			if found, here := index[i]; here {
				return found, true
			}
			i = a.parent[i]
		}

		return 0, false
	}
	var links [][2]int
	for _, e := range a.edges {
		from, hasFrom := within(e.From)
		to, hasTo := within(e.To)
		if hasFrom && hasTo && from != to {
			links = append(links, [2]int{from, to})
		}
	}

	items := make([]box, len(moving))
	left, top := math.Inf(1), math.Inf(1)
	for i, u := range moving {
		items[i] = box{w: snap(u.w), h: snap(u.h)}
		left, top = math.Min(left, u.x), math.Min(top, u.y)
	}
	width, height := place(items, links)
	// everything inside a boundary being arranged, it starts below the title
	if container >= 0 && len(still) == 0 {
		c := a.nodes[container]
		left, top = c.X+padding, c.Y+padding+headRoom(c.Type)
	}
	left, top = math.Round(left/grid)*grid, math.Round(top/grid)*grid

	// moved down, clear of what stays put
	for again := true; again; {
		again = false
		for _, s := range still {
			for _, item := range items {
				x, y := left+item.x, top+item.y
				if x < s.x+s.w && s.x < x+item.w && y < s.y+s.h && s.y < y+item.h {
					top, again = snap(s.y+s.h+rowGap-item.y), true
				}
			}
		}
	}
	for i, u := range moving {
		a.move(u.members, left+items[i].x-u.x, top+items[i].y-u.y)
	}
	if container >= 0 && !a.nodes[container].Locked {
		c := &a.nodes[container]
		c.W = math.Max(c.W, snap(left+width+padding-c.X))
		c.H = math.Max(c.H, snap(top+height+padding-c.Y))
	}
}

// move shifts shapes, along with what is inside them
func (a *arranger) move(members []int, dx float64, dy float64) {
	for _, i := range members {
		if a.nodes[i].Locked {
			continue
		}
		a.nodes[i].X += dx
		a.nodes[i].Y += dy
		a.move(a.children[i], dx, dy)
	}
}

// changes are what differs from how the shapes were
func (a *arranger) changes(before []thunderdome.DiagramNode) []thunderdome.DiagramOp {
	ops := make([]thunderdome.DiagramOp, 0)
	moved := make(map[string]bool)
	number := func(value float64) json.RawMessage {
		return json.RawMessage(strconv.FormatFloat(value, 'f', -1, 64))
	}
	for i, n := range a.nodes {
		was := before[i]
		fields := make(map[string]json.RawMessage)
		for name, value := range map[string][2]float64{
			"x": {was.X, n.X}, "y": {was.Y, n.Y}, "w": {was.W, n.W}, "h": {was.H, n.H},
		} {
			if value[0] != value[1] {
				fields[name] = number(value[1])
			}
		}
		if len(fields) > 0 {
			ops = append(ops, thunderdome.DiagramOp{Op: thunderdome.DiagramOpSet, ID: n.ID, Fields: fields})
			moved[n.ID] = true
		}
	}
	for _, e := range a.edges {
		if e.Locked || !moved[e.From] && !moved[e.To] {
			continue
		}
		fields := make(map[string]json.RawMessage)
		null := json.RawMessage("null")
		if len(e.Points) > 0 {
			fields["points"] = null
		}
		if e.FromSide != "" {
			fields["fromSide"] = null
		}
		if e.ToSide != "" {
			fields["toSide"] = null
		}
		if len(fields) > 0 {
			ops = append(ops, thunderdome.DiagramOp{Op: thunderdome.DiagramOpSet, ID: e.ID, Fields: fields})
		}
	}

	return ops
}
