package thunderdome

import (
	"errors"
	"time"
)

// Tools a person can connect to
const (
	ProviderJiraCloud            = "jira_cloud"
	ProviderJiraDataCenter       = "jira_data_center"
	ProviderGitHub               = "github"
	ProviderGitLab               = "gitlab"
	ProviderForgejo              = "forgejo"
	ProviderLinear               = "linear"
	ProviderTrello               = "trello"
	ProviderAsana                = "asana"
	ProviderAzureDevOps          = "azure_devops"
	ProviderNotion               = "notion"
	ProviderConfluenceCloud      = "confluence_cloud"
	ProviderConfluenceDataCenter = "confluence_data_center"
)

const (
	// ConnectionAuthToken is a personal token the person pasted
	ConnectionAuthToken = "token"

	// ConnectionStatusOK is a connection that can be used
	ConnectionStatusOK = "ok"
	// ConnectionStatusReconnect is a connection whose token has to be replaced before it is used again
	ConnectionStatusReconnect = "reconnect"

	ConnectionNameMaxLength    = 100
	ConnectionAddressMaxLength = 2048
	ConnectionAccountMaxLength = 320
	ConnectionTokenMaxLength   = 4096
)

var (
	ErrConnectionNotFound           = errors.New("CONNECTION_NOT_FOUND")
	ErrConnectionOwnerOnly          = errors.New("CONNECTION_OWNER_ONLY")
	ErrConnectionProviderUnknown    = errors.New("CONNECTION_PROVIDER_UNKNOWN")
	ErrConnectionAddressInvalid     = errors.New("CONNECTION_ADDRESS_INVALID")
	ErrConnectionAccountRequired    = errors.New("CONNECTION_ACCOUNT_REQUIRED")
	ErrConnectionInvalid            = errors.New("CONNECTION_INVALID")
	ErrConnectionAddressNotAllowed  = errors.New("CONNECTION_ADDRESS_NOT_ALLOWED")
	ErrConnectionUnauthorized       = errors.New("CONNECTION_UNAUTHORIZED")
	ErrConnectionFailed             = errors.New("CONNECTION_FAILED")
	ErrConnectionReconnectRequired  = errors.New("CONNECTION_RECONNECT_REQUIRED")
	ErrConnectionSubscriptionNeeded = errors.New("REQUIRES_SUBSCRIBED_USER")
)

// Connection is a person's access to another tool. Its secret is deliberately not part of it, so that nothing returning
// a connection can give the secret away.
type Connection struct {
	ID       string `json:"id"`
	UserID   string `json:"userId"`
	Provider string `json:"provider"`
	AuthType string `json:"authType"`
	Name     string `json:"name"`
	// BaseURL is the tool's site address
	BaseURL string `json:"baseUrl"`
	// APIURL is where calls go, which can differ from the site address
	APIURL      string     `json:"-"`
	Account     string     `json:"account"`
	Access      string     `json:"access"`
	Status      string     `json:"status"`
	LastUsedAt  *time.Time `json:"lastUsedAt"`
	LastUsedFor string     `json:"lastUsedFor"`
	LastError   string     `json:"lastError"`
	ExpiresAt   *time.Time `json:"expiresAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// ConnectionSecret is what calls are authorized with, stored encrypted
type ConnectionSecret struct {
	Token string `json:"token"`
}

// ImportMaxIssues is the most issues that can be fetched or imported at once
const ImportMaxIssues = 100

// LinkOriginImported marks a record made from an issue fetched from the tool
const LinkOriginImported = "imported"

// IssueQueryRejectedCode starts the error for a search the tool rejected, followed by the tool's explanation
const IssueQueryRejectedCode = "ISSUE_QUERY_REJECTED"

var (
	ErrConnectionUnsupported = errors.New("CONNECTION_UNSUPPORTED")
	ErrIssueSelectionInvalid = errors.New("ISSUE_SELECTION_INVALID")
)

// IssueQueryError is the tool's own explanation of why it rejected a search, safe to show to the person searching
type IssueQueryError struct {
	Message string
}

func (e *IssueQueryError) Error() string { return IssueQueryRejectedCode + ": " + e.Message }

// ExternalIssue is an issue of another tool in a shape common to all of them
type ExternalIssue struct {
	// ID stays the same when the issue is moved, Key is what people call it
	ID           string `json:"id"`
	Key          string `json:"key"`
	ContainerKey string `json:"containerKey"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	// Type and Priority are the tool's own names
	Type     string `json:"type"`
	Priority string `json:"priority"`
	// DescriptionHTML is only filled when issues are fetched to be used. It comes from the tool, so it must be
	// sanitized before it is stored or shown.
	DescriptionHTML string `json:"-"`
	// ImageHTML is DescriptionHTML with the images that can be copied left in place, empty when there are none.
	// It is only filled when asked for, and is as untrusted as DescriptionHTML.
	ImageHTML string `json:"-"`
}

// IssuePage is one page of a search, with an empty NextCursor on the last
type IssuePage struct {
	Issues     []ExternalIssue `json:"issues"`
	NextCursor string          `json:"nextCursor"`
}

// ExternalRef says which record of which tool something is linked to. It names the site rather than a connection, so
// that anyone acting later can use their own connection to the same site.
type ExternalRef struct {
	Provider     string
	BaseURL      string
	ContainerKey string
	ExternalID   string
	ExternalKey  string
	URL          string
}

// ImportedStory is a Poker Planning story made from an issue fetched by the server
type ImportedStory struct {
	Name        string
	Type        string
	Description string
	Priority    int32
	Source      ExternalRef
	// Images asks for the description's images to be copied, nil to leave them as links
	Images *StoryImageCopy
}

// ExternalAccount is who a connection signs in as at the other tool
type ExternalAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
