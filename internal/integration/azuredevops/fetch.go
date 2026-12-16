package azuredevops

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

// errTemporary marks an answer that may be different later
var errTemporary = errors.New("temporarily unavailable")

// where a file is kept: the project, by name or ID, is optional, and what follows the organization is all there is
var attachmentPath = regexp.MustCompile(`^(?:/[^/]+)?/_apis/wit/attachments/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})$`)

// attachment is the address of a file an organization holds, without anything that came after it, empty for any other
func attachment(site *url.URL, address string) string {
	target, err := url.Parse(address)
	if err != nil || target.User != nil || !sameOrigin(target, site) {
		return ""
	}
	prefix := strings.TrimRight(site.EscapedPath(), "/")
	path := target.EscapedPath()
	if !strings.HasPrefix(path, prefix+"/") || !attachmentPath.MatchString(strings.TrimPrefix(path, prefix)) {
		return ""
	}

	return target.Scheme + "://" + target.Host + path
}

func sameOrigin(a *url.URL, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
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

// Fetch gets a file that is attached to a work item, or that a description shows. The token goes only to the
// organization's own address, and nothing off it is fetched at all.
func (c *client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	address := attachment(c.site, fileURL)
	if address == "" {
		return nil, thunderdome.ErrFetchForeign
	}
	authorization, err := c.authorization(ctx)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		address+"?download=true&api-version="+apiVersion, nil)
	if err != nil {
		return nil, thunderdome.ErrFetchUnavailable
	}
	req.Header.Set("User-Agent", "Thunderdome")
	req.Header.Set("Authorization", authorization)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	switch {
	case res.StatusCode == http.StatusOK && !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html"):
	// the page to sign in at is what a token that isn't taken is answered with
	case res.StatusCode == http.StatusNonAuthoritativeInfo, res.StatusCode == http.StatusUnauthorized,
		res.StatusCode == http.StatusOK:
		return nil, thunderdome.ErrConnectionUnauthorized
	default:
		return nil, statusError(res.StatusCode)
	}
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

// statusError says what a refusal means for a file
func statusError(status int) error {
	if status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout {
		return fmt.Errorf("azure devops answered %d: %w", status, errTemporary)
	}

	return thunderdome.ErrFetchUnavailable
}

// IsTemporary reports whether asking for a file again later may work
func (c *client) IsTemporary(err error) bool {
	return errors.Is(err, errTemporary) || (err != nil && !decided(err))
}

// decided is for the errors that say what happened, anything else is a failure to reach Azure DevOps at all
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
