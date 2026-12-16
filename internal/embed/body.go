package embed

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Links finds the links the embeds of a page's body hold, each once, in the order they come
func Links(bodyHTML string) []string {
	links := make([]string, 0)
	if !strings.Contains(bodyHTML, Language) {
		return links
	}
	seen := make(map[string]bool)
	tokens := html.NewTokenizer(strings.NewReader(bodyHTML))
	inEmbed := false
	var text strings.Builder
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return links
		case html.StartTagToken:
			name, hasAttr := tokens.TagName()
			if string(name) != "pre" || !hasAttr {
				continue
			}
			inEmbed, text = false, strings.Builder{}
			for {
				key, value, more := tokens.TagAttr()
				if string(key) == "data-language" && string(value) == Language {
					inEmbed = true
				}
				if !more {
					break
				}
			}
		case html.TextToken:
			if inEmbed {
				text.Write(tokens.Text())
			}
		case html.EndTagToken:
			if name, _ := tokens.TagName(); string(name) == "pre" && inEmbed {
				inEmbed = false
				if link := firstLine(text.String()); link != "" && !seen[link] {
					seen[link] = true
					links = append(links, link)
				}
			}
		}
	}
}

// firstLine is the link an embed holds, which is the text of its block
func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}

	return ""
}

// ForBody says where each embed of a page's body is shown from, leaving out the links that aren't allowed
func (p *Policy) ForBody(bodyHTML string) []Result {
	results := make([]Result, 0)
	if !p.Enabled() {
		return results
	}
	for _, link := range Links(bodyHTML) {
		if result, ok := p.Resolve(link); ok {
			results = append(results, result)
		}
	}

	return results
}

// LinksInMarkdown writes the link of each embed in place of its fenced block, as an export is read where no frame is
func LinksInMarkdown(source string) string {
	if !strings.Contains(source, Language) {
		return source
	}
	lines := strings.SplitAfter(source, "\n")
	var out strings.Builder
	for i := 0; i < len(lines); i++ {
		fence, ok := embedFence(lines[i])
		if !ok {
			out.WriteString(lines[i])
			continue
		}
		end := -1
		for j := i + 1; j < len(lines); j++ {
			if closes(lines[j], fence) {
				end = j
				break
			}
		}
		link := ""
		if end > 0 {
			link = firstLine(strings.Join(lines[i+1:end], ""))
		}
		if parsed, err := url.Parse(link); end < 0 || err != nil || parsed.Scheme != "https" || parsed.Host == "" ||
			strings.ContainsAny(link, " ()[]<>") {
			out.WriteString(lines[i])
			continue
		}
		out.WriteString("[" + link + "](" + link + ")")
		if strings.HasSuffix(lines[end], "\n") {
			out.WriteString("\n")
		}
		i = end
	}

	return out.String()
}

// embedFence reads the opening of a fenced block of an embed, which is its run of backticks or tildes
func embedFence(line string) (string, bool) {
	line = strings.TrimRight(line, "\r\n")
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return "", false
	}
	fence := strings.TrimLeft(trimmed, string(trimmed[0]))
	run := trimmed[:len(trimmed)-len(fence)]
	if len(run) < 3 || strings.TrimSpace(fence) != Language {
		return "", false
	}

	return run, true
}

func closes(line string, fence string) bool {
	trimmed := strings.TrimSpace(line)

	return len(trimmed) >= len(fence) && strings.Trim(trimmed, fence[:1]) == ""
}
