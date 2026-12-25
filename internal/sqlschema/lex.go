package sqlschema

import (
	"slices"
	"strings"
)

type kind int

const (
	word kind = iota
	// quoted is a name in quotes, backticks or brackets
	quoted
	literal
	punct
)

type token struct {
	kind kind
	text string
	// from and to are where it is in the script
	from, to int
}

// is reports whether the token is the keyword or mark, whatever its case
func (t token) is(text string) bool {
	return (t.kind == word || t.kind == punct) && strings.EqualFold(t.text, text)
}

// statements splits a script into its statements' tokens. It reads what PostgreSQL, MySQL and SQL Server scripts write
// between them: semicolons, GO on its own line, DELIMITER, COPY data and psql's commands.
func statements(script string) [][]token {
	var (
		all     [][]token
		current []token
		depth   int
		end     = ";"
		i       int
	)
	// only MySQL escapes quotes in strings with a backslash, and only it quotes names with backticks
	backslash := strings.Contains(script, "`")
	finish := func() {
		if len(current) > 0 {
			all = append(all, current)
		}
		current, depth = nil, 0
	}
	start := 0
	add := func(k kind, text string) {
		current = append(current, token{kind: k, text: text, from: start, to: i})
	}
	line := func() string {
		rest := script[i:]
		if at := strings.IndexByte(rest, '\n'); at >= 0 {
			return rest[:at]
		}

		return rest
	}
	// quote reads up to the closing mark, a doubled one standing for itself
	quote := func(closing byte, escapes bool) string {
		var b strings.Builder
		for i++; i < len(script); i++ {
			c := script[i]
			if escapes && c == '\\' && i+1 < len(script) {
				i++
				b.WriteByte(script[i])
				continue
			}
			if c == closing {
				if i+1 < len(script) && script[i+1] == closing {
					i++
					b.WriteByte(c)
					continue
				}
				i++
				break
			}
			b.WriteByte(c)
		}

		return b.String()
	}
	startsLine := func() bool {
		at := strings.LastIndexByte(script[:i], '\n')

		return strings.TrimSpace(script[at+1:i]) == ""
	}

	for i < len(script) {
		c := script[i]
		start = i
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case strings.HasPrefix(script[i:], "--") || c == '#' && (startsLine() || i+1 < len(script) && script[i+1] == ' '):
			i += len(line())
		case strings.HasPrefix(script[i:], "/*"):
			at := strings.Index(script[i+2:], "*/")
			if at < 0 {
				i = len(script)
			} else {
				i += at + 4
			}
		case c == '\\' && startsLine():
			i += len(line())
		case end != ";" && strings.HasPrefix(script[i:], end):
			i += len(end)
			finish()
		case c == '\'':
			// read first, so that where it ends is known
			text := quote('\'', backslash)
			add(literal, text)
		case c == '"':
			text := quote('"', false)
			add(quoted, text)
		case c == '`':
			text := quote('`', false)
			add(quoted, text)
		case c == '[' && !arrayBrackets(script, i):
			text := quote(']', false)
			add(quoted, text)
		case c == '$' && dollarTag(script[i:]) != "":
			tag := dollarTag(script[i:])
			at := strings.Index(script[i+len(tag):], tag)
			if at < 0 {
				i = len(script)
			} else {
				i += at + 2*len(tag)
			}
			add(literal, "")
		case isWord(c):
			for i < len(script) && isWord(script[i]) {
				i++
			}
			text := script[start:i]
			at := strings.LastIndexByte(script[:start], '\n')
			first := strings.TrimSpace(script[at+1:start]) == ""
			alone := first && strings.TrimSpace(strings.TrimSuffix(line(), ";")) == ""
			switch {
			case alone && strings.EqualFold(text, "GO"):
				finish()
				continue
			case first && strings.EqualFold(text, "DELIMITER"):
				if fields := strings.Fields(line()); len(fields) > 0 {
					end = fields[0]
				}
				i += len(line())
				finish()
				continue
			// some scripts end statements with nothing at all
			case first && depth == 0 && len(current) > 0 && startsStatement(text, line()):
				finish()
			}
			add(word, text)
		default:
			i++
			switch c {
			case '(':
				depth++
			case ')':
				depth--
			case ';':
				if end == ";" {
					// COPY's rows follow it, up to a line with \.
					if len(current) > 0 && current[0].is("COPY") {
						if at := strings.Index(script[i:], "\n\\."); at >= 0 {
							i += at + 3
						}
					}
					finish()
				}
				continue
			}
			add(punct, string(c))
		}
	}
	finish()

	return all
}

func isWord(c byte) bool {
	return c == '_' || c == '#' || c == '@' || c == '$' || c >= 0x80 || c >= '0' && c <= '9' ||
		c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// arrayBrackets tells a type's text[] or integer[3] from a name SQL Server writes in brackets
func arrayBrackets(script string, at int) bool {
	if at == 0 || !isWord(script[at-1]) && script[at-1] != ']' {
		return false
	}
	rest := strings.TrimLeft(script[at+1:], "0123456789")

	return strings.HasPrefix(rest, "]")
}

// dollarTag gives the $$ or $tag$ a PostgreSQL function body starts with
func dollarTag(text string) string {
	for i := 1; i < len(text); i++ {
		if text[i] == '$' {
			return text[:i+1]
		}
		if !isWord(text[i]) || i == 1 && text[i] >= '0' && text[i] <= '9' {
			break
		}
	}

	return ""
}

// startsStatement reports whether a word and what follows it on its line begin a statement of their own
func startsStatement(first string, rest string) bool {
	if !strings.EqualFold(first, "CREATE") && !strings.EqualFold(first, "ALTER") {
		return false
	}
	fields := strings.Fields(strings.ToUpper(rest))

	return len(fields) > 0 && slices.Contains([]string{"TABLE", "VIEW", "INDEX", "UNIQUE", "PROCEDURE"}, fields[0])
}
