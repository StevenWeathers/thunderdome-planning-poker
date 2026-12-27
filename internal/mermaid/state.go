package mermaid

import (
	"regexp"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	stateName = `[\p{L}\p{N}_]+(?:[-.][\p{L}\p{N}_]+)*`
	// a state, or the start or end of them, which a class may be given
	stateEnd = `(\[\*\]|` + stateName + `)(?::::[\w-]+)?`
	// what the start and end of a state diagram are drawn with
	startMark = "●"
	endMark   = "◉"
)

var (
	transition       = regexp.MustCompile(`^` + stateEnd + `\s*-->\s*` + stateEnd + `\s*(?::\s*(.*))?$`)
	stateDeclaration = regexp.MustCompile(`^state\s+(?:"([^"]*)"\s+as\s+)?(` + stateName + `)(?::::[\w-]+)?` +
		`\s*(?:(?:<<|\[\[)(\w+)(?:>>|\]\]))?\s*(\{\s*\}?)?$`)
	stateDescription = regexp.MustCompile(`^(` + stateName + `)\s*:([^:].*)$`)
	bareState        = regexp.MustCompile(`^(` + stateName + `)(:::[\w-]+)?$`)
	stateNote        = regexp.MustCompile(`^note\s+(?:left|right)\s+of\s+(` + stateName + `)\s*(?::\s*(.*))?$`)
	floatingNote     = regexp.MustCompile(`^note\s+"([^"]*)"\s+as\s+` + stateName + `$`)
)

// state gives the shape of a state, or of the start or end of those within the parent
func (r *reader) state(line int, name string, parent string, starts bool) int {
	if name == "[*]" {
		mark := endMark
		if starts {
			mark = startMark
		}
		// each composite state has a start and end of its own
		key := mark + "\x00" + parent
		r.node(key, "ellipse", mark).Parent = parent

		return r.ids[key]
	}
	node := r.node(name, "rounded", r.fit(line, name))
	// it is in the first composite state that names it
	if node.Type != "group" && node.Parent == "" {
		node.Parent = parent
	}

	return r.ids[name]
}

// describe gives a state the text shown in place of its name, or adds to what it has
func (r *reader) describe(line int, name string, at int, text string) {
	node := &r.spec.Nodes[at]
	if node.Text != name {
		text = node.Text + "\n" + text
	}
	node.Text = r.fit(line, text)
}

func (r *reader) states(lines []statement) {
	// a transition may name a composite state before it is read, so they are all made first
	for _, s := range lines {
		if r.full() {
			return
		}
		if m := stateDeclaration.FindStringSubmatch(s.text); m != nil && m[4] != "" {
			node := r.node(m[2], "group", r.fit(s.line, m[2]))
			if m[1] != "" {
				node.Text = r.fit(s.line, label(m[1]))
			}
		}
	}

	// the composite states open, the innermost last
	var open []string
	// the note being read over several lines, and the state it is about
	var note []string
	noted, noteLine := -1, 0
	for _, s := range lines {
		if r.full() {
			return
		}
		parent := ""
		if len(open) > 0 {
			parent = open[len(open)-1]
		}
		if noted >= 0 {
			if s.text == "end note" {
				r.note(noteLine, strings.Join(note, "\n"), parent, noted)
				note, noted = nil, -1
			} else {
				note = append(note, s.text)
			}

			continue
		}
		first, _, _ := strings.Cut(s.text, " ")
		if first == "direction" {
			continue
		}
		if m := transition.FindStringSubmatch(s.text); m != nil {
			from, to := r.state(s.line, m[1], parent, true), r.state(s.line, m[2], parent, false)
			if from == to {
				r.skip(s.line, SelfLink)
				continue
			}
			r.spec.Edges = append(r.spec.Edges, thunderdome.DiagramSpecEdge{
				From: r.spec.Nodes[from].ID, To: r.spec.Nodes[to].ID, Text: r.fit(s.line, label(m[3])), Arrows: "end",
			})
		} else if m := stateDeclaration.FindStringSubmatch(s.text); m != nil {
			at := r.state(s.line, m[2], parent, false)
			node := &r.spec.Nodes[at]
			switch m[3] {
			case "choice":
				node.Type = "diamond"
			case "fork", "join":
				node.Type = "rectangle"
			}
			if m[1] != "" && node.Type != "group" {
				node.Text = r.fit(s.line, label(m[1]))
			}
			if m[4] != "" {
				r.within(node, parent)
				if !strings.HasSuffix(m[4], "}") {
					open = append(open, node.ID)
				}
			}
		} else if s.text == "}" && len(open) > 0 {
			open = open[:len(open)-1]
		} else if m := stateNote.FindStringSubmatch(s.text); m != nil {
			at := r.state(s.line, m[1], parent, false)
			if m[2] != "" {
				r.note(s.line, m[2], parent, at)
			} else {
				noted, noteLine = at, s.line
			}
		} else if m := floatingNote.FindStringSubmatch(s.text); m != nil {
			r.note(s.line, m[1], parent, -1)
		} else if m := bareState.FindStringSubmatch(s.text); m != nil {
			r.state(s.line, m[1], parent, false)
			if m[2] != "" {
				r.skip(s.line, Styling)
			}
		} else if first == "style" || first == "classDef" || first == "class" || first == "click" {
			r.skip(s.line, Styling)
		} else if m := stateDescription.FindStringSubmatch(s.text); m != nil {
			r.describe(s.line, m[1], r.state(s.line, m[1], parent, false), label(m[2]))
		} else {
			// a line that splits a composite state into regions among them
			r.skip(s.line, Unreadable)
		}
	}
	// a note that was never ended
	if noted >= 0 {
		r.skip(noteLine, Unreadable)
	}
}
