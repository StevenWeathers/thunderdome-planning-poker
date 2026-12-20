// Package codehost turns the webhooks of code hosts into host neutral code events, and checks that they are
// from someone who knows a project's secret. GitHub, GitLab, Forgejo, Gitea and Bitbucket Cloud are understood by their
// own payloads, anything else can send the generic one.
package codehost

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// MaxEvents is the most events taken from one webhook, a push of more commits than this is cut
const MaxEvents = 100

// ErrPayloadInvalid is returned when a webhook's body isn't what its host sends for the event
var ErrPayloadInvalid = errors.New("CODE_PAYLOAD_INVALID")

// Authorized tells whether a webhook proves it knows the secret. Hosts do this differently, and some can't do it at
// all, so any of these is accepted: a "token" in the address, a bearer token, GitLab's token header, or the signature
// of the body that GitHub, Forgejo and Gitea make with the secret.
func Authorized(secret string, header http.Header, query url.Values, body []byte) bool {
	if secret == "" {
		return false
	}
	equal := func(given string) bool {
		return given != "" && subtle.ConstantTimeCompare([]byte(given), []byte(secret)) == 1
	}

	if equal(query.Get("token")) || equal(header.Get("X-Gitlab-Token")) {
		return true
	}
	if bearer, ok := strings.CutPrefix(header.Get("Authorization"), "Bearer "); ok && equal(strings.TrimSpace(bearer)) {
		return true
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := mac.Sum(nil)
	for _, name := range []string{"X-Hub-Signature-256", "X-Forgejo-Signature", "X-Gitea-Signature"} {
		given := strings.TrimPrefix(header.Get(name), "sha256=")
		if decoded, err := hex.DecodeString(given); err == nil && hmac.Equal(decoded, expected) {
			return true
		}
	}

	return false
}

// Parse reads a webhook body into the code events in it. The host is told from the headers it sends, and a body from
// none of them is the generic one. Events that don't carry code, such as a ping or an issue being opened, give
// none.
func Parse(header http.Header, body []byte) ([]thunderdome.CodeEvent, error) {
	var events []thunderdome.CodeEvent
	var err error

	switch {
	case header.Get("X-Gitlab-Event") != "":
		events, err = parseGitLab(header.Get("X-Gitlab-Event"), body)
	case header.Get("X-Event-Key") != "":
		events, err = parseBitbucket(header.Get("X-Event-Key"), body)
	case header.Get("X-Forgejo-Event") != "":
		events, err = parseGitHub(header.Get("X-Forgejo-Event"), body)
	case header.Get("X-Gitea-Event") != "":
		events, err = parseGitHub(header.Get("X-Gitea-Event"), body)
	case header.Get("X-GitHub-Event") != "":
		events, err = parseGitHub(header.Get("X-GitHub-Event"), body)
	default:
		events, err = parseGeneric(body)
	}
	if err != nil {
		return nil, ErrPayloadInvalid
	}
	if len(events) > MaxEvents {
		events = events[:MaxEvents]
	}

	return events, nil
}

func parseGeneric(body []byte) ([]thunderdome.CodeEvent, error) {
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "[") {
		var events []thunderdome.CodeEvent
		return events, json.Unmarshal(body, &events)
	}
	var event thunderdome.CodeEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, err
	}

	return []thunderdome.CodeEvent{event}, nil
}

func branchName(ref string) string {
	return strings.TrimPrefix(ref, "refs/heads/")
}

type gitHubPerson struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Login    string `json:"login"`
}

func (p gitHubPerson) display() string {
	for _, name := range []string{p.Name, p.Username, p.Login} {
		if name != "" {
			return name
		}
	}

	return ""
}

// parseGitHub reads GitHub's webhooks, which Forgejo and Gitea send in the same shape
func parseGitHub(event string, body []byte) ([]thunderdome.CodeEvent, error) {
	var payload struct {
		Ref        string `json:"ref"`
		Deleted    bool   `json:"deleted"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
		Commits []struct {
			ID      string       `json:"id"`
			Message string       `json:"message"`
			URL     string       `json:"url"`
			Author  gitHubPerson `json:"author"`
		} `json:"commits"`
		PullRequest struct {
			Number  int          `json:"number"`
			URL     string       `json:"html_url"`
			Title   string       `json:"title"`
			Body    string       `json:"body"`
			State   string       `json:"state"`
			Merged  bool         `json:"merged"`
			Draft   bool         `json:"draft"`
			User    gitHubPerson `json:"user"`
			HeadRef struct {
				Ref string `json:"ref"`
			} `json:"head"`
		} `json:"pull_request"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	switch event {
	case "push":
		if payload.Deleted {
			return nil, nil
		}
		events := make([]thunderdome.CodeEvent, 0, len(payload.Commits))
		for _, commit := range payload.Commits {
			events = append(events, thunderdome.CodeEvent{
				Kind: thunderdome.CodeLinkCommit, Repository: payload.Repository.FullName, Reference: commit.ID,
				URL: commit.URL, Title: firstLine(commit.Message), Text: commit.Message,
				Author: commit.Author.display(), Branch: branchName(payload.Ref),
			})
		}
		return events, nil
	case "pull_request":
		pr := payload.PullRequest
		status := thunderdome.CodeLinkOpen
		switch {
		case pr.Merged:
			status = thunderdome.CodeLinkMerged
		case pr.State == "closed":
			status = thunderdome.CodeLinkClosed
		}
		return []thunderdome.CodeEvent{{
			Kind: thunderdome.CodeLinkPullRequest, Repository: payload.Repository.FullName,
			Reference: strconv.Itoa(pr.Number), URL: pr.URL, Title: pr.Title, Text: pr.Body, Status: status,
			Author: pr.User.display(), Branch: pr.HeadRef.Ref, Draft: pr.Draft,
		}}, nil
	}

	return nil, nil
}

func parseGitLab(event string, body []byte) ([]thunderdome.CodeEvent, error) {
	var payload struct {
		Ref      string `json:"ref"`
		UserName string `json:"user_name"`
		User     struct {
			ID       int    `json:"id"`
			Username string `json:"username"`
		} `json:"user"`
		Project struct {
			Path string `json:"path_with_namespace"`
		} `json:"project"`
		Commits []struct {
			ID      string `json:"id"`
			Message string `json:"message"`
			URL     string `json:"url"`
			Author  struct {
				Name string `json:"name"`
			} `json:"author"`
		} `json:"commits"`
		Attributes struct {
			IID          int    `json:"iid"`
			URL          string `json:"url"`
			Title        string `json:"title"`
			Description  string `json:"description"`
			State        string `json:"state"`
			SourceBranch string `json:"source_branch"`
			Draft        bool   `json:"draft"`
			AuthorID     int    `json:"author_id"`
		} `json:"object_attributes"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	switch event {
	case "Push Hook":
		events := make([]thunderdome.CodeEvent, 0, len(payload.Commits))
		for _, commit := range payload.Commits {
			events = append(events, thunderdome.CodeEvent{
				Kind: thunderdome.CodeLinkCommit, Repository: payload.Project.Path, Reference: commit.ID,
				URL: commit.URL, Title: firstLine(commit.Message), Text: commit.Message,
				Author: commit.Author.Name, Branch: branchName(payload.Ref),
			})
		}
		return events, nil
	case "Merge Request Hook":
		a := payload.Attributes
		status := thunderdome.CodeLinkOpen
		switch a.State {
		case "merged":
			status = thunderdome.CodeLinkMerged
		case "closed":
			status = thunderdome.CodeLinkClosed
		}
		// user is whoever set the event off, the merge request's author is only given as an ID
		author := ""
		if payload.User.ID != 0 && payload.User.ID == a.AuthorID {
			author = payload.User.Username
		}
		return []thunderdome.CodeEvent{{
			Kind: thunderdome.CodeLinkPullRequest, Repository: payload.Project.Path, Reference: strconv.Itoa(a.IID),
			URL: a.URL, Title: a.Title, Text: a.Description, Status: status, Author: author,
			Branch: a.SourceBranch, Draft: a.Draft,
		}}, nil
	}

	return nil, nil
}

// parseBitbucket reads Bitbucket Cloud's webhooks
func parseBitbucket(event string, body []byte) ([]thunderdome.CodeEvent, error) {
	type links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	}
	var payload struct {
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
		Push struct {
			Changes []struct {
				New struct {
					Name string `json:"name"`
				} `json:"new"`
				Commits []struct {
					Hash    string `json:"hash"`
					Message string `json:"message"`
					Links   links  `json:"links"`
					Author  struct {
						Raw  string `json:"raw"`
						User struct {
							DisplayName string `json:"display_name"`
						} `json:"user"`
					} `json:"author"`
				} `json:"commits"`
			} `json:"changes"`
		} `json:"push"`
		PullRequest struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			State       string `json:"state"`
			Links       links  `json:"links"`
			Author      struct {
				DisplayName string `json:"display_name"`
			} `json:"author"`
			Source struct {
				Branch struct {
					Name string `json:"name"`
				} `json:"branch"`
			} `json:"source"`
		} `json:"pullrequest"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	switch {
	case event == "repo:push":
		events := make([]thunderdome.CodeEvent, 0)
		for _, change := range payload.Push.Changes {
			for _, commit := range change.Commits {
				author := commit.Author.User.DisplayName
				if author == "" {
					author = commit.Author.Raw
				}
				events = append(events, thunderdome.CodeEvent{
					Kind: thunderdome.CodeLinkCommit, Repository: payload.Repository.FullName, Reference: commit.Hash,
					URL: commit.Links.HTML.Href, Title: firstLine(commit.Message), Text: commit.Message,
					Author: author, Branch: change.New.Name,
				})
			}
		}
		return events, nil
	case strings.HasPrefix(event, "pullrequest:"):
		pr := payload.PullRequest
		status := thunderdome.CodeLinkOpen
		switch pr.State {
		case "MERGED":
			status = thunderdome.CodeLinkMerged
		case "DECLINED", "SUPERSEDED":
			status = thunderdome.CodeLinkClosed
		}
		return []thunderdome.CodeEvent{{
			Kind: thunderdome.CodeLinkPullRequest, Repository: payload.Repository.FullName,
			Reference: strconv.Itoa(pr.ID), URL: pr.Links.HTML.Href, Title: pr.Title, Text: pr.Description,
			Status: status, Author: pr.Author.DisplayName, Branch: pr.Source.Branch.Name,
		}}, nil
	}

	return nil, nil
}

func firstLine(message string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(message), "\n")

	return strings.TrimSpace(line)
}
