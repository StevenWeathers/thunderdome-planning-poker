package wikiimport

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/net/html"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// maxTotalBodyBytes is the most the pages of one import may hold together
const maxTotalBodyBytes = 100 << 20

// ErrSkip is what a Store answers for an image or file it can't take, which the import goes on without
var ErrSkip = errors.New("SKIP")

// Store keeps what an import brings with its pages, and says where each is read from
type Store interface {
	Image(ctx context.Context, data []byte) (string, error)
	File(ctx context.Context, name string, data []byte) (string, error)
}

// Source is where the pages of an import and what is attached to them are read from
type Source interface {
	// Pages gives no more than max pages, each after the one it is under
	Pages(max int) ([]Page, error)
	// Read gets an image or file by what a page calls it, unless it is larger than limit
	Read(ref string, limit int64) ([]byte, bool)
	// Err is what stopped the reading, nil while what can't be read is only left out
	Err() error
}

// Skipper is a Source that can say what it had to leave out of its pages
type Skipper interface {
	Skipped() (databases []string, blocks int)
}

// Options are the limits of an import, and how its pages are addressed
type Options struct {
	MaxPages     int
	MaxFileBytes int64
	// PagePath is where a page of the wiki is read
	PagePath func(pageID string) string
}

// builder keeps what has been stored, so that what two pages show is stored once
type builder struct {
	ctx     context.Context
	source  Source
	store   Store
	options Options
	result  thunderdome.WikiImportResult
	// by ref, the address of what was stored and empty for what was skipped
	images map[string]string
	files  map[string]string
	// the first failure to store, which stops the import
	err error
}

// Build reads the pages of a source, stores their images and files, and gives them ready to be saved
func Build(ctx context.Context, source Source, store Store, options Options,
) ([]thunderdome.WikiImportPage, thunderdome.WikiImportResult, error) {
	b := &builder{ctx: ctx, source: source, store: store, options: options,
		images: make(map[string]string), files: make(map[string]string)}
	b.result.SkippedDatabases = make([]string, 0)

	found, err := source.Pages(options.MaxPages)
	if err != nil {
		return nil, b.result, err
	}
	ids := make(map[string]string, len(found))
	for _, page := range found {
		ids[page.Ref] = uuid.NewString()
	}

	pages := make([]thunderdome.WikiImportPage, 0, len(found))
	total := 0
	for _, page := range found {
		if err := ctx.Err(); err != nil {
			return nil, b.result, err
		}
		body, err := b.body(page, ids)
		if err == nil {
			err = source.Err()
		}
		if err != nil {
			return nil, b.result, err
		}
		if len(body) > thunderdome.WikiPageMaxBytes {
			body = ""
			b.result.EmptiedPages++
		}
		if total += len(body); total > maxTotalBodyBytes {
			return nil, b.result, ErrTooLarge
		}
		pages = append(pages, thunderdome.WikiImportPage{
			ID: ids[page.Ref], ParentID: ids[page.Parent], Title: title(page), BodyHTML: body,
		})
	}
	b.result.Pages = len(pages)
	if skipper, ok := source.(Skipper); ok {
		databases, blocks := skipper.Skipped()
		b.result.SkippedDatabases = append(b.result.SkippedDatabases, databases...)
		b.result.SkippedBlocks = blocks
	}

	return pages, b.result, nil
}

// body converts a page's content, and lists after it the files attached that the content doesn't show
func (b *builder) body(page Page, ids map[string]string) (string, error) {
	names := make(map[string]string, len(page.Files))
	for _, file := range page.Files {
		names[bare(file.Ref)] = file.Name
	}
	shown := make(map[string]bool)

	convert := Convert
	if page.Editor {
		convert = Rewrite
	}
	body, err := convert(page.Body, Links{
		Image: func(src string) (string, bool) {
			if external(src) {
				return src, true
			}
			url := b.image(bare(src))
			if url != "" {
				shown[bare(src)] = true
			}
			return url, url != ""
		},
		Link: func(href string) (string, bool) {
			if external(href) {
				return href, true
			}
			ref, _, _ := strings.Cut(href, "#")
			if id, ok := ids[ref]; ok {
				return b.options.PagePath(id), true
			}
			if name, ok := names[bare(href)]; ok {
				url := b.file(bare(href), name)
				shown[bare(href)] = true
				return url, url != ""
			}
			return "", false
		},
	})
	if err != nil {
		return "", err
	}

	var attached strings.Builder
	for _, file := range page.Files {
		ref := bare(file.Ref)
		if shown[ref] {
			continue
		}
		if url := b.file(ref, file.Name); url != "" {
			_, _ = fmt.Fprintf(&attached, `<li><a href="%s">%s</a></li>`,
				html.EscapeString(url), html.EscapeString(file.Name))
		}
	}
	if attached.Len() > 0 {
		body += "<ul>" + attached.String() + "</ul>"
	}

	return body, b.err
}

func (b *builder) image(ref string) string {
	url, stored := b.images[ref]
	if stored || b.err != nil {
		return url
	}
	data, ok := b.source.Read(ref, thunderdome.ProjectImageMaxBytes)
	if ok {
		url = b.kept(b.store.Image(b.ctx, data))
	}
	b.images[ref] = url
	if url == "" {
		b.result.SkippedImages++
	} else {
		b.result.Images++
	}

	return url
}

func (b *builder) file(ref string, name string) string {
	url, stored := b.files[ref]
	if stored || b.err != nil {
		return url
	}
	if name == "" {
		name = path.Base(ref)
	}
	data, ok := b.source.Read(ref, b.options.MaxFileBytes)
	if ok {
		url = b.kept(b.store.File(b.ctx, name, data))
	}
	b.files[ref] = url
	if url == "" {
		b.result.SkippedFiles++
	} else {
		b.result.Files++
	}

	return url
}

// kept is the address of what was stored, empty when it wasn't
func (b *builder) kept(url string, err error) string {
	if err != nil {
		if !errors.Is(err, ErrSkip) {
			b.err = err
		}
		return ""
	}

	return url
}

// title is the page's, cut to the length a wiki page's may be
func title(page Page) string {
	name := strings.TrimSpace(strings.ToValidUTF8(page.Title, ""))
	if name == "" {
		name = strings.TrimSuffix(path.Base(page.Ref), ".html")
	}
	if utf8.RuneCountInString(name) > thunderdome.WikiPageTitleMaxLength {
		name = string([]rune(name)[:thunderdome.WikiPageTitleMaxLength])
	}

	return name
}

// bare is a reference without what is asked of it after its path
func bare(ref string) string {
	ref, _, _ = strings.Cut(ref, "#")
	ref, _, _ = strings.Cut(ref, "?")

	return ref
}

// external is whether an address leads somewhere of its own, outside what is being imported
func external(address string) bool {
	lower := strings.ToLower(address)

	return strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "mailto:")
}
