package wikiimport

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	// maxEntries is the most files an export may hold
	maxEntries = 20000
	// maxPageBytes is the largest one page of an export may be
	maxPageBytes = 5 << 20
)

var (
	// ErrNotExport is returned for a file that isn't a Confluence space exported as HTML
	ErrNotExport = errors.New("CONFLUENCE_EXPORT_INVALID")
	// ErrUnavailable is returned when the tool being imported from can't be read from for now
	ErrUnavailable = errors.New("IMPORT_SOURCE_UNAVAILABLE")
	// ErrTooLarge is returned for an export with more in it than can be read
	ErrTooLarge = errors.New("CONFLUENCE_EXPORT_TOO_LARGE")
)

// Page is a page of another tool's space
type Page struct {
	// Ref is what other pages of the space link to it as
	Ref string
	// Parent is the Ref of the page it is under, empty for one at the top
	Parent string
	Title  string
	// Body is its content's HTML, as the other tool shows it
	Body string
	// Files are those attached to it
	Files []File
	// Editor is whether Body is already written as the rich text editor holds it, and only needs its links followed
	Editor bool
}

// File is a file attached to a page
type File struct {
	// Ref is what the page refers to it as
	Ref  string
	Name string
}

// Export is a Confluence space exported as HTML, which is a zip of a page of links to its pages, the pages, and their
// attachments
type Export struct {
	entries map[string]*zip.File
	// base is the folder of the export inside the zip
	base string
}

// OpenExport reads what a zip holds, and finds the export's list of pages. Nothing is written anywhere.
func OpenExport(source io.ReaderAt, size int64) (*Export, error) {
	archive, err := zip.NewReader(source, size)
	if err != nil {
		return nil, ErrNotExport
	}
	if len(archive.File) > maxEntries {
		return nil, ErrTooLarge
	}
	export := &Export{entries: make(map[string]*zip.File, len(archive.File))}
	index := ""
	for _, file := range archive.File {
		name := path.Clean(strings.ReplaceAll(file.Name, `\`, "/"))
		export.entries[name] = file
		// the one nearest the top, as attachments may be HTML too
		if path.Base(name) == "index.html" && (index == "" || strings.Count(name, "/") < strings.Count(index, "/")) {
			index = name
		}
	}
	if index == "" {
		return nil, ErrNotExport
	}
	export.base = path.Dir(index)

	return export, nil
}

// Read gets a file of the export by what a page calls it, unless it is larger than limit
func (e *Export) Read(ref string, limit int64) ([]byte, bool) {
	ref, _, _ = strings.Cut(ref, "?")
	file, ok := e.entries[path.Join(e.base, ref)]
	if !ok || ref == "" {
		return nil, false
	}
	content, err := file.Open()
	if err != nil {
		return nil, false
	}
	defer func() { _ = content.Close() }()
	// the sizes a zip declares aren't to be trusted
	data, err := io.ReadAll(io.LimitReader(content, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, false
	}

	return data, true
}

// Err is nil, what an export can't give is left out
func (e *Export) Err() error { return nil }

// Pages reads the pages the export lists, each after the one it is under, and no more than max of them
func (e *Export) Pages(max int) ([]Page, error) {
	data, ok := e.Read("index.html", maxPageBytes)
	if !ok {
		return nil, ErrNotExport
	}
	index, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotExport
	}

	pages := make([]Page, 0)
	seen := make(map[string]bool)
	var list func(n *html.Node, parent string, depth int) error
	list = func(n *html.Node, parent string, depth int) error {
		// the page an item of a list links to is what the lists inside that item are under
		if n.DataAtom == atom.Li {
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				ref := attr(child, "href")
				if child.DataAtom != atom.A || !strings.HasSuffix(ref, ".html") || seen[ref] {
					continue
				}
				seen[ref] = true
				page, ok := e.page(ref)
				if !ok {
					continue
				}
				if len(pages) >= max {
					return ErrTooLarge
				}
				page.Parent = parent
				if title := strings.TrimSpace(text(child)); title != "" {
					page.Title = title
				}
				pages = append(pages, page)
				parent = ref
				break
			}
		}
		if depth >= maxDepth*4 {
			return nil
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if err := list(child, parent, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := list(index, "", 0); err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, ErrNotExport
	}

	return pages, nil
}

// page reads one page of the export, its content and what is attached to it
func (e *Export) page(ref string) (Page, bool) {
	page := Page{Ref: ref, Files: make([]File, 0)}
	data, ok := e.Read(ref, maxPageBytes)
	if !ok {
		return page, false
	}
	document, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return page, false
	}

	var content *html.Node
	for n := range document.Descendants() {
		switch {
		case attr(n, "id") == "main-content":
			content = n
		case attr(n, "id") == "title-text":
			// titled "Space : Page"
			title := strings.TrimSpace(text(n))
			if _, after, found := strings.Cut(title, " : "); found {
				title = after
			}
			page.Title = title
		case n.DataAtom == atom.A && strings.HasPrefix(attr(n, "href"), "attachments/") && inGreyBox(n):
			page.Files = append(page.Files, File{Ref: attr(n, "href"), Name: strings.TrimSpace(text(n))})
		}
	}
	if content == nil {
		return page, true
	}
	var body strings.Builder
	for child := content.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&body, child); err != nil {
			return page, false
		}
	}
	page.Body = body.String()
	page.Files = slices.CompactFunc(page.Files, func(a, b File) bool { return a.Ref == b.Ref })

	return page, true
}

// inGreyBox is whether an element is in the list of what is attached, which an export puts in a box of this class
func inGreyBox(n *html.Node) bool {
	for parent := n.Parent; parent != nil; parent = parent.Parent {
		if hasClass(parent, "greybox") {
			return true
		}
	}

	return false
}

// String says what a page is, for a log or a test
func (p Page) String() string {
	return fmt.Sprintf("%s under %q: %s", p.Ref, p.Parent, p.Title)
}
