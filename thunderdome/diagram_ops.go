package thunderdome

import (
	"encoding/json"
	"slices"
)

// The changes made to a diagram, which people working on it together send one another. The editor applies them the same
// way, in ui/src/components/diagram/diagramOps.ts.
const (
	DiagramOpAdd    = "add"
	DiagramOpSet    = "set"
	DiagramOpRemove = "remove"
	DiagramOpOrder  = "order"
	DiagramOpName   = "name"
	// DiagramOpCanvas sets how the canvas under the drawing looks, each field on its own
	DiagramOpCanvas = "canvas"
	// DiagramMaxOps is the most changes made at once, enough to remove everything a diagram holds
	DiagramMaxOps = DiagramMaxNodes + DiagramMaxEdges + 1
)

// DiagramOp is one change to a diagram
type DiagramOp struct {
	Op   string       `json:"op"`
	Node *DiagramNode `json:"node,omitempty"`
	Edge *DiagramEdge `json:"edge,omitempty"`
	// At is where what is added goes in the stacking order, at the top when left out
	At *int `json:"at,omitempty"`
	// ID is what is set or removed
	ID string `json:"id,omitempty"`
	// Fields are those set, each replaced on its own so that two people changing different things of one shape both
	// keep their change. A null field is cleared.
	Fields map[string]json.RawMessage `json:"fields,omitempty" swaggertype:"object"`
	// IDs are shapes in the order they are stacked
	IDs  []string `json:"ids,omitempty"`
	Name string   `json:"name,omitempty"`
}

// merge gives the item with the fields replaced
func mergeDiagramFields[T any](item T, fields map[string]json.RawMessage) (T, error) {
	var merged T
	encoded, err := json.Marshal(item)
	if err != nil {
		return item, ErrDiagramInvalid
	}
	values := make(map[string]json.RawMessage)
	if err := json.Unmarshal(encoded, &values); err != nil {
		return item, ErrDiagramInvalid
	}
	for name, value := range fields {
		if name == "id" || name == "type" {
			return item, ErrDiagramInvalid
		}
		if string(value) == "null" {
			delete(values, name)
		} else {
			values[name] = value
		}
	}
	if encoded, err = json.Marshal(values); err != nil {
		return item, ErrDiagramInvalid
	}
	if err := json.Unmarshal(encoded, &merged); err != nil {
		return item, ErrDiagramInvalid
	}

	return merged, nil
}

func insertDiagramItem[T any](items []T, item T, at *int) []T {
	if at == nil || *at < 0 || *at > len(items) {
		return append(items, item)
	}

	return slices.Insert(items, *at, item)
}

// Apply makes the changes and confirms the result can be drawn, giving the name the diagram is left with. Changes to
// something removed since are passed over, as are connectors left without a shape.
func (d *DiagramData) Apply(name string, ops []DiagramOp) (string, error) {
	if len(ops) == 0 || len(ops) > DiagramMaxOps {
		return name, ErrDiagramInvalid
	}
	nodeAt := func(id string) int { return slices.IndexFunc(d.Nodes, func(n DiagramNode) bool { return n.ID == id }) }
	edgeAt := func(id string) int { return slices.IndexFunc(d.Edges, func(e DiagramEdge) bool { return e.ID == id }) }
	remove := func(id string) {
		d.Nodes = slices.DeleteFunc(d.Nodes, func(n DiagramNode) bool { return n.ID == id })
		d.Edges = slices.DeleteFunc(d.Edges, func(e DiagramEdge) bool { return e.ID == id })
	}

	for _, op := range ops {
		switch {
		case op.Op == DiagramOpAdd && op.Node != nil:
			remove(op.Node.ID)
			d.Nodes = insertDiagramItem(d.Nodes, *op.Node, op.At)
		case op.Op == DiagramOpAdd && op.Edge != nil:
			remove(op.Edge.ID)
			d.Edges = insertDiagramItem(d.Edges, *op.Edge, op.At)
		case op.Op == DiagramOpSet:
			var err error
			if i := nodeAt(op.ID); i >= 0 {
				d.Nodes[i], err = mergeDiagramFields(d.Nodes[i], op.Fields)
			} else if i := edgeAt(op.ID); i >= 0 {
				d.Edges[i], err = mergeDiagramFields(d.Edges[i], op.Fields)
			}
			if err != nil {
				return name, err
			}
		case op.Op == DiagramOpRemove:
			remove(op.ID)
		case op.Op == DiagramOpOrder:
			// those named take the places they hold between them, in the order given
			rank := make(map[string]int, len(op.IDs))
			for i, id := range op.IDs {
				rank[id] = i
			}
			named := make([]DiagramNode, 0, len(rank))
			for _, n := range d.Nodes {
				if _, ok := rank[n.ID]; ok {
					named = append(named, n)
				}
			}
			slices.SortStableFunc(named, func(a, b DiagramNode) int { return rank[a.ID] - rank[b.ID] })
			next := 0
			for i, n := range d.Nodes {
				if _, ok := rank[n.ID]; ok {
					d.Nodes[i] = named[next]
					next++
				}
			}
		case op.Op == DiagramOpCanvas:
			for field, value := range op.Fields {
				var set string
				if err := json.Unmarshal(value, &set); err != nil {
					return name, ErrDiagramInvalid
				}
				switch field {
				case "background":
					d.Background = set
				case "grid":
					d.Grid = set
				case "gridColor":
					d.GridColor = set
				default:
					return name, ErrDiagramInvalid
				}
			}
		case op.Op == DiagramOpName:
			trimmed, err := NormalizeDiagramName(op.Name)
			if err != nil {
				return name, err
			}
			name = trimmed
		default:
			return name, ErrDiagramInvalid
		}
	}

	shapes := make(map[string]bool, len(d.Nodes))
	for _, n := range d.Nodes {
		shapes[n.ID] = true
	}
	d.Edges = slices.DeleteFunc(d.Edges, func(e DiagramEdge) bool { return !shapes[e.From] || !shapes[e.To] })

	return name, d.Validate()
}
