package forgejo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// perPage is a page size every instance gives, as the most one may give is up to its administrator and is 50 by default
	perPage = 50
	// the longest a rate limit is waited out for, in case the instance names a time far off
	maxRetryAfter = time.Hour
	// how many things are asked of the instance at once when reading several
	concurrency = 8
)

type client struct {
	conn thunderdome.Connection
	// api is where calls go, and web is where the pages that people open are, neither with a trailing slash
	api         string
	web         string
	credentials integration.CredentialSource
	http        *http.Client
}

// apiError is an answer that no common error says anything of
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return fmt.Sprintf("forgejo answered %d: %s", e.status, e.message) }

// request calls the instance with the person's token, returning the body and the headers, which say whether there
// are further pages
func (c *client) request(ctx context.Context, method string, path string, query url.Values, body any,
) ([]byte, http.Header, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, nil, err
	}

	target := c.api + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return nil, nil, err
	}
	// the "token" scheme is the one Forgejo, Gitea and Gogs all take
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Thunderdome")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, nil, answerError(res)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("read forgejo answer: %w", err)
	}

	return raw, res.Header, nil
}

// get calls the instance and decodes the answer into out
func (c *client) get(ctx context.Context, path string, query url.Values, out any) (http.Header, error) {
	raw, header, err := c.request(ctx, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return nil, fmt.Errorf("read forgejo answer: %w", err)
		}
	}

	return header, nil
}

// answerError turns a refusal into the errors common to every tool, or an apiError for what is only the instance's
func answerError(res *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	var body struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(raw, &body)

	switch res.StatusCode {
	case http.StatusUnauthorized:
		return errors.Join(thunderdome.ErrConnectionUnauthorized, &apiError{res.StatusCode, body.Message})
	case http.StatusTooManyRequests:
		return &thunderdome.RateLimitedError{After: retryAfter(res)}
	}

	return &apiError{status: res.StatusCode, message: body.Message}
}

// retryAfter is how long the instance asks to be left alone
func retryAfter(res *http.Response) time.Duration {
	wait := time.Minute
	if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
		wait = time.Duration(seconds) * time.Second
	}

	return min(wait, maxRetryAfter)
}

// hasNext reports whether the instance says there is another page
func hasNext(header http.Header) bool {
	return strings.Contains(header.Get("Link"), `rel="next"`)
}

// pageOf reads a cursor, which is the number of a page
func pageOf(cursor string, last int) (int, error) {
	if cursor == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(cursor)
	if err != nil || page < 1 || page > last {
		return 0, thunderdome.ErrIssueSelectionInvalid
	}

	return page, nil
}

// inParallel runs call for each of n things a few at a time, returning the errors in the order of the things
func inParallel(n int, call func(i int) error) error {
	failures := make([]error, n)
	var wg sync.WaitGroup
	slots := make(chan struct{}, concurrency)
	for i := range n {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			failures[i] = call(i)
		}()
	}
	wg.Wait()

	return errors.Join(failures...)
}

type user struct {
	ID       int64  `json:"id"`
	Login    string `json:"login"`
	FullName string `json:"full_name"`
}

// Verify checks the token by asking whose it is
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var me user
	if _, err := c.get(ctx, "/user", nil, &me); err != nil {
		return thunderdome.ExternalAccount{}, err
	}

	return thunderdome.ExternalAccount{ID: strconv.FormatInt(me.ID, 10), Name: me.Login}, nil
}

// render turns markdown into HTML in the context of a repository, so that references and uploads resolve as they do
// there. Where the instance can't, the text is shown as plain paragraphs.
func (c *client) render(ctx context.Context, repository string, markdown string) (string, error) {
	if strings.TrimSpace(markdown) == "" {
		return "", nil
	}
	raw, _, err := c.request(ctx, http.MethodPost, "/markdown", nil, map[string]any{
		"Text": markdown, "Mode": "gfm", "Context": repository,
	})
	if err != nil {
		var refused *apiError
		if errors.As(err, &refused) && refused.status >= 400 && refused.status < 500 && refused.status != 401 {
			// not worth failing for, the text is still there
			return "", nil
		}

		return "", err
	}

	return string(raw), nil
}
