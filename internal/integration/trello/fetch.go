package trello

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most places a file may be sent on to, the first being Trello's own
const maxHops = 3

// errTemporary marks an answer that may be different later
var errTemporary = errors.New("temporarily unavailable")

// where Trello keeps a file uploaded to a card
var uploadPath = regexp.MustCompile(`^/1(/cards/[0-9A-Za-z]+/attachments/[0-9A-Za-z]+/(download|previews)/.+)$`)

// download is where a file uploaded to a card is asked for. Its address is on the site, and it is only given to a signed
// call of the API.
func (c *client) download(address string) (*url.URL, bool) {
	target, err := url.Parse(address)
	if err != nil || target.User != nil || target.Scheme != "https" {
		return nil, false
	}
	api, err := url.Parse(c.api)
	if err != nil || (!sameOrigin(target, c.site) && !sameOrigin(target, api)) {
		return nil, false
	}
	// the path is matched as it was written, so that nothing escaped can lead out of the card's files
	found := uploadPath.FindStringSubmatch(target.EscapedPath())
	if found == nil || strings.Contains(target.Path, "..") {
		return nil, false
	}
	asked, err := url.Parse(c.api + found[1])
	if err != nil {
		return nil, false
	}

	return asked, true
}

// copyable reports whether an address is of a file Trello itself holds, as only those are copied
func (c *client) copyable(address string) bool {
	_, ok := c.download(address)

	return ok
}

// Fetch gets a file uploaded to a card, with the person's key and token. They go only to Trello's API, as the address is
// one a person could have written in a description, and a file it sends on to elsewhere is asked for without them.
func (c *client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	target, ok := c.download(fileURL)
	if !ok {
		return nil, thunderdome.ErrFetchForeign
	}
	api, err := url.Parse(c.api)
	if err != nil {
		return nil, thunderdome.ErrFetchUnavailable
	}
	authorization, err := c.authorization(ctx)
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
		if sameOrigin(target, api) {
			req.Header.Set("Authorization", authorization)
		}
		res, err := manual.Do(req)
		if err != nil {
			return nil, err
		}

		switch {
		case res.StatusCode >= 300 && res.StatusCode < 400 && res.Header.Get("Location") != "":
			next, err := target.Parse(res.Header.Get("Location"))
			_ = res.Body.Close()
			// only over HTTPS, so that nothing can be read or swapped on the way
			if err != nil || next.Scheme != "https" {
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

// decided is for the errors that say what happened, anything else is a failure to reach Trello at all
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

// statusError says what a refusal means for a file, which never says that the token is wrong, as Trello turns away a
// file of a board the token may not see in the same way
func statusError(status int) error {
	if status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout {
		return fmt.Errorf("trello answered %d: %w", status, errTemporary)
	}

	return thunderdome.ErrFetchUnavailable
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
