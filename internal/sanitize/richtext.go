// Package sanitize holds the HTML sanitization policies for user supplied content
package sanitize

import (
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// quillClasses matches the classes the UI's rich text editor uses for block formatting
var quillClasses = regexp.MustCompile(`^ql-(align-(center|right|justify)|indent-[1-8]|direction-rtl|syntax)` +
	`( ql-(align-(center|right|justify)|indent-[1-8]|direction-rtl|syntax))*$`)

// indentStyle is an indent of one to eight levels, 40px each
var indentStyle = regexp.MustCompile(`^(40|80|120|160|200|240|280|320)px$`)

// mentionID is what a mentioned person is named by
var mentionID = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// codeLanguage is what a code block says it is written in
var codeLanguage = regexp.MustCompile(`^[a-zA-Z0-9+#-]{1,30}$`)

// calloutKind is what a quote that is a callout points out
var calloutKind = regexp.MustCompile(`^(note|tip|important|warning|caution)$`)

var (
	checklistRole     = regexp.MustCompile(`^checkbox$`)
	checklistState    = regexp.MustCompile(`^(true|false)$`)
	checklistTabindex = regexp.MustCompile(`^-1$`)
)

// RichTextPolicy is the user generated content policy, plus the formatting
// produced by the UI's rich text editor that the base policy would strip
func RichTextPolicy() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()

	p.AllowAttrs("class").Matching(quillClasses).
		OnElements("p", "h1", "h2", "h3", "h4", "h5", "h6", "li", "blockquote", "pre")
	p.AllowStyles("color", "background-color").
		OnElements("span", "strong", "em", "u", "s", "sub", "sup", "a")
	// block alignment and indent, written as styles by the editor in place of the older ql- classes
	blocks := []string{"p", "h1", "h2", "h3", "h4", "h5", "h6", "li", "blockquote", "pre"}
	p.AllowStyles("text-align").MatchingEnum("left", "center", "right", "justify").OnElements(blocks...)
	p.AllowStyles("padding-inline-start").Matching(indentStyle).OnElements(blocks...)
	// the work item editor keeps runs of spaces visible this way
	p.AllowStyles("white-space").MatchingEnum("pre-wrap").OnElements("span", "strong", "em", "code")
	// which language a code block is highlighted as
	p.AllowAttrs("data-language").Matching(codeLanguage).OnElements("pre")
	p.AllowAttrs("data-callout").Matching(calloutKind).OnElements("blockquote")
	// who a work item's description or comment mentions
	p.AllowAttrs("data-mention").Matching(mentionID).OnElements("span")
	// checklist items, which is how the editor stores whether one is ticked
	p.AllowAttrs("role").Matching(checklistRole).OnElements("li")
	p.AllowAttrs("aria-checked").Matching(checklistState).OnElements("li")
	p.AllowAttrs("tabindex").Matching(checklistTabindex).OnElements("li")
	// images pasted into the editor are stored inline
	p.AllowDataURIImages()

	return p
}
