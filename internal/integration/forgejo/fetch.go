package forgejo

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

// the most redirects within the site that are followed
const maxHops = 3

// errTemporary marks an answer that may be different later
var errTemporary = errors.New("temporarily unavailable")

// Fetch gets a file from Forgejo with the person's credentials, such as an image a description shows. The token goes only
// to the site's own address, as the address is one a person could have written in a description, and nothing off the
// site is fetched at all.
func (c *client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	site, err := url.Parse(c.web)
	if err != nil {
		return nil, thunderdome.ErrFetchUnavailable
	}
	target, err := url.Parse(fileURL)
	if err != nil || !sameOrigin(target, site) {
		return nil, thunderdome.ErrFetchForeign
	}
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, err
	}

	// redirects are followed here, one at a time, and only within the site
	manual := *c.http
	manual.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	for range maxHops + 1 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, thunderdome.ErrFetchUnavailable
		}
		req.Header.Set("User-Agent", "Thunderdome")
		req.Header.Set("Authorization", "token "+token)
		res, err := manual.Do(req)
		if err != nil {
			return nil, err
		}

		switch {
		case res.StatusCode >= 300 && res.StatusCode < 400 && res.Header.Get("Location") != "":
			next, err := target.Parse(res.Header.Get("Location"))
			_ = res.Body.Close()
			if err != nil || !sameOrigin(next, site) {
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

// IsTemporary reports whether asking for a file again later may work
func (c *client) IsTemporary(err error) bool {
	return errors.Is(err, errTemporary) || (err != nil && !decided(err))
}

// decided is for the errors that say what happened, anything else is a failure to reach Forgejo at all
func decided(err error) bool {
	for _, known := range []error{
		thunderdome.ErrFetchUnavailable, thunderdome.ErrFetchForeign, thunderdome.ErrFetchTooLarge,
		thunderdome.ErrConnectionUnauthorized,
	} {
		if errors.Is(err, known) {
			return true
		}
	}

	return false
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

// statusError says what a refusal means for a file. A web page of Forgejo's doesn't always take tokens the way its API
// does, so a refusal there never says that the token is wrong.
func statusError(status int) error {
	if status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout {
		return fmt.Errorf("forgejo answered %d: %w", status, errTemporary)
	}

	return thunderdome.ErrFetchUnavailable
}

// copyable reports whether an address is of an image Forgejo itself holds, as only those are copied
func copyable(site *url.URL, address string) bool {
	target, err := url.Parse(address)

	return err == nil && sameOrigin(target, site)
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
