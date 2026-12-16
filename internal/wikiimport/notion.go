package wikiimport

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/markdown"
)

const (
	// maxNotionParts is the most zips inside the export's zip that are read, which Notion splits large exports into
	maxNotionParts = 50
	// maxSkippedNames is the most names of what was left out that are kept to be told
	maxSkippedNames = 50
	// maxNotionPartBytes and maxNotionTotalBytes are the most a zip inside the export, and all of them, may hold
	maxNotionPartBytes  = 512 << 20
	maxNotionTotalBytes = 1 << 30
)

// ErrNotNotionExport is returned for a file that isn't a Notion export of Markdown and CSV or of HTML
var ErrNotNotionExport = errors.New("NOTION_EXPORT_INVALID")

// notionID is the 32 characters of an ID that Notion adds to the name of every page and folder it exports
var notionID = regexp.MustCompile(`\s[0-9a-f]{32}$`)

type notionFile struct {
	file *zip.File
}

// NotionExport is a Notion workspace or page exported as Markdown and CSV, or as HTML, which is a zip of a file for
// each page, a folder of the same name for what is under it, and the images and files they show. Notion often wraps
// the zip in another, and splits a large export between several zips inside it.
type NotionExport struct {
	files map[string]notionFile
	// temp are the zips found inside the one uploaded, which are kept on disk while the export is read
	temp      []*os.File
	databases []string
	blocks    int
	partBytes int64
}

// OpenNotion reads what a zip holds. Nothing is written but the zips inside it, to temporary files that Close removes.
func OpenNotion(source io.ReaderAt, size int64) (*NotionExport, error) {
	export := &NotionExport{files: make(map[string]notionFile)}
	archive, err := zip.NewReader(source, size)
	if err != nil {
		return nil, ErrNotNotionExport
	}
	if err := export.add(archive, true); err != nil {
		export.Close()
		return nil, err
	}
	if !slices.ContainsFunc(slices.Collect(mapKeys(export.files)), isPage) {
		export.Close()
		return nil, ErrNotNotionExport
	}

	return export, nil
}

func mapKeys(files map[string]notionFile) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for name := range files {
			if !yield(name) {
				return
			}
		}
	}
}

func (e *NotionExport) add(archive *zip.Reader, outer bool) error {
	for _, file := range archive.File {
		if len(e.files) >= maxEntries {
			return ErrTooLarge
		}
		name := path.Clean(strings.ReplaceAll(file.Name, `\`, "/"))
		if file.FileInfo().IsDir() || strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if outer && strings.EqualFold(path.Ext(name), ".zip") {
			if len(e.temp) >= maxNotionParts {
				return ErrTooLarge
			}
			if err := e.addPart(file); err != nil {
				return err
			}
			continue
		}
		e.files[name] = notionFile{file: file}
	}

	return nil
}

// addPart reads a zip inside the export, which is made of what the zip holds
func (e *NotionExport) addPart(file *zip.File) error {
	content, err := file.Open()
	if err != nil {
		return ErrNotNotionExport
	}
	defer func() { _ = content.Close() }()
	part, err := os.CreateTemp("", "wiki-import-part-*.zip")
	if err != nil {
		return fmt.Errorf("make notion part error: %w", err)
	}
	e.temp = append(e.temp, part)
	// the size a zip declares isn't to be trusted
	limit := int64(file.UncompressedSize64)
	if limit > maxNotionPartBytes || e.partBytes+limit > maxNotionTotalBytes {
		return ErrTooLarge
	}
	e.partBytes += limit
	written, err := io.Copy(part, io.LimitReader(content, limit+1))
	if err != nil {
		return ErrNotNotionExport
	}
	if written > limit {
		return ErrNotNotionExport
	}
	archive, err := zip.NewReader(part, written)
	if err != nil {
		return ErrNotNotionExport
	}

	return e.add(archive, false)
}

// Close removes what was kept on disk while the export was read
func (e *NotionExport) Close() {
	for _, part := range e.temp {
		_ = part.Close()
		_ = os.Remove(part.Name())
	}
	e.temp = nil
}

// Read gets a file of the export by its path, unless it is larger than limit
func (e *NotionExport) Read(ref string, limit int64) ([]byte, bool) {
	entry, ok := e.files[ref]
	if !ok || ref == "" {
		return nil, false
	}
	content, err := entry.file.Open()
	if err != nil {
		return nil, false
	}
	defer func() { _ = content.Close() }()
	data, err := io.ReadAll(io.LimitReader(content, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, false
	}

	return data, true
}

// Err is nil, what an export can't give is left out
func (e *NotionExport) Err() error { return nil }

// Skipped is what the export holds that a wiki has no place for
func (e *NotionExport) Skipped() ([]string, int) { return e.databases, e.blocks }

func isPage(name string) bool {
	ext := strings.ToLower(path.Ext(name))

	return (ext == ".md" || ext == ".html") && path.Base(name) != "index.html"
}

// notionName is the name of a page or database without Notion's ID and extension
func notionName(name string) string {
	name = strings.TrimSuffix(path.Base(name), path.Ext(name))
	name = strings.TrimSuffix(name, "_all")

	return strings.TrimSpace(notionID.ReplaceAllString(name, ""))
}

// Pages reads the pages of the export, each after the one it is under, and no more than max of them. A page is under
// the page whose folder it is in, or the nearest above that has one. Databases are left out, apart from the pages
// that are in them.
func (e *NotionExport) Pages(max int) ([]Page, error) {
	names := make([]string, 0)
	for name := range e.files {
		switch {
		case isPage(name):
			names = append(names, name)
		case strings.EqualFold(path.Ext(name), ".csv"):
			if db := notionName(name); db != "" && !slices.Contains(e.databases, db) &&
				len(e.databases) < maxSkippedNames {
				e.databases = append(e.databases, db)
			}
		}
	}
	slices.Sort(e.databases)
	if len(names) == 0 {
		return nil, ErrNotNotionExport
	}
	if len(names) > max {
		return nil, ErrTooLarge
	}
	// a page is after the one it is under, which has fewer folders above it
	slices.SortFunc(names, func(a, b string) int {
		if depth := strings.Count(a, "/") - strings.Count(b, "/"); depth != 0 {
			return depth
		}
		return strings.Compare(a, b)
	})

	pages := make([]Page, 0, len(names))
	for _, name := range names {
		page, ok := e.page(name)
		if !ok {
			continue
		}
		page.Parent = e.parent(name)
		pages = append(pages, page)
	}
	if len(pages) == 0 {
		return nil, ErrNotNotionExport
	}

	return pages, nil
}

// parent is the page that the one named is under, empty for one at the top
func (e *NotionExport) parent(name string) string {
	for dir := path.Dir(name); dir != "." && dir != "/"; dir = path.Dir(dir) {
		for _, ext := range []string{".md", ".html"} {
			if _, ok := e.files[dir+ext]; ok {
				return dir + ext
			}
		}
	}

	return ""
}

// isRow is whether a page is one of a database's, which is in a folder named for it that comes with a table
func (e *NotionExport) isRow(name string) bool {
	dir := path.Dir(name)
	for _, table := range []string{dir + ".csv", dir + "_all.csv"} {
		if _, ok := e.files[table]; ok {
			return true
		}
	}

	return false
}

// page reads one page of the export
func (e *NotionExport) page(name string) (Page, bool) {
	page := Page{Ref: name, Files: make([]File, 0), Title: notionName(name)}
	data, ok := e.Read(name, maxPageBytes)
	if !ok {
		e.blocks++
		return page, false
	}

	var body string
	switch strings.ToLower(path.Ext(name)) {
	case ".md":
		title, rest := markdownTitle(string(data))
		if title != "" {
			page.Title = title
		}
		if e.isRow(name) {
			rest = properties(rest)
		}
		rendered, _, err := markdown.ToHTML(rest)
		if err != nil {
			e.blocks++
			return page, true
		}
		body = rendered
		page.Editor = true
	default:
		title, content := e.htmlPage(data)
		if title != "" {
			page.Title = title
		}
		body = content
	}

	page.Body, page.Files = e.resolve(body, path.Dir(name))

	return page, true
}

// markdownTitle splits a page's first heading from the rest of it
func markdownTitle(source string) (string, string) {
	source = strings.TrimPrefix(source, "\uFEFF")
	line, rest, _ := strings.Cut(source, "\n")
	if title, ok := strings.CutPrefix(strings.TrimSpace(line), "# "); ok {
		return strings.TrimSpace(title), strings.TrimLeft(rest, "\r\n")
	}

	return "", source
}

// properties writes the lines of "Name: value" that a database's page begins with, as a table
func properties(source string) string {
	block, rest, _ := strings.Cut(source, "\n\n")
	rows := make([]string, 0)
	for line := range strings.SplitSeq(strings.TrimSpace(block), "\n") {
		name, value, found := strings.Cut(strings.TrimRight(line, "\r"), ": ")
		if !found || strings.TrimSpace(name) == "" || len(name) > 80 {
			return source
		}
		rows = append(rows, "| "+tableCell(name)+" | "+tableCell(value)+" |")
	}
	if len(rows) == 0 {
		return source
	}

	return "| Property | Value |\n| --- | --- |\n" + strings.Join(rows, "\n") + "\n\n" + rest
}

func tableCell(text string) string {
	return strings.TrimSpace(strings.NewReplacer("|", `\|`, "\n", " ").Replace(text))
}

// htmlPage reads the title and content of a page exported as HTML
func (e *NotionExport) htmlPage(data []byte) (string, string) {
	document, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return "", ""
	}
	var title string
	var content *html.Node
	for n := range document.Descendants() {
		switch {
		case n.DataAtom == atom.H1 && hasClass(n, "page-title"):
			title = strings.TrimSpace(text(n))
		case hasClass(n, "page-body") && content == nil:
			content = n
		}
	}
	if content == nil {
		return title, ""
	}
	var body strings.Builder
	for child := content.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&body, child); err != nil {
			e.blocks++
			return title, ""
		}
	}

	return title, body.String()
}

// resolve makes the addresses a page holds the paths of what they are in the export, and lists the files it links to
func (e *NotionExport) resolve(source string, dir string) (string, []File) {
	files := make([]File, 0)
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(source), body)
	if err != nil {
		return source, files
	}
	for _, node := range nodes {
		body.AppendChild(node)
	}

	for n := range body.Descendants() {
		var key string
		switch n.DataAtom {
		case atom.Img:
			key = "src"
		case atom.A:
			key = "href"
		default:
			continue
		}
		address := attr(n, key)
		if address == "" || external(address) || strings.HasPrefix(address, "#") || strings.Contains(address, ":") {
			continue
		}
		target, _, _ := strings.Cut(address, "#")
		decoded, err := url.PathUnescape(target)
		if err != nil {
			decoded = target
		}
		resolved := path.Join(dir, decoded)
		if _, ok := e.files[resolved]; !ok {
			continue
		}
		setAttr(n, key, resolved)
		if key == "href" && !isPage(resolved) {
			if !slices.ContainsFunc(files, func(f File) bool { return f.Ref == resolved }) {
				files = append(files, File{Ref: resolved, Name: path.Base(resolved)})
			}
		}
	}

	var out strings.Builder
	for child := body.FirstChild; child != nil; child = child.NextSibling {
		if err := html.Render(&out, child); err != nil {
			return source, files
		}
	}

	return out.String(), files
}
