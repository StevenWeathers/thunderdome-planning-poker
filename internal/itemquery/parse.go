// Package itemquery reads the text query of a project's work items into a tree. It knows nothing of the database:
// the tree is turned into parameterized SQL elsewhere, so no part of the text ever becomes SQL.
package itemquery

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// MaxLength is the longest a query is, in characters
	MaxLength = 1000
	// MaxConditions is the most comparisons a query holds
	MaxConditions = 25
	// MaxDepth is how deep brackets and NOT may nest
	MaxDepth = 6
	// MaxValues is the most values one `in` list holds
	MaxValues = 50
	// MaxOrder is the most terms an ORDER BY holds
	MaxOrder = 3
)

// Operators of a comparison
const (
	OpEq       = "="
	OpNe       = "!="
	OpLt       = "<"
	OpLe       = "<="
	OpGt       = ">"
	OpGe       = ">="
	OpContains = "~"
	OpIn       = "in"
	OpNotIn    = "not in"
	OpEmpty    = "is empty"
	OpNotEmpty = "is not empty"
)

// Value kinds
const (
	// KindText is a word, a number or a quoted string
	KindText = "text"
	// KindRelative is a distance from today, such as -7d or +2w
	KindRelative = "relative"
	// KindFunc is a function such as me() or startOfWeek()
	KindFunc = "func"
)

// Value is what a field is compared with
type Value struct {
	Kind string
	// Text is the word or string, the unit and amount of a relative value in Amount and Unit, or the function's name
	Text   string
	Amount int
	Unit   byte
	Pos    int
}

// Node is a part of the condition: And, Or, Not or Cond
type Node interface{ node() }

// And holds when all its terms do
type And struct{ Terms []Node }

// Or holds when any of its terms does
type Or struct{ Terms []Node }

// Not holds when its term doesn't
type Not struct{ Term Node }

// Cond compares a field with values, none for the is empty operators and several for in
type Cond struct {
	Field  string
	Op     string
	Values []Value
	Pos    int
}

func (And) node()  {}
func (Or) node()   {}
func (Not) node()  {}
func (Cond) node() {}

// OrderTerm is a field to order by
type OrderTerm struct {
	Field      string
	Descending bool
	Pos        int
}

// Query is a parsed query, Where nil when it only orders
type Query struct {
	Where Node
	Order []OrderTerm
}

// Conditions counts the comparisons of the tree
func Conditions(n Node) int {
	switch n := n.(type) {
	case And:
		return sum(n.Terms)
	case Or:
		return sum(n.Terms)
	case Not:
		return Conditions(n.Term)
	case Cond:
		return 1
	}

	return 0
}

func sum(nodes []Node) int {
	total := 0
	for _, n := range nodes {
		total += Conditions(n)
	}

	return total
}

type tokenKind int

const (
	tEOF tokenKind = iota
	tWord
	tString
	tOp
	tLParen
	tRParen
	tComma
)

type token struct {
	kind tokenKind
	text string
	pos  int
}

var relativePattern = regexp.MustCompile(`^([+-])([0-9]{1,4})([dwmy])$`)

func fail(pos int, message string) error {
	return &thunderdome.ItemQueryError{Message: message, Position: pos}
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_-.:@/+", r)
}

func lex(input string) ([]token, error) {
	var tokens []token
	runes := []rune(input)
	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case r == '(':
			tokens = append(tokens, token{tLParen, "(", i})
			i++
		case r == ')':
			tokens = append(tokens, token{tRParen, ")", i})
			i++
		case r == ',':
			tokens = append(tokens, token{tComma, ",", i})
			i++
		case r == '"':
			start := i
			i++
			var sb strings.Builder
			closed := false
			for i < len(runes) {
				if runes[i] == '\\' && i+1 < len(runes) {
					sb.WriteRune(runes[i+1])
					i += 2
					continue
				}
				if runes[i] == '"' {
					closed = true
					i++
					break
				}
				sb.WriteRune(runes[i])
				i++
			}
			if !closed {
				return nil, fail(start, "Quote is never closed")
			}
			tokens = append(tokens, token{tString, sb.String(), start})
		case strings.ContainsRune("=!<>~", r):
			start := i
			op := string(r)
			i++
			if i < len(runes) && runes[i] == '=' && r != '=' && r != '~' {
				op += "="
				i++
			}
			if op == "!" {
				return nil, fail(start, "Expected != here")
			}
			tokens = append(tokens, token{tOp, op, start})
		case isWordRune(r):
			start := i
			for i < len(runes) && isWordRune(runes[i]) {
				i++
			}
			tokens = append(tokens, token{tWord, string(runes[start:i]), start})
		default:
			return nil, fail(i, "Unexpected character "+string(r))
		}
	}
	tokens = append(tokens, token{tEOF, "", len(runes)})

	return tokens, nil
}

type parser struct {
	tokens     []token
	i          int
	conditions int
}

func (p *parser) peek() token { return p.tokens[p.i] }

func (p *parser) next() token {
	t := p.tokens[p.i]
	if t.kind != tEOF {
		p.i++
	}

	return t
}

// keyword says whether the next token is this unquoted word
func (p *parser) keyword(word string) bool {
	t := p.peek()

	return t.kind == tWord && strings.EqualFold(t.text, word)
}

func (p *parser) skipKeyword(word string) bool {
	if p.keyword(word) {
		p.i++

		return true
	}

	return false
}

// Parse reads a query. Failures are *thunderdome.ItemQueryError.
func Parse(input string) (*Query, error) {
	if utf8.RuneCountInString(input) > MaxLength {
		return nil, fail(MaxLength, "Query is too long")
	}
	if !utf8.ValidString(input) {
		return nil, fail(0, "Query isn't valid text")
	}
	tokens, err := lex(input)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	q := &Query{}
	if !p.keyword("order") && p.peek().kind != tEOF {
		if q.Where, err = p.parseOr(0); err != nil {
			return nil, err
		}
	}
	if p.skipKeyword("order") {
		if !p.skipKeyword("by") {
			return nil, fail(p.peek().pos, "Expected BY after ORDER")
		}
		if q.Order, err = p.parseOrder(); err != nil {
			return nil, err
		}
	}
	if t := p.peek(); t.kind != tEOF {
		return nil, fail(t.pos, "Unexpected "+describe(t))
	}

	return q, nil
}

func describe(t token) string {
	if t.kind == tEOF {
		return "end of the query"
	}

	return `"` + t.text + `"`
}

func (p *parser) parseOrder() ([]OrderTerm, error) {
	var terms []OrderTerm
	for {
		t := p.next()
		if t.kind != tWord && t.kind != tString {
			return nil, fail(t.pos, "Expected a field to order by")
		}
		term := OrderTerm{Field: t.text, Pos: t.pos}
		if p.skipKeyword("desc") {
			term.Descending = true
		} else {
			p.skipKeyword("asc")
		}
		terms = append(terms, term)
		if len(terms) > MaxOrder {
			return nil, fail(t.pos, "ORDER BY has too many fields")
		}
		if p.peek().kind != tComma {
			return terms, nil
		}
		p.next()
	}
}

func (p *parser) parseOr(depth int) (Node, error) {
	first, err := p.parseAnd(depth)
	if err != nil {
		return nil, err
	}
	terms := []Node{first}
	for p.skipKeyword("or") {
		term, err := p.parseAnd(depth)
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
	}
	if len(terms) == 1 {
		return first, nil
	}

	return Or{terms}, nil
}

func (p *parser) parseAnd(depth int) (Node, error) {
	first, err := p.parseNot(depth)
	if err != nil {
		return nil, err
	}
	terms := []Node{first}
	for p.skipKeyword("and") {
		term, err := p.parseNot(depth)
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
	}
	if len(terms) == 1 {
		return first, nil
	}

	return And{terms}, nil
}

func (p *parser) parseNot(depth int) (Node, error) {
	if p.keyword("not") {
		pos := p.next().pos
		if depth+1 > MaxDepth {
			return nil, fail(pos, "Query nests too deeply")
		}
		term, err := p.parseNot(depth + 1)
		if err != nil {
			return nil, err
		}

		return Not{term}, nil
	}

	return p.parsePrimary(depth)
}

func (p *parser) parsePrimary(depth int) (Node, error) {
	t := p.peek()
	if t.kind == tLParen {
		p.next()
		if depth+1 > MaxDepth {
			return nil, fail(t.pos, "Query nests too deeply")
		}
		inner, err := p.parseOr(depth + 1)
		if err != nil {
			return nil, err
		}
		if c := p.next(); c.kind != tRParen {
			return nil, fail(c.pos, "Expected ) here")
		}

		return inner, nil
	}
	if t.kind != tWord && t.kind != tString {
		return nil, fail(t.pos, "Expected a field name, found "+describe(t))
	}
	p.next()
	cond := Cond{Field: t.text, Pos: t.pos}
	p.conditions++
	if p.conditions > MaxConditions {
		return nil, fail(t.pos, "Query has too many conditions")
	}

	op := p.next()
	switch {
	case op.kind == tOp:
		cond.Op = op.text
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		cond.Values = []Value{value}
	case op.kind == tWord && strings.EqualFold(op.text, "in"):
		cond.Op = OpIn
	case op.kind == tWord && strings.EqualFold(op.text, "not"):
		if !p.skipKeyword("in") {
			return nil, fail(p.peek().pos, "Expected IN after NOT")
		}
		cond.Op = OpNotIn
	case op.kind == tWord && strings.EqualFold(op.text, "is"):
		cond.Op = OpEmpty
		if p.skipKeyword("not") {
			cond.Op = OpNotEmpty
		}
		if !p.skipKeyword("empty") {
			return nil, fail(p.peek().pos, "Expected EMPTY after IS")
		}

		return cond, nil
	default:
		return nil, fail(op.pos, "Expected an operator after "+t.text+", found "+describe(op))
	}

	if cond.Op == OpIn || cond.Op == OpNotIn {
		if open := p.next(); open.kind != tLParen {
			return nil, fail(open.pos, "Expected ( to start the list")
		}
		for {
			value, err := p.parseValue()
			if err != nil {
				return nil, err
			}
			cond.Values = append(cond.Values, value)
			if len(cond.Values) > MaxValues {
				return nil, fail(value.Pos, "List has too many values")
			}
			sep := p.next()
			if sep.kind == tRParen {
				break
			}
			if sep.kind != tComma {
				return nil, fail(sep.pos, "Expected , or ) here")
			}
		}
	}

	return cond, nil
}

func (p *parser) parseValue() (Value, error) {
	t := p.next()
	switch t.kind {
	case tString:
		return Value{Kind: KindText, Text: t.text, Pos: t.pos}, nil
	case tWord:
		if p.peek().kind == tLParen {
			p.next()
			if c := p.next(); c.kind != tRParen {
				return Value{}, fail(c.pos, "Functions take no arguments")
			}

			return Value{Kind: KindFunc, Text: t.text, Pos: t.pos}, nil
		}
		if m := relativePattern.FindStringSubmatch(t.text); m != nil {
			amount := 0
			for _, d := range m[2] {
				amount = amount*10 + int(d-'0')
			}
			if m[1] == "-" {
				amount = -amount
			}

			return Value{Kind: KindRelative, Text: t.text, Amount: amount, Unit: m[3][0], Pos: t.pos}, nil
		}

		return Value{Kind: KindText, Text: t.text, Pos: t.pos}, nil
	}

	return Value{}, fail(t.pos, "Expected a value, found "+describe(t))
}
