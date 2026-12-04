package linear

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// pageSize is how many issues a page has, which keeps what a page asks for within Linear's limit on the cost of a query
	pageSize = 20
	// searchPageSize is for pages of issues without their comments, which cost far less
	searchPageSize = 50
	// the longest a rate limit is waited out for, in case Linear names a time far off
	maxRetryAfter = time.Hour
	// how many things are asked of Linear at once when reading several
	concurrency = 4
)

type client struct {
	api         string
	uploads     string
	credentials integration.CredentialSource
	http        *http.Client
}

// apiError is an answer from Linear that no common error says anything of
type apiError struct {
	status  int
	code    string
	message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("linear answered %d %s: %s", e.status, e.code, e.message)
}

type graphQLError struct {
	Message    string `json:"message"`
	Extensions struct {
		Type                   string `json:"type"`
		Code                   string `json:"code"`
		UserPresentableMessage string `json:"userPresentableMessage"`
	} `json:"extensions"`
}

// query calls Linear with the person's key, decoding the data of the answer into out. A personal API key is sent as
// it is, without the Bearer that tokens of OAuth apps have.
func (c *client) query(ctx context.Context, query string, variables map[string]any, out any) error {
	key, err := c.credentials.Token(ctx)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.api, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Thunderdome")

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("read linear answer: %w", err)
	}

	var answer struct {
		Data   json.RawMessage `json:"data"`
		Errors []graphQLError  `json:"errors"`
	}
	// Linear answers a failed query with an error status and the same body as a successful one
	if err := json.Unmarshal(raw, &answer); err != nil && res.StatusCode == http.StatusOK {
		return fmt.Errorf("read linear answer: %w", err)
	}
	if res.StatusCode != http.StatusOK || len(answer.Errors) > 0 {
		return answerError(res, answer.Errors)
	}
	if out != nil {
		if err := json.Unmarshal(answer.Data, out); err != nil {
			return fmt.Errorf("read linear answer: %w", err)
		}
	}

	return nil
}

// answerError turns a refusal into the errors common to every tool, or an apiError for what is only Linear's
func answerError(res *http.Response, errs []graphQLError) error {
	first := graphQLError{}
	if len(errs) > 0 {
		first = errs[0]
	}
	code := strings.ToUpper(strings.ReplaceAll(first.Extensions.Code, " ", "_"))
	kind := strings.ToLower(first.Extensions.Type)
	message := first.Extensions.UserPresentableMessage
	if message == "" {
		message = first.Message
	}

	switch {
	case res.StatusCode == http.StatusUnauthorized || code == "AUTHENTICATION_ERROR" || kind == "authentication error":
		return errors.Join(thunderdome.ErrConnectionUnauthorized, &apiError{res.StatusCode, code, message})
	case res.StatusCode == http.StatusTooManyRequests || code == "RATELIMITED" || kind == "ratelimited":
		return &thunderdome.RateLimitedError{After: retryAfter(res)}
	}

	return &apiError{status: res.StatusCode, code: code, message: message}
}

// retryAfter is how long Linear asks to be left alone
func retryAfter(res *http.Response) time.Duration {
	wait := time.Minute
	if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
		wait = time.Duration(seconds) * time.Second
	} else if reset, err := strconv.ParseInt(res.Header.Get("X-RateLimit-Requests-Reset"), 10, 64); err == nil {
		// when the limit resets, in milliseconds since the epoch
		if until := time.Until(time.UnixMilli(reset)); until > 0 {
			wait = until
		}
	}

	return min(wait, maxRetryAfter)
}

// notFound reports whether Linear says there is no such thing, or none that the key can see
func notFound(err error) bool {
	var refused *apiError
	if !errors.As(err, &refused) {
		return false
	}
	text := strings.ToLower(refused.message)

	return refused.code == "NOT_FOUND" || strings.Contains(text, "entity not found") ||
		strings.Contains(text, "not found")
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

// Verify checks the key by asking whose it is
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var data struct {
		Viewer struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		} `json:"viewer"`
	}
	if err := c.query(ctx, `query { viewer { id name displayName } }`, nil, &data); err != nil {
		return thunderdome.ExternalAccount{}, err
	}
	name := data.Viewer.DisplayName
	if name == "" {
		name = data.Viewer.Name
	}

	return thunderdome.ExternalAccount{ID: data.Viewer.ID, Name: name}, nil
}
