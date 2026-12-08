package sanitize

import (
	"regexp"
	"slices"
	"strings"
)

// mentionPattern finds the people mentioned in sanitized HTML, where text can't pass itself off as a tag
var mentionPattern = regexp.MustCompile(
	`<span[^>]*\sdata-mention="([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})"`)

// MentionedUserIDs gets the IDs of the people mentioned in HTML the rich text policy has sanitized, each once and
// lower case, and no more than max of them
func MentionedUserIDs(html string, max int) []string {
	ids := make([]string, 0)
	for _, match := range mentionPattern.FindAllStringSubmatch(html, -1) {
		id := strings.ToLower(match[1])
		if len(ids) < max && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	return ids
}
