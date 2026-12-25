package diagramlayout

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ErrFull means the drawing with what is added would hold more than a diagram can
var ErrFull = errors.New("DIAGRAM_FULL")

// the room between what is drawn and what is added beside it
const besideGap = 120

// NewID makes an ID for a shape or connector added to a drawing
func NewID() string {
	b := make([]byte, 8)
	// never fails
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

// Beside moves new shapes to the right of everything drawn
func Beside(data thunderdome.DiagramData, shapes []thunderdome.DiagramNode) {
	if len(data.Nodes) == 0 {
		return
	}
	left, top := math.Inf(-1), math.Inf(1)
	for _, n := range data.Nodes {
		left, top = math.Max(left, n.X+n.W), math.Min(top, n.Y)
	}
	left = math.Ceil((left+besideGap)/grid) * grid
	for i := range shapes {
		shapes[i].X += left
		shapes[i].Y += top
	}
}

// Added is what adding a description to a drawing changes
type Added struct {
	Ops []thunderdome.DiagramOp `json:"ops"`
	// Shapes and Connectors are how many are added, and Kept how many of the description's shapes are drawn already
	Shapes     int `json:"shapes"`
	Connectors int `json:"connectors"`
	Kept       int `json:"kept"`
}

// what a shape is known by: its first line, among groups and lanes or among the rest
func shapeKey(kind string, text string) string {
	first, _, _ := strings.Cut(text, "\n")
	sort := "shape"
	if thunderdome.IsDiagramContainer(kind) {
		sort = "group"
	}

	return sort + "\x00" + strings.ToLower(strings.TrimSpace(first))
}

// Add sets a description's shapes beside a drawing. Those already drawn, known by their first line, are joined to and
// left as they are, and nothing is moved or removed.
func Add(data thunderdome.DiagramData, spec thunderdome.DiagramSpec) (Added, error) {
	added := Added{Ops: []thunderdome.DiagramOp{}}
	if err := spec.Validate(); err != nil {
		return added, err
	}

	drawn := make(map[string]string, len(data.Nodes))
	for _, n := range data.Nodes {
		key := shapeKey(n.Type, n.Text)
		if _, ok := drawn[key]; !ok && !strings.HasSuffix(key, "\x00") {
			drawn[key] = n.ID
		}
	}
	// the shape on the drawing each of the description's is, or is to be
	ids := make(map[string]string, len(spec.Nodes))
	isNew := make(map[string]bool, len(spec.Nodes))
	fresh := thunderdome.DiagramSpec{}
	for _, n := range spec.Nodes {
		key := shapeKey(n.Type, n.Text)
		if id, ok := drawn[key]; ok {
			ids[n.ID] = id
			// one shape drawn stands for one of those described
			delete(drawn, key)
			added.Kept++
			continue
		}
		ids[n.ID], isNew[n.ID] = NewID(), true
		fresh.Nodes = append(fresh.Nodes, n)
	}
	for i := range fresh.Nodes {
		n := &fresh.Nodes[i]
		// inside what is drawn already there is no saying where, so it goes beside
		if !isNew[n.Parent] {
			n.Parent = ""
		} else {
			n.Parent = ids[n.Parent]
		}
		n.ID = ids[n.ID]
	}
	added.Shapes = len(fresh.Nodes)

	joined := make(map[[2]string]bool, len(data.Edges))
	for _, e := range data.Edges {
		joined[[2]string{e.From, e.To}], joined[[2]string{e.To, e.From}] = true, true
	}
	var connectors []thunderdome.DiagramEdge
	for _, e := range spec.Edges {
		from, to := ids[e.From], ids[e.To]
		if from == to || joined[[2]string{from, to}] {
			continue
		}
		connectors = append(connectors, thunderdome.DiagramEdge{
			ID: NewID(), From: from, To: to, Text: e.Text, Tech: e.Tech, Color: e.Color, Dashed: e.Dashed,
			Route: cmp.Or(e.Route, "elbow"), Arrows: cmp.Or(e.Arrows, "end"), StartHead: e.StartHead, EndHead: e.EndHead, Keys: e.Keys,
		})
		// those between new shapes say how they are laid out
		if isNew[e.From] && isNew[e.To] {
			e.From, e.To = from, to
			fresh.Edges = append(fresh.Edges, e)
		}
	}
	added.Connectors = len(connectors)

	if len(data.Nodes)+added.Shapes > thunderdome.DiagramMaxNodes ||
		len(data.Edges)+added.Connectors > thunderdome.DiagramMaxEdges {
		return added, ErrFull
	}
	if added.Shapes > 0 {
		laid, err := Build(fresh)
		if err != nil {
			return added, err
		}
		Beside(data, laid.Nodes)
		for _, node := range laid.Nodes {
			added.Ops = append(added.Ops, thunderdome.DiagramOp{Op: thunderdome.DiagramOpAdd, Node: &node})
		}
	}
	for _, edge := range connectors {
		added.Ops = append(added.Ops, thunderdome.DiagramOp{Op: thunderdome.DiagramOpAdd, Edge: &edge})
	}

	return added, nil
}
