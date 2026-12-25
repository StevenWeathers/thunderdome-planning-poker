package sqlschema

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The reasons something drawn was left out of a script
const (
	// NoType is a column with no type, which a table can't be made with
	NoType = "no_type"
	// UnknownType is a column whose type the database doesn't take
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
	// Unkeyable is a column of a key that the database can't make a key of
	Unkeyable = "unkeyable"
	// NoColumns is a table with no column to make it of, which MySQL won't
	NoColumns = "no_columns"
	// NoDatabase is a key from a table in a named database to one in none, which MySQL would look for in the first
	NoDatabase = "no_database"
	// BadDefault is a default value that isn't one expression, or that the database wouldn't take
	BadDefault = "bad_default"
	// BadCheck is a check that isn't one expression
	BadCheck = "bad_check"
	// BadIndex is an index of no column, or of one the table doesn't list
	BadIndex = "bad_index"
	// BadAction is an ON DELETE or ON UPDATE that the database can't do with these columns
	BadAction = "bad_action"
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
	Tables    int          `json:"tables"`
	Problems  []Problem    `json:"problems"`
	Converted []Conversion `json:"converted"`
	dialect   dialect
}

type drawnColumn struct {
	name, kind   string
	written      writtenType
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
	detail thunderdome.DiagramTableDetail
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
	uniqueMark = regexp.MustCompile(`^UQ\d*$`)
	cutMark    = regexp.MustCompile(`^… \+\d+$`)
)

func printable(r rune) rune {
	if unicode.IsControl(r) {
		return -1
	}

	return r
}

// readTable reads a table shape's label: its name, then a line for each column as name, type and the marks of its keys
func (x *Exported) readTable(node thunderdome.DiagramNode) *drawnTable {
	lines := strings.Split(node.Text, "\n")
	table := &drawnTable{id: node.ID, name: strings.TrimSpace(lines[0])}
	if node.Table != nil {
		table.detail = *node.Table
	}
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
			case mark == "NN":
				column.notNull = true
			case uniqueMark.MatchString(mark):
				column.unique = append(column.unique, mark)
			default:
				break marks
			}
			parts = parts[:len(parts)-1]
		}
		column.kind = strings.Join(parts, " ")
		subject := table.name + "." + column.name
		written, known := x.dialect.read(column.kind)
		column.written = written
		switch {
		case table.column(column.name) != nil && table.column(column.name).name == column.name:
			x.problem(subject, Repeated)
		case column.kind == "":
			x.problem(subject, NoType)
		case !known:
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

// keyable reports whether a key can be made of the columns, saying which can't
func (x *Exported) keyable(table *drawnTable, names []string) bool {
	ok := true
	for _, name := range names {
		if c := table.column(name); c != nil && c.written.unkeyable {
			x.problem(table.name+"."+c.name, Unkeyable)
			ok = false
		}
	}

	return ok
}

// numbered is the column that numbers the table's rows, which must be a key by itself or the start of one
func (t *drawnTable) numbered() *drawnColumn {
	for _, c := range t.columns {
		primary := t.primary()
		if c.written.auto && (len(primary) > 0 && primary[0] == c.name || slices.Contains(c.unique, "UQ")) {
			return c
		}
	}

	return nil
}

// Export writes statements for a database that make the tables drawn, all of them when no IDs are given. It reads
// labels as SQL import writes them, and lists what it couldn't rather than guessing.
func Export(data thunderdome.DiagramData, ids []string, database string) Exported {
	in := dialects[cmp.Or(database, PostgreSQL)]
	x := Exported{Problems: []Problem{}, Converted: []Conversion{}, dialect: in}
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
			read = &Exported{dialect: in}
		}
		table := read.readTable(node)
		if table == nil {
			continue
		}
		table.chosen = chosen
		tables[node.ID] = table
		if chosen && len(table.columns) == 0 && database == MySQL {
			x.problem(table.name, NoColumns)
			table.chosen = false
			continue
		}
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
		if columns == nil {
			x.problem(child.name+" → "+parent.name, NoKeyColumn)
			return
		}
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
		// both are checked, so that each column is said
		mine, theirs := x.keyable(child, own), x.keyable(parent, references)
		if !mine || !theirs {
			return
		}
		if database == MySQL && strings.Contains(child.name, ".") && !strings.Contains(parent.name, ".") {
			x.problem(subject, NoDatabase)
			return
		}
		named := make([]string, len(references))
		for i, n := range references {
			named[i] = parent.column(n).name
		}
		statement := "ALTER TABLE " + in.qualified(child.name) + " ADD FOREIGN KEY (" + in.list(own) + ") REFERENCES " +
			in.qualified(parent.name) + " (" + in.list(named) + ")" + x.actions(subject, columns, key, database) + ";"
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

	// the keys tables have to themselves
	for _, t := range order {
		for _, key := range t.detail.Keys {
			write(t, t, key, false)
		}
	}

	var script, indexes, after strings.Builder
	indexed := map[string]bool{}
	// a schema has to be there before a table can be made in it
	var schemas []string
	for _, t := range order {
		if schema, table, ok := strings.Cut(t.name, "."); ok && schema != "" && table != "" && !slices.Contains(schemas, schema) {
			schemas = append(schemas, schema)
			script.WriteString("CREATE SCHEMA IF NOT EXISTS " + in.quote(schema) + ";\n\n")
		}
	}
	for _, t := range order {
		var lines []string
		numbered := t.numbered()
		for _, c := range t.columns {
			kind := c.written.name
			if c == numbered && database == MySQL {
				kind += " AUTO_INCREMENT"
			}
			line := "  " + in.quote(c.name) + " " + kind
			if c.notNull {
				line += " NOT NULL"
			}
			if value := strings.TrimSpace(t.detail.Defaults[c.name]); value != "" {
				written, ok := defaultValue(value, kind, database)
				if ok && !c.written.auto {
					line += " DEFAULT " + written
				} else {
					x.problem(t.name+"."+c.name, BadDefault)
				}
			}
			if c.written.name != c.kind {
				x.Converted = append(x.Converted, Conversion{Column: t.name + "." + c.name, From: c.kind, To: kind})
			}
			lines = append(lines, line)
			if c.foreign && !c.claimedByKey {
				x.problem(t.name+"."+c.name, Unconnected)
			}
		}
		if primary := t.primary(); primary != nil && x.keyable(t, primary) {
			lines = append(lines, "  PRIMARY KEY ("+in.list(primary)+")")
		}
		for _, unique := range t.uniques() {
			if x.keyable(t, unique) {
				lines = append(lines, "  UNIQUE ("+in.list(unique)+")")
			}
		}
		for _, check := range t.detail.Checks {
			if check = strings.TrimSpace(check); expression(check) {
				lines = append(lines, "  CHECK ("+check+")")
			} else if check != "" {
				x.problem(t.name, BadCheck)
			}
		}
		for _, index := range t.detail.Indexes {
			if statement := x.index(t, index, indexed, database); statement != "" {
				indexes.WriteString(statement + "\n")
			}
		}
		body := ""
		if len(lines) > 0 {
			body = "\n" + strings.Join(lines, ",\n") + "\n"
		}
		script.WriteString("CREATE TABLE " + in.qualified(t.name) + " (" + body + ");\n\n")
		for _, statement := range t.keys {
			after.WriteString(statement + "\n")
		}
	}
	x.Tables = len(order)
	if indexes.Len() > 0 && after.Len() > 0 {
		indexes.WriteString("\n")
	}
	x.SQL = script.String() + indexes.String() + after.String()
	if x.Tables > 0 {
		x.SQL = strings.TrimRight(x.SQL, "\n") + "\n"
		x.SQL = "-- " + strconv.Itoa(x.Tables) + " tables, written for " + in.title + " from a Thunderdome diagram\n\n" + x.SQL
	}

	return x
}
