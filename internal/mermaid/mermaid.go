// Package mermaid reads Mermaid flowcharts and entity relationship, class and state diagrams, and describes them as
// diagrams. It reads what has a shape or connector to stand for it, and says which lines it left. The text is never
// kept.
package mermaid

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The reasons a line was left out
const (
	// Unreadable is a line that couldn't be understood
	Unreadable = "unreadable"
	// Styling is colors, classes and links of a click, which aren't carried over
	Styling = "styling"
	// SelfLink is a connector from a shape to itself, which can't be drawn
	SelfLink = "self_link"
	// Comment is a note on an attribute, which a table has no room for
	Comment = "comment"
	// Truncated is text longer than a shape or connector holds
	Truncated = "truncated"
)

// Skipped is a line that isn't, or isn't all, in the result
type Skipped struct {
	// Line is its number, from 1
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

// MaxBytes is the largest text read, far more than the shapes a diagram holds take
const MaxBytes = 200_000

var (
	// ErrType is returned for text that is none of the types of diagram read
	ErrType = errors.New("MERMAID_UNSUPPORTED_TYPE")
	// ErrTooLarge is returned for text of more shapes or connectors than a diagram holds, or of too many bytes
	ErrTooLarge = errors.New("MERMAID_TOO_LARGE")
)

// statement is a line, or a part of one that a semicolon ends
type statement struct {
	text string
	line int
}

type reader struct {
	spec    thunderdome.DiagramSpec
	skipped []Skipped
	// ids are the shapes by what the text calls them
	ids map[string]int
	// regions are how many times a composite state has been split, by its ID
	regions map[string]int
}

func (r *reader) skip(line int, reason string) {
	s := Skipped{Line: line, Reason: reason}
	if len(r.skipped) == 0 || r.skipped[len(r.skipped)-1] != s {
		r.skipped = append(r.skipped, s)
	}
}

// nextID is what the next shape added is called
func (r *reader) nextID() string { return fmt.Sprintf("m%d", len(r.spec.Nodes)+1) }

// full is whether there is more than a diagram holds, so that there is no point going on
func (r *reader) full() bool {
	return len(r.spec.Edges) > thunderdome.DiagramMaxEdges || len(r.spec.Nodes) > thunderdome.DiagramMaxNodes
}

// node gives the shape the text calls name, adding it as the type when there is none yet
func (r *reader) node(name string, kind string, text string) *thunderdome.DiagramSpecNode {
	at, ok := r.ids[name]
	if !ok {
		at = len(r.spec.Nodes)
		r.ids[name] = at
		r.spec.Nodes = append(r.spec.Nodes, thunderdome.DiagramSpecNode{
			ID: r.nextID(), Type: kind, Text: text,
		})
	}

	return &r.spec.Nodes[at]
}

// within puts a group or lane inside the parent, unless it is in one already or holds the parent
func (r *reader) within(node *thunderdome.DiagramSpecNode, parent string) {
	if node.Parent != "" {
		return
	}
	for id := parent; id != ""; {
		if id == node.ID {
			return
		}
		above := ""
		for _, n := range r.spec.Nodes {
			if n.ID == id {
				above = n.Parent
			}
		}
		id = above
	}
	node.Parent = parent
}

// fit cuts text to what a shape or connector holds, saying that it did
func (r *reader) fit(line int, text string) string {
	runes := []rune(text)
	if len(runes) <= thunderdome.DiagramTextMaxLength {
		return text
	}
	r.skip(line, Truncated)

	return string(runes[:thunderdome.DiagramTextMaxLength])
}

var breaks = strings.NewReplacer("<br/>", "\n", "<br />", "\n", "<br>", "\n", "#quot;", `"`)

// label is text as written in brackets or bars, without its quotes and markup for lines
func label(text string) string {
	text = strings.TrimSpace(text)
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		text = strings.Trim(text[1:len(text)-1], "`")
	}

	return strings.TrimSpace(breaks.Replace(text))
}

// statements splits the text at its lines, and at semicolons outside quotes, leaving out comments and front matter
func statements(text string, semicolons bool) []statement {
	var out []statement
	front := false
	for i, line := range strings.Split(strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "---" && (front || len(out) == 0):
			front = !front
			continue
		case front || line == "" || strings.HasPrefix(line, "%%"):
			continue
		}
		quoted, depth, from := false, 0, 0
		for at, c := range line {
			switch {
			case c == '"':
				quoted = !quoted
			case quoted:
			case c == '[' || c == '(' || c == '{':
				depth++
			case c == ']' || c == ')' || c == '}':
				depth--
			case c == ';' && semicolons && depth <= 0:
				if part := strings.TrimSpace(line[from:at]); part != "" {
					out = append(out, statement{part, i + 1})
				}
				from = at + 1
			}
		}
		if part := strings.TrimSpace(line[from:]); part != "" {
			out = append(out, statement{part, i + 1})
		}
	}

	return out
}

// Parse reads a diagram, saying what of it was left out
func Parse(text string) (thunderdome.DiagramSpec, []Skipped, error) {
	r := &reader{
		spec:    thunderdome.DiagramSpec{Nodes: []thunderdome.DiagramSpecNode{}, Edges: []thunderdome.DiagramSpecEdge{}},
		skipped: []Skipped{},
		ids:     make(map[string]int),
		regions: make(map[string]int),
	}
	if len(text) > MaxBytes {
		return r.spec, r.skipped, ErrTooLarge
	}
	// text copied from a wiki page or a README may still be fenced
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > 1 && strings.HasPrefix(lines[0], "```") {
		lines[0] = ""
		if strings.TrimSpace(lines[len(lines)-1]) == "```" {
			lines[len(lines)-1] = ""
		}
		text = strings.Join(lines, "\n")
	}

	head := statements(text, true)
	if len(head) == 0 {
		return r.spec, r.skipped, ErrType
	}
	switch kind := strings.Fields(head[0].text)[0]; kind {
	case "flowchart", "graph":
		r.flowchart(head[1:])
	case "classDiagram", "classDiagram-v2":
		r.classes(r.unstyled(described(statements(text, false)[1:])))
	case "stateDiagram", "stateDiagram-v2":
		r.states(r.unstyled(described(statements(text, false)[1:])))
	case "erDiagram":
		r.entities(statements(text, false)[1:])
	default:
		return r.spec, r.skipped, fmt.Errorf("%w: %.40s", ErrType, kind)
	}
	if len(r.spec.Nodes) > thunderdome.DiagramMaxNodes || len(r.spec.Edges) > thunderdome.DiagramMaxEdges {
		return r.spec, r.skipped, ErrTooLarge
	}

	// what was taken off lines before they were read is told in its place
	slices.SortStableFunc(r.skipped, func(a, b Skipped) int { return cmp.Compare(a.Line, b.Line) })

	return r.spec, slices.Compact(r.skipped), nil
}

var (
	accessibility = regexp.MustCompile(`^acc(?:Title|Descr)\s*[:{]`)
	// the class a shape is given, written after it
	styleClass = regexp.MustCompile("([\\p{L}\\p{N}_\\]~`]):::[\\w-]+")
)

// described leaves out the title and description a class or state diagram gives those who can't see it
func described(lines []statement) []statement {
	var out []statement
	open := false
	for _, s := range lines {
		switch {
		case open:
			open = !strings.Contains(s.text, "}")
		case accessibility.MatchString(s.text):
			// only a description in braces goes on over more lines
			_, body, braced := strings.Cut(s.text, "{")
			open = braced && strings.HasPrefix(s.text, "accDescr") && !strings.Contains(body, "}")
		default:
			out = append(out, s)
		}
	}

	return out
}

// styled is whether the line had a class taken off, so that a name alone was one being given it
func (r *reader) styled(line int) bool {
	return slices.Contains(r.skipped, Skipped{Line: line, Reason: Styling})
}

// unstyled takes off the classes that shapes are given, saying that it did
func (r *reader) unstyled(lines []statement) []statement {
	for i, s := range lines {
		if styleClass.MatchString(s.text) {
			r.skip(s.line, Styling)
			lines[i].text = styleClass.ReplaceAllString(s.text, "$1")
		}
	}

	return lines
}
