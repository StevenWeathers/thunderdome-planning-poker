// Package markdown turns Markdown into the HTML the rich text editor writes, and that HTML back into Markdown
package markdown

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// What the rich text editor can't hold, so that editing as rich text would lose it. It can't align a table's columns
// either.
const (
	Footnotes = "footnotes"
	RawHTML   = "html"
	// MixedLists is a list of tasks with items that aren't, which the editor makes into tasks too
	MixedLists = "lists"
)

const mentionScheme = "mention:"

// callout is the first line of a quote that GitHub shows as a callout
var callout = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]\s*$`)

const calloutAttribute = "data-callout"

// heldBlock matches what a block of HTML may hold, besides space, without being lost: the tags and title of a toggle,
// and an image, which one given a size is written as
var heldBlock = regexp.MustCompile(`(?is)<summary>.*?</summary>|</?details(\s+open)?\s*>|<img(\s[^<>]*)?>`)

// held matches the tags of raw HTML that the editor keeps
var held = regexp.MustCompile(`(?i)^</?(u|sub|sup|span|br|img|b|i|em|strong|s)([\s/>]|$)`)

var converter = goldmark.New(
	goldmark.WithExtensions(
		extension.Linkify, extension.Strikethrough, extension.TaskList, extension.Footnote,
		// the sanitizer keeps the attribute and not the style
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
	),
	goldmark.WithParserOptions(parser.WithInlineParsers(util.Prioritized(mathParser{}, 50))),
	goldmark.WithRendererOptions(
		// raw HTML is passed through, for the sanitizer to deal with
		html.WithUnsafe(),
		renderer.WithNodeRenderers(util.Prioritized(editorRenderer{}, 100)),
	),
)

// ToHTML renders CommonMark with GitHub's extensions, and says what of it the rich text editor couldn't hold. Lists of
// tasks, code blocks and mentions are written as the editor writes them. The HTML is not safe until sanitized.
func ToHTML(source string) (string, []string, error) {
	src := []byte(source)
	if err := check(src); err != nil {
		return "", nil, err
	}
	doc := converter.Parser().Parse(text.NewReader(src))

	lost := make([]string, 0)
	note := func(what string) {
		if !slices.Contains(lost, what) {
			lost = append(lost, what)
		}
	}
	mentions := make([]*ast.Link, 0)
	callouts := make([]*ast.Blockquote, 0)
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Blockquote:
			callouts = append(callouts, node)
		case *ast.HTMLBlock:
			// a comment shows nothing, so nothing is lost with it
			if node.HTMLBlockType != ast.HTMLBlockType2 && !isHeld(node, src) {
				note(RawHTML)
			}
		case *ast.RawHTML:
			segment := node.Segments.At(0)
			if tag := segment.Value(src); !held.Match(tag) && !bytes.HasPrefix(tag, []byte("<!--")) {
				note(RawHTML)
			}
		case *extast.FootnoteLink:
			note(Footnotes)
		case *extast.TableCell:
			if node.Alignment != extast.AlignNone {
				note(Alignment)
			}
		case *ast.List:
			if mixed(node) {
				note(MixedLists)
			}
		case *ast.Link:
			if bytes.HasPrefix(node.Destination, []byte(mentionScheme)) {
				mentions = append(mentions, node)
			}
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return "", nil, fmt.Errorf("read markdown error: %w", err)
	}

	for _, link := range mentions {
		mention := &mentionNode{userID: bytes.TrimPrefix(link.Destination, []byte(mentionScheme))}
		for child := link.FirstChild(); child != nil; child = link.FirstChild() {
			mention.AppendChild(mention, child)
		}
		link.Parent().ReplaceChild(link.Parent(), link, mention)
	}

	for _, quote := range callouts {
		markCallout(quote, src)
	}

	var out bytes.Buffer
	if err := converter.Renderer().Render(&out, src, doc); err != nil {
		return "", nil, fmt.Errorf("render markdown error: %w", err)
	}
	if out.Len() > maxRendered {
		return "", nil, ErrTooComplex
	}

	return strings.TrimSpace(out.String()), lost, nil
}

// markCallout notes on a quote that opens with [!NOTE] or the like what kind it is, and takes that line out
func markCallout(quote *ast.Blockquote, src []byte) {
	first, ok := quote.FirstChild().(*ast.Paragraph)
	if !ok || first.Lines().Len() == 0 {
		return
	}
	line := first.Lines().At(0)
	found := callout.FindSubmatch(line.Value(src))
	if found == nil {
		return
	}
	quote.SetAttributeString(calloutAttribute, bytes.ToLower(found[1]))

	for child := first.FirstChild(); child != nil; child = first.FirstChild() {
		text, ok := child.(*ast.Text)
		if !ok || text.Segment.Start >= line.Stop {
			break
		}
		first.RemoveChild(first, child)
	}
	if first.ChildCount() == 0 {
		quote.RemoveChild(quote, first)
	}
}

// isHeld says whether the block is only HTML the editor holds
func isHeld(block *ast.HTMLBlock, src []byte) bool {
	var content bytes.Buffer
	for i := range block.Lines().Len() {
		line := block.Lines().At(i)
		content.Write(line.Value(src))
	}
	if block.HasClosure() {
		content.Write(block.ClosureLine.Value(src))
	}

	return len(bytes.TrimSpace(heldBlock.ReplaceAll(content.Bytes(), nil))) == 0
}

// mixed says whether only some of a list's items are tasks
func mixed(list *ast.List) bool {
	tasks := 0
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		if isTask(item) {
			tasks++
		}
	}

	return tasks > 0 && tasks < list.ChildCount()
}

func isTask(item ast.Node) bool {
	first := item.FirstChild()
	if first == nil {
		return false
	}
	_, ok := first.FirstChild().(*extast.TaskCheckBox)

	return ok
}

// mentionNode is a person named in the text, written as a link to mention:their-id
type mentionNode struct {
	ast.BaseInline
	userID []byte
}

var kindMention = ast.NewNodeKind("Mention")

func (n *mentionNode) Kind() ast.NodeKind { return kindMention }

func (n *mentionNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

// editorRenderer writes what the editor writes differently from plain Markdown
type editorRenderer struct{}

func (r editorRenderer) RegisterFuncs(register renderer.NodeRendererFuncRegisterer) {
	register.Register(kindMention, r.mention)
	register.Register(kindMath, r.math)
	register.Register(ast.KindBlockquote, r.blockquote)
	register.Register(ast.KindListItem, r.listItem)
	register.Register(extast.KindTaskCheckBox, r.taskCheckBox)
	register.Register(ast.KindFencedCodeBlock, r.codeBlock)
	register.Register(ast.KindCodeBlock, r.codeBlock)
	register.Register(ast.KindParagraph, r.paragraph)
	register.Register(extast.KindStrikethrough, r.strikethrough)
}

func (editorRenderer) blockquote(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</blockquote>\n")
		return ast.WalkContinue, nil
	}

	_, _ = w.WriteString("<blockquote")
	if kind, ok := n.AttributeString(calloutAttribute); ok {
		_, _ = w.WriteString(` data-callout="`)
		_, _ = w.Write(kind.([]byte))
		_ = w.WriteByte('"')
	}
	_, _ = w.WriteString(">\n")

	return ast.WalkContinue, nil
}

// the editor reads s as struck through, and not del
func (editorRenderer) strikethrough(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<s>")
	} else {
		_, _ = w.WriteString("</s>")
	}

	return ast.WalkContinue, nil
}

// paragraph leaves out the tags around the only paragraph of a quote or a list item, which the editor holds as their
// text
func (editorRenderer) paragraph(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	kind := n.Parent().Kind()
	alone := n.PreviousSibling() == nil && (n.NextSibling() == nil || n.NextSibling().Kind() == ast.KindList) &&
		(kind == ast.KindBlockquote || kind == ast.KindListItem)
	switch {
	case alone && !entering && n.NextSibling() != nil:
		_ = w.WriteByte('\n')
	case alone:
	case entering:
		_, _ = w.WriteString("<p>")
	default:
		_, _ = w.WriteString("</p>\n")
	}

	return ast.WalkContinue, nil
}

func (editorRenderer) mention(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString(`<span data-mention="`)
		_, _ = w.Write(util.EscapeHTML(n.(*mentionNode).userID))
		_, _ = w.WriteString(`">`)
	} else {
		_, _ = w.WriteString("</span>")
	}

	return ast.WalkContinue, nil
}

// listItem writes a task as the editor's checklist item, which says whether it is ticked on the item itself
func (editorRenderer) listItem(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</li>\n")
		return ast.WalkContinue, nil
	}

	_, _ = w.WriteString("<li")
	first := n.FirstChild()
	if isTask(n) {
		box := first.FirstChild().(*extast.TaskCheckBox)
		_, _ = fmt.Fprintf(w, ` role="checkbox" tabindex="-1" aria-checked="%t"`, box.IsChecked)
	}
	_ = w.WriteByte('>')
	if _, tight := first.(*ast.TextBlock); first != nil && !tight {
		_ = w.WriteByte('\n')
	}

	return ast.WalkContinue, nil
}

func (editorRenderer) taskCheckBox(util.BufWriter, []byte, ast.Node, bool) (ast.WalkStatus, error) {
	return ast.WalkContinue, nil
}

// codeBlock names the language on the pre, which holds the code alone
func (editorRenderer) codeBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	var code bytes.Buffer
	lines := n.Lines()
	for i := range lines.Len() {
		line := lines.At(i)
		code.Write(line.Value(source))
	}
	content := bytes.TrimSuffix(code.Bytes(), []byte("\n"))

	_, _ = w.WriteString("<pre")
	if fenced, ok := n.(*ast.FencedCodeBlock); ok {
		if language := fenced.Language(source); len(language) > 0 {
			_, _ = w.WriteString(` data-language="`)
			_, _ = w.Write(util.EscapeHTML(language))
			_ = w.WriteByte('"')
		}
	}
	_ = w.WriteByte('>')
	// reading HTML drops a line break that opens a pre
	if bytes.HasPrefix(content, []byte("\n")) {
		_ = w.WriteByte('\n')
	}
	_, _ = w.Write(util.EscapeHTML(content))
	_, _ = w.WriteString("</pre>\n")

	return ast.WalkSkipChildren, nil
}
