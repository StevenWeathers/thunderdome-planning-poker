package confluence

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// the most spaces or pages offered at once, more are found by searching
	listLimit = 100
	// spacePageSize is how many spaces are asked for at a time, and maxSpacePages how many times, as Confluence can't
	// search spaces by name
	spacePageSize = 100
	maxSpacePages = 20
	// maxAnswerBytes is the most of an answer that is read
	maxAnswerBytes = 8 << 20
	// the longest a rate limit is waited out for, in case Confluence names a time far off
	maxRetryAfter = time.Hour
	// maxMessageRunes is the most of Confluence's explanation of a refusal that is passed on
	maxMessageRunes = 500
)

// pageIDPattern is the ID of a Confluence page, which is a number
var pageIDPattern = regexp.MustCompile(`^[0-9]{1,20}$`)

type client struct {
	// api is where calls go, and web is where the pages that people open are, neither with a trailing slash
	api string
	web string
	// account is the email Confluence Cloud signs in with, empty for Data Center, which uses a bearer token
	account     string
	credentials integration.CredentialSource
	http        *http.Client
}

// apiError is an answer from Confluence that no common error says anything of
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("confluence answered %d: %s", e.status, e.message)
}

// call sends a request with the person's token, decoding the answer into out when there is one
func (c *client) call(ctx context.Context, method string, path string, query url.Values, body any, out any) error {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return err
	}

	target := c.api + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return err
	}
	if c.account != "" {
		req.SetBasicAuth(c.account, token)
	} else {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	// Atlassian refuses requests it takes for cross site ones, which this isn't
	req.Header.Set("X-Atlassian-Token", "no-check")
	req.Header.Set("User-Agent", "Thunderdome")

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return answerError(res)
	}
	if out != nil {
		if err := json.NewDecoder(io.LimitReader(res.Body, maxAnswerBytes)).Decode(out); err != nil {
			return fmt.Errorf("read confluence answer: %w", err)
		}
	}

	return nil
}

// answerError turns a refusal into the errors common to every tool, or an apiError for what is only Confluence's
func answerError(res *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	var body struct {
		Message string `json:"message"`
		Reason  string `json:"reason"`
	}
	_ = json.Unmarshal(raw, &body)
	message := strings.TrimSpace(body.Message)
	if message == "" {
		message = strings.TrimSpace(body.Reason)
	}
	if runes := []rune(message); len(runes) > maxMessageRunes {
		message = string(runes[:maxMessageRunes])
	}

	switch res.StatusCode {
	case http.StatusUnauthorized:
		return errors.Join(thunderdome.ErrConnectionUnauthorized, &apiError{res.StatusCode, message})
	case http.StatusTooManyRequests:
		return &thunderdome.RateLimitedError{After: retryAfter(res)}
	case http.StatusForbidden, http.StatusNotFound, http.StatusBadRequest, http.StatusConflict:
		// what the person can do about it is in Confluence's own words, such as a title the space already has
		return &thunderdome.WriteRefusedError{Message: message}
	}

	return &apiError{status: res.StatusCode, message: message}
}

// retryAfter is how long Confluence asks to be left alone
func retryAfter(res *http.Response) time.Duration {
	wait := time.Minute
	if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
		wait = time.Duration(seconds) * time.Second
	}

	return min(wait, maxRetryAfter)
}

// Verify checks the credentials by asking whose they are
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	var me struct {
		AccountID   string `json:"accountId"`
		UserKey     string `json:"userKey"`
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		PublicName  string `json:"publicName"`
	}
	if err := c.call(ctx, http.MethodGet, "/user/current", nil, nil, &me); err != nil {
		return thunderdome.ExternalAccount{}, err
	}

	account := thunderdome.ExternalAccount{ID: first(me.AccountID, me.UserKey, me.Username), Name: first(me.DisplayName, me.PublicName, me.Username)}
	if account.ID == "" {
		// the address answers, but isn't Confluence
		return account, errors.New("confluence didn't say whose credentials these are")
	}

	return account, nil
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

// Spaces lists the spaces the person can see, matching the query by key or name
func (c *client) Spaces(ctx context.Context, query string) ([]thunderdome.Container, error) {
	lower := strings.ToLower(strings.TrimSpace(query))
	spaces := make([]thunderdome.Container, 0)

	for page := 0; page < maxSpacePages && len(spaces) < listLimit; page++ {
		var answer struct {
			Results []struct {
				Key  string `json:"key"`
				Name string `json:"name"`
			} `json:"results"`
		}
		params := url.Values{
			"limit": {strconv.Itoa(spacePageSize)}, "start": {strconv.Itoa(page * spacePageSize)}, "status": {"current"},
		}
		if err := c.call(ctx, http.MethodGet, "/space", params, nil, &answer); err != nil {
			return nil, err
		}
		for _, space := range answer.Results {
			if space.Key != "" && strings.Contains(strings.ToLower(space.Key+" "+space.Name), lower) {
				spaces = append(spaces, thunderdome.Container{Key: space.Key, Name: space.Name})
			}
		}
		if len(answer.Results) < spacePageSize {
			break
		}
	}

	return spaces[:min(len(spaces), listLimit)], nil
}

// cqlText makes text into a CQL string, which is quoted
func cqlText(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

// Pages lists the pages of a space that a page could be made under, matching the query by title
func (c *client) Pages(ctx context.Context, spaceKey string, query string) ([]thunderdome.PageParent, error) {
	cql := "type = page AND space = " + cqlText(spaceKey)
	if query = strings.TrimSpace(query); query != "" {
		cql += " AND title ~ " + cqlText(query)
	}
	cql += " ORDER BY title"

	var answer struct {
		Results []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"results"`
	}
	params := url.Values{"cql": {cql}, "limit": {strconv.Itoa(listLimit)}}
	if err := c.call(ctx, http.MethodGet, "/content/search", params, nil, &answer); err != nil {
		return nil, err
	}

	pages := make([]thunderdome.PageParent, 0, len(answer.Results))
	for _, page := range answer.Results {
		pages = append(pages, thunderdome.PageParent{ID: page.ID, Title: page.Title})
	}

	return pages, nil
}

// CreatePage makes the page, under the parent when there is one
func (c *client) CreatePage(ctx context.Context, page thunderdome.NewPage) (thunderdome.PublishedPage, error) {
	if page.ParentID != "" && !pageIDPattern.MatchString(page.ParentID) {
		return thunderdome.PublishedPage{}, thunderdome.ErrPageInvalid
	}
	body := map[string]any{
		"type":  "page",
		"title": page.Title,
		"space": map[string]string{"key": page.SpaceKey},
		"body": map[string]any{
			"storage": map[string]string{"value": storageFormat(page.Sections), "representation": "storage"},
		},
	}
	if page.ParentID != "" {
		body["ancestors"] = []map[string]string{{"id": page.ParentID}}
	}

	var made struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Links struct {
			Base  string `json:"base"`
			WebUI string `json:"webui"`
		} `json:"_links"`
	}
	if err := c.call(ctx, http.MethodPost, "/content", nil, body, &made); err != nil {
		return thunderdome.PublishedPage{}, err
	}

	return thunderdome.PublishedPage{ID: made.ID, Title: made.Title, URL: c.pageURL(made.ID, made.Links.Base, made.Links.WebUI)}, nil
}

// pageURL is the address people open a page at. What Confluence says is only used for an address on its own site.
func (c *client) pageURL(id string, base string, webUI string) string {
	if webUI != "" {
		if base == "" || !strings.HasPrefix(base, c.web) {
			base = c.web
		}
		if address := strings.TrimRight(base, "/") + "/" + strings.TrimLeft(webUI, "/"); strings.HasPrefix(address, c.web+"/") {
			return address
		}
	}

	return c.web + "/pages/viewpage.action?pageId=" + url.QueryEscape(id)
}
