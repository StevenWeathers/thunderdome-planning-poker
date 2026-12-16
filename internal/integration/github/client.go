package github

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
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	apiVersion = "2022-11-28"
	// perPage is the most items GitHub gives in a page
	perPage = 100
	// maxSearchPage is the last page of a search GitHub answers, which only gives the first 1000 results
	maxSearchPage = 10
	// the longest a rate limit is waited out for, in case GitHub names a time far off
	maxRetryAfter = time.Hour
)

type client struct {
	conn thunderdome.Connection
	// api is where calls go, and web is where the pages that people open are, neither with a trailing slash
	api         string
	web         string
	credentials integration.CredentialSource
	http        *http.Client
}

// apiError is an answer from GitHub that no common error says anything of
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return fmt.Sprintf("github answered %d: %s", e.status, e.message) }

// get calls GitHub with the person's token, decoding the answer into out and returning the headers, which have the
// links to further pages. It asks for the rendered HTML of texts as well as their markdown.
func (c *client) get(ctx context.Context, path string, query url.Values, out any) (http.Header, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, err
	}

	target := c.api + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github.full+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "Thunderdome")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, answerError(res)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return nil, fmt.Errorf("read github answer: %w", err)
		}
	}

	return res.Header, nil
}

// answerError turns a refusal into the errors common to every tool, or an apiError for what is only GitHub's
func answerError(res *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	var body struct {
		Message string `json:"message"`
		Errors  []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	_ = json.Unmarshal(raw, &body)
	message := body.Message
	if len(body.Errors) > 0 && body.Errors[0].Message != "" {
		message = body.Errors[0].Message
	}

	switch {
	case res.StatusCode == http.StatusUnauthorized:
		return errors.Join(thunderdome.ErrConnectionUnauthorized, &apiError{res.StatusCode, message})
	case res.StatusCode == http.StatusTooManyRequests || (res.StatusCode == http.StatusForbidden && rateLimited(res, body.Message)):
		return &thunderdome.RateLimitedError{After: retryAfter(res)}
	}

	return &apiError{status: res.StatusCode, message: message}
}

// rateLimited tells a refusal for asking too much, which GitHub also answers with 403, from one for lacking access
func rateLimited(res *http.Response, message string) bool {
	return res.Header.Get("Retry-After") != "" || res.Header.Get("X-RateLimit-Remaining") == "0" ||
		strings.Contains(strings.ToLower(message), "rate limit")
}

// retryAfter is how long GitHub asks to be left alone
func retryAfter(res *http.Response) time.Duration {
	wait := time.Minute
	if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
		wait = time.Duration(seconds) * time.Second
	} else if reset, err := strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
		if until := time.Until(time.Unix(reset, 0)); until > 0 {
			wait = until
		}
	}

	return min(wait, maxRetryAfter)
}

// hasNext reports whether GitHub says there is another page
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

// Verify checks the token by asking whose it is
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var me struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	if _, err := c.get(ctx, "/user", nil, &me); err != nil {
		return thunderdome.ExternalAccount{}, err
	}

	return thunderdome.ExternalAccount{ID: strconv.FormatInt(me.ID, 10), Name: me.Login}, nil
}

// send changes something at GitHub, with a JSON body where there is one, decoding the answer into out when asked to
func (c *client) send(ctx context.Context, method string, path string, body any, out any) error {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return err
	}

	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.api+path, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "Thunderdome")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return answerError(res)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return fmt.Errorf("read github answer: %w", err)
		}
	}

	return nil
}
