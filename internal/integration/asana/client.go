package asana

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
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
	// how many things are asked of Asana at once when reading several
	concurrency = 4
	// the most projects offered for one search, and the most workspaces they are looked for in
	maxProjects   = 100
	maxWorkspaces = 10
)

// errNotFound is for a project or task there isn't, or none that the token can see
var errNotFound = errors.New("asana has no such thing")

// what a token has to be to go in a header. Asana's are two numbers and letters joined by punctuation, and have changed
// before, so only what would end the value it is put in is refused.
var apiToken = regexp.MustCompile(`^[^"\\\s]+$`)

type client struct {
	site        *url.URL
	api         string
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

	return "Bearer " + token, nil
}

// get reads a path of Asana's API into out, which is what its answer holds as data, waiting and asking again when Asana
// says it was asked too often. It returns the offset of the next page, empty on the last.
func (c *client) get(ctx context.Context, path string, query url.Values, out any) (string, error) {
	authorization, err := c.authorization(ctx)
	if err != nil {
		return "", err
	}

	for try := 1; ; try++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api+path+"?"+query.Encode(), nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", authorization)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Thunderdome")

		res, err := c.http.Do(req)
		if err != nil {
			return "", err
		}
		raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
		_ = res.Body.Close()
		if err != nil {
			return "", fmt.Errorf("read asana answer: %w", err)
		}

		if res.StatusCode == http.StatusTooManyRequests {
			wait := c.rateWait
			if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
				wait = time.Duration(seconds) * time.Second
			}
			if try >= rateTries || wait > maxRateWait {
				return "", &thunderdome.RateLimitedError{After: wait}
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		if res.StatusCode != http.StatusOK {
			return "", answerError(res.StatusCode, string(raw))
		}

		var answer struct {
			Data     json.RawMessage `json:"data"`
			NextPage *struct {
				Offset string `json:"offset"`
			} `json:"next_page"`
		}
		if err := json.Unmarshal(raw, &answer); err != nil {
			return "", fmt.Errorf("read asana answer: %w", err)
		}
		if err := json.Unmarshal(answer.Data, out); err != nil {
			return "", fmt.Errorf("read asana answer: %w", err)
		}
		if answer.NextPage != nil {
			return answer.NextPage.Offset, nil
		}

		return "", nil
	}
}

// answerError turns a refusal into the errors common to every tool
func answerError(status int, body string) error {
	message := strings.TrimSpace(body)
	if len(message) > 200 {
		message = message[:200]
	}
	failure := fmt.Errorf("asana answered %d: %s", status, message)

	switch status {
	case http.StatusNotFound, http.StatusForbidden:
		return errors.Join(errNotFound, failure)
	case http.StatusUnauthorized:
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

// Verify checks the token by asking whose it is
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var me struct {
		GID  string `json:"gid"`
		Name string `json:"name"`
	}
	if _, err := c.get(ctx, "/users/me", url.Values{"opt_fields": {"name"}}, &me); err != nil {
		return thunderdome.ExternalAccount{}, err
	}

	return thunderdome.ExternalAccount{ID: me.GID, Name: me.Name}, nil
}

type namedThing struct {
	GID  string `json:"gid"`
	Name string `json:"name"`
}

// Projects lists the projects of the person's workspaces that aren't archived, by name, whose names have the query in
// them. A project is told from another of the same name by its workspace, when there is more than one.
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	var workspaces []namedThing
	if _, err := c.get(ctx, "/workspaces", url.Values{"opt_fields": {"name"}, "limit": {strconv.Itoa(maxWorkspaces)}},
		&workspaces); err != nil {
		return nil, err
	}

	query = strings.TrimSpace(query)
	found := make([]thunderdome.Container, 0, maxProjects)
	for _, workspace := range workspaces {
		var projects []namedThing
		var err error
		// a search is made by Asana, as a workspace may have more projects than are listed
		if query != "" {
			_, err = c.get(ctx, "/workspaces/"+url.PathEscape(workspace.GID)+"/typeahead", url.Values{
				"resource_type": {"project"}, "query": {query}, "count": {"25"}, "opt_fields": {"name"},
			}, &projects)
		} else {
			_, err = c.get(ctx, "/projects", url.Values{
				"workspace": {workspace.GID}, "archived": {"false"}, "opt_fields": {"name"}, "limit": {strconv.Itoa(maxProjects)},
			}, &projects)
		}
		if err != nil {
			return nil, err
		}

		for _, project := range projects {
			if !c.ValidContainerKey(project.GID) {
				continue
			}
			name := project.Name
			if len(workspaces) > 1 {
				name += " (" + workspace.Name + ")"
			}
			found = append(found, thunderdome.Container{Key: project.GID, Name: name})
		}
	}

	slices.SortStableFunc(found, func(a, b thunderdome.Container) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return found[:min(len(found), maxProjects)], nil
}
