package sqlschema

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/diagramlayout"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ErrMergeFull means the drawing with the tables added would hold more than a diagram can
var ErrMergeFull = errors.New("DIAGRAM_FULL")

// MergeOptions say what of a script to add to a drawing
type MergeOptions struct {
	// Tables are those to add or update, all of them when empty
	Tables []string
	// KeysOnly leaves out the columns that are not part of a key
	KeysOnly bool
	// UpdateColumns replaces the columns listed on tables already drawn
	UpdateColumns bool
}

// Merged is what adding a script to a drawing changes
type Merged struct {
	Ops []thunderdome.DiagramOp `json:"ops"`
	// Added and Updated are tables, and Connectors how many are added
	Added      []string `json:"added"`
	Updated    []string `json:"updated"`
	Connectors int      `json:"connectors"`
	// MissingTables and MissingConnectors are drawn but not in the script. They are left as they are.
	MissingTables     []string  `json:"missingTables"`
	MissingConnectors []string  `json:"missingConnectors"`
	Skipped           []Skipped `json:"skipped"`
}

const gap = 120

func title(text string) string {
	first, _, _ := strings.Cut(text, "\n")

	return strings.TrimSpace(first)
}

func unqualified(name string) string { return name[strings.LastIndex(name, ".")+1:] }

// sameTable reports whether two names are of one table, one of them possibly leaving its schema unsaid
func sameTable(a string, b string) bool {
	if strings.EqualFold(a, b) {
		return true
	}

	return (!strings.Contains(a, ".") || !strings.Contains(b, ".")) && strings.EqualFold(unqualified(a), unqualified(b))
}

// drawn finds the table shape of a name, one written the same way first
func drawn(nodes []thunderdome.DiagramNode, name string, taken map[string]bool) *thunderdome.DiagramNode {
	for _, matches := range []func(string, string) bool{strings.EqualFold, sameTable} {
		for i := range nodes {
			if nodes[i].Type == "table" && !taken[nodes[i].ID] && matches(title(nodes[i].Text), name) {
				return &nodes[i]
			}
		}
	}

	return nil
}

func newID() string {
	b := make([]byte, 8)
	// never fails
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

// Merge adds a script's tables to a drawing: new ones are set beside what is there, those already drawn are matched by
// name and nothing is moved or removed. Locked shapes are not changed.
func (s *Schema) Merge(data thunderdome.DiagramData, options MergeOptions) (Merged, error) {
	merged := Merged{
		Ops: []thunderdome.DiagramOp{}, Added: []string{}, Updated: []string{}, MissingTables: []string{},
		MissingConnectors: []string{},
	}
	wanted := func(t *Table) bool {
		return !t.elsewhere && (len(options.Tables) == 0 || slices.Contains(options.Tables, t.Name))
	}

	found := make(map[*Table]*thunderdome.DiagramNode)
	taken := make(map[string]bool)
	for _, t := range s.Tables {
		if node := drawn(data.Nodes, t.Name, taken); node != nil {
			found[t], taken[node.ID] = node, true
		}
	}
	defined := make(map[string]*Table, len(found))
	for t, node := range found {
		defined[node.ID] = t
	}

	// a key may point at a table that only the drawing has
	all := &Schema{Tables: slices.Clone(s.Tables), Skipped: s.Skipped}
	for _, t := range s.Tables {
		if !wanted(t) {
			continue
		}
		for _, key := range t.ForeignKeys {
			if all.Table(key.Table) != nil {
				continue
			}
			if node := drawn(data.Nodes, key.Table, taken); node != nil {
				stub := &Table{Name: key.Table, elsewhere: true}
				all.Tables = append(all.Tables, stub)
				found[stub], taken[node.ID] = node, true
			}
		}
	}

	var names []string
	var tables []*Table
	for _, t := range all.Tables {
		if wanted(t) || found[t] != nil {
			names, tables = append(names, t.Name), append(tables, t)
		}
	}
	if len(names) == 0 {
		return merged, nil
	}
	spec, notes := all.Diagram(names, options.KeysOnly)
	merged.Skipped = append(slices.Clone(s.Skipped), notes...)

	// the shape each table of the description is, or is to be
	ids := make(map[string]string, len(spec.Nodes))
	chosen := make(map[string]bool, len(spec.Nodes))
	added := thunderdome.DiagramSpec{}
	for i, shape := range spec.Nodes {
		t, node := tables[i], found[tables[i]]
		chosen[shape.ID] = wanted(t)
		if node == nil {
			ids[shape.ID] = newID()
			shape.ID = ids[shape.ID]
			added.Nodes = append(added.Nodes, shape)
			merged.Added = append(merged.Added, t.Name)

			continue
		}
		ids[shape.ID] = node.ID
		if !options.UpdateColumns || !wanted(t) || node.Locked {
			continue
		}
		// named as it was drawn
		first, _, _ := strings.Cut(node.Text, "\n")
		text := first
		if _, columns, has := strings.Cut(shape.Text, "\n"); has {
			text += "\n" + columns
		}
		if text == node.Text || len([]rune(text)) > thunderdome.DiagramTextMaxLength {
			continue
		}
		encoded, err := json.Marshal(text)
		if err != nil {
			return merged, err
		}
		merged.Ops = append(merged.Ops, thunderdome.DiagramOp{
			Op: thunderdome.DiagramOpSet, ID: node.ID, Fields: map[string]json.RawMessage{"text": encoded},
		})
		merged.Updated = append(merged.Updated, t.Name)
	}

	joined := make(map[[2]string]bool, len(data.Edges))
	for _, e := range data.Edges {
		joined[[2]string{e.From, e.To}], joined[[2]string{e.To, e.From}] = true, true
	}
	isNew := make(map[string]bool, len(added.Nodes))
	for _, n := range added.Nodes {
		isNew[n.ID] = true
	}
	var connectors []thunderdome.DiagramEdge
	for _, e := range spec.Edges {
		from, to := ids[e.From], ids[e.To]
		if !chosen[e.From] && !chosen[e.To] || joined[[2]string{from, to}] {
			continue
		}
		connectors = append(connectors, thunderdome.DiagramEdge{
			ID: newID(), From: from, To: to, Text: e.Text, Route: cmp.Or(e.Route, "elbow"), Arrows: e.Arrows,
			StartHead: e.StartHead, EndHead: e.EndHead,
		})
		if isNew[from] && isNew[to] {
			e.From, e.To = from, to
			added.Edges = append(added.Edges, e)
		}
	}
	merged.Connectors = len(connectors)

	if len(data.Nodes)+len(added.Nodes) > thunderdome.DiagramMaxNodes ||
		len(data.Edges)+len(connectors) > thunderdome.DiagramMaxEdges {
		return merged, ErrMergeFull
	}
	if len(added.Nodes) > 0 {
		laid, err := diagramlayout.Build(added)
		if err != nil {
			return merged, err
		}
		// to the right of everything there
		left, top := 0.0, 0.0
		if len(data.Nodes) > 0 {
			left, top = math.Inf(-1), math.Inf(1)
			for _, n := range data.Nodes {
				left, top = math.Max(left, n.X+n.W), math.Min(top, n.Y)
			}
			left = math.Ceil((left+gap)/10) * 10
		}
		for _, node := range laid.Nodes {
			node.X += left
			node.Y += top
			merged.Ops = append(merged.Ops, thunderdome.DiagramOp{Op: thunderdome.DiagramOpAdd, Node: &node})
		}
	}
	for _, edge := range connectors {
		merged.Ops = append(merged.Ops, thunderdome.DiagramOp{Op: thunderdome.DiagramOpAdd, Edge: &edge})
	}
	s.missing(data, defined, &merged)

	return merged, nil
}

// missing lists what is drawn between tables that the script no longer has
func (s *Schema) missing(data thunderdome.DiagramData, defined map[string]*Table, merged *Merged) {
	shapes := make(map[string]string, len(data.Nodes))
	for _, n := range data.Nodes {
		if n.Type != "table" {
			continue
		}
		shapes[n.ID] = title(n.Text)
		if defined[n.ID] == nil {
			merged.MissingTables = append(merged.MissingTables, title(n.Text))
		}
	}
	refers := func(a *Table, b *Table) bool {
		return slices.ContainsFunc(a.ForeignKeys, func(k ForeignKey) bool { return s.Table(k.Table) == b })
	}
	for _, e := range data.Edges {
		from, to := defined[e.From], defined[e.To]
		if from != nil && to != nil && !refers(from, to) && !refers(to, from) {
			merged.MissingConnectors = append(merged.MissingConnectors, shapes[e.From]+" → "+shapes[e.To])
		}
	}
}
