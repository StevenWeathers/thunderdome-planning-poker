package mermaid

import (
	"regexp"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const entity = `("[^"]+"|[\p{L}\p{N}_.-]+)(?:\s*\[([^\]]*)\])?`

var (
	relationship = regexp.MustCompile(`^` + entity + `\s*(\|o|\|\||\}o|\}\|)(--|\.\.)(o\||\|\||o\{|\|\{)\s*` +
		entity + `\s*(?::\s*(.*))?$`)
	declaration = regexp.MustCompile(`^` + entity + `\s*(\{\s*\}?)?$`)
	// type name, the keys, and a comment
	attribute = regexp.MustCompile(`^([^\s"]+)\s+([^\s",]+)((?:\s+(?:PK|FK|UK)(?:\s*,\s*(?:PK|FK|UK))*)?)(\s+"[^"]*")?$`)
)

var cardinality = map[string]string{
	"|o": "zeroOrOne", "o|": "zeroOrOne", "||": "one", "}o": "zeroOrMany", "o{": "zeroOrMany",
	"}|": "oneOrMany", "|{": "oneOrMany",
}

// table gives the shape of an entity, which may be named apart from what it is called in the text
func (r *reader) table(line int, name string, alias string) string {
	name = label(name)
	node := r.node(name, "table", r.fit(line, name))
	if alias != "" {
		rest := ""
		if at := strings.IndexByte(node.Text, '\n'); at >= 0 {
			rest = node.Text[at:]
		}
		node.Text = r.fit(line, label(alias)+rest)
	}

	return node.ID
}

func (r *reader) entities(lines []statement) {
	// the entity whose attributes are being read
	open := -1
	for _, s := range lines {
		if len(r.spec.Edges) > thunderdome.DiagramMaxEdges || len(r.spec.Nodes) > thunderdome.DiagramMaxNodes {
			return
		}
		if open >= 0 {
			if s.text == "}" {
				open = -1
				continue
			}
			m := attribute.FindStringSubmatch(s.text)
			if m == nil {
				r.skip(s.line, Unreadable)
				continue
			}
			// as a table made from SQL lists a column
			line := m[2] + " " + m[1]
			for _, key := range strings.FieldsFunc(m[3], func(c rune) bool { return c == ',' || c == ' ' || c == '\t' }) {
				line += " " + strings.Replace(key, "UK", "UQ", 1)
			}
			if m[4] != "" {
				r.skip(s.line, Comment)
			}
			r.spec.Nodes[open].Text = r.fit(s.line, r.spec.Nodes[open].Text+"\n"+line)

			continue
		}
		first, _, _ := strings.Cut(s.text, " ")
		switch {
		case first == "direction":
		case first == "style" || first == "classDef" || first == "class":
			r.skip(s.line, Styling)
		case relationship.MatchString(s.text):
			m := relationship.FindStringSubmatch(s.text)
			from, to := r.table(s.line, m[1], m[2]), r.table(s.line, m[6], m[7])
			if from == to {
				r.skip(s.line, SelfLink)
				continue
			}
			r.spec.Edges = append(r.spec.Edges, thunderdome.DiagramSpecEdge{
				From: from, To: to, Text: r.fit(s.line, label(m[8])), Arrows: "none",
				Dashed: m[4] == "..", StartHead: cardinality[m[3]], EndHead: cardinality[m[5]],
			})
		case declaration.MatchString(s.text):
			m := declaration.FindStringSubmatch(s.text)
			r.table(s.line, m[1], m[2])
			if strings.TrimSpace(m[3]) == "{" {
				open = r.ids[label(m[1])]
			}
		default:
			r.skip(s.line, Unreadable)
		}
	}
}
