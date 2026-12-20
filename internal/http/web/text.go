package web

import (
	"regexp"
	"strings"
)

// for logging purposes sanitize strings by removing new lines
func SanitizeForLogs(unescapedInput string) string {
	escapedString := strings.ReplaceAll(unescapedInput, "\n", "")
	escapedString = strings.ReplaceAll(escapedString, "\r", "")
	return escapedString
}

// ContainsLink checks if the input string contains a link
func ContainsLink(input string) bool {
	urlPattern := `((http|https):\/\/[a-zA-Z0-9\-._~:/?#[\]@!$&'()*+,;=]+)`

	re := regexp.MustCompile(urlPattern)

	return re.MatchString(input)
}
