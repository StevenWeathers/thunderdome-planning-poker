package sqlschema

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func has(names []string, name string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, name) })
}

// same reports whether two lists name the same columns, in any order
func same(a []string, b []string) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(n string) bool { return !has(b, n) })
}

// References are the tables of the script a table's foreign keys point at
func (s *Schema) References(t *Table) []string {
	names := []string{}
	for _, key := range t.ForeignKeys {
		if to := s.Table(key.Table); to != nil && !slices.Contains(names, to.Name) {
			names = append(names, to.Name)
		}
	}

	return names
}

func (t *Table) notNull(column string) bool {
	return has(t.PrimaryKey, column) || slices.ContainsFunc(t.Columns, func(c Column) bool {
		return c.NotNull && strings.EqualFold(c.Name, column)
	})
}

// sharedSchema gives "schema." when every table is in the same one, which then says nothing on the drawing
func (s *Schema) sharedSchema() string {
	shared := ""
	for i, t := range s.Tables {
		if t.elsewhere {
			continue
		}
		schema, _, qualified := strings.Cut(t.Name, ".")
		if !qualified || i > 0 && schema+"." != shared {
			return ""
		}
		shared = schema + "."
	}

	return shared
}

// label is a table's name over a line for each column, cut short when there are more than a label holds
func (t *Table) label(name string, keysOnly bool) (string, bool) {
	lines := []string{name}
	// keys of several columns are numbered, to tell them from columns each unique by itself
	var composite [][]string
	for _, u := range t.Uniques {
		if len(u) > 1 && !slices.ContainsFunc(composite, func(c []string) bool { return same(c, u) }) {
			composite = append(composite, u)
		}
	}
	for _, c := range t.Columns {
		var marks []string
		if has(t.PrimaryKey, c.Name) {
			marks = append(marks, "PK")
		}
		if slices.ContainsFunc(t.ForeignKeys, func(k ForeignKey) bool { return has(k.Columns, c.Name) }) {
			marks = append(marks, "FK")
		}
		if slices.ContainsFunc(t.Uniques, func(u []string) bool { return len(u) == 1 && has(u, c.Name) }) {
			marks = append(marks, "UQ")
		}
		for i, u := range composite {
			if has(u, c.Name) {
				marks = append(marks, "UQ"+strconv.Itoa(i+1))
			}
		}
		if keysOnly && len(marks) == 0 {
			continue
		}
		// a primary key's columns are required without saying
		if c.NotNull && !has(t.PrimaryKey, c.Name) {
			marks = append(marks, "NN")
		}
		lines = append(lines, strings.Join(slices.DeleteFunc(
			[]string{c.Name, c.Type, strings.Join(marks, " ")}, func(part string) bool { return part == "" }), " "))
	}
	label := strings.Join(lines, "\n")
	if utf8.RuneCountInString(label) <= thunderdome.DiagramTextMaxLength {
		return label, false
	}
	// as many lines as fit under a line saying how many don't
	kept, length := 0, 0
	for _, line := range lines {
		if length+utf8.RuneCountInString(line)+20 > thunderdome.DiagramTextMaxLength {
			break
		}
		length += utf8.RuneCountInString(line) + 1
		kept++
	}
	if kept == 0 {
		return string([]rune(name)[:min(utf8.RuneCountInString(name), thunderdome.DiagramNameMaxLength)]), true
	}

	return strings.Join(lines[:kept], "\n") + fmt.Sprintf("\n… +%d", len(lines)-kept), true
}

// detail is what of a table its label doesn't list, nil when there is nothing
func (s *Schema) detail(t *Table, keysOnly bool) *thunderdome.DiagramTableDetail {
	detail := thunderdome.DiagramTableDetail{}
	for _, key := range t.ForeignKeys {
		if s.Table(key.Table) != t {
			continue
		}
		references := key.References
		if same(references, t.PrimaryKey) {
			references = nil
		}
		detail.Keys = append(detail.Keys, thunderdome.DiagramKey{
			Columns: key.Columns, References: references, OnDelete: key.OnDelete, OnUpdate: key.OnUpdate,
		})
	}
	if !keysOnly {
		for _, c := range t.Columns {
			if c.Default != "" {
				if detail.Defaults == nil {
					detail.Defaults = map[string]string{}
				}
				detail.Defaults[c.Name] = c.Default
			}
		}
		detail.Checks = t.Checks[:min(len(t.Checks), 32)]
		detail.Indexes = t.Indexes[:min(len(t.Indexes), 32)]
	}
	if len(detail.Defaults) == 0 && len(detail.Checks) == 0 && len(detail.Indexes) == 0 && len(detail.Keys) == 0 {
		return nil
	}

	return &detail
}

// Diagram describes the chosen tables, or all of them when none are named, as shapes joined with crow's feet from
// each referenced table to those referencing it. It also gives what couldn't be drawn.
func (s *Schema) Diagram(names []string, keysOnly bool) (thunderdome.DiagramSpec, []Skipped) {
	spec := thunderdome.DiagramSpec{Nodes: []thunderdome.DiagramSpecNode{}, Edges: []thunderdome.DiagramSpecEdge{}}
	notes := &Schema{Skipped: []Skipped{}}
	ids := make(map[*Table]string, len(s.Tables))
	var chosen []*Table
	for _, t := range s.Tables {
		if len(names) > 0 && !slices.Contains(names, t.Name) {
			continue
		}
		ids[t] = "t" + strconv.Itoa(len(chosen)+1)
		chosen = append(chosen, t)
	}
	shared := s.sharedSchema()
	for _, t := range chosen {
		label, cut := t.label(strings.TrimPrefix(t.Name, shared), keysOnly)
		if cut {
			notes.skip(t.Name, Truncated)
		}
		spec.Nodes = append(spec.Nodes, thunderdome.DiagramSpecNode{
			ID: ids[t], Type: "table", Text: label, Table: s.detail(t, keysOnly),
		})
	}

	for _, t := range chosen {
		// keys between the same two tables are drawn as one connector, naming each
		type joined struct {
			columns            []string
			keys               []thunderdome.DiagramKey
			nullable, repeated bool
		}
		var order []*Table
		to := make(map[*Table]*joined)
		for _, key := range t.ForeignKeys {
			target := s.Table(key.Table)
			switch {
			case target == nil:
				notes.skip(t.Name+" → "+key.Table, UnknownTable)
				continue
			case target == t:
				// held by the table itself
				continue
			case ids[target] == "":
				// left out by choice
				continue
			}
			nullable := slices.ContainsFunc(key.Columns, func(c string) bool { return !t.notNull(c) })
			// at most one row points at each when the columns are unique
			unique := same(key.Columns, t.PrimaryKey) ||
				slices.ContainsFunc(t.Uniques, func(u []string) bool { return same(key.Columns, u) })
			found := to[target]
			if found == nil {
				found = &joined{repeated: !unique}
				to[target] = found
				order = append(order, target)
			}
			found.columns = append(found.columns, strings.Join(key.Columns, ", "))
			references := key.References
			// those of the primary key go without saying
			if same(references, target.PrimaryKey) {
				references = nil
			}
			found.keys = append(found.keys, thunderdome.DiagramKey{
				Columns: key.Columns, References: references, OnDelete: key.OnDelete, OnUpdate: key.OnUpdate,
			})
			found.nullable = found.nullable || nullable
			found.repeated = found.repeated || !unique
		}
		for _, target := range order {
			key := to[target]
			edge := thunderdome.DiagramSpecEdge{From: ids[target], To: ids[t], Arrows: "none", StartHead: "one",
				EndHead: "zeroOrOne", Keys: key.keys}
			if key.nullable {
				edge.StartHead = "zeroOrOne"
			}
			if key.repeated {
				edge.EndHead = "zeroOrMany"
			}
			// which columns, where the tables alone don't say
			if len(key.columns) > 1 {
				edge.Text = strings.Join(key.columns, ", ")
			}
			spec.Edges = append(spec.Edges, edge)
		}
	}

	return spec, notes.Skipped
}
