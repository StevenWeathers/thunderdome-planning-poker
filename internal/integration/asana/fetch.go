package asana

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

// the address a file is known by, which is Asana's own for it
var attachmentPath = regexp.MustCompile(`^/attachments/([0-9]{1,32})$`)

// file is the attachment's gid, when the address is of one on Asana's API
func (c *client) file(address string) (string, bool) {
	target, err := url.Parse(address)
	api, apiErr := url.Parse(c.api)
	if err != nil || apiErr != nil || target.User != nil || target.RawQuery != "" || target.Fragment != "" ||
		!strings.EqualFold(target.Scheme, api.Scheme) || !strings.EqualFold(target.Host, api.Host) {
		return "", false
	}
	found := attachmentPath.FindStringSubmatch(strings.TrimPrefix(target.EscapedPath(), api.EscapedPath()))
	if found == nil || !strings.HasPrefix(target.EscapedPath(), api.EscapedPath()) {
		return "", false
	}

	return found[1], true
}

// Fetch gets a file attached to a task. Asana gives a short-lived address to download it from, which is asked for when
// it is wanted and needs no token, so the token goes only to Asana's API.
func (c *client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	gid, ok := c.file(fileURL)
	if !ok {
		return nil, thunderdome.ErrFetchForeign
	}

	var found struct {
		DownloadURL string `json:"download_url"`
		Size        int64  `json:"size"`
	}
	if _, err := c.get(ctx, "/attachments/"+gid, url.Values{"opt_fields": {"download_url,size"}}, &found); err != nil {
		var limited *thunderdome.RateLimitedError
		switch {
		case errors.As(err, &limited):
			return nil, fmt.Errorf("asana is busy: %w", errTemporary)
		case errors.Is(err, errNotFound):
			return nil, thunderdome.ErrFetchUnavailable
		}

		return nil, err
	}
	if found.DownloadURL == "" {
		return nil, thunderdome.ErrFetchUnavailable
	}
	if found.Size > maxBytes {
		return nil, thunderdome.ErrFetchTooLarge
	}
	// only over HTTPS, so that nothing can be read or swapped on the way
	target, err := url.Parse(found.DownloadURL)
	if err != nil || target.Scheme != "https" {
		return nil, thunderdome.ErrFetchUnavailable
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, thunderdome.ErrFetchUnavailable
	}
	req.Header.Set("User-Agent", "Thunderdome")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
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
		return fmt.Errorf("asana answered %d: %w", status, errTemporary)
	}

	return thunderdome.ErrFetchUnavailable
}

// IsTemporary reports whether asking for a file again later may work
func (c *client) IsTemporary(err error) bool {
	return errors.Is(err, errTemporary) || (err != nil && !decided(err))
}

// decided is for the errors that say what happened, anything else is a failure to reach Asana at all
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
