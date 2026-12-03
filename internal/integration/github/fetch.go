package github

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

// the most places a file may be sent on to, the first being GitHub's own site
const maxHops = 3

// errTemporary marks an answer that may be different later
var errTemporary = errors.New("temporarily unavailable")

// Fetch gets a file from GitHub with the person's credentials, such as an image a description shows. The token goes
// only to the site's own address, as the address is one a person could have written in a description. On github.com
// the files of the site are kept at githubusercontent.com, whose addresses are signed, so they are fetched without it.
func (c *client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	site, err := url.Parse(c.web)
	if err != nil {
		return nil, thunderdome.ErrFetchUnavailable
	}
	target, err := url.Parse(fileURL)
	if err != nil || !fetchable(site, target) {
		return nil, thunderdome.ErrFetchForeign
	}
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, err
	}

	// redirects are followed here, one at a time, deciding for each whether the token goes with it
	manual := *c.http
	manual.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	for range maxHops + 1 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, thunderdome.ErrFetchUnavailable
		}
		req.Header.Set("User-Agent", "Thunderdome")
		if sameOrigin(target, site) {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := manual.Do(req)
		if err != nil {
			return nil, err
		}

		switch {
		case res.StatusCode >= 300 && res.StatusCode < 400 && res.Header.Get("Location") != "":
			next, err := target.Parse(res.Header.Get("Location"))
			_ = res.Body.Close()
			// off the site only over HTTPS, so that nothing can be read or swapped on the way
			if err != nil || !fetchable(site, next) || (!sameOrigin(next, site) && next.Scheme != "https") {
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

// decided is for the errors that say what happened, anything else is a failure to reach GitHub at all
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

// statusError says what a refusal means for a file. A web page of GitHub's doesn't take tokens the way its API does, so
// a refusal there never says that the token is wrong.
func statusError(status int) error {
	if status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout {
		return fmt.Errorf("github answered %d: %w", status, errTemporary)
	}

	return thunderdome.ErrFetchUnavailable
}

// copyable reports whether an address is of an image GitHub itself holds, as only those are copied
func copyable(site *url.URL, address string) bool {
	target, err := url.Parse(address)

	return err == nil && fetchable(site, target)
}

// fetchable reports whether a file may be asked for: those on the site, and on github.com those of its file hosts. The
// proxy that shows other sites' images isn't one, as what it holds is not GitHub's.
func fetchable(site *url.URL, target *url.URL) bool {
	if sameOrigin(target, site) {
		return true
	}
	host := strings.ToLower(target.Hostname())

	return strings.EqualFold(site.Hostname(), "github.com") && target.Scheme == "https" &&
		strings.HasSuffix(host, ".githubusercontent.com") && host != "camo.githubusercontent.com"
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
