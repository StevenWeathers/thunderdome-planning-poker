package trello

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// the times a call turned away for being one too many is made
	rateTries = 4
	// the longest a rate limit is waited out for within a call
	maxRateWait = time.Minute
	// how many things are asked of Trello at once when reading several
	concurrency = 4
	// the most boards offered for one search
	maxBoards = 100
)

// errNotFound is for a board or card there isn't, or none that the token can see
var errNotFound = errors.New("trello has no such thing")

type client struct {
	site        *url.URL
	api         string
	key         string
	rateWait    time.Duration
	credentials integration.CredentialSource
	http        *http.Client
}

// authorization is the header that signs a call, which keeps the token out of addresses and so out of logs
func (c *client) authorization(ctx context.Context) (string, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return "", err
	}
	if !apiToken.MatchString(token) {
		return "", thunderdome.ErrConnectionUnauthorized
	}

	return fmt.Sprintf(`OAuth oauth_consumer_key="%s", oauth_token="%s"`, c.key, token), nil
}

// get reads a path of Trello's API into out, waiting and asking again when Trello says it was asked too often
func (c *client) get(ctx context.Context, path string, query url.Values, out any) error {
	authorization, err := c.authorization(ctx)
	if err != nil {
		return err
	}

	for try := 1; ; try++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api+path+"?"+query.Encode(), nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", authorization)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Thunderdome")

		res, err := c.http.Do(req)
		if err != nil {
			return err
		}
		raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
		_ = res.Body.Close()
		if err != nil {
			return fmt.Errorf("read trello answer: %w", err)
		}

		if res.StatusCode == http.StatusTooManyRequests {
			wait := c.rateWait
			if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
				wait = time.Duration(seconds) * time.Second
			}
			if try >= rateTries || wait > maxRateWait {
				return &thunderdome.RateLimitedError{After: wait}
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		if res.StatusCode != http.StatusOK {
			return answerError(res.StatusCode, string(raw))
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("read trello answer: %w", err)
		}

		return nil
	}
}

// answerError turns a refusal into the errors common to every tool. Trello answers 401 both for a token it doesn't
// take and for a board the token may not see, which only its words tell apart.
func answerError(status int, body string) error {
	message := strings.TrimSpace(body)
	if len(message) > 200 {
		message = message[:200]
	}
	failure := fmt.Errorf("trello answered %d: %s", status, message)

	switch {
	case status == http.StatusNotFound,
		status == http.StatusUnauthorized && strings.Contains(strings.ToLower(body), "permission requested"):
		return errors.Join(errNotFound, failure)
	case status == http.StatusUnauthorized:
		return errors.Join(thunderdome.ErrConnectionUnauthorized, failure)
	}

	return failure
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

// Verify checks the key and token by asking whose they are
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var me struct {
		ID       string `json:"id"`
		FullName string `json:"fullName"`
		Username string `json:"username"`
	}
	if err := c.get(ctx, "/members/me", url.Values{"fields": {"fullName,username"}}, &me); err != nil {
		return thunderdome.ExternalAccount{}, err
	}
	name := me.FullName
	if name == "" {
		name = me.Username
	}

	return thunderdome.ExternalAccount{ID: me.ID, Name: name}, nil
}

// Projects lists the open boards of the person, by name, whose names have the query in them
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	var boards []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := c.get(ctx, "/members/me/boards", url.Values{"filter": {"open"}, "fields": {"name"}}, &boards); err != nil {
		return nil, err
	}

	query = strings.ToLower(strings.TrimSpace(query))
	found := make([]thunderdome.Container, 0, len(boards))
	for _, board := range boards {
		if c.ValidContainerKey(board.ID) && strings.Contains(strings.ToLower(board.Name), query) {
			found = append(found, thunderdome.Container{Key: board.ID, Name: board.Name})
		}
	}
	slices.SortStableFunc(found, func(a, b thunderdome.Container) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return found[:min(len(found), maxBoards)], nil
}
