package db

import "strings"

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// EscapeLike escapes LIKE wildcards so a search term matches literally, for use with ESCAPE '\'
func EscapeLike(s string) string {
	return likeEscaper.Replace(s)
}
