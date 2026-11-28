package thunderdome

import (
	"regexp"
	"strings"
)

var invalidEmailCharacters = regexp.MustCompile(`[^a-zA-Z0-9-_.@+]`)

// SanitizeEmail lowercases an email and removes the characters accounts are stored without.
// Email addressed from user input must be sent to this result, so that it only reaches the
// address the account is found and stored by.
func SanitizeEmail(email string) string {
	return invalidEmailCharacters.ReplaceAllString(strings.ToLower(email), "")
}
