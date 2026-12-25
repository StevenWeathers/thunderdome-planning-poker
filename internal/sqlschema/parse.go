// Package sqlschema reads the tables of a PostgreSQL, MySQL or SQL Server script, and describes them as a diagram.
// It reads CREATE TABLE and the keys added after, and says what it left. The script is never kept.
package sqlschema

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The reasons something of a script was left out
const (
	// Unsupported is a kind of statement that says nothing about tables' columns and keys
	Unsupported = "unsupported"
	// Unreadable is one about tables that couldn't be understood
	Unreadable = "unreadable"
	// UnknownTable is a foreign key to a table the script doesn't make
	UnknownTable = "unknown_table"
	// Truncated is a table with more columns than a label holds
	Truncated = "truncated"
)

// Skipped is something of the script that isn't in the result
type Skipped struct {
	Statement string `json:"statement"`
	Reason    string `json:"reason"`
	Count     int    `json:"count"`
}

// Column is one column of a table
type Column struct {
	Name    string
	Type    string
	NotNull bool
	// Default is its default value as written
	Default string
}

// ForeignKey is columns of a table pointing at another's
type ForeignKey struct {
	Columns []string
	// Table is the referenced table as written, with its schema when given
	Table string
	// References are the referenced columns, none when the script leaves them to the primary key
	References []string
	// OnDelete and OnUpdate are as a diagram's keys have them
	OnDelete, OnUpdate string
}

// Table is one table of the script
type Table struct {
	// elsewhere marks a table the script only refers to, which a drawing being added to has
	elsewhere bool
	// Name has the schema unless it is the usual one
	Name        string
	Columns     []Column
	PrimaryKey  []string
	Uniques     [][]string
	ForeignKeys []ForeignKey
	Checks      []string
	Indexes     []thunderdome.DiagramIndex
}

// Schema is what was read of a script
type Schema struct {
	Tables  []*Table
	Skipped []Skipped
	// script is what the tokens being read are of
	script string
}

func (s *Schema) skip(statement string, reason string) {
	for i := range s.Skipped {
		if s.Skipped[i].Statement == statement && s.Skipped[i].Reason == reason {
			s.Skipped[i].Count++
			return
		}
	}
	s.Skipped = append(s.Skipped, Skipped{Statement: statement, Reason: reason, Count: 1})
}

// Table finds a table by name, one written without its schema matching when only one has it
func (s *Schema) Table(name string) *Table {
	var found []*Table
	for _, t := range s.Tables {
		if strings.EqualFold(t.Name, name) {
			return t
		}
		_, bare, qualified := strings.Cut(t.Name, ".")
		if qualified && !strings.Contains(name, ".") && strings.EqualFold(bare, name) {
			found = append(found, t)
		}
	}
	if len(found) == 1 {
		return found[0]
	}

	return nil
}

type cursor struct {
	tokens []token
	at     int
}

func (c *cursor) peek(ahead int) token {
	if c.at+ahead < len(c.tokens) {
		return c.tokens[c.at+ahead]
	}

	return token{kind: punct}
}

func (c *cursor) done() bool { return c.at >= len(c.tokens) }

func (c *cursor) next() token {
	t := c.peek(0)
	c.at++

	return t
}

// take moves past the words when they come next
func (c *cursor) take(words ...string) bool {
	for i, w := range words {
		if !c.peek(i).is(w) {
			return false
		}
	}
	c.at += len(words)

	return true
}

// name reads a table's name, with its schema unless that is the usual one
func (c *cursor) name() string {
	parts := []string{}
	for !c.done() && (c.peek(0).kind == word || c.peek(0).kind == quoted) {
		parts = append(parts, c.next().text)
		if !c.take(".") {
			break
		}
	}
	// a database before the schema isn't kept
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	if len(parts) == 2 && (strings.EqualFold(parts[0], "public") || strings.EqualFold(parts[0], "dbo")) {
		parts = parts[1:]
	}

	return strings.Join(parts, ".")
}

// group reads what is in the parentheses that come next, split at its commas
func (c *cursor) group() ([][]token, bool) {
	if !c.take("(") {
		return nil, false
	}
	var parts [][]token
	var part []token
	depth := 0
	for !c.done() {
		t := c.next()
		switch {
		case t.is("("):
			depth++
		case t.is(")") && depth == 0:
			return append(parts, part), true
		case t.is(")"):
			depth--
		case t.is(",") && depth == 0:
			parts = append(parts, part)
			part = nil
			continue
		}
		part = append(part, t)
	}

	return nil, false
}

// columnList reads (a, b DESC, c(10))
func (c *cursor) columnList() []string {
	parts, ok := c.group()
	if !ok {
		return nil
	}
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		if len(part) == 0 || (part[0].kind != word && part[0].kind != quoted) {
			return nil
		}
		names = append(names, part[0].text)
	}

	return names
}

// Parse reads a script
func Parse(script string) *Schema {
	script = strings.TrimPrefix(script, "\ufeff")
	s := &Schema{Tables: []*Table{}, Skipped: []Skipped{}, script: script}
	for _, tokens := range statements(script) {
		c := &cursor{tokens: tokens}
		// a script made to be run again guards each table with IF, or BEGIN
		if c.peek(0).is("IF") || c.peek(0).is("BEGIN") {
			for i := range tokens {
				if i+1 < len(tokens) && tokens[i].is("CREATE") && tokens[i+1].is("TABLE") {
					c.at = i
					break
				}
			}
		}
		switch {
		case c.take("CREATE"):
			s.create(c)
		case c.take("ALTER", "TABLE"):
			s.alter(c)
		default:
			s.skip(label(tokens), Unsupported)
		}
	}

	return s
}

// label names a kind of statement by its first words, never by what it holds
func label(tokens []token) string {
	first := strings.ToUpper(tokens[0].text)
	if tokens[0].kind != word {
		return "?"
	}
	second := ""
	if len(tokens) > 1 && tokens[1].kind == word {
		second = strings.ToUpper(tokens[1].text)
	}
	switch first {
	case "INSERT", "DROP", "CREATE", "ALTER", "COMMENT", "LOCK", "DELETE":
		return strings.TrimSpace(first + " " + second)
	}

	return first
}

func (s *Schema) create(c *cursor) {
	c.take("OR", "REPLACE")
	c.take("OR", "ALTER")
	if c.take("UNIQUE") {
		s.uniqueIndex(c)
		return
	}
	if c.take("INDEX") {
		s.index(c)
		return
	}
	for c.take("GLOBAL") || c.take("LOCAL") || c.take("UNLOGGED") || c.take("FOREIGN") {
	}
	temporary := c.take("TEMP") || c.take("TEMPORARY")
	if !c.take("TABLE") {
		s.skip(label(c.tokens), Unsupported)
		return
	}
	c.take("IF", "NOT", "EXISTS")
	name := c.name()
	if temporary || name == "" || strings.HasPrefix(name, "#") || strings.HasPrefix(name, "@") {
		s.skip("CREATE TEMPORARY TABLE", Unsupported)
		return
	}
	parts, ok := c.group()
	if !ok || s.Table(name) != nil && strings.EqualFold(s.Table(name).Name, name) {
		s.skip("CREATE TABLE "+name, Unreadable)
		return
	}
	table := &Table{Name: name}
	for _, part := range parts {
		if len(part) > 0 {
			s.element(table, &cursor{tokens: part})
		}
	}
	if len(table.Columns) == 0 {
		s.skip("CREATE TABLE "+name, Unreadable)
		return
	}
	s.Tables = append(s.Tables, table)
}

// uniqueIndex reads CREATE UNIQUE INDEX, which makes a reference through its columns one to one
func (s *Schema) uniqueIndex(c *cursor) {
	for !c.done() && !c.take("ON") {
		c.next()
	}
	c.take("ONLY")
	table := s.Table(c.name())
	if c.take("USING") {
		c.next()
	}
	columns := c.columnList()
	// one on only some of the rows promises nothing about the rest
	if table == nil || columns == nil || slices.ContainsFunc(c.tokens[c.at:], func(t token) bool { return t.is("WHERE") }) {
		s.skip("CREATE UNIQUE INDEX", Unsupported)
		return
	}
	table.Uniques = append(table.Uniques, columns)
}

// index reads CREATE INDEX of plain columns, those of expressions or only some rows being left
func (s *Schema) index(c *cursor) {
	for !c.done() && !c.take("ON") {
		c.next()
	}
	c.take("ONLY")
	table := s.Table(c.name())
	if c.take("USING") {
		c.next()
	}
	columns := plainColumns(c)
	if table == nil || columns == nil || slices.ContainsFunc(c.tokens[c.at:], func(t token) bool { return t.is("WHERE") }) {
		s.skip("CREATE INDEX", Unsupported)
		return
	}
	table.Indexes = append(table.Indexes, thunderdome.DiagramIndex{Columns: columns})
}

// plainColumns is a column list with nothing made of the columns
func plainColumns(c *cursor) []string {
	at := c.at
	parts, ok := c.group()
	if !ok {
		return nil
	}
	for _, part := range parts {
		// a length after a name, as MySQL indexes a part of it, is not an expression
		if len(part) > 2 && part[1].is("(") && part[2].kind == word && (part[2].text[0] < '0' || part[2].text[0] > '9') {
			return nil
		}
		if len(part) > 0 && len(part) > 1 && part[1].is(".") {
			return nil
		}
	}
	c.at = at

	return c.columnList()
}

// text is the script from one token to another, both included
func (s *Schema) text(from token, to token) string { return s.script[from.from:to.to] }

// check reads the parentheses of a CHECK
func (s *Schema) check(table *Table, c *cursor) {
	if !c.peek(0).is("(") {
		return
	}
	open, depth := c.peek(0), 0
	for !c.done() {
		t := c.next()
		if t.is("(") {
			depth++
		} else if t.is(")") {
			if depth--; depth == 0 {
				inside := strings.TrimSpace(s.script[open.to:t.from])
				if inside != "" && utf8.RuneCountInString(inside) <= thunderdome.DiagramExpressionMaxLength {
					table.Checks = append(table.Checks, inside)
				} else {
					s.skip("TABLE "+table.Name+" CHECK", Unsupported)
				}
				return
			}
		}
	}
}

// defaulted reads the value after DEFAULT, up to the next of a column's constraints
func (s *Schema) defaulted(table *Table, column *Column, c *cursor) {
	if c.done() {
		return
	}
	first := c.next()
	last, depth := first, 0
	if first.is("(") {
		depth = 1
	}
	for !c.done() {
		t := c.peek(0)
		if depth == 0 && t.kind == word && slices.ContainsFunc(constraintWords, t.is) {
			break
		}
		if t.is("(") {
			depth++
		} else if t.is(")") {
			depth--
		}
		last = c.next()
	}
	value := s.text(first, last)
	switch {
	case strings.EqualFold(value, "NULL"):
	// a sequence the script makes elsewhere wouldn't be there
	case strings.HasPrefix(strings.ToLower(value), "nextval"),
		utf8.RuneCountInString(value) > thunderdome.DiagramExpressionMaxLength:
		s.skip("TABLE "+table.Name+" DEFAULT", Unsupported)
	default:
		column.Default = value
	}
}

// actions reads ON DELETE and ON UPDATE after what a key refers to
func actions(c *cursor, key *ForeignKey) {
	for c.peek(0).is("ON") && (c.peek(1).is("DELETE") || c.peek(1).is("UPDATE")) {
		c.next()
		into := &key.OnDelete
		if c.next().is("UPDATE") {
			into = &key.OnUpdate
		}
		switch {
		case c.take("CASCADE"):
			*into = "cascade"
		case c.take("RESTRICT"):
			*into = "restrict"
		case c.take("SET", "NULL"):
			*into = "setNull"
		case c.take("SET", "DEFAULT"):
			*into = "setDefault"
		default:
			c.take("NO", "ACTION")
		}
	}
}

func (s *Schema) alter(c *cursor) {
	c.take("IF", "EXISTS")
	c.take("ONLY")
	name := c.name()
	table := s.Table(name)
	c.take("WITH", "CHECK")
	c.take("WITH", "NOCHECK")
	if !c.take("ADD") {
		s.skip("ALTER TABLE", Unsupported)
		return
	}
	if table == nil {
		s.skip("ALTER TABLE "+name, Unreadable)
		return
	}
	// several can be added at once, each after its own ADD or not
	var part []token
	depth := 0
	add := func() {
		p := &cursor{tokens: part}
		p.take("ADD")
		p.take("COLUMN")
		p.take("IF", "NOT", "EXISTS")
		if !p.done() {
			s.element(table, p)
		}
		part = nil
	}
	for !c.done() {
		t := c.next()
		if t.is("(") {
			depth++
		} else if t.is(")") {
			depth--
		} else if t.is(",") && depth == 0 {
			add()
			continue
		}
		part = append(part, t)
	}
	add()
}

// element reads one entry between a table's parentheses, or one added to it
func (s *Schema) element(table *Table, c *cursor) {
	if c.take("CONSTRAINT") {
		if !c.peek(0).is("PRIMARY") && !c.peek(0).is("UNIQUE") && !c.peek(0).is("FOREIGN") && !c.peek(0).is("CHECK") &&
			!c.peek(0).is("DEFAULT") && !c.peek(0).is("EXCLUDE") {
			c.next()
		}
	}
	unreadable := func() { s.skip("TABLE "+table.Name, Unreadable) }
	// the words of an index's options and name, up to its columns
	toColumns := func() {
		for !c.done() && !c.peek(0).is("(") {
			c.next()
		}
	}
	switch {
	case c.take("PRIMARY", "KEY"):
		toColumns()
		if columns := c.columnList(); columns != nil {
			table.PrimaryKey = columns
		} else {
			unreadable()
		}
	case c.peek(0).is("UNIQUE"):
		c.next()
		toColumns()
		if columns := c.columnList(); columns != nil {
			table.Uniques = append(table.Uniques, columns)
		} else {
			unreadable()
		}
	case c.take("FOREIGN", "KEY"):
		toColumns()
		columns := c.columnList()
		if columns == nil || !c.take("REFERENCES") {
			unreadable()
			return
		}
		key := ForeignKey{Columns: columns, Table: c.name()}
		key.References = c.columnList()
		actions(c, &key)
		table.ForeignKeys = append(table.ForeignKeys, key)
	case c.take("CHECK"):
		s.check(table, c)
	case isIndex(c):
		if c.take("KEY") || c.take("INDEX") {
			toColumns()
			if columns := plainColumns(c); columns != nil {
				table.Indexes = append(table.Indexes, thunderdome.DiagramIndex{Columns: columns})
			}
		}
	case c.peek(0).is("EXCLUDE") || c.peek(0).is("LIKE") || c.peek(0).is("DEFAULT") || c.peek(0).is("PERIOD"):
	default:
		s.column(table, c)
	}
}

// isIndex tells MySQL's KEY name (column) from a column called key
func isIndex(c *cursor) bool {
	at := 0
	if c.peek(0).is("FULLTEXT") || c.peek(0).is("SPATIAL") {
		return true
	}
	if !c.peek(0).is("KEY") && !c.peek(0).is("INDEX") {
		return false
	}
	at++
	if !c.peek(at).is("(") {
		at++
	}
	// a type's parentheses hold numbers
	inside := c.peek(at + 1)

	return c.peek(at).is("(") && (inside.kind == quoted || inside.kind == word && (inside.text[0] < '0' || inside.text[0] > '9'))
}

// the words that end a column's type
var constraintWords = []string{
	"NOT", "NULL", "PRIMARY", "UNIQUE", "REFERENCES", "DEFAULT", "CHECK", "CONSTRAINT", "COLLATE", "IDENTITY",
	"AUTO_INCREMENT", "GENERATED", "COMMENT", "ON", "AS", "SPARSE", "ROWGUIDCOL", "KEY",
}

func (s *Schema) column(table *Table, c *cursor) {
	first := c.next()
	if first.kind != word && first.kind != quoted {
		s.skip("TABLE "+table.Name, Unreadable)
		return
	}
	column := Column{Name: first.text}
	var kind strings.Builder
	for !c.done() {
		t := c.peek(0)
		if t.kind == word && slices.ContainsFunc(constraintWords, t.is) || t.is("CHARACTER") && c.peek(1).is("SET") {
			break
		}
		c.next()
		text := t.text
		// a schema before a type adds nothing
		if c.peek(0).is(".") {
			c.next()
			continue
		}
		switch {
		case t.kind == literal:
			text = "'" + text + "'"
		case t.is("[") || t.is("]") || t.is("(") || t.is(")") || t.is(","):
		case kind.Len() > 0 && !strings.HasSuffix(kind.String(), "(") && !strings.HasSuffix(kind.String(), "[") &&
			!strings.HasSuffix(kind.String(), ","):
			text = " " + text
		}
		kind.WriteString(text)
	}
	column.Type = kind.String()

	depth := 0
	for !c.done() {
		t := c.next()
		switch {
		case t.is("("):
			depth++
		case t.is(")"):
			depth--
		case depth > 0:
		case t.is("DEFAULT"):
			s.defaulted(table, &column, c)
		case t.is("CHECK"):
			s.check(table, c)
		case t.is("NOT") && c.take("NULL"):
			column.NotNull = true
		case t.is("PRIMARY") && c.take("KEY"):
			table.PrimaryKey = []string{column.Name}
		case t.is("UNIQUE"):
			table.Uniques = append(table.Uniques, []string{column.Name})
		case t.is("REFERENCES"):
			key := ForeignKey{Columns: []string{column.Name}, Table: c.name()}
			key.References = c.columnList()
			actions(c, &key)
			table.ForeignKeys = append(table.ForeignKeys, key)
		}
	}
	table.Columns = append(table.Columns, column)
}
