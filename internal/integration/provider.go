// Package integration connects Thunderdome to other tools. Each tool has a Provider in its own package, which is
// registered where the application is wired together.
package integration

import (
	"context"
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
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
	// ReadOnly is for tools that can only be read from, which a connection can't be allowed to change things in
	ReadOnly bool `json:"readOnly"`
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

// ProjectLister is a Client that can say what there is to pick issues from
type ProjectLister interface {
	// Projects lists the projects whose issues the person can see, matching the query by key or name
	Projects(ctx context.Context, query string) ([]thunderdome.Container, error)
}

// Reader is a Client that can find and fetch issues
type Reader interface {
	ProjectLister
	// Search returns a page of issues matching the tool's own query language, without descriptions. An empty cursor
	// is the first page.
	Search(ctx context.Context, query string, cursor string) (thunderdome.IssuePage, error)
	// Get fetches issues by key with their descriptions, in the order asked for
	Get(ctx context.Context, keys []string) ([]thunderdome.ExternalIssue, error)
	// ProjectIssueTypes lists every kind of issue a project has, sub-tasks included
	ProjectIssueTypes(ctx context.Context, projectKey string) ([]thunderdome.IssueType, error)
}

// Exporter is a Client that can hand over everything about the issues of a container, for importing them elsewhere
type Exporter interface {
	// Export returns a page of a container's issues with their descriptions, oldest first. An empty cursor is the
	// first page.
	Export(ctx context.Context, containerKey string, cursor string) (thunderdome.ImportPage, error)
}

// EstimateWriter is a Client that can send an estimate to an issue
type EstimateWriter interface {
	// EstimateFields lists where the person could write an issue's estimate. The reference is all that is known of the
	// issue, as some tools can't find one by its ID alone.
	EstimateFields(ctx context.Context, issue thunderdome.ExternalRef) ([]thunderdome.EstimateField, error)
	// SetEstimate returns thunderdome.ErrEstimateValueUnsupported for a value the tool can't hold, a
	// *thunderdome.WriteRefusedError when it turns the change down and a *thunderdome.RateLimitedError to be called
	// later
	SetEstimate(ctx context.Context, issue thunderdome.ExternalRef, fieldID string, value string) error
}

// Fetcher is a Client that can fetch a file from the tool's own site with the person's credentials, such as an image
// an issue shows. It refuses addresses anywhere else.
type Fetcher interface {
	// Fetch returns thunderdome.ErrFetchForeign for an address of another site, thunderdome.ErrFetchUnavailable
	// where the tool won't give the file, thunderdome.ErrFetchTooLarge for one over maxBytes and
	// thunderdome.ErrConnectionUnauthorized for a rejected token. Any other error may pass.
	Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error)
	// IsTemporary reports whether an error from Fetch may be different when asked again later
	IsTemporary(err error) bool
}

// WikiPagesReader is a Client whose pages can be read, to be imported into a wiki, from a tool that has no spaces
type WikiPagesReader interface {
	// WikiPages lists the pages that can be chosen to import
	WikiPages(ctx context.Context) ([]wikiimport.NotionPage, error)
	// ReadWikiPages reads the pages chosen, with those under them
	ReadWikiPages(ctx context.Context, ids []string) (wikiimport.Source, error)
}

// SpaceReader is a Client whose wiki's spaces can be read, to be imported
type SpaceReader interface {
	// ReadSpace reads the pages of a space, no more than max of them
	ReadSpace(ctx context.Context, spaceKey string, max int) (wikiimport.Source, error)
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

// ContainerValidator is a Client that can say which container keys it takes, which are checked before anything is
// started with one, on top of what is checked for every tool
type ContainerValidator interface {
	ValidContainerKey(key string) bool
}

// PagePublisher is a Client that can make pages in a wiki
type PagePublisher interface {
	// Spaces lists the spaces the person can see, matching the query by key or name
	Spaces(ctx context.Context, query string) ([]thunderdome.Container, error)
	// Pages lists pages of a space that another can be made under, matching the query by title
	Pages(ctx context.Context, spaceKey string, query string) ([]thunderdome.PageParent, error)
	// CreatePage returns a *thunderdome.WriteRefusedError or *thunderdome.RateLimitedError when the tool turns it
	// down, such as for a title the space has already. Any other error may have happened after the page was made.
	CreatePage(ctx context.Context, page thunderdome.NewPage) (thunderdome.PublishedPage, error)
}
