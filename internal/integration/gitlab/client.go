package gitlab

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
	// perPage is the most items GitLab gives in a page
	perPage = 100
	// the longest a rate limit is waited out for, in case GitLab names a time far off
	maxRetryAfter = time.Hour
	// how many things are asked of GitLab at once when reading several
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

// apiError is an answer from GitLab that no common error says anything of
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return fmt.Sprintf("gitlab answered %d: %s", e.status, e.message) }

// get calls GitLab with the person's token, decoding the answer into out and returning the headers, which say whether
// there are further pages
func (c *client) get(ctx context.Context, path string, query url.Values, out any) (http.Header, error) {
	return c.do(ctx, http.MethodGet, path, query, nil, out)
}

func (c *client) do(ctx context.Context, method string, path string, query url.Values, body any, out any,
) (http.Header, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, err
	}

	target := c.api + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Thunderdome")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, answerError(res)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return nil, fmt.Errorf("read gitlab answer: %w", err)
		}
	}

	return res.Header, nil
}

// answerError turns a refusal into the errors common to every tool, or an apiError for what is only GitLab's
func answerError(res *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	message := errorMessage(raw)

	switch res.StatusCode {
	case http.StatusUnauthorized:
		return errors.Join(thunderdome.ErrConnectionUnauthorized, &apiError{res.StatusCode, message})
	case http.StatusTooManyRequests:
		return &thunderdome.RateLimitedError{After: retryAfter(res)}
	}

	return &apiError{status: res.StatusCode, message: message}
}

// errorMessage is what GitLab says went wrong, which it words as message or error, as text or as fields with reasons
func errorMessage(raw []byte) string {
	var body struct {
		Message any    `json:"message"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return ""
	}
	switch m := body.Message.(type) {
	case string:
		return m
	case nil:
		return body.Error
	default:
		encoded, _ := json.Marshal(m)
		return string(encoded)
	}
}

// retryAfter is how long GitLab asks to be left alone
func retryAfter(res *http.Response) time.Duration {
	wait := time.Minute
	if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
		wait = time.Duration(seconds) * time.Second
	} else if reset, err := strconv.ParseInt(res.Header.Get("RateLimit-Reset"), 10, 64); err == nil {
		if until := time.Until(time.Unix(reset, 0)); until > 0 {
			wait = until
		}
	}

	return min(wait, maxRetryAfter)
}

// nextPage is the page GitLab says follows, empty on the last
func nextPage(header http.Header) string {
	return strings.TrimSpace(header.Get("X-Next-Page"))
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

// inParallel runs call for each of n things a few at a time, returning the first error in the order of the things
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

// Verify checks the token by asking whose it is
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var me struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}
	if _, err := c.get(ctx, "/user", nil, &me); err != nil {
		return thunderdome.ExternalAccount{}, err
	}

	return thunderdome.ExternalAccount{ID: strconv.FormatInt(me.ID, 10), Name: me.Username}, nil
}

// render turns GitLab flavored markdown into HTML in the context of a project, so that references and uploads resolve
// as they do there. Where GitLab can't, the text is shown as plain paragraphs.
func (c *client) render(ctx context.Context, project string, markdown string) (string, error) {
	if strings.TrimSpace(markdown) == "" {
		return "", nil
	}
	var rendered struct {
		HTML string `json:"html"`
	}
	_, err := c.do(ctx, http.MethodPost, "/markdown", nil, map[string]any{
		"text": markdown, "gfm": true, "project": project,
	}, &rendered)
	if err != nil {
		var refused *apiError
		if errors.As(err, &refused) && refused.status >= 400 && refused.status < 500 && refused.status != 429 &&
			refused.status != 401 {
			// not worth failing for, the text is still there
			return "", nil
		}

		return "", err
	}

	return rendered.HTML, nil
}
