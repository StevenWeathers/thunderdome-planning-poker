package thunderdome

import (
	"errors"
	"time"
)

// Tools a person can connect to
const (
	ProviderJiraCloud      = "jira_cloud"
	ProviderJiraDataCenter = "jira_data_center"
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

// ExternalAccount is who a connection signs in as at the other tool
type ExternalAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
