package markdown

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// What Markdown has no way to say, so that converting rich text to it loses it
const (
	Alignment = "alignment"
	Indent    = "indent"
)

// the placeholders that stand for a task's box until the text has been escaped
const (
	ticked   = ""
	unticked = ""
)

// what surrounds a callout's kind until the text has been escaped
const (
	calloutStart = "\ue002"
	calloutEnd   = "\ue003"
)

// the line a callout opens with, and the empty one after it
var calloutLines = regexp.MustCompile(calloutStart + `([A-Z]+)` + calloutEnd + `(?:\n[> \t]*(\n|$))?`)

// inlineHTML is what Markdown can't say in its own way and keeps as HTML, its content still Markdown
var inlineHTML = []string{"u", "sub", "sup", "span"}

var toMarkdown = newToMarkdown()

func newToMarkdown() *htmltomarkdown.Converter {
	conv := htmltomarkdown.NewConverter(htmltomarkdown.WithPlugins(
		base.NewBasePlugin(),
		commonmark.NewCommonmarkPlugin(),
		strikethrough.NewStrikethroughPlugin(),
		table.NewTablePlugin(table.WithHeaderPromotion(true)),
	))
	for _, tag := range inlineHTML {
		conv.Register.RendererFor(tag, htmltomarkdown.TagTypeInline, keepTag, htmltomarkdown.PriorityEarly)
	}
	conv.Register.RendererFor("details", htmltomarkdown.TagTypeBlock, keepToggle, htmltomarkdown.PriorityEarly)
	conv.Register.RendererFor("img", htmltomarkdown.TagTypeInline, keepSizedImage, htmltomarkdown.PriorityEarly)

	return conv
}

func keepTag(ctx htmltomarkdown.Context, w htmltomarkdown.Writer, n *html.Node) htmltomarkdown.RenderStatus {
	_, _ = w.WriteString("<" + n.Data)
	if style := attribute(n, "style"); style != "" {
		_, _ = w.WriteString(` style="` + html.EscapeString(style) + `"`)
	}
	_, _ = w.WriteString(">")
	ctx.RenderChildNodes(ctx, w, n)
	_, _ = w.WriteString("</" + n.Data + ">")

	return htmltomarkdown.RenderSuccess
}

// keepToggle writes a toggle as HTML around its Markdown, which is how GitHub writes one. Its title stays HTML too, as
// Markdown isn't read inside it.
func keepToggle(ctx htmltomarkdown.Context, w htmltomarkdown.Writer, n *html.Node) htmltomarkdown.RenderStatus {
	var title bytes.Buffer
	rest := make([]*html.Node, 0)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.DataAtom != atom.Summary {
			rest = append(rest, child)
			continue
		}
		for part := child.FirstChild; part != nil; part = part.NextSibling {
			if err := html.Render(&title, part); err != nil {
				return htmltomarkdown.RenderTryNext
			}
		}
	}

	_, _ = w.WriteString("\n\n<details>\n<summary>" + strings.ReplaceAll(title.String(), "\n", " ") + "</summary>\n\n")
	for _, child := range rest {
		ctx.RenderNodes(ctx, w, child)
	}
	_, _ = w.WriteString("\n\n</details>\n\n")

	return htmltomarkdown.RenderSuccess
}

// Markdown's images have no size, so one that was given a size stays as HTML
func keepSizedImage(_ htmltomarkdown.Context, w htmltomarkdown.Writer, n *html.Node) htmltomarkdown.RenderStatus {
	if attribute(n, "width") == "" && attribute(n, "height") == "" {
		return htmltomarkdown.RenderTryNext
	}
	if err := html.Render(w, n); err != nil {
		return htmltomarkdown.RenderTryNext
	}

	return htmltomarkdown.RenderSuccess
}

// FromHTML writes rich text as Markdown, and says what of it Markdown couldn't hold
func FromHTML(source string) (string, []string, error) {
	source = strings.NewReplacer(ticked, "", unticked, "", calloutStart, "", calloutEnd, "", mathStart, "", mathEnd, "").Replace(source)
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(source), body)
	if err != nil {
		return "", nil, fmt.Errorf("read rich text error: %w", err)
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}

	lost := make([]string, 0)
	tidy(body, func(what string) {
		if !slices.Contains(lost, what) {
			lost = append(lost, what)
		}
	})

	equations := shieldMath(body)
	out, err := toMarkdown.ConvertNode(body)
	if err != nil {
		return "", nil, fmt.Errorf("convert rich text error: %w", err)
	}

	markdown := tightenLists(strings.TrimSpace(string(out)))
	markdown = calloutLines.ReplaceAllString(markdown, "[!${1}]${2}")
	markdown = unshieldMath(markdown, equations)

	return strings.NewReplacer(ticked, "[x] ", unticked, "[ ] ").Replace(markdown), lost, nil
}

var (
	listItem  = regexp.MustCompile(`^\s*([-*]|\d+\.) `)
	subItem   = regexp.MustCompile(`^\s+([-*]|\d+\.) `)
	codeFence = regexp.MustCompile(`^\s*(\x60{3,}|~{3,})`)
)

// tightenLists takes out the blank line the converter puts before a list under an item, which would space out the whole
// list. Code is left as it is.
func tightenLists(markdown string) string {
	lines := strings.Split(markdown, "\n")
	kept := make([]string, 0, len(lines))
	fence := ""
	for i, line := range lines {
		if found := codeFence.FindStringSubmatch(line); found != nil {
			if fence == "" {
				fence = found[1]
			} else if strings.HasPrefix(found[1], fence) {
				fence = ""
			}
		}
		if fence == "" && strings.TrimSpace(line) == "" && len(kept) > 0 && i+1 < len(lines) &&
			listItem.MatchString(kept[len(kept)-1]) && subItem.MatchString(lines[i+1]) {
			continue
		}
		kept = append(kept, line)
	}

	return strings.Join(kept, "\n")
}

// tidy takes the editor's HTML down to what it means, noting what Markdown will lose
func tidy(n *html.Node, lose func(string)) {
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		if child.Type == html.ElementNode {
			tidy(child, lose)
			tidyElement(child, lose)
		}
		child = next
	}
}

func tidyElement(n *html.Node, lose func(string)) {
	style := styles(n)
	class := attribute(n, "class")
	switch n.DataAtom {
	case atom.P, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Li, atom.Blockquote, atom.Pre:
		if align := style["text-align"]; align == "center" || align == "right" || align == "justify" ||
			strings.Contains(class, "ql-align-") {
			lose(Alignment)
		}
		if style["padding-inline-start"] != "" || strings.Contains(class, "ql-indent-") {
			lose(Indent)
		}
	}

	colors := make([]string, 0, 2)
	for _, property := range []string{"color", "background-color"} {
		if value := style[property]; value != "" {
			colors = append(colors, property+": "+value+";")
		}
	}

	switch n.DataAtom {
	case atom.Span:
		// a title stays HTML, where a mention is written as it is
		if userID := attribute(n, "data-mention"); userID != "" && !inTitle(n) {
			n.Data, n.DataAtom = "a", atom.A
			n.Attr = []html.Attribute{{Key: "href", Val: mentionScheme + userID}}
		} else if userID == "" && len(colors) == 0 {
			unwrap(n)
		} else if userID == "" {
			n.Attr = []html.Attribute{{Key: "style", Val: strings.Join(colors, " ")}}
		}
		return
	case atom.Strong, atom.Em, atom.B, atom.I, atom.U, atom.S, atom.Code, atom.Sub, atom.Sup, atom.A:
		if len(colors) > 0 {
			wrap(n, &html.Node{Type: html.ElementNode, Data: "span", DataAtom: atom.Span,
				Attr: []html.Attribute{{Key: "style", Val: strings.Join(colors, " ")}}})
		}
	}

	switch n.DataAtom {
	case atom.Blockquote:
		tidyCallout(n)
	case atom.U, atom.Sub, atom.Sup:
		// these stay as HTML, which needs none of the editor's attributes
		n.Attr = nil
	case atom.B:
		// the editor writes bold as both
		if only(n, atom.Strong) {
			unwrap(n)
		}
	case atom.I:
		if only(n, atom.Em) {
			unwrap(n)
		}
	case atom.Li:
		if attribute(n, "role") == "checkbox" {
			box := unticked
			if attribute(n, "aria-checked") == "true" {
				box = ticked
			}
			n.InsertBefore(&html.Node{Type: html.TextNode, Data: box}, n.FirstChild)
		}
	case atom.Pre:
		tidyCode(n)
	case atom.Th, atom.Td:
		tidyCell(n)
	case atom.P:
		// an empty line the editor keeps for the cursor
		if only(n, atom.Br) {
			n.Parent.RemoveChild(n)
		}
	}
}

// inTitle says whether the element is in a toggle's title
func inTitle(n *html.Node) bool {
	for parent := n.Parent; parent != nil; parent = parent.Parent {
		if parent.DataAtom == atom.Summary {
			return true
		}
	}

	return false
}

// tidyCallout writes a callout's kind as the first paragraph of its quote
func tidyCallout(quote *html.Node) {
	kind := attribute(quote, "data-callout")
	if kind == "" {
		return
	}
	paragraph := func() *html.Node {
		return &html.Node{Type: html.ElementNode, Data: "p", DataAtom: atom.P}
	}
	// the text gets a paragraph of its own, so that what it opens with is escaped as the start of a line
	if first := quote.FirstChild; first != nil && first.DataAtom != atom.P {
		text := paragraph()
		for child := quote.FirstChild; child != nil && child.DataAtom != atom.P; child = quote.FirstChild {
			quote.RemoveChild(child)
			text.AppendChild(child)
		}
		quote.InsertBefore(text, quote.FirstChild)
	}
	marker := paragraph()
	marker.AppendChild(&html.Node{Type: html.TextNode, Data: calloutStart + strings.ToUpper(kind) + calloutEnd})
	quote.InsertBefore(marker, quote.FirstChild)
}

// tidyCode names the language where Markdown's converter looks for it
func tidyCode(pre *html.Node) {
	code := &html.Node{Type: html.ElementNode, Data: "code", DataAtom: atom.Code}
	if language := attribute(pre, "data-language"); language != "" {
		code.Attr = []html.Attribute{{Key: "class", Val: "language-" + language}}
	}
	for child := pre.FirstChild; child != nil; child = pre.FirstChild {
		pre.RemoveChild(child)
		if child.DataAtom == atom.Br {
			child = &html.Node{Type: html.TextNode, Data: "\n"}
		}
		code.AppendChild(child)
	}
	pre.AppendChild(code)
}

// tidyCell takes the paragraphs out of a table cell, which is a single line in Markdown
func tidyCell(cell *html.Node) {
	for child := cell.FirstChild; child != nil; {
		next := child.NextSibling
		if child.DataAtom == atom.P {
			if child.PrevSibling != nil {
				cell.InsertBefore(&html.Node{Type: html.ElementNode, Data: "br", DataAtom: atom.Br}, child)
			}
			unwrap(child)
		}
		child = next
	}
}

// only says whether the element's one child is of the kind
func only(n *html.Node, kind atom.Atom) bool {
	return n.FirstChild != nil && n.FirstChild == n.LastChild && n.FirstChild.DataAtom == kind
}

func unwrap(n *html.Node) {
	for child := n.FirstChild; child != nil; child = n.FirstChild {
		n.RemoveChild(child)
		n.Parent.InsertBefore(child, n)
	}
	n.Parent.RemoveChild(n)
}

func wrap(n *html.Node, around *html.Node) {
	n.Parent.InsertBefore(around, n)
	n.Parent.RemoveChild(n)
	around.AppendChild(n)
}

func attribute(n *html.Node, name string) string {
	for _, attr := range n.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}

	return ""
}

func styles(n *html.Node) map[string]string {
	found := map[string]string{}
	for declaration := range strings.SplitSeq(attribute(n, "style"), ";") {
		if property, value, ok := strings.Cut(declaration, ":"); ok {
			found[strings.ToLower(strings.TrimSpace(property))] = strings.TrimSpace(value)
		}
	}

	return found
}
