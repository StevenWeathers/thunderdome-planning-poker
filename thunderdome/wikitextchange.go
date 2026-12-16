package thunderdome

import "unicode/utf8"

// WikiTextChange is how far a text was changed, in characters: the length of what lies between the start and the end
// that the two share, in the longer of them. Text swapped for other text of the same length counts in full, which a
// comparison of lengths would miss. Changes in two places count what is between them as well, so it never says less
// was changed than was.
func WikiTextChange(before string, after string) int {
	if before == after {
		return 0
	}
	shorter := min(len(before), len(after))
	start := 0
	for start < shorter && before[start] == after[start] {
		start++
	}
	// not within a character, the first bytes of which two may share
	for start > 0 && start < len(before) && !utf8.RuneStart(before[start]) {
		start--
	}
	end := 0
	for end < shorter-start && before[len(before)-1-end] == after[len(after)-1-end] {
		end++
	}
	for end > 0 && !utf8.RuneStart(before[len(before)-end]) {
		end--
	}

	return max(utf8.RuneCountInString(before[start:len(before)-end]), utf8.RuneCountInString(after[start:len(after)-end]))
}

// WikiPageTextChange is WikiTextChange of a page, which is its HTML and its Markdown
func WikiPageTextChange(beforeHTML string, beforeMarkdown string, afterHTML string, afterMarkdown string) int {
	return WikiTextChange(beforeHTML, afterHTML) + WikiTextChange(beforeMarkdown, afterMarkdown)
}
