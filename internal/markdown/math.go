package markdown

import (
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// An equation among words is LaTeX between dollar signs, as GitHub reads it: the first character after the opening one
// and the last before the closing one are not space, and a closing one before a digit is a price. The page keeps it as
// the text it was written, and the reader draws it. What Markdown makes of * and _ would break it, so it is read here
// and passed through as written.

// mathSpan is how many bytes of s, which begins at a dollar sign, are an equation, or 0 if it doesn't open one
func mathSpan(s string) int {
	if len(s) < 3 || s[0] != '$' || strings.ContainsRune(" \t\r\n$", rune(s[1])) {
		return 0
	}
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '\n':
			return 0
		case '$':
			if s[i-1] == ' ' || s[i-1] == '\t' || (i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9') {
				return 0
			}

			return i + 1
		}
	}

	return 0
}

// mathNode is an equation among words
type mathNode struct {
	ast.BaseInline
	segment text.Segment
}

var kindMath = ast.NewNodeKind("InlineMath")

func (n *mathNode) Kind() ast.NodeKind { return kindMath }

func (n *mathNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$'} }

func (mathParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	if block.PrecendingCharacter() == '$' {
		return nil
	}
	line, segment := block.PeekLine()
	length := mathSpan(string(line))
	if length == 0 {
		return nil
	}
	block.Advance(length)

	return &mathNode{segment: segment.WithStop(segment.Start + length)}
}

// the equation is escaped and nothing else, backslashes and all
func (editorRenderer) math(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.Write(util.EscapeHTML(n.(*mathNode).segment.Value(source)))
	}

	return ast.WalkSkipChildren, nil
}

// the placeholders that stand for an equation until the text has been escaped
const (
	mathStart = ""
	mathEnd   = ""
)

// shieldMath puts a placeholder in the text for each equation in it, outside code, and returns the equations by the
// number in their placeholder. The converter would escape what is in them.
func shieldMath(n *html.Node) []string {
	found := make([]string, 0)
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for child := n.FirstChild; child != nil; {
			next := child.NextSibling
			switch {
			case child.Type == html.TextNode && strings.Contains(child.Data, "$"):
				if replaced, equations := shield(child.Data, len(found)); equations != nil {
					child.Data = replaced
					found = append(found, equations...)
				}
			case child.Type == html.ElementNode && child.Data != "pre" && child.Data != "code":
				walk(child)
			}
			child = next
		}
	}
	walk(n)

	return found
}

// shield is the text with a placeholder for each equation, numbered from first, and the equations
func shield(s string, first int) (string, []string) {
	var out strings.Builder
	var equations []string
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			out.WriteString(s[i : i+2])
			i++

			continue
		}
		if s[i] == '$' && (i == 0 || s[i-1] != '$') {
			if length := mathSpan(s[i:]); length > 0 {
				out.WriteString(mathStart)
				out.WriteString(strconv.Itoa(first + len(equations)))
				out.WriteString(mathEnd)
				equations = append(equations, s[i:i+length])
				i += length - 1

				continue
			}
		}
		out.WriteByte(s[i])
	}
	if equations == nil {
		return s, nil
	}

	return out.String(), equations
}

// unshieldMath writes the equations back where their placeholders are
func unshieldMath(markdown string, equations []string) string {
	for i, equation := range equations {
		markdown = strings.Replace(markdown, mathStart+strconv.Itoa(i)+mathEnd, equation, 1)
	}

	return markdown
}
