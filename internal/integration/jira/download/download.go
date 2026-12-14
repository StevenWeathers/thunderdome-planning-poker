// Package download fetches files from Atlassian tools, such as the attachments of a Jira issue or a Confluence page. The
// token goes only to the tool's own site: Cloud sends attachments on to a file host, which is followed without it.
package download

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most places a file may be sent on to, the first being Jira's own
const maxHops = 3

// Get fetches a file. Only Jira's own site, which site gives, is asked at first and with credentials, as the address
// is one a person could have written in a description. Failures that asking again could change are returned as they
// are, the others as thunderdome.ErrFetchUnavailable, thunderdome.ErrFetchForeign, thunderdome.ErrFetchTooLarge or
// thunderdome.ErrConnectionUnauthorized.
func Get(ctx context.Context, client *http.Client, authorize func(*http.Request), site *url.URL, rawURL string,
	maxBytes int64,
) ([]byte, error) {
	target, err := url.Parse(rawURL)
	if err != nil || !sameOrigin(target, site) {
		return nil, thunderdome.ErrFetchForeign
	}

	// redirects are followed here, one at a time, deciding for each whether the token goes with it
	manual := *client
	manual.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	for range maxHops + 1 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, thunderdome.ErrFetchUnavailable
		}
		if sameOrigin(target, site) {
			authorize(req)
		}
		res, err := manual.Do(req)
		if err != nil {
			return nil, err
		}

		switch {
		case res.StatusCode >= 300 && res.StatusCode < 400 && res.Header.Get("Location") != "":
			next, err := target.Parse(res.Header.Get("Location"))
			_ = res.Body.Close()
			// off Jira's site only over HTTPS, so that nothing can be read or swapped on the way
			if err != nil || (!sameOrigin(next, site) && next.Scheme != "https") || next.Hostname() == "" {
				return nil, thunderdome.ErrFetchUnavailable
			}
			target = next
		case res.StatusCode == http.StatusOK:
			defer func() { _ = res.Body.Close() }()
			return read(res, maxBytes)
		default:
			_ = res.Body.Close()
			return nil, statusError(res.StatusCode)
		}
	}

	return nil, thunderdome.ErrFetchUnavailable
}

func read(res *http.Response, maxBytes int64) ([]byte, error) {
	if res.ContentLength > maxBytes {
		return nil, thunderdome.ErrFetchTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, thunderdome.ErrFetchTooLarge
	}

	return data, nil
}

func statusError(status int) error {
	switch {
	case status == http.StatusUnauthorized:
		return thunderdome.ErrConnectionUnauthorized
	case status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout:
		return fmt.Errorf("file request answered %d: %w", status, errTemporary)
	default:
		return thunderdome.ErrFetchUnavailable
	}
}

// errTemporary marks an answer that may be different later
var errTemporary = errors.New("temporarily unavailable")

// IsTemporary reports whether asking again later may work
func IsTemporary(err error) bool {
	return errors.Is(err, errTemporary) || (err != nil && !isDecided(err))
}

// isDecided is for the errors that say what happened, anything else is a failure to reach Jira at all
func isDecided(err error) bool {
	for _, decided := range []error{
		thunderdome.ErrFetchUnavailable, thunderdome.ErrFetchForeign, thunderdome.ErrFetchTooLarge,
		thunderdome.ErrConnectionUnauthorized,
	} {
		if errors.Is(err, decided) {
			return true
		}
	}

	return false
}

func sameOrigin(a *url.URL, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Hostname(), b.Hostname()) &&
		port(a) == port(b)
}

func port(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}

	return "80"
}
