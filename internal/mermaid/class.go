package mermaid

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// a class, which may be in backticks or have type parameters between tildes
const className = "(`[^`]+`|" + `[\p{L}\p{N}_]+(?:[-.][\p{L}\p{N}_]+)*(?:~[^\s:{\["]*~)?)`

var (
	classRelation = regexp.MustCompile(`^` + className + `\s*(?:"([^"]*)"\s*)?(<\||\*|o|<)?(--|\.\.)(\|>|\*|o\b|>)?` +
		`\s*(?:"([^"]*)"\s*)?` + className + `\s*(?::\s*(.*))?$`)
	classDeclaration = regexp.MustCompile(`^class\s+` + className + `(?:\s*\[(.*)\])?\s*(?:\{\s*(.*?)\s*(\})?)?$`)
	bareClass        = regexp.MustCompile(`^` + className + `$`)
	annotation       = regexp.MustCompile(`^<<\s*(.+?)\s*>>\s*(.*)$`)
	classMember      = regexp.MustCompile(`^` + className + `\s*:\s*(.+)$`)
	classNote        = regexp.MustCompile(`^note\s+(?:for\s+` + className + `\s+)?"(.*)"$`)
	namespace        = regexp.MustCompile(`^namespace\s+([^\s{\[]+)\s*(?:\[(.*)\])?\s*\{$`)
)

// the arrowhead at the end of a relationship that has the sign
var classHeads = map[string]string{
	"": "none", "<|": "triangle", "|>": "triangle", "*": "diamondFilled", "o": "diamond", "<": "open", ">": "open",
}

// generics writes type parameters between angle brackets. A tilde before a name opens them, any other closes them.
func generics(text string) string {
	runes := []rune(text)
	depth := 0
	for i, c := range runes {
		if c != '~' {
			continue
		}
		if i+1 < len(runes) && (unicode.IsLetter(runes[i+1]) || runes[i+1] == '_') {
			runes[i], depth = '<', depth+1
		} else if depth > 0 {
			runes[i], depth = '>', depth-1
		}
	}

	return string(runes)
}

// member writes an attribute or method as a table lists a column: the name, then the type
func member(text string) string {
	text = strings.TrimRight(strings.TrimSpace(text), "$*")
	visibility := ""
	if text != "" && strings.ContainsRune("+-#~", rune(text[0])) {
		visibility, text = text[:1], strings.TrimSpace(text[1:])
	}
	text = generics(text)
	name, kind := text, ""
	open, closed := strings.IndexByte(text, '('), strings.LastIndexByte(text, ')')
	switch {
	case open >= 0 && closed > open:
		params := strings.Split(text[open+1:closed], ",")
		for i, p := range params {
			parts := strings.Fields(p)
			if len(parts) == 2 && !strings.Contains(p, ":") {
				params[i] = parts[1] + ":" + parts[0]
			} else {
				params[i] = strings.Join(parts, "")
			}
		}
		// a type may be written before the name or after the brackets
		before := strings.Fields(text[:open])
		if len(before) > 0 {
			name, before = before[len(before)-1], before[:len(before)-1]
		} else {
			name = ""
		}
		name += "(" + strings.Join(params, ",") + ")"
		after := strings.TrimPrefix(strings.TrimSpace(text[closed+1:]), ":")
		kind = strings.Join(append(before, strings.Fields(after)...), " ")
	case strings.Contains(text, ":"):
		name, kind, _ = strings.Cut(text, ":")
	default:
		if parts := strings.Fields(text); len(parts) > 1 {
			name, kind = parts[len(parts)-1], strings.Join(parts[:len(parts)-1], " ")
		}
	}

	return strings.TrimSpace(visibility + strings.TrimSpace(name) + " " + strings.TrimSpace(kind))
}

// class gives the shape of a class, by what relationships call it
func (r *reader) class(line int, written string, parent string) int {
	written = strings.Trim(written, "`")
	name, _, generic := strings.Cut(written, "~")
	node := r.node(name, "table", r.fit(line, name))
	if generic {
		r.retitle(line, node, generics(written))
	}
	// it is in the first namespace that names it
	if node.Parent == "" {
		node.Parent = parent
	}

	return r.ids[name]
}

// retitle changes a table's first line, keeping what is listed under it
func (r *reader) retitle(line int, node *thunderdome.DiagramSpecNode, title string) {
	_, rest, listed := strings.Cut(node.Text, "\n")
	if listed {
		title += "\n" + rest
	}
	node.Text = r.fit(line, title)
}

func (r *reader) addMember(line int, at int, text string) {
	node := &r.spec.Nodes[at]
	node.Text = r.fit(line, node.Text+"\n"+member(text))
}

// annotate puts what a class is, such as an interface, right under its name
func (r *reader) annotate(line int, at int, text string) {
	node := &r.spec.Nodes[at]
	title, rest, listed := strings.Cut(node.Text, "\n")
	title += "\n«" + text + "»"
	if listed {
		title += "\n" + rest
	}
	node.Text = r.fit(line, title)
}

func (r *reader) relate(line int, m []string, parent string) {
	from, to := r.class(line, m[1], parent), r.class(line, m[7], parent)
	if from == to {
		r.skip(line, SelfLink)
		return
	}
	// how many of each end there are is said with the label, as a connector has no room beside its ends
	said := strings.Join(strings.Fields(m[2]+" "+label(m[8])+" "+m[6]), " ")
	r.spec.Edges = append(r.spec.Edges, thunderdome.DiagramSpecEdge{
		From: r.spec.Nodes[from].ID, To: r.spec.Nodes[to].ID, Text: r.fit(line, said), Arrows: "none",
		Dashed: m[4] == "..", StartHead: classHeads[m[3]], EndHead: classHeads[m[5]],
	})
}

// note adds a note, tied to the shape it is about when there is one
func (r *reader) note(line int, text string, parent string, about int) {
	at := len(r.spec.Nodes)
	// no name in the text can hold a zero byte, so none is taken for a note
	node := r.node("note\x00"+r.nextID(), "note", r.fit(line, label(strings.ReplaceAll(text, `\n`, "\n"))))
	node.Parent = parent
	if about >= 0 {
		r.spec.Edges = append(r.spec.Edges, thunderdome.DiagramSpecEdge{
			From: r.spec.Nodes[at].ID, To: r.spec.Nodes[about].ID, Arrows: "none", Dashed: true,
		})
	}
}

func (r *reader) classes(lines []statement) {
	// the class whose members are being read
	open := -1
	// the namespaces open, the innermost last
	var spaces []string
	for _, s := range lines {
		if r.full() {
			return
		}
		parent := ""
		if len(spaces) > 0 {
			parent = spaces[len(spaces)-1]
		}
		if open >= 0 {
			switch m := annotation.FindStringSubmatch(s.text); {
			case s.text == "}":
				open = -1
			case m != nil && m[2] == "":
				r.annotate(s.line, open, m[1])
			default:
				r.addMember(s.line, open, s.text)
			}

			continue
		}
		first, _, _ := strings.Cut(s.text, " ")
		if first == "direction" {
			continue
		}
		if m := classRelation.FindStringSubmatch(s.text); m != nil {
			r.relate(s.line, m, parent)
		} else if m := classDeclaration.FindStringSubmatch(s.text); m != nil {
			at := r.class(s.line, m[1], parent)
			if m[2] != "" {
				r.retitle(s.line, &r.spec.Nodes[at], label(m[2]))
			}
			// a body may be opened, and closed, on the one line
			if strings.Contains(s.text, "{") {
				if m[3] != "" {
					r.addMember(s.line, at, m[3])
				}
				if m[4] == "" {
					open = at
				}
			}
		} else if m := annotation.FindStringSubmatch(s.text); m != nil && m[2] != "" {
			r.annotate(s.line, r.class(s.line, m[2], parent), m[1])
		} else if m := classNote.FindStringSubmatch(s.text); m != nil {
			about := -1
			if m[1] != "" {
				about = r.class(s.line, m[1], parent)
			}
			r.note(s.line, m[2], parent, about)
		} else if m := namespace.FindStringSubmatch(s.text); m != nil {
			// apart from classes, one of which may have its name
			key := "namespace\x00" + m[1]
			node := r.node(key, "group", r.fit(s.line, m[1]))
			if m[2] != "" {
				node.Text = r.fit(s.line, label(m[2]))
			}
			r.within(node, parent)
			spaces = append(spaces, node.ID)
		} else if s.text == "}" && len(spaces) > 0 {
			spaces = spaces[:len(spaces)-1]
		} else if first == "style" || first == "classDef" || first == "cssClass" ||
			first == "click" || first == "link" || first == "callback" {
			r.skip(s.line, Styling)
		} else if m := bareClass.FindStringSubmatch(s.text); m != nil && r.styled(s.line) {
			r.class(s.line, m[1], parent)
		} else if m := classMember.FindStringSubmatch(s.text); m != nil {
			r.addMember(s.line, r.class(s.line, m[1], parent), m[2])
		} else {
			r.skip(s.line, Unreadable)
		}
	}
}
