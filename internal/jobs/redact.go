package jobs

import (
	"regexp"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const redacted = "[redacted]"

var (
	// a whole address goes, as web hooks and others carry their secrets in the path
	urlPattern    = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"']+`)
	emailPattern  = regexp.MustCompile(`[^\s<>"'(),;:]+@[^\s<>"'(),;:]+\.[^\s<>"'(),;:]+`)
	bearerPattern = regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`)
	namedPattern  = regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token|api[_-]?key)("?\s*[=:]\s*"?)[^\s&,;"]+`)
)

// Redact makes an error's text safe to keep and show: the secrets given, addresses, email addresses and what looks
// like a password or token are taken out, and what is left is trimmed to thunderdome.JobErrorMaxLength
func Redact(text string, secrets ...string) string {
	text = strings.ToValidUTF8(text, "")
	for _, secret := range secrets {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, redacted)
		}
	}
	text = urlPattern.ReplaceAllString(text, "[url]")
	text = emailPattern.ReplaceAllString(text, "[email]")
	text = bearerPattern.ReplaceAllString(text, "$1 "+redacted)
	text = namedPattern.ReplaceAllString(text, "${1}${2}"+redacted)
	text = strings.Join(strings.Fields(text), " ")

	if runes := []rune(text); len(runes) > thunderdome.JobErrorMaxLength {
		text = string(runes[:thunderdome.JobErrorMaxLength])
	}

	return text
}
