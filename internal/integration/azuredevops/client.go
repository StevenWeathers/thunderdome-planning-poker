package azuredevops

import (
	"bytes"
	"context"
	"encoding/base64"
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
	// apiVersion is the one that Azure DevOps Services and Server 2022 have in common
	apiVersion = "7.0"
	// the times a call turned away for being one too many is made
	rateTries = 4
	// the longest a rate limit is waited out for within a call
	maxRateWait = time.Minute
	// how many things are asked of Azure DevOps at once when reading several
	concurrency = 4
	// the most projects offered for one search, and the most that have their areas offered with them
	maxProjects      = 100
	maxAreaProjects  = 25
	maxAnswerBytes   = 32 << 20
	maxErrorBodySize = 200
)

// errNotFound is for a project or work item there isn't, or none that the token can see
var errNotFound = errors.New("azure devops has no such thing")

// what a token has to be to go in a header. Personal access tokens are letters and digits, so only what would end the
// value it is put in is refused.
var apiToken = regexp.MustCompile(`^[^"\\\s]+$`)

type client struct {
	site        *url.URL
	rateWait    time.Duration
	credentials integration.CredentialSource
	http        *http.Client

	// what is the same for every work item of a project, asked for once
	lookups   sync.Mutex
	states    map[string]map[string]string
	sprints   map[string]map[string]thunderdome.ImportSprint
	fieldName map[string]string
	fieldsRan bool
}

// authorization is the header that signs a call, which keeps the token out of addresses and so out of logs. A personal
// access token is the password of basic authentication, with no user name.
func (c *client) authorization(ctx context.Context) (string, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return "", err
	}
	if !apiToken.MatchString(token) {
		return "", thunderdome.ErrConnectionUnauthorized
	}

	return "Basic " + base64.StdEncoding.EncodeToString([]byte(":"+token)), nil
}

// address is where a path of the organization is, which starts with a slash
func (c *client) address(path string, query url.Values) string {
	return strings.TrimRight(c.site.String(), "/") + path + "?" + query.Encode()
}

// call sends a request to the organization's API with the api version and the person's token, waiting and asking again
// when Azure DevOps says it was asked too often. out is filled from the answer, nil leaves it. The answer's headers
// are returned, which say where the next page of a list is.
func (c *client) call(ctx context.Context, method string, path string, query url.Values, body any, out any,
) (http.Header, error) {
	authorization, err := c.authorization(ctx)
	if err != nil {
		return nil, err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	if query == nil {
		query = url.Values{}
	}
	if query.Get("api-version") == "" {
		query.Set("api-version", apiVersion)
	}

	for try := 1; ; try++ {
		req, err := http.NewRequestWithContext(ctx, method, c.address(path, query), bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", authorization)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Thunderdome")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		res, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswerBytes))
		_ = res.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read azure devops answer: %w", err)
		}

		if res.StatusCode == http.StatusTooManyRequests {
			wait := c.rateWait
			if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
				wait = time.Duration(seconds) * time.Second
			}
			if try >= rateTries || wait > maxRateWait {
				return nil, &thunderdome.RateLimitedError{After: wait}
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		// a token that isn't taken is answered with a page to sign in at, not an error
		if res.StatusCode == http.StatusNonAuthoritativeInfo || strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
			return nil, errors.Join(thunderdome.ErrConnectionUnauthorized, errors.New("azure devops asked to sign in"))
		}
		if res.StatusCode != http.StatusOK {
			return nil, answerError(res.StatusCode, raw)
		}
		if out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				return nil, fmt.Errorf("read azure devops answer: %w", err)
			}
		}

		return res.Header, nil
	}
}

func (c *client) get(ctx context.Context, path string, query url.Values, out any) (http.Header, error) {
	return c.call(ctx, http.MethodGet, path, query, nil, out)
}

// answerError turns a refusal into the errors common to every tool
func answerError(status int, body []byte) error {
	message := strings.TrimSpace(string(body))
	if len(message) > maxErrorBodySize {
		message = message[:maxErrorBodySize]
	}
	failure := fmt.Errorf("azure devops answered %d: %s", status, message)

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

// Verify checks the token by asking whose it is. Azure DevOps answers an unknown token as nobody, not with a refusal.
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var data struct {
		AuthenticatedUser struct {
			ID                  string `json:"id"`
			ProviderDisplayName string `json:"providerDisplayName"`
		} `json:"authenticatedUser"`
	}
	if _, err := c.get(ctx, "/_apis/connectionData", url.Values{"api-version": {"7.0-preview"}}, &data); err != nil {
		return thunderdome.ExternalAccount{}, err
	}
	user := data.AuthenticatedUser
	if user.ID == "" || strings.Trim(user.ID, "0-") == "" {
		return thunderdome.ExternalAccount{}, thunderdome.ErrConnectionUnauthorized
	}

	return thunderdome.ExternalAccount{ID: user.ID, Name: user.ProviderDisplayName}, nil
}

type classificationNode struct {
	Name     string               `json:"name"`
	Children []classificationNode `json:"children"`
}

// Projects lists the projects of the organization whose names have the query in them, and when there are few, the
// areas directly under each, as an area is how a team's work is told from the rest of a project's. A key is the
// project, or the project and the area path under it.
func (c *client) Projects(ctx context.Context, query string) ([]thunderdome.Container, error) {
	var projects struct {
		Value []struct {
			Name string `json:"name"`
		} `json:"value"`
	}
	if _, err := c.get(ctx, "/_apis/projects", url.Values{"$top": {"500"}, "stateFilter": {"wellFormed"}},
		&projects); err != nil {
		return nil, err
	}

	query = strings.ToLower(strings.TrimSpace(query))
	names := make([]string, 0, len(projects.Value))
	for _, project := range projects.Value {
		if c.ValidContainerKey(project.Name) && strings.Contains(strings.ToLower(project.Name), query) {
			names = append(names, project.Name)
		}
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	names = names[:min(len(names), maxProjects)]

	areas := make([][]string, len(names))
	if len(names) <= maxAreaProjects {
		// a project whose areas can't be read is still offered
		_ = inParallel(len(names), func(i int) error {
			var root classificationNode
			if _, err := c.get(ctx, "/"+url.PathEscape(names[i])+"/_apis/wit/classificationnodes/areas",
				url.Values{"$depth": {"1"}}, &root); err != nil {
				return nil
			}
			for _, child := range root.Children {
				if key := names[i] + `\` + child.Name; c.ValidContainerKey(key) {
					areas[i] = append(areas[i], key)
				}
			}
			slices.SortFunc(areas[i], func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })

			return nil
		})
	}

	found := make([]thunderdome.Container, 0, len(names))
	for i, name := range names {
		found = append(found, thunderdome.Container{Key: name, Name: name})
		for _, key := range areas[i] {
			found = append(found, thunderdome.Container{Key: key, Name: strings.ReplaceAll(key, `\`, " / ")})
		}
	}

	return found, nil
}
