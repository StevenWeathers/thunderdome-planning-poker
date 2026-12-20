// Package wikiexport lays the pages of a wiki out as the files of a zip, and points their links at each other
package wikiexport

import (
	"bytes"
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AssetsDir holds the images and files, apart from the pages
const AssetsDir = "_assets"

const (
	uuidPattern = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`
	// maxNameRunes keeps the names of folders and files short enough for the tools that open the zip
	maxNameRunes = 80
	maxExtRunes  = 16
)

var (
	unsafeName = regexp.MustCompile(`[\x00-\x1f\x7f/\\:*?"<>|]+`)
	// fileAddress is the address of an image or file of a wiki, as a page has it, whatever the instance puts before /api, which goes with it
	fileAddress = regexp.MustCompile(`[^\s"'()<>]*?/api/[^"'\s)<>]*?/wiki/(files|attachments)/(` + uuidPattern + `)`)
	// pageLink is a Markdown link to a page of a wiki, with what it shows and the page's ID
	pageLink = regexp.MustCompile(`\[([^\]]*)\]\([^)\s]*?/wiki/(` + uuidPattern + `)(?:[#?][^)\s]*)?(?:\s+"[^"]*")?\)`)
	imageExt = map[string]string{
		"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp",
	}
)

// Entry is a page and where it goes in the zip
type Entry struct {
	Page *thunderdome.WikiPageSummary
	// Path is that of its Markdown file, under which its subpages' folder is
	Path string
}

// Paths says where in the zip what a page can point to is
type Paths struct {
	// Pages is by page ID
	Pages map[string]string
	// Files is by image or file ID
	Files map[string]string
}

// name makes a title into one that a folder or file can have
func name(title string) string {
	cleaned := strings.TrimSpace(unsafeName.ReplaceAllString(title, "-"))
	if runes := []rune(cleaned); len(runes) > maxNameRunes {
		cleaned = string(runes[:maxNameRunes])
	}
	// a name of dots alone, or ending in one, is trouble for some systems
	cleaned = strings.Trim(strings.TrimSpace(cleaned), ".")
	if cleaned == "" {
		return "Untitled"
	}

	return cleaned
}

// Layout puts a page, and those below it, or every page when no ID is given, in folders that follow the tree. A page
// with subpages has a folder named like it beside its file. Pages given in order among their siblings stay so, and
// the second of two sharing a name is numbered.
func Layout(pages []*thunderdome.WikiPageSummary, rootID string) []Entry {
	return LayoutAs(pages, rootID, ".md")
}

// LayoutAs is Layout with the files named with the extension, which is .md or .html
func LayoutAs(pages []*thunderdome.WikiPageSummary, rootID string, ext string) []Entry {
	return layout(pages, rootID, ext)
}

// layout is LayoutAs, keeping the reserved names, without their extension, from the top pages
func layout(pages []*thunderdome.WikiPageSummary, rootID string, ext string, reserved ...string) []Entry {
	children := make(map[string][]*thunderdome.WikiPageSummary)
	byID := make(map[string]*thunderdome.WikiPageSummary, len(pages))
	var tops []*thunderdome.WikiPageSummary
	for _, page := range pages {
		byID[page.ID] = page
		if page.ParentID == nil {
			tops = append(tops, page)
		} else {
			children[*page.ParentID] = append(children[*page.ParentID], page)
		}
	}
	if rootID != "" {
		root, found := byID[rootID]
		if !found {
			return nil
		}
		tops = []*thunderdome.WikiPageSummary{root}
	}

	entries := make([]Entry, 0, len(pages))
	var place func(siblings []*thunderdome.WikiPageSummary, dir string, taken map[string]bool)
	place = func(siblings []*thunderdome.WikiPageSummary, dir string, taken map[string]bool) {
		for _, page := range siblings {
			base := name(page.Title)
			unique := base
			for number := 2; taken[strings.ToLower(unique)]; number++ {
				unique = base + " (" + itoa(number) + ")"
			}
			taken[strings.ToLower(unique)] = true
			entries = append(entries, Entry{Page: page, Path: dir + unique + ext})
			if below := children[page.ID]; len(below) > 0 {
				place(below, dir+unique+"/", map[string]bool{})
			}
		}
	}
	// the images and files have the folder the top pages would otherwise be able to take, and the summary its file
	taken := map[string]bool{strings.ToLower(AssetsDir): true, summaryName: true}
	for _, kept := range reserved {
		taken[kept] = true
	}
	place(tops, "", taken)

	return entries
}

func itoa(number int) string {
	digits := []byte{}
	for ; number > 0; number /= 10 {
		digits = append([]byte{byte('0' + number%10)}, digits...)
	}

	return string(digits)
}

// FilePath is where an image or file goes in the zip, which is alone in its folder when it has a name of its own
func FilePath(file *thunderdome.WikiExportFile) string {
	if file.Image {
		ext, ok := imageExt[file.ContentType]
		if !ok {
			ext = ".img"
		}

		return AssetsDir + "/images/" + file.ID + ext
	}

	return AssetsDir + "/files/" + file.ID + "/" + fileName(file.Name)
}

// fileName is name for a file, which keeps its extension when it is cut short, as what opens it goes by that
func fileName(original string) string {
	ext := unsafeName.ReplaceAllString(path.Ext(original), "-")
	length := len([]rune(ext))
	if length < 2 || length > maxExtRunes || len([]rune(original)) <= maxNameRunes {
		return name(original)
	}
	base := []rune(strings.TrimSuffix(original, path.Ext(original)))

	return name(string(base[:min(len(base), maxNameRunes-length)])) + ext
}

// relative is how a file of the zip is reached from another, as a link has it
func relative(from string, to string) string {
	up := strings.Count(path.Dir(from), "/") + 1
	if path.Dir(from) == "." {
		up = 0
	}
	target := to
	if up > 0 {
		target = strings.Repeat("../", up) + to
	}
	segments := strings.Split(target, "/")
	for i, segment := range segments {
		if segment != ".." {
			segments[i] = url.PathEscape(segment)
		}
	}

	return strings.Join(segments, "/")
}

// Rewrite points the Markdown of the page at from to the files it shows and the pages it links to, which are in the
// zip. Links to pages that aren't in it are left as the text they showed.
func Rewrite(markdown string, from string, paths Paths) string {
	markdown = pageLink.ReplaceAllStringFunc(markdown, func(link string) string {
		found := pageLink.FindStringSubmatch(link)
		if to, ok := paths.Pages[found[2]]; ok {
			return "[" + found[1] + "](" + relative(from, to) + ")"
		}

		return found[1]
	})

	return fileAddress.ReplaceAllStringFunc(markdown, func(address string) string {
		found := fileAddress.FindStringSubmatch(address)
		if to, ok := paths.Files[found[2]]; ok {
			return relative(from, to)
		}

		return address
	})
}

// FileRefs gets the IDs of the images and files that the Markdown shows or links to
func FileRefs(markdown string) []string {
	var ids []string
	for _, found := range fileAddress.FindAllStringSubmatch(markdown, -1) {
		ids = append(ids, found[2])
	}

	return ids
}

// FrontMatter is the title and icon of a page, to go before its Markdown. It is YAML, whose strings JSON writes.
func FrontMatter(title string, icon string) string {
	var out bytes.Buffer
	out.WriteString("---\n")
	write := func(key string, value string) {
		var quoted bytes.Buffer
		encoder := json.NewEncoder(&quoted)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(value)
		out.WriteString(key + ": " + strings.TrimSpace(quoted.String()) + "\n")
	}
	write("title", title)
	if icon != "" {
		write("icon", icon)
	}
	out.WriteString("---\n\n")

	return out.String()
}
