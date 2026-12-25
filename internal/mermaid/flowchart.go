package mermaid

import (
	"regexp"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the brackets around a shape's text and what it becomes, the longer of those that start alike first
var shapes = []struct{ open, close, kind string }{
	{"(((", ")))", "ellipse"},
	{"((", "))", "ellipse"},
	{"([", "])", "rounded"},
	{"[(", ")]", "database"},
	{"[[", "]]", "rectangle"},
	{"[/", "/]", "rectangle"},
	{"[/", "\\]", "rectangle"},
	{"[\\", "\\]", "rectangle"},
	{"[\\", "/]", "rectangle"},
	{"{{", "}}", "rectangle"},
	{"[", "]", "rectangle"},
	{"(", ")", "rounded"},
	{"{", "}", "diamond"},
	{">", "]", "rectangle"},
}

var (
	// an ID may hold hyphens and dots, but not end in one, which would be the start of a connector
	nodeID = regexp.MustCompile(`^[\p{L}\p{N}_]+(?:[-.][\p{L}\p{N}_]+)*`)
	// a connector with its text inside it, as in -- yes -->
	textLink = regexp.MustCompile(`^(<|x|o)?(--|==|-\.)\s+(.+?)\s+(-{2,}>?|={2,}>?|\.{1,}->?|--[xo]|==[xo])(\s|$)`)
	// a connector, its text after it between bars when it has any
	plainLink = regexp.MustCompile(`^(<|x|o)?(~{3,}|-\.+->|-\.+-[xo]?|-{2,}>|-{2,}[xo]|-{3,}|={2,}>|={2,}[xo]|={3,})(?:\s*\|([^|]*)\|)?`)
	classOf   = regexp.MustCompile(`^:::\w+(?:-\w+)*`)
)

// link is what joins the shapes on its two sides
type link struct {
	text           string
	arrows         string
	dashed, hidden bool
}

func readLink(text string) (link, int, bool) {
	var start, line, said, end string
	var length int
	if m := textLink.FindStringSubmatch(text); m != nil {
		start, line, said, end, length = m[1], m[2], m[3], m[4], len(m[0])
	} else if m := plainLink.FindStringSubmatch(text); m != nil {
		start, line, said, end, length = m[1], m[2], m[3], m[2], len(m[0])
	} else {
		return link{}, 0, false
	}
	l := link{text: label(said), arrows: "none", dashed: strings.Contains(line, "."),
		hidden: strings.HasPrefix(line, "~")}
	head := strings.ContainsAny(end[len(end)-1:], ">xo")
	switch {
	case head && start != "":
		l.arrows = "both"
	case head:
		l.arrows = "end"
	}

	return l, length, true
}

// shape reads one shape at the start of the text, giving the rest of it
func (r *reader) shape(text string, line int, parent string) (int, string, bool) {
	name := nodeID.FindString(text)
	if name == "" {
		return 0, text, false
	}
	rest := text[len(name):]
	var kind, written string
	declared := false
	for _, s := range shapes {
		inner, found := strings.CutPrefix(rest, s.open)
		if !found {
			continue
		}
		// quoted text may hold the closing bracket
		skip := 0
		if trimmed := strings.TrimLeft(inner, " "); strings.HasPrefix(trimmed, `"`) {
			if at := strings.Index(trimmed[1:], `"`); at >= 0 {
				skip = len(inner) - len(trimmed) + at + 2
			}
		}
		end := strings.Index(inner[skip:], s.close)
		if end < 0 {
			continue
		}
		kind, written, declared = s.kind, label(inner[:skip+end]), true
		rest = inner[skip+end+len(s.close):]
		break
	}
	// an opening bracket that nothing closes
	if !declared && rest != "" && strings.ContainsRune("[({>@", rune(rest[0])) {
		return 0, text, false
	}
	rest = strings.TrimPrefix(rest, classOf.FindString(rest))

	node := r.node(name, "rectangle", r.fit(line, name))
	if declared {
		if node.Type != "group" {
			node.Type, node.Text = kind, r.fit(line, written)
		}
	}
	// it is in the first subgraph that names it
	if node.Parent == "" && node.Type != "group" {
		node.Parent = parent
	}

	return r.ids[name], rest, true
}

// group reads the shapes of one end of a connector, several joined by &
func (r *reader) group(text string, line int, parent string) ([]int, string, bool) {
	var found []int
	for {
		at, rest, ok := r.shape(strings.TrimSpace(text), line, parent)
		if !ok {
			return nil, text, false
		}
		found = append(found, at)
		rest = strings.TrimSpace(rest)
		if after, more := strings.CutPrefix(rest, "&"); more {
			text = after
			continue
		}

		return found, rest, true
	}
}

// chain reads shapes and the connectors between them
func (r *reader) chain(s statement, parent string) {
	// nothing is kept of a line that can't all be read
	nodes, edges := slices.Clone(r.spec.Nodes), len(r.spec.Edges)
	ids := make(map[string]int, len(r.ids))
	for name, at := range r.ids {
		ids[name] = at
	}
	undo := func() {
		r.spec.Nodes, r.spec.Edges, r.ids = nodes, r.spec.Edges[:edges], ids
		r.skip(s.line, Unreadable)
	}

	from, rest, ok := r.group(s.text, s.line, parent)
	if !ok {
		undo()
		return
	}
	for rest != "" {
		l, length, ok := readLink(rest)
		if !ok {
			undo()
			return
		}
		to, after, ok := r.group(rest[length:], s.line, parent)
		if !ok {
			undo()
			return
		}
		// one line can join many to many, so it stops at what a diagram holds
		for _, a := range from {
			for _, b := range to {
				if len(r.spec.Edges) > thunderdome.DiagramMaxEdges {
					return
				}
				if a == b {
					r.skip(s.line, SelfLink)
					continue
				}
				if l.hidden {
					continue
				}
				r.spec.Edges = append(r.spec.Edges, thunderdome.DiagramSpecEdge{
					From: r.spec.Nodes[a].ID, To: r.spec.Nodes[b].ID, Text: r.fit(s.line, l.text),
					Arrows: l.arrows, Dashed: l.dashed,
				})
			}
		}
		// past what a diagram holds there is no point going on
		if len(r.spec.Edges) > thunderdome.DiagramMaxEdges {
			return
		}
		from, rest = to, after
	}
}

var subgraph = regexp.MustCompile(`^subgraph\s+(?:([\p{L}\p{N}_.-]+)\s*\[(.*)\]|(.+))$`)

func (r *reader) flowchart(lines []statement) {
	// the subgraphs open, the innermost last
	var open []string
	parent := func() string {
		if len(open) == 0 {
			return ""
		}

		return open[len(open)-1]
	}
	// a connector may name a subgraph before it is read, so they are all made first
	for _, s := range lines {
		if m := subgraph.FindStringSubmatch(s.text); m != nil {
			name, title := m[1], m[2]
			if name == "" {
				name, title = label(m[3]), m[3]
			}
			r.node(name, "group", r.fit(s.line, label(title)))
		}
	}
	for _, s := range lines {
		first, _, _ := strings.Cut(s.text, " ")
		switch first {
		case "subgraph":
			m := subgraph.FindStringSubmatch(s.text)
			if m == nil {
				r.skip(s.line, Unreadable)
				continue
			}
			name := m[1]
			if name == "" {
				name = label(m[3])
			}
			group := r.node(name, "group", name)
			if group.ID != parent() {
				group.Parent = parent()
			}
			open = append(open, group.ID)
		case "end":
			if len(open) == 0 {
				r.skip(s.line, Unreadable)
				continue
			}
			open = open[:len(open)-1]
		case "direction":
			// shapes are laid out left to right whatever it says
		case "style", "classDef", "class", "linkStyle", "click":
			r.skip(s.line, Styling)
		default:
			r.chain(s, parent())
		}
		if len(r.spec.Edges) > thunderdome.DiagramMaxEdges || len(r.spec.Nodes) > thunderdome.DiagramMaxNodes {
			return
		}
	}
}
