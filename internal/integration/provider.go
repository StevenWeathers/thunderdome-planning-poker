// Package integration connects Thunderdome to other tools. Each tool has a Provider in its own package, which is
// registered where the application is wired together.
package integration

import (
	"context"
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Descriptor is what the application and its UI need to know about a tool before connecting to it
type Descriptor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// RequiresHTTPS refuses plain HTTP addresses, for tools that are only served over HTTPS
	RequiresHTTPS bool `json:"requiresHttps"`
	// AccountRequired is for tools that need the person's account name or email with the token
	AccountRequired bool `json:"accountRequired"`
}

// CredentialSource gives the token to call with at the time of the call, so refreshing one happens in one place
type CredentialSource interface {
	Token(ctx context.Context) (string, error)
}

// StaticToken is a token that doesn't change, such as a personal token
type StaticToken string

// Token returns the token
func (t StaticToken) Token(context.Context) (string, error) { return string(t), nil }

// Client talks to one tool as one person. Further abilities are added as interfaces a client may also satisfy.
type Client interface {
	// Verify checks that the tool accepts the credentials, returning thunderdome.ErrConnectionUnauthorized when it
	// rejects them
	Verify(ctx context.Context) (thunderdome.ExternalAccount, error)
}

// Reader is a Client that can find and fetch issues
type Reader interface {
	// Search returns a page of issues matching the tool's own query language, without descriptions. An empty cursor
	// is the first page.
	Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error)
	// Get fetches issues by key with their descriptions, in the order asked for
	Get(ctx context.Context, keys []string) ([]thunderdome.ExternalIssue, error)
}

// EstimateWriter is a Client that can send an estimate to an issue
type EstimateWriter interface {
	// EstimateFields lists where the person could write an issue's estimate
	EstimateFields(ctx context.Context, issueID string) ([]thunderdome.EstimateField, error)
	// SetEstimate returns thunderdome.ErrEstimateValueUnsupported for a value the tool can't hold, a
	// *thunderdome.WriteRefusedError when it turns the change down and a *thunderdome.RateLimitedError to be called
	// later
	SetEstimate(ctx context.Context, issueID string, fieldID string, value string) error
}

// IssueCreator is a Client that can make issues
type IssueCreator interface {
	// Containers lists where issues can be made, matching the query
	Containers(ctx context.Context, query string) ([]thunderdome.Container, error)
	IssueTypes(ctx context.Context, containerKey string) ([]thunderdome.IssueType, error)
	// Create returns a *thunderdome.WriteRefusedError or *thunderdome.RateLimitedError when the tool turns it down.
	// Any other error may have happened after the issue was made.
	Create(ctx context.Context, issue thunderdome.NewIssue) (thunderdome.ExternalIssue, error)
}

// Provider adds support for a tool
type Provider interface {
	Descriptor() Descriptor
	// Open returns a client for a connection, which must send its requests with httpClient
	Open(conn thunderdome.Connection, credentials CredentialSource, httpClient *http.Client) (Client, error)
}

// Registry holds the tools that can be connected to
type Registry struct {
	providers []Provider
}

// NewRegistry returns a registry that lists providers in the order given
func NewRegistry(providers ...Provider) *Registry {
	return &Registry{providers: providers}
}

// Provider returns the provider with the ID
func (r *Registry) Provider(id string) (Provider, error) {
	i := slices.IndexFunc(r.providers, func(p Provider) bool { return p.Descriptor().ID == id })
	if i < 0 {
		return nil, thunderdome.ErrConnectionProviderUnknown
	}

	return r.providers[i], nil
}

// Descriptors describes every registered tool
func (r *Registry) Descriptors() []Descriptor {
	descriptors := make([]Descriptor, 0, len(r.providers))
	for _, p := range r.providers {
		descriptors = append(descriptors, p.Descriptor())
	}

	return descriptors
}
