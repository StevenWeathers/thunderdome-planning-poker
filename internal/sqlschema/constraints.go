package sqlschema

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Defaults and checks are SQL that anyone who edits the diagram wrote, and that someone else may run. expression
// reports whether text stays one expression where it is put: nothing in it can end the statement, start another part of
// it or comment out what follows.
func expression(text string) bool {
	if text == "" {
		return false
	}
	var quote rune
	var last rune
	depth := 0
	for _, r := range text {
		switch {
		// databases disagree about what a backslash does in a string
		case r == '\\' || unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r':
			return false
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"' || r == '`':
			quote = r
		case r == ';' || r == '$' || r == '#' || r == '-' && last == '-' || r == '*' && last == '/':
			return false
		case r == '(':
			depth++
		case r == ')':
			if depth--; depth < 0 {
				return false
			}
		case r == ',' && depth == 0:
			return false
		}
		last = r
	}

	return quote == 0 && depth == 0
}

var (
	// what MySQL takes as a default without parentheses
	mysqlLiteral = regexp.MustCompile(`(?i)^(-?\d+(\.\d+)?|'[^']*'|true|false|null)$`)
	nowPattern   = regexp.MustCompile(`(?i)^(now\(\)|current_timestamp(\(\d\))?)$`)
	precision    = regexp.MustCompile(`^(?:timestamp|datetime)\((\d)\)`)
)

// defaultValue writes a default for the database, giving whether it can be
func defaultValue(value string, kind string, database string) (string, bool) {
	if !expression(value) {
		return "", false
	}
	if database != MySQL {
		return value, true
	}
	switch {
	case mysqlLiteral.MatchString(value):
		return value, true
	// its precision has to be the column's
	case nowPattern.MatchString(value):
		if m := precision.FindStringSubmatch(strings.ToLower(kind)); m != nil {
			return "CURRENT_TIMESTAMP(" + m[1] + ")", true
		}
		return "CURRENT_TIMESTAMP", true
	case strings.EqualFold(value, "gen_random_uuid()"):
		return "(uuid())", true
	}

	return "(" + value + ")", true
}

var keyActions = map[string]string{
	"cascade": "CASCADE", "restrict": "RESTRICT", "setNull": "SET NULL", "setDefault": "SET DEFAULT",
}

// actions are the ON DELETE and ON UPDATE of a key
func (x *Exported) actions(subject string, columns []*drawnColumn, key thunderdome.DiagramKey, database string) string {
	clauses := ""
	for _, each := range [][2]string{{" ON DELETE ", key.OnDelete}, {" ON UPDATE ", key.OnUpdate}} {
		action := keyActions[each[1]]
		if action == "" {
			continue
		}
		impossible := database == MySQL && each[1] == "setDefault"
		if each[1] == "setNull" {
			for _, c := range columns {
				impossible = impossible || c.notNull || c.primary
			}
		}
		if impossible {
			x.problem(subject, BadAction)
			continue
		}
		clauses += each[0] + action
	}

	return clauses
}

// index writes the statement making an index of a table, empty when it can't be
func (x *Exported) index(t *drawnTable, index thunderdome.DiagramIndex, taken map[string]bool, database string) string {
	var names []string
	for _, name := range index.Columns {
		c := t.column(strings.TrimSpace(name))
		if c == nil {
			x.problem(t.name+" ("+strings.Join(index.Columns, ", ")+")", BadIndex)
			return ""
		}
		names = append(names, c.name)
	}
	if len(names) == 0 {
		x.problem(t.name, BadIndex)
		return ""
	}
	if !x.keyable(t, names) {
		return ""
	}
	_, table, qualified := strings.Cut(t.name, ".")
	if !qualified {
		table = t.name
	}
	// PostgreSQL cuts names at 63 characters and MySQL takes 64
	base := []rune(table + "_" + strings.Join(names, "_") + "_idx")
	base = base[:min(len(base), 60)]
	name := string(base)
	for i := 2; taken[strings.ToLower(name)]; i++ {
		name = string(base) + strconv.Itoa(i)
	}
	taken[strings.ToLower(name)] = true
	unique := ""
	if index.Unique {
		unique = "UNIQUE "
	}

	return "CREATE " + unique + "INDEX " + x.dialect.quote(name) + " ON " + x.dialect.qualified(t.name) + " (" +
		x.dialect.list(names) + ");"
}
