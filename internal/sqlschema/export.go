package sqlschema

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The reasons something drawn was left out of a script
const (
	// NoType is a column with no type, which PostgreSQL requires
	NoType = "no_type"
	// UnknownType is a column whose type isn't written as PostgreSQL types are
	UnknownType = "unknown_type"
	// Repeated is a table or column named the same as one before it
	Repeated = "repeated"
	// Hidden is a table whose label says it has more columns than it lists
	Hidden = "hidden_columns"
	// NoKeyColumn is a connector that doesn't say which columns are the foreign key
	NoKeyColumn = "no_key_column"
	// ManyToMany is a connector with many at both ends, which needs a table of its own
	ManyToMany = "many_to_many"
	// NotIncluded is a foreign key to a table that wasn't chosen
	NotIncluded = "not_included"
	// Unconnected is a column marked as a foreign key that no connector explains
	Unconnected = "unconnected"
)

// Problem is something drawn that isn't, or isn't all, in the script
type Problem struct {
	// Subject names the table, column or connector
	Subject string `json:"subject"`
	Reason  string `json:"reason"`
}

// Exported is the script of a drawing's data model
type Exported struct {
	SQL string `json:"sql"`
	// Tables is how many the script makes
	Tables   int       `json:"tables"`
	Problems []Problem `json:"problems"`
}

type drawnColumn struct {
	name, kind   string
	primary      bool
	foreign      bool
	notNull      bool
	unique       []string
	claimedByKey bool
}

type drawnTable struct {
	id, name string
	columns  []*drawnColumn
	// foreign keys are added after all the tables are made
	keys   []string
	chosen bool
}

func (t *drawnTable) column(name string) *drawnColumn {
	for _, c := range t.columns {
		if c.name == name {
			return c
		}
	}
	for _, c := range t.columns {
		if strings.EqualFold(c.name, name) {
			return c
		}
	}

	return nil
}

var (
	// a type can't be quoted, so only what reads as one is written
	columnType = regexp.MustCompile(`(?i)^(double precision|character varying|bit varying|national character varying|national character|[a-z_][a-z0-9_]*)( ?\( ?\d+( ?, ?-?\d+)?\))?( (with|without) time zone)?( ?\[\d*\])*$`)
	uniqueMark = regexp.MustCompile(`^UQ\d*$`)
	cutMark    = regexp.MustCompile(`^… \+\d+$`)
)

// quote writes a name so that nothing in it is read as anything but a name
func quote(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}

		return r
	}, name)

	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func qualified(name string) string {
	if schema, table, ok := strings.Cut(name, "."); ok && schema != "" && table != "" {
		return quote(schema) + "." + quote(table)
	}

	return quote(name)
}

func list(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = quote(n)
	}

	return strings.Join(quoted, ", ")
}

// readTable reads a table shape's label: its name, then a line for each column as name, type and the marks of its keys
func (x *Exported) readTable(node thunderdome.DiagramNode) *drawnTable {
	lines := strings.Split(node.Text, "\n")
	table := &drawnTable{id: node.ID, name: strings.TrimSpace(lines[0])}
	if table.name == "" {
		return nil
	}
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if cutMark.MatchString(line) {
			x.problem(table.name, Hidden)
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		column := &drawnColumn{name: parts[0]}
		parts = parts[1:]
	marks:
		for len(parts) > 0 {
			switch mark := parts[len(parts)-1]; {
			case mark == "PK":
				column.primary, column.notNull = true, true
			case mark == "FK":
				column.foreign = true
			case uniqueMark.MatchString(mark):
				column.unique = append(column.unique, mark)
			default:
				break marks
			}
			parts = parts[:len(parts)-1]
		}
		column.kind = strings.Join(parts, " ")
		subject := table.name + "." + column.name
		switch {
		case table.column(column.name) != nil && table.column(column.name).name == column.name:
			x.problem(subject, Repeated)
		case column.kind == "":
			x.problem(subject, NoType)
		case !columnType.MatchString(column.kind):
			x.problem(subject, UnknownType)
		default:
			table.columns = append(table.columns, column)
		}
	}

	return table
}

func (x *Exported) problem(subject string, reason string) {
	p := Problem{Subject: subject, Reason: reason}
	if !slices.Contains(x.Problems, p) {
		x.Problems = append(x.Problems, p)
	}
}

// primary is the columns of the table's primary key
func (t *drawnTable) primary() []string {
	var names []string
	for _, c := range t.columns {
		if c.primary {
			names = append(names, c.name)
		}
	}

	return names
}

// target is what a key to the table refers to when it doesn't say
func (t *drawnTable) target() []string {
	if names := t.primary(); names != nil {
		return names
	}
	// with none, the one unique key there is
	groups := t.uniques()
	if len(groups) == 1 {
		return groups[0]
	}

	return nil
}

// uniques are each column marked UQ by itself, and those sharing a number together
func (t *drawnTable) uniques() [][]string {
	var groups [][]string
	numbered := map[string]int{}
	for _, c := range t.columns {
		for _, mark := range c.unique {
			if mark == "UQ" {
				groups = append(groups, []string{c.name})
				continue
			}
			at, ok := numbered[mark]
			if !ok {
				at = len(groups)
				numbered[mark] = at
				groups = append(groups, nil)
			}
			groups[at] = append(groups[at], c.name)
		}
	}

	return groups
}

// foreign finds the columns of the names, all of them marked as foreign keys, or none
func (t *drawnTable) foreign(names []string) []*drawnColumn {
	found := make([]*drawnColumn, 0, len(names))
	for _, name := range names {
		c := t.column(strings.TrimSpace(name))
		if c == nil || !c.foreign {
			return nil
		}
		found = append(found, c)
	}

	return found
}

// keys are the columns a connector stands for: those recorded, those its label lists, or else none
func keys(edge thunderdome.DiagramEdge, child *drawnTable, parent *drawnTable) []thunderdome.DiagramKey {
	var found []thunderdome.DiagramKey
	for _, key := range edge.Keys {
		if len(key.Columns) > 0 && child.foreign(key.Columns) != nil {
			found = append(found, key)
		}
	}
	size := len(parent.target())
	if found != nil || edge.Text == "" || size == 0 {
		return found
	}
	// several keys to one table are listed one after another
	names := strings.Split(edge.Text, ",")
	if len(names)%size != 0 || child.foreign(names) == nil {
		return nil
	}
	for i := 0; i < len(names); i += size {
		var columns []string
		for _, c := range child.foreign(names[i : i+size]) {
			columns = append(columns, c.name)
		}
		found = append(found, thunderdome.DiagramKey{Columns: columns})
	}

	return found
}

func many(head string) bool { return head == "zeroOrMany" || head == "oneOrMany" }

// Export writes PostgreSQL statements that make the tables drawn, all of them when no IDs are given. It reads labels
// as SQL import writes them, and lists what it couldn't rather than guessing.
func Export(data thunderdome.DiagramData, ids []string) Exported {
	x := Exported{Problems: []Problem{}}
	tables := map[string]*drawnTable{}
	names := map[string]bool{}
	var order []*drawnTable
	for _, node := range data.Nodes {
		if node.Type != "table" {
			continue
		}
		chosen := len(ids) == 0 || slices.Contains(ids, node.ID)
		// problems of tables not chosen aren't the reader's concern
		read := &x
		if !chosen {
			read = &Exported{}
		}
		table := read.readTable(node)
		if table == nil {
			continue
		}
		table.chosen = chosen
		tables[node.ID] = table
		if !chosen {
			continue
		}
		if names[table.name] {
			x.problem(table.name, Repeated)
			table.chosen = false
			continue
		}
		names[table.name] = true
		order = append(order, table)
	}

	type pending struct {
		child, parent *drawnTable
		required      bool
	}
	var unsaid []pending
	write := func(child *drawnTable, parent *drawnTable, key thunderdome.DiagramKey, required bool) {
		columns := child.foreign(key.Columns)
		subject := child.name + " → " + parent.name
		references := key.References
		if len(references) == 0 {
			references = parent.target()
		}
		missing := slices.ContainsFunc(references, func(n string) bool { return parent.column(n) == nil })
		if len(references) != len(columns) || missing {
			x.problem(subject, NoKeyColumn)
			return
		}
		own := make([]string, len(columns))
		for i, c := range columns {
			c.claimedByKey, c.notNull = true, c.notNull || required
			own[i] = c.name
		}
		if !parent.chosen {
			x.problem(subject, NotIncluded)
			return
		}
		named := make([]string, len(references))
		for i, n := range references {
			named[i] = parent.column(n).name
		}
		statement := "ALTER TABLE " + qualified(child.name) + " ADD FOREIGN KEY (" + list(own) + ") REFERENCES " +
			qualified(parent.name) + " (" + list(named) + ");"
		if !slices.Contains(child.keys, statement) {
			child.keys = append(child.keys, statement)
		}
	}
	for _, edge := range data.Edges {
		parent, child := tables[edge.From], tables[edge.To]
		if parent == nil || child == nil {
			continue
		}
		required := edge.StartHead == "one"
		// drawn the other way about, the many end being where it starts
		if many(edge.StartHead) {
			if many(edge.EndHead) {
				if parent.chosen && child.chosen {
					x.problem(parent.name+" → "+child.name, ManyToMany)
				}
				continue
			}
			parent, child, required = child, parent, edge.EndHead == "one"
		}
		if !child.chosen {
			continue
		}
		found := keys(edge, child, parent)
		if found == nil {
			unsaid = append(unsaid, pending{child, parent, required})
			continue
		}
		for _, key := range found {
			write(child, parent, key, required)
		}
	}
	// a connector that says nothing has its columns when only one set is left for it to be
	open := map[*drawnTable]int{}
	for _, p := range unsaid {
		open[p.child]++
	}
	for _, p := range unsaid {
		var left []string
		for _, c := range p.child.columns {
			if c.foreign && !c.claimedByKey {
				left = append(left, c.name)
			}
		}
		if open[p.child] == 1 && len(left) > 0 && len(left) == len(p.parent.target()) {
			write(p.child, p.parent, thunderdome.DiagramKey{Columns: left}, p.required)
			continue
		}
		x.problem(p.child.name+" → "+p.parent.name, NoKeyColumn)
	}

	var script, after strings.Builder
	// a schema has to be there before a table can be made in it
	var schemas []string
	for _, t := range order {
		if schema, table, ok := strings.Cut(t.name, "."); ok && schema != "" && table != "" && !slices.Contains(schemas, schema) {
			schemas = append(schemas, schema)
			script.WriteString("CREATE SCHEMA IF NOT EXISTS " + quote(schema) + ";\n\n")
		}
	}
	for _, t := range order {
		var lines []string
		for _, c := range t.columns {
			line := "  " + quote(c.name) + " " + c.kind
			if c.notNull {
				line += " NOT NULL"
			}
			lines = append(lines, line)
			if c.foreign && !c.claimedByKey {
				x.problem(t.name+"."+c.name, Unconnected)
			}
		}
		if primary := t.primary(); primary != nil {
			lines = append(lines, "  PRIMARY KEY ("+list(primary)+")")
		}
		for _, unique := range t.uniques() {
			lines = append(lines, "  UNIQUE ("+list(unique)+")")
		}
		body := ""
		if len(lines) > 0 {
			body = "\n" + strings.Join(lines, ",\n") + "\n"
		}
		script.WriteString("CREATE TABLE " + qualified(t.name) + " (" + body + ");\n\n")
		for _, statement := range t.keys {
			after.WriteString(statement + "\n")
		}
	}
	x.Tables = len(order)
	x.SQL = script.String() + after.String()
	if x.Tables > 0 {
		x.SQL = strings.TrimRight(x.SQL, "\n") + "\n"
		x.SQL = "-- " + strconv.Itoa(x.Tables) + " tables, written for PostgreSQL from a Thunderdome diagram\n\n" + x.SQL
	}

	return x
}
